package game

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

const month = economy.TicksPerMonth

// quietSea is a voyage with nobody about, one tick before a month turns.
func quietSea(t testing.TB, months int) *GameState {
	t.Helper()
	gs := testChart(t, "~~~~~~", "~P~~~~", "~~~~~1", "~~~~~~")
	gs.stores.Food = maxFood
	for gs.clock.CurrentTick() < months*month-1 {
		gs.clock.Tick()
	}
	return gs
}

// lateInMonth is a quiet sea shortly before a payday.
func lateInMonth(t testing.TB) *GameState {
	gs := quietSea(t, 2)
	gs.clock = economy.ClockAt(2*month - warningLead)
	return gs
}

func warned(gs *GameState) bool { return gs.scene.Kind == crewWarning }

func answerWarning(gs *GameState, choice int) {
	gs.sceneAge = gs.currentScenePage().revealed()
	gs.chooseScene(choice)
}

// The forecast repeats upkeepTick's sums, so hold them side by side.
func TestNextDrawMatchesUpkeep(t *testing.T) {
	keepView(t)
	for _, months := range []int{1, 2} { // The second one is a payday.
		for _, food := range []int{0, 1, 4} {
			for _, gold := range []int{0, 5, 50} {
				for _, morale := range []int{3, 20, 40, 75, 99} {
					for _, arrears := range []int{0, 6} {
						for _, post := range []assignment{navigator, quartermaster, firstMate} {
							name := fmt.Sprint(months, food, gold, morale, arrears, post)
							gs := quietSea(t, months)
							gs.stores.Food, gs.hold.Gold, gs.stores.Morale, gs.stores.Arrears = food, gold, morale, arrears
							gs.company.Officers[0].Post = post
							want := gs.nextDraw()
							gs.clock.Tick()
							gs.upkeepTick()
							if gs.stores.Morale != want.morale || gs.company.MissedMeal != want.hungry || want.short > 0 && gs.stores.Arrears != want.wages {
								t.Fatalf("%s: forecast %+v, got morale %d hungry %t owed %d", name, want, gs.stores.Morale, gs.company.MissedMeal, gs.stores.Arrears)
							}
						}
					}
				}
			}
		}
	}
}

func TestWarnsBeforeAMissedPayday(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := quietSea(t, 1)
	gs.hold.Gold = 2
	for range month {
		if gs.processTick(); warned(gs) {
			break
		}
	}
	if !warned(gs) || ViewType != world.ViewTypeScene || gs.clock.CurrentTick() != 2*month-warningLead {
		t.Fatal("no warning in time", gs.clock.CurrentTick())
	}
	page := pageText(gs.currentScenePage())
	for _, want := range []string{"6g are due on 1 May", "2g aboard", "4g short", "from 75 to 55", "At zero they fight you for the ship"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q in %q", want, page)
		}
	}
	// Fast travel can't run past it, and neither can a reload.
	gs.travelRate = 64
	gs.advanceTravel(60)
	if gs.clock.CurrentTick() != 2*month-warningLead {
		t.Fatal("sailed on before answering")
	}
	answerWarning(gs, 1)
	for range warningLead - 1 {
		gs.processTick()
		if warned(gs) {
			t.Fatal("said it twice", gs.clock.CurrentTick())
		}
	}
	// Then the day comes.
	gs.processTick()
	if page = pageText(gs.currentScenePage()); !warned(gs) || gs.stores.Morale != 55 || !strings.Contains(page, "missed payday and owe the crew 6g") || !strings.Contains(page, "from 75 to 55") {
		t.Fatalf("no word after the missed payday: %q", page)
	}
}

func TestNoWarningWhenCovered(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := quietSea(t, 1)
	gs.hold.Gold = 6
	for range 2 * month {
		if gs.worldTick(); gs.inScene() && gs.clock.CurrentTick() < 2*month {
			t.Fatal("warned about a covered bill")
		}
	}
}

// Buying food puts the first warning right. Running out again is news.
func TestShortageReturns(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := lateInMonth(t)
	gs.stores.Food, gs.stores.Portions = 0, 0
	gs.worldTick()
	if !warned(gs) || !strings.Contains(pageText(gs.currentScenePage()), "need 1 ration more") {
		t.Fatal("silent about the empty stores")
	}
	answerWarning(gs, 1)
	gs.stores.Food = 1
	gs.worldTick()
	gs.stores.Food = 0
	gs.worldTick()
	if !warned(gs) {
		t.Fatal("silent the second time")
	}
}

// From 40, one night without food or wages ends at zero. Nobody reaches that
// night without having answered, however they travel.
func TestZeroNeverComesUnannounced(t *testing.T) {
	keepView(t)
	for _, morale := range []int{21, 40, 55, 75, 100} {
		ViewType = world.ViewTypeMainMap
		gs := quietSea(t, 1)
		gs.stores.Morale, gs.hold.Gold, gs.stores.Food = morale, 0, 0
		last := ""
		for range 20 * month {
			gs.travelRate = 64
			gs.advanceTravel(60)
			if ViewType == world.ViewTypeBrawl {
				break
			}
			if warned(gs) {
				last = pageText(gs.currentScenePage())
				answerWarning(gs, 1)
			} else if ViewType == world.ViewTypeMutiny {
				if gs.stores.Morale == 0 && !strings.Contains(last, "to zero that day and the crew fights you for the ship") {
					t.Fatalf("morale %d: zero came after %q", morale, last)
				}
				gs.answerCrew("R")
			}
		}
		if ViewType != world.ViewTypeBrawl || !strings.Contains(last, "to zero that day and the crew fights you for the ship") {
			t.Fatalf("morale %d: the crew rose after %q", morale, last)
		}
	}
}

// The month that set off a mutiny is settled by winning the fight.
func TestWinningAMutinyClearsItsWarning(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := quietSea(t, 1)
	gs.stores.Morale, gs.stores.Heard, gs.stores.Food = 15, true, 0
	gs.processTick()
	if ViewType != world.ViewTypeBrawl || gs.stores.Trouble.Tick == 0 {
		t.Fatalf("no mutiny after the hungry month: view %d, %+v", ViewType, gs.stores)
	}
	winMutiny(t, gs)
	gs.leaveBrawl()
	gs.paused, gs.stores.Food, gs.hold.Gold = false, maxFood, 100
	gs.processTick()
	if gs.stores.Morale != lowMorale || gs.inScene() || ViewType != world.ViewTypeMainMap {
		t.Fatalf("still hearing about it: %q", pageText(gs.currentScenePage()))
	}
}

func TestWarningSurvivesReload(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.stores.Trouble = crewTrouble{Tick: 1, Before: 75, Unpaid: true}
	gs.stores.Arrears, gs.stores.Morale = 6, 55
	gs.warnOfCrew()
	want := pageText(gs.currentScenePage())
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !warned(loaded) || pageText(loaded.currentScenePage()) != want {
		t.Fatal("the warning didn't come back")
	}
}

func TestWarningLeadsToPort(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := lateInMonth(t)
	gs.hold.Gold = 0
	gs.worldTick()
	answerWarning(gs, 0)
	if gs.markedPort() == nil || !gs.paused || ViewType != world.ViewTypeMainMap {
		t.Fatal("no port marked")
	}
	// Leaving port short brings the crew aft while the quay is still alongside.
	gs = newVoyage(zap.NewNop().Sugar(), 42)
	gs.hold.Gold, gs.stores.Food = 0, 0
	if !gs.tryOpenDock() {
		t.Fatal("no opening port")
	}
	port := gs.dockTown
	gs.closeDock()
	gs.processTick()
	if !warned(gs) || !strings.HasPrefix(gs.currentScenePage().choices[0].label, "Go into "+port.GetName()) {
		t.Fatal("no way back into port")
	}
	answerWarning(gs, 0)
	if ViewType != world.ViewTypeDock || gs.dockTown != port || gs.inScene() || gs.dockPage != dockPageMerchant || gs.merchantSel != int(economy.GoodProvisions) {
		t.Fatal("didn't go back into port")
	}
}

// WARN=1 go test ./internal/game -run TestWarningRate -v
// How often two careful openings hear from the crew before 120 legs are up.
func TestWarningRate(t *testing.T) {
	if os.Getenv("WARN") == "" {
		t.Skip("set WARN=1")
	}
	for _, role := range []string{"mail", "trade"} {
		for seed := range 8 {
			heard = 0
			s := runFreightTrial(t, seed, role, 120)
			t.Logf("%s, seed %d: %d warnings in %d months over %d legs", role, seed, heard, s[1].ticks/month, s[1].legs)
		}
	}
}
