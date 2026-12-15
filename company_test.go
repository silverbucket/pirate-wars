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
	gs.handleKeyPress("Escape")
	before := gs.snapshot()
	gs.handleKeyPress("K")
	gs.crewScreen()
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("preview changed the voyage")
	}
	bonus := gs.playerSailing().PointOfSailClose
	gs.handleKeyPress("Q")
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Enter")
	remote := gs.job
	if remote.destination == "" || remote.destination == local.destination || remote.steps < local.steps || remote.reward != 8+remote.steps/10-before.Company.Officer.Share || bonus <= gs.playerSailing().PointOfSailClose {
		t.Fatalf("no assignment tradeoff: %+v / %+v", local, remote)
	}
	gs.handleKeyPress("J")
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("K")
	gs.handleKeyPress("N")
	if gs.company.Duty != navigator || !gs.job.accepted {
		t.Fatal("could not change duty with a letter aboard")
	}
	gs.handleKeyPress("Escape")
	path := filepath.Join(t.TempDir(), "voyage.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if len(gs.history) != 1 || gs.history[0].Duty != quartermaster || gs.company.Duty != navigator || gs.job.reward != remote.reward || gs.company.Officer != before.Company.Officer {
		t.Fatal("lost duty or terms on load")
	}
	port := gs.towns.GetByID(remote.destination)
	for range 2 {
		gs.enterDock(port)
		gs.closeDock()
	}
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	want := before.Company.Officer
	want.XP++
	if gs.company.navigation() != 1 || gs.playerSailing().PointOfSailClose <= bonus || gs.company.Duty != navigator || gs.company.Officer != want || gs.hold.Gold != before.Gold+remote.reward || len(gs.history) != 2 || gs.history[1].Duty != navigator {
		t.Fatalf("wrong service record: %+v %+v", gs.company, gs.history)
	}
}

func TestRecruitmentAndCaptainProgress(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if b.label == label && b.enabled {
				gs.tap(b.rect.Min.X+3, b.rect.Min.Y+3)
				return
			}
		}
		t.Fatalf("no enabled %q", label)
	}
	press("Enter", "H", "K", "Q")
	if gs.dockPage != dockPageRecruit || gs.company.Duty != navigator || ViewType != world.ViewTypeDock {
		t.Fatal("managed duties in town")
	}
	original := gs.company.Officer
	local := gs.localRecruit()

	gs.hold.Gold = 0
	press("R", "B")
	if len(gs.company.Companions) != 0 || gs.company.Hands != 12 {
		t.Fatal("unpaid hire")
	}
	gs.hold.Gold = 50
	gs.refreshActionBar()
	tap("Hire · 11g (R)")
	press("R", "B", "F")
	if len(gs.company.Companions) != 1 || gs.company.Hands != 13 || gs.hold.Gold != 35 || gs.company.Officer != original || gs.company.favors() != 0 {
		t.Fatal("wrong hire, charge or favor")
	}
	_, good := local.favor()
	gs.hold.Cargo.Add(good, 2)
	press("F")
	if gs.hold.Cargo.Amount(good) != 2 {
		t.Fatal("Recruit spent cargo without showing a request")
	}
	press("C")
	if gs.dockPage != dockPageRequests || gs.requestScreen().rows[1].text != local.Name {
		t.Fatal("expected the new hire’s request")
	}
	press("F", "F")
	if gs.company.leadership() != 1 || gs.hold.Cargo.Amount(good) != 1 {
		t.Fatal("favor should consume one good once")
	}
	press("Escape", "Escape")
	tap("Company (K)")
	press("Right", "Q", "C", "N")
	local.XP++
	local.FavorDone = true
	if gs.companyPage != captainPage || gs.company.Officer != local || gs.company.Duty != quartermaster || gs.company.Companions[0] != original {
		t.Fatal("lost hero or assignment")
	}
	before := gs.snapshot()
	press("Escape", "Left", "N")
	if before.Company.Officer != local || before.Company.Companions[0] != original {
		t.Fatal("snapshot changed after reassignment")
	}
	loaded, err := before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.company, *before.Company) {
		t.Fatal("crew changed on restore")
	}
	gs = loaded
	ViewType = world.ViewTypeMainMap
	press("Enter", "H", "R")
	if gs.hold.Gold != 35 || gs.localRecruit().Name != local.Name {
		t.Fatal("duplicate hire")
	}
	gs.stores.Arrears = wages
	gs.settlePay()
	if gs.stores.Morale != 81 {
		t.Fatal("leadership missing from payday")
	}
	for range 10 {
		press("B")
	}
	if gs.company.Hands != maxHands || gs.hold.Gold != 9 {
		t.Fatal("berth limit")
	}
}

func TestUniqueTownHeroes(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 5)
	gs.castPortraits()
	seen := map[int]bool{gs.portraits[gs.face(1)]: true}
	names := map[string]bool{gs.company.Captain: true, gs.company.Officer.Name: true}
	for i := range gs.towns.GetTowns() {
		gs.dockTown = &gs.towns.GetTowns()[i]
		hero := gs.localRecruit()
		face, ok := gs.portraits[gs.face(hero.Home+1)]
		if !ok || hero.Name == "" || names[hero.Name] || seen[face] {
			t.Fatalf("missing or duplicate hero at %s", gs.dockTown.GetName())
		}
		seen[face], names[hero.Name] = true, true
	}
}
