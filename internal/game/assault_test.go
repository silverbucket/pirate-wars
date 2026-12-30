package game

import (
	"math"
	"os"
	"strings"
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

// A helmsman who only sees the cues on the water. Check the course
// every 25 frames, approach the urgent beach, then turn the loaded side
// towards the lead mark. Miss the first shot on the second pass on purpose.
func sailLanding(gs *GameState, frames, targets int, miss bool) {
	h := gs.harbourFight
	var rudder float64
	trim := 2
	wide := miss
	for i := 0; i < frames && !h.Done() && h.Stopped() < targets; i++ {
		o := rules.LandingOrder{}
		if i%25 == 0 {
			j := 0
			if h.East {
				j = 1
			}
			if !h.Live(j) {
				j = 1 - j
			}
			p := h.Lead(j)
			d := p.Distance(h.At)
			heading := rules.Bearing(h.At, p)
			trim = 2
			if d < 270 {
				side := rules.Port
				if h.Reload[1] < h.Reload[0] || h.Reload[0] == h.Reload[1] && rules.Turn(h.Heading, heading) > 0 {
					side = rules.Starboard
				}
				heading += 90 - 180*float64(side)
				if d < 200 {
					trim = 1
				}
			} else if h.East && (h.At.X-640)*(p.X-640) < 0 && (math.Abs(h.At.X-640) > 60 || h.At.Y < 360) {
				heading = rules.Bearing(h.At, rules.Vec{X: 640, Y: 400})
			}
			rudder = 0
			if turn := rules.Turn(h.Heading, heading); math.Abs(turn) > 8 {
				rudder = math.Copysign(1, turn)
			}
			if s := h.Shell; s != nil && !h.SafeCourse() && s.Age > .35 && rudder == 0 {
				rudder = 1
			}
			if side, _, ok := h.Aim(p); ok && d <= rules.LandingReach && h.Reload[side] == 0 {
				if wide && h.Stopped() == 1 {
					p = h.At.Add(rules.Forward(h.Beam(side) + math.Copysign(21, -rules.Turn(h.Beam(side), rules.Bearing(h.At, p)))).Scale(220))
					wide = false
				}
				o.Fire, o.Aim = true, &p
			}
		}
		o.Rudder = rudder
		o.Trim = max(-1, min(1, trim-h.Trim))
		gs.stepLanding(o)
	}
}

// Take the helm when the lookout calls, even if the tide or the chosen
// side changes the point at which the guns come into range.
func meetEastWave(gs *GameState) {
	press(gs, "J")
	for !gs.paused && gs.clock.CurrentTick() < gs.siege.Deadline {
		gs.processTick()
	}
}

func TestShoreGunnery(t *testing.T) {
	for _, key := range []string{"Q", "E"} {
		t.Run(key, func(t *testing.T) {
			gs := shoreTrial(t)
			press(gs, key, key)
			if b := gs.assaultBrief(); gs.atLanding() || !gs.paused || !strings.Contains(b.body, "Space") || !strings.Contains(b.body, "press "+key) {
				t.Fatal("early orders need visible sailing instructions", b.body)
			}
			untilLanding(t, gs, 5)
			clickOn(gs, gs.assaultButton(key == "Q"))
			// The fixed battery comes within reach before the moving boats.
			if key == "E" {
				if !gs.atLanding() || !gs.harbourFight.briefing || gs.harbourFight.Defend {
					t.Fatal("the battery should be in reach")
				}
				press(gs, "Escape")
			} else if b := gs.assaultBrief(); gs.atLanding() || gs.paused || strings.Contains(b.body, "Space") || !strings.Contains(b.body, "press Q") {
				t.Fatal("the lookout should explain that the boats are still approaching", b.body)
			}
			untilLanding(t, gs, 16)
			for wave := range 2 {
				if wave == 1 {
					meetEastWave(gs)
					if gs.activeNotice() != eastInRange+" · Space to resume" {
						t.Fatal(gs.activeNotice())
					}
				}
				press(gs, key)
				if !gs.atLanding() || !gs.harbourFight.briefing {
					t.Fatal("each beach needs a frozen plan", wave)
				}
				if wave == 0 {
					press(gs, "Enter")
				} else {
					clickOn(gs, startLandingButton)
				}
				if !gs.atLanding() || gs.harbourFight.briefing || gs.siege.Assault.Shots[wave] != 0 {
					t.Fatal("orders must begin a fight without dealing damage", gs.activeNotice())
				}
				sailLanding(gs, 2200, 2, true)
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
		press(gs, key, "Enter")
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

func TestShoreEnglishWithdrawal(t *testing.T) {
	for _, partial := range []bool{false, true} {
		gs := shoreTrial(t)
		untilLanding(t, gs, 16)
		press(gs, "E", "Enter")
		if partial {
			sailLanding(gs, 2400, 1, false)
		}
		gs.endLanding()
		untilLanding(t, gs, firstLanding)
		if !gs.siege.batteryVolley(0) || gs.siege.Award != gs.siege.Assault.Shots[0] {
			t.Fatal("west landing", gs.siege)
		}
		reloadBlockade(t, gs)
		press(gs, "J")
		untilLanding(t, gs, 96)
		press(gs, "E", "Enter")
		gs.endLanding()
		untilLanding(t, gs, gs.siege.Deadline)
		if gs.defenceReport().success || gs.markedPort().GetFlag() != "English" || partial != (gs.siege.Award == 1) {
			t.Fatal(gs.defenceReport(), gs.siege)
		}
	}
}

func TestShoreMixed(t *testing.T) {
	gs := shoreTrial(t)
	untilLanding(t, gs, 16)
	press(gs, "Q", "Enter")
	sailLanding(gs, 2400, 1, false)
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
	press(gs, "E", "Enter")
	sailLanding(gs, 2400, 2, false)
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
	if !gs.atLanding() || !gs.harbourFight.briefing {
		t.Fatal("the plan should open before the battle")
	}
	tick, rounds := gs.clock.CurrentTick(), gs.roundsAboard()
	press(gs, "Q", "Q", "Space", "P")
	gs.tap(640, 280) // Inside the broadside arc.
	if h := gs.harbourFight; h == nil || !h.briefing || h.Time != 0 || h.Rounds != rounds || gs.clock.CurrentTick() != tick {
		t.Fatal("stray orders started the fight during the briefing")
	}
	clickOn(gs, backLandingButton)
	if gs.atLanding() || !gs.paused || gs.siege.Assault.Side != "" || gs.hold.Cargo.Amount(economy.GoodPowder) != 6 {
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
	press(gs, "E", "Escape", "Enter", "M", "Down", "3", "V", "V", "Escape", "Escape")
	if gs.siege.Assault.Side != "French" || gs.heldNotice != "" || gs.atLanding() {
		t.Fatal("a pending English order survived supplying the French", gs.heldNotice)
	}

	gs = shoreTrial(t)
	press(gs, "3", "Space")
	sailDays(gs, 6)
	if gs.course.Active || gs.player.GetPos() != start {
		t.Fatal("the watch overruled the captain")
	}
}
