package main

import (
	"math/rand/v2"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/ship"
	"pirate-wars/cmd/town"
)

// stageTrader isolates a fresh encounter without depending on when a generated
// ship passes the captain. Use real port IDs and a complete restorable passage.
func stageTrader(t testing.TB, gs *GameState, amount int) *npc.Npc {
	t.Helper()
	return stageFreight(t, gs, economy.GoodCloth, amount)
}

// sloopsOnly puts every trader in a sloop, an even match for a pirate.
func sloopsOnly(t testing.TB, gs *GameState) {
	t.Helper()
	var list []npc.Passage
	for _, n := range gs.npcs.GetList() {
		p := n.Passage()
		p.Vessel = ship.New(ship.Sloop)
		list = append(list, p)
	}
	ships, ok := npc.Restore(list, gs.towns, gs.logger, rand.New(gs.traderSource), gs.world.IsPassableByBoat)
	if !ok {
		t.Fatal("unable to refit the traders")
	}
	if gs.pirate != nil {
		ships.SetPirate(gs.pirate.Ship)
	}
	gs.npcs = ships
}

func stageFreight(t testing.TB, gs *GameState, good economy.Good, amount int) *npc.Npc {
	t.Helper()
	port := gs.adjacentDockTown()
	if port == nil {
		port = &gs.towns.GetTowns()[0]
	}
	for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if gs.world.IsPassableByBoat(pos) && port.Alongside(pos) {
			return stageShipment(t, gs, port, pos, "French", good, amount)
		}
	}
	for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if gs.world.IsPassableByBoat(pos) {
			return stageShipment(t, gs, port, pos, "French", good, amount)
		}
	}
	t.Fatal("no free water alongside")
	return nil
}

func stageShipment(t testing.TB, gs *GameState, port *town.Town, pos common.Coordinates, flag string, good economy.Good, amount int) *npc.Npc {
	t.Helper()
	origin := findPort(t, gs, "a return route", func(p *town.Town) bool { return p.GetID() != port.GetID() })
	p := npc.NewForTest(pos, *port, *origin)
	trip := p.Passage()
	trip.Ship.ID = gs.shipIDs.Next()
	trip.Flag, trip.Good, trip.Amount = flag, good, amount
	ships, ok := npc.Restore([]npc.Passage{trip}, gs.towns, gs.logger, rand.New(gs.traderSource), gs.world.IsPassableByBoat)
	if !ok {
		t.Fatal("unable to stage cargo shipment")
	}
	// The replacement fleet cannot carry mail for ships removed by the fixture.
	for _, r := range gs.mail.Reports {
		clear(r.Carriers)
	}
	gs.pruneMail()
	gs.npcs = ships
	onlyPirate(gs, nil) // This fixture replaces all traffic with the one shipment.
	gs.lastHailedNpcID, gs.alongsideNpcID = "", ""
	return &ships.GetList()[0]
}

// berthAtFlag chooses two adjoining dockable tiles for the flagship and rival.
func berthAtFlag(t testing.TB, gs *GameState, flag string) *town.Town {
	t.Helper()
	return findPort(t, gs, flag+" fort with neighbouring berths", func(port *town.Town) bool {
		if port.GetFlag() != flag || len(port.GetPositions()) < 3 {
			return false
		}
		for _, quay := range port.GetPositions() {
			for _, pos := range gs.world.GetAdjacentCoords(quay) {
				if !gs.world.IsPassableByBoat(pos) {
					continue
				}
				for _, near := range gs.world.GetAdjacentCoords(pos) {
					if gs.world.IsPassableByBoat(near) && port.Alongside(near) {
						gs.player.SetPos(pos)
						return true
					}
				}
			}
		}
		return false
	})
}

// spreadNews gives every port today's word of all the others.
func spreadNews(gs *GameState) {
	gs.news = make(npc.News)
	ports := gs.towns.GetTowns()
	for i := range ports {
		for j := range ports {
			gs.news.Tell(ports[i].GetID(), npc.Sighting(&ports[j], "", gs.clock.CurrentTick()))
		}
	}
}

// onlyPirate clears every other pirate off the sea. Nil clears them all.
func onlyPirate(gs *GameState, p *pirateState) {
	if p == nil {
		gs.setPirates()
		return
	}
	gs.setPirates(p)
	gs.pirate = p
}
