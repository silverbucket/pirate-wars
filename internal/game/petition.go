package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

const restitutionCost = 12

// An apology rides outside the hold. A paid settlement needs no passage.
type petition struct {
	Flag, Origin, Destination string
}

func (gs *GameState) validPetition() bool {
	q := gs.petition
	if q == (petition{}) {
		return true
	}
	p := gs.towns.GetByID(q.Origin)
	if p == nil || p.GetFlag() != q.Flag {
		return false
	}
	dest := gs.apologyPort(p)
	return dest != nil && dest.GetID() == q.Destination
}

// Old charts sometimes have only one harbour of a flag. Send the sealed
// letter through a neighbouring post in that case, even if all ports are shut.
func (gs *GameState) apologyPort(from *town.Town) *town.Town {
	ports := gs.towns.GetTowns()
	var same, relay *town.Town
	for i := range ports {
		p := &ports[i]
		if p.GetID() == from.GetID() {
			continue
		}
		distance := tilesApart(p.GetPos(), from.GetPos())
		if p.GetFlag() == from.GetFlag() {
			if same == nil || distance < tilesApart(same.GetPos(), from.GetPos()) {
				same = p
			}
		} else if relay == nil || distance < tilesApart(relay.GetPos(), from.GetPos()) {
			relay = p
		}
	}
	if same != nil {
		return same
	}
	return relay
}

func buoyDistance(p *town.Town, at common.Coordinates) int {
	d := tilesApart(at, p.GetPos())
	for _, cell := range p.GetPositions() {
		d = min(d, tilesApart(at, cell))
	}
	return d
}

func (gs *GameState) petitionPort() *town.Town {
	if gs.player == nil || gs.towns == nil {
		return nil
	}
	at := gs.player.GetPos()
	ports := gs.towns.GetTowns()
	var closest *town.Town
	best := patrolRange + 1
	for i := range ports {
		p := &ports[i]
		d := buoyDistance(p, at)
		if d > patrolRange {
			continue
		}
		if gs.petition.Destination == p.GetID() {
			return p
		}
		if d < best && gs.portClosed(p) {
			closest, best = p, d
		}
	}
	return closest
}

func (gs *GameState) offerPetition() {
	if ViewType == world.ViewTypeDiversion && gs.diversion.back != world.ViewTypeDock {
		gs.cancelDiversion()
		ViewType = world.ViewTypeMainMap
	}
	if ViewType != world.ViewTypeMainMap {
		return
	}
	if gs.petitionPort() == nil {
		msg := "Petition within seven tiles of a hostile port"
		if p := gs.towns.GetByID(gs.petition.Destination); p != nil {
			msg = "Apology for " + p.GetName() + " · Press P within seven tiles"
		}
		gs.setNotice(msg)
		return
	}
	gs.takeHelm()
	gs.paused = true
	gs.notice = notice{}
	ViewType = world.ViewTypePetition
}

func petitionKeys() KeyMap {
	return KeyMap{
		{key: []string{"G"}, label: "Pay restitution", exec: func(gs *GameState) { gs.answerPetition("G") }},
		{key: []string{"A"}, label: "Carry apology", exec: func(gs *GameState) { gs.answerPetition("A") }},
		{key: []string{"D"}, label: "Deliver apology", exec: func(gs *GameState) { gs.answerPetition("D") }},
		{key: []string{"Escape"}, label: "Leave", exec: func(gs *GameState) { gs.answerPetition("Escape") }},
		quitItem(),
	}
}

func (gs *GameState) answerPetition(key string) {
	if ViewType != world.ViewTypePetition {
		return
	}
	p := gs.petitionPort()
	if p == nil || key == "Escape" {
		ViewType = world.ViewTypeMainMap
		return
	}
	q := gs.petition
	flag := p.GetFlag()
	cost := 0
	switch key {
	case "G":
		if !gs.portClosed(p) || q.Destination == p.GetID() {
			return
		}
		if gs.hold.Gold < restitutionCost {
			gs.setNotice("Need 12g aboard · Carry an apology for free")
			return
		}
		cost = restitutionCost
		gs.hold.Gold -= cost
	case "A":
		if !gs.portClosed(p) || q.Flag != "" {
			return
		}
		dest := gs.apologyPort(p)
		if dest == nil {
			return
		}
		gs.petition = petition{Flag: flag, Origin: p.GetID(), Destination: dest.GetID()}
		if c := gs.chaser(); c != nil && c.flag == flag {
			gs.callOffChase()
		}
		gs.pinPort(dest)
		msg := "Sealed apology · " + dest.GetName() + " marked · Press P within seven tiles"
		gs.record(logEntry{Event: logEvent(msg)})
		gs.setNotice(msg)
		ViewType = world.ViewTypeMainMap
		return
	case "D":
		if p.GetID() != q.Destination {
			return
		}
		flag = q.Flag
	default:
		return
	}
	gs.settleAmnesty(flag)
	msg := flag + " amnesty · Ports open"
	gs.record(logEntry{Event: logEvent(msg), Gold: -cost})
	gs.setNotice(msg)
	ViewType = world.ViewTypeMainMap
}

func (gs *GameState) cancelPetition(flag string) {
	if gs.petition.Flag == flag && flag != "" {
		gs.petition = petition{}
		gs.record(logEntry{Event: logEvent(flag + " apology void · New attack")})
	}
}

func (gs *GameState) petitionScreen() overlayScreen {
	p := gs.petitionPort()
	if p == nil {
		return overlayScreen{}
	}
	q := gs.petition
	s := overlayScreen{title: p.GetName(), subtitle: "Outer buoy · Petition for amnesty"}
	flag := p.GetFlag()
	if q.Destination == p.GetID() {
		flag = q.Flag
	}
	s.rows = []overlayRow{{kind: rowCallout, icon: letterIcon, text: flag + " amnesty · Reopens their ports to you", subtext: "Raises standing to −30 and clears up to 15 infamy. You lose their papers. Captains keep personal grudges."}}
	if q.Destination == p.GetID() {
		s.rows = append(s.rows, overlayRow{kind: rowCallout, text: "Deliver the sealed apology", subtext: "The buoy keeper will take it here.", buttons: []overlayAction{{label: "Deliver (D)", style: btnSuccess, do: func() { gs.answerPetition("D") }}}})
	} else {
		s.rows = append(s.rows, overlayRow{kind: rowCallout, text: "Pay 12g restitution", subtext: fmt.Sprintf("%dg aboard · Settle here without docking.", gs.hold.Gold), buttons: []overlayAction{{label: "Pay (G)", style: btnPrimary, disabled: gs.hold.Gold < restitutionCost, disabledReason: "Need 12g aboard.", do: func() { gs.answerPetition("G") }}}})
		if q.Flag != "" {
			s.rows = append(s.rows, overlayRow{kind: rowCallout, text: "Already carrying an apology to " + gs.towns.GetByID(q.Destination).GetName(), subtext: "Press P within seven tiles to deliver."})
		} else if dest := gs.apologyPort(p); dest != nil {
			s.rows = append(s.rows, overlayRow{kind: rowCallout, text: "Free · Carry an apology to " + dest.GetName(), subtext: "No hold space needed. Press P within seven tiles. Attacking this flag voids passage.", buttons: []overlayAction{{label: "Carry (A)", style: btnSuccess, do: func() { gs.answerPetition("A") }}}})
		}
	}
	s.rows = append(s.rows, overlayRow{buttons: []overlayAction{{label: "Leave (Esc)", style: btnGhost, do: func() { gs.answerPetition("Escape") }}}})
	return s
}
