#!/usr/bin/env bash
# verificar-entrega.sh WORKTREE [--atena] [--base REF] [--ticket PATH]
#
# The Orchestrator's mechanical checks of a delivery's HEAD, the same way every time, with the regression
# corpus. Not the independent examiner of O3 and S2: the builder can read the corpus.
#   1. go vet and go test -count=1 ./... in a clean clone of HEAD          -> tests.txt
#   2. builds orq from that commit
#   3. runs the regression corpus (harness/testdata/corpus next to this script) -> corpus.txt
#   4. renders the canvas of the example ticket at 1280 and 390 px          -> canvas-1280.png, canvas-390.png
#   5. writes the receipt, naming the corpus tree it ran and the corpus rows the delivery changed -> recibo.md
# Everything goes to ~/cthulhu-evidence/verificaciones/<date>-<branch>-<short sha>/.
# --atena also copies the receipt to the channel and, only if everything passed, pings Atena.
# Exit 0 everything passed · 1 something failed (the receipt says what) · 2 a wrong call.
# Atena's judgement is not here: this only runs the mechanical checks.
#
# Environment (tests and overrides): VERIFICAR_SALIDA (output root), VERIFICAR_CANAL (channel folder),
# VERIFICAR_CORPUS (corpus folder), VERIFICAR_CHROME (headless Chromium), VERIFICAR_PANE (Atena's pane).
#
# Every exit code is taken from the command itself, never from a pipeline: `cmd > file 2>&1; rc=$?`.

set -u

uso() {
	echo "usage: verificar-entrega.sh WORKTREE [--atena] [--base REF] [--ticket PATH]" >&2
	echo "       WORKTREE is a git checkout; PATH is relative to it (default: the Spanish example ticket)" >&2
	exit 2
}

aqui=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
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
wt=$(cd "$wt" && pwd)
top=$(git -C "$wt" rev-parse --show-toplevel 2>/dev/null) || { echo "verificar-entrega: $wt is not a git checkout" >&2; exit 2; }
sha=$(git -C "$wt" rev-parse HEAD 2>/dev/null) || { echo "verificar-entrega: $wt has no commit" >&2; exit 2; }
corto=$(git -C "$wt" rev-parse --short=7 HEAD)
rama=$(git -C "$wt" symbolic-ref --short -q HEAD) || rama="detached"
rama_arch=${rama//\//-}

corpus=${VERIFICAR_CORPUS:-$aqui/../harness/testdata/corpus}
[ -f "$corpus/corpus.tsv" ] || { echo "verificar-entrega: no corpus.tsv in $corpus" >&2; exit 2; }
corpus=$(cd "$corpus" && pwd)

raiz=${VERIFICAR_SALIDA:-$HOME/cthulhu-evidence/verificaciones}
out="$raiz/$(date +%F)-$rama_arch-$corto"
n=2
while [ -e "$out" ]; do out="$raiz/$(date +%F)-$rama_arch-$corto-$n"; n=$((n + 1)); done
mkdir -p "$out" || exit 2

tmp=$(mktemp -d "${TMPDIR:-/tmp}/verificar.XXXXXX") || exit 2
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/state" "$tmp/wt" "$tmp/bin" "$tmp/run"
# The same isolation as `make ci`: nothing reads or writes the installed orq, its state or the
# user's config. ORQ_CONFIG names a file that does not exist, so the Owner is the default.
export ORQ_STATE="$tmp/state" ORQ_LIMITS="$tmp/limits.json" ORQ_WORKTREES="$tmp/wt" ORQ_CONFIG="$tmp/config.json" ORQ_SIN_DOC=1
unset ORQ_ROOT ORQ_ROL

echo "verificar-entrega: $rama $corto -> $out"

# 0. The tree. A dirty tree is a failure: the receipt is for HEAD, and uncommitted work is not in it.
sucio=$(git -C "$wt" status --porcelain --untracked-files=normal 2>&1)
arbol=0
[ -z "$sucio" ] || arbol=1

# 1. A clean clone at HEAD: what is verified is exactly the commit, not the working files.
git clone -q --shared --no-checkout "$top" "$tmp/src" > "$tmp/clone.txt" 2>&1
clon=$?
if [ $clon -eq 0 ]; then
	git -C "$tmp/src" checkout -q --detach "$sha" >> "$tmp/clone.txt" 2>&1
	clon=$?
fi

vet=99 test=99 build=99
{
	echo "# tests for $rama @ $sha"
	echo "# $(date -Iseconds) · $(go version 2>&1)"
	echo "# in a clean clone of HEAD; ORQ_STATE, ORQ_LIMITS, ORQ_WORKTREES and ORQ_CONFIG under a temp dir"
} > "$out/tests.txt"
if [ $clon -ne 0 ]; then
	echo "clone at $sha failed:" >> "$out/tests.txt"
	cat "$tmp/clone.txt" >> "$out/tests.txt"
else
	echo "== go vet ./..." >> "$out/tests.txt"
	(cd "$tmp/src/harness" && go vet ./...) >> "$out/tests.txt" 2>&1
	vet=$?
	echo "== go test -count=1 ./..." >> "$out/tests.txt"
	(cd "$tmp/src/harness" && go test -count=1 ./...) >> "$out/tests.txt" 2>&1
	test=$?
	# 2. The binary of that commit.
	echo "== go build ./cmd/orq" >> "$out/tests.txt"
	(cd "$tmp/src/harness" && go build -o "$tmp/bin/orq" ./cmd/orq) >> "$out/tests.txt" 2>&1
	build=$?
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

# 3. The corpus, run with the delivery's binary from a folder outside any repository.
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
	echo "# binary built from $rama @ $sha"
} > "$out/corpus.txt"
cabecera=0
while IFS= read -r linea || [ -n "$linea" ]; do
	case "$linea" in '' | '#'*) continue ;; esac
	if [ $cabecera -eq 0 ]; then cabecera=1; continue; fi
	IFS=$'\t' read -r f want_c want_r want_flag want_show <<< "$linea"
	casos=$((casos + 1))
	malo=""
	if [ ! -x "$orq" ]; then
		malo="no binary (the build failed)"
	else
		t="$corpus/$f"
		(cd "$tmp/run" && "$orq" ticket check "$t") > "$tmp/c.txt" 2>&1 < /dev/null
		c=$?
		(cd "$tmp/run" && "$orq" ticket check --ready "$t") > "$tmp/r.txt" 2>&1 < /dev/null
		r=$?
		rm -f "$tmp/p.html"
		(cd "$tmp/run" && "$orq" ticket canvas "$t" -o "$tmp/p.html") > "$tmp/k.txt" 2>&1 < /dev/null
		k=$?
		[ "$c" = "$want_c" ] || malo="$malo; check: exit $c, want $want_c"
		[ "$r" = "$want_r" ] || malo="$malo; check --ready: exit $r, want $want_r"
		if [ "$want_flag" = "-" ]; then
			[ $k -eq 1 ] || malo="$malo; canvas: exit $k, want 1 (no page)"
		elif [ $k -ne 0 ]; then
			malo="$malo; canvas: exit $k, want 0"
		else
			if grep -qF '<div class="suelto">' "$tmp/p.html"; then flag=yes; else flag=no; fi
			[ "$flag" = "$want_flag" ] || malo="$malo; canvas_flag: $flag, want $want_flag"
			if [ "$want_show" != "-" ] && ! grep -qF -- "$want_show" "$tmp/p.html"; then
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
done < "$corpus/corpus.tsv"
echo "$casos case(s): $bien passed, $mal failed" >> "$out/corpus.txt"
corpus_rc=0
[ $mal -eq 0 ] && [ $casos -gt 0 ] || corpus_rc=1

# The delivery's own copy of the corpus, which TestCorpus runs inside go test, and what the delivery
# changed in it against its base: a weakened expectation there must be visible in the receipt.
cdir=harness/testdata/corpus
entrega_arbol=$(git -C "$wt" rev-parse "$sha:$cdir" 2>/dev/null) || entrega_arbol=""
git -C "$wt" diff --no-renames --name-status "$base...$sha" -- "$cdir" > "$tmp/cambios.txt" 2>&1
cambios_rc=$?
git -C "$wt" diff --no-color -U0 "$base...$sha" -- "$cdir/corpus.tsv" > "$tmp/filas.txt" 2>&1
filas_rc=$?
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

# 4. The canvas of the example ticket, rendered at 1280 and 390 px by headless Chromium.
render_rc=0 render_nota=""
if [ -z "$ticket" ]; then
	ticket=harness/internal/cli/testdata/ticket-ejemplo-es.md
	[ -f "$tmp/src/$ticket" ] || ticket=harness/internal/cli/testdata/ticket-ejemplo.md
fi
chrome=${VERIFICAR_CHROME:-}
if [ -z "$chrome" ]; then
	for c in "$HOME"/.cache/ms-playwright/chromium_headless_shell-*/*/chrome-headless-shell; do
		[ -x "$c" ] && chrome=$c # the glob sorts by build number; the last one wins
	done
fi
if [ ! -x "$orq" ]; then
	render_rc=1 render_nota="no binary (the build failed)"
elif [ ! -f "$tmp/src/$ticket" ]; then
	render_rc=1 render_nota="no ticket $ticket at $corto"
else
	# A copy under its own name: the page shows the path it was given, and a temp path means nothing.
	nombre=$(basename "$ticket")
	cp "$tmp/src/$ticket" "$tmp/run/$nombre"
	(cd "$tmp/run" && SOURCE_DATE_EPOCH=$(git -C "$tmp/src" log -1 --format=%ct) "$orq" ticket canvas "$nombre" -o "$out/canvas.html") > "$tmp/canvas.txt" 2>&1 < /dev/null
	k=$?
	if [ $k -ne 0 ]; then
		render_rc=1 render_nota="orq ticket canvas $ticket: exit $k: $(head -c 300 "$tmp/canvas.txt")"
	elif [ -z "$chrome" ] || [ ! -x "$chrome" ]; then
		render_rc=1 render_nota="no headless Chromium (~/.cache/ms-playwright/chromium_headless_shell-*/*/chrome-headless-shell)"
	else
		for tam in 1280,2600 390,4200; do
			w=${tam%,*}
			png="$out/canvas-$w.png"
			timeout 90 "$chrome" --no-sandbox --headless --hide-scrollbars --disable-gpu \
				--screenshot="$png" --window-size="$tam" "file://$out/canvas.html" > "$tmp/chrome-$w.txt" 2>&1 < /dev/null
			rc=$?
			if [ $rc -ne 0 ] || [ ! -s "$png" ]; then
				render_rc=1 render_nota="$render_nota chromium $w px: exit $rc, $( [ -s "$png" ] && echo png written || echo no png);"
			fi
		done
	fi
fi

# 5. The receipt.
total=0
for rc in $arbol $clon $vet $test $build $corpus_rc $render_rc; do [ "$rc" -eq 0 ] || total=1; done
veredicto=PASS
[ $total -eq 0 ] || veredicto=FAIL
marca() { if [ "$1" -eq 0 ]; then echo pass; else echo "**FAIL**"; fi; }

commits=$(git -C "$wt" log --format='- `%h` %s' "$base..$sha" 2>/dev/null) || commits="(base $base not found; last 5 commits)
$(git -C "$wt" log -5 --format='- `%h` %s' "$sha")"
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
	echo "| Clean tree | $(marca $arbol) | $( [ $arbol -eq 0 ] && echo 'nothing uncommitted' || printf '%s' "$sucio" | head -5 | tr '\n' ' ' ) |"
	echo "| Clone at HEAD | $(marca $clon) | \`git clone --shared\` + checkout $corto |"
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

# 6. Atena: the receipt in the channel always; the ping only when everything passed.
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
