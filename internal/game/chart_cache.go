package game

import (
	"math/rand/v2"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/player"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// seededChart is the terrain and ports of one seed before any ship is placed.
type seededChart struct {
	seed, resolved uint64
	economy        economy.Config
	world          *world.MapView
	towns          *town.Towns
	spawn          rand.PCG
}

// lastChart keeps the most recent chart, so reloading or restarting the same
// seed skips generation. Only the game loop creates voyages.
var lastChart *seededChart

// openChart returns a private copy of the seed's world and towns.
func openChart(logger *zap.SugaredLogger, seed uint64, sea common.Sea, cfg economy.Config) (*world.MapView, *town.Towns) {
	if lastChart != nil && lastChart.seed == seed && lastChart.world.Sea() == sea && lastChart.economy == cfg {
		return lastChart.clone()
	}
	// Retry eight times with a fixed odd stride, then use the reference
	// chart. The voyage seed still governs wind, people and traffic.
	const stride uint64 = 0x9e3779b97f4a7c15
	for attempt := range 9 {
		if w, ports := openResolvedChart(logger, seed+uint64(attempt)*stride, sea, cfg); w != nil {
			lastChart.seed = seed
			return w, ports
		}
	}
	w, ports := openResolvedChart(logger, 42, sea, cfg)
	if w != nil {
		lastChart.seed = seed
	}
	return w, ports
}

// Restoring a saved chart never substitutes a different sea.
func openResolvedChart(logger *zap.SugaredLogger, resolved uint64, sea common.Sea, cfg economy.Config) (*world.MapView, *town.Towns) {
	if lastChart == nil || lastChart.resolved != resolved || lastChart.world.Sea() != sea || lastChart.economy != cfg {
		lastChart = nil
		spawn := rand.NewPCG(resolved, 2)
		chart := world.Init(logger, rand.New(spawn), sea)
		if !chart.HasDeepSpawns(sea.Traders + 1) {
			return nil, nil
		}
		towns := town.Init(chart, logger, cfg, rand.New(rand.NewPCG(resolved, 3)))
		if towns == nil {
			return nil, nil
		}
		// Wind only changes the order of the eight candidate directions.
		if _, _, ok := player.Departure(chart, towns, common.FacingN); !ok {
			return nil, nil
		}
		lastChart = &seededChart{seed: resolved, resolved: resolved, economy: cfg, world: chart, towns: towns, spawn: *spawn}
	}
	return lastChart.clone()
}

func (c *seededChart) clone() (*world.MapView, *town.Towns) {
	spawn := c.spawn
	return c.world.Clone(rand.New(&spawn)), c.towns.Clone()
}
