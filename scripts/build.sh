#!/usr/bin/env bash
# Baut Player.exe und Builder.exe für Windows (64 Bit) in den Ordner dist/, dazu den lokalen Proxy für Windows und Linux.
# Läuft unter Linux, macOS und Windows (Git Bash) und braucht nur Go, keinen C-Compiler.
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
OUT="${OUT:-dist}"
mkdir -p "$OUT"
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0

# -H=windowsgui: kein Konsolenfenster für das Menü. -s -w: kleinere Datei.
go build -trimpath -ldflags "-H=windowsgui -s -w -X main.version=$VERSION" -o "$OUT/Player.exe" ./src/Player
go build -trimpath -ldflags "-s -w" -o "$OUT/Builder.exe" ./src/Builder

# Lokaler Proxy (src/Proxy): mit Konsolenfenster, das das Log zeigt. Linux-Fassung plus Startskript.
go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$OUT/DiscMenu-Proxy.exe" ./src/Proxy
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$OUT/discmenu-proxy" ./src/Proxy
cp src/Proxy/start-proxy.sh "$OUT/"
chmod +x "$OUT/discmenu-proxy" "$OUT/start-proxy.sh"

cp schema/menu.schema.json "$OUT/"
mkdir -p "$OUT/examples"
cp -r examples/menu.example.json examples/assets "$OUT/examples/"
ls -la "$OUT"
echo "Fertig. Player.exe und Builder.exe müssen im selben Ordner liegen. DiscMenu-Proxy.exe bzw. discmenu-proxy + start-proxy.sh sind der lokale Proxy."
