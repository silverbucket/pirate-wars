package main

import (
	"reflect"
	"strings"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestWatchPauseAndResumeInTraffic(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officer.XP = 1
	gs.sailingCfg.NPCSkipPercent = 100
	pos := gs.player.GetPos()
	step := common.FacingToDelta(gs.player.GetFacing())
	next := common.AddDirection(pos, step)
	ships := gs.npcs.GetList()
	for i := range 2 {
		next = common.AddDirection(next, step)
		ships[i].SetPos(next)
	}
	gs.addWaypoint(common.AddDirection(pos, step))
	gs.watch[watchTraders] = watchPause
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	gs.advanceTravel(4)
	if !gs.paused || gs.clock.CurrentTick() != 1 || !gs.course.Active || gs.tickProgress != 0 || len(gs.history) != 2 {
		t.Fatalf("missed contacts or ran past pause: %+v %+v", gs.course, gs.history)
	}
	gs.sailingCfg = sailing.LoadConfig("sailing.cfg")
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.handleKeyPress("Space")
	loaded.checkWatch()
	if loaded.paused || len(loaded.history) != 2 || loaded.watch != gs.watch {
		t.Fatal("sighting repeated or preferences lost after loading")
	}
	loaded.npcs.GetList()[0].SetPos(common.Coordinates{})
	loaded.checkWatch()
	loaded.npcs.GetList()[0].SetPos(ships[0].GetPos())
	loaded.checkWatch()
	if !loaded.paused || len(loaded.history) != 3 || !strings.Contains(loaded.activeNotice(), ships[0].GetName()) {
		t.Fatal("a returning trader must be reported independently")
	}
	saved.Watch[watchTraders] = 255
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("invalid watch preference accepted")
	}
}

func TestWatchAlertModes(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.course.Active = true
	gs.travelRate = courseRunRate
	gs.watch[watchWind] = watchNotify
	gs.watchReport(watchWind, "Wind changed")
	if gs.activeNotice() != "Wind changed" || len(gs.history) != 0 || gs.travelRate != courseRunRate {
		t.Fatal("Notify should show only a banner")
	}
	gs.watch[watchPrizes] = watchLog
	gs.watchReport(watchPrizes, "Merchant")
	if len(gs.history) != 1 || gs.history[0].Event != "Merchant" || !gs.course.Active || gs.paused || gs.activeNotice() != "Wind changed" {
		t.Fatal("Log interrupted travel")
	}
	gs.watch[watchWind] = watchIgnore
	before := gs.snapshot()
	gs.watchReport(watchWind, "Silent")
	if !reflect.DeepEqual(before, gs.snapshot()) || gs.activeNotice() != "Wind changed" {
		t.Fatal("Ignore changed the voyage")
	}
	gs.watch[watchPay] = watchPause
	gs.clock = economy.ClockAt(240, 480)
	gs.upkeepTick()
	if !gs.paused || len(gs.history) != 2 || gs.history[1].Gold != -wages {
		t.Fatal("payday must pause with exactly one payment")
	}
}

func TestSimultaneousSightings(t *testing.T) {
	for _, mode := range []watchMode{watchAutomatic, watchNotify, watchLog, watchPause} {
		t.Run(mode.String(), func(t *testing.T) {
			gs := newVoyage(zap.NewNop().Sugar(), 42)
			gs.course = shipCourse{Order: "Hunt", Active: true}
			gs.watch[watchPrizes] = mode
			ships := gs.npcs.GetList()
			pos := gs.player.GetPos()
			for i := range 2 {
				pos.X++
				ships[i].SetPos(pos)
			}
			gs.checkWatch()
			if len(gs.history) != 2 || gs.course.Active != (mode != watchAutomatic) || gs.paused != (mode == watchPause) {
				t.Fatalf("notice %q, history %v, course active %v, paused %v", gs.activeNotice(), gs.history, gs.course.Active, gs.paused)
			}
			for i := range 2 {
				if !strings.Contains(string(gs.history[i].Event), ships[i].GetName()) {
					t.Fatal("missing contact", ships[i].GetName())
				}
			}
			if (mode == watchAutomatic || mode == watchNotify) && !strings.Contains(gs.activeNotice(), "2 merchants") {
				t.Fatal(gs.activeNotice())
			}
			gs.paused = false
			gs.course.Active = true
			gs.checkWatch()
			if !gs.course.Active || gs.paused || len(gs.history) != 2 {
				t.Fatal("reported contacts again")
			}
		})
	}
}
