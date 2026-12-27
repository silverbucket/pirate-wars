// Package assets embeds the art and sound the game ships with. Go can only
// embed files from a package's own folder, so this has to live beside them.
package assets

import "embed"

//go:embed menu/*.jpg menu/*.png menu/*.ttf
var Menu embed.FS

//go:embed audio/loops.json audio/music/*.mp3 audio/effects/*.mp3
var Audio embed.FS

// The window icon is rasterised from icon.svg by `make icons`; the PNGs are
// committed so a plain `go build` needs no SVG toolchain.
var (
	//go:embed icon-32.png
	Icon32 []byte
	//go:embed icon-64.png
	Icon64 []byte
	//go:embed icon-256.png
	Icon256 []byte
)
