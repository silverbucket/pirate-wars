package game

import (
	"image"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// A crew where every page of the crew screen has something on it.
func fullCrewVoyage(t *testing.T) *GameState {
	t.Helper()
	gs := crewVoyage(t, 3)
	c := &gs.company
	for range economy.TicksPerMonth {
		gs.processTick()
	}
	c.hero(1).Post, c.hero(2).Post = bosun, firstMate
	c.hero(1).FavorDone, c.hero(2).FavorDone = true, true
	c.hero(1).Profile.HelmTiles = helmGoal
	lost := gs.recruits[7]
	c.Memorial = []memorialEntry{{Home: lost.Home, Share: lost.Share, Tick: 200, XP: 2, Age: 40, Name: lost.Name, Background: lost.Background, Post: "Gunner"}}
	c.Away = gs.recruits[6]
	c.Away.Post = gunner
	setTrust(c, &c.Away, 3)
	port := gs.adjacentDockTown()
	gs.fleet = tradeSloop{Port: port.GetID(), Destination: port.GetID(), Units: 0, Good: economy.GoodRum}
	gs.job = courierJob{}
	return gs
}

func buttonRect(gs *GameState, label string) (image.Rectangle, bool) {
	for _, b := range gs.buttons {
		if b.label == label && b.enabled {
			return b.rect, true
		}
	}
	return image.Rectangle{}, false
}

// Every page opens from the crew screen with the keyboard and closes back
// to it with one or two presses of Escape.
func TestCrewPagesOpenAndCloseByKeyboard(t *testing.T) {
	gs := fullCrewVoyage(t)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	for _, tc := range []struct {
		name string
		keys []string
		page companyPage
		up   int
	}{
		{"officer", []string{"Enter"}, personPage, 1},
		{"next officer", []string{"Enter", "Right"}, personPage, 1},
		{"post from an officer", []string{"Enter", "P"}, postPage, 1},
		{"change post", []string{"P"}, postPage, 1},
		{"vacant post", []string{"Right", "Enter"}, postPage, 1},
		{"captain by arrows", []string{"Up", "Enter"}, captainPage, 1},
		{"back down to the posts", []string{"Up", "Down", "Enter"}, personPage, 1},
		{"captain", []string{"C"}, captainPage, 1},
		{"sloop", []string{"Left", "Left", "Enter"}, sloopPage, 1},
		{"remembered", []string{"M"}, memorialPage, 1},
		{"supper", []string{"Right", "Right", "Enter", "Space"}, supperPage, 2},
	} {
		press("K")
		if ViewType != world.ViewTypeCrew || gs.companyPage != crewPage {
			t.Fatal(tc.name, "did not start from the crew")
		}
		press(tc.keys...)
		if gs.companyPage != tc.page {
			t.Errorf("%s opened page %d, want %d", tc.name, gs.companyPage, tc.page)
		}
		checkChoiceLayout(t, gs, gs.crewScreen())
		for range tc.up {
			if gs.companyPage == crewPage {
				t.Error(tc.name, "closed early")
			}
			press("Escape")
		}
		if gs.companyPage != crewPage || ViewType != world.ViewTypeCrew {
			t.Error(tc.name, "did not close back to the crew")
		}
		press("Escape")
		if ViewType != world.ViewTypeMainMap {
			t.Fatal(tc.name, "did not return to sea")
		}
	}
	// K leaves from any depth.
	press("K", "Enter", "P", "K")
	if ViewType != world.ViewTypeMainMap {
		t.Fatal("K should return to sea from every page")
	}
	press("K", "G", "Escape")
	if ViewType != world.ViewTypeCrew {
		t.Fatal("the journal should lead back to the crew")
	}
}

func TestCrewPagesOpenAndCloseByPointer(t *testing.T) {
	gs := fullCrewVoyage(t)
	gs.handleKeyPress("K")
	tapRect := func(r image.Rectangle) { gs.tap(r.Min.X+4, r.Min.Y+4) }
	n := len(gs.crewCardList())
	if n != len(posts)+2 {
		t.Fatalf("%d cards", n)
	}
	want := []companyPage{personPage, postPage, personPage, personPage, postPage, captainPage, sloopPage}
	for i := range n {
		targets := gs.overlayCardTargets(gs.crewScreen())
		if len(targets) != n {
			t.Fatalf("%d of %d cards can be tapped", len(targets), n)
		}
		tapRect(targets[i].rect)
		if gs.companyPage != want[i] {
			t.Fatalf("card %d opened page %d, want %d", i, gs.companyPage, want[i])
		}
		r, ok := buttonRect(gs, "Back (Esc)")
		if !ok {
			t.Fatalf("no way back from card %d", i)
		}
		tapRect(r)
		if gs.companyPage != crewPage {
			t.Fatalf("card %d did not close back to the crew", i)
		}
	}
	// Give an empty post to somebody with the pointer alone.
	tapRect(gs.overlayCardTargets(gs.crewScreen())[1].rect)
	tapRect(gs.overlayCardTargets(gs.crewScreen())[1].rect)
	if gs.company.holder(gunner) != gs.company.hero(1) || gs.companyPage != crewPage {
		t.Fatal("pointer did not change the post", postMap(&gs.company))
	}
	r, ok := buttonRect(gs, "Back to sea (K)")
	if !ok {
		t.Fatal("no way back to sea")
	}
	tapRect(r)
	if ViewType != world.ViewTypeMainMap {
		t.Fatal("still on the crew screen")
	}
}

// You head the crew: above everybody, and bigger than any officer.
func TestCaptainHeadsTheCrew(t *testing.T) {
	gs := fullCrewVoyage(t)
	gs.handleKeyPress("K")
	cards := gs.crewCards(image.Rect(0, 0, overlayWidth-2*overlayPadding, gs.crewBoardHeight()))
	you := cards[captainCard].rect
	for i, card := range cards {
		if i != captainCard && (card.rect.Min.Y < you.Max.Y || card.rect.Dx() >= you.Dx()) {
			t.Errorf("card %d at %v is not below the captain at %v", i, card.rect, you)
		}
	}
	var order []int
	gs.crewIndex = captainCard
	for range len(cards) {
		order = append(order, gs.crewIndex)
		gs.moveCrew("Right")
	}
	if !slices.Equal(order, []int{captainCard, 0, 1, 2, 3, 4, firstSpare}) || gs.crewIndex != captainCard {
		t.Fatal("Right does not read the page from the top", order)
	}
	gs.moveCrew("Left")
	if gs.crewIndex != firstSpare {
		t.Fatal("Left does not wrap to the last card")
	}
	// Every figure has to fit beside the portrait.
	room := (you.Dx()-captainSize-22)/4 - 8
	for _, tc := range []struct{ food, wounded, sick, gold, arrears, morale int }{
		{8, 0, 0, 500, 0, 100}, {0, 5, 5, 0, 99, 5}, {4, 0, 9, 9, 0, 30}, {1, 9, 0, 200, 99, 60},
	} {
		gs.stores.Food, gs.stores.Arrears, gs.stores.Morale = tc.food, tc.arrears, tc.morale
		gs.company.Wounded, gs.company.Sick, gs.hold.Gold = tc.wounded, tc.sick, tc.gold
		for _, cell := range gs.crewBand() {
			if gfx.TextWidthFace(cell.detail, gfx.FaceMedium()) > room || gfx.TextWidthFace(cell.value, gfx.FaceTitle()) > room {
				t.Errorf("%s does not fit %d pixels: %q, %q", cell.label, room, cell.value, cell.detail)
			}
		}
	}
}

func TestCrewCardsStayInsideTheWindow(t *testing.T) {
	gs := crewVoyage(t, 7)
	gs.handleKeyPress("K")
	seen := map[int]bool{}
	for range 2 * len(gs.crewCardList()) {
		panel, _ := gs.overlayPanel(gs.crewScreen())
		cards := gs.overlayCardTargets(gs.crewScreen())
		for i, card := range cards {
			if !card.rect.In(panel) || !panel.In(overlayRegion()) {
				t.Fatalf("card %d at %v leaves the panel %v", i, card.rect, panel)
			}
			for _, other := range cards[:i] {
				if card.rect.Overlaps(other.rect) {
					t.Fatal("cards overlap")
				}
			}
		}
		if card := gs.selectedCard(); card.index >= 0 {
			seen[card.index] = true
		}
		gs.handleKeyPress("Right")
	}
	if len(seen) != 7 {
		t.Fatalf("keyboard reached %d of 7 officers", len(seen))
	}
}

// An untreated wound, an unspent helm skill and two letters all want room on
// one page. The story must keep at least one entry.
func TestBusyQuartermasterPage(t *testing.T) {
	gs := crewVoyage(t, 1)
	givePost(gs, 0, quartermaster)
	h := gs.company.hero(0)
	h.Profile.HelmTiles = helmGoal
	h.Profile.Health, h.Profile.TreatBy = 20, economy.TicksPerMonth
	gs.handleKeyPress("K")
	gs.selectOfficer(0)
	gs.handleKeyPress("Enter")
	if gs.companyPage != personPage || len(gs.letterRows()) == 0 {
		t.Fatal("expected the Quartermaster beside a port with letters")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	for _, key := range []string{"K", "Enter", "K"} {
		gs.handleKeyPress(key)
	}
	gs.openPerson(0)
	checkChoiceLayout(t, gs, gs.crewScreen())
	h.Profile.TreatBy = 0
	checkChoiceLayout(t, gs, gs.crewScreen())
	h.Profile.TreatBy = economy.TicksPerMonth
	gs.stores.Food = 0
	gs.handleKeyPress("X")
	if h.Profile.TreatBy != 0 && gs.activeNotice() != noTreatment {
		t.Fatal("no reason given for refusing treatment")
	}
}

func TestPrintedNumbersExistOnTheKeyboard(t *testing.T) {
	digits := []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4, ebiten.KeyDigit5, ebiten.KeyDigit6, ebiten.KeyDigit7, ebiten.KeyDigit8, ebiten.KeyDigit9}
	km := crewKeyMap()
	for i, key := range digits {
		name := keyName(key, false)
		if !slices.ContainsFunc(km, func(item keyItem) bool { return slices.Contains(item.key, name) }) {
			t.Errorf("choice %d has no working key", i+1)
		}
	}
}

func TestPromotionExplainsAFullShip(t *testing.T) {
	gs := crewVoyage(t, 3)
	c := &gs.company
	c.Training, c.Teacher = trainingGoal, c.Captain
	gs.handleKeyPress("K")
	find := func() overlayAction {
		for _, a := range gs.crewScreen().rows[1].buttons {
			if a.label == "Promote (H)" {
				return a
			}
		}
		t.Fatal("no Promote button")
		return overlayAction{}
	}
	if a := find(); !a.disabled || !strings.Contains(a.disabledReason, "Only 3 officers fit") {
		t.Fatal("a full ship should say why")
	}
	// Every button at once still fits the panel.
	c.hero(1).Profile.Health, c.hero(1).Profile.TreatBy = 20, economy.TicksPerMonth
	checkChoiceLayout(t, gs, gs.crewScreen())
	c.Officers = c.Officers[:2]
	if find().disabled {
		t.Fatal("could not promote with room aboard")
	}
	gs.handleKeyPress("H")
	if len(c.Officers) != 3 || gs.companyPage != personPage {
		t.Fatal("promotion failed")
	}
}
