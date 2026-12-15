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
		{label: "Back to sea", key: []string{"K"}, exec: (*GameState).leaveCrew},
	}
}

func (gs *GameState) companyButtons() []button {
	var buttons []button
	x, y := 12, actionBarRect.Min.Y+14
	for _, item := range companyNav() {
		label := item.barLabel()
		w := menuButtonWidth(label) - 8
		style := btnGhost
		if ViewType == world.ViewTypeLog && item.label == "Journal" || ViewType == world.ViewTypeCrew && item.label == gs.companyPage.label() {
			style = btnPrimary
		}
		buttons = append(buttons, button{rect: image.Rect(x, y, x+w, y+38), label: label, style: style, enabled: true, action: func() { gs.handleKeyPress(item.key[0]) }})
		x += w + 5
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
		post = "First officer · " + string(gs.company.Duty)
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

func (gs *GameState) heroCount() string {
	return fmt.Sprintf("Hero %d of %d", gs.heroIndex+1, len(gs.company.Companions)+1)
}

func (gs *GameState) profileAction() overlayAction {
	p, _, xp := gs.profile()
	label := "Profile"
	style := btnDefault
	if n := p.points(xp); n > 0 {
		label = fmt.Sprintf("Spend %d points", n)
		if n == 1 {
			label = "Spend 1 point"
		}
		style = btnInfo
	}
	return overlayAction{label: label + " (P)", do: gs.toggleProfile, style: style}
}

func (gs *GameState) heroCard() overlayRow {
	hero := gs.company.hero(gs.heroIndex)
	row := overlayRow{kind: rowCallout, height: 64, icon: portraitIcon + menuIcon(gs.face(hero.Home+1)), text: hero.Name, subtext: fmt.Sprintf("%s   ·   %d XP", gs.heroPost(), hero.XP), buttons: []overlayAction{gs.profileAction()}}
	if len(gs.company.Companions) > 0 {
		row.buttons = append(row.buttons, gs.heroControls().buttons...)
	}
	return row
}

func (gs *GameState) officerHeading() overlayRow {
	if gs.company.hero(gs.heroIndex).Profile.Mortal {
		return overlayRow{kind: rowSection, text: "First officer   ·   Treat the wound before promotion (X)"}
	}
	if gs.heroIndex == 0 {
		return overlayRow{kind: rowSection, text: "Your first officer can serve as navigator or quartermaster"}
	}
	c := &gs.company
	hero := c.hero(gs.heroIndex)
	title := "Make " + hero.Name + " first officer"
	if hero.Station != "" {
		title += " and leave the " + string(hero.Station) + " post vacant"
	}
	detail := c.Officer.Name + " will step down."
	if c.helmsman() == &c.Officer {
		bonus := c.helmBonus(&c.Officer)
		detail = fmt.Sprintf("%s keeps steering. The helm bonus rises from %d%% to %d%%.", c.Officer.Name, bonus, bonus+dedicatedHelmBonus)
	} else if hero == c.helmsman() && !c.sharedHelm(hero) {
		bonus := c.helmBonus(hero)
		detail += fmt.Sprintf("   ·   Promotion cuts helm bonus from +%d%% to +%d%%", bonus, bonus-dedicatedHelmBonus)
	}
	return overlayRow{kind: rowSection, height: 50, text: title, subtext: detail}
}

func dutyAction(i int) string {
	verb := "Make " + string(duties[i])
	return verb + " (" + []string{"N", "Q"}[i] + ")"
}

func postRow(role, perk, holder string, selected bool, action overlayAction) overlayRow {
	if holder == "" {
		holder = "Vacant"
	}
	row := overlayRow{kind: rowTableRow, height: 31, cols: []tableCol{
		{x: 12, text: role, bold: true, color: menuGold}, {x: 160, text: perk}, {x: 525, text: holder, bold: selected},
	}}
	if action.do != nil {
		action.minWidth = 128
		row.buttons = []overlayAction{action}
	}
	return row
}

func (gs *GameState) postsScreen() overlayScreen {
	c := &gs.company
	hero := c.hero(gs.heroIndex)
	card := gs.heroCard()
	if len(c.Companions) > 0 {
		card.buttons = append(card.buttons, overlayAction{label: "Helm trial (3)", do: gs.openTrial})
	}
	rows := []overlayRow{card}
	if gs.job.accepted {
		rows = append(rows, overlayRow{text: fmt.Sprintf("Letter to %s   ·   %d gold guaranteed after shares   ·   First officer at delivery earns 1 XP", gs.towns.GetByID(gs.job.destination).GetName(), gs.job.reward)})
	}
	previewLabel := "Preview with " + hero.Name
	if gs.heroIndex == 0 {
		previewLabel = "Duty changes and current specialist effects"
	}
	rows = append(rows, overlayRow{kind: rowTableHeader, height: 24, cols: []tableCol{
		{x: 12, text: "Post"}, {x: 160, text: previewLabel}, {x: 525, text: "On duty now"}, {x: 777, text: "Action"},
	}})
	helm := overlayAction{label: "Assign (E)", do: gs.toggleHelm}
	steering := hero == c.helmsman()
	if steering {
		helm.label = "Relieve (E)"
	}
	work := "Helm only"
	if hero == &c.Officer {
		work = "Keep " + string(c.Duty) + " duty"
	} else if hero.Station != "" {
		work = "Keep " + string(hero.Station) + " post"
	}
	bonus := c.helmBonus(hero)
	preview := fmt.Sprintf("%s · Speed +%d%% → +%d%%", work, c.helmBonus(c.helmsman()), bonus)
	if steering {
		preview = fmt.Sprintf("Relieve · Speed bonus +%d%% → 0%%", bonus)
		if bonus == 0 {
			preview = "Green hands take over · No automatic turns"
		}
		if gs.course.Active || gs.pursuit.Mode != 0 {
			preview = "Relieve stops auto-steering"
			if bonus > 0 {
				preview += fmt.Sprintf(" · +%d%% → 0%%", bonus)
			}
		}
	} else if gs.course.Active && c.helmsman() == nil {
		preview = fmt.Sprintf("Stops heading hold · +%d%% speed", bonus)
		if len(gs.course.Points) > 0 {
			preview = fmt.Sprintf("Pauses route · N resumes at +%d%%", bonus)
		}
	}
	rows = append(rows, postRow("Helmsman", preview, c.helmName(), steering, helm), gs.officerHeading())
	for i, duty := range duties {
		holder := "—"
		if duty == c.Duty {
			holder = c.Officer.Name
		}
		active := gs.heroIndex == 0 && duty == c.Duty
		var action overlayAction
		if !active && !hero.Profile.Mortal {
			action = overlayAction{label: dutyAction(i), do: func() { gs.assign(duty) }}
		}
		rows = append(rows, postRow(string(duty), gs.dutyPreview(hero, duty), holder, active, action))
	}
	header := "Specialists   ·   One specialty per companion"
	if steering && !c.sharedHelm(hero) {
		header = fmt.Sprintf("Specialists   ·   Assigning a specialty cuts helm bonus from +%d%% to +%d%%", bonus, bonus-dedicatedHelmBonus)
	} else if helm := c.helmsman(); helm != nil && helm.Station != "" {
		action := "Replace the"
		if steering {
			action = "Leave the post of"
		}
		speed := c.helmBonus(helm)
		header = fmt.Sprintf("Specialists   ·   %s %s to raise helm speed from +%d%% to +%d%%", action, helm.Station, speed, speed+dedicatedHelmBonus)
	}
	if gs.heroIndex == 0 {
		header = "Specialists   ·   Current posts   ·   Choose a companion with ← → to preview"
		if len(c.Companions) == 0 {
			header = "Specialists   ·   Companions only   ·   Hire in port (H)"
		}
	}
	if hero.Station != "" {
		header = fmt.Sprintf("Changing specialties leaves the %s post vacant.", hero.Station)
		if steering {
			header += " Leave the post to gain 10% helm speed."
		}
	}
	rows = append(rows, overlayRow{kind: rowSection, text: header})
	for i, duty := range specialistDuties {
		current := c.specialist(duty)
		candidate := hero
		if gs.heroIndex == 0 {
			candidate = current
		}
		effect := gs.postEffect(duty, candidate)
		if duty == masterAtArms && candidate.afraidOf(c.Command.ID) {
			effect = fmt.Sprintf("Afraid · Needs %d course tiles at helm", candidate.Fear.Remaining)
		}
		holder, label := "", "Assign"
		if current != nil {
			holder, label = current.Name, "Replace"
			if current == hero {
				label = "Leave post"
			}
		}
		var action overlayAction
		if gs.heroIndex != 0 {
			action = overlayAction{label: label + " (" + postKeys[i] + ")", do: func() { gs.staff(duty) }}
		}
		rows = append(rows, postRow(string(duty), effect, holder, current == hero, action))
	}
	return overlayScreen{icon: wheelIcon, title: "Assignments", subtitle: gs.heroCount(), rows: rows}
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
