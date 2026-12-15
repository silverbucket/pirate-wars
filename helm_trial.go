package main

import "fmt"

const trialDistance = 20

// Home IDs stay with the two participants when posts change. A hero
// gets one trial, including when a rival later leaves the flagship.
type helmTrial struct {
	Heroes [2]int
	Tiles  [2]int
}

func (t helmTrial) total() int { return t.Tiles[0] + t.Tiles[1] }

func (c *shipCompany) validTrials(seen map[int]bool) bool {
	used := map[int]bool{}
	for _, t := range c.Trials {
		for i, id := range t.Heroes {
			known := seen[id] || c.Former.Hero.Name != "" && id == c.Former.Hero.Home
			if id < 0 || used[id] || !known || t.Tiles[i] < 0 || t.Tiles[i] > trialDistance {
				return false
			}
			used[id] = true
		}
		if t.total() > trialDistance {
			return false
		}
	}
	return true
}

func (c *shipCompany) trial(h *officer) (*helmTrial, int) {
	if h != nil {
		for i := range c.Trials {
			for side, id := range c.Trials[i].Heroes {
				if id == h.Home {
					return &c.Trials[i], side
				}
			}
		}
	}
	return nil, 0
}

func (c *shipCompany) trialAboard(t *helmTrial) bool {
	n := 0
	for i := 0; i <= len(c.Companions); i++ {
		id := c.hero(i).Home
		if id == t.Heroes[0] || id == t.Heroes[1] {
			n++
		}
	}
	return n == 2
}

func (c *shipCompany) trialBonus(h *officer) int {
	t, side := c.trial(h)
	if t == nil || t.total() < trialDistance {
		return 0
	}
	if t.Tiles[side] > trialDistance/2 {
		return 6
	}
	if t.Tiles[side] == trialDistance/2 && c.trialAboard(t) {
		return 4
	}
	return 0
}

func (gs *GameState) scoreTrial(h *officer) {
	c := &gs.company
	t, side := c.trial(h)
	if t == nil || !gs.course.Active || gs.pursuit.Mode != 0 || t.total() >= trialDistance || !c.trialAboard(t) {
		return
	}
	t.Tiles[side]++
	msg := ""
	switch t.total() {
	case trialDistance / 2:
		gs.paused = true
		msg = "Halfway · K, A, select " + c.bondName(t.Heroes[1-side]+1) + ", E to swap · Space resumes"
	case trialDistance:
		gs.preview = nil
		winner := 0
		if t.Tiles[1] > t.Tiles[0] {
			winner = 1
		}
		msg = c.bondName(t.Heroes[winner]+1) + " won the helm trial · +6% speed"
		if t.Tiles[0] == t.Tiles[1] {
			msg = "Helm trial drawn · Both steer +4% faster while aboard together"
		}
	default:
		return
	}
	gs.travelRate, gs.tickProgress = 1, 0
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
	gs.notice.watchSpecific = t.total() == trialDistance/2
}

func (c *shipCompany) trialStory(t *helmTrial, side int) (string, string) {
	rival := t.Heroes[1-side]
	title := fmt.Sprintf("%s %d · %s %d", c.bondName(t.Heroes[side]+1), t.Tiles[side], c.bondName(rival+1), t.Tiles[1-side])
	if t.total() < trialDistance {
		if !c.trialAboard(t) {
			if c.Away.Name != "" && c.Away.Home == rival {
				return title, "Trial paused until my rival returns from the sloop."
			}
			return title, "Our trial ended before we could settle it."
		}
		return title, fmt.Sprintf("%d tiles left on our course trial.", trialDistance-t.total())
	}
	switch {
	case t.Tiles[side] > trialDistance/2:
		return title, "I won the wheel. I steer 6% faster now."
	case t.Tiles[side] < trialDistance/2:
		return title, "I lost the trial. I’ll remember who got the longer watch."
	default:
		return title, "We earned each other’s respect. Both +4% while aboard together."
	}
}

func (gs *GameState) openTrial() {
	if gs.companyPage == postsPage && !gs.sheetOpen {
		gs.companyPage = trialPage
	}
}

func (gs *GameState) trialReason() string {
	c := &gs.company
	h := c.hero(gs.heroIndex)
	rival := c.helmsman()
	if rival == nil || h == rival {
		return "Assign one hero to the helm and select another."
	}
	if t, _ := c.trial(h); t != nil {
		return "This hero already entered a trial."
	}
	if t, _ := c.trial(rival); t != nil {
		return rival.Name + " already entered a trial."
	}
	return ""
}

func (gs *GameState) startTrial() {
	if gs.companyPage != trialPage || gs.trialReason() != "" {
		return
	}
	c := &gs.company
	a, b := c.helmsman(), c.hero(gs.heroIndex)
	c.Trials = append(c.Trials, helmTrial{Heroes: [2]int{a.Home, b.Home}})
	msg := "Helm rivals · " + a.Name + " and " + b.Name
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
}

func (gs *GameState) trialScreen() overlayScreen {
	c := &gs.company
	h := c.hero(gs.heroIndex)
	rows := []overlayRow{{kind: rowSection, text: "One trial per hero   ·   20 tiles on a plotted course"}}
	if t, side := c.trial(h); t != nil {
		title, detail := c.trialStory(t, side)
		rows = append(rows, overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: title, subtext: detail})
	} else {
		reason := gs.trialReason()
		intro := "The current helmsman starts. Change watches in Assignments."
		if reason != "" {
			intro = reason
		}
		icon := wheelIcon
		if helm := c.helmsman(); helm != nil {
			icon = portraitIcon + menuIcon(gs.face(helm.Home+1))
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: icon, text: "At the helm · " + c.helmName(), subtext: intro})
		if reason == "" {
			rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Start trial (Enter)", style: btnSuccess, do: gs.startTrial}}})
		}
	}
	rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: "Majority · +6% helm speed", subtext: "The hero who steers more tiles keeps the bonus, even on a sloop."},
		overlayRow{kind: rowCallout, icon: hatIcon, text: "Equal watches · +4% each", subtext: "Give each rival ten tiles. The bonus lasts while both sail together."},
		overlayRow{text: "Travel pauses halfway. Only these two heroes on a plotted course count."},
		overlayRow{buttons: []overlayAction{{label: "Assignments (Esc)", style: btnGhost, do: gs.backFromCrew}}})
	return overlayScreen{title: "Helm trial", subtitle: h.Name, rows: rows}
}
