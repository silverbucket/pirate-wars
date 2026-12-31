package game

import (
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
)

func TestVoyageEscortApproach(t *testing.T) {
	for _, name := range []string{"flank", "north"} {
		gs := atFlank(t)
		if name == "north" {
			if err := gs.openTrial("../../docs/plan/evidence/wp-8-north.sav"); err != nil {
				t.Fatal(err)
			}
			gs.wind.Facing = common.FacingS
			press(gs, "C")
		} else {
			for _, b := range gs.lineButtons() {
				if strings.HasPrefix(b.label, "Engage the brig") {
					at := b.rect.Min.Add(b.rect.Max).Div(2)
					gs.tap(at.X, at.Y)
					break
				}
			}
		}
		d := gs.duel
		if d == nil || !d.paused || !d.escort.charted {
			t.Fatal("missing opening overview", name)
		}
		c, _ := d.fight.Channel()
		r, p := gs.lineRunner(), gs.linePort()
		wx, wy := facingVector(gs.wind.Facing)
		if d.now.Wind.Downwind != rules.Bearing(rules.Vec{}, rules.Vec{X: wx, Y: wy}) || d.now.Wind.Strength != gs.wind.Strength || d.now.You.Position != battlePoint(gs.player.GetPos()) || d.now.Foe.Position != battlePoint(gs.navy.GetPos()) || c.Merchant != battlePoint(r.GetPos()) || c.Heading != 45*float64(r.GetFacing()) {
			t.Fatal("the map and battle disagree", name)
		}
		if !p.Alongside(d.escort.berth) || c.Quay != battlePoint(d.escort.berth) || d.now.Sea.Depth(c.Quay) == rules.Land || d.now.Sea.Depth(battlePoint(p.GetPos())) != rules.Land {
			t.Fatal("the berth must lie beside the town in the same water", c.Quay)
		}
		for _, at := range []rules.Vec{c.Merchant, c.Quay, d.now.You.Position, d.now.Foe.Position} {
			if !d.escortPoint(at).In(duelWater.Inset(60)) {
				t.Fatal("opening lost a ship or berth", at)
			}
		}
	}
}

func TestVoyageEscortInterception(t *testing.T) {
	for _, fight := range []bool{true, false} {
		gs := atFlank(t)
		p, g := gs.linePort(), gs.navy.Line.Good
		before := p.Market().Stock(g)
		press(gs, "C", "Space", "F")
		d := gs.duel
		sailEscort(gs, 162)
		c, _ := d.fight.Channel()
		if !c.Waiting || !d.now.Aim(rules.Starboard).Ready() {
			t.Fatal("no broadside during inspection")
		}
		if fight {
			press(gs, "Space")
			sailEscort(gs, 200)
			press(gs, "D", "D")
		}
		sailEscort(gs, 800)
		if !d.fight.Done() {
			t.Fatal("passage did not end", d.now.Step)
		}
		if fight {
			if !d.escort.engaged || d.escort.unloaded != 13 || p.Market().Stock(g) != before+13 {
				t.Fatal("the merchant failed to unload", d.escortReport())
			}
		} else if gs.navy.Line.Seized != 13 || p.Market().Stock(g) != before {
			t.Fatal("unopposed brig missed the merchant", d.escortReport())
		}
	}
}

// The distant approach needs sea room on the map before the guns can help.
// Take the same save through the lookout's first pause and fight from there.
func TestVoyageEscortCloseFirst(t *testing.T) {
	gs := atFlank(t)
	if err := gs.openTrial("../../docs/plan/evidence/wp-8-convoy.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "C")
	if gs.duel != nil || !gs.sightedCrossing() {
		t.Fatal("the brig is visible but too distant for combat")
	}
	press(gs, "Space")
	for i := 0; i < 10 && !gs.paused; i++ {
		gs.processTick()
	}
	if !gs.paused || gs.lineReport != brigTurns || !gs.canEngageBrig() {
		t.Fatal("the brig should be in reach when she turns")
	}
	press(gs, "C")
	d := gs.duel
	if c, _ := d.fight.Channel(); !c.Chasing {
		t.Fatal("the brig forgot its pursuit when the view changed")
	}
	sailConvoy(gs, 600, true)
	if !d.fight.Done() || d.escort.unloaded != 13 || d.fight.Result().Ships[rules.A].RoundsUsed == 0 {
		t.Fatal("the broadside did not save the shipment", d.escortReport())
	}
}

// Turn north and put the brig on the beam. The capture replay also
// sails this course with the guns silent to show the cost of holding fire.
func sailConvoy(gs *GameState, step int, fire bool) {
	press(gs, "Space")
	sailEscort(gs, 40)
	press(gs, "D", "D", "D", "D")
	if fire {
		sailEscort(gs, 111)
		press(gs, "Space")
	}
	sailEscort(gs, step)
}
