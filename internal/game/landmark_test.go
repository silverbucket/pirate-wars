package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestStrongboxLeadsToCoastalSurvey(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	sail := func() {
		t.Helper()
		keys("N")
		if !gs.course.Active {
			t.Fatal("no course")
		}
		for range 500 {
			if !gs.course.Active {
				return
			}
			gs.processTick()
		}
		t.Fatal("failed to arrive")
	}
	keys("Enter", "T", "Right", "Enter", "Escape", "Escape")
	sail()
	if gs.nearestLight() != nil {
		t.Fatal("clue before recovery")
	}
	keys("Enter", "M")
	l := gs.nearestLight()
	if l == nil || gs.world.GetPositionType(l.pos) != common.TerrainTypeBeach {
		t.Fatal("missing coastal light")
	}
	point := gs.chartPoint(gs.chartWaterBounds(), l.pos)
	if !gs.tapChart(point) || len(gs.course.Points) == 0 {
		t.Fatal("marker did not plot approach")
	}
	keys("C", "L")
	sail()
	if !l.visited || !common.IsPositionAdjacent(gs.player.GetPos(), l.pos) || gs.nearestLight() != nil {
		t.Fatal("failed to survey on arrival")
	}
	sector := common.Coordinates{X: l.pos.X + 40, Y: l.pos.Y}
	if !gs.survey.charted(sector) {
		t.Fatal("missing distant survey")
	}
	saved := gs.snapshot()
	restored, err := saved.restore(gs.logger)
	if err != nil || restored.nearestLight() != nil || restored.survey != gs.survey || len(restored.snapshot().Lights) != 1 {
		t.Fatalf("lost landmark after reload: %v", err)
	}
	before := len(restored.history)
	restored.sightLights()
	if len(restored.history) != before {
		t.Fatal("duplicate discovery")
	}
	saved.Lights = append(saved.Lights, saved.Lights[0])
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("duplicate lighthouse in save")
	}
}
