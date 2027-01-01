package game

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestSpecialsSpread(t *testing.T) {
	for seed := range uint64(100) {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		var count [specialKinds]int
		fitted, taught := map[ship.Fitting]bool{}, map[string]bool{}
		ports := gs.towns.GetTowns()
		for i := range ports {
			s := gs.special(ports[i].GetID())
			if home := gs.zoneAt(ports[i].GetPos()) == homeWaters; home != (s == nil) {
				t.Fatalf("seed %d: %s is special %v, home %v", seed, ports[i].GetName(), s, home)
			}
			if s == nil {
				continue
			}
			count[s.Kind]++
			switch s.Kind {
			case fittingYard:
				fitted[s.Fitting] = true
			case oldHand:
				taught[s.Teacher] = true
			}
			near, cost := -1, 0
			for j := range ports {
				if c := ports[i].CrossingFrom(&ports[j]); i != j && gs.special(ports[j].GetID()) != nil && c > 0 && (near < 0 || c < cost) {
					near, cost = j, c
				}
			}
			if gs.special(ports[near].GetID()).Kind == s.Kind {
				t.Fatalf("seed %d: %s and its nearest neighbour are alike", seed, ports[i].GetName())
			}
		}
		if min(count[0], count[1], count[2]) != 7 || count[0]+count[1]+count[2] != 23 || len(fitted) != 4 || len(taught) != 4 {
			t.Fatalf("seed %d: dealt %v, %d fittings, %d teachers", seed, count, len(fitted), len(taught))
		}
	}
}

func layAlongside(gs *GameState, port *town.Town) {
	for _, quay := range port.GetPositions() {
		for _, at := range gs.world.GetAdjacentCoords(quay) {
			if gs.world.IsPassableByBoat(at) && gs.adjacentDockTown() != port {
				gs.player.SetPos(at)
			}
		}
	}
}

// dockAtSpecial puts you ashore at the first port that passes the test.
func dockAtSpecial(t *testing.T, ok func(*special) bool) *GameState {
	t.Helper()
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 38)
	gs.guided = false
	ports := gs.towns.GetTowns()
	for i := range ports {
		if s := gs.special(ports[i].GetID()); s != nil && ok(s) {
			layAlongside(gs, &ports[i])
			ViewType = world.ViewTypeMainMap
			if !gs.tryOpenDock() || gs.dockTown.GetID() != ports[i].GetID() {
				t.Fatal("could not dock at ", ports[i].GetName())
			}
			gs.hold.Gold = 100
			gs.stores.Reserve = false
			return gs
		}
	}
	t.Fatal("no such port")
	return nil
}

func yardFor(f ship.Fitting) func(*special) bool {
	return func(s *special) bool { return s.Fitting == f }
}

func TestYardSpeciality(t *testing.T) {
	gs := dockAtSpecial(t, yardFor(ship.CargoRacks))
	menu := gs.dockMenuScreen()
	if !strings.Contains(menu.rows[len(menu.rows)-2].subtext, "Fits cargo racks") {
		t.Fatal("quay keeps the speciality to itself", menu.rows[len(menu.rows)-2].subtext)
	}
	press(gs, "S")
	fitted := gs.flagship
	steadyButtons(t, gs, "special yard", 2, func(i int) { touch(t, gs, []string{"Fit 24g", "Sell"}[i]) }, func(label string) string {
		for _, slot := range []string{"Fit 24g", "Sell"} {
			if strings.HasPrefix(label, slot) {
				return slot
			}
		}
		return label
	})
	gs.flagship, gs.hold.Gold = fitted, 100
	for _, f := range ship.YardFittings {
		gs.special(gs.dockTown.GetID()).Fitting = f
		for _, aboard := range ship.YardFittings {
			gs.flagship.Fittings.Special = aboard
			checkChoiceLayout(t, gs, gs.dockShipwrightScreen())
		}
	}
	for hull := ship.Sloop; hull <= ship.Frigate; hull++ { // Bigger holds, longer numbers.
		gs.flagship.Hull = hull
		for _, f := range ship.YardFittings {
			gs.special(gs.dockTown.GetID()).Fitting, gs.flagship.Fittings.Special = f, f
			checkChoiceLayout(t, gs, gs.dockShipwrightScreen())
		}
	}
	gs.flagship.Hull, gs.flagship.Fittings.Special = ship.Sloop, ship.NoFitting
	gs.special(gs.dockTown.GetID()).Fitting = ship.CargoRacks
	plain := gs.baseSailing().HullSpeed
	gs.refreshActionBar()
	touch(t, gs, "Fit 24g")
	if gs.hold.Gold != 76 || gs.hold.Cargo.Capacity() != 25 {
		t.Fatalf("racks cost %d and hold %d", 100-gs.hold.Gold, gs.hold.Cargo.Capacity())
	}
	gs.hold.Cargo.Add(economy.GoodRum, 20)
	if gs.baseSailing().HullSpeed != plain {
		t.Fatal("racks slow an ordinary load")
	}
	gs.hold.Cargo.Add(economy.GoodRum, 3)
	if gs.baseSailing().HullSpeed >= plain {
		t.Fatal("racks cost nothing")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || next.hold.Cargo.Capacity() != 25 || next.flagship.Fittings.Special != ship.CargoRacks || !next.heard[gs.dockTown.GetID()] {
		t.Fatal("fitting or its port lost on reload", err)
	}
	gs.refreshActionBar()
	touch(t, gs, "Sell")
	if gs.flagship.Fittings.Special != ship.CargoRacks || !strings.Contains(gs.activeNotice(), "Sell 3 crates") {
		t.Fatal("sold the racks from under the cargo")
	}
	gs.hold.Cargo.Set(economy.GoodRum, 0)
	gs.refreshActionBar()
	touch(t, gs, "Sell")
	if gs.hold.Gold != 88 || gs.hold.Cargo.Capacity() != 20 {
		t.Fatal("no fair price for the racks")
	}
	// The next yard takes the old fitting in part exchange.
	touch(t, gs, "Fit 24g")
	racks := gs.hold.Gold
	next = dockAtSpecial(t, yardFor(ship.FalseFloor))
	next.flagship, next.hold.Gold = gs.flagship, racks
	next.stowHold()
	press(next, "S")
	touch(t, next, "Pay 20g")
	if next.flagship.Fittings.Special != ship.FalseFloor || next.hold.Gold != racks-20 || next.hold.Cargo.Capacity() != 16 {
		t.Fatal("wrong exchange", next.hold.Gold, next.hold.Cargo.Capacity())
	}
	checkChoiceLayout(t, next, next.dockShipwrightScreen())
}

// Other yards buy a fitting but sell none, and X there must not sell yours.
func TestOrdinaryYardBuysFittings(t *testing.T) {
	gs := dockAtSpecial(t, func(s *special) bool { return s.Kind == oldHand })
	gs.flagship.Fittings.Special = ship.CargoRacks
	gs.stowHold()
	press(gs, "S")
	steadyButtons(t, gs, "ordinary yard", 1, func(int) {
		gs.refreshActionBar()
		touch(t, gs, "Sell")
	}, func(label string) string {
		if strings.HasPrefix(label, "Sell") {
			return "Sell"
		}
		return label
	})
	if gs.flagship.Fittings.Special != ship.NoFitting || gs.hold.Gold != 112 {
		t.Fatal("no sale", gs.hold.Gold)
	}
	press(gs, "O", "S")
	if _, ok := gs.specialRow(); ok {
		t.Fatal("still talking about racks you no longer have")
	}
	gs.flagship.Fittings.Special = ship.CargoRacks
	gs.stowHold()
	press(gs, "X")
	if gs.flagship.Fittings.Special != ship.CargoRacks || gs.hold.Gold != 112 {
		t.Fatal("X sold the racks")
	}
	gs.hold.Cargo.Set(economy.GoodRum, 21)
	if reason := gs.refitReason(ship.NoFitting); !strings.HasPrefix(reason, "Sell 1 crate first") {
		t.Fatal(reason)
	}
}

// The fittings have to matter where they claim to.
func TestSpecialFittingsWork(t *testing.T) {
	gs := newVoyageAtSea(t)
	onlyPirate(gs, gs.pirates[busiestLane])
	gs.pirate.Ship.SetPos(at(65, 30))
	gs.hold.Cargo.Set(economy.GoodRum, 7)
	turns := func() bool {
		gs.paused = false
		gs.processTick()
		defer gs.releasePirate()
		gs.pirate.Ignore = nil
		return gs.pirate.Target == gs.player.GetID()
	}
	if !turns() {
		t.Fatal("seven crates went unseen without a floor")
	}
	gs.flagship.Fittings.Special = ship.FalseFloor
	gs.stowHold()
	gs.pirate.Ignore = nil
	if turns() {
		t.Fatal("false floor hid nothing")
	}
	// Racks add room, and pirates still count the crates.
	gs.hold.Cargo.Set(economy.GoodRum, 5)
	gs.flagship.Fittings.Special = ship.CargoRacks
	gs.stowHold()
	if !turns() {
		t.Fatal("racks hid five crates")
	}
	gs.flagship.Fittings.Special = ship.NoFitting
	bare := gs.baseSailing().HullSpeed
	gs.flagship.Fittings.Special = ship.TimberArmour
	if got := gs.baseSailing().HullSpeed / bare; got < .919 || got > .921 {
		t.Fatalf("armour sails at %.3f of the speed", got)
	}
	for fit, want := range map[ship.Fitting]bool{ship.TimberArmour: true, ship.CargoRacks: false} {
		gs.flagship.Fittings.Special = fit
		you := gs.battleSetup(gs.pirate.Ship).Ships[0]
		if you.Armoured != want {
			t.Fatalf("%s: armour %v", fit.Name(), you.Armoured)
		}
	}
}

func TestCopperSheathing(t *testing.T) {
	gs := newVoyageAtSea(t)
	onlyPirate(gs, nil)
	for x := 40; x <= 60; x++ {
		gs.world.SetPositionType(at(x, 30), common.TerrainTypeShallowWater)
	}
	run := func(f ship.Fitting) int {
		gs.flagship.Fittings.Special, gs.flagship.H = f, 100
		gs.player.SetPos(at(60, 30))
		gs.player.SetHeading(common.FacingW)
		gs.player.SetSail(sailing.SailFull)
		for range 20 {
			gs.paused = false
			gs.processTick()
		}
		if gs.player.GetPos() == at(60, 30) {
			t.Fatal("never moved")
		}
		return gs.flagship.H
	}
	if bare, copper := run(ship.NoFitting), run(ship.CopperSheathing); bare == 100 || copper != 100 {
		t.Fatalf("hull %d%% bare and %d%% with copper", bare, copper)
	}
	// The quoted passage knows it too.
	var shoals []common.Coordinates
	gs.player.SetPos(at(60, 30))
	for x := 59; x >= 40; x-- {
		shoals = append(shoals, at(x, 30))
	}
	gs.flagship.Fittings.Special = ship.NoFitting
	slow := gs.estimatePassage(shoals)
	gs.flagship.Fittings.Special = ship.CopperSheathing
	if quick := gs.estimatePassage(shoals); quick.Days <= 0 || quick.Days >= slow.Days {
		t.Fatalf("%d days over shoals with copper, %d without", quick.Days, slow.Days)
	}
}

func TestOldHandTeaches(t *testing.T) {
	gs := dockAtSpecial(t, func(s *special) bool { return s.Kind == oldHand })
	givePost(gs, 0, gunner)
	h := &gs.company.Officers[0]
	before := h.drilled()
	// Bobbin's request for an escort would take the pirate talk's seat.
	gs.company.book.ByID(people.Bobbin).Regard = -40
	press(gs, "T")
	checkTavern(t, gs)
	if g := gs.tavernSpecials(); len(g) != 2 || !strings.Contains(g[0].means[0], "hunts between") {
		t.Fatal("the old hand's tavern never speaks of pirates", g)
	}
	touch(t, gs, "Old hand")
	press(gs, "Enter")
	for _, post := range posts {
		for xp := range 3 {
			givePost(gs, 0, post)
			h.XP = xp
			checkChoiceLayout(t, gs, gs.lessonsScreen())
		}
	}
	givePost(gs, 0, gunner)
	h.XP = 0
	gs.refreshActionBar()
	press(gs, "Down", "Enter", "Enter")
	if h.XP != 1 || h.drilled() <= before || gs.hold.Gold != 85 {
		t.Fatalf("lesson gave %d XP for %dg", h.XP, 100-gs.hold.Gold)
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || next.company.Officers[0].Lessons == 0 {
		t.Fatal("lesson forgotten on reload", err)
	}
	if len(next.specials) != 0 {
		t.Fatal("fixture: specials already dealt")
	}
	for _, p := range gs.towns.GetTowns() {
		a, b := gs.special(p.GetID()), next.special(p.GetID())
		if (a == nil) != (b == nil) || a != nil && *a != *b {
			t.Fatal(p.GetName(), " is known for something else after a reload")
		}
	}
	if row := gs.lessonsScreen().rows[1]; row.subtext != gs.lessonReason(h) || row.detail != "" {
		t.Fatal("promised more from a finished lesson", row.subtext, row.detail)
	}
	// Another old hand still has something to teach the same officer.
	ports := gs.towns.GetTowns()
	for i := range ports {
		if s := gs.special(ports[i].GetID()); s != nil && s.Kind == oldHand && ports[i].GetID() != gs.dockTown.GetID() {
			here := gs.dockTown
			gs.dockTown = &ports[i]
			if reason := gs.lessonReason(h); reason != "" {
				t.Fatal("a second teacher turned them away: ", reason)
			}
			gs.dockTown = here
			break
		}
	}
	h.Lessons, h.XP = 0, 9
	if reason := gs.lessonReason(h); !strings.Contains(reason, "Nothing left") {
		t.Fatal("sold a lesson that changes nothing", reason)
	}
	press(gs, "Escape")
	if gs.dockPage != dockPageTavern {
		t.Fatal("lessons don't lead back to the tavern")
	}
}

func TestEarToTheGround(t *testing.T) {
	gs := dockAtSpecial(t, func(s *special) bool { return s.Kind == openEar })
	gs.pirates[2].Cargo[economy.GoodRum], gs.pirates[2].Mode = 6, "return"
	press(gs, "T")
	checkTavern(t, gs)
	touch(t, gs, "Harbour watch")
	press(gs, "Enter")
	s := gs.piratesScreen()
	checkChoiceLayout(t, gs, s)
	if !strings.Contains(s.rows[3].subtext, "6 rum") {
		t.Fatal("nobody noticed the cargo", s.rows[3])
	}
	if !strings.Contains(s.rows[1].subtext, "ten hands") || !strings.Contains(s.rows[2].subtext, "fifteen hands") {
		t.Fatal("wrong crews", s.rows[1].subtext, s.rows[2].subtext)
	}
	for _, p := range gs.pirates {
		if p.SightTick != gs.clock.CurrentTick() || p.LastSight != p.Ship.GetPos() {
			t.Fatal("not marked on the chart")
		}
	}
}

// A fitting belongs to the ship, whatever her size and whoever sails her.
func TestFittingsStayWithTheShip(t *testing.T) {
	gs := newVoyageAtSea(t)
	onlyPirate(gs, nil)
	gs.hold.Cargo.Set(economy.GoodRum, 0)
	brig := ship.New(ship.Brig)
	gs.prizes = []*prizeShip{{ID: gs.shipIDs.Next(), Name: "Tern", Vessel: brig, Hands: 2, Order: withYou, Position: at(61, 30)}}
	gs.countPrizeHands()
	gs.flagship.Fittings.Special = ship.CargoRacks
	gs.stowHold()
	gs.hold.Cargo.Set(economy.GoodRum, 25)
	gs.takeCommand(gs.prizes[0])
	sloop := gs.prizes[0]
	if gs.flagship.Hull != ship.Brig || gs.hold.Cargo.Capacity() != 40 || sloop.hold() != 25 || sloop.goods() != 25 {
		t.Fatalf("brig holds %d, sloop %d of %d", gs.hold.Cargo.Capacity(), sloop.goods(), sloop.hold())
	}
	full := gs.prizeSpeed(sloop)
	sloop.Cargo[economy.GoodRum] = 20
	if got := full / gs.prizeSpeed(sloop); got < .899 || got > .901 {
		t.Fatalf("overloaded racks sail at %.3f of the speed", got)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}

	price := sloop.salePrice()
	sloop.Vessel.Fittings.Special = ship.NoFitting
	if price-sloop.salePrice() != ship.CargoRacks.Resale() {
		t.Fatal("the racks went for nothing")
	}
	plain := gs.prizeSpeed(sloop)
	sloop.Vessel.Fittings.Special = ship.TimberArmour
	if got := gs.prizeSpeed(sloop) / plain; got < .919 || got > .921 {
		t.Fatalf("armour sails at %.3f of the speed", got)
	}
	gs.world.SetPositionType(at(50, 30), common.TerrainTypeShallowWater)
	if gs.prizeSail(sloop, at(50, 30)) != sailing.SailHalf {
		t.Fatal("full sail over shoals on bare planks")
	}
	sloop.Vessel.Fittings.Special = ship.CopperSheathing
	if gs.prizeSail(sloop, at(50, 30)) != sailing.SailFull {
		t.Fatal("copper makes no difference to her route")
	}
}

// The yard's promise is the one the pirates keep, at every size.
func TestFalseFloorPromise(t *testing.T) {
	for hull := ship.Sloop; hull <= ship.Frigate; hull++ {
		gs := newVoyageAtSea(t)
		gs.flagship = ship.New(hull)
		gs.flagship.Fittings.Special = ship.FalseFloor
		gs.stowHold()
		var safe, room int
		if _, err := fmt.Sscanf(ship.FalseFloor.Effect(gs.plainHold()), "Pirates ignore %d crates or fewer, but boarders find them. Hold drops to %d.", &safe, &room); err != nil {
			t.Fatal(err)
		}
		band := func(n int) int {
			gs.hold.Cargo.Set(economy.GoodRum, n)
			return npc.Sight("", at(0, 0), 0, hull, gs.shownCargo(), gs.plainHold()).LoadBand
		}
		if band(safe) > 1 || band(safe+1) < 2 || gs.hold.Cargo.Capacity() != room {
			t.Fatalf("%s: promised %d crates and room for %d, holds %d", hull.Specs().Name, safe, room, gs.hold.Cargo.Capacity())
		}
	}
}
