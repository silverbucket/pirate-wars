package game

import (
	"strings"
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
	// The first passing broadside hits before the captain intervenes.
	sailEscort(gs, 89)
	d := gs.duel
	c, _ := d.fight.Channel()
	if c.Chasing || d.escort.hitsTaken == 0 || d.escort.damage == "" || d.escort.incomingUntil <= d.clock || d.now.You.H >= 100 {
		t.Fatal("the brig hit us while pursuing Cordelia without reporting the damage", d.escort)
	}
	sailEscort(gs, 350)
	if !strings.Contains(d.escortReport().next, counted(d.escort.hitsTaken, "hit")) {
		t.Fatal("result omitted incoming hits", d.escortReport())
	}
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
	if gs.duel == nil || gs.duel.now.Step != 0 || gs.lineRunner() == nil || gs.duel.escort == nil || gs.duel.escort.hitsTaken != 0 {
		t.Fatal("did not reset")
	}
	tap("Sail (Space)")
	// The same course should support firing at first opportunity or
	// intervening after the Dutch have started taking the cargo.
	for _, late := range []bool{false, true} {
		d := gs.duel
		for i := 1; i < 250 && !d.fight.Done(); i++ {
			sailEscort(gs, i)
			c, _ := d.fight.Channel()
			if late && c.Search >= .65 || !late && d.now.Aim(rules.Starboard).Ready() {
				break
			}
		}
		c, _ := d.fight.Channel()
		if c.Chasing || d.fight.Done() || late && !c.Waiting || !d.now.Aim(rules.Starboard).Ready() {
			t.Fatal("no broadside available to interrupt the brig", c, d.now.Step)
		}
		if late {
			press(gs, "Space")
		} else {
			tap("Fire starboard")
		}
		sailEscort(gs, d.now.Step+1)
		c, _ = d.fight.Channel()
		if !c.Chasing || c.Waiting || c.Search != 0 || !d.escort.drewWithGuns || gs.linePort().Market().Stock(good) != before {
			t.Fatal("the volley should free the merchant without delivering her cargo", c)
		}
		if !late {
			// Both volleys land together. The captain must see both results.
			sailEscort(gs, 89)
			if d.escort.damage == "" || !strings.Contains(d.escort.lastShot, "rigging") || !strings.Contains(d.escort.incoming, "hit us") {
				t.Fatal("a simultaneous impact masked the other broadside", d.escort)
			}
		}
		press(gs, "F")
		sailEscort(gs, 480)
		r := d.fight.Result()
		if r.Cause != rules.Delivered || r.Ships[rules.B].Outcome != rules.Afloat || d.escort.unloaded != 13 || gs.linePort().Market().Stock(good) != before+13 {
			t.Fatal("expected a single delivery with both ships afloat", r)
		}
		if gs.roundsAboard() != rounds-r.Ships[rules.A].RoundsUsed || r.Ships[rules.B].RoundsUsed == 0 || r.Ships[rules.A].RoundsUsed == 0 {
			t.Fatal("wrong ammunition cost", r)
		}
		press(gs, "R", "Space")
	}

	// Click on the approaching brig. The wind must allow a direct
	// interception and give the merchant room to get past without firing.
	sailEscort(gs, 60)
	closeOnBrig(gs)
	if gs.duel.steadySpeed(rules.Full, gs.duel.duty()) == 0 {
		t.Fatal("the brig is directly upwind")
	}
	sailEscort(gs, 480)
	if !gs.duel.escort.engaged || gs.duel.escort.unloaded != 13 || gs.duel.fight.Result().Ships[rules.A].RoundsUsed != 0 {
		t.Fatal("close pass", gs.duel.escortReport())
	}
}

func closeOnBrig(gs *GameState) {
	pt := gs.duel.escortPoint(gs.duel.now.Foe.Position)
	gs.tap(pt.X, pt.Y)
}

func TestEscortCamera(t *testing.T) {
	for _, still := range []bool{false, true} {
		gs := atFlank(t)
		gs.settings.ReducedMotion = still
		if err := gs.beginEscort(); err != nil {
			t.Fatal(err)
		}
		d := gs.duel
		wide := d.zoom
		checkOverview := func() {
			t.Helper()
			c, _ := d.fight.Channel()
			for _, at := range []rules.Vec{d.now.You.Position, d.now.Foe.Position, c.Merchant, rules.Quay} {
				if !d.escortPoint(at).In(duelWater) {
					t.Fatalf("overview lost %v with reduced motion %v", at, still)
				}
			}
		}
		checkOverview()
		press(gs, "Space")
		sailEscort(gs, 68)
		closeOnBrig(gs)
		sailEscort(gs, 115)
		if d.zoom < 2*wide || d.escort.view != escortBattle {
			t.Fatalf("camera stayed wide at contact: %v", d.zoom)
		}
		press(gs, "P")
		step := d.now.Step
		gs.refreshActionBar()
		for _, b := range gs.buttons {
			if b.label == "Overview (V)" {
				at := b.rect.Min.Add(b.rect.Max).Div(2)
				gs.tap(at.X, at.Y)
				break
			}
		}
		if still && d.zoom != wide {
			t.Fatal("reduced motion should cut immediately")
		}
		for range 120 {
			gs.advanceDuel(60)
		}
		checkOverview()
		if !d.paused || d.now.Step != step || d.zoom > wide+1 {
			t.Fatal("switching view should leave the fight paused at the same instant")
		}
		press(gs, "Space")
		sailEscort(gs, 132)
		if d.zoom > wide+1 {
			t.Fatal("the selected overview should hold under sail")
		}
		press(gs, "V")
		sailEscort(gs, 150)
		if d.zoom <= wide+1 {
			t.Fatal("the battle camera did not resume")
		}
	}
}
