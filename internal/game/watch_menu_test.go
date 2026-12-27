package game

import (
	"testing"

	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"go.uber.org/zap"
)

func TestWatchOrdersControls(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if b.enabled && b.label == label {
				p := b.rect.Min.Add(b.rect.Max).Div(2)
				gs.tap(p.X, p.Y)
				return
			}
		}
		t.Fatalf("no active button for %q", label)
	}
	gs.handleKeyPress("V")
	tap("Watch orders (W)")
	if !gs.watchOpen {
		t.Fatal("failed to open watch orders")
	}
	for _, key := range []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4, ebiten.KeyNumpad5} {
		gs.handleKeyPress(keyName(key, false))
	}
	for _, row := range watchRows {
		if gs.watch.mode(row.event) != watchPause {
			t.Fatalf("key %s did not set Pause", row.key)
		}
	}
	tap("Set to Notify (4)")
	tap("Back (Esc/W)")
	if gs.watchOpen || ViewType != world.ViewTypeVoyage {
		t.Fatal("back should return to voyage menu")
	}
	gs.handleKeyPress("W")
	tap("Set to Notify (5)")
	if gs.watch.mode(watchPay) != watchNotify || gs.watch.mode(watchWind) != watchNotify || gs.watch.mode(watchPorts) != watchPause {
		t.Fatal("changing one order should preserve the others")
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if ViewType != world.ViewTypeMainMap || gs.watchOpen || gs.clock.CurrentTick() != 0 {
		t.Fatal("leaving watch orders did not return to sea at the same tick")
	}
}
