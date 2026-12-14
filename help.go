package main

import (
	"fmt"
	"strings"

	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

// helpSection is one titled block of the help screen.
type helpSection struct {
	title string
	rows  [][2]string
}

// helpScreenSections is the game's manual.
func helpScreenSections(cfg sailing.Config) []helpSection {
	return []helpSection{
		{
			title: "Sailing",
			rows: [][2]string{
				{"A / D", "Tack port / starboard (relative to heading, one turn per tick)"},
				{"W / S", "Set more / less sail — Furled sail stops the ship completely"},
				{"1 / 2 / 3", "Jump directly to Full / Half / Furled sail"},
				{"Space", "Pause or resume sailing (menus pause the voyage too)"},
				{"F / 8", "Cycle 1x–8x speed / toggle 8x fast travel (steering restores 1x)"},
			},
		},
		{
			title: "Speed & Wind",
			rows: [][2]string{
				{"", fmt.Sprintf("Speed = hull × sail × point of sail × wind (run ×%.2f, in irons crawls at ×%.2f).",
					cfg.PointOfSailRun, cfg.PointOfSailIrons)},
				{"", "Compass: cyan needle is your heading; gold outer chevron is downwind."},
			},
		},
		{
			title: "Ports & Ships",
			rows: [][2]string{
				{"Enter / O", "Dock at an adjacent harbour (M Merchant, T Tavern, S Shipwright)"},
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
				{"? / F1", "Open or close Ship's Articles"},
				{"Esc", "Back out one screen or leave port"},
				{"F3 / Ctrl+Q", "Toggle debug telemetry / Quit voyage (with confirmation)"},
			},
		},
	}
}

// helpOverlayScreen renders the manual as an overlay panel with crisp keycaps.
func (gs *GameState) helpOverlayScreen() overlayScreen {
	rows := []overlayRow{}
	for _, section := range helpScreenSections(gs.sailingCfg) {
		rows = append(rows, overlayRow{
			kind:   rowSection,
			text:   strings.ToUpper(section.title),
			height: 20,
		})
		for _, r := range section.rows {
			if r[0] == "" {
				rows = append(rows, overlayRow{
					text:   r[1],
					dim:    true,
					height: 17,
				})
			} else {
				rows = append(rows, overlayRow{
					kind:   rowKeycap,
					keycap: r[0],
					desc:   r[1],
					text:   fmt.Sprintf("%s %s", r[0], r[1]),
					height: 22,
				})
			}
		}
	}
	rows = append(rows,
		overlayRow{kind: rowSpacer, height: 10},
		overlayRow{buttons: []overlayAction{
			{label: barLabelFor(helpKeyMap(), "Close help"), style: btnPrimary, do: gs.closeHelp},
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
		subtitle: "Confirm Exit",
		rows: []overlayRow{
			{
				kind:        rowCallout,
				text:        "Unsaved Voyage Progress",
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
