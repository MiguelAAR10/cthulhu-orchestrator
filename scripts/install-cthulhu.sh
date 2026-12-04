#!/usr/bin/env bash
# Install Cthulhu V1: build orq2 and cthulhu into BIN and verify their checkout against /cthulhu.
# Keep healthy links in place unless --relink is passed. Retire owned legacy links with --retire-legacy.
# Never reads or writes credentials. Exit 0 only when everything is in place; 1 names each gap.
#   BIN                the binary folder; `make cthulhu` passes the Makefile's BIN (default $HOME/bin).
#   CLAUDE_SKILLS_DIR  where the /cthulhu link goes (default $HOME/.claude-alt/skills).
# External skills are checked in $HOME/.agents/skills, the one folder SKILL.md and ceremonies.md read them from.
# --fix-only  only fixes can be run without bwrap: a missing bwrap is then a warning, not a gap.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd -P)"
BIN="${BIN:-$HOME/bin}"
SKILLS="${CLAUDE_SKILLS_DIR:-$HOME/.claude-alt/skills}"
EXT="$HOME/.agents/skills"
fix_only=0
relink=0
retire_legacy=0
for arg in "$@"; do
  case "$arg" in
    --fix-only) fix_only=1 ;;
    --relink) relink=1 ;;
    --retire-legacy) retire_legacy=1 ;;
    *) echo "usage: install-cthulhu.sh [--fix-only] [--relink] [--retire-legacy]"; exit 2 ;;
  esac
done
gaps=0
gap() { printf 'GAP  %s\n' "$*"; gaps=$((gaps + 1)); }

lock_directory() {
  local fd
  if ! exec {fd}<"$1" || ! flock -n "$fd"; then
    gap "could not lock $1 for this install"
    return 1
  fi
}

build_binaries() (
  local cache="$BIN/.cthulhu-build-cache" build name go_flags
  if [ -L "$cache" ] || ! mkdir -p -m 700 -- "$cache"; then
    gap "$cache must be a real build cache directory"
    exit 1
  fi
  build="$(mktemp -d "$BIN/.cthulhu-install.XXXXXX")" || exit 1
  trap 'rm -rf -- "$build"' EXIT
  mkdir -- "$build/tmp" || exit 1

  # Give Go a real .git directory, including when REPO is a linked worktree.
  # Keep install2's dist output and the Go toolchain's writes inside BIN.
  if ! git clone -q --shared --no-checkout -- "$REPO" "$build/src" ||
     ! git -C "$build/src" -c core.hooksPath=/dev/null checkout -q --detach "$revision"; then
    gap "orq2 and cthulhu revision=$revision: could not prepare the source checkout"
    exit 1
  fi
  export GOENV="${GOENV:-${XDG_CONFIG_HOME:-$HOME/.config}/go/env}"
  export XDG_CONFIG_HOME="$build/config" TMPDIR="$build/tmp" GOTMPDIR="$build/tmp"
  export GOCACHE="$cache/build" GOMODCACHE="$cache/modules" GOPATH="$cache/gopath"
  # The module cache belongs to this install and can be removed with its BIN directory.
  go_flags="$("${GO:-go}" env GOFLAGS)" || exit 1
  export GOFLAGS="${go_flags:+$go_flags }-modcacherw"
  if ! make -C "$build/src" --no-print-directory install2 BIN=../publish > "$build/orq2.log" 2>&1; then
    cat "$build/orq2.log"
    gap "$BIN/orq2 revision=unavailable: build failed for $revision"
    exit 1
  fi
  if ! (cd "$build/src/harness" && "${GO:-go}" build -trimpath -o "$build/publish/cthulhu" ./cmd/cthulhu); then
    gap "$BIN/cthulhu revision=unavailable: build failed for $revision"
    exit 1
  fi
  for name in orq2 cthulhu; do
    if ! mv -fT -- "$build/publish/$name" "$BIN/$name"; then
      gap "$BIN/$name revision=$revision: could not install the build"
      exit 1
    fi
  done
)

verify_binary() {
  local name="$1" version_arg="$2" path version path_version
  local installed="$BIN/$name"
  if ! version="$("$installed" "$version_arg" 2>&1)"; then
    gap "$installed revision=unavailable: version command failed ($version)"
    version="revision=unavailable"
  elif [[ ! $version =~ (^|[[:space:]])revision=$revision[[:space:]]modified=false$ ]]; then
    gap "$installed ($version): expected revision=$revision modified=false"
  else
    printf 'ok   %s %s\n' "$installed" "$version"
  fi

  path="$(command -v "$name" || true)"
  if [[ -z $path ]]; then
    gap "$name is missing from PATH, just built: $installed ($version)"
  elif [[ ! $path -ef $installed ]]; then
    if ! path_version="$("$path" "$version_arg" 2>&1)"; then
      path_version="version unavailable: $path_version"
    fi
    gap "$name first on PATH is $path ($path_version), not the one just built: $installed ($version)"
  fi
}

install_skill_link() {
  local target other_checkout other_revision
  if [ -L "$dest" ]; then
    if target="$(LC_ALL=C realpath -e -- "$dest" 2>&1)"; then
      if [ "$target" = "$src" ]; then
        return 0
      fi
      if [ "$relink" -eq 0 ]; then
        other_checkout="$(dirname -- "$(dirname -- "$target")")"
        other_revision="$(git -C "$other_checkout" rev-parse --verify HEAD 2>/dev/null || printf unknown)"
        gap "skill and binary come from different checkouts: skill $other_checkout, orq2 $REPO (skill revision=$other_revision, binaries revision=$revision); rerun with --relink"
        return 1
      fi
    elif [ "$relink" -eq 0 ]; then
      case "$target" in
        *': No such file or directory'|*': Not a directory') ;;
        *) gap "skill $dest revision=unknown: $target"; return 1 ;;
      esac
    fi
    if [ -L "$dest" ] && ln -sfT -- "$src" "$dest"; then
      printf 'ok   %s -> %s\n' "$dest" "$src"
      return 0
    fi
  elif [ -e "$dest" ]; then
    gap "$dest is a real folder or file, not a link: move it away and run this again"
    return 1
  elif ln -sT -- "$src" "$dest"; then
    printf 'ok   %s -> %s\n' "$dest" "$src"
    return 0
  fi
  gap "skill $dest revision=unknown: could not link it to $src"
  return 1
}

verify_skill_link() {
  local target head changes
  if ! target="$(realpath -e -- "$dest")" || [ "$target" != "$src" ]; then
    gap "skill $dest revision=unknown: expected the link to resolve to $src"
  elif ! head="$(git -C "$target/../.." rev-parse --verify HEAD)" ||
       ! changes="$(git --no-optional-locks -C "$target/../.." -c core.fsmonitor=false status --porcelain=v1 --untracked-files=normal)"; then
    gap "skill checkout $REPO revision=${head:-unknown} modified=unknown: could not check the checkout"
  elif [ -n "$changes" ]; then
    gap "skill checkout $REPO revision=$head modified=true: expected revision=$revision modified=false"
  elif [ "$head" != "$revision" ] || [ ! -f "$target/SKILL.md" ]; then
    gap "skill checkout $REPO revision=$head modified=false: expected revision=$revision and $src/SKILL.md"
  else
    printf 'ok   skill %s revision=%s modified=false\n' "$target" "$head"
  fi
}

is_owned_legacy_link() {
  local entry="$1" target directory checkout marker
  [ -L "$entry" ] && target="$(realpath -e -- "$entry")" || return 1
  directory="$target"
  [ -d "$directory" ] || directory="$(dirname -- "$target")"
  checkout="$(git -C "$directory" rev-parse --show-toplevel 2>/dev/null)" || return 1
  marker="$checkout/harness/cmd/orq"
  [[ $target == "$checkout/"* && -d $marker && $(realpath -e -- "$marker") == "$marker" ]]
}

handle_legacy_links() {
  local name entry archived retired="$SKILLS/.retired"
  for name in orq-atena orq-orchestrator orq-planner orquestador-1; do
    entry="$SKILLS/$name"
    archived="$retired/$name"
    if [[ ! -e $entry && ! -L $entry ]]; then
      continue
    elif [ "$retire_legacy" -eq 0 ]; then
      printf 'warn legacy entry point %s (use --retire-legacy)\n' "$name"
    elif ! is_owned_legacy_link "$entry"; then
      printf 'warn legacy entry point %s not retired: not a link into a Cthulhu checkout\n' "$name"
    elif [ -L "$retired" ] || ! mkdir -p -- "$retired"; then
      gap "$retired must be a real directory to retire $name"
    elif [[ -e $archived || -L $archived ]]; then
      gap "$archived already exists: could not retire $name"
    elif [ -L "$entry" ] && mv -nT -- "$entry" "$archived" && [ ! -L "$entry" ]; then
      printf 'ok   retired legacy entry point %s -> %s\n' "$name" "$archived"
    else
      gap "could not retire legacy entry point $name"
    fi
  done
}

echo "== 1. prerequisites"
for t in go git gh; do
  if command -v "$t" >/dev/null 2>&1; then echo "ok   $t"; else gap "$t (required)"; fi
done
# The builder is any CLI coding agent (claude, codex, agy or another; the client chooses the model): at least one.
agentes=""
for t in claude codex agy; do
  if command -v "$t" >/dev/null 2>&1; then echo "ok   $t"; agentes="$agentes $t"; else echo "warn $t missing"; fi
done
[ -n "$agentes" ] || gap "no builder CLI: install at least one of claude, codex or agy"
if [ "$gaps" -ne 0 ]; then
  echo "Cthulhu V1 not installed: install the required tools above first."
  exit 1
fi
# bwrap runs the blind exam's box (every slice and project) and agy's boxed build.
if command -v bwrap >/dev/null 2>&1; then echo "ok   bwrap"
elif [ "$fix_only" -eq 1 ]; then echo "warn bwrap missing: --fix-only, so only fixes can be run on this machine (no blind exam, no boxed build)"
else gap "bwrap missing: slice and project work needs it for the blind exam's box. Install bubblewrap, or rerun with --fix-only (only fixes can be run without bwrap)"; fi
for t in grok herdr; do
  if command -v "$t" >/dev/null 2>&1; then echo "ok   $t"; else echo "warn $t missing (optional: the role that uses it takes another model)"; fi
done
for s in grill-with-docs grilling domain-modeling to-spec to-tickets improve-codebase-architecture \
         create-verification-skill maintain-verification-skill principle-attack-the-premise tdd; do
  if [ -f "$EXT/$s/SKILL.md" ]; then echo "ok   skill $s"; else gap "skill $s (expected $EXT/$s/SKILL.md)"; fi
done
for d in templates/product templates/delivery templates/ticket.md criteria/README.md criteria/product.md criteria/frontend-ux.md \
         criteria/backend.md criteria/ai-agents.md criteria/quality-testing.md criteria/production.md criteria/herdr-sessions.md \
         scripts/verificar-entrega.sh; do
  if [ -e "$REPO/$d" ]; then echo "ok   $d"; else gap "$REPO/$d"; fi
done

# Git inspection must use the checkout named by each -C, even from a Git hook.
while IFS= read -r name; do unset "$name"; done < <(git rev-parse --local-env-vars)
if ! revision="$(git -C "$REPO" rev-parse --verify HEAD)"; then
  gap "checkout $REPO revision=unknown: could not read HEAD"
  exit 1
fi

SKILLS="$(realpath -ms -- "$SKILLS")"
profile="$(realpath -m -- "$SKILLS")"
default_claude_profile="$(realpath -m -- "$HOME")/.claude/skills"
if [[ $profile == "$default_claude_profile" || $profile == "$default_claude_profile/"* ||
      $SKILLS == "$default_claude_profile" || $SKILLS == "$default_claude_profile/"* || -L $SKILLS ]] ||
   ! mkdir -p -- "$SKILLS"; then
  gap "$SKILLS must be a real Cthulhu profile directory"
  exit 1
fi
BIN="$(realpath -m -- "$BIN")"
if [[ $BIN == "$profile" || $BIN == "$profile/"* ||
      $BIN == "$default_claude_profile" || $BIN == "$default_claude_profile/"* ]]; then
  gap "BIN $BIN must be outside the skills directories"
  exit 1
fi
mkdir -p -- "$BIN"
lock_directory "$BIN" || exit 1
lock_directory "$SKILLS" || exit 1

echo "== 2. binaries: $BIN/orq2 and $BIN/cthulhu"
build_binaries || exit 1
verify_binary orq2 version
verify_binary cthulhu --version

echo "== 3. /cthulhu skill: $SKILLS/cthulhu"
dest="$SKILLS/cthulhu"
src="$REPO/skills/cthulhu"
if install_skill_link; then
  verify_skill_link
fi
handle_legacy_links

echo "== 4. machine"
if ram="$("$BIN/orq2" doctor --ram 2>&1)"; then
  echo "ok   $(printf '%s\n' "$ram" | sed -n 1p)"
else
  gap "orq2 doctor --ram failed: $(printf '%s\n' "$ram" | sed -n 1p)"
fi

echo "== 5. ticket approver (orq2 ticket check --ready accepts only this name)"
if cfg="$("$BIN/orq2" config ver 2>&1)" && own="$(printf '%s\n' "$cfg" | grep -E '^owner[[:space:]]+=')"; then
  echo "ok   $own"
  case "$own" in
    *"(defecto)"*) echo "note no config file names the owner: orq2's built-in default applies. Set \"owner\" in ~/.config/orq2/config.json, or per product in <product>/.orq/config.json";;
  esac
else
  gap "orq2 config ver shows no owner: $(printf '%s\n' "$cfg" | sed -n 1p)"
fi

if [ "$gaps" -eq 0 ]; then
  printf 'ok   same checkout and commit: %s @ %s · orq2 · skill · cthulhu\n' "$REPO" "$revision"
  echo "Cthulhu V1 ready. Start with /cthulhu in a product repo."
else
  echo "Cthulhu V1 installed with $gaps gap(s): see the GAP lines above."
  exit 1
fi
