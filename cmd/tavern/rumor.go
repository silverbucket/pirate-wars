package tavern

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/town"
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
	if elapsed >= 2*economy.TicksPerMonth {
		// The helm shows only two lines. Put the warning before long quotes.
		return "stale · " + economy.CountDays(elapsed/economy.TicksPerDay) + " old\n" + r.Quote
	} else if elapsed == economy.TicksPerMonth {
		age = economy.CountMonths(elapsed/economy.TicksPerMonth) + " old"
	} else if days := elapsed / economy.TicksPerDay; days > 0 {
		age = economy.CountDays(days) + " old"
	}
	return r.Quote + " · " + age
}

func PickRumor(cfg economy.Config, npcs *npc.Npcs, towns *town.Towns, here *town.Town, tick int) Rumor {
	local := func(r Rumor) bool { return here != nil && r.TownID == here.GetID() }
	ship := slices.DeleteFunc(collectShipRumors(cfg, npcs, towns, here), local)
	short := slices.DeleteFunc(collectTownShortRumors(cfg, towns, here), local)

	choices := ship
	if len(ship) == 0 || (len(short) > 0 && tick%2 != 0) {
		choices = short
	}
	if len(choices) == 0 {
		return Rumor{Text: "Haven’t heard anything worth passing on today."}
	}
	lead := choices[tick%len(choices)]
	if lead.Quote != "" {
		lead.HeardAt = tick
	}
	return lead
}

// dealLine quotes the first crate. Each one traded moves the price.
func dealLine(cfg economy.Config, g economy.Good, port, here *town.Town) string {
	line := fmt.Sprintf("%s sells for up to %dg at %s", g.Label(), port.Market().SellPrice(g, cfg), port.GetName())
	switch {
	case here == nil:
		return line + "."
	case here.Market().Stock(g) <= 0 || here.Market().BuyPrice(g) <= 0:
		return line + ". None for sale here."
	}
	return line + fmt.Sprintf(" and costs from %dg here.", here.Market().BuyPrice(g))
}

func collectShipRumors(cfg economy.Config, npcs *npc.Npcs, towns *town.Towns, here *town.Town) []Rumor {
	if npcs == nil {
		return nil
	}
	var out []Rumor
	var best Rumor
	var bestDistance int
	var profitable bool
	list := npcs.GetList()
	for i := range list {
		n := list[i]
		if n.TraderAmount() <= 0 {
			continue
		}
		dest, ok := n.DestinationTown()
		if !ok {
			continue
		}
		unit := "crates"
		if n.TraderAmount() == 1 {
			unit = "crate"
		}
		lead := Rumor{TownID: dest.GetID(),
			Summary: fmt.Sprintf("%d %s of %s · %s", n.TraderAmount(), unit, n.TraderGood().Label(), n.GetName()),
			Text:    fmt.Sprintf("I saw %s loading up for %s. Counted %d %s of %s.", n.GetName(), dest.GetName(), n.TraderAmount(), unit, n.TraderGood().Label())}
		out = append(out, lead)
		if towns == nil || here == nil || here.GetID() == lead.TownID {
			continue
		}
		// The route stores a copy from departure. Quote the live market.
		port := towns.GetByID(lead.TownID)
		if port == nil {
			continue
		}
		g := n.TraderGood()
		market := *port.Market()
		now := market.SellPrice(g, cfg)
		short := economy.IsShortOnGood(cfg, market.Stock(g), g)
		market.AddStock(g, n.TraderAmount())
		market.RecalcBuyPrices(cfg)
		after := market.SellPrice(g, cfg)
		if after >= now {
			continue
		}
		cost := here.Market().BuyPrice(g)
		available := cost > 0 && here.Market().Stock(g) > 0
		margin := available && cost < now
		if !margin && (!short || profitable) {
			continue
		}
		from, to := here.GetPos(), port.GetPos()
		dx, dy := to.X-from.X, to.Y-from.Y
		distance := dx*dx + dy*dy
		if best.TownID != "" && margin == profitable && distance >= bestDistance {
			continue
		}
		ship := n.GetPos()
		remaining := int(math.Round(math.Hypot(float64(to.X-ship.X), float64(to.Y-ship.Y))))
		distanceUnit := "tiles"
		if remaining == 1 {
			distanceUnit = "tile"
		}
		good := strings.ToLower(g.Label())
		lead.Text = fmt.Sprintf("%s is taking %d %s of %s to %s. They pay a fair price for it now, but less once that cargo lands.", n.GetName(), n.TraderAmount(), unit, good, dest.GetName())
		lead.Deal = dealLine(cfg, g, port, here)
		lead.Detail = fmt.Sprintf("That drops to about %dg once %s unloads. Their ship has %d %s to go.", after, n.GetName(), remaining, distanceUnit)
		lead.Quote = g.Label()
		if available {
			lead.Quote += fmt.Sprintf(" · Cost %dg", cost)
		}
		lead.Quote += fmt.Sprintf(" · Sells for %dg\n%dg after rival cargo", now, after)
		best, bestDistance, profitable = lead, distance, margin
	}
	if best.TownID != "" {
		return []Rumor{best}
	}
	return out
}

func collectTownShortRumors(cfg economy.Config, towns *town.Towns, here *town.Town) []Rumor {
	if towns == nil {
		return nil
	}
	var out []Rumor
	for _, t := range towns.GetTowns() {
		market := t.Market()
		for _, g := range economy.AllGoods {
			if economy.IsShortOnGood(cfg, market.Stock(g), g) {
				crates := "crates"
				if market.Stock(g) == 1 {
					crates = "crate"
				}
				out = append(out, Rumor{
					TownID: t.GetID(),
					Text:   fmt.Sprintf("You trade with %s? They’re crying out for %s over there.", t.GetName(), strings.ToLower(g.Label())),
					Deal:   dealLine(cfg, g, &t, here),
					Detail: fmt.Sprintf("They have only %d %s left. The price falls as more arrives.", market.Stock(g), crates),
					Quote:  fmt.Sprintf("%s shortage · %d in stock\nSells for %dg", g.Label(), market.Stock(g), market.SellPrice(g, cfg)),
				})
			}
		}
	}
	return out
}
