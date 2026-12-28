// Package gfx bridges the game's image.Image tile caches to Ebiten textures
// and owns the UI typography scale.
package gfx

import (
	"bytes"
	"image"
	"math"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/goregular"
)

var textureCache = map[image.Image]*ebiten.Image{}

// Texture returns the Ebiten texture for img, uploading it on first use.
// Callers must pass cached (pointer-stable) images; the tile caches in
// internal/resources guarantee this.
func Texture(img image.Image) *ebiten.Image {
	if img == nil {
		return nil
	}
	if tex, ok := textureCache[img]; ok {
		return tex
	}
	tex := ebiten.NewImageFromImage(img)
	textureCache[img] = tex
	return tex
}

// Evict removes img from the texture cache and releases its GPU allocation.
// Used when bounded terrain tile caches evict old cells.
func Evict(img image.Image) {
	if img == nil {
		return
	}
	if tex, ok := textureCache[img]; ok {
		tex.Deallocate()
		delete(textureCache, img)
	}
}

// LineHeight is the baseline vertical advance for standard body text.
const LineHeight = 18

var (
	fallbackFace = text.NewGoXFace(bitmapfont.Face)

	srcRegular  = mustFaceSource(goregular.TTF)
	srcMedium   = mustFaceSource(gomedium.TTF)
	srcBold     = mustFaceSource(gobold.TTF)
	srcItalic   = mustFaceSource(goitalic.TTF)
	srcMono     = mustFaceSource(gomono.TTF)
	srcMonoBold = mustFaceSource(gomonobold.TTF)

	faceSplash   = makeFace(srcBold, 38)
	faceDisplay  = makeFace(srcBold, 23)
	faceTitle    = makeFace(srcBold, 17.5)
	faceStory    = makeFace(srcMedium, 19)
	faceHeading  = makeFace(srcBold, 14)
	faceBody     = makeFace(srcRegular, 13.5)
	faceMedium   = makeFace(srcMedium, 13)
	faceButton   = makeFace(srcMedium, 12)
	faceSmall    = makeFace(srcRegular, 12)
	faceMicro    = makeFace(srcBold, 10.5)
	faceKeycap   = makeFace(srcMonoBold, 11)
	faceMono     = makeFace(srcMono, 12.5)
	faceMonoBold = makeFace(srcMonoBold, 13)
	faceItalic   = makeFace(srcItalic, 13)
)

func mustFaceSource(ttf []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		panic(err)
	}
	return src
}

func makeFace(src *text.GoTextFaceSource, size float64) text.Face {
	primary := &text.GoTextFace{
		Source: src,
		Size:   size,
	}
	mf, err := text.NewMultiFace(primary, fallbackFace)
	if err != nil {
		return primary
	}
	return mf
}

// Face is the default UI body face.
func Face() text.Face { return faceBody }

// FaceSplash is used for the gilded splash title crest.
func FaceSplash() text.Face { return faceSplash }

// FaceDisplay is used for major titles such as harbour banners.
func FaceDisplay() text.Face { return faceDisplay }

// FaceTitle is used for modal panel headers.
func FaceTitle() text.Face { return faceTitle }

// FaceStory is used for narration on the full-window scenes.
func FaceStory() text.Face { return faceStory }

// FaceHeading is used for section headers and prominent labels.
func FaceHeading() text.Face { return faceHeading }

// FaceBody is the standard readable body copy face.
func FaceBody() text.Face { return faceBody }

// FaceMedium is used for emphasized UI labels and status values.
func FaceMedium() text.Face { return faceMedium }

// FaceButton is used for action bar and modal button labels.
func FaceButton() text.Face { return faceButton }

// FaceSmall is used for secondary hints, captions, and timestamps.
func FaceSmall() text.Face { return faceSmall }

// FaceMicro is used for uppercase micro-labels and compact pills.
func FaceMicro() text.Face { return faceMicro }

// FaceKeycap is used inside keyboard shortcut badges.
func FaceKeycap() text.Face { return faceKeycap }

// FaceMono is used for tabular numbers and ledger figures.
func FaceMono() text.Face { return faceMono }

// FaceMonoBold is used for prominent tabular numbers (gold, speed, prices).
func FaceMonoBold() text.Face { return faceMonoBold }

// FaceItalic is used for tavern rumors and atmospheric flavor notes.
func FaceItalic() text.Face { return faceItalic }

// TextWidth measures a single line in pixels using the button/UI face.
func TextWidth(s string) int {
	return TextWidthFace(s, faceButton)
}

// TextWidthFace measures a single line in pixels using the supplied face.
func TextWidthFace(s string, f text.Face) int {
	w, _ := text.Measure(s, f, 0)
	return int(math.Ceil(w))
}

// TextHeightFace measures the line height of the supplied face in pixels.
func TextHeightFace(f text.Face) int {
	m := f.Metrics()
	return int(math.Ceil(m.HAscent + m.HDescent))
}

var boldFaces = map[float64]text.Face{}

// FaceBold is the heading face at another size, for words drawn into a scene.
func FaceBold(size float64) text.Face {
	size = math.Round(size*2) / 2
	f := boldFaces[size]
	if f == nil {
		f = makeFace(srcBold, size)
		boldFaces[size] = f
	}
	return f
}
