package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

// Use the blockade lane’s crossing to verify the handoff. The diplomacy
// trial begins alongside Port Indigo before the player files either account.
func witnessCrossing(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	g := atTitle(t, t.TempDir(), 9)
	if err := g.openTrial("../../docs/plan/evidence/wp-8-runner.sav"); err != nil {
		t.Fatal(err)
	}
	g.clock = economy.ClockAt(14*economy.TicksPerMonth - 6*economy.TicksPerDay)
	g.navy.Line.Month = g.month()
	g.diplomacy = diplomacy{Channel: front{Since: 1, Next: 19}, Passage: front{Since: 2, Next: 14}}
	reloadBlockade(t, g)
	return g
}

func TestMerchantWitnessCrossing(t *testing.T) {
	g := witnessCrossing(t)
	p, r := g.linePort(), g.lineRunner()
	good := g.navy.Line.Good
	before, amount := p.Market().Stock(good), r.TraderAmount()
	press(g, "Space")
	for range 24 {
		g.processTick()
		if g.lineReport == runnerLanded {
			break
		}
		if g.diplomacy.Passage.Witness.Port != "" {
			t.Fatal("statement before unloading")
		}
		if g.paused {
			if g.lineReport == brigTurns {
				press(g, "3")
			}
			press(g, "Space")
		}
	}
	f := g.diplomacy.Passage
	if !f.canTestify() || !f.canEndorse() || f.Witness.Master != r.GetName() || f.Witness.Crates != amount || f.Witness.Port != p.GetID() || f.Proof || f.Relief || p.Market().Stock(good) != before+amount {
		t.Fatal(g.heldNotice, f)
	}
	if !strings.Contains(string(g.history[len(g.history)-1].Event), "Cordelia’s statement") {
		t.Fatal("the log did not record the offer")
	}
	reloadBlockade(t, g)
	if g.diplomacy.Passage != f {
		t.Fatal("statement changed on reload")
	}
	if out := os.Getenv("WITNESS_SAVE"); out != "" {
		saveWitnessTrial(t, g, out)
	}
}

func saveWitnessTrial(t *testing.T, g *GameState, path string) {
	t.Helper()
	press(g, "1")
	for range 18 {
		press(g, "Right")
	}
	press(g, "Space")
	for range 22 {
		g.processTick()
		if g.adjacentDockTown() != nil {
			break
		}
	}
	if g.adjacentDockTown() == nil {
		t.Fatal("missed port", g.player.GetPos(), g.activeNotice())
	}
	if err := g.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
}

func witnessOffice(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	g := atTitle(t, t.TempDir(), 9)
	if err := g.openTrial("../../docs/plan/evidence/cf-4-witness.sav"); err != nil {
		t.Fatal(err)
	}
	if p := g.adjacentDockTown(); p == nil || p != g.markedPort() {
		t.Fatal("expected to start alongside Port Indigo")
	}
	press(g, "Enter")
	checkWaterfront(t, g)
	if g.dockFocus != dockPageFlags {
		t.Fatal("no port office lead")
	}
	press(g, "F")
	checkAudienceFit(t, g)
	if !strings.Contains(g.audienceSpeech().words, "Cordelia") {
		t.Fatal(g.audienceSpeech())
	}
	return g
}

func waitForWitnessTalks(t *testing.T, g *GameState) {
	t.Helper()
	press(g, "3")
	for i := 0; i < 6*economy.TicksPerDay && g.month() < 14; i++ {
		if g.paused {
			press(g, "Space")
		}
		g.processTick()
	}
	if g.month() != 14 {
		t.Fatal(g.activeNotice())
	}
}

func TestMerchantWitnessChoice(t *testing.T) {
	for _, order := range []string{"send", "sign", "both", "reverse", "decline"} {
		g := witnessOffice(t)
		press(g, "C", "B", "P")
		if g.diplomacy.Passage.Proof || g.diplomacy.Passage.Relief {
			t.Fatal("unintended choice")
		}
		switch order {
		case "send":
			touch(t, g, "Other business")
			checkAudienceFit(t, g)
			press(g, "Escape", "F")
			touch(t, g, fileStatement)
			if !strings.Contains(g.audienceSpeech().words, "Cordelia") {
				t.Fatal(g.audienceSpeech())
			}
		case "sign":
			touch(t, g, endorseSearch)
		case "reverse":
			touch(t, g, fileStatement)
			touch(t, g, endorseSearch)
		case "both":
			touch(t, g, endorseSearch)
			checkAudienceFit(t, g)
			touch(t, g, fileStatement)
		}
		checkAudienceFit(t, g)
		press(g, "Escape", "Escape")
		reloadBlockade(t, g)
		waitForWitnessTalks(t, g)
		f := g.diplomacy.Passage
		joint := order == "both" || order == "reverse"
		if f.Truce != (order != "decline") || g.truceCover("Spanish") != (order == "send" || joint) || g.truceCover("Dutch") != (order == "sign" || joint) || f.Witness.Port != "" || f.Receipt.Port != "" {
			t.Fatal(order, f)
		}
		reloadBlockade(t, g)
		press(g, "Enter", "F")
		checkAudienceFit(t, g)
		if order == "send" && !strings.Contains(g.audienceSpeech().words, "Cordelia") {
			t.Fatal(g.audienceSpeech())
		}
	}
}

func TestMerchantWitnessWrongShipment(t *testing.T) {
	g := witnessCrossing(t)
	l := &g.navy.Line
	call := npc.PortCall{Ship: l.Runner, Port: l.Port, Good: l.Good, Unloaded: 13}
	master := g.lineRunner().GetName()
	g.takeStatement(call, master)
	if g.diplomacy.Passage.Witness.Port != "" {
		t.Fatal("unassisted landing produced a statement")
	}
	l.DrewOff = true
	g.recordPortCall(call)
	if g.diplomacy.Passage.Witness.Port != "" {
		t.Fatal("incomplete leg produced a statement")
	}
	call.Good = economy.GoodRum
	g.takeStatement(call, master)
	if g.diplomacy.Passage.Witness.Port != "" {
		t.Fatal("unrelated cargo produced a statement")
	}
	call.Good = l.Good
	g.takeStatement(call, master)
	if !g.diplomacy.Passage.canTestify() {
		t.Fatal("drawing the guard away should count once the shipment lands")
	}
}

func TestMerchantWitnessSave(t *testing.T) {
	g := witnessOffice(t)
	s := g.snapshot()
	original := s.Diplomacy.Passage.Witness
	for _, bad := range []func(*blockadeAccount){
		func(a *blockadeAccount) { a.Master = "" },
		func(a *blockadeAccount) { a.Master = "\n" },
		func(a *blockadeAccount) { a.Seized = true },
		func(a *blockadeAccount) { a.Crates = 0 },
		func(a *blockadeAccount) { a.Tick = s.Tick + 1 },
	} {
		a := original
		bad(&a)
		s.Diplomacy.Passage.Witness = a
		if _, err := s.restore(g.logger); err == nil {
			t.Fatal("invalid statement survived", a)
		}
	}
}
