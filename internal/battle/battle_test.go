package battle

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Keep the historical five-minute observation window for the automated
// tactics comparisons. An unfinished trial has an empty cause.
const trialSteps = 300 * stepsPerSecond

// duel is a sloop and a brig abreast in open water, 4 L apart, both reaching.
func duel(seed uint64) Setup {
	return Setup{
		Version: SetupVersion, RulesID: RulesID, EncounterID: "test", Seed: seed,
		Wind: Wind{Downwind: 90, Strength: 2},
		Ships: [2]Ship{
			{ShipID: "you", CaptainID: "a", Leader: "a", Hull: Sloop, Hands: 14, Ready: 14, G: 100, Kits: 2, Morale: 80, Position: Vec{-2, 0}, Trim: Full, MakingWay: true, H: 100, S: 100, Skill: 3},
			{ShipID: "foe", CaptainID: "b", Leader: "b", Hull: Brig, Hands: 32, Ready: 32, G: 100, Kits: 2, Morale: 80, Position: Vec{2, 0}, Trim: Full, MakingWay: true, H: 100, S: 100, Skill: 3},
		},
	}
}

func begin(t testing.TB, s Setup) *Fight {
	t.Helper()
	f, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// The rules must stay free of the screen, the chart and the voyage.
func TestRulesImportNothingOfTheVoyage(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no go command in the browser")
	}
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, path := range strings.Fields(string(out)) {
		own := strings.HasPrefix(path, "pirate-wars") && path != "pirate-wars/internal/battle" && path != "pirate-wars/internal/ship" && path != "pirate-wars/internal/common" && path != "pirate-wars/internal/economy"
		if own || strings.Contains(path, "ebiten") {
			t.Errorf("battle rules depend on %s", path)
		}
	}
}

// wander gives both captains arbitrary but repeatable orders.
func wander(seed uint64, steps int) Record {
	rng := rand.New(rand.NewPCG(seed, 99))
	r := Record{Setup: duel(seed)}
	r.Setup.Wind = Wind{Downwind: float64(rng.IntN(360)), Strength: 1 + rng.IntN(3)}
	all := []Hull{Sloop, Brig, Merchantman, Frigate}
	r.Setup.Ships[A].Hull, r.Setup.Ships[B].Hull = all[rng.IntN(4)], all[rng.IntN(4)]
	if seed%4 == 3 {
		r.Setup.Sea = PracticeSea
	}
	for range steps {
		r.Orders = append(r.Orders, [2]Orders{scribble(rng), scribble(rng)})
	}
	return r
}

func scribble(rng *rand.Rand) Orders {
	var o Orders
	if rng.IntN(12) == 0 {
		o.Helm, o.Heading = true, rng.Float64()*360
	}
	if rng.IntN(40) == 0 {
		o.Sail, o.Trim = true, Trim(rng.IntN(3))
	}
	if rng.IntN(60) == 0 {
		o.Next[rng.IntN(2)] = Shot(rng.IntN(4))
	}
	if rng.IntN(200) == 0 {
		o.Load[rng.IntN(2)] = Shot(rng.IntN(4))
	}
	if rng.IntN(80) == 0 {
		o.Crew = Duty(rng.IntN(6))
	}
	o.Fire = [2]bool{rng.IntN(20) == 0, rng.IntN(20) == 0}
	return o
}

func digest(f *Fight, seen []Moment) uint64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d %+v %+v", f.step, f.ships, seen)
	return h.Sum64()
}

// Every build must sail the same orders to the same place. CI runs this on
// macOS, on Linux for Intel and ARM, and in the browser's WebAssembly. Record a
// new value only when a rule changes on purpose.
func TestSameOrdersSameFightOnEveryBuild(t *testing.T) {
	const want = "9fe574ef7addf8d9"
	h := fnv.New64a()
	for seed := range uint64(40) {
		r := wander(seed, 1200)
		f, seen, err := Replay(r)
		if err != nil {
			t.Fatal(err)
		}
		again, seenAgain, _ := Replay(f.Record())
		if !reflect.DeepEqual(f, again) || !reflect.DeepEqual(seen, seenAgain) {
			t.Fatalf("seed %d: a replay ended differently", seed)
		}
		fmt.Fprintln(h, digest(f, seen))
		if seed < 10 { // captains must reach the same decisions too
			s := duel(seed)
			s.Ships[A].Skill, s.Ships[B].Skill = 1+int(seed%5), 1+int(seed/2)
			if seed%2 == 1 {
				s.Sea = PracticeSea
			}
			f := begin(t, s)
			for !f.Done() && f.step < trialSteps {
				f.Step(f.Decide(A), f.Decide(B))
			}
			fmt.Fprintln(h, digest(f, nil))
		}
	}
	if got := fmt.Sprintf("%x", h.Sum64()); got != want {
		t.Errorf("fights ended at %s, want %s", got, want)
	}
}

// Reading a view or a moment must not touch the fight.
func TestWatchingChangesNothing(t *testing.T) {
	r := wander(7, 400)
	plain, _, _ := Replay(r)
	watched := begin(t, r.Setup)
	for _, o := range r.Orders {
		for _, m := range watched.Step(o[A], o[B]) {
			m.At = Vec{}
		}
		for _, side := range []Side{A, B} {
			v := watched.View(side)
			v.You.Track(v.Wind, 10, Half, 24)
			v.You.Position = Vec{}
		}
	}
	if !reflect.DeepEqual(plain, watched) {
		t.Fatal("watching a fight changed it")
	}
}

func TestSetupIsChecked(t *testing.T) {
	for name, spoil := range map[string]func(*Setup){
		"rules":     func(s *Setup) { s.RulesID = "old" },
		"encounter": func(s *Setup) { s.EncounterID = "" },
		"wind":      func(s *Setup) { s.Wind.Strength = 4 },
		"hull":      func(s *Setup) { s.Ships[B].Hull = "raft" },
		"same ship": func(s *Setup) { s.Ships[B].ShipID = "you" },
		"captain":   func(s *Setup) { s.Ships[A].CaptainID = "" },
		"overlap":   func(s *Setup) { s.Ships[B].Position = s.Ships[A].Position },
		"sunk":      func(s *Setup) { s.Ships[A].H = 0 },
		"no hull":   func(s *Setup) { s.Ships[A].H = math.NaN() },
		"no sails":  func(s *Setup) { s.Ships[A].S = math.NaN() },
		"kits":      func(s *Setup) { s.Ships[A].Kits = 4 },
		"skill":     func(s *Setup) { s.Ships[B].Skill = 6 },
		"nowhere":   func(s *Setup) { s.Ships[A].Position.X = math.NaN() },
	} {
		s := duel(1)
		spoil(&s)
		if _, err := New(s); err == nil {
			t.Errorf("%s: a broken setup was accepted", name)
		}
	}
}

// TestDuelTable prints how the hulls compare so tuning can be seen at a
// glance: go test ./internal/battle -run DuelTable -v
func TestDuelTable(t *testing.T) {
	t.Log("hull         beat to windward  reach  run   180 turn")
	for _, h := range []Hull{Sloop, Brig, Merchantman, Frigate} {
		w := Wind{Downwind: 180, Strength: 2}
		made := func(heading float64) float64 {
			s := ship{hull: h, heading: heading, ordered: heading, trim: Full, h: 100, s: 100, at: h.Stations(SailFirst, 100)}
			s.speed = s.drive(w)
			return ShipView{Hull: h, Heading: heading, Speed: s.speed, H: 100, S: 100, At: s.at}.Track(w, heading, Full, 240)[239].Length() / 60
		}
		s := ship{hull: h, heading: 90, ordered: 270, trim: Full, h: 100, s: 100, at: h.Stations(SailFirst, 100)}
		s.speed = s.drive(w)
		turn := 0
		for ; Turn(s.heading, 270) != 0 && turn < 1000; turn++ {
			s.sail(w)
		}
		t.Logf("%-12s %.3f L/s         %.2f   %.2f  %.0fs downwind", h, made(60)*.5, made(90), made(180), float64(turn)*StepSeconds)
	}
}
