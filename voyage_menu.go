package main

import (
	"errors"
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
	return overlayScreen{
		icon:     lanternIcon,
		title:    "Captain's Quarters",
		subtitle: "Voyage and watch orders",
		rows: []overlayRow{
			gs.captainRow(),
			gs.ambitionRow(),
			{
				kind:        rowCallout,
				text:        "One save slot",
				subtext:     "Save overwrites this slot. Loading loses unsaved progress. After loading, press Space to sail.",
				accentColor: colorBrass,
			},
			{kind: rowSpacer},
			{buttons: buttons},
		},
	}
}

func voyagePath() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "pirate-wars", "voyage.sav"), err
}

func (gs *GameState) voyageFile(save bool) {
	if ViewType != world.ViewTypeLoss && ViewType != world.ViewTypeScene && ViewType != world.ViewTypeTitle {
		ViewType = world.ViewTypeMainMap
	}
	path, err := voyagePath()
	if err != nil {
		gs.setNotice("Cannot locate the save folder.")
		return
	}
	if save {
		if err = os.MkdirAll(filepath.Dir(path), 0700); err == nil {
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
		ViewType = gs.seaView()
	case errors.Is(err, os.ErrNotExist):
		gs.setNotice("No saved voyage yet.")
	case errors.Is(err, errIncompatible):
		gs.setNotice("Different chart version. Open this save in the original game.")
	case errors.Is(err, errSailingConfig):
		gs.setNotice("Sailing settings changed. Restore the original sailing.cfg.")
	case errors.Is(err, errCustomClock):
		gs.setNotice("This save uses a custom ticks_per_day. Open it in the game that made it.")
	case errors.Is(err, errEconomyConfig):
		gs.setNotice("Economy settings changed. Restore the original economy.cfg.")
	default:
		gs.setNotice("Cannot read save. Current voyage kept.")
	}
}
