package tavern

import (
	"fmt"
	"math"
	"slices"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/town"
)

// Rumor keeps the destination tied to the report even after a trader changes course.
type Rumor struct {
	Text    string
	TownID  string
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
	short := slices.DeleteFunc(collectTownShortRumors(cfg, towns), local)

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
		lead.Text = fmt.Sprintf("%s takes %d %s to %s. Ship %d %s out. Bid %dg now, %dg with that load alone.", n.GetName(), n.TraderAmount(), g.Label(), dest.GetName(), remaining, distanceUnit, now, after)
		lead.Quote = g.Label()
		if available {
			lead.Quote += fmt.Sprintf(" · Origin %dg", cost)
			lead.Text += fmt.Sprintf(" Buy here from %dg.", cost)
		}
		lead.Quote += fmt.Sprintf(" · Bid %dg\nEst. %dg after cargo", now, after)
		best, bestDistance, profitable = lead, distance, margin
	}
	if best.TownID != "" {
		return []Rumor{best}
	}
	return out
}

func collectTownShortRumors(cfg economy.Config, towns *town.Towns) []Rumor {
	if towns == nil {
		return nil
	}
	var out []Rumor
	for _, t := range towns.GetTowns() {
		market := t.Market()
		for _, g := range economy.AllGoods {
			if economy.IsShortOnGood(cfg, market.Stock(g), g) {
				out = append(out, Rumor{
					TownID: t.GetID(),
					Text:   fmt.Sprintf("You trade with %s? They’re down to %d units of %s.", t.GetName(), market.Stock(g), g.Label()),
					Quote:  fmt.Sprintf("%s shortage · Stock %d\nBid %dg", g.Label(), market.Stock(g), market.SellPrice(g, cfg)),
				})
			}
		}
	}
	return out
}
