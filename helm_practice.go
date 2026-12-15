package main

import (
	"fmt"

	"pirate-wars/cmd/sailing"
)

const helmGoal = 60

type helmPerk uint8

const (
	noHelmPerk helmPerk = iota
	fullSailPerk
	halfSailPerk
)

func (perk helmPerk) label() string {
	switch perk {
	case fullSailPerk:
		return "Full sail +10%"
	case halfSailPerk:
		return "Half sail +40%"
	default:
		return "No specialization"
	}
}

func (perk helmPerk) apply(cfg sailing.Config) sailing.Config {
	switch perk {
	case fullSailPerk:
		cfg.SailFull *= 1.1
	case halfSailPerk:
		cfg.SailHalf *= 1.4
	}
	return cfg
}

// Credit the person at the wheel when movement succeeds, before arrival
// or a sighting returns control to the captain.
func (gs *GameState) practiceHelm() {
	p, name := &gs.company.Profile, gs.company.Captain
	if gs.course.Active || gs.pursuit.Mode != 0 {
		hero := gs.company.helmsman()
		if hero == nil {
			return
		}
		gs.rebuildConfidence(hero)
		gs.scoreTrial(hero)
		p, name = &hero.Profile, hero.Name
	}
	if p.HelmTiles >= helmGoal {
		return
	}
	p.HelmTiles++
	if p.HelmTiles == helmGoal {
		report := name + " earned a helm bonus · K, select with ← →, then P"
		if p == &gs.company.Profile {
			report = "Captain earned a helm choice · K, C, P"
		}
		gs.record(logEntry{Event: logEvent(report)})
		if gs.activeNotice() == "" {
			gs.setNotice(report)
		}
	}
}

func (gs *GameState) chooseHelmPerk(perk helmPerk) {
	if !gs.sheetOpen {
		return
	}
	p, name, _ := gs.profile()
	if p.HelmTiles != helmGoal || p.HelmPerk != noHelmPerk {
		return
	}
	p.HelmPerk = perk
	gs.record(logEntry{Event: logEvent(name + " · " + perk.label())})
}

func (gs *GameState) practiceRow(p *character) overlayRow {
	row := overlayRow{kind: rowCallout, height: 56, text: fmt.Sprintf("Helm practice · %d / %d tiles", p.HelmTiles, helmGoal), subtext: "Steer to unlock a permanent full or half sail bonus."}
	if p.HelmPerk != noHelmPerk {
		row.text = "Helm · " + p.HelmPerk.label()
		row.subtext = "Applies only while steering."
	} else if p.HelmTiles == helmGoal {
		_, name, _ := gs.profile()
		row.text = name + "’s permanent steering bonus"
		cfg := gs.baseSailing()
		if p != &gs.company.Profile {
			cfg.HullSpeed *= 1 + float64(gs.company.helmBonus(gs.company.hero(gs.heroIndex)))/100
		}
		heading := gs.player.GetFacing()
		full := fullSailPerk.apply(cfg).EffectiveSpeed(heading, sailing.SailFull, gs.wind)
		half := halfSailPerk.apply(cfg).EffectiveSpeed(heading, sailing.SailHalf, gs.wind)
		row.subtext = fmt.Sprintf("On this heading in this wind, full sail gives %.2f or half sail %.2f tiles per tick.", full, half)
		row.buttons = []overlayAction{
			{label: "Full sail +10% (1)", style: btnInfo, do: func() { gs.chooseHelmPerk(fullSailPerk) }},
			{label: "Half sail +40% (2)", style: btnInfo, do: func() { gs.chooseHelmPerk(halfSailPerk) }},
		}
	}
	return row
}
