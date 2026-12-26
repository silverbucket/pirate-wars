package tavern

import (
	"strings"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/town"
)

var flavorRumors = []string{
	"hidden cove",
	"navy patrols",
	"merchant fleet",
}

func TestPickRumorShipIntelNamesRealNPC(t *testing.T) {
	cfg := economy.DefaultConfig()
	dest := town.NewTownForTest(common.Coordinates{X: 2, Y: 3}, cfg)

	trader := npc.Npc{}
	trader.SetTestState("Anne Bonny", dest, economy.GoodCloth, 12)
	npcs := npc.TestNpcsWith(trader)

	lead := PickRumor(cfg, npcs, town.TestTownsWith(dest), nil, 0)
	if lead.TownID != dest.GetID() {
		t.Fatal("trader lead lost its destination")
	}
	rumor := lead.Text
	if !strings.Contains(rumor, "Anne Bonny") {
		t.Fatalf("rumor = %q, want trader name", rumor)
	}
	if !strings.Contains(rumor, dest.GetName()) {
		t.Fatalf("rumor = %q, want destination %q", rumor, dest.GetName())
	}
	if !strings.Contains(rumor, "Cloth") {
		t.Fatalf("rumor = %q, want cargo good", rumor)
	}
	assertNoFlavorRumor(t, rumor)
}

func TestPickRumorTownShortageNamesRealTownAndGood(t *testing.T) {
	cfg := economy.DefaultConfig()
	shortTown := town.NewTownForTest(common.Coordinates{X: 5, Y: 6}, cfg)
	shortTown.Market().SetStock(economy.GoodPowder, cfg.PowderStockMin, cfg)

	lead := PickRumor(cfg, npc.TestNpcsWith(), town.TestTownsWith(shortTown), nil, 1)
	if lead.HeardAt != 1 || !strings.Contains(lead.HelmNote(economy.ClockAt(21)), "2 days old") {
		t.Fatal("shortage age should start at the report")
	}
	if lead.TownID != shortTown.GetID() {
		t.Fatal("shortage lead lost its port")
	}
	rumor := lead.Text
	if !strings.Contains(rumor, shortTown.GetName()) {
		t.Fatalf("rumor = %q, want town %q", rumor, shortTown.GetName())
	}
	if !strings.Contains(rumor, "powder") || !strings.HasPrefix(lead.Deal, "Powder sells for") || !strings.Contains(lead.Detail, "crates left") {
		t.Fatalf("rumor = %+v, want short good", lead)
	}
	assertNoFlavorRumor(t, rumor)
}

func TestPickRumorNeverUsesFlavorLines(t *testing.T) {
	cfg := economy.DefaultConfig()
	dest := town.NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg)
	shortTown := town.NewTownForTest(common.Coordinates{X: 9, Y: 9}, cfg)
	shortTown.Market().SetStock(economy.GoodRum, cfg.RumStockMin, cfg)

	trader := npc.Npc{}
	trader.SetTestState("Calico Jack", dest, economy.GoodRum, 5)
	npcs := npc.TestNpcsWith(trader)
	towns := town.TestTownsWith(dest, shortTown)

	for seed := 0; seed < 8; seed++ {
		rumor := PickRumor(cfg, npcs, towns, nil, seed).Text
		assertNoFlavorRumor(t, rumor)
	}
}

func assertNoFlavorRumor(t *testing.T, rumor string) {
	t.Helper()
	lower := strings.ToLower(rumor)
	for _, flavor := range flavorRumors {
		if strings.Contains(lower, flavor) {
			t.Fatalf("rumor = %q contains flavor line %q", rumor, flavor)
		}
	}
}

func TestRaceUsesLivePricesWithoutDelivering(t *testing.T) {
	cfg := economy.DefaultConfig()
	here := town.NewTownForTest(common.Coordinates{X: 1}, cfg)
	dest := town.NewTownForTest(common.Coordinates{X: 3, Y: 4}, cfg)
	g := economy.GoodCloth
	here.Market().SetStock(g, cfg.ClothStockMax, cfg)
	dest.Market().SetStock(g, cfg.ClothStockMax, cfg)
	var local, trader npc.Npc
	local.SetTestState("Local", here, g, 12)
	trader.SetTestState("Anne", dest, g, 12)
	dest.Market().SetStock(g, cfg.ClothStockMin, cfg)
	towns := town.TestTownsWith(here, dest)
	lead := PickRumor(cfg, npc.TestNpcsWith(local, trader), towns, &here, 0)
	if lead.TownID != dest.GetID() || !strings.Contains(lead.Text, "Anne is taking 12 crates of cloth to "+dest.GetName()) {
		t.Fatal(lead)
	}
	if want := "Cloth sells for up to 8g at " + dest.GetName() + " and costs from 3g here."; lead.Deal != want {
		t.Fatalf("deal = %q, want %q", lead.Deal, want)
	}
	if want := "That drops to about 5g once Anne unloads. Their ship has 5 tiles to go."; lead.Detail != want {
		t.Fatalf("detail = %q, want %q", lead.Detail, want)
	}
	if note := lead.HelmNote(economy.ClockAt(0)); note != "Cloth · Cost 3g · Sells for 8g\n5g after rival cargo · fresh" {
		t.Fatal(note)
	}
	if *towns.GetByID(dest.GetID()).Market() != *dest.Market() {
		t.Fatal("rumor changed stock")
	}
}
