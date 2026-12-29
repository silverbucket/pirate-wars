package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestTruceSuspendsLettersAndEndsOnlyUnwonBounties(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 14)
	day := economy.TicksPerMonth
	gs.changeStanding("English", 20)
	advanceTreaties(gs, 11)
	gs.diplomacy.Channel.Proof = true
	gs.clock = economy.ClockAt(12*day - 1)
	for _, key := range []string{"Enter", "F", "C", "B", "Escape", "Escape"} {
		gs.handleKeyPress(key)
	}
	if !gs.licensed("French") || gs.bounty.Ship == "" || gs.warStatus("Dutch") != "Talks in November 1691" {
		t.Fatal("wrong front or offers on the eve of truce")
	}
	before := gs.snapshot()
	gs.pursuit = pursuit{ID: gs.bounty.Ship, Mode: intercept}
	gs.travelRate = 8
	gs.processTick()
	if gs.pursuit.ID != "" || gs.licensed("French") || gs.bounty.Ship != "" || gs.travelRate != 1 || gs.warStatus("French") != "Truce since March 1691" {
		t.Fatal("truce failed to suspend letter, cancel bounty and slow travel")
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if restored.licensed("French") {
		t.Fatal("reload reactivated suspended letter")
	}
	next := restored.diplomacy.Channel.Next
	advanceTreaties(restored, next-1)
	restored.clock = economy.ClockAt(next*day - 1)
	ViewType = world.ViewTypeMainMap
	restored.paused = false
	restored.processTick()
	if !restored.licensed("French") {
		t.Fatal("letter failed to reactivate")
	}
	before.Bounty.Won = true
	gs, err = before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	gs.paused = false
	gs.processTick()
	gold := gs.hold.Gold
	gs.handleKeyPress("Enter")
	if gs.hold.Gold != gold+bountyPay {
		t.Fatal("truce forfeited an earned bounty")
	}
	gs.spendCommission()
	gs.changeStanding("English", 20)
	for _, key := range []string{"F", "C", "B"} {
		gs.handleKeyPress(key)
	}
	if gs.dockPage != dockPageFlags || gs.commission != "" || gs.bounty.Ship != "" || gs.standing("English").Score != 40 {
		t.Fatal("truce allowed new work")
	}
}

func advanceTreaties(gs *GameState, month int) {
	for m := gs.month() + 1; m <= month; m++ {
		gs.clock = economy.ClockAt(m * economy.TicksPerMonth)
		gs.treatyTick()
	}
}

func TestFortyYearsOfFronts(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	other := newVoyage(gs.logger, 42)
	wars, truces := map[int]int{}, map[int]int{}
	for m := 1; m <= 40*12; m++ {
		old := gs.diplomacy
		advanceTreaties(gs, m)
		advanceTreaties(other, m)
		if gs.diplomacy != other.diplomacy || gs.WarState("Pirate") != (WarState{}) {
			t.Fatal(m, gs.diplomacy, other.diplomacy)
		}
		if m%11 == 0 {
			var err error
			other, err = other.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(m, err)
			}
		}
		for _, flag := range []string{"English", "French", "Spanish", "Dutch"} {
			s := gs.WarState(flag)
			r := gs.WarState(s.Rival)
			if s.Rival == s.Partner || r.Rival != flag || gs.WarState(s.Partner).Partner != flag || s.AtWar != r.AtWar || s.Since != r.Since || s.Talks != r.Talks || s.Declaration != r.Declaration {
				t.Fatal(m, flag, s, r)
			}
			if old.partner(flag) != s.Partner && (!gs.diplomacy.Channel.Truce || old.Channel.Truce) {
				t.Fatal("unannounced alliance", m)
			}
			f := old.front(flag)
			if s.AtWar == f.Truce {
				span := m - f.Since
				if s.AtWar {
					if span < 6 || f.Next != m {
						t.Fatal("short truce", m, span)
					}
					truces[span]++
				} else {
					if span < 12 || span > 36 || span%6 != 0 {
						t.Fatal("bad war", m, span)
					}
					wars[span]++
				}
			}
			if s.AtWar && (s.Talks <= m || s.Declaration != 0) || !s.AtWar && (s.Declaration != 0) != (gs.diplomacy.front(flag).Next-m <= 2) {
				t.Fatal("bad public dates", m, s)
			}
		}
	}
	t.Log("Flag transitions by duration in months", wars, truces)
	if wars[36] == 0 || len(wars) < 2 || len(truces) < 2 {
		t.Fatal("no variety")
	}
}
