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
	if truce, _ := gs.treaty(flag); truce || gs.portScore(gs.dockTown) < 20 {
		return
	}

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
			offer.subtext = "Suspended · Demands risk infamy until the campaign resumes."
		}
	} else if gs.commission == "" {
		locked := gs.portScore(gs.dockTown) < 20
		offer.subtext = "Free at +20 standing. Refusal uses the letter."
		if locked {
			offer.subtext = "Requires +20 standing. Deliveries earn up to +4."
		}
		offer.buttons = []overlayAction{{label: "Accept (C)", style: btnSuccess, do: gs.takeCommission, disabled: locked, disabledReason: "Earn +20 standing first."}}
	}
	rows := []overlayRow{{kind: rowSection, height: 28, text: "Letter of marque   ·   " + gs.warStatus(issuer)}, offer,
		{text: fmt.Sprintf("One licensed demand · No infamy · −12 when %s hears.", target)},
		{text: fmt.Sprintf("Force costs +20 infamy if filed. Demands against %s ships void this letter.", issuer)},
		gs.bountyRow(),
		{kind: rowSection, text: fmt.Sprintf("Flags   ·   Infamy %d   ·   Shut at −50   ·   Ally at +60", gs.notoriety)}}
	for _, f := range common.Flags {
		row := overlayRow{kind: rowCallout, height: 40, text: gs.portStanding(f.Name)}
		if f.Name == local {
			if msg := gs.localMail(); msg != "" {
				row.subtext = msg
				row.height = 60
			}
			row.text = gs.portStatus(gs.dockTown) + " · Local flag"
			row.heading = true
		}
		if gs.standing(f.Name).Score <= hostileScore {
			row.accentColor = colorDanger
		}
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Flags and commissions", rows: rows}
}
