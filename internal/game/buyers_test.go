package game

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func newsVisit(t *testing.T, seed uint64) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.handleKeyPress("Enter")
	if ViewType != world.ViewTypeDock || len(gs.buyers) != len(gs.towns.GetTowns())-1 {
		t.Fatalf("%d of %d ports listed", len(gs.buyers), len(gs.towns.GetTowns())-1)
	}
	return gs
}

func TestFirstCrateRaceToBuyer(t *testing.T) {
	gs := newsVisit(t, 3)
	r := &gs.buyers[0]
	for _, g := range economy.AllGoods {
		gs.dockTown.Market().SetStock(g, 0, gs.economyCfg)
	}
	const cloth = economy.GoodCloth
	gs.dockTown.Market().SetStock(cloth, 38, gs.economyCfg)
	r.market.SetStock(cloth, 12, gs.economyCfg)
	r.incoming[cloth] = shipmentReport{name: "Anne", amount: 8}
	before, market := gs.hold, *gs.dockTown.Market()
	tip, ok := gs.bestLot(*gs.dockTown.Market(), *r, 5)
	if !ok || tip != (freightTip{good: cloth, cost: 15, bid: 37, rivalBid: 27}) {
		t.Fatalf("wrong prices for five cloth: %+v", tip)
	}
	gs.handleKeyPress("M")
	gs.handleKeyPress("D")
	s := gs.dockOverlayScreen()
	checkChoiceLayout(t, gs, s)
	tip, ok = gs.freightTip(*r)
	if !ok || tip.cost != gs.dockTown.Market().BuyPrice(cloth) || tip.bid != r.market.SellPrice(cloth, gs.economyCfg) {
		t.Fatalf("first crate disagrees with merchant: %+v", tip)
	}
	if text := screenText(s); strings.Contains(text, "five") || !strings.Contains(text, "8 crates of cloth") || !strings.Contains(text, fmtGold(tip.rivalBid)+" per crate") {
		t.Fatal(text)
	}
	gs.handleKeyPress("Enter")
	if gs.dockPage != dockPageMerchant || economy.AllGoods[gs.merchantSel] != cloth || gs.tradeBatchSize() != 1 || gs.markedLead.TownID != r.id || !strings.Contains(gs.markedLead.Quote, "Sell there "+fmtGold(tip.bid)+" per crate") || !strings.Contains(gs.markedLead.Quote, fmtGold(tip.rivalBid)+" after rivals") {
		t.Fatal("mark did not carry the first crate quote to the merchant", gs.markedLead)
	}
	if gs.hold != before || *gs.dockTown.Market() != market || r.market.Stock(cloth) != 12 {
		t.Fatal("checking or marking prices traded goods")
	}
}

func screenText(s overlayScreen) string {
	var out []string
	for _, r := range s.rows {
		out = append(out, r.text, r.subtext)
		for _, c := range r.cols {
			out = append(out, c.text)
		}
	}
	return strings.Join(out, "\n")
}

// Reports age from a price to a range to history, and never follow the port.
func TestNewsGrowsStale(t *testing.T) {
	gs := newsVisit(t, 3)
	i := slices.IndexFunc(gs.buyers, func(r buyerReport) bool { return r.known })
	id := gs.buyers[i].id
	seen := gs.buyers[i].word
	port := gs.towns.GetByID(id)
	for _, g := range economy.AllGoods {
		port.Market().SetStock(g, 99, gs.economyCfg)
	}
	page := func(age int) string {
		gs.clock = economy.ClockAt(seen.Tick + age)
		gs.postBuyers()
		gs.buyerSel = slices.IndexFunc(gs.buyers, func(r buyerReport) bool { return r.id == id })
		gs.openDockPage(dockPageBuyers)
		s := gs.dockOverlayScreen()
		checkChoiceLayout(t, gs, s)
		return screenText(s)
	}
	rum := seen.Market(gs.economyCfg)
	price := fmtGold(rum.SellPrice(economy.GoodRum, gs.economyCfg))
	if text := page(3 * economy.TicksPerDay); !strings.Contains(text, "Harbour talk, 3 days ago") || !strings.Contains(text, "\n"+price+"\n") {
		t.Fatal(text)
	}
	if text := page(npc.FreshNews); !strings.Contains(text, "2 months ago") || !strings.Contains(text, "About ") || !strings.Contains(text, "–") {
		t.Fatal(text)
	}
	text := page(npc.StaleNews)
	if !strings.Contains(text, "Too old to trust") || !strings.Contains(text, "Was "+price) {
		t.Fatal(text)
	}
	gs.handleKeyPress("Enter")
	if gs.markedLead.TownID != id || gs.markedLead.Quote != "" {
		t.Fatal("old news should mark the port without a price", gs.markedLead)
	}
}

func fmtGold(n int) string { b, _ := json.Marshal(n); return string(b) + "g" }

// The harbourmaster buys what you saw yourself, once, and two at most.
func TestCaptainSellsNews(t *testing.T) {
	gs := newsVisit(t, 3)
	gs.closeDock()
	home := gs.adjacentDockTown()
	var away []*town.Town
	for i := range gs.towns.GetTowns() {
		p := &gs.towns.GetTowns()[i]
		if _, known := gs.news[home.GetID()][p.GetID()]; !known && p.GetID() != home.GetID() {
			away = append(away, p)
		}
	}
	for _, p := range away[:3] {
		gs.sightings[p.GetID()] = npc.Sighting(p, gs.company.Captain, gs.clock.CurrentTick())
	}
	gold := gs.hold.Gold
	gs.enterDock(home)
	if gs.hold.Gold != gold+newsLimit || gs.newsPaid != newsLimit || !strings.Contains(screenText(gs.dockOverlayScreen()), "paid 2g for your news") {
		t.Fatal("news was not paid for", gs.hold.Gold-gold, screenText(gs.dockOverlayScreen()))
	}
	for _, p := range away[:3] {
		if gs.news[home.GetID()][p.GetID()].Who != gs.company.Captain {
			t.Fatal("the port did not learn of", p.GetName())
		}
	}
	gs.closeDock()
	gs.enterDock(home)
	if gs.hold.Gold != gold+newsLimit || gs.newsPaid != 0 {
		t.Fatal("the same news sold twice")
	}
}

func TestNewsSurvivesReload(t *testing.T) {
	gs := newsVisit(t, 3)
	gs.closeDock()
	for range 2 * economy.TicksPerMonth {
		gs.calendarAndMarkets()
		gs.resolveSailingTick()
	}
	body, err := json.Marshal(gs.snapshot())
	if err != nil {
		t.Fatal(err)
	}
	load := func(edit func(*voyageSave)) (*GameState, error) {
		var s voyageSave
		if err := json.Unmarshal(body, &s); err != nil {
			t.Fatal(err)
		}
		edit(&s)
		return s.restore(gs.logger)
	}
	next, err := load(func(*voyageSave) {})
	if err != nil {
		t.Fatal(err)
	}
	for range economy.TicksPerMonth {
		for _, g := range []*GameState{gs, next} {
			g.calendarAndMarkets()
			g.resolveSailingTick()
		}
	}
	was, now := gs.snapshot(), next.snapshot()
	for name, pair := range map[string][2]any{"boards": {was.News, now.News}, "sightings": {was.Sightings, now.Sightings}, "ships": {was.Traders, now.Traders}} {
		a, _ := json.Marshal(pair[0])
		b, _ := json.Marshal(pair[1])
		if string(a) != string(b) {
			t.Fatal("different news after a reload:", name)
		}
	}
	older, err := load(func(s *voyageSave) {
		s.News, s.Sightings = nil, nil
		for i := range s.Traders {
			s.Traders[i].News = nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range older.towns.GetTowns() {
		if len(older.news[p.GetID()]) == 0 {
			t.Fatal("an older career opened without news at", p.GetName())
		}
	}
	for name, edit := range map[string]func(*voyageSave){
		"future":    func(s *voyageSave) { s.Traders[0].News[0].Tick = s.Tick + 1 },
		"boardless": func(s *voyageSave) { s.News, s.Traders[0].News[0].Tick = nil, s.Tick+1 },
		"unknown":   func(s *voyageSave) { s.News["missing"] = map[string]npc.Report{} },
	} {
		if _, err := load(edit); err != errInvalidVoyage {
			t.Fatal("accepted damaged news:", name)
		}
	}
}

func TestMarkedBuyerKeepsReportedPrice(t *testing.T) {
	gs := newsVisit(t, 1)
	gs.handleKeyPress("M")
	gs.handleKeyPress("D")
	gs.handleKeyPress("Enter")
	lead := gs.markedLead
	if lead.Quote == "" {
		t.Fatal("didn't mark a buyer")
	}
	gs.closeDock()
	port := gs.markedPort()
	port.Market().SetStock(economy.AllGoods[gs.merchantSel], 99, gs.economyCfg)
	gs.handleKeyPress("M")
	gs.handleKeyPress("Escape")
	if gs.markedLead != lead || !strings.HasPrefix(lead.HelmNote(economy.ClockAt(lead.HeardAt+npc.StaleNews)), "stale") {
		t.Fatal("opening the chart refreshed a report or failed to label a stale price")
	}
}
