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
			title: "Sailing",
			rows: [][2]string{
				{"A / D", "Tack left or right relative to the bow, once per tick"},
				{"", "Cyan points where you steer. Gold points downwind."},
				{"W / S", "Raise or lower sail. Furl to stop."},
				{"1 / 2 / 3", "Full / Half / Furled sail"},
				{"Space", "Pause or resume sailing (menus pause the voyage too)"},
				{"F / 8", "Cycle speed or toggle fast travel. Steering restores 1×."},
			},
		},
		{
			title: "Ports & Ships",
			rows: [][2]string{
				{"Enter / O", "Dock nearby. M trades, T visits the tavern, S opens the yard."},
				{"X", "Examine · ← / → select · T tracks a ship or stops pursuit at sea"},
				{"M", "Open the World Chart and view marked bearings"},
				{"G", "Captain's log at sea or in port (← / → for pages)"},
				{"H", "Hail adjacent traders · ← / → switch ships"},
			},
		},
		{
			title: "General",
			rows: [][2]string{
				{"V / K", "Save or load at sea / assign crew in port (N or Q)"},
				{"Esc", "Back or leave port. At the dock, choose with ↑/↓ and Enter."},
			},
		},
	}
}

// helpOverlayScreen renders the manual as an overlay panel with crisp keycaps.
func (gs *GameState) helpOverlayScreen() overlayScreen {
	rows := []overlayRow{}
	for _, section := range helpScreenSections() {
		rows = append(rows, overlayRow{
			kind:   rowSection,
			text:   strings.ToUpper(section.title),
			height: 31,
		})
		for _, r := range section.rows {
			if r[0] == "" {
				rows = append(rows, overlayRow{
					text: r[1],
					dim:  true,
					kind: rowKeycap, desc: r[1], height: 18,
				})
			} else {
				rows = append(rows, overlayRow{
					kind:   rowKeycap,
					keycap: r[0],
					desc:   r[1],
					text:   fmt.Sprintf("%s %s", r[0], r[1]),
					height: 24,
				})
			}
		}
	}
	rows = append(rows,
		overlayRow{kind: rowSpacer, height: 16}, overlayRow{buttons: []overlayAction{
			{label: "Close help (Esc)", style: btnGhost, do: gs.closeHelp},
		}},
	)
	return overlayScreen{
		title:    "Ship's Articles",
		subtitle: "Helm & Controls",
		rows:     rows,
	}
}

// closeHelp returns to sailing from the help screen.
func (gs *GameState) closeHelp() {
	ViewType = world.ViewTypeMainMap
}

// quitConfirmScreen asks before ending the voyage. Safe option on the left,
// destructive Quit on the right — matching the action bar ordering.
func (gs *GameState) quitConfirmScreen() overlayScreen {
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
