package game

import "pirate-wars/internal/common"

func (gs *GameState) restoreMail(m shipMail) bool {
	if m.Filed < 0 || m.Filed > gs.progress.LastDeed {
		return false
	}
	validID := func(id string) bool { return gs.shipIDs.Issued(id) || oldShipID(id) }
	last, filed := 0, 0
	for _, r := range m.Reports {
		if r.ID <= last || r.ID > gs.progress.LastDeed || r.Tick < 0 || r.Tick > gs.clock.CurrentTick() || gs.clock.CurrentTick()-r.Tick >= mailLifetime ||
			(r.Actor != common.SloopID && !validID(r.Actor)) || !validID(r.Victim) || r.Actor == r.Victim || !common.Inbounds(r.At) || factionIndex(r.Flag) < 0 || r.Authority != "" && factionIndex(r.Authority) < 0 {
			return false
		}
		last = r.ID
		if r.Guard != "" && rivalFlag(r.Guard) == "" {
			return false
		}
		for id, name := range r.Carriers {
			if id == navyID && gs.navy != nil && r.Guard == gs.navy.flag && name == r.Guard+" navy" {
				continue
			}
			if name == "" || gs.npcs.GetByID(id) == nil {
				return false
			}
		}
		var mask uint16
		decided := false
		prev := r.Tick
		for _, v := range r.Receipts {
			bit := gs.postBit(v.Port)
			if bit == 0 || mask&bit != 0 || v.Witness == "" || v.Courier == "" || v.Tick < prev || v.Tick > gs.clock.CurrentTick() {
				return false
			}
			if gs.towns.GetByID(v.Port).GetFlag() == r.Flag {
				decided = true
			}
			mask |= bit
			prev = v.Tick
		}
		if !r.Legacy && r.Decided != decided || mask != r.Received || r.Carriers == nil || mask == 0 && len(r.Carriers) == 0 {
			return false
		}
		if mask != 0 {
			filed++
		}
	}
	if filed > m.Filed {
		return false
	}
	gs.mail = m.clone()
	return true
}
