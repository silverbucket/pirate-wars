package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func provisionVoyage(t *testing.T) *GameState {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	// Leave just before the first meal, even on short passages.
	gs.clock = economy.ClockAt(economy.TicksPerMonth - 5)
	for _, key := range []string{"K", "P", "5", "K", "Enter", "O", "J", "U"} {
		gs.handleKeyPress(key)
	}
	if gs.company.Officers[0].Post != quartermaster || !gs.job.accepted || gs.dockPage != dockPageStores || gs.markedPort() == nil || gs.markedPort().GetID() != gs.job.destination {
		t.Fatal("expected marked dispatch destination and quartermaster at the stores")
	}
	return gs
}

func TestProvisionOrderOnDepartureAndReload(t *testing.T) {
	gs := provisionVoyage(t)
	gold, food := gs.hold.Gold, gs.stores.Food
	gs.handleKeyPress("R")
	for _, want := range []int{1, 4, 6, 8, 0, 1, 4, 6} {
		gs.handleKeyPress("Q")
		if gs.stores.Provision != want {
			t.Fatalf("order %d, want %d", gs.stores.Provision, want)
		}
	}
	gs.handleKeyPress("Escape")
	if !gs.stores.Reserve || gs.rations() != food || gs.hold.Gold != gold {
		t.Fatal("setting orders should not purchase stores")
	}
	entries := len(gs.history)
	gs.handleKeyPress("Escape")
	cost := (6 - food) * 6 // Two barrels at this port cost 6g each.
	if gs.rations() != 6 || gs.hold.Gold != gold-cost || len(gs.history) != entries+1 || gs.history[entries].Gold != -cost || gs.history[entries].PortID == "" {
		t.Fatalf("unexpected departure purchase: %+v, %dg, %+v", gs.stores, gs.hold.Gold, gs.history)
	}
	save := gs.snapshot()
	loaded, err := save.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.stores != gs.stores {
		t.Fatal("standing orders changed after reload")
	}
	loaded.handleKeyPress("Enter")
	loaded.handleKeyPress("Escape")
	if loaded.hold.Gold != gs.hold.Gold || len(loaded.history) != len(gs.history) || loaded.stores != gs.stores {
		t.Fatal("repeated departure charged for full stores")
	}
	save.Stores.Provision = 3
	if _, err := save.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted unknown provisioning order")
	}
}

func TestProvisioningProtectsWagesAndArrears(t *testing.T) {
	gs := provisionVoyage(t)
	gs.stores.Food = 0
	gs.stores.Arrears = wages
	gs.hold.Gold = 2*wages + gs.dockTown.Market().BuyPrice(economy.GoodProvisions) + 1
	gs.handleKeyPress("Q")
	gs.handleKeyPress("Q")
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if gs.stores.Reserve || gs.rations() != 1 || gs.stores.Arrears != wages || gs.hold.Gold != 2*wages+1 {
		t.Fatalf("quartermaster overspent or skipped an affordable ration: %+v, %dg", gs.stores, gs.hold.Gold)
	}
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("U")
	gs.handleKeyPress("R")
	press(gs, "M", "P", "B")
	if !gs.stores.Reserve || gs.rations() != 1 || gs.hold.Gold != 2*wages+1 {
		t.Fatal("manual purchase spent protected pay")
	}
	press(gs, "U", "O")
	if gs.stores.Arrears != 0 || gs.hold.Gold != wages+1 {
		t.Fatal("reserve blocked payment of overdue wages")
	}
	gs.handleKeyPress("R")
	price := gs.dockTown.Market().BuyPrice(economy.GoodProvisions)
	press(gs, "M", "P", "B")
	if gs.stores.Reserve || gs.rations() != 2 || gs.hold.Gold != wages+1-price {
		t.Fatal("captain could not spend released reserve")
	}
}

func TestProvisioningRequiresQuartermaster(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.stores.Provision = 8
	gold, food := gs.hold.Gold, gs.stores.Food
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Escape")
	if gs.hold.Gold != gold || gs.rations() != food {
		t.Fatal("navigator spent gold on a quartermaster order")
	}
}

func TestProvisionForMarkedPassage(t *testing.T) {
	gs := provisionVoyage(t)
	gs.stores.Food = 0
	gold := gs.hold.Gold
	estimate := gs.estimatePassage(gs.plannedRoute(gs.job.destination))
	if !estimate.Valid || estimate.Meals == 0 {
		t.Fatal("expected a passage crossing a month")
	}
	gs.handleKeyPress("Q")
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	want := min(maxFood, estimate.Meals+2)
	if gs.rations() != want || gs.hold.Gold != gold-want*6 {
		t.Fatalf("wanted %d meals plus two spare, got %d rations at %dg", estimate.Meals, gs.stores.Food, gold-gs.hold.Gold)
	}
}

func TestProvisionBudgetAndMissingRoute(t *testing.T) {
	gs := provisionVoyage(t)
	gs.stores.Food = 0
	gold := gs.hold.Gold
	gs.handleKeyPress("Q")
	gs.handleKeyPress("L")
	if q := gs.provisionQuote(); q.buy != 0 || q.issue == "" {
		t.Fatal("missing budget warning", q)
	}
	gs.handleKeyPress("L")
	if q := gs.provisionQuote(); q.buy != 1 || q.cost != 6 || q.issue == "" {
		t.Fatal("wrong 8g cap", q)
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if gs.hold.Gold != gold-6 || gs.rations() != 1 {
		t.Fatal("exceeded 8g cap")
	}
	gs.markedLead.TownID = ""
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Escape")
	if gs.rations() != 1 || gs.hold.Gold != gold-6 || gs.activeNotice() == "" {
		t.Fatal("bought without a passage")
	}
	saved := gs.snapshot()
	saved.Stores.Limit = -1
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("invalid budget accepted")
	}
}
