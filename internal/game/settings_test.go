package game

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestReducedMotionAcrossVoyages(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeTitle
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	dir := filepath.Join(t.TempDir(), "pirate-wars")
	gs.settings = readSettings(dir)
	before := gs.snapshot()
	for _, key := range []string{"F1", "M", "Escape"} {
		gs.handleKeyPress(key)
	}
	if ViewType != world.ViewTypeTitle || !gs.settings.ReducedMotion || !reflect.DeepEqual(readSettings(dir), gs.settings) || !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("motion preference should persist independently of the voyage")
	}
	gs.handleKeyPress("F")
	path := filepath.Join(dir, "test.save")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if !gs.settings.ReducedMotion || !reflect.DeepEqual(gs.settings, readSettings(dir)) {
		t.Fatal("starting or loading reset settings")
	}
	gs.toggleMotion()
	if readSettings(dir).ReducedMotion {
		t.Fatal("full motion not restored")
	}
}

func TestSettingsFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"ReducedMotion":true,`), 0600); err != nil {
		t.Fatal(err)
	}
	gs := GameState{settings: readSettings(dir)}
	if gs.settings.ReducedMotion {
		t.Fatal("partial settings applied")
	}
	gs.settings = readSettings(path)
	gs.toggleMotion()
	if !gs.settings.ReducedMotion || gs.activeNotice() == "" {
		t.Fatal("failed write should retain preference for this session and warn")
	}
}
