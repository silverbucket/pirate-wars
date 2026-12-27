package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

func TestPassingPort(t *testing.T) {
	cfg := economy.DefaultConfig()
	edge := town.NewTownForTest(common.Coordinates{X: 16, Y: 10}, cfg)
	first := town.NewTownForTest(common.Coordinates{X: 15, Y: 12}, cfg)
	second := town.NewTownForTest(common.Coordinates{X: 15, Y: 8}, cfg)
	gs := testGameStateAt(common.Coordinates{X: 10, Y: 10}, town.TestTownsWith(edge, first, second))
	check := func(want string) {
		t.Helper()
		if got := gs.passingPort(); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	gs.player.SetPos(common.Coordinates{X: 11, Y: 10})
	check("") // manual helm
	gs.course.Active = true
	check("Passing " + first.GetName()) // equally close ports use chart order
	gs.markedLead.TownID = first.GetID()
	check("Passing " + second.GetName())
	gs.course.PortID = second.GetID()
	check("Passing " + edge.GetName())
	gs.player.ClearMovedFlag()
	check("")
	gs.player.SetPos(common.Coordinates{X: 12, Y: 10})
	check("") // still in range
	gs.player.SetPos(common.Coordinates{X: 11, Y: 10})
	check("")
	gs.player.SetPos(common.Coordinates{X: 10, Y: 10})
	check("") // leaving
	gs.player.SetPos(common.Coordinates{X: 11, Y: 10})
	check("Passing " + edge.GetName())
}
