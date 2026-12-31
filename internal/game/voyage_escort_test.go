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
			press(gs, "G")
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
		press(gs, "G", "Space", "F")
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
