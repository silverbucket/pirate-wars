package economy

import "testing"

func TestDateAt(t *testing.T) {
	for _, tc := range []struct {
		tick int
		want string
	}{
		{0, "1 March 1690"},
		{7, "1 March 1690"},
		{8, "2 March 1690"},
		{239, "30 March 1690"},
		{240, "1 April 1690"},
		{10*240 - 1, "30 December 1690"},
		{10 * 240, "1 January 1691"},
		{12 * 240, "1 March 1691"},
		{25*12*240 + 13*8, "14 March 1715"},
	} {
		if got := DateAt(tc.tick).Full(); got != tc.want {
			t.Errorf("tick %d = %s, want %s", tc.tick, got, tc.want)
		}
	}
	if got := ClockAt(240).Date(); got.MonthYear() != "April 1690" || got.DayMonth() != "1 April" {
		t.Fatalf("clock reads %+v", got)
	}
}

// A year is 360 days. No day may be skipped or repeated along the way.
func TestEveryDayFollowsTheLast(t *testing.T) {
	last := DateAt(0)
	for day := 1; day <= 3*360; day++ {
		got := DateAt(day * TicksPerDay)
		want := last
		if want.Day++; want.Day > DaysPerMonth {
			want.Day = 1
			if want.Month++; want.Month > MonthsPerYear {
				want.Month, want.Year = 1, want.Year+1
			}
		}
		if got != want {
			t.Fatalf("day %d = %+v, want %+v", day, got, want)
		}
		last = got
	}
}

func TestSpan(t *testing.T) {
	for _, tc := range []struct {
		ticks int
		want  string
	}{
		{-5, "0 days"}, {0, "0 days"}, {1, "1 day"}, {8, "1 day"}, {9, "2 days"},
		{17 * 8, "17 days"}, {18 * 8, "about 3 weeks"}, {24 * 8, "about 3 weeks"}, {25 * 8, "about 4 weeks"},
		{59 * 8, "about 8 weeks"}, {60 * 8, "about 2 months"}, {4 * 240, "about 4 months"},
	} {
		if got := Span(tc.ticks); got != tc.want {
			t.Errorf("%d ticks = %q, want %q", tc.ticks, got, tc.want)
		}
	}
}
