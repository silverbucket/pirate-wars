package main

import (
	"path/filepath"
	"reflect"
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestOfficerKeepsIdentityAndEarnsOnceAcrossAssignments(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 5)
	gs.handleKeyPress("Enter")
	local := gs.job
	before := gs.snapshot()
	gs.handleKeyPress("K")
	gs.crewScreen()
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("preview changed the voyage")
	}
	bonus := gs.playerSailing().PointOfSailClose
	gs.handleKeyPress("Q")
	remote := gs.job
	if remote.destination == "" || remote.destination == local.destination || remote.steps < local.steps || remote.reward != 8+remote.steps/10-before.Company.Officer.Share || bonus <= gs.playerSailing().PointOfSailClose {
		t.Fatalf("no assignment tradeoff: %+v / %+v", local, remote)
	}
	gs.handleKeyPress("J")
	gs.handleKeyPress("K")
	gs.handleKeyPress("N")
	if gs.company.Duty != quartermaster || !gs.job.accepted {
		t.Fatal("changed duty with a letter aboard")
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Escape")
	path := filepath.Join(t.TempDir(), "voyage.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if len(gs.history) != 1 || gs.history[0].Duty != quartermaster || gs.company.Duty != quartermaster || gs.job.reward != remote.reward || gs.company.Officer != before.Company.Officer {
		t.Fatal("lost duty or terms on load")
	}
	port := gs.towns.GetByID(remote.destination)
	for range 2 {
		gs.enterDock(port)
		gs.closeDock()
	}
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("K")
	gs.handleKeyPress("N")
	want := before.Company.Officer
	want.XP++
	if gs.company.Duty != navigator || gs.company.Officer != want || gs.hold.Gold != before.Gold+remote.reward || len(gs.history) != 2 || gs.history[1].Duty != quartermaster {
		t.Fatalf("wrong service record: %+v %+v", gs.company, gs.history)
	}
}
