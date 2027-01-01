package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/town"
)

// A letter of marque covers one demand, including a refusal. It never
// excuses an escalation or protects standing with the rival.
func (gs *GameState) licensed(flag string) bool {
	return gs.WarState(gs.commission).AtWar && gs.papers.Enemy == flag
}

func (gs *GameState) canIssueLetter(p *town.Town) bool {
	return gs.WarState(p.GetFlag()).AtWar && !gs.pledged(p.GetFlag()) && gs.portScore(p) >= 20
}

func (gs *GameState) takeCommission() {
	if gs.dockTown == nil || gs.dockPage != dockPageFlags || gs.commission != "" {
		return
	}
	flag := gs.dockTown.GetFlag()
	if !gs.canIssueLetter(gs.dockTown) {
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
	offer := overlayRow{kind: rowCallout, height: 60, icon: letterIcon, text: issuer + " letter of marque against " + target + " ships",
		subtext: "Your letter covers one demand, even if the captain refuses.", accentColor: colorBrass}
	if !gs.WarState(issuer).AtWar {
		offer.subtext = "The " + issuer + " sign no letters during a truce."
		if gs.commission != "" {
			offer.subtext = "Your letter is suspended. Demands risk infamy until the truce ends."
		}
	} else if gs.pledged(issuer) {
		offer.subtext = "Your peace pledge rules out new letters and bounties."
	} else if gs.commission == "" {
		locked := gs.portScore(gs.dockTown) < 20
		offer.subtext = "Signing costs 10 " + target + " standing. The letter covers one demand."
		if gs.registrationCloses(target) {
			offer.subtext = "Signing costs 10 " + target + " standing and shuts their ports to you."
			offer.accentColor = colorWarn
		}
		if locked {
			offer.subtext = "You need +20 standing here. Deliver letters to this port to earn up to 4 per delivery."
		}
		offer.buttons = []overlayAction{{label: signReply, style: btnSuccess, do: gs.takeCommission, disabled: locked, disabledReason: "Earn +20 standing first."}}
	}
	if gs.commission != "" {
		target = gs.papers.Enemy
		offer.text = fmt.Sprintf("%s letter of marque #%d against %s ships", issuer, gs.papers.Serial, target)
		offer.buttons = []overlayAction{{label: returnReply, style: btnGhost, do: gs.surrenderLetter}}
	}
	rows := gs.campaignRows(local)
	if target != "" {
		terms := fmt.Sprintf("A licensed demand adds no infamy. If the %s hear of it, you lose 12 standing with them.", target)
		if !gs.WarState(issuer).AtWar {
			terms = "During a truce, a demand adds 10 infamy if any port hears of it. No letter covers you."
		}
		rows = append(rows, offer, overlayRow{text: terms})
		if gs.WarState(issuer).AtWar {
			rows = append(rows, overlayRow{text: "Take the cargo under your letter and dock at a port flying the " + issuer + " flag to earn 10 standing."})
		}
		rows = append(rows,
			overlayRow{text: "A reported battle adds 20 infamy. Attacking " + issuer + " ships cancels the letter."})
	}
	if local != "Pirate" || gs.bounty.Ship != "" {
		rows = append(rows, gs.bountyRow())
	}
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Flags and commissions", rows: append(gs.standingRows(), rows...)}
}

func (gs *GameState) standingRows() []overlayRow {
	local := gs.dockTown.GetFlag()
	rows := []overlayRow{{kind: rowSection, text: fmt.Sprintf("Your standing at %s   ·   Infamy %d", gs.dockTown.GetName(), gs.notoriety)}}
	here := overlayRow{kind: rowCallout, height: 30, heading: true, text: gs.portStatus(gs.dockTown), subtext: gs.localMail()}
	if here.subtext != "" {
		here.height = 60
	}
	if gs.portProtects(gs.dockTown, gs.player.GetID()) {
		here.text += fmt.Sprintf(" · Patrols can respond within %d tiles", gs.watchLimit(local, gs.player.GetID()))
	}
	if title := gs.patentLabel(local); title != "" {
		here.text += " · " + title
	}
	rows = append(rows, here)
	var pair []tableCol
	for _, f := range common.Flags {
		if f.Name == local {
			continue
		}
		const half = (overlayWidth - 2*overlayPadding) / 2
		col := tableCol{x: 18 + len(pair)*half, maxW: half - 18, flag: f.Name, text: gs.portStanding(f.Name)}
		if gs.standing(f.Name).Score <= hostileScore {
			col.color = colorDanger
		}
		if title := gs.patentLabel(f.Name); title != "" {
			col.text += " · " + title
		}
		for _, proof := range gs.papers.Receipts {
			if proof.Taken && proof.Issuer == f.Name {
				col.text += " · Prize proof +10"
				break
			}
		}
		pair = append(pair, col)
		if len(pair) == 2 {
			rows = append(rows, overlayRow{kind: rowTableRow, height: 26, cols: pair})
			pair = nil
		}
	}
	rows = append(rows, overlayRow{text: "At −50 a port turns you away. At +60 with a navy or its ally, its patrols can protect you."})
	if who, sends := gs.wantedBill(); who != "" {
		rows = append(rows, overlayRow{kind: rowSection, text: who},
			overlayRow{text: sends},
			overlayRow{text: "Make peace at the buoy of one of their ports to end it. A year without crime also takes 10 off your infamy."})
	}
	return rows
}
