package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/people"
)

// An ending is a title and three short paragraphs: who you were, how you live
// now, and what you still think about. Renown picks the title and the opening.
// Everything else is read from the voyage, so every line is about something
// that happened.
type ending struct {
	title string
	lines []string
}

// lifeStory holds the facts an ending may state, and nothing else.
type lifeStory struct {
	Port  string
	Ship  string // Empty until you command a ship with a name.
	Years int
	Heir  bool // You took over the ship, so her earlier letters and sales aren't yours.

	Tier     int     // 0 to 3, from the renown titles.
	Callings []track // The best known first. Empty without a deed on any track.
	Wanted   bool

	Deed           string // What people tell, finishing “how you ”.
	Letters, Ports int    // Letters delivered and ports sold in.

	Wealth int // Everything you own in gold, less what you owe.

	Mate     string // The officer who thinks most of you.
	MateMood mateMood
	Partner  string
	Friend   string // A captain outside the crew.
	FriendBy bond
	Enemy    string
	Robbed   bool // You took the enemy's cargo.

	Offer offer // The place ashore that comes with stopping here.

	Last     lastVoyage
	LastGone bool
	Dead     string
	DeadYear int
}

type mateMood int

const (
	noMate mateMood = iota
	warmMate
	civilMate
	bitterMate
	partnerAshore
	partnerAtSea
)

type bond int

const (
	goodTerms bond = iota
	savedShip
	sparedCargo
)

const wantedInfamy = 40 // Where people ashore start to call you wanted.

// Titles by renown, then by track in the order of the track constants.
var endingTitles = [4][hunting + 1]string{
	{"The One Who Went to Sea", "The Letter Carrier", "A Small-Time Pirate", "One Letter of Marque", "The Wreck Finder", "The One Who Stood Up to Pirates"},
	{"A Captain Worth Knowing", "The Merchant Captain", "The Captain Under Black Sails", "The Licensed Captain", "The Chartmaker", "The Pirate Catcher"},
	{"The Name on the Quay", "The Name on Every Ledger", "The Sail They Feared", "The Governor’s Right Hand", "The One Who Knew the Reefs", "The Harbour’s Shield"},
	{"The Captain in the Songs", "The Great Merchant", "The Terror of the Lanes", "The Privateer in the Songs", "The Last Chart", "The End of the Hook"},
}

var wantedTitles = [4]string{"", "", "A Quiet Street in a Friendly Port", "Name Known in Every Port"}

// Each opening has a second version for a captain with a price on their name.
var endingOpenings = [4][2]string{
	{"You came ashore at %s and hardly anyone looked up. You found you didn’t mind.",
		"You came ashore at %s with your hat pulled low. Few people knew your name, and some of those had written it down."},
	{"When you came ashore at %s, somebody on the quay called you Captain. They still do.",
		"They called you Captain when you came ashore at %s, and then they locked up the silver."},
	{"At %s they stopped work to watch you walk up from the boat. Nobody had to ask who you were.",
		"At %s the talk stopped when you walked up from the boat. You still sit facing the door."},
	{"They were already singing about you when you came ashore at %s. The song gets your age wrong and the wind right.",
		"They were already singing about you when you came ashore at %s. In some harbours they’d arrest the fiddler."},
}

var callingNames = [...]string{"", "trader", "pirate", "privateer", "explorer", "pirate hunter"}

func (s lifeStory) title() string {
	if s.Wanted && wantedTitles[s.Tier] != "" {
		return wantedTitles[s.Tier]
	}
	if s.Tier == 1 && s.Ship != "" {
		return "Captain of the " + s.Ship
	}
	if len(s.Callings) > 0 {
		return endingTitles[s.Tier][s.Callings[0]]
	}
	if s.Tier == 0 && s.Letters > 0 {
		return endingTitles[0][trade]
	}
	return endingTitles[s.Tier][friendship]
}

func (s lifeStory) opening() string {
	i := 0
	if s.Wanted {
		i = 1
	}
	return fmt.Sprintf(endingOpenings[s.Tier][i], s.Port)
}

func (s lifeStory) work() string {
	span := counted(s.Years, "year")
	if s.Years == 0 {
		span = "less than a year"
	}
	years := "You were at sea for " + span + "."
	if s.Heir {
		years = "You were captain for " + span + "."
	}
	if len(s.Callings) > 0 {
		lived := callingNames[s.Callings[0]]
		if len(s.Callings) > 1 {
			lived += " and " + callingNames[s.Callings[1]]
		}
		years = strings.TrimSuffix(years, ".") + ", as " + withArticle(lived) + "."
	}
	switch {
	case s.Deed != "":
		years += " People still tell how you " + s.Deed + "."
	case s.Letters > 0 && s.Ports > 1:
		years += fmt.Sprintf(" You delivered %s and sold cargo in %d ports.", counted(s.Letters, "letter"), s.Ports)
	case s.Letters > 0:
		years += " You delivered " + counted(s.Letters, "letter") + "."
	case s.Ports > 1:
		years += fmt.Sprintf(" You sold cargo in %d ports.", s.Ports)
	}
	return years
}

func (s lifeStory) house() string {
	switch {
	case s.Offer.Kind == rivalOffer:
		return "You took the cottage next door to " + s.Offer.From + "."
	case s.Wealth < 0:
		return "You came home owing money, and you’re working it off on the quay."
	case s.Wealth < 100:
		return "You have a room above the chandler’s, with a window on the harbour."
	case s.Wealth < 500:
		return "You bought a small house near the yard, close enough to hear the bell."
	case s.Wealth < 1500:
		return "You bought the house with the blue door and the long view of the bay."
	}
	return "You built the big house on the hill. Ships steer by its lamp."
}

func (s lifeStory) table() string {
	switch s.MateMood {
	case partnerAshore:
		return s.Partner + " lives there with you, and has never once let you win an argument about the weather."
	case partnerAtSea:
		return s.Partner + " still sails, and comes home to you between voyages."
	case warmMate:
		return s.Mate + " comes to supper on Sundays and still calls you Captain."
	case civilMate:
		return "Once you were ashore, " + s.Mate + " signed on with another ship, and writes when there’s something to say."
	case bitterMate:
		return "The day you came ashore, " + s.Mate + " walked away without a word, and hasn’t sent one since."
	}
	return "You had no officers left to see you off, so you carried your own sea chest."
}

// company is who you know from outside the crew. Whoever made you an offer
// stands alone, because a rival who did is also your enemy. Otherwise it's a
// friend and an enemy, when there are any.
func (s lifeStory) company() string {
	switch {
	case s.Offer.Kind == postOffer:
		return fmt.Sprintf("The %s gave you the harbourmaster’s desk at %s. Young captains come in for their papers, and you tell them to get upwind.", s.Offer.From, s.Port)
	case s.Offer.Kind == yardOffer:
		return fmt.Sprintf("You and %s run the yard at %s together. You argue about keels, and the ships come out well.", s.Offer.From, s.Port)
	case s.Offer.Kind == rivalOffer:
		return s.Offer.From + " has never apologised and neither have you. You eat together most nights."
	}
	return strings.TrimSpace(s.friend() + " " + s.enemy())
}

func (s lifeStory) friend() string {
	switch {
	case s.Friend != "" && s.FriendBy == savedShip:
		return s.Friend + ", whose ship you saved, sends a cask every new year."
	case s.Friend != "" && s.FriendBy == sparedCargo:
		return s.Friend + ", who kept a cargo because of you, salutes your window on the way in."
	case s.Friend != "":
		return s.Friend + " salutes your window on the way in."
	}
	return ""
}

func (s lifeStory) enemy() string {
	switch {
	case s.Enemy != "" && s.Robbed:
		return s.Enemy + " still tells people what you stole, and the cargo gets bigger every year."
	case s.Enemy != "":
		return s.Enemy + " hasn’t forgiven you, and crosses the street to show it."
	}
	return ""
}

func (s lifeStory) lastLine() string {
	v := s.Last
	switch {
	case v.Done != 0 && v.Kind == lastStory:
		return "Your last voyage was for " + firstName(v.Name) + ". You set out to " + v.errand() + ", you did it, and then you came home."
	case v.Done != 0 && v.Kind == lastWreck:
		return "On your last voyage you went back to the ship you lost, and said goodbye to her properly."
	case v.Done != 0 && v.Kind == lastPirate:
		return "Your last voyage was after " + v.Name + ". You won, and then you stopped."
	case v.Done != 0:
		return "On your last voyage the " + v.Name + " made you Harbour Protector. The paper hangs by your door."
	case s.LastGone:
		return "You meant to " + v.errand() + " before you stopped, but it was never to be."
	case v.Kind != "":
		return "You meant to " + v.errand() + " before you stopped. Some evenings you still take out the chart."
	case s.Dead != "":
		return fmt.Sprintf("%s died of a wound in %d. You still set a place.", s.Dead, s.DeadYear)
	}
	return "On clear mornings you walk down to see who’s come in."
}

func (s lifeStory) ending() ending {
	join := func(parts ...string) string {
		return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " ")
	}
	return ending{title: s.title(), lines: []string{
		join(s.opening(), s.work()),
		join(s.house(), s.table()),
		join(s.company(), s.lastLine()),
	}}
}

func withArticle(s string) string {
	if strings.ContainsRune("aeiou", rune(s[0])) {
		return "an " + s
	}
	return "a " + s
}

// lifeStory collects the facts for a captain who comes ashore here.
func (gs *GameState) lifeStory() lifeStory {
	c := &gs.company
	s := lifeStory{
		Ship: gs.flagName, Years: careerYears(gs.clock.CurrentTick()),
		Tier: titleTier(gs.renown()), Callings: gs.callings(), Wanted: gs.notoriety >= wantedInfamy,
		Deed: gs.talkedOf(), Letters: c.Deliveries, Ports: len(gs.progress.SalePorts),
		Wealth: gs.totalGold() - gs.stores.Arrears - gs.debt.Owed,
		Last:   gs.ownLastVoyage(),
	}
	s.LastGone = gs.lastVoyageGone(s.Last)
	if c.Command.ID != 0 {
		s.Heir, s.Letters, s.Ports = true, 0, 0
		for _, e := range c.Memorial {
			if e.Post == "Captain" { // In order, so the last one is whoever you followed.
				s.Years = careerYears(gs.clock.CurrentTick() - e.Tick)
			}
		}
	}
	if port := gs.adjacentDockTown(); port != nil {
		s.Port, s.Offer = port.GetName(), gs.offerHere()
	}
	gs.tellOfMate(&s)
	gs.tellOfStrangers(&s)
	// The newest grief, whoever they were to you.
	if n := len(c.Memorial); n > 0 {
		e := c.Memorial[n-1]
		s.Dead, s.DeadYear = e.Name, careerDate(e.Tick).Year
	}
	return s
}

// callings is the best track, and the next one too if it comes within a fifth.
func (gs *GameState) callings() []track {
	best := gs.calling()
	if best == friendship {
		return nil
	}
	out := []track{best}
	next, most := friendship, 0
	for t := trade; t <= hunting; t++ {
		if n := gs.renownIn(t); t != best && n > most {
			next, most = t, n
		}
	}
	if most*5 >= gs.renownIn(best)*4 {
		out = append(out, next)
	}
	return out
}

// talkedOf is your best deed. The last voyage has a line of its own.
func (gs *GameState) talkedOf() string {
	var best feat
	for _, f := range gs.feats() {
		if f.Kind != lastAim && f.Renown >= best.Renown {
			best = f
		}
	}
	return best.told()
}

func (gs *GameState) tellOfMate(s *lifeStory) {
	c := &gs.company
	id := c.Command.ID
	if p := c.partner(); p != nil {
		s.Partner, s.MateMood = p.Name, partnerAshore
		if p == &c.Former.Hero {
			s.MateMood = partnerAtSea
		}
		return
	}
	mood := func(h *officer) int {
		if h.Promise.betrayed(id) {
			return -people.MostRegard
		}
		return c.regard(h)
	}
	var best *officer
	for _, h := range c.people() {
		if h != &c.Former.Hero && (best == nil || mood(h) > mood(best)) {
			best = h
		}
	}
	switch {
	case best == nil:
		return
	case mood(best) >= loyalAt:
		s.MateMood = warmMate
	case mood(best) >= 0:
		s.MateMood = civilMate
	default:
		s.MateMood = bitterMate
	}
	s.Mate = best.Name
}

// tellOfStrangers picks the captains outside the crew who feel most strongly.
func (gs *GameState) tellOfStrangers(s *lifeStory) {
	var friend, enemy people.Person
	for _, p := range gs.company.book.People {
		if p.Dead || strings.HasPrefix(p.ID, "officer-") {
			continue
		}
		if p.Friend() && p.Regard > friend.Regard {
			friend = *p
		}
		if p.Enemy() && p.Regard < enemy.Regard {
			enemy = *p
		}
	}
	s.Friend, s.Enemy, s.Robbed = friend.Name, enemy.Name, enemy.Injury.What == people.Seized
	switch {
	case friend.Rescued != 0:
		s.FriendBy = savedShip
	case friend.Released != 0:
		s.FriendBy = sparedCargo
	}
}

func (gs *GameState) endingMoment(port string) string {
	return gs.sceneMoment(fmt.Sprintf("%s   ·   Age %d   ·   %s", port, gs.captainAge(), gs.title()))
}
