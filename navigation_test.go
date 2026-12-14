package main

import (
	"go.uber.org/zap"
	"pirate-wars/cmd/world"
	"testing"
)

func TestCaptainPlotsWithQuartermaster(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Profile.Attributes = startingAttributes("Explorer")
	for _, key := range []string{"K", "Q", "K", "Enter", "J", "Escape", "M", "T", "V", "2", "N"} {
		gs.handleKeyPress(key)
	}
	if !gs.job.accepted || gs.company.Duty != quartermaster || !gs.company.CaptainPlots || !gs.course.Active || !gs.course.Short || gs.course.PortID != gs.job.destination {
		t.Fatalf("captain could not plot courier route: %s", gs.activeNotice())
	}
	gs.handleKeyPress("M")
	gs.handleKeyPress("T")
	if !gs.company.CaptainPlots || !gs.course.Active {
		t.Fatal("handed a live passage to an unqualified watch")
	}
	gs.handleKeyPress("Escape")
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.handleKeyPress("Space")
	for range 2000 {
		if !loaded.course.Active {
			break
		}
		loaded.processTick()
	}
	if !loaded.company.CaptainPlots || loaded.company.Duty != quartermaster || loaded.course.Active || loaded.adjacentDockTown() != loaded.markedPort() || loaded.damage != 0 {
		t.Fatal("captain did not complete passage", loaded.activeNotice())
	}
}

func TestCaptainPlotsFromLoggedExperience(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Profile.Attributes = startingAttributes("Merchant")
	gs.company.Officer.XP = 1
	gs.company.Officer.Profile.Attributes = startingAttributes("Explorer")
	for _, key := range []string{"Enter", "J", "Escape", "M", "T"} {
		gs.handleKeyPress(key)
	}
	if gs.company.CaptainPlots || gs.company.windReader() != gs.company.Officer.Name {
		t.Fatal("inexperienced captain displaced navigator")
	}
	gs.record(logEntry{Event: paidLetter})
	gs.company.Deliveries++
	gs.handleKeyPress("T")
	gs.handleKeyPress("N")
	if !gs.course.Active || !gs.company.CaptainPlots || gs.company.windReader() != "" {
		t.Fatal("captain should plot but cannot read wind yet")
	}
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil || !loaded.company.CaptainPlots || !loaded.course.Active {
		t.Fatal("lost passage on restore", err)
	}
	loaded.company.Profile.Attributes = startingAttributes("Explorer")
	if loaded.company.windReader() != loaded.company.Captain {
		t.Fatal("wrong wind reader")
	}
	loaded.handleKeyPress("M")
	loaded.handleKeyPress("T")
	if loaded.company.CaptainPlots || loaded.company.windReader() != loaded.company.Officer.Name || !loaded.course.Active {
		t.Fatal("qualified navigator could not take over")
	}
	saved.History = nil
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted captain without training or experience")
	}
}
