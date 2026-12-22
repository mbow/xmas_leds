#!/bin/sh
set -eu
cd "$(dirname "$0")"

if [ "$(uname -sm)" != "Linux x86_64" ]; then
    echo "This build script requires x86-64 Linux." >&2
    exit 1
fi

version=0.45.0
cache="${XDG_CACHE_HOME:-$HOME/.cache}/xmas_leds"
export TINYGOROOT="$cache/tinygo-$version" GOWORK=off
if [ ! -x "$TINYGOROOT/bin/tinygo" ]; then
    mkdir -p "$cache"
    tmp=$(mktemp -d "$cache/download.XXXXXX")
    trap 'rm -rf "$tmp"' EXIT INT TERM
    archive="tinygo$version.linux-amd64.tar.gz"
    curl -fL --proto '=https' --tlsv1.2 --retry 2 "https://github.com/tinygo-org/tinygo/releases/download/v$version/$archive" -o "$tmp/$archive"
    (cd "$tmp" && printf '%s  %s\n' "a8557e525b8b125b02ca52b6ece5ec3bd9bda8e6d9a04321a3b3a9c5c82bc8a8" "$archive" | sha256sum -c -)
    tar -xzf "$tmp/$archive" -C "$tmp"
    mv -T "$tmp/tinygo" "$TINYGOROOT" || [ -x "$TINYGOROOT/bin/tinygo" ]
fi

mkdir -p build
"$TINYGOROOT/bin/tinygo" build \
    -target=pico \
    -scheduler=none \
    -gc=none \
    -size=short \
    -ldflags='-X machine/usb.Manufacturer=Pimoroni -X "machine/usb.Product=Plasma 2040"' \
    -o build/plasma2040.uf2 .
echo "Built build/plasma2040.uf2"
