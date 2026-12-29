package game

import (
	"maps"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func atLine(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/wp-8-patrol.sav"); err != nil {
		t.Fatal(err)
	}
	if !gs.onStation(gs.markedPort()) || gs.navy.Line.Good != economy.GoodPowder {
		t.Fatal("missing patrol")
	}
	return gs
}

func approachLine(gs *GameState) {
	press(gs, "Space")
	for range 4 {
		gs.processTick()
	}
}

func TestLinePhysicalRelief(t *testing.T) {
	gs := atLine(t)
	p := gs.markedPort()
	g := gs.navy.Line.Good
	before := p.Market().Stock(g)
	imports := gs.imports[p.GetID()]
	approachLine(gs)
	if !gs.paused || !gs.underInspection(p) || gs.navyRange() != 1 || gs.navy.Line.Carried != 6 {
		t.Fatal("no demand alongside")
	}
	if gs.lineBrief().key != "A" {
		t.Fatalf("missing escape order: %+v", gs.lineBrief())
	}
	press(gs, "A", "Space")
	for range 4 {
		gs.processTick()
	}
	if !gs.paused || !strings.Contains(gs.heldNotice, "got through") || gs.adjacentDockTown() != p || gs.underInspection(p) {
		t.Fatalf("arrival %q %v", gs.heldNotice, gs.player.GetPos())
	}
	press(gs, "Enter")
	if gs.dockTown != p || p.Market().Stock(g) != before || gs.standing("Spanish").Score != 0 {
		t.Fatal("arrival changed stock or standing")
	}
	press(gs, "M", "Down", "V", "V")
	if gs.standing("Spanish").Score != 0 || gs.navy.Line.Sold != 2 {
		t.Fatal("premature reward")
	}
	press(gs, "V")
	if gs.standing("Spanish").Score != 12 || gs.patents[factionIndex("Spanish")].Service != 1 || !strings.Contains(gs.lineReceipt(), "relieved") {
		t.Fatal("relief was not recognized", gs.lineReceipt())
	}
	press(gs, "3", "V")
	if p.Market().Stock(g) != before+6 || gs.hold.Cargo.Amount(g) != 0 || gs.imports[p.GetID()] != imports+6 || gs.standing("Spanish").Score != 12 {
		t.Fatal("repeated relief or missing stock")
	}
	reloadBlockade(t, gs)
	if !gs.navy.Line.Rewarded || gs.imports[gs.navy.Line.Port] != imports+6 {
		t.Fatal("lost relief or imports on reload")
	}
}

func TestLineSeizureAndReturn(t *testing.T) {
	gs := atLine(t)
	g := gs.navy.Line.Good
	gs.hold.Cargo.Add(economy.GoodRum, 2)
	gs.hold.Cargo.SetStolen(g, 3)
	approachLine(gs)
	if !gs.paused || gs.hold.Cargo.Amount(g) != 6 || gs.navy.Line.Seized != 0 {
		t.Fatal("contact seized the load")
	}
	reloadBlockade(t, gs)
	if gs.navy.Line.Inspection != inspectionTicks {
		t.Fatal("lost the pending search")
	}
	press(gs, "3", "Space")
	gs.processTick()
	if !gs.paused || gs.navy.Line.Seized != 6 || gs.linePort() != nil || gs.hold.Cargo.Amount(g) != 0 || gs.hold.Cargo.TotalStolen() != 0 || gs.hold.Cargo.Amount(economy.GoodRum) != 2 {
		t.Fatal("wrong cargo seized", gs.navy.Line)
	}
	reloadBlockade(t, gs)
	home := gs.towns.GetByID(gs.navy.Station)
	before := home.Market().Stock(g)
	for range 1200 {
		if gs.navy == nil {
			break
		}
		if home.Market().Stock(g) != before || gs.navy.Line.Seized != 6 {
			t.Fatal("cargo delivered offshore")
		}
		gs.wind.Tick()
		gs.navyTick()
	}
	if gs.navy != nil || home.Market().Stock(g) != before+6 {
		t.Fatal("brig failed to bring the load home")
	}
}

func TestLineLureAndExpiry(t *testing.T) {
	gs := atLine(t)
	p := gs.markedPort()
	approachLine(gs)
	gs.player.SetHeading(common.FacingE)
	gs.wind.Facing = common.FacingE
	gs.paused = false
	for range 15 {
		gs.processTick()
		if !gs.onStation(p) {
			break
		}
	}
	if gs.onStation(p) || gs.navy.Line.Seized != 0 || gs.hold.Cargo.Amount(economy.GoodPowder) != 6 || !strings.Contains(gs.portWaters(p), "open") {
		t.Fatalf("no gap at %v %v", gs.navy.GetPos(), gs.player.GetPos())
	}
	gs.clock = economy.ClockAt(2*economy.TicksPerMonth - 1)
	gs.calendarAndMarkets()
	if gs.linePort() != nil || gs.navy == nil || gs.navy.Line.Port != p.GetID() {
		t.Fatal("orders did not expire or returning patrol was double booked")
	}
}

func TestLinePapersAndCapacity(t *testing.T) {
	for _, papers := range []bool{false, true} {
		gs := atLine(t)
		if papers {
			gs.changeStanding("Dutch", 60)
			for range 3 {
				gs.honour("Dutch")
			}
		} else {
			gs.hold.Cargo.SetCapacity(80)
			gs.hold.Cargo.Add(economy.GoodPowder, 60)
		}
		approachLine(gs)
		if papers {
			if gs.paused || !gs.navy.Line.Cleared {
				t.Fatal("patent ignored")
			}
			reloadBlockade(t, gs)
			if gs.patents[factionIndex("Dutch")].PassageYear != 1 {
				t.Fatal("passage not spent")
			}
			gs.navy.Line.Cleared = false
			gs.navyTick()
			if gs.navy.Line.Inspection == 0 {
				t.Fatal("duplicate exemption")
			}
		} else {
			press(gs, "Space")
			for range inspectionTicks {
				gs.processTick()
			}
			if gs.navy.Line.Seized != ship.Brig.Specs().Hold || gs.hold.Cargo.Amount(economy.GoodPowder) != 66-ship.Brig.Specs().Hold {
				t.Fatal("capacity not respected")
			}
		}
	}
}

func TestLineTargetsAndSaves(t *testing.T) {
	gs := atLine(t)
	for m, want := range []string{"", "Dutch", "English", "", "", "", "", "Spanish", "French", "", "", ""} {
		if lineFlag(m) != want {
			t.Fatal(m)
		}
	}
	first := dock.NearbyPorts(gs.startingBerth, gs.world, gs.towns, "")
	gs.imports = nil
	for _, passage := range first {
		p := passage.Port
		gs.landImports(p.GetID(), 200)
		if flag := rivalFlag(p.GetFlag()); flag != "" && gs.lineTarget(flag) == p {
			t.Fatal("opening port selected")
		}
	}
	gs.landImports(gs.navy.Line.Port, 100)
	if gs.lineTarget(gs.navy.flag) != gs.markedPort() {
		t.Fatal("largest importer skipped")
	}
	s := gs.snapshot()
	gs.landImports(gs.navy.Line.Port, 10)
	if maps.Equal(s.Imports, gs.imports) {
		t.Fatal("snapshot shares import ledger")
	}
	s.Navy.Line.Seized = ship.Brig.Specs().Hold + 1
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("overloaded brig restored")
	}
	gs.navy = nil
	gs.imports = nil
	gs.player.SetSail(sailing.SailFurled)
	s = gs.snapshot()
	if _, err := s.restore(gs.logger); err != nil {
		t.Fatal("legacy voyage without orders or ledger", err)
	}
}

// Watch a real market month, launch, loaded runner and interception.
// No staged orders, positions, imports or cargo.
func TestLineCareerRunner(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	for range economy.TicksPerMonth - 1 {
		gs.worldTick()
	}
	p := gs.lineTarget("Dutch")
	if p == nil || gs.imports[p.GetID()] == 0 {
		t.Fatal("no imports")
	}
	gs.worldTick()
	if gs.linePort() != p || gs.onStation(p) {
		t.Fatal("brig skipped its crossing")
	}
	before := p.Market().Stock(economy.GoodPowder)
	for range economy.TicksPerMonth - 1 {
		gs.worldTick()
		if gs.navy.Line.Seized > 0 {
			break
		}
	}
	l := gs.navy.Line
	r := gs.npcs.GetByID(l.Runner)
	if l.Seized == 0 || r == nil || tilesApart(gs.navy.GetPos(), r.GetPos()) != 1 || r.TraderAmount() != 0 || p.Market().Stock(l.Good) != before {
		t.Fatalf("bad seizure %+v", l)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestLineRunnerGap(t *testing.T) {
	keepView(t)
	for _, lure := range []bool{false, true} {
		gs := atTitle(t, t.TempDir(), 9)
		if err := gs.openTrial("../../docs/plan/evidence/wp-8-runner.sav"); err != nil {
			t.Fatal(err)
		}
		p := gs.linePort()
		r := gs.lineRunner()
		g := gs.navy.Line.Good
		before := p.Market().Stock(g)
		cargo := r.TraderAmount()
		if !lure {
			press(gs, "3")
		}
		press(gs, "Space")
		gap := false
		for range 24 {
			gs.processTick()
			if gs.linePort() != nil && !gs.onStation(p) {
				gap = true
			}
			if gs.paused && gs.lineReport == brigTurns && lure {
				if !gs.linePanelVisible() || gs.lineBrief().key != "A" {
					t.Fatalf("missing turn: %+v", gs.lineBrief())
				}
				press(gs, "A", "Space")
			}
			if gs.paused {
				break
			}
			if p.Market().Stock(g) != before {
				t.Fatal("stock changed before delivery")
			}
		}
		t.Log(r.GetName(), gs.clock.CurrentTick(), gs.heldNotice, gs.player.GetPos())
		if !gs.paused || !strings.Contains(gs.heldNotice, r.GetName()) {
			t.Fatal("the outcome was not signalled")
		}
		if lure {
			if !gap || gs.navy.Line.Seized != 0 || p.Market().Stock(g) != before+cargo || r.Shipment() != gs.navy.Line.Leg+1 || gs.standing(p.GetFlag()).Score != 0 {
				t.Fatal("merchant did not deliver through the gap", gs.navy.Line)
			}
		} else if gs.navy.Line.Seized != cargo || p.Market().Stock(g) != before || r.TraderAmount() != 0 {
			t.Fatal("guard failed to cut off cargo")
		}
	}
}

func TestLineWaitsForHelm(t *testing.T) {
	keepView(t)
	for _, turn := range []bool{false, true} {
		gs := atTitle(t, t.TempDir(), 9)
		if err := gs.openTrial("../../docs/plan/evidence/wp-8-runner.sav"); err != nil {
			t.Fatal(err)
		}
		click := func(i int) {
			t.Helper()
			if !gs.linePanelVisible() {
				t.Fatal("missing helm panel", gs.activeNotice())
			}
			buttons := gs.lineButtons(gs.lineBrief())
			if i < 0 {
				i = len(buttons) - 1
			}
			r := buttons[i].rect
			gs.tap(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
		}
		frames := func(n int) {
			for range n {
				gs.advanceTravel(60)
			}
		}
		start := gs.clock.CurrentTick()
		click(-1)
		frames(149)
		if gs.paused || gs.clock.CurrentTick() != start+1 {
			t.Fatal("approach did not take 2.5 seconds")
		}
		frames(1)
		if !gs.paused || gs.lineReport != brigTurns {
			t.Fatal("no decision at the line")
		}
		frames(600)
		if gs.clock.CurrentTick() != start+2 {
			t.Fatal("the game sailed on without orders")
		}
		if turn {
			click(0)
			if !gs.paused || !gs.sailingOut() {
				t.Fatal("turn did not redraw a course beyond the line")
			}
		}
		click(-1)
		frames(7 * 75)
		want := lineSearch
		if turn {
			want = runnerLanded
		}
		if !gs.paused || gs.lineReport != want || !gs.linePanelVisible() {
			t.Fatalf("turn %t: got %d, want %d, %s", turn, gs.lineReport, want, gs.heldNotice)
		}
	}
}

func TestLineInspectionDeadline(t *testing.T) {
	gs := atLine(t)
	press(gs, "Space")
	for range 5 * 60 {
		gs.advanceTravel(60)
	}
	if !gs.paused || gs.lineReport != lineSearch || gs.searchSeconds() != 7.5 {
		t.Fatal("missing search deadline", gs.heldNotice, gs.searchSeconds())
	}
	press(gs, "Space")
	for range 449 {
		gs.advanceTravel(60)
	}
	if gs.navy.Line.Seized != 0 || gs.searchSeconds() >= .02 {
		t.Fatal("cargo lost early", gs.searchSeconds())
	}
	gs.advanceTravel(60)
	if !gs.paused || gs.lineReport != lineLoss || !gs.linePanelVisible() || gs.navy.Line.Seized != 6 {
		t.Fatal("search did not conclude at deadline", gs.heldNotice)
	}
}
