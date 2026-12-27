package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestTravelRateWritesStayInTravel(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, file := range files {
		if file == "travel.go" || strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		check := func(e ast.Expr) {
			if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == "travelRate" {
				t.Errorf("%s: change travel speed through travel.go", fset.Position(e.Pos()))
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.AssignStmt:
				for _, lhs := range stmt.Lhs {
					check(lhs)
				}
			case *ast.IncDecStmt:
				check(stmt.X)
			case *ast.KeyValueExpr:
				if id, ok := stmt.Key.(*ast.Ident); ok && id.Name == "travelRate" {
					t.Errorf("%s: initialize speed through travel.go", fset.Position(id.Pos()))
				}
			}
			return true
		})
	}
}

func TestSquallOutranksLaterWoundWarningAtSpeed(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 18)
	// Find the first warning without advancing ships or using a fixed chart size.
	for !gs.inSquall(gs.player.GetPos(), gs.squallWarningRange()) {
		if gs.clock.CurrentTick() >= 4*economy.TicksPerMonth {
			t.Fatal("expected a squall on the opening anchorage")
		}
		gs.clock.Tick()
	}
	tick := gs.clock.CurrentTick()
	gs.clock = economy.ClockAt(tick - 1)
	gs.company.Profile.TreatBy = tick + woundWarningTicks
	gs.company.Profile.Health = boardingInjury
	gs.travelRate = courseRunRate
	gs.advanceTravel(4)
	if gs.clock.CurrentTick() != tick || gs.travelRate != 1 || gs.tickProgress != 0 || !strings.Contains(strings.ToLower(gs.activeNotice()), "squall") {
		t.Fatalf("tick %d, speed %d, remainder %d, notice %q", gs.clock.CurrentTick(), gs.travelRate, gs.tickProgress, gs.activeNotice())
	}
	count := 0
	for _, e := range gs.history {
		if e.Tick == tick && strings.Contains(string(e.Event), "One week to treat") {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("got %d wound reminders in the log", count)
	}
}

func TestHostileTurnDelaysVictoryWithoutMovingPrize(t *testing.T) {
	gs := seaBattle(t)
	gs.collectStops = true
	gs.interrupt(Stop{Reason: stopHostile, Text: "Patrol closing"})
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Struck })
	gs.finishStops()
	if ViewType != world.ViewTypeMainMap || gs.activeNotice() != "Patrol closing" || !gs.paused {
		t.Fatal("expected the patrol warning before the victory scene")
	}
	tick := gs.clock.CurrentTick()
	gs.handleKeyPress("Space")
	gs.advanceTravel(4)
	if ViewType != world.ViewTypeScene || gs.scene.Kind != victoryScene || !gs.validScene() || gs.clock.CurrentTick() != tick {
		t.Fatalf("victory lost or voyage advanced: view %d, tick %d", ViewType, gs.clock.CurrentTick())
	}
}
