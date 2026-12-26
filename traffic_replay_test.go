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

// Captured on 561ba3d, before captains decided separately from movement.
// Include every tick so a delayed delivery cannot hide behind a later one.
func TestTraderReplay(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for block, want := range []string{
		"d05e5f9c868b517ebafe2cce",
		"68c09a912c41576de82f3278",
		"f4114cea306038c19e13355b",
		"e8078fbd5c32a6e64f8aabff",
		"9cc17a011f741433e635e977",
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
