#!/usr/bin/env bash
# Builds ../home-garden-site.zip: this folder + downloads stored as *.js (renamed by the page when downloaded).
# Run from anywhere: ./site/build.sh   (needs go, tar, zip, shasum)
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=$(mktemp -d); trap 'rm -rf "$OUT"' EXIT
STAGE=$OUT/stage; mkdir -p "$STAGE/downloads" "$OUT/pkg"
cp -R site/index.html site/assets "$STAGE/"
: > "$STAGE/downloads/SHA256SUMS.js"
build() { # goos goarch ext
  local t=$1-$2 bin=home-garden-api; [ "$1" = windows ] && bin=home-garden-api.exe
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags="-s -w" -o "$OUT/pkg/$bin" ./cmd/api
  if [ "$3" = zip ]; then (cd "$OUT/pkg" && zip -q "$OUT/tmp.zip" "$bin" && mv "$OUT/tmp.zip" "$STAGE/downloads/$t.js")
  else tar czf "$STAGE/downloads/$t.js" -C "$OUT/pkg" "$bin"; fi
  echo "$(shasum -a 256 "$STAGE/downloads/$t.js" | cut -d' ' -f1)  home-garden-api-$t.$3" >> "$STAGE/downloads/SHA256SUMS.js"
}
for p in darwin-arm64 darwin-amd64 linux-amd64 linux-arm64; do build "${p%-*}" "${p#*-}" tar.gz; done
for p in windows-amd64 windows-arm64; do build "${p%-*}" "${p#*-}" zip; done
rm -f home-garden-site.zip
(cd "$STAGE" && zip -qr "$OLDPWD/home-garden-site.zip" index.html assets downloads)
echo "wrote home-garden-site.zip"
