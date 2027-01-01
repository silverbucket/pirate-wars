package game

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// leaguePorts lists the pirate harbours, nearest first.
func (gs *GameState) leaguePorts() []*town.Town {
	var out []*town.Town
	ports := gs.towns.GetTowns()
	for i := range ports {
		if ports[i].GetFlag() == "Pirate" {
			out = append(out, &ports[i])
		}
	}
	slices.SortFunc(out, func(a, b *town.Town) int {
		return buoyDistance(a, gs.player.GetPos()) - buoyDistance(b, gs.player.GetPos())
	})
	return out
}

// hearOfHunter has a trader see the hunter some days ago, off a quay, and bring
// the news in.
func (gs *GameState) hearOfHunter(port *town.Town, days int, off common.Coordinates) hunterSighting {
	at := common.AddDirection(port.GetPos(), off)
	if gs.hunter == nil {
		outlaw(gs, "English", brigCharges)
		spot, _ := gs.nearestWater(ship.Brig, at)
		hunterAt(gs, spot, ship.Brig)
	}
	carrier := gs.npcs.GetList()[gs.hunt.Seen].GetID()
	gs.addSighting(sighting{Ship: hunterID, Hunt: gs.hunt.Sent, Name: gs.hunter.label, Flag: gs.hunter.flag, Hull: gs.hunter.Hull, At: at, Heading: common.FacingN,
		Tick: max(0, gs.clock.CurrentTick()-days*economy.TicksPerDay), Carriers: map[string]bool{carrier: true}})
	gs.exchangeSightings([]npc.PortCall{{Ship: carrier, Port: port.GetID()}})
	w, _ := gs.hunterNewsAt(port.GetID())
	return w
}

// leagueOffice puts a captain with this standing in a league Port Office.
func leagueOffice(t *testing.T, score int) (*GameState, []*town.Town) {
	t.Helper()
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.guided = false
	gs.clock = economy.ClockAt(20 * economy.TicksPerDay)
	gs.changeStanding("Pirate", score-gs.standing("Pirate").Score)
	ports := gs.leaguePorts()
	if len(ports) < 2 {
		t.Fatal("expected two league ports")
	}
	return gs, ports
}

func visitLeague(gs *GameState, port *town.Town) {
	if gs.dockTown != nil {
		gs.closeDock()
	}
	ViewType = world.ViewTypeMainMap
	gs.enterDock(port)
	gs.refreshActionBar()
	press(gs, "F")
	gs.refreshActionBar()
}

func TestOnlyLeagueAlliesHearOfTheHunter(t *testing.T) {
	for _, score := range []int{59, 60} {
		gs, ports := leagueOffice(t, score)
		gs.hearOfHunter(ports[0], 9, common.Coordinates{X: 6, Y: 4})
		visitLeague(gs, ports[0])
		checkAudienceFit(t, gs)
		s := gs.audienceSpeech()
		heard := strings.Contains(s.words, "Resolute")
		if heard != (score == 60) || slices.ContainsFunc(gs.buttons, func(b button) bool { return b.label == markSighting }) != heard {
			t.Fatalf("standing %d: %+v", score, s)
		}
		if heard && (!strings.Contains(s.words, "9 days ago") || !strings.Contains(s.words, "heading north")) {
			t.Fatal("the warning needs a date and heading", s.words)
		}
		if !heard && (strings.Contains(gs.townSigns(), "Resolute") || !strings.Contains(s.advice, "+60")) {
			t.Fatal("below +60, say what earns the warning and nothing else", s)
		}
	}
	gs, ports := leagueOffice(t, 100)
	gs.hearOfHunter(ports[0], 9, common.Coordinates{X: 6, Y: 4})
	gs.changeStanding("English", 100)
	visitLeague(gs, findPort(t, gs, "an English flag", func(p *town.Town) bool { return p.GetFlag() == "English" }))
	if gs.hunterVisit() {
		t.Fatal("only the league passes on this news")
	}
}

func (gs *GameState) townSigns() string {
	var b strings.Builder
	for _, s := range gs.townStops().stops {
		b.WriteString(s.title + s.story + s.detail)
	}
	return b.String()
}

func TestEachLeaguePortTellsOnlyWhatItHasHeard(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	older := gs.hearOfHunter(ports[0], 9, common.Coordinates{X: 6, Y: 4})
	newer := gs.hearOfHunter(ports[1], 2, common.Coordinates{X: -5, Y: 7})
	visitLeague(gs, ports[0])
	if s := gs.audienceSpeech(); !strings.Contains(s.words, "9 days ago") {
		t.Fatal(s.words)
	}
	touch(t, gs, markSighting)
	if gs.hunterMark == nil || gs.hunterMark.ID != older.ID {
		t.Fatal("not marked", gs.hunterMark)
	}
	visitLeague(gs, ports[1])
	checkAudienceFit(t, gs)
	if s := gs.audienceSpeech(); !strings.Contains(s.words, "2 days ago") || !strings.Contains(gs.buttons[0].hint, "replaces your older mark") {
		t.Fatal(s.words, gs.buttons[0].hint)
	}
	touch(t, gs, markSighting)
	if gs.hunterMark.ID != newer.ID {
		t.Fatal("newer word should replace the mark")
	}
	// Going back must not undo that.
	visitLeague(gs, ports[0])
	if gs.buttons[0].enabled || !strings.Contains(gs.buttons[0].displayLabel, "newer") {
		t.Fatal("old news replaced the newer mark", gs.buttons[0])
	}
	gs.markHunter()
	if gs.hunterMark.ID != newer.ID {
		t.Fatal("old news replaced the newer mark")
	}
}

func TestLeaguePortSaysWhenThereIsNoNews(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.hearOfHunter(ports[1], 2, common.Coordinates{X: -5, Y: 7})
	visitLeague(gs, ports[0])
	checkAudienceFit(t, gs)
	if s := gs.audienceSpeech(); s.title != "No word of a hunter" || strings.Contains(s.words+s.advice+gs.townSigns(), "Resolute") || gs.hunterVisit() {
		t.Fatal("should say there is no news here, and not hint at any", s)
	}
}

func TestHunterMarkStaysWhereSheWasSeen(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	w := gs.hearOfHunter(ports[0], 9, common.Coordinates{X: 6, Y: 4})
	visitLeague(gs, ports[0])
	touch(t, gs, markSighting)
	gs.hearOfHunter(ports[0], 0, common.Coordinates{X: -20, Y: 20}) // She has sailed on.
	if gs.hunterMark.At != w.At || gs.hunterMark.Tick != w.Tick {
		t.Fatal("the mark followed her", gs.hunterMark)
	}
	mark := *gs.hunterMark
	spot, ok := gs.nearestWater(ship.Brig, common.AddDirection(w.At, common.Coordinates{X: 9}))
	if !ok || spot == w.At {
		t.Fatal("nowhere for her to sail")
	}
	gs.hunter.SetPos(spot)
	if gs.hunterMark.At != mark.At {
		t.Fatal("the mark followed the ship", gs.hunterMark)
	}
	gs.closeDock()
	next := reloaded(t, gs)
	if next.hunterMark == nil || next.hunterMark.At != mark.At || next.hunterMark.Tick != mark.Tick || next.hunterMark.Name != mark.Name {
		t.Fatal("reloading changed the mark", next.hunterMark)
	}
	ViewType = world.ViewTypeMiniMap
	press(next, "C")
	if next.hunterMark != nil {
		t.Fatal("Clear chart should lift the mark")
	}
	s := gs.snapshot()
	s.HunterMark = nil
	if old, err := s.restore(gs.logger); err != nil || old.hunterMark != nil {
		t.Fatal("a save without a mark should load", err)
	}
	for what, spoil := range map[string]func(*hunterSighting){
		"a sighting from the future": func(w *hunterSighting) { w.Tick = gs.clock.CurrentTick() + 1 },
		"a hunter never sent":        func(w *hunterSighting) { w.Hunt = gs.hunt.Sent + 1 },
		"no nation":                  func(w *hunterSighting) { w.Flag = "" },
		"a hull hunters don't use":   func(w *hunterSighting) { w.Hull = ship.Sloop },
	} {
		bad := mark
		spoil(&bad)
		s.HunterMark = &bad
		if _, err := s.restore(gs.logger); err == nil {
			t.Error("accepted", what)
		}
	}
}

func TestOldHunterNewsSaysSo(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.clock = economy.ClockAt(4 * economy.TicksPerMonth)
	gs.hearOfHunter(ports[0], 65, common.Coordinates{X: 60, Y: -50})
	visitLeague(gs, ports[0])
	checkAudienceFit(t, gs)
	if s := gs.audienceSpeech(); !strings.Contains(s.words, "2 months ago") || !strings.Contains(s.words, "old news") {
		t.Fatal(s.words)
	}
}

// Once you know she has been called off, neither the port nor the chart warns
// of her.
func TestHunterMarkLiftsWhenTheHuntEnds(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.hearOfHunter(ports[0], 9, common.Coordinates{X: 6, Y: 4})
	visitLeague(gs, ports[0])
	touch(t, gs, markSighting)
	gs.recallHunter("English")
	if gs.hunterMark != nil || gs.hunterVisit() {
		t.Fatal("still warning of a hunt that is over", gs.hunterMark)
	}
}

// She may give up where nobody can tell. The port goes on warning you until you
// meet her on the way home, close enough to read her name.
func TestSeeingTheHunterGoHomeEndsTheWarning(t *testing.T) {
	for _, d := range []int{flagRange, flagRange + 1} {
		gs, ports := leagueOffice(t, 60)
		gs.hearOfHunter(ports[0], 9, common.Coordinates{X: -14, Y: 16})
		visitLeague(gs, ports[0])
		touch(t, gs, markSighting)
		gs.closeDock()
		gs.standDown("")
		if gs.hunterMark == nil {
			t.Fatal("the mark gave away that she has quit")
		}
		at := clearOfLand(gs, rand.New(rand.NewPCG(3, 3)), 12)
		gs.player.SetPos(at)
		gs.hunter.SetPos(common.Coordinates{X: at.X + d, Y: at.Y})
		gs.hunterTick(true)
		_, heard := gs.hunterNewsAt(ports[0].GetID())
		if seen := d <= flagRange; heard == seen || (gs.hunterMark == nil) != seen {
			t.Fatalf("%d tiles away: port heard %v, mark %v", d, heard, gs.hunterMark)
		}
	}
}

func TestSecondHunterReplacesTheMark(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.hearOfHunter(ports[0], 9, common.Coordinates{X: -14, Y: 16})
	visitLeague(gs, ports[0])
	touch(t, gs, markSighting)
	spot := gs.hunter.GetPos()
	gs.hunter = nil // The first went home unseen.
	hunterAt(gs, spot, ship.Frigate).label = "Constable"
	gs.hearOfHunter(ports[0], 1, common.Coordinates{X: -9, Y: 12})
	visitLeague(gs, ports[0])
	checkAudienceFit(t, gs)
	if b := gs.buttons[0]; !b.enabled || !strings.Contains(b.hint, "replaces your mark for Resolute") {
		t.Fatal(b)
	}
	touch(t, gs, markSighting)
	if m := gs.hunterMark; m.Name != "Constable" || m.Hunt != 2 {
		t.Fatal(m)
	}
}

// Another port may still be telling of the first hunter, long after you marked
// the second.
func TestOlderHunterNeverReplacesTheMark(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.hearOfHunter(ports[0], 9, common.Coordinates{X: -14, Y: 16})
	spot := gs.hunter.GetPos()
	gs.hunter = nil // The first went home unseen.
	hunterAt(gs, spot, ship.Frigate).label = "Constable"
	gs.hearOfHunter(ports[1], 1, common.Coordinates{X: -5, Y: 7})
	visitLeague(gs, ports[1])
	touch(t, gs, markSighting)
	visitLeague(gs, ports[0])
	checkAudienceFit(t, gs)
	if b := gs.buttons[0]; b.enabled || !strings.Contains(b.hint, "where Constable was") {
		t.Fatal(b)
	}
	if s := gs.portOffice(); !strings.Contains(s.detail, "already, or a newer one") {
		t.Fatal("the quay offers a mark the office refuses", s.detail)
	}
	gs.markHunter()
	if m := gs.hunterMark; m.Name != "Constable" {
		t.Fatal("an older hunter replaced the mark", m)
	}
}

// A pardon settles it, even if she gave up long ago and nobody told you. It
// says nothing of another nation's hunter.
func TestPardonEndsOnlyThatNationsWarning(t *testing.T) {
	for how, settle := range map[string]func(*GameState, string){"amnesty": (*GameState).settleAmnesty, "court": (*GameState).serveSentence} {
		for _, flag := range []string{"English", "French"} {
			for _, home := range []bool{false, true} {
				gs, ports := leagueOffice(t, 60)
				gs.hearOfHunter(ports[0], 9, common.Coordinates{X: -14, Y: 16})
				outlaw(gs, "French", brigCharges)
				visitLeague(gs, ports[0])
				touch(t, gs, markSighting)
				gs.standDown("") // She gave up unseen.
				if home {
					gs.hunter = nil
				}
				settle(gs, flag)
				if over := flag == "English"; gs.hunterVisit() == over || (gs.hunterMark == nil) != over {
					t.Errorf("%s %s, home %v: port warns %v, mark %v", flag, how, home, gs.hunterVisit(), gs.hunterMark)
				}
			}
		}
	}
}

// A quiet year can end a nation's interest in you, but nobody tells you so.
func TestQuietYearLeavesTheMark(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.hearOfHunter(ports[0], 9, common.Coordinates{X: -14, Y: 16})
	visitLeague(gs, ports[0])
	touch(t, gs, markSighting)
	gs.closeDock()
	gs.hunter = nil // She went home unseen.
	gs.relations[factionIndex("English")].Infamy = brigCharges - 10
	gs.totalInfamy()
	gs.hunterTick(true)
	if gs.wanted() || gs.hunterMark == nil {
		t.Fatal("the mark gave away that she has quit", gs.wanted())
	}
	if next := reloaded(t, gs); next.hunterMark == nil {
		t.Fatal("reloading lost the mark")
	}
}

func TestDamagedHunterSightingIsRefused(t *testing.T) {
	gs, ports := leagueOffice(t, 60)
	gs.hearOfHunter(ports[0], 9, common.Coordinates{X: -14, Y: 16})
	for what, spoil := range map[string]func(*sighting){
		"no hull":                  func(w *sighting) { w.Hull = 99 },
		"a hull hunters don't use": func(w *sighting) { w.Hull = ship.Sloop },
		"a flag without a navy":    func(w *sighting) { w.Flag = "Pirate" },
	} {
		s := gs.snapshot()
		if _, err := s.restore(gs.logger); err != nil {
			t.Fatal(err)
		}
		for i := range s.Hunt.Sightings {
			if w := &s.Hunt.Sightings[i]; w.Ship == hunterID {
				spoil(w)
			}
		}
		if _, err := s.restore(gs.logger); err == nil {
			t.Error("accepted", what)
		}
	}
}

// make play-hunter-news opens this voyage, so it must keep loading.
func TestHunterNewsVoyageOpensOnTheWarning(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/wp-7b-hunter-news.sav"); err != nil {
		t.Fatal(err)
	}
	gs.refreshActionBar()
	press(gs, "Enter")
	if gs.dockTown == nil || !gs.leagueAlly() {
		t.Fatal("expected to dock at a league port as an ally")
	}
	if _, heard := gs.hunterNews(); !heard {
		t.Fatal("the harbour master had no word of the hunter")
	}
}
