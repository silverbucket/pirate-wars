package game

import (
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/world"
)

func sailEscort(gs *GameState, steps int) {
	d := gs.duel
	for frame := 0; frame < steps*16 && d.now.Step < steps && !d.fight.Done() && !d.paused && ViewType == world.ViewTypeBattle; frame++ {
		gs.advanceDuel(60)
	}
}

func TestEscortReplays(t *testing.T) {
	gs := atFlank(t)
	if err := gs.beginEscort(); err != nil {
		t.Fatal(err)
	}
	good := gs.navy.Line.Good
	before := gs.linePort().Market().Stock(good)
	rounds := gs.roundsAboard()
	if !gs.duel.paused || gs.duel.escort.crates != 13 {
		t.Fatal("missing shipment")
	}
	press(gs, "Space")
	sailEscort(gs, 350)
	if gs.duel.fight.Result().Cause != rules.Seized || gs.duel.escortReport().success || gs.navy.Line.Seized != 13 {
		t.Fatal(gs.duel.escortReport())
	}
	tap := func(label string) {
		t.Helper()
		gs.refreshActionBar()
		for _, button := range gs.buttons {
			if button.label == label {
				pt := button.rect.Min.Add(button.rect.Max).Div(2)
				gs.tap(pt.X, pt.Y)
				return
			}
		}
		t.Fatal("missing button", label)
	}
	tap("Try again (Enter)")
	if gs.duel == nil || gs.duel.now.Step != 0 || gs.lineRunner() == nil || gs.duel.escort == nil {
		t.Fatal("did not reset")
	}
	tap("Sail (Space)")
	sailEscort(gs, 58)
	tap("Fire starboard")
	sailEscort(gs, 350)
	if gs.duel.fight.Result().Cause != rules.Seized || !gs.duel.escort.engaged || gs.navy.Line.Seized != 13 {
		t.Fatal("one diversion kept the brig away for the whole crossing")
	}
	// The same starboard volley followed by a turn brings the loaded
	// port guns to bear during the seizure. Compare identical tracks.
	for _, again := range []bool{false, true} {
		press(gs, "Enter", "Space")
		sailEscort(gs, 58)
		press(gs, "Space")
		sailEscort(gs, 64)
		comeAbout(gs)
		for gs.duel.now.Step < 170 && !gs.duel.fight.Done() && !gs.duel.paused && !gs.duel.now.Aim(rules.Port).Ready() {
			sailEscort(gs, gs.duel.now.Step+1)
		}
		c, _ := gs.duel.fight.Channel()
		if !c.Waiting || c.Search <= 0 || gs.linePort().Market().Stock(good) != before || gs.lineRunner() == nil {
			t.Fatal("no chance to intervene at the search", c, gs.duel.now.Step)
		}
		if again {
			tap("Fire port")
		}
		sailEscort(gs, 148)
		if !again {
			if gs.duel.fight.Result().Cause != rules.Seized {
				t.Fatal("turn alone won", gs.duel.escortReport())
			}
			continue
		}
		press(gs, "3", "F")
		sailEscort(gs, 380)
	}
	d := gs.duel
	r := d.fight.Result()
	if r.Cause != rules.Delivered || r.Ships[rules.B].Outcome != rules.Afloat || d.escort.unloaded != 13 || gs.linePort().Market().Stock(good) != before+13 {
		t.Fatal("expected a single delivery with both ships afloat", r)
	}
	if gs.roundsAboard() != rounds-r.Ships[rules.A].RoundsUsed || r.Ships[rules.B].RoundsUsed == 0 || r.Ships[rules.A].RoundsUsed == 0 {
		t.Fatal("wrong delivery or cost", r)
	}
	press(gs, "R")
	closePass(gs)
	press(gs, "Space")
	sailEscort(gs, 480)
	if gs.duel.fight.Result().Cause != rules.Seized {
		t.Fatal("sailing away kept the brig occupied", gs.duel.escortReport())
	}
	press(gs, "R")
	closePass(gs)
	press(gs, "Space")
	sailEscort(gs, 64)
	press(gs, "D", "D")
	sailEscort(gs, 480)
	if gs.duel.escort.unloaded != 13 || gs.duel.fight.Result().Ships[rules.A].RoundsUsed != 0 {
		t.Fatal("close pass", gs.duel.escortReport())
	}
}

// Click open water to set the same approach for both steering runs.
func closePass(gs *GameState) {
	pt := gs.duel.escortPoint(gs.duel.now.You.Position)
	gs.tap(pt.X+200, pt.Y+54)
}

func comeAbout(gs *GameState) {
	press(gs, "A", "A", "A", "A", "A", "A", "A")
}
