package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

type careerEnd int

const (
	sailingCareer careerEnd = iota
	retiredCareer
	lostCareer
)

func careerItem() keyItem {
	return keyItem{key: []string{"C"}, label: "Career", cat: KeyCatAction, exec: func(gs *GameState) {
		if ViewType == world.ViewTypeLoss || gs.scene.Kind == defeatScene {
			gs.ending = lostCareer
		}
		if gs.ending == sailingCareer {
			gs.checkLastVoyage() // It may have been finished in port.
		}
		gs.notice = notice{}
		ViewType = world.ViewTypeCareer
	}}
}

func (gs *GameState) retirementReason() string {
	port := gs.adjacentDockTown()
	switch {
	case gs.fighting():
		return "Finish the battle before retiring."
	case port == nil:
		return "Sail to an open port to retire."
	case gs.portClosed(port):
		return "This port is closed. Find another harbour."
	case gs.chaser() != nil && !(gs.dockTown != nil && gs.mustStop()): // At the last port, the patrol stays outside.
		return "Lose the patrol before retiring."
	}
	return ""
}

func (gs *GameState) retire() {
	if gs.scene.Kind != ashoreScene || gs.ending != sailingCareer || gs.retirementReason() != "" {
		return
	}
	gs.ending = retiredCareer
	port := gs.adjacentDockTown()
	gs.record(logEntry{Event: "Retired from command", PortID: port.GetID()})
	gs.startScene(scene{Kind: endingScene})
}

func (gs *GameState) nextCareer(same bool) {
	if ViewType != world.ViewTypeCareer || gs.ending == sailingCareer {
		return
	}
	if same {
		gs.replaceVoyage(voyageOn(gs.logger, gs.seed, gs.world.Sea(), &gs.chartSeed))
	} else {
		gs.replaceVoyage(initGameState(gs.logger, gs.settings.Met...))
	}
	gs.openCreator()
}

func careerKeyMap() KeyMap {
	return KeyMap{
		logItem(), deedsItem(),
		{key: []string{"Y"}, label: "Come ashore", exec: (*GameState).considerAshore},
		{key: []string{"R"}, label: "Read your ending", exec: (*GameState).readEnding},
		{key: []string{"S"}, label: "Same seed", exec: func(gs *GameState) { gs.nextCareer(true) }},
		{key: []string{"N"}, label: "New seed", exec: func(gs *GameState) { gs.nextCareer(false) }},
		{key: []string{"Escape"}, label: "Back", exec: func(gs *GameState) {
			switch gs.ending {
			case sailingCareer:
				ViewType = world.ViewTypeVoyage
			case lostCareer:
				ViewType = gs.lossView()
			}
		}},
		quitItem(),
	}
}

func (gs *GameState) careerScreen() overlayScreen {
	c := &gs.company
	title := "Career"
	cause := ""
	if gs.ending == retiredCareer {
		title = "Retired"
		cause = gs.adjacentDockTown().GetName()
	} else if gs.ending == lostCareer {
		title = "Voyage lost"
		if gs.captainLost {
			cause = "Died of wounds"
		} else if gs.scene.Kind == defeatScene {
			cause = gs.battleLoss(gs.scene.Battle).cause
		} else if gs.loss.months > 0 {
			cause = gs.loss.cause
		} else if gs.flagship.H <= 0 {
			cause = "Shipwreck"
		} else {
			cause = "Desertion"
		}
	}
	infamy := gs.infamyRow()
	if gs.ending != sailingCareer {
		infamy = overlayRow{text: infamy.text} // Leaves room for everyone you sailed with.
	}
	rows := []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%s   ·   SEED %d", c.Profile.Background, gs.seed)},
		{kind: rowCallout, height: 92, icon: gs.captainFace(), text: c.Captain, subtext: fmt.Sprintf("Captain (you)   ·   Age %d", gs.captainAge()), detail: fmt.Sprintf("Letters %d · Favors %d · %s", c.Deliveries, c.favors(), gs.surveyCoverage())},
		gs.fameCard(), infamy,
		{kind: rowKPI, kpis: []kpiCell{
			{label: "PURSE", value: fmt.Sprintf("%dg", gs.hold.Gold)},
			{label: "BANKED", value: fmt.Sprintf("%dg", gs.banked)},
			{label: "UNPAID WAGES", value: fmt.Sprintf("%dg", gs.stores.Arrears)},
			{label: "CHANGE AFTER DEBT", value: fmt.Sprintf("%+dg", gs.totalGold()-gs.stores.Arrears-gs.debt.Owed-gs.purse)},
		}},
	}
	for i, p := range gs.patents {
		if p.Granted != 0 {
			award := common.Flags[i].Name + " · Harbour Protector · " + economy.DateAt(p.Granted-1).Full()
			rows = append(rows, overlayRow{text: award})
		}
	}
	if gs.debt.Owed > 0 {
		rows = append(rows, overlayRow{text: fmt.Sprintf("Rescue debt · %dg left", gs.debt.Owed)})
	}
	crew := overlayRow{kind: rowCallout, height: 68, icon: anchorIcon, text: "You sailed without officers", subtext: fmt.Sprintf("%d hands", c.Hands)}
	if h := c.spokesman(); h != nil {
		crew.icon = portraitIcon + menuIcon(gs.face(h.Home+1))
		crew.text = fmt.Sprintf("Your crew · %s · %d hands", officerCount(len(c.Officers)), c.Hands)
		crew.subtext = fmt.Sprintf("%s, %s · %s", h.Name, h.yourPost(), c.trustLabel(h))
	}
	if len(c.PrizeCaptains) > 0 && len(c.Officers) == 0 {
		crew.text = "Your officers command other ships"
	}
	rows = append(rows, crew)
	if h := c.partner(); gs.ending == retiredCareer && h != nil {
		rows = append(rows, c.partnerEnding(h))
	}
	for pair := range slices.Chunk(c.PrizeCaptains, 2) {
		var lines []string
		for _, a := range pair {
			lines = append(lines, a.Officer.Name+" commands "+gs.prizeByID(a.ShipID).Name+".")
		}
		rows = append(rows, overlayRow{text: strings.Join(lines, " ")})
	}
	if c.Former.Hero.Name != "" {
		h := c.Former.Hero
		story := "Left to seek command"
		if c.Former.Ship != "" {
			story = "Took command of a merchant ship"
		}
		if c.Former.Met {
			story = "Met again at sea"
		}
		rows = append(rows, overlayRow{text: fmt.Sprintf("%s · %s · %s", h.Name, story, c.trustLabel(&h))})
	}
	if gs.sloopClaimed() {
		rows = append(rows, overlayRow{text: c.Away.Name + " claimed the sloop over unpaid wages"})
	} else if gs.fleet.following() && gs.fleet.Mission == escortMission {
		rows = append(rows, overlayRow{text: c.Away.Name + " · Escorting the flagship"})
	} else if gs.fleet.following() {
		rows = append(rows, overlayRow{text: c.Away.Name + " · Following the flagship"})
	} else if c.Away.Name != "" {
		state := "bound for"
		if gs.fleet.waiting() {
			state = "waiting at"
		}
		rows = append(rows, overlayRow{text: fmt.Sprintf("%s · Sloop %s %s", c.Away.Name, state, gs.towns.GetByID(gs.fleet.target()).GetName())})
	}
	actions := []overlayAction{{label: "Log (G)", style: btnInfo, do: func() { logItem().exec(gs) }}, {label: "Deeds (D)", style: btnInfo, do: func() { deedsItem().exec(gs) }}}
	if gs.ending == sailingCareer {
		if v := gs.ownLastVoyage(); v.Kind != "" {
			rows = append(rows, overlayRow{text: gs.lastVoyageStatus(v)})
		}
		reason := gs.retirementReason()
		detail := reason
		if reason == "" {
			detail = "You could come ashore for good at " + gs.adjacentDockTown().GetName() + ". See how you’d be remembered before you decide."
		}
		if o := gs.standingOffer(); gs.lastDay() != 0 {
			detail = gs.lastYearLine()
			if o.Kind != noOffer {
				rows = append(rows, overlayRow{text: gs.offerLine(o)})
			}
		} else if o.Kind != noOffer {
			detail = gs.offerLine(o)
		}
		rows = append(rows, overlayRow{text: detail})
		actions = append(actions, overlayAction{label: "Back (Esc)", style: btnGhost, do: func() { ViewType = world.ViewTypeVoyage }}, overlayAction{label: "Come ashore (Y)", style: btnInfo, disabled: reason != "", disabledReason: reason, do: gs.considerAshore})
	} else {
		rows = append(rows, overlayRow{text: "Create a new captain on this chart or try a new seed. Your last save is untouched."})
		if gs.ending == lostCareer {
			actions = append(actions, overlayAction{label: "Back (Esc)", style: btnGhost, do: func() { ViewType = gs.lossView() }})
		}
		if gs.ending == retiredCareer {
			actions = append(actions, overlayAction{label: "Read again (R)", style: btnInfo, do: gs.readEnding})
		}
		actions = append(actions, overlayAction{label: "Same seed (S)", style: btnPrimary, do: func() { gs.nextCareer(true) }}, overlayAction{label: "New seed (N)", style: btnInfo, do: func() { gs.nextCareer(false) }})
	}
	rows = append(rows, overlayRow{buttons: actions})
	return overlayScreen{title: title, subtitle: cause, rows: rows}
}
