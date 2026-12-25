package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"pirate-wars/cmd/gfx"

	"go.uber.org/zap"
)

// A day of the old clock is now a month, so hours, clock times and numbered
// days mean nothing to a player. Read every string the game can show.
func TestNoClockTimesInGameText(t *testing.T) {
	stale := regexp.MustCompile(`(?i)%02d:%02d|\b\d\d:\d\d\b|\w/h\b|%dh\b|\b\d+h\b|%d h\b|\bhours?\b|midnight|\bday %d|\bD%d|\bday \d|every two days|%d nights|per meal\b|%d ticks|per tick`)
	read := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (path == "scripts" || path == "docs" || strings.HasPrefix(d.Name(), ".") && path != ".") {
			return filepath.SkipDir
		}
		// resources.go holds the tileset as one enormous string.
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || d.Name() == "resources.go" {
			return nil
		}
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			read++
			if match := stale.FindString(text); match != "" {
				t.Errorf("%s: %q still tells clock time in %q", set.Position(lit.Pos()), match, text)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if read < 1000 {
		t.Fatalf("read only %d strings", read)
	}
}

func TestForecastNamesMonths(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	due, _ := gs.payday()
	if got := dueDate(due); got != "1 May" {
		t.Fatalf("first wages due %s", got)
	}
	if gs.mealsLeft() != 4 || gs.fedThrough() != "July" || gs.nextStores() != "1 April" {
		t.Fatalf("%d months of stores last through %s, next drawn %s", gs.mealsLeft(), gs.fedThrough(), gs.nextStores())
	}
	gs.stores.Food, gs.company.Hands, gs.stores.Arrears = maxFood, 2, 99
	food, pay := gs.helmStores()
	if food != "48 months" || pay != "Pay 1 May · 100g" {
		t.Fatalf("helm shows %q and %q", food, pay)
	}
	room := sidePanelRect.Dx() - 24 - 35
	if w := gfx.TextWidthFace(food, gfx.FaceMedium()) + gfx.TextWidthFace(pay, gfx.FaceMedium()); w+6 > room {
		t.Fatalf("%d pixels of stores and pay in %d", w, room)
	}
	gs.stores.Arrears = 0
	if gs.fedThrough() != "March 1694" {
		t.Fatalf("four years of stores last through %s", gs.fedThrough())
	}
	for ticks, want := range map[int]string{240: "30 days", 239: "29 days", 60: "7 days", 8: "1 day", 7: "less than a day", 0: "less than a day"} {
		if got := gs.daysLeft(ticks); got != want {
			t.Errorf("%d ticks to live shown as %s, want %s", ticks, got, want)
		}
	}
	if truce, next := gs.treaty("English"); truce || gs.warStatus("English") != "Campaign until July" || next != 4 {
		t.Fatalf("war status %q", gs.warStatus("English"))
	}
}
