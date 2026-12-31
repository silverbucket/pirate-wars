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
	escort := func(steps int, order string) func(*GameState) {
		return func(gs *GameState) {
			shot("flank", 0, nil)(gs)
			if err := gs.beginEscort(); err != nil {
				panic(err)
			}
			switch order {
			case "shoal", "shoal-turn", "shoal-fire", "shoal-wide", "shoal-chase":
				press(gs, "N")
			case "point", "point-turn", "point-fire", "point-pursuit", "point-stern", "point-wide":
				press(gs, "N", "N")
			}
			gs.duel.land.Paint(time.Second)
			if order == "wind" {
				press(gs, "A", "A", "A", "A", "A")
			}
			if steps > 0 {
				press(gs, "Space")
			}
			switch order {
			case "hooks", "hooks-won", "hooks-taken":
				meetBoarders(gs)
				if order != "hooks" {
					fightEscortDeck(gs, 61)
					if order == "hooks-taken" {
						press(gs, "Enter")
					}
				}
				return
			case "shoal-wide":
				sailEscort(gs, 1)
				press(gs, "P", "V")
				for range 120 {
					gs.advanceDuel(60)
				}
			case "shoal-chase":
				closeOnBrig(gs)
				for step := 7; step < steps; step += 8 {
					sailEscort(gs, step)
					closeOnBrig(gs)
				}
			case "shoal-turn":
				closeOnBrig(gs)
				sailEscort(gs, 91)
				press(gs, "Space")
			case "shoal-fire":
				press(gs, "A")
				sailEscort(gs, 70)
				press(gs, "Space")
			case "point-pursuit", "point-stern", "point-wide":
				start := 20
				if order != "point-pursuit" {
					start = 0
				}
				for step := start; step < steps && !gs.duel.fight.Done(); step += 12 {
					sailEscort(gs, step)
					closeOnBrig(gs)
				}
			case "point-fire":
				press(gs, "D")
				sailEscort(gs, 110)
				press(gs, "Space")
			case "point-turn":
				press(gs, "D", "D")
			case "exchange":
				sailEscort(gs, 80)
				press(gs, "Space")
			case "fire":
				sailEscort(gs, 108)
				press(gs, "Space")
			case "late", "overview":
				sailEscort(gs, 68)
				closeOnBrig(gs)
			case "pursue", "deck-fight", "recover":
				sailEscort(gs, 119)
				chasePrize(gs)
			case "close", "fight", "yield":
				sailEscort(gs, 40)
				closeOnBrig(gs)
			}
			if order == "fight" || order == "yield" {
				sailEscort(gs, 315)
				if order == "yield" {
					press(gs, "Y", "Y")
				} else {
					closeOnBrig(gs)
				}
			}
			sailEscort(gs, steps)
			if order == "deck-fight" {
				fightEscortDeck(gs, 5)
			}
			if order == "recover" {
				fightEscortDeck(gs, 61)
				press(gs, "Enter")
			}
			if order == "overview" || order == "point-wide" {
				press(gs, "P", "V")
				for range 120 {
					gs.advanceDuel(60)
				}
			}
		}
	}
	crossing := func(name string, step int, engage bool) func(*GameState) {
		return func(gs *GameState) {
			ticks := 0
			if name == "convoy" {
				ticks = 5
			}
			shot(name, ticks, nil)(gs)
			press(gs, "C")
			gs.duel.land.Paint(time.Second)
			if step > 0 && name == "convoy" {
				sailConvoy(gs, step, engage)
			} else if step > 0 {
				press(gs, "Space")
				if engage {
					sailEscort(gs, 162)
					press(gs, "Space")
					if step > 200 {
						sailEscort(gs, 200)
						press(gs, "D", "D")
					}
				}
				sailEscort(gs, step)
			}
		}
	}
	career := func(name, moment string) func(*GameState) {
		return func(gs *GameState) {
			if moment == "letter" || moment == "void" {
				shot(name, 0, nil)(gs)
				gs.issueLetter(gs.navy.flag)
				if moment == "letter" {
					return
				}
				press(gs, "C")
			} else {
				crossing(name, 0, false)(gs)
			}
			if moment == "start" {
				return
			}
			press(gs, "Space", "F")
			switch name {
			case "north":
				end := 1100
				if moment == "quay" {
					end = 820
				}
				if moment == "guns" {
					end = 410
				}
				sailNorthernEscort(gs, end)
				if moment == "log" {
					press(gs, "Enter", "G")
				}
			case "flank":
				if moment == "lost" {
					sailEscort(gs, 800)
					return
				}
				boardSeizedCargo(gs)
				if moment == "deck" {
					press(gs, "Enter")
					return
				}
				fightEscortDeck(gs, 61)
				press(gs, "Enter")
				if moment == "orders" {
					press(gs, "Enter")
				} else if moment == "void" {
					press(gs, "Enter")
					gs.closeShips()
					press(gs, "G")
				}
			case "convoy":
				sailEscort(gs, 60)
				press(gs, "D")
				sailEscort(gs, 400)
				fightEscortDeck(gs, 61)
				if moment == "choice" {
					return
				}
				press(gs, "Enter")
				if moment == "log" || moment == "recovery" {
					press(gs, "Enter")
					gs.closeShips()
					gs.spendRest()
					if moment == "log" {
						press(gs, "G")
					}
				}
			}
		}
	}
	demand := func(moment string) func(*GameState) {
		return func(gs *GameState) {
			shot("flank", 0, nil)(gs)
			stopRunner(gs)
			press(gs, "C")
			if moment == "demand" {
				return
			}
			press(gs, "Space")
			gs.processTick()
			gs.processTick()
			if moment == "seized" {
				press(gs, "C", "Space")
				sailEscort(gs, 800)
			}
		}
	}
	headwind := func(port, moment string) func(*GameState) {
		return func(gs *GameState) {
			shot(port, 0, nil)(gs)
			if moment == "map" {
				return
			}
			press(gs, "C")
			gs.duel.land.Paint(time.Second)
			if moment == "opening" {
				return
			}
			press(gs, "Space")
			if moment != "lost" {
				if port == "crown-reef" {
					sailEscort(gs, 26)
				}
				press(gs, "Space")
			}
			if moment == "shot" {
				sailEscort(gs, 29)
				return
			}
			sailEscort(gs, 500)
			if moment == "office" {
				visitBitterBay(gs)
			}
		}
	}
	return []shotSpec{
		{name: "wp-8-wind-map", setup: headwind("bitter-bay", "map")},
		{name: "wp-8-wind-delivery", setup: headwind("bitter-bay", "delivery")},
		{name: "wp-8-wind-office", setup: headwind("bitter-bay", "office")},
		{name: "wp-8-wind-opening", setup: headwind("crown-reef", "opening")},
		{name: "wp-8-wind-shot", setup: headwind("crown-reef", "shot")},
		{name: "wp-8-wind-lost", setup: headwind("crown-reef", "lost")},
		{name: "wp-8-wind-landed", setup: headwind("crown-reef", "landed")},
		{name: "wp-8-career-demand", setup: demand("demand")},
		{name: "wp-8-career-released", setup: demand("released")},
		{name: "wp-8-career-seized", setup: demand("seized")},
		{name: "wp-8-career-letter", setup: career("flank", "letter")},
		{name: "wp-8-career-void", setup: career("flank", "void")},
		{name: "wp-8-career-recovery", setup: career("convoy", "recovery")},
		{name: "wp-8-career-start", setup: career("convoy", "start")},
		{name: "wp-8-career-guns", setup: career("north", "guns")},
		{name: "wp-8-career-quay", setup: career("north", "quay")},
		{name: "wp-8-career-north", setup: career("north", "result")},
		{name: "wp-8-career-log", setup: career("north", "log")},
		{name: "wp-8-career-deck", setup: career("flank", "deck")},
		{name: "wp-8-career-prize", setup: career("flank", "result")},
		{name: "wp-8-career-orders", setup: career("flank", "orders")},
		{name: "wp-8-career-loss", setup: career("flank", "lost")},
		{name: "wp-8-career-choice", setup: career("convoy", "choice")},
		{name: "wp-8-career-clear", setup: career("convoy", "clear")},
		{name: "wp-8-career-later", setup: career("convoy", "log")},
		{name: "wp-8-chart-distant", setup: shot("convoy", 0, nil)},
		{name: "wp-8-chart-closer", setup: shot("convoy", 5, nil)},
		{name: "wp-8-chart-convoy", setup: crossing("convoy", 0, false)},
		{name: "wp-8-chart-convoy-shot", setup: crossing("convoy", 114, true)},
		{name: "wp-8-chart-convoy-chase", setup: crossing("convoy", 268, false)},
		{name: "wp-8-chart-convoy-lost", setup: crossing("convoy", 360, false)},
		{name: "wp-8-chart-convoy-landed", setup: crossing("convoy", 600, true)},
		{name: "wp-8-chart-shot", setup: crossing("flank", 165, true)},
		{name: "wp-8-chart-delivered", setup: crossing("flank", 720, true)},
		{name: "wp-8-chart-map", setup: shot("flank", 0, nil)},
		{name: "wp-8-chart-south", setup: crossing("flank", 0, false)},
		{name: "wp-8-chart-north", setup: crossing("north", 0, false)},
		{name: "wp-8-chart-search", setup: crossing("flank", 172, false)},
		{name: "wp-8-chart-seized", setup: crossing("flank", 210, false)},
		{name: "wp-8-escort", setup: escort(0, "")},
		{name: "wp-8-escort-shoal", setup: escort(0, "shoal")},
		{name: "wp-8-escort-shoal-wide", setup: escort(1, "shoal-wide")},
		{name: "wp-8-escort-shoal-taken", setup: escort(184, "shoal-turn")},
		{name: "wp-8-escort-shoal-chase", setup: escort(270, "shoal-chase")},
		{name: "wp-8-escort-shoal-miss", setup: escort(144, "shoal")},
		{name: "wp-8-escort-shoal-turn", setup: escort(111, "shoal-turn")},
		{name: "wp-8-escort-shoal-guns", setup: escort(76, "shoal-fire")},
		{name: "wp-8-escort-shoal-out", setup: escort(600, "shoal-fire")},
		{name: "wp-8-escort-point", setup: escort(0, "point")},
		{name: "wp-8-escort-point-miss", setup: escort(144, "point")},
		{name: "wp-8-escort-point-stern", setup: escort(244, "point-stern")},
		{name: "wp-8-escort-point-wide", setup: escort(244, "point-wide")},
		{name: "wp-8-escort-point-stern-land", setup: escort(252, "point-stern")},
		{name: "wp-8-escort-point-reaim", setup: escort(114, "point-pursuit")},
		{name: "wp-8-escort-point-seized", setup: escort(135, "point-pursuit")},
		{name: "wp-8-escort-point-turn", setup: escort(112, "point-turn")},
		{name: "wp-8-escort-point-fire", setup: escort(114, "point-fire")},
		{name: "wp-8-escort-point-out", setup: escort(500, "point-fire")},
		{name: "wp-8-escort-bearing", setup: escort(235, "late")},
		{name: "wp-8-escort-overview", setup: escort(235, "overview")},
		{name: "wp-8-escort-wind", setup: escort(0, "wind")},
		{name: "wp-8-escort-hit", setup: escort(89, "")},
		{name: "wp-8-escort-exchange", setup: escort(89, "exchange")},
		{name: "wp-8-escort-ready", setup: escort(84, "")},
		{name: "wp-8-escort-search", setup: escort(108, "")},
		{name: "wp-8-escort-seized", setup: escort(160, "")},
		{name: "wp-8-escort-broadside", setup: escort(111, "fire")},
		{name: "wp-8-escort-defense", setup: escort(125, "fire")},
		{name: "wp-8-escort-return", setup: escort(170, "fire")},
		{name: "wp-8-escort-arrival", setup: escort(251, "fire")},
		{name: "wp-8-escort-landed", setup: escort(400, "fire")},
		{name: "wp-8-escort-turn", setup: escort(74, "close")},
		{name: "wp-8-escort-pass", setup: escort(115, "close")},
		{name: "wp-8-escort-clear", setup: escort(185, "close")},
		{name: "wp-8-escort-safe", setup: escort(320, "close")},
		{name: "wp-8-escort-fight", setup: escort(345, "fight")},
		{name: "wp-8-escort-yield", setup: escort(330, "yield")},
		{name: "wp-8-escort-pursue", setup: escort(201, "pursue")},
		{name: "wp-8-escort-deck-fight", setup: escort(270, "deck-fight")},
		{name: "wp-8-escort-deck", setup: escort(270, "pursue")},
		{name: "wp-8-escort-recover", setup: escort(270, "recover")},
		{name: "wp-8-escort-hooks", setup: escort(600, "hooks")},
		{name: "wp-8-escort-hooks-won", setup: escort(600, "hooks-won")},
		{name: "wp-8-escort-hooks-taken", setup: escort(600, "hooks-taken")},
		{name: "wp-8-escort-away", setup: escort(350, "")},
		{name: "wp-8-escort-cover", setup: escort(600, "close")},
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
