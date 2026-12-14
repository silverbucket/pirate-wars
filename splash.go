package main

import (
	"image"
	_ "image/png"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// loadSplash returns the clean title painting, falling back to the legacy
// titled image or nil when no asset is installed.
func loadSplash() *ebiten.Image {
	for _, path := range []string{"./assets/pirate-wars-orig.png", "./assets/pirate-wars.png"} {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		img, _, decErr := image.Decode(f)
		f.Close()
		if decErr == nil {
			return ebiten.NewImageFromImage(img)
		}
	}
	return nil
}
