#!/usr/bin/env bash
# Exercise the real CLI, admission, journal, process cleanup and linked Git branches.
set -euo pipefail
bin=$(realpath "$1")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export ORQ_NOMBRE=orq2 ORQ_ROL="" ORQ_ROOT="$tmp/project" CTHULHU_ESTADO="$tmp/life"
export ORQ_CONFIG="$tmp/config" ORQ_LIMITS="$tmp/limits" ORQ_STATE="$tmp/state"
mkdir -p "$ORQ_ROOT/tickets" "$ORQ_STATE" "$tmp/scratch"
echo '{"owner":"Miguel","recursos":{"ram_por_agente_gb":0.01,"reserva_ram_gb":0,"cpu_por_agente":0.01,"reserva_cpus":0,"carga_max":100000}}' > "$ORQ_CONFIG"
echo '{"min_free_gb":{"/":1},"max_workers":8,"scratch":{"paths":["'"$tmp"'/scratch"],"quota_gb":1,"critical_free_gb":1},"state_max_age_hours":24,"protected":["tests/"]}' > "$ORQ_LIMITS"
cp tickets/01-*.md "$ORQ_ROOT/tickets/"
cd "$ORQ_ROOT"
git init -q
git config user.name fixture
git config user.email fixture@example.invalid
git add tickets
git commit -qm fixture
base=$(git rev-parse HEAD)
rev=$(sed -n 's/^Approved revision: //p' tickets/01-*.md)
git worktree add -q -b candidate "$tmp/wt"
git worktree add -q -b peer "$tmp/peer"
cat > "$tmp/build" <<'SH'
set -eu
echo built >> "$ORQ_STATE/count"
echo ready > result
git add result
git commit -qm result
touch "$ORQ_STATE/HALT"
SH
cat > "$tmp/job" <<JSON
[{"ticket":"01","attempt":1,"revision":"$rev","base":"$base","provider":"codex","worktree":"$tmp/wt","branch":"candidate","log":"$tmp/log","build":["sh","$tmp/build"],"check":["grep","ready","result"],"heavy":"test"}]
JSON
drive(){ "$bin" workflow drive < "$1"; }
# No automatic authorization, even for a job whose command is present.
sed 's/"01"/"09"/' "$tmp/job" > "$tmp/unapproved"
if drive "$tmp/unapproved"; then exit 1; fi
test ! -f "$ORQ_STATE/count"
drive "$tmp/job" > "$tmp/one" 2>&1 & a=$!
drive "$tmp/job" > "$tmp/two" 2>&1 & b=$!
if wait "$a" || wait "$b"; then exit 1; fi
cat "$tmp/one" "$tmp/two"
test "$(wc -l < "$ORQ_STATE/count")" = 1
test -e "$ORQ_STATE/HALT"
rm "$ORQ_STATE/HALT"
drive "$tmp/job" > "$tmp/resumed"
grep 'verified' "$tmp/resumed"
drive "$tmp/job" | grep 'exam historical'
test "$("$bin" run list | wc -l)" = 2
# A refused build must not starve an independent check.
cat > "$tmp/mixed" <<JSON
[$(sed 's/^\[//;s/\]$//' "$tmp/unapproved"),
{"ticket":"00","attempt":1,"base":"$base","provider":"codex","worktree":"$tmp/peer","branch":"peer","log":"$tmp/log","check":["git","status","--porcelain"],"heavy":"test"}]
JSON
if drive "$tmp/mixed" > "$tmp/report"; then exit 1; fi
grep "00 verified $base" "$tmp/report"
test "$(wc -l < "$ORQ_STATE/count")" = 1
echo 'workflow drive OK'
