package main

import (
	"fmt"
	"slices"
)

type memorialEntry struct {
	Home, Tick, XP, Age, Share int
	Name, Background, Post     string
	FavorDone                  bool
}

func (c *shipCompany) fallen(home int) bool {
	for _, e := range c.Memorial {
		if e.Home == home {
			return true
		}
	}
	return false
}

func (gs *GameState) loseCompanion(i int) {
	c := &gs.company
	h := c.Companions[i]
	post := string(h.Station)
	if c.helmsman() == &c.Companions[i] {
		if post != "" {
			post += " + "
		}
		post += "Helm"
		gs.takeHelm()
		c.Helm = greenWatch
	}
	if post == "" {
		post = "Off watch"
	}
	if c.Spyglass == h.glassID() {
		c.Spyglass = glassStowed
	}
	c.Memorial = append(c.Memorial, memorialEntry{Home: h.Home, Share: h.Share, Tick: gs.clock.CurrentTick(), XP: h.XP, Age: h.Profile.Age, Name: h.Name, Background: h.Background, Post: post, FavorDone: h.FavorDone})
	c.Companions = slices.Delete(c.Companions, i, i+1)
	gs.heroIndex = 0
	gs.memorialIndex = len(c.Memorial) - 1
	gs.preview = nil
	gs.travelRate, gs.tickProgress = 1, 0
	gs.record(logEntry{Event: logEvent(h.Name + " died of an untreated boarding wound")})
	gs.setNotice(h.Name + " died · Memorial (K, Y)")
}

func (gs *GameState) turnMemorial(step int) {
	if n := len(gs.company.Memorial); n > 0 {
		gs.memorialIndex = (gs.memorialIndex + n + step) % n
	}
}

func (gs *GameState) memorialScreen() overlayScreen {
	entries := gs.company.Memorial
	s := overlayScreen{title: "Memorial", subtitle: "In remembrance"}
	if len(entries) == 0 {
		s.rows = []overlayRow{{kind: rowCallout, icon: anchorIcon, text: "All hands accounted for", subtext: "A scarred companion can die from another untreated wound."}, {text: "Open Heroes (H) to check for wounds. Treat with a ration or a surgeon."}}
		return s
	}
	e := entries[gs.memorialIndex]
	post := "Last post · " + e.Post
	if e.Post == "Off watch" {
		post = "Served as a companion"
	}
	s.subtitle = e.Name
	s.rows = []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%s   ·   Age %d", e.Background, e.Age)},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(e.Home+1)), text: post, subtext: fmt.Sprintf("Service with the company · %d XP", e.XP)},
		{kind: rowCallout, icon: anchorIcon, text: "Died of an untreated boarding wound", subtext: gs.returnTime(e.Tick)},
	}
	if e.FavorDone {
		s.rows = append(s.rows, overlayRow{text: "The captain earned their trust through a favor."})
	}
	if len(entries) > 1 {
		s.rows = append(s.rows, overlayRow{text: fmt.Sprintf("%d of %d", gs.memorialIndex+1, len(entries))}, overlayRow{buttons: []overlayAction{{label: "Previous (←)", do: func() { gs.turnMemorial(-1) }}, {label: "Next (→)", do: func() { gs.turnMemorial(1) }}}})
	}
	return s
}
