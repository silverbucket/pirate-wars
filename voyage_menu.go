package main

import (
	"pirate-wars/cmd/storage"
	"pirate-wars/cmd/world"
)

func voyageKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"S"}, label: "Save", cat: KeyCatAction, exec: (*GameState).saveNow},
		{key: []string{"R"}, label: "Last harbour", cat: KeyCatAction, exec: func(gs *GameState) { gs.returnToHarbour("R") }},
		{key: []string{"W"}, label: "Watch orders", cat: KeyCatAction, exec: func(gs *GameState) { gs.watchOpen = true }},
		{key: []string{"Escape", "V"}, label: "Back", cat: KeyCatAction, exec: func(gs *GameState) {
			gs.armed = ""
			gs.restoreSeaNotice()
			ViewType = world.ViewTypeMainMap
		}},
		careerItem(), quitItem(),
	}
}

func (gs *GameState) voyageScreen() overlayScreen {
	if gs.expeditionOpen {
		return gs.expeditionScreen()
	}
	if gs.watchOpen {
		return gs.watchScreen()
	}
	km := voyageKeyMap()
	styles := []buttonStyle{btnPrimary, btnDefault, btnInfo, btnGhost}
	buttons := make([]overlayAction, 0, len(styles))
	for i, item := range km[:len(styles)] {
		exec := item.exec
		buttons = append(buttons, overlayAction{
			label: barLabelFor(km, item.label),
			style: styles[i],
			do:    func() { exec(gs) },
		})
	}
	saved := overlayRow{
		kind:        rowCallout,
		text:        "Your voyage saves itself",
		subtext:     "In port, each new month at sea and when you quit.",
		accentColor: colorBrass,
	}
	if gs.saves.failed || gs.saves.dir == "" {
		saved.text, saved.subtext, saved.accentColor = "This voyage is not being saved", storage.SaveFailed, colorDanger
	}
	return overlayScreen{
		icon:     lanternIcon,
		title:    "Captain's Quarters",
		subtitle: "Voyage and watch orders",
		rows:     []overlayRow{gs.captainRow(), gs.ambitionRow(), saved, {kind: rowSpacer}, {buttons: buttons}},
	}
}

func (gs *GameState) saveNow() {
	ViewType = gs.seaView()
	switch {
	case gs.saves.dir == "" || gs.saveAway() != nil:
		gs.setNotice(storage.SaveFailed)
	case gs.fighting():
		gs.setNotice("Saved at the start of this battle. Break off to save again.")
	default:
		gs.setNotice("Voyage saved.")
	}
}

// harbourDate names the save that Last harbour opens, or is empty.
func (gs *GameState) harbourDate() string {
	if gs.saves.dir != "" && gs.saves.id != "" {
		for _, e := range listCareers(gs.saves.dir) {
			if e.id == gs.saves.id && e.loads {
				return e.harbour
			}
		}
	}
	return ""
}

func (gs *GameState) returnToHarbour(key string) {
	date := gs.harbourDate()
	if date == "" {
		gs.setNotice("You have not left a port yet.")
		return
	}
	if gs.confirm("harbour", "Go back to "+date+"? Later progress is lost. Press "+key+" again.") {
		gs.load(gs.saves.id, harbourSave)
	}
}

// reloadCareer opens the last save after a loss.
func (gs *GameState) reloadCareer() {
	if gs.saves.id == "" {
		gs.setNotice("There is no save to load.")
		return
	}
	gs.load(gs.saves.id, saveKinds...)
}
