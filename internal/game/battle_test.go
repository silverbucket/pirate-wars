package game

import (
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// seaBattle opens the voyage fight that the practice duel leads to.
func seaBattle(t *testing.T) *GameState {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeTitle
	gs := &GameState{logger: zap.NewNop().Sugar()}
	gs.handleKeyPress("B")
	gs.handleKeyPress("O")
	if !gs.fighting() || ViewType != world.ViewTypeBattle || !gs.duel.voyage || gs.notoriety != 0 {
		t.Fatal("no battle on the voyage")
	}
	return gs
}

// endResult is the fight ending where it began, but for what change does.
func endResult(gs *GameState, change func(you, them *rules.After)) rules.Result {
	s := gs.battleSetup(gs.quarry())
	r := rules.Result{EncounterID: s.EncounterID, Cause: rules.Escaped}
	for i, p := range s.Ships {
		r.Ships[i] = rules.After{ShipID: p.ShipID, H: p.H, S: p.S, G: p.G, R: 50, Ready: p.Ready, Position: p.Position, Heading: p.Heading}
	}
	if change != nil {
		change(&r.Ships[rules.A], &r.Ships[rules.B])
	}
	return r
}

// endBattle settles a fight and leaves it, as Carry on does.
func endBattle(gs *GameState, change func(you, them *rules.After)) {
	gs.settleBattle(endResult(gs, change))
	gs.closeBattle()
}

// takeAll answers a victory by keeping the cargo, and reads to the end.
func takeAll(gs *GameState) {
	readScene(gs)
	gs.handleKeyPress("1")
	readScene(gs)
}

// boardAndRob takes a refusing trader the hard way, her cargo with her, and
// skips the days it owes.
func boardAndRob(t *testing.T, gs *GameState, hurt int) {
	t.Helper()
	touch(t, gs, "Battle")
	if !gs.fighting() {
		t.Fatalf("no battle: %q, %q", gs.activeNotice(), gs.battleReason(gs.hailedTrader()))
	}
	endBattle(gs, func(you, them *rules.After) {
		you.Ready, you.Led, them.Outcome = you.Ready-hurt, 1, rules.Captured
	})
	takeAll(gs)
	gs.rest = rest{}
	if ViewType != world.ViewTypeMainMap || gs.hold.Cargo.Total() == 0 {
		t.Fatal("no prize")
	}
	gs.handleKeyPress("Space")
}

// fightAway has this voyage fight a ship in the next tile and finish six tiles
// off, with her sunk or not. The save must load at every stage.
func fightAway(t *testing.T, from voyageSave, id string, sunk bool) *GameState {
	t.Helper()
	from.Traders = slices.Clone(from.Traders)
	for i := range from.Traders {
		from.Traders[i].Response, from.Traders[i].SparedBy = npc.NoDemand, 0
		from.Traders[i].Amount = max(4, from.Traders[i].Amount)
	}
	gs, err := from.restore(zap.NewNop().Sugar())
	if err != nil {
		t.Fatal(err)
	}
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	foe := gs.npcs.GetByID(id)
	if foe == nil {
		foe = stageTrader(t, gs, 11)
	} else {
		occupied := gs.buildOccupancy()
		for _, p := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
			if gs.world.IsPassableByBoat(p) && !occupied.IsOccupied(p, "") {
				foe.SetPos(p)
				break
			}
		}
	}
	gs.hold.Cargo = economy.NewCargoHold(gs.hold.Cargo.Capacity())
	gs.hailShip(foe)
	foe.AnswerDemand(0)
	gs.startBattle()
	if !gs.fighting() {
		t.Fatalf("no battle: %q", gs.battleReason(foe))
	}
	home := gs.player.GetPos()
	check := func(when string) {
		t.Helper()
		if _, err := gs.snapshot().restore(gs.logger); err != nil {
			t.Fatalf("a save made %s doesn't load: %v", when, err)
		}
	}
	check("as the fight began")
	r := endResult(gs, func(you, them *rules.After) {
		far := 0.
		for dy := -6; dy <= 6; dy++ {
			for dx := -6; dx <= 6; dx++ {
				p := common.Coordinates{X: home.X + dx, Y: home.Y + dy}
				if d := math.Hypot(float64(dx), float64(dy)); d > far && common.Inbounds(p) && gs.world.IsPassableByBoat(p) && gs.world.InOcean(p) {
					far, you.Position = d, battlePoint(p)
				}
			}
		}
		them.Position = you.Position
		if sunk {
			them.H, them.Outcome = 0, rules.Sunk
		}
	})
	gs.settleBattle(r)
	check("on the ending card")
	gs.closeBattle()
	gs.advanceTravel(60)
	check("after the two days")
	if at := gs.player.GetPos(); math.Hypot(float64(at.X-home.X), float64(at.Y-home.Y)) < 3 {
		t.Fatal("the fight didn't move them far enough to tell")
	}
	return gs
}

func TestVoyageSailsARealDuel(t *testing.T) {
	gs := seaBattle(t)
	foe, d := gs.quarry(), gs.duel
	if d.foe.name != foe.GetName() || d.foe.skill != merchantSkill(foe) || d.now.You.Hull != rules.Sloop || len(d.now.Sea.Rows) != 2*battleReach+1 {
		t.Fatalf("the duel is not this ship's: %+v", d.foe)
	}
	at := d.now.Sea
	for _, p := range []struct {
		pos common.Coordinates
		at  rules.Vec
	}{{gs.player.GetPos(), d.now.You.Position}, {foe.GetPos(), d.now.Foe.Position}} {
		col, row := int((p.at.X-at.At.X)/rules.CellSize), int((p.at.Y-at.At.Y)/rules.CellSize)
		if p.pos.X-gs.player.GetPos().X+battleReach != col || p.pos.Y-gs.player.GetPos().Y+battleReach != row || at.Rows[row][col] == rules.Land {
			t.Fatal("a ship is in the wrong place on the chart")
		}
	}
	gs.refreshActionBar()
	checkDuelButtons(t, gs)
	before := gs.snapshot()
	for _, key := range []string{"R", "N", "V", "O", "G", "Escape"} {
		gs.handleKeyPress(key)
	}
	if gs.duel != d || ViewType != world.ViewTypeBattle || !reflect.DeepEqual(gs.snapshot(), before) {
		t.Fatal("a practice key works in a real fight")
	}
	gs.handleKeyPress("Space")
	runDuel(gs, 10)
	if !reflect.DeepEqual(gs.snapshot(), before) {
		t.Fatal("the voyage moved during the fight")
	}
	gs.handleKeyPress("Enter")
	if gs.duel != d {
		t.Fatal("left a fight that was not over")
	}
	gs.handleKeyPress("Y")
	gs.handleKeyPress("Y")
	runDuel(gs, 20)
	if title, _ := d.ending(); !d.fight.Done() || title != "You lost" || ViewType != world.ViewTypeBattle || gs.fighting() {
		t.Fatal("surrendering did not end the fight on its own card")
	}
	checkDuelButtons(t, gs)
	gs.handleKeyPress("Enter")
	text := pageText(gs.currentScenePage())
	if ViewType != world.ViewTypeScene || !strings.Contains(text, "You surrendered to "+foe.GetName()) || gs.flagship.H <= 0 || gs.worthSaving() || !gs.validScene() {
		t.Fatal("surrender did not lose the voyage: " + text)
	}
}

// Everything a fight changes comes home once, and the damage stays.
func TestBattleSettlesOnce(t *testing.T) {
	gs := seaBattle(t)
	foe := gs.quarry()
	gs.stores.Kits = 2
	gs.duel = gs.newBattle(foe)
	good, had := foe.TraderGood(), foe.TraderAmount()
	r := endResult(gs, func(you, them *rules.After) {
		you.RoundsUsed, them.RoundsUsed = 3, 5
		you.H, you.S, you.G, you.Ready, you.KitsUsed = 61.2, 40, 80, you.Ready-3, 1
		you.Wounds = []string{captainID}
		them.H, them.S, them.G, them.Outcome = 30.5, 12, 50, rules.Struck
	})
	wrong := r
	wrong.EncounterID = "another day"
	gs.settleBattle(wrong)
	if !gs.fighting() {
		t.Fatal("took another fight's result")
	}
	tick, health := gs.clock.CurrentTick(), gs.company.Profile.Health
	gs.settleBattle(r)
	after := gs.snapshot()
	gs.settleBattle(r)
	if !reflect.DeepEqual(gs.snapshot(), after) {
		t.Fatal("settled twice")
	}
	gs.closeBattle()
	c := foe.Condition()
	if gs.roundsAboard() != 33 || c.OpenRounds != 31 || gs.flagship.H != 62 || gs.flagship.S != 40 || gs.flagship.G != 80 || gs.company.Wounded != 3 || gs.stores.Kits != 1 ||
		gs.company.Profile.Health != health-officerHurt || c.H != 31 || c.S != 12 || c.G != 50 {
		t.Fatalf("the damage was lost: %+v, theirs %+v", gs.flagship, c)
	}
	if gs.clock.CurrentTick() != tick || gs.rest.Ticks != battleTicks {
		t.Fatal("time passed before the prize was settled")
	}
	takeAll(gs)
	took := gs.hold.Cargo.Total()
	if took == 0 || foe.TraderAmount()+took != had || foe.TraderGood() != good {
		t.Fatalf("goods were made or lost: %d + %d of %d", foe.TraderAmount(), took, had)
	}
	at := gs.player.GetPos()
	gs.advanceTravel(60)
	if gs.clock.CurrentTick() != tick+battleTicks || gs.resting() || gs.player.GetPos() != at {
		t.Fatalf("the fight took %d ticks", gs.clock.CurrentTick()-tick)
	}
}

// A claim made on the last tick before payday is worth one prize and one
// payday, however often it's loaded.
func TestClaimAcrossMidnightAndReload(t *testing.T) {
	const payday = 2 * economy.TicksPerMonth
	gs := seaBattle(t)
	gs.clock = economy.ClockAt(payday - 1)
	foe := gs.quarry()
	gs.pursuit = pursuit{}
	if text := gs.demandRow(foe).detail; !strings.Contains(text, "Payday passes") {
		t.Fatalf("no warning of payday: %q", text)
	}
	gs.clock = economy.ClockAt(economy.TicksPerMonth - 1)
	if text := gs.demandRow(foe).detail; strings.Contains(text, "Payday passes") {
		t.Fatal("warned of a payday a month early")
	}
	gs.clock = economy.ClockAt(payday - 1)
	gs.pursuit = pursuit{ID: foe.GetID(), Fighting: true}
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Struck })
	path := filepath.Join(t.TempDir(), "claim")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	for _, reload := range []bool{false, true} {
		if err := gs.loadVoyage(path); err != nil {
			t.Fatal(err)
		}
		ViewType = gs.seaView()
		gs.scene.Page = 1
		takeAll(gs)
		took := gs.hold.Cargo.Total()
		if reload {
			if err := gs.saveVoyage(path); err != nil {
				t.Fatal(err)
			}
			if err := gs.loadVoyage(path); err != nil {
				t.Fatal(err)
			}
			ViewType = gs.seaView()
		}
		paid := 0
		gs.advanceTravel(60)
		for _, e := range gs.history {
			if e.Tick == payday && e.Event == "Crew paid" {
				paid++
			}
		}
		if got := gs.clock.CurrentTick(); got != payday-1+battleTicks || paid != 1 || took == 0 || gs.hold.Cargo.Total() != took {
			t.Fatalf("reload %v: tick %d, %d paydays, %d goods", reload, got, paid, gs.hold.Cargo.Total())
		}
		if r := gs.npcs.GetByID(foe.GetID()).Response(); r != npc.Claimed {
			t.Fatal("she can be claimed again")
		}
	}
}

// Mending can leave her sounder than she began, and that win must load too.
func TestMendedWinnerLoads(t *testing.T) {
	gs := seaBattle(t)
	gs.flagship.H = 35
	foe := gs.quarry()
	endBattle(gs, func(you, them *rules.After) {
		you.H, them.Outcome, them.Heading = 45, rules.Struck, 180
	})
	if gs.flagship.H != 45 || gs.scene.Battle.Hull != 0 || foe.GetFacing() != common.FacingS {
		t.Fatalf("hull %d, reported loss %d, her heading %v", gs.flagship.H, gs.scene.Battle.Hull, foe.GetFacing())
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestSunkRivalStaysGone(t *testing.T) {
	gs := seaBattle(t)
	id, ships := gs.pursuit.ID, len(gs.npcs.GetList())
	gs.bounty.Ship, gs.bounty.Port = id, gs.adjacentDockTown().GetID()
	endBattle(gs, func(_, them *rules.After) { them.Outcome, them.H = rules.Sunk, 0 })
	if gs.inScene() || gs.hold.Cargo.Total() != 0 || gs.bounty.Ship != "" {
		t.Fatal("a sunken ship gave up a prize")
	}
	gs.advanceTravel(60)
	path := filepath.Join(t.TempDir(), "sunk")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if gs.npcs.GetByID(id) != nil || len(gs.npcs.GetList()) > ships {
		t.Fatal("she came back")
	}
}

// Days owed after a fight survive a reload, and no more than two pass.
func TestRestSurvivesReload(t *testing.T) {
	gs := seaBattle(t)
	tick := gs.clock.CurrentTick()
	endBattle(gs, func(you, _ *rules.After) { you.H = 50 })
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	for range 5 {
		loaded.advanceTravel(60)
	}
	if loaded.clock.CurrentTick() != tick+battleTicks || loaded.flagship.H != 50 {
		t.Fatalf("spent %d ticks", loaded.clock.CurrentTick()-tick)
	}
	for _, bad := range []rest{{Ticks: -1}, {Ticks: battleTicks + 1}, {Ticks: 3, Ship: "nobody"}, {Ship: gs.rest.Ship}} {
		s := gs.snapshot()
		s.Rest = bad
		if _, err := s.restore(gs.logger); err == nil {
			t.Error("accepted", bad)
		}
	}
}

// A save from before the duel still opens. Its fight starts afresh, or is
// broken off if the ships have drifted apart.
func TestOldBattleSavesOpen(t *testing.T) {
	gs := seaBattle(t)
	old := gs.snapshot()
	old.Pursuit.Fighting, old.Pursuit.Battle = false, &oldBattle{Resolve: 4}
	loaded, err := old.restore(gs.logger)
	if err != nil || !loaded.fighting() || loaded.duel == nil || loaded.duel.now.Step != 0 {
		t.Fatal("an old fight did not start again", err)
	}
	foe := gs.quarry()
	from := foe.GetPos()
	for _, d := range []common.Coordinates{{X: 3}, {X: -3}, {Y: 3}, {Y: -3}, {X: 3, Y: 3}, {X: -3, Y: -3}, {X: 3, Y: -3}, {X: -3, Y: 3}} {
		p := common.Coordinates{X: gs.player.GetPos().X + d.X, Y: gs.player.GetPos().Y + d.Y}
		if gs.world.IsPassableByBoat(p) && gs.world.InOcean(p) {
			foe.SetPos(p)
			break
		}
	}
	if foe.GetPos() == from {
		t.Fatal("no water to stage it on")
	}
	old = gs.snapshot()
	old.Pursuit.Fighting, old.Pursuit.Battle = false, &oldBattle{Resolve: 4}
	loaded, err = old.restore(gs.logger)
	if err != nil || loaded.fighting() || loaded.pursuit != (pursuit{}) || !strings.Contains(string(loaded.history[len(loaded.history)-1].Event), "broken off") {
		t.Fatal("a fight at a distance was not broken off", err)
	}
}

// Both officers matter, and none of it lets a new hand carry a fight.
func TestOfficersServeInBattle(t *testing.T) {
	gs := seaBattle(t)
	foe := gs.quarry()
	gs.company.Officers = nil
	if s := gs.battleSetup(foe).Ships[rules.A]; s.Gunnery != drillFactor(startExperience) || s.Boarding != s.Gunnery || s.Leader != captainID {
		t.Fatalf("alone, got %+v", s)
	}
	for xp, want := range []float64{1.06, 1.09, 1.12, 1.15, 1.15} {
		if got := (&shipCompany{Experience: 80 / 1.4}).drill(&officer{XP: xp}); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d fights add %v, want %v", xp, got, want)
		}
	}
	gs.company.Profile.Health = boardingInjury
	if s := gs.battleSetup(foe).Ships[rules.A]; s.Leader != "" {
		t.Fatal("a badly hurt captain leads the boarders")
	}
}

func TestBattleNeedsWaterAndHands(t *testing.T) {
	gs := seaBattle(t)
	foe := gs.quarry()
	gs.pursuit = pursuit{}
	if reason := gs.battleReason(foe); reason != "" {
		t.Fatal(reason)
	}
	wounded := gs.company.Wounded
	gs.company.Wounded = gs.company.aboardHands() - 1
	if gs.battleReason(foe) == "" {
		t.Error("one hand can fight a ship")
	}
	gs.company.Wounded = wounded
	gs.hold.Cargo.Add(economy.GoodCloth, gs.hold.Cargo.FreeSpace())
	if gs.battleReason(foe) == "" {
		t.Error("a full hold can take a prize")
	}
}

// Where you finish is where you are, on water nobody else is using.
func TestShipsPartWhereTheyFinished(t *testing.T) {
	gs := seaBattle(t)
	foe, from := gs.quarry(), gs.player.GetPos()
	endBattle(gs, func(you, them *rules.After) {
		you.Position = you.Position.Add(rules.Vec{X: 3 * rules.CellSize, Y: rules.CellSize})
		them.Position = you.Position
	})
	at := gs.player.GetPos()
	if at == from || at == foe.GetPos() {
		t.Fatalf("ended at %v and %v", at, foe.GetPos())
	}
	for _, p := range []common.Coordinates{at, foe.GetPos()} {
		if !gs.world.IsPassableByBoat(p) || !gs.world.InOcean(p) {
			t.Fatal("a ship was left on land")
		}
	}
}

// Two ships that give up in the same moment just part, and nobody can take
// you once they've gone down.
func TestNobodyLeftToTakeYou(t *testing.T) {
	for _, c := range []struct {
		you, them rules.Outcome
		title     string
		scene     sceneKind
	}{
		{rules.Struck, rules.Struck, "Nobody won", ""},
		{rules.Struck, rules.Sunk, "You won!", ""},
		{rules.Sunk, rules.Sunk, "You lost", defeatScene},
		{rules.Struck, rules.Afloat, "You lost", defeatScene},
	} {
		gs := seaBattle(t)
		r := endResult(gs, func(you, them *rules.After) {
			you.Outcome, them.Outcome = c.you, c.them
			for _, s := range []*rules.After{you, them} {
				if s.Outcome == rules.Sunk {
					s.H = 0
				}
			}
		})
		r.Cause = rules.Surrendered
		if title, _ := gs.duel.endingOf(r); title != c.title {
			t.Errorf("you %q, them %q: the card says %q", c.you, c.them, title)
		}
		gs.settleBattle(r)
		if gs.scene.Kind != c.scene {
			t.Errorf("you %q, them %q: scene %q", c.you, c.them, gs.scene.Kind)
		}
	}
}

func TestMerchantCaptainsVary(t *testing.T) {
	var seen []string
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	ships := gs.npcs.GetList()
	for i := range ships {
		seen = append(seen, merchantWord(&ships[i]))
	}
	slices.Sort(seen)
	if seen = slices.Compact(seen); len(seen) != 3 {
		t.Fatal("captains seen:", seen)
	}
}
