package game

import (
	"encoding/json"
	"os"
	"path/filepath"

	"pirate-wars/internal/storage"
)

type gameSettings struct {
	Fullscreen    bool `json:",omitempty"`
	ReducedMotion bool
	Begun         bool  `json:",omitempty"` // A career has begun here, so the first quay isn't forced again.
	Tried         bool  `json:",omitempty"` // Only the practice battle has been played.
	Met           []int `json:",omitempty"` // Faces the player has sailed with, newest last.
	Music         int   `json:",omitempty"` // Steps down from full volume. See volumes.
	Effects       int   `json:",omitempty"`
	path          string
	seeded        bool // The player asked for a seed, so keep to it.
}

func readSettings(dir string) gameSettings {
	path := filepath.Join(dir, "settings.json")
	var s gameSettings
	if data, err := storage.Read(path); err == nil && json.Unmarshal(data, &s) != nil {
		s = gameSettings{}
	}
	s.path = path
	return s
}

func (gs *GameState) toggleMotion() {
	gs.settings.ReducedMotion = !gs.settings.ReducedMotion
	gs.saveSettings()
}

func (gs *GameState) saveSettings() {
	path := gs.settings.path
	if path == "" {
		return
	}
	data, err := json.Marshal(gs.settings)
	if err != nil || storage.Write(path, data) != nil {
		gs.setNotice("Settings changed for this session only")
	}
}

// Installed copies ship tunables beside the binary or in app resources. Go run and
// go test use a temporary executable and read the project files instead.
func gameConfigPath(name string) string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
			dir = filepath.Join(filepath.Dir(dir), "Resources")
		}
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return name
}
