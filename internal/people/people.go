// Package people keeps one record for each person who has a reason to remember
// the captain. The record follows them from post to post and ship to ship.
package people

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Officers use OfficerID and ordinary captains are numbered by the book. Any
// other ID belongs to a principal, such as a governor, and never changes.
const (
	officerPrefix  = "officer-"
	strangerPrefix = "person-"
)

// OfficerID follows an officer's permanent home number, in any post or ship.
func OfficerID(home int) string { return officerPrefix + strconv.Itoa(home) }

// Both ends of regard, and where a person becomes a friend or an enemy.
const (
	MostRegard = 100
	FriendAt   = 20
	EnemyAt    = -20
)

// maxPeople bounds the book. Past it, the stranger with the weakest feelings
// forgets you first.
const maxPeople = 60

type Calling string

const (
	Officer  Calling = "officer"
	Captain  Calling = "captain"
	Governor Calling = "governor"
)

// Event is what a person remembers.
type Event string

const (
	MissedPay Event = "missed pay"
	Seized    Event = "seized"    // You took their cargo or ship.
	BrokePay  Event = "broke pay" // They gave the crew their word and you broke it.

	Favour   Event = "favour"
	Ambition Event = "ambition"
	Tended   Event = "tended"
	Released Event = "released"
	Rescued  Event = "rescued"

	Met Event = "met"
)

// severity decides which injury a person holds on to.
var severity = map[Event]int{MissedPay: 1, MissedEscort: 1, DroppedBounty: 1, Seized: 2, BrokePay: 3, BrokeWord: 3}

var kindnesses = []Event{Favour, Ambition, Tended, Released, Rescued, Escorted, Proved, Repaid}

// Memory dates count from one, so zero means it never happened.
type Memory struct {
	What Event
	Tick int
	Ship string `json:",omitempty"`
	Port string `json:",omitempty"`
	Who  string `json:",omitempty"` // Another captain it concerns.
	// Which of the ship's voyages it was, where that matters.
	Shipment int `json:",omitempty"`
}

// Person holds one regard value and at most three memories: the worst injury,
// the last kindness and the last meeting.
type Person struct {
	ID, Name string
	Born     int     `json:",omitempty"` // The year, when anybody knows it.
	Flag     string  `json:",omitempty"`
	Calling  Calling `json:",omitempty"`
	Home     string  `json:",omitempty"` // Port ID.
	Ship     string  `json:",omitempty"` // The ship they command. Empty in an office, ashore or in your crew.
	Dead     bool    `json:",omitempty"`
	Regard   int     // For the captain now in command, from −100 to 100.
	Injury   Memory  `json:",omitzero"`
	Kindness Memory  `json:",omitzero"`
	Meeting  Memory  `json:",omitzero"`
	// Some favours come once a year and others depend on these dates, so they
	// outlast the memory. They count from one too.
	Rescued  int `json:",omitempty"`
	Released int `json:",omitempty"`
	Helped   int `json:",omitempty"` // When they last helped you.
	// Your word to them, and when a principal without a ship takes another.
	Promise Promise `json:",omitzero"`
	Due     int     `json:",omitempty"`
}

func (p Person) Friend() bool { return p.Regard >= FriendAt }
func (p Person) Enemy() bool  { return p.Regard <= EnemyAt }

// Stranger is anyone but an officer or a principal. The book lets them go once
// they have no ship.
func (p Person) Stranger() bool { return strings.HasPrefix(p.ID, strangerPrefix) }

// Feel changes the one regard value and leaves no memory.
func (p *Person) Feel(delta int) {
	p.Regard = max(-MostRegard, min(MostRegard, p.Regard+delta))
}

// Hurt keeps the worst injury. An equal one replaces the older.
func (p *Person) Hurt(m Memory, delta int) {
	p.Feel(delta)
	if severity[m.What] >= severity[p.Injury.What] {
		p.Injury = m
	}
}

// Please remembers the latest kindness.
func (p *Person) Please(m Memory, delta int) {
	p.Feel(delta)
	p.Kindness = m
	if m.What == Repaid || m.What == Rescued && p.Betrayed() {
		p.Injury = Memory{}
	}
	switch m.What {
	case Rescued:
		p.Rescued = m.Tick
	case Released:
		p.Released = m.Tick
	}
}

// Latest is what they speak of first. It is empty when nothing has happened.
func (p Person) Latest() Memory {
	if p.Injury.Tick >= p.Kindness.Tick {
		return p.Injury
	}
	return p.Kindness
}

// Forget starts again with a new captain. Their own life carries on.
func (p *Person) Forget() {
	*p = Person{ID: p.ID, Name: p.Name, Born: p.Born, Flag: p.Flag, Calling: p.Calling, Home: p.Home, Ship: p.Ship, Dead: p.Dead, Due: p.Due}
}

// Book holds every record in the order they were met. Pointers to a Person stay
// good while the person is in the book.
type Book struct {
	Last   int `json:",omitempty"` // The last stranger's number. Never reused.
	People []*Person
}

func (b *Book) Clone() *Book {
	if b == nil {
		return nil
	}
	c := &Book{Last: b.Last, People: make([]*Person, len(b.People))}
	for i, p := range b.People {
		if p != nil {
			q := *p
			c.People[i] = &q
		}
	}
	return c
}

// ByID returns nil for somebody the book has never met.
func (b *Book) ByID(id string) *Person {
	for _, p := range b.People {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Aboard finds the captain of a ship. The name must match, so that whoever
// replaces them inherits neither friends nor grudges.
func (b *Book) Aboard(ship, name string) *Person {
	for _, p := range b.People {
		if ship != "" && p.Ship == ship && p.Name == name {
			return p
		}
	}
	return nil
}

// Add opens a record and returns it. An empty ID makes a numbered stranger. An
// ID already in the book returns the record it has, so nobody is ever copied.
func (b *Book) Add(p Person) *Person {
	if p.ID == "" {
		b.Last++
		p.ID = strangerPrefix + strconv.Itoa(b.Last)
	}
	if old := b.ByID(p.ID); old != nil {
		return old
	}
	ship := p.Ship
	p.Ship = ""
	if len(b.People) >= maxPeople {
		b.forgetFaintest()
	}
	b.People = append(b.People, &p)
	b.Command(&p, ship)
	return &p
}

func (b *Book) forgetFaintest() {
	var faintest *Person
	for _, p := range b.People {
		if p.Stranger() && (faintest == nil || abs(p.Regard) < abs(faintest.Regard)) {
			faintest = p
		}
	}
	if faintest != nil {
		b.Drop(faintest)
	}
}

func abs(n int) int { return max(n, -n) }

// Command gives somebody a ship. Whoever had her before goes ashore.
func (b *Book) Command(p *Person, ship string) {
	for _, old := range slices.Clone(b.People) {
		if ship != "" && old != p && old.Ship == ship {
			b.Leave(old)
		}
	}
	if p.Promise.Ship != ship {
		p.Promise = Promise{}
	}
	if ship != "" {
		p.Due = 0
	}
	p.Ship = ship
}

// Leave puts a captain ashore. A stranger without a ship is never met again.
func (b *Book) Leave(p *Person) {
	p.Ship, p.Promise = "", Promise{}
	if p.Stranger() {
		b.Drop(p)
	}
}

func (b *Book) Drop(p *Person) {
	b.People = slices.DeleteFunc(b.People, func(q *Person) bool { return p == q })
}

// NewCaptain starts everyone again except those the test keeps.
func (b *Book) NewCaptain(keep func(*Person) bool) {
	for _, p := range slices.Clone(b.People) {
		switch {
		case keep(p):
		case p.Stranger():
			b.Drop(p)
		default:
			p.Forget()
		}
	}
}

// Valid rejects copies, two captains on one ship and impossible values. The
// caller checks ports and ships against the voyage.
func (b *Book) Valid(tick int) bool {
	now := tick + 1
	memory := func(m Memory, kinds ...Event) bool {
		return m == (Memory{}) || slices.Contains(kinds, m.What) && m.Tick > 0 && m.Tick <= now
	}
	ids, ships := map[string]bool{}, map[string]bool{}
	for _, p := range b.People {
		if p == nil || p.ID == "" || ids[p.ID] || p.Ship != "" && (ships[p.Ship] || p.Dead) {
			return false
		}
		ids[p.ID], ships[p.Ship] = true, true
		if n, ok := strings.CutPrefix(p.ID, strangerPrefix); ok {
			if i, err := strconv.Atoi(n); err != nil || i < 1 || i > b.Last {
				return false
			}
		}
		if strings.TrimSpace(p.Name) == "" || strings.ContainsFunc(p.Name, unicode.IsControl) || p.Regard < -MostRegard || p.Regard > MostRegard {
			return false
		}
		if !memory(p.Injury, slices.Collect(maps.Keys(severity))...) || !memory(p.Kindness, kindnesses...) || !memory(p.Meeting, Met) {
			return false
		}
		if !p.Promise.valid(now) || p.Due < 0 || p.Due > 0 && (p.Ship != "" || p.Dead) {
			return false
		}
		for _, t := range []int{p.Rescued, p.Released, p.Helped} {
			if t < 0 || t > now {
				return false
			}
		}
	}
	return true
}
