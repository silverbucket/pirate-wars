package game

import (
	"fmt"
	"os"
	"slices"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

type freightSample struct{ legs, ticks, net int }

// Use the posted bids, without anticipating rival deliveries. A strict
// improvement keeps the nearest buyer on ties. Sail empty if none pays.
func trialPurchase(t *testing.T, gs *GameState) string {
	if len(gs.buyers) == 0 {
		t.Fatal("no reachable buyer")
	}
	near := slices.Clone(gs.buyers)
	slices.SortStableFunc(near, func(a, b buyerReport) int { return a.steps - b.steps })
	near = near[:min(3, len(near))]
	id := near[0].id
	best, qty := 0, 0
	var good economy.Good
	for _, r := range near {
		if !gs.quoted(r) {
			continue
		}
		for n := 1; n <= gs.hold.Cargo.FreeSpace(); n++ {
			tip, ok := gs.bestLot(*gs.dockTown.Market(), r, n)
			if !ok {
				break
			}
			if tip.bid-tip.cost > best {
				id, best, good, qty = r.id, tip.bid-tip.cost, tip.good, n
			}
		}
	}
	if best > 0 {
		before := gs.hold.Cargo.Amount(good)
		gs.merchantQty = qty
		gs.buyGoodAtDock(good)
		if gs.hold.Cargo.Amount(good)-before != qty {
			t.Fatal("could not buy the quoted lot")
		}
	}
	return id
}

// Preserve the same destination for both policies throughout a leg. The
// traffic prompt is the only screen the script answers automatically.
func trialPassage(gs *GameState, id string) string {
	gs.pinPort(gs.towns.GetByID(id))
	gs.closeDock()
	failed, retry := 0, 0
	for i := range 3000 {
		if !gs.course.Active && i >= retry {
			gs.startCourse()
			if ViewType == world.ViewTypeDiversion {
				gs.cancelDiversion()
			}
			if !gs.course.Active {
				failed++
				if failed >= 40 {
					return "blocked"
				}
				retry = i + passageRetry
			} else {
				failed = 0
			}
		}
		gs.paused = false
		sailTick(gs)
		if ViewType == world.ViewTypeDiversion {
			gs.cancelDiversion()
		}
		if ViewType == world.ViewTypeToll {
			gs.answerPirate("G") // A cautious captain pays and sails on.
		}
		if ViewType == world.ViewTypeBattle { // Some pirates never ask.
			if reason := trialFight(gs); reason != "" {
				return reason
			}
			failed, retry = 0, 0
		}
		if ViewType != world.ViewTypeMainMap {
			return fmt.Sprintf("screen-%d", ViewType)
		}
		if p := gs.adjacentDockTown(); p != nil && p.GetID() == id && gs.tryOpenDock() {
			return ""
		}
	}
	return "timeout"
}

// An able captain takes the helm when boarded. It reports whether she still floats.
func trialFight(gs *GameState) string {
	d := gs.duel
	for !d.fight.Done() {
		if d.now.Step >= 600/rules.StepSeconds {
			return "unresolved battle"
		}
		d.orders = d.fight.Decide(rules.A)
		d.step()
	}
	gs.settleBattle(d.fight.Result())
	if gs.inScene() || gs.flagship.H <= 0 {
		return "lost"
	}
	gs.duel = nil
	ViewType = world.ViewTypeMainMap
	gs.spendRest()
	return ""
}

func runFreightTrial(t *testing.T, seed int, role string, limit int) [2]freightSample {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), uint64(seed))
	gs.company.Officers[0].XP = 1
	gs.stores.Reserve = true
	if gs.company.Hands != 12 || gs.stores.Food != 4 || gs.hold.Gold != 50 {
		t.Fatal("opening assumptions changed")
	}
	if !gs.tryOpenDock() {
		t.Fatal("no opening dock")
	}
	legs := 0
	sample := func() freightSample {
		return freightSample{legs, gs.clock.CurrentTick(), gs.hold.Gold - 50 - gs.stores.Arrears + (gs.stores.Food-4)*foodPrice}
	}
	var early freightSample
	var stop string
	for legs < limit && gs.clock.CurrentTick() < 300*economy.TicksPerMonth {
		gs.payArrears()
		if gs.spendableGold() > gs.repairCost() {
			gs.repairHull()
		}
		gs.merchantQty = max(0, 4-gs.rations())
		if gs.merchantQty > 0 {
			gs.buyGoodAtDock(economy.GoodProvisions)
		}
		var id string
		if role == "mail" {
			if gs.job.destination == "" {
				due := gs.nextLetterTick()
				gs.closeDock()
				for range due - gs.clock.CurrentTick() {
					gs.paused = false
					gs.processTick()
					if ViewType != world.ViewTypeMainMap {
						break
					}
				}
				if ViewType != world.ViewTypeMainMap {
					stop = fmt.Sprintf("screen-%d", ViewType)
					break
				}
				if !gs.tryOpenDock() || gs.job.destination == "" {
					t.Fatalf("no offer on funded tick %d", due)
				}
			}
			gs.takeLetter()
			if !gs.job.accepted {
				t.Fatal("no signed job")
			}
			id = gs.job.destination
		} else {
			id = trialPurchase(t, gs)
		}
		if stop = trialPassage(gs, id); stop != "" {
			break
		}
		gs.merchantQty = -1
		for _, g := range economy.AllGoods {
			if gs.hold.Cargo.Amount(g) > 0 {
				gs.sellGoodAtDock(g)
			}
		}
		legs++
		if legs == 18 {
			early = sample()
		}
	}
	if early.legs == 0 {
		early = sample()
	}
	if stop == "" {
		stop = "complete"
		if legs >= 1500 && gs.clock.CurrentTick() < 300*economy.TicksPerMonth {
			stop = "legs"
		}
	}
	end := sample()
	if end.ticks == 0 {
		t.Fatal("voyage never advanced")
	}
	fmt.Printf("ES3,%d,%s,%d,%d,%d,%d,%d,%d,%s\n", seed, role, early.legs, early.ticks, early.net, end.legs, end.ticks, end.net, stop)
	return [2]freightSample{early, end}
}

func TestFreightOpening(t *testing.T) {
	for _, role := range []string{"trade", "mail"} {
		r := runFreightTrial(t, 0, role, 18)
		if r[0].legs != 18 || r[0] != r[1] {
			t.Fatalf("%s opening stopped early: %v", role, r)
		}
	}
}

// ES3=1 go test ./internal/game -run '^TestFreightTrial$' -count=1 -timeout 40m -v
// Include interrupted voyages at their actual stopping tick in both medians.
func TestFreightTrial(t *testing.T) {
	if os.Getenv("ES3") == "" {
		t.Skip("set ES3=1 for 40 pairs, 300 months")
	}
	rates := map[string][2][]float64{}
	for seed := range 40 {
		for _, role := range []string{"trade", "mail"} {
			t.Run(fmt.Sprintf("%02d/%s", seed, role), func(t *testing.T) {
				row := rates[role]
				for i, s := range runFreightTrial(t, seed, role, 1500) {
					row[i] = append(row[i], float64(s.net*economy.TicksPerMonth)/float64(s.ticks))
				}
				rates[role] = row
			})
		}
	}
	for i, horizon := range []string{"18 legs", "300 months"} {
		trade, mail := rates["trade"][i], rates["mail"][i]
		if len(trade) != 40 || len(mail) != 40 {
			return // a filtered run
		}
		median := func(a []float64) float64 {
			slices.Sort(a)
			return (a[19] + a[20]) / 2
		}
		freight, letters := median(trade), median(mail)
		t.Logf("%s · trade %.2f · mail %.2f gold per month", horizon, freight, letters)
		if freight < 8 || freight <= letters {
			t.Errorf("freight missed the %s target", horizon)
		}
	}
}

// On the fourth crossing two traders used to seal the fork back to
// Needle Rock. The captain could neither sail on nor reach a diversion.
func TestNeedleRockReturn(t *testing.T) {
	if result := runFreightTrial(t, 38, "mail", 4); result[1].legs != 4 {
		t.Fatalf("blocked on return: %+v", result[1])
	}
}
