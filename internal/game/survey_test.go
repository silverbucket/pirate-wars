package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestSurveyRequiresSailingAndSurvivesReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	initial := gs.survey
	for _, port := range gs.towns.GetTowns() {
		if !initial.charted(port.GetPos()) {
			t.Fatal("missing port approach")
		}
	}
	before := gs.snapshot()
	for _, key := range []string{"M", "D", "D", "D", "D", "D", "D", "Escape", "Enter", "J", "Escape", "N"} {
		gs.handleKeyPress(key)
	}
	if gs.survey != initial || !gs.course.Active {
		t.Fatal("plotting should leave the chart unchanged")
	}
	for range 850 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if gs.survey == initial || !gs.survey.charted(gs.player.GetPos()) {
		t.Fatal("crossing did not survey the route")
	}
	for i, b := range initial {
		if b&gs.survey[i] != b || before.Survey[i] != b {
			t.Fatal("lost prior surveys or changed earlier save")
		}
	}
	saved := gs.snapshot()
	restored, err := saved.restore(gs.logger)
	if err != nil || restored.survey != gs.survey {
		t.Fatalf("survey changed across reload: %v", err)
	}
	saved.Survey = nil
	legacy, err := saved.restore(gs.logger)
	if err != nil || !legacy.survey.charted(gs.player.GetPos()) {
		t.Fatalf("legacy save missing local survey: %v", err)
	}
	saved.Survey = []byte{1}
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("accepted truncated survey")
	}
}

func TestSurveyStopsAtMapEdges(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.survey = survey{}
	gs.surveyAround(common.Coordinates{})
	if !gs.survey.charted(common.Coordinates{}) || gs.survey.charted(common.Coordinates{X: common.WorldCols - 1}) {
		t.Fatal("survey wrapped past west edge")
	}
	far := common.Coordinates{X: common.WorldCols - 1, Y: common.WorldRows - 1}
	gs.surveyAround(far)
	if !gs.survey.charted(far) {
		t.Fatal("missing final square")
	}
}
