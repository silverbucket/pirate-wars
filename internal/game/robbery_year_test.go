package game

import (
	"os"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"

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
		type voyage struct {
			mode, id string
			load     economy.Manifest
		}
		for range 2880 {
			was := make(map[*pirateState]voyage)
			for _, p := range gs.pirates {
				was[p] = voyage{p.Mode, p.Target, p.Cargo}
			}
			gs.calendarAndMarkets()
			gs.resolveSailingTick()
			for p, old := range was {
				if old.mode != "signal" && p.Mode == "signal" {
					count++
				}
				if old.mode == "signal" && p.Mode != "signal" {
					n := gs.npcs.GetByID(old.id)
					if n.Response() == npc.Robbed {
						paid++
					}
					if p.Ship.Condition().H < 100 {
						fights++
					}
				}
				if old.load != (economy.Manifest{}) && p.Cargo == (economy.Manifest{}) {
					sold++
				}
			}
		}
		for _, p := range gs.pirates {
			if p.Cargo != (economy.Manifest{}) {
				inTransit++
			}
		}
	}
	if paid != sold+inTransit || paid == 0 || fights == 0 {
		t.Fatal("unaccounted cargo or no encounters")
	}
	t.Logf("%d encounters, %d paid, %d fought, %d sold, %d still aboard", count, paid, fights, sold, inTransit)
}
