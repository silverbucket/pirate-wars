package beach

import (
	"strings"
	"testing"
)

func bring(l *Landing, helm func(*Landing) float64) {
	for range 60 * 120 {
		if l.State == Ashore {
			return
		}
		l.Step(helm(l))
	}
}

func TestLanding(t *testing.T) {
	t.Parallel()
	sound, struck := 0, 0
	const tries = 300
	for seed := range uint32(tries) {
		l := Approach(seed)
		bring(l, (*Landing).Pilot)
		if l.State != Ashore {
			t.Fatalf("seed %d: still %v after two minutes at %+v", seed, l.State, l.Vec)
		}
		if l.Cracks == 0 {
			sound++
		}
		struck += l.Struck
		g := Lay(l.Vec, l.Heading)
		if l.Y > Shore(l.X) || l.Y < Jungle+20 || len(g.Huts) < 5 {
			t.Errorf("seed %d: she stopped at %+v with room for %d huts", seed, l.Vec, len(g.Huts))
		}

		fast := Approach(seed)
		fast.Rocks = nil
		bring(fast, func(*Landing) float64 { return 0 })
		if fast.Cracks != 1 || fast.State != Ashore {
			t.Errorf("seed %d: full sail onto the sand gave %d cracks", seed, fast.Cracks)
		}
		half := Approach(seed)
		half.Rocks, half.Sail = nil, HalfSail
		bring(half, func(*Landing) float64 { return 0 })
		if half.Cracks != 0 {
			t.Errorf("seed %d: half sail from the start cracked her at %.0f", seed, half.Touched)
		}
	}
	t.Logf("a careful captain put her down sound %d times in %d, and struck %d rocks", sound, tries, struck)
	if sound < tries*8/10 {
		t.Errorf("only %d of %d careful landings were sound", sound, tries)
	}
}

func TestEverybodyCanBeReached(t *testing.T) {
	t.Parallel()
	for seed := range uint32(200) {
		l := Approach(seed)
		bring(l, (*Landing).Pilot)
		g := Lay(l.Vec, l.Heading)
		for name, p := range map[string]Vec{"door": g.Door, "fire": g.Fire, "lookout": g.Lookout, "far": g.Far, "mound": g.Mound} {
			if q := g.Clear(p); Dist(p, q) > 26 {
				t.Errorf("seed %d: the %s at %+v is %.0f away from any sand", seed, name, p, Dist(p, q))
			}
		}
		// You land on one side of her, and the lookout is on the other.
		if from, to := g.Clear(g.Boat), g.Clear(g.Lookout); len(g.Route(from, to)) == 0 {
			t.Errorf("seed %d: she lies at %+v, heading %.1f, and there's no way round her", seed, l.Vec, l.Heading)
		}
		for _, p := range g.Wood {
			if q := g.Clear(p); Dist(p, q) > 20 {
				t.Errorf("seed %d: driftwood at %+v can't be reached", seed, p)
			}
		}
	}
}

// However badly she comes in, the save must load and everyone be in reach.
func TestWildLandings(t *testing.T) {
	t.Parallel()
	for seed := range uint32(60) {
		for i := range 27 {
			wheel, sail := float64(i%9)/4-1, FullSail
			if i >= 9 {
				sail = HalfSail
			}
			l := Approach(seed)
			l.Sail = sail
			var rest Vec
			bring(l, func(l *Landing) float64 {
				if l.State == Sliding && rest == (Vec{}) {
					rest = l.Rest()
				}
				if l.T > 60 || i >= 18 && l.Bow().Y > Shore(l.X)+160 { // off a rock at last, or straight in and then hard over
					return l.Pilot()
				}
				return wheel
			})
			v := founded(seed)
			v.At, v.Heading, v.Cracks = l.Vec, l.Heading, l.Cracks
			if l.State != Ashore || !v.Valid() || rest != l.Vec {
				t.Fatalf("seed %d, wheel %v, sail %d: state %v at %+v, foreseen at %+v", seed, wheel, sail, l.State, l.Vec, rest)
			}
			g := Lay(l.Vec, l.Heading)
			from := g.Clear(g.Boat)
			for name, p := range map[string]Vec{"Mags": {g.Door.X, g.Door.Y + 15}, "door": g.Door, "fire": g.Fire, "patch": g.Patch, "lookout": g.Lookout, "far": g.Far, "mound": g.Mound} {
				if to := g.Clear(p); g.within(to, 1) || len(g.Route(from, to)) == 0 {
					t.Errorf("seed %d, wheel %v, sail %d: no way to %s at %+v from %+v, ship %+v heading %.2f", seed, wheel, sail, name, to, from, l.Vec, l.Heading)
				}
			}
		}
	}
}

func TestDamagedVillages(t *testing.T) {
	blank, alone := founded(1), founded(1)
	blank.Ship = "  "
	alone.Visits, alone.Story = 1, []Happening{{Beat: "hut", Visit: 1, Settled: 1, Alone: true}}
	if blank.Valid() || alone.Valid() || !founded(1).Valid() {
		t.Error("a damaged village must be turned away, and a sound one let in")
	}
}

func founded(seed uint32) *Village {
	return &Village{Ship: "Black Heron", Hull: "sloop", At: Vec{450, 240}, Seed: seed, Met: map[Who]bool{}, Faces: map[Who]int{}}
}

// Something must be different on every visit for years, whatever you answer.
func TestSomethingChangesEveryVisit(t *testing.T) {
	for seed := range uint32(150) {
		v := founded(seed)
		if v.Arrive(0) || v.Visits != 0 {
			t.Fatal("a visit on the same day must still be opening night")
		}
		for visit := 1; visit <= 9; visit++ {
			before := v.Look()
			talk := v.Talk(Mags, Facts{})
			if !v.Arrive(3) {
				t.Fatal("three months away must count as a new visit")
			}
			if len(v.News()) == 0 {
				t.Errorf("seed %d visit %d: nothing had changed since %+v", seed, visit, before)
			}
			if visit > 1 && strings.Join(talk, "") == strings.Join(v.Talk(Mags, Facts{}), "") {
				t.Errorf("seed %d visit %d: Mags said the same thing twice", seed, visit)
			}
			for _, w := range v.Here() {
				lines := v.Talk(w, Facts{Captain: "Ada", Fallen: "Bo", Newship: "brig", Wanted: true})
				if len(lines) == 0 {
					t.Fatalf("seed %d visit %d: %s has nothing to say", seed, visit, w)
				}
				for _, s := range append(lines, v.News()...) {
					if s == "" || strings.ContainsAny(s, "{}|") {
						t.Errorf("seed %d: %s says %q", seed, w, s)
					}
				}
			}
			if h := v.Open(); h != nil && int(seed)%3 != 0 {
				asked := false
				for _, w := range v.Here() {
					c := v.Choices(w)
					asked = asked || len(c) > 0
				}
				if !asked {
					t.Fatalf("seed %d: nobody on the beach can be asked about %s", seed, h.Beat)
				}
				choices := beatByID(h.Beat).ask.choices
				id := choices[(int(seed)+visit)%len(choices)].ID
				if !v.Decide(id) || v.Open() != nil || len(v.Decided()) != 1 {
					t.Fatalf("seed %d: could not settle %s", seed, h.Beat)
				}
			}
			if !v.Valid() {
				t.Fatalf("seed %d: %+v is not valid", seed, v)
			}
		}
		for _, h := range v.Story {
			if int(seed)%3 == 0 && beatByID(h.Beat).ask != nil && h.Pick != "" && !h.Alone {
				t.Errorf("seed %d: %s was answered for a captain who never answers", seed, h.Beat)
			}
		}
	}
}

// Each answer has to leave a mark you can see, and somebody to mind it.
func TestAnswersShow(t *testing.T) {
	for _, b := range beats {
		if b.ask == nil {
			continue
		}
		var looks []Look
		for _, c := range b.ask.choices {
			v := founded(1)
			v.Visits = 7
			v.Story = []Happening{{Beat: b.id, Visit: 7}}
			before := v.Look()
			v.Decide(c.ID)
			after := v.Look()
			v.Visits++
			looks = append(looks, v.Look())
			if b.id != "wedding" && sameLook(before, after) && sameLook(after, v.Look()) && c.ID != "go" && c.ID != "keep" { // she leaves, he stays
				t.Errorf("%s/%s changes nothing you can see", b.id, c.ID)
			}
			if len(b.ask.choices) > 1 {
				v.Visits--
				if c.sore == "" || v.Sore(c.sore) == "" {
					t.Errorf("%s/%s: nobody minds", b.id, c.ID)
				}
				v.Visits += 1 + c.lasts
				if v.Sore(c.sore) != "" {
					t.Errorf("%s/%s: %s never forgives you", b.id, c.ID, c.sore)
				}
			}
		}
		if len(looks) == 2 && sameLook(looks[0], looks[1]) {
			t.Errorf("%s ends the same whichever you choose", b.id)
		}
		if beatByID(b.id).choice(b.ask.alone) == nil || b.ask.aloneNews == "" {
			t.Errorf("%s has no ending for a captain who sails off", b.id)
		}
	}
}

func sameLook(a, b Look) bool {
	if len(a.Huts) != len(b.Huts) {
		return false
	}
	a.Huts, b.Huts = nil, nil
	type flat struct {
		a, b, c, d, e, f, g, h, i, j, k, l, m, n bool
		bell                                     Bell
	}
	f := func(l Look) flat {
		return flat{l.Pegs, l.Garden, l.Beans, l.Keel, l.Launched, l.Goat, l.Grave, l.Sign, l.Patched, l.Fallen, l.Whale, l.Swing, l.Still, l.Baby, l.Bell}
	}
	return f(a) == f(b)
}

func TestMisspell(t *testing.T) {
	for _, name := range strings.Split("Marigold,Swallow,Good Intent,Black Heron,Providence,Tern,Wild Rose,Red Fox,Unicorn,Dolphin", ",") {
		if got := Misspell(name); got == name && name != "Red Fox" || len(got) != len(name) {
			t.Errorf("%q is painted as %q", name, got)
		}
	}
}
