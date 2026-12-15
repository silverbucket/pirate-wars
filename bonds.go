package main

import "fmt"

const bondsPerPage = 5

func (gs *GameState) openBonds() {
	if gs.companyPage != heroesPage && gs.companyPage != postsPage && gs.companyPage != bondsPage {
		return
	}
	gs.sheetOpen = false
	gs.companyPage = bondsPage
	gs.bondPage = 0
}

// Memories refer to people, even after they change posts or leave the ship.
func (c *shipCompany) bondName(id int) string {
	if id == c.Command.ID {
		return c.Captain
	}
	for i := 0; i <= len(c.Companions); i++ {
		if h := c.hero(i); h.Home+1 == id {
			return h.Name
		}
	}
	for _, h := range []*officer{&c.Away, &c.Former.Hero} {
		if h.Name != "" && h.Home+1 == id {
			return h.Name
		}
	}
	for _, e := range c.Memorial {
		if e.Home+1 == id {
			return e.Name
		}
	}
	return "Unknown sailor"
}

var personalStories = [...]string{
	earnShare:  "I used to sail without lights. Now I want a ship in my own name.",
	chartLight: "I know those reefs by sound. I want the next pilot to have a chart.",
	supplyInn:  "My family kept a room for me. I want to keep the inn open.",
	supplyLoft: "I’ve mended sails in the rain. Give me a dry loft and a good needle.",
	findWreck:  "We never found the ship. I still know every name on the roll.",
	teachWatch: "Someone taught me to read a tide. It’s my turn to pass it on.",
}

func (gs *GameState) bondEntries(h *officer) []overlayRow {
	c := &gs.company
	var entries []overlayRow
	add := func(icon menuIcon, title, detail string) {
		entries = append(entries, overlayRow{kind: rowCallout, height: 66, icon: icon, text: title, subtext: detail})
	}
	portrait := func(id int) menuIcon { return portraitIcon + menuIcon(gs.face(id)) }
	if !h.AmbitionDone {
		add(bookIcon, h.Background+" · "+h.Ambition, personalStories[h.goal()])
	}
	favor, good := h.favor()
	if h.FavorDone {
		add(mugIcon, favor+" · Favor complete", h.ambitionText())
	} else {
		add(mugIcon, favor, fmt.Sprintf("At Recruit (H), open Crew requests (C). Give 1 %s to %s with F.", good.Label(), h.Name))
	}
	if h.AmbitionDone {
		story := homecomings[h.goal()]
		switch h.Homecoming {
		case personalLegacy:
			add(bookIcon, "For myself · +1 XP", story.personal)
		case publicLegacy:
			add(anchorIcon, "For the town · +1 standing", story.public)
		default:
			line := gs.homecomingReason(h)
			if line == "" {
				line = story.question
			}
			add(anchorIcon, "Homecoming · Final chapter", line)
		}
	}
	if h.Supper.Choice != noSupper {
		title, line := h.supperMemory(c)
		add(portrait(h.Supper.Captain), title, line)
	}
	if h.Vouched {
		p := h.Promise
		switch p.State {
		case promised:
			add(purseIcon, "My word to the hands", gs.promiseDetail(h))
		case respected, resented:
			title := "Kept the promise · " + c.bondName(p.Captain)
			line := "The hands got their wages. I still respect that captain."
			if p.State == resented {
				title = "Broke the promise · " + c.bondName(p.Captain)
				line = "I vouched for that captain. The hands went unpaid."
			}
			if p.Captain == c.Command.ID {
				line = gs.promiseDetail(h)
			}
			add(portrait(p.Captain), title, line)
		default:
			add(purseIcon, "I stood up for the captain", "I can only give the crew my word once.")
		}
	}
	if h.Fear.Remaining > 0 {
		detail := "I won’t hold the new captain responsible for my scar."
		if h.afraidOf(c.Command.ID) {
			detail = fmt.Sprintf("I won’t board yet. Let me steer a course for %d more tiles.", h.Fear.Remaining)
		}
		add(portrait(h.Fear.Captain), "Left me wounded · "+c.bondName(h.Fear.Captain), detail)
	}
	for id, treated := range h.CaredBy {
		if !treated {
			continue
		}
		detail := "I’ll remember that kindness."
		if id == c.Command.ID {
			detail = "I trust my captain more for it. Care counts once (+1)."
		} else if c.Former.Hero.Name != "" && id == c.Former.Hero.Home+1 {
			detail = "We sail apart now, but I remember who stood by me."
		} else if !c.fallen(id - 1) {
			detail = "If they take command, they have my trust (+1)."
		}
		add(portrait(id), "Treated my wounds · "+c.bondName(id), detail)
	}
	if t, side := c.trial(h); t != nil {
		title, line := c.trialStory(t, side)
		add(portrait(h.Home+1), "Helm trial · "+title, line)
	}
	if h.Sponsored {
		add(purseIcon, "My first day · +1 XP", recruitStories[h.goal()].memory)
	}
	if h.Mentor != "" {
		add(wheelIcon, "My mentor · "+h.Mentor, "I learned my trade on the watch before earning a post.")
	}
	return entries
}

func (gs *GameState) moveCrewSelection(step int) {
	if gs.sheetOpen {
		gs.selectStat(step)
		return
	}
	if gs.companyPage == bondsPage {
		n := len(gs.bondEntries(gs.company.hero(gs.heroIndex)))
		gs.bondPage = max(0, min((n-1)/bondsPerPage, gs.bondPage+step))
	}
}

func (gs *GameState) bondsScreen() overlayScreen {
	c := &gs.company
	h := c.hero(gs.heroIndex)
	entries := gs.bondEntries(h)
	pages := (len(entries) + bondsPerPage - 1) / bondsPerPage
	page := min(gs.bondPage, pages-1)
	start := page * bondsPerPage
	rows := []overlayRow{
		{kind: rowSection, text: "Trust in Captain " + c.Captain + " (you)"},
		{kind: rowCallout, height: 66, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: h.trustSummary(c.Command.ID), subtext: "As first officer · +2 pay morale at +3 trust, −2 at −3 trust."},
		{kind: rowSection, text: fmt.Sprintf("My story   ·   %d / %d", page+1, pages)},
	}
	rows = append(rows, entries[start:min(len(entries), start+bondsPerPage)]...)
	if pages > 1 {
		rows = append(rows, overlayRow{buttons: []overlayAction{
			{label: "Back a page (↑)", disabled: page == 0, do: func() { gs.moveCrewSelection(-1) }},
			{label: "More (↓)", disabled: page+1 == pages, do: func() { gs.moveCrewSelection(1) }},
		}})
	}
	if len(c.Companions) > 0 {
		rows = append(rows, gs.heroControls())
	}
	buttons := []overlayAction{{label: "Profile (P)", style: btnInfo, do: gs.toggleProfile}}
	if h.AmbitionDone && h.Homecoming == noHomecoming {
		buttons = append(buttons, overlayAction{label: "Homecoming (4)", style: btnSuccess, do: gs.openHomecoming})
	}
	if gs.canInvite() {
		buttons = append(buttons, overlayAction{label: "Supper (Space)", style: btnSuccess, do: gs.openConversation})
	} else if c.wantsToTalk(h) {
		buttons = append(buttons, overlayAction{label: "Talk (Space)", style: btnSuccess, do: gs.openConversation})
	}
	buttons = append(buttons, overlayAction{label: "Heroes (Esc)", style: btnGhost, do: gs.backFromCrew})
	rows = append(rows, overlayRow{buttons: buttons})
	return overlayScreen{title: "Bonds", subtitle: h.Name, rows: rows}
}
