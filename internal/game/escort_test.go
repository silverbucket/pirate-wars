package game

import (
	"math"
	"reflect"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/mutiny"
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
	if !gs.duel.fight.Done() || gs.duel.escortReport().success || gs.navy.Line.Seized != 13 {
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
	sailEscort(gs, 40)
	closeOnBrig(gs)
	if gs.duel.steadySpeed(rules.Full, gs.duel.duty()) == 0 {
		t.Fatal("the brig is directly upwind")
	}
	sailEscort(gs, 320)
	if gs.duel.fight.Done() || gs.duel.escort.unloaded != 13 || gs.linePort().Market().Stock(good) != before+13 {
		t.Fatal("delivering the cargo should leave a nearby brig in play")
	}
	sailEscort(gs, 600)
	if gs.duel.fight.Result().Cause != rules.Escaped || gs.linePort().Market().Stock(good) != before+13 || !gs.duel.escort.engaged || gs.duel.escort.unloaded != 13 || gs.duel.fight.Result().Ships[rules.A].RoundsUsed != 0 {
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
			for _, at := range []rules.Vec{d.now.You.Position, d.now.Foe.Position, c.Merchant, c.Quay} {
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
		if still && d.zoom > wide+1 {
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

// The shoal favours a port broadside, the headland a starboard one.
func TestEscortApproaches(t *testing.T) {
	gs := atFlank(t)
	if err := gs.beginEscort(); err != nil {
		t.Fatal(err)
	}
	for _, side := range []rules.Battery{rules.Port, rules.Starboard} {
		press(gs, "N")
		d := gs.duel
		port, good := gs.linePort(), gs.navy.Line.Good
		before := port.Market().Stock(good)
		press(gs, "Space")
		if side == rules.Port {
			press(gs, "A")
		} else {
			press(gs, "D")
		}
		for step := 1; step < 160 && !d.now.Aim(side).Ready(); step++ {
			sailEscort(gs, step)
		}
		if !d.now.Aim(side).Ready() {
			t.Fatal("no broadside available", side)
		}
		press(gs, "Space")
		sailEscort(gs, 600)
		if !d.fight.Done() || d.escort.unloaded != 13 || port.Market().Stock(good) != before+13 {
			t.Fatal("failed to cover the crossing", d.escort.approach, d.now.Step, d.escortReport())
		}
		press(gs, "Enter")
		if gs.duel.escort.approach != d.escort.approach || gs.linePort().Market().Stock(good) != before {
			t.Fatal("retry changed the approach or retained a delivery")
		}
	}
}

// Bear south while the Dutch stow the crates, then turn southwest
// to come alongside the departing brig.
func chasePrize(gs *GameState) {
	press(gs, "D", "D", "D", "D")
	sailEscort(gs, 155)
	press(gs, "D", "D", "B")
}

// On this pass the brig throws her hooks first, even if we order
// our own boarders to the rail as soon as we see hers.
func meetBoarders(gs *GameState) {
	sailEscort(gs, 44)
	closeOnBrig(gs)
	d := gs.duel
	for gs.duel == d && !d.now.Foe.Boarding && !d.fight.Done() && !d.paused && d.now.Step < 600 {
		sailEscort(gs, d.now.Step+1)
	}
	if gs.duel == d && d.now.Foe.Boarding {
		press(gs, "B")
		sailEscort(gs, 600)
	}
}

// Cross the left plank, close with the captain and parry incoming blows.
func fightEscortDeck(gs *GameState, seconds float64) {
	press(gs, "Enter")
	b := gs.brawl
	r := b.raid
	for b.state == brawlOn && r.T < seconds {
		target := r.Pike.Vec
		if r.You.Y > 265 {
			target = mutiny.Vec{X: r.Planks[0], Y: 230}
		}
		dx, dy := target.X-r.You.X, target.Y-r.You.Y
		b.orders = mutiny.Orders{Strike: true}
		if gap := math.Hypot(dx, dy); gap > 36 {
			b.orders.X, b.orders.Y = dx/gap, dy/gap
		}
		if m := r.Threat(); m != nil && m.Wind < .18 {
			b.orders.Block = true
		}
		b.stepRaid()
	}
	if b.state == brawlEnding {
		runDuel(gs, 6)
	}
}

func TestEscortRecoverShipment(t *testing.T) {
	gs := atFlank(t)
	if err := gs.beginEscort(); err != nil {
		t.Fatal(err)
	}
	d, r, port, good := gs.duel, gs.lineRunner(), gs.linePort(), gs.navy.Line.Good
	before, stock := gs.hold.Cargo.Amount(good), port.Market().Stock(good)
	press(gs, "Space", "F")
	sailEscort(gs, 119)
	if d.fight.Done() || d.paused || !d.slow || r.TraderAmount() != 0 || gs.navy.Line.Seized != 13 {
		t.Fatal("the captain should be able to pursue the seized cargo", d.now.Step)
	}
	chasePrize(gs)
	sailEscort(gs, 300)
	if gs.brawl == nil || !d.now.Grapple.Mine {
		t.Fatal("the prize crew escaped before we could board", d.now.Step, d.now.Range, d.now.You.Ordered)
	}
	fightEscortDeck(gs, mutiny.RaidLimit+1)
	press(gs, "Enter")
	if gs.duel != d || !d.fight.Done() || d.fight.Result().Ships[rules.B].Outcome != rules.Captured || d.escort.recovered != 13 || gs.navy.Line.Seized != 0 || gs.hold.Cargo.Amount(good) != before+13 {
		t.Fatal("capturing the brig did not transfer the seized shipment", d.escortReport())
	}
	if d.escort.unloaded != 0 || port.Market().Stock(good) != stock || !strings.Contains(d.escortReport().detail, "received none") {
		t.Fatal("recovery counted as a delivery")
	}
}

func TestEscortDefendAndTakeBrig(t *testing.T) {
	for _, take := range []bool{true, false} {
		gs := atFlank(t)
		if err := gs.beginEscort(); err != nil {
			t.Fatal(err)
		}
		d, port, good := gs.duel, gs.linePort(), gs.navy.Line.Good
		before := port.Market().Stock(good)
		press(gs, "Space")
		meetBoarders(gs)
		if gs.brawl == nil || !gs.brawl.raid.Setup.Defend || !d.now.You.Boarding || d.escort.unloaded != 13 {
			t.Fatal("expected the brig to hook us first after delivery")
		}
		fightEscortDeck(gs, mutiny.RaidLimit+1)
		press(gs, "Space", "Escape")
		if gs.brawl == nil || !gs.brawl.raid.canTakeShip() || d.fight.Done() {
			t.Fatal("the captain must choose while the ships are still hooked")
		}
		gs.refreshActionBar()
		checkDuelButtons(t, gs)
		if take {
			gs.tap(530, 760)
		} else {
			press(gs, "X")
		}
		if gs.duel != d || d.now.Grapple.On || port.Market().Stock(good) != before+13 {
			t.Fatal("the order should release the hooks and preserve the original delivery")
		}
		if !take {
			if d.fight.Done() || !d.paused || d.now.Foe.Rebuff == 0 {
				t.Fatal("casting off should leave the ships free to fight")
			}
			continue
		}
		press(gs, "Space")
		result := d.fight.Result()
		if !d.fight.Done() || d.asking || result.Cause != rules.Boarded || result.Ships[rules.B].Outcome != rules.Captured || result.Ships[rules.A].Outcome != rules.Afloat {
			t.Fatal("the defender should have the brig", result)
		}
		replayed, _, err := rules.Replay(d.fight.Record())
		if err != nil || !reflect.DeepEqual(replayed.Result(), result) {
			t.Fatal("replay lost the defender's capture", err)
		}
	}
}

func TestEscortLossAfterDelivery(t *testing.T) {
	gs := atFlank(t)
	if err := gs.beginEscort(); err != nil {
		t.Fatal(err)
	}
	d, port, good := gs.duel, gs.linePort(), gs.navy.Line.Good
	stock, rounds := port.Market().Stock(good), gs.roundsAboard()
	press(gs, "Space")
	sailEscort(gs, 32)
	closeOnBrig(gs)
	for !d.escort.resolved && !d.fight.Done() && !d.paused && gs.duel == d && d.now.Step < 400 {
		sailEscort(gs, d.now.Step+1)
	}
	if !d.escort.resolved || d.fight.Done() || d.paused || d.escort.unloaded != 13 {
		t.Fatal("the fight should continue as the merchant unloads")
	}
	// Fight on in the same ships. The brig sinks the sloop on this course.
	for !d.fight.Done() && !d.paused && gs.duel == d && d.now.Step < 600 {
		d.orders = d.fight.Decide(rules.A)
		sailEscort(gs, d.now.Step+1)
	}
	result := d.fight.Result()
	if result.Ships[rules.A].Outcome != rules.Sunk || d.escortReport().success || !strings.Contains(d.escortReport().detail, "delivered") || port.Market().Stock(good) != stock+13 {
		t.Fatal("the ship loss and the successful delivery should both stand", d.escortReport())
	}
	if spent := result.Ships[rules.A].RoundsUsed; spent == 0 || gs.roundsAboard() != rounds-spent {
		t.Fatal("wrong ammunition after delivery", spent)
	}
}
