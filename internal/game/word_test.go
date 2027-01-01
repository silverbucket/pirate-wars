package game

import (
	"os"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

const bobbinFile = "../../docs/plan/evidence/wp-9-bobbin.sav"

// stageBobbin is the worked crossing. Red Bobbin, a friend, is bound for
// Governor Bell's port with six cloth. You are at the quay with a letter
// against France, and Bell wants that cargo.
func stageBobbin(t testing.TB) *GameState {
	t.Helper()
	if gs := stageCrossing(crossingSeed); gs != nil {
		return gs
	}
	t.Fatal("Red Bobbin never sailed for an English port")
	return nil
}

const crossingSeed = 5 // Its English port is Moon Key, as in the plan.

func stageCrossing(seed uint64) *GameState {
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.company.Officers[0].XP = 1
	for range economy.MonthsPerYear * economy.TicksPerMonth {
		gs.clock.Tick()
		gs.months.remaining = 1
		gs.resolveSailingTick()
		gs.months.remaining = 0
		n := gs.npcs.GetByID(gs.company.book.ByID(people.Bobbin).Ship)
		to, ok := n.DestinationTown()
		if gs.clock.CurrentTick() < 2*economy.TicksPerMonth || !ok || to.GetFlag() != "English" || gs.portClosed(&to) {
			continue
		}
		if d := tilesApart(n.GetPos(), to.GetPos()); d < 20 || d > 35 {
			continue
		}
		s := gs.snapshot()
		for i := range s.Traders {
			if p := &s.Traders[i]; p.Ship.ID == n.GetID() {
				p.Good, p.Amount, p.Extra, p.Parcel = economy.GoodCloth, 6, economy.Manifest{}, economy.Parcel{}
			} else if p.Flag == "French" && p.Destination == to.GetID() {
				p.Amount = min(p.Amount, 5)
			}
		}
		next, err := s.restore(gs.logger)
		if err != nil {
			continue
		}
		layAlongside(next, next.towns.GetByID(to.GetID()))
		next.changeStanding("English", 24-next.standing("English").Score)
		next.changeStanding("French", -30-next.standing("French").Score)
		next.issueLetter("English")
		b := next.company.book
		b.ByID(people.Bell).Home = to.GetID()
		friend := b.ByID(people.Bobbin)
		friend.Regard, friend.Kindness = 20, people.Memory{What: people.Escorted, Tick: next.clock.CurrentTick() - 200}
		next.paused = false
		if landsSoon(next, n.GetID()) {
			return next
		}
	}
	return nil
}

// landsSoon looks ahead on a copy. A headwind can hold a trader off the quay
// for a month.
func landsSoon(gs *GameState, id string) bool {
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		return false
	}
	trip := next.npcs.GetByID(id).Shipment()
	for range 130 {
		next.paused = false
		next.sailTraffic()
		if n := next.npcs.GetByID(id); n == nil || n.Shipment() != trip {
			return n != nil
		}
	}
	return false
}

// meetBobbin brings your ship alongside hers, as an intercept would.
func meetBobbin(t testing.TB, gs *GameState) *npc.Npc {
	t.Helper()
	n := gs.npcs.GetByID(gs.company.book.ByID(people.Bobbin).Ship)
	for _, pos := range gs.world.GetAdjacentCoords(n.GetPos()) {
		if gs.world.IsPassableByBoat(pos) {
			gs.player.SetPos(pos)
			gs.pursuit.ID = n.GetID()
			return n
		}
	}
	t.Fatal("no room beside her")
	return nil
}

func laterAtSea(t testing.TB, gs *GameState) *GameState {
	t.Helper()
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.paused = false
	ViewType = world.ViewTypeMainMap
	return next
}

func TestWorkedCrossingBothWays(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := stageBobbin(t)
	port := gs.adjacentDockTown()
	if path := os.Getenv("WP9_SAVE"); path != "" {
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	gs.openDock(port)
	gs.openDockPage(dockPageFlags)
	if n := gs.bountyOffer(); n == nil || n.GetName() != bobbinName || !gs.bellPresides() {
		t.Fatalf("Bell isn’t asking for Red Bobbin: %+v", gs.audienceSpeech())
	}
	gs.bountyAction()
	gs.closeDock()
	n := meetBobbin(t, gs)
	gs.hailShip(n)
	gs.refreshActionBar()

	// Both branches start from one voyage, before the word is given.
	crossing := gs.snapshot()
	branch := func() (*GameState, *people.Person, *people.Person) {
		next, err := crossing.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		next.paused = false
		ViewType = world.ViewTypeMainMap
		next.hailShip(next.npcs.GetByID(n.GetID()))
		next.refreshActionBar()
		return next, next.company.book.ByID(people.Bobbin), next.company.book.ByID(people.Bell)
	}

	// Give your word, then turn on them.
	gs, bobbin, bell := branch()
	touch(t, gs, "Give your word")
	if gs.bounty.Ship != "" || bell.Regard != -20 || !bobbin.Promise.Held() {
		t.Fatalf("the word cost nothing: %+v %+v", bell, bobbin)
	}
	gs = laterAtSea(t, gs)
	bobbin = gs.company.book.ByID(people.Bobbin)
	gs.hailShip(gs.npcs.GetByID(n.GetID()))
	gs.refreshActionBar()
	touch(t, gs, "Demand cargo")
	if bobbin.Regard != -20 || bobbin.Promise.Held() || gs.hailedTrader().Response() != npc.Yielded || gs.commission != "" {
		t.Fatalf("wrong price for a broken word: %+v", bobbin)
	}
	gs = laterAtSea(t, gs)
	bobbin = gs.company.book.ByID(people.Bobbin)
	gs.hailShip(gs.npcs.GetByID(n.GetID()))
	gs.refreshActionBar()
	touch(t, gs, "Take cargo")
	if bobbin.Regard != -20 || gs.hold.Cargo.Amount(economy.GoodCloth) != 3 || gs.notoriety != 0 {
		t.Fatalf("judged twice for one betrayal: %+v", bobbin)
	}
	gs.refreshActionBar()
	touch(t, gs, "Give cloth")
	if gs.hailData.Cargo != "Cloth x6" {
		t.Fatalf("the page still shows %s aboard", gs.hailData.Cargo)
	}
	if bobbin.Regard != -5 || bobbin.Betrayed() || canRepay(bobbin) || gs.hold.Cargo.Amount(economy.GoodCloth) != 0 {
		t.Fatalf("the cloth settled nothing: %+v", bobbin)
	}

	// Keep the bounty and take the cargo without a promise.
	gs, bobbin, bell = branch()
	touch(t, gs, "Demand cargo")
	touch(t, gs, "Take cargo")
	if bobbin.Regard != -5 {
		t.Fatalf("seizure left regard %d", bobbin.Regard)
	}
	gs.closeHail()
	layAlongside(gs, gs.towns.GetByID(port.GetID()))
	gs = laterAtSea(t, gs)
	bell = gs.company.book.ByID(people.Bell)
	gs.openDock(gs.adjacentDockTown())
	if bell.Regard != 15 || bell.Kindness.Who != bobbinName || gs.standing("English").Score != 34 {
		t.Fatalf("Bell has no proof: %+v, English %d", bell, gs.standing("English").Score)
	}
	gs.openDockPage(dockPageFlags)
	if s := gs.audienceSpeech(); !gs.bellPresides() || !strings.HasPrefix(s.words, bobbinName) {
		t.Fatalf("Bell never read the name: %+v", s)
	}
	gs.refreshActionBar()
	touch(t, gs, "Turn to Pym")
	gs.openDockPage(dockPageMenu)
	gs.openDockPage(dockPageFlags)
	if gs.receipt.open {
		t.Fatal("Bell read the same receipt twice")
	}
	gs.closeDock()

	// Give your word and keep it.
	gs, bobbin, _ = branch()
	touch(t, gs, "Give your word")
	gs.closeHail()
	gs.setPirates()
	for i := 0; bobbin.Promise.Held() && i < 600; i++ {
		if i == 20 {
			gs = laterAtSea(t, gs)
			bobbin = gs.company.book.ByID(people.Bobbin)
		}
		gs.paused = false
		gs.player.SetPos(gs.npcs.GetByID(n.GetID()).GetPos()) // In their wake.
		gs.sailTraffic()
	}
	if bobbin.Regard != 40 || bobbin.Kindness.What != people.Escorted {
		t.Fatalf("a kept word earned %d", bobbin.Regard)
	}
}

// sailTraffic moves the calendar, the wind and the traders without your ship.
func (gs *GameState) sailTraffic() {
	gs.clock.Tick()
	gs.wind.Tick()
	gs.npcs.ClearMovedFlags()
	gs.npcs.Decide(npc.Contact{}, npc.Engagement{})
	gs.npcs.ResolveMovements(gs.sailingCfg, gs.economyCfg, gs.wind, gs.world, gs.towns, gs.buildOccupancy(), npc.Engagement{}, gs.news, gs.clock.CurrentTick())
	gs.promiseTick()
}

func TestMissedEscortAndLostShip(t *testing.T) {
	gs := stageBobbin(t)
	p := gs.company.book.ByID(people.Bobbin)
	n := gs.npcs.GetByID(p.Ship)
	to, _ := n.DestinationTown()
	word := people.Promise{Ship: n.GetID(), Shipment: n.Shipment(), Port: to.GetID(), Made: gs.clock.CurrentTick() + 1}
	p.Promise = word
	gs.player.SetPos(common.Coordinates{}) // Far from both.
	// Keep what the crew calls out instead of showing it.
	var heard []string
	gs.collectStops = true
	hear := func() {
		heard = append(heard, gs.pendingStop.Text)
		gs.pendingStop = Stop{}
	}
	for i := 0; p.Promise.Held() && i < 900; i++ {
		gs.sailTraffic()
		hear()
	}
	if p.Regard != 10 || p.Injury.What != people.MissedEscort || p.Betrayed() {
		t.Fatalf("missing the escort: %+v", p)
	}
	if !strings.Contains(strings.Join(heard, "\n"), "without you. You gave your word.") {
		t.Fatalf("nobody warned you: %q", heard)
	}

	// Fall behind after keeping company and the crew says so once.
	heard = nil
	word.Shipment, word.Made, word.Beside = n.Shipment(), gs.clock.CurrentTick(), gs.clock.CurrentTick()
	p.Promise = word
	for range 2 {
		gs.promiseTick()
		hear()
	}
	if !strings.Contains(heard[0], "Stay within 8 tiles to keep your word.") || strings.Contains(heard[1], "Stay within") {
		t.Fatalf("nobody said you fell behind: %q", heard)
	}
	gs.collectStops = false

	// Somebody else sinks the ship. Nobody blames you, and they wait a year.
	word.Shipment = n.Shipment()
	word.Made = gs.clock.CurrentTick() + 1
	p.Promise = word
	gs.npcs.Remove(n.GetID())
	gs.principalTick()
	if p.Regard != 10 || p.Promise.Held() || p.Ship != "" || p.Due != gs.clock.CurrentTick()+1+ashoreTime {
		t.Fatalf("lost ship: %+v", p)
	}
	gs = laterAtSea(t, gs)
	p = gs.company.book.ByID(people.Bobbin)
	gs.clock = economy.ClockAt(p.Due - 1)
	gs.principalTick()
	named := 0
	for _, n := range gs.npcs.GetList() {
		if n.GetName() == bobbinName {
			named++
		}
	}
	if p.Ship == "" || named != 1 || p.Regard != 10 {
		t.Fatalf("%d ships under one captain: %+v", named, p)
	}
}

func TestOldCareerMeetsThePrincipals(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 7)
	s := gs.snapshot()
	s.People = &people.Book{} // As a career saved before they joined.
	for i := range s.Traders {
		s.Traders[i].Byname = ""
	}
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	b := next.company.book
	if p := b.ByID(people.Bobbin); b.ByID(people.Bell) == nil || p == nil || next.npcs.GetByID(p.Ship).GetName() != bobbinName {
		t.Fatal("nobody to meet")
	}
	if again := laterAtSea(t, next); len(again.company.book.People) != len(b.People) {
		t.Fatal("met them twice")
	}
}

func TestCapturedFormerOfficerIsNeverCopied(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	h := gs.recruits[0]
	gs.company.enlist(&h).Regard = 20
	gs.company.Former = formerCaptain{Hero: h, Due: gs.clock.CurrentTick() + 1}
	gs.clock.Tick()
	gs.formerTick()
	f := &gs.company.Former
	n := gs.npcs.GetByID(f.Ship)
	if n == nil || gs.company.who(&h).Ship != f.Ship {
		t.Fatal("no command")
	}
	n.AnswerShip(true)
	if gs.takeTrader(n) == nil {
		t.Fatal("capture failed: " + gs.takeReason())
	}
	if f.Ship != "" || gs.company.who(&h).Regard >= 20 || gs.canHire(h) {
		t.Fatalf("captured officer: %+v %+v", f, gs.company.who(&h))
	}
	gs = laterAtSea(t, gs)
	f = &gs.company.Former
	gs.clock = economy.ClockAt(f.Due)
	gs.formerTick()
	named := 0
	for _, n := range gs.npcs.GetList() {
		if n.GetName() == h.Name {
			named++
		}
	}
	if named != 1 || f.Ship == "" || f.Ship == gs.company.book.ByID(people.Bobbin).Ship {
		t.Fatalf("%d captains called %s", named, h.Name)
	}
}

func TestTakingAPromisedShipStillSaves(t *testing.T) {
	gs := stageBobbin(t)
	n := meetBobbin(t, gs)
	gs.hailShip(n)
	gs.refreshActionBar()
	touch(t, gs, "Give your word")
	if gs.pursuit.ID != n.GetID() {
		t.Fatal("the crew isn’t following")
	}
	n = gs.npcs.GetByID(n.GetID())
	gs.breakWord(n.GetID())
	n.AnswerShip(true)
	if gs.takeTrader(n) == nil {
		t.Fatal("capture failed: " + gs.takeReason())
	}
	if gs.pursuit.ID != "" {
		t.Fatal("still following a prize")
	}
	laterAtSea(t, gs) // Fails if the save won't load.
}

func TestBellMeetsAStranger(t *testing.T) {
	gs := stageBobbin(t)
	gs.company.book.ByID(people.Bobbin).Regard = 0
	gs.openDock(gs.adjacentDockTown())
	gs.openDockPage(dockPageFlags)
	if s := gs.audienceSpeech(); !gs.bellPresides() || !strings.Contains(s.advice, "It costs 25 regard.") {
		t.Fatalf("Bell sent nobody: %+v", s)
	}
}

func TestTavernPassesOnTheFreshestFriend(t *testing.T) {
	gs := stageBobbin(t)
	gs.openDock(gs.adjacentDockTown())
	here := gs.dockTown.GetID()
	b := gs.company.book
	b.Leave(b.ByID(people.Bobbin))
	// Every ship whose last departure this port could have heard of.
	var ships []npc.Npc
	for _, n := range gs.npcs.GetList() {
		from, ok := n.OriginTown()
		to, bound := n.DestinationTown()
		if tick, dated := gs.departed(&n); ok && bound && dated && to.GetID() != here && (from.GetID() == here || gs.news[here][from.GetID()].Tick >= tick) {
			ships = append(ships, n)
		}
	}
	slices.SortFunc(ships, func(a, c npc.Npc) int {
		x, _ := gs.departed(&a)
		y, _ := gs.departed(&c)
		return x - y
	})
	if len(ships) < 2 {
		t.Fatal("no two departures to compare")
	}
	old, fresh := ships[0], ships[len(ships)-1]
	x, _ := gs.departed(&old)
	if y, _ := gs.departed(&fresh); x == y {
		t.Fatal("both sailed together")
	}
	h := gs.recruits[0]
	officer := gs.company.enlist(&h)
	bobbin := b.ByID(people.Bobbin)
	officer.Regard, bobbin.Regard = people.FriendAt, people.FriendAt
	for _, c := range []struct {
		officer, bobbin npc.Npc
		want            string
	}{{old, fresh, bobbin.Name}, {fresh, old, officer.Name}} {
		b.Command(officer, c.officer.GetID())
		b.Command(bobbin, c.bobbin.GetID())
		if g, ok := gs.friendNews(); !ok || !strings.HasSuffix(g.intro, c.want) {
			t.Fatalf("heard %q, want word of %s", g.intro, c.want)
		}
	}
	// A friend's word comes before a stranger's request, however old.
	bobbin.Regard = 0
	b.Command(officer, old.GetID())
	b.Command(bobbin, fresh.GetID())
	if g, _ := gs.friendNews(); !strings.HasSuffix(g.intro, officer.Name) {
		t.Fatalf("heard %q before a friend", g.intro)
	}
}
