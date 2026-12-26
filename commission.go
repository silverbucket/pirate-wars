package main

import (
	"fmt"

	"pirate-wars/cmd/common"
)

// A letter of marque covers one demand, including a refusal. It never
// excuses an escalation or protects standing with the rival.
func (gs *GameState) licensed(flag string) bool {
	truce, _ := gs.treaty(gs.commission)
	return !truce && gs.commission != "" && gs.papers.Enemy == flag
}

func (gs *GameState) takeCommission() {
	if gs.dockTown == nil || gs.dockPage != dockPageFlags || gs.commission != "" {
		return
	}
	flag := gs.dockTown.GetFlag()
	if truce, _ := gs.treaty(flag); truce || gs.portScore(gs.dockTown) < 20 {
		return
	}

	gs.issueLetter(flag)
	gs.changeStanding(gs.papers.Enemy, -10)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s letter #%d · One demand · %s −10", flag, gs.papers.Serial, gs.papers.Enemy))})
}

func (gs *GameState) surrenderLetter() {
	if gs.dockTown == nil || gs.dockPage != dockPageFlags || gs.commission == "" || gs.portClosed(gs.dockTown) {
		return
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Returned %s letter #%d", gs.commission, gs.papers.Serial))})
	gs.spendCommission()
}

func (gs *GameState) registrationCloses(target string) bool {
	if gs.standing(target).Score-10 > hostileScore {
		return false
	}
	for _, p := range gs.towns.GetTowns() {
		if p.GetFlag() == target && !gs.portClosed(&p) {
			return true
		}
	}
	return false
}

func (gs *GameState) flagsScreen() overlayScreen {
	local := gs.dockTown.GetFlag()
	issuer := gs.commission
	if issuer == "" {
		issuer = local
	}
	target := rivalFlag(issuer)
	offer := overlayRow{kind: rowCallout, icon: letterIcon, text: issuer + " letter · " + target + " ships",
		subtext: "In force · Covers one demand, even if refused.", accentColor: colorBrass}
	if truce, _ := gs.treaty(issuer); truce {
		offer.subtext = "No commissions during a truce."
		if gs.commission != "" {
			offer.subtext = "Suspended · Demands risk infamy until the campaign resumes."
		}
	} else if gs.commission == "" {
		locked := gs.portScore(gs.dockTown) < 20
		offer.subtext = "Sign free · " + target + " −10 now · Refusal spends it"
		if gs.registrationCloses(target) {
			offer.subtext = "Signing closes " + target + " ports (−10) · Refusal spends it"
			offer.accentColor = colorWarn
		}
		if locked {
			offer.subtext = "Requires +20 standing. Deliveries earn up to +4."
		}
		offer.buttons = []overlayAction{{label: "Accept (C)", style: btnSuccess, do: gs.takeCommission, disabled: locked, disabledReason: "Earn +20 standing first."}}
	}
	if gs.commission != "" {
		target = gs.papers.Enemy
		offer.text = fmt.Sprintf("%s letter #%d · %s ships", issuer, gs.papers.Serial, target)
		offer.buttons = []overlayAction{{label: "Return (R)", style: btnGhost, do: gs.surrenderLetter}}
	}
	rows := []overlayRow{}
	if target != "" {
		terms := fmt.Sprintf("One demand · No infamy · %s −12 on receipt · Prize proof +10 at home", target)
		if truce, _ := gs.treaty(issuer); truce {
			terms = "Truce · Demands add 10 infamy if filed · No new licensed prizes"
		}
		rows = append(rows, overlayRow{kind: rowSection, height: 28, text: gs.warStatus(issuer) + " · " + gs.frontLine(issuer)}, offer,
			overlayRow{text: terms},
			overlayRow{text: "Force adds 20 infamy if filed · Attacking the issuer voids the letter"})
	} else {
		rows = append(rows, overlayRow{kind: rowSection, text: "Neutral league · No letters of marque"})
	}
	if local != "Pirate" || gs.bounty.Ship != "" {
		rows = append(rows, gs.bountyRow())
	}
	rows = append(rows, overlayRow{kind: rowSection, text: fmt.Sprintf("Flags   ·   Infamy %d   ·   Shut at −50   ·   Naval cover at +60 or through an ally", gs.notoriety)})
	for _, f := range common.Flags {
		row := overlayRow{kind: rowCallout, height: 40, text: gs.portStanding(f.Name)}
		if f.Name == local {
			if msg := gs.localMail(); msg != "" {
				row.subtext = msg
				row.height = 60
			}
			row.text = gs.portStatus(gs.dockTown) + " · Local flag"
			if local != "Pirate" && gs.portProtects(gs.dockTown, gs.player.GetID()) {
				row.text += fmt.Sprintf(" · Seek cover within %d tiles", stationLimit)
			}
			row.heading = true
		}
		if gs.standing(f.Name).Score <= hostileScore {
			row.accentColor = colorDanger
		}
		if title := gs.patentLabel(f.Name); title != "" {
			row.text += " · " + title
		}
		for _, proof := range gs.papers.Receipts {
			if proof.Taken && proof.Issuer == f.Name {
				row.text += " · Proof aboard"
				break
			}
		}
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Flags and commissions", rows: rows}
}
