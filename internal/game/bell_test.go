package game

import (
	"testing"

	"pirate-wars/internal/economy"
)

func TestManifestLineNamesEveryLot(t *testing.T) {
	gs := postCrossing(t)
	n := &gs.npcs.GetList()[0]
	if got := manifestLine(n); got != "6 bales of cloth" {
		t.Fatal(got)
	}
	n.TakeOn(economy.GoodRum, 1)
	if got := manifestLine(n); got != "1 barrel of rum and 6 bales of cloth" {
		t.Fatal(got)
	}
}
