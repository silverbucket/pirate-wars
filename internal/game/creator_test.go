package game

import (
	"reflect"
	"slices"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestCaptainCreationLeavesSeededWorldIntact(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeTitle
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.settings.Begun = true
	initial := gs.snapshot()
	originalFaces := slices.Clone(gs.faces)
	keys := func(names ...string) {
		for _, name := range names {
			gs.handleKeyPress(name)
		}
	}
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if b.label == label && b.enabled {
				gs.tap(b.rect.Min.X+1, b.rect.Min.Y+1)
				return
			}
		}
		t.Fatalf("no enabled %q", label)
	}

	keys("Enter", "R")
	rolled := gs.creator
	if ViewType != world.ViewTypeCreator || !rolled.profile.valid() || rolled.name == "" || rolled.name == gs.company.Captain {
		t.Fatalf("invalid roll %+v", rolled)
	}
	keys("X")
	if gs.creator.face != rolled.face^1 || gs.creator.profile != rolled.profile {
		t.Fatal("switching sex should change only the portrait")
	}
	keys("Right", "Up", "B", "Escape")
	if ViewType != world.ViewTypeTitle || !reflect.DeepEqual(gs.snapshot(), initial) || !slices.Equal(gs.faces, originalFaces) {
		t.Fatal("cancel changed the voyage")
	}
	keys("Enter", "R")
	if gs.creator != rolled {
		t.Fatal("rolling depends on previous canceled drafts")
	}
	tap("Custom (C)")
	gs.creator.typeName([]rune(gs.recruits[0].Name))
	keys("Enter")
	if !gs.creator.editingName {
		t.Fatal("allowed a name collision with a future recruit")
	}
	keys("Escape", "Enter")
	if ViewType != world.ViewTypeCreator {
		t.Fatal("accepted a blank name")
	}
	keys("N")
	gs.creator.typeName([]rune("  Ana d’Ávilaé"))
	keys("Backspace", "R", "Enter")
	if gs.creator.name != "Ana d’Ávila" {
		t.Fatalf("name editing triggered a shortcut or split a rune: %q", gs.creator.name)
	}
	keys("Right", "B")
	draft := gs.creator
	if draft.profile.Age != careerAge || draft.profile.Background != "Merchant" || !draft.profile.valid() {
		t.Fatalf("unexpected captain %+v", draft)
	}
	tap("Take command (Enter)")
	if ViewType != world.ViewTypeMainMap || gs.company.Captain != draft.name || gs.company.Profile != draft.profile || gs.face(0) != draft.face {
		t.Fatal("lost custom captain")
	}
	if !slices.Equal(gs.faces, originalFaces) {
		t.Fatal("custom captain changed a hero portrait")
	}
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.company, gs.company) || loaded.face(0) != draft.face {
		t.Fatal("captain changed on load")
	}
	if loaded.roundsAboard() != ship.RoundsPerCrate || loaded.hold.Cargo.Used() != 1 {
		t.Fatal("a new captain should have one open crate, including after reload")
	}
	initial.Flagship.OpenRounds = ship.RoundsPerCrate
	saved.Company = initial.Company
	if !reflect.DeepEqual(saved, initial) {
		t.Fatal("captain edits changed the rest of the voyage")
	}
}

func TestSavedCaptainPortraits(t *testing.T) {
	var gs GameState
	var used [portraitCount]bool
	for slot := range savedFaces {
		gs.company.Portrait = slot + 1
		id := gs.face(0)
		if id < 0 || id >= portraitCount || used[id] {
			t.Fatalf("save slot %d maps to invalid or duplicate portrait %d", slot+1, id)
		}
		used[id] = true
		if slot < len(portraitStyles) && (id%2 == 1) != (portraitStyles[slot] == common.Masculine) {
			t.Fatalf("legacy portrait %d changed sex", slot+1)
		}
	}
}
