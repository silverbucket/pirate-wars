package game

import (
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

func TestPirateStretches(t *testing.T) {
	lanes := 0
	for seed := range uint64(40) {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		if len(gs.pirates) != 5 {
			t.Fatalf("seed %d: %d pirates", seed, len(gs.pirates))
		}
		names, ports := map[string]bool{}, map[string]bool{}
		for i, p := range gs.pirates {
			names[p.Ship.GetName()] = true
			if p.Stretch != i || i < 3 && p.Way != []pirateWay{takesHalf, boardsOnHail, prefersWeak}[i] || p.Ship.GetName() == "Silas Crane" != (i == busiestLane) {
				t.Fatalf("seed %d: wrong opening pirate %+v", seed, p)
			}
			for _, id := range p.Ports {
				ports[id] = true
				if gs.zoneAt(gs.towns.GetByID(id).GetPos()) == homeWaters {
					t.Fatalf("seed %d: %s hunts a home port", seed, p.Ship.GetName())
				}
				if (i == farWaters || i == secondFar) && gs.zoneAt(gs.towns.GetByID(id).GetPos()) != pirateWaters {
					t.Fatalf("seed %d: far pirate left pirate waters", seed)
				}
			}
		}
		if len(names) != 5 {
			t.Fatalf("seed %d: shared name", seed)
		}
		if len(ports) == 10 {
			lanes++
		}
	}
	if lanes != 40 {
		t.Fatalf("only %d of 40 charts keep the lanes apart", lanes)
	}
}

// Bring them all within reach of the same loaded ship.
func threePirates(t *testing.T) *GameState {
	gs := newVoyageAtSea(t)
	for i, p := range gs.pirates {
		p.Way = takesHalf
		p.Ship.SetPos(at(65, 28+2*i))
	}
	gs.facePirate()
	return gs
}

func newVoyageAtSea(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 2)
	gs.player.SetPos(at(60, 30))
	gs.hold.Cargo.Add(economy.GoodRum, 12)
	return gs
}

func TestOnePirateAfterYou(t *testing.T) {
	gs := threePirates(t)
	me := gs.player.GetID()
	after := func() (n int) {
		for _, p := range gs.pirates {
			if p.Target == me {
				n++
			}
		}
		return n
	}
	for range 30 {
		gs.paused = false
		gs.processTick()
		if n := after(); n > 1 {
			t.Fatalf("%d pirates after one ship", n)
		}
	}
	if after() != 1 || gs.pirate.Target != me {
		t.Fatal("nobody turned, or the wrong pirate is in hand")
	}
	gs.releasePirate()
	for _, p := range gs.pirates {
		if p.Ignore[me] <= gs.clock.CurrentTick() {
			t.Fatalf("%s picks up the chase", p.Ship.GetName())
		}
	}
}

func TestPirateWays(t *testing.T) {
	gs := newVoyageAtSea(t)
	p := gs.pirates[farWaters]
	onlyPirate(gs, p)
	p.Ship.SetPos(at(61, 30))
	p.Mode, p.Target = "close", gs.player.GetID()
	gs.pirateContact()
	if ViewType != world.ViewTypeBattle || p.Mode != "fight" || gs.hold.Cargo.Total() != 12 {
		t.Fatal("expected a fight without a word")
	}

	gs = newVoyageAtSea(t)
	p = gs.pirates[secondLane]
	onlyPirate(gs, p)
	p.Ship.SetPos(at(65, 30))
	see := npc.Sight(gs.player.GetID(), gs.player.GetPos(), gs.player.GetFacing(), gs.flagship.Hull, 12, 20)
	gs.pirateOrder(see)
	if gs.company.readyHands() < shortCrew || p.Target != "" {
		t.Fatal("troubled a sound ship with a full crew")
	}
	gs.flagship.H = 40
	gs.pirateOrder(see)
	if p.Target != gs.player.GetID() {
		t.Fatal("ignored a crippled ship")
	}
	if offer := gs.toll(); offer != (economy.Manifest{economy.GoodRum: 4}) {
		t.Fatal("wanted more than a third", offer)
	}
	gs.flagship.H = 100
	gs.pirateOrder(see)
	if p.Mode != "flee" {
		t.Fatal("held on after the ship was made good")
	}
}

func TestPirateSuccession(t *testing.T) {
	gs := newVoyageAtSea(t)
	gs.pirate = gs.pirates[secondLane]
	gs.pirate.Mode, gs.pirate.Target = "fight", gs.player.GetID()
	beaten, lane := gs.pirate.Ship.GetName(), gs.pirate.Ports
	slices.Sort(lane[:])
	gs.settlePirate(rules.Sunk)
	if len(gs.pirates) != 4 || len(gs.quiet) != 1 || gs.pirateNamed(gs.pirates[0].Ship.GetID()) == nil {
		t.Fatal("beat the wrong pirate")
	}
	due := gs.quiet[0].Due
	if due != gs.clock.CurrentTick()+6*economy.TicksPerMonth {
		t.Fatal("quiet for the wrong time")
	}
	for range 4 * economy.TicksPerMonth { // Traffic moves on. The waters don't.
		gs.clock.Tick()
		gs.resolveSailingTick()
	}
	gs.clock = economy.ClockAt(due - 1)
	gs.succeedPirates()
	if len(gs.pirates) != 4 {
		t.Fatal("successor came early")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || len(next.pirates) != 4 || !slices.Equal(next.quiet, gs.quiet) {
		t.Fatal("quiet water lost on reload", err)
	}
	next.clock.Tick()
	next.succeedPirates()
	if len(next.pirates) != 5 || len(next.quiet) != 0 {
		t.Fatal("no successor after six months")
	}
	p := next.pirates[2]
	if slices.Sort(p.Ports[:]); p.Ports != lane {
		t.Fatalf("successor hunts between %v, not %v", p.Ports, lane)
	}
	if p.Stretch != secondLane || p.Ship.GetName() == beaten || p.Since != due {
		t.Fatalf("wrong successor %+v", p)
	}
	next.dockTown = &next.towns.GetTowns()[0]
	talk, _ := next.pirateTalk()
	if !strings.Contains(talk.says, p.Ship.GetName()) || !slices.Contains(talk.means, p.habit()) {
		t.Fatal("taverns silent about the successor", talk)
	}
	again, err := next.snapshot().restore(next.logger)
	if err != nil || len(again.pirates) != 5 || again.pirateCount != 6 || again.pirates[2].Ship.GetName() != p.Ship.GetName() {
		t.Fatal("successor lost on reload", err)
	}
}

// Crane's successor takes his turn as well as his waters, loaded or not.
func TestPiratesActInTheSameOrderAfterReload(t *testing.T) {
	gs := newVoyageAtSea(t)
	gs.pirate = gs.pirates[busiestLane]
	gs.pirate.Mode, gs.pirate.Target = "fight", gs.player.GetID()
	gs.settlePirate(rules.Sunk)
	gs.clock = economy.ClockAt(gs.quiet[0].Due)
	gs.succeedPirates()
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || len(gs.pirates) != 5 {
		t.Fatal("no successor", err)
	}
	for i, p := range gs.pirates {
		if p.Stretch != i || next.pirates[i].Ship.GetID() != p.Ship.GetID() {
			t.Fatal("reload changed whose turn it is")
		}
	}
}

func TestPirateUnderTheGlass(t *testing.T) {
	gs := newVoyageAtSea(t)
	near, far := gs.pirates[0], gs.pirates[1]
	at := gs.player.GetPos()
	near.Ship.SetPos(common.Coordinates{X: at.X + 2, Y: at.Y})
	far.Ship.SetPos(common.Coordinates{X: at.X, Y: at.Y + 3})
	gs.facePirate()
	for _, p := range []*pirateState{near, far} {
		if title, _, _ := gs.lookoutOn(p.Ship.GetID()); title != p.Ship.GetName() {
			t.Fatalf("looking at %s, reported %s", p.Ship.GetName(), title)
		}
	}
	if gs.pirate != near {
		t.Fatal("looking changed who you face")
	}
}

// Older saves could hold a toll in waters that have since become safe.
func TestOlderTollInHomeWaters(t *testing.T) {
	gs := newVoyageAtSea(t)
	onlyPirate(gs, gs.pirates[busiestLane])
	p := gs.pirate
	gs.player.SetPos(gs.startingBerth)
	for _, d := range common.Directions {
		if at := common.AddDirection(gs.player.GetPos(), d); gs.world.InOcean(at) && !gs.buildOccupancy().IsOccupied(at, "") {
			p.Ship.SetPos(at)
			break
		}
	}
	if !gs.sheltered(gs.player.GetPos()) || !common.IsPositionAdjacent(p.Ship.GetPos(), gs.player.GetPos()) {
		t.Fatal("bad fixture")
	}
	gs.hold.Cargo.Set(economy.GoodRum, 6)
	p.Mode, p.Target = "hail", gs.player.GetID()
	old := gs.snapshot()
	old.Hooks, old.Pirate.Name = nil, ""
	next, err := old.restore(gs.logger)
	if err != nil || next.pirates[0].Mode != "cruise" || next.pirates[0].Target != "" {
		t.Fatal("an older career did not load during a toll", err)
	}
}

func TestOlderCareersMeetTheOthers(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(2)
	gs.player.SetPos(at(60, 30))
	onlyPirate(gs, gs.pirates[busiestLane])
	crane := gs.pirate.Ship.GetPos()
	old := gs.snapshot()
	old.Hooks, old.Pirate.Name = nil, ""
	next, err := old.restore(gs.logger)
	if err != nil || len(next.pirates) != 3 || next.pirates[0].Ship.GetName() != "Silas Crane" || next.pirates[0].Ship.GetPos() != crane {
		t.Fatal("older career lost Crane or never met the others", err)
	}
	old.Pirate = &pirateSave{Gone: true}
	next, err = old.restore(gs.logger)
	if err != nil || len(next.pirates) != 2 || len(next.quiet) != 1 {
		t.Fatal("beaten Crane came straight back", err)
	}
}
