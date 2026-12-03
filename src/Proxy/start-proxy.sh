#!/usr/bin/env bash
# Startet den lokalen Proxy (discmenu-proxy) unter Linux in einem Terminalfenster.
# Liegt neben der Datei discmenu-proxy (aus dem Release). Aufruf: ./start-proxy.sh [Port]
# Wird das Skript ohne Terminal gestartet (Doppelklick im Dateimanager), öffnet es selbst eins.
cd "$(dirname "$(readlink -f "$0")")" || exit 1
chmod +x ./discmenu-proxy 2>/dev/null

if [ ! -t 1 ]; then
  for term in x-terminal-emulator gnome-terminal konsole xfce4-terminal xterm; do
    if command -v "$term" >/dev/null 2>&1; then
      case "$term" in
        gnome-terminal) exec gnome-terminal -- ./discmenu-proxy "$@" ;;
        *) exec "$term" -e ./discmenu-proxy "$@" ;;
      esac
    fi
  done
fi
exec ./discmenu-proxy "$@"
