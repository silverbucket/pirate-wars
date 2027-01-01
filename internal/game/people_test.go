package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/people"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// testdata/voyage-f11-people.sav was written by the last build before format
// 12. Officers are aboard, ashore, on the sloop and commanding a merchant ship.
func TestOldTrustBecomesOneRegard(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 1)
	if err := gs.loadVoyage("testdata/voyage-f11-people.sav"); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		c := &gs.company
		want := map[int]int{0: -40, 1: -40, 2: 40, 3: -40, 4: 40, 6: -40}
		if len(c.people()) != len(want) {
			t.Fatalf("%d officers", len(c.people()))
		}
		for _, h := range c.people() {
			if c.regard(h) != want[h.Home] {
				t.Errorf("%s has regard %d, want %d", h.Name, c.regard(h), want[h.Home])
			}
			if c.trustLabel(h) == "Betrayed" != (want[h.Home] == -40) {
				t.Errorf("%s is %s", h.Name, c.trustLabel(h))
			}
		}
		// Her captain's feelings were a second number until now.
		if r := gs.relationWith(gs.npcs.GetByID(c.Former.Ship)); r.ID != people.OfficerID(4) || r.Regard != 40 {
			t.Errorf("the former officer's ship is commanded by %+v", r)
		}
		if gs.missesLeft() != 3 {
			t.Errorf("the sloop waits %d paydays, want 3", gs.missesLeft())
		}
	}
	check()
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || !reflect.DeepEqual(next.company.book, gs.company.book) {
		t.Fatal("the book changed on reload", err)
	}
	gs = next
	check()
}

func TestOfficerReturnsAsTheSamePerson(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthByDiver(t, gs)
	press(gs, "Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter")
	c := &gs.company
	h := c.Officers[1]
	id := people.OfficerID(h.Home)
	if c.regard(&h) != favourRegard {
		t.Fatalf("a favour earned %d", c.regard(&h))
	}
	press(gs, "L")
	touch(t, gs, "Part ways")
	gs.closeDock()
	gs.paused = false
	for range economy.TicksPerMonth {
		gs.processTick()
	}
	gs, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	c = &gs.company
	ship := gs.npcs.GetByID(c.Former.Ship)
	p := c.book.ByID(id)
	if ship == nil || gs.relationWith(ship).ID != id || p.Regard != favourRegard || p.Kindness.What != people.Favour || p.Calling != people.Captain || len(c.book.People) != 4 {
		t.Fatalf("%+v is not the officer who left", p)
	}

	// What you do to the captain is what the officer remembers.
	gs.rememberSeizure(ship)
	gs.rememberSeizure(ship)
	if c.regard(&c.Former.Hero) != favourRegard-50 || c.trustLabel(&c.Former.Hero) != "Resentful" || len(c.book.People) != 4 {
		t.Fatalf("the officer has regard %d after you robbed them", c.regard(&c.Former.Hero))
	}

	recruit := gs.recruits[h.Home-1]
	gs.loseTrader(ship)
	gs, err = gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if gs.company.Former.Hero.Name != "" || gs.canHire(recruit) {
		t.Fatal("an officer who drowned can be hired again")
	}
}

func TestPayMovesRegardWithinItsShare(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	h := c.hero(0)
	h.FavorDone = true
	gs.kindness(h, people.Favour, favourRegard)
	for range 9 {
		gs.rememberPay(true)
	}
	if c.regard(h) != favourRegard+mostPayLift {
		t.Fatalf("pay lifted regard to %d", c.regard(h))
	}
	for range 9 {
		gs.rememberPay(false)
	}
	if c.regard(h) != favourRegard-mostPayLoss || c.who(h).Injury.What != people.MissedPay {
		t.Fatalf("missed pay cut regard to %d", c.regard(h))
	}
	h.Vouched, h.Promise = true, payPromise{State: promised}
	gs.resolvePromises(resented)
	gs.rememberPay(true)
	if c.regard(h) != brokenRegard || c.trustLabel(h) != "Betrayed" {
		t.Fatalf("wages mended a broken promise: %d", c.regard(h))
	}
}

// The sloop's captain settled how long to wait for wages before sailing.
// Breaking their promise meanwhile must not strand the save.
func TestBrokenPromiseToTheSloopLoads(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 1)
	if err := gs.loadVoyage("testdata/voyage-f11-people.sav"); err != nil {
		t.Fatal(err)
	}
	h := &gs.company.Away
	setTrust(&gs.company, h, 3)
	h.Vouched, h.Promise = true, payPromise{State: promised}
	gs.resolvePromises(resented)
	if gs.company.regard(h) != brokenRegard || gs.missesLeft() != 3 {
		t.Fatalf("regard %d, %d paydays left", gs.company.regard(h), gs.missesLeft())
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestSuccessorInheritsTheCrewAndNobodyElse(t *testing.T) {
	gs := postCrossing(t)
	c := &gs.company
	c.Officers = append(c.Officers, gs.recruits[0], gs.recruits[1])
	next, betrayed, cared := c.hero(0), c.hero(1), c.hero(2)
	next.Post = firstMate
	setTrust(c, next, 1)
	betrayed.FavorDone, betrayed.Vouched, betrayed.Promise = true, true, payPromise{State: resented}
	c.enlist(betrayed).Regard = brokenRegard
	cared.CaredBy[0] = true
	setTrust(c, cared, 1)
	trader := gs.hailTarget()
	gs.rememberSeizure(trader)
	gs.loseCaptain()
	if c.book.ByID(people.OfficerID(0)) != nil || gs.relationWith(trader).Regard != 0 {
		t.Fatal("the new captain inherited a stranger's grudge")
	}
	if got := [2]int{c.regard(c.hero(0)), c.regard(c.hero(1))}; got != [2]int{favourRegard, paidRegard} {
		t.Fatalf("the crew's regard is %v", got)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

// Losing the care they owed the late captain can't push somebody past the
// bottom of the scale, where the save would no longer load.
func TestSuccessionKeepsRegardOnTheScale(t *testing.T) {
	gs := postCrossing(t)
	c := &gs.company
	c.Officers = append(c.Officers, gs.recruits[0])
	c.hero(0).Post = firstMate
	h := c.hero(1)
	h.CaredBy[0] = true
	c.enlist(h).Regard = -people.MostRegard
	gs.loseCaptain()
	if got := c.regard(c.hero(0)); got != -people.MostRegard {
		t.Fatalf("regard %d", got)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}
