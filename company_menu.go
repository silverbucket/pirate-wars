package main

import (
	"fmt"
	"image"

	"pirate-wars/cmd/world"
)

type companyPage int

const (
	heroesPage companyPage = iota
	captainPage
	handsPage
	postsPage
	shipPage
	gearPage
	fleetPage
	memorialPage
	bondsPage
	supperPage
	trialPage
	talkPage
	homecomingPage
)

var postKeys = [...]string{"F", "D", "R", "L", "B", "T", "J", "V"}

func (gs *GameState) inCompany() bool {
	return ViewType == world.ViewTypeCrew || ViewType == world.ViewTypeLog && gs.logReturnView == world.ViewTypeCrew
}

func companyNav() KeyMap {
	page := func(key string, target companyPage) keyItem {
		return keyItem{label: target.label(), key: []string{key}, exec: func(gs *GameState) {
			if target == captainPage && gs.companyPage == captainPage && ViewType == world.ViewTypeCrew {
				gs.backFromCrew()
				return
			}
			gs.sheetOpen = false
			gs.companyPage = target
			ViewType = world.ViewTypeCrew
		}}
	}
	journal := logItem()
	journal.label = "Journal"
	return KeyMap{
		page("C", captainPage),
		page("H", heroesPage),
		page("U", handsPage),
		page("A", postsPage),
		page("S", shipPage),
		page("I", gearPage),
		page("W", fleetPage),
		page("Y", memorialPage),
		journal,
		{label: "Helm", key: []string{"K"}, exec: func(gs *GameState) { ViewType = world.ViewTypeMainMap }},
	}
}

func (gs *GameState) companyButtons() []button {
	var buttons []button
	x, y := 32, actionBarRect.Min.Y+14
	for _, item := range companyNav() {
		label := item.barLabel()
		w := menuButtonWidth(label) + 2
		style := btnGhost
		if ViewType == world.ViewTypeLog && item.label == "Journal" || ViewType == world.ViewTypeCrew && item.label == gs.companyPage.label() {
			style = btnPrimary
		}
		buttons = append(buttons, button{rect: image.Rect(x, y, x+w, y+38), label: label, style: style, enabled: true, action: func() { gs.handleKeyPress(item.key[0]) }})
		x += w + 9
	}
	return buttons
}

func (p companyPage) label() string {
	return [...]string{"Heroes", "Captain", "Crew", "Assignments", "Ship", "Gear", "Fleet", "Memorial", "Bonds", "Supper", "Helm trial", "After the watch", "Homecoming"}[p]
}

func (gs *GameState) heroPost() string {
	hero := gs.company.hero(gs.heroIndex)
	post := string(hero.Station)
	if gs.heroIndex == 0 {
		post = "First officer"
	}
	if hero == gs.company.helmsman() {
		if post == "" {
			return "Helmsman"
		}
		return post + " + helm"
	}
	if post == "" {
		return "Off watch"
	}
	return post
}

func (gs *GameState) staff(duty assignment) {
	if gs.companyPage != postsPage || gs.sheetOpen || gs.heroIndex == 0 {
		return
	}
	hero := gs.company.hero(gs.heroIndex)
	if hero.Station == duty {
		hero.Station = ""
		return
	}
	if prev := gs.company.specialist(duty); prev != nil {
		prev.Station = ""
	}
	hero.Station = duty
}

func (gs *GameState) postsScreen() overlayScreen {
	const postHeight = 40
	c := &gs.company
	hero := c.hero(gs.heroIndex)
	var rows []overlayRow
	if len(c.Companions) > 0 {
		controls := gs.heroControls()
		controls.buttons = append(controls.buttons, overlayAction{label: "Helm trial (3)", style: btnInfo, do: gs.openTrial})
		rows = append(rows, controls)
	} else {
		rows = append(rows, overlayRow{text: "Hire another hero in port (H) to fill specialist posts."})
	}
	helmLabel, helmStyle := "Assign (E)", btnInfo
	steering := hero == c.helmsman()
	if steering {
		helmLabel, helmStyle = "Relieve (E)", btnGhost
	}
	work := "Dedicated helm"
	if c.sharedHelm(hero) {
		work = "Shared (−10 points)"
	}
	if !steering {
		work = "Preview · " + work
	}
	rows = append(rows, overlayRow{
		kind: rowCallout, height: postHeight, text: "Helmsman", badge: c.helmName(), selected: steering,
		subtext: fmt.Sprintf("%s · %+d%% speed", work, c.helmBonus(hero)),
		buttons: []overlayAction{{label: helmLabel, style: helmStyle, do: gs.toggleHelm}},
	})
	header := "FIRST OFFICER   ·   PREVIEW FOR " + hero.Name
	if gs.job.accepted {
		header = "FIRST OFFICER   ·   LOCKED UNTIL DELIVERY"
	}
	rows = append(rows, overlayRow{kind: rowSection, text: header})
	for i, duty := range duties {
		label := "Promote"
		if gs.heroIndex == 0 {
			label = "Switch"
		}
		row := overlayRow{kind: rowCallout, height: postHeight, text: string(duty), subtext: hero.dutyPerk(duty)}
		if duty == c.Duty {
			row.badge = c.Officer.Name
			row.selected = gs.heroIndex == 0
		}
		if hero.Profile.Mortal {
			row.subtext = "Treat the wound before promotion (X)."
		} else if !row.selected && !gs.job.accepted {
			row.buttons = []overlayAction{{label: label + " (" + []string{"N", "Q"}[i] + ")", style: btnInfo, do: func() { gs.assign(duty) }}}
		}
		rows = append(rows, row)
	}
	header = "SPECIALISTS   ·   ONE SPECIALTY PER COMPANION"
	if gs.heroIndex == 0 && len(c.Companions) > 0 {
		header = "SPECIALISTS   ·   CHOOSE ANOTHER HERO WITH ← →"
	}
	rows = append(rows, overlayRow{kind: rowSection, text: header})
	for i, duty := range specialistDuties {
		current := c.specialist(duty)
		candidate := hero
		if gs.heroIndex == 0 {
			candidate = current
		}
		row := overlayRow{kind: rowCallout, height: postHeight, text: string(duty), subtext: duty.perk(candidate)}
		if duty == masterAtArms && candidate.afraidOf(c.Command.ID) {
			row.subtext = fmt.Sprintf("Afraid · Needs %d course tiles at helm", candidate.Fear.Remaining)
		}
		label, style := "Assign", btnInfo
		if current != nil {
			row.badge = current.Name
			label = "Replace"
			if current == hero {
				row.selected = true
				label, style = "Relieve", btnGhost
			}
		}
		if gs.heroIndex != 0 {
			row.buttons = []overlayAction{{label: label + " (" + postKeys[i] + ")", style: style, do: func() { gs.staff(duty) }}}
		}
		rows = append(rows, row)
	}
	return overlayScreen{title: "Assignments", subtitle: fmt.Sprintf("%s · %d XP", hero.Name, hero.XP), rows: rows}
}

func (gs *GameState) crewChoice(key string) bool {
	if key != "1" && key != "2" {
		return false
	}
	switch gs.companyPage {
	case supperPage:
		if key == "1" {
			gs.shareSupper(privateTable)
		} else {
			gs.shareSupper(crewFeast)
		}
	case talkPage:
		if key == "1" {
			gs.replyAfterWatch(partners)
		} else {
			gs.replyAfterWatch(closeFriends)
		}
	case homecomingPage:
		if key == "1" {
			gs.finishHomecoming(personalLegacy)
		} else {
			gs.finishHomecoming(publicLegacy)
		}
	default:
		return false
	}
	return true
}
