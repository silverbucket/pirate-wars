package game

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func voyageAtSea(t testing.TB, seed uint64) *GameState {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.paused = false
	return gs
}

// clearOfLand finds open sea with room for a chase, away from other ships.
func clearOfLand(gs *GameState, rng *rand.Rand, room int) common.Coordinates {
	side := gs.world.Sea().Side
search:
	for {
		at := common.Coordinates{X: rng.IntN(side), Y: rng.IntN(side)}
		for x := -room; x <= room; x += 2 {
			for y := -room; y <= room; y += 2 {
				if !gs.world.InOcean(common.Coordinates{X: at.X + x, Y: at.Y + y}) {
					continue search
				}
			}
		}
		return at
	}
}

// outlaw has a nation shut its ports and know this much against you.
func outlaw(gs *GameState, flag string, points int) {
	gs.changeStanding(flag, -60-gs.standing(flag).Score)
	gs.addInfamy(flag, points)
	for _, p := range gs.towns.GetTowns() {
		if p.GetFlag() == flag {
			gs.knownCharge(p.GetID(), flag, points)
		}
	}
}

func portOf(gs *GameState, flag string) *town.Town {
	ports := gs.towns.GetTowns()
	for i := range ports {
		if ports[i].GetFlag() == flag {
			return &ports[i]
		}
	}
	return nil
}

func hunterAt(gs *GameState, at common.Coordinates, hull ship.HullID) *navyHunter {
	gs.hunt.Sent++
	gs.hunter = newHunter(at, common.Flags[2], "Resolute", hunterOrders{Hull: hull, Post: portOf(gs, "English").GetID(), Mode: hunterSail, Goal: gs.player.GetPos()})
	return gs.hunter
}

// steerFor turns the real helm toward a heading.
func steerFor(gs *GameState, f common.Facing) {
	off := math.Remainder(float64(f)*math.Pi/4-gs.bearing(), 2*math.Pi)
	if off > .1 {
		gs.handleKeyPress("D")
	} else if off < -.1 {
		gs.handleKeyPress("A")
	}
}

func bestHeading(gs *GameState, score func(common.Facing) float64) common.Facing {
	best, pick := math.Inf(-1), gs.player.GetFacing()
	for f := common.FacingN; f <= common.FacingNW; f++ {
		at, clear := gs.player.GetPos(), true
		for range 5 {
			at = common.AddDirection(at, common.FacingToDelta(f))
			clear = clear && gs.world.InOcean(at)
		}
		if s := score(f); clear && s > best {
			best, pick = s, f
		}
	}
	return pick
}

func awayFrom(gs *GameState, f common.Facing) float64 {
	d, h, at := common.FacingToDelta(f), gs.hunter.GetPos(), gs.player.GetPos()
	return (float64(d.X*(at.X-h.X)) + float64(d.Y*(at.Y-h.Y))) / math.Hypot(float64(d.X), float64(d.Y)) / max(1, cutterRange(at, h))
}

// The stop rule for the 70 tier. A sloop has to be able to lose the first hunter by sailing well, and only by
// sailing well. Both start in open water with nowhere to hide.
func TestSloopCanLoseTheBrig(t *testing.T) {
	hold := func(gs *GameState) common.Facing { return gs.player.GetFacing() }
	run := func(gs *GameState) common.Facing {
		return bestHeading(gs, func(f common.Facing) float64 { return awayFrom(gs, f) })
	}
	// What the helm card says, on whichever side leads away from her.
	advised := func(gs *GameState) common.Facing {
		off := gs.lossCourse()
		return bestHeading(gs, func(f common.Facing) float64 {
			if common.FacingSeparation(f, gs.wind.Facing) != off {
				return awayFrom(gs, f) - 10
			}
			return awayFrom(gs, f)
		})
	}
	const n = 60
	escaped := map[string]int{}
	start := voyageAtSea(t, 42)
	start.setPirates()
	start.pirates, start.pirate = nil, nil
	saved := start.snapshot()
	for name, helm := range map[string]func(*GameState) common.Facing{"hold": hold, "run": run, "advised": advised} {
		rng := rand.New(rand.NewPCG(7, 7))
		for range n {
			ViewType = world.ViewTypeMainMap
			gs, err := saved.restore(start.logger)
			if err != nil {
				t.Fatal(err)
			}
			gs.paused = false
			gs.player.SetPos(clearOfLand(gs, rng, 36))
			gs.player.SetHeading(common.Facing(rng.IntN(8)))
			gs.helm = manualHelm{}
			gs.player.SetSail(sailing.SailFull)
			gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.Facing(rng.IntN(8)), 1+rng.IntN(3))
			d := common.Directions[rng.IntN(8)]
			at := gs.player.GetPos()
			h := hunterAt(gs, common.Coordinates{X: at.X + 11*d.X, Y: at.Y + 11*d.Y}, ship.Brig)
			for range 600 {
				if gs.paused {
					gs.handleKeyPress("Space")
				}
				if gs.chaser() != nil {
					steerFor(gs, helm(gs))
				}
				gs.processTick()
				if gs.scene.Kind == hunterScene || h.Mode == hunterHome {
					break
				}
			}
			switch {
			case h.Mode == hunterHome:
				escaped[name]++
			case gs.scene.Kind != hunterScene:
				t.Fatalf("%s: unresolved after %d ticks, %+v", name, h.Out, h.hunterOrders)
			}
		}
	}
	t.Logf("of %d, escaped: %v", n, escaped)
	if escaped["advised"] < n*13/20 || max(escaped["run"], escaped["hold"]) > n/2 {
		t.Errorf("sailing well should decide it, got %v", escaped)
	}
}

// wantedAtSea is a captain the English have shut out, at a place a French
// merchant's crew reported to their nearest port.
func wantedAtSea(t *testing.T, points int) (*GameState, *town.Town) {
	gs := voyageAtSea(t, 42)
	gs.setPirates()
	gs.pirates, gs.pirate = nil, nil
	outlaw(gs, "English", points)
	gs.player.SetPos(clearOfLand(gs, rand.New(rand.NewPCG(3, 3)), 20))
	gs.player.SetSail(sailing.SailFurled)
	return gs, portOf(gs, "English")
}

func toldOf(gs *GameState, p *town.Town, ago int) {
	s := gs.sightingOfYou()
	s.Tick -= ago
	s.Heard = gs.postBit(p.GetID())
	gs.addSighting(s)
}

func TestWhoSendsAHunter(t *testing.T) {
	var flag string // Any nation with a deep quay.
	for _, c := range []struct {
		name   string
		points int
		change func(*GameState, *town.Town)
		hull   ship.HullID
		sent   bool
	}{
		{"19 infamy", 19, nil, 0, false},
		{"20 infamy sends no customs chase", 20, nil, 0, false},
		{"39 infamy", 39, nil, 0, false},
		{"40 infamy", 40, nil, ship.Brig, true},
		{"69 infamy", 69, nil, ship.Brig, true},
		{"70 infamy", 70, nil, ship.Frigate, true},
		{"70 infamy, no deep quay", 70, func(_ *GameState, p *town.Town) { p.Harbour.DeepQuay = 0 }, ship.Brig, true},
		{"ports still open", 70, func(gs *GameState, _ *town.Town) { gs.changeStanding(flag, 20) }, 0, false},
		{"this port hasn't heard", 70, func(gs *GameState, p *town.Town) { gs.offices.Charges[p.GetID()] = [5]int{} }, 0, false},
		{"stale lead", 70, func(gs *GameState, p *town.Town) {
			gs.hunt.Sightings[0].Tick -= leadLifetime
		}, 0, false},
		{"no lead", 70, func(gs *GameState, _ *town.Town) { gs.hunt.Sightings = nil }, 0, false},
		{"carrying an apology", 70, func(gs *GameState, _ *town.Town) { gs.petition.Flag = flag }, 0, false},
		{"one was sent this month", 70, func(gs *GameState, _ *town.Town) { gs.hunt.Next = gs.clock.CurrentTick() + 1 }, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			gs, _ := wantedAtSea(t, 0)
			gs.settleAmnesty("English")
			var p *town.Town
			for i, ports := 0, gs.towns.GetTowns(); p == nil; i++ {
				if rivalFlag(ports[i].GetFlag()) != "" && hasDeepQuay(&ports[i]) {
					p = &ports[i]
				}
			}
			flag = p.GetFlag()
			outlaw(gs, flag, c.points)
			toldOf(gs, p, 0)
			if c.change != nil {
				c.change(gs, p)
			}
			gs.sendHunter(true)
			if (gs.hunter != nil) != c.sent {
				t.Fatalf("sent %v, want %v", gs.hunter != nil, c.sent)
			}
			if !c.sent {
				return
			}
			h := gs.hunter
			if h.Hull != c.hull || h.Post != p.GetID() || !p.Alongside(h.GetPos()) || tilesApart(h.Goal, gs.player.GetPos()) > 1 {
				t.Fatalf("wrong orders %+v", h.hunterOrders)
			}
			if gs.chaser() != nil {
				t.Fatal("she can't see you from there")
			}
			gs.hunt.Next = 0
			gs.sendHunter(true)
			if gs.hunter != h || gs.hunt.Sent != 1 {
				t.Fatal("two hunters at sea")
			}
			reloadScene(t, gs)
		})
	}
}

// The free ports are nobody's navy.
func TestPiratesSendNoHunter(t *testing.T) {
	gs, _ := wantedAtSea(t, 0)
	outlaw(gs, "Pirate", 100)
	toldOf(gs, portOf(gs, "Pirate"), 0)
	gs.sendHunter(true)
	if gs.hunter != nil || gs.wanted() {
		t.Fatal("the league sent a hunter")
	}
}

func sameVoyage(t *testing.T, a, b *GameState) {
	t.Helper()
	if x, y := a.snapshot(), b.snapshot(); !reflect.DeepEqual(x, y) {
		t.Fatalf("changed on reload\n%+v\n%+v", x.Hunt, y.Hunt)
	}
}

// She sails to where you were reported. Be somewhere else and she finds
// empty water, then goes home.
func TestHunterFollowsAnOldReport(t *testing.T) {
	gs, p := wantedAtSea(t, 40)
	rng := rand.New(rand.NewPCG(5, 5))
	old := gs.player.GetPos()
	for tilesApart(old, gs.player.GetPos()) < 60 {
		gs.player.SetPos(clearOfLand(gs, rng, 12))
	}
	s := gs.sightingOfYou()
	s.At, s.Heard = old, gs.postBit(p.GetID())
	gs.addSighting(s)
	gs.stores.Food = 99
	gs.sendHunter(true)
	if gs.hunter == nil || tilesApart(gs.hunter.Goal, old) > 1 {
		t.Fatal("she should make for the report")
	}
	near, searched := 999, 0
	for i := 0; gs.hunter != nil && i < 3*hunterCruise; i++ {
		// Crews near her would report her. One near you would give her a fresh lead.
		gs.stores.Food = 99
		if gs.paused {
			gs.handleKeyPress("Space")
		}
		gs.processTick()
		if h := gs.hunter; h != nil {
			near = min(near, tilesApart(h.GetPos(), old))
			if h.Mode == hunterSeek {
				searched++
				if tilesApart(h.GetPos(), h.Goal) > hunterReach+2 {
					t.Fatalf("searched %d tiles from the report", tilesApart(h.GetPos(), h.Goal))
				}
			}
			if h.Goal != old && tilesApart(h.Goal, old) > 1 {
				t.Fatal("she knew where you'd gone")
			}
			if i%97 == 0 {
				sameVoyage(t, gs, reloadScene(t, gs))
			}
		}
		if gs.inScene() {
			t.Fatal("caught from across the map")
		}
	}
	if gs.hunter != nil || near > 1 || searched < hunterSearch-5 {
		t.Fatalf("hunter %v, came within %d and searched %d", gs.hunter, near, searched)
	}
	if now := gs.clock.CurrentTick(); gs.hunt.Next <= now {
		t.Fatal("another can leave at once")
	}
}

// Breaking sight sends her along your last heading, not after you.
func TestLosingTheHunter(t *testing.T) {
	gs, _ := wantedAtSea(t, 40)
	at := gs.player.GetPos()
	h := hunterAt(gs, common.Coordinates{X: at.X - 8, Y: at.Y}, ship.Brig)
	gs.player.SetHeading(common.FacingE)
	gs.processTick()
	if gs.chaser() == nil || !gs.paused || !strings.Contains(gs.activeNotice(), "The Resolute, an English navy brig, is hunting you") {
		t.Fatalf("no warning: %q", gs.activeNotice())
	}
	if gs.slowReason() != "Resolute in pursuit · Normal speed only" || gs.hunterRange() > hullRange {
		t.Fatal(gs.slowReason())
	}
	gs = reloadScene(t, gs)
	h = gs.hunter
	gs.handleKeyPress("Space")
	gs.processTick()
	seen := h.Seen
	gs.player.SetPos(common.Coordinates{X: at.X, Y: at.Y + 16}) // Gone behind something.
	for range hunterBlind {
		if h.Mode != hunterChase || h.Seen != seen {
			t.Fatalf("mode %s, looking at %v", h.Mode, h.Seen)
		}
		gs.processTick()
	}
	want := common.Coordinates{X: seen.X + 2, Y: seen.Y}
	if h.Mode != hunterSail || h.Goal != want || gs.chaser() != nil {
		t.Fatalf("%s to %v, want %v", h.Mode, h.Goal, want)
	}
	if !strings.Contains(gs.activeNotice(), "has lost sight of you") {
		t.Fatalf("said %q", gs.activeNotice())
	}
	sameVoyage(t, gs, reloadScene(t, gs))
	h.Mode, h.Chased = hunterChase, hunterPatience-1
	gs.player.SetPos(common.Coordinates{X: h.GetPos().X + 9, Y: h.GetPos().Y})
	gs.processTick()
	if h.Mode != hunterHome || gs.chaser() != nil || !strings.Contains(gs.activeNotice(), "has given up the chase") {
		t.Fatalf("%s, said %q", h.Mode, gs.activeNotice())
	}
	gs.processTick()
	if h.Mode != hunterHome {
		t.Fatal("she came back for more")
	}
}

func heldByHunter(t *testing.T, hull ship.HullID) *GameState {
	t.Helper()
	gs, _ := wantedAtSea(t, 75)
	at := gs.player.GetPos()
	hunterAt(gs, common.Coordinates{X: at.X + 2, Y: at.Y}, hull)
	gs.processTick()
	gs.handleKeyPress("Space")
	for range 40 {
		if gs.inScene() {
			break
		}
		gs.processTick()
	}
	if gs.scene.Kind != hunterScene || ViewType != world.ViewTypeScene {
		t.Fatalf("not caught, %+v", gs.hunter.hunterOrders)
	}
	readScene(gs)
	return gs
}

// One pursuit, one sentence. The report that convicted you can still reach
// another port, and nobody charges you for it twice.
func TestSurrenderToHunterClosesTheCase(t *testing.T) {
	for _, savings := range []int{0, 200} {
		gs := heldByHunter(t, ship.Brig)
		gs.banked = savings
		gs.addInfamy("French", 20)
		gs.progress.LastDeed++
		ports := gs.towns.GetTowns()
		first := portOf(gs, "English")
		gs.mail = shipMail{Filed: 1, Reports: []demandReport{{ID: 1, Actor: gs.player.GetID(), Victim: gs.npcs.GetList()[0].GetID(), Flag: "English", Force: true, Decided: true, At: gs.player.GetPos(),
			Carriers: map[string]string{}, Received: gs.postBit(first.GetID()), Receipts: []mailReceipt{{Port: first.GetID(), Witness: "A", Courier: "A"}}}}}
		gs = reloadScene(t, gs)
		page := pageText(gs.currentScenePage())
		for _, want := range []string{"The Resolute has caught you", "The court takes your ship and everything aboard her", "you serve a year"} {
			if savings > 0 && strings.HasPrefix(want, "you serve") {
				want = "pay 50g from your savings and serve three months"
			}
			if !strings.Contains(page, want) {
				t.Fatalf("missing %q in\n%s", want, page)
			}
		}
		readScene(gs)
		touch(t, gs, "Surrender the ship")
		gs = reloadScene(t, gs)
		if gs.scene.Kind != defeatScene || gs.chaser() != nil || gs.flagship.H == 0 {
			t.Fatalf("no court: %q", gs.scene.Kind)
		}
		readScene(gs)
		touch(t, gs, "Keep this captain")
		if !gs.loss.court || gs.loss.flag != "English" || gs.loss.months != 12 {
			t.Fatalf("sentence %+v", gs.loss)
		}
		if savings > 0 {
			press(gs, "F")
			if gs.loss.cost != 50 || gs.loss.months != 3 {
				t.Fatalf("fine %+v", gs.loss)
			}
		}
		months, before := gs.loss.months, gs.banked
		press(gs, "Enter")
		if paid := before - gs.banked; paid != 0 && savings == 0 || savings > 0 && paid != 50 {
			t.Fatalf("paid %dg", paid)
		}
		if gs.hunter != nil || gs.standing("English").Infamy != 0 || gs.standing("French").Infamy != 20 || gs.notoriety != 20 || gs.standing("English").Score > hostileScore {
			t.Fatalf("hunter %v, relations %+v", gs.hunter, gs.relations)
		}
		var other *town.Town
		for i := range ports {
			if ports[i].GetFlag() == "English" && ports[i].GetID() != first.GetID() {
				other = &ports[i]
			}
		}
		gs.fileCharge(&gs.mail.Reports[0], other.GetID())
		if gs.offices.Charges[other.GetID()][factionIndex("English")] != 0 {
			t.Fatal("charged twice")
		}
		finishPassage(t, gs, months)
		if gs.hunter != nil {
			t.Fatal("hunted after serving the sentence")
		}
		reloadScene(t, gs)
	}
}

func TestFightingAHunter(t *testing.T) {
	for _, hull := range []ship.HullID{ship.Brig, ship.Frigate} {
		start := func(t *testing.T) *GameState {
			gs := heldByHunter(t, hull)
			touch(t, gs, "Fight")
			if !gs.fighting() || gs.standing("English").Infamy != 95 {
				t.Fatal("no fight")
			}
			foe := gs.battleSetup(gs.quarry()).Ships[rules.B]
			if foe.Hull != battleHulls[hull] || foe.Hands != gs.hunter.hands() || gs.duel.foe.ship != "English "+strings.ToLower(hull.Specs().Name) {
				t.Fatalf("wrong opponent %+v", foe)
			}
			again := reloadScene(t, gs)
			if !again.fighting() || again.duel == nil {
				t.Fatal("the fight was lost on reload")
			}
			return again
		}
		t.Run(hull.Specs().Name+" draw", func(t *testing.T) {
			gs := start(t)
			post := gs.hunter.Post
			charged := gs.offices.Charges[post][2]
			endBattle(gs, nil)
			if gs.fighting() || gs.chaser() != nil || gs.hunter == nil || gs.hunter.Mode != hunterHome || gs.offices.Charges[post][2] != charged+resistInfamy {
				t.Fatal("she should sail home and report it")
			}
			reloadScene(t, gs)
		})
		for _, outcome := range []rules.Outcome{rules.Captured, rules.Sunk} {
			t.Run(hull.Specs().Name+" "+string(outcome), func(t *testing.T) {
				gs := start(t)
				id := gs.quarry().GetID()
				endBattle(gs, func(_, them *rules.After) { them.H, them.Outcome = 60, outcome })
				prize := gs.prizeByID(id)
				if gs.hunter != nil || gs.npcs.GetByID(id) != nil || (prize != nil) != (outcome == rules.Captured) || prize != nil && prize.Vessel.Hull != hull {
					t.Fatalf("hunter %v, prize %+v", gs.hunter, prize)
				}
				before := gs.renown()
				if f := gs.feats(); len(f) != 1 || f[0].Kind != beatNavy || before != 25 {
					t.Fatalf("beating her earned %d from %+v", before, f)
				}
				if again := reloadScene(t, gs); again.renown() != before {
					t.Fatalf("reload changed renown to %d", again.renown())
				}
			})
		}
		t.Run(hull.Specs().Name+" lost", func(t *testing.T) {
			gs := start(t)
			endBattle(gs, func(you, _ *rules.After) { you.Outcome = rules.Struck })
			gs = reloadScene(t, gs)
			readScene(gs)
			touch(t, gs, "Keep this captain")
			press(gs, "Enter")
			finishPassage(t, gs, 12)
			if gs.hunter != nil || gs.standing("English").Infamy != 0 {
				t.Fatal("the court should be done with you")
			}
			reloadScene(t, gs)
		})
	}
}

// A frigate can fight over shoals, but a save with her left on one won't load.
func TestFrigateLeavesTheShoalsAfterAFight(t *testing.T) {
	for _, outcome := range []rules.Outcome{"", rules.Struck} {
		gs := heldByHunter(t, ship.Frigate)
		touch(t, gs, "Fight")
		var shoal common.Coordinates
		for x := range common.WorldCols {
			for y := range common.WorldRows {
				at := common.Coordinates{X: x, Y: y}
				if gs.world.InOcean(at) && !gs.world.DeepApproach(at) && gs.world.InOcean(common.Coordinates{X: x + 1, Y: y}) {
					shoal = at
				}
			}
		}
		if shoal == (common.Coordinates{}) {
			t.Fatal("no shoal")
		}
		endBattle(gs, func(you, them *rules.After) {
			them.Position = rules.Vec{X: (float64(shoal.X) + .5) * rules.CellSize, Y: (float64(shoal.Y) + .5) * rules.CellSize}
			you.Position = them.Position
			you.Position.X += rules.CellSize
			if outcome != "" {
				you.Outcome = outcome
			}
		})
		if gs.hunter == nil || !gs.hullPasses(ship.Frigate, gs.hunter.GetPos()) {
			t.Fatalf("aground %+v", gs.hunter)
		}
		reloadScene(t, gs)
	}
}

func TestPeaceRecallsTheHunter(t *testing.T) {
	for name, peace := range map[string]func(*GameState){
		"amnesty": func(gs *GameState) { gs.settleAmnesty("English") },
		"apology": func(gs *GameState) {
			gs.player.SetPos(portOf(gs, "English").GetPos())
			ViewType = world.ViewTypePetition
			gs.answerPetition("A")
		},
	} {
		t.Run(name, func(t *testing.T) {
			gs, _ := wantedAtSea(t, 40)
			at := gs.player.GetPos()
			hunterAt(gs, common.Coordinates{X: at.X - 8, Y: at.Y}, ship.Brig)
			gs.processTick()
			if gs.chaser() == nil {
				t.Fatal("no chase")
			}
			peace(gs)
			if gs.chaser() != nil || gs.hunter.Mode != hunterHome {
				t.Fatal("still hunted")
			}
			if n := len(slices.DeleteFunc(slices.Clone(gs.history), func(e logEntry) bool { return e.Event != "The Resolute gave up the chase" })); n != 1 {
				t.Fatalf("logged it %d times", n)
			}
		})
	}
}

// Ships carry word of a hunter, and ports know only what has reached them.
func TestHunterNewsTravelsByShip(t *testing.T) {
	gs, _ := wantedAtSea(t, 40)
	a, b := gs.towns.GetTowns()[0].GetID(), gs.towns.GetTowns()[1].GetID()
	first, second := &gs.npcs.GetList()[0], &gs.npcs.GetList()[1]
	rng := rand.New(rand.NewPCG(9, 9))
	spot := clearOfLand(gs, rng, 16)
	h := hunterAt(gs, spot, ship.Brig)
	var berths []common.Coordinates
	for i := range gs.npcs.GetList() {
		berths = append(berths, gs.npcs.GetList()[i].GetPos())
		gs.npcs.GetList()[i].SetPos(gs.towns.GetTowns()[2].GetPos())
	}
	h.SetHeading(common.FacingN)
	first.SetPos(common.Coordinates{X: spot.X + 3, Y: spot.Y})
	gs.keepWatch(false)
	if _, ok := gs.hunterNewsAt(a); ok {
		t.Fatal("news before the ship docked")
	}
	then := gs.clock.CurrentTick()
	gs.clock = economy.ClockAt(then + 50)
	first.SetPos(gs.towns.GetTowns()[2].GetPos())
	h.SetPos(common.Coordinates{X: spot.X, Y: spot.Y - 10})
	second.SetPos(common.Coordinates{X: spot.X + 3, Y: spot.Y - 10})
	gs.keepWatch(false)
	gs.exchangeSightings([]npc.PortCall{{Ship: first.GetID(), Port: a}})
	old, ok := gs.hunterNewsAt(a)
	if !ok || old.At != spot || old.Tick != then || old.Heading != common.FacingN || old.Name != "Resolute" || old.Flag != "English" || old.Hull != ship.Brig || old.Hunt != 1 || !slices.Equal(old.Ports, []string{a}) {
		t.Fatalf("first port heard %+v", old)
	}
	if _, ok := gs.hunterNewsAt(b); ok {
		t.Fatal("second port heard nothing yet")
	}
	gs.exchangeSightings([]npc.PortCall{{Ship: second.GetID(), Port: b}})
	late, _ := gs.hunterNewsAt(b)
	h.SetPos(common.Coordinates{X: spot.X + 9, Y: spot.Y})
	if again, _ := gs.hunterNewsAt(b); late.Tick != then+50 || !reflect.DeepEqual(again, late) {
		t.Fatalf("second port heard %+v then %+v", late, again)
	}
	// An older account arriving later doesn't replace a newer one.
	gs.exchangeSightings([]npc.PortCall{{Ship: first.GetID(), Port: b}})
	if got, _ := gs.hunterNewsAt(b); got.ID != late.ID {
		t.Fatalf("older news won: %+v", got)
	}
	for i := range gs.npcs.GetList() {
		gs.npcs.GetList()[i].SetPos(berths[i])
	}
	loaded := reloadScene(t, gs)
	got, _ := loaded.hunterNewsAt(a)
	want, _ := gs.hunterNewsAt(a)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("news changed on reload")
	}
	gs.recallHunter()
	if _, ok := gs.hunterNewsAt(a); ok {
		t.Fatal("news of a hunt you know is over")
	}
}

func TestQuietYearsClearCharges(t *testing.T) {
	gs, p := wantedAtSea(t, 45)
	year := economy.MonthsPerYear * economy.TicksPerMonth
	at := func(tick int) (int, int) {
		gs.clock = economy.ClockAt(tick)
		gs.forgiveCharges()
		return gs.standing("English").Infamy, gs.offices.Charges[p.GetID()][2]
	}
	for _, c := range []struct{ tick, left int }{{year - 1, 45}, {year + 1, 35}, {2 * year, 35}, {2*year + 1, 25}} {
		if a, b := at(c.tick); a != c.left || b != c.left || gs.notoriety != c.left {
			t.Fatalf("tick %d: %d and %d, want %d", c.tick, a, b, c.left)
		}
	}
	// A career from before hunters has no dates, so it starts counting now.
	gs.hunt.Quiet = nil
	if a, _ := at(9 * year); a != 25 {
		t.Fatal("an old career forgave itself at once")
	}
	if a, _ := at(10 * year); a != 15 {
		t.Fatalf("%d left", a)
	}
}

func TestOldSaveHasNoHunter(t *testing.T) {
	gs := voyageAtSea(t, 42)
	s := gs.snapshot()
	if s.Hunt != nil {
		t.Fatal("an ordinary career records a hunt")
	}
	outlaw(gs, "English", 80)
	s = gs.snapshot()
	s.Hunt = nil
	if old, err := s.restore(gs.logger); err != nil || !old.wanted() {
		t.Fatal(err)
	}
	hunterAt(gs, clearOfLand(gs, rand.New(rand.NewPCG(1, 1)), 10), ship.Brig)
	for name, spoil := range map[string]func(*savedHunter){
		"mode": func(h *savedHunter) { h.Mode = "" }, "hull": func(h *savedHunter) { h.Hull = ship.Sloop }, "port": func(h *savedHunter) { h.Post = "x" },
		"place": func(h *savedHunter) { h.Nav.Position = gs.player.GetPos() }, "patience": func(h *savedHunter) { h.Chased = 999 }, "foe": func(h *savedHunter) { h.Foe = "7" },
	} {
		s := gs.snapshot()
		spoil(s.Hunt.Ship)
		if _, err := s.restore(gs.logger); err == nil {
			t.Errorf("accepted a bad %s", name)
		}
	}
}

func TestWarrantsFitThePage(t *testing.T) {
	gs := heldByHunter(t, ship.Frigate)
	gs.banked = 4000
	for i, f := range common.Flags {
		if rivalFlag(f.Name) == "" {
			continue
		}
		for _, name := range hunterNames[i] {
			gs.hunter.flag, gs.hunter.label = f.Name, name
			gs.scene.Battle.Flag = f.Name
			fitsSpeaker(t, gs)
		}
	}
	for _, msg := range []string{"The Belle Justice, a French navy frigate, is hunting you · Steer NW or SW to lose her · Space to resume", "The Perseverancia has lost sight of you · She’ll search along your last heading, so change course"} {
		if w := gfx.TextWidthFace(msg, gfx.FaceHeading()); w > overlayRegion().Dx() {
			t.Errorf("%d wide: %s", w, msg)
		}
	}
	for _, f := range common.Flags[1:] {
		outlaw(gs, f.Name, 75)
	}
	gs.dockTown = portOf(gs, "Pirate")
	warned := len(gs.standingRows())
	relations := gs.relations
	gs.relations = standings{}
	if free := len(gs.standingRows()); warned != free {
		t.Errorf("a warrant takes %d rows of a full ledger", warned-free)
	}
	gs.relations = relations
	for _, r := range gs.standingRows() {
		if w := gfx.TextWidthFace(r.text, gfx.FaceStory()); w > 975 {
			t.Errorf("%d wide in the ledger: %s", w, r.text)
		}
	}
	gs.dockTown = nil
	// The helm card shows two lines of this width.
	for f := range common.FacingNW + 1 {
		for i := range 4 {
			gs.wind.Facing, gs.hunter.Hull, gs.hunter.Blind, gs.hunter.Chased = f, []ship.HullID{ship.Brig, ship.Frigate}[i/2], i%2, 0
			if note := gs.hunterAdvice(); len(wrapTextPixels(note, 180, gfx.FaceSmall())) > 2 {
				t.Errorf("too long for the helm card: %s", note)
			}
		}
	}
}

// The harbour hears the course you set as you leave. She follows it, so a
// captain who turns away at sea has sent her to the wrong port.
func TestFalseCourseDeceivesTheHunter(t *testing.T) {
	gs := voyageAtSea(t, 42)
	outlaw(gs, "French", 40)
	from := gs.towns.AdjacentTown(gs.player.GetPos(), gs.world)
	var bound *town.Town
	for i, ports := 0, gs.towns.GetTowns(); i < len(ports) && bound == nil; i++ {
		if ports[i].GetID() != from.GetID() && ports[i].GetFlag() != "French" {
			bound = &ports[i]
		}
	}
	gs.sailTo(bound.GetID())
	for range 40 {
		gs.paused = false
		gs.processTick()
	}
	s, ok := gs.newestAt(gs.player.GetID(), from.GetID())
	if !ok || s.Bound != bound.GetID() {
		t.Fatalf("the quay heard %+v", s)
	}
	gs.takeHelm() // Anywhere but there.
	l, ok := gs.leadAt(from)
	if !ok || l.At != bound.GetPos() {
		t.Fatalf("she'd look at %v", l)
	}
	reloadScene(t, gs)
}

// A ship she passes may have seen you since.
func TestHunterAsksPassingShips(t *testing.T) {
	gs, _ := wantedAtSea(t, 40)
	spot := clearOfLand(gs, rand.New(rand.NewPCG(8, 8)), 16)
	h := hunterAt(gs, spot, ship.Brig)
	n := &gs.npcs.GetList()[0]
	s := gs.sightingOfYou()
	s.At, s.Carriers = common.Coordinates{X: spot.X - 12, Y: spot.Y}, map[string]bool{n.GetID(): true}
	gs.addSighting(s)
	n.SetPos(common.Coordinates{X: spot.X + flagRange + 1, Y: spot.Y})
	goal := h.Goal
	h.Lead = s.Tick
	gs.hunterAsks()
	n.SetPos(common.Coordinates{X: spot.X + flagRange, Y: spot.Y})
	gs.hunterAsks() // Nothing newer than she knew.
	if h.Goal != goal {
		t.Fatal("changed course for old news")
	}
	h.Lead = s.Tick - 1
	gs.hunterAsks()
	if h.Goal != s.At || h.Lead != s.Tick {
		t.Fatalf("sailing to %v, want %v", h.Goal, s.At)
	}
}

// A crew's news sinks with their ship, and the save must not name them.
func TestLosingAWitnessKeepsTheSave(t *testing.T) {
	gs, _ := wantedAtSea(t, 40)
	if !gs.launchPirate(0) {
		t.Fatal("no pirate")
	}
	trader, pirate := gs.npcs.GetList()[0].GetID(), gs.pirates[0].Ship.GetID()
	gs.npcs.GetByID(trader).SetPos(common.Coordinates{X: gs.player.GetPos().X + 2, Y: gs.player.GetPos().Y})
	gs.pirates[0].Ship.SetPos(common.Coordinates{X: gs.player.GetPos().X - 2, Y: gs.player.GetPos().Y})
	gs.keepWatch(true)
	for _, id := range []string{trader, pirate} {
		if !slices.ContainsFunc(gs.hunt.Sightings, func(s sighting) bool { return s.Carriers[id] }) {
			t.Fatalf("%s saw nothing: %+v", id, gs.hunt.Sightings)
		}
	}
	check := func(lost string) {
		t.Helper()
		if slices.ContainsFunc(gs.hunt.Sightings, func(s sighting) bool { return s.Carriers[lost] }) {
			t.Fatal("a lost ship still carries news")
		}
		if _, err := gs.snapshot().restore(gs.logger); err != nil {
			t.Fatal(err)
		}
	}
	gs.loseTrader(gs.npcs.GetByID(trader))
	check(trader)
	gs.pirate = gs.pirates[0]
	gs.losePirate()
	check(pirate)
}

func TestFrigateKeepsToDeepWaterGoingHome(t *testing.T) {
	gs, _ := wantedAtSea(t, 0)
	home := 0
	for i, ports := 0, gs.towns.GetTowns(); i < len(ports); i++ {
		p := &ports[i]
		f := factionIndex(p.GetFlag())
		if rivalFlag(p.GetFlag()) == "" || !hasDeepQuay(p) {
			continue
		}
		berth, ok := gs.hunterBerth(p, ship.Frigate, false)
		if !ok {
			continue
		}
		// Sail out a way first, then turn for home with the player in sight.
		gs.hunt.Sent = 1
		gs.hunter = newHunter(berth, common.Flags[f], "Resolute", hunterOrders{Hull: ship.Frigate, Post: p.GetID(), Mode: hunterSail})
		h := gs.hunter
		goal, _ := gs.nearestWater(ship.Frigate, common.Coordinates{X: gs.world.Sea().Side / 2, Y: gs.world.Sea().Side / 2})
		for range 150 {
			gs.hunterCourse(goal)
		}
		h.Mode = hunterHome
		for n := 0; n < homeLimit && gs.hunter != nil; n++ {
			gs.player.SetPos(common.Coordinates{X: h.GetPos().X, Y: h.GetPos().Y + 2})
			gs.hunterTick(true)
			if gs.hunter != nil && !gs.hullPasses(ship.Frigate, h.GetPos()) {
				t.Fatalf("aground off %s at %v", p.GetName(), h.GetPos())
			}
		}
		if p.Alongside(h.GetPos()) {
			home++
		}
	}
	if home == 0 {
		t.Fatal("no frigate reached her port")
	}
	t.Log("reached port:", home)
}

// A new hull has a new ID, and a save can't hold sightings of a lost one.
func TestShortSentenceWhileAnotherNationHunts(t *testing.T) {
	gs := heldByHunter(t, ship.Brig)
	gs.banked = 200
	outlaw(gs, "French", 75)
	readScene(gs)
	touch(t, gs, "Surrender the ship")
	readScene(gs)
	touch(t, gs, "Keep this captain")
	press(gs, "F")
	press(gs, "Enter")
	gs.seenInPort(portOf(gs, "French"))
	old := gs.player.GetID()
	finishPassage(t, gs, gs.loss.months)
	if gs.player.GetID() == old || !gs.wanted() {
		t.Fatal("she should be a new ship, still wanted by the French")
	}
	reloadScene(t, gs)
}

func TestPrizeWaitsForAHunter(t *testing.T) {
	gs, _ := wantedAtSea(t, 40)
	at := gs.player.GetPos()
	berth := common.Coordinates{X: at.X + 5, Y: at.Y}
	next, last := common.Coordinates{X: at.X + 6, Y: at.Y}, common.Coordinates{X: at.X + 7, Y: at.Y}
	p := &prizeShip{ID: gs.shipIDs.Next(), Name: "Prize", Vessel: ship.New(ship.Sloop), Order: toPort, Port: portOf(gs, "French").GetID(), Position: berth, Route: []common.Coordinates{next, last}, Progress: 1, Waited: prizeWait, Hands: 1}
	gs.prizes = append(gs.prizes, p)
	h := hunterAt(gs, next, ship.Brig)
	for range 2 * prizeWait {
		gs.sailPrize(p)
	}
	if p.Position != berth || p.Waited != prizeWait {
		t.Fatalf("sailed into the hunter: %+v", p)
	}
	gs = reloadScene(t, gs)
	p, h = gs.prizes[0], gs.hunter
	if p.Position != berth || p.Waited != prizeWait || h.GetPos() != next {
		t.Fatalf("changed on reload: %+v, hunter at %v", p, h.GetPos())
	}
	h.SetPos(common.Coordinates{X: at.X + 6, Y: at.Y + 3})
	gs.sailPrize(p)
	if p.Position != next {
		t.Fatal("she should sail on once the hunter has gone")
	}
}

func TestOnlyTheNationThatWantsYouSendsAHunter(t *testing.T) {
	gs, p := wantedAtSea(t, 45)
	outlaw(gs, "French", 45)
	toldOf(gs, p, 1)
	shut := gs.offices.Posts[p.GetID()]
	gs.changeStanding("English", -gs.standing("English").Score)
	gs.offices.Posts[p.GetID()] = shut // The news hasn't reached her.
	if !gs.portClosed(p) || !gs.wanted() {
		t.Fatal("the port should still be shut, and the French still after you")
	}
	gs.sendHunter(true)
	if gs.hunter != nil && gs.hunter.flag == "English" {
		t.Fatal("the English made peace with you")
	}
}

func TestAvoidGivesAHunterRoom(t *testing.T) {
	gs, _ := wantedAtSea(t, 40)
	at := gs.player.GetPos()
	hunterAt(gs, common.Coordinates{X: at.X + 6, Y: at.Y}, ship.Brig).Mode = hunterHome
	beside := common.Coordinates{X: at.X + 5, Y: at.Y}
	if gs.trafficBlocks(beside) {
		t.Fatal("only the hunter's own tile is blocked")
	}
	if gs.course.Order = "Avoid"; !gs.trafficBlocks(beside) {
		t.Fatal("she should be given room")
	}
}

func TestBlockadeStopsAChasedCaptain(t *testing.T) {
	gs := atBlockade(t)
	gs.duel, gs.pursuit = nil, pursuit{}
	gs.npcs.SetPatrol(nil)
	ViewType = world.ViewTypeMainMap
	p := gs.towns.GetByID(gs.siege.Port)
	var out, in common.Coordinates
	for x := range common.WorldCols {
		for y := range common.WorldRows {
			a := common.Coordinates{X: x, Y: y}
			for _, d := range common.Directions {
				b := common.AddDirection(a, d)
				if cutterRange(a, p.GetPos()) > 4 && cutterRange(b, p.GetPos()) <= 4 && gs.world.InOcean(a) && gs.world.InOcean(b) && !gs.buildOccupancy().IsOccupied(b, gs.player.GetID()) {
					out, in = a, b
				}
			}
			if out != (common.Coordinates{}) {
				break
			}
		}
	}
	gs.player.SetPos(out)
	gs.player.SetPos(in)
	h := hunterAt(gs, gs.waterNear(in, hunterID), ship.Brig) // Close enough to catch you.
	h.Mode = hunterChase
	gs.paused = false
	gs.hunterTick(true)
	gs.checkBlockade()
	if !gs.fighting() || ViewType != world.ViewTypeBattle {
		t.Fatalf("slipped through the blockade: moved %v", gs.player.MovedThisTick())
	}
	reloadBlockade(t, gs)
	if !gs.fighting() || gs.hunter == nil || gs.hunter.Mode != hunterChase {
		t.Fatal("the blockade or the chase was lost on reload")
	}
	drawThorneOff(gs, 400)
	press(gs, "Enter")
	if gs.fighting() || !gs.resting() || gs.hunter.Mode != hunterChase {
		t.Fatal("the blockade fight isn't over, or it ended the chase")
	}
	gs.spendRest()
	if gs.hunter == nil || gs.hunter.Mode != hunterChase {
		t.Fatal("she lost you while you patched up beside her")
	}
}
