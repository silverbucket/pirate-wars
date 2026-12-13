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

func PickRumor(cfg economy.Config, npcs *npc.Npcs, towns *town.Towns, seed int) Rumor {
	ship := collectShipRumors(npcs)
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

func collectShipRumors(npcs *npc.Npcs) []Rumor {
	if npcs == nil {
		return nil
	}
	var out []Rumor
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
		out = append(out, Rumor{TownID: dest.GetID(), Text: fmt.Sprintf("%s sails for %s carrying %s.", p.Name, p.Dest, p.Cargo)})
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
