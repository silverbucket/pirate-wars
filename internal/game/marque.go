package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/npc"
)

// Keep the terms of a yielding demand even if we sign another letter
// before collecting the cargo. A refusal never creates a receipt.
type prizeReceipt struct {
	Serial, Deed, Shipment int
	Issuer, Ship           string
	Taken                  bool
	Campaign               int `json:",omitempty"`
}
type papers struct {
	Serial   int
	Enemy    string
	Receipts []prizeReceipt
}

func (p papers) clone() papers {
	p.Receipts = slices.Clone(p.Receipts)
	return p
}

func (gs *GameState) issueLetter(flag string) {
	gs.commission = flag
	gs.papers.Serial++
	gs.papers.Enemy = rivalFlag(flag)
}

func (gs *GameState) registerPrize(n *npc.Npc, issuer string, taken bool) {
	gs.papers.Receipts = append(gs.papers.Receipts, prizeReceipt{
		Serial: gs.papers.Serial, Deed: gs.progress.LastDeed, Shipment: n.Shipment(), Issuer: issuer, Ship: n.GetID(), Taken: taken, Campaign: gs.proofStamp(issuer, n.TraderGood())})
}

// lawfulPrize reports whether a letter of marque covers what you take from
// this ship. Anything else you take from a merchant is stolen.
func (gs *GameState) lawfulPrize(n *npc.Npc) bool {
	return slices.ContainsFunc(gs.papers.Receipts, func(r prizeReceipt) bool { return r.Ship == n.GetID() && r.Shipment == n.Shipment() })
}

func (gs *GameState) confirmPrize(n *npc.Npc) {
	for i, r := range gs.papers.Receipts {
		if !r.Taken && r.Ship == n.GetID() && r.Shipment == n.Shipment() {
			gs.papers.Receipts[i].Taken = true
			gs.setNotice("Prize proof · Return to a " + r.Issuer + " port for +10 standing")
			return
		}
	}
}

func (r prizeReceipt) pending(gs *GameState) bool {
	n := gs.npcs.GetByID(r.Ship)
	return n != nil && n.Shipment() == r.Shipment && n.Response() == npc.Yielded && n.GetFlag() == rivalFlag(r.Issuer)
}

func (gs *GameState) expireReceipts() {
	gs.papers.Receipts = slices.DeleteFunc(gs.papers.Receipts, func(r prizeReceipt) bool { return !r.Taken && !r.pending(gs) })
}

func (gs *GameState) returnProof() {
	flag := gs.dockTown.GetFlag()
	gs.papers.Receipts = slices.DeleteFunc(gs.papers.Receipts, func(r prizeReceipt) bool {
		if !r.Taken || r.Issuer != flag {
			return false
		}
		gs.changeStanding(flag, 10)
		gs.honour(flag)
		gs.fileEvidence(r)
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s prize confirmed · Letter #%d · Standing +10", flag, r.Serial))})
		return true
	})
}

func (gs *GameState) validPapers() bool {
	p := gs.papers
	if p.Serial < 0 || p.Enemy != rivalFlag(gs.commission) || gs.commission != "" && p.Serial == 0 {
		return false
	}
	serial, deed := 0, 0
	last := map[string]int{}
	for _, r := range p.Receipts {
		if r.Campaign < 0 || r.Campaign > gs.month()+1 || r.Campaign != 0 && r.Issuer != "English" && r.Issuer != "Spanish" {
			return false
		}
		if r.Serial <= serial || r.Serial > p.Serial || r.Serial == p.Serial && gs.commission != "" || r.Deed <= deed || r.Deed > gs.progress.LastDeed || r.Shipment < 0 || rivalFlag(r.Issuer) == "" || !gs.knownShip(r.Ship) || !r.Taken && !r.pending(gs) {
			return false
		}
		if prev, ok := last[r.Ship]; ok && prev >= r.Shipment {
			return false
		}
		last[r.Ship] = r.Shipment
		serial, deed = r.Serial, r.Deed
	}
	return true
}

func (s *voyageSave) migrateLetters() {
	if s.Commission == "Pirate" {
		s.Commission = ""
	}
	if s.Commission != "" {
		s.Papers = papers{Serial: 1, Enemy: rivalFlag(s.Commission)}
	}
	f := &s.Fleet
	if f.RaidIssuer == "Pirate" && f.RaidShip == "" {
		f.RaidIssuer = ""
	}
	if f.RaidIssuer != "" && f.RaidShip == "" {
		f.RaidSerial = s.Papers.Serial
	}
}
