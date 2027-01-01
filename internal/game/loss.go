package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/world"
)

// The old save stays intact until the captain takes a new ship.
type lossPlan struct {
	cause                         string
	months, cost                  int
	flag                          string // Whose court tried you.
	court, wreck, pending, bought bool
}

func (gs *GameState) battleLoss(r battleReport) lossPlan {
	switch {
	case r.Loss == "":
		return lossPlan{cause: "Sunk by " + r.Captain, months: 8, wreck: true}
	case r.Pirate:
		return lossPlan{cause: "Marooned by " + r.Captain, months: 6}
	case r.Law, gs.standing(r.Flag).Score <= hostileScore:
		return lossPlan{cause: "Taken by the " + r.Flag + " court", months: 12, court: true, flag: r.Flag}
	case gs.banked < 25:
		return lossPlan{cause: "Held by " + r.Captain + " · No ransom", months: 6}
	default:
		return lossPlan{cause: "Ransomed by " + r.Captain, months: 4, cost: min(60, gs.banked/5)}
	}
}

func (gs *GameState) toggleFine() {
	l := &gs.loss
	if ViewType != world.ViewTypeLoss || !l.court || l.pending || gs.banked < 40 {
		return
	}
	if l.cost == 0 {
		l.cost, l.months = max(40, gs.banked/4), 3
	} else {
		l.cost, l.months = 0, 12
	}
}

func (gs *GameState) rescueScreen() overlayScreen {
	l := gs.loss
	if l.pending {
		return overlayScreen{title: "Time ashore", subtitle: l.cause, rows: []overlayRow{{text: gs.clock.Date().Full()}}}
	}
	left := gs.banked - l.cost
	rows := []overlayRow{{kind: rowCallout, icon: gs.captainFace(), text: l.cause, subtext: fmt.Sprintf("%d months ashore · %dg paid from savings · %dg left", l.months, l.cost, left)},
		{text: fmt.Sprintf("Lost with the ship · %dg aboard, %d goods and all fittings. Surviving officers stay.", gs.hold.Gold, gs.hold.Cargo.Total())}}
	if l.wreck {
		rows = append(rows, overlayRow{text: "Chart (M) marks your wreck. Furl alongside and press Enter to salvage cargo."})
	}
	if l.court {
		label := fmt.Sprintf("Pay %dg for release in 3 months (F)", max(40, gs.banked/4))
		if l.cost > 0 {
			label = "Serve 12 months instead (F)"
		}
		rows = append(rows, overlayRow{buttons: []overlayAction{{label: label, disabled: gs.banked < 40, disabledReason: "Need 40g ashore.", do: gs.toggleFine}}})
	}
	rows = append(rows, overlayRow{kind: rowCallout, text: fmt.Sprintf("Worn sloop · 60%% hull, eight hands, food, %d rounds and 20g", ship.RoundsPerCrate), subtext: fmt.Sprintf("Debt rises to %dg. A quarter of sales and prizes repays it.", min(120, gs.debt.Owed+60)), buttons: []overlayAction{{label: "Take sloop (Enter)", style: btnPrimary, do: func() { gs.acceptRescue(false) }}}},
		overlayRow{kind: rowCallout, text: fmt.Sprintf("New sloop · Full hull, eight hands, food and %d rounds", ship.RoundsPerCrate), subtext: "Pay 40g from savings. No new debt or pocket money.", buttons: []overlayAction{{label: "Buy 40g (B)", disabled: left < 40, disabledReason: "Need 40g after release.", do: func() { gs.acceptRescue(true) }}}})
	rows = append(rows, overlayRow{buttons: gs.lossActions()})
	return overlayScreen{title: "Another command", subtitle: "You · Captain " + gs.company.Captain, rows: rows}
}

func (gs *GameState) acceptRescue(buy bool) {
	l := &gs.loss
	if ViewType != world.ViewTypeLoss || l.months == 0 || gs.captainLost || l.pending || buy && gs.banked-l.cost < 40 {
		return
	}
	l.pending, l.bought = true, buy
	if l.wreck {
		gs.leaveWreck()
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s · Lost %d goods · %d months ashore", l.cause, gs.hold.Cargo.Total(), l.months))})
	gs.banked -= l.cost
	if buy {
		gs.banked -= 40
	}
	gs.hold.Cargo = economy.NewCargoHold(gs.economyCfg.CargoCapacity)
	gs.forgetLostCosts()
	lost := gs.hold.Gold
	gs.hold.Gold = 0
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Ship lost · %dg paid ashore", l.cost)), Gold: -lost})
	gs.coasting = coastingRun{}
	gs.freightReceipt = ""
	gs.job, gs.post.Peak, gs.markedLead = courierJob{}, 0, tavern.Rumor{}
	gs.trip, gs.rest = expedition{}, rest{}
	gs.dropCutter()
	gs.leaveHunter()
	if l.court {
		gs.serveSentence(l.flag)
	}
	gs.clearCourse()
	// Nobody can choose treatment during a skip. The rescuers tend open wounds.
	tend := func(p *character) {
		if p.TreatBy != 0 {
			p.TreatBy, p.Mortal = 0, false
			p.Health = min(p.maxHealth(), p.Health+boardingInjury)
		}
	}
	tend(&gs.company.Profile)
	for i := range gs.company.Officers {
		tend(&gs.company.Officers[i].Profile)
	}
	gs.passMonths(l.months, l.cause)
}

func (gs *GameState) finishRescue() {
	port := gs.moorAfterLoss()
	if port == nil {
		// Wait for traffic to leave a berth before issuing a hull or charging debt.
		gs.months.remaining = 1
		return
	}
	gs.progress.Fame.Lost = true
	l := gs.loss
	gs.loss = lossPlan{}
	gs.ending, gs.foundered = sailingCareer, false
	gs.flagship = ship.New(ship.Sloop)
	gs.flagName = ""
	gs.outfitGuns()
	c := &gs.company
	c.Hands, c.Wounded, c.Sick, c.MissedMeal, c.Capstan = 8+c.SloopHands+c.prizeHands, 0, 0, false, false
	c.Experience /= 2
	c.LastFought = ""
	gs.stores = upkeep{Food: 1, Morale: 75, Arrears: gs.stores.Arrears, Reserve: gs.stores.Reserve}
	paid := 0
	if !l.bought {
		gs.flagship.H = 60
		paid = gs.creditGold(20)
		gs.debt.Owed = min(120, gs.debt.Owed+60)
	}

	if gs.boatAway() {
		// With the flagship gone, the trading boat stays in port with
		// whatever she was carrying when the captain went overboard.
		p := gs.prizeByID(gs.crossing.Boat)
		p.Order, p.Route, p.Progress, p.Waited = berthed, nil, 0, 0
		gs.crossing = nil
	}
	gs.moorConsorts(port.GetID())
	if f := &gs.fleet; f.following() {
		f.Position, f.ReturnPort = gs.player.GetPos(), port.GetID()
		f.Route, f.AtSea, f.Progress, f.Blocked = nil, false, 0, 0
	}
	gs.openDock(port)
	gs.refreshActionBar()
	msg := fmt.Sprintf("Worn sloop · %dg rescue debt", gs.debt.Owed)
	if l.bought {
		msg = "New sloop · 40g from savings"
	}
	gs.record(logEntry{Event: logEvent(msg), Gold: paid})
	gs.setNotice(msg)
	gs.autosave()
}
