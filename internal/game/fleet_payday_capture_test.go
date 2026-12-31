//go:build capture

package game

import (
	"os"
	"path/filepath"
)

func paydayShots(dir string) []shotSpec {
	var shots []shotSpec
	add := func(name, path string, keys ...string) {
		shots = append(shots, shotSpec{name: "fleet-payday-" + name, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(path); err != nil {
				panic(err)
			}
			press(gs, keys...)
		}})
	}
	add("crew", paydayTrial, "Y")
	add("offer", paydayTrial, "Y", "J")
	add("compare", paydayTrial, "Y", "J", "V")
	add("sent", paydayTrial, "Y", "J", "J")
	add("back", paydayTrial, "Y", "J", "J", "L")
	add("home", paydayTrial, "Y", "J", "J", "L", "Enter", "Enter", "M", "A", "V")
	add("letter", paydayTrial, "Y", "J", "J", "L", "Enter", "Enter", "M", "A", "V", "Escape", "O")
	if frames := os.Getenv("FLEET_PAYDAY_FRAMES"); frames != "" {
		for _, name := range []string{"course", "mail", "paid", "indigo", "rum", "local", "solo", "sell"} {
			key := "G"
			if name == "course" || name == "mail" {
				key = "Y"
			}
			add(name, filepath.Join(frames, name+".sav"), key)
		}
	}
	return shots
}
