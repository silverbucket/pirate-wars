package game

import (
	"image"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// steadyButtons fails when a button moves, resizes, appears or vanishes while
// the player pages through one screen. slot names the buttons whose label
// changes in place.
func steadyButtons(t *testing.T, gs *GameState, name string, steps int, step func(i int), slot func(label string) string) {
	t.Helper()
	places := func() map[string]image.Rectangle {
		gs.refreshActionBar()
		checkChoiceLayout(t, gs, gs.currentOverlayScreen())
		out := map[string]image.Rectangle{}
		for _, b := range gs.buttons {
			label := b.label
			if slot != nil {
				label = slot(label)
			}
			if label != "" {
				out[label] = b.rect
			}
		}
		return out
	}
	first := places()
	for i := range steps {
		step(i)
		now := places()
		for label, rect := range first {
			if now[label] != rect {
				t.Errorf("%s step %d: %q moved from %v to %v", name, i, label, rect, now[label])
			}
		}
		for label := range now {
			if _, ok := first[label]; !ok {
				t.Errorf("%s step %d: %q appeared", name, i, label)
			}
		}
	}
}

// crewOfMany gives each officer a page with a different amount to say.
func crewOfMany() *GameState {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	for _, h := range gs.recruits[:5] {
		c.Officers = append(c.Officers, h)
	}
	c.Officers[1].Post, c.Officers[2].Post, c.Officers[3].Post = quartermaster, bosun, gunner
	c.Officers[0].Profile.HelmPerk = fullSailPerk
	c.Officers[2].FavorDone = true
	c.Officers[3].FavorDone, c.Officers[3].AmbitionDone = true, true
	c.Officers[3].Supper.Choice = crewFeast
	c.Officers[4].Vouched, c.Officers[4].FavorDone = true, true
	for id := range 4 {
		c.Officers[4].CaredBy[id] = true
	}
	return gs
}

func personSlot(label string) string {
	for _, slot := range [][]string{
		{"Stay and talk", "Supper (", "Talk (", "Homecoming ("}, {"Story", "More story", "Earlier story"},
		{"", "Give 1 ", "Buy and give", "Repair", "Orders"}, // Offers inside the page belong to one officer.
	} {
		for _, prefix := range slot[1:] {
			if strings.HasPrefix(label, prefix) {
				return slot[0]
			}
		}
	}
	return label
}

func TestCrewButtonsHoldStill(t *testing.T) {
	for _, port := range []bool{false, true} {
		gs := crewOfMany()
		ViewType = world.ViewTypeMainMap
		name := "officers at sea"
		if port {
			gs.enterDock(gs.adjacentDockTown())
			name = "officers in port"
		}
		gs.openCrew()
		cards := len(gs.crewCardList())
		steadyButtons(t, gs, "crew board", cards, func(int) { gs.moveCrew("Right") }, func(label string) string {
			if strings.HasSuffix(label, "(Enter)") {
				return "Open"
			}
			return label
		})
		gs.openPerson(0)
		steadyButtons(t, gs, name, 3*len(gs.company.Officers), func(i int) {
			if i%3 == 2 {
				gs.cycleHero(1)
			} else {
				gs.turnStory(1)
			}
		}, personSlot)
	}
}

func TestLogButtonsHoldStill(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.history = nil
	for range 2*logPageSize + 1 {
		gs.record(logEntry{Event: "Next"})
	}
	ViewType = world.ViewTypeMainMap
	gs.openLog()
	steadyButtons(t, gs, "log", 2, func(int) { gs.handleKeyPress("Left") }, nil)
	if gs.logPage != 2 {
		t.Fatalf("log page = %d, want the last", gs.logPage)
	}
}

func TestPortButtonsHoldStill(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	gs.enterDock(gs.adjacentDockTown())

	pages := []dockPage{dockPageMerchant, dockPageShipwright, dockPageStores, dockPageRecruit, dockPageHome}
	gs.openDockPage(dockPageTavern)
	steadyButtons(t, gs, "port tabs", len(pages), func(i int) { gs.openDockPage(pages[i]) }, func(label string) string {
		for _, tab := range []string{"Recruit", "Crew", "Pay & orders", "Merchant", "Tavern", "Shipwright", "Log"} {
			if strings.HasPrefix(label, tab+" (") {
				return label
			}
		}
		return ""
	})

	gs.openTavern()
	if gs.tavernRumor.TownID == "" {
		t.Fatal("the fixture needs a rumour about a port")
	}
	offer := func(label string) string {
		for _, prefix := range []string{"Mark on chart", "Plot wreck", "Take the spyglass", "Smuggle", "Nothing to take"} {
			if strings.HasPrefix(label, prefix) {
				return "Offer"
			}
		}
		return label
	}
	turns := []string{"Enter", "Right", "Enter", "Right", "Right", "Enter", "Right"}
	steadyButtons(t, gs, "tavern", len(turns), func(i int) { gs.handleKeyPress(turns[i]) }, offer)
	if !gs.company.hasGlass() || gs.markedLead != gs.tavernRumor {
		t.Fatal("the tavern visit skipped an offer")
	}

	gs.hold.Gold = 500
	gs.openDockPage(dockPageShipwright)
	steadyButtons(t, gs, "shipwright", 1, func(int) { gs.buyFineSails() }, func(label string) string {
		if strings.HasPrefix(label, "Fit sails for") || label == "Sails fitted" {
			return "Sails"
		}
		return label
	})
	if !gs.flagship.Fittings.FineSails {
		t.Fatal("the sails were not bought")
	}

	gs.openDockPage(dockPageMerchant)
	trade := func(label string) string {
		if strings.HasPrefix(label, "Buy ") || strings.HasPrefix(label, "Sell ") || label == "Cannot buy" || label == "None aboard" || label == "Cannot sell" {
			return ""
		}
		return label
	}
	trades := func() (out [2]image.Rectangle) {
		_, buttons := gs.overlayLayout(gs.currentOverlayScreen())
		for i := range out {
			out[i] = buttons[len(buttons)-4+i].rect
		}
		return out
	}
	first := trades()
	steadyButtons(t, gs, "merchant", 12, func(i int) {
		switch i % 4 {
		case 0:
			gs.merchantQty = []int{5, -1, 1}[i/4]
		case 1:
			gs.buyGoodAtDock(economy.AllGoods[i/4])
		case 2:
			gs.sellGoodAtDock(economy.AllGoods[i/4])
		case 3:
			gs.merchantSel = i / 4
		}
		if now := trades(); now != first {
			t.Errorf("trade buttons moved on step %d: %v to %v", i, first, now)
		}
	}, trade)
}

func TestFleetButtonsHoldStill(t *testing.T) {
	gs := crewOfMany()
	ViewType = world.ViewTypeMainMap
	gs.enterDock(gs.adjacentDockTown())
	gs.fleet.Port = gs.dockTown.GetID()
	for i := range gs.company.Officers {
		gs.company.Officers[i].FavorDone = true
		setTrust(&gs.company, &gs.company.Officers[i], 3)
	}
	gs.openFleet()
	gs.planTrip()
	missions := []string{"F", "E", "X", "P", "A", "1"}
	seen := map[sloopMission]bool{}
	steadyButtons(t, gs, "fleet", len(missions), func(i int) { gs.fleetKey(missions[i]); seen[gs.order.mission] = true }, func(label string) string {
		if strings.HasSuffix(label, " (D)") {
			return "Send"
		}
		for _, mission := range []string{"Trade", "Follow", "Escort", "Survey", "Patrol", "Raid"} {
			if strings.HasPrefix(label, mission+" ") {
				return mission
			}
		}
		if label == "Back (Esc)" {
			return label
		}
		return ""
	})
	if len(seen) < 4 {
		t.Fatalf("only %d missions were tried", len(seen))
	}
}
