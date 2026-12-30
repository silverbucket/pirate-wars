package game

import (
	"reflect"
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestHeroBondsAcrossSuccession(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthByDiver(t, gs)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if b.enabled && b.label == label {
				gs.tap(b.rect.Min.X+3, b.rect.Min.Y+3)
				return
			}
		}
		t.Fatalf("no button %q", label)
	}
	// Read every page of an officer's story.
	story := func(index int, want ...string) {
		t.Helper()
		keys("K")
		gs.openPerson(index)
		var text string
		for range 12 {
			checkChoiceLayout(t, gs, gs.crewScreen())
			for _, row := range gs.crewScreen().rows {
				text += " " + row.text + " " + row.subtext
			}
			keys("Down")
		}
		for _, part := range want {
			if !strings.Contains(text, part) {
				t.Fatalf("missing %q in %s", part, text)
			}
		}
		keys("Escape", "Escape")
	}
	keys("Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter", "K", "Escape", "Escape")
	for range 240 {
		gs.processTick()
	}
	c := &gs.company
	c.Officers = append(c.Officers, gs.recruits[0], gs.recruits[1])
	h := &c.Officers[1]
	h.Vouched = true
	h.Promise = payPromise{State: promised}
	h.Profile.Scars, h.Profile.Health = 1, 70
	for _, id := range []int{0, 1, 2, 3} {
		h.CaredBy[id] = true
	}
	before := gs.snapshot()
	story(0, c.Officers[0].Name, "I lost my crew")
	story(1, "Favor complete", "by 1 May", "My scars", "Care counts once", c.Officers[0].Name, c.Officers[2].Name, c.Officers[3].Name)
	keys("K")
	gs.openPerson(1)
	gs.refreshActionBar()
	tap("More story (↓)")
	tap("Next (→)")
	tap("Previous (←)")
	if gs.heroIndex != 1 || gs.storyPage != 0 {
		t.Fatal("another officer should open on the first page")
	}
	tap("Back (Esc)")
	keys("K")
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("browsing memories changed voyage")
	}
	h.Promise.State = resented
	oldName, heir := c.Captain, c.Officers[2].Name
	c.Officers[2].Post = firstMate
	gs.loseCaptain()
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = restored
	ViewType = world.ViewTypeMainMap
	keys("Space")
	story(1, "Broke the promise · "+oldName, "Treated my wounds · "+oldName, "Care counts once")
	if gs.company.Captain != heir {
		t.Fatal("wrong captain")
	}
}
