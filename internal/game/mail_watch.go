package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
)

// The navigator's plan for a letter that pays less while we sail short.
// It names every ship that needs hands even if we can only fill one.
type watchPlan struct {
	short  []string
	lost   int            // Guard pay we give up by sailing as we are.
	crew   map[string]int // New complements by ship. The flagship keeps the rest.
	filled []string       // In the same order as short.
	from   string         // The only ship lending hands, if there's just one.
	moved  int
	fee    int
	days   int
	delay  string // What a departing ship gives up by lending her hands.
}

// Fill the flagship first because her watch earns the first fee, then the
// escort who needs the fewest hands. Ships staying at the quay lend hands
// before anyone who sails with us. A ship bound for a buyer hasn't cast off
// yet, so she can strip her own watch too. She comes last since it slows her.
// Price the result with the usual letter rules on a copy, so the offer and
// the signature always agree.
func (gs *GameState) planMailWatch(p *prizeShip, m fleetMeeting) (plan watchPlan) {
	if m.letter.legacy || !guardShip(gs.flagship) {
		return
	}
	f := gs.nearbyHolds()
	targets, most := cargoFleet{f[0]}, 1
	if m.letter.accepted && m.letter.guard < 2 {
		most = m.letter.guard // This letter no longer pays for an escort.
	} else if gs.hasGuardEscort(nil) {
		most = 2
	} else {
		var escort *fleetHold
		for _, h := range f[1:] {
			if h.prize.Order == withYou && h.vessel.G > 40 && (escort == nil || h.watch-h.fit < escort.watch-escort.fit) {
				escort = h
			}
		}
		if escort != nil {
			targets, most = append(targets, escort), 2
		}
	}
	targets = slices.DeleteFunc(targets, func(h *fleetHold) bool { return h.fit >= h.watch })
	plan.lost = (most - gs.mailGuard()) * guardFee(m.letter)
	if len(targets) == 0 || plan.lost <= 0 {
		return
	}
	name := func(h *fleetHold) string {
		if h.prize == nil {
			return gs.flagshipLabel()
		}
		return h.name
	}
	for i, h := range targets {
		need := fmt.Sprint(h.watch - h.fit)
		if i == 0 {
			need = strings.Replace(countHands(h.watch-h.fit), " ", " more ", 1)
		}
		plan.short = append(plan.short, name(h)+" needs "+need)
	}

	// Ships at the quay can lend everyone. The one on screen goes first.
	const sailing = 2 // Keeps her own full watch.
	lends := func(h *fleetHold) int {
		switch {
		case h.prize == p && p.Order == berthed:
			return 0
		case h.prize != nil && h.prize.Order == berthed:
			return 1
		case h.prize != nil && h.prize.Order == toPort:
			return 3
		}
		return sailing
	}
	donors := slices.Clone(f)
	slices.SortStableFunc(donors, func(a, b *fleetHold) int { return lends(a) - lends(b) })
	lent := map[string]int{}
	for _, to := range targets {
		need, start := to.watch-to.fit, make([]int, len(donors))
		for i, h := range donors {
			start[i] = h.fit
			spare := h.spare()
			if lends(h) != sailing {
				spare = h.fit - h.keep
			}
			n := min(need, spare)
			if h != to && n > 0 {
				h.fit -= n
				need -= n
			}
		}
		if need > 0 || to.watch > to.maxFit {
			for i, h := range donors {
				h.fit = start[i]
			}
			break
		}
		for i, h := range donors {
			if n := start[i] - h.fit; n > 0 {
				lent[name(h)] += n
				plan.moved += n
			}
		}
		to.fit = to.watch
		plan.filled = append(plan.filled, name(to))
	}
	if plan.moved == 0 {
		return
	}
	for ship := range lent {
		if len(lent) == 1 {
			plan.from = ship
		}
	}
	crew := map[string]int{}
	for _, h := range f[1:] {
		crew[h.id] = h.fit
	}
	after := *gs
	after.prizes = slices.Clone(gs.prizes)
	for i, q := range gs.prizes {
		c := *q
		after.prizes[i] = &c
	}
	after.crewShips(crew)
	q := after.prizeByID(p.ID)
	if next, ok := after.letterTo(q, m.letter.destination); ok && next.fee > m.fee {
		plan.crew, plan.fee, plan.days = crew, next.fee, next.passage.Days
		for i, h := range gs.prizes {
			if was, now := gs.passageDays(h), after.passageDays(after.prizes[i]); h.Order == toPort && crew[h.ID] < h.Hands && was > 0 && now > was {
				plan.delay += fmt.Sprintf(" %s’s passage would take %d days, not %d.", h.Name, now, was)
			}
		}
	}
	return
}

func (gs *GameState) crewShips(crew map[string]int) {
	for _, p := range gs.prizes {
		if n, ok := crew[p.ID]; ok {
			p.Hands = n
		}
	}
	gs.countPrizeHands()
}

// Name the short ships, then say what the move is worth. Long ship names
// give up the arrival first so the order below never covers the words. A
// departing ship's delay is never dropped. It moves below the ships instead.
func (w watchPlan) advice(fee, days int, dest string) (words, below string) {
	say := func(arrival string) string {
		words := "“" + strings.Join(w.short, " and ") + " to keep watch"
		if w.crew == nil {
			return words + fmt.Sprintf(", so we lose %dg in guard pay. No ship here can spare enough hands.%s”", w.lost, arrival)
		}
		from := "our ships here"
		if w.from != "" {
			from = w.from
		}
		if len(w.filled) < len(w.short) {
			from += " to " + w.filled[0]
		}
		return words + fmt.Sprintf(". Move %s from %s and the letter pays %dg instead of %dg.%s”", countHands(w.moved), from, w.fee, fee, arrival)
	}
	arrival := fmt.Sprintf(" We could reach %s in %s.", dest, economy.CountDays(days))
	if w.crew != nil && w.days < days {
		arrival = fmt.Sprintf(" We’d reach %s in %d days, not %d.", dest, w.days, days)
	}
	for _, more := range []string{w.delay + arrival, w.delay} {
		if words = say(more); len(wrapTextPixels(words, fleetOfferWidth, gfx.FaceBody())) <= 4 {
			return words, ""
		}
	}
	return say(""), strings.TrimSpace(w.delay)
}

func (w watchPlan) order() string {
	if len(w.filled) == 2 {
		return fmt.Sprintf("Fill both watches for %dg (3)", w.fee)
	}
	return fmt.Sprintf("Fill the watch for %dg (3)", w.fee)
}

// One order fills the watches. Sailing stays a separate order, so the
// captain sees the hands cross and the new fee before signing.
func (gs *GameState) fillMailWatch() {
	p := gs.shownShip()
	if p == nil || gs.ships.departure == "" {
		return
	}
	m, ok := gs.quayLetter(p)
	if !ok {
		return
	}
	w := gs.planMailWatch(p, m)
	if w.crew == nil {
		return
	}
	leaving := p.Hands - w.crew[p.ID]
	gs.crewShips(w.crew)
	v := &gs.ships
	v.said, v.boats, v.mailTo = "", nil, m.letter.destination
	watch := "has a full watch"
	if len(w.filled) > 1 {
		watch = "have full watches"
	}
	v.moved = strings.Join(w.filled, " and ") + " now " + watch + "."
	if p.Hands == 0 && leaving > 0 {
		v.moved += " Nobody is left aboard " + p.Name + "."
	} else if leaving > 0 {
		v.moved += fmt.Sprintf(" %s has %s left.", p.Name, countHands(p.Hands))
	}
	if gs.settings.ReducedMotion {
		return
	}
	for i := range leaving {
		v.boats = append(v.boats, longboat{at: -boatGap * float64(i)})
	}
}
