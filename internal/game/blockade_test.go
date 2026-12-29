package game

import (
	"path/filepath"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func atBlockade(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/cf-1c-blockade.sav"); err != nil {
		t.Fatalf("opening the blockade: %v", err)
	}
	return gs
}

func reloadBlockade(t *testing.T, gs *GameState) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "blockade.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.openTrial(path); err != nil {
		t.Fatal(err)
	}
}

func crossChannel(gs *GameState, steps, turn int, shoot bool) {
	d := gs.duel
	for d.now.Step < steps && !d.fight.Done() && !d.paused && ViewType == world.ViewTypeBattle {
		v := d.now
		if turn > 0 && v.Step >= turn && v.Step%16 == 0 {
			x, y := d.screen(rules.Quay)
			gs.tap(int(x+.5), int(y+.5))
		}
		if shoot && (v.Aim(rules.Port).Ready() || v.Aim(rules.Starboard).Ready()) {
			gs.handleKeyPress("Space")
		}
		for range 8 {
			if gs.advanceDuel(60) {
				break
			}
		}
	}
}

func checkBell(t *testing.T, gs *GameState, want int, flag string) {
	t.Helper()
	for range 200 {
		if !gs.siegePending() {
			break
		}
		gs.paused = false
		gs.processTick()
	}
	p := gs.markedPort()
	if gs.siege.Assessed != want || gs.siegePending() || p.GetFlag() != flag {
		t.Fatalf("at bell: %+v, %s, view %d", gs.siege, p.GetFlag(), ViewType)
	}
	reloadBlockade(t, gs)
	if gs.siege.Assessed != want || gs.markedPort().GetFlag() != flag {
		t.Fatal("reload changed the result")
	}
	t.Log(gs.siegeResult())
}

// Sail northeast until Thorne gives chase, then run west while the
// merchant passes astern. Neither ship has to defeat the brig.
func drawThorneOff(gs *GameState, steps int) {
	press(gs, "A", "A", "Space")
	crossChannel(gs, 80, 0, false)
	press(gs, "A", "A", "A", "A", "A", "A", "A")
	crossChannel(gs, steps, 0, false)
}

func TestBlockadeLure(t *testing.T) {
	gs := atBlockade(t)
	id := gs.blockade.Trader
	drawThorneOff(gs, 400)
	d := gs.duel
	c, _ := d.fight.Channel()
	r := d.fight.Result()
	if r.Cause != rules.Escaped || !c.Landed || c.Merchant.Distance(rules.Quay) > rules.QuayRadius || d.now.Foe.S != 100 || d.now.Foe.Position.X >= -4 || gs.adjacentDockTown() != nil {
		t.Fatalf("the merchant failed to get through alone: %+v %+v", r, c)
	}
	for _, shot := range d.reports {
		if shot.Actor == rules.A {
			t.Fatal("the escort fired")
		}
	}
	replay, _, err := rules.Replay(d.fight.Record())
	if err != nil {
		t.Fatal(err)
	}
	if state, ok := replay.Channel(); !ok || state != c || replay.Result().Cause != r.Cause {
		t.Fatal("the replay changed the crossing")
	}
	if gs.markedPort().Market().Stock(economy.GoodPowder) != 0 || gs.npcs.GetByID(id).TraderAmount() != fortPowder {
		t.Fatal("a lead credited as a delivery")
	}
	gs.settleBattle(r)
	if d.escortThanks != "French standing +12" || gs.standing("French").Score != 32 || gs.siege.Escort != id || gs.siege.Landed {
		t.Fatal("the merchant should thank you once, before the fort counts its powder")
	}
	t.Logf("Escaped at %.2fs with the brig at %.1f and the merchant at %.1f", d.now.Seconds(), d.now.Foe.Position.X, c.Merchant.X)
	press(gs, "Enter")
	reloadBlockade(t, gs)
	gs.spendRest()
	if gs.markedPort().Market().Stock(economy.GoodPowder) != 6 || gs.npcs.GetByID(id).Shipment() == 0 || gs.hold.Cargo.Amount(economy.GoodPowder) != fortPowder {
		t.Fatal("no merchant delivery")
	}
	checkBell(t, gs, 6, "French")
	if !gs.siege.Landed || gs.siege.Award != 6 || gs.standing("French").Score != 38 || !gs.pilotFriend() {
		t.Fatalf("the garrison or the pilots forgot the escort after reload: %+v", gs.siege)
	}
	gs.player.SetPos(berthAt(t, gs, gs.siege.Port))
	press(gs, "Enter", "W")
	if gs.scene.Kind != pilotScene {
		t.Fatal("no invitation on returning to Coral Gate")
	}
	readScene(gs)
	if !strings.Contains(pageText(gs.currentScenePage()), "We owe you a landing") {
		t.Fatal("the pilots did not remember the blockade")
	}
	touch(t, gs, "Call in the rescue")
	if gs.pilots.Choice != hidePilots || gs.standing("French").Score != 38 {
		t.Fatal("the pilot favour should need no cloth and pay no further standing")
	}
}

func TestBlockadeTrialRestart(t *testing.T) {
	gs := atBlockade(t)
	gs.autosave()
	drawThorneOff(gs, 400)
	press(gs, "Enter")
	gs.spendRest()
	gs.autosave()
	checkpoint, unsaved := gs.saveForRestart(true)
	if unsaved || checkpoint == "" {
		t.Fatal("lost the trial checkpoint after escorting the merchant")
	}
	next := atTitle(t, t.TempDir(), 9)
	if err := next.openTrial(checkpoint); err != nil {
		t.Fatal(err)
	}
	if next.fighting() || next.markedPort().Market().Stock(economy.GoodPowder) != fortPowder || next.standing("French").Score != 32 {
		t.Fatal("a muted restart lost the delivery or the escort reward")
	}
}

func TestBlockadeGuard(t *testing.T) {
	gs := atBlockade(t)
	id := gs.blockade.Trader
	press(gs, "Space")
	crossChannel(gs, 32, 0, false)
	reloadBlockade(t, gs)
	if !gs.fighting() || gs.duel.now.Step != 0 || !gs.duel.paused {
		t.Fatal("reload did not restart on the approach")
	}
	press(gs, "Space")
	crossChannel(gs, 400, 0, false)
	d := gs.duel
	c, _ := d.fight.Channel()
	if d.fight.Result().Cause != rules.Repulsed || !c.Chasing || c.BatteryStep == 0 || len(d.reports) == 0 || gs.adjacentDockTown() != nil || !strings.Contains(d.passage, "18 days") {
		t.Fatalf("straight run: %+v %v %v %q", d.fight.Result(), c, d.reports, d.passage)
	}
	press(gs, "Enter")
	gs.spendRest()
	if gs.clock.CurrentTick() != battleTicks || gs.npcs.GetByID(id).TraderAmount() != fortPowder {
		t.Fatal("lost time or cargo")
	}
	checkBell(t, gs, 0, "English")
}

func TestBlockadePassage(t *testing.T) {
	for _, path := range []string{"both", "run", "sell", "chain"} {
		t.Run(path, func(t *testing.T) {
			gs := atBlockade(t)
			id := gs.blockade.Trader
			p := gs.markedPort()
			switch path {
			case "both":
				press(gs, "A", "A", "Space")
				crossChannel(gs, 600, 96, false)
			case "chain":
				press(gs, "A", "A", "A", "A", "Space")
				crossChannel(gs, 600, 64, true)
			default:
				press(gs, "A", "A", "A", "A", "Space")
				crossChannel(gs, 600, 64, false)
			}
			d := gs.duel
			c, _ := d.fight.Channel()
			t.Logf("%s after %.2fs. Merchant landed %t, brig sails %.1f, player hull %.1f", d.fight.Result().Cause, d.now.Seconds(), c.Landed, d.now.Foe.S, d.now.You.H)
			if d.fight.Result().Cause != rules.Alongside || gs.adjacentDockTown() != p || c.Landed != (path == "both") {
				t.Fatal("wrong passage")
			}
			if path == "chain" && gs.blockade.Brig.S == 100 {
				t.Fatal("chain didn't tear the rig")
			}
			if p.Market().Stock(economy.GoodPowder) != 0 || gs.npcs.GetByID(id).TraderAmount() != fortPowder || gs.hold.Cargo.Amount(economy.GoodPowder) != fortPowder {
				t.Fatal("premature delivery")
			}
			press(gs, "Enter")
			reloadBlockade(t, gs)
			gs.spendRest()
			p = gs.markedPort()
			if path == "both" {
				if p.Market().Stock(economy.GoodPowder) != 6 || gs.npcs.GetByID(id).Shipment() == 0 {
					t.Fatal("no port call")
				}
				checkBell(t, gs, 6, "French")
				return
			}
			if p.Market().Stock(economy.GoodPowder) != 0 {
				t.Fatal("docking counted as a sale")
			}
			press(gs, "Enter")
			if gs.dockTown != p {
				t.Fatal("clear channel did not allow docking")
			}
			if path == "sell" {
				press(gs, "M", "Down", "3", "V", "Escape")
				if gs.hold.Cargo.Amount(economy.GoodPowder) != 0 || p.Market().Stock(economy.GoodPowder) != 6 {
					t.Fatal("sale failed")
				}
				press(gs, "Escape")
				checkBell(t, gs, 6, "French")
			} else {
				press(gs, "Escape")
				checkBell(t, gs, 0, "English")
			}
		})
	}
}

func TestBlockadeRetreat(t *testing.T) {
	gs := atBlockade(t)
	press(gs, "A", "A", "Space")
	crossChannel(gs, 400, 0, true)
	d := gs.duel
	if d.fight.Result().Cause != rules.Escaped || gs.blockade.Brig.S == 100 {
		t.Fatalf("retreat: %v rig %d", d.fight.Result().Cause, gs.blockade.Brig.S)
	}
	before := gs.blockade
	press(gs, "Enter")
	reloadBlockade(t, gs)
	gs.spendRest()
	press(gs, "N", "Space")
	for range 120 {
		if gs.paused || ViewType != world.ViewTypeMainMap {
			break
		}
		gs.processTick()
	}
	if !gs.fighting() || gs.blockade != before || gs.duel.now.Foe.S != float64(before.Brig.S) || gs.clock.CurrentTick() <= battleTicks || gs.adjacentDockTown() != nil {
		t.Fatalf("re-entry: %d %d %s %+v", gs.clock.CurrentTick(), ViewType, gs.activeNotice(), gs.blockade)
	}
	t.Logf("Returned at tick %d with %d%% rig left on the brig", gs.clock.CurrentTick(), before.Brig.S)
	reloadBlockade(t, gs)
	press(gs, "A", "A", "Space")
	crossChannel(gs, 600, 96, false)
	if gs.duel.fight.Result().Cause != rules.Alongside {
		t.Fatalf("second passage: %+v", gs.duel.fight.Result())
	}
	press(gs, "Enter")
	gs.spendRest()
	press(gs, "Enter", "M", "Down", "3", "V", "Escape", "Escape")
	for range 200 {
		if !gs.siegePending() {
			break
		}
		gs.paused = false
		gs.processTick()
	}
	if gs.siege.Assessed < fortPowder || gs.markedPort().GetFlag() != "French" {
		t.Fatal("the second approach came too late")
	}
}

// Same opening, no turn, no return fire. A dismasted guard still
// has loaded guns but cannot bring her hull across the runner's bow.
func TestBlockadeClearChannel(t *testing.T) {
	gs := atBlockade(t)
	s := gs.snapshot()
	s.Blockade.Brig.S = 0
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = next
	press(gs, "Space")
	crossChannel(gs, 400, 0, false)
	if gs.duel.fight.Result().Cause != rules.Alongside || gs.adjacentDockTown() != gs.markedPort() {
		t.Fatalf("clear: %+v", gs.duel.fight.Result())
	}
	press(gs, "Enter")
	gs.spendRest()
	press(gs, "Enter")
	if gs.dockTown != gs.markedPort() {
		t.Fatal("blocked at quay")
	}
}

func TestBlockadeTargetsMerchant(t *testing.T) {
	gs := atBlockade(t)
	s := gs.snapshot()
	s.Cargo[economy.GoodPowder] = 0
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = next
	press(gs, "3", "Space")
	crossChannel(gs, 160, 0, false)
	c, _ := gs.duel.fight.Channel()
	t.Logf("Merchant held %.2f lengths from the brig", c.Merchant.Distance(gs.duel.now.Foe.Position))
	if c.Chasing || !c.Waiting || c.Landed || gs.duel.fight.Done() {
		t.Fatal("the unarmed merchant had no opposition")
	}
}

func TestBlockadeBadSave(t *testing.T) {
	gs := atBlockade(t)
	for _, breakSave := range []func(*voyageSave){
		func(s *voyageSave) { s.Blockade.Brig.H = 0 },
		func(s *voyageSave) { s.Blockade.Hands = -1 },
		func(s *voyageSave) { s.Blockade.ID = s.Player.ID },
		func(s *voyageSave) { s.Blockade.Trader = s.Blockade.ID },
	} {
		s := gs.snapshot()
		breakSave(&s)
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted invalid blockade: %+v", s.Blockade)
		}
	}
}

func TestBlockadeSurrender(t *testing.T) {
	gs := atBlockade(t)
	press(gs, "Space", "Y", "Y")
	crossChannel(gs, 40, 0, false)
	press(gs, "Enter")
	if ViewType != world.ViewTypeScene || gs.worthSaving() || !gs.validScene() || !strings.Contains(pageText(gs.currentScenePage()), "Thorne") {
		t.Fatal("missing captain or restart after surrender")
	}
}

func TestBlockadePrize(t *testing.T) {
	gs := atBlockade(t)
	id := gs.blockade.ID
	// Supply the capture to isolate the handoff to the ordinary fleet.
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Captured })
	reloadBlockade(t, gs)
	if gs.blockade.ID != "" || gs.prizeByID(id) == nil || gs.prizeByID(id).Vessel.Specs().Name != "Brig" || gs.markedPort().Market().Stock(economy.GoodPowder) != 0 {
		t.Fatal("taking the brig should release the merchant with no delivery credit")
	}
	gs.spendRest()
	checkBell(t, gs, fortPowder, "French")
	if !gs.siege.Landed || gs.siege.Award != 6 || gs.standing("French").Score != 38 {
		t.Fatal("capturing the guard did not protect the actual shipment")
	}
}

// A crossing can succeed while the fort still falls. The report, music
// and order offered back at the helm should all tell the same story.
func TestBlockadeResults(t *testing.T) {
	for _, path := range []string{"turned back", "escorted", "kept aboard"} {
		t.Run(path, func(t *testing.T) {
			gs := atBlockade(t)
			hear := func(want string) {
				t.Helper()
				s, ok := gs.soundscape()
				if !ok || s.music != want || s.bed != "sea" {
					t.Fatalf("want %q over the sea, got %+v", want, s)
				}
			}
			hear("")
			song, hint := "victory", "enough powder"
			switch path {
			case "turned back":
				press(gs, "Space")
				crossChannel(gs, 32, 0, false)
				hear("battle")
				crossChannel(gs, 400, 0, false)
				song, hint = "lost-ship", "another run"
			case "escorted":
				drawThorneOff(gs, 400)
			case "kept aboard":
				press(gs, "A", "A", "A", "A", "Space")
				crossChannel(gs, 600, 64, false)
				hint = "still aboard"
			}
			press(gs, "Space")
			if ViewType != world.ViewTypeBattle || !gs.duel.fight.Done() || len(gs.buttons) != 1 || gs.buttons[0].rect != gateContinue(crossingPanel) {
				t.Fatal("expected only the result action after the last shot")
			}
			hear(song)
			if path == "escorted" {
				c, _ := gs.duel.fight.Channel()
				if !strings.Contains(gs.crossingReport(c).detail, "French standing +12") {
					t.Fatal("missing escort credit on the crossing report")
				}
			}
			at := gs.buttons[0].rect.Min
			gs.tap(at.X+8, at.Y+8)
			gs.advanceTravel(60)
			if ViewType != world.ViewTypeMainMap || !gs.paused || !strings.Contains(gs.activeNotice(), hint) {
				t.Fatalf("expected %q at the helm, got %q", hint, gs.activeNotice())
			}
			hear("set-sail")
			at = noticeRect(gs.activeNotice()).Min
			gs.tap(at.X+8, at.Y+8)
			switch path {
			case "turned back":
				if !gs.course.Active {
					t.Fatal("no retry course")
				}
				gs.clearCourse()
			case "escorted":
				if gs.paused {
					t.Fatal("the count hint did not resume time")
				}
			case "kept aboard":
				if gs.dockTown != gs.markedPort() {
					t.Fatal("the dock hint did not open the port")
				}
				press(gs, "Escape")
			}
			for range 200 {
				if !gs.siegePending() {
					break
				}
				if gs.paused {
					press(gs, "Space")
				}
				gs.processTick()
			}
			if !gs.siegeDispatch() || gs.defenceReport().success != (path == "escorted") {
				t.Fatalf("missing or wrong outcome at the bell: %q, %+v", gs.activeNotice(), gs.siege)
			}
			if path == "escorted" {
				if !strings.Contains(gs.defenceReport().next, "French standing +6") {
					t.Fatal("missing defence credit on the dispatch")
				}
				hear("victory")
				press(gs, "Space")
			} else {
				hear("lost-ship")
				at = gateContinue(defencePanel()).Min
				gs.tap(at.X+8, at.Y+8)
			}
			if gs.paused || gs.siegeDispatch() || strings.Contains(gs.activeNotice(), "Space to resume") {
				t.Fatal("stale result after resuming")
			}
			hear("set-sail")
		})
	}
}
