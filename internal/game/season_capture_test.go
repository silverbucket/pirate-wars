//go:build capture

package game

import (
	"os"
	"path/filepath"
)

func seasonShots(dir string) []shotSpec {
	var shots []shotSpec
	add := func(name string, keys ...string) {
		shots = append(shots, shotSpec{name: "fleet-season-" + name, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(seasonTrial); err != nil {
				panic(err)
			}
			press(gs, "Y")
			press(gs, keys...)
		}})
	}
	add("offer")
	add("sale", "G", "X")
	add("command", "C", "G")
	add("four", "R", "H")
	add("seven", "R", "H", "Right", "Right", "Right")
	add("eight", "R", "H", "Right", "Right", "Right", "Right")
	add("alone", "R", "H", "O")
	add("sent", "R", "H", "T")
	frames := os.Getenv("FLEET_SEASON_FRAMES")
	if frames == "" {
		return shots
	}
	for _, name := range []string{"arrival", "sell", "command", "four", "seven", "eight"} {
		shots = append(shots, shotSpec{name: "fleet-season-end-" + name, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(filepath.Join(frames, name+".sav")); err != nil {
				panic(err)
			}
			if name == "arrival" || name == "seven" {
				press(gs, "Y")
			} else if name != "eight" {
				press(gs, "G")
			}
		}})
	}
	return shots
}
