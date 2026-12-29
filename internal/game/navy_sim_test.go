package game

import (
	"testing"

	"pirate-wars/internal/economy"

	"go.uber.org/zap"
)

// Seed 3 brings both Dutch partners past pirates on their ordinary routes.
// Time ashore removes player orders without skipping traffic or treaty changes.
func TestNavalTraffic(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	sloopsOnly(t, gs) // Crane leaves bigger ships alone.
	gs.passMonths(14*economy.MonthsPerYear, "Watch the shipping lanes")
	away := 0
	escorted := map[string]bool{}
	for gs.months.remaining > 0 {
		gs.advanceMonths(1)
		n := gs.navy
		if n == nil {
			away = 0
			continue
		}
		tick := gs.clock.CurrentTick()
		away++
		if n.Line.Port != "" {
			if n.Escort != "" || gs.month()-n.Line.Month >= 6 {
				t.Fatalf("tick %d: blockade patrol missed its return or took two orders: %+v", tick, n.Line)
			}
			away = 0
		} else if away >= economy.TicksPerMonth {
			t.Fatalf("tick %d: patrol still out after a month", tick)
		}
		at := n.GetPos()
		port := gs.towns.GetByID(n.Station)
		if !gs.world.InOcean(at) || n.Line.Port == "" && tilesApart(at, port.GetPos()) > stationLimit {
			t.Fatalf("tick %d: patrol outside station waters at %v", tick, at)
		}
		if gs.pirateAt(at) {
			t.Fatalf("tick %d: patrol crossed a pirate at %v", tick, at)
		}
		for _, ship := range gs.npcs.GetList() {
			if ship.GetPos() == at {
				t.Fatalf("tick %d: patrol and %s both at %v", tick, ship.GetID(), at)
			}
		}
		if n.Escort == "" {
			continue
		}
		trader := gs.npcs.GetByID(n.Escort)
		if trader == nil || n.Until <= tick {
			t.Fatalf("tick %d: stale escort %q", tick, n.Escort)
		}
		flag := port.GetFlag()
		if flag != trader.GetFlag() && gs.WarState(flag).Partner != trader.GetFlag() {
			t.Fatalf("tick %d: %s still escorts %s", tick, flag, trader.GetFlag())
		}
		if flag == "Dutch" {
			if !escorted[trader.GetFlag()] {
				t.Log(tick, trader.GetFlag(), trader.GetName(), port.GetName())
			}
			escorted[trader.GetFlag()] = true
		}
	}
	if !escorted["English"] || !escorted["French"] {
		t.Fatalf("missing Dutch escort across alliance swap: %v", escorted)
	}
}
