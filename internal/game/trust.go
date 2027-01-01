package game

import "pirate-wars/internal/people"

// Officers share the scale other captains use. Their wages alone can lift an
// officer by mostPayLift or cost the captain mostPayLoss. What you did for them
// personally counts on top.
const (
	loyalAt     = 30
	resentfulAt = -loyalAt
	patientAt   = 40 // Waits one more payday before keeping the sloop.
	talksAt     = people.FriendAt

	favourRegard   = 20
	ambitionRegard = 10
	careRegard     = 10
	paidRegard     = 10
	unpaidRegard   = 20
	buybackRegard  = 20
	brokenRegard   = -40 // The most an officer can feel once you break their word.

	mostPayLift = 30
	mostPayLoss = 50
)

// who finds the record an officer keeps in any post or ship.
func (c *shipCompany) who(h *officer) *people.Person {
	if c.book == nil {
		return nil
	}
	return c.book.ByID(people.OfficerID(h.Home))
}

// enlist opens an officer's record. Somebody who served before keeps theirs.
func (c *shipCompany) enlist(h *officer) *people.Person {
	p := c.book.Add(people.Person{ID: people.OfficerID(h.Home), Name: h.Name, Born: careerDate(0).Year - h.Profile.Age})
	p.Calling = people.Officer
	c.book.Leave(p)
	return p
}

func (c *shipCompany) regard(h *officer) int {
	if p := c.who(h); p != nil {
		return p.Regard
	}
	return 0
}

// kindRegard is what an officer owes one captain for help, whoever pays them.
func (h *officer) kindRegard(captain int) int {
	n := 0
	if h.FavorDone {
		n += favourRegard
	}
	if h.AmbitionDone {
		n += ambitionRegard
	}
	if h.CaredBy[captain] {
		n += careRegard
	}
	return n
}

// regardFor is how an officer would feel about another captain of this
// company. Only the care they took of the officer themselves differs.
func (c *shipCompany) regardFor(h *officer, captain int) int {
	return c.regard(h) + h.kindRegard(captain) - h.kindRegard(c.Command.ID)
}

func (gs *GameState) kindness(h *officer, what people.Event, regard int) {
	if p := gs.company.who(h); p != nil {
		p.Please(gs.memory(what), regard)
	}
}

// memory dates something from today.
func (gs *GameState) memory(what people.Event) people.Memory {
	return people.Memory{What: what, Tick: gs.clock.CurrentTick() + 1}
}

// rememberPay covers the officers aboard. Steady wages can't mend a broken
// promise.
func (gs *GameState) rememberPay(paid bool) {
	c := &gs.company
	for i := range c.Officers {
		h := c.hero(i)
		p := c.who(h)
		if p == nil {
			continue
		}
		kind := h.kindRegard(c.Command.ID)
		if paid {
			if most := kind + mostPayLift; p.Regard < most && !h.Promise.betrayed(c.Command.ID) {
				p.Feel(min(paidRegard, most-p.Regard))
			}
		} else if least := kind - mostPayLoss; p.Regard > least {
			p.Hurt(gs.memory(people.MissedPay), -min(unpaidRegard, p.Regard-least))
		}
	}
}

// trustMorale leaves a broken promise to payPromise, which counts it already.
func (c *shipCompany) trustMorale(h *officer) int {
	if h.Promise.betrayed(c.Command.ID) {
		return 0
	}
	switch regard := c.regard(h); {
	case regard >= loyalAt:
		return 2
	case regard <= resentfulAt:
		return -2
	}
	return 0
}

func (c *shipCompany) trustLabel(h *officer) string {
	if h.Promise.betrayed(c.Command.ID) {
		return "Betrayed"
	}
	switch c.trustMorale(h) {
	case 2:
		return "Loyal"
	case -2:
		return "Resentful"
	}
	if c.regard(h) < 0 {
		return "Wary"
	}
	if c.regard(h) > 0 {
		return "Friendly"
	}
	return "Neutral"
}

// trustReason is the strongest memory behind the word on the sheet.
func (c *shipCompany) trustReason(h *officer) string {
	id, regard := c.Command.ID, c.regard(h)
	pay := regard - h.kindRegard(id)
	switch {
	case h.Promise.betrayed(id):
		return "You broke your word to the hands."
	case pay < 0 && regard <= 0:
		return "They remember the missed pay."
	case h.AmbitionDone:
		return "You helped them get what they wanted."
	case h.CaredBy[id]:
		return "You tended their wounds."
	case h.FavorDone:
		return "You helped when they asked."
	case pay > 0:
		return "You pay on time."
	}
	return "Help them and pay on time to earn their trust."
}

// newCaptain hands the company's record to a successor. Officers keep what the
// company did for them, but a broken promise was the late captain's own.
// Everyone else starts again.
func (c *shipCompany) newCaptain(next *officer) {
	c.book.Drop(c.who(next)) // The captain now, and not somebody who judges one.
	mine := map[*people.Person]bool{}
	for _, h := range c.people() {
		p := c.who(h)
		if p == nil {
			continue
		}
		mine[p] = true
		if h.Promise.betrayed(c.Command.ID) {
			p.Regard, p.Injury = h.kindRegard(next.Home+1), people.Memory{}
		} else {
			p.Regard = min(people.MostRegard, c.regardFor(h, next.Home+1))
		}
	}
	c.book.NewCaptain(func(p *people.Person) bool { return mine[p] || p.Dead })
}

func (c *shipCompany) drowned(h *officer) bool {
	p := c.who(h)
	return p != nil && p.Dead
}
