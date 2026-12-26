package main

import (
	"fmt"

	"pirate-wars/cmd/common"
)

// A letter of marque covers one demand, including a refusal. It never
// excuses an escalation or protects standing with the rival.
func rivalFlag(issuer string) string {
	switch issuer {
	case "French", "Pirate":
		return "English"
	case "English":
		return "French"
	case "Dutch":
		return "Spanish"
	case "Spanish":
		return "Dutch"
	}
	return ""
}

func (gs *GameState) licensed(flag string) bool {
	truce, _ := gs.treaty(gs.commission)
	return !truce && gs.commission != "" && rivalFlag(gs.commission) == flag
}

func (gs *GameState) takeCommission() {
	if gs.dockTown == nil || gs.dockPage != dockPageFlags || gs.commission != "" {
		return
	}
	flag := gs.dockTown.GetFlag()
	if truce, _ := gs.treaty(flag); truce || gs.standing(flag).Score <= 0 {
		return
	}
	gs.changeStanding(flag, -1)
	gs.commission = flag
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s commission · One %s demand", flag, rivalFlag(flag)))})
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
			offer.subtext = "Suspended · Demands cost notoriety until the campaign resumes."
		}
	} else if gs.commission == "" {
		locked := gs.standing(local).Score <= 0
		offer.subtext = fmt.Sprintf("Costs 1 %s standing. Refusal uses the letter.", local)
		if locked {
			offer.subtext = "Deliver a letter here to earn 1 standing."
		}
		offer.buttons = []overlayAction{{label: "Accept (C)", style: btnSuccess, do: gs.takeCommission, disabled: locked, disabledReason: "Earn friendly standing first."}}
	}
	rows := []overlayRow{{kind: rowSection, height: 28, text: "Letter of marque   ·   " + gs.warStatus(issuer)}, offer,
		{text: fmt.Sprintf("During a campaign, one licensed demand costs 0 notoriety and 1 %s standing.", target)},
		{text: fmt.Sprintf("Force costs +2 notoriety. Demands against %s ships void this letter.", issuer)},
		gs.bountyRow(),
		{kind: rowSection, text: fmt.Sprintf("Flags   ·   Notoriety %d   ·   Ports close at −2", gs.notoriety)}}
	for _, f := range common.Flags {
		row := overlayRow{kind: rowCallout, height: 40, text: gs.portStanding(f.Name)}
		if f.Name == local {
			if msg := gs.localMail(); msg != "" {
				row.subtext = msg
				row.height = 60
			}
			row.text += " · Local flag"
			row.heading = true
		}
		if gs.standing(f.Name).Reopens > 0 {
			row.accentColor = colorDanger
		}
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Flags and commissions", rows: rows}
}
