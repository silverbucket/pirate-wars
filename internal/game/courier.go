package game

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/dock"
	"pirate-wars/internal/tavern"
)

type courierJob struct {
	lostGuard   int // Watches forfeited on this letter, for the arrival receipt.
	guard       int // Fewest qualifying ships since signing, including the flagship.
	destination string
	steps       int
	reward      int
	broker      int  // Home + 1 of the Quartermaster who found it, or zero for the harbourmaster's own.
	legacy      bool // Previously signed fixed-rate contracts retain their agreed terms.
	bonus       int  // Paid in full on delivery, whatever else you carry.
	accepted    bool
	due         int
}

// updateCourier runs once on arrival, never while drawing the dock.
func (gs *GameState) updateCourier() {
	gs.courierPaid, gs.guardPaid, gs.guardLoss = 0, 0, ""
	gs.shareResult = ""
	gs.contractResult = ""
	gs.offers = letterOffers{}
	if gs.job.accepted {
		if gs.job.destination != gs.dockTown.GetID() {
			return
		}
		defer gs.recognizeAmbition(gs.careerProgress())
		gs.checkMailGuard()
		if gs.job.lostGuard > 0 {
			gs.guardLoss = gs.job.guardLoss(gs.job.lostGuard)
		}
		pay := gs.letterPayout(gs.job)
		gs.courierPaid = gs.creditGold(pay)
		gs.guardPaid = max(0, gs.courierPaid-(pay-gs.guardPay(gs.job)))
		gs.happened(Deed{Kind: deliveredLetter, Actor: gs.player.GetID(), Port: gs.job.destination, Flag: gs.dockTown.GetFlag(), Amount: gs.courierPaid})
		if gs.job.broker != 0 && gs.job.broker == gs.company.Command.ID {
			gs.shareResult = fmt.Sprintf("Your %dg share as Quartermaster was deducted when you signed.", gs.company.Command.Share)
		} else if broker := gs.letterBroker(); broker != nil && gs.fulfill(broker, earnShare) {
			gs.shareResult = "For signing the letter · " + broker.Name + " earned a share · +1 XP · Regard +10"
		}
		if gs.job.due != 0 {
			gs.settleContract()
		}
		// A separately marked trade report still has a bid to compare on arrival.
		if gs.markedLead == gs.job.mark() {
			gs.markedLead = tavern.Rumor{}
		}
	}
	gs.job = courierJob{}
	gs.post.Peak = 0
	if gs.world == nil || gs.player == nil || gs.towns == nil {
		return
	}
	gs.previewRoutes(gs.dockTown.GetID())
	gs.selectOffer()
}

// The harbourmaster's short and long letters, then the Quartermaster's.
type letterOffers [3]courierJob

const (
	shortLetter = iota
	longLetter
	theirLetter
	firstVisit = 2 // Extra gold for carrying the long letter to a port you've never seen.
)

// previewRoutes looks for somewhere new to send you, never straight back to
// the port you just left unless there's nowhere else.
func (gs *GameState) previewRoutes(home string) {
	gs.offers = letterOffers{}
	routes := dock.ReachablePorts(gs.player.GetPos(), gs.world, gs.towns, home, len(gs.towns.GetTowns()))
	routes = slices.DeleteFunc(routes, func(r dock.Passage) bool { return gs.portClosed(r.Port) })
	last, newest := "", -1
	left := make(map[string]int)
	for _, r := range routes {
		id := r.Port.GetID()
		if tick, ok := gs.lastLeft(id); ok {
			left[id] = tick
			if tick > newest {
				last, newest = id, tick
			}
		}
	}
	onward := slices.DeleteFunc(slices.Clone(routes), func(r dock.Passage) bool { return r.Port.GetID() == last })
	if len(onward) == 0 {
		onward = routes
	}
	if len(onward) == 0 {
		return
	}
	gs.offers[shortLetter] = gs.newLetter(onward[0].Port.GetID(), onward[0].Steps, navigator)
	if onward = onward[1:]; len(onward) == 0 {
		return
	}
	// Ports you've never seen come first, nearest first. Then the longest away.
	far := slices.MinFunc(onward, func(a, b dock.Passage) int {
		at := func(r dock.Passage) int {
			if tick, ok := left[r.Port.GetID()]; ok {
				return tick
			}
			return -1
		}
		return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(a.Steps, b.Steps))
	})
	long := gs.newLetter(far.Port.GetID(), far.Steps, navigator)
	if _, seen := left[long.destination]; !seen && long.destination != "" {
		long.bonus = firstVisit
	}
	gs.offers[longLetter] = long
	for _, r := range onward {
		if r.Port != far.Port {
			gs.offers[theirLetter] = gs.newLetter(r.Port.GetID(), r.Steps, quartermaster)
			break
		}
	}
}

// lastLeft reads your own sightings. Careers from before them keep a log.
func (gs *GameState) lastLeft(port string) (int, bool) {
	if r, ok := gs.sightings[port]; ok {
		return r.Tick, true
	}
	for i := len(gs.history) - 1; i >= 0; i-- {
		if e := gs.history[i]; e.PortID == port && e.Tick < gs.clock.CurrentTick() {
			return e.Tick, true
		}
	}
	return 0, false
}

func (gs *GameState) selectOffer() {
	gs.job = gs.offers[shortLetter]
}

// otherLetters are the ones on the table besides the one in hand. The
// Quartermaster finds the third and keeps a share.
func (gs *GameState) otherLetters() []courierJob {
	if gs.job.accepted {
		return nil
	}
	var before, after []courierJob
	passed := false
	for i, j := range gs.offers {
		if j.destination == "" || j.reward <= 0 || i == theirLetter && gs.company.holder(quartermaster) == nil {
			continue
		}
		switch {
		case j.destination == gs.job.destination:
			passed = true
		case passed:
			after = append(after, j)
		default:
			before = append(before, j)
		}
	}
	return append(after, before...)
}

// refreshLetters follows the Quartermaster. Their letter goes with them.
func (gs *GameState) refreshLetters() {
	offer := &gs.offers[theirLetter]
	if gs.job.accepted || offer.destination == "" {
		return
	}
	theirs := gs.job.destination == offer.destination
	*offer = gs.newLetter(offer.destination, offer.steps, quartermaster)
	if !theirs {
		return
	}
	gs.job = *offer
	if gs.job.broker == 0 || gs.job.reward <= 0 {
		gs.selectOffer()
	}
	gs.estimateLetter()
}

func (gs *GameState) switchLetter() {
	if others := gs.otherLetters(); len(others) > 0 {
		gs.job = others[0]
		gs.estimateLetter()
	}
}

func (gs *GameState) newLetter(destination string, steps int, duty assignment) courierJob {
	h := gs.company.holder(quartermaster)
	if duty != quartermaster || h == nil {
		return gs.letterQuote(destination, steps, navigator, 0)
	}
	job := gs.letterQuote(destination, steps, duty, h.Share)
	job.broker = h.Home + 1
	return job
}

func (gs *GameState) letterBroker() *officer {
	if gs.job.broker == 0 {
		return nil
	}
	return gs.company.person(gs.job.broker)
}

func (gs *GameState) letterQuote(destination string, steps int, duty assignment, share int) courierJob {
	reward := gs.grossLetter(steps)
	if reward == 0 {
		return courierJob{}
	}
	if duty == quartermaster {
		reward -= share
	}
	return courierJob{destination: destination, steps: steps, reward: reward}
}

func (j courierJob) mark() tavern.Rumor {
	if j.legacy {
		return tavern.Rumor{TownID: j.destination, Text: fmt.Sprintf("Sealed letter. Dock to collect %d gold.", j.reward)}
	}
	return tavern.Rumor{TownID: j.destination, Text: "Sealed letter. Dock to collect payment."}
}

func (gs *GameState) takeLetter() {
	if !gs.job.accepted {
		if gs.job.destination == "" || gs.job.reward <= 0 {
			return
		}
		gross := gs.grossLetter(gs.job.steps)
		if gross < gs.job.reward {
			return
		}
		gs.offices.Origin = gs.dockTown.GetID()
		gs.job.guard = gs.mailGuard()
		gs.post = postAccount{Spent: postCapacity - gs.postPoints() + gross*pointsPerGold, Updated: gs.clock.CurrentTick(), Peak: gs.letterLoad()}
		duty := assignment("")
		if gs.job.broker != 0 {
			duty = quartermaster
		}
		gs.record(logEntry{Event: tookLetter, Duty: duty, Destination: gs.job.destination})
	}
	gs.dockFocus = dockPageMenu
	gs.job.accepted = true
	if gs.markedLead.TownID != gs.job.destination || (gs.markedLead.Summary == "" && gs.markedLead.Quote == "") {
		gs.markedLead = gs.job.mark()
	}
}

// Route planning belongs to entering the quay, never the draw loop.
// Visiting a shop or hiring hands can change the next estimate.
func (gs *GameState) estimateLetter() {
	gs.letterPassage = passageEstimate{}
	if gs.job.destination != "" && gs.wind != nil && gs.world != nil && gs.clock != nil {
		gs.letterPassage = gs.estimatePassage(gs.plannedRoute(gs.job.destination))
	}
}

func (gs *GameState) letterBudget() (string, string) {
	p := gs.letterPassage
	terms := "Each crate you carry cuts the pay by 1g, down to 1g."
	if gs.job.bonus > 0 {
		terms = fmt.Sprintf("That includes %dg for a first visit. Each crate cuts pay by 1g.", gs.job.bonus)
	}
	if h := gs.letterBroker(); h != nil && !gs.job.accepted {
		terms = fmt.Sprintf("After %s’s %dg share. Each crate cuts the pay by 1g.", firstName(h.Name), h.Share)
	}
	if gs.guardPay(gs.job) > 0 {
		terms = "Each crate cuts the letter fee by 1g."
		if gs.job.bonus > 0 {
			terms = fmt.Sprintf("That includes %dg for a first visit. Cargo cuts only the letter fee.", gs.job.bonus)
		}
		if h := gs.letterBroker(); h != nil && !gs.job.accepted {
			terms = fmt.Sprintf("That’s after %s’s %dg share. Cargo cuts only the letter fee.", firstName(h.Name), h.Share)
		}
		terms += " Keep watches full and guns above 40%."
	}
	if gs.job.legacy {
		terms = fmt.Sprintf("Pays %dg however much you carry.", gs.job.reward)
	}
	if !p.Valid {
		return fmt.Sprintf("At least %d tiles away. No time estimate.", gs.job.steps), terms
	}
	food := gs.rationCost(gs.rationsFor(p.Meals))
	net := gs.letterPayout(gs.job) - p.Wages - food
	result := fmt.Sprintf("you keep %dg", net)
	if net == 0 {
		result = "you break even"
	} else if net < 0 {
		result = fmt.Sprintf("you lose %dg", -net)
	}
	return fmt.Sprintf("%d tiles, %s. After %dg wages and %dg food, %s.", gs.job.steps, p.span(), p.Wages, food, result), terms
}

func (gs *GameState) courierRows() []overlayRow {
	var rows []overlayRow
	if gs.courierPaid > 0 {
		receipt := fmt.Sprintf("Harbourmaster paid %d gold. You and each posted officer earned 1 XP.", gs.courierPaid)
		if gs.contractResult != "" {
			receipt = gs.contractResult + ". You and each posted officer earned 1 XP."
		}
		height := 72
		if gs.shareResult != "" {
			height = 104
		}
		rows = append(rows, overlayRow{
			kind: rowCallout, height: height, icon: coinIcon, detail: gs.shareResult,
			text:        "Letter delivered",
			subtext:     receipt,
			badge:       fmt.Sprintf("+%dg", gs.courierPaid),
			badgeColor:  colorGood,
			badgeBg:     colorGoodBg,
			badgeEdge:   colorGoodEdge,
			accentColor: colorGood,
		})
	}
	if gs.job.destination == "" {
		if gs.postPoints() < pointsPerGold {
			rows = append(rows, overlayRow{kind: rowCallout, icon: letterIcon, text: gs.postNotice()})
		}
		return rows
	}
	port := gs.towns.GetByID(gs.job.destination)
	title := fmt.Sprintf("Deliver a letter to %s", port.GetName())
	heading, detail := gs.letterBudget()
	label := "Take letter (J)"
	badge := fmt.Sprintf("+%dg", gs.letterPayout(gs.job))
	badgeFg := colorGood
	badgeBg := colorGoodBg
	badgeEd := colorGoodEdge
	accent := colorGood

	if gs.job.accepted {
		if gs.job.due != 0 {
			detail = gs.contractLabel()
		}
		label = "Mark destination (J)"
		badge = fmt.Sprintf("Aboard · %dg", gs.letterPayout(gs.job))
		if gs.markedLead.TownID == gs.job.destination {
			badge += " · Marked"
		}
	}
	row := overlayRow{
		kind: rowCallout, height: 104, detail: heading,
		icon: letterIcon, text: title,
		subtext:     detail,
		badge:       badge,
		badgeColor:  badgeFg,
		badgeBg:     badgeBg,
		badgeEdge:   badgeEd,
		accentColor: accent,
	}
	if !gs.job.accepted || gs.markedLead.TownID != gs.job.destination {
		row.cardAction = gs.takeLetter
		row.buttons = []overlayAction{{label: label, style: btnSuccess, do: gs.takeLetter}}
	}
	if others := gs.otherLetters(); len(others) > 0 {
		var notes []string
		for _, j := range others {
			notes = append(notes, gs.letterNote(j))
		}
		return append(rows, row, overlayRow{kind: rowCallout, height: 44, text: "Or " + strings.Join(notes, ", "), buttons: []overlayAction{{label: "Other letter (O)", style: btnInfo, do: gs.switchLetter}}})
	}
	return append(rows, row)
}

func (gs *GameState) letterNote(j courierJob) string {
	note := fmt.Sprintf("%s for %dg", gs.towns.GetByID(j.destination).GetName(), gs.letterPayout(j))
	if h := gs.company.holder(quartermaster); j.broker != 0 && h != nil {
		note += fmt.Sprintf(" after %s’s %dg share", firstName(h.Name), h.Share)
	}
	return note
}
