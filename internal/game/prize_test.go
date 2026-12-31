package game

import (
	"reflect"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// openWater puts a new captain well away from any quay, beside a trader in
// the hull asked for who is about to be beaten.
func openWater(t *testing.T, hull ship.HullID) *GameState {
	t.Helper()
	gs := pirateReach(t)
	onlyPirate(gs, nil)
	gs.hold.Cargo = economy.NewCargoHold(gs.hold.Cargo.Capacity())
	foe := stageTrader(t, gs, 12)
	p := foe.Passage()
	p.Vessel = ship.New(hull)
	refit, ok := npc.Restore([]npc.Passage{p}, gs.towns, gs.logger, nil, gs.world.IsPassableByBoat)
	if !ok {
		t.Fatal("no such ship")
	}
	*foe = refit.GetList()[0]
	foe.AnswerDemand(0)
	gs.hailShip(foe)
	gs.startBattle()
	if !gs.fighting() {
		t.Fatalf("no battle: %q", gs.battleReason(foe))
	}
	return gs
}

// take beats her and answers the prize page the way a player does.
func take(t *testing.T, hull ship.HullID) (*GameState, *prizeShip) {
	t.Helper()
	gs := openWater(t, hull)
	endBattle(gs, func(_, them *rules.After) { them.H, them.S, them.Outcome = 55, 40, rules.Struck })
	readScene(gs)
	gs.handleKeyPress("4")
	if ViewType != world.ViewTypeShips || len(gs.prizes) != 1 || gs.inScene() || len(gs.npcs.GetList()) != 0 {
		t.Fatalf("no crossing: view %d, %d ships", ViewType, len(gs.prizes))
	}
	return gs, gs.prizes[0]
}

// reload checks that a save made now comes back the same.
func reload(t *testing.T, gs *GameState) {
	t.Helper()
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(next.prizes, gs.prizes) || next.flagName != gs.flagName || next.flagship != gs.flagship ||
		next.company.readyHands() != gs.company.readyHands() || next.hold.Cargo != gs.hold.Cargo {
		t.Fatalf("changed on loading: %+v, %+v", next.prizes, gs.prizes)
	}
}

func TestTakeABiggerShipAndMeetHerInPort(t *testing.T) {
	gs, p := take(t, ship.Brig)
	c := &gs.company
	if p.Vessel.Hull != ship.Brig || p.Hands != 4 || c.aboardHands() != 8 || p.Order != toPort || len(p.Route) == 0 || p.goods() != 12 {
		t.Fatalf("wrong prize: %+v", p)
	}
	reload(t, gs)

	// Hands cross by key, and each ship keeps one.
	for range 20 {
		gs.handleKeyPress("Right")
	}
	if c.aboardHands() != 1 || p.Hands != 11 || gs.ships.said == "" {
		t.Fatalf("%d here, %d there, %q", c.aboardHands(), p.Hands, gs.ships.said)
	}
	for range 20 {
		gs.handleKeyPress("Left")
	}
	if c.aboardHands() != 11 || p.Hands != 1 {
		t.Fatalf("%d here, %d there", c.aboardHands(), p.Hands)
	}
	slow := gs.passageDays(p)
	for range 4 {
		gs.handleKeyPress("Right")
	}
	if quick := gs.passageDays(p); quick >= slow {
		t.Fatalf("five hands need %d days and one needs %d", quick, slow)
	}
	reload(t, gs)

	gs.handleKeyPress("Enter")
	if ViewType != world.ViewTypeMainMap {
		t.Fatal("did not cast off")
	}
	port, cost := gs.towns.GetByID(p.Port), p.yardCost()
	for i := 0; p.Order == toPort; i++ {
		if i > 20000 {
			t.Fatal("she never arrived")
		}
		gs.prizeTick()
		if i == 50 {
			reload(t, gs)
			if gs.moveHandsReason(p, 1) == "" || gs.mendReason(p) == "" {
				t.Fatal("gave orders to a ship out of reach")
			}
		}
	}
	if p.Bill != cost || p.Vessel.H != 100 || !strings.Contains(gs.activeNotice(), port.GetName()) {
		t.Fatalf("no bill or no word of her: %+v, %q", p, gs.activeNotice())
	}
	reload(t, gs)

	// Meet her, pay, and take her out as your own.
	gs.player.SetPos(berthAt(t, gs, p.Port))
	gs.openDock(port)
	gs.handleKeyPress("Y")
	gs.hold.Gold = cost + 5
	gs.handleKeyPress("W")
	if p.Order != berthed {
		t.Fatal("left without paying the yard")
	}
	gs.handleKeyPress("R")
	if gs.hold.Gold != 5 || p.Bill != 0 {
		t.Fatalf("paid %d, still owes %d", cost+5-gs.hold.Gold, p.Bill)
	}
	gs.handleKeyPress("C")
	if gs.flagship.Hull != ship.Brig || p.Vessel.Hull != ship.Sloop || c.berths() != 45 || c.fullWatch() != 16 ||
		gs.hold.Cargo.Capacity() != 40 || gs.hold.Cargo.Total() != 12 || p.goods() != 0 || gs.battleSetup(stageTrader(t, gs, 6)).Ships[rules.A].Hull != rules.Brig {
		t.Fatalf("not in command of the brig: %+v", gs.flagship)
	}
	gs.handleKeyPress("W")
	if p.Order != withYou {
		t.Fatal("the old ship stayed behind")
	}
	reload(t, gs)
	gs.handleKeyPress("Escape")
	if ViewType != world.ViewTypeDock {
		t.Fatal("did not return to the quay")
	}
}

func berthAt(t *testing.T, gs *GameState, port string) common.Coordinates {
	t.Helper()
	for _, cell := range gs.towns.GetByID(port).GetPositions() {
		for _, p := range gs.world.GetAdjacentCoords(cell) {
			if gs.world.IsPassableByBoat(p) && gs.towns.AdjacentTown(p, gs.world).GetID() == port {
				return p
			}
		}
	}
	t.Fatal("no berth")
	return common.Coordinates{}
}

func TestFleetFollowsAndSlowsYou(t *testing.T) {
	gs, first := take(t, ship.Merchantman)
	gs.keepCompany(first)
	for i := range 3 {
		p := &prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(ship.HullID(i % 3))}
		gs.manPrize(p, "a test")
		gs.keepCompany(p)
	}
	gs.closeShips()
	gs.rest = rest{}
	if len(gs.prizes) != 4 {
		t.Fatalf("%d ships", len(gs.prizes))
	}
	own := gs.flagship.BaseSpeed(gs.sailingCfg.HullSpeed, gs.economyCfg.SailUpgradeHullBonus) * gs.company.sailFactor(gs.company.readyHands())
	slow := gs.slowestInCompany(own)
	if slow == nil || gs.baseSailing().HullSpeed != gs.prizeSpeed(slow) {
		t.Fatal("the line leaves its slowest ship behind")
	}
	reload(t, gs)

	// Turn back and forth through your own line in open water.
	gs.player.SetSail(sailing.SailFull)
	moved := 0
	for tick := range 1500 {
		if tick%150 == 0 {
			gs.player.SetHeading([]common.Facing{common.FacingW, common.FacingE, common.FacingN, common.FacingS}[tick/150%4])
		}
		was := gs.player.GetPos()
		gs.resolvePlayerMovement(gs.buildOccupancy())
		if gs.player.GetPos() != was {
			moved++
		}
		gs.prizeTick()
		lead := gs.player.GetPos()
		for _, p := range gs.prizes {
			if !gs.world.IsPassableByBoat(p.Position) || p.Position == gs.player.GetPos() || p.Position != lead && !common.IsPositionAdjacent(p.Position, lead) {
				t.Fatalf("tick %d: %s at %v lost %v", tick, p.Name, p.Position, lead)
			}
			lead = p.Position
		}
		if tick%300 == 0 {
			reload(t, gs)
		}
	}
	if moved < 20 {
		t.Fatalf("only %d steps, so your own ships blocked you", moved)
	}

	hands := gs.company.prizeHands
	gs.hold.Cargo.Set(economy.GoodRum, 3)
	gs.moorConsorts(first.Port + gs.towns.GetTowns()[0].GetID())
	if gs.company.prizeHands != hands || gs.prizes[0].Order != berthed {
		t.Fatal("lost ships or hands")
	}
	reload(t, gs)
}

func TestTakingAPirateBringsItsLoot(t *testing.T) {
	gs := pirateReach(t)
	p := gs.pirate
	p.Ship.SetPos(at(61, 30))
	p.Target, p.Cargo = gs.player.GetID(), economy.Manifest{0, 0, 4}
	gs.fightPirate()
	endBattle(gs, func(_, them *rules.After) { them.H, them.Outcome = 30, rules.Captured })
	if ViewType != world.ViewTypeShips || len(gs.prizes) != 1 || gs.prizes[0].Cargo != (economy.Manifest{0, 0, 4}) || gs.pirate != nil {
		t.Fatalf("view %d, %d ships", ViewType, len(gs.prizes))
	}
	reload(t, gs)

	// Letting her go takes two presses and brings the hands home.
	gs.handleKeyPress("X")
	if len(gs.prizes) != 1 {
		t.Fatal("one press lost the ship")
	}
	gs.handleKeyPress("X")
	if len(gs.prizes) != 0 || gs.company.aboardHands() != gs.company.Hands || ViewType != world.ViewTypeMainMap {
		t.Fatal("the hands did not come home")
	}
}

// The fleet chart and the alongside deck each keep their controls in place.
func TestShipsButtonsHoldStill(t *testing.T) {
	gs, p := take(t, ship.Brig)
	layouts := make(map[bool][]button)
	check := func(when string) {
		t.Helper()
		now := gs.shipsButtons()
		remote := gs.apart(p)
		places := layouts[remote]
		if places == nil {
			places = now
			layouts[remote] = now
		}
		if len(now) != len(places) {
			t.Fatalf("%s: %d buttons, not %d", when, len(now), len(places))
		}
		for i, b := range now {
			if b.rect != places[i].rect {
				t.Errorf("%s: %s moved", when, b.label)
			}
			name, key, ok := splitButtonLabel(b.label)
			width := gfx.TextWidthFace(name, gfx.FaceMedium())
			if ok {
				width = gfx.TextWidthFace(name, gfx.FaceButton()) + gfx.TextWidthFace(key, gfx.FaceHeading())
			}
			if width+24 > b.rect.Dx() {
				t.Errorf("%s: %q doesn't fit", when, b.label)
			}
			if !b.enabled && b.disabledReason == "" {
				t.Errorf("%s: %s gives no reason", when, b.label)
			}
		}
		if remote {
			return // The chart wraps the captain’s account instead of drawing shipsLine.
		}
		if w := gfx.TextWidthFace(gs.shipsLine(p), gfx.FaceHeading()); w > 1240 {
			t.Errorf("%s: the line is %d wide", when, w)
		}
	}
	check("alongside")
	gs.keepCompany(p)
	check("in company")
	gs.sendToPort(p)
	at := gs.player.GetPos()
	p.Position = p.Route[len(p.Route)-1]
	check("far away")
	gs.berthPrize(p)
	check("in another port")
	gs.player.SetPos(berthAt(t, gs, p.Port))
	check("in this port")
	gs.player.SetPos(at)
}

func TestDamagedFleetSaveIsRefused(t *testing.T) {
	gs, _ := take(t, ship.Sloop)
	for name, spoil := range map[string]func(*prizeShip){
		"no hands":     func(p *prizeShip) { p.Hands = 0 },
		"too many":     func(p *prizeShip) { p.Hands = 21 },
		"no hull":      func(p *prizeShip) { p.Vessel.H = 0 },
		"no port":      func(p *prizeShip) { p.Port = "" },
		"a leap":       func(p *prizeShip) { p.Route = p.Route[2:] },
		"stolen goods": func(p *prizeShip) { p.Cargo[1] = -1 },
		"more stolen":  func(p *prizeShip) { p.Stolen[2] = p.Cargo[2] + 1 },
		"your own ID":  func(p *prizeShip) { p.ID = gs.player.GetID() },
	} {
		s := gs.snapshot()
		spoil(s.Prizes[0])
		if _, err := s.restore(gs.logger); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// Eight hands must not sail a brig worse under your own command than under
// somebody else's.
func TestTakingCommandNeverSlowsAShip(t *testing.T) {
	for _, hull := range []ship.HullID{ship.Brig, ship.Merchantman, ship.Frigate} {
		own := shipCompany{Hands: 8, hull: hull}
		taken := prizeShip{Vessel: ship.Ship{Hull: hull}, Hands: 8}
		if got, want := own.sailFactor(8), taken.crewShare(); got != want {
			t.Errorf("%v: %.2f under you, %.2f under a prize crew", hull, got, want)
		}
	}
}

func TestYardOfferAndFlagship(t *testing.T) {
	for _, choice := range []string{"sell", "command"} {
		t.Run(choice, func(t *testing.T) {
			gs, p := take(t, ship.Sloop)
			gs.player.SetPos(berthAt(t, gs, p.Port))
			p.Position = p.Route[len(p.Route)-1]
			gs.berthPrize(p)
			p.Bill = 6
			gs.hold.Gold = 50
			gs.openShips(p)
			if p.offer() != 52 || p.salePrice() != 46 || !strings.Contains(gs.shipsLine(p), p.Name) {
				t.Fatalf("unexpected quote for %s: %d", p.Name, p.salePrice())
			}
			if choice == "sell" {
				gs.takeGoods(p)
				press(gs, "X", "X")
				if len(gs.prizes) != 0 || gs.hold.Gold != 96 {
					t.Fatalf("sale left %dg and %d prizes", gs.hold.Gold, len(gs.prizes))
				}
				return
			}
			was, name, hands := gs.flagship, p.Name, gs.company.readyHands()
			gs.hold.Gold = 5
			press(gs, "C")
			if p.Bill != 6 || gs.hold.Gold != 5 || gs.flagName == name {
				t.Fatal("switched without paying")
			}
			gs.hold.Gold = 50
			gs.refreshActionBar()
			for _, b := range gs.buttons {
				if strings.Contains(b.label, "make flagship") {
					gs.tap(b.rect.Min.X+15, b.rect.Min.Y+12)
					break
				}
			}
			if gs.flagName != name || p.Name == name || gs.hold.Gold != 44 || p.Bill != 0 || gs.shownShip() != p || p.ID != gs.ships.id || p.Vessel != was || gs.company.readyHands() != hands || gs.hold.Cargo.Total() != 12 || p.goods() != 0 {
				t.Fatalf("flagship %q, gold %d, cargo %d, spare %+v", gs.flagName, gs.hold.Gold, gs.hold.Cargo.Total(), p)
			}
			reload(t, gs)
			press(gs, "C")
			if gs.flagship != was || p.Name != name || p.goods() != 12 || gs.hold.Gold != 44 {
				t.Fatal("second swap changed a hold or charged twice")
			}
		})
	}
}
