package npc

import "pirate-wars/cmd/economy"

// A new shipment resets the captain's response. Reopening a hail does not.
type DemandResponse uint8

const (
	NoDemand DemandResponse = iota
	Yielded
	Refused
	Claimed
)

func (n *Npc) Response() DemandResponse { return n.response }

// Larger shipments travel with more hands.
func (n *Npc) TraderHands() int { return 6 + n.traderAmount/2 }

func (n *Npc) AnswerDemand(hands int) {
	if n.response != NoDemand || n.traderAmount < 2 {
		return
	}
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
