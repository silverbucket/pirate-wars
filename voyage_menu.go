package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"pirate-wars/cmd/world"
)

func voyageKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"S"}, label: "Save", cat: KeyCatAction, exec: func(gs *GameState) { gs.voyageFile(true) }},
		{key: []string{"R"}, label: "Load", cat: KeyCatAction, exec: func(gs *GameState) { gs.voyageFile(false) }},
		{key: []string{"W"}, label: "Watch orders", cat: KeyCatAction, exec: func(gs *GameState) { gs.watchOpen = true }},
		{key: []string{"Escape", "V"}, label: "Back", cat: KeyCatAction, exec: func(gs *GameState) {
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
	day := 1 + gs.clock.CurrentTick()/gs.clock.TicksPerDay()
	return overlayScreen{
		title:    "Captain's Quarters",
		subtitle: "Voyage & Watch Orders",
		rows: append(gs.company.roster(), []overlayRow{
			gs.ambitionRow(),
			{
				kind: rowKPI,
				kpis: []kpiCell{
					{label: "VOYAGE DAY", value: fmt.Sprintf("Day %d", day), color: colorText},
					{label: "SHIP'S CLOCK", value: gs.clock.TimeOfDay(), color: colorHeading},
					{label: "GOLD ABOARD", value: fmt.Sprintf("%dg", gs.hold.Gold), color: colorBrassBright},
				},
			},
			{
				kind:        rowCallout,
				text:        "One place in the logbook",
				subtext:     "Save overwrites your last voyage. Load loses unsaved progress. Space resumes sailing.",
				accentColor: colorBrass,
			},
			{kind: rowSpacer},
			{buttons: buttons},
		}...),
	}
}

func (gs *GameState) voyageFile(save bool) {
	if ViewType != world.ViewTypeLoss && ViewType != world.ViewTypeTitle {
		ViewType = world.ViewTypeMainMap
	}
	base, err := os.UserConfigDir()
	if err != nil {
		gs.setNotice("Cannot locate the save folder.")
		return
	}
	dir := filepath.Join(base, "pirate-wars")
	path := filepath.Join(dir, "voyage.sav")
	if save {
		if err = os.MkdirAll(dir, 0700); err == nil {
			err = gs.saveVoyage(path)
		}
		if err != nil {
			gs.setNotice("Save failed. Check folder permissions and free space.")
			return
		}
		gs.setNotice("Voyage saved.")
		return
	}
	err = gs.loadVoyage(path)
	switch {
	case err == nil:
		ViewType = world.ViewTypeMainMap
		gs.setNotice("Voyage loaded. Press Space to resume.")
	case errors.Is(err, os.ErrNotExist):
		gs.setNotice("No saved voyage yet.")
	case errors.Is(err, errIncompatible):
		gs.setNotice("Different chart version. Open this save in the original game.")
	case errors.Is(err, errSailingConfig):
		gs.setNotice("Sailing settings changed. Restore the original sailing.cfg.")
	case errors.Is(err, errEconomyConfig):
		gs.setNotice("Economy settings changed. Restore the original economy.cfg.")
	default:
		gs.setNotice("Cannot read save. Current voyage kept.")
	}
}
