package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
)

func englishOffice(t *testing.T) *GameState {
	t.Helper()
	gs := powderCrossing(t)
	gs.changeStanding("English", protectorStanding-24)
	s := gs.snapshot()
	ship := &s.Traders[0]
	from := gs.towns.GetByID(ship.Origin)
	ship.News = []npc.Report{npc.Sighting(from, ship.Name, s.Tick-39*economy.TicksPerDay)}
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	return gs
}

func TestEnglishSailingOrders(t *testing.T) {
	gs := englishOffice(t)
	if path := os.Getenv("ORDERS_SAVE"); path != "" {
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	n := gs.bountyOffer()
	if n == nil {
		t.Fatal("missing posting")
	}
	from, _ := n.OriginTown()
	touch(t, gs, bountyReply)
	o, ok := gs.bountyOrders()
	if !ok || o.captain != "Ada Reed" || o.from != from.GetName() || o.to != "Needle Rock" || o.date != "21 January 1691" {
		t.Fatal(o)
	}
	if !strings.Contains(string(gs.history[len(gs.history)-1].Event), o.passage()) || !strings.Contains(gs.bountyRow().subtext, o.passage()) {
		t.Fatal("route missing from log or ledger")
	}
	for _, licensed := range []bool{false, true} {
		if licensed {
			touch(t, gs, signReply)
		}
		checkAudienceFit(t, gs)
		s := gs.audienceSpeech()
		if !strings.Contains(s.words, "alongside") || strings.Contains(s.advice, "risks infamy") == licensed {
			t.Fatal(s)
		}
		end := audienceOrigin().Y + 129 + 26*len(wrapTextPixels("“"+s.words+"”", 707, gfx.FaceStory())) + 12 + 23*len(wrapTextPixels(s.advice, 707, gfx.FaceTitle()))
		if gs.buttons[0].rect.Min.Y-end < 90 {
			t.Fatal("missing space for the route", s)
		}
	}
	press(gs, "Escape", "Escape")
	reloadBlockade(t, gs)
	press(gs, "Enter", "F")
	if again, ok := gs.bountyOrders(); !ok || again != o {
		t.Fatal("lost orders on reload", again)
	}
	touch(t, gs, interceptReply)
	if gs.dockTown != nil || gs.hailData.NpcID != gs.bounty.Ship || !gs.licensed("French") || gs.bounty.Won {
		t.Fatal("casting off should only start the named hail")
	}
	press(gs, "Down", "Enter", "Down", "Enter", "Escape")
	if !gs.bounty.Won {
		t.Fatal("could not take the advertised cargo")
	}
	press(gs, "Enter", "F")
	if _, ok := gs.bountyOrders(); ok || gs.bounty.Ship != "" || gs.hold.Gold != 60 || !gs.diplomacy.Channel.Proof {
		t.Fatal("expected one payment, retired orders and English proof")
	}
}

func TestEnglishOrdersOffshore(t *testing.T) {
	gs := englishOffice(t)
	n := &gs.npcs.GetList()[0]
	// Start a few days earlier, on the normal approach from Silver Sound.
	gs.history = gs.history[:len(gs.history)-2] // The governors' meeting and becoming an ally come later.
	gs.clock = economy.ClockAt(gs.clock.CurrentTick() - 5*economy.TicksPerDay)
	gs.progress.Fame = fame{}
	from, _ := n.OriginTown()
	to, _ := n.DestinationTown()
	pos := from.GetPos()
	for range 300 {
		next, ok := gs.npcs.PortStep(pos, &to, nil, gs.world.IsPassableByBoat)
		if !ok {
			t.Fatal("broken approach", pos)
		}
		pos = next
		if tilesApart(pos, gs.player.GetPos()) == 15 {
			break
		}
	}
	if tilesApart(pos, gs.player.GetPos()) != 15 {
		t.Fatal("missing approach")
	}
	n.SetPos(pos)
	gs.record(logEntry{Event: "Sir Horatio Pym has posted a bounty at the Port Office in Needle Rock."})
	reloadBlockade(t, gs)
	if path := os.Getenv("OFFSHORE_ORDERS_SAVE"); path != "" {
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "Enter", "F")
	touch(t, gs, signReply)
	touch(t, gs, bountyReply)
	checkAudienceFit(t, gs)
	s := gs.audienceSpeech()
	if strings.Contains(s.words, "alongside") || strings.Contains(s.advice, "ammunition") || gs.bountyInSight() != nil {
		t.Fatal("offshore ship treated as alongside", s)
	}
	gs.player.SetSail(sailing.SailFull)
	touch(t, gs, interceptReply)
	if gs.player.GetSail() != sailing.SailFurled || gs.dockTown != nil || gs.hailData.NpcID != "" || !gs.licensed("French") {
		t.Fatal("watch started a remote hail")
	}
	gs.paused = false
	for range 5 * economy.TicksPerDay {
		gs.processTick()
		if gs.bountyInSight() != nil {
			if !gs.paused || !strings.Contains(gs.activeNotice(), "Ada Reed") {
				t.Fatal("missed the lookout’s call", gs.activeNotice())
			}
			press(gs, "Enter", "F")
			b := touch(t, gs, interceptReply)
			if !strings.Contains(b.hint, "of you") || gs.hailData.NpcID != "" {
				t.Fatal("the lookout should give a bearing, not start a remote hail", b.hint)
			}
			return
		}
	}
	t.Fatal("quarry never came in sight", gs.clock.Date(), gs.bounty, gs.npcs.GetList()[0].GetPos(), gs.player.GetPos())
}

func TestEnglishOrdersRequireLocalTrust(t *testing.T) {
	gs := englishOffice(t)
	gs.changeStanding("English", -1)
	gs.decideStanding("English", 1, "another office") // Only the national score has caught up here.
	press(gs, "Enter", "F")
	if gs.portScore(gs.dockTown) != 59 || gs.standing("English").Score != 60 {
		t.Fatal("expected local standing to lag")
	}
	b := touch(t, gs, bountyReply)
	if _, ok := gs.bountyOrders(); ok || strings.Contains(b.hint, "route") || strings.Contains(string(gs.history[len(gs.history)-1].Event), "Silver Sound") {
		t.Fatal("route leaked at +59")
	}
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Enter", "Escape", "Enter")
	if gs.hold.Gold != 60 {
		t.Fatal("ordinary bounty no longer pays")
	}
}

func TestEnglishOrdersOldVoyage(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(powderTrial); err != nil {
		t.Fatal(err)
	}
	gs.changeStanding("English", 36)
	press(gs, "Enter", "F")
	touch(t, gs, bountyReply)
	o, ok := gs.bountyOrders()
	if !ok || o.date != "" || o.from == "" || o.to == "" {
		t.Fatal("invented departure date or lost route", o)
	}
	touch(t, gs, abandonReply)
	if _, ok := gs.bountyOrders(); ok {
		t.Fatal("orders survived abandonment")
	}
	touch(t, gs, bountyReply)
	gs.diplomacy.Channel.Proof = true
	press(gs, "Escape", "Escape")
	gs.paused = false
	gs.processTick()
	press(gs, "Enter", "F")
	if _, ok := gs.bountyOrders(); ok || gs.bounty.Ship != "" || !gs.diplomacy.Channel.Truce {
		t.Fatal("orders survived peace")
	}
}
