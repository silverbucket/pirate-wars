package main

import (
	"fmt"
	"strings"

	"pirate-wars/cmd/world"
)

// helpSection is one titled block of the help screen.
type helpSection struct {
	title string
	rows  [][2]string
}

// helpScreenSections is the game's manual.
func helpScreenSections() []helpSection {
	return []helpSection{
		{
			title: "At the helm",
			rows: [][2]string{
				{"A / D", "Turn relative to the bow. Hold to turn. ← / → for fine steering."},
				{"W / S", "Raise or lower sail. 1 Full, 2 Half, 3 Furled to stop."},
				{"Space", "Pause or resume. F cycles time, 8 toggles fast travel."},
				{"M", "Chart. Tap water or a port. T to plot yourself. N sets course."},
				{"K", "Company. C captain, A posts, U crew, S ship, I gear."},
				{"V", "Captain’s quarters. S saves, R loads."},
				{"G", "Read the log at sea or in port. ← / → turns pages."},
			}},
		{title: "Alongside", rows: [][2]string{
			{"X", "Choose a ship with ← / →. Space hails it from one tile away."},
			{"T", "Track and steer yourself. T at sea ends any pursuit."},
			{"S / I", "In the spyglass, shadow at 2–3 tiles or intercept and pause."},
			{"H", "Hail alongside. D demands, J clashes, B boards, C claims."},
			{"Enter / O", "Dock at a nearby port."},
		}},
		{title: "In port", rows: [][2]string{
			{"↑ / ↓", "Choose a stop, Enter to visit. Esc goes back or leaves port."},
			{"H / J", "Recruit heroes and hands or take a courier letter."},
			{"M", "Visit the merchant. B buys and V sells the selected goods."},
			{"T / S / U", "Visit the tavern, shipwright or supplies."},
		}},
	}
}

// helpOverlayScreen renders the manual as an overlay panel with crisp keycaps.
func (gs *GameState) helpOverlayScreen() overlayScreen {
	sound := "On"
	if gs.settings.Muted {
		sound = "Muted"
	}
	motion := "Full"
	if gs.settings.ReducedMotion {
		motion = "Reduced"
	}
	rows := []overlayRow{}
	for _, section := range helpScreenSections() {
		rows = append(rows, overlayRow{
			kind:   rowSection,
			text:   strings.ToUpper(section.title),
			height: 24,
		})
		for _, r := range section.rows {
			rows = append(rows, overlayRow{kind: rowKeycap, keycap: r[0], desc: r[1], text: fmt.Sprintf("%s %s", r[0], r[1]), height: 22})
		}
	}
	rows = append(rows,
		overlayRow{kind: rowSpacer, height: 16}, overlayRow{buttons: []overlayAction{
			{label: "Motion · " + motion + " (M)", do: gs.toggleMotion},
			{label: "Sound · " + sound + " (S)", do: gs.toggleSound},
			{label: "Close help (Esc)", style: btnGhost, do: gs.closeHelp},
		}},
	)
	return overlayScreen{
		title:    "Ship's Articles",
		subtitle: "Helm & Controls",
		rows:     rows,
	}
}

func (gs *GameState) openHelp() {
	gs.helpReturnView = ViewType
	ViewType = world.ViewTypeHelp
}

// Return to the title when the articles were opened before setting sail.
func (gs *GameState) closeHelp() {
	ViewType = gs.helpReturnView
}

// quitConfirmScreen asks before ending the voyage. Safe option on the left,
// destructive Quit on the right — matching the action bar ordering.
func (gs *GameState) quitConfirmScreen() overlayScreen {
	if gs.quitReturnView == world.ViewTypeCreator || gs.quitReturnView == world.ViewTypeTitle || (gs.quitReturnView == world.ViewTypeHelp && gs.helpReturnView == world.ViewTypeTitle) {
		return overlayScreen{title: "Leave Pirate Wars?", subtitle: "Last call, Captain!", rows: []overlayRow{{buttons: []overlayAction{
			{label: "Back (Esc/N)", style: btnPrimary, do: gs.cancelQuit},
			{label: "Quit (Y)", style: btnDanger, do: gs.confirmQuit},
		}}}}
	}
	return overlayScreen{
		title:    "Abandon the Voyage?",
		subtitle: "Last call, Captain!",
		rows: []overlayRow{
			{
				kind:        rowCallout,
				text:        "Leave the helm?",
				subtext:     "Unsaved progress will be lost. Press V at sea to save your voyage.",
				accentColor: colorDanger,
			},
			{kind: rowSpacer},
			{buttons: []overlayAction{
				{label: barLabelFor(quitConfirmKeyMap(), "Keep sailing"), style: btnPrimary, do: gs.cancelQuit},
				{label: "Quit (Y)", style: btnDanger, do: gs.confirmQuit},
			}},
		},
	}
}

// cancelQuit dismisses the quit confirmation and restores the screen it was
// raised from.
func (gs *GameState) cancelQuit() {
	ViewType = gs.quitReturnView
}
