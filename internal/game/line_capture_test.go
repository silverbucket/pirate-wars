//go:build capture

package game

import "time"

func lineShots(dir string) []shotSpec {
	// Orders use the live helm both at a pause and under way. Leave
	// the last frame open for the shot before sailing on.
	shot := func(trial string, ticks int, orders map[int][]string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/wp-8-" + trial + ".sav"); err != nil {
				panic(err)
			}
			for i := 0; i <= ticks; i++ {
				press(gs, orders[i]...)
				if i < ticks {
					if gs.paused {
						press(gs, "Space")
					}
					gs.processTick()
				}
			}
		}
	}
	runner := func(ticks int, order ...string) func(*GameState) {
		return shot("north", ticks, map[int][]string{2: order})
	}
	patrol := func(ticks int, order ...string) func(*GameState) {
		return shot("patrol", ticks, map[int][]string{4: order})
	}
	wide := []string{"A", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Left"}
	hold := map[int][]string{0: {"3"}}
	cover := map[int][]string{2: wide}
	draw := map[int][]string{5: {"A", "A", "A", "A", "A", "A"}}
	watch := map[int][]string{5: draw[5], 13: {"3"}}
	escort := func(steps int, orders map[int][]string, turn ...func(*GameState)) func(*GameState) {
		return func(gs *GameState) {
			shot("flank", 0, nil)(gs)
			if err := gs.beginEscort(); err != nil {
				panic(err)
			}
			gs.duel.land.Paint(time.Second)
			for _, steer := range turn {
				steer(gs)
			}
			if steps > 0 {
				press(gs, "Space")
			}
			for i := 0; i <= steps && !gs.duel.fight.Done(); i++ {
				sailEscort(gs, i)
				if keys := orders[i]; len(keys) > 0 {
					press(gs, keys...)
				}
			}
		}
	}
	single := map[int][]string{58: {"Space"}}
	swing := map[int][]string{58: {"Space"}, 64: {"A", "A", "A", "A", "A", "A", "A"}}
	pressIn := map[int][]string{64: {"D", "D"}}
	both := map[int][]string{58: single[58], 64: swing[64], 108: {"Space"}, 148: {"3", "F"}}
	return []shotSpec{
		{name: "wp-8-escort", setup: escort(0, nil)},
		{name: "wp-8-escort-ready", setup: escort(58, nil)},
		{name: "wp-8-escort-paused", setup: escort(58, map[int][]string{58: {"P"}})},
		{name: "wp-8-escort-broadside", setup: escort(60, single)},
		{name: "wp-8-escort-defense", setup: escort(77, single)},
		{name: "wp-8-escort-search", setup: escort(94, nil)},
		{name: "wp-8-escort-seized", setup: escort(250, single)},
		{name: "wp-8-escort-return", setup: escort(92, swing)},
		{name: "wp-8-escort-second", setup: escort(108, swing)},
		{name: "wp-8-escort-caught", setup: escort(180, swing)},
		{name: "wp-8-escort-rescue", setup: escort(111, both)},
		{name: "wp-8-escort-arrival", setup: escort(223, both)},
		{name: "wp-8-escort-landed", setup: escort(360, both)},
		{name: "wp-8-escort-pass", setup: escort(88, nil, closePass)},
		{name: "wp-8-escort-approach", setup: escort(64, nil, closePass)},
		{name: "wp-8-escort-miss", setup: escort(160, nil, closePass)},
		{name: "wp-8-escort-turn", setup: escort(88, pressIn, closePass)},
		{name: "wp-8-escort-duck", setup: escort(133, pressIn, closePass)},
		{name: "wp-8-escort-clear", setup: escort(194, pressIn, closePass)},
		{name: "wp-8-escort-cover", setup: escort(420, pressIn, closePass)},
		{name: "wp-8-flank", setup: shot("flank", 0, nil)},
		{name: "wp-8-flank-furled", setup: shot("flank", 0, hold)},
		{name: "wp-8-flank-decision", setup: shot("flank", 2, nil)},
		{name: "wp-8-convoy", setup: shot("convoy", 0, nil)},
		{name: "wp-8-convoy-light", setup: func(gs *GameState) {
			shot("convoy", 0, nil)(gs)
			gs.hold.Cargo.Remove(gs.navy.Line.Good, 13)
			press(gs, "Space")
			for range 5 {
				gs.processTick()
			}
		}},
		{name: "wp-8-convoy-turn", setup: shot("convoy", 5, nil)},
		{name: "wp-8-convoy-helm", setup: shot("convoy", 5, draw)},
		{name: "wp-8-convoy-chase", setup: shot("convoy", 9, draw)},
		{name: "wp-8-convoy-return", setup: shot("convoy", 13, draw)},
		{name: "wp-8-convoy-wait", setup: shot("convoy", 13, watch)},
		{name: "wp-8-convoy-race", setup: shot("convoy", 19, watch)},
		{name: "wp-8-convoy-landed", setup: shot("convoy", 24, watch)},
		{name: "wp-8-convoy-lost", setup: shot("convoy", 7, hold)},
		{name: "wp-8-convoy-hook", setup: shot("convoy", 11, map[int][]string{5: {"A", "A", "A"}})},
		{name: "wp-8-convoy-offer", setup: shot("convoy", 5, map[int][]string{5: {"3"}})},
		{name: "wp-8-convoy-price", setup: shot("convoy", 9, map[int][]string{5: {"3"}})},
		{name: "wp-8-convoy-old-turn", setup: shot("flank", 5, cover)},
		{name: "wp-8-convoy-old-loss", setup: shot("flank", 6, cover)},
		{name: "wp-8-north", setup: runner(0)},
		{name: "wp-8-north-turn", setup: runner(2)},
		{name: "wp-8-north-pursuit", setup: runner(5, "A")},
		{name: "wp-8-north-hooks", setup: runner(9, "A")},
		{name: "wp-8-north-cut", setup: shot("north", 9, map[int][]string{2: {"A"}, 9: {"1"}})},
		{name: "wp-8-north-give", setup: shot("north", 9, map[int][]string{2: {"A"}, 9: {"3"}})},
		{name: "wp-8-north-clear", setup: runner(12, "A", "A", "A")},
		{name: "wp-8-approach", setup: patrol(0)},
		{name: "wp-8-chart", setup: shot("patrol", 0, map[int][]string{0: {"M"}})},
		{name: "wp-8-warning", setup: patrol(2)},
		{name: "wp-8-search", setup: patrol(4)},
		{name: "wp-8-escape", setup: patrol(4, "A")},
		{name: "wp-8-confirm", setup: shot("patrol", 5, map[int][]string{5: {"3"}})},
		{name: "wp-8-yield", setup: patrol(5, "3")},
		{name: "wp-8-expired", setup: patrol(10)},
		{name: "wp-8-quay", setup: patrol(8, "A")},
		{name: "wp-8-safe", setup: patrol(9, "A", "2")},
		{name: "wp-8-sale", setup: shot("patrol", 8, map[int][]string{4: {"A"}, 8: {"Enter", "M", "Down", "A", "V"}})},
	}
}
