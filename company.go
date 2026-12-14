package main

import (
	"fmt"
	"math/rand/v2"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/sailing"
)

type assignment string

const (
	navigator     assignment = "Navigator"
	quartermaster assignment = "Quartermaster"
)

var duties = [2]assignment{navigator, quartermaster}

type officer struct {
	Name, Background, Ambition string
	CloseBonus, Share          int
	XP                         int
}

type shipCompany struct {
	Captain string
	Officer officer
	Duty    assignment
	Hands   int
}

func startingCompany(seed uint64) shipCompany {
	rng := rand.New(rand.NewPCG(seed, 5))
	captains := []string{"Inez Vale", "Isaac Flint", "Rosa Pike", "Tom Grey", "Anne Reed", "Jules Fox"}
	mates := []officer{
		{Name: "Magpie", CloseBonus: 20, Share: 1, Background: "Former smuggler", Ambition: "Wants a ship of her own."},
		{Name: "Finch", CloseBonus: 25, Share: 2, Background: "Reef pilot", Ambition: "Wants to chart every shoal."},
		{Name: "Kestrel", CloseBonus: 30, Share: 3, Background: "Packet runner", Ambition: "Saving to buy back the family inn."},
	}
	return shipCompany{Captain: captains[rng.IntN(len(captains))], Officer: mates[rng.IntN(len(mates))], Duty: navigator, Hands: 12}
}

func (c shipCompany) valid() bool {
	return c.Captain != "" && c.Officer.Name != "" && c.Hands > 0 && c.Officer.XP >= 0 && c.Officer.Share > 0 && c.Officer.Share < 8 && c.Officer.CloseBonus > 0 && c.Officer.CloseBonus <= 100 && (c.Duty == navigator || c.Duty == quartermaster)
}

// Adjust the player's point of sail without changing traders or saved settings.
func (gs *GameState) playerSailing() sailing.Config {
	cfg := gs.sailingCfg
	if gs.company.Duty == navigator {
		cfg.PointOfSailClose *= 1 + float64(gs.company.Officer.CloseBonus)/100
	}
	return cfg
}

func (c shipCompany) roster() []overlayRow {
	return []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("CAPTAIN %s   ·   %d FIT HANDS", c.Captain, c.Hands)},
		{kind: rowCallout, text: fmt.Sprintf("%s · %s", c.Officer.Name, c.Duty), badge: fmt.Sprintf("%d XP", c.Officer.XP), subtext: c.Officer.Background + ". " + c.Officer.Ambition, accentColor: colorHeadingNeedle},
	}
}

// Price a full sample shipment using the same repricing as the merchant.
// Quotes change as traders arrive. Never mutate the live markets or purse.
func (gs *GameState) tradeAdvice(job courierJob) string {
	dest := gs.towns.GetByID(job.destination)
	best := 0
	advice := "No profitable five-unit load within budget and space."
	for _, g := range economy.AllGoods {
		buy, sell, hold := *gs.dockTown.Market(), *dest.Market(), gs.hold
		if economy.BuyFromTown(&buy, &hold.Cargo, &hold.Gold, gs.economyCfg, g, 5) != 5 {
			continue
		}
		economy.SellToTown(&sell, &hold.Cargo, &hold.Gold, gs.economyCfg, g, 5)
		if gain := hold.Gold - gs.hold.Gold; gain > best {
			best = gain
			advice = fmt.Sprintf("5 x %s could earn another %d gold.", g.Label(), gain)
		}
	}
	return advice
}

func (gs *GameState) assign(duty assignment) {
	gs.company.Duty = duty
	gs.selectOffer()
	gs.openDockPage(dockPageMenu)
}

func (gs *GameState) crewScreen() overlayScreen {
	rows := gs.company.roster()
	rows = append(rows, overlayRow{text: ""})
	if gs.job.accepted {
		rows = append(rows, overlayRow{heading: true, text: "Letter aboard for " + gs.towns.GetByID(gs.job.destination).GetName()}, overlayRow{text: "Deliver it to earn 1 XP and unlock reassignment."})
	} else {
		rows = append(rows, overlayRow{text: "Choose a duty. Taking a letter locks it until delivery."})
		for i, duty := range duties {
			offer := gs.offers[i]
			detail := fmt.Sprintf("Sail %d%% faster close hauled. Take the nearest letter.", gs.company.Officer.CloseBonus)
			if duty == quartermaster {
				detail = fmt.Sprintf("Broker the second route. Pay shown after a %d gold share.", gs.company.Officer.Share)
			}
			row := overlayRow{kind: rowCallout, text: string(duty), subtext: detail, accentColor: colorBrass}
			if duty == gs.company.Duty {
				row.badge = "ASSIGNED"
				row.accentColor = colorGood
			}
			if duty == navigator || offer.destination != "" {
				row.cardAction = func() { gs.assign(duty) }
				row.buttons = []overlayAction{{label: barLabelFor(dockKeyMap(), string(duty)), style: btnInfo, do: row.cardAction}}
			}
			rows = append(rows, row)
			if offer.destination == "" {
				rows = append(rows, overlayRow{dim: true, text: "No route available."})
				continue
			}
			port := gs.towns.GetByID(offer.destination)
			rows = append(rows, overlayRow{text: fmt.Sprintf("%s    /    %d steps    /    %d gold", port.GetName(), offer.steps, offer.reward)}, overlayRow{dim: true, text: gs.tradeAdvice(offer)})
		}
		rows = append(rows, overlayRow{text: "Cargo estimates use current prices. Traders can change them.", dim: true})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (K)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: "Ship's Company", subtitle: "Officers & passages", rows: rows}
}

func dutyItem(key string, duty assignment) keyItem {
	return keyItem{key: []string{key}, label: string(duty), cat: KeyCatAction,
		barEnabled: func(gs *GameState) bool {
			return gs.dockPage == dockPageCrew && !gs.job.accepted && (duty == navigator || gs.offers[1].destination != "")
		},
		exec: func(gs *GameState) { gs.assign(duty) }}
}
