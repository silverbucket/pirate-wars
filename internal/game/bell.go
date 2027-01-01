package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

const bellName = "Governor Bell"

// bellSeat is the English port with the most ships bound for it. Ties go to
// the lower port ID.
func (gs *GameState) bellSeat() *town.Town {
	bound := map[string]int{}
	for _, n := range gs.npcs.GetList() {
		if to, ok := n.DestinationTown(); ok {
			bound[to.GetID()]++
		}
	}
	var seat *town.Town
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		if p.GetFlag() != "English" {
			continue
		}
		if seat == nil || bound[p.GetID()] > bound[seat.GetID()] || bound[p.GetID()] == bound[seat.GetID()] && p.GetID() < seat.GetID() {
			seat = p
		}
	}
	return seat
}

// bellPosting is the French ship on the governor's desk. It is either the one
// you signed for here or the next one you could sign for.
func (gs *GameState) bellPosting() *npc.Npc {
	if gs.bounty.Ship != "" {
		return gs.englishBountyShip()
	}
	return gs.bountyOffer()
}

// manifestLine is what the harbour office knows of a ship's cargo.
func manifestLine(n *npc.Npc) string {
	var lots []string
	for g, units := range n.Manifest() {
		if units > 0 {
			lots = append(lots, storesOf(economy.Good(g), units))
		}
	}
	if len(lots) == 0 {
		return "nothing"
	}
	if len(lots) == 1 {
		return lots[0]
	}
	last := len(lots) - 1
	return fmt.Sprintf("%s and %s", strings.Join(lots[:last], ", "), lots[last])
}
