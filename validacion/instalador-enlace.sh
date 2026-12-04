#!/usr/bin/env bash
# Run from the repository root on the commit to verify. The exam clones HEAD.
results=$(mktemp) || exit 1
cleanup() {
  local result=$?
  rm -f -- "$results" || result=1
  if [ -n "${F:-}" ]; then
    if rm -rf -- "$F"; then
      printf 'PASS fixture-cleanup\n'
    else
      printf 'FAIL fixture-cleanup: could not remove %s\n' "$F" >&2
      result=1
    fi
  fi
  exit "$result"
}
trap cleanup EXIT
failed=0

check() {
  local test=$1 expected=$2 actual=$3
  if [ "$actual" = "$expected" ]; then
    printf 'PASS %s: %s\n' "$test" "$actual"
  else
    printf 'FAIL %s: expected [%s], got [%s]\n' "$test" "$expected" "$actual"
    failed=1
  fi
}

acceptance() {
# D0 · dos checkouts del mismo commit y una carpeta de skills de prueba (nunca la real): una entrada heredada que es un enlace a un checkout de Cthulhu, otra del mismo tipo de nombre que es una carpeta real, una skill de otro proyecto y una segunda carpeta de skills que no es el perfil
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/shadow" "$F/skills/orq-planner" "$F/skills/pr-ventia" "$F/other/skills/orq-atena"
echo real-folder > "$F/skills/orq-planner/SKILL.md"; echo other > "$F/skills/pr-ventia/SKILL.md"; echo other-profile > "$F/other/skills/orq-atena/SKILL.md"
git clone -q "$R" "$F/a"; git clone -q "$R" "$F/b"; C=$(git -C "$F/a" rev-parse HEAD); ln -s "$F/a/skills/cthulhu" "$F/skills/orq-atena"; touch "$F/stamp"
run() { (cd "$F/$1" && PATH="${P:-$F/bin}:$PATH" CLAUDE_SKILLS_DIR="$F/skills" make -s cthulhu BIN="$F/bin" CTHULHU_ARGS="$2") > "$F/out" 2>&1; echo $?; }
link() { readlink "$F/skills/cthulhu" | sed "s|^$F/||"; }; n() { grep -c -- "$1" "$F/out"; }

# D1 · primera instalación desde a: enlaza a, y prueba que `orq2`, la skill y `cthulhu` salen del mismo checkout y commit   esperado: 0 a/skills/cthulhu 1
run a; link; n "^ok   same checkout and commit: $F/a @ $C · orq2 · skill · cthulhu$"
# D2 · instalar desde b no cambia el enlace: lo dice como incoherencia y nombra los dos checkouts   esperado: 2 a/skills/cthulhu 1
run b; link; n "^GAP  skill and binary come from different checkouts: skill $F/a, orq2 $F/b .*--relink"
# D3 · con --relink sí lo cambia, y vuelve a ser coherente      esperado: 0 b/skills/cthulhu 1
run b --relink; link; n "^ok   same checkout and commit: $F/b @ $C"
# D4 · repetir desde el mismo checkout: sin aviso               esperado: 0 b/skills/cthulhu 0
run b; link; n 'relink'
# D5 · enlace roto (su checkout ya no existe): se rehace sin pedir nada   esperado: 0 a/skills/cthulhu
ln -sfn "$F/gone/skills/cthulhu" "$F/skills/cthulhu"; run a; link
# D6 · --relink y --fix-only juntos, en cualquier orden         esperado: 0 b/skills/cthulhu
run b '--fix-only --relink'; link
# D7 · otro `orq2` va primero en el PATH: dice cuál se ejecutaría y cuál acaba de construir, con sus versiones   esperado: 2 1
printf '#!/bin/sh\necho 9.9.9-shadow\n' > "$F/shadow/orq2"; chmod +x "$F/shadow/orq2"
P="$F/shadow:$F/bin" run b; n "^GAP  orq2 first on PATH is $F/shadow/orq2 (9.9.9-shadow), not the one just built: $F/bin/orq2 (.*revision=$C"
# D8 · entradas heredadas junto a /cthulhu: avisa; con --retire-legacy aparta, sin borrarla, solo la que es un enlace a un checkout de Cthulhu; la carpeta real del mismo tipo de nombre, la skill de otro proyecto y la otra carpeta de skills quedan intactas   esperado: 0 1  /  0 0 1 1 1 1 0
run b; n '^warn legacy entry point orq-atena .*--retire-legacy'
run b --retire-legacy; [ -L "$F/skills/.retired/orq-atena" ]; echo $?; ls "$F/skills/orq-planner/SKILL.md" 2>/dev/null | wc -l; n '^warn legacy entry point orq-planner not retired: not a link into a Cthulhu checkout'; ls "$F/skills/pr-ventia/SKILL.md" | wc -l; ls "$F/skills" | grep -c '^cthulhu$'; find "$F/other" -newer "$F/stamp" | wc -l
# D9 · una carpeta real en ese lugar se sigue rechazando (make devuelve 2 si el instalador falla)   esperado: 2 1
rm "$F/skills/cthulhu"; mkdir "$F/skills/cthulhu"; run a; n '^GAP .*is a real folder or file, not a link'
# D10 · otro `cthulhu` va primero en el PATH: también es una incoherencia, con las dos rutas y sus versiones   esperado: 2 1
rmdir "$F/skills/cthulhu"; rm "$F/shadow/orq2"; printf '#!/bin/sh\necho 9.9.9-shadow\n' > "$F/shadow/cthulhu"; chmod +x "$F/shadow/cthulhu"
P="$F/shadow:$F/bin" run b; n "^GAP  cthulhu first on PATH is $F/shadow/cthulhu (9.9.9-shadow), not the one just built: $F/bin/cthulhu (.*revision=$C"
}

# Keep the sealed block above verbatim and assert its output by case.
acceptance > "$results"
mapfile -t output < "$results"
check D1 '0 a/skills/cthulhu 1' "${output[*]:0:3}"
check D2 '2 a/skills/cthulhu 1' "${output[*]:3:3}"
check D3 '0 b/skills/cthulhu 1' "${output[*]:6:3}"
check D4 '0 b/skills/cthulhu 0' "${output[*]:9:3}"
check D5 '0 a/skills/cthulhu' "${output[*]:12:2}"
check D6 '0 b/skills/cthulhu' "${output[*]:14:2}"
check D7 '2 1' "${output[*]:16:2}"
check D8 '0 1 0 0 1 1 1 1 0' "${output[*]:18:9}"
check D9 '2 1' "${output[*]:27:2}"
check D10 '2 1' "${output[*]:29:2}"
check exam-output-lines 31 "${#output[@]}"

# Cover the refusals and flag combinations mentioned outside the sealed block.
ln -s "$F/other/skills/orq-atena" "$F/skills/orq-orchestrator"
ln -s ../b/skills/cthulhu "$F/skills/orquestador-1"
check all-flags 0 "$(run a '--retire-legacy --relink --fix-only')"
check relink-with-all-flags a/skills/cthulhu "$(link)"
check relative-legacy-retired ../b/skills/cthulhu "$(readlink "$F/skills/.retired/orquestador-1")"
check foreign-legacy-preserved "$F/other/skills/orq-atena" "$(readlink "$F/skills/orq-orchestrator")"
check foreign-legacy-warning 1 "$(n '^warn legacy entry point orq-orchestrator not retired: not a link into a Cthulhu checkout$')"
check unknown-option 2 "$(run a '--fix-only --unknown')"
check usage-lists-all-flags 1 "$(grep '^usage:' "$F/out" | grep -F -- '--fix-only' | grep -F -- '--relink' | grep -cF -- '--retire-legacy')"

ln -sfn ../a/skills/cthulhu "$F/skills/cthulhu"
check same-relative-link 0 "$(run a --relink)"
check relative-link-unchanged ../a/skills/cthulhu "$(readlink "$F/skills/cthulhu")"

printf 'local edit\n' >> "$F/a/skills/cthulhu/SKILL.md"
check dirty-checkout 2 "$(run a)"
check dirty-skill-revision 1 "$(n "^GAP .*skill.*$C.*modified=true")"
check dirty-checkout-no-proof 0 "$(n '^ok   same checkout and commit')"
git -C "$F/a" restore -- skills/cthulhu/SKILL.md

check unstamped-binaries 2 "$(GOFLAGS=-buildvcs=false run a)"
check unstamped-orq2-revision 1 "$(n '^GAP .*orq2.*revision=unknown')"
check unstamped-cthulhu-revision 1 "$(n '^GAP .*cthulhu.*revision=unknown')"
check unstamped-binaries-no-proof 0 "$(n '^ok   same checkout and commit')"
check build-writes-stay-in-bin 0 "$(find "$F/a" "$F/b" -name orq2 -type f | wc -l)"

rm -- "$F/skills/cthulhu"
printf 'real-file\n' > "$F/skills/cthulhu"
check real-file-with-all-flags 2 "$(run a '--fix-only --relink --retire-legacy')"
check real-file-gap 1 "$(n '^GAP .*is a real folder or file, not a link')"
check real-file-preserved real-file "$(cat "$F/skills/cthulhu")"

rm -- "$F/skills/cthulhu"
if [ -d "$F/skills/.retired" ]; then
  mv -- "$F/skills/.retired" "$F/retired-before-conflict"
fi
mkdir "$F/other/retired"
ln -s "$F/other/retired" "$F/skills/.retired"
ln -s "$F/a/skills/cthulhu" "$F/skills/orq-atena"
check symlinked-retirement-directory 2 "$(run a --retire-legacy)"
check symlinked-retirement-directory-gap 1 "$(n '^GAP .*\.retired must be a real directory')"
check owned-legacy-preserved "$F/a/skills/cthulhu" "$(readlink "$F/skills/orq-atena")"
check symlinked-retirement-target-untouched 0 "$(find "$F/other/retired" -name orq-atena | wc -l)"

rm -- "$F/skills/.retired"
mkdir "$F/skills/.retired"
ln -s "$F/b/skills/cthulhu" "$F/skills/.retired/orq-atena"
check retirement-collision 2 "$(run a --retire-legacy)"
check retirement-collision-gap 1 "$(n '^GAP .*\.retired/orq-atena already exists')"
check existing-retirement-preserved "$F/b/skills/cthulhu" "$(readlink "$F/skills/.retired/orq-atena")"
check colliding-legacy-preserved "$F/a/skills/cthulhu" "$(readlink "$F/skills/orq-atena")"

exit "$failed"
