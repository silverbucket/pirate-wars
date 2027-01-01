package game

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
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
		gs.pirates[0].SightTick = 0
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
	if s := gs.lifeStory(); !s.LastGone || !strings.Contains(s.lastLine(), "never to be") {
		t.Error("the ending doesn't say the pirate was gone")
	}
	for _, v := range []lastVoyage{{Kind: "x", Named: 1}, {Kind: lastStory, Target: "0", Name: "A", Goal: 99, Named: 1}, {Kind: lastWreck}, {Kind: lastWreck, Named: 1, Captain: 7}, {Done: 1}} {
		if gs.lastVoyage = v; gs.validLastVoyage() {
			t.Errorf("accepted %+v", v)
		}
	}
}

// A pirate counts only when your ship outlives theirs, and only one you've met
// is offered.
func TestLastVoyageAfterAPirate(t *testing.T) {
	for name, c := range map[string]struct {
		you, them rules.Outcome
		won       bool
	}{
		"you win":      {rules.Afloat, rules.Sunk, true},
		"both sink":    {rules.Sunk, rules.Sunk, false},
		"they survive": {rules.Afloat, rules.Afloat, false},
		"you sink":     {rules.Sunk, rules.Afloat, false},
	} {
		gs := pirateDuel(t)
		if gs.pirate == nil {
			t.Fatal("no pirate to fight")
		}
		gs.nameLastVoyage(lastVoyage{Kind: lastPirate, Target: gs.pirate.Ship.GetID(), Name: gs.pirate.Ship.GetName()})
		gs.settleBattle(endResult(gs, func(you, them *rules.After) { you.Outcome, them.Outcome = c.you, c.them }))
		if gs.lastVoyage.Won != c.won {
			t.Errorf("%s: won is %v", name, gs.lastVoyage.Won)
		}
	}
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for _, v := range gs.unfinished() {
		if v.Kind == lastPirate {
			t.Errorf("offered %s, whom nobody has seen", v.Name)
		}
	}
}

// An officer who left for good can't finish their story with you.
func TestLastVoyageForAnOfficerWhoLeft(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	h := gs.company.hero(0)
	gs.nameLastVoyage(lastVoyage{Kind: lastStory, Target: strconv.Itoa(h.Home), Name: h.Name, Goal: h.goal()})
	if gs.lastVoyageGone(gs.ownLastVoyage()) {
		t.Fatal("gone while they're still aboard")
	}
	gs.company.Former.Hero = *h
	gs.company.Officers = gs.company.Officers[1:]
	if !gs.lastVoyageGone(gs.ownLastVoyage()) || !strings.Contains(gs.lastVoyageStatus(gs.ownLastVoyage()), "no longer") {
		t.Error("they left, and the last voyage doesn't say so")
	}
}

// All four errands fit the question, and the career page knows when one is
// finished in port.
func TestEveryErrandIsOffered(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.wreckage = lostCargo{Present: true, Pos: gs.player.GetPos()}
	gs.relations[factionIndex("English")].Score = 30
	gs.pirates[0].SightTick = 0
	press(gs, "V", "C", "Y")
	p := gs.currentScenePage()
	if len(p.choices) != 6 {
		t.Fatalf("%d choices: %+v", len(p.choices), p.choices)
	}
	if l := p.layout(); l.top < sceneTop {
		t.Errorf("six choices don't fit, top %d", l.top)
	}
	press(gs, "Escape")
	gs.nameLastVoyage(lastVoyage{Kind: lastWreck})
	gs.wreckage = lostCargo{}
	press(gs, "V", "C")
	if gs.ownLastVoyage().Done == 0 {
		t.Error("the career page doesn't know it's finished")
	}
}
