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
		{key: []string{"Escape", "V"}, label: "Back", cat: KeyCatAction, exec: func(gs *GameState) { ViewType = world.ViewTypeMainMap }},
		quitItem(),
	}
}

func (gs *GameState) voyageScreen() overlayScreen {
	km := voyageKeyMap()
	buttons := []overlayAction{}
	for _, item := range km[:3] {
		buttons = append(buttons, overlayAction{label: barLabelFor(km, item.label), do: func() { item.exec(gs) }})
	}
	return overlayScreen{title: "Captain's quarters", rows: []overlayRow{
		{heading: true, text: fmt.Sprintf("Day %d    %s    /    %d gold", 1+gs.clock.CurrentTick()/gs.clock.TicksPerDay(), gs.clock.TimeOfDay(), gs.hold.Gold)},
		{text: ""},
		{text: "Save replaces your previous voyage in the only slot."},
		{text: "Load discards unsaved progress and returns to sea paused."},
		{text: "Press Space to resume after loading.", dim: true},
		{text: ""},
		{buttons: buttons},
	}}
}

func (gs *GameState) voyageFile(save bool) {
	ViewType = world.ViewTypeMainMap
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
		gs.setNotice("Voyage loaded. Press Space to resume.")
	case errors.Is(err, os.ErrNotExist):
		gs.setNotice("No saved voyage yet.")
	case errors.Is(err, errIncompatible):
		gs.setNotice("Save requires the original game version and settings.")
	default:
		gs.setNotice("Cannot read save. Current voyage kept.")
	}
}
