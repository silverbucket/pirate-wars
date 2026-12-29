package battle

import "testing"

// beside puts two ships alongside with a party of A's at the rail.
func beside(t *testing.T, change func(a, b *ship)) *Fight {
	t.Helper()
	f := still(t, Vec{-.9, 0}, Vec{0, 0}, 0, 0)
	a, b := &f.ships[A], &f.ships[B]
	a.duty, a.at = BoardHer, Sloop.Stations(BoardHer, a.ready)
	if change != nil {
		change(a, b)
	}
	return f
}

// until steps the fight to the first moment of a kind, at most a minute.
func until(f *Fight, k Kind) (Moment, bool) {
	for range 240 {
		for _, m := range f.Step(Orders{}, Orders{}) {
			if m.Kind == k {
				return m, true
			}
		}
	}
	return Moment{}, false
}

func TestWhatKeepsAPartyFromCrossing(t *testing.T) {
	you := ShipView{Boarding: true, Led: true, At: [stationCount]int{Deck: 2}, Speed: .2}
	foe := ShipView{Position: Vec{1.35, 0}, Speed: .2}
	for name, c := range map[string]struct {
		change func(you, foe *ShipView)
		want   Bar
	}{
		"alongside":          {func(you, foe *ShipView) {}, Clear},
		"one hand":           {func(you, foe *ShipView) { you.At[Deck] = 1 }, NoParty},
		"not told to":        {func(you, foe *ShipView) { you.Boarding = false }, NoParty},
		"nobody to lead":     {func(you, foe *ShipView) { you.Led = false }, NoLeader},
		"just thrown back":   {func(you, foe *ShipView) { you.Rebuff = 1 }, Rebuffed},
		"a little too far":   {func(you, foe *ShipView) { foe.Position.X = 1.36 }, TooFar},
		"45 off the beam":    {func(you, foe *ShipView) { foe.Position = Vec{.7, -.7} }, Clear},
		"46 off the beam":    {func(you, foe *ShipView) { foe.Position = Forward(44) }, NotAbeam},
		"30 between keels":   {func(you, foe *ShipView) { you.Speed, foe.Speed, foe.Heading = 0, 0, 30 }, Clear},
		"31 between keels":   {func(you, foe *ShipView) { you.Speed, foe.Speed, foe.Heading = 0, 0, 31 }, NotLevel},
		"head to stern":      {func(you, foe *ShipView) { you.Speed, foe.Speed, foe.Heading = .05, .05, 180 }, Clear},
		"passing at .15 L/s": {func(you, foe *ShipView) { foe.Speed = .05 }, Clear},
		"passing faster":     {func(you, foe *ShipView) { foe.Speed = .04 }, TooFast},
	} {
		y, f := you, foe
		c.change(&y, &f)
		if got := boards(y, f); got != c.want {
			t.Errorf("%s: bar %d, want %d", name, got, c.want)
		}
	}
}

// She has two seconds to spoil it by turning. After that the ships are locked.
func TestTurningSpoilsABoarding(t *testing.T) {
	f := beside(t, nil)
	for range boardHold - 1 {
		f.Step(Orders{}, Orders{})
	}
	if v := f.View(A); v.You.Alongside == 0 || v.Grapple.On {
		t.Fatalf("just before the hooks: %+v", v.Grapple)
	}
	f.ships[B].heading, f.ships[B].ordered = 40, 40
	f.Step(Orders{}, Orders{})
	if v := f.View(A); v.You.Alongside != 0 || v.BoardBar() != NotLevel {
		t.Fatalf("she turned away and you still hold her: %v, bar %d", v.You.Alongside, v.BoardBar())
	}
	f.ships[B].heading, f.ships[B].ordered = 0, 0
	if m, ok := until(f, Grapple); !ok || m.Actor != A {
		t.Fatal("no grapple after lying alongside")
	}
	was := [2]Vec{f.ships[A].pos, f.ships[B].pos}
	f.Step(Orders{Fire: [2]bool{true, true}, Helm: true, Heading: 90, Crew: MendHull}, Orders{Fire: [2]bool{true, true}})
	if len(f.shots) != 0 || f.ships[A].duty != BoardHer || was != [2]Vec{f.ships[A].pos, f.ships[B].pos} {
		t.Error("locked ships sailed, fired or changed their orders")
	}
}

// Much the stronger party takes her at once, with her hull untouched.
func TestTakingADeck(t *testing.T) {
	f := beside(t, func(a, b *ship) {
		a.leader = "you"
		b.ready, b.r = 10, 45
		b.at = Brig.Stations(SailFirst, 10)
	})
	m, ok := until(f, Exchange)
	if !ok || m.Attack < overwhelm*m.Defence || m.Wounded != [2]int{2, 1} {
		t.Fatalf("exchange: %+v", m)
	}
	r := f.Result()
	if r.Cause != Boarded || r.Ships[B].Outcome != Captured || r.Ships[B].H != 100 || r.Ships[A].Led != 1 {
		t.Fatalf("got %+v", r)
	}
}

// A small edge has to be shown twice. An even fight takes nothing, and three
// exchanges end it. The leader is hurt once however long it lasts.
func TestEvenAndLosingBoardings(t *testing.T) {
	match := func(f *Fight, ready int, r float64) {
		b := &f.ships[B]
		b.ready, b.r, b.walk, b.at, b.walking = ready, r, 0, [stationCount]int{Deck: ready}, [stationCount]int{}
		a := &f.ships[A]
		a.ready, a.r, a.at = 14, 84, [stationCount]int{Sails: 8, Deck: 6}
	}
	even := beside(t, nil)
	until(even, Grapple)
	for i := range 3 {
		match(even, 6, 84)
		m, ok := until(even, Exchange)
		if !ok || m.Attack != m.Defence {
			t.Fatalf("exchange %d: %+v", i, m)
		}
	}
	if even.grapple.on || even.Done() || even.ships[A].led != 1 || even.ships[A].rebuff == 0 {
		t.Fatalf("after three even exchanges: %+v", even.grapple)
	}
	if v := even.View(A); v.BoardBar() != Rebuffed {
		t.Errorf("bar %d straight after being thrown back", v.BoardBar())
	}

	edge := beside(t, nil)
	until(edge, Grapple)
	match(edge, 5, 90)
	if m, _ := until(edge, Exchange); edge.Done() || m.Attack <= m.Defence || m.Attack >= overwhelm*m.Defence {
		t.Fatalf("a small edge: %+v, over %v", m, edge.Done())
	}
	if until(edge, Capture); edge.Result().Ships[B].Outcome != Captured {
		t.Fatal("twice ahead did not take her")
	}

	rout := beside(t, nil) // a sloop's few against a fresh brig
	m, _ := until(rout, Exchange)
	if m.Attack >= m.Defence || rout.ships[A].r != 84-beatenCost-woundCost*float64(m.Wounded[1]) {
		t.Errorf("a hopeless rush: %+v, resolve %v", m, rout.ships[A].r)
	}
	before := rout.ships[A].r
	rout.Step(Orders{Cut: true}, Orders{})
	if rout.grapple.on || rout.ships[A].r != before-cutCost {
		t.Error("the attackers could not cut themselves free")
	}
}

// A beaten crew is asked whether to go on before the fight is lost for them.
func TestBoardedCrewAreAskedFirst(t *testing.T) {
	f := beside(t, nil)
	until(f, Grapple)
	f.ships[A].r = 25
	if _, ok := until(f, LastStand); !ok || f.Done() || f.ships[A].r != 1 {
		t.Fatalf("over %v with resolve %v", f.Done(), f.ships[A].r)
	}
}

// Helm, sails and shot chosen while locked are carried out once the ships part.
func TestOrdersWaitForTheShipsToPart(t *testing.T) {
	f := beside(t, nil)
	until(f, Grapple)
	at := f.ships[A].heading
	f.Step(Orders{Helm: true, Heading: 200, Sail: true, Trim: Full, Next: [2]Shot{Chain, Chain}, Crew: GunsFirst}, Orders{})
	if s := f.ships[A]; s.heading != at || s.speed != 0 || s.duty != BoardHer {
		t.Fatalf("a locked ship moved or sent hands away: %+v", s)
	}
	f.Step(Orders{Cut: true}, Orders{})
	if s := f.ships[A]; s.ordered != 200 || s.trim != Full || s.next != [2]Shot{Chain, Chain} {
		t.Errorf("orders lost: %v, %v, %v", s.ordered, s.trim, s.next)
	}
}

// Striking a moment before the exchange still counts as striking.
func TestStrikingBeforeTheExchange(t *testing.T) {
	f := beside(t, nil)
	until(f, Grapple)
	for range exchangeSteps - 2 {
		f.Step(Orders{}, Orders{})
	}
	f.Step(Orders{}, Orders{Strike: true})
	if r := f.Result(); r.Ships[B].Outcome != Struck || f.ships[A].led != 0 || f.ships[A].ready != 14 {
		t.Fatalf("got %+v", r)
	}
}

func TestDeckOnlyAtFreshHooks(t *testing.T) {
	result := Orders{Deck: DeckResult{Played: true, Captured: true, Wounded: [2]int{1, 2}}}
	for _, why := range []string{"no leader", "no attackers", "shot in flight", "exchanged", "apart", "incoming"} {
		t.Run(why, func(t *testing.T) {
			f := beside(t, nil)
			f.ships[B].at = Brig.Stations(BoardHer, f.ships[B].ready)
			f.grapple = grapple{on: true, by: B}
			switch why {
			case "no leader":
				f.ships[A].leader = ""
			case "no attackers":
				f.ships[B].at[Deck] = 0
			case "shot in flight":
				f.shots = []volley{{by: A, shot: Round, lands: 3}}
			case "exchanged":
				f.grapple.fought = 1
			case "apart":
				f.grapple.on = false
			}
			a, b := f.ships[A].ready, f.ships[B].ready
			f.Step(result, Orders{})
			if why == "incoming" {
				if !f.Done() || f.ships[A].outcome != Captured || f.ships[A].ready != a-1 || f.ships[B].ready != b-2 || f.ships[A].led != 1 {
					t.Fatal("incoming boarding credited to wrong side")
				}
			} else if f.Done() || f.ships[A].ready != a || f.ships[B].ready != b {
				t.Fatal("accepted a deck result", why)
			}
		})
	}
}
