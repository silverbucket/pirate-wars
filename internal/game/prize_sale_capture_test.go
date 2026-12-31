//go:build capture

package game

// Replay the Red Bluff morning through the fleet view and the voyage clock.
func prizeSaleShots(dir string) []shotSpec {
	var shots []shotSpec
	for _, frame := range []string{"load", "captain", "offer", "carry", "sent", "waiting", "arrival", "receipt", "moored"} {
		shots = append(shots, shotSpec{name: "prize-sale-" + frame, setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(seasonTrial); err != nil {
				panic(err)
			}
			press(gs, "Y", "R", "H")
			if frame == "load" {
				return
			}
			press(gs, "O")
			if frame == "captain" {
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
