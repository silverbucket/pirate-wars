package game

import (
	"reflect"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func postCrossing(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	stageTrader(t, gs, 6)
	s := gs.snapshot()
	s.Traders[0].Name = "Ada Reed"
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	return gs
}

func TestWitnessBerth(t *testing.T) {
	gs := postCrossing(t)
	press(gs, "H", "Down", "Enter", "Escape")
	if len(gs.mail.Reports) != 1 || gs.mail.Filed != 0 || gs.history[len(gs.history)-1].Witness != "Ada Reed" {
		t.Fatal("missing witness at demand")
	}
	gs.enterDock(gs.adjacentDockTown())
	if !strings.Contains(gs.localMail(), "haven’t heard") {
		t.Fatal("port learned before berth")
	}
	gs.closeDock()
	snap := gs.snapshot()
	before := len(gs.history)
	gs.paused = false
	for range 30 {
		gs.processTick()
		if gs.mail.Filed > 0 {
			break
		}
	}
	if gs.mail.Filed != 1 || len(gs.history) != before {
		t.Fatal("no delivery or remote notice")
	}
	next, err := snap.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.paused = false
	for next.clock.CurrentTick() < gs.clock.CurrentTick() {
		next.processTick()
	}
	if !reflect.DeepEqual(next.mail, gs.mail) {
		t.Fatal("different filing after restore")
	}
	next.enterDock(next.adjacentDockTown())
	if !strings.Contains(next.localMail(), "Ada Reed") || !strings.Contains(string(next.history[len(next.history)-1].Event), "Ada Reed") {
		t.Fatal("local witness missing")
	}
	after := len(next.history)
	next.readPost()
	if len(next.history) != after {
		t.Fatal("receipt repeated")
	}
}

func TestSoleWitnessLost(t *testing.T) {
	gs := postCrossing(t)
	press(gs, "H", "Down", "Enter", "Escape")
	gs.loseTrader(&gs.npcs.GetList()[0])
	if len(gs.mail.Reports) != 0 || gs.mail.Filed != 0 {
		t.Fatal("ghost testimony")
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestWitnessRelay(t *testing.T) {
	gs := pirateReach(t)
	gs.pirate.Ship.SetPos(at(70, 30))
	ships := gs.npcs.GetList()
	for i, p := range []common.Coordinates{at(61, 30), at(62, 30), at(63, 30), at(68, 30)} {
		ships[i].SetPos(p)
	}
	gs.hailShip(&ships[0])
	gs.refreshActionBar()
	press(gs, "Down", "Enter", "Escape")
	if len(gs.mail.Reports) != 1 {
		t.Fatal("no report")
	}
	r := &gs.mail.Reports[0]
	a, b, c := ships[1].GetID(), ships[2].GetID(), ships[3].GetID()
	if r.Carriers[c] != "" || r.Carriers[a] == "" || r.Carriers[b] == "" {
		t.Fatal("wrong witnesses")
	}
	gs.loseTrader(&ships[0])
	ports := gs.towns.GetTowns()
	first, second := ports[0].GetID(), ports[1].GetID()
	gs.exchangeMail([]npc.PortCall{{Ship: c, Port: first}, {Ship: a, Port: first}, {Ship: b, Port: first}})
	if gs.mail.Filed != 1 || len(r.Receipts) != 1 || r.Carriers[c] != r.Carriers[a] {
		t.Fatal("failed simultaneous exchange")
	}
	snap := gs.snapshot()
	next, err := snap.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.exchangeMail([]npc.PortCall{{Ship: c, Port: second}, {Ship: b, Port: first}})
	if next.mail.Filed != 1 || len(next.mail.Reports[0].Receipts) != 2 || next.mail.Reports[0].receipt(second).Witness != r.Carriers[a] {
		t.Fatal("duplicate filing or lost witness on relay")
	}
	snap.Mail.Reports[0].Received = 0
	if _, err := snap.restore(gs.logger); err == nil {
		t.Fatal("accepted missing receipt")
	}
	next.clock = economy.ClockAt(mailLifetime)
	next.exchangeMail(nil)
	if len(next.mail.Reports) > 0 || next.mail.Filed != 1 {
		t.Fatal("old news or lost totals")
	}
}

func TestWitnessAtSeaAndAshore(t *testing.T) {
	gs := postCrossing(t)
	press(gs, "H", "Down", "Enter", "Escape")
	sunk := fightAway(t, gs.snapshot(), gs.mail.Reports[0].Victim, true)
	if sunk.mail.Filed != 0 || len(sunk.mail.Reports) != 0 {
		t.Fatal("sunken witness reached a post")
	}
	// Replay the same crossing without the fight. Two real exchanges should
	// carry the report from the first berth back to the trader's other port.
	gs.months.remaining = mailLifetime
	for range mailLifetime - 1 {
		gs.worldTick()
		if len(gs.mail.Reports[0].Receipts) >= 2 {
			break
		}
	}
	r := gs.mail.Reports[0]
	if len(r.Receipts) != 2 || gs.mail.Filed != 1 || r.Receipts[0].Port == r.Receipts[1].Port {
		t.Fatalf("wrong receipts %+v", r.Receipts)
	}
	t.Logf("one filing, two berths at ticks %d and %d", r.Receipts[0].Tick, r.Receipts[1].Tick)
}

func TestWitnessNeedsClearSightAndLatestPost(t *testing.T) {
	gs := pirateReach(t)
	gs.pirate.Ship.SetPos(at(70, 30))
	ships := gs.npcs.GetList()
	ships[0].SetPos(at(61, 30))
	ships[1].SetPos(at(64, 30))
	gs.world.SetPositionType(at(63, 30), common.TerrainTypeRock)
	gs.hailShip(&ships[0])
	gs.refreshActionBar()
	press(gs, "Down", "Enter", "Escape")
	r := &gs.mail.Reports[0]
	if r.Carriers[ships[1].GetID()] != "" {
		t.Fatal("identified a demand through land")
	}
	port := &gs.towns.GetTowns()[0]
	gs.exchangeMail([]npc.PortCall{{Ship: ships[0].GetID(), Port: port.GetID()}})
	ships[1].SetPos(at(60, 31))
	gs.hailShip(&ships[1])
	gs.refreshActionBar()
	press(gs, "Down", "Enter", "Escape")
	gs.enterDock(port)
	if len(gs.mail.Reports) != 2 || !strings.Contains(gs.localMail(), "haven’t heard") {
		t.Fatal("older post masked a demand still at sea")
	}
}

// Each port has a bit in a report. News that has been everywhere must still load.
func TestMailFromEveryPortSurvivesReload(t *testing.T) {
	gs := postCrossing(t)
	press(gs, "H", "Down", "Enter", "Escape")
	var carrier string
	for id := range gs.mail.Reports[0].Carriers {
		carrier = id
	}
	ports := gs.towns.GetTowns()
	for i := range ports {
		if i == len(ports)-1 { // Reload before the last port hears, then after.
			next, err := gs.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal("news lost before the last port:", err)
			}
			gs = next
		}
		gs.exchangeMail([]npc.PortCall{{Ship: carrier, Port: ports[i].GetID()}})
	}
	if got := len(gs.mail.Reports[0].Receipts); got != len(ports) {
		t.Fatalf("%d of %d ports heard", got, len(ports))
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal("news from every port did not reload:", err)
	}
}
