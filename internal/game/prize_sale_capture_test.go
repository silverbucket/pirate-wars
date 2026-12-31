//go:build capture

package game

import "pirate-wars/internal/economy"

// Replay the Red Bluff morning through the fleet view and the voyage clock.
func prizeSaleShots(dir string) []shotSpec {
	var shots []shotSpec
	for _, frame := range []string{"older", "revised", "seven", "replace", "local", "blocked", "open", "patrol", "cancel", "closed", "load", "captain", "offer", "carry", "sent", "waiting", "arrival", "receipt", "moored"} {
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
			case "cancel", "revised", "seven":
				press(gs, "J", "J", "M")
				readScene(gs)
				press(gs, "Left", "Enter")
				if frame == "cancel" {
					return
				}
			case "older":
				board := gs.news[gs.adjacentDockTown().GetID()]
				id := gs.markedPort().GetID()
				r := board[id]
				r.Tick -= 2 * economy.TicksPerMonth
				board[id] = r
			case "closed":
				here := gs.adjacentDockTown()
				gs.decideStanding(here.GetFlag(), -100, here.GetID())
				press(gs, "J")
				return
			case "patrol", "blocked", "open", "replace":
				// Hold the market and patrol still to isolate the channel at arrival.
				dest := gs.markedPort()
				p := gs.shownShip()
				if frame == "replace" {
					for _, other := range gs.nearbyPorts() {
						if other.GetName() == "Heron Bay" {
							gs.pinPort(other)
						}
					}
					press(gs, "J", "J")
					if p.Port == dest.GetID() || p.Sale.Units == 0 {
						panic("expected an existing sale at a different buyer")
					}
					gs.pinPort(dest)
				} else {
					p.Vessel.H = 70
				}
				gs.navy = newNavalPatrol(dest, gs.waterNear(dest.GetPos(), navyID))
				gs.navy.flag = "English"
				gs.navy.Line = lineOrders{Port: dest.GetID(), Month: gs.month(), Good: economy.GoodRum}
				if !gs.onStation(dest) {
					panic("expected a blockade")
				}
				press(gs, "J")
				if frame == "patrol" || frame == "replace" {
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
			if frame == "older" || frame == "offer" || frame == "revised" {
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
			if frame == "seven" {
				if gs.hold.Gold != 80 || gs.hold.Cargo.Amount(economy.GoodRum) != 1 {
					panic("wrong payment for the revised sale")
				}
			}
			if frame == "receipt" || frame == "seven" {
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
