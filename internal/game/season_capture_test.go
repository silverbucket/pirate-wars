//go:build capture

package game

import (
	"os"
	"path/filepath"

	"pirate-wars/internal/ship"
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
			if name == "offshore" {
				// Stage a deep-draught flagship off Red Bluff after the brig joins us.
				gs.flagship = ship.New(ship.Frigate)
				gs.company.Hands = 64
				gs.stowHold()
				gs.player.SetPos(gs.waterNear(gs.player.GetPos(), gs.player.GetID()))
			}
			if name == "hover" {
				gs.tap(800, 350)
			}
		}})
	}
	add("offer")
	add("sale", "G", "X")
	add("command", "C", "G")
	add("sell-sloop", "C", "G", "X")
	add("twelve", "C", "G", "Left", "Left", "Left", "Left")
	add("four", "R", "H")
	add("seven", "R", "H", "Right", "Right", "Right")
	add("eight", "R", "H", "Right", "Right", "Right", "Right")
	add("alone", "R", "H", "O")
	add("sent", "R", "H", "T")
	add("repeat", "R", "H", "T", "T")
	add("offshore", "R", "H", "W")
	add("company", "R", "H", "W")
	add("hover", "R", "H")
	shots[len(shots)-1].hover = "Send to Needle Rock"
	frames := os.Getenv("FLEET_SEASON_FRAMES")
	if frames == "" {
		return shots
	}
	for _, name := range []string{"arrival", "sell", "command", "sell-sloop", "four", "seven", "eight"} {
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
	for _, name := range []string{"fast", "docked"} {
		shots = append(shots, shotSpec{name: "fleet-season-" + name, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(filepath.Join(frames, "arrival.sav")); err != nil {
				panic(err)
			}
			if gs.paused {
				press(gs, "Space")
			}
			press(gs, "8")
			if gs.travelRate != 8 {
				panic("could not accelerate while waiting")
			}
			if name == "docked" {
				for range 1000 {
					if !gs.prizes[0].atSea() {
						break
					}
					gs.advanceTravel(60)
				}
				if gs.prizes[0].atSea() || gs.travelRate != 1 {
					panic("expected the prize to dock and end fast travel")
				}
			}
		}})
	}
	return shots
}
