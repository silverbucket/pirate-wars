package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

func (f front) settlement(flag string) string {
	switch {
	case f.Mediated || f.Proof && f.Relief:
		return "Both navies will defend you from pirates."
	case f.Exhibit.Port != "":
		if f.Exhibit.Seized {
			return "The " + f.Exhibit.side() + " win the right to search ships."
		}
		return "The " + f.Exhibit.side() + " have secured safe passage for supply ships."
	case f.Proof:
		if flag == "English" || flag == "French" {
			return "England can now search French ships for gunpowder."
		}
		return "Spanish judges will decide who owns captured cargo."
	case f.Relief:
		if flag == "English" || flag == "French" {
			return "French relief ships can now sail through without a search."
		}
		return "Dutch convoys now have safe passage."
	}
	return "Neither governor agreed to change the rules for merchants."
}

// A signatory whose case you made extends local protection for the truce.
// A closed harbour or an attack on a ward still overrides the invitation.
func (gs *GameState) truceCover(flag string) bool {
	f := gs.diplomacy.front(flag)
	return f != nil && f.Truce && f.backed(flag)
}

func (f front) backed(flag string) bool {
	if flag == "English" || flag == "Spanish" {
		return f.Proof || f.Mediated
	}
	return f.Relief || f.Mediated
}

// A receipt can pay long after a war but can only sway its own talks.
// The stamp is one-based. Old receipts carry no campaign evidence.
func (gs *GameState) proofStamp(issuer string, powder bool) int {
	if issuer == "Spanish" || issuer == "English" && powder {
		if s := gs.WarState(issuer); s.AtWar {
			return s.Since + 1
		}
	}
	return 0
}

func (f *front) acceptsEvidence(r prizeReceipt) bool {
	return f != nil && !f.Truce && !f.Proof && r.Campaign == f.Since+1
}

func (gs *GameState) fileEvidence(r prizeReceipt) {
	f := gs.diplomacy.front(r.Issuer)
	if !f.acceptsEvidence(r) {
		return
	}
	f.Proof = true
	gs.record(logEntry{Event: logEvent("The " + r.Issuer + " delegation will present your prize at the talks.")})
}

func (gs *GameState) convoySaved(flag string) {
	f := &gs.diplomacy.Passage
	if flag == "Dutch" && !f.Truce && !f.Relief {
		f.Relief = true
		gs.record(logEntry{Event: "The Dutch will cite your rescue at the talks."})
	}
}

// Use a real relief port on this chart. Keep the same quay for the war.
func (gs *GameState) reliefPort() *town.Town {
	ports := gs.towns.GetTowns()
	var fallback *town.Town
	for i := range ports {
		p := &ports[i]
		if p.GetFlag() == "French" {
			if p.GetName() == "Windward" {
				return p
			}
			if fallback == nil {
				fallback = p
			}
		}
	}
	return fallback
}

const reliefCloth = 3

func (gs *GameState) canSendRelief() bool {
	f := gs.diplomacy.Channel
	if gs.dockTown == nil || gs.dockPage != dockPageFlags || f.Truce || f.Relief || gs.pledged("French") || f.Next-gs.month() > season {
		return false
	}
	p := gs.reliefPort()
	c := &gs.hold.Cargo
	return p != nil && p.GetID() == gs.dockTown.GetID() && !gs.portClosed(p) &&
		c.Amount(economy.GoodCloth)-c.Stolen(economy.GoodCloth) >= reliefCloth
}

func (gs *GameState) sendRelief() {
	if !gs.canSendRelief() {
		return
	}
	gs.ownFirst(economy.GoodCloth, func() { gs.hold.Cargo.Remove(economy.GoodCloth, reliefCloth) })
	gs.checkContrabandLot()
	gs.diplomacy.Channel.Relief = true
	gs.record(logEntry{Event: logEvent("You gave three bales of cloth to the sailmakers at " + gs.dockTown.GetName() + ". French patrols will protect you during the truce.")})
}

func (gs *GameState) canMediate() bool {
	if gs.dockTown == nil || gs.dockPage != dockPageFlags {
		return false
	}
	flag := gs.dockTown.GetFlag()
	f := gs.diplomacy.front(flag)
	if f == nil || f.Truce || gs.pledged(flag) || f.Broken || (!f.Envoy && f.Next-gs.month() > season) ||
		gs.portScore(gs.dockTown) < 20 || gs.standing(flag).Score < 20 || gs.standing(rivalFlag(flag)).Score < 20 {
		return false
	}
	return gs.freeToNegotiate(f)
}

func (gs *GameState) mediate() {
	if gs.canMediate() {
		flag := gs.dockTown.GetFlag()
		gs.diplomacy.front(flag).Mediated = true
		gs.record(logEntry{Event: logEvent("You pledge safe passage to " + flag + " and " + rivalFlag(flag) + " traders until talks.")})
	}
}

func (gs *GameState) pledged(flag string) bool {
	f := gs.diplomacy.front(flag)
	return f != nil && !f.Truce && (f.Mediated || f.Roll != "")
}

func (gs *GameState) breakPledge(flag string) {
	if gs.pledged(flag) {
		f := gs.diplomacy.front(flag)
		f.Mediated, f.Broken = false, true
		if f.Roll != "" {
			gs.clearRoll(f)
			gs.record(logEntry{Event: "You broke your pledge. The governors cancelled your seal and refuse mediation for this war."})
			return
		}
		gs.record(logEntry{Event: "You broke your pledge. The governors withdrew your proposal."})
	}
}

func (gs *GameState) campaignRows(flag string) []overlayRow {
	s := gs.WarState(flag)
	f := gs.diplomacy.front(flag)
	if f == nil {
		return []overlayRow{{kind: rowSection, text: "The league trades in prizes and stays neutral. It issues no letters."}}
	}
	status := "At war since " + monthStart(f.Since).MonthYear()
	if f.Truce {
		status = "At peace"
		if s.Declaration != 0 {
			status = "Mobilising"
		}
	}
	rows := []overlayRow{{kind: rowKPI, kpis: []kpiCell{
		{label: flag + " / " + s.Rival, value: status, color: colorBrass},
		{label: "Diplomacy", value: gs.warStatus(flag), color: colorText},
		{label: flag + " patrols also guard", value: s.Partner + " ships", color: colorGood},
	}}}
	r := overlayRow{kind: rowCallout, height: 64, icon: anchorIcon}
	if f.Truce {
		r.text = f.settlement(flag)
		r.subtext = "Patrols still defend home and allied ships against pirates."
		if gs.truceCover(flag) {
			r.subtext = "Local patrols protect you until war resumes. Closed ports still refuse help."
		} else if f.Proof || f.Relief {
			r.subtext = "Only the " + s.Rival + " navy owes you protection under this agreement."
		}
		if s.Declaration != 0 {
			r.subtext = "Spain wants prize hearings. The Dutch want safe passage. Letters remain suspended."
			if flag == "English" || flag == "French" {
				r.subtext = "England wants to search ships. France wants relief passage. Letters remain suspended."
			}
		}
	} else {
		switch flag {
		case "English", "French":
			port := "the French quay"
			if p := gs.reliefPort(); p != nil {
				port = p.GetName()
			}
			r.icon = powderIcon
			r.text = "France wants England to stop searching French ships for gunpowder."
			r.subtext = "Bring back ammunition under Pym’s letter to earn English naval protection during the truce."
			if flag == "French" {
				r.text = "England wants to search ships. France wants relief for " + port + "."
				r.icon = clothIcon
				r.subtext = "Give three bales of cloth you own at " + port + " in the six months before talks."
				if gs.dockTown == gs.reliefPort() && !f.Relief && !f.Mediated && f.Next-gs.month() <= season {
					r.text = "France needs cloth to keep relief ships sailing."
					r.subtext = "Give three bales of cloth you own to win French patrol cover at peace."
					r.buttons = []overlayAction{{label: reliefReply, style: btnSuccess, do: gs.sendRelief, disabled: !gs.canSendRelief(), disabledReason: "Bring three bales of cloth you own."}}
				}
			}
		case "Dutch", "Spanish":
			r.text = "Spain wants prize hearings. The Dutch want free passage."
			r.subtext = "Save a Dutch trader from pirates to win Dutch patrol cover at peace."
			if flag == "Spanish" {
				r.icon = scrollIcon
				r.subtext = "Seize Dutch cargo with a letter of marque. Bring proof here for protection during the truce."
			}
		}
		if f.canEndorse() {
			a := f.Receipt
			r = overlayRow{kind: rowCallout, icon: letterIcon, height: 64,
				text:    fmt.Sprintf("The %s seized %s off %s.", a.side(), crates(a.Crates), gs.towns.GetByID(a.Port).GetName()),
				subtext: "Endorse the search before " + monthStart(f.Next).Full() + " to secure a truce.",
				buttons: []overlayAction{{label: endorseSearch, do: gs.signSearch}}}
		} else if f.Roll != "" {
			r = gs.rollRow(f)
		} else if f.Mediated {
			r.text = "Both governors have your proposal."
			r.subtext = "Leave their traders in peace until talks and both navies will protect you."
			if f.Envoy {
				r.subtext = "Both navies protect you now. Spare their traders to keep that protection."
			}
		} else if f.Proof || f.Relief {
			r.text = "Your evidence will secure a truce at the next talks."
			if a := f.Exhibit; a.Port != "" {
				r.text = "The governors will hear your case from " + gs.towns.GetByID(a.Port).GetName() + "."
				r.subtext = f.settlement(flag)
				if !(f.Proof && f.Relief) {
					r.subtext += " The " + a.side() + " navy will protect you at peace."
				}
			} else if f.backed(flag) {
				r.subtext = f.settlement(flag) + " The " + flag + " navy will protect you during the truce."
			}
		}
	}
	rows = append(rows, r)
	if gs.canCarryRoll() {
		port := gs.towns.GetByID(gs.envoyPort)
		rows = append(rows, overlayRow{kind: rowCallout, icon: letterIcon, height: 64, text: "Take the prisoner list to " + port.GetName() + ".", subtext: "Spare both flags’ traders. Delivery earns up to 10 standing with each.",
			buttons: []overlayAction{{label: carryRoll, do: gs.acceptRoll}}})
	}
	if !f.Truce && !gs.pledged(flag) && (f.Next-gs.month() <= season || f.Envoy) {
		detail := "Earn +20 on both sides and give up this front’s letters and bounties."
		if f.Broken {
			detail = "You broke your pledge. The governors refuse another for this war."
		} else if gs.canMediate() {
			detail = "Spare both flags’ traders until talks. Both navies will protect you at peace."
			if f.Envoy {
				detail = "Both navies will protect you now if you spare their traders until talks."
			}
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 60, icon: scrollIcon, text: fmt.Sprintf("Broker peace between the %s and the %s.", flag, s.Rival), subtext: detail,
			buttons: []overlayAction{{label: mediateReply, style: btnInfo, do: gs.mediate, disabled: !gs.canMediate(), disabledReason: detail}}})
	}
	return rows
}
