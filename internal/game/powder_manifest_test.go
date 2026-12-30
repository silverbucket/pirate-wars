package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

func TestCampaignMixedToll(t *testing.T) {
	for _, path := range []string{"leave powder", "take powder", "send to consort", "share cloth"} {
		t.Run(path, func(t *testing.T) {
			gs := powderCrossing(t)
			save := gs.snapshot()
			load := &save.Traders[0]
			if path == "leave powder" {
				load.Extra[economy.GoodCloth] = 2
			} else {
				load.Good = economy.GoodCloth
				load.Extra[economy.GoodPowder] = 2
			}
			gs, err := save.restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			gs.saves.dir = t.TempDir()
			ViewType = world.ViewTypeMainMap
			if path == "send to consort" {
				gs.company.Hands = 20
				gs.manPrize(&prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(ship.Sloop)}, "Kestrel")
			}
			if out := os.Getenv("MIXED_POWDER_SAVE"); out != "" && path == "take powder" {
				if err := gs.saveVoyage(out); err != nil {
					t.Fatal(err)
				}
			}
			press(gs, "Enter", "F")
			if !strings.Contains(gs.audienceSpeech().words, "Ada Reed") {
				t.Error("The collector missed the powder aboard Ada Reed's ship.")
			}
			touch(t, gs, "Accept")
			press(gs, "Escape", "Escape", "H")
			if !strings.Contains(gs.demandRow(gs.hailedTrader()).subtext, "ammunition") {
				t.Fatal("The demand missed the ammunition in the mixed shipment.")
			}
			press(gs, "Down", "Enter")
			if path == "share cloth" {
				touch(t, gs, "Share")
				press(gs, "Escape")
			} else {
				press(gs, "Down", "Enter")
				if gs.scene.Kind != tollScene {
					t.Fatal("The captain did not offer a choice of cargo.")
				}
				readScene(gs)
				switch path {
				case "leave powder":
					press(gs, "Right", "Left", "Down")
				case "send to consort":
					press(gs, "E")
				}
				press(gs, "Right")
				resumeCargo(t, gs)
				press(gs, "Enter")
				resumeCargo(t, gs)
				press(gs, "Enter")
			}
			powder := path == "take powder" || path == "send to consort"
			if path == "send to consort" && gs.prizes[0].Cargo[economy.GoodPowder] != 1 {
				t.Fatal("The consort did not take the powder.")
			}
			press(gs, "Enter")
			if gs.diplomacy.Channel.Proof != powder || gs.standing("English").Score != 34 {
				t.Fatalf("Proof %t, English standing %d", gs.diplomacy.Channel.Proof, gs.standing("English").Score)
			}
			press(gs, "Escape")
			gs = reloaded(t, gs)
			gs.paused = false
			gs.processTick()
			if gs.truceCover("English") != powder || gs.WarState("English").AtWar == powder || !powder && gs.WarState("English").Talks != 18 {
				t.Fatal("The settlement did not follow the cargo taken.", gs.diplomacy)
			}
		})
	}
}
