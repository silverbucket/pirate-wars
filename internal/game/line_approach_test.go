package game

import (
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/npc"
)

func atFlank(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/wp-8-flank.sav"); err != nil {
		t.Fatal(err)
	}
	return gs
}

// The same runner works west without cover and turns north behind a decoy.
func TestLineRunnerApproach(t *testing.T) {
	gs := atFlank(t)
	p, r := gs.linePort(), gs.lineRunner()
	route := gs.runnerFlank(p, r)
	direct, ok := gs.npcs.PortStep(r.GetPos(), p, gs.buildOccupancy(), gs.world.IsPassableByBoat)
	if !ok || len(route) < 2 || route[0] == direct || !p.Alongside(route[len(route)-1]) {
		t.Fatal("missing detour", route)
	}
	press(gs, "3", "Space")
	gs.processTick()
	gs.processTick()
	if r.GetPos() != route[0] || gs.lineBrief().title != "Holding back" {
		t.Fatal("no response to furl")
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil || !slices.Equal(route[1:], restored.runnerFlank(restored.linePort(), restored.lineRunner())) {
		t.Fatalf("route changed on reload: %v", err)
	}
	for range 3 {
		gs.processTick()
	}
	guard := gs.navy
	if r.GetPos() != route[1] || tilesApart(r.GetPos(), guard.GetPos()) != 2 {
		t.Fatal("missed the western approach")
	}
	stock, amount := p.Market().Stock(guard.Line.Good), r.TraderAmount()
	gs.processTick()
	if r.GetPos() != route[1] || tilesApart(r.GetPos(), guard.GetPos()) != 1 || r.TraderAmount() != amount {
		t.Fatal("the brig must close the last tile before it can take the cargo")
	}
	gs.processTick()
	if !gs.paused || gs.lineReport != runnerCaught || guard.Line.Seized != amount || p.Market().Stock(guard.Line.Good) != stock {
		t.Fatal(gs.heldNotice)
	}

	gs = atFlank(t)
	r = gs.lineRunner()
	press(gs, "Space")
	gs.processTick()
	gs.processTick()
	if !gs.paused || gs.lineReport != brigTurns || r.GetPos() != route[0] {
		t.Fatal("missing helm order")
	}
	press(gs, "A", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Space")
	for range 3 {
		gs.processTick()
	}
	if r.GetPos().Y >= route[0].Y || r.GetPos().X != route[0].X {
		t.Fatal("runner failed to turn north", r.GetPos())
	}
	if !gs.paused || gs.lineReport != brigReturns || !gs.navy.Line.TurnedBack {
		t.Fatal("brig ignored a larger inbound load", gs.lineBrief())
	}
	press(gs, "3", "Space")
	gs.processTick()
	if !gs.paused || gs.lineReport != runnerCaught || gs.navy.Line.Seized != amount || gs.hold.Cargo.Amount(guard.Line.Good) != 3 {
		t.Fatal("the old decoy still works", gs.heldNotice)
	}
}

func TestLineRunnerReports(t *testing.T) {
	gs := atFlank(t)
	p, r := gs.linePort(), gs.lineRunner()
	route := gs.runnerFlank(p, r)
	if gs.runnerAllowance(r) != 1 || len(route) != 5 {
		t.Fatal("unknown market should allow one extra step", route)
	}
	start := gs.player.GetPos()
	gs.player.SetPos(route[0])
	if detour := gs.runnerFlank(p, r); slices.Contains(detour, route[0]) {
		t.Fatal("preview leads through the player")
	}
	gs.player.SetPos(start)
	for _, stock := range []int{0, 100} {
		s := gs.snapshot()
		for i := range s.Traders {
			tr := &s.Traders[i]
			if tr.Ship.ID != r.GetID() {
				continue
			}
			report := npc.Report{Port: p.GetID(), Tick: s.Tick, FullMarket: true}
			report.Stock[tr.Good] = stock
			tr.News = append(tr.News, report)
			tr.News[0].Stock[tr.Good] = 100 - stock
		}
		restored, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		runner := restored.lineRunner()
		path := restored.runnerFlank(restored.linePort(), runner)
		if (len(path) > 0) != (stock == 0) {
			t.Fatal("detour ignored carried prices", stock, path, restored.runnerAllowance(runner))
		}
	}
	gs.navy.SetPos(route[0])
	if gs.runnerFlank(gs.linePort(), gs.lineRunner()) != nil {
		t.Fatal("still avoiding an absent guard")
	}
}

// Sail the trial with the on-screen orders. Losing the shipment and
// retrying must leave exactly one delivery in the second voyage.
func TestLineEscortOrders(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/wp-8-convoy.sav"); err != nil {
		t.Fatal(err)
	}
	click := func(label string) {
		t.Helper()
		for _, b := range gs.lineButtons() {
			if strings.HasPrefix(b.label, label) && b.enabled {
				at := b.rect.Min.Add(b.rect.Max).Div(2)
				gs.tap(at.X, at.Y)
				return
			}
		}
		t.Fatal("missing order", label, gs.lineBrief())
	}
	run := func(event lineEvent) {
		t.Helper()
		for i := 0; i < 900 && !gs.paused; i++ {
			gs.advanceTravel(60)
		}
		if !gs.paused || gs.lineReport != event {
			t.Fatal("missing decision", event, gs.lineReport, gs.heldNotice)
		}
	}
	start := gs.clock.CurrentTick()
	good := gs.navy.Line.Good
	before := gs.linePort().Market().Stock(good)
	if b := gs.lineBrief(); b.title != "Protect Cordelia" || !strings.Contains(b.body, "16 crates") || !strings.Contains(b.body, "13") {
		t.Fatal(b)
	}
	click("Hold back")
	click("Wait here")
	run(runnerCaught)
	if b := gs.lineBrief(); b.title != "Delivery failed" || gs.navy.Line.Seized != 13 || gs.hold.Cargo.Amount(good) != 16 {
		t.Fatal(b)
	}
	click("Retry trial")
	if !gs.paused || gs.clock.CurrentTick() != start || gs.lineRunner().TraderAmount() != 13 || gs.navy.Line.Seized != 0 {
		t.Fatal("retry did not reset the crossing")
	}
	click("Sail ahead")
	run(brigTurns)
	for range 6 {
		click("Turn left")
	}
	click("Sail this course")
	run(brigReturns)
	tick, pos := gs.clock.CurrentTick(), gs.player.GetPos()
	if !gs.navy.Line.DrewOff || !gs.navy.Line.TurnedBack || gs.brigPursuing() || gs.linePace() != 2 || gs.linePort().Market().Stock(good) != before {
		t.Fatal("missing breakoff", gs.lineBrief())
	}
	for range 900 {
		gs.advanceTravel(60)
	}
	if !gs.paused || tick != gs.clock.CurrentTick() || gs.player.GetPos() != pos {
		t.Fatal("sailed on during the report")
	}
	click("Hold position")
	click("Watch")
	run(runnerLanded)
	if b := gs.lineBrief(); b.title != "Delivery succeeded" || gs.linePort().Market().Stock(good) != before+13 || gs.hold.Cargo.Amount(good) != 16 || gs.player.GetPos() != pos {
		t.Fatal(b, gs.player.GetPos(), pos)
	}
	click("Resume")
	if gs.lineTrial != "" {
		t.Fatal("retry survived the trial")
	}
}

func TestLinePausedSteering(t *testing.T) {
	gs := atFlank(t)
	press(gs, "Space")
	gs.processTick()
	gs.processTick()
	if !gs.paused || !gs.lineSteering() {
		t.Fatal("helm locked at the turn")
	}
	press(gs, "A", "A", "A")
	if !gs.sailingOut() || gs.hookRisk() {
		t.Fatal("repeated taps ignored while paused")
	}
	before := gs.bearing()
	gs.holdHelm(0, 10)
	if gs.bearing() == before || !gs.paused {
		t.Fatal("held rudder ignored while paused")
	}
}

// Same wind, tracks and time. Only the ammunition aboard the sloop changes.
func TestLinePatrolPriorities(t *testing.T) {
	keepView(t)
	for _, load := range []int{3, 16} {
		gs := atTitle(t, t.TempDir(), 9)
		if err := gs.openTrial("../../docs/plan/evidence/wp-8-convoy.sav"); err != nil {
			t.Fatal(err)
		}
		l := &gs.navy.Line
		gs.hold.Cargo.Remove(l.Good, 16-load)
		press(gs, "Space")
		for range 5 {
			gs.processTick()
		}
		if load == 3 {
			if l.Inbound || !l.TurnedBack || gs.paused {
				t.Fatal("the brig abandoned a larger shipment for three crates", *l)
			}
		} else if !gs.paused || gs.lineReport != brigTurns || !l.Inbound {
			t.Fatal("the brig ignored the larger sloop shipment", *l)
		}
	}
}
