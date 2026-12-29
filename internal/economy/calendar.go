package economy

import "fmt"

// The career calendar relabels the voyage clock. Every month has 30 days
// and nothing here is saved: a tick always means the same date.
const (
	TicksPerMonth = 240
	DaysPerMonth  = 30
	TicksPerDay   = TicksPerMonth / DaysPerMonth
	MonthsPerYear = 12

	startYear  = 1690
	startMonth = 2 // March, counting from zero.
)

var monthNames = [MonthsPerYear]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// Date is one day of the career. Month and Day count from one.
type Date struct {
	Year, Month, Day int
}

// DateAt reads a tick as a date. Every career starts on 1 March 1690.
func DateAt(tick int) Date {
	tick = max(0, tick)
	months := startMonth + tick/TicksPerMonth
	return Date{
		Year:  startYear + months/MonthsPerYear,
		Month: 1 + months%MonthsPerYear,
		Day:   1 + tick%TicksPerMonth/TicksPerDay,
	}
}

func (d Date) MonthName() string { return monthNames[d.Month-1] }

// MonthYear names a month without specifying a day: "March 1690".
func (d Date) MonthYear() string { return fmt.Sprintf("%s %d", d.MonthName(), d.Year) }

// DayMonth is a deadline within the year: "14 March".
func (d Date) DayMonth() string { return fmt.Sprintf("%d %s", d.Day, d.MonthName()) }

// Short fits a deadline into the helm panel: "14 Mar".
func (d Date) Short() string { return fmt.Sprintf("%d %s", d.Day, d.MonthName()[:3]) }

// Full is a line in the log: "14 March 1690".
func (d Date) Full() string { return fmt.Sprintf("%s %d", d.DayMonth(), d.Year) }

// Days rounds a duration up, so an estimate never promises too much.
func Days(ticks int) int { return (max(0, ticks) + TicksPerDay - 1) / TicksPerDay }

// CountDays says a number of days: "1 day", "15 days".
func CountDays(n int) string { return count(n, "day") }

// CountMonths says a number of months: "1 month", "3 months".
func CountMonths(n int) string { return count(n, "month") }

func count(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// Span is a duration in the largest unit that still helps a captain plan.
// Below 18 days the days matter. Weeks serve up to two months.
func Span(ticks int) string {
	days := Days(ticks)
	switch {
	case days < 18:
		return CountDays(days)
	case days < 2*DaysPerMonth:
		return fmt.Sprintf("about %d weeks", (days+3)/7)
	default:
		return "about " + CountMonths((days+DaysPerMonth/2)/DaysPerMonth)
	}
}
