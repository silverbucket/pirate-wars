package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/battle"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/world"
)

func TestRaidPractice(t *testing.T) {
	gs := startDuel(t)
	before, sea := gs.snapshot(), gs.duel
	gs.tap(100, 430)
	if ViewType != world.ViewTypeBrawl || gs.brawl == nil || gs.brawl.raid == nil {
		t.Fatal("boarding button")
	}
	for i, key := range []string{"1", "2", "3", "4", "5", "6"} {
		gs.handleKeyPress(key)
		r := gs.brawl.raid
		if r.Setup.Hands != raidStarts[i].hands || r.Setup.Defend != (i == 3) || r.Setup.Rival != raidStarts[i].rival || r.linked {
			t.Fatal("wrong practice fight", key)
		}
		checkDuelButtons(t, gs)
	}
	gs.handleKeyPress("3")
	r := gs.brawl.raid
	gs.tap(1100, 765)
	gs.tap(900, 730)
	if r.Runner == nil {
		t.Fatal("send hand button")
	}
	gs.handleKeyPress("E")
	if r.Runner != nil {
		t.Fatal("recall hand")
	}
	gs.handleKeyPress("F")
	checkDuelButtons(t, gs)
	gs.handleKeyPress("P")
	runDuel(gs, 2)
	if !r.Follow || r.T > 0 {
		t.Fatal("rally and pause")
	}
	gs.handleKeyPress("P")
	runDuel(gs, 2)
	if r.T == 0 {
		t.Fatal("fight didn't start")
	}
	gs.handleKeyPress("X")
	runDuel(gs, 6)
	gs.refreshActionBar()
	if gs.brawl.state != brawlOver || !r.cut {
		t.Fatal("cut free")
	}
	checkDuelButtons(t, gs)
	gs.handleKeyPress("R")
	if gs.brawl.raid == r || gs.brawl.raid.Setup != r.Setup || gs.brawl.raid.Planks != r.Planks || gs.brawl.state != brawlOn {
		t.Fatal("retry didn't restore the encounter")
	}
	gs.tap(1180, 25)
	if ViewType != world.ViewTypeBattle || gs.duel != sea || !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("practice changed the voyage or duel")
	}
}

// Sail alongside the trader astern and match her heading before the hooks catch.
func hookedTrader(t *testing.T) *GameState {
	t.Helper()
	gs := startDuel(t)
	gs.openDuel(3, 2)
	gs.duel.slow = true
	for _, key := range []string{"B", "A", "A", "A", "Space"} {
		gs.handleKeyPress(key)
	}
	runDuel(gs, 67)
	for range 3 {
		gs.handleKeyPress("D")
	}
	runDuel(gs, 45)
	if gs.brawl == nil || gs.brawl.raid == nil || !gs.brawl.raid.linked || gs.duel != nil {
		t.Fatal("practice grapple didn't open a deck fight")
	}
	gs.refreshActionBar()
	checkDuelButtons(t, gs)
	return gs
}

func TestRaidDuel(t *testing.T) {
	for _, how := range []string{"delegate", "capture", "repel", "cut"} {
		t.Run(how, func(t *testing.T) {
			gs := hookedTrader(t)
			r := gs.brawl.raid
			d := r.sea
			if r.Setup.Hands != [2]int{7, 6} || r.Setup.Defend {
				t.Fatal("wrong boarding party", r.Setup)
			}
			v := d.now
			if how == "delegate" {
				gs.tap(762, 758)
				runDuel(gs, 17)
				if gs.duel != d || gs.brawl != nil || d.now.Step != v.Step+17 {
					t.Fatal("automatic exchanges did not resume")
				}
				return
			}
			gs.handleKeyPress("Enter")
			runDuel(gs, 2)
			if d.fight.View(battle.A).Step != v.Step {
				t.Fatal("sea clock ran during deck fight")
			}
			for _, m := range r.Men {
				if m.Kind == mutiny.Hand && r.Remaining(m.Side) > 5 {
					m.HP, m.Down = 0, r.T
				}
			}
			if how == "cut" {
				gs.handleKeyPress("X")
			} else {
				r.Finish("result", how == "capture")
			}
			runDuel(gs, 6)
			gs.handleKeyPress("Enter")
			if gs.duel != d || gs.brawl != nil || d.now.Grapple.On || d.now.Step != v.Step+1 || d.now.You.Crew != v.You.Crew-1 || d.now.Foe.Crew != v.Foe.Crew-2 {
				t.Fatal("incorrect handoff", d.now.Step, d.now.You.Crew, d.now.Foe.Crew)
			}
			if (how == "capture") != d.fight.Done() || !d.fight.Done() && !d.paused {
				t.Fatal("wrong duel outcome")
			}
			if d.now.You.Walking[battle.Guns] == 0 {
				t.Fatal("surviving gunners did not leave the rail")
			}
			f, _, err := battle.Replay(d.fight.Record())
			if err != nil || !reflect.DeepEqual(f.View(battle.A), d.now) || !reflect.DeepEqual(f.Result(), d.fight.Result()) {
				t.Fatal("deck result did not replay", err)
			}
		})
	}
}

// Sail the actual voyage opening, first one point of helm to starboard,
// then two more as the merchant crosses our bow.
func hookMerchant(t *testing.T, gs *GameState) *deckBattle {
	t.Helper()
	gs.duel.slow = true
	press(gs, "B", "D", "Space")
	runDuel(gs, 36)
	press(gs, "D", "D")
	runDuel(gs, 70)
	if ViewType != world.ViewTypeBrawl || gs.brawl == nil || gs.brawl.raid == nil || gs.brawl.practice || !gs.fighting() {
		t.Fatal("voyage grapple did not offer command")
	}
	gs.refreshActionBar()
	checkDuelButtons(t, gs)
	return gs.brawl.raid
}

func TestVoyageBoarding(t *testing.T) {
	gs := seaBattle(t)
	foe := gs.quarry()
	gs.company.hero(0).Post = firstMate
	gs.duel = gs.newBattle(foe)
	mate := gs.company.holder(firstMate)
	hp, xp, captain := mate.Profile.Health, mate.XP, gs.company.Profile.Health
	before := gs.snapshot()
	r := hookMerchant(t, gs)
	if r.Pike.Name != foe.GetName() || r.You.Name != mate.Name || r.Setup.Rival != mutiny.Merchant ||
		r.Setup.Drill[1] != gs.company.drill(mate) || r.Setup.Hands != [2]int{7, 4} || r.Setup.Defend {
		t.Fatal("wrong crew at the hooks", r.Setup)
	}
	press(gs, "R", "G", "1", "Escape", "Enter")
	runDuel(gs, 2)
	if gs.brawl.raid != r || r.T == 0 || !reflect.DeepEqual(gs.snapshot(), before) {
		t.Fatal("practice controls or the voyage ran during a raid")
	}
	press(gs, "ctrl+q")
	if gs.quitConfirmScreen().title != "Leave the Voyage?" {
		t.Fatal("quit treated boarding as practice")
	}
	press(gs, "Escape", "Enter")
	reloaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || reloaded.duel == nil || reloaded.duel.now.Step != 0 || reloaded.brawl != nil {
		t.Fatal("did not resume at the start of battle", err)
	}
	ViewType = world.ViewTypeBattle
	again := hookMerchant(t, reloaded)
	if again.Setup != r.Setup || again.Style != r.Style || again.Planks != r.Planks {
		t.Fatal("reload changed the boarding encounter")
	}

	// Leave one wounded hand and take the captain down. The victory
	// should carry through the battle ending, prize decision and reload.
	for _, m := range r.Men {
		if m.Kind == mutiny.Hand && m.Side == mutiny.With {
			m.HP, m.Down = 0, r.T
			break
		}
	}
	r.Pike.HP, r.Pike.Down = 0, r.T
	runDuel(gs, 7)
	press(gs, "Enter")
	if ViewType != world.ViewTypeBattle || gs.fighting() || gs.duel != r.sea || !gs.duel.fight.Done() ||
		gs.scene.Kind != victoryScene || !gs.scene.Battle.Boarded || gs.scene.Battle.Hurt != 1 || gs.company.Wounded != 1 ||
		mate.Profile.Health != hp-boardingInjury || mate.XP != xp+1 || gs.company.Profile.Health != captain {
		t.Fatal("bad capture settlement", gs.scene, mate.Profile.Health, mate.XP)
	}
	f, _, err := battle.Replay(gs.duel.fight.Record())
	if err != nil || !reflect.DeepEqual(f.Result(), gs.duel.fight.Result()) {
		t.Fatal("battle replay lost the deck result", err)
	}
	after := gs.snapshot()
	gs.settleBattle(f.Result())
	if !reflect.DeepEqual(gs.snapshot(), after) {
		t.Fatal("duplicate settlement")
	}
	press(gs, "Enter")
	if ViewType != world.ViewTypeScene || !gs.validScene() {
		t.Fatal("lost the victory scene")
	}
	saved, err := after.restore(gs.logger)
	if err != nil || saved.fighting() || !saved.scene.Battle.Boarded || saved.company.holder(firstMate).Profile.Health != hp-boardingInjury {
		t.Fatal("lost the capture on reload", err)
	}
	at := gs.clock.CurrentTick()
	takeAll(gs)
	runDuel(gs, 1)
	if gs.hold.Cargo.Total() == 0 || gs.clock.CurrentTick() != at+battleTicks || gs.resting() {
		t.Fatal("wrong prize or recovery", gs.hold.Cargo.Total(), gs.clock.CurrentTick()-at)
	}
}

func TestVoyageBoardingChoices(t *testing.T) {
	for _, how := range []string{"cut before crossing", "delegate", "retreat", "repelled"} {
		t.Run(how, func(t *testing.T) {
			gs := seaBattle(t)
			r := hookMerchant(t, gs)
			d := r.sea
			v := d.now
			switch how {
			case "cut before crossing":
				press(gs, "X")
				runDuel(gs, 1)
				if d.now.Grapple.On || d.now.You.R != v.You.R-10 || d.fight.Result().Ships[battle.A].Led != 0 {
					t.Fatal("cutting before crossing committed the leader")
				}
			case "delegate":
				press(gs, "Space")
				runDuel(gs, 16)
				if gs.brawl != nil || d.now.Grapple.Fought != 1 || d.fight.Result().Ships[battle.A].Led != 1 {
					t.Fatal("crew did not fight the first exchange")
				}
			default:
				press(gs, "Enter")
				if how == "retreat" {
					press(gs, "X")
				} else {
					r.You.HP, r.You.Down = 0, mutiny.Step
				}
				runDuel(gs, 7)
				press(gs, "Enter")
				if !d.paused || d.now.Grapple.On || d.now.You.Rebuff == 0 || d.fight.Result().Ships[battle.A].Led != 1 {
					t.Fatal("did not return to the same battle after fighting")
				}
			}
			if gs.duel != d || !gs.fighting() || gs.resting() || gs.inScene() {
				t.Fatal("left the voyage battle early")
			}
		})
	}
}

func TestVoyageDefendDeck(t *testing.T) {
	for _, outcome := range []string{"hold", "lose", "take"} {
		gs := pirateDuel(t)
		gs.pirate.Way = boardsOnHail
		gs.duel = gs.newBattle(gs.quarry())
		d := gs.duel
		// Let the pirate throw the hooks in clear water.
		s := gs.battleSetup(gs.quarry())
		s.Sea = battle.Sea{}
		for i := range s.Ships {
			s.Ships[i].Position = s.Ships[0].Position.Add(battle.Vec{X: float64(i)})
			s.Ships[i].Heading, s.Ships[i].Trim, s.Ships[i].MakingWay = 0, battle.Furled, false
		}
		f, err := battle.New(s)
		if err != nil {
			t.Fatal(err)
		}
		for range 40 {
			f.Step(battle.Orders{}, battle.Orders{Crew: battle.BoardHer})
			if f.CanLeadDeck() {
				break
			}
		}
		d.fight, d.now, d.paused = f, f.View(battle.A), false
		gs.stepDuel()
		if gs.brawl == nil || !gs.brawl.raid.Setup.Defend || gs.brawl.raid.Setup.Rival != mutiny.Pirate {
			t.Fatal("no defence at the hooks")
		}
		r := gs.brawl.raid
		press(gs, "X", "Enter", "X")
		if r.cut || gs.brawl.state != brawlOn {
			t.Fatal("defenders cut the enemy hooks")
		}
		switch outcome {
		case "hold":
			r.T = mutiny.RaidLimit
		case "take":
			r.Pike.HP, r.Pike.Down = 0, mutiny.Step
		case "lose":
			r.You.HP, r.You.Down = 0, mutiny.Step
		}
		runDuel(gs, 7)
		press(gs, "Enter")
		if d.fight.Result().Ships[battle.A].Led != 1 || d.now.Grapple.On || (outcome == "hold") != gs.fighting() {
			t.Fatal("defence credited to the wrong side")
		}
		switch outcome {
		case "take":
			if len(gs.prizes) != 1 || gs.prizes[0].ID != s.Ships[battle.B].ShipID || gs.prizes[0].Hands < 1 {
				t.Fatal("taking the pirate's ship should put a crew aboard the prize")
			}
		case "lose":
			press(gs, "Enter")
			if gs.scene.Kind != defeatScene || gs.scene.Battle.Loss != string(battle.Captured) || !gs.validScene() {
				t.Fatal("pirate capture did not reach defeat")
			}
		}
	}
}
