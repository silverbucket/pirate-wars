package game

import (
	"image"
	"strings"
	"testing"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/people"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// checkTavern measures every conversation in the room, whoever is speaking.
func checkTavern(t *testing.T, gs *GameState) {
	t.Helper()
	was := gs.room
	for _, g := range gs.tavernGuests() {
		gs.talkTo(g.seat)
		if len(g.means) == 0 {
			t.Errorf("%s never says what they mean", g.name)
		}
		lines, bottom := tavernLines(g)
		if bottom > tavernBoard.Max.Y {
			t.Errorf("%s talks %d pixels past the board: %+v", g.name, bottom-tavernBoard.Max.Y, lines)
		}
		room := tavernWide - 12 - 40 - 36
		if w := gfx.TextWidthFace(g.name, gfx.FaceTitle()); w > room+36 {
			t.Errorf("%q is %d wide, room for %d", g.name, w, room+36)
		}
		if w := gfx.TextWidthFace(g.hook, gfx.FaceMedium()); w > room {
			t.Errorf("%s: %q is %d wide, room for %d", g.name, g.hook, w, room)
		}
		buttons := gs.tavernButtons()
		for i, b := range buttons {
			if w := menuButtonWidth(b.label); i >= len(buttons)-2 && w > b.rect.Dx() {
				t.Errorf("%q needs %d pixels, has %d", b.label, w, b.rect.Dx())
			}
			if !b.enabled && b.disabledReason == "" {
				t.Errorf("%q doesn’t say why it’s off", b.label)
			}
			for _, other := range buttons[:i] {
				if other.rect.Overlaps(b.rect) {
					t.Errorf("%q covers %q", b.label, other.label)
				}
			}
		}
	}
	gs.room = was
}

func tavernVisit(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("T")
	if !gs.atTavern() || gs.localWreck() == nil || gs.company.hasGlass() {
		t.Fatal("the fixture needs a wreck and a spyglass on offer")
	}
	return gs
}

func chairOf(t *testing.T, gs *GameState, seat tavernSeat) image.Rectangle {
	t.Helper()
	for i, g := range gs.tavernGuests() {
		if g.seat == seat {
			return tavernChair(i)
		}
	}
	t.Fatalf("seat %d is empty", seat)
	return image.Rectangle{}
}

func clickOn(gs *GameState, r image.Rectangle) {
	gs.refreshActionBar()
	gs.tap(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
}

func TestTavernByPointer(t *testing.T) {
	gs := tavernVisit(t)
	if gs.tavernTalk().seat != barkeepSeat {
		t.Fatal("the barkeep speaks first")
	}
	clickOn(gs, tavernOffer)
	if gs.markedLead != gs.tavernRumor || gs.markedLead.TownID == "" {
		t.Fatal("did not mark the rumour")
	}
	clickOn(gs, chairOf(t, gs, sailorSeat))
	clickOn(gs, tavernOffer)
	if !gs.localWreck().known || !gs.tavernTalk().offer.disabled {
		t.Fatal("did not plot the wreck")
	}
	clickOn(gs, chairOf(t, gs, fisherSeat))
	clickOn(gs, tavernOffer)
	if !gs.company.hasGlass() || gs.tavernTalk().seat != fisherSeat {
		t.Fatal("the fisher should hand over the spyglass and see you off")
	}
	checkTavern(t, gs)
	clickOn(gs, tavernBack)
	if gs.dockPage != dockPageMenu {
		t.Fatal("Back did not leave the tavern")
	}

	// The fisher keeps their seat for the visit and is gone by the next.
	gs.handleKeyPress("T")
	if len(gs.tavernGuests()) != 4 {
		t.Fatal("the fisher left during your visit")
	}
	port := gs.dockTown
	gs.closeDock()
	gs.enterDock(port)
	gs.openTavern()
	if len(gs.tavernGuests()) != 3 || gs.tavernTalk().seat != barkeepSeat {
		t.Fatalf("a new visit seats %+v", gs.tavernGuests())
	}
	gs.handleKeyPress("4")
	gs.handleKeyPress("I")
	if gs.tavernTalk().seat != barkeepSeat {
		t.Fatal("talked to an empty seat")
	}
}

func TestTavernByKeys(t *testing.T) {
	gs := tavernVisit(t)
	press(gs, "1", "2", "I", "W", "P")
	if gs.tavernTalk().seat != barkeepSeat || gs.company.hasGlass() || gs.localWreck().known || gs.markedLead.TownID != "" {
		t.Fatal("a stray key accepted an unseen offer")
	}
	press(gs, "Left", "Enter", "Right", "Right", "Enter", "Left", "Enter")
	if !gs.company.hasGlass() || !gs.localWreck().known || gs.markedLead != gs.tavernRumor {
		t.Fatal("Enter should take the current offer")
	}
	gs.notice = notice{}
	gs.handleKeyPress("Enter")
	if gs.activeNotice() != "Already marked on your chart." {
		t.Fatalf("said %q", gs.activeNotice())
	}

	// Tab walks the same people and commands.
	gs.handleKeyPress("Tab")
	gs.handleKeyPress("Tab")
	gs.handleKeyPress("Enter")
	if gs.tavernTalk().seat == barkeepSeat {
		t.Fatal("Tab and Enter did not turn to somebody else")
	}
}

func TestTavernQuietAndCrowded(t *testing.T) {
	gs := tavernVisit(t)
	gs.tavernRumor = tavern.PickRumor(gs.economyCfg, nil, nil, gs.dockTown, nil, 0)
	gs.localWreck().recovered = true
	gs.company.Spyglass = 1
	gs.quiet = []quietWater{{Beaten: "Silas Crane", Ports: gs.pirates[0].Ports}}
	if g, ok := gs.pirateTalk(); !ok || !strings.Contains(g.says, "Silas Crane is beaten") {
		t.Fatalf("nobody says the pirate is beaten: %+v", g)
	}
	checkTavern(t, gs)
	gs.pirates, gs.quiet = nil, nil
	gs.company.book.ByID(people.Bobbin).Regard = people.EnemyAt // Asks you for nothing.
	if g := gs.tavernTalk(); len(gs.tavernGuests()) != 1 || !g.offer.disabled || g.hook != "Has no news today" {
		t.Fatal("only the barkeep should be here, with nothing to mark")
	}
	checkTavern(t, gs)

	good := gs.dockTown.Industry().Demand
	gs.hold.Cargo.Add(good, contrabandLot)
	gs.contrabandOpen = true
	checkTavern(t, gs)
	gs.handleKeyPress("R")
	if !gs.contrabandOpen {
		t.Fatal("sold unseen cargo")
	}
	tryLuck(t, gs, true)
	if gs.contrabandOpen || gs.hold.Cargo.Amount(good) != 0 || gs.notoriety != 0 {
		t.Fatal("the stranger did not take the crates")
	}
	if gs.tavernTalk().seat != barkeepSeat {
		t.Fatal("the stranger should be gone")
	}
}

// Every face drawn in the room needs a mask, and must not be an officer's.
func TestTavernFaces(t *testing.T) {
	gs := tavernVisit(t)
	for _, port := range gs.towns.GetTowns() {
		gs.dockTown, gs.tavernVisited = &port, false
		gs.openTavern()
		checkTavern(t, gs)
		if n := len(gs.tavernGuests()); n > 5 {
			t.Errorf("%d people crowd %s", n, port.GetName())
		}
		seen := map[int]bool{}
		cast := gs.tavernCast()
		if cast != gs.tavernCast() {
			t.Fatalf("faces in %s change", port.GetName())
		}
		for _, g := range gs.tavernGuests() {
			cell := cast[g.seat]
			if seen[cell] {
				t.Errorf("two people in %s share a face", port.GetName())
			}
			seen[cell] = true
			for _, officer := range gs.portraits {
				if officer == cell {
					t.Errorf("the %s in %s looks like someone you can hire", g.name, port.GetName())
				}
			}
		}
	}
	for _, name := range teachers {
		if len(teacherFaces[name]) == 0 {
			t.Errorf("%s has no face", name)
		}
	}
	for _, faces := range tavernFaces {
		for _, cell := range faces {
			if b := tavernCutout(cell).Bounds(); b.Empty() || b.Dx() != b.Dy() {
				t.Fatalf("face %d is cut to %v", cell, b)
			}
		}
	}
}
