package main

import (
	"reflect"
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/world"
)

func TestHeroBondsAcrossSuccession(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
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
	page := func(want ...string) {
		t.Helper()
		screen := gs.crewScreen()
		_, rows := gs.overlayPanel(screen)
		if len(rows) != len(screen.rows) || screen.title != "Bonds" {
			t.Fatalf("incomplete page %s", screen.title)
		}
		text := screen.subtitle
		for _, row := range rows {
			text += " " + row.text + " " + row.subtext
		}
		for _, part := range want {
			if !strings.Contains(text, part) {
				t.Fatalf("missing %q in %s", part, text)
			}
		}
	}
	keys("Enter", "M", "B", "Escape", "H", "R", "C", "F", "Escape", "Escape")
	for range 240 {
		gs.processTick()
	}
	c := &gs.company
	c.Companions = append(c.Companions, gs.recruits[0], gs.recruits[1])
	h := &c.Companions[0]
	h.Vouched = true
	h.Promise = payPromise{State: promised}
	h.Profile.Scars, h.Profile.Health = 1, 70
	h.Fear = boardingFear{Remaining: 12}
	for _, id := range []int{0, 1, 2, 3} {
		h.CaredBy[id] = true
	}
	before := gs.snapshot()
	keys("K")
	tap("Bonds (Z)")
	page(c.Officer.Name, "Recruit")
	tap("Next (→)")
	page(h.Name, "Favor complete", "day 3", "12 more tiles", "Care +1")
	tap("More (↓)")
	page(c.Officer.Name, c.Companions[1].Name, c.Companions[2].Name)
	keys("P", "Down", "Escape")
	page("2 / 2")
	keys("Left", "Right", "N", "Q", "Enter", "1", "2")
	page(h.Name, "1 / 2")
	keys("Escape", "P")
	tap("Bonds (Z)")
	page(h.Name, "day 3")
	keys("K")
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("browsing memories changed voyage")
	}
	h.Promise.State = resented
	oldName, heir := c.Captain, c.Companions[1].Name
	c.Companions[1].Station = firstMate
	gs.loseCaptain()
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = restored
	ViewType = world.ViewTypeMainMap
	keys("Space", "K", "Right", "Z")
	page(heir, "Broke the promise · "+oldName, "Left me wounded · "+oldName, "Care +1")
}
