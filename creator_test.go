package main

import (
	"reflect"
	"slices"
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestCaptainCreationLeavesSeededWorldIntact(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeTitle
	gs := newVoyage(zap.NewNop().Sugar(), 42)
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
	keys("Right", "Up", "B", "A", "Left", "Enter")
	if !gs.creator.editingStats || gs.creator.remaining() != 1 {
		t.Fatal("accepted an incomplete allocation")
	}
	keys("Down", "Right", "Enter")
	draft := gs.creator
	if draft.profile.Age != 31 || draft.profile.Background != "Merchant" || draft.profile.Attributes[0] != 4 || draft.profile.Attributes[1] != 5 || !draft.profile.valid() {
		t.Fatalf("unexpected captain %+v", draft)
	}
	tap("Take command (Enter)")
	if ViewType != world.ViewTypeMainMap || gs.company.Captain != draft.name || gs.company.Profile != draft.profile || gs.face(0) != draft.face {
		t.Fatal("lost custom captain")
	}
	faces := slices.Clone(gs.faces)
	slices.Sort(faces)
	for i, tile := range faces {
		if tile != i {
			t.Fatal("portrait no longer unique")
		}
	}
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.company, gs.company) || !slices.Equal(loaded.faces, gs.faces) {
		t.Fatal("captain changed on load")
	}
	saved.Company = initial.Company
	if !reflect.DeepEqual(saved, initial) {
		t.Fatal("captain edits changed the rest of the voyage")
	}
}
