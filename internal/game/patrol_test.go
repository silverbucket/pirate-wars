package game

import (
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// sendPatrol closes a nation's ports and puts its patrol a few tiles off, across
// the wind where there is room.
func sendPatrol(t *testing.T, gs *GameState, flag string) {
	t.Helper()
	i := factionIndex(flag)
	gs.changeStanding(flag, -60)
	gs.relations[i].Patrolled = true
	occupied := gs.buildOccupancy()
	for _, offset := range []int{-2, 2, 4, 0, -1, 1, -3, 3} {
		heading := common.RotateFacing(gs.wind.Facing, offset)
		pos, clear, steps := gs.player.GetPos(), true, 6
		if heading%2 != 0 {
			steps = 4
		}
		for range steps {
			next, ok := sailing.TryStep(pos, heading, cutterID, occupied, gs.world.IsPassableByBoat)
			if !ok {
				clear = false
				break
			}
			pos = next
		}
		if clear {
			gs.cutter = newPatrol(pos, common.Flags[i])
			gs.cutter.SetHeading(common.RotateFacing(heading, 4))
			return
		}
	}
	t.Fatal("no room for a patrol")
}

// caught is a voyage at the moment their captain comes aboard.
func caught(t *testing.T, seed uint64, flag string, gold, cargo int) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.paused = false
	sendPatrol(t, gs, flag)
	taken := gs.buildOccupancy()
	for _, at := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if gs.world.InOcean(at) && !taken.IsOccupied(at, cutterID) {
			gs.cutter.SetPos(at)
			break
		}
	}
	gs.hold.Gold = gold
	gs.hold.Cargo.Add(economy.GoodRum, cargo)
	gs.processTick()
	if gs.scene.Kind != patrolScene || ViewType != world.ViewTypeScene || gs.hold.Gold != gold || gs.hold.Cargo.Total() != cargo {
		t.Fatalf("no captain, or robbed already: scene %q, view %d, %dg", gs.scene.Kind, ViewType, gs.hold.Gold)
	}
	return gs
}

func reloadScene(t *testing.T, gs *GameState) *GameState {
	t.Helper()
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = next.seaView()
	return next
}

func TestPatrolChaseAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	gs.company.Officers[0].XP = 1
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter", "J", "M", "P", "Right", "Right", "B", "Escape", "Escape")
	gs.changeStanding("French", -50)
	keys("N", "R")
	warned := false
	for range 500 {
		if gs.cutter != nil {
			break
		}
		gs.processTick()
		if gs.paused && gs.cutter == nil {
			if warned || gs.petitionPort() == nil || gs.petitionPort().GetFlag() != "French" {
				t.Fatal("no petition before patrol")
			}
			warned = true
			keys("Space")
		}
	}
	if !warned || gs.cutter == nil || gs.cutter.flag != "French" || gs.cutter.GetShipType() != common.ShipBlue || gs.travelRate != 1 || !gs.markedPort().Alongside(gs.cutter.GetPos()) {
		t.Fatal("expected a French patrol from the closed port")
	}
	saved := gs.snapshot()
	restore := func(s voyageSave) {
		t.Helper()
		g, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = g
		keys("Space")
	}
	for _, turn := range []bool{false, true} {
		restore(saved)
		keys("8")
		if gs.travelRate != 1 {
			t.Fatal("fast travel during patrol")
		}
		if turn {
			// A beam wind on the way out makes the escape possible.
			gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingN, 2)
			for range 4 {
				keys("D")
				gs.processTick()
			}
			keys("1")
		}
		for range chaseLimit {
			if gs.chaser() == nil || gs.inScene() {
				break
			}
			gs.processTick()
		}
		if gs.inScene() {
			if said := pageText(gs.currentScenePage()); !strings.Contains(said, "The French patrol has caught you") || !strings.Contains(said, "You’ve made an enemy of the French, and their ports are closed to you.") {
				t.Fatalf("said %q", said)
			}
			payUp(t, gs)
		}
		want := saved.Gold / 2
		if turn {
			want = saved.Gold
		}
		if gs.chaser() != nil || gs.hold.Gold != want || !gs.standing("French").Patrolled {
			t.Fatalf("turn %v, got %dg, want %dg", turn, gs.hold.Gold, want)
		}
		watchItLeave(t, gs)
	}
	bad := saved
	bad.PatrolFlag = "English"
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted patrol from neutral port")
	}
	restore(saved)
	gs.settleAmnesty("French")
	gs.processTick()
	if gs.chaser() != nil || gs.hold.Gold != saved.Gold || gs.standing("French").Patrolled {
		t.Fatal("patrol remained after reopening")
	}
	if gs.cutter == nil || !slices.ContainsFunc(gs.history, func(e logEntry) bool { return e.Event == "The French patrol gave up the chase" }) {
		t.Fatal("the patrol vanished or left without a word")
	}
	gs.notice.shownAt = time.Now().Add(-time.Hour)
	gs.processTick()
	if gs.notice.text != "The French patrol gave up the chase" {
		t.Fatalf("said %q", gs.notice.text)
	}
	watchItLeave(t, gs)
}

func TestEscapePatrolAcrossWind(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 1)
	gs.company.Hands = 11
	stageTrader(t, gs, 10)
	start := gs.snapshot()
	restore := func(s voyageSave) *GameState {
		t.Helper()
		loaded, err := s.restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		loaded.handleKeyPress("Space")
		return loaded
	}
	play := func(g *GameState, keys ...string) {
		for _, key := range keys {
			g.handleKeyPress(key)
		}
	}
	play(gs, "H", "Escape")
	for range chaseLimit {
		gs.processTick()
	}
	if gs.cutter != nil || gs.notoriety != 0 || len(gs.history) != len(start.History) {
		t.Fatal("peaceful crossing disturbed")
	}
	gs = restore(start)
	play(gs, "H", "Down", "Enter")
	boardAndRob(t, gs, 0)
	gs.flagship.H = 86
	sendPatrol(t, gs, "French")
	play(gs, "8")
	if gs.cutter == nil || gs.travelRate != 1 {
		t.Fatal("fast travel with a patrol behind you")
	}
	wanted := gs.snapshot()
	gs.course.Active = true
	play(gs, "R")
	if gs.travelRate != 1 {
		t.Fatal("accelerated through a patrol’s pursuit")
	}
	// Starting north, compare a short turn and a longer turn toward the cutter.
	for _, route := range []struct {
		turns  int
		caught bool
	}{{4, false}, {12, true}} {
		g := restore(wanted)
		for range route.turns {
			play(g, "A")
			g.processTick()
		}
		play(g, "1")
		for range 4 {
			g.processTick()
		}
		replay := restore(g.snapshot())
		for range chaseLimit {
			if g.chaser() == nil || g.inScene() {
				break
			}
			g.processTick()
			replay.processTick()
		}
		if g.inScene() != route.caught {
			t.Fatalf("after %d turns, in a scene: %v", route.turns, g.inScene())
		} else if route.caught {
			ViewType = world.ViewTypeMainMap // Both voyages share the view.
			replay.processTick()
			ViewType = world.ViewTypeScene
			payUp(t, g)
			ViewType = world.ViewTypeScene
			payUp(t, replay)
		}
		if g.chaser() != nil || !reflect.DeepEqual(g.snapshot(), replay.snapshot()) {
			t.Fatal("chase changed on reload")
		}
		gold, crates := wanted.Gold, true
		if route.caught {
			gold, crates = wanted.Gold/2, false
		}
		if last := g.history[len(g.history)-1]; g.hold.Gold != gold || g.hold.Cargo.Total() > 0 != crates || last.Gold != gold-wanted.Gold {
			t.Fatalf("after %d turns %dg and %d crates left, logged %+v", route.turns, g.hold.Gold, g.hold.Cargo.Total(), last)
		}
		watchItLeave(t, g)
	}
}

// watchItLeave follows a ship whose chase is over until it is gone. It must
// make way every few ticks, survive a reload and never vanish beside you.
func watchItLeave(t *testing.T, gs *GameState) {
	t.Helper()
	if gs.cutter == nil {
		t.Fatal("the ship vanished as the chase ended")
	}
	if gs.paused {
		gs.handleKeyPress("Space")
	}
	gs.handleKeyPress("3")
	replay, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	replay.handleKeyPress("Space")
	gold, far, ticks := gs.hold.Gold, 0, 0
	for gs.cutter != nil && ticks <= homeLimit {
		far = tilesApart(gs.cutter.GetPos(), gs.player.GetPos())
		gs.processTick()
		replay.processTick()
		ticks++
		if gs.paused {
			gs.handleKeyPress("Space")
			replay.handleKeyPress("Space")
		}
	}
	t.Logf("gone after %d ticks at %d tiles", ticks, far)
	if gs.cutter != nil || far < escapeRange-1 || ticks >= homeLimit {
		t.Fatalf("left after %d ticks at %d tiles", ticks, far)
	}
	if gs.hold.Gold < gold-gs.payDue() || !reflect.DeepEqual(gs.snapshot(), replay.snapshot()) {
		t.Fatal("departure cost gold or changed on reload")
	}
}

// payUp answers the patrol and reads to the end.
func payUp(t *testing.T, gs *GameState) {
	t.Helper()
	if gs.scene.Kind != patrolScene || gs.scene.Page != 0 {
		t.Fatalf("no captain aboard, scene %q", gs.scene.Kind)
	}
	readScene(gs)
	press(gs, "Tab", "Enter")
	readScene(gs)
	if gs.inScene() || ViewType != world.ViewTypeMainMap || !gs.paused {
		t.Fatalf("still with the patrol: %+v", gs.scene)
	}
}

func TestYieldingToAPatrol(t *testing.T) {
	for _, c := range []struct {
		gold, cargo, left int
		want              string
	}{
		{21, 4, 10, "everything in your hold (4 rum) and half your gold (11g)"},
		{20, 0, 10, "half your gold (10g)"},
		{0, 4, 0, "everything in your hold (4 rum)"},
		{0, 0, 0, "no cargo or gold"},
	} {
		gs := caught(t, 42, "French", c.gold, c.cargo)
		if page := pageText(gs.currentScenePage()); !strings.Contains(page, "The French patrol has caught you") || !strings.Contains(strings.ToLower(page), c.want) {
			t.Fatalf("unclear demand:\n%s", page)
		}
		gs = reloadScene(t, gs)
		readScene(gs)
		press(gs, "Tab", "Enter")
		if gs.hold.Gold != c.left || gs.hold.Cargo.Total() != 0 || gs.chaser() != nil || gs.cutter == nil || gs.scene.Page != 1 {
			t.Fatalf("%dg and %d crates left, page %d", gs.hold.Gold, gs.hold.Cargo.Total(), gs.scene.Page)
		}
		if last := gs.history[len(gs.history)-1]; last.Gold != c.left-c.gold || !strings.Contains(string(last.Event), "The French patrol caught you") {
			t.Fatalf("logged %+v", last)
		}
		page := pageText(gs.currentScenePage())
		gs = reloadScene(t, gs)
		if again := pageText(gs.currentScenePage()); again != page || !strings.Contains(page, "French ports are still closed to you") {
			t.Fatalf("read\n%s\nthen\n%s", page, again)
		}
		readScene(gs)
		if gs.inScene() || gs.hold.Gold != c.left {
			t.Fatal("robbed twice")
		}
		watchItLeave(t, gs)
	}
	bad := caught(t, 42, "French", 20, 0).snapshot()
	bad.Scene.Battle.Share = 0
	if _, err := bad.restore(zap.NewNop().Sugar()); err == nil {
		t.Fatal("accepted an edited demand")
	}
}

// A voyage saved while customs still chased people at sea lets you go.
func TestOldCustomsChaseIsDropped(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	sendPatrol(t, gs, "French")
	s := gs.snapshot()
	s.PatrolFlag, s.ChaseTicks = "", 5
	if next, err := s.restore(gs.logger); err != nil || next.cutter != nil {
		t.Fatalf("still chased: %v", err)
	}
}

func TestFightingAPatrol(t *testing.T) {
	for _, patrol := range []string{"French", "Spanish", "Pirate"} {
		start := func() *GameState {
			gs := caught(t, 42, patrol, 20, 4)
			flag := gs.scene.Battle.Flag
			if flag != patrol {
				t.Fatalf("%s patrol speaks for %s", patrol, flag)
			}
			infamy, standing := gs.standing(flag).Infamy, gs.standing(flag).Score
			readScene(gs)
			touch(t, gs, "Fight")
			if !gs.fighting() || ViewType != world.ViewTypeBattle || gs.inScene() || gs.hold.Gold != 20 {
				t.Fatal("no fight")
			}
			if r := gs.standing(flag); r.Infamy != infamy+resistInfamy || r.Score != max(-100, standing-resistStanding) {
				t.Fatalf("resisting cost %+v, from %d and %d", r, infamy, standing)
			}
			setup := gs.battleSetup(gs.quarry())
			if foe := setup.Ships[rules.B]; foe.Hands != patrolHands || foe.Skill != patrolSkill {
				t.Fatalf("wrong crew: %+v", foe)
			}
			again := reloadScene(t, gs)
			if !again.fighting() || again.duel == nil || !reflect.DeepEqual(setup, again.battleSetup(again.quarry())) {
				t.Fatal("the fight changed on reload")
			}
			return again
		}
		t.Run(patrol+" draw", func(t *testing.T) {
			gs := start()
			endBattle(gs, nil)
			if gs.fighting() || gs.inScene() || gs.chaser() != nil || gs.cutter == nil || gs.hold.Gold != 20 || gs.hold.Cargo.Total() != 4 {
				t.Fatal("the patrol should sail home with nothing")
			}
			reloadScene(t, gs)
		})
		for _, outcome := range []rules.Outcome{rules.Struck, rules.Captured, rules.Sunk} {
			t.Run(patrol+" won "+string(outcome), func(t *testing.T) {
				gs := start()
				id := gs.quarry().GetID()
				endBattle(gs, func(_, them *rules.After) { them.H, them.Outcome = 60, outcome })
				if gs.cutter != nil || gs.npcs.GetByID(id) != nil || (gs.prizeByID(id) != nil) != (outcome != rules.Sunk) {
					t.Fatalf("cutter %v, prize %v", gs.cutter, gs.prizeByID(id))
				}
				reloadScene(t, gs)
			})
		}
		for _, outcome := range []rules.Outcome{rules.Struck, rules.Sunk} {
			t.Run(patrol+" lost "+string(outcome), func(t *testing.T) {
				gs := start()
				endBattle(gs, func(you, _ *rules.After) {
					you.Outcome = outcome
					if outcome == rules.Sunk {
						you.H = 0
					}
				})
				gs = reloadScene(t, gs)
				page := pageText(gs.currentScenePage())
				if gs.scene.Kind != defeatScene || !strings.Contains(page, gs.scene.Battle.Captain) || strings.Contains(page, "you wanted") {
					t.Fatalf("wrong defeat:\n%s", page)
				}
				if plan := gs.battleLoss(gs.scene.Battle); plan.court != (outcome == rules.Struck) {
					t.Fatalf("wrong sentence: %+v", plan)
				}
				readScene(gs)
				touch(t, gs, "Keep this captain")
				press(gs, "Enter")
				finishPassage(t, gs, gs.loss.months)
				if gs.cutter != nil {
					t.Fatal("still chased after a year ashore")
				}
				reloadScene(t, gs)
			})
		}
	}
}

func TestTooFewHandsToResist(t *testing.T) {
	gs := caught(t, 42, "French", 20, 4)
	gs.company.Wounded = gs.company.aboardHands() - 1
	readScene(gs)
	touch(t, gs, "Fight")
	if gs.fighting() || !gs.inScene() || gs.scene.Page != 0 {
		t.Fatal("one hand fought a patrol")
	}
	payUp(t, gs)
}

// Every speech must fit its panel, and the page must stay clear of it.
func fitsSpeaker(t *testing.T, gs *GameState) {
	t.Helper()
	panel := speakerTop + sceneFace + 24
	p := gs.currentScenePage()
	lines := wrapTextPixels(p.speaker.words, sceneRight-24-(sceneLeft+sceneFace+34), gfx.FaceStory())
	if high := speakerTop + 16 + gfx.TextHeightFace(menuHeading) + 36 + len(lines)*sceneLineHeight; high > panel {
		t.Errorf("%s runs %d past the panel: %s", p.speaker.name, high-panel, p.speaker.words)
	}
	l := p.layout()
	if l.top < panel+8 {
		t.Errorf("%s: the page starts at %d, under the panel:\n%s", p.speaker.name, l.top, pageText(p))
	}
	for i, c := range p.choices {
		if w := gfx.TextWidthFace(c.label, gfx.FaceTitle()) + gfx.TextWidthFace(c.note+c.disabled, gfx.FaceHeading()) + 90; w > l.rows[i].Dx() {
			t.Errorf("choice %q runs over its note", c.label)
		}
	}
	if face := image.Rect(sceneLeft, l.top+4, sceneLeft+sceneFace, l.top+4+sceneFace+scenePlate); face.Max.Y > sceneBottom+16 {
		t.Errorf("your portrait ends at %d", face.Max.Y)
	}
	if sheet := menuImage(p.speaker.sheet).Bounds(); sheet.Dx() != len(common.Flags)*sheet.Dy() {
		t.Errorf("%s needs one face for each flag", p.speaker.sheet)
	}
}

func TestPatrolCaptainsFitThePage(t *testing.T) {
	if len(patrolCaptains) != len(common.Flags) {
		t.Fatal("one captain for each flag")
	}
	for i, flag := range common.Flags {
		for _, had := range [][2]int{{20, 0}, {0, 0}, {150, 0}, {150, 7}} {
			gs := caught(t, 42, flag.Name, had[0], had[1])
			if had[1] > 0 { // The longest list of cargo.
				gs.hold.Cargo.Add(economy.GoodPowder, 6)
				gs.hold.Cargo.Add(economy.GoodCloth, 7)
			}
			for j := range patrolCaptains[i].demands {
				gs.scene.Picks["demand"] = j
				fitsSpeaker(t, gs)
			}
			readScene(gs)
			press(gs, "Tab", "Enter")
			fitsSpeaker(t, gs)
		}
	}
}

// Fighting a patrol should be a gamble a new captain usually loses. Both ships
// are sailed by the same rules, yours as well as an able captain would.
func TestPatrolsUsuallyWin(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	const n = 40
	won, lost := 0, 0
	gs := caught(t, 42, "French", 20, 0)
	gs.hold.Cargo.Add(economy.GoodAmmunition, 1) // Compare two armed sloops.
	setup := gs.battleSetup(gs.asCaptain(cutterID))
	if setup.Ships[rules.B].Hull != rules.Sloop || gs.flagship.Hull != ship.Sloop {
		t.Fatal("expected two sloops")
	}
	for seed := range uint64(n) {
		s := setup
		s.Seed = seed
		s.Sea = rules.Sea{}
		s.Wind.Downwind = float64(seed%8) * 45
		s.Ships[rules.A].Trim, s.Ships[rules.A].MakingWay = rules.Full, true
		f, err := rules.New(s)
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; !f.Done() && step < 300/rules.StepSeconds; step++ {
			f.Step(f.Decide(rules.A), f.Decide(rules.B))
		}
		r := f.Result()
		switch you, them := settled(r); {
		case you.Outcome != rules.Afloat:
			lost++
		case them.Outcome != rules.Afloat:
			won++
		}
	}
	t.Logf("won %d, lost %d of %d", won, lost, n)
	if won == 0 || won >= lost {
		t.Errorf("won %d and lost %d of %d", won, lost, n)
	}
}

// Other alerts that pause the game keep their reason up until you answer.
func TestPauseKeepsItsReason(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 1)
	gs.interrupt(Stop{Reason: stopHostile, Level: stopPause, Text: "Trouble"})
	old := func() { gs.notice.shownAt = time.Now().Add(-time.Hour) }
	old()
	if gs.activeNotice() != "Trouble · Space to resume" {
		t.Fatalf("said %q", gs.activeNotice())
	}
	gs.setNotice("Not now")
	if gs.activeNotice() != "Not now" {
		t.Fatal("lost a passing message")
	}
	old()
	i := slices.IndexFunc(gs.bannerAuxTargets(), func(a auxHitTarget) bool { return a.rect == noticeRect(gs.activeNotice()) })
	if i < 0 {
		t.Fatal("nothing to click")
	}
	gs.bannerAuxTargets()[i].action()
	if gs.paused || strings.Contains(gs.activeNotice(), "Trouble") {
		t.Fatalf("still paused %v, said %q", gs.paused, gs.activeNotice())
	}
}
