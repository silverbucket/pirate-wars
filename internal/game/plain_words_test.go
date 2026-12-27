package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Sentences run longer than shorthand, and text that doesn't fit is cut off
// or drawn under a button.
func TestPlainWordsFitTheirPanels(t *testing.T) {
	keepView(t)
	for _, flag := range []string{"English", "French", "Spanish"} {
		for month := range 6 {
			ViewType = world.ViewTypeMainMap
			gs := newVoyage(zap.NewNop().Sugar(), 42)
			gs.clock = economy.ClockAt(month * economy.TicksPerMonth)
			berthAtFlag(t, gs, flag)
			ship := stageTrader(t, gs, 12)
			hail := func() {
				t.Helper()
				ViewType = world.ViewTypeMainMap
				press(gs, "H")
				if gs.hailedTrader() != ship {
					t.Fatal("not hailing the trader")
				}
				checkChoiceLayout(t, gs, gs.hailOverlayScreen())
			}
			hail()
			press(gs, "Escape", "Enter")
			checkChoiceLayout(t, gs, gs.dockMenuScreen())
			gs.job.bonus = firstVisit
			checkChoiceLayout(t, gs, gs.dockMenuScreen())
			gs.openDockPage(dockPageStores)
			for i := range 4 {
				gs.stores.Provision = []int{0, 4, 6, provisionPassage}[i]
				gs.stores.Reserve = i%2 == 1
				checkChoiceLayout(t, gs, gs.storesScreen())
			}
			gs.openDockPage(dockPageFlags)
			for _, score := range []int{0, 30, -38} {
				gs.changeStanding(flag, score)
				gs.changeStanding(rivalFlag(flag), -score)
				checkChoiceLayout(t, gs, gs.flagsScreen())
			}
			gs.bounty = bounty{Ship: ship.GetID(), Port: gs.dockTown.GetID()}
			gs.issueLetter(flag)
			checkChoiceLayout(t, gs, gs.flagsScreen())
			gs.closeDock()
			hail()
		}
	}
}
