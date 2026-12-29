package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

const yearTicks = economy.TicksPerMonth * economy.MonthsPerYear

func birthdays(gs *GameState) (lines []string) {
	for _, e := range gs.history {
		if strings.HasPrefix(string(e.Event), "You turn ") {
			lines = append(lines, string(e.Event))
		}
	}
	return lines
}

func TestCaptainAgesOnTheCalendar(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.hold.Gold = 500
	for month := 1; month <= 12; month++ {
		if gs.captainAge() != 20 || len(birthdays(gs)) != 0 {
			t.Fatalf("aged %d before month 12, log %q", gs.captainAge(), birthdays(gs))
		}
		gs.stores.Food = maxFood
		// Calm water and no storms: only the calendar matters here.
		for range economy.TicksPerMonth {
			gs.flagship.H = 100
			// A year passes here in a moment, so drop banners it would have outlived.
			gs.notice = notice{}
			gs.processTick()
		}
	}
	if gs.clock.CurrentTick() != yearTicks || gs.captainAge() != 21 {
		t.Fatalf("tick %d, age %d", gs.clock.CurrentTick(), gs.captainAge())
	}
	if got := birthdays(gs); len(got) != 1 || got[0] != "You turn 21. One year at sea." || !strings.Contains(gs.dateLine(), "March 1691 · Age 21") {
		t.Fatalf("birthdays %q on %s", got, gs.dateLine())
	}
	if !strings.HasPrefix(gs.activeNotice(), "You turn 21") {
		t.Fatalf("birthday lost behind %q", gs.activeNotice())
	}
	// Reloading on the birthday must not celebrate it again.
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType, loaded.paused = world.ViewTypeMainMap, false
	loaded.processTick()
	if loaded.captainAge() != 21 || len(birthdays(loaded)) != 1 {
		t.Fatalf("after reload aged %d with %q", loaded.captainAge(), birthdays(loaded))
	}
}

func TestWarningsKeepTheBannerOnBirthdays(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.watch[watchPay] = watchPause
	gs.course.Active = true
	gs.stores.Food = maxFood
	gs.hold.Gold = 500
	gs.clock = economy.ClockAt(yearTicks)
	gs.upkeepTick()
	gs.birthdayTick()
	if !gs.paused || !strings.Contains(gs.activeNotice(), "Space to resume") || len(birthdays(gs)) != 1 {
		t.Fatalf("payday notice %q, log %q", gs.activeNotice(), birthdays(gs))
	}

	gs = newVoyage(zap.NewNop().Sugar(), 42)
	gs.stores.Food, gs.stores.Portions = 0, 0
	gs.clock = economy.ClockAt(yearTicks - 1)
	gs.processTick()
	if gs.scene.Kind != crewWarning || len(birthdays(gs)) != 1 {
		t.Fatalf("scene %q, log %q", gs.scene.Kind, birthdays(gs))
	}
}

func TestBirthdayOnlyReplacesRoutinePayNotice(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.clock = economy.ClockAt(yearTicks)
	gs.watch[watchPay] = watchNotify
	gs.course.Active = true
	gs.reportPay(6)
	gs.birthdayTick()
	if !strings.HasPrefix(gs.activeNotice(), "You turn 21") {
		t.Fatalf("routine payment hid birthday: %q", gs.activeNotice())
	}

	gs.clock = economy.ClockAt(2 * yearTicks)
	gs.reportPay(6)
	gs.company.Captain = "Crew paid"
	gs.company.Profile.TreatBy = gs.clock.CurrentTick() + woundWarningTicks
	gs.woundTick()
	gs.birthdayTick()
	if !strings.Contains(gs.activeNotice(), "One week to treat") || len(birthdays(gs)) != 2 {
		t.Fatalf("wound notice %q, log %q", gs.activeNotice(), birthdays(gs))
	}
}

func TestFacesFollowTheCaptainNotTheOfficers(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].Profile.Age = 56 // An officer from an older save.
	face := gs.face(0)
	gs.castPortraits()
	officers := gs.portraits
	last := -1
	var changed []int
	for age := careerAge; age <= 65; age++ {
		gs.clock = economy.ClockAt((age - careerAge) * yearTicks)
		if gs.captainAge() != age {
			t.Fatalf("wanted %d, got %d", age, gs.captainAge())
		}
		_, cell := captainPortrait(face, gs.captainAge())
		if last >= 0 && cell != last {
			if cell != last+1 || gs.birthdayText() == "" || faceLines[age] == "" {
				t.Fatalf("at %d the face jumped from %d to %d: %q", age, last, cell, gs.birthdayText())
			}
			changed = append(changed, age)
		}
		last = cell
		gs.castPortraits()
		for id, cell := range officers {
			if gs.portraits[id] != cell {
				t.Fatalf("an officer’s face changed when the captain turned %d", age)
			}
		}
	}
	if len(changed) != 4 || changed[0] != 28 || changed[1] != 36 || changed[2] != 44 || changed[3] != 52 {
		t.Fatalf("faces changed at %v", changed)
	}
	// An empty sloop assignment also has Home 0. It must not supply
	// the first mate's age when rebuilding the memorial portrait.
	gs.loseOfficer(0)
	gs.castPortraits()
	if id := gs.face(1); gs.portraits[id] != officers[id] {
		t.Fatal("first mate’s portrait changed in the memorial")
	}
}

func TestEveryoneStartsYoungEnough(t *testing.T) {
	seen := map[int]bool{}
	for seed := range uint64(500) {
		if age := generatedCharacter(seed, 0).Age; age != careerAge {
			t.Fatalf("seed %d starts a captain at %d", seed, age)
		}
		for id := 1; id <= 6; id++ {
			age := generatedCharacter(seed, id).Age
			if age < minAge || age > oldestOfficer {
				t.Fatalf("seed %d officer %d is %d", seed, id, age)
			}
			seen[age] = true
		}
	}
	if len(seen) != oldestOfficer-minAge+1 {
		t.Fatalf("only %d ages appear", len(seen))
	}
	// Ages moved, nothing else did. These are Hailey’s traits before the change.
	h := generatedCharacter(42, 1)
	if h.Traits != ([2]string{"Generous", "Wary"}) {
		t.Fatalf("seeded crew changed: %+v", h)
	}
}

func TestLongCareersAndDeathsReload(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	advanceTreaties(gs, 30*economy.MonthsPerYear)
	gs.clock = economy.ClockAt(30*yearTicks + 5)
	gs.company.Officers[0].Profile.Age = 56
	gs.company.Officers[0].XP = 1
	gs.loseOfficer(0)
	s := gs.snapshot()
	if got := s.Company.Memorial[0].Age; got != 56 {
		t.Fatalf("saved age %d, want starting age 56 for v2 readers", got)
	}
	loaded, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.memorialScreen().rows[0].text; !strings.Contains(got, "Age 86") {
		t.Fatalf("wrong age at death: %s", got)
	}
	s.Company.Memorial[0].Age = maxAge + 1
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("accepted an impossible starting age")
	}
	if gs.company.Command.ID != 0 || !strings.Contains(gs.captainScreen().rows[0].subtext, "Age 50") || !strings.Contains(gs.careerScreen().rows[1].subtext, "Age 50") {
		t.Fatal("record shows the wrong age")
	}
	gs.company.Command.ID = 3
	if got := gs.birthdayText(); got != "You turn 50." {
		t.Fatalf("successor told %q", got)
	}
}

func TestHelmDateFits(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.clock = economy.ClockAt(30*yearTicks + 7*economy.TicksPerMonth - 1)
	if gs.helmDate() != "30 Sep 1720 · Age 50" || gs.dateLine() != "30 September 1720 · Age 50" {
		t.Fatalf("unexpected dates at sea %q or ashore %q", gs.helmDate(), gs.dateLine())
	}
	if got, room := gfx.TextWidthFace(gs.helmDate(), gfx.FaceMedium()), sidePanelRect.Dx()-24-56; got > room {
		t.Fatalf("%q takes %d of %d pixels", gs.helmDate(), got, room)
	}
}
