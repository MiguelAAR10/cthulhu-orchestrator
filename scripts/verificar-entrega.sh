#!/usr/bin/env bash
# verificar-entrega.sh WORKTREE [--atena] [--base REF] [--ticket PATH]
#
# The Orchestrator's mechanical checks of a delivery's HEAD, the same way every time, with the regression
# corpus. Not the independent examiner of O3 and S2: the builder can read the corpus.
#   0. takes the delivery out of WORKTREE as data: a `git bundle` made inside a box            -> (none)
#   1. go build, go vet and go test -count=1 ./... in a box, on a checkout of that bundle       -> tests.txt
#   2. runs the regression corpus (harness/testdata/corpus next to this script) in a box        -> corpus.txt
#   3. renders the canvas of the example ticket at 1280 and 390 px, both steps in a box          -> canvas-1280.png, canvas-390.png
#   4. writes the receipt, naming the corpus tree it ran and the corpus rows the delivery changed -> recibo.md
# Everything goes to ~/cthulhu-evidence/verificaciones/<date>-<branch>-<short sha>/.
# --atena also copies the receipt to the channel and, only if everything passed, pings Atena.
# Exit 0 everything passed · 1 something failed (the receipt says what) · 2 a wrong call, or no delivery to read.
# Atena's judgement is not here: this only runs the mechanical checks.
#
# The delivery is hostile output (Atena, builder-sandbox finding 1). A builder can leave config in its
# clone that runs code whenever git touches the clone: core.fsmonitor, core.hooksPath, diff.external,
# textconv and filter drivers, include.path, aliases, credential helpers (git-config(1), githooks(5)).
# So this script never runs git, nor anything else, in WORKTREE on the host:
#   - only a plain clone is taken: .git a folder inside WORKTREE, with no commondir and no alternates.
#     Those are paths the clone controls, and none of them becomes a mount. For one of the Orchestrator's
#     own worktrees, verify a `git clone --no-hardlinks` of it;
#   - inside a box (WORKTREE read-only, no network) the clone's own git writes a bundle of HEAD and its
#     branch name. Whatever the clone's config runs, it runs there, and it can write only that output folder;
#   - outside, a fresh repo with no hooks, no templates and no system or global config verifies the bundle
#     and fetches it with fsck. A bundle is a header and a packfile: data, parsed by git, never executed.
#     No config of the clone travels in it;
#   - whether the tree is clean is answered by the verifier's git (its repo, its config, a fresh index of
#     the bundle's commit) looking at the clone's files read-only in a box, never by the clone's git;
#   - the candidate's code (go build, vet, test and the canvas) runs only in boxes with no network that
#     write only their own temp folders, each on its own read-only copy of the fetched tree; the trusted
#     orq runs the corpus (`orq sandbox corpus`, each call in its own box) and writes the corpus results
#     itself; Chromium renders the page in a box too. What the boxes leave is read as data: regular files
#     only, never through a link.
# --base is resolved in a trusted repo (VERIFICAR_REPO, default the checkout holding this script), never
# in the delivery: a builder could move its own copy of the base to hide what it changed. Run this script
# from the Orchestrator's checkout; it refuses to verify the checkout it lives in.
#
# Environment (tests and overrides): VERIFICAR_SALIDA (output root), VERIFICAR_CANAL (channel folder),
# VERIFICAR_CORPUS (corpus folder), VERIFICAR_CHROME (headless Chromium), VERIFICAR_PANE (Atena's pane),
# VERIFICAR_REPO (trusted repo for --base), VERIFICAR_ORQ (a trusted orq that runs the boxes and the
# corpus; default: built from this script's own checkout). VERIFICAR_CORPUS and VERIFICAR_REPO are
# refused inside the delivery: host git never reads it.
#
# Every exit code is taken from the command itself, never from a pipeline: `cmd > file 2>&1; rc=$?`.

set -u

uso() {
	echo "usage: verificar-entrega.sh WORKTREE [--atena] [--base REF] [--ticket PATH]" >&2
	echo "       WORKTREE is a git checkout; PATH is relative to it (default: the Spanish example ticket)" >&2
	exit 2
}

aqui=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
wt="" atena=0 base="harness-v2" ticket=""
while [ $# -gt 0 ]; do
	case "$1" in
	--atena) atena=1 ;;
	--base) [ $# -ge 2 ] || uso; base=$2; shift ;;
	--ticket) [ $# -ge 2 ] || uso; ticket=$2; shift ;;
	-*) uso ;;
	*) [ -z "$wt" ] || uso; wt=$1 ;;
	esac
	shift
done
[ -n "$wt" ] || uso
[ -d "$wt" ] || { echo "verificar-entrega: $wt is not a directory" >&2; exit 2; }
wt=$(cd "$wt" && pwd -P)
propio=$(cd "$aqui/.." && pwd -P)
case "$propio/" in
"$wt"/*) echo "verificar-entrega: $wt is this script's own checkout; run the script from the Orchestrator's checkout, never from the delivery" >&2; exit 2 ;;
esac
# Only a plain clone, and only a look at the folder, no git: .git is a folder inside the clone, with no
# commondir and no alternates. A .git file or link, a commondir and an alternates file name paths outside
# the clone that the clone controls; the script never mounts them (Codex, verificar-entrega.sh:113).
solo_clon() {
	echo "verificar-entrega: $wt: $1. Only a plain clone is verified (.git a folder inside it, no commondir, no alternates); for a worktree, verify a \`git clone --no-hardlinks\` of it" >&2
	exit 2
}
{ [ -d "$wt/.git" ] && [ ! -L "$wt/.git" ]; } || solo_clon "no .git folder at its top (a worktree's .git file, a link, or not a git checkout)"
for f in commondir objects/info/alternates; do
	{ [ -e "$wt/.git/$f" ] || [ -L "$wt/.git/$f" ]; } && solo_clon ".git/$f exists"
done
# dentro_de_entrega DIR: DIR is the delivery or inside it. Host git never reads the delivery.
dentro_de_entrega() { case "$1/" in "$wt"/*) return 0 ;; esac; return 1; }
repo=${VERIFICAR_REPO:-$propio}
[ -d "$repo" ] || { echo "verificar-entrega: VERIFICAR_REPO $repo is not a directory" >&2; exit 2; }
repo=$(cd "$repo" && pwd -P)
! dentro_de_entrega "$repo" || { echo "verificar-entrega: VERIFICAR_REPO $repo is inside the delivery; --base is resolved only in a trusted repo" >&2; exit 2; }

corpus=${VERIFICAR_CORPUS:-$aqui/../harness/testdata/corpus}
[ -d "$corpus" ] || { echo "verificar-entrega: the corpus $corpus is not a directory" >&2; exit 2; }
corpus=$(cd "$corpus" && pwd -P)
! dentro_de_entrega "$corpus" || { echo "verificar-entrega: VERIFICAR_CORPUS $corpus is inside the delivery; the corpus comes from a trusted repo" >&2; exit 2; }
[ -f "$corpus/corpus.tsv" ] || { echo "verificar-entrega: no corpus.tsv in $corpus" >&2; exit 2; }

tmp=$(mktemp -d "${TMPDIR:-/tmp}/verificar.XXXXXX") || exit 2
tmp=$(cd "$tmp" && pwd -P)
# The boxes can leave read-only folders (Go's module cache does): make them writable, then remove.
# chmod -R and rm -rf never follow a link met on the way.
trap 'chmod -R u+w "$tmp" 2>/dev/null; rm -rf "$tmp"' EXIT
mkdir -p "$tmp/state" "$tmp/wt" "$tmp/bin" "$tmp/run" "$tmp/confianza" "$tmp/clon" "$tmp/arbol" "$tmp/copias" "$tmp/go" "$tmp/corpus" "$tmp/lienzo" "$tmp/pagina" "$tmp/png"
# The same isolation as `make ci`: nothing reads or writes the installed orq, its state or the
# user's config. ORQ_CONFIG names a file that does not exist, so the Owner is the default.
export ORQ_STATE="$tmp/state" ORQ_LIMITS="$tmp/limits.json" ORQ_WORKTREES="$tmp/wt" ORQ_CONFIG="$tmp/config.json" ORQ_SIN_DOC=1
unset ORQ_ROOT ORQ_ROL

# leer FILE MAX: what a box left, only if it is a regular file and not a link. The box is gone by then
# (bwrap's pid namespace dies with its command), so nothing changes it while it is read.
leer() {
	[ -f "$1" ] && [ ! -L "$1" ] || return 1
	head -c "$2" "$1"
}
# limpio: text from a box, without control characters (newlines and tabs stay).
limpio() { LC_ALL=C tr -d '\000-\010\013-\037\177'; }

# The trusted orq that builds the boxes: VERIFICAR_ORQ, or built from this script's own checkout.
orqv=${VERIFICAR_ORQ:-}
if [ -z "$orqv" ]; then
	(cd "$propio/harness" && GOTOOLCHAIN=local go build -o "$tmp/confianza/orq" ./cmd/orq) > "$tmp/confianza.txt" 2>&1 \
		|| { echo "verificar-entrega: could not build the verifier's own orq from $propio/harness:" >&2; cat "$tmp/confianza.txt" >&2; exit 2; }
	orqv=$tmp/confianza/orq
fi
caja() { "$orqv" sandbox exec "$@"; }

# G is git for the verifier's own repos only: no system or global config, no hooks, no fsmonitor.
G() { GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null git -c core.hooksPath=/dev/null -c core.fsmonitor=false "$@"; }

# 0. The delivery, as data. The box sees only the clone, read-only: its .git is a folder inside it.
guion_clon='o=$1
git rev-parse --verify -q "HEAD^{commit}" > "$o/head" 2>/dev/null || exit 3
git symbolic-ref --short -q HEAD > "$o/rama" 2>/dev/null
git status --porcelain --untracked-files=normal > /dev/null 2> "$o/ruido"
git bundle create "$o/entrega.bundle" HEAD > "$o/bundle.log" 2>&1 || exit 4'
caja --ro "$wt" --rw "$tmp/clon" --cwd "$wt" -- \
	env GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_OPTIONAL_LOCKS=0 LANG=C.UTF-8 \
	sh -c "$guion_clon" sh "$tmp/clon" > "$tmp/clon.txt" 2>&1
rc=$?
if [ $rc -eq 3 ]; then
	echo "verificar-entrega: $wt has no commit" >&2
	exit 2
elif [ $rc -ne 0 ]; then
	echo "verificar-entrega: could not take the delivery out of $wt (box exit $rc); no receipt:" >&2
	head -c 2000 "$tmp/clon.txt" >&2
	leer "$tmp/clon/bundle.log" 2000 | limpio >&2
	exit 2
fi
head_clon=$(leer "$tmp/clon/head" 200 | limpio | head -n 1)
bundle=$tmp/clon/entrega.bundle
tam=$( [ -f "$bundle" ] && [ ! -L "$bundle" ] && stat -c %s "$bundle" ) || tam=""
if [ -z "$tam" ] || [ "$tam" -gt $((2 << 30)) ]; then
	echo "verificar-entrega: the box left no bundle under 2 GiB as a regular file; no receipt" >&2
	exit 2
fi
mv "$bundle" "$tmp/entrega.bundle"
G init -q --template= "$tmp/repo" > "$tmp/repo.txt" 2>&1 &&
	G -C "$tmp/repo" bundle verify -q "$tmp/entrega.bundle" >> "$tmp/repo.txt" 2>&1 &&
	G -C "$tmp/repo" -c transfer.fsckObjects=true fetch -q --no-tags "$tmp/entrega.bundle" "+HEAD:refs/entrega/head" >> "$tmp/repo.txt" 2>&1
rc=$?
sha=""
[ $rc -ne 0 ] || sha=$(G -C "$tmp/repo" rev-parse --verify -q "refs/entrega/head^{commit}")
if [ -z "$sha" ] || [ "$sha" != "$head_clon" ]; then
	echo "verificar-entrega: the bundle from $wt does not verify, or its HEAD ($sha) is not the clone's ($head_clon); no receipt:" >&2
	cat "$tmp/repo.txt" >&2
	exit 2
fi
corto=${sha:0:7}
# The branch name is text from the clone: only the characters a ref name needs, and not too long.
rama=$(leer "$tmp/clon/rama" 300 | head -n 1 | LC_ALL=C tr -cd 'A-Za-z0-9._/-' | head -c 120)
[ -n "$rama" ] || rama="detached"
rama_arch=${rama//\//-}
# What the clone's git wrote to stderr in the box. A clean clone's git status is quiet: noise there
# is config of the clone running something (a hook, an fsmonitor), so it fails on its own row.
ruido=$(leer "$tmp/clon/ruido" 65536 | limpio)

# Whether the tree is clean, answered by the verifier's git, never by the clone's: its own repo and
# config, a fresh index of the bundle's commit, and the clone's files seen read-only in a box. The
# clone's index, excludes and config (assume-unchanged, an fsmonitor) have no say in it (Codex, :144).
# --ignore-submodules=all: otherwise git status runs a child git in each populated submodule, which reads
# that nested repo's own config (an fsmonitor there would run in this box and could forge the answer).
G -C "$tmp/repo" update-ref --no-deref HEAD "$sha" >> "$tmp/repo.txt" 2>&1
guion_arbol='git read-tree "$1" && git status --porcelain --untracked-files=normal --ignore-submodules=all > "$2/sucio"'
caja --ro "$wt" --ro "$tmp/repo" --rw "$tmp/arbol" --cwd "$tmp/arbol" -- \
	env GIT_DIR="$tmp/repo/.git" GIT_WORK_TREE="$wt" GIT_INDEX_FILE="$tmp/arbol/index" GIT_CONFIG_NOSYSTEM=1 \
	GIT_CONFIG_GLOBAL=/dev/null GIT_OPTIONAL_LOCKS=0 LANG=C.UTF-8 \
	sh -c "$guion_arbol" sh "$sha" "$tmp/arbol" > "$tmp/arbol.txt" 2>&1 < /dev/null
status_rc=$?
sucio=$(leer "$tmp/arbol/sucio" 65536 | limpio)

raiz=${VERIFICAR_SALIDA:-$HOME/cthulhu-evidence/verificaciones}
out="$raiz/$(date +%F)-$rama_arch-$corto"
n=2
while [ -e "$out" ]; do out="$raiz/$(date +%F)-$rama_arch-$corto-$n"; n=$((n + 1)); done
mkdir -p "$out" || exit 2

echo "verificar-entrega: $rama $corto -> $out"

# A dirty tree is a failure: the receipt is for HEAD, and uncommitted work is not in it.
arbol=0
[ -z "$sucio" ] && [ "$status_rc" = 0 ] || arbol=1
quieto=0
[ -z "$ruido" ] || quieto=1

# The base, from the trusted repo: the verifier's repo borrows its objects, read-only.
bsha=$(git -C "$repo" rev-parse --verify -q "$base^{commit}" 2>/dev/null) || bsha=""
comun_repo=$(git -C "$repo" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || comun_repo=""
[ -z "$comun_repo" ] || echo "$comun_repo/objects" > "$tmp/repo/.git/objects/info/alternates"

# 1. A checkout of the bundle, made outside by the verifier's git, then copied for the boxes.
G clone -q --no-checkout --template= "$tmp/entrega.bundle" "$tmp/src" > "$tmp/checkout.txt" 2>&1 &&
	G -C "$tmp/src" checkout -q --detach "$sha" >> "$tmp/checkout.txt" 2>&1
clon=$?
# Each box gets its own fresh copy of that checkout, mounted read-only: no box ever mounts $tmp/src, and
# what the candidate's code does in one box never reaches what a later box sees (Codex, :240, :403).
# The copies are 1 build, 2 vet, 3 test, 4 the canvas.
copias=()
if [ $clon -eq 0 ]; then
	for _ in 1 2 3 4; do
		c=$(mktemp -d "$tmp/copias/src.XXXXXX") && cp -a "$tmp/src/." "$c/" >> "$tmp/checkout.txt" 2>&1 || { clon=1; break; }
		copias+=("$c")
	done
fi

goroot=$(cd "$tmp/run" && GOTOOLCHAIN=local go env GOROOT 2>/dev/null) || goroot=""
mkdir -p "$tmp/go/cache" "$tmp/go/path" "$tmp/go/estado" "$tmp/go/wt"
# The candidate's Go runs with a fresh cache of this run (a shared one could be poisoned), no network,
# no toolchain download, and orq's state inside its own folder.
genv=(env PATH="$goroot/bin:/usr/bin:/bin" GOROOT="$goroot" GOTOOLCHAIN=local GOPROXY=off GOCACHE="$tmp/go/cache"
	GOPATH="$tmp/go/path" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null LANG=C.UTF-8
	ORQ_STATE="$tmp/go/estado" ORQ_LIMITS="$tmp/go/limits.json" ORQ_WORKTREES="$tmp/go/wt" ORQ_CONFIG="$tmp/go/config.json" ORQ_SIN_DOC=1)
goro=()
[ -z "$goroot" ] || goro=(--ro "$goroot")

vet=99 test=99 build=99
{
	echo "# tests for $rama @ $sha"
	echo "# $(date -Iseconds) · $(cd "$tmp/run" && GOTOOLCHAIN=local go version 2>&1)"
	echo "# each step in a box (orq sandbox exec: no network, writes only its temp folders) on its own read-only copy of a checkout of the delivery's bundle"
	echo "# ORQ_STATE, ORQ_LIMITS, ORQ_WORKTREES and ORQ_CONFIG under a temp dir; GOCACHE fresh for this run"
} > "$out/tests.txt"
if [ $clon -ne 0 ]; then
	echo "checkout of the bundle at $sha failed:" >> "$out/tests.txt"
	cat "$tmp/checkout.txt" >> "$out/tests.txt"
else
	# The binary first, from a cache nothing of the candidate has run in yet.
	echo "== go build ./cmd/orq" >> "$out/tests.txt"
	caja --ro "${copias[0]}" --rw "$tmp/go" --rw "$tmp/bin" "${goro[@]}" --cwd "${copias[0]}/harness" -- \
		"${genv[@]}" go build -o "$tmp/bin/orq" ./cmd/orq >> "$out/tests.txt" 2>&1 < /dev/null
	build=$?
	echo "== go vet ./..." >> "$out/tests.txt"
	caja --ro "${copias[1]}" --rw "$tmp/go" "${goro[@]}" --cwd "${copias[1]}/harness" -- \
		"${genv[@]}" go vet ./... >> "$out/tests.txt" 2>&1 < /dev/null
	vet=$?
	echo "== go test -count=1 ./..." >> "$out/tests.txt"
	caja --ro "${copias[2]}" --rw "$tmp/go" "${goro[@]}" --cwd "${copias[2]}/harness" -- \
		"${genv[@]}" go test -count=1 ./... >> "$out/tests.txt" 2>&1 < /dev/null
	test=$?
fi
{
	echo "go vet: exit $vet"
	echo "go test: exit $test"
	echo "go build: exit $build"
} >> "$out/tests.txt"
pk_ok=$(grep -c '^ok[[:space:]]' "$out/tests.txt")
pk_fail=$(grep -c '^FAIL[[:space:]]' "$out/tests.txt")
pk_sin=$(grep -c '\[no test files\]' "$out/tests.txt")
fallidos=$(grep '^[[:space:]]*--- FAIL:' "$out/tests.txt")
n_fallidos=0
[ -z "$fallidos" ] || n_fallidos=$(printf '%s\n' "$fallidos" | wc -l)

# 2. The corpus, run with the delivery's binary by the trusted orq; the expectations stay here.
orq="$tmp/bin/orq"
casos=0 bien=0 mal=0
corpus_rev=$(git -C "$corpus" log -1 --format='%h %cs' -- . 2>/dev/null)
# The revision of the corpus that runs here: its git tree hash at its repository's HEAD. Uncommitted
# changes in that folder mean the hash does not name what ran, and the receipt says so.
corpus_arbol=$(git -C "$corpus" rev-parse HEAD:./ 2>/dev/null) || corpus_arbol=""
corpus_head=$(git -C "$corpus" rev-parse --short=7 HEAD 2>/dev/null)
corpus_sucio=""
[ -z "$corpus_arbol" ] || corpus_sucio=$(git -C "$corpus" status --porcelain --untracked-files=normal -- . 2>&1)
{
	echo "# corpus $corpus${corpus_arbol:+, tree $corpus_arbol}${corpus_rev:+ (last changed $corpus_rev)}${corpus_sucio:+, with uncommitted changes}"
	echo "# binary built from $rama @ $sha, run by the trusted orq (orq sandbox corpus), each call in its own box"
} > "$out/corpus.txt"
filas=()
cabecera=0
while IFS= read -r linea || [ -n "$linea" ]; do
	case "$linea" in '' | '#'*) continue ;; esac
	if [ $cabecera -eq 0 ]; then cabecera=1; continue; fi
	filas+=("$linea")
done < "$corpus/corpus.tsv"
# The trusted orq runs the cases (each call of the delivery's binary in its own box) and writes the
# results itself, in a folder no box mounts. Its exit counts; a case with no row, or with two, fails.
corrida=99
mkdir -p "$tmp/corpus-res"
if [ -x "$orq" ] && [ ! -L "$orq" ]; then
	"$orqv" sandbox corpus --bin "$orq" --corpus "$corpus" --out "$tmp/corpus-res/res.tsv" > "$tmp/corpus-err.txt" 2>&1 < /dev/null
	corrida=$?
fi
declare -A res=() dup=()
if [ $corrida -eq 0 ] && [ -f "$tmp/corpus-res/res.tsv" ]; then
	while IFS=$'\t' read -r f c r k flag vis; do
		[[ -n "$f" && "$c" =~ ^[0-9]+$ && "$r" =~ ^[0-9]+$ && "$k" =~ ^[0-9]+$ ]] || continue
		[ -z "${res[$f]:-}" ] || dup[$f]=1
		res[$f]="$c $r $k $flag $vis"
	done < "$tmp/corpus-res/res.tsv"
fi
for linea in "${filas[@]}"; do
	IFS=$'\t' read -r f want_c want_r want_flag want_show <<< "$linea"
	casos=$((casos + 1))
	malo=""
	if [ ! -x "$orq" ]; then
		malo="no binary (the build failed)"
	elif [ $corrida -ne 0 ]; then
		malo="the corpus runner (trusted orq sandbox corpus) exited $corrida: $(head -c 300 "$tmp/corpus-err.txt" 2>/dev/null | limpio | tr '\n' ' ')"
	elif [ -n "${dup[$f]:-}" ]; then
		malo="two result rows for this case"
	elif [ -z "${res[$f]:-}" ]; then
		malo="no result row for this case"
	else
		read -r c r k flag vis <<< "${res[$f]}"
		[ "$c" = "$want_c" ] || malo="$malo; check: exit $c, want $want_c"
		[ "$r" = "$want_r" ] || malo="$malo; check --ready: exit $r, want $want_r"
		if [ "$want_flag" = "-" ]; then
			[ "$k" -eq 1 ] || malo="$malo; canvas: exit $k, want 1 (no page)"
		elif [ "$k" -ne 0 ]; then
			malo="$malo; canvas: exit $k, want 0"
		else
			[ "$flag" = "$want_flag" ] || malo="$malo; canvas_flag: $flag, want $want_flag"
			if [ "$want_show" != "-" ] && [ "$vis" != yes ]; then
				malo="$malo; must_show: \"$want_show\" is not on the page"
			fi
		fi
		malo=${malo#; }
	fi
	if [ -z "$malo" ]; then
		bien=$((bien + 1))
		echo "ok   $f" >> "$out/corpus.txt"
	else
		mal=$((mal + 1))
		echo "FAIL $f: $malo" >> "$out/corpus.txt"
	fi
done
echo "$casos case(s): $bien passed, $mal failed" >> "$out/corpus.txt"
corpus_rc=0
[ $mal -eq 0 ] && [ $casos -gt 0 ] && [ $corrida -eq 0 ] || corpus_rc=1

# The delivery's own copy of the corpus, which TestCorpus runs inside go test, and what the delivery
# changed in it against its base: a weakened expectation there must be visible in the receipt. Read
# from the verifier's repo; the base from the trusted repo.
cdir=harness/testdata/corpus
entrega_arbol=$(G -C "$tmp/repo" rev-parse -q --verify "$sha:$cdir" 2>/dev/null) || entrega_arbol=""
if [ -z "$bsha" ]; then
	echo "base $base not found in the trusted repo $repo" > "$tmp/cambios.txt"
	cambios_rc=1 filas_rc=1
else
	G -C "$tmp/repo" diff --no-ext-diff --no-textconv --no-renames --name-status "$bsha...$sha" -- "$cdir" > "$tmp/cambios.txt" 2>&1
	cambios_rc=$?
	G -C "$tmp/repo" diff --no-ext-diff --no-textconv --no-color -U0 "$bsha...$sha" -- "$cdir/corpus.tsv" > "$tmp/filas.txt" 2>&1
	filas_rc=$?
fi
cambios_archivos="" cambios_filas=""
if [ $cambios_rc -eq 0 ] && [ $filas_rc -eq 0 ]; then
	cambios_archivos=$(sed 's/\t/ /' "$tmp/cambios.txt")
	cambios_filas=$(grep -E '^[-+]' "$tmp/filas.txt" | grep -vE '^(\+\+\+|---) ')
	{
		echo "# corpus files and corpus.tsv rows changed by $rama @ $sha against $base (git diff $base...HEAD -- $cdir)"
		echo "## files"
		printf '%s\n' "${cambios_archivos:-(none)}"
		echo "## rows"
		printf '%s\n' "${cambios_filas:-(none)}"
	} > "$out/corpus-cambios.txt"
fi
n_archivos=0 n_filas=0
[ -z "$cambios_archivos" ] || n_archivos=$(printf '%s\n' "$cambios_archivos" | wc -l)
[ -z "$cambios_filas" ] || n_filas=$(printf '%s\n' "$cambios_filas" | wc -l)

# 3. The canvas of the example ticket: the delivery's binary writes the page in a box; Chromium renders
# a copy of it at 1280 and 390 px in another box, with no network.
render_rc=0 render_nota=""
if [ -z "$ticket" ]; then
	ticket=harness/internal/cli/testdata/ticket-ejemplo-es.md
	G -C "$tmp/repo" cat-file -e "$sha:$ticket" 2>/dev/null || ticket=harness/internal/cli/testdata/ticket-ejemplo.md
fi
chrome=${VERIFICAR_CHROME:-}
if [ -z "$chrome" ]; then
	for c in "$HOME"/.cache/ms-playwright/chromium_headless_shell-*/*/chrome-headless-shell; do
		[ -x "$c" ] && chrome=$c # the glob sorts by build number; the last one wins
	done
fi
if [ ! -x "$orq" ]; then
	render_rc=1 render_nota="no binary (the build failed)"
elif ! G -C "$tmp/repo" cat-file -e "$sha:$ticket" 2>/dev/null; then
	render_rc=1 render_nota="no ticket $ticket at $corto"
else
	# A copy under its own name: the page shows the path it was given, and a temp path means nothing.
	nombre=$(basename "$ticket")
	epoca=$(G -C "$tmp/repo" log -1 --format=%ct "$sha")
	guion_lienzo='cp "$1/$2" "$4/$3" || exit 3
cd "$4" && exec "$5" ticket canvas "$3" -o "$4/canvas.html"'
	caja --ro "${copias[3]}" --ro "$tmp/bin" --rw "$tmp/lienzo" --cwd "$tmp/lienzo" -- \
		env LANG=C.UTF-8 SOURCE_DATE_EPOCH="$epoca" ORQ_STATE="$tmp/lienzo/.estado" ORQ_LIMITS="$tmp/lienzo/.limits.json" ORQ_CONFIG="$tmp/lienzo/.config.json" ORQ_SIN_DOC=1 \
		sh -c "$guion_lienzo" sh "${copias[3]}" "$ticket" "$nombre" "$tmp/lienzo" "$orq" > "$tmp/canvas.txt" 2>&1 < /dev/null
	k=$?
	if [ $k -ne 0 ]; then
		render_rc=1 render_nota="orq ticket canvas $ticket: exit $k: $(head -c 300 "$tmp/canvas.txt" | limpio)"
	elif ! leer "$tmp/lienzo/canvas.html" 20971520 > "$tmp/pagina/canvas.html"; then
		render_rc=1 render_nota="orq ticket canvas $ticket left no regular canvas.html"
	else
		cp "$tmp/pagina/canvas.html" "$out/canvas.html"
		if [ -z "$chrome" ] || [ ! -x "$chrome" ]; then
			render_rc=1 render_nota="no headless Chromium (~/.cache/ms-playwright/chromium_headless_shell-*/*/chrome-headless-shell)"
		else
			chrome=$(readlink -f "$chrome")
			for tam in 1280,2600 390,4200; do
				w=${tam%,*}
				png="$tmp/png/canvas-$w.png"
				timeout 90 "$orqv" sandbox exec --ro "$(dirname "$chrome")" --ro "$tmp/pagina" --rw "$tmp/png" --cwd "$tmp/png" -- \
					"$chrome" --no-sandbox --headless --hide-scrollbars --disable-gpu \
					--screenshot="$png" --window-size="$tam" "file://$tmp/pagina/canvas.html" > "$tmp/chrome-$w.txt" 2>&1 < /dev/null
				rc=$?
				if [ $rc -eq 0 ] && leer "$png" 104857600 > "$out/canvas-$w.png" && [ -s "$out/canvas-$w.png" ]; then
					:
				else
					rm -f "$out/canvas-$w.png"
					render_rc=1 render_nota="$render_nota chromium $w px: exit $rc, $( [ -f "$png" ] && echo png written || echo no png);"
				fi
			done
		fi
	fi
fi

# 4. The receipt.
total=0
for rc in $arbol $quieto $clon $vet $test $build $corpus_rc $render_rc; do [ "$rc" -eq 0 ] || total=1; done
veredicto=PASS
[ $total -eq 0 ] || veredicto=FAIL
marca() { if [ "$1" -eq 0 ]; then echo pass; else echo "**FAIL**"; fi; }

if [ -n "$bsha" ]; then
	commits=$(G -C "$tmp/repo" log --format='- `%h` %s' "$bsha..$sha" 2>&1)
else
	commits="(base $base not found in $repo; last 5 commits)
$(G -C "$tmp/repo" log -5 --format='- `%h` %s' "$sha")"
fi
commits=$(printf '%s\n' "$commits" | limpio)
[ -n "$commits" ] || commits="(none: HEAD is in $base)"
{
	echo "# Verification receipt: $rama @ $corto"
	echo
	echo "**Verdict: $veredicto** · $(date '+%Y-%m-%d %H:%M %Z') · \`scripts/verificar-entrega.sh\` (mechanical checks only; the judgement is Atena's)"
	echo
	echo "| Item | Value |"
	echo "|---|---|"
	echo "| Branch | \`$rama\` |"
	echo "| HEAD | \`$sha\` |"
	echo "| Worktree | \`$wt\` |"
	echo "| Tree | $( [ $arbol -eq 0 ] && echo clean || echo '**not clean**: uncommitted changes are not verified' ) |"
	echo "| Evidence | \`$out\` |"
	echo
	echo "## Commits ($base..HEAD)"
	echo "$commits"
	echo
	echo "## Checks"
	echo "| Step | Result | Detail |"
	echo "|---|---|---|"
	echo "| Clean tree | $(marca $arbol) | $( if [ $arbol -eq 0 ]; then echo 'nothing uncommitted'; elif [ "$status_rc" != 0 ]; then echo "the verifier's git status in the box: exit ${status_rc:-none}"; else printf '%s' "$sucio" | head -5 | tr '\n' ' '; fi ) |"
	echo "| Clone's git quiet | $(marca $quieto) | $( [ $quieto -eq 0 ] && echo 'git status wrote nothing to stderr in the box' || { printf 'the clone'"'"'s git wrote to stderr in the box (its config may run commands: fsmonitor, hooks): '; printf '%s' "$ruido" | head -4 | tr '\n' ' ' | tr '|' '/' | head -c 600; } ) |"
	echo "| Delivery taken as data | $(marca $clon) | \`git bundle\` of HEAD made in a box (clone read-only, no network), verified and fetched with fsck into a fresh repo; checkout $corto |"
	echo "| go vet ./... | $(marca $vet) | go vet: exit $vet |"
	echo "| go test -count=1 ./... | $(marca $test) | go test: exit $test · packages: $pk_ok ok, $pk_fail failed, $pk_sin with no test files · $n_fallidos failed test(s) |"
	echo "| go build ./cmd/orq | $(marca $build) | go build: exit $build |"
	echo "| Corpus | $(marca $corpus_rc) | $casos case(s): $bien passed, $mal failed |"
	echo "| Canvas renders | $(marca $render_rc) | \`$ticket\` at 1280 and 390 px${render_nota:+: $render_nota} |"
	echo
	echo "## Regression corpus"
	echo "A regression corpus, not the independent examiner of O3 and S2: the builder can read it."
	if [ -n "$corpus_arbol" ]; then
		echo "- Ran by this script: \`$corpus\`, tree \`$corpus_arbol\` (its repository at \`$corpus_head\`${corpus_rev:+; last changed $corpus_rev})."
		[ -z "$corpus_sucio" ] || echo "  **Uncommitted changes in that folder: the tree hash does not name what ran.**"
	else
		echo "- Ran by this script: \`$corpus\`, **not in a git repository: no revision to name.**"
	fi
	if [ -z "$entrega_arbol" ]; then
		echo "- The delivery's own copy, run by \`TestCorpus\` inside go test: **no \`$cdir\` at $corto.**"
	elif [ "$entrega_arbol" = "$corpus_arbol" ]; then
		echo "- The delivery's own copy, run by \`TestCorpus\` inside go test: tree \`$entrega_arbol\` at $corto, the same tree as the corpus this script ran."
	else
		echo "- The delivery's own copy, run by \`TestCorpus\` inside go test: tree \`$entrega_arbol\` at $corto, **a different tree from the corpus this script ran.**"
	fi
	echo
	echo "Changed by the delivery (\`git diff $base...HEAD -- $cdir\`):"
	if [ $cambios_rc -ne 0 ] || [ $filas_rc -ne 0 ]; then
		echo "**not listed: the diff against \`$base\` failed** ($(head -c 200 "$tmp/cambios.txt" "$tmp/filas.txt" 2>/dev/null | tr '\n' ' '))"
	elif [ $n_archivos -eq 0 ]; then
		echo "The delivery changed nothing in the corpus."
	else
		echo "$n_archivos file(s); $n_filas row line(s) of corpus.tsv added (+) or removed (-). All of them in \`corpus-cambios.txt\`."
		printf '%s\n' "$cambios_archivos" | head -40 | sed 's/^\(.*\)$/- `\1`/'
		[ $n_archivos -le 40 ] || echo "- ... and $((n_archivos - 40)) more"
		if [ $n_filas -gt 0 ]; then
			echo
			echo '```diff'
			printf '%s\n' "$cambios_filas" | head -60
			[ $n_filas -le 60 ] || echo "# ... and $((n_filas - 60)) more"
			echo '```'
		fi
	fi
	if [ -n "$fallidos" ]; then
		echo
		echo "## Failed tests"
		printf '%s\n' "$fallidos" | head -20 | sed 's/^[[:space:]]*/- /'
	fi
	if [ $mal -gt 0 ]; then
		echo
		echo "## Failed corpus cases"
		grep '^FAIL ' "$out/corpus.txt" | head -30 | sed 's/^FAIL /- /'
	fi
	echo
	echo "## Files"
	echo "- \`tests.txt\`: go vet, go test and go build output, with each exit code"
	echo "- \`corpus.txt\`: one line per case"
	[ -f "$out/corpus-cambios.txt" ] && echo "- \`corpus-cambios.txt\`: every corpus file and corpus.tsv row the delivery changed"
	[ -f "$out/canvas.html" ] && echo "- \`canvas.html\`: the page of \`$ticket\`"
	[ -s "$out/canvas-1280.png" ] && echo "- \`canvas-1280.png\`, \`canvas-390.png\`: the renders (look at them: a render is not a design review)"
	echo
	echo "Not verified here: the design, the product value and anything the corpus does not cover."
} > "$out/recibo.md"

echo "verificar-entrega: $veredicto · $out/recibo.md"

# 5. Atena: the receipt in the channel always; the ping only when everything passed.
if [ $atena -eq 1 ]; then
	canal=${VERIFICAR_CANAL:-$HOME/cthulhu-evidence/cthulhu/canal}
	mkdir -p "$canal"
	msg="$canal/$(date +%Y%m%d-%H%M)-orq-verificacion-$rama_arch.md"
	cp "$out/recibo.md" "$msg"
	cp_rc=$?
	if [ $cp_rc -ne 0 ]; then
		echo "verificar-entrega: could not write $msg" >&2
		total=1
	elif [ $total -eq 0 ]; then
		herdr agent prompt "${VERIFICAR_PANE:-w47:p6C}" "[orq] nuevo mensaje en canal: $(basename "$msg")" > "$tmp/ping.txt" 2>&1 < /dev/null
		ping=$?
		if [ $ping -ne 0 ]; then
			echo "verificar-entrega: the receipt is in $msg but the ping failed (exit $ping): $(cat "$tmp/ping.txt")" >&2
			total=1
		else
			echo "verificar-entrega: Atena pinged · $msg"
		fi
	else
		echo "verificar-entrega: receipt in $msg; no ping (something failed)"
	fi
fi
exit $total
