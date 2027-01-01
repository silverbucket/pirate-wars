package game

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"
)

func lastPowder(t *testing.T) *GameState {
	t.Helper()
	// Coral Gate's location and the relief ship's route belong to chart 3.
	gs := stageRobbery(t, pirateReachOn(t, oldSea(2)), fortPowder, false)
	s := gs.snapshot()
	s.Siege = portSiege{Port: "t069019", Deadline: 20 * economy.TicksPerDay}
	s.Traders[0].Destination = s.Siege.Port
	s.Traders[0].Good = economy.GoodPowder
	s.Cargo[economy.GoodPowder] = 3
	s.Mark.TownID = s.Siege.Port
	s.Company.Captain = "Anne Vale"
	s.Company.Officers[0].XP = 1
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	p := gs.markedPort()
	p.Market().SetStock(economy.GoodPowder, 0, gs.economyCfg)
	gs.changeStanding("French", 20)
	gs.changeStanding("English", -10)
	gs.record(logEntry{PortID: p.GetID(), Event: logEvent(gs.siegeNotice())})
	return gs
}

func TestSiege(t *testing.T) {
	for _, path := range []string{"wait", "escort", "sell"} {
		t.Run(path, func(t *testing.T) {
			gs := lastPowder(t)
			if out := os.Getenv("SIEGE_SAVE"); out != "" && path == "wait" {
				if err := gs.saveVoyage(out); err != nil {
					t.Fatal(err)
				}
			}
			if !gs.siegeBriefing() || gs.portScore(gs.markedPort()) != 20 {
				t.Fatal("missing initial French briefing")
			}
			if path == "escort" {
				press(gs, "H")
				if !gs.fighting() {
					t.Fatal("failed to intervene")
				}
				// Exercise the voyage consequences, substituting only the duel result.
				endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Struck })
				if ViewType == world.ViewTypeShips {
					press(gs, "Escape")
				}
				for range 6 {
					if !gs.inScene() {
						break
					}
					readScene(gs)
					gs.chooseScene(0)
				}
			}
			sold := false
			for range 240 {
				if !gs.siegePending() {
					break
				}
				if gs.paused {
					press(gs, "Space")
				}
				if gs.clock.CurrentTick() == signalTicks && path == "sell" {
					press(gs, "N")
					if !gs.course.Active {
						t.Fatal("could not set course")
					}
				}
				gs.processTick()
				if ViewType != world.ViewTypeMainMap {
					t.Fatalf("unexpected view %d at %d: %v", ViewType, gs.clock.CurrentTick(), gs.scene.Kind)
				}
				if path == "sell" && !sold && !gs.course.Active && gs.adjacentDockTown() == gs.markedPort() {
					press(gs, "Enter", "M", "Down", "3", "V")
					if gs.hold.Cargo.Amount(economy.GoodPowder) != 0 || gs.dockPage != dockPageMerchant {
						t.Fatalf("failed to sell supplies at %d, view %d", gs.clock.CurrentTick(), ViewType)
					}
					t.Logf("Sold at tick %d for a purse of %dg", gs.clock.CurrentTick(), gs.hold.Gold)
					press(gs, "Escape", "Escape")
					sold = true
				}
			}
			want, score, stock := "French", 20+reliefStanding, 6
			if path == "escort" {
				score += 12 // The merchant's rescue also counts for standing.
			}
			if path == "wait" {
				want, score, stock = "English", -10, 3
			}
			if got := countFeats(gs, relievedPort); (got == 1) != (path != "wait") {
				t.Fatalf("%s: %d deeds for the siege", path, got)
			}
			if !gs.siegeDispatch() || gs.siege.helped() != (path != "wait") || gs.siege.Landed != (path == "escort") {
				t.Fatalf("wrong recognition for %s: %+v", path, gs.siege)
			}
			t.Log(gs.siegeResult(), gs.clock.CurrentTick(), gs.activeNotice())
			if !gs.paused || gs.clock.CurrentTick() != gs.siege.Deadline || gs.siege.Assessed != stock || gs.markedPort().GetFlag() != want || gs.portScore(gs.markedPort()) != score {
				t.Fatalf("decision failed: %+v, standing %d", gs.siege, gs.portScore(gs.markedPort()))
			}
			gs.markedPort().Market().SetStock(economy.GoodPowder, 18, gs.economyCfg)
			next, err := gs.snapshot().restore(gs.logger)
			if err != nil || next.siege != gs.siege || next.markedPort().GetFlag() != want || next.portScore(next.markedPort()) != score || next.markedPort().Market().Stock(economy.GoodPowder) != 18 {
				t.Fatal("changing stock after decision or reloading changed history", err)
			}
			if next.renown() != gs.renown() || len(next.deedNews.lines) != 0 {
				t.Fatal("loading told the story again")
			}
			s := gs.snapshot()
			s.Progress.Fame = fame{}
			if old, err := s.restore(gs.logger); err != nil || countFeats(old, relievedPort) != countFeats(gs, relievedPort) {
				t.Fatal("an older save forgot the siege", err)
			}
		})
	}
}

func TestSiegeImport(t *testing.T) {
	keepView(t)
	data, err := os.ReadFile("../../docs/plan/evidence/cf-1-coral-gate.sav")
	if err != nil {
		t.Fatal(err)
	}
	gs := atTitle(t, t.TempDir(), 2)
	gs.importFiles(fstest.MapFS{"coral-gate.sav": {Data: data}})
	press(gs, "Enter")
	if !gs.siegeBriefing() {
		t.Fatalf("no opening briefing, view %d", ViewType)
	}
	press(gs, "Space")
	sailDays(gs, signalTicks)
	press(gs, "N")
	sailDays(gs, 100)
	press(gs, "Enter")
	if gs.dockTown == nil || gs.dockTown.GetID() != gs.siege.Port {
		t.Fatalf("landing failed at %d view %d", gs.clock.CurrentTick(), ViewType)
	}
	press(gs, "Escape")
	if gs.paused {
		press(gs, "Space")
	}
	sailDays(gs, 160)
	press(gs, "Enter", "F")
	if gs.dockPage != dockPageFlags || gs.dockTown.GetFlag() != "English" || gs.portScore(gs.dockTown) != -10 {
		t.Fatalf("transfer missing in Flags, view %d tick %d", ViewType, gs.clock.CurrentTick())
	}
	if gs.saves.failed {
		t.Fatal("could not autosave after the surrender")
	}
}

func TestSiegeTrial(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := atTitle(t, dir, 9)
	if err := gs.openTrial("../../docs/plan/evidence/cf-1-coral-gate.sav"); err != nil {
		t.Fatal(err)
	}
	r := siegePanel()
	gs.refreshActionBar()
	gs.tap(r.Min.X+200, r.Max.Y-16)
	if gs.paused {
		t.Fatal("could not stand by using the briefing")
	}
	sailDays(gs, gs.siege.Deadline)
	if gs.saves.failed || gs.saves.id == "" {
		t.Fatal("no trial checkpoint")
	}
	reloaded := atTitle(t, dir, 9)
	if err := reloaded.openCareer(gs.saves.id, currentSave); err != nil {
		t.Fatal(err)
	}
	port := reloaded.siege.Port
	if reloaded.flagAtReceipt(port, gs.siege.Deadline-1) != "French" || reloaded.flagAtReceipt(port, gs.siege.Deadline) != "English" {
		t.Fatal("old and new verdicts must use the authority in office on the day of receipt")
	}
}

func TestRejectInvalidSiege(t *testing.T) {
	gs := lastPowder(t)
	s := gs.snapshot()
	for _, bad := range []portSiege{
		{Port: "missing", Deadline: 1},
		{Port: gs.towns.AdjacentTown(s.StartingBerth, gs.world).GetID(), Deadline: 1},
		{Port: gs.siege.Port, Deadline: 1, Assessed: 6},
		{Port: gs.siege.Port, Deadline: -1},
	} {
		s.Siege = bad
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted invalid siege %+v", bad)
		}
	}
}

// sailPastCrane uses the same keys as the captain. Fire chain on
// either beam, then turn northwest as soon as the last sail goes.
func sailPastCrane(gs *GameState, stop func(rules.View) bool) {
	press(gs, "H", "1", "D", "D", "D", "D", "D", "D", "5", "5", "Space")
	d := gs.duel
	for d.now.Step < 1800 && !d.fight.Done() && !d.paused && !d.now.Grapple.On {
		v := d.now
		if stop(v) {
			return
		}
		if v.Step == 60/rules.StepSeconds {
			press(gs, "D", "D", "D")
		}
		if v.Foe.S == 0 && d.last.Foe.S > 0 {
			press(gs, "A", "A", "A", "A", "A", "A", "A")
		} else if v.Foe.S > 0 && (v.Aim(rules.Port).Ready() || v.Aim(rules.Starboard).Ready()) {
			gs.handleKeyPress("Space")
		}
		for !gs.advanceDuel(60) {
		}
	}
}

func TestOutsailCrane(t *testing.T) {
	gs := lastPowder(t)
	var stopped, jury bool
	sailPastCrane(gs, func(v rules.View) bool {
		if v.Foe.S != gs.duel.last.Foe.S {
			t.Logf("%.2fs sails %.0f, way %.3f, bearing %.1f, range %.1f", v.Seconds(), v.Foe.S, v.Foe.Speed, rules.Bearing(v.You.Position, v.Foe.Position), v.Range)
		}
		stopped = stopped || v.Foe.S == 0 && v.Foe.Speed == 0
		jury = jury || stopped && v.Foe.S > 0
		return false
	})
	d := gs.duel
	t.Logf("%.2fs %v, hull %.1f vs %.1f, way %.3f vs %.3f, range %.2f", d.now.Seconds(), d.fight.Result().Cause, d.now.You.H, d.now.Foe.H, d.now.You.Speed, d.now.Foe.Speed, d.now.Range)
	if !stopped || !jury || d.now.You.Speed <= 4*d.now.Foe.Speed || d.fight.Result().Cause != rules.Escaped {
		t.Fatalf("failed to break pursuit with chain, sails %.1f, course %.1f", d.now.Foe.S, d.now.You.Heading)
	}
}

// Take the same passage with and without covering fire. A merchant who
// slips past Crane still has to sail to port before the stores change.
func TestReliefOnTheWater(t *testing.T) {
	for _, path := range []string{"protect", "leave"} {
		t.Run(path, func(t *testing.T) {
			gs := lastPowder(t)
			id := gs.pirate.Target
			want, standing := 6, 32
			if path == "protect" {
				sailPastCrane(gs, func(rules.View) bool { return false })
			} else {
				want, standing = 3, 20
				press(gs, "H")
				restart, err := gs.snapshot().restore(gs.logger)
				if err != nil || restart.duel == nil || restart.duel.relief == nil {
					t.Fatalf("missing escort after reload: %v", err)
				}
				gs = restart
				ViewType = world.ViewTypeBattle
				runFromCrane(gs)
			}
			d := gs.duel
			if d.relief != nil && path == "protect" && d.relief.thanks != "French standing +12" {
				t.Fatalf("missing rescue notice: %+v", d.relief)
			}
			if d.relief == nil || d.fight.Result().Cause != rules.Escaped || d.relief.clear != (path == "protect") {
				t.Fatalf("expected escape, got %v relief %+v", d.fight.Result().Cause, d.relief)
			}
			if gs.npcs.GetByID(id).TraderAmount() != want || gs.pirate.Cargo[economy.GoodPowder] != fortPowder-want || gs.portScore(gs.markedPort()) != standing || gs.markedPort().Market().Stock(economy.GoodPowder) != 0 {
				t.Fatalf("wrong split or premature delivery: %v, %v, %v", gs.npcs.GetByID(id).TraderAmount(), gs.pirate.Cargo, gs.portScore(gs.markedPort()))
			}
			press(gs, "Enter")
			next, err := gs.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			gs = next
			ViewType = world.ViewTypeMainMap
			gs.spendRest()
			for range 200 {
				if !gs.siegePending() {
					break
				}
				gs.paused = false
				gs.processTick()
			}
			if gs.siege.Assessed != want {
				t.Fatalf("fort counted %d, want %d", gs.siege.Assessed, want)
			}
			if path == "protect" && (!gs.siege.Landed || gs.portScore(gs.markedPort()) != standing+reliefStanding || !gs.siegeDispatch()) {
				t.Fatalf("escort did not survive reload: %+v", gs.siege)
			}
			t.Log(gs.siegeResult())
		})
	}
}

func TestMerchantNeedsCover(t *testing.T) {
	r := reliefRun{}
	v := rules.View{Range: 3, Foe: rules.ShipView{S: 100}}
	for range 500 {
		r.advance(v, nil)
	}
	if r.lead != 0 {
		t.Fatal("waiting gave a free escape")
	}
	r.advance(v, []rules.Moment{{Kind: rules.Impact, Actor: rules.A}})
	v.Range = 5
	for range 500 {
		r.advance(v, nil)
	}
	if r.lead != rules.StepSeconds {
		t.Fatal("merchant still gained out of range")
	}
	v.Foe.S = 50
	for range 180 {
		r.advance(v, nil)
	}
	if !r.clear {
		t.Fatal("cutting the rig did not open a route")
	}
}

func runFromCrane(gs *GameState) {
	press(gs, "1", "D", "D", "D", "D", "D", "D", "Space")
	for range 1600 {
		if gs.duel.fight.Done() || gs.duel.paused {
			break
		}
		gs.stepDuel()
	}
}

func TestSiegeRetreatAndResupply(t *testing.T) {
	gs := lastPowder(t)
	if gs.siegeTimeLeft() != "20 days left" || gs.helmDate() != "1 Mar 1690 · Age 20" {
		t.Fatalf("opening: %s %s", gs.helmDate(), gs.siegeTimeLeft())
	}
	press(gs, "H")
	runFromCrane(gs)
	if got := gs.reliefDelivery(gs.duel.relief); !strings.Contains(got, "18 days to sell 3 crates") {
		t.Fatalf("bad advice after retreat: %q", got)
	}
	press(gs, "Enter")
	gs.spendRest()
	port := gs.markedPort()
	if gs.portClosed(port) || gs.helmDate() != "3 Mar 1690 · Age 20" || gs.siegeTimeLeft() != "18 days left" {
		t.Fatalf("after retreat: %s %s, port closed %v", gs.helmDate(), gs.siegeTimeLeft(), gs.portClosed(port))
	}
	gs.comparePassages()
	if gs.preview == nil {
		t.Fatalf("no course: %s", gs.activeNotice())
	}
	t.Logf("navigator expects %d days", gs.preview.choices[0].estimate.Days)
	gs.preview = nil
	press(gs, "N", "Space")
	for i := 0; i < gs.siege.Deadline && gs.course.Active && !gs.paused; i++ {
		gs.processTick()
	}
	if gs.adjacentDockTown() != port || !gs.siegePending() {
		t.Fatalf("did not make port: %s, %q, paused %t, view %d", gs.helmDate(), gs.activeNotice(), gs.paused, ViewType)
	}
	press(gs, "Enter")
	t.Logf("docked %s, %s", gs.helmDate(), gs.siegeRow().text)
	if !strings.Contains(gs.siegeRow().subtext, gs.siegeTimeLeft()) {
		t.Fatal("dock missing countdown")
	}
	press(gs, "M", "Down", "3", "V", "Escape", "Escape")
	if gs.paused {
		press(gs, "Space")
	}
	sailDays(gs, 160)
	if gs.siege.Assessed != fortPowder || port.GetFlag() != "French" {
		t.Fatalf("resupply failed: %+v", gs.siege)
	}
}

func TestSiegeLastDay(t *testing.T) {
	gs := lastPowder(t)
	for ticks, want := range map[int]string{8: "1 day left", 7: "less than a day left", 1: "less than a day left"} {
		gs.clock = economy.ClockAt(gs.siege.Deadline - ticks)
		if gs.siegeTimeLeft() != want || !gs.siegePending() {
			t.Errorf("%d ticks: %s", ticks, gs.siegeTimeLeft())
		}
	}
	gs.clock = economy.ClockAt(gs.siege.Deadline)
	if gs.siegePending() {
		t.Fatal("still counting down on the morning of the deadline")
	}
}

func TestSiegeLostShipment(t *testing.T) {
	gs := lastPowder(t)
	gs.siege.Escort = gs.pirate.Target
	gs.npcs.Remove(gs.siege.Escort)
	gs.checkReliefCargo()
	if gs.siege.Escort != "" || gs.siege.Landed {
		t.Fatal("lost merchant still eligible for delivery credit")
	}
}

func TestSiegeCreditAndLayout(t *testing.T) {
	gs := lastPowder(t)
	port := gs.markedPort()
	gs.dockTown = port
	check := func() {
		t.Helper()
		row := gs.siegeRow()
		const room = 680 - 2*overlayPadding - 76
		if gfx.TextWidthFace(row.text, menuLabel) > room || gfx.TextWidthFace(row.subtext, gfx.FaceBody()) > room {
			t.Fatalf("siege row overflows the quay: %q / %q", row.text, row.subtext)
		}
	}
	gs.clock = economy.ClockAt(gs.siege.Deadline - 1)
	check()
	port.Market().SetStock(economy.GoodPowder, fortPowder, gs.economyCfg)
	check()
	gs.siege.Landed = true
	check()
	gs.siege.Landed = false
	gs.siegeTrade(port.GetID(), economy.GoodPowder, 3)
	gs.siegeTrade(port.GetID(), economy.GoodPowder, -3)
	gs.siegeTrade(port.GetID(), economy.GoodRum, 3)
	gs.siege.Assessed = fortPowder
	if gs.siege.helped() {
		t.Fatal("selling and buying back the same cargo earned credit")
	}
	gs.siegeTrade(port.GetID(), economy.GoodPowder, 3)
	gs.siege.Assessed += 3
	if gs.siege.helped() {
		t.Fatal("unneeded cargo earned credit")
	}
	gs.changeStanding(port.GetFlag(), 78)
	gs.clock = economy.ClockAt(gs.siege.Deadline)
	gs.settleSiege()
	check()
	if gs.siege.Award != 2 || !strings.Contains(gs.siegeResult(), "standing +2") {
		t.Fatalf("cap was not reflected in the award: %s", gs.siegeResult())
	}
}
