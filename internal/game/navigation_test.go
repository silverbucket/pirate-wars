package game

import (
	"go.uber.org/zap"
	"pirate-wars/internal/world"
	"testing"
)

func TestCaptainPlotsForUntrainedNavigator(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.record(logEntry{Event: paidLetter})
	gs.company.Deliveries++
	for _, key := range []string{"Enter", "J", "Escape", "M", "T", "V", "2", "N"} {
		gs.handleKeyPress(key)
	}
	if !gs.job.accepted || !gs.company.CaptainPlots || !gs.course.Active || !gs.course.Short || gs.course.PortID != gs.job.destination {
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
	if !loaded.company.CaptainPlots || loaded.course.Active || loaded.adjacentDockTown() != loaded.markedPort() || loaded.flagship.H != 100 {
		t.Fatal("captain did not complete passage", loaded.activeNotice())
	}
}

func TestCaptainPlotsFromLoggedExperience(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	for _, key := range []string{"Enter", "J", "Escape", "M", "T"} {
		gs.handleKeyPress(key)
	}
	if gs.company.CaptainPlots || gs.company.windReader() != gs.company.Officers[0].Name {
		t.Fatal("inexperienced captain displaced navigator")
	}
	gs.record(logEntry{Event: paidLetter})
	gs.company.Deliveries++
	gs.handleKeyPress("T")
	gs.handleKeyPress("N")
	if !gs.course.Active || !gs.company.CaptainPlots || gs.company.windReader() != gs.company.Captain {
		t.Fatal("one letter should teach the captain to plot and read the wind")
	}
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil || !loaded.company.CaptainPlots || !loaded.course.Active {
		t.Fatal("lost passage on restore", err)
	}
	if loaded.company.windReader() != loaded.company.Captain {
		t.Fatal("wrong wind reader")
	}
	loaded.handleKeyPress("M")
	loaded.handleKeyPress("T")
	if loaded.company.CaptainPlots || loaded.company.windReader() != loaded.company.Officers[0].Name || !loaded.course.Active {
		t.Fatal("qualified navigator could not take over")
	}
	saved.Progress = nil // Older careers only recorded deliveries in the log.
	saved.History = nil
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted captain without training or experience")
	}
}
