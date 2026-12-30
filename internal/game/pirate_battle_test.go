package game

import (
	"reflect"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func pirateDuel(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 8)
	onlyPirate(gs, gs.pirates[busiestLane])
	p := gs.pirate
	if p == nil {
		t.Fatal("missing pirate")
	}
	at := p.Ship.GetPos()
	taken := gs.buildOccupancy()
	for _, d := range common.Directions {
		pos := common.AddDirection(at, d)
		if gs.world.InOcean(pos) && !taken.IsOccupied(pos, "") {
			gs.player.SetPos(pos)
			break
		}
	}
	gs.hold.Cargo.Add(economy.GoodRum, gs.hold.Cargo.FreeSpace())
	p.Target, p.Mode, p.Seen, p.Heading = gs.player.GetID(), "hail", gs.player.GetPos(), gs.player.GetFacing()
	ViewType = world.ViewTypeToll
	gs.refreshActionBar()
	touch(t, gs, "Fight")
	if ViewType != world.ViewTypeBattle || gs.duel == nil || !gs.duel.voyage || gs.notoriety != 0 || gs.quarry() != p.Ship {
		t.Fatal("full hold prevented a lawful defence against a pirate")
	}
	return gs
}

// Only the pirate who is said to board does it. They try it against a new
// captain's crew, and you can still sail out of reach.
func TestOnlyTheBoardingPirateBoards(t *testing.T) {
	for _, way := range []pirateWay{takesHalf, boardsOnHail, prefersWeak} {
		t.Run(string(way), func(t *testing.T) {
			gs := pirateDuel(t)
			p := gs.pirate
			p.Way = way
			if way == boardsOnHail { // They ask nothing, so contact alone starts it.
				gs.pursuit, gs.duel, p.Mode = pursuit{}, nil, "close"
				ViewType = world.ViewTypeMainMap
				gs.pirateContact()
			}
			if !gs.fighting() || gs.duel == nil || strings.Contains(gs.duel.advice(), "means to board") != (way == boardsOnHail) {
				t.Fatal("no fight, or the wrong warning before it")
			}
			setup := gs.battleSetup(gs.quarry())
			if again, err := gs.snapshot().restore(gs.logger); err != nil || !reflect.DeepEqual(setup, again.battleSetup(again.quarry())) {
				t.Fatalf("a reload changed the pirate: %v", err)
			}
			setup.Sea = rules.Sea{}
			fight := func(run bool) (sent, hooked int) {
				for i := range 40 {
					s, from := setup, 45*float64(i%8)
					s.Seed = uint64(i)
					s.Ships[rules.B].Position = s.Ships[rules.A].Position.Add(rules.Forward(from).Scale(rules.CellSize))
					s.Ships[rules.B].Heading = rules.Compass(from + 180)
					f, err := rules.New(s)
					if err != nil {
						t.Fatal(err)
					}
					party, hooks := false, false
					for step := 0; !f.Done() && step < 300/rules.StepSeconds; step++ {
						v, them := f.View(rules.A), f.Decide(rules.B)
						var you rules.Orders
						if run {
							you = rules.Orders{Helm: true, Heading: rules.Bearing(v.Foe.Position, v.You.Position), Sail: true, Trim: rules.Full}
						}
						f.Step(you, them)
						party = party || them.Crew == rules.BoardHer
						hooks = hooks || f.View(rules.A).Grapple.On
					}
					if party {
						sent++
					}
					if hooks {
						hooked++
					}
				}
				return sent, hooked
			}
			sent, hooked := fight(false)
			_, caught := fight(true)
			t.Logf("sent a party in %d of 40 fights, hooked on in %d, and in %d when you ran", sent, hooked, caught)
			if way != boardsOnHail {
				if sent > 0 {
					t.Error("a pirate who never said so tried to board")
				}
			} else if sent < 20 || hooked < 8 || caught > hooked/2 {
				t.Error("want a party in half the fights, hooks in a fifth, and a chance to run")
			}
		})
	}
}

func TestPirateDuelReloadAndSurrender(t *testing.T) {
	gs := pirateDuel(t)
	setup := gs.battleSetup(gs.quarry())
	foe := setup.Ships[rules.B]
	if foe.Skill != 1 || foe.Hands != 10 || !foe.Boards || foe.Hull != rules.Sloop {
		t.Fatalf("wrong pirate aboard: %+v", foe)
	}
	save := gs.snapshot()
	again, err := save.restore(gs.logger)
	if err != nil || !again.fighting() || again.duel == nil || !reflect.DeepEqual(setup, again.battleSetup(again.quarry())) {
		t.Fatalf("failed to restore pirate fight: %v", err)
	}
	save.Pursuit.Fighting = false
	if _, err := save.restore(gs.logger); err == nil {
		t.Fatal("accepted pirate battle without opposing ship")
	}
	again.banked = 180
	press(again, "Y")
	press(again, "Y")
	for range 30 {
		again.advanceDuel(60)
		if !again.fighting() {
			break
		}
	}
	again.closeBattle()
	if again.scene.Kind != defeatScene || !again.scene.Battle.Pirate || strings.Contains(pageText(again.currentScenePage()), "merchant") {
		t.Fatal("wrong defeat after surrender")
	}
	readScene(again)
	touch(t, again, "Keep this captain")
	press(again, "Enter")
	finishPassage(t, again, 6)
	if again.banked != 180 || again.notoriety != 0 {
		t.Fatal("pirate ransom or crime charged for self defence")
	}
	if l := again.battleLoss(battleReport{Flag: "Pirate", Captain: "Trader", Loss: "struck"}); l.months != 4 || l.cost != 36 {
		t.Fatal("peaceful merchant treated as a raider")
	}
}

func TestPirateDuelSettlesOnce(t *testing.T) {
	for _, outcome := range []rules.Outcome{rules.Afloat, rules.Struck, rules.Sunk, rules.Captured} {
		t.Run(string(outcome), func(t *testing.T) {
			gs := pirateDuel(t)
			r := endResult(gs, func(_, them *rules.After) { them.Outcome = outcome; them.H = 63 })
			gs.settleBattle(r)
			n := len(gs.history)
			gs.settleBattle(r)
			gs.closeBattle()
			if gs.fighting() || gs.inScene() || gs.notoriety != 0 || gs.hold.Cargo.FreeSpace() != 0 || len(gs.history) != n {
				t.Fatal("double settlement, merchant prize or crime")
			}
			next, err := gs.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			if outcome == rules.Afloat {
				if next.pirate == nil || next.pirate.Ship.Condition().H != 63 || next.pirate.Mode == "fight" || next.pirate.Target != "" {
					t.Fatal("escaped pirate still fighting or healed at sea")
				}
			} else if next.pirate != nil || next.npcs.GetByID(r.Ships[rules.B].ShipID) != nil || next.rest.Ship != "" {
				t.Fatal("defeated pirate still on chart")
			}
		})
	}
}

func TestSinkingPirateQuarryReleasesChase(t *testing.T) {
	gs := seaBattle(t)
	gs.pirate.Mode, gs.pirate.Target = "close", gs.quarry().GetID()
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Sunk })
	if gs.pirate.Target != "" {
		t.Fatal("pirate still chasing a sunk ship")
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}
