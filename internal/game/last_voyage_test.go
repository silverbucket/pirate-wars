package game

import (
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestLastVoyages(t *testing.T) {
	keepView(t)
	open := func() *GameState {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		gs.wreckage = lostCargo{Present: true, Pos: gs.player.GetPos()}
		gs.relations[factionIndex("English")].Score = 30
		return gs
	}
	finish := map[lastVoyageKind]func(*GameState){
		lastWreck:  func(gs *GameState) { gs.wreckage = lostCargo{} },
		lastStory:  func(gs *GameState) { h := gs.company.hero(0); h.FavorDone, h.AmbitionDone, h.XP = true, true, 2 },
		lastPatent: func(gs *GameState) { gs.patents[factionIndex("English")] = patent{Service: 3, Granted: 1} },
		lastPirate: func(gs *GameState) {
			gs.pirate = gs.pirateNamed(gs.lastVoyage.Target)
			gs.beatLastPirate()
			gs.losePirate()
		},
	}
	list := open().unfinished()
	if len(list) != len(finish) {
		t.Fatalf("%d things unfinished, want one of each kind: %+v", len(list), list)
	}
	for _, v := range list {
		gs := open()
		gs.nameLastVoyage(v)
		gs.checkLastVoyage()
		if gs.ownLastVoyage().Done != 0 {
			t.Fatalf("%s finished itself", v.Kind)
		}
		if !strings.Contains(gs.lifeStory().lastLine(), "You meant to "+v.errand()) {
			t.Errorf("%s isn't remembered as unfinished", v.Kind)
		}
		path := filepath.Join(t.TempDir(), "voyage.sav")
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
		if err := gs.loadVoyage(path); err != nil || !gs.ownLastVoyage().same(v) {
			t.Fatalf("%s didn't survive a save: %v %+v", v.Kind, err, gs.lastVoyage)
		}
		before := gs.renown()
		finish[v.Kind](gs)
		gs.checkLastVoyage()
		if got := gs.renown() - before; got != 40 {
			t.Errorf("%s paid %d renown", v.Kind, got)
		}
		done := gs.ownLastVoyage().Done
		if done == 0 {
			t.Fatalf("%s never finishes", v.Kind)
		}
		gs.checkLastVoyage()
		gs.nameLastVoyage(lastVoyage{Kind: lastWreck})
		if got := gs.ownLastVoyage(); got.Done != done || !got.same(v) || gs.renown() != before+40 {
			t.Fatalf("%s was finished twice or replaced", v.Kind)
		}
		if line := gs.lifeStory().lastLine(); !strings.Contains(line, "last voyage") {
			t.Errorf("%s isn't in the ending: %s", v.Kind, line)
		}
		// A successor hasn't named one, whatever the old captain did.
		gs.company.Command.ID = 5
		if gs.ownLastVoyage() != (lastVoyage{}) {
			t.Error("a successor inherited the last voyage")
		}
	}
	gs := open()
	gs.nameLastVoyage(list[len(list)-1])
	gs.pirates = nil
	if s := gs.lifeStory(); !s.LastGone || !strings.Contains(s.lastLine(), "got there first") {
		t.Error("the ending doesn't say the pirate was gone")
	}
	for _, v := range []lastVoyage{{Kind: "x", Named: 1}, {Kind: lastStory, Target: "0", Name: "A", Goal: 99, Named: 1}, {Kind: lastWreck}, {Kind: lastWreck, Named: 1, Captain: 7}, {Done: 1}} {
		if gs.lastVoyage = v; gs.validLastVoyage() {
			t.Errorf("accepted %+v", v)
		}
	}
}
