package game

import (
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/beach"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// playBeach brings the ship in through the game's own loop, then runs then on
// the sand. A captain who isn't able leaves her at full sail.
func playBeach(gs *GameState, able bool, then func(*GameState)) {
	b := gs.beach
	for range 60 * 90 {
		if b.state == beachWalk {
			break
		}
		if b.state == beachRunIn {
			if b.wheel = b.land.Pilot(); !able {
				b.land.Sail = beach.FullSail
			}
		}
		gs.advanceBeach(60)
	}
	if then != nil {
		then(gs)
	}
	gs.refreshActionBar()
}

// walkTo goes up to somebody the way a click does.
func walkTo(gs *GameState, w beach.Who) bool {
	b := gs.beach
	f := b.person(w)
	if f == nil {
		return false
	}
	b.walkTo(beach.Vec{}, w)
	for range 60 * 25 {
		if gs.advanceBeach(60); b.talking == w {
			return true
		}
		if len(b.way) == 0 { // they were still walking
			b.walkTo(beach.Vec{}, w)
		}
	}
	return false
}

func strollTo(gs *GameState, to beach.Vec) {
	b := gs.beach
	b.walkTo(to, "")
	for range 60 * 25 {
		if gs.advanceBeach(60); len(b.way) == 0 {
			return
		}
	}
}

func lightFire(gs *GameState) {
	b := gs.beach
	for _, at := range b.ground.Wood {
		strollTo(gs, at)
	}
	strollTo(gs, beach.Vec{X: b.ground.Fire.X, Y: b.ground.Fire.Y + 22})
	for b.more() {
		gs.handleKeyPress("Enter")
	}
	gs.handleKeyPress("Enter")
}

// besideBeach is a voyage with two ships beside the nearest quiet beach.
func besideBeach(t testing.TB, seed uint64) (*GameState, *prizeShip) {
	t.Helper()
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	ViewType = world.ViewTypeMainMap
	gs.company.Hands = 14
	p := &prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(ship.Brig)}
	gs.manPrize(p, "a trader")
	gs.takeCommand(p) // your sloop is now the spare
	if gs.inScene() {
		t.Fatal("the officer must wait until you're back at the helm")
	}
	ViewType, gs.paused = world.ViewTypeMainMap, false
	gs.processTick()
	return gs, p
}

func sailTo(t testing.TB, gs *GameState, site common.Coordinates) {
	t.Helper()
	for _, at := range gs.world.GetAdjacentCoords(site) {
		if gs.world.IsPassableByBoat(at) && gs.world.InOcean(at) {
			gs.player.SetPos(at)
			gs.player.SetSail(sailing.SailFurled)
			gs.clearCourse()
			for _, p := range gs.prizes {
				p.Position = gs.waterNear(at, p.ID)
			}
			gs.paused = false
			return
		}
	}
	t.Fatal("no water beside the beach")
}

// Every chart must have somewhere to put her, not too far from where you start.
func TestQuietBeaches(t *testing.T) {
	for seed := range uint64(12) { // one at a time, since they share the last chart
		gs := newVoyage(zap.NewNop().Sugar(), seed+1)
		at, ok := gs.nearestQuietBeach()
		if !ok || !gs.quietBeach(at) {
			t.Fatalf("chart %d has no quiet beach", seed+1)
		}
		t.Logf("chart %d: nearest quiet beach is %s", seed+1, tileBearing(gs.player.GetPos(), at))
	}
}

// Whoever you turn down still gets to answer you before they walk off.
func TestTheyAnswerBeforeTheyGo(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, key := range []string{"Tab", "Shift+Tab"} {
		for _, who := range []beach.Who{beach.Mags, beach.Tobias} {
			gs := newVoyage(zap.NewNop().Sugar(), 42)
			gs.practiseBeach()
			gs.handleKeyPress("Enter")
			playBeach(gs, true, nil)
			gs.handleKeyPress("B")
			gs.handleKeyPress("Enter")
			walkTo(gs, who)
			for gs.beach.more() {
				gs.handleKeyPress("Enter")
			}
			gs.refreshActionBar()
			press(gs, "1", "2")
			if len(gs.beach.choices()) != 2 {
				t.Fatal("a number answered for the captain")
			}
			press(gs, key, "Enter")
			for range 60 * 4 {
				gs.advanceBeach(60)
			}
			if b := gs.beach; b.talking != who || len(b.pages) == 0 || b.village.Open() != nil {
				t.Errorf("answer %s: %q is talking, not %s", key, b.talking, who)
			}
			strollTo(gs, gs.beach.ground.Boat)
			if gs.beach.talking == who {
				t.Errorf("answer %s: %s never stops talking", key, who)
			}
		}
	}
}

// She counts from the moment she touches, so a save made then must hold the
// place where she comes to rest.
func TestSaveWhileSheSlides(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs, p := besideBeach(t, 42)
	gs.sceneAge = 1000
	gs.chooseScene(0)
	site, _ := gs.markedBeach()
	sailTo(t, gs, site)
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Enter")
	b := gs.beach
	for range 60 * 90 {
		if gs.tavern != nil {
			break
		}
		b.wheel = b.land.Pilot()
		gs.advanceBeach(60)
	}
	if gs.tavern == nil || b.land.State != beach.Sliding {
		t.Fatalf("the %s never touched", p.Name)
	}
	saved := reloaded(t, gs).tavern.Village.At
	ViewType = world.ViewTypeBeach
	playBeach(gs, true, nil)
	if b.land.State != beach.Ashore || saved != b.land.Vec {
		t.Errorf("saved at %+v, but she came to rest at %+v", saved, b.land.Vec)
	}
}

func TestTavern(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs, p := besideBeach(t, 42)
	if ViewType != world.ViewTypeScene || gs.scene.Kind != askBeach {
		t.Fatalf("moving to a new ship must raise the old one, not %v in view %d", gs.scene.Kind, ViewType)
	}
	page := gs.currentScenePage()
	if len(page.choices) != 3 {
		t.Fatalf("%d choices", len(page.choices))
	}
	for _, c := range page.choices {
		if c.disabled != "" {
			t.Errorf("%s: %s", c.label, c.disabled)
		}
	}
	gs = reloaded(t, gs)
	p = gs.prizes[0]
	gs.sceneAge = 1000
	gs.chooseScene(0)
	site, ok := gs.markedBeach()
	if !ok || p.Order != withYou || ViewType != world.ViewTypeMainMap {
		t.Fatalf("promising her a beach left %+v, order %d", gs.oldShip, p.Order)
	}
	gs = reloaded(t, gs)
	p = gs.prizes[0]
	sailTo(t, gs, site)

	// Looking costs nothing, and neither does turning away.
	hands, name := gs.company.Hands, p.Name
	gs.handleKeyPress("Enter")
	if ViewType != world.ViewTypeBeach || gs.beach.state != beachBrief {
		t.Fatalf("Enter beside the beach opened view %d", ViewType)
	}
	gs.handleKeyPress("Enter")
	for range 90 {
		gs.advanceBeach(60)
	}
	gs.handleKeyPress("Escape")
	if len(gs.prizes) != 1 || gs.company.Hands != hands || gs.tavern != nil || ViewType != world.ViewTypeMainMap {
		t.Fatal("turning her away before she touched must cost nothing")
	}

	gs.paused = false
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Enter")
	playBeach(gs, true, nil)
	if gs.tavern == nil || len(gs.prizes) != 0 || gs.company.Hands != hands-founders || gs.tavern.Village.Ship != name || !gs.company.valid() {
		t.Fatalf("founding left %d prizes, %d of %d hands, tavern %+v", len(gs.prizes), gs.company.Hands, hands, gs.tavern)
	}
	if gs.beach.state != beachWalk {
		t.Fatalf("state %d after landing", gs.beach.state)
	}
	for _, w := range append(beach.Founders[:], theOfficer) {
		if !walkTo(gs, w) {
			t.Fatalf("could not reach %s from %+v", w, gs.beach.you.Vec)
		}
	}
	lightFire(gs)
	if !gs.tavern.Village.Lit {
		t.Fatal("the fire won't light")
	}
	gs.handleKeyPress("B")
	if ViewType != world.ViewTypeMainMap || gs.beach != nil {
		t.Fatal("B must take you back aboard")
	}
	heading := gs.tavern.Village.Heading
	gs = reloaded(t, gs)
	if v := gs.tavern.Village; !v.Lit || len(v.Met) < 4 || v.Heading != heading {
		t.Fatalf("saved tavern %+v", v)
	}

	// The same week is still the same visit.
	gs.paused = false
	gs.handleKeyPress("Enter")
	if gs.tavern.Village.Visits != 0 {
		t.Fatal("nothing can have changed yet")
	}
	gs.handleKeyPress("Escape")

	gs.clock = economy.ClockAt(gs.clock.CurrentTick() + 3*economy.TicksPerMonth)
	gs.paused = false
	gs.handleKeyPress("Enter")
	if v := &gs.tavern.Village; v.Visits != 1 || v.Open() == nil {
		t.Fatalf("three months later: %+v", v)
	}
	if !walkTo(gs, beach.Tobias) {
		t.Fatal("could not reach Tobias")
	}
	for gs.beach.more() {
		gs.handleKeyPress("Enter")
	}
	at := beachChoice(1).Min
	gs.refreshActionBar()
	gs.tap(at.X+10, at.Y+10)
	if v := &gs.tavern.Village; !v.Look().Keel || v.Sore(beach.Mags) == "" {
		t.Fatalf("giving Tobias the ground left %+v", v.Story)
	}
	for range 60 * 3 { // he walks over to his boat, still talking
		gs.advanceBeach(60)
	}
	if b := gs.beach; b.talking != beach.Tobias || len(b.pages) == 0 || beach.Dist(b.person(beach.Tobias).Vec, b.you.Vec) < 20 {
		t.Errorf("after your answer %q is talking, and Tobias stands at %v with you at %v", b.talking, b.person(beach.Tobias).Vec, b.you.Vec)
	}
	var log []string
	for _, e := range gs.history {
		log = append(log, string(e.Event))
	}
	if s := strings.Join(log, "\n"); !strings.Contains(s, "first hut") || !strings.Contains(s, "for his boat") {
		t.Errorf("the log says nothing of the visit:\n%s", s)
	}
	gs.handleKeyPress("B")
	reloaded(t, gs)
}

func TestOldShipCanBeSoldOrKept(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for i, want := range []prizeOrder{1: toPort, 2: withYou} {
		if i == 0 {
			continue
		}
		gs, p := besideBeach(t, 42)
		p.Order = withYou
		gs.sceneAge = 1000
		gs.chooseScene(i)
		sold := i == 1 && len(gs.prizes) == 0 // they start beside a port
		if p.Order != want && !sold || gs.tavern != nil || !gs.oldShip.Asked {
			t.Errorf("choice %d left order %d", i, p.Order)
		}
		ViewType, gs.paused = world.ViewTypeMainMap, false
		gs.leftOldShip(p)
		gs.askOldShip()
		if gs.inScene() {
			t.Error("the officer must only ask once")
		}
	}
}

// Someone short of hands is told so before they lose anything.
func TestTavernNeedsHands(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs, p := besideBeach(t, 42)
	gs.sceneAge = 1000
	gs.chooseScene(0)
	gs.company.Hands = founders
	p.Hands = 1
	gs.countPrizeHands()
	if reason := gs.foundReason(p); !strings.Contains(reason, "hands stay behind") {
		t.Errorf("reason %q", reason)
	}
	site, _ := gs.markedBeach()
	sailTo(t, gs, site)
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Enter")
	if gs.beach == nil || gs.beach.state != beachBrief {
		t.Error("she must not start in without enough hands")
	}
}

func TestBeachButtonsHoldStill(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.practiseBeach()
	gs.handleKeyPress("Enter")
	playBeach(gs, true, nil)
	for range 6 {
		gs.handleKeyPress("B")
		gs.handleKeyPress("Enter")
		people := gs.beach.village.Here()
		steadyButtons(t, gs, "beach", len(people), func(i int) { walkTo(gs, people[i]) }, func(label string) string {
			switch {
			case strings.HasSuffix(label, "(Enter)") || label == "Say that again":
				return "talk"
			}
			for _, reply := range gs.beach.choices() {
				if label == reply.Label {
					return ""
				}
			}
			return label
		})
	}
	if gs.tavern != nil {
		t.Error("practice must not found a tavern in the voyage")
	}
	gs.handleKeyPress("Escape")
	if ViewType != world.ViewTypeTitle || gs.beach != nil {
		t.Error("Escape must leave practice for the title")
	}
}

func TestBeachFaces(t *testing.T) {
	for who, cells := range beachLooks {
		for _, cell := range cells {
			woman := who != beach.Tobias && who != beach.Pip
			if female := portraits[cell/25].style == common.Feminine; female != woman {
				t.Errorf("%s has face %d", who, cell)
			}
		}
	}
	for seed := range uint64(8) {
		gs := newVoyage(zap.NewNop().Sugar(), seed+1)
		faces := gs.beachFaces()
		var worn []int
		for _, cell := range gs.portraits {
			worn = append(worn, cell)
		}
		for who, cell := range faces {
			if slices.Contains(worn, cell) {
				t.Errorf("seed %d: %s looks like one of the officers", seed+1, who)
			}
		}
	}
}
