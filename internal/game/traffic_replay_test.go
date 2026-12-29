package game

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Captured with CF-6 mixed cargo on chart 3, after sixteen ships start on their nearest routes.
// Include every tick so a delayed delivery cannot hide behind a later one.
func TestTraderReplay(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	// Replay the pre-pirate traffic baseline without an extra hull in its lane.
	onlyPirate(gs, nil)
	for block, want := range []string{
		"6792d0f32c65af74377283e8",
		"0d9fd9bdc1363ece19aeaa4e",
		"2154b593064edc368d346b77",
		"33a9bd465e3fdae48fa01327",
		"8f8e44894d22df47a527df67",
	} {
		h := sha256.New()
		for range 128 {
			gs.processTick()
			for _, n := range gs.npcs.GetList() {
				p := n.Passage()
				v := p.Ship
				fmt.Fprintf(h, "%s %d %d %d %d %.9f %.9f %s %s %d %d %t\n", v.ID, v.Position.X, v.Position.Y, v.Facing, v.Sail, v.Speed, v.Progress, p.Origin, p.Destination, p.Good, p.Amount, p.Waiting)
				if n.Mixed() {
					fmt.Fprintln(h, p.Extra, p.Parcel)
				}
			}
			for _, port := range gs.towns.GetTowns() {
				fmt.Fprint(h, port.GetID())
				for _, g := range economy.AllGoods {
					fmt.Fprintf(h, " %d", port.Market().Stock(g))
				}
				fmt.Fprintln(h)
			}
			state, err := gs.traderSource.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			h.Write(state)
		}
		if tick := gs.clock.CurrentTick(); tick != (block+1)*128 {
			t.Fatalf("voyage stopped at %d", tick)
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)[:12]); got != want {
			t.Errorf("ticks %d–%d: got %s, want %s", block*128+1, (block+1)*128, got, want)
		}
	}
}

// Measure separately from the replay digest and coverage instrumentation.
func TestTrafficTickBudget(t *testing.T) {
	if os.Getenv("TRAFFIC_TIMING") == "" {
		t.Skip("set TRAFFIC_TIMING=1 to measure sailing ticks")
	}
	keepView(t)
	ViewType = world.ViewTypeMainMap
	var samples []time.Duration
	for range 10 {
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		for range 10 {
			for range 64 {
				start := time.Now()
				gs.processTick()
				samples = append(samples, time.Since(start))
			}
		}
		if gs.clock.CurrentTick() != 640 {
			t.Fatal("voyage stopped during measurement")
		}
	}
	slices.Sort(samples)
	p95 := samples[len(samples)*95/100-1]
	budget := 300 * time.Microsecond
	if runtime.GOOS == "js" {
		budget = 1500 * time.Microsecond
	}
	t.Logf("%d ticks in 64-tick bursts, %s p95 %v", len(samples), runtime.GOOS, p95)
	if p95 > budget {
		t.Errorf("tick exceeds %v", budget)
	}
}
