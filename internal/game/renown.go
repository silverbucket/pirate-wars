package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

// Renown is what people say you have done. It never goes down. Each deed keeps
// the renown it earned, so the total and the title are always worked out from
// the list. Nothing else stores them.

type track int

const (
	friendship track = iota // Duels, friends and rescues, open to every captain.
	trade
	piracy
	privateering
	exploration
	hunting
)

// featKind names a deed in saves. Never rename one.
type featKind string

const (
	fullHold       featKind = "full hold"
	relievedPort   featKind = "relieved port"
	pirateRun      featKind = "pirate waters"
	richVoyage     featKind = "rich voyage"
	prize          featKind = "prize"
	quietPrize     featKind = "quiet prize"
	biggerPrize    featKind = "bigger prize"
	guardedPrize   featKind = "guarded prize"
	letterPrize    featKind = "letter prize"
	paidCommission featKind = "commission"
	beatNavy       featKind = "navy"
	beatEnemy      featKind = "enemy captain"
	raisedWreck    featKind = "wreck"
	chartedCoast   featKind = "coast"
	foundTreasure  featKind = "landmark"
	chartedWaters  featKind = "waters"
	beatPirate     featKind = "pirate"
	freedShip      featKind = "freed ship"
	biggerPirate   featKind = "bigger pirate"
	knownPirate    featKind = "named pirate"
	brokeBlockade  featKind = "blockade"
	chartedSea     featKind = "whole chart"
	wonDuel        featKind = "duel"
	friendsStory   featKind = "story"
	madeAlly       featKind = "ally"
	savedCaptain   featKind = "saved"
	cameBack       featKind = "comeback"
	firstAim       featKind = "first aim"
	lastAim        featKind = "last voyage"
)

// featRule is one cell of the tables in docs/plan/05-career.md, section 3.4.
type featRule struct {
	track track
	base  int
	opens int    // A great deed counts from this much renown, once per career.
	told  string // What people say after “the captain who”. %s is who or where.
	aim   string // How to earn it. Empty until the game can offer it.
	once  bool
}

var featRules = map[featKind]featRule{
	fullHold:     {track: trade, base: 10, told: "sold a full hold at a good profit in %s", aim: "Fill most of your hold and sell it all in one port for a fifth more than it cost."},
	relievedPort: {track: trade, base: 20, told: "brought %s the supplies it was short of", aim: "Bring a besieged or blockaded port the supplies it needs."},
	pirateRun:    {track: trade, base: 25, told: "brought a loaded ship through pirate waters to %s", aim: "Sail a loaded ship through pirate waters and sell the cargo at a profit."},
	richVoyage:   {track: trade, base: 35, told: "made a fortune on one voyage to %s", aim: "Clear 150g on the cargo you sell in one port."},

	prize:        {track: piracy, base: 10, told: "took a prize from %s", aim: "Take cargo or a ship from a merchant."},
	quietPrize:   {track: piracy, base: 20, told: "took a prize from %s without firing a shot", aim: "Make a merchant give in without firing a shot."},
	biggerPrize:  {track: piracy, base: 25, told: "beat %s, who had the bigger ship", aim: "Take a merchant whose ship is bigger than yours."},
	guardedPrize: {track: piracy, base: 35, told: "robbed %s within reach of the navy", aim: "Take a merchant while a navy patrol guards them."},

	letterPrize:    {track: privateering, base: 10, told: "brought in a prize for the %s", aim: "Take a prize under a letter of marque and bring the proof home."},
	paidCommission: {track: privateering, base: 20, told: "collected the bounty on %s", aim: "Win a bounty from the Port Office and collect it."},
	beatNavy:       {track: privateering, base: 25, told: "beat %s", aim: "Beat a navy ship from a nation that is your enemy."},
	beatEnemy:      {track: privateering, base: 35, told: "beat %s", aim: ""},

	raisedWreck:   {track: exploration, base: 10, told: "raised the strongbox from the wreck off %s", aim: "Ask in a tavern about a wreck and raise its strongbox."},
	chartedCoast:  {track: exploration, base: 20, told: "charted the coast at %s", aim: "Follow a wreck’s papers to a lighthouse and chart the coast."},
	foundTreasure: {track: exploration, base: 25, told: "dug up the treasure near %s", aim: "Follow a lighthouse clue to buried treasure."},
	chartedWaters: {track: exploration, base: 35, told: "charted half of %s", aim: "Chart half of home waters, the trade lanes or pirate waters."},

	beatPirate:   {track: hunting, base: 10, told: "beat the pirate %s", aim: "Beat a pirate in battle."},
	freedShip:    {track: hunting, base: 20, told: "saved %s from pirates", aim: "Drive a pirate away from a merchant they have stopped."},
	biggerPirate: {track: hunting, base: 25, told: "beat the pirate %s, who had the bigger ship"},
	knownPirate:  {track: hunting, base: 35, told: "brought in the pirate %s"},

	brokeBlockade: {track: privateering, base: 60, opens: 100, once: true, told: "broke the blockade of %s", aim: "Beat the brig that is blockading a port."},
	chartedSea:    {track: exploration, base: 150, opens: 450, once: true, told: "finished the chart of the whole sea", aim: "Finish the chart of the whole sea."},

	wonDuel:      {base: 25, told: "won a duel with %s"},
	friendsStory: {base: 12, told: "helped %s finish what they set out to do", aim: "Help an officer with what they want."},
	madeAlly:     {base: 25, told: "became an ally of the %s", aim: "Raise your standing with a nation to +60."},
	savedCaptain: {base: 10, told: "came to the aid of %s", aim: "Save a captain who is under attack."},
	cameBack:     {base: 20, once: true, told: "lost a ship and came back to sea"},
	firstAim:     {base: 10, once: true, told: "%s"},
	lastAim:      {base: 40, once: true, told: "set out on one last voyage to %s, and did it"},
}

// repeats is what the first, second, third and fourth deed of a kind are
// worth, in percent. People stop talking after that.
var repeats = [...]int{100, 75, 50, 25}

// feat is one deed people talk about, and the renown it earned on the day.
type feat struct {
	Kind   featKind
	Who    string `json:",omitempty"` // Ship and captain, port or flag. Each counts once for a kind.
	Name   string `json:",omitempty"` // As people say it.
	Tick   int
	By     int `json:",omitempty"` // The captain's Command.ID.
	Renown int
	Old    bool `json:",omitempty"` // Proved by an older save, which kept no date.
}

// told finishes “You” and “the captain who”.
func (f feat) told() string {
	rule := featRules[f.Kind]
	if f.Name == "" || rule.told == "" {
		return rule.told
	}
	if rule.told == "%s" {
		return f.Name
	}
	return fmt.Sprintf(rule.told, f.Name)
}

// about reports whether this deed was done to them. Logs from before renown
// kept a captain's name without their ship.
func (f feat) about(who string) bool {
	return f.Who != "" && (f.Who == who || strings.HasSuffix(who, "/"+f.Who))
}

func (f feat) track() track { return featRules[f.Kind].track }

// claim is one thing an event could count as. Only the best one scores.
type claim struct {
	Kind      featKind
	Who, Name string
}

// fame is the saved half of renown.
type fame struct {
	Feats []feat `json:",omitempty"`
	Start int    `json:",omitempty"` // What a captain who took over inherited.
	Kept  bool   // Older careers have no list, so their past is credited on loading.
	Lost  bool   `json:",omitempty"` // Lost a ship, with no deed since.
	Told  int    `json:",omitempty"` // The highest title anyone has told you about.

	Sale   portSale                    `json:",omitzero"`
	Costs  [economy.GoodCount]goodCost `json:",omitzero"`
	Bought economy.Manifest            `json:",omitzero"` // The part of Costs aboard your own ship. See dropLost.
	Ran    economy.Manifest            `json:",omitzero"` // What is left of a full load you took through pirate waters.

	Before []claim `json:",omitempty"` // True before this captain took command.

	counted [2]int // Squares and renown when the waters were last counted. Never saved.
}

func (f fame) clone() fame {
	f.Feats, f.Before, f.counted = slices.Clone(f.Feats), slices.Clone(f.Before), [2]int{}
	return f
}

func negative(n int) bool { return n < 0 }

func (f fame) valid(c *shipCompany, tick int) bool {
	for _, b := range f.Before {
		if _, ok := featRules[b.Kind]; !ok {
			return false
		}
	}
	for i, n := range f.Bought {
		if n < 0 || n > f.Costs[i].Units {
			return false
		}
	}
	total := f.Start
	for _, d := range f.Feats {
		rule, ok := featRules[d.Kind]
		if !ok || d.Tick < 0 || d.Tick > tick || d.Renown < 1 || d.Renown > rule.base || !c.knownCaptain(d.By) {
			return false
		}
		if d.By == c.Command.ID {
			total += d.Renown
		}
	}
	return f.Start >= 0 && f.Start <= inheritedRenown && total <= maxRenown && f.Told >= 0 && f.Told < len(titleAt) &&
		f.Sale.valid(tick) && !slices.ContainsFunc(f.Ran[:], negative) && !slices.ContainsFunc(f.Costs[:], func(g goodCost) bool { return g.Units < 0 || g.Gold < 0 })
}

const (
	maxRenown       = 1000
	inheritedRenown = 150
)

// Titles are names, in order, with the renown that earns each one.
var titleAt = [...]int{0, 100, 300, 600}

const (
	unknown = iota
	captain
	feared
	legend
)

func titleTier(renown int) int {
	tier := unknown
	for i, at := range titleAt {
		if renown >= at {
			tier = i
		}
	}
	return tier
}

// feats lists what the captain in command has done, oldest first.
func (gs *GameState) feats() []feat {
	var own []feat
	for _, f := range gs.progress.Fame.Feats {
		if f.By == gs.company.Command.ID {
			own = append(own, f)
		}
	}
	return own
}

func (gs *GameState) renown() int {
	n := gs.progress.Fame.Start
	for _, f := range gs.feats() {
		n += f.Renown
	}
	return n
}

// renownIn is what the captain earned on one track.
func (gs *GameState) renownIn(t track) int {
	n := 0
	for _, f := range gs.feats() {
		if f.track() == t {
			n += f.Renown
		}
	}
	return n
}

// calling is the track the captain is best known for, or friendship with none.
func (gs *GameState) calling() track {
	best := friendship
	most := 0
	for t := trade; t <= hunting; t++ {
		if n := gs.renownIn(t); n > most {
			best, most = t, n
		}
	}
	return best
}

func (gs *GameState) title() string { return titleName(titleTier(gs.renown()), gs.calling()) }

// titleName varies only the third title, to suit how the captain lives.
func titleName(tier int, t track) string {
	switch tier {
	case captain:
		return "Captain"
	case feared:
		switch t {
		case trade:
			return "Trusted"
		case exploration:
			return "Renowned"
		}
		return "Feared"
	case legend:
		return "Legend"
	}
	return "Unknown"
}

// worth is what a claim would add to your renown today.
func (gs *GameState) worth(c claim) int {
	rule, ok := featRules[c.Kind]
	if !ok {
		return 0
	}
	if slices.ContainsFunc(gs.progress.Fame.Before, func(b claim) bool { return b.Kind == c.Kind && b.Who == c.Who }) {
		return 0
	}
	renown := gs.renown()
	if renown < rule.opens {
		return 0
	}
	done := 0
	for _, f := range gs.progress.Fame.Feats {
		switch {
		case f.Kind != c.Kind:
		case rule.opens > 0: // A successor can't repeat a great deed.
			return 0
		case f.By == gs.company.Command.ID:
			if f.about(c.Who) {
				return 0
			}
			done++
		}
	}
	if done >= len(repeats) || rule.once && done > 0 {
		return 0
	}
	return min(maxRenown-renown, (rule.base*repeats[done]+50)/100)
}

// best splits an event's claims into its one track deed and one people deed.
func (gs *GameState) best(claims []claim) (own, folk claim, most int) {
	var ownPay, folkPay int
	for _, c := range claims {
		n, rule := gs.worth(c), featRules[c.Kind]
		if rule.track == friendship {
			if n > folkPay {
				folk, folkPay = c, n
			}
		} else if n > ownPay || n > 0 && n == ownPay && rule.base > featRules[own.Kind].base {
			own, ownPay = c, n
		}
	}
	return own, folk, max(ownPay, folkPay)
}

// readRenown scores each event once, the larger first. Deeds from the same
// battle share an Event and count as one.
func (gs *GameState) readRenown() {
	if gs.event != "" || len(gs.talk) == 0 {
		return
	}
	deeds := gs.talk
	gs.talk = nil
	type event struct {
		id     string
		claims []claim
	}
	var events []event
	for _, d := range deeds {
		if len(d.Claims) == 0 {
			continue
		}
		i := slices.IndexFunc(events, func(e event) bool { return d.Event != "" && e.id == d.Event })
		if i < 0 {
			events = append(events, event{id: d.Event})
			i = len(events) - 1
		}
		events[i].claims = append(events[i].claims, d.Claims...)
	}
	before := gs.renown()
	var told []feat
	for len(events) > 0 {
		next, most := 0, 0
		for i, e := range events {
			if _, _, n := gs.best(e.claims); n > most {
				next, most = i, n
			}
		}
		if most == 0 {
			break
		}
		own, folk, _ := gs.best(events[next].claims)
		for _, c := range []claim{own, folk} {
			if f, ok := gs.credit(c, gs.clock.CurrentTick(), false); ok {
				told = append(told, f)
			}
		}
		// The first deed after losing a ship is a story of its own.
		if fame := &gs.progress.Fame; fame.Lost && own.Kind != "" {
			fame.Lost = false
			if f, ok := gs.credit(claim{Kind: cameBack}, gs.clock.CurrentTick(), false); ok {
				told = append(told, f)
			}
		}
		events = slices.Delete(events, next, next+1)
	}
	gs.spreadWord(before, told)
	if gs.earnedHardship() {
		gs.unlockHardship()
	}
}

func (gs *GameState) credit(c claim, tick int, old bool) (feat, bool) {
	n := gs.worth(c)
	if n <= 0 {
		return feat{}, false
	}
	f := feat{Kind: c.Kind, Who: c.Who, Name: c.Name, Tick: tick, By: gs.company.Command.ID, Renown: n, Old: old}
	gs.progress.Fame.Feats = append(gs.progress.Fame.Feats, f)
	return f, true
}

// inheritFame gives whoever takes over a share of the ship's name. Call it
// while the old captain still holds command. Their deeds stay on the list.
func (gs *GameState) inheritFame() {
	f := &gs.progress.Fame
	// What the old captain finished today is still theirs.
	gs.checkAim()
	gs.watchRenown()
	if f.Sale.Port != "" {
		gs.closeSale()
	}
	gs.readRenown()
	gs.deedNews = deedNews{}
	f.Start = min(inheritedRenown, gs.renown()/4)
	f.Told, f.Lost = titleTier(f.Start), false
	f.Before = gs.alreadyTrue()
}

// notable reports whether beating this hull is worth telling. Nobody admires
// a ship that picks on one two sizes smaller.
func (gs *GameState) notable(foe ship.HullID) bool { return int(gs.flagship.Hull)-int(foe) < 2 }
