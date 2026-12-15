package main

import "fmt"

// Vouched remains the once-per-officer limit. Voyages saved before
// promises can have a spent guarantee with no outstanding obligation.
type payPromise struct {
	Captain int
	State   promiseState
}

type promiseState uint8

const (
	noPromise promiseState = iota
	promised
	respected
	resented
)

func (h *officer) validPromise(c *shipCompany) bool {
	p := h.Promise
	if p.State == noPromise {
		return p.Captain == 0
	}
	if !h.Vouched || p.State > resented || p.Captain == h.Home+1 {
		return false
	}
	if p.Captain == c.Command.ID {
		return true
	}
	if p.State == promised {
		return false
	}
	for _, e := range c.Memorial {
		if e.Post == "Captain" && e.Home+1 == p.Captain {
			return true
		}
	}
	return false
}

func (p payPromise) betrayed(id int) bool {
	return p.Captain == id && p.State == resented
}

func (p payPromise) morale(id int) int {
	if p.Captain == id {
		switch p.State {
		case respected:
			return 2
		case resented:
			return -2
		}
	}
	return 0
}

// Officers can change posts, take a sloop or leave the company before
// payday. Their word still counts, even when their own wages stop.
func (gs *GameState) resolvePromises(outcome promiseState) bool {
	resolved := false
	c := &gs.company
	resolve := func(h *officer) {
		if h.Promise.State != promised {
			return
		}
		resolved = true
		h.Promise.State = outcome
		var msg string
		switch outcome {
		case respected:
			msg = h.Name + " respects you · Payday promise kept"
		case resented:
			msg = h.Name + " resents you · Payday promise broken"
		default:
			h.Promise = payPromise{}
			msg = h.Name + " released from the late captain’s promise"
		}
		gs.record(logEntry{Event: logEvent(msg)})
		gs.setNotice(msg)
	}
	for i := 0; i <= len(c.Companions); i++ {
		resolve(c.hero(i))
	}
	resolve(&c.Away)
	resolve(&c.Former.Hero)
	return resolved
}

func (gs *GameState) promiseDetail(h *officer) string {
	if h.Promise.State == promised {
		day, due := gs.payday()
		return fmt.Sprintf("I gave my word · Pay %dg on day %d, including arrears.", due, day)
	}
	switch h.Promise.morale(gs.company.Command.ID) {
	case 2:
		return "You kept your promise · Respect · +2 pay morale as first officer"
	case -2:
		return "You let me down · Resentment · −2 pay morale as first officer"
	}
	return gs.company.trustDetail(h)
}
