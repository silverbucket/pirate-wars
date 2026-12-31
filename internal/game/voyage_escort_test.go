package game

import (
	"math"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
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
		if d == nil || !d.paused || !d.voyage || d.escort == nil {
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
	press(gs, "Space")
	sailEscort(gs, 200)
	press(gs, "D", "D")
	sailEscort(gs, 800)
	if !d.fight.Done() || !d.escort.engaged || d.escort.unloaded != 13 || p.Market().Stock(g) != before+13 {
		t.Fatal("the merchant failed to unload", d.escortReport())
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

func TestVoyageEscortSettlement(t *testing.T) {
	for _, outcome := range []string{"delivery", "seizure", "defeat", "prize"} {
		t.Run(outcome, func(t *testing.T) {
			g := atFlank(t)
			if outcome == "delivery" {
				if err := g.openTrial("../../docs/plan/evidence/wp-8-north.sav"); err != nil {
					t.Fatal(err)
				}
			}
			if outcome == "delivery" || outcome == "seizure" {
				// Start with a valid posting on this leg. The result save
				// must load before recovery advances the voyage clock.
				s, l := g.snapshot(), g.navy.Line
				for i := range s.Traders {
					if s.Traders[i].Ship.ID == l.Runner {
						s.Traders[i].Flag = g.navy.flag
					}
				}
				s.Bounty = bounty{Ship: l.Runner, Port: l.Port, Shipment: l.Leg, Captain: g.lineRunner().GetName()}
				next, err := s.restore(g.logger)
				if err != nil || next.bounty != s.Bounty {
					t.Fatal("invalid starting bounty", err)
				}
				g.replaceVoyage(next)
			}
			g.lineTrial = ""
			start, ammo := g.clock.CurrentTick(), g.roundsAboard()
			p, runner := g.linePort(), g.lineRunner()
			good := g.navy.Line.Good
			base, stock := g.imports[p.GetID()], p.Market().Stock(good)
			press(g, "C", "Space")
			d := g.duel
			id := g.pursuit.ID
			if id == "" || g.navy.Combat.ID != id || !g.fighting() {
				t.Fatal("missing career identity")
			}
			switch outcome {
			case "delivery":
				sailNorthernEscort(g, 820)
				c, _ := d.fight.Channel()
				if !c.Landed || d.fight.Done() || g.imports[p.GetID()] != base || g.diplomacy.Passage.canTestify() {
					t.Fatal("the voyage must wait for the fight")
				}
				save, err := g.snapshot().restore(g.logger)
				if err != nil || save.duel == nil || save.duel.now.Step != 0 || save.pursuit.ID != id || save.roundsAboard() != ammo || save.lineRunner().TraderAmount() != 13 || save.diplomacy.Passage.canTestify() {
					t.Fatal("restart", err)
				}
				sailEscort(g, 1100)
			case "seizure":
				sailEscort(g, 800)
			case "prize":
				boardSeizedCargo(g)
				if g.brawl == nil {
					t.Fatal("did not board the brig")
				}
				fightEscortDeck(g, 61)
				press(g, "Enter")
			case "defeat":
				press(g, "Y", "Y")
				sailEscort(g, 20)
			}
			r := d.fight.Result()
			if g.fighting() || g.rest.Ticks != battleTicks || g.roundsAboard() != ammo-r.Ships[rules.A].RoundsUsed || g.clock.CurrentTick() != start {
				t.Fatal("wrong costs", g.rest, g.roundsAboard(), r)
			}
			again, err := g.snapshot().restore(g.logger)
			if err != nil {
				t.Fatal("cannot reload result", err)
			}
			if again.bounty != (bounty{}) {
				t.Fatal("posting survived settlement", again.bounty)
			}
			if outcome == "delivery" {
				f := again.diplomacy.Passage
				if !f.canTestify() || f.Witness.Master != runner.GetName() || f.Witness.Crates != 13 || f.Witness.Port != p.GetID() || again.imports[p.GetID()] != base+13 || !d.escort.statement {
					t.Fatal("missing statement", f, g.history[len(g.history)-3:])
				}
			} else if again.diplomacy.Passage.canTestify() || again.imports[p.GetID()] != base {
				t.Fatal("unearned credit")
			}
			if outcome == "prize" {
				prize := again.prizeByID(id)
				if again.navy != nil || prize == nil || prize.Vessel.OpenRounds != ship.RoundsPerCrate-r.Ships[rules.B].RoundsUsed || prize.Cargo[good] != 13 || prize.Vessel.H != int(math.Ceil(r.Ships[rules.B].H)) {
					t.Fatal("bad prize", prize)
				}
				press(g, "Enter")
				if ViewType != world.ViewTypeShips || g.shownShip() != g.prizeByID(id) {
					t.Fatal("missing prize orders")
				}
				return
			}
			if again.navy.Combat.ID != id || again.navy.Combat.Vessel.OpenRounds != ship.RoundsPerCrate-r.Ships[rules.B].RoundsUsed || again.navy.Combat.Vessel.S != int(math.Ceil(r.Ships[rules.B].S)) {
				t.Fatal("brig changed", again.navy.Combat, r.Ships[rules.B])
			}
			if outcome == "seizure" && (p.Market().Stock(good) != stock || again.navy.Line.Seized != 13 || again.npcs.GetByID(runner.GetID()).TraderAmount() != 0) {
				t.Fatal("lost shipment")
			}
			g.settleBattle(r)
			if g.roundsAboard() != again.roundsAboard() || g.imports[p.GetID()] != again.imports[p.GetID()] {
				t.Fatal("duplicate settlement")
			}
			press(g, "Enter")
			if outcome == "defeat" {
				if !g.inScene() || !again.validScene() {
					t.Fatal("defeat lost")
				}
				return
			}
			if g.duel != nil || !g.paused || ViewType != world.ViewTypeMainMap {
				t.Fatal("did not return to voyage")
			}
			g.spendRest()
			if g.clock.CurrentTick() != start+battleTicks || g.resting() {
				t.Fatal("battle time", start, g.clock.CurrentTick())
			}
		})
	}
}

func sailNorthernEscort(g *GameState, end int) {
	sailEscort(g, 80)
	press(g, "D", "D", "D")
	sailEscort(g, 319)
	press(g, "Space")
	sailEscort(g, 407)
	press(g, "Space")
	sailEscort(g, end)
}

func boardSeizedCargo(g *GameState) {
	sailEscort(g, 170)
	press(g, "3")
	sailEscort(g, 202)
	press(g, "B")
	sailEscort(g, 400)
}

func TestVoyageEscortCounterCapture(t *testing.T) {
	g := atFlank(t)
	if err := g.openTrial("../../docs/plan/evidence/wp-8-convoy.sav"); err != nil {
		t.Fatal(err)
	}
	press(g, "Space")
	for range 5 {
		g.processTick()
	}
	press(g, "C", "Space")
	id := g.pursuit.ID
	sailEscort(g, 60)
	press(g, "D")
	sailEscort(g, 400)
	if g.brawl == nil || !g.brawl.raid.Setup.Defend {
		t.Fatal("the brig never boarded")
	}
	fightEscortDeck(g, 61)
	press(g, "Enter")
	if g.navy != nil || g.prizeByID(id) == nil || g.diplomacy.Passage.canTestify() || g.covered.Runner == "" {
		t.Fatal("capture should leave the statement pending")
	}
	reloadBlockade(t, g)
	g.spendRest()
	if f := g.diplomacy.Passage; !f.canTestify() || f.Witness.Crates != 13 || g.covered.Runner != "" {
		t.Fatal("missing statement on arrival", g.covered, f.Witness)
	}
	if !g.linePanelVisible() || !strings.Contains(g.lineBrief().body, "Port Office") {
		t.Fatal("missing delivery report after repairs", g.activeNotice())
	}
	press(g, "Space")
	if g.paused || g.linePanelVisible() {
		t.Fatal("cannot sail on after delivery")
	}
}

// Stage the last two ticks of a pirate demand alongside Cordelia.
func stopRunner(g *GameState) {
	p := g.pirate
	p.Ship.SetPos(at(329, 258))
	p.Mode, p.Target = "close", g.lineRunner().GetID()
	g.traderContact()
	p.ResolveTick = g.clock.CurrentTick() + 2
}

func TestVoyageEscortPirateDemand(t *testing.T) {
	g := atFlank(t)
	stopRunner(g)
	id := g.navy.Line.Runner
	reloadBlockade(t, g)
	if !g.signalling(id) || !g.sightedCrossing() {
		t.Fatal("missing pirate demand or crossing", g.pirate.Mode, g.pirate.Ship.GetPos())
	}
	press(g, "C")
	if g.fighting() || !g.signalling(id) {
		t.Fatal("brig interrupted a pirate demand")
	}
	press(g, "Space")
	g.processTick()
	g.processTick()
	if g.signalling(id) || !g.canEngageBrig() {
		t.Fatal("the merchant held off the pirate but cannot be escorted")
	}
	press(g, "C", "Space")
	sailEscort(g, 800)
	reloadBlockade(t, g)
	if g.navy.Line.Seized != 13 || g.npcs.GetByID(id).TraderAmount() != 0 {
		t.Fatal("the brig should have the entire shipment")
	}
}

// Sail southwest over the shoals to the quay after the two repair days.
func visitBitterBay(g *GameState) {
	press(g, "Enter")
	g.spendRest()
	for range 16 {
		press(g, "Right")
	}
	press(g, "1", "Space")
	for i := 0; i < 12 && g.adjacentDockTown() == nil; i++ {
		g.processTick()
	}
	press(g, "3", "Enter", "F")
}

func TestVoyageEscortStatementAtOffice(t *testing.T) {
	keepView(t)
	g := atTitle(t, t.TempDir(), 8)
	if err := g.openTrial("../../docs/plan/evidence/wp-8-bitter-bay.sav"); err != nil {
		t.Fatal(err)
	}
	master := g.lineRunner().GetName()
	if brief := g.lineBrief(); !strings.Contains(brief.body, "The Snake") || !strings.Contains(brief.body, "7 barrels of rum") {
		t.Fatal(brief.body)
	}
	press(g, "C", "Space", "Space")
	sailEscort(g, 500)
	if report := g.duel.escortReport(); !report.success || !strings.Contains(report.detail, "The Snake delivered 7 barrels") {
		t.Fatal(report.detail)
	}
	visitBitterBay(g)
	f := &g.diplomacy.Channel
	if !f.canTestify() || f.Witness.Master != master || f.Witness.Crates != 7 || !strings.Contains(g.audienceSpeech().words, master) {
		t.Fatal("wrong testimony", f.Witness)
	}
	touch(t, g, fileStatement)
	press(g, "Escape", "Escape")
	reloadBlockade(t, g)
	if f.canTestify() || f.Exhibit.Master != master || f.Exhibit.Crates != 7 || !f.backed("French") {
		t.Fatal("the French governors did not receive the statement", f)
	}
}
