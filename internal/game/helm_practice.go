package game

import (
	"pirate-wars/internal/sailing"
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
		p, name = &hero.Profile, hero.Name
	}
	if p.HelmTiles >= helmGoal {
		return
	}
	p.HelmTiles++
	if p.HelmTiles == helmGoal {
		report := name + " can learn a helm skill · Crew (K)"
		if p == &gs.company.Profile {
			report = "You can learn a helm skill · Crew (K), Your record (C)"
		}
		gs.record(logEntry{Event: logEvent(report)})
		if gs.activeNotice() == "" {
			gs.setNotice(report)
		}
	}
}

// chooseHelmPerk acts on the sheet that is open, for an officer or the captain.
func (gs *GameState) chooseHelmPerk(perk helmPerk) {
	p, name := gs.sheetProfile()
	if p == nil || p.HelmTiles != helmGoal || p.HelmPerk != noHelmPerk {
		return
	}
	p.HelmPerk = perk
	gs.record(logEntry{Event: logEvent(name + " · " + perk.label())})
}

// practiceRow only appears when there is something to choose or remember.
func (gs *GameState) practiceRow(p *character) (overlayRow, bool) {
	if p.HelmPerk != noHelmPerk || p.HelmTiles < helmGoal {
		return overlayRow{}, false
	}
	return overlayRow{kind: rowCallout, height: 58, icon: wheelIcon, text: "Ready to learn a helm skill", subtext: "This choice is permanent. It applies only while steering.", buttons: []overlayAction{
		{label: "Full sail +10%", style: btnInfo, do: func() { gs.chooseHelmPerk(fullSailPerk) }},
		{label: "Half sail +40%", style: btnInfo, do: func() { gs.chooseHelmPerk(halfSailPerk) }},
	}}, true
}
