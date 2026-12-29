package tavern

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

// Rumor keeps the destination tied to the report even after a trader changes course.
type Rumor struct {
	Text    string // what the barkeep says
	TownID  string
	Deal    string `json:",omitempty"` // the same news as plain prices
	Detail  string `json:",omitempty"` // why the price may change
	Summary string `json:",omitempty"`
	Quote   string `json:",omitempty"`
	HeardAt int    `json:",omitempty"`
}

// HelmNote uses the original prices even when the port has since traded.
func (r Rumor) HelmNote(clock *economy.Clock) string {
	if r.Quote == "" {
		return r.Text
	}
	elapsed := clock.CurrentTick() - r.HeardAt
	age := "fresh"
	if elapsed >= npc.StaleNews {
		// The helm shows only two lines. Put the warning before long quotes.
		return "stale · " + economy.CountMonths(elapsed/economy.TicksPerMonth) + " old\n" + r.Quote
	} else if elapsed >= economy.TicksPerMonth {
		age = economy.CountMonths(elapsed/economy.TicksPerMonth) + " old"
	} else if days := elapsed / economy.TicksPerDay; days > 0 {
		age = economy.CountDays(days) + " old"
	}
	return r.Quote + " · " + age
}

// PickRumor quotes other ports only from this one's board of reports.
func PickRumor(cfg economy.Config, npcs *npc.Npcs, towns *town.Towns, here *town.Town, board map[string]npc.Report, tick int) Rumor {
	local := func(r Rumor) bool { return here != nil && r.TownID == here.GetID() }
	ship := slices.DeleteFunc(collectShipRumors(cfg, npcs, here, board, tick), local)
	short := slices.DeleteFunc(collectTownShortRumors(cfg, towns, here, board, tick), local)

	choices := ship
	if len(ship) == 0 || (len(short) > 0 && tick%2 != 0) {
		choices = short
	}
	if len(choices) == 0 {
		return Rumor{Text: "Haven’t heard anything worth passing on today."}
	}
	return choices[tick%len(choices)]
}

// dealLine quotes the first crate at the port's last report. Each one traded moves the price.
func dealLine(cfg economy.Config, g economy.Good, port string, market economy.TownMarket, here *town.Town) string {
	line := fmt.Sprintf("Sell %s at %s for up to %dg. ", strings.ToLower(g.Label()), port, market.SellPrice(g, cfg))
	switch {
	case here == nil:
		return strings.TrimSpace(line)
	case here.Market().Stock(g) <= 0 || here.Market().BuyPrice(g) <= 0:
		return line + "None for sale here."
	}
	return line + fmt.Sprintf("Buy it here from %dg.", here.Market().BuyPrice(g))
}

func recent(r npc.Report, tick int) bool { return tick-r.Tick < npc.StaleNews }

// The barkeep only saw ships that left from here.
func collectShipRumors(cfg economy.Config, npcs *npc.Npcs, here *town.Town, board map[string]npc.Report, tick int) []Rumor {
	if npcs == nil {
		return nil
	}
	var out []Rumor
	var best Rumor
	bestMargin := 0
	list := npcs.GetList()
	for i := range list {
		n := &list[i]
		dest, ok := n.DestinationTown()
		if n.TraderAmount() <= 0 || !ok {
			continue
		}
		if from, known := n.OriginTown(); here != nil && known && from.GetID() != here.GetID() {
			continue
		}
		g := n.TraderGood()
		unit := "crates"
		if n.TraderAmount() == 1 {
			unit = "crate"
		}
		out = append(out, Rumor{TownID: dest.GetID(),
			Summary: fmt.Sprintf("%d %s of %s · %s", n.TraderAmount(), unit, g.Label(), n.GetName()),
			Text:    fmt.Sprintf("I saw %s loading up for %s. Counted %d %s of %s.", n.GetName(), dest.GetName(), n.TraderAmount(), unit, strings.ToLower(g.Label()))})
		word, known := board[dest.GetID()]
		if here == nil || !known || !slices.Contains(word.Goods(), g) || !recent(word, tick) || here.Market().Stock(g) == 0 {
			continue
		}
		market := word.Market(cfg)
		reported := market
		now, cost := market.SellPrice(g, cfg), here.Market().BuyPrice(g)
		market.SetStock(g, market.Stock(g)+n.TraderAmount(), cfg)
		after := market.SellPrice(g, cfg)
		if now-cost <= bestMargin || after >= now {
			continue
		}
		bestMargin = now - cost
		best = Rumor{TownID: dest.GetID(), HeardAt: word.Tick,
			Text:   fmt.Sprintf("%s left for %s with %d %s of %s.", n.GetName(), dest.GetName(), n.TraderAmount(), unit, strings.ToLower(g.Label())),
			Deal:   dealLine(cfg, g, dest.GetName(), reported, here),
			Detail: fmt.Sprintf("That drops to about %dg once %s unloads.", after, n.GetName()),
			Quote:  fmt.Sprintf("%s · Buy at %dg, sell at %dg\n%dg after rivals", g.Label(), cost, now, after)}
	}
	if best.TownID != "" {
		return []Rumor{best}
	}
	return out
}

func collectTownShortRumors(cfg economy.Config, towns *town.Towns, here *town.Town, board map[string]npc.Report, tick int) []Rumor {
	if towns == nil {
		return nil
	}
	var out []Rumor
	for _, t := range towns.GetTowns() {
		word, ok := board[t.GetID()]
		if !ok || !recent(word, tick) {
			continue
		}
		market := word.Market(cfg)
		for _, g := range word.Goods() {
			if economy.IsShortOnGood(cfg, word.Stock[g], g) {
				crates := "crates"
				if word.Stock[g] == 1 {
					crates = "crate"
				}
				out = append(out, Rumor{
					TownID: t.GetID(), HeardAt: word.Tick,
					Text:   fmt.Sprintf("You trade with %s? Last I heard they were crying out for %s.", t.GetName(), strings.ToLower(g.Label())),
					Deal:   dealLine(cfg, g, t.GetName(), market, here),
					Detail: fmt.Sprintf("They had only %d %s left. The price falls as more arrives.", word.Stock[g], crates),
					Quote:  fmt.Sprintf("%s shortage\nSell there %dg", g.Label(), market.SellPrice(g, cfg)),
				})
			}
		}
	}
	return out
}
