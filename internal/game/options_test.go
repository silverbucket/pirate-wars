package game

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestFullscreenShortcutConsumesEnter(t *testing.T) {
	for _, key := range []ebiten.Key{ebiten.KeyEnter, ebiten.KeyNumpadEnter} {
		if got := displayKey(key, true, false); got != "Fullscreen" {
			t.Errorf("Alt+%v produced %q", key, got)
		}
		if got := displayKey(key, false, false); got != "Enter" {
			t.Errorf("%v produced %q", key, got)
		}
	}
	gs := &GameState{}
	gs.sceneSkipHeld(1, true)
	if gs.sceneSkipHeld(sceneSkip, false) {
		t.Error("releasing Alt skipped the scene")
	}
	gs.sceneSkipHeld(1, false)
	if !gs.sceneSkipHeld(sceneSkip, false) {
		t.Error("plain held Enter no longer skips scenes")
	}
	if displayKey(ebiten.KeyF11, false, false) != "Fullscreen" {
		t.Error("F11 did not switch display mode")
	}
}

func TestOptionsPersistAndFollowWindow(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"ReducedMotion":true,"Begun":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	gs := mainMapGameState()
	gs.settings = readSettings(dir)
	if gs.settings.Fullscreen || !gs.settings.ReducedMotion || !gs.settings.Begun {
		t.Fatalf("old settings changed: %+v", gs.settings)
	}
	ViewType = world.ViewTypeTitle
	gs.handleKeyPress("F2")
	before := gs.buttons
	gs.syncFullscreen(true)
	if got := readSettings(dir); !got.Fullscreen || !reflect.DeepEqual(got, gs.settings) || !strings.HasPrefix(gs.buttons[0].label, "Full screen") {
		t.Fatalf("full screen not reflected in settings and options: %+v", got)
	}
	touch(t, gs, "Reduced")
	gs.syncFullscreen(false)
	if got := readSettings(dir); got.Fullscreen || got.ReducedMotion || !got.Begun || !reflect.DeepEqual(got, gs.settings) || !strings.HasPrefix(gs.buttons[0].label, "Windowed") {
		t.Fatalf("leaving full screen did not update settings and options: %+v", got)
	}
	if len(before) != len(gs.buttons) {
		t.Fatal("options appeared or disappeared")
	}
	for i, b := range before {
		if b.rect != gs.buttons[i].rect {
			t.Fatalf("%s moved", b.label)
		}
	}
}

func TestOptionsReturnToCaller(t *testing.T) {
	keepView(t)
	for _, view := range []int{world.ViewTypeTitle, world.ViewTypeMainMap, world.ViewTypeDock} {
		gs := mainMapGameState()
		ViewType = view
		if view == world.ViewTypeMainMap {
			gs.handleKeyPress("F1")
		}
		caller := ViewType
		gs.refreshActionBar()
		for _, b := range gs.buttons {
			if strings.HasPrefix(b.label, "Options") {
				p := b.rect.Min.Add(b.rect.Max).Div(2)
				gs.tap(p.X, p.Y)
				break
			}
		}
		if ViewType != world.ViewTypeOptions {
			t.Fatalf("options unreachable from %d", caller)
		}
		gs.handleKeyPress("Escape")
		if ViewType != caller {
			t.Fatalf("expected %d, returned to %d", caller, ViewType)
		}
		gs.handleKeyPress("F2")
		b := gs.buttons[len(gs.buttons)-1]
		gs.tap(b.rect.Min.X+1, b.rect.Min.Y+1)
		if ViewType != caller {
			t.Fatalf("Back returned to %d from %d", ViewType, caller)
		}
		if caller == world.ViewTypeHelp {
			gs.handleKeyPress("Escape")
			if ViewType != view {
				t.Fatal("lost the return from Help")
			}
		}
	}
}

func TestTitleRowsStayPutAcrossCareers(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeTitle
	gs := mainMapGameState()
	first := gs.titleButtons()
	gs.careers = []careerEntry{{loads: true}}
	gs.settings.Begun = true
	next := gs.titleButtons()
	if len(first) != len(next) {
		t.Fatal("title actions disappeared")
	}
	for i, b := range first {
		if !b.enabled && b.disabledReason == "" {
			t.Errorf("%s has no explanation", b.label)
		}
		if b.rect != next[i].rect {
			t.Errorf("%s moved", b.label)
		}
	}
}
