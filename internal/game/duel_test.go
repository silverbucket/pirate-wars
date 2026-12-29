package game

import (
	"image"
	"math"
	"reflect"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func startDuel(t *testing.T) *GameState {
	t.Helper()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeTitle
	gs.refreshActionBar()
	t.Cleanup(func() { ViewType = world.ViewTypeMainMap })
	gs.handleKeyPress("B")
	if ViewType != world.ViewTypeBattle || gs.duel == nil {
		t.Fatal("B did not open the practice duel")
	}
	gs.duel.slow = true // the rules' own time, so runDuel can count steps
	return gs
}

func runDuel(gs *GameState, steps int) {
	for range steps * 15 { // four steps a second at 60 updates
		gs.advanceTravel(60)
	}
}

func TestDuelLeavesTheVoyageAlone(t *testing.T) {
	gs := startDuel(t)
	before := gs.snapshot()
	runDuel(gs, 8)
	if gs.duel.now.Step != 0 {
		t.Fatal("the duel ran before the captain was ready")
	}
	gs.handleKeyPress("Space")
	runDuel(gs, 200)
	if gs.duel.now.Step != 200 {
		t.Fatalf("got %d steps, want 200", gs.duel.now.Step)
	}
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("the voyage moved during a duel")
	}
	gs.autosave()
	if gs.worthSaving() {
		t.Fatal("a duel started a career to save")
	}
	gs.handleKeyPress("Escape")
	if ViewType != world.ViewTypeTitle || gs.duel != nil {
		t.Fatal("Esc did not return to the title")
	}
}

// Orders given while paused wait, show on the helm and can be changed.
func TestDuelOrdersWaitForResume(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	start := d.now.You
	for _, key := range []string{"D", "D", "A", "D", "2", "3"} {
		gs.handleKeyPress(key)
	}
	if d.heading() != 2*helmStep || d.trim() != rules.Furled {
		t.Fatalf("helm shows %v at trim %v", d.heading(), d.trim())
	}
	runDuel(gs, 4)
	if d.now.You != start {
		t.Fatal("a paused ship moved")
	}
	gs.handleKeyPress("Space")
	runDuel(gs, 4)
	if d.now.You.Ordered != 2*helmStep || d.now.You.Trim != rules.Furled || d.now.You.Heading <= start.Heading {
		t.Fatalf("orders were lost: %+v", d.now.You)
	}
}

// A held helm turns her the same way right round the compass, however long
// it's held and however often it's tapped.
func TestDuelHelmNeverSwingsBack(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for _, tapping := range []bool{false, true} {
			gs := startDuel(t)
			d := gs.duel
			calm := practiceSetup(0, 0) // a dismasted brig, out of gunshot
			calm.Ships[rules.A].Position.X, calm.Ships[rules.B].Position.X, calm.Ships[rules.B].S = -3, 3, 0
			d.fight, _ = rules.New(calm)
			gs.handleKeyPress("Space")
			turned, last := 0., d.now.You.Heading
			for i := 0; i < 60*90 && turned < 400; i++ {
				if tapping && i%6 == 0 {
					gs.handleKeyPress(map[float64]string{-1: "A", 1: "D"}[side])
				} else if !tapping {
					d.hold(side, i)
				}
				gs.advanceTravel(60)
				moved := side * rules.Turn(last, d.now.You.Heading)
				if moved < 0 {
					t.Fatalf("side %v, tapping %v: she swung back at %v", side, tapping, last)
				}
				turned, last = turned+moved, d.now.You.Heading
			}
			if turned < 400 {
				t.Errorf("side %v, tapping %v: she only turned %.0f degrees", side, tapping, turned)
			}
			t.Logf("side %v, tapping %v: 400 degrees in %.0f s", side, tapping, d.now.Seconds())
			if lead := side * rules.Turn(last, d.heading()); !tapping && lead > helmStep+1 {
				t.Errorf("she'd run on %.0f degrees after letting go", lead)
			}
		}
	}
	gs := startDuel(t)
	for i := range 200 { // planning a turn while paused
		gs.duel.hold(1, i)
	}
	if got := gs.duel.heading(); got != helmLimit {
		t.Errorf("a paused helm held to starboard ordered %v", got)
	}
}

func TestDuelByPointer(t *testing.T) {
	gs := startDuel(t)
	tap := func(r image.Rectangle) { gs.tap(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2) }
	tap(duelHelm(-1))
	if got := gs.duel.heading(); got != 360-helmStep {
		t.Fatalf("port helm ordered %v", got)
	}
	x, y := gs.duel.screen(gs.duel.now.You.Position)
	gs.tap(int(x), int(y)+180)
	if got := gs.duel.heading(); math.Abs(rules.Turn(got, 180)) > 1 {
		t.Fatalf("clicking the water astern ordered %v", got)
	}
	for _, b := range gs.buttons {
		if b.label == "Furl (3)" || b.label == "Resume (Space)" {
			tap(b.rect)
		}
	}
	if gs.duel.trim() != rules.Furled || gs.duel.paused {
		t.Fatal("the sail or resume button did nothing")
	}
}

// Buttons must not cover one another or hang off the window.
func TestDuelButtonsFit(t *testing.T) {
	checkDuelButtons(t, startDuel(t))
}

// When she surrenders, the card says you won and points at a harder fight.
func TestDuelSaysWhoWon(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	d.fight.Step(rules.Orders{}, rules.Orders{Strike: true})
	for range 20 {
		d.step()
	}
	gs.refreshActionBar()
	if title, line := d.ending(); title != "You won!" || !strings.Contains(line, "green captain struck") {
		t.Fatalf("she surrendered and the card says %q, %q", title, line)
	}
	checkDuelButtons(t, gs)
	for _, b := range gs.buttons {
		if (b.style == btnPrimary) != (b.label == "Fight able captain (V)") {
			t.Errorf("%s has the wrong emphasis", b.label)
		}
	}
}

func checkDuelButtons(t *testing.T, gs *GameState) {
	t.Helper()
	for i, b := range gs.buttons {
		if !b.rect.In(image.Rect(0, 0, 1280, 800)) {
			t.Errorf("%s is off the window at %v", b.label, b.rect)
		}
		if menuButtonWidth(b.label) > b.rect.Dx() {
			t.Errorf("%s needs %d pixels, has %d", b.label, menuButtonWidth(b.label), b.rect.Dx())
		}
		for _, other := range gs.buttons[i+1:] {
			if b.rect.Overlaps(other.rect) {
				t.Errorf("%s covers %s", b.label, other.label)
			}
		}
	}
}

// Wall-clock speed is the same whatever the update rate.
func TestDuelClockIgnoresUpdateRate(t *testing.T) {
	for _, tps := range []int{30, 60, 144} {
		gs := startDuel(t)
		gs.handleKeyPress("F")
		gs.handleKeyPress("Space")
		for range tps * 5 {
			gs.advanceTravel(tps)
		}
		if got := gs.duel.now.Step; got != 40 {
			t.Errorf("at %d updates a second five seconds ran %d steps", tps, got)
		}
	}
}

// Both ships stay on the water however far apart they sail, and with reduced
// motion the view holds still between cuts.
func TestDuelViewKeepsBothShips(t *testing.T) {
	for _, still := range []bool{false, true} {
		d := startDuel(t).duel
		cuts := 0
		for i := range 4000 {
			apart := 4 + (1000-math.Abs(float64(i%2000)-1000))*.026 // out to 30 and back
			d.now.You.Position, d.now.Foe.Position = rules.Vec{Y: apart / 2}, rules.Vec{X: 1, Y: -apart / 2}
			before := d.zoom
			d.frame(.12, still)
			if d.zoom != before {
				cuts++
			}
			for _, p := range []rules.Vec{d.now.You.Position, d.now.Foe.Position} {
				if x, y := d.screen(p); i > 0 && !image.Pt(int(x), int(y)).In(duelWater) {
					t.Fatalf("still %v: a ship %v L away is off the water at %v, %v", still, apart, x, y)
				}
			}
		}
		if still && cuts > 40 {
			t.Errorf("a still view moved %d times", cuts)
		}
	}
}

func TestQuitFromDuelIsNotAVoyage(t *testing.T) {
	gs := startDuel(t)
	keyQuit(gs)
	if got := gs.quitConfirmScreen().title; got != "Leave Pirate Wars?" {
		t.Errorf("quitting a duel asks %q", got)
	}
}

// Space fires the side that bears, a side that can't says why, and the last stand asks.
func TestDuelGunnery(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	d.fire(rules.Port)
	if d.orders.Fire[rules.Port] || d.blocked(rules.Port) != "Doesn't bear" {
		t.Fatalf("port guns pointing away: %q", d.blocked(rules.Port))
	}
	gs.handleKeyPress("Space")
	if d.paused || d.orders.Fire != [2]bool{} {
		t.Fatal("the first Space should only set sail")
	}
	gs.handleKeyPress("Space")
	if d.orders.Fire != [2]bool{rules.Starboard: true} {
		t.Fatalf("Space ordered %v, want starboard", d.orders.Fire)
	}
	runDuel(gs, 1)
	if len(d.now.Shots) == 0 || d.blocked(rules.Starboard) == "" || d.now.You.Load[rules.Port] != 1 {
		t.Fatalf("after firing: %d shots, %q", len(d.now.Shots), d.blocked(rules.Starboard))
	}
	gs.handleKeyPress("Space")
	if d.orders.Fire != [2]bool{} || d.refusal.text != d.blocked(rules.Starboard) {
		t.Fatalf("firing while loading ordered %v and said %q", d.orders.Fire, d.refusal.text)
	}
	gs.handleKeyPress("P")
	if !d.paused {
		t.Fatal("P did not pause")
	}
	gs.handleKeyPress("P")
	d.tell(rules.Moment{Kind: rules.LastStand, Actor: rules.A})
	if !d.paused || !d.asking {
		t.Fatal("the last stand did not stop the fight")
	}
	gs.handleKeyPress("Space")
	if !d.asking {
		t.Fatal("a stray Space answered for the captain")
	}
	gs.handleKeyPress("Enter")
	if d.paused || d.asking {
		t.Fatal("Enter did not fight on")
	}
	gs.handleKeyPress("N")
	gs.handleKeyPress("V")
	gs.handleKeyPress("O")
	if gs.duel != d {
		t.Fatal("a stray key threw the fight away")
	}
	gs.handleKeyPress("Y")
	if !d.asking || d.orders.Strike {
		t.Fatal("Y surrendered without asking")
	}
	gs.handleKeyPress("Y")
	runDuel(gs, 20)
	if r := d.fight.Result(); r.Ships[rules.A].Outcome != rules.Struck {
		t.Fatalf("struck, got %+v", r)
	}
	if title, _ := d.ending(); title != "You lost" || d.won() {
		t.Fatalf("ending says %q", title)
	}
	gs.refreshActionBar()
	checkDuelButtons(t, gs)
	gs.handleKeyPress("N")
	gs.handleKeyPress("V")
	if gs.duel.opening != 1 || gs.duel.rival != 1 || gs.duel.now.Step != 0 || gs.duel.now.Gauge != -1 {
		t.Fatal("N and V should set up the next fight")
	}
}

// Keys 4, 5 and 6 pick the next shot for free. A second press swaps it in
// now, at the cost of the load.
func TestDuelShotKeys(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	both := func(k rules.Shot) [2]rules.Shot { return [2]rules.Shot{k, k} }
	gs.handleKeyPress("Space")
	gs.handleKeyPress("5")
	runDuel(gs, 1)
	if v := d.now.You; v.Next != both(rules.Chain) || v.Shot != both(rules.Round) || v.Load != [2]float64{1, 1} {
		t.Fatalf("one press of 5: %+v", v)
	}
	gs.handleKeyPress("Space")
	runDuel(gs, 1)
	if v := d.now.You; v.Shot[rules.Starboard] != rules.Chain || v.Shot[rules.Port] != rules.Round {
		t.Fatalf("after a broadside she holds %v", v.Shot)
	}
	gs.handleKeyPress("5")
	runDuel(gs, 1)
	if v := d.now.You; v.Shot != both(rules.Chain) || v.Load[rules.Port] > .1 {
		t.Fatalf("a second press of 5: %v, loaded %v", v.Shot, v.Load)
	}
}

func TestDuelShotAdviceUsesTheLoadedSide(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	for _, c := range []struct{ key, target string }{
		{"4", "hull"}, {"5", "sails"}, {"6", "crew"},
	} {
		gs.handleKeyPress(c.key)
		if !strings.Contains(d.refusal.text, c.target) {
			t.Errorf("choosing %s said %q", c.key, d.refusal.text)
		}
	}
	// Only starboard bears. Round is still loaded to port and grape is next.
	d.now.Step, d.now.Range = 1, 1.5
	d.now.Foe.Position = d.now.You.Position.Add(rules.Vec{X: d.now.Range})
	d.now.Foe.Load = [2]float64{}
	d.now.You.Shot[rules.Starboard] = rules.Chain
	if got := d.advice(); !strings.Contains(got, "sails") || strings.Contains(got, "green") {
		t.Errorf("chain to starboard, got %q", got)
	}
}

// While paused, changing your mind calls off a swap and takes back what it said.
func TestDuelShotChangeOfMind(t *testing.T) {
	gs := startDuel(t)
	for _, key := range []string{"5", "5", "4", "Space"} {
		gs.handleKeyPress(key)
	}
	if said := gs.duel.refusal.text; said != "" {
		t.Errorf("round is already loaded, but she says %q", said)
	}
	runDuel(gs, 1)
	if v := gs.duel.now.You; v.Shot != [2]rules.Shot{rules.Round, rules.Round} || v.Load != [2]float64{1, 1} {
		t.Fatalf("5, 5, 4 left %v loaded to %v", v.Shot, v.Load)
	}
}

// The advice answers to what can still be done.
func TestDuelAdvice(t *testing.T) {
	for _, c := range []struct {
		say    string
		rival  int
		change func(*rules.View)
	}{
		{"tear her sails", 2, func(v *rules.View) { v.You.Shot = [2]rules.Shot{rules.Chain, rules.Chain} }},
		{"Turn out of the red", 2, func(v *rules.View) {
			v.You.Load, v.You.Position = [2]float64{}, v.Foe.Position.Add(rules.Vec{X: -5})
			v.Range = 5
		}},
		{"None of your guns", 0, func(v *rules.View) { v.You.G = 0 }},
	} {
		gs := startDuel(t)
		gs.openDuel(0, c.rival)
		d := gs.duel
		d.now.Step = 1
		c.change(&d.now)
		if got := d.advice(); !strings.Contains(got, c.say) {
			t.Errorf("want advice with %q, got %q", c.say, got)
		}
	}
}

// 7, 8 and 9 set what the crew see to first. A second 9 mends the other thing.
func TestDuelCrewKeys(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	gs.handleKeyPress("9")
	if d.orders.Crew != rules.Steady || d.refusal.text != "Nothing to mend" {
		t.Fatalf("a sound ship ordered %v and said %q", d.orders.Crew, d.refusal.text)
	}
	hurt := practiceSetup(0, 0)
	hurt.Ships[rules.A].H, hurt.Ships[rules.A].S = 50, 60
	d.fight, _ = rules.New(hurt)
	d.now = d.fight.View(rules.A)
	gs.handleKeyPress("Space")
	for _, c := range []struct {
		key  string
		want rules.Duty
		line string
	}{
		{"9", rules.MendHull, "moving"}, {"9", rules.MendSails, "4 mending"}, {"8", rules.GunsFirst, "6 at guns"}, {"7", rules.SailFirst, "8 at sails"},
	} {
		gs.handleKeyPress(c.key)
		runDuel(gs, 1)
		if c.want != rules.MendHull {
			runDuel(gs, 28) // time for a move under way to end and the next to follow
		}
		if got := d.now.You.Duty; got != c.want || !strings.Contains(d.crewLine(), c.line) {
			t.Fatalf("%s set duty %v and says %q, want %v and %q", c.key, got, d.crewLine(), c.want, c.line)
		}
	}
	for ready, want := range map[int]string{14: "hands enough", 12: "You'll sail slower."} {
		d.now.You.Crew, d.orders = ready, rules.Orders{}
		if d.assign(rules.GunsFirst); !strings.Contains(d.refusal.text, want) {
			t.Errorf("guns first with %d hands says %q", ready, d.refusal.text)
		}
	}
	d.now.You.H, d.now.You.S, d.now.You.Duty, d.orders = 45, 30, rules.SailFirst, rules.Orders{}
	if gs.handleKeyPress("9"); d.orders.Crew != rules.MendHull {
		t.Error("9 left a failing hull for the sails")
	}
	d.now.You.H, d.now.You.S, d.now.You.Duty, d.orders = 60, 99.5, rules.MendHull, rules.Orders{}
	if gs.handleKeyPress("9"); d.orders.Crew != rules.Steady {
		t.Error("a second 9 left the hull for sails that are all but whole")
	}
	if d.refusal.text != "They're already mending" {
		t.Errorf("a second 9 says %q", d.refusal.text)
	}
	d.now.You.Duty = rules.SailFirst
	d.now.You.Kits, d.orders, d.refusal = 0, rules.Orders{}, duelEffect{}
	gs.handleKeyPress("9")
	if d.refusal.text != "No repair kits left" {
		t.Errorf("with no kits 9 says %q", d.refusal.text)
	}
}

func TestDuelBoardingRequirements(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	d.now.You.Led = false
	gs.handleKeyPress("B")
	if d.duty() == rules.BoardHer || !strings.Contains(d.refusal.text, "first mate") {
		t.Fatalf("without a leader, duty %v, message %q", d.duty(), d.refusal.text)
	}
	d.now.You.Led, d.now.You.Hull, d.now.You.Crew = true, rules.Brig, 17
	gs.handleKeyPress("B")
	if d.duty() == rules.BoardHer || !strings.Contains(d.refusal.text, "18 fit hands") {
		t.Fatalf("short-handed brig, duty %v, message %q", d.duty(), d.refusal.text)
	}
	d.now.You.Crew++
	gs.handleKeyPress("B")
	if d.duty() != rules.BoardHer || !strings.Contains(d.advice(), "parallel") || d.blocked(rules.Starboard) == "" {
		t.Fatalf("while paused, duty %v, advice %q", d.duty(), d.advice())
	}
}

func TestDuelBoardingApproach(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	gs.tap(766, 767) // Board
	gs.handleKeyPress("Space")
	runDuel(gs, 14)
	d.now.Foe.Position = d.now.You.Position.Add(rules.Vec{Y: -1})
	d.now.Foe.Heading, d.now.Range = 90, 1
	if got := d.advice(); !strings.Contains(got, "Ramming") || !d.underFire() {
		t.Fatalf("bow into a loaded broadside, advice %q, under fire %v", got, d.underFire())
	}
	d.now.Foe.Position = d.now.You.Position.Add(rules.Vec{X: 1})
	if got := d.advice(); !strings.Contains(got, "090°") || d.underFire() {
		t.Fatalf("alongside at right angles, advice %q, under fire %v", got, d.underFire())
	}
	d.now.Grapple = rules.GrappleView{On: true, Mine: true, Attack: 8.04, Defence: 8.44}
	if _, line, _ := d.deckFight(); !strings.Contains(line, "8.0, hers 8.4") {
		t.Errorf("close fight said %q", line)
	}
}

// B sends a party to the rail and says how it would go. Laid alongside a weak
// ship they take her, and the card says so.
func TestDuelBoarding(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	gs.handleKeyPress("B")
	if d.orders.Crew != rules.BoardHer || !strings.Contains(d.odds(), "They're stronger") {
		t.Fatalf("against a fresh brig B ordered %v and said %q", d.orders.Crew, d.odds())
	}
	gs.handleKeyPress("B")
	if d.orders.Crew != rules.SailFirst {
		t.Fatal("a second B did not send them back")
	}
	gs.handleKeyPress("X")
	if d.orders.Cut || !strings.Contains(d.refusal.text, "aren't hooked") {
		t.Errorf("X with no hooks out said %q", d.refusal.text)
	}
	// Back at the guns, then with too few left to board.
	for range 12 { // steps, all hands to the rail
		d.fight.Step(rules.Orders{Crew: rules.BoardHer}, rules.Orders{})
	}
	d.fight.Step(d.orders, rules.Orders{})
	d.orders = rules.Orders{}
	d.now = d.fight.View(rules.A)
	if got := d.advice(); !strings.Contains(got, "going back to the guns") || d.blocked(rules.Port) != "Gunners returning" {
		t.Errorf("with the gunners walking back: %q, %q", got, d.blocked(rules.Port))
	}
	d.now.You.Duty, d.now.You.Boarding, d.now.You.Crew, d.now.You.At = rules.BoardHer, true, 7, [4]int{7}
	if got := d.advice(); !strings.Contains(got, "Too few hands left") {
		t.Errorf("with seven hands: %q", got)
	}
	d.now.You.Crew, d.now.You.At[rules.Deck] = 14, 6
	d.now.You.Position, d.now.Foe.Position = rules.Vec{X: -1}, rules.Vec{}
	d.now.You.Heading, d.now.Foe.Heading, d.now.You.Speed, d.now.Foe.Speed = 0, 180, .1, .2
	if got := d.advice(); !strings.Contains(got, "opposite ways") {
		t.Errorf("passing on opposite courses: %q", got)
	}
	close := practiceSetup(0, 2)
	close.Ships[rules.A].Position, close.Ships[rules.B].Position = rules.Vec{X: -1}, rules.Vec{}
	for i := range close.Ships {
		close.Ships[i].MakingWay, close.Ships[i].Trim = false, rules.Furled
	}
	close.Ships[rules.B].Ready, close.Ships[rules.B].Morale, close.Ships[rules.B].S = 8, 0, 0
	d.fight, _ = rules.New(close)
	d.rival, d.foe, d.orders, d.now = 2, rivals[2], rules.Orders{}, d.fight.View(rules.A)
	step := func(until func() bool) {
		for i := 0; i < 80 && !until(); i++ {
			d.last, d.now = d.now, d.fight.View(rules.A)
			for _, m := range d.fight.Step(d.orders, rules.Orders{}) {
				d.tell(m)
			}
			d.orders, d.now = rules.Orders{}, d.fight.View(rules.A)
		}
	}
	gs.handleKeyPress("B")
	if !strings.Contains(d.odds(), "much the stronger") {
		t.Errorf("against eight hands B said %q", d.odds())
	}
	step(func() bool { return d.now.You.Alongside > 0 })
	if got := d.advice(); !strings.Contains(got, "Hold her there") {
		t.Errorf("alongside, the advice is %q", got)
	}
	step(func() bool { return d.now.Grapple.On })
	gs.refreshActionBar()
	checkDuelButtons(t, gs)
	if _, line, _ := d.deckFight(); !strings.HasPrefix(line, "You're winning") {
		t.Errorf("the card says %q", line)
	}
	gs.handleKeyPress("5")
	if !strings.Contains(d.refusal.text, "once you're free") {
		t.Errorf("chain while locked says %q", d.refusal.text)
	}
	gs.handleKeyPress("9")
	if d.orders.Crew != rules.Steady {
		t.Error("hands left the fight on deck")
	}
	step(d.fight.Done)
	if title, line := d.ending(); title != "You won!" || !strings.Contains(line, "boarded the trader") {
		t.Errorf("the ending says %q, %q", title, line)
	}
}

// Every rival can be reached with V, and the panel says who she is.
func TestDuelRivals(t *testing.T) {
	gs := startDuel(t)
	for i := range rivals {
		if gs.duel.rival != i {
			t.Fatalf("V reached rival %d, want %d", gs.duel.rival, i)
		}
		checkDuelButtons(t, gs)
		gs.duel.fight.Step(rules.Orders{Strike: true}, rules.Orders{})
		for range 20 {
			gs.duel.step()
		}
		gs.refreshActionBar()
		if _, line := gs.duel.ending(); !strings.Contains(line, "to the "+strings.ToLower(rivals[i].ship)) {
			t.Errorf("rival %d ends with %q", i, line)
		}
		checkDuelButtons(t, gs)
		gs.handleKeyPress("V")
	}
	if gs.duel.rival != 0 {
		t.Error("V should come back to the first")
	}
}

// Among islands the screen warns of land and shoals, marks where a hidden ship
// was, and says how to get away.
func TestDuelAmongIslands(t *testing.T) {
	gs := startDuel(t)
	for range 4 {
		gs.handleKeyPress("N")
	}
	d := gs.duel
	if d.land == nil || !strings.Contains(d.advice(), "behind an island") {
		t.Fatalf("opening %q says %q", openings[d.opening].name, d.advice())
	}
	gs.refreshActionBar()
	checkDuelButtons(t, gs)

	put := func(at rules.Vec, heading float64) {
		d.now.You.Position, d.now.You.Heading, d.now.You.Ordered, d.orders = at, heading, heading, rules.Orders{}
	}
	put(rules.Vec{X: -4, Y: -10.5}, 0)
	if got := d.advice(); !strings.HasPrefix(got, "Land ahead") {
		t.Errorf("steering for an island: %q", got)
	}
	put(rules.Vec{X: 2, Y: -11}, 0)
	if got := d.advice(); !strings.Contains(got, "Press 2 for half sail") {
		t.Errorf("steering for a shoal at full sail: %q", got)
	}
	gs.handleKeyPress("2")
	if got := d.hazard(); got != "" {
		t.Errorf("a sloop at half sail is warned of a shoal: %q", got)
	}

	put(rules.Vec{X: 0, Y: -2}, 90)
	d.now.Hidden, d.now.Clear, d.now.ClearIn = 4, .4, 6
	if got := d.advice(); !strings.Contains(got, "Stay hidden 6 s more") {
		t.Errorf("behind land: %q", got)
	}
	if got := d.blocked(rules.Port); got != "Out of sight" {
		t.Errorf("guns say %q", got)
	}
	before := len(d.effects)
	d.tell(rules.Moment{Kind: rules.Aground, Actor: rules.B, Unseen: true})
	if len(d.effects) != before {
		t.Error("a hidden ship's grounding was shown")
	}
}
