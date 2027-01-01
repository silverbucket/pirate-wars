package game

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/world"
)

// ableCaptain meets blows late, strikes openings and goes for the ringleader.
func ableCaptain(g *mutiny.Fight) mutiny.Orders {
	c, at := g.You, g.Pike
	if m := g.Threat(); m != nil {
		return mutiny.Orders{Block: m.Wind < .25}
	}
	if g.Haul != nil && g.Haul.On {
		at = g.Haul.By[0]
	}
	var o mutiny.Orders
	if mutiny.Dist(c.Vec, at.Vec) > 44 {
		o.X, o.Y = at.X-c.X, at.Y-c.Y
		if (c.X < mutiny.Rail) != (at.X < mutiny.Rail) { // by the nearer ladder
			l := mutiny.Ladders[btoi(math.Abs(c.Y-mutiny.Ladders[1]) < math.Abs(c.Y-mutiny.Ladders[0]))]
			if o.Y = 0; math.Abs(c.Y-l) > 14 {
				o.X, o.Y = 0, l-c.Y
			}
		}
	}
	o.Strike = at != g.Pike || g.Open() || g.Counter > 0
	o.Fresh = o.Strike
	return o
}

func standStill(*mutiny.Fight) mutiny.Orders { return mutiny.Orders{} }

// playBrawl fights through the game's own loop until done says stop, or for
// three minutes.
func playBrawl(gs *GameState, player func(*mutiny.Fight) mutiny.Orders, done func(*brawl) bool) {
	if gs.brawl.state == brawlReady {
		gs.handleKeyPress("Enter")
	}
	for range 3 * 60 * 60 {
		b := gs.brawl
		if b.state == brawlOver || done != nil && done(b) {
			return
		}
		b.orders = player(b.fight)
		gs.advanceTravel(60)
	}
}

// loseMutiny empties the crew's morale and stands by while they take the ship.
func loseMutiny(gs *GameState) {
	gs.stores.Morale = 0
	gs.checkLoss()
	playBrawl(gs, standStill, nil)
	gs.handleKeyPress("Enter")
}

// winMutiny finds a fight the able captain wins in practice, then wins it.
func winMutiny(t *testing.T, gs *GameState) {
	t.Helper()
	real := gs.brawl
	crew := real.fight.Crew
	for crew.Seed = 1; crew.Seed < 40; crew.Seed++ {
		trial := newBrawl(crew)
		trial.practice = true
		gs.brawl = trial
		playBrawl(gs, ableCaptain, nil)
		if gs.brawl = real; trial.fight.Ending == mutiny.Won {
			real.fight = mutiny.New(crew)
			playBrawl(gs, ableCaptain, nil)
			return
		}
	}
	t.Fatal("the able captain never won")
}

// atSea is a career under way, with a folder of its own.
func atSea(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	press(gs, "N", "Enter", "Enter")
	ViewType = world.ViewTypeMainMap
	return gs
}

func TestWinningAMutinyKeepsTheShip(t *testing.T) {
	gs := atSea(t)
	c := &gs.company
	for _, h := range gs.recruits[1:3] {
		c.Officers = append(c.Officers, h)
	}
	loyal, turned := c.Officers[1].Name, c.Officers[2].Name
	c.Officers[1].XP, c.Officers[1].FavorDone = 6, true
	setTrust(c, &c.Officers[1], 3)
	setTrust(c, &c.Officers[2], -3)
	hands, gold := c.Hands, gs.hold.Gold
	gs.stores.Morale, gs.stores.Arrears = 0, 9
	gs.checkLoss()
	b := gs.brawl
	if ViewType != world.ViewTypeBrawl || b.leader == nil || b.leader.Name != turned || len(b.friends) == 0 || b.friends[len(b.friends)-1].Name != loyal {
		t.Fatalf("view %d, sides %+v", ViewType, b)
	}
	winMutiny(t, gs)
	if gs.stores.Morale != lowMorale || gs.stores.Arrears != 9 || gs.hold.Gold != gold || c.Hands != hands || gs.loss.months != 0 {
		t.Fatalf("after winning: %+v, %d hands, %+v", gs.stores, c.Hands, gs.loss)
	}
	aboard := func(name string) bool {
		return slices.ContainsFunc(c.Officers, func(h officer) bool { return h.Name == name })
	}
	if aboard(turned) || !aboard(loyal) {
		t.Fatal("the ringleader should leave, and only the ringleader")
	}
	if len(c.Memorial) > 0 {
		t.Fatal("nobody dies in a mutiny")
	}
	gs.handleKeyPress("Enter")
	if ViewType != world.ViewTypeMainMap || gs.brawl != nil {
		t.Fatal("no way back to sea")
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestLosingAMutinyLosesTheShip(t *testing.T) {
	gs := atSea(t)
	loseMutiny(gs)
	if ViewType != world.ViewTypeLoss || gs.loss.months != 3 || gs.loss.wreck {
		t.Fatalf("view %d, loss %+v", ViewType, gs.loss)
	}
}

// Quitting must not undo a mutiny. The fight starts again on the way back in.
func TestAMutinySurvivesASave(t *testing.T) {
	gs := atSea(t)
	gs.stores.Morale = 0
	gs.stores.Heard = true
	gs.checkLoss()
	if !gs.worthSaving() {
		t.Fatal("a mutiny under way was not worth saving")
	}
	press(gs, "ctrl+q", "Y")
	if !gs.quitting {
		t.Fatal("did not quit")
	}
	again := atTitle(t, gs.saves.dir, 1)
	press(again, "Enter")
	if ViewType != world.ViewTypeBrawl || again.brawl == nil || again.brawl.practice {
		t.Fatalf("view %d after reload", ViewType)
	}
}

func TestPractisingAMutinyChangesNothing(t *testing.T) {
	gs := atSea(t)
	ViewType = world.ViewTypeTitle
	gs.beginDuel()
	press(gs, "M", "1")
	stores, hands := gs.stores, gs.company.Hands
	playBrawl(gs, standStill, nil)
	if b := gs.brawl; !b.practice || b.pick != 0 || b.fight.Ending == mutiny.Won {
		t.Fatalf("practice: %+v", b)
	}
	press(gs, "Escape")
	if ViewType != world.ViewTypeTitle || gs.brawl != nil || gs.stores != stores || gs.company.Hands != hands || gs.loss.months != 0 {
		t.Fatal("practice left a mark")
	}
}

func TestTheMeetingCountsEveryHand(t *testing.T) {
	gs := atSea(t)
	c := &gs.company
	c.Hands = 45
	c.Officers = append(c.Officers, gs.recruits[1:5]...)
	for i := range c.Officers {
		c.Officers[i].XP, c.Officers[i].FavorDone = 6, true
		setTrust(c, &c.Officers[i], 3)
	}
	ViewType = world.ViewTypeMutiny
	s := gs.mutinyScreen()
	checkChoiceLayout(t, gs, s)
	var words []string
	for _, r := range s.rows {
		words = append(words, r.text)
	}
	if _, below := gs.mutinySides(); below == 0 || !strings.Contains(strings.Join(words, " "), "The other "+handCount(below)+" stay below.") {
		t.Fatalf("%d below: %q", below, words)
	}
}

// Pointing at somebody finds them however far the deck has tipped.
func TestPointingFollowsTheTiltedDeck(t *testing.T) {
	gs := atSea(t)
	gs.practiseBrawl(0)
	b := gs.brawl
	b.tip = 1
	b.view = b.camera(false).geo
	want := mutiny.Vec{X: 60, Y: 190}
	x, y := b.view.Apply(want.X, want.Y)
	if got := b.onDeck(image.Pt(int(x), int(y))); mutiny.Dist(got, want) > 2 {
		t.Fatalf("pointed at %v, found %v", want, got)
	}
}

func TestPausingAMutinyStopsIt(t *testing.T) {
	gs := atSea(t)
	gs.practiseBrawl(0)
	playBrawl(gs, standStill, func(b *brawl) bool { return b.fight.T > 1 })
	press(gs, "P")
	at := gs.brawl.fight.T
	for range 60 {
		gs.advanceTravel(60)
	}
	if gs.brawl.fight.T != at {
		t.Fatal("the fight went on without you")
	}
	press(gs, "P", "ctrl+q", "Escape")
	if !gs.brawl.paused {
		t.Fatal("the quit question should leave the fight paused")
	}
}
