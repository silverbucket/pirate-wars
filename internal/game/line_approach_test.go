package game

import (
	"slices"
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

// The same ship seeks the western berth or cuts north behind a decoy.
// Check the actual manifest and exchange as well as the lookout's report.
func TestLineRunnerApproach(t *testing.T) {
	for _, order := range []string{"hold back", "draw away", "yield"} {
		t.Run(order, func(t *testing.T) {
			gs := atFlank(t)
			p, r, l := gs.linePort(), gs.lineRunner(), &gs.navy.Line
			route := gs.runnerFlank(p, r)
			direct, ok := gs.npcs.PortStep(r.GetPos(), p, gs.buildOccupancy(), gs.world.IsPassableByBoat)
			if !ok || len(route) < 2 || route[0] == direct || !p.Alongside(route[len(route)-1]) {
				t.Fatal("expected a detour to an open berth", route)
			}
			prev := r.GetPos()
			for _, at := range route {
				if !gs.world.InOcean(at) || tilesApart(prev, at) != 1 || tilesApart(at, p.GetPos()) > tilesApart(prev, p.GetPos()) ||
					tilesApart(at, gs.navy.GetPos()) <= 2 || gs.buildOccupancy().IsOccupied(at, r.GetID()) {
					t.Fatal("unsafe leg", prev, at)
				}
				prev = at
			}
			stock, amount := p.Market().Stock(l.Good), r.TraderAmount()
			click := func(index int) {
				t.Helper()
				if !gs.linePanelVisible() {
					t.Fatal("lost the helm")
				}
				buttons := gs.lineButtons()
				if index < 0 {
					index = len(buttons) - 1
				}
				at := buttons[index].rect
				gs.tap(at.Min.X+at.Dx()/2, at.Min.Y+at.Dy()/2)
			}
			if order == "hold back" {
				click(2)
			}
			click(-1)
			gs.processTick()
			gs.processTick()
			if r.GetPos() != route[0] || r.TraderAmount() != amount {
				t.Fatal("runner ignored the buoy", r.GetPos())
			}
			restored, err := gs.snapshot().restore(gs.logger)
			if err != nil || !slices.Equal(gs.runnerFlank(p, r), restored.runnerFlank(restored.linePort(), restored.lineRunner())) {
				t.Fatalf("route changed across reload: %v", err)
			}
			if order != "hold back" {
				if !gs.paused || gs.lineReport != brigTurns {
					t.Fatal("missing turn")
				}
				if order == "draw away" {
					press(gs, "A", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Space")
				} else {
					click(2)
					click(-1)
				}
			}
			// The next leg depends on whether the brig took the bait.
			for range 6 {
				if r.GetPos() != route[0] {
					break
				}
				gs.processTick()
				if gs.paused {
					t.Fatal("unexpected pause", gs.heldNotice)
				}
			}
			if r.GetPos() == route[0] || (r.GetPos() == route[1]) != (order == "hold back") {
				t.Fatal("wrong turn", r.GetPos(), route)
			}
			for range 22 {
				if p.Market().Stock(l.Good) != stock || r.TraderAmount() != amount {
					t.Fatal("cargo moved early")
				}
				if gs.paused {
					click(-1)
				}
				alongside := p.Alongside(r.GetPos())
				gs.processTick()
				if gs.lineReport == runnerLanded || gs.lineReport == runnerCaught {
					if !gs.paused {
						t.Fatal("missed result")
					}
					if order == "hold back" {
						if gs.lineReport != runnerCaught || l.Seized != amount || r.TraderAmount() != 0 || p.Market().Stock(l.Good) != stock {
							t.Fatal(gs.heldNotice)
						}
					} else if !alongside || gs.lineReport != runnerLanded || p.Market().Stock(l.Good) != stock+amount ||
						r.Shipment() != l.Leg+1 || l.Yielded != (order == "yield") || l.DrewOff != (order == "draw away") {
						t.Fatal(gs.heldNotice)
					}
					return
				}
			}
			t.Fatal("no outcome")
		})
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
