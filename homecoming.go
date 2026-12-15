package main

import (
	"fmt"
	"pirate-wars/cmd/town"
)

type homecomingChoice uint8

const (
	noHomecoming homecomingChoice = iota
	personalLegacy
	publicLegacy
)

type homecomingStory struct {
	question, personal, public string
}

var homecomings = [...]homecomingStory{
	earnShare:  {"I have enough to register a cutter. What should her first run be?", "I sailed her alone, under my own colours.", "We carried the island mail for free."},
	chartLight: {"The chart is ready. Who should see it first?", "I took the pilot’s examination and passed.", "We hung the chart on the harbour wall."},
	supplyInn:  {"The cellar is full. Who gets the first room upstairs?", "I kept a room for study and learned the books.", "We gave stranded sailors a place to sleep."},
	supplyLoft: {"The loft has enough cloth for one special sail. Who gets it?", "I stitched my first racing sail by hand.", "We made a new sail for the harbour ferry."},
	findWreck:  {"I brought back the names. Where should we put them?", "I wrote their story in my diver’s log.", "We carved every name into the quay."},
	teachWatch: {"My pupils are ready. Where should we hold the last lesson?", "I led a night passage under the stars.", "We taught the town’s fishers to read the tide."},
}

// The starting officer and sailors promoted at sea have no town of recruitment.
func (gs *GameState) homePort(h *officer) *town.Town {
	if gs.towns != nil && h.Home > 0 && h.Home <= len(gs.towns.GetTowns()) {
		return &gs.towns.GetTowns()[h.Home-1]
	}
	return nil
}

func (gs *GameState) homecomingReason(h *officer) string {
	port := gs.adjacentDockTown()
	if home := gs.homePort(h); home != nil && (port == nil || home.GetID() != port.GetID()) {
		return "Sail back to " + home.GetName() + " with me."
	}
	if port == nil {
		return "Take me ashore at any open port."
	}
	if gs.standing(port.GetFlag()).Reopens != 0 {
		return "We’ll have to wait for the port to reopen."
	}
	if gs.cutter != nil {
		return "Lose the patrol before we go ashore."
	}
	return ""
}

func (gs *GameState) openHomecoming() {
	if gs.companyPage != bondsPage || gs.sheetOpen {
		return
	}
	h := gs.company.hero(gs.heroIndex)
	if h.AmbitionDone && h.Homecoming == noHomecoming {
		gs.companyPage = homecomingPage
	}
}

func (gs *GameState) finishHomecoming(choice homecomingChoice) {
	if gs.companyPage != homecomingPage {
		return
	}
	h := gs.company.hero(gs.heroIndex)
	if !h.AmbitionDone || h.Homecoming != noHomecoming || gs.homecomingReason(h) != "" {
		return
	}
	port := gs.adjacentDockTown()
	flag := port.GetFlag()
	reward := "+1 XP"
	switch choice {
	case personalLegacy:
		h.XP++
	case publicLegacy:
		if gs.standing(flag).Score >= 3 || factionIndex(flag) < 0 {
			return
		}
		gs.changeStanding(flag, 1)
		reward = "+1 " + flag + " standing"
	default:
		return
	}
	h.Homecoming = choice
	msg := h.Name + " · " + port.GetName() + " · " + reward
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
	gs.companyPage = bondsPage
	gs.bondPage = 0
}

func (gs *GameState) homecomingScreen() overlayScreen {
	h := gs.company.hero(gs.heroIndex)
	story := homecomings[h.goal()]
	reason := gs.homecomingReason(h)
	publicReason := reason
	portName := "Homecoming"
	standing := "Local standing +1"
	if reason == "" {
		port := gs.adjacentDockTown()
		portName = port.GetName()
		flag := port.GetFlag()
		score := gs.standing(flag).Score
		standing = fmt.Sprintf("%s standing · %+d → %+d", flag, score, min(3, score+1))
		if score >= 3 {
			publicReason = "Standing already at maximum."
		}
	}
	return overlayScreen{title: "Homecoming", subtitle: h.Name, rows: []overlayRow{
		{kind: rowSection, text: "Final chapter   ·   " + portName},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: ambitionResults[h.goal()], subtext: story.question},
		{kind: rowCallout, icon: wheelIcon, text: h.Name + " gains 1 XP", subtext: story.personal, buttons: []overlayAction{{label: "Personal (1)", style: btnInfo, do: func() { gs.finishHomecoming(personalLegacy) }, disabled: reason != "", disabledReason: reason}}},
		{kind: rowCallout, icon: anchorIcon, text: standing, subtext: story.public, buttons: []overlayAction{{label: "Town (2)", style: btnInfo, do: func() { gs.finishHomecoming(publicLegacy) }, disabled: publicReason != "", disabledReason: publicReason}}},
		{text: "This ends " + h.Name + "’s story. Your voyage continues. " + publicReason},
		{buttons: []overlayAction{{label: "Decide later (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}
