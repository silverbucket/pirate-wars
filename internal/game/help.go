package game

import (
	"fmt"

	"pirate-wars/internal/world"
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
				{"K", "Crew, at sea or in port. Enter opens, P changes a post."},
				{"V", "Captain’s quarters. S saves, R loads."},
				{"G", "Read the log at sea or in port. ← / → turns pages."},
			}},
		{title: "Alongside", rows: [][2]string{
			{"X", "Choose a ship with ← / →. Space hails it from one tile away."},
			{"T", "Track and steer yourself. T at sea ends any pursuit."},
			{"S / I", "In the spyglass, shadow at 2–3 tiles or intercept and pause."},
			{"H", "Hail. D demands, F battles, C claims."},
			{"Y", "Your ships, once you have taken one. At sea or in port."},
			{"Enter / O", "Dock at a nearby port."},
		}},
		{title: "In port", rows: [][2]string{
			{"↑ / ↓", "Choose a stop, Enter to visit. Esc goes back or leaves port."},
			{"H / J", "Recruit officers and hands or take a courier letter."},
			{"M", "Merchant. P selects provisions. ← / → set quantity. B buys, V sells."},
			{"T / S / U", "Visit the tavern, shipwright or crew pay and orders."},
		}},
	}
}

// helpOverlayScreen renders the manual as an overlay panel with crisp keycaps.
func (gs *GameState) helpOverlayScreen() overlayScreen {
	motion := "Full"
	if gs.settings.ReducedMotion {
		motion = "Reduced"
	}
	rows := []overlayRow{}
	for _, section := range helpScreenSections() {
		rows = append(rows, overlayRow{
			kind:   rowSection,
			text:   section.title,
			height: 24,
		})
		for _, r := range section.rows {
			rows = append(rows, overlayRow{kind: rowKeycap, keycap: r[0], desc: r[1], text: fmt.Sprintf("%s %s", r[0], r[1]), height: 22})
		}
	}
	rows = append(rows,
		overlayRow{kind: rowSpacer, height: 16}, overlayRow{buttons: []overlayAction{
			{label: "Motion · " + motion + " (M)", minWidth: 210, do: gs.toggleMotion},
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
	from := gs.quitReturnView
	if from == world.ViewTypeOptions {
		from = gs.optionsReturnView
	}
	if from == world.ViewTypeCreator || from == world.ViewTypeTitle || from == world.ViewTypeCareers || from == world.ViewTypeBattle && !gs.duel.voyage || from == world.ViewTypeBrawl && gs.brawl.practice || from == world.ViewTypeBeach && gs.beach.practice || (from == world.ViewTypeHelp && gs.helpReturnView == world.ViewTypeTitle) {
		return overlayScreen{title: "Leave Pirate Wars?", subtitle: "Last call, Captain!", rows: []overlayRow{{buttons: []overlayAction{
			{label: "Back (Esc/N)", style: btnPrimary, do: gs.cancelQuit},
			{label: "Quit (Y)", style: btnDanger, do: gs.confirmQuit},
		}}}}
	}
	text, subtext, accent := "Leave the helm?", "Your voyage is saved. Continue from the title screen.", colorBrass
	switch {
	case gs.saves.failed || gs.saves.dir == "":
		text, subtext, accent = "This voyage is not saved", "Quit anyway and you lose everything since the last save.", colorDanger
	case gs.fighting():
		subtext = "You will come back to the start of this battle."
	case from == world.ViewTypeBrawl && gs.brawl.state < brawlEnding:
		subtext = "You will come back to the start of this fight."
	case !gs.captainLost && (gs.loss.months > 0 || gs.scene.Kind == defeatScene):
		subtext = "Quit before taking a ship and your last save stays untouched."
	case !gs.canSave():
		subtext = "This career is over. Its last save is untouched."
	}
	return overlayScreen{
		title:    "Leave the Voyage?",
		subtitle: "Last call, Captain!",
		rows: []overlayRow{
			{
				kind:        rowCallout,
				text:        text,
				subtext:     subtext,
				accentColor: accent,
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
