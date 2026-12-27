package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
)

// careerDate turns a tick into the date a captain would write down.
func careerDate(tick int) economy.Date { return economy.DateAt(tick) }

// monthStart is the first day of a month counted from the start of the career.
func monthStart(month int) economy.Date { return careerDate(month * economy.TicksPerMonth) }

func (gs *GameState) month() int { return gs.clock.CurrentTick() / economy.TicksPerMonth }

// dueDate names a deadline within the coming year.
func dueDate(tick int) string { return careerDate(tick).DayMonth() }

// daysLeft counts down to a deadline, so it rounds down.
func (gs *GameState) daysLeft(due int) string {
	days := max(0, due-gs.clock.CurrentTick()) / economy.TicksPerDay
	if days == 0 {
		return "less than a day"
	}
	return economy.CountDays(days)
}

// timeLeft says about how long until something returns or refills.
func (gs *GameState) timeLeft(due int) string { return economy.Span(due - gs.clock.CurrentTick()) }

// helmStores is the panel’s line of food and wages, side by side.
func (gs *GameState) helmStores() (food, pay string) {
	date, due := gs.payday()
	return economy.CountMonths(gs.mealsLeft()), fmt.Sprintf("Pay %s · %dg", careerDate(date).Short(), due)
}

// tilesPerDay converts the ship’s speed per tick for display.
func tilesPerDay(perTick float64) float64 { return perTick * economy.TicksPerDay }

// capitalized starts a sentence with a phrase such as "about 3 weeks".
func capitalized(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
