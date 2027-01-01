package game

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

const (
	demandMade   DeedKind = "demand"
	forceUsed    DeedKind = "force"
	mailLifetime          = 6 * economy.TicksPerMonth
)

// One account per deed. A relay keeps the original witness's name even
// after that captain changes ship or sinks. Only the first receipt files it.
type demandReport struct {
	Guard                          string
	Force, Decided, Legacy         bool
	ID, Tick                       int
	Actor, Victim, Flag, Authority string
	At                             common.Coordinates
	Carriers                       map[string]string
	Received                       uint32
	Receipts                       []mailReceipt
}
type mailReceipt struct {
	Port, Witness, Courier string
	Tick                   int
	Read                   bool
}
type shipMail struct {
	Filed   int
	Reports []demandReport
}

func (m shipMail) clone() shipMail {
	m.Reports = slices.Clone(m.Reports)
	for i := range m.Reports {
		r := &m.Reports[i]
		r.Carriers = maps.Clone(r.Carriers)
		r.Receipts = slices.Clone(r.Receipts)
	}
	return m
}

func (gs *GameState) witnessDemand(d Deed) {
	victim := gs.npcs.GetByID(d.Victim)
	r := demandReport{Force: d.Kind == forceUsed, ID: d.ID, Tick: d.Tick, Actor: d.Actor, Victim: d.Victim, Flag: d.Flag, Authority: d.Authority, At: d.At, Carriers: map[string]string{d.Victim: victim.GetName()}}
	see := func(n *npc.Npc) {
		pos := n.GetPos()
		for _, end := range []common.Coordinates{r.At, victim.GetPos()} {
			if tilesApart(pos, end) > flagRange || !gs.openWater(pos, end) {
				return
			}
		}
		r.Carriers[n.GetID()] = n.GetName()
	}
	ships := gs.npcs.GetList()
	for i := range ships {
		see(&ships[i])
	}
	for _, p := range gs.pirates {
		see(p.Ship)
	}
	gs.navyWitness(&r, victim)
	gs.mail.Reports = append(gs.mail.Reports, r)
}

func (gs *GameState) loseMail(id string) {
	delete(gs.offices.Ships, id)
	for _, r := range gs.mail.Reports {
		delete(r.Carriers, id)
	}
	gs.pruneMail()
	gs.loseSightings(id)
}

func (gs *GameState) pruneMail() {
	gs.mail.Reports = slices.DeleteFunc(gs.mail.Reports, func(r demandReport) bool {
		return gs.clock.CurrentTick()-r.Tick >= mailLifetime || r.Received == 0 && len(r.Carriers) == 0
	})
}

// The chart's seeded port order is fixed for the lifetime of a save.
func (gs *GameState) postBit(id string) uint32 {
	for i, t := range gs.towns.GetTowns() {
		if t.GetID() == id {
			return 1 << i
		}
	}
	return 0
}

func (r *demandReport) receipt(port string) *mailReceipt {
	for i := range r.Receipts {
		if r.Receipts[i].Port == port {
			return &r.Receipts[i]
		}
	}
	return nil
}

// Stamp all arrivals before loading outbound mail. Ships exchanging at
// the same quay on the same tick can carry one another's news.
func (gs *GameState) exchangeMail(calls []npc.PortCall) {
	defer gs.relayDecisions(calls)
	if len(gs.mail.Reports) == 0 {
		return
	}
	gs.pruneMail()
	for i := range gs.mail.Reports {
		r := &gs.mail.Reports[i]
		if len(r.Receipts) == len(gs.towns.GetTowns()) {
			continue
		}
		for _, c := range calls {
			witness := r.Carriers[c.Ship]
			if witness == "" {
				continue
			}
			bit := gs.postBit(c.Port)
			if r.Received&bit != 0 {
				continue
			}
			if r.Received == 0 {
				gs.mail.Filed++
			}
			gs.fileCharge(r, c.Port)
			r.Received |= bit
			courier := witness
			if c.Ship != navyID {
				courier = gs.npcs.GetByID(c.Ship).GetName()
			}
			r.Receipts = append(r.Receipts, mailReceipt{Port: c.Port, Tick: gs.clock.CurrentTick(), Witness: witness, Courier: courier})
		}
		if len(r.Receipts) == len(gs.towns.GetTowns()) {
			clear(r.Carriers)
			continue
		}
		for _, c := range calls {
			if v := r.receipt(c.Port); v != nil && r.Carriers[c.Ship] == "" {
				r.Carriers[c.Ship] = v.Witness
			}
		}
	}
}

func (gs *GameState) readPost() {
	for i := range gs.mail.Reports {
		r := &gs.mail.Reports[i]
		v := r.receipt(gs.dockTown.GetID())
		if v == nil || v.Read {
			continue
		}
		v.Read = true
		text := fmt.Sprintf("%s on %s shipping · Witness: %s", r.action(), r.Flag, v.Witness)
		if v.Courier != v.Witness {
			text += " · Via " + v.Courier
		}
		gs.record(logEntry{Event: logEvent(text)})
	}
}

func (gs *GameState) localMail() string {
	if len(gs.mail.Reports) == 0 {
		return ""
	}
	r := &gs.mail.Reports[len(gs.mail.Reports)-1]
	if v := r.receipt(gs.dockTown.GetID()); v != nil {
		return fmt.Sprintf("%s told them on %s: %s on %s shipping", v.Witness, careerDate(v.Tick).Full(), strings.ToLower(r.action()), r.Flag)
	}
	return fmt.Sprintf("They haven’t heard about your %s on %s shipping on %s", strings.ToLower(r.action()), r.Flag, careerDate(r.Tick).Full())
}
