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
	// Stage the patrol early to exercise the warning. Month zero has no
	// patrol orders in a career, so this setup is only for rendering.
	for _, name := range []string{"patrol", "rum-bid", "landing"} {
		shots = append(shots, shotSpec{name: "fleet-payday-" + name, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(paydayTrial); err != nil {
				panic(err)
			}
			dest := gs.markedPort()
			gs.navy = newNavalPatrol(dest, gs.waterNear(dest.GetPos(), navyID))
			gs.navy.flag = "English"
			gs.navy.Line = lineOrders{Port: dest.GetID(), Month: gs.month(), Good: dest.Industry().Demand}
			press(gs, "Y", "J")
			if name != "patrol" {
				press(gs, "V")
			}
			if name == "landing" {
				press(gs, "J", "L", "Enter", "Space", "8")
				for i := 0; i < 3000 && gs.shownShip().atSea(); i++ {
					gs.advanceTravel(60)
				}
				if gs.shownShip().atSea() || gs.hold.Gold != 121 || gs.onStation(dest) {
					panic("unexpected patrol settlement")
				}
				press(gs, "G")
			}
		}})
	}
	add("sent", paydayTrial, "Y", "J", "J")
	add("stay", paydayTrial, "Y", "J", "J", "P")
	add("follow", paydayTrial, "Y", "J", "J", "W")
	add("back", paydayTrial, "Y", "J", "J", "L")
	add("post", paydayTrial, "Y", "J", "J", "Enter", "Enter", "O", "J", "Escape", "Y")
	add("home", paydayTrial, "Y", "J", "J", "L", "Enter", "Enter", "M", "A", "V")
	add("letter", paydayTrial, "Y", "J", "J", "L", "Enter", "Enter", "M", "A", "V", "Escape", "O")
	if frames := os.Getenv("FLEET_PAYDAY_FRAMES"); frames != "" {
		for _, name := range []string{"course", "mail", "paid", "indigo", "rum", "local", "solo", "sell", "via", "sell-via"} {
			key := "G"
			if name == "course" || name == "mail" {
				key = "Y"
			}
			add(name, filepath.Join(frames, name+".sav"), key)
		}
	}
	return shots
}
