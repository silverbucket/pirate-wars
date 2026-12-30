package game

import (
	"path/filepath"
	"reflect"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestQuartermasterFindsASecondLetter(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 5)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	reload := func() {
		t.Helper()
		path := filepath.Join(t.TempDir(), "voyage.sav")
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
		if err := gs.loadVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	press("Enter")
	local := gs.job
	press("O")
	long := gs.job
	if long.broker != 0 || long.destination == local.destination || long.bonus != firstVisit {
		t.Fatal("the harbourmaster should send you somewhere new", long)
	}
	checkChoiceLayout(t, gs, gs.dockOverlayScreen())
	press("O")
	if gs.job != local {
		t.Fatal("found a third letter without a Quartermaster")
	}
	press("Escape")
	before := gs.snapshot()
	press("K", "Escape")
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("looking at the crew changed the voyage")
	}
	press("K", "P", "5", "K", "Enter")
	if gs.job != local {
		t.Fatal("the short letter should come first")
	}
	press("O", "O")
	remote := gs.job
	if remote.destination == "" || remote.destination == local.destination || remote.steps < local.steps || remote.reward != min(10, 4+remote.steps/11)-gs.company.hero(0).Share {
		t.Fatalf("no choice of letters: %+v / %+v", local, remote)
	}
	press("O")
	if gs.job != local {
		t.Fatal("could not go back to the short letter")
	}
	press("O", "O", "J", "Escape", "K", "P", "1", "K")
	if gs.company.hero(0).Post != navigator || !gs.job.accepted {
		t.Fatal("could not change post with a letter aboard")
	}
	reload()
	if len(gs.history) != 1 || gs.job.reward != remote.reward || gs.company.hero(0).Post != navigator {
		t.Fatal("lost the post or the terms on load")
	}
	port := gs.towns.GetByID(remote.destination)
	for range 2 {
		gs.enterDock(port)
		gs.closeDock()
	}
	reload()
	want := before.Company.Officers[0]
	want.XP++
	if gs.company.navigation() != 1 || gs.company.Officers[0] != want || gs.hold.Gold != before.Gold+remote.reward || len(gs.history) != 2 {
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
	press("Enter", "H")
	original := gs.company.Officers[0]
	local := gs.localRecruit()

	gs.hold.Gold = 0
	gs.refreshActionBar()
	touch(t, gs, "Hire for")
	press("B")
	if len(gs.company.Officers) != 1 || gs.company.Hands != 12 {
		t.Fatal("unpaid hire")
	}
	gs.hold.Gold = 50
	gs.refreshActionBar()
	press("Down", "Enter", "Enter", "B", "F")
	if len(gs.company.Officers) != 2 || gs.company.Hands != 13 || gs.hold.Gold != 50-heroPrice-handPrice || gs.company.Officers[0] != original || gs.company.favors() != 0 {
		t.Fatal("wrong hire, charge or favor", gs.hold.Gold)
	}
	gold := gs.hold.Gold
	_, good := local.favor()
	gs.hold.Cargo.Add(good, 2)
	press("F")
	if gs.hold.Cargo.Amount(good) != 2 {
		t.Fatal("Recruit spent cargo without showing a request")
	}
	press("K", "Enter")
	if h := gs.sheetOfficer(); h == nil || h.Name != local.Name {
		t.Fatal("expected the new hire’s own page")
	}
	press("F")
	if gs.hold.Cargo.Amount(good) != 2 {
		t.Fatal("a stray key gave away cargo")
	}
	touch(t, gs, "Give 1 ")
	if gs.company.leadership() != 1 || gs.hold.Cargo.Amount(good) != 1 {
		t.Fatal("favor should consume one good once")
	}
	press("P", "5", "K")
	if ViewType != world.ViewTypeDock || gs.dockPage != dockPageRecruit {
		t.Fatal("the crew screen should close back to the port page")
	}
	press("Escape", "Escape")
	local.XP++
	local.FavorDone = true
	local.Post = quartermaster
	if gs.company.Officers[1] != local || gs.company.Officers[0] != original {
		t.Fatal("lost officer or post")
	}
	before := gs.snapshot()
	press("K", "P", "6", "K")
	if before.Company.Officers[1] != local {
		t.Fatal("snapshot changed after a new post")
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
	if gs.hold.Gold != gold || gs.localRecruit().Name != local.Name {
		t.Fatal("duplicate hire")
	}
	gs.stores.Arrears = wages
	gs.settlePay()
	if gs.stores.Morale != 81 {
		t.Fatal("leadership missing from payday", gs.stores.Morale)
	}
	gold = gs.hold.Gold
	for range 10 {
		press("B")
	}
	if gs.company.Hands != maxHands || gs.hold.Gold != gold-handPrice*(maxHands-13) {
		t.Fatal("berth limit", gs.company.Hands, gs.hold.Gold)
	}
}

func TestUniqueTownHeroes(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 5)
	gs.castPortraits()
	seen := map[int]bool{gs.portraits[gs.face(1)]: true}
	names := map[string]bool{gs.company.Captain: true, gs.company.Officers[0].Name: true}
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
