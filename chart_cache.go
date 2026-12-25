package main

import (
	"math/rand/v2"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

// seededChart is the terrain and ports of one seed before any ship is placed.
type seededChart struct {
	seed    uint64
	economy economy.Config
	world   *world.MapView
	towns   *town.Towns
	spawn   rand.PCG
}

// lastChart keeps the most recent chart, so reloading or restarting the same
// seed skips generation. Only the game loop creates voyages.
var lastChart *seededChart

// openChart returns a private copy of the seed's world and towns.
func openChart(logger *zap.SugaredLogger, seed uint64, cfg economy.Config) (*world.MapView, *town.Towns) {
	if lastChart == nil || lastChart.seed != seed || lastChart.economy != cfg {
		lastChart = nil // Release the old chart before generating another.
		spawn := rand.NewPCG(seed, 2)
		chart := world.Init(logger, rand.New(spawn))
		towns := town.Init(chart, logger, cfg, rand.New(rand.NewPCG(seed, 3)))
		lastChart = &seededChart{seed: seed, economy: cfg, world: chart, towns: towns, spawn: *spawn}
	}
	spawn := lastChart.spawn
	return lastChart.world.Clone(rand.New(&spawn)), lastChart.towns.Clone()
}
