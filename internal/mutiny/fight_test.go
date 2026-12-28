package mutiny

import (
	"math"
	"testing"
)

// crews are the three ways a fight can open.
var crews = map[string]Crew{
	"no friend":  {Owed: true},
	"owed":       {Owed: true, Friends: []string{"Mara"}},
	"looked for": {Seasoned: true, Friends: []string{"Mara", "Tom"}},
}

// play runs one fight to its end, or for three minutes.
func play(c Crew, player func(*Fight) Orders) *Fight {
	c.Leader = "Pike"
	g := New(c)
	for g.Ending == Fighting && g.T < 180 {
		g.Step(player(g))
	}
	return g
}

// toward walks to a spot, by a ladder if the rail is in the way.
func toward(g *Fight, at Vec) (x, y float64) {
	c := g.You
	if (c.X < Rail) != (at.X < Rail) {
		l := nearer(c.Y)
		if math.Abs(c.Y-l) > 14 {
			return 0, math.Copysign(1, l-c.Y)
		}
		return math.Copysign(1, at.X-c.X), 0
	}
	d := max(1, dist(c.Vec, at))
	return (at.X - c.X) / d, (at.Y - c.Y) / d
}

// practised meets blows late, strikes openings, and goes for the ringleader.
func practised(g *Fight) Orders {
	c, p := g.You, g.Pike
	if m := g.Threat(); m != nil {
		return Orders{Block: m.Wind < .25}
	}
	var o Orders
	at := p
	if h := g.Haul; h != nil && h.On {
		at = h.By[0]
	}
	if dist(c.Vec, at.Vec) > 44 {
		o.X, o.Y = toward(g, at.Vec)
	}
	o.Strike = at != p || g.Open() || g.Counter > 0
	o.Fresh = o.Strike
	return o
}

func TestAPractisedPlayerWinsWithAnyCrew(t *testing.T) {
	for name, c := range crews {
		won, all := 0, 0
		for c.Hands = 1; c.Hands <= 16; c.Hands++ {
			for c.Seed = 1; c.Seed <= 10; c.Seed++ {
				g := play(c, practised)
				all++
				if g.Ending == Won {
					won++
				}
			}
		}
		if won*10 < all*8 {
			t.Errorf("%s: won %d of %d", name, won, all)
		}
	}
}

// Holding the buttons down must not beat the ringleader's guard, and nor must
// standing by.
func TestTheFightCannotBeWonWithoutPlayingIt(t *testing.T) {
	players := map[string]func(*Fight) Orders{
		"holds Strike": func(g *Fight) Orders {
			x, y := toward(g, g.Pike.Vec)
			return Orders{X: x, Y: y, Strike: true}
		},
		"holds Block":  func(g *Fight) Orders { return Orders{Block: true} },
		"does nothing": func(g *Fight) Orders { return Orders{} },
	}
	for name, c := range crews {
		c.Hands = 12
		for how, player := range players {
			for c.Seed = 1; c.Seed <= 20; c.Seed++ {
				if g := play(c, player); g.Ending == Won || g.Ending == Fighting {
					t.Errorf("%s, %s, seed %d: ending %d after %.0f seconds", name, how, c.Seed, g.Ending, g.T)
				}
			}
		}
	}
}

func TestSidesUseEveryHandOnce(t *testing.T) {
	for _, c := range crews {
		for c.Hands = 0; c.Hands <= 45; c.Hands++ {
			s := c.Sides()
			if s.Against < 0 || s.With < 0 || s.Waiting < 0 || s.Against+s.With+s.Waiting != c.Hands {
				t.Fatalf("%+v divides as %+v", c, s)
			}
		}
	}
}

func TestThreatIsTheNextBlowEvenFromBehind(t *testing.T) {
	g := New(Crew{Hands: 12, Leader: "Pike"})
	foes := g.Upright(Against)
	first, second := foes[0], foes[1]
	for i, m := range []*Man{first, second} {
		m.Vec, m.At, m.Wind = Vec{X: g.You.X + 20, Y: g.You.Y}, g.You, .5-.3*float64(i)
		m.face(g.You.Vec)
	}
	if g.Threat() != second {
		t.Error("warned about the later blow")
	}
	second.Move, second.Face = Sweep, Vec{X: 1}
	if g.Threat() != second {
		t.Error("missed a swing all round")
	}
}

func TestACaughtFriendCannotSaveYou(t *testing.T) {
	g := New(Crew{Hands: 12, Seasoned: true, Friends: []string{"Mara"}})
	g.Mara.Hauled = true
	g.rescue()
	if g.Mara.role == save || !g.Saved {
		t.Error("the friend being dragged away was sent to help")
	}
}
