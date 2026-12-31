package game

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

// The Red Bluff trial with one point of experience for its navigator. The
// clock, wind, cargo, damage and prices are common to every decision.
const seasonTrial = "../../docs/plan/evidence/fleet-season.sav"

// Set FLEET_SEASON_SAVE to rebuild the checkpoint or FLEET_SEASON_FRAMES
// to a directory for the desktop capture tool.
func TestFleetSeason(t *testing.T) {
	keepView(t)
	if out := os.Getenv("FLEET_SEASON_SAVE"); out != "" {
		gs := atTitle(t, t.TempDir(), 42)
		if err := gs.openTrial("../../docs/plan/evidence/career-fleet.sav"); err != nil {
			t.Fatal(err)
		}
		gs.company.helmsman().XP = 1
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
		return
	}
	dir := os.Getenv("FLEET_SEASON_FRAMES")
	if dir == "" {
		t.Skip("set FLEET_SEASON_FRAMES to replay the season and save checkpoints")
	}
	for _, order := range []struct {
		name string
		keys []string
	}{
		{"sell", []string{"G", "X", "X"}},
		{"command", []string{"C", "G", "Enter"}},
		{"sell-sloop", []string{"C", "G", "X", "X"}},
		{"twelve", []string{"C", "G", "Left", "Left", "Left", "Left", "Enter"}},
		{"four", []string{"R", "H", "T", "Enter"}},
		{"seven", []string{"R", "H", "Right", "Right", "Right", "T", "Enter"}},
		{"eight", []string{"R", "H", "Right", "Right", "Right", "Right", "T", "Enter"}},
	} {
		t.Run(order.name, func(t *testing.T) {
			gs := atTitle(t, t.TempDir(), 42)
			if err := gs.openTrial(seasonTrial); err != nil {
				t.Fatal(err)
			}
			save := func(name string) {
				t.Helper()
				if err := gs.saveVoyage(filepath.Join(dir, name+".sav")); err != nil {
					t.Fatal(err)
				}
			}
			home := gs.adjacentDockTown()
			buyer := gs.markedPort()
			start := gs.clock.CurrentTick()
			elapsed := func() int { return gs.clock.CurrentTick() - start }
			landed := 0
			// Run the world at normal tick granularity, including payroll while
			// waiting offshore. Decline the beach offer when our old ship comes in sight.
			advance := func(done func() bool) {
				t.Helper()
				for !done() {
					if elapsed() >= 3*economy.TicksPerMonth || ViewType != world.ViewTypeMainMap {
						t.Fatalf("stopped after %d ticks on screen %d (%s)", elapsed(), ViewType, gs.scene.Kind)
					}
					gs.paused = false
					sailTick(gs)
					if p := gs.shownShip(); landed == 0 && p != nil && p.Port == buyer.GetID() && !p.atSea() {
						landed = elapsed()
					}
					if gs.scene.Kind == askBeach {
						gs.sceneAge = gs.currentScenePage().revealed()
						gs.chooseScene(2)
					}
				}
			}
			press(gs, "Y")
			press(gs, order.keys...)
			opening := gs.hold.Gold
			if order.name == "sell" || order.name == "sell-sloop" {
				want := 120
				if order.name == "sell-sloop" {
					want = 94
				}
				if opening != want || len(gs.prizes) != 0 {
					t.Fatal("the yard did not settle the sale")
				}
			} else if opening != 42 || len(gs.prizes) != 1 {
				t.Fatal("the yard did not settle the bill")
			}
			press(gs, "Enter", "Escape", "M", "N")
			t.Log("flagship forecast in days", gs.estimatePassage(gs.course.Route).Days)
			if p := gs.shownShip(); p != nil && p.atSea() {
				t.Log("prize forecast in days", gs.passageDays(p))
			}
			advance(func() bool { return gs.adjacentDockTown() == buyer })
			arrival := elapsed()
			if order.name == "four" {
				save("arrival")
			}
			if p := gs.shownShip(); p != nil && p.Port == buyer.GetID() {
				advance(func() bool { return !p.atSea() })
				press(gs, "Y", "G", "Enter")
			}
			if landed > 0 {
				t.Logf("Unicorn +%d ticks, gap %+.3f days", landed, float64(landed-arrival)/economy.TicksPerDay)
			}
			wait := elapsed() - arrival
			press(gs, "Enter", "M")
			gs.chooseGoods(slices.Index(economy.AllGoods, economy.GoodRum))
			press(gs, "A", "V")
			gs.chooseGoods(slices.Index(economy.AllGoods, economy.GoodTimber))
			press(gs, "Right", "Right", "Right", "B")
			if gs.hold.Cargo.Amount(economy.GoodTimber) != 4 || gs.hold.Cargo.Amount(economy.GoodCloth) != 12 || gs.hold.Cargo.Amount(economy.GoodRum) != 0 {
				t.Fatal("wrong return load", gs.holdList(), gs.tradeReceipt)
			}
			press(gs, "Escape", "Escape", "M")
			gs.pinPort(home)
			press(gs, "N")
			advance(func() bool { return gs.adjacentDockTown() == home })
			back := elapsed()
			press(gs, "Enter", "M")
			for _, g := range []economy.Good{economy.GoodTimber, economy.GoodCloth} {
				gs.chooseGoods(slices.Index(economy.AllGoods, g))
				press(gs, "A", "V")
			}
			press(gs, "Escape", "Escape")
			advance(func() bool { return elapsed() == 3*economy.TicksPerMonth })
			if gs.hold.Cargo.Total() != 0 || gs.stores.Arrears != 0 || gs.rations() != 1 || gs.company.Hands != 12 || gs.adjacentDockTown() != home {
				t.Fatal("unsettled season", gs.holdList(), gs.stores, gs.company.Hands)
			}
			// 48g rum + 96g captured cloth + 12g timber - 8g timber
			// purchase + 1g news - 6g payroll. The repair or sale is separate.
			if got := gs.spendableGold() - opening; got != 143 {
				t.Fatalf("trading and upkeep changed the purse by %dg, want 143g", got)
			}
			save(order.name)
			t.Logf("Needle Rock +%d ticks, waited %d, home +%d, %dg to %dg, %d ration left, %d prizes", arrival, wait, back, opening, gs.spendableGold(), gs.rations(), len(gs.prizes))
		})
	}
}
