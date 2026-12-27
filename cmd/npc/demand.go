package npc

import "pirate-wars/cmd/economy"

// A new shipment resets the captain's response. Reopening a hail does not.
type DemandResponse uint8

const (
	NoDemand DemandResponse = iota
	Yielded
	Refused
	Claimed
	SafePassage
	Robbed
)

func (n *Npc) Response() DemandResponse { return n.response }

// Larger shipments travel with more hands.
func (n *Npc) TraderHands() int { return 6 + n.traderAmount/2 }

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

func (n *Npc) TransferPrize(hold *economy.CargoHold) int {
	if n.response != Yielded {
		return 0
	}
	taken := hold.Add(n.traderGood, n.traderAmount/2)
	if taken > 0 {
		n.traderAmount -= taken
		n.response = Claimed
	}
	return taken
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
