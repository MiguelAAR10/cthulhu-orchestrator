#!/usr/bin/env bash
# Liveness signal (Cthulhu D3): install, uninstall or show the boot hook.
#
#   tools/vida-gancho.sh instalar     build orq into ~/.local/share/cthulhu/bin/orq and add the hook to ~/.zshrc
#   tools/vida-gancho.sh desinstalar  remove the hook block and stop the stall watcher (records are kept)
#   tools/vida-gancho.sh ver          is the hook there, is the watcher running, the last boot report
#
# The hook is one marked block in ~/.zshrc. In every new interactive shell it starts, detached:
#   orq vida arranque         runs once per boot (the boot id is stamped), so the first shell after a
#                             reboot is the one that checks and notifies;
#   orq vida vigilar --cada 5m  one watcher per machine (a lock); the others exit at once.
# Before that, in the shell itself, it prints vida-pendiente.txt if there is one: the line the last
# boot check left while sessions it named are neither recorded again nor closed.
# User-level only: no sudo, no systemd, nothing outside $HOME.
set -euo pipefail

BIN="$HOME/.local/share/cthulhu/bin/orq"
ESTADO="${CTHULHU_ESTADO:-${XDG_STATE_HOME:-$HOME/.local/state}/cthulhu}"
RC="${ZDOTDIR:-$HOME}/.zshrc"
INICIO="# >>> cthulhu vida >>>"
FIN="# <<< cthulhu vida <<<"
AQUI="$(cd "$(dirname "$0")/.." && pwd)" # harness/

bloque() {
	cat <<EOF
$INICIO
# Liveness signal: once per boot, tell the Owner which recorded sessions did not come back;
# then watch for deaths, blocks and stalls every 5 min. While the last boot check names sessions that
# did not come back, print its one line (no fork; nothing when none). Uninstall: harness/tools/vida-gancho.sh desinstalar
if [[ -s "$ESTADO/vida-pendiente.txt" ]]; then print -r -- "\$(<"$ESTADO/vida-pendiente.txt")"; fi
if [[ -x "$BIN" ]]; then
  mkdir -p "$ESTADO"
  env -u ORQ_NOMBRE -u ORQ_ROL setsid -f sh -c '"\$0" vida arranque; exec "\$0" vida vigilar --cada 5m' "$BIN" >>"$ESTADO/vida-gancho.log" 2>&1 </dev/null
fi
$FIN
EOF
}

quitar_bloque() {
	[[ -f "$RC" ]] || return 0
	local tmp
	tmp="$(mktemp)"
	awk -v a="$INICIO" -v b="$FIN" '$0==a{skip=1;next} $0==b{skip=0;next} !skip' "$RC" >"$tmp"
	cat "$tmp" >"$RC" # keeps the file's inode and permissions
	rm -f "$tmp"
}

parar_vigia() {
	pkill -f "^$BIN vida vigilar" 2>/dev/null || true
}

case "${1:-ver}" in
instalar)
	mkdir -p "$(dirname "$BIN")" "$ESTADO"
	(cd "$AQUI" && go build -o "$BIN" ./cmd/orq)
	if [[ -f "$RC" && ! -f "$RC.cthulhu-vida.bak" ]]; then cp -p "$RC" "$RC.cthulhu-vida.bak"; fi
	quitar_bloque
	bloque >>"$RC"
	echo "installed: $BIN ($(cd "$AQUI" && git rev-parse --short HEAD)); hook block in $RC (backup $RC.cthulhu-vida.bak)"
	;;
desinstalar)
	quitar_bloque
	parar_vigia
	echo "uninstalled: hook block removed from $RC; stall watcher stopped."
	echo "kept: $BIN and $ESTADO (records and reports). Remove them by hand if wanted."
	;;
ver)
	if grep -qxF "$INICIO" "$RC" 2>/dev/null; then echo "hook: in $RC"; else echo "hook: not installed"; fi
	if [[ -x "$BIN" ]]; then echo "binary: $BIN"; else echo "binary: missing ($BIN)"; fi
	pgrep -fa "^$BIN vida vigilar" || echo "watcher: not running"
	echo "this boot: $(cat /proc/sys/kernel/random/boot_id); last checked: $(cat "$ESTADO/vida-arranque.id" 2>/dev/null || echo never)"
	;;
*)
	sed -n '2,15p' "$0"
	exit 1
	;;
esac
