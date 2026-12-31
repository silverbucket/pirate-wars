//go:build capture

package game

import "pirate-wars/internal/economy"

// Replay the Red Bluff morning through the fleet view and the voyage clock.
func prizeSaleShots(dir string) []shotSpec {
	var shots []shotSpec
	for _, frame := range []string{"local", "blocked", "open", "patrol", "cancel", "closed", "load", "captain", "offer", "carry", "sent", "waiting", "arrival", "receipt", "moored"} {
		shots = append(shots, shotSpec{name: "prize-sale-" + frame, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(seasonTrial); err != nil {
				panic(err)
			}
			press(gs, "Y", "R")
			if frame == "local" {
				press(gs, "Enter", "Enter", "M", "A")
				return
			}
			press(gs, "H")
			if frame == "load" {
				return
			}
			press(gs, "O")
			if frame == "captain" {
				return
			}
			switch frame {
			case "cancel":
				press(gs, "J", "J", "M")
				readScene(gs)
				press(gs, "Left", "Enter")
				return
			case "closed":
				here := gs.adjacentDockTown()
				gs.decideStanding(here.GetFlag(), -100, here.GetID())
				press(gs, "J")
				return
			case "patrol", "blocked", "open":
				// Hold the market and patrol still to isolate the channel at arrival.
				dest := gs.markedPort()
				p := gs.shownShip()
				p.Vessel.H = 70
				gs.navy = newNavalPatrol(dest, gs.waterNear(dest.GetPos(), navyID))
				gs.navy.flag = "English"
				gs.navy.Line = lineOrders{Port: dest.GetID(), Month: gs.month(), Good: economy.GoodRum}
				if !gs.onStation(dest) {
					panic("expected a blockade")
				}
				press(gs, "J")
				if frame == "patrol" {
					return
				}
				press(gs, "J", "Enter")
				if frame == "open" {
					gs.navy.SetPos(gs.waterNear(gs.player.GetPos(), navyID))
				}
				for i := 0; i < 20000 && p.atSea(); i++ {
					gs.prizeTick()
				}
				if p.atSea() || (frame == "blocked") != (p.Cargo[economy.GoodRum] == 8) {
					panic("wrong blockade result")
				}
				return
			}
			press(gs, "J")
			if frame == "offer" {
				return
			}
			if frame == "carry" {
				press(gs, "T")
				return
			}
			press(gs, "J")
			if frame == "sent" {
				return
			}
			press(gs, "Enter", "Space", "8")
			if gs.travelRate != 8 {
				panic("expected fast travel")
			}
			for i := 0; i < 3000 && gs.prizes[0].atSea(); i++ {
				gs.advanceTravel(60)
				if frame == "waiting" && i == 120 {
					press(gs, "Y")
					return
				}
			}
			if gs.prizes[0].atSea() || gs.travelRate != 1 {
				panic("expected the sale to stop fast travel")
			}
			if frame == "receipt" {
				press(gs, "G")
			}
			if frame == "moored" {
				// Open the fleet after the temporary banner has cleared.
				gs.notice = notice{}
				press(gs, "Y")
			}
		}})
	}
	return shots
}
