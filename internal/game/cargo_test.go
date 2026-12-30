package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestCargoAtMerchant(t *testing.T) {
	gs := newsVisit(t, 42)
	gs.hold.Gold = 120
	press(gs, "M", "Down", "Right", "Right", "Right", "Right", "B", "P", "Right", "Right", "Right", "Right", "B", "Down", "3")
	const timber = economy.GoodTimber
	m := gs.dockTown.Market()
	before, stock := gs.hold, *m
	n, price, why := gs.previewBuyTrade(m, timber)
	s := gs.dockOverlayScreen()
	checkChoiceLayout(t, gs, s)
	if n != 5 || price != 30 || why != "" || gs.hold != before || *m != stock || gs.hold.Cargo.Fits(economy.GoodSugar) != 10 || !strings.Contains(screenText(s), "5 bundles of timber will fill your hold") {
		t.Fatalf("wrong preview: %d timber for %dg, %q, hold %+v", n, price, why, gs.hold)
	}
	_, buttons := gs.overlayLayout(s)
	clickOn(gs, buttons[len(buttons)-4].rect)
	if gs.hold.Gold != before.Gold-price || gs.hold.Cargo.Used() != 20 || gs.hold.Cargo.Total() != 15 || m.Stock(timber) != stock.Stock(timber)-5 {
		t.Fatal("pointer purchase differed from preview", gs.hold)
	}
	if !strings.Contains(screenText(gs.dockOverlayScreen()), "10/20") {
		t.Fatal("selling all five timbers should free ten spaces")
	}
	for _, g := range economy.AllGoods {
		if gs.hold.Cargo.Fits(g) != 0 {
			t.Fatal("room after filling hold", g)
		}
	}
	press(gs, "1", "V", "S", "O", "B", "8")
	checkChoiceLayout(t, gs, gs.dockOverlayScreen())
	if gs.home.Goods[timber] != 1 || gs.hold.Cargo.Amount(timber) != 3 {
		t.Fatal("failed to store timber", gs.home)
	}
	press(gs, "I")
	if gs.home.Goods[timber] != 0 || gs.hold.Cargo.Amount(timber) != 4 {
		t.Fatal("failed to collect timber", gs.home)
	}
}

func TestCargoLegacyPowder(t *testing.T) {
	keepView(t)
	data, err := os.ReadFile("../../docs/plan/evidence/cf-1-coral-gate.sav")
	if err != nil {
		t.Fatal(err)
	}
	old, err := decodeCareer(data)
	if err != nil {
		t.Fatal(err)
	}
	gs, err := old.restore(zap.NewNop().Sugar())
	if err != nil {
		t.Fatal(err)
	}
	if old.MarketGoods != 0 || gs.hold.Cargo.Amount(economy.GoodAmmunition) != 3 || gs.hold.Cargo.Total() != 3 || gs.hold.Gold != old.Gold || gs.banked != old.Banked {
		t.Fatal("changed the relief voyage", gs.hold)
	}
	for id, stock := range old.Markets {
		m := gs.towns.GetByID(id).Market()
		for _, g := range economy.AllGoods {
			if g < economy.GoodProvisions && m.Stock(g) != stock[g] || g >= economy.GoodProvisions && m.Stock(g) == 0 {
				t.Fatal("wrong market migration", id, g)
			}
		}
	}
	for _, board := range gs.news {
		for _, r := range board {
			if len(r.Goods()) != 3 {
				t.Fatal("invented distant prices", r)
			}
		}
	}
	// A zero on a new market is real. Only the first migration seeds stock.
	m := gs.markedPort().Market()
	m.SetStock(economy.GoodMedicine, 0, gs.economyCfg)
	for _, g := range economy.AllGoods {
		gs.hold.Cargo.Load(g, 1, 1)
	}
	gs.home = homePort{Port: gs.siege.Port, Goods: economy.Manifest{economy.GoodIndigo: 1}, Stolen: economy.Manifest{economy.GoodIndigo: 1}}
	file := filepath.Join(t.TempDir(), "mixed.sav")
	if err := gs.saveVoyage(file); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	again, err := gs.readVoyage(saved)
	if err != nil {
		t.Fatal(err)
	}
	for _, board := range again.news {
		for _, r := range board {
			if len(r.Goods()) != 3 {
				t.Fatal("resaving filled in unobserved prices")
			}
		}
	}
	if again.hold != gs.hold || again.home != gs.home || *again.markedPort().Market() != *m || again.siege != gs.siege || again.hold.Cargo.TotalStolen() != 8 {
		t.Fatal("save changed cargo, provenance or siege", again.hold)
	}
}

func TestCargoPrizePacking(t *testing.T) {
	gs, p := take(t, ship.Sloop)
	p.Cargo = economy.Manifest{economy.GoodTimber: 4, economy.GoodMedicine: 4}
	p.Stolen = p.Cargo
	gs.hold.Cargo.Add(economy.GoodProvisions, 13)
	preview := gs.hold.Cargo.Pack(p.Cargo)
	if preview != (economy.Manifest{economy.GoodTimber: 3, economy.GoodMedicine: 1}) {
		t.Fatal(preview)
	}
	var transfer string
	for _, b := range gs.shipsButtons() {
		if strings.HasPrefix(b.label, "Take 4") {
			transfer = b.hint
		}
	}
	if transfer != "You can take 3 timber, 1 medicine." {
		t.Fatal("wrong transfer preview", transfer)
	}
	press(gs, "G")
	if gs.hold.Cargo.TotalStolen() != 4 || gs.hold.Cargo.Used() != 20 || p.Cargo != p.Stolen || p.goods() != 4 {
		t.Fatal("take lost cargo", p.Cargo, gs.hold)
	}
	reload(t, gs)
	press(gs, "H")
	if p.Cargo.Used() > p.hold() || gs.hold.Cargo.Total()+p.goods() != 21 || gs.hold.Cargo.TotalStolen()+p.Stolen.Total() != 8 {
		t.Fatal("give lost cargo", p.Cargo, gs.hold)
	}
	reload(t, gs)
}

func TestCargoPortMix(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	ports := gs.towns.GetTowns()
	var made, used economy.Manifest
	var source, buyer *economy.TownMarket
	for i := range ports {
		p := &ports[i]
		made[p.Industry().Product]++
		used[p.Industry().Demand]++
		f := p.Freight()
		made[f.Product]++
		used[f.Demand]++
		if f.Product == economy.GoodProvisions {
			source = p.Market()
		}
		if f.Demand == economy.GoodProvisions {
			buyer = p.Market()
		}
	}
	for _, g := range economy.AllGoods {
		if made[g] < 2 || used[g] < 2 {
			t.Fatal("missing alternatives", g)
		}
	}
	const g = economy.GoodProvisions
	before := gs.hold.Gold
	gs.hold.Gold = gs.spendableGold()
	budget := gs.hold.Gold
	if economy.BuyFromTown(source, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, g, 5) != 5 {
		t.Fatal("cannot afford food cargo")
	}
	cost := budget - gs.hold.Gold
	if economy.SellToTown(buyer, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, g, 5) != 5 || gs.hold.Gold <= budget {
		t.Fatal("no food margin")
	}
	t.Logf("%dg starting purse, %dg available, five barrels cost %dg and sell for %dg before voyage expenses", before, budget, cost, gs.hold.Gold-budget+cost)
}

func TestCargoProvisionsVoyage(t *testing.T) {
	gs := newsVisit(t, 42)
	gs.company.Officers[0].XP = 1
	start, from := gs.hold.Gold, gs.dockTown.GetName()
	press(gs, "M", "D")
	const g = economy.GoodProvisions
	low, _ := gs.economyCfg.StockRange(g)
	for range gs.buyers {
		r := gs.buyers[gs.buyerSel]
		if r.known && r.word.Stock[g] <= low {
			break
		}
		press(gs, "Down")
	}
	press(gs, "Enter")
	buyer := gs.markedPort()
	if buyer == nil || buyer.Freight().Demand != g {
		t.Fatal("expected a known buyer for food")
	}
	chooseFood := func() {
		for i := 0; i < economy.GoodCount && gs.merchantSel != int(g); i++ {
			press(gs, "Down")
		}
	}
	chooseFood()
	press(gs, "Right", "Right", "N")
	paid := start - gs.hold.Gold
	if gs.hold.Cargo.Amount(g) != 3 || gs.hold.Cargo.Total() != 3 {
		t.Fatal("expected three provisions", gs.hold)
	}
	sailToMarkedBuyer(t, gs)
	press(gs, "Enter", "M")
	before := gs.hold.Gold
	stock := buyer.Market().Stock(g)
	chooseFood()
	press(gs, "3", "V")
	if gs.hold.Cargo.Total() != 0 || gs.hold.Gold <= start || buyer.Market().Stock(g) != stock+3 {
		t.Fatal("food voyage", gs.hold, stock, buyer.Market().Stock(g))
	}
	t.Logf("%s to %s in %d ticks. Three barrels cost %dg and sold for %dg. Purse %dg to %dg, %d rations left.", from, buyer.GetName(), gs.clock.CurrentTick(), paid, gs.hold.Gold-before, start, gs.hold.Gold, gs.stores.Food)
}

func TestCargoTrial(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/career-hold.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "M", "P", "Down", "Right", "Right")
	want := economy.Manifest{economy.GoodAmmunition: 1, economy.GoodProvisions: 2}
	if gs.dockTown == nil || gs.merchantSel != int(economy.GoodTimber) || gs.hold.Cargo.Manifest() != want || gs.hold.Gold != 38 {
		t.Fatal("wrong trial opening", gs.hold)
	}
	press(gs, "B")
	if gs.hold.Cargo.Used() != 9 || gs.hold.Gold != 20 || gs.hold.Cargo.Amount(economy.GoodTimber) != 3 {
		t.Fatal("expected three bundles of timber", gs.hold)
	}
}
