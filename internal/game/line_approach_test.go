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
	for range 13 {
		gs.processTick()
	}
	p = gs.linePort()
	if !p.Alongside(r.GetPos()) || !gs.linePanelVisible() || p.Market().Stock(guard.Line.Good) != stock || r.TraderAmount() != amount {
		t.Fatal("lost the runner before unloading")
	}
	gs.processTick()
	if !gs.paused || gs.lineReport != runnerLanded || p.Market().Stock(guard.Line.Good) != stock+amount {
		t.Fatal(gs.heldNotice)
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
	gs := atFlank(t)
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
	if b := gs.lineBrief(); b.title != "Protect Cordelia" || !strings.Contains(b.body, "13 crates") || !strings.Contains(b.body, "Blue arrows") {
		t.Fatal(b)
	}
	click("Sail ahead")
	run(brigTurns)
	click("Stay on course")
	run(runnerCaught)
	if b := gs.lineBrief(); b.title != "Delivery failed" || !strings.Contains(b.body, "13 crates from Cordelia") || gs.navy.Line.Seized != 13 || gs.hold.Cargo.Amount(good) != 3 {
		t.Fatal(b)
	}
	click("Retry trial")
	if !gs.paused || gs.clock.CurrentTick() != start || gs.lineRunner().TraderAmount() != 13 || gs.navy.Line.Seized != 0 {
		t.Fatal("retry did not reset the crossing")
	}
	click("Sail ahead")
	run(brigTurns)
	aim(gs)
	tick, bearing := gs.clock.CurrentTick(), gs.bearing()
	target, turn := gs.escortTarget()
	if turn == 0 || !strings.Contains(gs.lineBrief().body, "green wheel") || gs.bearing() != bearing {
		t.Fatal("missing steering cue or forecast moved the helm", gs.lineBrief())
	}
	gs.tap(target.X, target.Y)
	if !gs.paused || gs.clock.CurrentTick() != tick || !gs.sailingOut() || gs.hookRisk() {
		t.Fatal("steering did not preview a clear turn", gs.lineBrief())
	}
	click("Sail this course")
	run(runnerLanded)
	if b := gs.lineBrief(); b.title != "Delivery succeeded" || gs.linePort().Market().Stock(good) != before+13 || gs.hold.Cargo.Amount(good) != 3 {
		t.Fatal(b)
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
