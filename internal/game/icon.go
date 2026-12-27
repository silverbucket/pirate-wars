package game

import (
	"bytes"
	"image"
	_ "image/png"

	"pirate-wars/assets"
)

// windowIcons decodes the embedded skull-and-bones at each size the window
// manager might ask for. A PNG that fails to decode is skipped rather than
// fatal: a missing icon is cosmetic.
func windowIcons() []image.Image {
	var icons []image.Image
	for _, data := range [][]byte{assets.Icon32, assets.Icon64, assets.Icon256} {
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			continue
		}
		icons = append(icons, img)
	}
	return icons
}
