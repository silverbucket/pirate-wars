package game

import (
	"fmt"

	"pirate-wars/internal/common"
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
	offer := overlayRow{kind: rowCallout, icon: letterIcon, text: issuer + " letter of marque against " + target + " ships",
		subtext: "Your letter covers one demand, even if the captain refuses.", accentColor: colorBrass}
	if truce, _ := gs.treaty(issuer); truce {
		offer.subtext = "The " + issuer + " sign no letters during a truce."
		if gs.commission != "" {
			offer.subtext = "Your letter is suspended. Demands risk infamy until the truce ends."
		}
	} else if gs.commission == "" {
		locked := gs.portScore(gs.dockTown) < 20
		offer.subtext = "Free to sign, but costs 10 " + target + " standing now. Covers one demand."
		if gs.registrationCloses(target) {
			offer.subtext = "Signing costs 10 " + target + " standing and shuts their ports to you."
			offer.accentColor = colorWarn
		}
		if locked {
			offer.subtext = "You need +20 standing here. Deliveries earn up to 4."
		}
		offer.buttons = []overlayAction{{label: "Accept (C)", style: btnSuccess, do: gs.takeCommission, disabled: locked, disabledReason: "Earn +20 standing first."}}
	}
	if gs.commission != "" {
		target = gs.papers.Enemy
		offer.text = fmt.Sprintf("%s letter of marque #%d against %s ships", issuer, gs.papers.Serial, target)
		offer.buttons = []overlayAction{{label: "Return (R)", style: btnGhost, do: gs.surrenderLetter}}
	}
	rows := []overlayRow{}
	if target != "" {
		terms := fmt.Sprintf("Demand cargo without infamy. %s standing falls 12 if their ports hear. Bring home proof of a prize for +10.", target)
		if truce, _ := gs.treaty(issuer); truce {
			terms = "During a truce, a demand adds 10 infamy if any port hears of it. No letter covers you."
		}
		rows = append(rows, overlayRow{kind: rowSection, height: 28, text: gs.warNews(issuer)}, offer,
			overlayRow{text: terms},
			overlayRow{text: "Battle still adds 20 infamy if any port hears. Attacking " + issuer + " ships cancels the letter."})
	} else {
		rows = append(rows, overlayRow{kind: rowSection, text: "This port is neutral and signs no letters of marque"})
	}
	if local != "Pirate" || gs.bounty.Ship != "" {
		rows = append(rows, gs.bountyRow())
	}
	rows = append(rows, overlayRow{kind: rowSection, text: fmt.Sprintf("Your standing   ·   Infamy %d   ·   Ports shut at −50   ·   Navy protects you at +60 or with their ally at +60", gs.notoriety)})
	for _, f := range common.Flags {
		row := overlayRow{kind: rowCallout, height: 40, text: gs.portStanding(f.Name)}
		if f.Name == local {
			if msg := gs.localMail(); msg != "" {
				row.subtext = msg
				row.height = 60
			}
			row.text = gs.portStatus(gs.dockTown) + " · This port"
			if local != "Pirate" && gs.portProtects(gs.dockTown, gs.player.GetID()) {
				row.text += fmt.Sprintf(" · Navy protects you within %d tiles", stationLimit)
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
				row.text += " · Prize proof aboard, dock for +10"
				break
			}
		}
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Flags and commissions", rows: rows}
}
