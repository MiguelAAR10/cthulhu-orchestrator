#!/usr/bin/env bash
# Acceptance block of ticket 08 (tickets/08-ci-fixtures-no-race.md), D0–D6 verbatim.
# Run with bash from the repository root on the PR commit: B=<base commit> bash validacion/fixtures-no-race.sh
# Needs Git 2.47 or newer first in PATH. Every printed value must equal its `esperado:` value.

# D0 · the block only means something where Git detaches its automatic maintenance (2.47 or newer; the CI runner has 2.56.1)   esperado: 1
export LC_ALL=C.UTF-8; R=$PWD; B=${B:-8f73c19}; F=$(mktemp -d); T=TestNingunProcesoGitSobreviveALaLlamada
git --version | awk '{split($3,v,"."); print (v[1]>2 || (v[1]==2 && v[2]>=47)) ? 1 : 0}'
run() { (cd "$1/harness" && shift && go test -race "$@") > "$F/out" 2>&1; echo $?; }; n() { grep -c -- "$1" "$F/out"; }

# D1 · red first: the new test on the base's `gitx.go` fails for the real behaviour, a Git process that ends after the call returned   esperado: 1 1
git worktree add -q --detach "$F/rojo" HEAD; git -C "$F/rojo" checkout -q "$B" -- harness/internal/gitx/gitx.go
run "$F/rojo" ./internal/gitx -run "$T" -count=1; n 'after the call that started it returned' | awk '{print ($1>0) ? 1 : 0}'
git worktree remove --force "$F/rojo"
# D2 · green: with the fix no Git process outlives the gitx call, 20 times in a row   esperado: 0 0
run "$R" ./internal/gitx -run "$T" -count=20; n 'after the call that started it returned'
# D3 · the test that failed in CI, 100 times with the race detector: no cleanup failure   esperado: 0 0
run "$R" ./internal/app -run 'TestFueraDeAlcanceSeAnotaUnaVezPorSlice$' -count=100; n 'TempDir RemoveAll cleanup'
# D4 · the second test that failed in CI, 200 times   esperado: 0 0
run "$R" ./internal/slice -run 'TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos$' -count=200; n 'TempDir RemoveAll cleanup'
# D5 · the three affected packages whole, 3 times   esperado: 0 0
run "$R" ./internal/gitx ./internal/app ./internal/slice -count=3; n 'TempDir RemoveAll cleanup'
# D6 · nothing weakened: files changed outside the zone, tests removed, skips added, `-count` or retry added to the CI recipe   esperado: 0 0 0 0
git diff --name-only "$B" HEAD | grep -cv -e '^harness/internal/gitx/gitx.go$' -e '^harness/internal/gitx/vida_test.go$' -e '^tickets/08-' -e '^validacion/fixtures-no-race.sh$'
git diff "$B" HEAD -- harness | grep -c '^-func Test'; git diff "$B" HEAD -- harness | grep -c -e '^+.*t\.Skip' -e '^+.*SkipNow'; git diff "$B" HEAD -- Makefile .github | grep -c '^[+-][^+-]'
