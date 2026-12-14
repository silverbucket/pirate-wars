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
	cfg.HullSpeed *= 1 - float64(gs.hullPenalty())/100
	if gs.company.Hands > 0 && gs.stores.Morale < lowMorale {
		cfg.HullSpeed *= 0.75
	}
	if gs.company.Duty == navigator {
		cfg.PointOfSailClose *= 1 + float64(gs.company.Officer.CloseBonus)/100
	}
	return cfg
}

func (c shipCompany) roster() []overlayRow {
	return []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("Aboard   ·   Captain %s (you)   ·   %d hands", c.Captain, c.Hands)},
		{kind: rowCallout, text: fmt.Sprintf("First officer %s · %s", c.Officer.Name, c.Duty), badge: fmt.Sprintf("%d XP", c.Officer.XP), subtext: c.Officer.Background + ". " + c.Officer.Ambition, accentColor: colorHeadingNeedle},
	}
}

// Price a full sample shipment using the same repricing as the merchant.
// Quotes change as traders arrive. Never mutate the live markets or purse.
func (gs *GameState) tradeAdvice(job courierJob) string {
	dest := gs.towns.GetByID(job.destination)
	best := 0
	advice := ""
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
		rows = append(rows, overlayRow{heading: true, text: "Duty locked · Letter for " + gs.towns.GetByID(gs.job.destination).GetName()}, overlayRow{text: "Deliver it to earn 1 XP and unlock reassignment."})
	} else {
		rows = append(rows, overlayRow{kind: rowSection, text: "CHOOSE A DUTY   ·   TAKING A LETTER LOCKS IT IN"})
		for i, duty := range duties {
			offer := gs.offers[i]
			icon := compassIcon
			perk := fmt.Sprintf("Sail %d%% faster close to the wind.", gs.company.Officer.CloseBonus)
			if duty == quartermaster {
				icon = purseIcon
				perk = fmt.Sprintf("Broker a second route for a %d gold share.", gs.company.Officer.Share)
			}
			route := "No letter at this port"
			if offer.destination != "" {
				route = fmt.Sprintf("%s   ·   %d tiles by water   ·   %d gold net", gs.towns.GetByID(offer.destination).GetName(), offer.steps, offer.reward)
			}
			row := overlayRow{kind: rowCallout, height: 106, icon: icon, text: string(duty), subtext: perk, detail: route}
			if duty == gs.company.Duty {
				row.selected = true
				row.badge = "ON DUTY"
				row.accentColor = colorGood
			} else if duty == navigator || offer.destination != "" {
				row.cardAction = func() { gs.assign(duty) }
				row.buttons = []overlayAction{{label: "Assign (" + []string{"N", "Q"}[i] + ")", style: btnInfo, do: row.cardAction}}
			}
			rows = append(rows, row)
			if offer.destination != "" {
				if tip := gs.tradeAdvice(offer); tip != "" {
					rows = append(rows, overlayRow{text: tip + " Prices may change.", dim: true})
				}
			}
		}
	}
	rows = append(rows, overlayRow{kind: rowSpacer}, overlayRow{buttons: []overlayAction{{label: "Back (Esc/K)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: "Your crew", subtitle: "First officer duties", rows: rows}
}

func dutyItem(key string, duty assignment) keyItem {
	return keyItem{key: []string{key}, label: "Switch to " + string(duty), cat: KeyCatAction,
		barEnabled: func(gs *GameState) bool {
			return gs.dockPage == dockPageCrew && gs.company.Duty != duty && !gs.job.accepted && (duty == navigator || gs.offers[1].destination != "")
		},
		exec: func(gs *GameState) { gs.assign(duty) }}
}
