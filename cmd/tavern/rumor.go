package tavern

import (
	"fmt"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/hail"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/town"
)

// Rumor keeps the destination tied to the report even after a trader changes course.
type Rumor struct {
	Text   string
	TownID string
}

func PickRumor(cfg economy.Config, npcs *npc.Npcs, towns *town.Towns, here *town.Town, seed int) Rumor {
	ship := collectShipRumors(cfg, npcs, towns, here)
	short := collectTownShortRumors(cfg, towns)

	switch {
	case len(ship) > 0 && len(short) == 0:
		return ship[seed%len(ship)]
	case len(short) > 0 && len(ship) == 0:
		return short[seed%len(short)]
	case len(ship) > 0 && len(short) > 0:
		if seed%2 == 0 {
			return ship[seed%len(ship)]
		}
		return short[seed%len(short)]
	default:
		return Rumor{Text: "The tavern has no fresh leads."}
	}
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
		p := hail.PayloadFromNPC(&n)
		lead := Rumor{TownID: dest.GetID(), Text: fmt.Sprintf("%s sails for %s carrying %s.", p.Name, p.Dest, p.Cargo)}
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
		lead.Text = fmt.Sprintf("%s takes %d %s to %s. They pay %dg each, maybe %dg after delivery.", p.Name, n.TraderAmount(), g.Label(), p.Dest, now, after)
		if available {
			lead.Text += fmt.Sprintf(" First one here costs %dg.", cost)
		}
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
				out = append(out, Rumor{TownID: t.GetID(), Text: fmt.Sprintf("%s is short on %s (stock %d).", t.GetName(), g.Label(), market.Stock(g))})
			}
		}
	}
	return out
}
