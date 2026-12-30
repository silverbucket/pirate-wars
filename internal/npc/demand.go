package npc

import (
	"hash/fnv"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

// A new shipment resets the captain's response. Reopening a hail does not.
type DemandResponse uint8

const (
	NoDemand DemandResponse = iota
	Yielded
	Refused
	Claimed
	SafePassage
	Robbed
	ShipRefused // The captain refused the hull. The threat already counts as force.
)

func (n *Npc) Response() DemandResponse { return n.response }

// Larger ships and shipments travel with more hands.
func (n *Npc) TraderHands() int {
	if n.crew > 0 {
		return n.crew
	}
	switch n.vessel.Hull {
	case ship.Brig:
		return 16 + n.LoadSize()/4
	case ship.Merchantman:
		return 14 + n.LoadSize()/8
	}
	return 6 + n.LoadSize()/2
}

// traderHull makes half the traders sloops, a quarter brigs and a quarter
// merchantmen. It draws nothing from the voyage's own dice.
func traderHull(id string) ship.HullID {
	h := fnv.New32a()
	h.Write([]byte(id))
	switch h.Sum32() >> 7 & 3 {
	case 0:
		return ship.Brig
	case 1:
		return ship.Merchantman
	}
	return ship.Sloop
}

func (n *Npc) AnswerDemand(hands int) {
	if n.response != NoDemand || n.traderAmount < 2 {
		return
	}
	n.sparedBy = 0
	n.response = Refused
	if hands > n.TraderHands() {
		n.response = Yielded
	}
}

// AnswerShip leaves the entire manifest aboard for the winning captain.
func (n *Npc) AnswerShip(yields bool) {
	if n.response != NoDemand {
		return
	}
	n.sparedBy, n.response = 0, ShipRefused
	if yields {
		n.response = Yielded
	}
}

// Engage spends the threat. A later attack after separation is a new deed.
func (n *Npc) Engage() {
	if n.response == ShipRefused {
		n.response = Refused
	}
}

func (n *Npc) TransferPrize(hold *economy.CargoHold) int {
	var order CargoOrder
	order.Goods[n.traderGood] = min(n.traderAmount, n.ClaimLimit(hold, false))
	if !n.TransferManifest(hold, order, false, false) {
		return 0
	}
	return order.Size()
}

// Concede changes only a refusal on this shipment. Cargo still needs a claim.
func (n *Npc) Concede() {
	if n.response == Refused {
		n.response = Yielded
	}
}

// A release protects this shipment. The captain remembers the favor after
// unloading, when a new demand or one peaceful crossing can settle it.
func (n *Npc) RemembersRelease(captain int) bool {
	return n.sparedBy == captain+1
}

func (n *Npc) GrantPassage(captain int) bool {
	switch n.response {
	case Yielded:
		n.sparedBy = captain + 1
	case NoDemand:
		if !n.RemembersRelease(captain) {
			return false
		}
		n.sparedBy = 0
	default:
		return false
	}
	n.response = SafePassage
	return true
}

// PayPirate marks this shipment separately from a player's prize.
func (n *Npc) PayPirate(asked int) int {
	if n.response != NoDemand || n.traderAmount < 2 || asked <= 0 {
		return 0
	}
	taken := min(asked, n.traderAmount/2)
	n.traderAmount -= taken
	n.response = Robbed
	return taken
}

// RaidPowder takes only the garrison's powder. The siege records this
// raid separately so a prior toll or refusal remains binding.
func (n *Npc) RaidPowder(asked int) int {
	if n.response == Robbed || asked <= 0 {
		return 0
	}
	lot := &n.extra[economy.GoodPowder]
	if n.traderGood == economy.GoodPowder {
		lot = &n.traderAmount
	}
	taken := min(asked, *lot/2)
	*lot -= taken
	if taken > 0 && n.response == NoDemand {
		n.response = Robbed
	}
	return taken
}
