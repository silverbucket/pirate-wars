package tavern

import (
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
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

	lead := PickRumor(cfg, npcs, town.TestTownsWith(dest), nil, nil, 0)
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
	if !strings.Contains(rumor, "cloth") {
		t.Fatalf("rumor = %q, want cargo good", rumor)
	}
	assertNoFlavorRumor(t, rumor)
}

func TestPickRumorTownShortageNamesRealTownAndGood(t *testing.T) {
	cfg := economy.DefaultConfig()
	shortTown := town.NewTownForTest(common.Coordinates{X: 5, Y: 6}, cfg)
	for _, g := range economy.AllGoods {
		_, high := cfg.StockRange(g)
		shortTown.Market().SetStock(g, high, cfg)
	}
	shortTown.Market().SetStock(economy.GoodPowder, cfg.PowderStockMin, cfg)

	lead := PickRumor(cfg, npc.TestNpcsWith(), town.TestTownsWith(shortTown), nil, seen(1, shortTown), 1)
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
	if !strings.Contains(rumor, "ammunition") || !strings.HasPrefix(lead.Deal, "Sell ammunition at ") || !strings.Contains(lead.Detail, "crates left") {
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
		rumor := PickRumor(cfg, npcs, towns, nil, seen(0, shortTown), seed).Text
		assertNoFlavorRumor(t, rumor)
	}
}

func seen(tick int, ports ...town.Town) map[string]npc.Report {
	board := make(map[string]npc.Report)
	for i := range ports {
		board[ports[i].GetID()] = npc.Sighting(&ports[i], "Anne", tick)
	}
	return board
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

func TestRaceQuotesTheBoardNotThePort(t *testing.T) {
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
	board := seen(0, dest)
	towns.GetByID(dest.GetID()).Market().SetStock(g, cfg.ClothStockMax, cfg) // Nobody here has heard yet.
	lead := PickRumor(cfg, npc.TestNpcsWith(local, trader), towns, &here, board, 16)
	if lead.TownID != dest.GetID() || !strings.Contains(lead.Text, "Anne left for "+dest.GetName()+" with 12 crates of cloth.") {
		t.Fatal(lead)
	}
	if want := "Sell cloth at " + dest.GetName() + " for up to 8g. Buy it here from 3g."; lead.Deal != want {
		t.Fatalf("deal = %q, want %q", lead.Deal, want)
	}
	if want := "That drops to about 5g once Anne unloads."; lead.Detail != want {
		t.Fatalf("detail = %q, want %q", lead.Detail, want)
	}
	if note := lead.HelmNote(economy.ClockAt(16)); note != "Cloth · Buy at 3g, sell at 8g\n5g after rivals · 2 days old" {
		t.Fatal(note)
	}
	if lead := PickRumor(cfg, npc.TestNpcsWith(trader), towns, &here, board, npc.StaleNews); lead.Quote != "" {
		t.Fatal("quoted old news", lead)
	}
}
