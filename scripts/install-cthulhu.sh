#!/usr/bin/env bash
# Install Cthulhu V1 on this machine: check prerequisites, build orq2 into BIN, link the /cthulhu skill,
# check the machine's RAM, print the ticket approver. Idempotent: a second run rebuilds orq2 and relinks the skill.
# Never reads or writes credentials. Exit 0 only when everything is in place; 1 names each gap.
#   BIN                the binary folder; `make cthulhu` passes the Makefile's BIN (default $HOME/bin).
#   CLAUDE_SKILLS_DIR  where the /cthulhu link goes (default $HOME/.claude-alt/skills).
# External skills are checked in $HOME/.agents/skills, the one folder SKILL.md and ceremonies.md read them from.
# --fix-only  only fixes can be run without bwrap: a missing bwrap is then a warning, not a gap.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${BIN:-$HOME/bin}"
SKILLS="${CLAUDE_SKILLS_DIR:-$HOME/.claude-alt/skills}"
EXT="$HOME/.agents/skills"
fix_only=0
case "${1:-}" in
  "") ;;
  --fix-only) fix_only=1 ;;
  *) echo "usage: install-cthulhu.sh [--fix-only]   (only fixes can be run without bwrap)"; exit 2 ;;
esac
gaps=0
gap() { echo "GAP  $*"; gaps=$((gaps + 1)); }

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

echo "== 2. binary: $BIN/orq2"
if ! make -C "$REPO" --no-print-directory install2 BIN="$BIN"; then
  echo "Cthulhu V1 not installed: building orq2 failed (output above)."
  exit 1
fi
if ver="$("$BIN/orq2" version 2>&1)"; then echo "ok   $BIN/orq2 $ver"; else gap "$BIN/orq2 version failed: $ver"; fi
enpath="$(command -v orq2 || true)"
if [ "$enpath" != "$BIN/orq2" ]; then gap "orq2 on PATH is '${enpath:-none}', not $BIN/orq2: put $BIN first on PATH"; fi

echo "== 3. /cthulhu skill: $SKILLS/cthulhu"
mkdir -p "$SKILLS"
dest="$SKILLS/cthulhu"
src="$REPO/skills/cthulhu"
# Only a link is ever removed (rm on a link removes the link, never its target); a real folder or file
# is refused. ln -sT (GNU) treats dest as a plain name: it never creates the link inside a folder, and
# it fails, rather than overwrites, if something appeared at dest in between.
if [ -L "$dest" ]; then rm -f -- "$dest"; fi
if [ -e "$dest" ] || [ -L "$dest" ]; then
  gap "$dest is a real folder or file, not a link: move it away and run this again"
elif ln -sT -- "$src" "$dest" && [ "$(readlink -- "$dest")" = "$src" ]; then
  echo "ok   $dest -> $src"
else
  gap "could not link $dest -> $src"
fi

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
  echo "Cthulhu V1 ready. Start with /cthulhu in a product repo."
else
  echo "Cthulhu V1 installed with $gaps gap(s): see the GAP lines above."
  exit 1
fi
