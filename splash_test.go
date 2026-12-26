package main

import (
	"image"
	"testing"

	"pirate-wars/cmd/window"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestEveryTitleOptionExplainsItself(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 7)
	ViewType = world.ViewTypeTitle
	screen := image.Rect(0, 0, window.Window.Width, window.Window.Height)
	for _, careers := range [][]careerEntry{nil, {{loads: true}}} {
		gs.careers = careers
		gs.settings.Begun = careers != nil
		gs.refreshActionBar()
		for _, b := range gs.buttons {
			if b.hint == "" {
				t.Errorf("%s has no hint", b.label)
				continue
			}
			box, _ := hintBox(b)
			if !box.In(screen) {
				t.Errorf("the hint for %s runs off the screen: %v", b.label, box)
			}
			for _, other := range gs.buttons {
				if box.Overlaps(other.rect) {
					t.Errorf("the hint for %s covers %s", b.label, other.label)
				}
			}
		}
	}
}
