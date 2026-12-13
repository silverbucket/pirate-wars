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
//
// The action bar names every binding, but it cannot explain the two things a new
// captain has no way to discover: that A and D turn relative to the current
// heading rather than snapping to a compass point, and that furled sails are a
// dead stop rather than a slow crawl.
func helpScreenSections(cfg sailing.Config) []helpSection {
	return []helpSection{
		{
			title: "Sailing",
			rows: [][2]string{
				{"A / D", "Tack one octant to port / starboard (relative to heading, 1/tick)"},
				{"W / S", "Set more / less sail — Furled sail means stopped, not slow"},
				{"1 / 2 / 3", "Jump directly to Full / Half / Furled sail"},
				{"Space", "Pause or resume (menus pause the voyage automatically)"},
				{"F", "Cycle voyage speed 1x, 2x, 4x, 8x (steering or coast restores 1x)"},
			},
		},
		{
			title: "Speed & Wind",
			rows: [][2]string{
				{"", "Speed = hull × sail × point of sail × wind."},
				{"", fmt.Sprintf("Running with the wind ×%.2f; pointed into the wind (in irons) ×%.2f.",
					cfg.PointOfSailRun, cfg.PointOfSailIrons)},
				{"", "Compass: cyan heading and gold wind together is fast; opposed is a standstill."},
			},
		},
		{
			title: "Ports & Ships",
			rows: [][2]string{
				{"Enter / O", "Dock at an adjacent harbour town"},
				{"X", "Examine ships and towns in sight (← / → to cycle)"},
				{"M", "Open the world chart / minimap"},
				{"G", "Captain's log at sea or in port (← / → for pages)"},
				{"H", "Hail a ship you have come alongside"},
			},
		},
		{
			title: "General",
			rows: [][2]string{
				{"? / F1", "Open or close Ship's Articles"},
				{"Esc", "Back out of any screen"},
				{"F3", "Toggle debug telemetry overlay"},
				{"Ctrl+Q", "Quit voyage (asks for confirmation)"},
			},
		},
	}
}

// helpOverlayScreen renders the manual as an overlay panel with crisp keycaps.
func (gs *GameState) helpOverlayScreen() overlayScreen {
	rows := []overlayRow{}
	for _, section := range helpScreenSections(gs.sailingCfg) {
		rows = append(rows, overlayRow{
			kind: rowSection,
			text: strings.ToUpper(section.title),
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
		overlayRow{kind: rowSpacer},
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

// quitConfirmScreen asks before ending the voyage. Nothing is saved between
// runs, so an unguarded Ctrl+Q next to Q on the keyboard throws the session away.
func (gs *GameState) quitConfirmScreen() overlayScreen {
	return overlayScreen{
		title:    "Abandon the Voyage?",
		subtitle: "Confirm Exit",
		rows: []overlayRow{
			{
				kind:        rowCallout,
				text:        "Unsaved Voyage Progress",
				subtext:     "Your cargo, gold, courier contracts, and charts are not saved between runs.",
				accentColor: colorDanger,
			},
			{kind: rowSpacer},
			{buttons: []overlayAction{
				{label: "Quit (Y)", style: btnDanger, do: gs.confirmQuit},
				{label: barLabelFor(quitConfirmKeyMap(), "Keep sailing"), style: btnPrimary, do: gs.cancelQuit},
			}},
		},
	}
}

// cancelQuit dismisses the quit confirmation and restores the screen it was
// raised from. Ctrl+Q is bound in every view, so returning to the main map would
// discard an open dock, hail, minimap or examine as the price of a mis-key.
func (gs *GameState) cancelQuit() {
	ViewType = gs.quitReturnView
}
