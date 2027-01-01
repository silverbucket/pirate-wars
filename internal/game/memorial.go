package game

import (
	"fmt"
	"slices"
)

type memorialEntry struct {
	Home, Tick, XP, Age, Share int
	Name, Background, Post     string
	FavorDone                  bool
}

// Like living profiles, v2 memorials store age at the start of the career.
func (e memorialEntry) ageAtDeath() int { return e.Age + careerYears(e.Tick) }

func (c *shipCompany) fallen(home int) bool {
	for _, e := range c.Memorial {
		if e.Home == home {
			return true
		}
	}
	return false
}

func (gs *GameState) loseOfficer(i int) {
	c := &gs.company
	h := c.Officers[i]
	post := string(h.Post)
	steered := c.helmsman() != nil
	if post == "" {
		post = "Off watch"
	}
	c.Memorial = append(c.Memorial, memorialEntry{Home: h.Home, Share: h.Share, Tick: gs.clock.CurrentTick(), XP: h.XP, Age: h.Profile.Age, Name: h.Name, Background: h.Background, Post: post, FavorDone: h.FavorDone})
	if p := c.who(&h); p != nil {
		p.Dead = true
	}
	c.Officers = slices.Delete(c.Officers, i, i+1)
	gs.watchChanged(steered)
	gs.heroIndex = 0
	gs.memorialIndex = len(c.Memorial) - 1
	gs.preview = nil
	gs.record(logEntry{Event: logEvent(h.Name + " died of an untreated wound")})
	gs.interrupt(Stop{Reason: stopLoss, Text: h.Name + " died · Remembered in Crew (K, M)"})
}

func (gs *GameState) turnMemorial(step int) {
	if n := len(gs.company.Memorial); n > 0 {
		gs.memorialIndex = (gs.memorialIndex + n + step) % n
	}
}

func (gs *GameState) memorialScreen() overlayScreen {
	entries := gs.company.Memorial
	s := overlayScreen{title: "Remembered", subtitle: "Those we lost"}
	back := overlayAction{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew}
	if len(entries) == 0 {
		s.rows = []overlayRow{{kind: rowCallout, icon: anchorIcon, text: "All hands accounted for", subtext: "A scarred officer can die from another untreated wound."}, {text: "Treat serious wounds within a month. It takes a ration, or a Quartermaster."}, {buttons: []overlayAction{back}}}
		return s
	}
	e := entries[gs.memorialIndex]
	post := "Last post · " + e.Post
	if e.Post == "Off watch" {
		post = "Served without a post"
	}
	s.subtitle = e.Name
	s.rows = []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%s   ·   Age %d", e.Background, e.ageAtDeath())},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(e.Home+1)), text: post, subtext: fmt.Sprintf("Service with the company · %d XP", e.XP)},
		{kind: rowCallout, icon: anchorIcon, text: "Died of an untreated wound", subtext: careerDate(e.Tick).Full()},
	}
	if e.FavorDone {
		s.rows = append(s.rows, overlayRow{text: "You earned " + firstName(e.Name) + "’s trust with a favor."})
	}
	if len(entries) > 1 {
		s.rows = append(s.rows, overlayRow{text: fmt.Sprintf("%d of %d", gs.memorialIndex+1, len(entries))}, overlayRow{buttons: []overlayAction{{label: "Previous (←)", do: func() { gs.turnMemorial(-1) }}, {label: "Next (→)", do: func() { gs.turnMemorial(1) }}, back}})
		return s
	}
	s.rows = append(s.rows, overlayRow{buttons: []overlayAction{back}})
	return s
}
