package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Open water on a westerly run. The ships, wind and crew are ordinary
// seed 2 ships. Only their starting positions and the cargo are staged.
func pirateReach(t *testing.T) *GameState {
	t.Helper()
	return pirateReachOn(t, newVoyage(zap.NewNop().Sugar(), 2))
}

func pirateReachOn(t *testing.T, gs *GameState) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	onlyPirate(gs, gs.pirates[busiestLane])
	sloopsOnly(t, gs)
	gs.player.SetPos(at(60, 30))
	gs.player.SetHeading(common.FacingW)
	gs.player.SetSail(sailing.SailFurled)
	gs.pirate.Ship.SetPos(at(65, 30))
	gs.hold.Cargo.Add(economy.GoodRum, 7)
	gs.hold.Cargo.Add(economy.GoodCloth, 5)
	return gs
}

func TestPirateChoosesVisibleLoad(t *testing.T) {
	gs := pirateReach(t)
	p := gs.pirate
	rival := stageShipment(t, gs, &gs.towns.GetTowns()[0], at(62, 30), "English", economy.GoodRum, 5)
	onlyPirate(gs, p)
	for _, tc := range []struct {
		us, them int
		want     string
	}{{12, 5, gs.player.GetID()}, {5, 12, rival.GetID()}, {5, 5, rival.GetID()}, {4, 4, ""}} {
		rival.SetTestState("Irma", gs.towns.GetTowns()[0], economy.GoodRum, tc.them)
		c := npc.Sight(gs.player.GetID(), gs.player.GetPos(), common.FacingW, gs.flagship.Hull, tc.us, 20)
		gs.pirateOrder(c)
		if p.Target != tc.want {
			t.Fatalf("loads %d/%d target %q want %q", tc.us, tc.them, p.Target, tc.want)
		}
		gs.releasePirate()
		p.Ignore = nil
	}
	gs.world.SetPositionType(at(64, 30), common.TerrainTypeRock)
	gs.pirateOrder(npc.Sight(gs.player.GetID(), gs.player.GetPos(), common.FacingW, gs.flagship.Hull, 12, 20))
	if p.Target != "" {
		t.Fatal("saw through rock")
	}
}

func alongsideCrane(t *testing.T) *GameState {
	t.Helper()
	gs := pirateReach(t)
	gs.travelRate = 64
	gs.course.Active = true
	gs.course.Points = []common.Coordinates{at(51, 30)}
	gs.advanceTravel(10)
	if gs.pirate.SightTick != 1 || gs.pirate.LastSight != gs.pirate.Ship.GetPos() || gs.clock.CurrentTick() != 1 || !gs.paused || gs.travelRate != 1 || gs.course.Active || len(gs.course.Points) != 1 || gs.pirate.Target != gs.player.GetID() {
		t.Fatalf("missed hostile turn at tick %d", gs.clock.CurrentTick())
	}
	press(gs, "Space")
	for range 60 {
		gs.processTick()
	}
	if ViewType != world.ViewTypeToll || gs.pirateRange() != 1 {
		t.Fatal("no hail")
	}
	checkChoiceLayout(t, gs, gs.tollScreen())
	return gs
}

func TestPiratePaymentAndReload(t *testing.T) {
	gs := alongsideCrane(t)
	snap := gs.snapshot()
	next, err := snap.restore(gs.logger)
	if err != nil || next.seaView() != world.ViewTypeToll {
		t.Fatalf("lost toll: %v", err)
	}
	next.refreshActionBar()
	press(next, "Down", "Enter", "G")
	if next.hold.Cargo.Amount(economy.GoodRum) != 1 || next.hold.Cargo.Amount(economy.GoodCloth) != 5 || next.pirate.Cargo[economy.GoodRum] != 6 || next.pirate.Mode != "return" {
		t.Fatal("wrong toll or duplicate payment")
	}
	next.hold.Cargo.Set(economy.GoodRum, 5)
	next.hold.Cargo.Set(economy.GoodPowder, 5)
	if got := next.toll(); got != (economy.Manifest{5, 2, 0}) {
		t.Fatal("stack order", got)
	}
	paid := next.snapshot()
	restored, err := paid.restore(gs.logger)
	if err != nil || !reflect.DeepEqual(paid.Pirate, restored.snapshot().Pirate) {
		t.Fatal("return trip changed", err)
	}
	paid.Pirate.Cargo[0] = 21
	if _, err := paid.restore(gs.logger); err == nil {
		t.Fatal("accepted an overfilled pirate")
	}
}

func TestPirateRunOrFight(t *testing.T) {
	for _, choice := range []string{"escape", "caught", "fight"} {
		t.Run(choice, func(t *testing.T) {
			gs := alongsideCrane(t)
			if choice == "fight" {
				gs.refreshActionBar()
				touch(t, gs, "Fight")
			} else {
				gs.refreshActionBar()
				touch(t, gs, "Try to escape")
				if choice == "escape" {
					press(gs, "1")
				}
				press(gs, "Space")
				for range 65 {
					gs.processTick()
				}
			}
			if choice == "escape" {
				if ViewType != world.ViewTypeMainMap || gs.pirate.Target == gs.player.GetID() || gs.player.GetPos().X >= 48 || gs.pirate.Ignore[gs.player.GetID()] <= gs.clock.CurrentTick() {
					t.Fatalf("did not sail clear: %v %+v", gs.player.GetPos(), gs.pirate)
				}
			} else if ViewType != world.ViewTypeBattle || !gs.fighting() {
				t.Fatal("no duel")
			}
			if gs.hold.Cargo.Total() != 12 || gs.notoriety != 0 {
				t.Fatal("charged for defending cargo")
			}
		})
	}
}

func TestPirateBreaksContact(t *testing.T) {
	gs := pirateReach(t)
	gs.processTick()
	p := gs.pirate
	before := p.Seen
	gs.world.SetPositionType(at(64, 30), common.TerrainTypeRock)
	for i := 1; i <= 8; i++ {
		gs.clock.Tick()
		gs.pirateOrder(npc.Sight(gs.player.GetID(), at(59, 30), common.FacingW, gs.flagship.Hull, 12, 20))
		if p.Seen != before || (p.Target == "") != (i == 8) {
			t.Fatalf("tick %d followed hidden ship or released early: %+v", i, p)
		}
	}
	if p.Ignore[gs.player.GetID()] != gs.clock.CurrentTick()+60 {
		t.Fatal("missing truce")
	}
	gs = newVoyage(gs.logger, 2)
	if !gs.sheltered(gs.player.GetPos()) {
		t.Fatal("starting berth not protected")
	}
	gs.pirate.Ship.SetPos(gs.player.GetPos())
	gs.hold.Cargo.Add(economy.GoodRum, 12)
	if gs.pirateOrder(npc.Sight(gs.player.GetID(), gs.player.GetPos(), common.FacingW, gs.flagship.Hull, 12, 20)) || gs.pirate.Target != "" {
		t.Fatal("hunted in harbour")
	}
}

func TestPirateReplayAtSea(t *testing.T) {
	gs := pirateReach(t)
	gs.processTick()
	gs.paused = false
	for range 4 {
		gs.processTick()
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	restored.paused = false
	for range 10 {
		ViewType = world.ViewTypeMainMap
		gs.processTick()
		want := ViewType
		ViewType = world.ViewTypeMainMap
		restored.processTick()
		if want != ViewType || !reflect.DeepEqual(gs.snapshot(), restored.snapshot()) {
			t.Fatalf("chase diverged on tick %d", gs.clock.CurrentTick())
		}
		if want == world.ViewTypeToll {
			return
		}
	}
	t.Fatal("chase did not end alongside")
}

func TestPirateFleetDetour(t *testing.T) {
	gs := pirateReach(t)
	f := &gs.fleet
	f.AtSea, f.Position, f.Mission = true, at(64, 30), followMission
	f.Route = gs.followDetour()
	if len(f.Route) < 3 {
		t.Fatal("missing initial wake")
	}
	blocked := f.Route[0]
	gs.pirate.Ship.SetPos(blocked)
	for range 3 {
		if gs.clearSloopPassage() {
			t.Fatal("sailed into pirate")
		}
	}
	if !gs.clearSloopPassage() || f.Route[0] == blocked {
		t.Fatalf("expected clear detour around %v, got %v", blocked, f.Route)
	}
}

func TestPirateInterceptsResumedCourse(t *testing.T) {
	gs := pirateReach(t)
	gs.course.Points = []common.Coordinates{at(59, 30)}
	gs.advanceTravel(1)
	press(gs, "N")
	if !gs.course.Active || gs.pirate.Target != gs.player.GetID() {
		t.Fatal("course did not resume during chase")
	}
	gs.pirate.Ship.SetPos(at(61, 30))
	gs.pirateContact()
	if ViewType != world.ViewTypeToll {
		t.Fatal("no toll")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if next.seaView() != world.ViewTypeToll || next.course.Active || !reflect.DeepEqual(next.course.Points, gs.course.Points) || len(next.course.Points) != 1 {
		t.Fatal("lost toll or suspended waypoint")
	}
}
