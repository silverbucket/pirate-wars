package main

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
)

func TestGalleyForecastMatchesMeals(t *testing.T) {
	for _, tc := range []struct {
		background        string
		xp, morale, extra int
	}{{"", 0, 1, 0}, {"Merchant", 0, 2, 2}, {"", 1, 2, 2}, {"Merchant", 1, 3, 3}} {
		hero := officer{Name: "Marin", Station: cook, XP: tc.xp}
		hero.Profile.Attributes = startingAttributes(tc.background)
		gs := GameState{clock: economy.NewClock(240), company: shipCompany{Hands: 12, Companions: []officer{hero}}}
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
					if want := (portions + food*(6+tc.extra)) / ((hands + 1) / 2); forecast != want {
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
	hero.Station = cook
	hero.XP = 1
	hero.Profile.Attributes = startingAttributes("Merchant")
	gs.company.Companions = []officer{hero}
	gs.stores.Food = 2
	gs.stores.Morale = 100
	gs.serveMeal()
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.serveMeal()
	if loaded.stores.Food != 0 || loaded.mealsLeft() != 1 || len(loaded.history) != 1 {
		t.Fatal("no extra meal at full morale", loaded.history)
	}
	loaded.company.Companions[0].Station = ""
	if !loaded.serveMeal() || loaded.serveMeal() || loaded.mealsLeft() != 0 {
		t.Fatal("saved meal lost or duplicated after changing watch")
	}
	saved.Stores.Portions = 9
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("impossible galley balance accepted")
	}
}

func TestQuartermasterCountsGalleySavings(t *testing.T) {
	gs := provisionVoyage(t)
	gs.stores.Food = 0
	hero := gs.recruits[0]
	hero.Station = cook
	hero.XP = 1
	hero.Profile.Attributes = startingAttributes("Merchant")
	gs.company.Companions = []officer{hero}
	gs.handleKeyPress("Q")
	if gs.storePassage.Meals != 1 || gs.provisionQuote().buy != 2 {
		t.Fatal("expected two rations to cover one meal and two spare", gs.storePassage, gs.provisionQuote())
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if gs.stores.Food != 2 || gs.mealsLeft() != 3 {
		t.Fatal("incorrect departure stock")
	}
}

func TestFullWatchPortionsAndResupply(t *testing.T) {
	gs := provisionVoyage(t)
	gs.company.Hands = maxHands
	gs.company.Wounded = 4
	gs.stores.Food = 0
	gs.handleKeyPress("Q")
	if q := gs.provisionQuote(); q.buy != 5 || q.keep != 9 || gs.storePassage.Meals != 1 {
		t.Fatalf("expected five rations to feed eighteen hands for three nights: %+v", q)
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	if gs.mealsLeft() != 3 || !gs.serveMeal() || gs.stores.Food != 3 || gs.stores.Portions != 3 {
		t.Fatalf("first meal: %+v", gs.stores)
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.serveMeal() || loaded.stores.Food != 2 || loaded.stores.Portions != 0 {
		t.Fatal("leftovers lost on reload")
	}
	if !loaded.serveMeal() || loaded.serveMeal() || loaded.stores.Portions != 3 {
		t.Fatal("expected three spare portions but no fourth meal")
	}
	loaded.buyFood()
	if loaded.mealsLeft() != 1 || !loaded.serveMeal() || loaded.stores.Portions != 0 {
		t.Fatal("restocking failed to complete the meal")
	}
}
