package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
)

// A first career starts on the captain’s 20th birthday, 1 March 1690.
// Everyone aboard grows a year older each March. Age is never stored:
// a character keeps the age they had when the career began.
const (
	careerAge     = 20
	oldestOfficer = 45
)

// The captain’s painted face changes at each of these birthdays.
var faceAges = [...]int{28, 36, 44, 52}

// Each line describes what the next portrait shows.
var faceLines = map[int]string{
	28: "The sun has left its first lines on your face.",
	36: "The sea has settled into your face.",
	44: "The grey has come in.",
	52: "The grey has turned white.",
}

func careerYears(tick int) int {
	return tick / (economy.TicksPerMonth * economy.MonthsPerYear)
}

func ageAt(p *character, tick int) int { return p.Age + careerYears(tick) }

func (gs *GameState) age(p *character) int { return ageAt(p, gs.clock.CurrentTick()) }

func (gs *GameState) captainAge() int { return gs.age(&gs.company.Profile) }

// The helm has less room beside the portrait than the shore screens.
func (gs *GameState) helmDate() string {
	d := gs.clock.Date()
	return fmt.Sprintf("%s %d · Age %d", d.Short(), d.Year, gs.captainAge())
}

func (gs *GameState) dateLine() string {
	return fmt.Sprintf("%s · Age %d", gs.clock.Date().Full(), gs.captainAge())
}

func (gs *GameState) birthdayText() string {
	age := gs.captainAge()
	if gs.company.Command.ID != 0 {
		// A mate who took command keeps one portrait and joined at another age.
		return fmt.Sprintf("You turn %d.", age)
	}
	line := faceLines[age]
	if line == "" && gs.company.Profile.Age == careerAge {
		line = "One year at sea."
		if years := age - careerAge; years > 1 {
			line = fmt.Sprintf("%d years at sea.", years)
		}
	}
	return strings.TrimSpace(fmt.Sprintf("You turn %d. %s", age, line))
}

// Birthdays wait for nobody and stop nothing. A warning about food, pay
// or wounds keeps the banner, and the log always has the day.
func (gs *GameState) birthdayTick() {
	if gs.clock.CurrentTick()%(economy.TicksPerMonth*economy.MonthsPerYear) != 0 {
		return
	}
	text := gs.birthdayText()
	gs.record(logEntry{Event: logEvent(text)})
	if gs.activeNotice() == "" || gs.notice.routinePay {
		gs.setNotice(text)
	}
}
