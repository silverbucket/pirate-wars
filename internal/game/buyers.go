package game

import (
	"cmp"
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strings"

	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/tavern"
)

type shipmentReport struct {
	name   string
	amount int
}

// buyerReport is what this port knows about another one.
type buyerReport struct {
	id       string
	steps    int
	known    bool
	word     npc.Report
	market   economy.TownMarket                // Priced from the report, never from the port itself.
	incoming [economy.GoodCount]shipmentReport // Loads that left this quay for the same buyer.
}

type freightTip struct {
	good                economy.Good
	cost, bid, rivalBid int
}

func (gs *GameState) newsAge(r npc.Report) int { return gs.clock.CurrentTick() - r.Tick }

func (gs *GameState) quoted(r buyerReport) bool { return r.known && gs.newsAge(r.word) < npc.StaleNews }

// Read the port's board once on arrival. Buying here changes the cost of
// another lot but never refreshes a distant price.
func (gs *GameState) postBuyers() {
	gs.buyers, gs.buyerSel = nil, 0
	if gs.world == nil || gs.clock == nil || gs.towns == nil || gs.player == nil {
		return
	}
	here := gs.dockTown.GetID()
	for _, route := range dock.ReachablePorts(gs.player.GetPos(), gs.world, gs.towns, here, len(gs.towns.GetTowns())) {
		r := buyerReport{id: route.Port.GetID(), steps: route.Steps}
		if r.word, r.known = gs.news[here][r.id]; r.known {
			r.market = r.word.Market(gs.economyCfg)
		}
		if gs.npcs != nil {
			for _, s := range gs.npcs.GetList() {
				from, _ := s.OriginTown()
				to, ok := s.DestinationTown()
				if s.TraderAmount() == 0 || !ok || from.GetID() != here || to.GetID() != r.id {
					continue
				}
				load := &r.incoming[s.TraderGood()]
				if load.amount == 0 {
					load.name = s.GetName()
				} else {
					load.name = "" // A combined report has no single captain.
				}
				load.amount += s.TraderAmount()
			}
		}
		gs.buyers = append(gs.buyers, r)
	}
	gain := func(r buyerReport) int {
		if tip, ok := gs.freightTip(r); ok {
			return max(0, tip.bid-tip.cost)
		}
		return 0
	}
	// Paying ports first, then the rest by the age and distance of the news.
	rank := func(r buyerReport) int {
		switch {
		case !r.known:
			return 3
		case !gs.quoted(r):
			return 2
		case gain(r) == 0:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(gs.buyers, func(a, b buyerReport) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(gain(b), gain(a)), cmp.Compare(a.steps, b.steps))
	})
}

// Your own word of a port counts like any captain's. A harbourmaster pays for
// news they lack, or that beats theirs by a month.
const (
	newsPay   = 1
	newsLimit = 2
)

func newsSold(port string) logEvent { return logEvent("News of " + port) }

func (gs *GameState) bringNews() {
	gs.newsPaid = 0
	here := gs.dockTown.GetID()
	for _, port := range gs.towns.GetTowns() {
		r, seen := gs.sightings[port.GetID()]
		if !seen {
			continue
		}
		old, known := gs.news[here][r.Port]
		if gs.news.Tell(here, r) && gs.newsPaid < newsLimit && (!known || r.Tick-old.Tick >= economy.TicksPerMonth) {
			paid := gs.creditGold(newsPay)
			gs.newsPaid += paid
			if gs.coasting.Account.Forecast > 0 {
				gs.coasting.Account.News += paid
			}
			gs.record(logEntry{Event: newsSold(port.GetName()), Gold: paid})
		}
	}
}

func (gs *GameState) newsRow() (overlayRow, bool) {
	return overlayRow{kind: rowSection, text: fmt.Sprintf("The harbourmaster paid %dg for your news of other ports", gs.newsPaid)}, gs.newsPaid > 0
}

func (gs *GameState) rememberPort() {
	if gs.dockTown == nil || gs.clock == nil || gs.towns == nil {
		return
	}
	if gs.sightings == nil {
		gs.sightings = make(map[string]npc.Report)
	}
	gs.sightings[gs.dockTown.GetID()] = npc.Sighting(gs.dockTown, gs.company.Captain, gs.clock.CurrentTick())
}

// Careers from before this news start with the same harbour talk as new ones.
func (gs *GameState) restoreNews(news npc.News, sightings map[string]npc.Report) bool {
	if news == nil {
		news = npc.OpenNews(gs.towns, gs.clock.CurrentTick())
	}
	valid := func(r npc.Report) bool { return r.Valid(gs.towns) && r.Tick <= gs.clock.CurrentTick() }
	for port, board := range news {
		if gs.towns.GetByID(port) == nil {
			return false
		}
		for id, r := range board {
			if id != r.Port || id == port || !valid(r) {
				return false
			}
		}
	}
	for id, r := range sightings {
		if id != r.Port || !valid(r) {
			return false
		}
	}
	for _, n := range gs.npcs.GetList() {
		for _, r := range n.News() {
			if !valid(r) {
				return false
			}
		}
	}
	gs.news, gs.sightings = news.Clone(), maps.Clone(sightings)
	return true
}

func (gs *GameState) freightTip(r buyerReport) (freightTip, bool) {
	if !gs.quoted(r) {
		return freightTip{}, false
	}
	return gs.bestLot(gs.dockTown.Market(), r, 1)
}

func (gs *GameState) bestLot(origin *economy.TownMarket, r buyerReport, qty int) (freightTip, bool) {
	budget := gs.spendableGold()
	var best freightTip
	found := false
	for _, g := range r.word.Goods() {
		if gs.stockForSale(origin, g) < qty {
			continue
		}
		buy, hold, gold := *origin, gs.hold.Cargo, budget
		if economy.BuyFromTown(&buy, &hold, &gold, gs.economyCfg, g, qty) != qty {
			continue
		}
		cost, bid := budget-gold, gs.saleValue(r.market, hold, g, qty)
		if found && bid-cost <= best.bid-best.cost {
			continue
		}
		best = freightTip{good: g, cost: cost, bid: bid, rivalBid: bid}
		if r.incoming[g].amount > 0 {
			best.rivalBid = gs.bidAfterRivals(r, g, qty)
		}
		found = true
	}
	return best, found
}

// Price the whole shipment against the reported stock, including loads
// seen leaving this quay. The captain may still be carrying another cargo.
func (gs *GameState) bidAfterRivals(r buyerReport, g economy.Good, qty int) int {
	m, hold := r.market, gs.hold.Cargo
	m.SetStock(g, m.Stock(g)+r.incoming[g].amount, gs.economyCfg)
	hold.Set(g, qty)
	return gs.saleValue(m, hold, g, qty)
}

func (gs *GameState) saleValue(m economy.TownMarket, hold economy.CargoHold, g economy.Good, n int) int {
	total := 0
	economy.SellToTown(&m, &hold, &total, gs.economyCfg, g, n)
	return total
}

// drifted is the reported market after the port's own trade since then.
// Ships that called in the meantime are anyone's guess.
func (gs *GameState) drifted(r buyerReport) economy.TownMarket {
	port := *gs.towns.GetByID(r.id)
	port.Harbour.Facilities = r.word.Current(port.Deep())
	*port.Market() = r.market
	month := func(tick int) int { return (tick + economy.TicksPerMonth) / economy.TicksPerMonth }
	for range month(gs.clock.CurrentTick()) - month(r.word.Tick) {
		port.AdvanceMarket(gs.economyCfg, gs.campaignOrder(&port))
	}
	return *port.Market()
}

// newsPrice words one price by the age of the news.
func (gs *GameState) newsPrice(r buyerReport, price func(*economy.TownMarket) int) string {
	was := price(&r.market)
	if !gs.quoted(r) {
		return fmt.Sprintf("Was %dg", was)
	}
	if gs.newsAge(r.word) < npc.FreshNews {
		return fmt.Sprintf("%dg", was)
	}
	later := gs.drifted(r)
	now := price(&later)
	if now == was {
		return fmt.Sprintf("About %dg", was)
	}
	return fmt.Sprintf("%d–%dg", min(was, now), max(was, now))
}

func (gs *GameState) newsSpan(r npc.Report) string {
	days := gs.newsAge(r) / economy.TicksPerDay
	switch {
	case days < 1:
		return "Today"
	case days < economy.DaysPerMonth:
		return economy.CountDays(days) + " ago"
	}
	return economy.CountMonths(days/economy.DaysPerMonth) + " ago"
}

func (gs *GameState) witness(r npc.Report) string {
	switch r.Who {
	case "":
		return "Harbour talk"
	case gs.company.Captain:
		return "Your own report"
	}
	return "Told by " + r.Who
}

const newsRows, goodsHeight = 4, 25

func (gs *GameState) buyerScreen() overlayScreen {
	s := overlayScreen{title: "Other ports", subtitle: "Reported prices per crate"}
	if n := len(gs.buyers); n > newsRows {
		s.subtitle += fmt.Sprintf(" · ↑/↓ Browse %d ports", n)
	}
	if len(gs.buyers) == 0 {
		s.rows = append(s.rows, overlayRow{text: "No other port can be reached by water."})
	} else {
		s.rows = append(s.rows, overlayRow{kind: rowTableHeader, cols: []tableCol{
			{x: 18, text: "Port"}, {x: 225, text: "Tiles", right: true}, {x: 252, text: "Last seen"},
			{x: 396, text: "Best trade"}, {x: 580, text: "Buy here", right: true},
			{x: 728, text: "Sell there", right: true}, {x: 858, text: "Gain", right: true},
		}})
		first := max(0, min(gs.buyerSel-newsRows/2, len(gs.buyers)-newsRows))
		for i := first; i < min(first+newsRows, len(gs.buyers)); i++ {
			s.rows = append(s.rows, gs.buyerRow(i))
		}
		s.rows = append(s.rows, gs.newsDetail(gs.buyers[gs.buyerSel])...)
	}
	s.rows = append(s.rows, overlayRow{buttons: append(gs.markButtons(), overlayAction{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMerchant) }})})
	return s
}

func (gs *GameState) buyerRow(i int) overlayRow {
	r := gs.buyers[i]
	port := gs.towns.GetByID(r.id)
	seen, trade := "No report", ""
	buy, sell, gain := "", "", ""
	ink := color.Color(colorTextMuted)
	if r.known {
		seen = gs.newsSpan(r.word)
	}
	switch {
	case gs.portClosed(port):
		trade, ink = "Closed to you", colorWarn
	case !r.known:
	case !gs.quoted(r):
		trade = "Too old to trust"
	default:
		tip, ok := gs.freightTip(r)
		switch {
		case !ok && gs.hold.Cargo.FreeSpace() == 0:
			trade = "Hold full"
		case !ok:
			trade = "No purchase"
		case tip.bid <= tip.cost:
			trade = "No profit"
		default:
			trade, ink = tip.good.Label(), colorText
			buy = fmt.Sprintf("%dg", tip.cost)
			sell = fmt.Sprintf("%dg", tip.bid)
			gain = fmt.Sprintf("+%dg", tip.bid-tip.cost)
			if gs.newsAge(r.word) >= npc.FreshNews {
				sell = "About " + sell
				gain = "About " + gain
			}
		}
	}
	return overlayRow{kind: rowTableRow, height: 32, striped: i%2 == 1, selected: i == gs.buyerSel, cardAction: func() { gs.buyerSel = i }, cols: []tableCol{
		{x: 18, text: port.GetName(), bold: true, maxW: 158}, {x: 225, text: fmt.Sprint(r.steps), right: true, mono: true}, {x: 252, text: seen, color: colorTextMuted},
		{x: 396, text: trade, color: ink}, {x: 580, text: buy, right: true}, {x: 728, text: sell, right: true},
		{x: 858, text: gain, color: colorGood, right: true, mono: true, bold: true},
	}}
}

// newsDetail says what each good fetches there, from your side of the counter.
func (gs *GameState) newsDetail(r buyerReport) []overlayRow {
	port := gs.towns.GetByID(r.id)
	if !r.known {
		// As tall as a report, so the list stays put while you look through it.
		return []overlayRow{{kind: rowSection, text: port.GetName()}, {text: "No word of prices there. Go and see, and the next harbourmaster may pay for the news."},
			{kind: rowSpacer, height: overlayRowHeight(overlayRow{kind: rowTableHeader}) + economy.GoodCount*(goodsHeight+overlayRowGap) - overlayRowGap}}
	}
	head := fmt.Sprintf("%s  ·  %s, %s", port.GetName(), gs.witness(r.word), strings.ToLower(gs.newsSpan(r.word)))
	if note := gs.portNote(port, "  ·  "); note != "" {
		head += "  ·  " + note
	}
	rows := []overlayRow{{kind: rowSection, text: head}, {kind: rowTableHeader, cols: []tableCol{{x: 60, text: "Goods"}, {x: 250, text: "Buy there"}, {x: 430, text: "Sell there"}, {x: 595, text: "Aboard", right: true}, {x: 858, text: "Sell all there", right: true}}}}
	for i, g := range r.word.Goods() {
		buy := gs.newsPrice(r, func(m *economy.TownMarket) int { return m.BuyPrice(g) })
		if r.word.Stock[g] == 0 {
			buy = "None left"
			if gs.newsAge(r.word) >= npc.FreshNews {
				buy = "Had none"
			}
		}
		have, total := "—", "—"
		if n := gs.hold.Cargo.Amount(g); n > 0 {
			have = fmt.Sprint(n)
			if gs.quoted(r) {
				total = fmt.Sprintf("About %dg", gs.saleValue(r.market, gs.hold.Cargo, g, n))
			}
		}
		rows = append(rows, overlayRow{kind: rowTableRow, height: goodsHeight, striped: i%2 == 1, icon: cargoIcon(g), cols: []tableCol{
			{x: 60, text: g.Label(), bold: true}, {x: 250, text: buy}, {x: 430, text: gs.newsPrice(r, func(m *economy.TownMarket) int { return m.SellPrice(g, gs.economyCfg) })}, {x: 595, text: have, right: true}, {x: 858, text: total, right: true},
		}})
	}
	if missing := economy.GoodCount - len(r.word.Goods()); missing > 0 {
		rows = append(rows, overlayRow{kind: rowSpacer, height: missing*(goodsHeight+overlayRowGap) - overlayRowGap})
	}
	note := gs.tradeReport(port, r.word.Current(port.Deep()))
	if tip, ok := gs.freightTip(r); ok && tip.bid > tip.cost {
		if rival := r.incoming[tip.good]; rival.amount > 0 {
			note = fmt.Sprintf("A rival is carrying %s of %s. If they arrive first, you could sell for %dg per crate.", crates(rival.amount), strings.ToLower(tip.good.Label()), tip.rivalBid)
		}
	}
	return append(rows, overlayRow{text: note})
}

func (gs *GameState) markButtons() []overlayAction {
	if len(gs.buyers) == 0 {
		return nil
	}
	port := gs.towns.GetByID(gs.buyers[gs.buyerSel].id)
	return []overlayAction{{label: "Mark on chart (Enter)", style: btnInfo, disabled: gs.portClosed(port), disabledReason: gs.portRefusal(port), do: gs.markBuyer}}
}

// markBuyer puts the selected port on the chart with the price it was marked for.
func (gs *GameState) markBuyer() {
	if gs.buyerSel >= len(gs.buyers) || gs.portClosed(gs.towns.GetByID(gs.buyers[gs.buyerSel].id)) {
		return
	}
	r := gs.buyers[gs.buyerSel]
	gs.clearCourse()
	tip, ok := gs.freightTip(r)
	if !ok || tip.bid <= tip.cost {
		gs.markedLead = tavern.Rumor{TownID: r.id, Text: "You marked this port at " + gs.dockTown.GetName() + "."}
		gs.openDockPage(dockPageMerchant)
		return
	}
	quote := fmt.Sprintf("%s · Sell there %dg per crate", tip.good.Label(), tip.bid)
	if r.incoming[tip.good].amount > 0 {
		quote += fmt.Sprintf("\n%dg after rivals", tip.rivalBid)
	}
	gs.markedLead = tavern.Rumor{TownID: r.id, HeardAt: r.word.Tick, Quote: quote, Text: "Dock report · " + quote}
	gs.merchantSel = slices.Index(economy.AllGoods, tip.good)
	gs.merchantQty = 1
	gs.openDockPage(dockPageMerchant)
}
