package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

func (gs *GameState) fleetKey(key string) bool {
	planning := gs.canPlan()
	job := map[string]sloopMission{"1": tradeMission, "F": followMission, "E": escortMission, "X": surveyMission, "P": patrolMission, "A": raidMission}
	switch key {
	case "1", "F", "X", "E", "P", "A":
		if planning {
			gs.order.mission, gs.order.charting = job[key], true
		}
	case "N":
		gs.nextSloopCaptain()
	case "O":
		gs.planTrip()
	case "B":
		if gs.sloopClaimed() {
			gs.buyBackSloop()
		} else {
			gs.buySloop()
		}
	case "C":
		gs.recallSloop()
	case "R":
		gs.collectSloop()
	case "Escape":
		if !gs.order.charting {
			return false
		}
		gs.order.charting = false
	case "D", "Space", "Left", "Right", "Up", "Down":
		// Orders wait until the chart is open to show them.
		if planning && gs.order.charting {
			gs.chartOrder(key)
		}
	default:
		return false
	}
	return true
}

// canPlan needs a sloop at this quay with nowhere to be.
func (gs *GameState) canPlan() bool {
	return gs.fleet.Port != "" && gs.choosing() && len(gs.order.ports) > 0
}

func (gs *GameState) planTrip() { gs.order.charting = gs.canPlan() }

func (gs *GameState) chartOrder(key string) {
	o := &gs.order
	switch key {
	case "D":
		gs.dispatch()
	case "Space":
		o.hands = (o.hands + 1) % (sloopWatch + 1)
	case "Left", "Right":
		if n := len(o.ports); !o.mission.convoy() {
			step := 1
			if key == "Left" {
				step = n - 1
			}
			o.index = (o.index + step) % n
		}
	case "Up", "Down":
		if o.mission != tradeMission && o.mission != followMission {
			return
		}
		n := len(economy.AllGoods)
		step := 1
		if key == "Up" {
			step = n - 1
		}
		o.good = economy.AllGoods[(int(o.good)+step)%n]
	}
}

// sloopHere means the officer is close enough to step back aboard.
func (gs *GameState) sloopHere() bool {
	f := gs.fleet
	if f.following() {
		return len(f.Route) <= 1
	}
	return f.waiting() && gs.dockTown != nil && gs.dockTown.GetID() == f.target()
}

// quayCommand is the one thing to do about the sloop now. It keeps the same
// place on every page, whatever she is doing. The words beside it say what the
// button does, or why it can't.
func (gs *GameState) quayCommand() (overlayAction, string) {
	f := &gs.fleet
	h := gs.sloopCaptain()
	name := firstName(gs.company.Away.Name)
	act := func(label, reason string, do func()) overlayAction {
		return overlayAction{label: label, style: btnPrimary, disabled: reason != "", disabledReason: reason, do: do}
	}
	left := func(cost int) string { return fmt.Sprintf("You’ll have %d gold left.", gs.hold.Gold-cost) }
	switch {
	case gs.order.charting:
		reason := gs.dispatchReason()
		if reason != "" {
			return act("Send her out (D)", reason, gs.dispatch), reason
		}
		note := fmt.Sprintf("Miss %d paydays in a row and %s keeps the sloop.", sloopPatience(h.trust(gs.company.Command.ID)), firstName(h.Name))
		return act(fmt.Sprintf("Send %s for %dg (D)", firstName(h.Name), gs.orderCost()), "", gs.dispatch), note
	case gs.sloopClaimed():
		reason := gs.buybackReason()
		note := reason
		if note == "" {
			note = name + " comes back too, but trusts you 2 less."
		}
		return act(fmt.Sprintf("Buy her back for %dg (B)", buybackCost), reason, gs.buyBackSloop), note
	case f.Destination != "" && gs.sloopHere():
		reason := gs.rejoinReason()
		note := reason
		if note == "" {
			note = name + " takes their old post if nobody else has it."
		}
		return act("Bring "+name+" aboard (R)", reason, gs.collectSloop), note
	case f.Destination != "":
		cost := gs.company.sloopCostPerLeg()
		reason := gs.purchaseReason(cost)
		note := gs.recallDetail()
		if f.ReturnPort != "" {
			reason = "She has already been called back."
			if f.waiting() {
				reason = name + " is waiting at " + gs.towns.GetByID(f.target()).GetName() + "."
			}
		}
		if reason != "" {
			note = reason
		}
		return act(fmt.Sprintf("Call her here for %dg (C)", cost), reason, gs.recallSloop), note
	case f.Port == "":
		reason := gs.buyReason()
		label := "Buy the sloop (B)"
		if h != nil && gs.company.commandBlock(h) == "" {
			label = fmt.Sprintf("Buy her for %s, %dg (B)", firstName(h.Name), sloopCost)
		}
		note := reason
		if note == "" {
			note = left(sloopCost) + " You choose where she sails next."
		}
		return act(label, reason, gs.buySloop), note
	}
	reason := ""
	if f.Port != gs.dockTown.GetID() {
		reason = "She is moored at " + gs.towns.GetByID(f.Port).GetName() + "."
	} else if len(gs.order.ports) == 0 {
		reason = "She can’t reach another port."
	}
	note := reason
	if note == "" {
		note = "Leave without sending her and she waits here."
		if h != nil {
			note = "Leave without sending her and " + firstName(h.Name) + " sails with you."
		}
	}
	return act("Plan a trip (O)", reason, gs.planTrip), note
}

// recallDetail says what calling her back gives up.
func (gs *GameState) recallDetail() string {
	f := &gs.fleet
	switch {
	case f.following():
		return "Call her and she waits here, instead of following you."
	case f.Delivered:
		return "Her work is done. Call her and she sails here empty."
	case f.Mission == surveyMission:
		return "Call her back and you keep her maps, but her captain learns nothing."
	case f.Mission == patrolMission:
		return "Call her back and she gives up the patrol and its pay."
	case f.Mission == raidMission && f.Units == 0:
		return "Call her back and she comes home without a raid."
	}
	return "Call her back and she brings the goods here unsold."
}

// vacancyCost says what your own ship loses while this officer is away.
func (gs *GameState) vacancyCost(h *officer) string {
	switch h.Post {
	case "":
		return "They have no post, so your ship loses nothing."
	case navigator:
		return fmt.Sprintf("Nobody steers your routes, so you lose the %d%% speed they add.", gs.company.helmBonus(h))
	case gunner:
		return fmt.Sprintf("Nobody drills the guns, so you lose the %d%% loading speed they add.", h.drilled())
	case bosun:
		return "Nobody mends your hull at sea."
	case firstMate:
		return "Nobody leads your boarders or takes over if you fall."
	case quartermaster:
		return "Your wounded heal slowly and the crew loses heart faster."
	}
	return vacancy(h.Post) + "."
}

type noteTone uint8

const (
	plainTone noteTone = iota
	goodTone
	badTone
)

type noteLine struct {
	text string
	tone noteTone
}

type quayNote struct {
	title string
	lines []noteLine
}

// quayNotes sets what your ship loses beside what the sloop gains.
func (gs *GameState) quayNotes() (own, sloop quayNote) {
	c, f := &gs.company, &gs.fleet
	own.title = "Your ship"
	if f.Destination != "" {
		name := firstName(c.Away.Name)
		own = quayNote{"Your ship without " + name, []noteLine{{gs.vacancyCost(&c.Away), badTone}}}
		if c.Away.Post == "" {
			own.lines[0].tone = plainTone
		} else if h := c.holder(c.Away.Post); h != nil {
			own.lines[0] = noteLine{firstName(h.Name) + " has taken over as " + string(c.Away.Post) + ".", plainTone}
		}
		if n := c.SloopHands; n > 0 {
			own.lines = append(own.lines, noteLine{[...]string{1: "One of your deckhands is", 2: "Two of your deckhands are"}[n] + " on the sloop too.", plainTone})
		}
		return own, quayNote{"The sloop with " + name, gs.sloopNews()}
	}
	h := gs.sloopCaptain()
	if f.Port != "" && f.Port != gs.dockTown.GetID() {
		port := gs.towns.GetByID(f.Port)
		sloop = quayNote{"Your sloop", []noteLine{{"She is moored at " + port.GetName() + ". " + bearingTo(gs.player.GetPos(), port) + ".", plainTone}, {"Sail there to give her new orders.", plainTone}}}
		own.lines = []noteLine{{"Everybody is aboard.", plainTone}}
		return own, sloop
	}
	if h == nil {
		own.lines = []noteLine{{"The officer you choose leaves their post here empty on each trip, until you collect them.", plainTone}}
		sloop = quayNote{"Your sloop", []noteLine{{"She has no captain. Touch a face to compare your officers.", plainTone}}}
		if f.Port == "" {
			sloop = quayNote{"A sloop for sale", []noteLine{
				{fmt.Sprintf("She carries %d goods and works on her own while you sail elsewhere. A trip costs %dg to %dg.", sloopCapacity, passageCost-sloopWatch, passageCost), plainTone},
				{"She needs a captain. Touch a face to compare your officers.", goodTone},
			}}
		}
		return own, sloop
	}
	name := firstName(h.Name)
	own = quayNote{"Your ship without " + name, []noteLine{{gs.vacancyCost(h), badTone}}}
	if h.Post == "" {
		own.lines[0].tone = goodTone
	} else {
		own.lines = append(own.lines, noteLine{"This lasts until you collect them.", plainTone})
	}
	sloop.title = "The sloop with " + name
	gain := noteLine{h.gain(), goodTone}
	if h.trade() == noTrade {
		gain.tone = plainTone
	}
	sloop.lines = append(sloop.lines, gain)
	speed := fmt.Sprintf("Their experience adds %d%% speed.", c.helmBonus(h))
	if h.trade() == swift {
		speed = fmt.Sprintf("Their experience adds another %d%%.", c.helmBonus(h))
	}
	sloop.lines = append(sloop.lines, noteLine{speed, plainTone})
	if block := c.commandBlock(h); block != "" {
		sloop.lines = append(sloop.lines, noteLine{block, badTone})
	} else {
		sloop.lines = append(sloop.lines, noteLine{fmt.Sprintf("Miss %d paydays in a row and they keep her.", sloopPatience(h.trust(c.Command.ID))), badTone})
	}
	return own, sloop
}

// sloopNews reports on a sloop with orders, in the order a captain would ask.
func (gs *GameState) sloopNews() []noteLine {
	f, c := &gs.fleet, &gs.company
	name := firstName(c.Away.Name)
	var out []noteLine
	say := func(tone noteTone, format string, args ...any) {
		out = append(out, noteLine{fmt.Sprintf(format, args...), tone})
	}
	port := gs.towns.GetByID(f.target())
	cargo := fmt.Sprintf("%d %s", f.Units, f.Good)
	if gs.sloopClaimed() {
		say(badTone, "You missed %d paydays, so %s took the sloop.", f.MissedPay, name)
	}
	switch {
	case gs.sloopHere():
		say(goodTone, "She is alongside.")
	case f.following():
		say(plainTone, "She is %s behind you. Wait at sea with your sails furled and she catches up for free.", counted(len(f.Route), "tile"))
	case f.waiting():
		say(goodTone, "%s is waiting at %s. %s.", name, port.GetName(), bearingTo(gs.player.GetPos(), port))
	case len(f.Route) == 0:
		say(badTone, "%s is closed to your flag. Call her back, or make peace with the port.", port.GetName())
	default:
		say(plainTone, "She is %s from %s.", counted(len(f.Route), "tile"), port.GetName())
	}
	if f.Blocked > 0 {
		say(plainTone, "She is waiting for other ships to pass.")
	}
	switch f.Mission {
	case tradeMission:
		switch {
		case f.Delivered:
			say(goodTone, "She sold %s for %dg. You have the money.", cargo, f.Proceeds)
		case f.ReturnPort != "":
			say(plainTone, "She still has your %s.", cargo)
		default:
			say(plainTone, "She will sell %s there at the day’s price.", cargo)
		}
	case followMission:
		if f.Units > 0 {
			say(plainTone, "She has your %s.", cargo)
		}
	case escortMission:
		if f.following() {
			say(plainTone, "She warns you of squalls while she is within %d tiles.", escortRange)
		}
	case surveyMission:
		say(plainTone, "She has mapped %s.", counted(f.Mapped, "new square"))
	case patrolMission:
		if f.Delivered {
			say(goodTone, "She spotted %s and earned %dg.", counted(f.Sightings.count(), "ship"), f.Proceeds)
		} else {
			say(plainTone, "She has spotted %d of %d ships.", f.Sightings.count(), patrolLimit)
		}
	case raidMission:
		switch {
		case f.Units > 0 && f.Delivered:
			say(goodTone, "She took %s and sold them for %dg.", cargo, f.Proceeds)
		case f.Units > 0:
			say(goodTone, "She took %s from a merchant.", cargo)
		case f.RaidShip != "":
			say(badTone, "The merchant refused her. Your letter is used up.")
		case f.RaidIssuer == "":
			say(badTone, "The raid is off because your letter is gone.")
		case f.Delivered || f.ReturnPort != "":
			say(plainTone, "She found nobody to raid. You still have your letter.")
		default:
			say(plainTone, "She is looking for a %s merchant.", rivalFlag(f.RaidIssuer))
		}
	}
	if f.MissedPay > 0 && !gs.sloopClaimed() {
		say(badTone, "%s.", gs.sloopDeadline())
	}
	return out
}

// quayTalk is flavour. Everything that matters is said in the notes.
func (gs *GameState) quayTalk() string {
	c, f := &gs.company, &gs.fleet
	h := gs.sloopCaptain()
	switch {
	case gs.sloopClaimed():
		return "“She’s mine now. You know why.”"
	case f.Destination != "" && gs.sloopHere():
		return "“Permission to come aboard?”"
	case f.Destination != "" || f.Port != "" && f.Port != gs.dockTown.GetID():
		return ""
	case h == nil && len(c.Officers) == 0:
		return "“Nice boat. Who’s sailing her?”"
	case h == nil:
		return "“So. Which of us gets her?”"
	case c.commandBlock(h) != "" && h.Profile.TreatBy != 0:
		return "“I can barely stand, Captain.”"
	case c.commandBlock(h) != "":
		return "“You still owe me one, Captain.”"
	}
	return [...]string{
		noTrade:   "“Me? I’ve never even held the tiller.”",
		swift:     "“Give me a chart and stay out of my way.”",
		daring:    "“I know what frightens a merchant.”",
		stower:    "“You’d be amazed what fits under a sail.”",
		sharpEyed: "“I’ll see them before they see me.”",
		wellKnown: "“I know a deckhand who owes me a trip.”",
	}[h.trade()]
}

// sloopQuote compares selling the planned cargo here with sending it, after
// costs, at the prices this harbour last heard of. An old report has none.
func (gs *GameState) sloopQuote(dest *town.Town) (here, net int, seen string) {
	g, n := gs.order.good, gs.orderUnits()
	local := *gs.dockTown.Market()
	here = sloopSale(&local, gs.economyCfg, g, n)
	word, known := gs.news[gs.dockTown.GetID()][dest.GetID()]
	if !known || !slices.Contains(word.Goods(), g) || gs.newsAge(word) >= npc.StaleNews {
		return here, 0, ""
	}
	away := word.Market(gs.economyCfg)
	return here, sloopSale(&away, gs.economyCfg, g, n) - gs.orderCost(), strings.ToLower(gs.newsSpan(word))
}

type sloopJob struct {
	mission    sloopMission
	label, key string
	about      string
}

var sloopJobs = [...]sloopJob{
	{tradeMission, "Trade", "1", "She carries goods to a port, sells them and waits there for you."},
	{followMission, "Follow", "F", "She sails behind you with extra goods. Collect her in any port."},
	{escortMission, "Escort", "E", "She sails behind you and warns you of squalls."},
	{surveyMission, "Survey", "X", "She maps the water on the way to a port."},
	{patrolMission, "Patrol", "P", "She reports merchant ships on the way to a port, for pay."},
	{raidMission, "Raid", "A", "She takes goods from one enemy merchant and sells them at a port."},
}

func (gs *GameState) sloopJob() sloopJob {
	for _, j := range sloopJobs {
		if j.mission == gs.order.mission {
			return j
		}
	}
	return sloopJobs[0]
}

func (gs *GameState) sloopPortRow() overlayRow {
	route := gs.order.ports[gs.order.index]
	change := overlayAction{label: "Next port (→)", disabled: len(gs.order.ports) < 2, disabledReason: "She can’t reach another port.", do: func() { gs.fleetKey("Right") }}
	row := overlayRow{icon: compassIcon, text: fmt.Sprintf("To %s, %d tiles away", route.Port.GetName(), route.Steps), subtext: "Collect her there afterwards. Touch the chart to choose a port."}
	if gs.order.mission.convoy() {
		row.text, row.subtext = "Wherever you sail", "Collect her in port when she comes alongside."
		change.disabled, change.disabledReason = true, "She goes where you go."
	}
	row.buttons = []overlayAction{change}
	return row
}

func (gs *GameState) sloopReport() []overlayRow {
	if gs.sloopClaimed() {
		return gs.claimedReport()
	}
	rows := gs.missionReport()
	if gs.fleet.MissedPay > 0 {
		return append([]overlayRow{{text: gs.sloopDeadline()}}, rows...)
	}
	return rows
}

func (gs *GameState) missionReport() []overlayRow {
	f := gs.fleet
	if f.following() {
		return gs.followReport()
	}
	port := gs.towns.GetByID(f.target())
	status := gs.towns.GetByID(f.Port).GetName() + " → " + port.GetName()
	cost := gs.company.sloopCostPerLeg()
	expenses := cost
	if f.ReturnPort != "" {
		status = "Recalled to " + port.GetName()
		expenses += cost
	}
	rows := []overlayRow{{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(gs.company.Away.Home+1)), text: "Captain " + gs.company.Away.Name, subtext: status}, {text: fmt.Sprintf("%d company hands · %d hired · %dg per leg", gs.company.SloopHands, sloopWatch-gs.company.SloopHands, cost)}}
	if f.Mission == raidMission {
		rows = append(rows, gs.raidReport(expenses)...)
	} else if f.Mission == patrolMission {
		rows = append(rows, gs.patrolRow(expenses))
		if n := f.Sightings.count(); n > 0 {
			rows = append(rows, overlayRow{text: "Last seen · " + gs.shipName(f.Sightings[n-1])})
		}
	} else if f.Mission == escortMission {
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Escort recalled · Cost %dg", expenses), subtext: "Storm watch ended."})
	} else if f.Mission == followMission {
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Convoy · %d goods · Cost %dg", f.Units, expenses), subtext: "No longer following you. Unload when the officer rejoins."})
	} else if f.Mission == surveyMission {
		detail := "Mapping the passage · " + gs.surveyCoverage()
		switch {
		case f.Delivered && f.Mapped > 0:
			detail = "Survey complete. The sloop captain earned 1 XP."
		case f.Delivered:
			detail = "These waters were already charted, so no XP."
		case f.ReturnPort != "":
			detail = "Survey cut short. You keep the map but earn no XP."
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: bookIcon, text: fmt.Sprintf("Survey · %d new squares · Cost %dg", f.Mapped, expenses), subtext: detail})
	} else if f.Delivered {
		rows = append(rows, overlayRow{kind: rowCallout, icon: purseIcon, text: fmt.Sprintf("Sold %d %s for %dg", f.Units, f.Good, f.Proceeds), subtext: fmt.Sprintf("In your purse. The trip cost %dg, leaving %+dg before what you paid for the cargo.", expenses, f.Proceeds-expenses)})
	} else {
		detail := "The sloop sells on arrival, at that day’s price."
		if f.ReturnPort != "" {
			detail = "Sale cancelled. Unload when the officer rejoins."
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Carrying %d %s · Cost %dg", f.Units, f.Good, expenses), subtext: detail})
	}
	if f.waiting() {
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Waiting at " + port.GetName(), subtext: bearingTo(gs.player.GetPos(), port) + " · Rejoin at the shipwright (S, L, R)."})
	} else {
		progress := fmt.Sprintf("%d tiles left · Gold ring on the chart", len(f.Route))
		if f.Blocked > 0 {
			progress = fmt.Sprintf("Waiting for traffic · %d tiles left", len(f.Route))
		}
		if len(f.Route) == 0 {
			progress = "Port closed · Petition or recall"
		}
		rows = append(rows, overlayRow{text: progress})
	}
	return rows
}

func (gs *GameState) sloopWatchRow() overlayRow {
	n := gs.order.hands
	c := &gs.company
	ready := c.readyHands() - n
	detail := "Keep at least one ready hand aboard."
	if ready > 0 {
		speed := "at full speed"
		if penalty := c.watchPenalty(ready); penalty > 0 {
			speed = fmt.Sprintf("%d%% slower", penalty)
		}
		cook, food := c.holder(quartermaster), gs.rations()
		if cook == gs.sloopCaptain() {
			cook = nil
		}
		if gs.order.good == economy.GoodProvisions && (gs.order.mission == tradeMission || gs.order.mission == followMission) {
			food -= gs.orderUnits()
		}
		meals := gs.mealsWithCook(gs.galleyHands()-n, food, cook)
		detail = fmt.Sprintf("Your ship keeps %d ready hands, sails %s and has stores for %s.", ready, speed, economy.CountMonths(meals))
	}
	// Name the crew that Space picks next, so the button says what it does.
	next := (n + 1) % (sloopWatch + 1)
	crew := [...]string{"two hired deckhands", "one of your deckhands and one hired", "two of your deckhands"}[n]
	change := [...]string{"Hire two", "Send one", "Send two"}[next]
	offer := [...]string{"Hire two deckhands instead", "Send one of your own instead", "Send two of your own"}[next]
	return overlayRow{icon: wheelIcon, text: "Crew: " + crew, subtext: detail, detail: fmt.Sprintf("%s and the trip costs %dg.", offer, legCost(next, gs.sloopCaptain())), buttons: []overlayAction{{label: change + " (Space)", do: func() { gs.fleetKey("Space") }}}}
}

// sloopTaskRow says what the job involves. Trade and Follow carry cargo.
func (gs *GameState) sloopTaskRow() overlayRow {
	cargo := overlayAction{label: "Change cargo (↓)", do: func() { gs.fleetKey("Down") }}
	row := overlayRow{}
	if m := gs.order.mission; m != tradeMission && m != followMission {
		cargo.disabled, cargo.disabledReason = true, "Your goods stay aboard your own ship for this job."
		row.buttons = []overlayAction{cargo}
	}
	switch gs.order.mission {
	case raidMission:
		target, them := "rival", "the rival nation"
		if gs.papers.Enemy != "" {
			target, them = gs.papers.Enemy, "the "+gs.papers.Enemy
		}
		row.icon, row.text = shipIcon, fmt.Sprintf("Raid one %s merchant within %d tiles", target, raidRange)
		row.subtext = fmt.Sprintf("Crews of fewer than %d hands give in. Your letter is used up either way.", raidStrength(gs.order.hands, gs.sloopCaptain()))
		row.detail = fmt.Sprintf("If they hear of it, your standing with %s falls by 12.", them)
		return row
	case patrolMission:
		row.icon, row.text = bookIcon, fmt.Sprintf("Watch for merchants within %d tiles", gs.sloopCaptain().lookout())
		row.subtext = fmt.Sprintf("Earn %dg for each merchant ship, up to %dg.", sightingPay, sightingPay*patrolLimit)
		row.detail = "The sloop’s captain earns 1 XP for spotting three different ships."
		return row
	case surveyMission:
		row.icon, row.text = bookIcon, "Chart the water along the route"
		row.subtext = "The sloop’s captain earns 1 XP for mapping new waters."
		return row
	case escortMission:
		row.icon, row.text = shipIcon, fmt.Sprintf("Earlier squall warnings within %d tiles of the sloop", escortRange)
		row.subtext = "At full sail each gust costs 1 hull instead of 3. Half sail takes no damage."
		return row
	}
	g, n := gs.order.good, gs.orderUnits()
	row.icon, row.text, row.buttons = rumIcon+menuIcon(g), fmt.Sprintf("Cargo: %d of your %d %s", n, gs.hold.Cargo.Amount(g), g), []overlayAction{cargo}
	stolen := gs.orderMeetsCustoms() && gs.hold.Cargo.Stolen(g) > 0
	if stolen {
		row.detail = "Your stolen crates stay with you. Customs would take them there."
	}
	if n == 0 && !stolen {
		row.text = fmt.Sprintf("Cargo: no %s aboard", g)
	}
	if gs.losesBuyer(g, n) {
		row.detail = "Sending this cargo ends the tavern offer."
		if stolen {
			row.detail = "Your stolen crates stay, to avoid customs. This ends the tavern offer."
		}
	}
	if gs.order.mission == followMission {
		row.subtext = "Your goods stay on the sloop until you rejoin it in port."
		return row
	}
	port := gs.order.ports[gs.order.index].Port
	here, net, seen := gs.sloopQuote(port)
	detail := fmt.Sprintf("Sell here for %dg. ", here)
	switch {
	case seen == "":
		detail += "This harbour has no recent prices from " + port.GetName() + "."
	case net > here:
		detail += fmt.Sprintf("At prices seen %s, the sloop earns %dg after costs, %dg more.", seen, net, net-here)
	case net < here:
		detail += fmt.Sprintf("At prices seen %s, the sloop earns %dg after costs, %dg less.", seen, net, here-net)
	default:
		detail += fmt.Sprintf("At prices seen %s, the sloop earns the same after costs.", seen)
	}
	if n == 0 {
		detail = "Buy goods at the merchant or choose another cargo."
		if stolen {
			detail = "It’s all stolen, and customs work at " + port.GetName() + ". Choose another port."
		}
	}
	row.subtext = detail
	return row
}

func counted(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
