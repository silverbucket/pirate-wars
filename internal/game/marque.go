package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

// Keep the terms of a yielding demand even if we sign another letter
// before collecting the cargo. A refusal never creates a receipt.
type prizeReceipt struct {
	Serial, Deed, Shipment int
	Issuer, Ship           string
	Taken                  bool
	Campaign               int    `json:",omitempty"`
	Captain                string `json:",omitempty"` // Who had her then. The ship can be gone before the proof is home.
	Told                   bool   `json:",omitempty"` // It earns no renown of its own. Its bounty did, or nobody was impressed.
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
	// A sloop has already taken its share from the lead lot. For a
	// surrender, reserve the current campaign until the captain chooses.
	powder := n.Manifest()[economy.GoodPowder] > 0
	if taken {
		powder = n.TraderGood() == economy.GoodPowder
	}
	gs.papers.Receipts = append(gs.papers.Receipts, prizeReceipt{
		Serial: gs.papers.Serial, Deed: gs.progress.LastDeed, Shipment: n.Shipment(), Issuer: issuer, Ship: n.GetID(), Taken: taken, Campaign: gs.proofStamp(issuer, powder), Captain: n.GetName(),
		// Nobody admires a ship you had just let go, or one two sizes smaller. Decided
		// now, since the proof can take a year to reach port. A raid is your sloop's.
		Told: gs.letGoThisYear(n) || !taken && !gs.notable(n.Condition().Hull)})
}

// lawfulPrize reports whether a letter of marque covers what you take from
// this ship. Anything else you take from a merchant is stolen.
func (gs *GameState) lawfulPrize(n *npc.Npc) bool {
	return gs.receiptFor(n) != nil
}

func (gs *GameState) receiptFor(n *npc.Npc) *prizeReceipt {
	for i, r := range gs.papers.Receipts {
		if r.Ship == n.GetID() && r.Shipment == n.Shipment() {
			return &gs.papers.Receipts[i]
		}
	}
	return nil
}

func (gs *GameState) needsPowder(r *prizeReceipt) bool {
	f := &gs.diplomacy.Channel
	return r != nil && r.Issuer == "English" && !f.Mediated && f.acceptsEvidence(*r)
}

func (gs *GameState) confirmPrize(n *npc.Npc, tookPowder bool) {
	if r := gs.receiptFor(n); r != nil && !r.Taken {
		r.Taken = true
		if r.Issuer == "English" && !tookPowder {
			r.Campaign = 0
		}
		if gs.scene.Kind != tollScene {
			gs.setNotice(r.returnOrder())
		}
	}
}

func (r prizeReceipt) returnOrder() string {
	return "Dock under the " + r.Issuer + " flag to earn +10 standing."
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
	var proved []prizeReceipt
	defer func() { gs.provedPrizes(proved) }()
	gs.papers.Receipts = slices.DeleteFunc(gs.papers.Receipts, func(r prizeReceipt) bool {
		if !r.Taken || r.Issuer != flag {
			return false
		}
		proved = append(proved, r)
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
