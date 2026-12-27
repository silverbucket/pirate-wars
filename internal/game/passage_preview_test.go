package game

import (
	"reflect"
	"slices"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestComparePassagesBeforeSailing(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("Enter", "J", "Escape", "M", "V")
	if gs.preview != nil {
		t.Fatal("untrained navigator plotted a passage")
	}
	press("Right", "Space", "V")
	if gs.preview == nil || len(gs.preview.choices) != 1 || gs.preview.choices[0].estimate.Steps != 1 {
		t.Fatal("manual leg did not get a single estimate")
	}
	press("C", "P", "P")
	gs.company.Officers[0].XP = 1
	before := gs.snapshot()
	press("V", "2")
	if gs.preview == nil || gs.preview.selected != 1 || !reflect.DeepEqual(gs.snapshot(), before) {
		t.Fatal("preview should not change voyage")
	}
	press("Escape")
	if gs.preview != nil || gs.course.Short {
		t.Fatal("closing the chart committed the choice")
	}
	press("M", "V")
	if gs.preview == nil || len(gs.preview.choices) != 2 {
		t.Fatal("missing comparison")
	}
	r := gs.passageCard(1)
	gs.tap(r.Min.X+3, r.Min.Y+3)
	press("B")
	if gs.preview == nil || gs.preview.selected != 1 {
		t.Fatal("changing orders lost route selection")
	}
	path := slices.Clone(gs.preview.choices[1].path)
	press("N")
	if gs.preview != nil || !gs.course.Short || !gs.course.Active || !slices.Equal(path, gs.course.Route) {
		t.Fatal("crew did not take the selected route")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || !loaded.course.Short || !slices.Equal(path, loaded.course.Route) {
		t.Fatal("choice lost on reload", err)
	}
	press("A", "N")
	if !gs.course.Short || !slices.Equal(gs.course.Route, path) {
		t.Fatal("handback lost route preference")
	}
}
