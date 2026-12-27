package npc

import (
	"reflect"
	"slices"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

func TestVisibleLoad(t *testing.T) {
	for units, want := range map[int]int{0: 0, 1: 1, 4: 1, 5: 2, 9: 2, 10: 3, 20: 3} {
		if got := Sight("flagship", common.Coordinates{}, 0, ship.Sloop, units, 20).LoadBand; got != want {
			t.Errorf("%d in hold gives band %d, want %d", units, got, want)
		}
	}
}

func TestCaptainDecisionOrder(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 5, Y: 5}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 15, Y: 5}, cfg)
	fleet := Npcs{}
	for _, x := range []int{6, 9, 12} {
		fleet.list = append(fleet.list, NewForTest(common.Coordinates{X: x, Y: 5}, a, b))
	}
	player := Sight("flagship", common.Coordinates{X: 11, Y: 5}, 0, ship.Sloop, 7, 10)
	rival := fleet.list[2].GetID()
	for _, test := range []struct {
		pace float64
		flee bool
		goal Goal
	}{{1, false, Close}, {1, true, Flee}, {0, true, Wait}} {
		battle := Engagement{ID: rival, Pace: test.pace, Flee: test.flee}
		want := []Intent{{Goal: Exchange}, {Goal: Deliver}, {Goal: test.goal, Target: player}}
		before := make([]Passage, len(fleet.list))
		for i := range fleet.list {
			before[i] = fleet.list[i].Passage()
		}
		for _, reverse := range []bool{false, true} {
			for i := range fleet.list {
				fleet.list[i].intent = Intent{}
			}
			if reverse {
				slices.Reverse(fleet.list)
			}
			fleet.Decide(player, battle)
			if reverse {
				slices.Reverse(fleet.list)
			}
			for i, n := range fleet.list {
				if n.intent != want[i] || !reflect.DeepEqual(n.Passage(), before[i]) {
					t.Fatalf("reverse=%v ship %d intent %+v, want %+v and unchanged passage", reverse, i, n.intent, want[i])
				}
			}
		}
	}
}
