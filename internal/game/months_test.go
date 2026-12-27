package game

import (
	"bytes"
	"maps"
	"reflect"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestYearAshoreMatchesOrdinaryTicks(t *testing.T) {
	keepView(t)
	const year = economy.MonthsPerYear * economy.TicksPerMonth
	voyage := func() *GameState {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		gs.changeStanding("Spanish", -50)
		gs.banked = 180
		return gs
	}

	// Run the ordinary game as a reference. Moor on a port tile, where the
	// stationary flagship cannot obstruct a trader, and fund a year at sea.
	ref := voyage()
	ref.player.SetPos(ref.towns.GetTowns()[0].GetPos())
	ref.stores.Food, ref.hold.Gold = 24, 500
	for range year {
		ref.processTick()
	}
	want := ref.snapshot()
	if want.Tick != year || ref.standing("Spanish").Score != -50 {
		t.Fatalf("reference voyage stopped at tick %d or unexpectedly reopened ports", want.Tick)
	}

	var singleStep voyageSave
	for _, limit := range []int{1, 37, year} {
		gs := voyage()
		gs.player.SetSail(sailing.SailFull)
		before := gs.snapshot()
		gs.passMonths(12, "A year ashore")
		for gs.months.remaining > 0 {
			start := gs.clock.CurrentTick()
			gs.advanceMonths(limit)
			tick := gs.clock.CurrentTick()
			if tick <= start || tick-start > limit || gs.months.remaining != year-tick {
				t.Fatalf("limit %d advanced %d to %d with %d left", limit, start, tick, gs.months.remaining)
			}
		}
		got := gs.snapshot()
		if limit == 1 {
			singleStep = got
		} else if !reflect.DeepEqual(singleStep, got) {
			t.Errorf("frame limit %d changed the saved voyage compared to single ticks", limit)
		}
		if got.Tick != year || gs.captainAge() != careerAge+1 || got.Relations != want.Relations {
			t.Fatalf("limit %d ended at %s with standings %+v", limit, gs.dateLine(), got.Relations)
		}
		if got.Player.Position != before.Player.Position || got.Gold != before.Gold || got.Banked != 180 || *got.Stores != *before.Stores || got.Company.Experience != before.Company.Experience {
			t.Fatalf("limit %d sailed, fed, trained or paid the absent crew", limit)
		}
		if got.Wind != want.Wind || got.Strength != want.Strength || !bytes.Equal(got.WindSource, want.WindSource) {
			t.Errorf("limit %d changed wind or its random stream", limit)
		}
		if !reflect.DeepEqual(got.Traders, want.Traders) || !maps.Equal(got.Markets, want.Markets) || !bytes.Equal(got.TraderSource, want.TraderSource) {
			t.Errorf("limit %d changed trader passages, port stocks or the traffic random stream", limit)
		}
		birthdays := 0
		for _, entry := range got.History {
			if entry.Tick == year && entry.Event == logEvent(gs.birthdayText()) {
				birthdays++
			}
		}
		if birthdays != 1 {
			t.Errorf("limit %d recorded %d birthdays", limit, birthdays)
		}
	}
}

func TestTraderCanCrossAbsentFlagshipTile(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := testChart(t, "1~~P~T~2")
	gs.passMonths(1, "A month ashore")
	for range economy.TicksPerMonth {
		gs.advanceMonths(1)
		if gs.npcs.GetList()[0].GetPos().X < 3 {
			return
		}
	}
	t.Fatal("trader never crossed the only channel past the absent flagship")
}

func TestYearPreviewLeavesCareerUntouched(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.hold.Gold += 7
	before := gs.snapshot()
	gs.previewYear()
	v := gs.yearPreview.voyage
	for v.months.remaining > 0 {
		left := v.months.remaining
		v.advanceMonths(240)
		if v.months.remaining >= left {
			t.Fatal("preview stalled")
		}
	}
	if v.captainAge() != careerAge+1 || !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("a year of practice must age only the preview captain")
	}
}

func TestWoundDeadlineAshore(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	patient := &gs.company.hero(0).Profile
	patient.Health, patient.TreatBy = boardingInjury, economy.TicksPerMonth
	gs.passMonths(1, "Convalescence")
	for gs.months.remaining > 0 {
		gs.advanceMonths(240)
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if p := loaded.company.hero(0).Profile; p.Scars != 1 || p.TreatBy != 0 {
		t.Fatal("missed treatment deadline ashore")
	}
}

func TestBountyExpiresAshore(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 14)
	for _, key := range []string{"Enter", "F", "B", "Escape", "Escape"} {
		gs.handleKeyPress(key)
	}
	if gs.bounty.Ship == "" {
		t.Fatal("no bounty")
	}
	gs.passMonths(12, "Ashore")
	for gs.months.remaining > 0 {
		gs.advanceMonths(240)
	}
	if gs.bounty.Ship != "" {
		t.Fatal("bounty survived unloading")
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}
