package main

import (
	"os"
	"testing"

	"pirate-wars/cmd/npc"

	"go.uber.org/zap"
)

func TestNaturalRaids(t *testing.T) {
	if os.Getenv("RAID_YEAR") == "" {
		t.Skip("set RAID_YEAR=1 for twelve years of traffic")
	}
	count, paid, fights, sold, inTransit := 0, 0, 0, 0, 0
	for seed := uint64(1); seed <= 12; seed++ {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		gs.months.remaining = 1
		for range 2880 {
			p := gs.pirate
			mode, id, load := p.Mode, p.Target, p.Cargo
			gs.calendarAndMarkets()
			gs.resolveSailingTick()
			if mode != "signal" && p.Mode == "signal" {
				count++
			}
			if mode == "signal" && p.Mode != "signal" {
				n := gs.npcs.GetByID(id)
				if n.Response() == npc.Robbed {
					paid++
				}
				if p.Ship.Condition().H < 100 {
					fights++
				}
			}
			if load != [3]int{} && p.Cargo == [3]int{} {
				sold++
			}
		}
		if gs.pirate.Cargo != [3]int{} {
			inTransit++
		}
	}
	if paid != sold+inTransit || paid == 0 || fights == 0 {
		t.Fatal("unaccounted cargo or no encounters")
	}
	t.Logf("%d encounters, %d paid, %d fought, %d sold, %d still aboard", count, paid, fights, sold, inTransit)
}
