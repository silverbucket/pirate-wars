package game

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/economy"
)

func TestGalleyForecastMatchesMeals(t *testing.T) {
	for _, tc := range []struct {
		xp, morale, extra int
	}{{0, 1, 0}, {1, 2, 2}, {5, 2, 2}} {
		hero := officer{Name: "Marin", Post: quartermaster, XP: tc.xp}
		gs := GameState{clock: economy.NewClock(), company: shipCompany{Hands: 12, Officers: []officer{hero}}}
		gs.stores.Food = 6
		if gs.mealsLeft() != 6+tc.extra {
			t.Fatalf("wrong endurance for %+v", tc)
		}
		for _, hands := range []int{8, 11, 12, 13, 16, 18} {
			gs.company.Hands = hands
			for portions := 0; portions <= 8; portions++ {
				for food := 0; food <= maxFood; food++ {
					gs.stores = upkeep{Food: food, Portions: portions}
					forecast := gs.mealsLeft()
					if want := (2*portions + food*(12+2*tc.extra)) / hands; forecast != want {
						t.Fatalf("%d hands with %+v forecast %d meals, want %d", hands, gs.stores, forecast, want)
					}
					if gs.rationsFor(forecast) > food || gs.rationsFor(forecast+1) <= food {
						t.Fatalf("inconsistent shopping list with %+v", gs.stores)
					}
					for range forecast {
						if !gs.serveMeal() {
							t.Fatal("ran out before forecast")
						}
					}
					if gs.serveMeal() || gs.stores.Morale != forecast*tc.morale {
						t.Fatalf("unexpected meals or morale for %+v at %d rations and %d portions", tc, food, portions)
					}
				}
			}
		}
	}
}

func TestExtraMealSurvivesReliefAndReload(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	hero := gs.recruits[0]
	hero.Post = quartermaster
	hero.XP = 1
	gs.company.Officers = []officer{gs.company.Officers[0], hero}
	gs.stores.Food = 3
	gs.stores.Morale = 100
	gs.serveMeal()
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.serveMeal()
	loaded.serveMeal()
	if loaded.stores.Food != 0 || loaded.mealsLeft() != 1 || len(loaded.history) != 1 {
		t.Fatal("no extra meal at full morale", loaded.history)
	}
	loaded.company.Officers[1].Post = ""
	if !loaded.serveMeal() || loaded.serveMeal() || loaded.mealsLeft() != 0 {
		t.Fatal("saved meal lost or duplicated after changing watch")
	}
	saved.Stores.Portions = -1
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("impossible galley balance accepted")
	}
}

func TestQuartermasterCountsGalleySavings(t *testing.T) {
	gs := provisionVoyage(t)
	gs.stores.Food = 0
	gs.company.Hands = 14
	gs.company.Officers[0].Post = navigator
	hero := gs.recruits[0]
	hero.Post = quartermaster
	hero.XP = 1
	gs.company.Officers = []officer{gs.company.Officers[0], hero}
	gs.refreshActionBar()
	touch(t, gs, "Trip +")
	if gs.storePassage.Meals != 1 || gs.provisionQuote().buy != 3 {
		t.Fatal("expected three rations to cover one meal and two spare", gs.storePassage, gs.provisionQuote())
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if gs.rations() != 3 || gs.mealsLeft() != 3 {
		t.Fatal("incorrect departure stock")
	}
}

func TestFullWatchPortionsAndResupply(t *testing.T) {
	gs := provisionVoyage(t)
	gs.company.Hands = 18
	gs.company.Wounded = 4
	gs.stores.Food = 0
	gs.refreshActionBar()
	touch(t, gs, "Trip +")
	if q := gs.provisionQuote(); q.buy != 5 || q.keep != 9 || gs.storePassage.Meals != 1 {
		t.Fatalf("expected five rations to feed eighteen hands for three nights: %+v", q)
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if gs.mealsLeft() != 3 || !gs.serveMeal() || gs.rations() != 3 || gs.stores.Portions != 3 {
		t.Fatalf("first meal: %+v", gs.stores)
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.serveMeal() || loaded.rations() != 2 || loaded.stores.Portions != 0 {
		t.Fatal("leftovers lost on reload")
	}
	if !loaded.serveMeal() || loaded.serveMeal() || loaded.stores.Portions != 3 {
		t.Fatal("expected three spare portions but no fourth meal")
	}
	loaded.hold.Cargo.Add(economy.GoodProvisions, 1)
	if loaded.mealsLeft() != 1 || !loaded.serveMeal() || loaded.stores.Portions != 0 {
		t.Fatal("restocking failed to complete the meal")
	}
}
