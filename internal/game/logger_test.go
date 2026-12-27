package game

import (
	"bytes"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap/zapcore"
)

func TestSailingLogsNothing(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	var out bytes.Buffer
	gs := newVoyage(newLogger(&out, defaultLogLevel), 42)
	for range 1000 {
		gs.processTick()
	}
	if gs.clock.CurrentTick() != 1000 || out.Len() != 0 {
		t.Fatalf("%d ticks logged %d bytes: %.200s", gs.clock.CurrentTick(), out.Len(), out.String())
	}
	newLogger(&out, zapcore.DebugLevel).Debug("shown")
	if out.Len() == 0 {
		t.Fatal("debug logging writes nothing")
	}
}

// The browser build has no cfg files and plays by the built-in values.
func TestBuiltInSettingsMatchFiles(t *testing.T) {
	if got := sailing.LoadConfig("../../sailing.cfg"); got != sailing.DefaultConfig() {
		t.Errorf("sailing.cfg differs from the browser's settings: %+v", got)
	}
	if got := economy.LoadConfig("../../economy.cfg"); got != economy.DefaultConfig() {
		t.Errorf("economy.cfg differs from the browser's settings: %+v", got)
	}
}
