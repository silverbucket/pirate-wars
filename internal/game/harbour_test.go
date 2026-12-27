package game

import (
	"testing"

	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestHarbourDeparture(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	start := gs.player.GetPos()
	for range 12 {
		gs.resolveSailingTick()
	}
	if gs.player.GetPos() != start || gs.player.GetSail() != sailing.SailFurled {
		t.Fatal("ship departed without input")
	}
	port := gs.adjacentDockTown()
	if port == nil || port.GetName() == port.GetID() {
		t.Fatal("expected a named port within docking range")
	}
	gs.handleKeyPress("Enter")
	if ViewType != world.ViewTypeDock || gs.dockTown != port {
		t.Fatal("could not enter starting port")
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("W")
	for range 16 {
		gs.resolveSailingTick()
	}
	if gs.player.GetPos() == start {
		t.Fatal("setting sail did not clear the berth")
	}
}
