package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func TestStandingBoundaries(t *testing.T) {
	gs := postCrossing(t)
	p := gs.adjacentDockTown()
	flag := p.GetFlag()
	for _, tc := range []struct {
		score int
		label string
	}{{-49, "Wary"}, {-50, "Hostile"}, {59, "Friendly"}, {60, "Ally"}, {1000, "Ally"}, {-1000, "Hostile"}} {
		gs.changeStanding(flag, tc.score-gs.standing(flag).Score)
		if gs.portClosed(p) != (tc.score <= -50) || !strings.Contains(gs.portStatus(p), tc.label) || gs.portScore(p) != max(-100, min(100, tc.score)) {
			t.Fatal(gs.portStatus(p))
		}
	}
	gs.clock = economy.ClockAt(12 * economy.TicksPerMonth)
	if gs.tryOpenDock() {
		t.Fatal("waiting opened a hostile port")
	}
	ViewType = world.ViewTypeMainMap
	press(gs, "P", "G")
	if !gs.tryOpenDock() || gs.portScore(p) != -30 {
		t.Fatal("could not settle")
	}
}

func TestStandingByWitness(t *testing.T) {
	gs := postCrossing(t)
	var ports []string
	for _, p := range gs.towns.GetTowns() {
		if p.GetFlag() == "French" {
			ports = append(ports, p.GetID())
		}
	}
	if len(ports) < 2 {
		t.Fatal("need two French posts")
	}
	gs.changeStanding("French", -38)
	press(gs, "H", "D", "D", "Escape")
	if gs.notoriety != 0 || gs.standing("French").Score != -38 || len(gs.mail.Reports) != 1 {
		t.Fatal("demand announced at sea")
	}
	id := gs.mail.Reports[0].Victim
	deliver := func(port string) { gs.exchangeMail([]npc.PortCall{{Ship: id, Port: port}}) }
	deliver(gs.adjacentDockTown().GetID())
	if gs.notoriety != 10 || gs.standing("French").Score != -38 {
		t.Fatal("foreign port changed standing")
	}
	deliver(ports[0])
	if !gs.portClosed(gs.towns.GetByID(ports[0])) || gs.portClosed(gs.towns.GetByID(ports[1])) {
		t.Fatal("remote post learned early")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = next
	deliver(ports[1])
	deliver(ports[0])
	if gs.portScore(gs.towns.GetByID(ports[1])) != -50 || gs.notoriety != 10 {
		t.Fatal("verdict lost or charged twice")
	}
	gs.settleAmnesty("French")
	deliver(ports[1])
	if gs.notoriety != 0 || gs.portClosed(gs.towns.GetByID(ports[1])) {
		t.Fatal("post ignored clearance")
	}
}

func TestNeutralPortRelaysVerdict(t *testing.T) {
	gs := pirateReach(t)
	ports := gs.towns.GetTowns()
	var french []string
	hub := ""
	for _, p := range ports {
		if p.GetFlag() == "French" {
			french = append(french, p.GetID())
		} else {
			hub = p.GetID()
		}
	}
	if len(french) < 2 {
		t.Fatal("fixture needs two posts")
	}
	gs.decideStanding("French", -50, french[0])
	a, b := gs.npcs.GetList()[0].GetID(), gs.npcs.GetList()[1].GetID()
	gs.exchangeMail([]npc.PortCall{{Ship: a, Port: french[0]}})
	gs.exchangeMail([]npc.PortCall{{Ship: b, Port: hub}, {Ship: a, Port: hub}})
	gs.exchangeMail([]npc.PortCall{{Ship: b, Port: french[1]}})
	if gs.portClosed(gs.towns.GetByID(hub)) || !gs.portClosed(gs.towns.GetByID(french[1])) {
		t.Fatal("neutral port failed to relay verdict")
	}
}

func TestAnnualCreditAndCeiling(t *testing.T) {
	gs := postCrossing(t)
	p := gs.adjacentDockTown()
	d := Deed{Kind: deliveredLetter, Flag: p.GetFlag(), Port: p.GetID()}
	gs.creditDelivery(d)
	gs.clock = economy.ClockAt(economy.TicksPerMonth)
	gs.creditDelivery(d)
	if gs.portScore(p) != 4 {
		t.Fatal("repeat route earned standing")
	}
	gs.changeStanding(d.Flag, 19)
	gs.clock = economy.ClockAt(economy.TicksPerMonth * 12)
	gs.creditDelivery(d)
	if gs.portScore(p) != 24 {
		t.Fatal("mail exceeded cap")
	}
}

func TestPetitionUnderSail(t *testing.T) {
	gs := postCrossing(t)
	gs.company.Officers[0].XP = 1
	gs.hold.Gold = 0
	start := gs.adjacentDockTown()
	flag := start.GetFlag()
	gs.changeStanding(flag, -100)
	press(gs, "P", "A", "N")
	goal := gs.petition.Destination
	for range 1500 {
		if p := gs.petitionPort(); p != nil && p.GetID() == goal {
			break
		}
		if gs.paused {
			press(gs, "Space")
		}
		gs.processTick()
	}
	press(gs, "P", "D")
	if gs.petition.Flag != "" || gs.standing(flag).Score != -30 {
		t.Fatalf("failed to sail to %s, tick %d, %v, %v", goal, gs.clock.CurrentTick(), ViewType, gs.activeNotice())
	}
}

func TestLongCareerOfGrudgesAndReleases(t *testing.T) {
	gs := postCrossing(t)
	n := &gs.npcs.GetList()[0]
	for year := 0; year < 40; year++ {
		gs.clock = economy.ClockAt(year * economy.MonthsPerYear * economy.TicksPerMonth)
		if year < 20 {
			gs.rememberSeizure(n)
		} else {
			gs.rememberRelease(n)
			gs.rememberRelease(n)
		}
		want := max(-100, -25*(year+1))
		if year >= 20 {
			want = -100 + 10*(year-19)
		}
		if got := gs.relationWith(n).Score; got != want || len(gs.regard) != 1 {
			t.Fatalf("year %d regard %d want %d", year, got, want)
		}
	}
}

func TestCustomsOnlyWhereFiled(t *testing.T) {
	gs := postCrossing(t)
	p := gs.adjacentDockTown()
	gs.addInfamy("French", 20)
	gs.checkCustomsPost()
	if gs.cutter != nil {
		t.Fatal("uninformed post launched customs")
	}
	gs.knownCharge(p.GetID(), "French", 20)
	gs.checkCustomsPost()
	if gs.cutter == nil {
		t.Fatal("missing dispatch")
	}
	gs.cutter = nil
	gs.checkCustomsPost()
	if gs.cutter != nil {
		t.Fatal("repeated dispatch")
	}
}

func TestEarlierCareerKeepsPaidPenalties(t *testing.T) {
	gs := postCrossing(t)
	press(gs, "H", "D", "D", "Escape")
	s := gs.snapshot()
	i := factionIndex("French")
	s.Relations[i].Score = -2
	s.Notoriety = 1
	s.migrateStanding()
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range next.towns.GetTowns() {
		if p.GetFlag() == "French" {
			next.exchangeMail([]npc.PortCall{{Ship: next.mail.Reports[0].Victim, Port: p.GetID()}})
			if next.notoriety != 1 || next.portScore(&p) != -50 || next.mail.Reports[0].Received == 0 {
				t.Fatal("legacy mail lost or charged again")
			}
			return
		}
	}
	t.Fatal("no French port")
}
