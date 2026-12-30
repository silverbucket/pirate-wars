package game

import (
	"os"
	"testing"

	"go.uber.org/zap"
	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func TestRescueTerms(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	r := battleReport{Captain: "Martín", Flag: "Spanish", Loss: "struck"}
	for _, tc := range []struct{ bank, months, cost int }{{0, 6, 0}, {24, 6, 0}, {25, 4, 5}, {180, 4, 36}, {500, 4, 60}} {
		gs.banked = tc.bank
		if l := gs.battleLoss(r); l.months != tc.months || l.cost != tc.cost {
			t.Fatalf("%d: %+v", tc.bank, l)
		}
	}
	gs.changeStanding("Spanish", -50)
	gs.loss = gs.battleLoss(r)
	ViewType = world.ViewTypeLoss
	checkChoiceLayout(t, gs, gs.rescueScreen())
	press(gs, "F")
	if gs.loss.months != 3 || gs.loss.cost != 125 {
		t.Fatal(gs.loss)
	}
	checkChoiceLayout(t, gs, gs.rescueScreen())
	press(gs, "F")
	if gs.loss.months != 12 || gs.loss.cost != 0 {
		t.Fatal(gs.loss)
	}
	gs.banked = 80
	press(gs, "F", "B")
	finishPassage(t, gs, 3)
	if gs.flagship.H != 100 || gs.totalGold() != 0 || gs.debt.Owed != 0 {
		t.Fatal("wrong court payment or hull cost")
	}
}

func finishPassage(t *testing.T, gs *GameState, months int) {
	t.Helper()
	start := gs.clock.CurrentTick()
	for gs.months.remaining > 0 {
		gs.advanceMonths(240)
	}
	if gs.clock.CurrentTick() != start+months*economy.TicksPerMonth || ViewType != world.ViewTypeDock || gs.dockTown == nil || gs.adjacentDockTown() != gs.dockTown || gs.portClosed(gs.dockTown) {
		t.Fatalf("failed passage: tick %d, view %d, loss %+v", gs.clock.CurrentTick(), ViewType, gs.loss)
	}
}

func TestRescueAfterBattle(t *testing.T) {
	gs := sink(t, false)
	gs.saves = careerSaves{dir: t.TempDir(), started: true}
	gs.banked = 180
	captain := gs.company.Captain
	readScene(gs)
	touch(t, gs, "Keep this captain")
	press(gs, "Enter")
	finishPassage(t, gs, 8)
	again := atTitle(t, gs.saves.dir, 1)
	press(again, "Enter")
	if again.roundsAboard() != 36 || again.company.Captain != captain || again.debt.Owed != 60 || again.banked != 180 || !again.wreckage.Present || again.flagship.H != 60 || again.fighting() {
		t.Fatal("rescue failed to persist")
	}
}

func TestRepeatedRescue(t *testing.T) {
	keepView(t)
	n := 2
	if os.Getenv("RESCUE_SOAK") == "1" {
		n = 200
	}
	for cause, name := range []string{"rocks", "crew", "sunk", "pirate", "court", "merchant"} {
		t.Run(name, func(t *testing.T) {
			for seed := 1; seed <= n; seed++ {
				ViewType = world.ViewTypeMainMap
				gs := newVoyage(zap.NewNop().Sugar(), uint64(seed))
				for i := range 3 {
					gs.hold.Gold = 0
					gs.hold.Cargo.Add(economy.GoodRum, 8)
					gs.flagship.Fittings.FineSails = true
					xp := gs.company.Experience
					r := battleReport{Captain: "May", Flag: "English", Loss: "struck"}

					switch cause {
					case 0:
						gs.flagship.H = 0
						gs.checkLoss()
					case 1:
						loseMutiny(gs)
					default:
						switch cause {
						case 2:
							r.Loss = ""
						case 3:
							r.Flag, r.Pirate = "Pirate", true
						case 4:
							gs.changeStanding("English", -100)
						}
						gs.loss = gs.battleLoss(r)
						ViewType = world.ViewTypeLoss
					}
					press(gs, "B")
					if gs.loss.pending {
						t.Fatal("bought a ship with no money")
					}
					press(gs, "Enter")
					finishPassage(t, gs, []int{6, 3, 8, 6, 12, 6}[cause])
					if gs.debt.Owed != min(120, 60*(i+1)) || gs.hold.Gold != 20 || gs.hold.Cargo.Total() != 0 || gs.company.aboardHands() != 8 || gs.flagship.H != 60 || gs.flagship.Fittings.FineSails || gs.company.Experience != xp/2 || gs.stores.Food != 1 {
						t.Fatalf("seed %d loss %d failed", seed, i)
					}
					press(gs, "Escape")
					if _, err := gs.snapshot().restore(gs.logger); err != nil {
						t.Fatalf("seed %d loss %d: %v", seed, i, err)
					}
				}
			}
		})
	}
}

func TestRansomAndSurvivors(t *testing.T) {
	gs := seaBattle(t)
	gs.banked = 180
	gs.company.Profile.TreatBy = gs.clock.CurrentTick() + 1
	gs.company.Profile.Health = 20
	gs.company.Profile.Mortal = true
	gs.company.Capstan = true
	captain, officers := gs.company.Captain, len(gs.company.Officers)
	endBattle(gs, func(you, _ *rules.After) { you.Outcome = rules.Struck })
	readScene(gs)
	touch(t, gs, "Keep this captain")
	checkChoiceLayout(t, gs, gs.rescueScreen())
	press(gs, "B", "B")
	finishPassage(t, gs, 4)
	if gs.roundsAboard() != 36 || gs.banked != 104 || gs.hold.Gold != 0 || gs.company.Captain != captain || len(gs.company.Officers) != officers || gs.company.Profile.Mortal || gs.company.Capstan || gs.wreckage.Present {
		t.Fatalf("incorrect ransom or survival after surrender: %dg", gs.banked)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}
