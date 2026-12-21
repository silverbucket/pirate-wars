package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestRosterSelectionAndOrders(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	c.Companions = append(c.Companions, gs.recruits[:rosterSize]...)
	gs.handleKeyPress("K")
	tapCard := func(index int) {
		t.Helper()
		cards := gs.overlayCardTargets(gs.crewScreen())
		r := cards[index].rect
		gs.tap(r.Min.X+5, r.Min.Y+5)
	}
	tapCard(0)
	if gs.companyPage != captainPage {
		t.Fatal("captain portrait")
	}
	gs.handleKeyPress("Escape")
	tapCard(rosterSize + 1)
	if gs.companyPage != handsPage {
		t.Fatal("deckhands")
	}
	gs.handleKeyPress("Escape")
	tapCard(3)
	if gs.heroIndex != 2 {
		t.Fatal("portrait did not select sailor")
	}
	gs.handleKeyPress("A")
	gs.handleKeyPress("B")
	gs.handleKeyPress("Escape")
	if c.specialist(cook) != c.hero(2) || !strings.Contains(gs.currentWork(c.hero(2)), "morale per meal") {
		t.Fatal("missing cook effect")
	}
	c.Officer.Profile.TreatBy = gs.clock.TicksPerDay()
	for _, label := range []string{"Next group", "Previous group"} {
		checkChoiceLayout(t, gs, gs.crewScreen())
		for _, b := range gs.buttons {
			if b.label == label {
				gs.tap(b.rect.Min.X+4, b.rect.Min.Y+4)
				break
			}
		}
		if label == "Next group" {
			if gs.heroIndex != rosterSize {
				t.Fatal("last group unreachable")
			}
			tapCard(1)
			if gs.heroIndex != rosterSize {
				t.Fatal("wrong portrait in partial group")
			}
		} else if gs.heroIndex != 0 {
			t.Fatal("first group unreachable")
		}
	}
	c.Officer.Profile.HelmPerk = halfSailPerk
	checkChoiceLayout(t, gs, gs.crewScreen())
}

func TestRosterAptitudes(t *testing.T) {
	h := officer{Profile: character{Attributes: [8]int{3, 8, 5, 5, 5, 7, 3, 4}}}
	rows := h.aptitudes()
	if rows[0].cols[1].text != "As "+string(boatswain) || rows[0].cols[3].text != "+15 hull per kit" || rows[1].cols[1].text != "As "+string(masterAtArms) {
		t.Fatal(rows)
	}
	h.XP++
	if h.aptitudes()[0].cols[3].text != "+20 hull per kit" {
		t.Fatal("experience missing")
	}
}

func TestRosterDutyBoard(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("K")
	check := func() {
		t.Helper()
		screen := gs.crewScreen()
		checkChoiceLayout(t, gs, screen)
		_, rows := gs.overlayPanel(screen)
		if rows[2].kind != rowAttributes || rows[2].attributes != c.hero(gs.heroIndex).Profile.Attributes {
			t.Fatal("missing sailor stats")
		}
		for _, row := range rows {
			if len(row.roles) != 0 {
				t.Fatal("role list open by default")
			}
		}
		closed, _ := gs.overlayPanel(screen)
		press("Space")
		checkChoiceLayout(t, gs, gs.crewScreen())
		opened, rows := gs.overlayPanel(gs.crewScreen())
		if closed != opened || rows[2].attributes != c.hero(gs.heroIndex).Profile.Attributes {
			t.Fatal("opening dropdown moved or hid stats")
		}
		posts := map[string]bool{}
		for _, row := range rows {
			for _, option := range row.roles {
				if option.effect != "" && roleHelp[option.role] != "" {
					posts[string(option.role)] = true
				}
			}
		}
		press("Escape")
		if len(posts) != 11 || !posts["Helmsman"] || !posts["Navigator"] || !posts["Quartermaster"] {
			t.Fatalf("missing posts or help: %v", posts)
		}
		for _, post := range specialistDuties {
			if !posts[string(post)] {
				t.Errorf("missing %s", post)
			}
		}
	}
	check()
	press("B")
	if gs.companyPage != heroesPage || !c.validStations() {
		t.Fatal("no one to take command")
	}
	c.Companions = append(c.Companions, gs.recruits[:2]...)
	press("Right")
	for i, post := range specialistDuties {
		press(postKeys[i])
		if c.specialist(post) != c.hero(1) || !c.validStations() {
			t.Fatalf("could not staff %s", post)
		}
		check()
	}
	press("E")
	if c.helmsman() != c.hero(1) || c.specialist(masterAtArms) != c.hero(1) {
		t.Fatal("lost shared duties")
	}
	press("Right", "B", "Right")
	check()
	original := c.Officer.Home
	press("B", "Right")
	if gs.companyPage != handoffPage || gs.heroIndex != 2 {
		t.Fatal("expected second candidate")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	press("Escape")
	if gs.heroIndex != 0 || c.Officer.Home != original || c.specialist(cook) != c.hero(2) {
		t.Fatal("cancel changed watch")
	}
	press("B", "Left", "Right")
	if gs.heroIndex != 1 {
		t.Fatal("current first officer appeared as a replacement")
	}
	c.hero(1).Profile.Mortal = true
	press("Q")
	if gs.companyPage != handoffPage || c.Officer.Home != original {
		t.Fatal("promoted a mortally wounded sailor")
	}
	c.hero(1).Profile.Mortal = false
	press("Q")
	if gs.companyPage != heroesPage || c.Duty != quartermaster || c.helmsman() != &c.Officer || c.specialist(cook) != c.hero(gs.heroIndex) || c.hero(gs.heroIndex).Home != original || c.specialist(masterAtArms) != nil || !c.valid() {
		t.Fatal("handoff did not transfer posts")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || loaded.company.specialist(cook).Home != original {
		t.Fatalf("watch did not survive reload: %v", err)
	}
	press("5")
	if gs.companyPage != recordPage {
		t.Fatal("missing service record")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	press("Escape", "Left", "J", "K")
	ViewType = world.ViewTypeDock
	gs.cycleHero(-1)
	if gs.heroIndex != 0 {
		t.Fatal("unfinished handoff hid first officer in port")
	}
}

func TestRoleDropdown(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if strings.HasPrefix(b.label, label) && b.enabled {
				gs.tap(b.rect.Min.X+3, b.rect.Min.Y+3)
				return
			}
		}
		t.Fatalf("no enabled %q", label)
	}
	press("K", "C")
	checkChoiceLayout(t, gs, gs.crewScreen())
	if gs.crewScreen().rows[1].attributes != c.Profile.Attributes {
		t.Fatal("captain attributes missing")
	}
	press("Escape", "Space", "Up", "Up", "Enter")
	if gs.companyPage != rolePickerPage || !c.validStations() {
		t.Fatal("assigned a locked specialty")
	}
	gs.tap(1, 1)
	if gs.companyPage != heroesPage {
		t.Fatal("outside click failed to close")
	}
	c.Companions = append(c.Companions, gs.recruits[0])
	press("Right")
	tap("Change role")
	options := gs.roleOptions()
	targets := gs.overlayCardTargets(gs.crewScreen())
	for i, opt := range options {
		if opt.role == cook {
			r := targets[len(targets)-len(options)+i].rect
			gs.tap(r.Min.X+3, r.Min.Y+3)
		}
	}
	if options[gs.roleIndex].role != cook || c.specialist(cook) != nil {
		t.Fatal("preview changed the crew or selected wrong role")
	}
	tap("Assign (Enter)")
	if gs.companyPage != heroesPage || c.specialist(cook) != c.hero(1) {
		t.Fatal("failed to assign cook")
	}
	press("Space", "Down", "Escape")
	if c.specialist(cook) != c.hero(1) {
		t.Fatal("cancel changed post")
	}
	press("Space", "Down", "Enter")
	if c.specialist(boatswain) != c.hero(1) || c.specialist(cook) != nil {
		t.Fatal("keyboard did not change specialty")
	}
	press("Space", "Enter")
	if c.hero(1).Station != "" {
		t.Fatal("failed to leave post")
	}
	press("Left", "Space", "Down", "Down", "Enter")
	if gs.companyPage != handoffPage || c.specialist(firstMate) != nil {
		t.Fatal("handoff should await replacement")
	}
	press("N")
	if gs.companyPage != heroesPage || c.specialist(firstMate) != c.hero(1) {
		t.Fatal("handoff failed")
	}
}
