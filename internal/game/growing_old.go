package game

import (
	"math/rand/v2"
	"strconv"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
)

// Each decade gives a gift, and from 40 it leaves a mark. The captain picks
// both. A mark takes away one job aboard and never makes sailing or trade
// worse. An officer who can do that job cancels it.
type (
	gift uint8
	mark uint8
)

const (
	noGift gift = iota
	weatherEye
	knownFace
	teacher
	steadyVoice
	oldFriend
	longMemory
)

// Saves keep these numbers. Stiff hands from the plan is missing because a
// captain has no gunnery of their own to lose yet. It joins with CR-6.
const (
	noMark mark = iota
	badKnee
	dimEyes
	oldFever
	lastMark = oldFever
)

const (
	firstDecade = 30
	decades     = 4

	knownRegard   = 10 // What a captain who has heard of you starts at.
	weatherNotice = 6  // Days of warning at the helm. The chart always has it.
	dimTiles      = 2  // How much later you make out a ship.
	teacherBonus  = 1.25
	lessonsExtra  = 4 // Each time an officer has learned this often, they learn once more.
)

// milestone is what one decade birthday gave and took.
type milestone struct {
	Gift gift `json:",omitempty"`
	Mark mark `json:",omitempty"`
}

var giftsAt = [decades][]gift{{weatherEye, knownFace}, {teacher, steadyVoice}, {oldFriend, longMemory}, nil}

func decadeAge(i int) int { return firstDecade + 10*i }

func decadeGives(i int) bool { return len(giftsAt[i]) > 0 }
func decadeTakes(i int) bool { return i > 0 }

func (p *character) hasGift(g gift) bool {
	for _, m := range p.Decades {
		if m.Gift == g {
			return true
		}
	}
	return false
}

func (p *character) hasMark(k mark) bool {
	for _, m := range p.Decades {
		if m.Mark == k {
			return true
		}
	}
	return false
}

func (p *character) validDecades() bool {
	marks := map[mark]bool{}
	for i, m := range p.Decades {
		offered := m.Gift == noGift
		for _, g := range giftsAt[i] {
			offered = offered || g == m.Gift
		}
		if !offered || m.Mark > lastMark || m.Mark != noMark && (!decadeTakes(i) || marks[m.Mark]) {
			return false
		}
		marks[m.Mark] = true
	}
	return true
}

// commandAge is how old this captain was on taking command. A mate who takes
// over has no scene for birthdays they spent as somebody's officer.
func (gs *GameState) commandAge() int {
	c := &gs.company
	if c.Command.ID == 0 {
		return c.Profile.Age
	}
	for i := len(c.Memorial) - 1; i >= 0; i-- {
		if e := c.Memorial[i]; e.Post == "Captain" {
			return ageAt(&c.Profile, e.Tick)
		}
	}
	return gs.captainAge()
}

// dueDecade is the first decade birthday this captain has reached and not yet
// settled, or -1. It is worked out from the age and the choices made, so a
// birthday that passes ashore or in a fight waits for quiet water.
func (gs *GameState) dueDecade() int {
	took, age := gs.commandAge(), gs.captainAge()
	for i, m := range gs.company.Profile.Decades {
		at := decadeAge(i)
		if at > age {
			break
		}
		if at <= took {
			continue
		}
		if decadeGives(i) && m.Gift == noGift || decadeTakes(i) && m.Mark == noMark {
			return i
		}
	}
	return -1
}

// stepsIn finds the officer who does the job a mark took, or nil.
func (c *shipCompany) stepsIn(k mark) *officer {
	switch k {
	case badKnee:
		return c.boardingOfficer()
	case dimEyes:
		return c.holder(navigator)
	case oldFever:
		return c.holder(quartermaster)
	}
	return nil
}

// suffers reports a mark that nobody aboard makes up for.
func (c *shipCompany) suffers(k mark) bool { return c.Profile.hasMark(k) && c.stepsIn(k) == nil }

// boardingOfficer is the First mate if they can lead, or else anybody who can.
func (c *shipCompany) boardingOfficer() *officer {
	if h := c.holder(firstMate); h != nil && h.Profile.fitToLead() {
		return h
	}
	for i := range c.Officers {
		if h := c.hero(i); h.Profile.fitToLead() {
			return h
		}
	}
	return nil
}

func (c *shipCompany) officerAt(home string) *officer {
	for i := range c.Officers {
		if h := c.hero(i); strconv.Itoa(h.Home) == home {
			return h
		}
	}
	return nil
}

// madeOut is how far off a ship seems. Dim eyes read her as if she lay two
// tiles farther away. Ask it only for what the lookout can say, never for
// what another ship can do.
func (gs *GameState) madeOut(tiles int) int {
	if gs.company.suffers(dimEyes) {
		return tiles + dimTiles
	}
	return tiles
}

// teach gives an officer one lesson from the work they just did.
func (gs *GameState) teach(h *officer) {
	h.XP++
	if !gs.company.Profile.hasGift(teacher) {
		return
	}
	if h.Lent++; h.Lent == lessonsExtra {
		h.Lent = 0
		h.XP++
		gs.record(logEntry{Event: logEvent("You taught " + h.Name + " something extra · +1 XP")})
	}
}

// teaching is how fast the hands learn from you.
func (c *shipCompany) teaching() float64 {
	if c.Profile.hasGift(teacher) {
		return teacherBonus
	}
	return 1
}

// nextWind is the weather a captain with an eye for it sees coming. It reads a
// copy of the wind's stream, so looking never changes what blows.
func (gs *GameState) nextWind() (sailing.Wind, bool) {
	if !gs.company.Profile.hasGift(weatherEye) || gs.windSource == nil {
		return sailing.Wind{}, false
	}
	source := *gs.windSource
	return gs.wind.Shifted(rand.New(&source)), true
}

func (gs *GameState) windShiftDays() int {
	period := max(1, gs.sailingCfg.WindDriftTicks)
	return economy.Days(period - gs.clock.CurrentTick()%period)
}

// usualShortage is what a long memory adds to a marked port's note.
func (gs *GameState) usualShortage(port *town.Town) string {
	if !gs.company.Profile.hasGift(longMemory) {
		return ""
	}
	return "Usually short of " + lowerFirst(port.Industry().Demand.Label()) + ". "
}
