package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type gameSettings struct {
	ReducedMotion bool
	Muted         bool
	path          string
}

func readSettings(dir string) gameSettings {
	path := filepath.Join(dir, "settings.json")
	var s gameSettings
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &s) != nil {
		s = gameSettings{}
	}
	s.path = path
	return s
}

func (gs *GameState) toggleMotion() {
	gs.settings.ReducedMotion = !gs.settings.ReducedMotion
	gs.saveSettings()
}

func (gs *GameState) toggleSound() {
	gs.settings.Muted = !gs.settings.Muted
	gs.saveSettings()
}

func (gs *GameState) saveSettings() {
	path := gs.settings.path
	if path == "" {
		return
	}
	data, err := json.Marshal(gs.settings)
	if err != nil || os.MkdirAll(filepath.Dir(path), 0700) != nil || writeAtomic(path, data) != nil {
		gs.setNotice("Settings changed for this session only")
	}
}
