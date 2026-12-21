package main

import "fmt"

const sponsorshipCost = 5

var recruitStories = [...]struct{ request, memory string }{
	teachWatch: {"I know this harbour. I need a pilot to teach me the outer channel.", "A pilot took me through the channel in thick fog."},
	earnShare:  {"I can run a cargo. I’d like to learn to keep honest books.", "The clerk taught me to balance a ledger before we sailed."},
	chartLight: {"I know the reef. Will you pay the chartmaker to teach me to draw it?", "My first chart still has the chartmaker’s corrections in red."},
	supplyInn:  {"I can outrun a tide. I want a lesson in bargaining for the inn.", "I learned to bargain on the quay before I stepped aboard."},
	supplyLoft: {"I can mend a sail. I’d like one last lesson from the master cutter.", "The master showed me how to cut a storm sail."},
	findWreck:  {"I know where to dive. Can we hire a diver to teach me the currents?", "An old diver showed me where the current turns over the wreck."},
}

func (gs *GameState) meetRecruit() {
	if gs.dockPage == dockPageRecruit && gs.canHire(gs.localRecruit()) {
		gs.dockPage = dockPageInterview
	}
}

func (gs *GameState) interviewScreen() overlayScreen {
	h := gs.localRecruit()
	price := gs.company.heroCost()
	standard := gs.purchaseReason(price)
	sponsor := gs.purchaseReason(price + sponsorshipCost)
	rows := []overlayRow{
		{kind: rowSection, text: "On the quay   ·   " + gs.dockTown.GetName()},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: h.Ambition, subtext: personalStories[h.goal()]},
	}
	rows = append(rows, h.aptitudes()...)
	rows = append(rows, []overlayRow{
		{kind: rowCallout, icon: lanternIcon, text: "Before we sail", subtext: recruitStories[h.goal()].request},
		{kind: rowCallout, icon: anchorIcon, text: fmt.Sprintf("Sign on · %dg", price), subtext: "This sailor starts with no experience. A first delivery as your officer earns 1 XP.", buttons: []overlayAction{{label: "Hire (1)", style: btnInfo, do: gs.hireHero, disabled: standard != "", disabledReason: standard}}},
		{kind: rowCallout, icon: purseIcon, text: fmt.Sprintf("Include a lesson · %dg total", price+sponsorshipCost), subtext: "Starts with 1 XP. Assign this sailor as navigator to plot routes right away.", buttons: []overlayAction{{label: "Hire and train (2)", style: btnInfo, do: func() { gs.signHero(true) }, disabled: sponsor != "", disabledReason: sponsor}}},
		{text: sponsor},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.dockPage = dockPageRecruit }}}},
	}...)
	return overlayScreen{title: h.Name, subtitle: h.Background, rows: rows}
}
