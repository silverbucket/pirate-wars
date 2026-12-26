#!/bin/sh
# Cut the people out of every portrait sheet, so they can stand on the quay.
# Run this on a Mac after repainting any sheet. Needs Xcode tools and ImageMagick.
set -eu
cd "$(dirname "$0")/../../assets/menu"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
swiftc -O ../../scripts/cut-portraits/mask.swift -o "$dir/mask"
for mask in cut-*.png; do
	name=${mask#cut-}
	name=${name%.png}
	"$dir/mask" "$name.jpg" "$dir/$mask"
	magick "$dir/$mask" -colorspace gray -posterize 16 -define png:compression-level=9 "$mask"
done
