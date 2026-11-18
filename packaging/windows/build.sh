#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
WINDOWS_DIR="$ROOT/packaging/windows"
DIST_DIR="$ROOT/dist/windows-x64"
TRAY_RESOURCE="$ROOT/cmd/pips-tray/pips_windows.syso"
CORE_RESOURCE="$ROOT/cmd/pips/pips_windows.syso"

cleanup() {
  rm -f "$TRAY_RESOURCE" "$CORE_RESOURCE"
}
trap cleanup EXIT INT TERM

mkdir -p "$DIST_DIR"
ffmpeg -hide_banner -loglevel error -i "$ROOT/internal/webui/icon.svg" -vf scale=256:256 "$WINDOWS_DIR/pips.ico" -y
(cd "$WINDOWS_DIR" && x86_64-w64-mingw32-windres -O coff -i pips.rc -o "$TRAY_RESOURCE")
cp "$TRAY_RESOURCE" "$CORE_RESOURCE"

(cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$DIST_DIR/pips.exe" ./cmd/pips)
(cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o "$DIST_DIR/pips-tray.exe" ./cmd/pips-tray)
(cd "$WINDOWS_DIR" && makensis -V2 pips.nsi)
(cd "$ROOT/dist" && sha256sum PIPS-Setup-x64.exe > PIPS-Setup-x64.exe.sha256)
