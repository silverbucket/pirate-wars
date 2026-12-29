package game

import (
	"path/filepath"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// A career begun before the sea grew keeps its own sea, file and people.
func TestOlderCareerKeepsItsSmallSea(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	gs.saves.dir = t.TempDir()
	gs.surveyRadius(at(279, 279), 6)
	gs.company.Training, gs.company.Teacher = trainingGoal, gs.company.Captain
	gs.companyPage = crewPage
	gs.promoteHand()
	if hero := gs.company.Officers[len(gs.company.Officers)-1]; hero.Home != 17 {
		t.Fatalf("the first officer trained aboard is number %d, want 17", hero.Home)
	}
	if err := gs.writeCareer(); err != nil {
		t.Fatal(err)
	}
	if files, _ := filepath.Glob(filepath.Join(gs.saves.dir, "career-f*-c3-*-current.sav")); len(files) != 1 {
		t.Fatalf("saved as %v", files)
	}
	other := newVoyage(zap.NewNop().Sugar(), 7) // A new career is on the title screen first.
	other.saves.dir = gs.saves.dir
	if err := other.openCareer(gs.saves.id, currentSave); err != nil {
		t.Fatal(err)
	}
	if other.world.Sea() != common.SmallSea || len(other.towns.GetTowns()) != 16 || len(other.pirates) != 3 || chartHash(other) == "" {
		t.Fatalf("opened on %+v with %d ports", other.world.Sea(), len(other.towns.GetTowns()))
	}
	if other.survey != gs.survey || other.surveyCoverage() != gs.surveyCoverage() {
		t.Fatal("the chart you had surveyed moved")
	}
	if other.world.IsPassableByBoat(at(280, 100)) {
		t.Fatal("water past the edge of an old chart")
	}
	if n := len(gs.survey.pack(280)); n != 613 {
		t.Fatalf("an old survey takes %d bytes, want 613", n)
	}
}

func TestSameSeedReopensTheSameSea(t *testing.T) {
	keepView(t)
	for _, gs := range []*GameState{oldSea(42), voyageOn(zap.NewNop().Sugar(), firstQuaySeed, common.WideSea, &firstQuayChart)} {
		sea, chart, ports := gs.world.Sea(), gs.chartSeed, gs.towns.GetTowns()[0].GetID()
		ViewType, gs.ending = world.ViewTypeCareer, retiredCareer
		gs.nextCareer(true)
		if gs.world.Sea() != sea || gs.chartSeed != chart || gs.towns.GetTowns()[0].GetID() != ports {
			t.Errorf("same seed moved from %+v to %+v", sea, gs.world.Sea())
		}
	}
}
