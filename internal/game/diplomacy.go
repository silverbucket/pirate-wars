package game

import (
	"fmt"
	"math/rand/v2"

	"pirate-wars/internal/economy"
)

// Only the two opposing states on a front can issue letters against
// each other. Defensive partners never become additional targets.
func rivalFlag(flag string) string {
	switch flag {
	case "English":
		return "French"
	case "French":
		return "English"
	case "Dutch":
		return "Spanish"
	case "Spanish":
		return "Dutch"
	}
	return ""
}

type diplomacy struct {
	Channel, Passage front
	SpanishPartner   bool // England's partner changes only under a signed Channel treaty.
}

type front struct {
	Since, Next int // Career months. Next is a review in war, a declaration in peace.
	Truce       bool
	// Evidence stays with the agreement until hostilities reopen.
	Proof, Relief, Mediated bool
	Roll                    string          `json:",omitempty"` // Receiving port while the prisoner list is aboard.
	Envoy                   bool            `json:",omitempty"` // Delivered before the first talks.
	Broken                  bool            `json:",omitempty"` // The governors refuse a second pledge in this war.
	Receipt                 blockadeAccount `json:",omitzero"`  // Still awaiting the captain's signature.
	Witness                 blockadeAccount `json:",omitzero"`  // The merchant has signed, the player decides whether to send it.
	Exhibit                 blockadeAccount `json:",omitzero"`  // The most recent case accepted at talks.
}

func (d *diplomacy) front(flag string) *front {
	switch flag {
	case "English", "French":
		return &d.Channel
	case "Dutch", "Spanish":
		return &d.Passage
	}
	return nil
}

func (d diplomacy) partner(flag string) string {
	english, french := "Dutch", "Spanish"
	if d.SpanishPartner {
		english, french = french, english
	}
	switch flag {
	case "English":
		return english
	case "French":
		return french
	case english:
		return "English"
	case french:
		return "French"
	}
	return ""
}

const (
	firstTalks   = 12
	season       = 6
	mobilisation = 2
)

func openingTreaties() diplomacy {
	// One war to join and one front at peace, with time to prepare.
	return diplomacy{Channel: front{Next: firstTalks}, Passage: front{Truce: true, Next: season + mobilisation}}
}

func (gs *GameState) restoreTreaties(d diplomacy) bool {
	m := gs.month()
	if d == (diplomacy{}) {
		// Old files encoded the phase and alliance entirely in the clock.
		// Honour both at load, extending the current term from this month.
		d.SpanishPartner = m/6%2 == 1
		for i, f := range []*front{&d.Channel, &d.Passage} {
			*f = front{Since: m, Next: m + firstTalks}
			if (m+i)%6 >= 4 {
				f.Truce, f.Next = true, m+season+mobilisation
			}
		}
	}
	for _, side := range []string{"English", "Spanish"} {
		f := d.front(side)
		if f.Since < 0 || f.Since > m || f.Next <= m || f.Broken && f.Mediated {
			return false
		}
		span := f.Next - f.Since
		if !gs.validAccount(f.Witness, &d, f) || f.Witness.Port != "" && (f.Truce || f.Witness.Master == "") ||
			!gs.validAccount(f.Receipt, &d, f) || !gs.validAccount(f.Exhibit, &d, f) ||
			f.Receipt.Port != "" && (f.Truce || !f.Receipt.Seized) ||
			f.Exhibit.Port != "" && !f.backed(f.Exhibit.side()) {
			return false
		}
		if (f.Roll != "" || f.Envoy) && (f.Truce || span != firstTalks) {
			return false
		}
		if f.Roll != "" {
			p := gs.towns.GetByID(f.Roll)
			if p == nil || d.front(p.GetFlag()) != f || f.Envoy || f.Mediated || f.Broken || gs.siegePending() && gs.siege.Port == f.Roll {
				return false
			}
		}
		if f.Truce {
			if span < season+mobilisation || span > 17 || (span-season-mobilisation)%3 != 0 {
				return false
			}
		} else if span < firstTalks || span > 36 || span%season != 0 || span > firstTalks && f.Next-m > season {
			return false
		}
	}
	gs.diplomacy = d
	return true
}

// WarState is a copy of the public treaty, safe for other voyage systems.
// Months count from the career start. Talks never guarantee a ceasefire.
// A declaration is public only during the two months of mobilisation.
type WarState struct {
	Rival, Partner            string
	AtWar                     bool
	Since, Talks, Declaration int
}

func (gs *GameState) WarState(flag string) WarState {
	f := gs.diplomacy.front(flag)
	if f == nil {
		return WarState{}
	}
	s := WarState{Rival: rivalFlag(flag), Partner: gs.diplomacy.partner(flag), Since: f.Since, AtWar: !f.Truce}
	if s.AtWar {
		s.Talks = f.Next
	} else if gs.month() >= f.Next-mobilisation {
		s.Declaration = f.Next
	}
	return s
}

func (gs *GameState) warStatus(flag string) string {
	s := gs.WarState(flag)
	switch {
	case s.AtWar:
		return "Talks in " + monthStart(s.Talks).MonthYear()
	case s.Declaration != 0:
		return "War in " + monthStart(s.Declaration).MonthYear()
	case s.Rival != "":
		return "Truce since " + monthStart(s.Since).MonthYear()
	}
	return "Neutral league"
}

// An independent draw per front and start date keeps negotiations out of
// the sailing and trader streams. The opening dispute can last three years.
func (gs *GameState) review(flag string, f *front) string {
	m := gs.month()
	if f.Truce && m == f.Next-mobilisation {
		return fmt.Sprintf("%s and %s fleets mobilise. War starts in %s.", flag, rivalFlag(flag), monthStart(f.Next).MonthYear())
	}
	if m != f.Next {
		return ""
	}
	if f.Truce {
		*f = front{Since: m, Next: m + firstTalks}
		return flag + " and " + rivalFlag(flag) + " fleets are at war."
	}
	if f.Roll != "" {
		gs.clearRoll(f)
		gs.record(logEntry{Event: "Talks began before you delivered the prisoner list. The seal has expired."})
	}
	f.Envoy = false
	if f.Witness.Port != "" {
		if !f.backed(f.Witness.side()) {
			gs.record(logEntry{Event: logEvent(f.Witness.Master + "’s statement never reached the governors. The talks have begun.")})
		}
		f.Witness = blockadeAccount{}
	}
	if f.Receipt.Port != "" {
		if !f.backed(f.Receipt.side()) {
			gs.record(logEntry{Event: "You left the search receipt unsigned. The admiral can no longer use it at the peace talks."})
		}
		f.Receipt = blockadeAccount{}
	}
	rng := rand.New(rand.NewPCG(gs.seed, uint64(f.Since)*2+uint64(factionIndex(flag))))
	limit := 18 + season*rng.IntN(4)
	if flag == "English" && f.Since == 0 {
		limit = 36
	}
	if !f.Proof && !f.Relief && !f.Mediated && m-f.Since < limit {
		f.Next += season
		return fmt.Sprintf("The %s and %s are still at war. They’ll meet again in %s.", flag, rivalFlag(flag), monthStart(f.Next).MonthYear())
	}
	f.Truce, f.Since, f.Next = true, m, m+season+mobilisation+3*rng.IntN(4)
	if flag == "English" {
		gs.diplomacy.SpanishPartner = !gs.diplomacy.SpanishPartner
		gs.record(logEntry{Event: logEvent("English patrols now protect " + gs.diplomacy.partner("English") + " ships. French patrols protect " + gs.diplomacy.partner("French") + " ships.")})
	}
	return flag + " and " + rivalFlag(flag) + " fleets sign a truce. " + f.settlement(flag)
}

func (gs *GameState) cancelTruceBounty() string {
	b := gs.bounty
	if b.Ship == "" || b.Won {
		return ""
	}
	flag := gs.towns.GetByID(b.Port).GetFlag()
	if gs.WarState(flag).AtWar {
		return ""
	}
	gs.bounty = bounty{}
	return flag
}

func (gs *GameState) treatyTick() {
	if missed := gs.missedRelief(); missed != "" {
		gs.record(logEntry{Event: logEvent(missed)})
	}
	active := gs.WarState(gs.commission).AtWar
	guarded := gs.navy != nil && gs.navy.Escort == gs.player.GetID() && gs.navyProtects(gs.navy.flag, gs.player.GetID())
	var news string
	involved := false
	for _, flag := range []string{"English", "Spanish"} {
		f := gs.diplomacy.front(flag)
		stake := f.Proof || f.Relief || f.Mediated || f.Roll != "" || f.Receipt.Port != "" || f.Witness.Port != ""
		if msg := gs.review(flag, f); msg != "" {
			gs.record(logEntry{Event: logEvent(msg)})
			if stake || !involved {
				news, involved = msg, stake
			}
		}
	}
	endChase := false
	msg := ""
	if guarded && !gs.navyProtects(gs.navy.flag, gs.player.GetID()) {
		msg = "The treaty ends your " + gs.navy.flag + " escort."
	}
	if flag := gs.commission; flag != "" && active != gs.WarState(flag).AtWar {
		if active {
			if n := gs.quarry(); n != nil && n.GetFlag() == gs.papers.Enemy {
				endChase = true
			}
			msg = "The truce suspends your " + flag + " letter."
			if gs.fleet.RaidIssuer == flag && gs.fleet.RaidShip == "" {
				msg += " Your sloop will pass traders by."
			}
		} else {
			msg = "War resumes. Your " + flag + " letter is active again."
		}
	}
	target := gs.bounty.Ship
	if flag := gs.cancelTruceBounty(); flag != "" {
		if msg != "" {
			msg += " "
		}
		msg += "The " + flag + " bounty has lapsed."
		endChase = endChase || target == gs.pursuit.ID
	}
	// A battle or an agreed surrender has already locked in its terms.
	if endChase && gs.pursuit.Mode == intercept && !gs.pursuit.Fighting && gs.pursuit.Waiting == 0 {
		gs.endPursuit("The truce ends your interception.")
	}
	if msg != "" {
		gs.record(logEntry{Event: logEvent(msg)})
		if gs.months.remaining == 0 {
			gs.interrupt(Stop{Reason: stopArrival, Level: stopPause, Text: msg, logged: true})
		}
	} else if news != "" && gs.months.remaining == 0 && (involved || gs.month()%economy.MonthsPerYear != 0) {
		// Leave birthday banners alone for distant talks. All news is in the log.
		gs.setNotice(news)
	}
}
