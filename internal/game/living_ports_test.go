package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Use ordinary traffic for the entire year. Stage only the captain's
// position and cargo on the last day, never the port's books.
func TestOldLanternTrial(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 43)
	gs.months.remaining = 12*economy.TicksPerMonth - economy.TicksPerDay
	for gs.months.remaining > 0 {
		gs.advanceMonths(gs.months.remaining)
	}
	const id = "t026194"
	port := gs.towns.GetByID(id)
	if port == nil || port.GetName() != "Old Lantern" || !port.Harbour.PreviousGood || port.Harbour.Supplied != 2 || port.StillNeeded() != 5 {
		t.Fatal("expected Old Lantern to be one delivery short after ordinary traffic")
	}
	gs.player.SetPos(berthAt(t, gs, id))
	gs.hold.Cargo.Add(economy.GoodCloth, 5)
	gs.company.Officers[0].XP = 1
	gs.company.Captain = "Ada North"
	ordinaryCost := 0
	for _, sell := range []bool{false, true} {
		g, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		ViewType = world.ViewTypeMainMap
		p := g.towns.GetByID(id)
		g.saves.dir = t.TempDir()
		press(g, "Enter", "M", "Down", "Down", "A")
		if g.dockPage != dockPageMerchant || !strings.Contains(screenText(g.dockMerchantScreen(p)), "If you sell us 5 bales of cloth today") {
			t.Fatalf("cannot see final shortage: %s", screenText(g.currentOverlayScreen()))
		}
		if sell {
			press(g, "V", "I", "Right")
			if !strings.Contains(g.workRequest(p).detail, "warehouse comes first") {
				t.Fatal("the quay must yield to the warehouse", g.workRequest(p).detail)
			}
			press(g, "Escape")
		}
		press(g, "Escape", "Escape")
		if g.paused {
			press(g, "Space")
		}
		for range economy.TicksPerDay {
			sailTick(g)
		}
		t.Logf("sold %v: tick %d, %dg, %d rum, %+v, view %d", sell, g.clock.CurrentTick(), g.hold.Gold, p.Market().Stock(economy.GoodRum), p.Harbour, ViewType)
		if (p.Harbour.Warehouse == town.Developed) != sell || (p.Harbour.Quay == town.Developed) == sell || g.month() != 12 {
			t.Fatal("the last shipment must decide whether the warehouse opens")
		}
		press(g, "Enter", "M")
		checkChoiceLayout(t, g, g.dockMerchantScreen(p))
		_, capacity := g.economyCfg.StockRange(economy.GoodRum)
		if sell {
			capacity += town.ExtraStorage
		}
		if p.Market().Stock(economy.GoodRum) != capacity {
			t.Fatalf("sold %v: expected %d rum after review", sell, capacity)
		}
		// Compare the cost with the same empty, well-funded sloop. Keeping
		// the delivery aboard also changes our available space and purse.
		market, hold, gold := *p.Market(), economy.NewCargoHold(20), 500
		if economy.BuyFromTown(&market, &hold, &gold, g.economyCfg, economy.GoodRum, 20) != 20 {
			t.Fatal("could not load a sloop")
		}
		cost := 500 - gold
		t.Logf("sold %v: 20 barrels cost %dg", sell, cost)
		if !sell {
			ordinaryCost = cost
		} else if cost >= ordinaryCost {
			t.Fatal("the warehouse gave no reason to return")
		}
	}
}

func TestQuayRecoveryAshore(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	// On chart 2 Rum Harbour idles and reopens with either merchant approach.
	gs := newVoyage(zap.NewNop().Sugar(), 2)
	// Leave wind, pirates, markets and traders running. Only the player
	// stays out of the way. A warehouse must go through all three changes.
	opened := map[string]bool{}
	idle := map[string]int{}
	for range 10 {
		gs.passMonths(town.SeasonMonths, "Away")
		for gs.months.remaining > 0 {
			gs.advanceMonths(gs.months.remaining)
		}
		for _, p := range gs.towns.GetTowns() {
			id := p.GetID()
			switch p.Harbour.Warehouse {
			case town.Idle:
				if !opened[id] {
					t.Fatal("a warehouse idled before it opened")
				}
				idle[id] = gs.month()
			case town.Developed:
				opened[id] = true
				before, ok := idle[id]
				if !ok {
					continue
				}
				t.Logf("%s was idle in month %d and reopened in month %d", p.GetName(), before, gs.month())
				return
			}
		}
	}
	t.Fatal("no port built, idled and reopened its warehouse in five years")
}

func TestCampaignOrder(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	p := gs.towns.GetByID("t145327")
	const powder = economy.GoodPowder
	cfg := gs.economyCfg
	draw := func(month, stock int) (int, int) {
		gs.clock = economy.ClockAt(month*economy.TicksPerMonth - 1)
		p.Market().SetStock(powder, stock, cfg)
		gs.calendarAndMarkets()
		return p.Market().Stock(powder), p.Market().SellPrice(powder, cfg)
	}
	// A relief voyage secures a truce at the next round of talks.
	gs.diplomacy.Channel.Relief = true
	talks := gs.diplomacy.Channel.Next
	war, bid := draw(talks, 30)
	if gs.campaignOrder(p) || war != 9 {
		t.Fatal("expected 21 powder under French campaign orders")
	}
	peace, ordinary := draw(talks+1, 30)
	if gs.campaignOrder(p) || peace != 16 || ordinary >= bid {
		t.Fatalf("truce stock %d and bid %d, campaign bid %d", peace, ordinary, bid)
	}
	if got, _ := draw(talks+2, 0); got != 0 {
		t.Fatal("truce refilled the market")
	}
	if got, _ := draw(talks+3, 4); got != 0 {
		t.Fatal("drew more than the port had")
	}
	news := npc.Sighting(p, "Ada", gs.clock.CurrentTick())
	p.Market().SetStock(powder, 18, cfg)
	then := news.Market(cfg)
	if p.Market().SellPrice(powder, cfg) >= then.SellPrice(powder, cfg) {
		t.Fatal("delivery did not ease the bid")
	}
	t.Logf("30 powder, war %d left, sell for %dg, truce %d left, sell for %dg", war, bid, peace, ordinary)
}

func TestQuayAcrossSurrender(t *testing.T) {
	gs := lastPowder(t)
	p := gs.markedPort()
	p.Harbour = town.Harbour{Facilities: town.Facilities{Warehouse: town.Developed, Quay: town.Developed}, Opening: 2, ExportOpening: 10, Months: 4, Supplied: 2}
	old := npc.Sighting(p, "Ada", gs.clock.CurrentTick())
	for range gs.siege.Deadline {
		if gs.paused {
			press(gs, "Space")
		}
		gs.processTick()
	}
	if p.GetFlag() != "English" || p.Harbour.Warehouse != town.Developed {
		t.Fatal("surrender replaced the harbour")
	}
	saved := gs.snapshot()
	next, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if q := next.markedPort(); q.GetFlag() != "English" || q.Harbour != p.Harbour || q.Industry() != p.Industry() {
		t.Fatal("reload changed the occupied port")
	}
	p.Harbour.Warehouse = town.Idle
	if !strings.Contains(gs.tradeReport(p, old.Facilities), "were open") {
		t.Fatal("the warehouse changed in a dated report")
	}
	saved.Harbours[p.GetID()] = town.Harbour{Months: 1, Supplied: 2}
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("accepted impossible progress")
	}
	saved.Harbours = nil
	stock := saved.Markets[p.GetID()]
	stock[p.Industry().Demand] = 30
	saved.Markets[p.GetID()] = stock
	legacy, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if got := legacy.markedPort(); got.Harbour.Warehouse != town.Landing || got.StillNeeded() != town.SupplyLot {
		t.Fatal("old stock was counted as a delivery")
	}
}
