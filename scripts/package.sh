#!/bin/sh
# Stage a native build in isolation. Keep the last archive until its replacement passes inspection.
set -eu
os=$(go env GOOS)
arch=$(go env GOARCH)
name="pirate-wars-$os-$arch"
[ "$os" != js ] || name=pirate-wars-web
mkdir -p dist
tmp=$(mktemp -d "$PWD/dist/.package.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
root="$tmp/$name"
mkdir -p "$root" "$tmp/check"

case "$os" in
    darwin)
        app="$root/Pirate Wars.app"
        cfg="$app/Contents/Resources"
        bin="$app/Contents/MacOS/pirate-wars"
        mkdir -p "$cfg" "$app/Contents/MacOS" "$tmp/game.iconset"
        cp scripts/Info.plist "$app/Contents/"
        plutil -lint "$app/Contents/Info.plist"
        for size in 16 32 128 256 512; do
            icon="$tmp/game.iconset/icon_${size}x${size}"
            sips -Z "$size" assets/icon-256.png --out "$icon.png" >/dev/null
            sips -Z "$((size*2))" assets/icon-256.png --out "$icon@2x.png" >/dev/null
        done
        iconutil -c icns "$tmp/game.iconset" -o "$cfg/game.icns"
        ;;
    linux)
        cfg="$root"
        bin="$root/pirate-wars"
        cp assets/icon-256.png "$root/pirate-wars.png"
        ;;
    windows)
        cfg="$root"
        bin="$root/pirate-wars.exe"
        ;;
    js)
        cfg="$root"
        bin="$root/game.wasm"
        ;;
    *) echo "Unsupported package target: $os" >&2; exit 1 ;;
esac

case "$os" in
    windows) go build -trimpath -ldflags "-s -w -H=windowsgui" -o "$bin" . ;;
    js) go build -trimpath -ldflags "-s -w" -o "$bin" . ;;
    *) go build -trimpath -o "$bin" . ;;
esac
# The browser has no files to read. A test keeps its built-in values equal to these.
[ "$os" = js ] || cp sailing.cfg economy.cfg "$cfg/"
cp docs/PLAY.txt "$root/"
licenses="$root/Licenses"
mkdir "$licenses"
cp assets/menu/OFL.txt "$licenses/PirataOne.txt"
goroot=$(go env GOROOT)
# Homebrew installs the Go license one level above libexec.
if [ ! -f "$goroot/LICENSE" ] && [ "${goroot##*/}" = libexec ]; then
    goroot=$(dirname "$goroot")
fi
cp "$goroot/LICENSE" "$licenses/Go.txt"
go list -deps -f '{{if and .Module (not .Module.Main)}}{{.Module.Path}} {{.Module.Dir}}{{end}}' . > "$tmp/deps"
sort -u "$tmp/deps" > "$tmp/modules"
if [ "$os" = js ]; then
    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$root/"
    cp assets/icon-64.png "$root/icon.png"
    build=$(cat "$bin" "$root/wasm_exec.js" | git hash-object --stdin | cut -c1-12)
    size=$(wc -c < "$bin" | tr -d ' ')
    sed -e "s/@BUILD@/$build/g" -e "s/@SIZE@/$size/g" scripts/web/index.html > "$root/index.html"
fi
while read -r module dir; do
    [ -n "$module" ] || continue
    mkdir -p "$licenses/$module"
    cp "$dir"/LICENSE* "$licenses/$module/"
    if [ -f "$dir/NOTICE.md" ]; then
        cp "$dir/NOTICE.md" "$licenses/$module/"
    fi
done < "$tmp/modules"

if [ "$os" = darwin ]; then
    codesign --force --sign - "$app"
    archive="$name.zip"
    ditto -c -k --keepParent "$root" "$tmp/$archive"
    ditto -x -k "$tmp/$archive" "$tmp/check"
    codesign --verify --strict "$tmp/check/$name/Pirate Wars.app"
elif [ "$os" = windows ]; then
    archive="$name.zip"
    (cd "$tmp" && zip -qr "$archive" "$name")
    unzip -q "$tmp/$archive" -d "$tmp/check"
elif [ "$os" = js ]; then
    # Web hosts look for index.html at the root of the archive.
    archive="$name.zip"
    (cd "$root" && zip -qr "../$archive" .)
    unzip -q "$tmp/$archive" -d "$tmp/check/$name"
else
    archive="$name.tar.gz"
    tar -C "$tmp" -czf "$tmp/$archive" "$name"
    tar -C "$tmp/check" -xzf "$tmp/$archive"
fi
diff -qr "$root" "$tmp/check/$name"
test -x "$tmp/check/${bin#"$tmp/"}"
mv "$tmp/$archive" "dist/$archive"
echo "Built dist/$archive"
