package game

import (
	"os"
	"slices"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Compare each campaign draw with the same inventory under ordinary demand.
// Both copies have seen exactly the same ships up to that opening bell.
func TestPortTradeTrial(t *testing.T) {
	if os.Getenv("PORT_TRIAL") == "" {
		t.Skip("set PORT_TRIAL=1 for 40 starts")
	}
	keepView(t)
	var rates []float64
	shortages, lots, opened, recovered, disrupted := 0, 0, 0, 0, 0
	for seed := range 40 {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), uint64(seed))
		gs.months.remaining = 1 << 20
		higher, betterLot := false, false
		const powder = economy.GoodPowder
		cargo := economy.NewCargoHold(5)
		cargo.Add(powder, 5)
		for range 12 {
			for range economy.TicksPerMonth - 1 {
				gs.worldTick()
			}
			before := gs.towns.Clone()
			gs.worldTick()
			for _, p := range before.GetTowns() {
				if !gs.campaignOrder(&p) {
					continue
				}
				normal := p
				p.SettleMonth(gs.economyCfg, true)
				normal.SettleMonth(gs.economyCfg, false)
				if p.Market().SellPrice(powder, gs.economyCfg) > normal.Market().SellPrice(powder, gs.economyCfg) {
					higher = true
				}
				if gs.saleValue(*p.Market(), cargo, powder, 5) > gs.saleValue(*normal.Market(), cargo, powder, 5) {
					betterLot = true
				}
			}
		}
		if betterLot {
			lots++
		}
		if higher {
			shortages++
		}
		// Interrupt deliveries to the first warehouse for a year of
		// local consumption, then let its usual ships return.
		ports := gs.towns.GetTowns()
		j := slices.IndexFunc(ports, func(p town.Town) bool { return p.Harbour.Warehouse == town.Developed })
		if j >= 0 {
			opened++
			p := &ports[j]
			for range 12 {
				p.SettleMonth(gs.economyCfg, false)
			}
			if p.Harbour.Warehouse == town.Idle {
				disrupted++
				for range 12 * economy.TicksPerMonth {
					gs.worldTick()
				}
				if p.Harbour.Warehouse == town.Developed {
					recovered++
				}
			}
		}
		result := runFreightTrial(t, seed, "trade", 18)[0]
		rates = append(rates, float64(result.net*economy.TicksPerMonth)/float64(result.ticks))
	}
	slices.Sort(rates)
	t.Logf("40 starts: higher first-year bid on %d, higher five-crate proceeds on %d, built on %d, %d of %d idled ports recovered, median opening trade %.2fg/month", shortages, lots, opened, recovered, disrupted, (rates[19]+rates[20])/2)
}
