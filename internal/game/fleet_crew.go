package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/gfx"
)

// Fit hands can row across. Sick and wounded hands still occupy berths
// on the flagship, and hands away on a mission stay off both decks.
type deckCrew struct {
	fit, watch, maxFit, keep int
}

func (c deckCrew) spare() int { return max(0, c.fit-c.watch) }
func (c deckCrew) need() int  { return max(0, min(c.watch, c.maxFit)-c.fit) }

func (h *fleetHold) originalFit(gs *GameState) int {
	if h.prize == nil {
		return gs.company.readyHands()
	}
	return h.prize.Hands
}

// Only the new complements of owned escorts need saving. Everyone else
// stays aboard the flagship, so no order can create a new hand.
func (f cargoFleet) planCrew(s *scene) bool {
	for id, n := range s.Crew {
		h := f.get(id)
		if h == nil || h.prize == nil || n < h.keep || n > h.maxFit {
			return false
		}
		f[0].fit += h.fit - n
		h.fit = n
	}
	if s.TakeHull {
		f[0].keep = 2
	}
	return f[0].fit >= f[0].keep && f[0].fit <= f[0].maxFit
}

func (s *scene) putHands(h *fleetHold, n int) {
	if h.prize == nil {
		return
	}
	if n == h.prize.Hands {
		delete(s.Crew, h.id)
		return
	}
	if s.Crew == nil {
		s.Crew = make(map[string]int)
	}
	s.Crew[h.id] = n
}

func (gs *GameState) crewRow(a, b *fleetHold) lootRow {
	s := &gs.scene
	total := a.fit + b.fit
	detail := fmt.Sprintf("A full watch needs %d on the left and %d on the right.", a.watch, b.watch)
	if l, r := a.originalFit(gs), b.originalFit(gs); a.fit != l || b.fit != r {
		detail = fmt.Sprintf("%s  %d → %d    ·    %s  %d → %d", truncateText(a.name, 88, gfx.FaceSmall()), l, a.fit, truncateText(b.name, 88, gfx.FaceSmall()), r, b.fit)
	}
	return lootRow{name: "Crew", crew: true, detail: detail,
		total: total, taken: b.fit, min: max(b.keep, total-a.maxFit), limit: min(b.maxFit, total-a.keep),
		set: func(n int) { s.putHands(a, total-n); s.putHands(b, n) }}
}

func (f cargoFleet) spareHands() int {
	n := 0
	for _, h := range f {
		n += h.spare()
	}
	return n
}

// A single order gathers the spare hands across the fleet. Every donor
// keeps a full watch. Start with escorts so the flagship keeps its gunners.
func (s *scene) fillWatch(f cargoFleet, to *fleetHold) {
	need := to.need()
	for i := len(f) - 1; i >= 0 && need > 0; i-- {
		h := f[i]
		n := min(need, h.spare())
		if n > 0 {
			s.putHands(h, h.fit-n)
			need -= n
		}
	}
	s.putHands(to, to.fit+to.need()-need)
}

// Give each crewed ship the same fraction of its sailing watch when
// short-handed. If there are enough hands, leave any excess where it was.
func (s *scene) balanceWatches(f cargoFleet) {
	assigned := make([]int, len(f))
	available := 0
	for i, h := range f {
		if h.fit == 0 {
			continue
		}
		assigned[i] = max(1, h.keep)
		available += h.fit - assigned[i]
	}
	for available > 0 {
		best := -1
		for i, h := range f {
			if assigned[i] == 0 || assigned[i] >= min(h.watch, h.maxFit) {
				continue
			}
			if best < 0 || assigned[i]*f[best].watch < assigned[best]*h.watch {
				best = i
			}
		}
		if best < 0 {
			break
		}
		assigned[best]++
		available--
	}
	for i, h := range f {
		extra := min(available, h.spare())
		s.putHands(h, assigned[i]+extra)
		available -= extra
	}
}

func (gs *GameState) spareFor(p *prizeShip) (int, string) {
	if reason := gs.alongsideReason(p); reason != "" {
		return 0, reason
	}
	if p.Hands >= p.watch() {
		return 0, "She already has a full watch."
	}
	n := min(p.watch()-p.Hands, gs.nearbyHolds().spareHands())
	if n == 0 {
		return 0, "No hands to spare. Try balancing the crew."
	}
	return n, ""
}

// Shortcuts after a capture open the same review as All ships. The newly
// acquired ship stays selected and the captain can still cancel.
func (gs *GameState) previewSpare() {
	p := gs.shownShip()
	if p == nil {
		return
	}
	if _, why := gs.spareFor(p); why != "" {
		gs.ships.said = why
		return
	}
	gs.openAllShips()
	f := gs.nearbyHolds()
	gs.scene.fillWatch(f, f.get(p.ID))
}

func (gs *GameState) previewBalance() {
	f := gs.nearbyHolds()
	if len(f) < 2 {
		gs.ships.said = "Meet another ship to move hands."
		return
	}
	gs.openAllShips()
	gs.scene.balanceWatches(f)
}

// The quick move belongs to the two decks on screen. It never borrows
// hands from an unseen third ship.
func spareMove(from, to *fleetHold) (*fleetHold, *fleetHold, int) {
	if from.spare() == 0 {
		from, to = to, from
	}
	return from, to, min(from.spare(), to.need())
}

func (gs *GameState) spareButton(from, to *fleetHold, n, rows int) button {
	name := func(h *fleetHold) string {
		if h.name == "Your flagship" {
			return "your flagship"
		}
		return truncateText(h.name, 110, gfx.FaceMedium())
	}
	label := fmt.Sprintf("Move %s from %s to %s", handCount(n), name(from), name(to))
	return button{rect: image.Rect(119, 694, 529, 742), label: label, enabled: true, style: btnInfo, action: func() {
		gs.scene.putHands(from, from.fit-n)
		gs.scene.putHands(to, to.fit+n)
		gs.selectTransfer(rows-1, rows)
	}}
}
