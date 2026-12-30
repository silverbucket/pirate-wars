package game

import (
	"os"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"
)

const assaultFile = "../../docs/plan/evidence/coral-campaign.sav"

func TestShoreTrial(t *testing.T) {
	if os.Getenv("WRITE_SHORE_TRIAL") == "1" {
		keepView(t)
		gs := lastPowder(t)
		gs.setPirates()
		gs.player.SetPos(at(68, 22))
		gs.player.SetHeading(common.FacingN)
		gs.player.SetSail(sailing.SailFull)
		gs.startCourse()
		gs.surveyAround(gs.player.GetPos())
		gs.siege = portSiege{Port: coralGate, Deadline: lastLanding, Assault: shoreAssault{Active: true}}
		gs.hold.Cargo.Set(economy.GoodPowder, 6)
		gs.history = nil
		gs.record(logEntry{Event: "The English are landing at Coral Gate. We have six crates of powder.", PortID: coralGate})
		s := gs.snapshot()
		s.Traders[0].Amount = 2
		next, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		if err := next.saveVoyage(assaultFile); err != nil {
			t.Fatal(err)
		}
	}
	gs := shoreTrial(t)
	untilLanding(t, gs, lastLanding)
	if gs.siege.Award != 0 || gs.markedPort().GetFlag() != "English" || !gs.siege.batteryVolley(1) || gs.markedPort().Market().Stock(economy.GoodPowder) != 0 {
		t.Fatal(gs.siege, gs.siegeResult())
	}
}

func shoreTrial(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial(assaultFile); err != nil {
		t.Fatal(err)
	}
	return gs
}

func untilLanding(t *testing.T, gs *GameState, tick int) {
	t.Helper()
	for gs.clock.CurrentTick() < tick {
		if gs.paused {
			press(gs, "Space")
		}
		gs.processTick()
		if ViewType != world.ViewTypeMainMap {
			t.Fatalf("left sea at tick %d, view %d", gs.clock.CurrentTick(), ViewType)
		}
	}
}

// Fixed inputs through the same simulation as the helm, in 60 Hz frames.
// No target tracking. The west pass turns north to bring the other guns
// around. The east pass disables the escort and clears the pier to the south.
func sailLanding(gs *GameState, frames int, miss bool) {
	h := gs.harbourFight
	for i := 0; i < frames && !h.Done(); i++ {
		var o rules.LandingOrder
		turn := func(start, duration int, dir float64) {
			if i >= start && i < start+duration {
				o.Rudder = dir
			}
		}
		guns := func(port, starboard int) {
			if i == port {
				o.Fire, o.Side = true, rules.Port
			}
			if i == starboard {
				o.Fire, o.Side = true, rules.Starboard
			}
		}
		if miss {
			guns(2, 5)
		}
		if i == 155 {
			o.Trim--
		}
		switch {
		case !h.East && h.Defend:
			guns(306, 466)
			turn(307, 159, 1)
			if i == 468 || i == 870 {
				o.Trim++
			}
			if i == 749 {
				o.Trim--
			}
			guns(-1, 1050)
			turn(1051, 159, -1)
			if i == 1210 {
				o.Fire, o.Aim = true, &rules.Vec{X: 1055, Y: 342}
			}
		case !h.East:
			guns(620, 460)
			turn(461, 159, 1)
			if i == 621 || i == 870 {
				o.Trim++
			}
			if i == 750 {
				o.Trim--
			}
			guns(1310, 1470)
			turn(1311, 159, -1)
		case h.Defend:
			guns(491, 331)
			turn(332, 159, -1)
			if i == 492 || i == 953 {
				o.Trim--
			}
			turn(493, 159, -1)
			guns(-1, 652)
			turn(653, 159, 1)
			if i == 706 || i == 707 || i == 1081 {
				o.Trim++
			}
			guns(1470, 1310)
			turn(1311, 159, -1)
		default:
			guns(460, 331)
			turn(461, 159, -1)
			guns(-1, 620)
			turn(621, 10, -1)
			turn(835, 10, 1)
			if i == 621 || i == 1081 {
				o.Trim++
			}
			if i == 953 {
				o.Trim--
			}
			guns(1485, 1325)
			turn(1326, 159, 1)
		}
		gs.stepLanding(o)
	}
}

func TestShoreGunnery(t *testing.T) {
	for _, key := range []string{"Q", "E"} {
		t.Run(key, func(t *testing.T) {
			gs := shoreTrial(t)
			press(gs, key)
			if gs.atLanding() || gs.confirmingVolley() {
				t.Fatal("joined from beyond the harbour")
			}
			untilLanding(t, gs, 16)
			for wave := range 2 {
				if wave == 1 {
					press(gs, "J")
					untilLanding(t, gs, 96)
				}
				press(gs, key)
				if wave == 0 {
					press(gs, key)
				}
				if !gs.atLanding() || gs.siege.Assault.Shots[wave] != 0 {
					t.Fatal("orders must begin a fight without dealing damage", gs.activeNotice())
				}
				sailLanding(gs, 2200, true)
				h := gs.harbourFight
				if !h.Done() || h.Stopped() != 2 {
					t.Fatal("failed to recover after missing", wave, h.Hits, h.Hull)
				}
				gs.endLanding()
				if gs.shotBlocked(key == "Q") == "" || gs.roundsAboard() != h.Rounds || gs.flagship.H != h.Hull {
					t.Fatal("combat result lost")
				}
				reloadBlockade(t, gs)
				untilLanding(t, gs, gs.siege.landingDue(gs.clock.CurrentTick()))
			}
			if !gs.siegeDispatch() || !gs.defenceReport().success {
				t.Fatal("missing campaign dispatch")
			}
			reloadBlockade(t, gs)
			if gs.markedPort().GetFlag() != gs.siege.Assault.Side || gs.siege.Award != 6 || gs.standing("English").Score != map[string]int{"Q": -16, "E": -4}[key] || gs.standing("French").Score != map[string]int{"Q": 26, "E": 14}[key] {
				t.Fatal(gs.siege, gs.siegeResult())
			}
		})
	}
}

func TestShoreExposed(t *testing.T) {
	for _, key := range []string{"Q", "E"} {
		gs := shoreTrial(t)
		untilLanding(t, gs, 16)
		press(gs, key, key)
		h := gs.harbourFight
		for i := 0; i < 2400 && !h.Done(); i++ {
			gs.stepLanding(rules.LandingOrder{Fire: true, Side: rules.Battery(i % 2), Trim: -1})
		}
		gs.endLanding()
		if h.Stopped() != 0 || gs.flagship.H > 15 || gs.roundsAboard() >= 216 || !gs.siege.Assault.Fought[0] {
			t.Fatal("stationary fire should force a costly withdrawal", h.Landing)
		}
		reloadBlockade(t, gs)
		if gs.shotBlocked(key == "Q") == "" {
			t.Fatal("retried the landing")
		}
		untilLanding(t, gs, firstLanding)
		if gs.siege.Award != 0 {
			t.Fatal("credit for blind fire")
		}
	}
}

func TestShoreMixed(t *testing.T) {
	gs := shoreTrial(t)
	untilLanding(t, gs, 16)
	press(gs, "Q", "Q")
	sailLanding(gs, 550, false)
	gs.endLanding()
	if gs.siege.Assault.Shots[0] != 1 {
		t.Fatal("expected one launch down")
	}
	press(gs, "Enter", "M", "Down", "Right", "V", "Escape", "Escape")
	untilLanding(t, gs, firstLanding)
	if gs.siege.Award != 3 || !gs.siege.Assault.Repelled || gs.siege.Assault.Spent != 2 {
		t.Fatal(gs.siege)
	}
}

func TestShoreRelief(t *testing.T) {
	gs := shoreTrial(t)
	untilLanding(t, gs, 16)
	press(gs, "E", "E")
	sailLanding(gs, 1600, false)
	gs.endLanding()
	untilLanding(t, gs, 96)
	reloadBlockade(t, gs)
	m := gs.markedPort().Market()
	const ammo = economy.GoodPowder
	if m.Stock(ammo) != 2 {
		t.Fatal("the merchant should have delivered two crates")
	}
	gold := gs.hold.Gold
	press(gs, "Enter", "M", "Down", "A", "B")
	if gs.dockPage != dockPageMerchant || gs.hold.Gold != gold || m.Stock(ammo) != 2 {
		t.Fatal("the captain bought the relief shipment", m.Stock(ammo), gs.hold.Gold)
	}
	press(gs, "Escape", "Escape")
	untilLanding(t, gs, lastLanding)
	if !gs.siege.batteryVolley(1) || m.Stock(ammo) != 0 || gs.siege.Award != 3 {
		t.Fatal("the second landing should cost England a boat", gs.siege)
	}
}

func TestShoreBoatReserve(t *testing.T) {
	gs := harbourStart(t, false)
	port := gs.offshorePort()
	m := port.Market()
	const ammo = economy.GoodPowder
	gs.siege = portSiege{Port: port.GetID(), Deadline: lastLanding, Supplied: 1, Assault: shoreAssault{Active: true, Side: "French"}}
	for gs.clock.CurrentTick() < firstLanding {
		gs.clock.Tick()
	}
	gs.hold.Gold = 200
	m.SetStock(ammo, 5, gs.economyCfg)
	m.SetStock(economy.GoodRum, 5, gs.economyCfg)
	press(gs, "Enter")
	if !gs.orderBoat.Buy {
		press(gs, "B")
	}
	press(gs, "2", "A", "L", "1")
	if gs.orderBoat.load()[ammo] != 3 || m.Stock(ammo) != 5 {
		t.Fatal("the merchant should offer only the surplus", gs.orderBoat)
	}
	press(gs, "Enter")
	if !gs.boatAway() {
		t.Fatal("the mixed order did not sail")
	}
	// Another buyer takes two crates during the crossing. Only
	// the captain’s original delivery remains for sale.
	m.SetStock(ammo, 3, gs.economyCfg)
	for i := 0; i < 60 && gs.boatAway() && !gs.crossing.Returning; i++ {
		sailTick(gs)
	}
	if m.Stock(ammo) != 2 || gs.siege.Supplied != 0 || m.Stock(economy.GoodRum) != 0 {
		t.Fatal("mixed order took reserved powder or lost its other cargo", gs.siege)
	}
	for gs.clock.CurrentTick() < lastLanding {
		gs.clock.Tick()
	}
	if n, _, _ := gs.quoteBuy(m, ammo, -1); n != 2 {
		t.Fatal("reservation outlasted the landing", n)
	}
}

func TestShoreSupply(t *testing.T) {
	for _, amount := range []int{1, 6} {
		gs := shoreTrial(t)
		press(gs, "N")
		if gs.paused {
			press(gs, "Space")
		}
		sailDays(gs, 30)
		if gs.adjacentDockTown() != gs.markedPort() {
			t.Fatal("failed to approach", gs.player.GetPos(), gs.clock.CurrentTick(), gs.activeNotice())
		}
		press(gs, "Enter", "M", "Down")
		if amount == 6 {
			press(gs, "3")
		}
		press(gs, "V")
		if gs.siege.Assault.Side != "" || gs.siege.Supplied != 0 {
			t.Fatal("unconfirmed arms sale")
		}
		press(gs, "V", "Escape", "Escape")
		if gs.standing("English").Score != -16 {
			t.Fatal("missing political cost")
		}
		if gs.siege.Supplied != min(3, amount) {
			t.Fatalf("sold %d of %d", gs.siege.Supplied, amount)
		}
		untilLanding(t, gs, firstLanding)
		a := gs.siege.Assault
		if a.Spent != min(amount, 3) || a.Repelled != (amount == 6) || gs.siege.Deadline != lastLanding+min(amount, 4)*economy.TicksPerDay {
			t.Fatalf("first attack %+v", gs.siege)
		}
		reloadBlockade(t, gs)
		if amount == 6 {
			press(gs, "Enter", "M", "Down", "V", "Escape", "Escape")
		}
		untilLanding(t, gs, gs.siege.Deadline-1)
		if gs.assaultRange(true) <= 3 {
			t.Fatal("west berth covers both landings")
		}
		untilLanding(t, gs, gs.siege.Deadline)
		reloadBlockade(t, gs)
		if gs.standing("English").Score != -16 || amount == 6 && gs.siege.Award != 6 || gs.siege.helped() != (amount == 6) || gs.siege.held() != (amount == 6) {
			t.Fatalf("supply %d: %+v", amount, gs.siege)
		}
	}
}

func TestShoreSaveValidation(t *testing.T) {
	gs := shoreTrial(t)
	for _, bad := range []shoreAssault{{Active: true, Side: "English"}, {Active: true, Shots: [2]int{3, 0}, Side: "French", Ready: 8}, {Active: true, Shots: [2]int{0, 1}, Side: "French", Ready: 8}, {Active: true, Spent: -1}, {Ready: 8}} {
		s := gs.snapshot()
		s.Siege.Assault = bad
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

func TestShoreOpeningOrders(t *testing.T) {
	gs := shoreTrial(t)
	start := gs.player.GetPos()
	if !gs.paused || !gs.course.Active || gs.player.GetSail() == sailing.SailFurled {
		t.Fatal("the opening needs a course under sail")
	}
	press(gs, "Space")
	for range firstLanding {
		gs.processTick()
		if gs.paused {
			break
		}
	}
	if !gs.paused || gs.player.GetPos() == start || !gs.atWestBerth() || gs.shotBlocked(true) != "" || gs.shotBlocked(false) != "" {
		t.Fatal("the watch must bring both targets into range before asking for orders", gs.clock.CurrentTick(), gs.player.GetPos())
	}
	clickOn(gs, gs.assaultButton(true))
	if !gs.confirmingVolley() {
		t.Fatal("a shot needs confirmation")
	}
	press(gs, "Space")
	if gs.siege.Assault.Side != "" || gs.hold.Cargo.Amount(economy.GoodPowder) != 6 {
		t.Fatal("cancel fired a shot")
	}
	untilLanding(t, gs, firstLanding)
	if !gs.canRoundPier() {
		t.Fatal("no way to reach the eastern landing")
	}
	clickOn(gs, gs.assaultButtons()[2].rect)
	if gs.paused || !gs.course.Active {
		t.Fatal("the order should get the ship under way")
	}
	untilLanding(t, gs, 96)
	if gs.shotBlocked(true) != "" || gs.shotBlocked(false) != "" {
		t.Fatal("the eastern course left the guns out of range")
	}

	gs = shoreTrial(t)
	press(gs, "Space")
	for i := 0; i < firstLanding && !gs.paused; i++ {
		gs.processTick()
	}
	press(gs, "E", "Enter", "M", "Down", "3", "V", "V", "Escape", "Escape")
	if gs.siege.Assault.Side != "French" || gs.heldNotice != "" || gs.confirmingVolley() {
		t.Fatal("a pending English order survived supplying the French", gs.heldNotice)
	}

	gs = shoreTrial(t)
	press(gs, "3", "Space")
	sailDays(gs, 6)
	if gs.course.Active || gs.player.GetPos() != start {
		t.Fatal("the watch overruled the captain")
	}
}
