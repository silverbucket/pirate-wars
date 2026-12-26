package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

// Captured with ES-3 stock bands and turnover on chart 3 with the first sixteen ships on their nearest routes.
// Include every tick so a delayed delivery cannot hide behind a later one.
func TestTraderReplay(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	// Replay the pre-pirate traffic baseline without an extra hull in its lane.
	gs.pirate = nil
	gs.npcs.SetPirate(nil)
	for block, want := range []string{
		"9f23d401243bb637ce652791",
		"e5ed6c7ded7acee036b74360",
		"01e1cd11074ff0e444bcbdc0",
		"3ce391dd41fb44e82f10a5a8",
		"94412a37380b0abe82659f6e",
	} {
		h := sha256.New()
		for range 128 {
			gs.processTick()
			for _, n := range gs.npcs.GetList() {
				p := n.Passage()
				v := p.Ship
				fmt.Fprintf(h, "%s %d %d %d %d %.9f %.9f %s %s %d %d %t\n", v.ID, v.Position.X, v.Position.Y, v.Facing, v.Sail, v.Speed, v.Progress, p.Origin, p.Destination, p.Good, p.Amount, p.Waiting)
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
