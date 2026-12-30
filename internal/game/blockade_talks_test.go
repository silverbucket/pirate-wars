package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
)

// Move the same April patrol forward one year, with three days left
// before the first talks. The search, cargo and sales use the live rules.
func beforeTalks(t *testing.T) *GameState {
	t.Helper()
	gs := atLine(t)
	gs.clock = economy.ClockAt(14*economy.TicksPerMonth - 3*economy.TicksPerDay)
	gs.navy.Line.Month = gs.month()
	gs.diplomacy = diplomacy{Channel: front{Since: 1, Next: 19}, Passage: front{Since: 2, Next: 14}}
	gs.record(logEntry{Event: "Santa Luz needs three crates of ammunition. The Dutch are searching ships before talks on 1 May."})
	reloadBlockade(t, gs)
	return gs
}

func waitForTalks(t *testing.T, gs *GameState) {
	t.Helper()
	press(gs, "3")
	if gs.paused {
		press(gs, "Space")
	}
	for range 3 * economy.TicksPerDay {
		gs.processTick()
		if gs.month() == 14 {
			return
		}
	}
	t.Fatal("talks never started", gs.activeNotice())
}

// From the paused Santa Luz trial, take the search, then sail straight
// for the quay on half sail. No control of the defending port is required.
func searchedAtSantaLuz(t *testing.T) *GameState {
	t.Helper()
	gs := beforeTalks(t)
	approachLine(gs)
	if gs.diplomacy.Passage.Receipt.Port != "" {
		t.Fatal("the threat alone produced a receipt")
	}
	press(gs, "3", "Space")
	gs.processTick()
	f := gs.diplomacy.Passage
	if !f.canEndorse() || f.Receipt.Crates != 6 || f.Receipt.side() != "Dutch" || f.Relief || f.Proof || !strings.Contains(gs.heldNotice, "Port Office") {
		t.Fatal(gs.heldNotice, f)
	}
	reloadBlockade(t, gs)
	press(gs, "2")
	if gs.paused {
		press(gs, "Space")
	}
	for i := 0; i < 16 && gs.adjacentDockTown() == nil; i++ {
		gs.processTick()
	}
	if gs.adjacentDockTown() == nil {
		t.Fatal("no harbour", gs.activeNotice())
	}
	press(gs, "Enter")
	checkWaterfront(t, gs)
	if gs.dockFocus != dockPageFlags {
		t.Fatal("no lead at the quay", gs.dockFocus)
	}
	press(gs, "F")
	checkAudienceFit(t, gs)
	checkChoiceLayout(t, gs, gs.flagsScreen())
	return gs
}

func TestBlockadeTalksTrial(t *testing.T) {
	gs := beforeTalks(t)
	if out := os.Getenv("TALKS_SAVE"); out != "" {
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
	} else if err := gs.openTrial("../../docs/plan/evidence/cf-4-talks.sav"); err != nil {
		t.Fatal(err)
	}
	approachLine(gs)
	for _, key := range []string{"", "3", "1"} {
		if key != "" {
			press(gs, key)
		}
		if !gs.underInspection(gs.markedPort()) || gs.navy.Line.Seized != 0 {
			t.Fatal("the inspection must wait for the helm")
		}
	}
	press(gs, "Space")
	for range inspectionTicks {
		gs.processTick()
	}
	if !gs.diplomacy.Passage.canEndorse() {
		t.Fatal("forced seizure has no receipt")
	}
}

func TestBlockadeTalksSearch(t *testing.T) {
	gs := searchedAtSantaLuz(t)
	press(gs, "B", "P", "D")
	if !gs.diplomacy.Passage.canEndorse() {
		t.Fatal("a stray key signed the receipt")
	}
	touch(t, gs, endorseSearch)
	checkAudienceFit(t, gs)
	f := gs.diplomacy.Passage
	if f.canEndorse() || !f.Relief || f.Proof || !f.Exhibit.Seized || !strings.Contains(gs.audienceSpeech().words, "Santa Luz") {
		t.Fatal(f, gs.audienceSpeech())
	}
	gs.signSearch()
	if f != gs.diplomacy.Passage {
		t.Fatal("signed twice")
	}
	press(gs, "Escape", "Escape")
	reloadBlockade(t, gs)
	waitForTalks(t, gs)
	if !gs.truceCover("Dutch") || gs.portProtects(gs.markedPort(), gs.player.GetID()) || gs.truceCover("English") || !strings.Contains(gs.diplomacy.Passage.settlement("Spanish"), "search") {
		t.Fatal(gs.diplomacy)
	}
	reloadBlockade(t, gs)
	advanceTreaties(gs, gs.diplomacy.Passage.Next)
	if gs.diplomacy.Passage.Exhibit.Port != "" || gs.truceCover("Dutch") {
		t.Fatal("case carried into new war")
	}
}

func TestBlockadeTalksDecline(t *testing.T) {
	gs := searchedAtSantaLuz(t)
	press(gs, "Escape", "Escape")
	m := gs.diplomacy.Passage.Next
	waitForTalks(t, gs)
	if gs.diplomacy.Passage.Receipt.Port != "" || !gs.WarState("Dutch").AtWar || gs.WarState("Dutch").Talks != m+season {
		t.Fatal("unsigned receipt affected the talks", gs.diplomacy)
	}
}

func reliefCargo(t *testing.T) *GameState {
	t.Helper()
	gs := beforeTalks(t)
	approachLine(gs)
	press(gs, "A", "Space")
	for range 4 {
		gs.processTick()
	}
	press(gs, "Enter")
	checkWaterfront(t, gs)
	if gs.dockFocus != dockPageMerchant {
		t.Fatal("no offer to land relief", gs.dockFocus)
	}
	press(gs, "M", "Down", "V", "V")
	if gs.diplomacy.Passage.Proof || gs.diplomacy.Passage.Receipt.Port != "" || gs.navy.Line.Sold != 2 {
		t.Fatal("partial sales won terms", gs.diplomacy)
	}
	return gs
}

func TestBlockadeTalksRelief(t *testing.T) {
	gs := reliefCargo(t)
	press(gs, "V")
	f := gs.diplomacy.Passage
	if !f.Proof || f.Relief || f.Exhibit.Crates != 3 || f.Exhibit.Seized || f.Exhibit.side() != "Spanish" || f.Exhibit.Tick != gs.clock.CurrentTick() {
		t.Fatal(f)
	}
	press(gs, "A", "V", "Escape", "F")
	checkAudienceFit(t, gs)
	checkChoiceLayout(t, gs, gs.flagsScreen())
	if gs.diplomacy.Passage != f || gs.standing("Spanish").Score != 12 || !strings.Contains(gs.audienceSpeech().words, "Santa Luz") {
		t.Fatal(gs.audienceSpeech(), gs.diplomacy)
	}
	press(gs, "Escape", "Escape")
	reloadBlockade(t, gs)
	waitForTalks(t, gs)
	if !gs.portProtects(gs.markedPort(), gs.player.GetID()) || gs.truceCover("Dutch") || !strings.Contains(gs.diplomacy.Passage.settlement("Dutch"), "passage") {
		t.Fatal(gs.diplomacy)
	}
}

func TestBlockadeTalksLateSale(t *testing.T) {
	gs := reliefCargo(t)
	press(gs, "Escape", "Escape")
	waitForTalks(t, gs)
	press(gs, "Enter", "M", "Down")
	gold := gs.hold.Gold
	press(gs, "V")
	if gs.hold.Gold <= gold || gs.diplomacy.Passage.Proof || gs.standing("Spanish").Score != 0 {
		t.Fatal("expired orders changed relief", gs.diplomacy, gs.hold.Gold, gold)
	}
	if !gs.WarState("Spanish").AtWar || !strings.Contains(gs.lineReceipt(), "2 of 3") {
		t.Fatal("late market sale did not explain the shortfall", gs.lineReceipt())
	}
}

func TestBlockadeTalksCount(t *testing.T) {
	for _, withdraw := range []bool{false, true} {
		gs := termsTrial(t, "sable-cove")
		gs.navy.Line.Carried = reliefLot
		press(gs, "Enter", "F", "Tab", "Enter", "V")
		if gs.navy.Line.Sold != reliefLot || gs.diplomacy.Channel.Exhibit.Port != "" {
			t.Fatal("the count is still pending")
		}
		if withdraw {
			press(gs, "B")
		}
		press(gs, "Escape", "Escape")
		reloadBlockade(t, gs)
		for range reliefWatch {
			gs.worldTick()
		}
		a := gs.diplomacy.Channel.Exhibit
		if withdraw && a.Port != "" || !withdraw && (a.Port != gs.markedPort().GetID() || a.side() != "English" || !gs.diplomacy.Channel.Proof) {
			t.Fatal("wrong case after the fort count", withdraw, gs.diplomacy)
		}
		reloadBlockade(t, gs)
	}
}

func TestBlockadeTalksValidate(t *testing.T) {
	gs := searchedAtSantaLuz(t)
	for _, alter := range []func(*blockadeAccount){
		func(a *blockadeAccount) { a.Tick = gs.clock.CurrentTick() + 1 },
		func(a *blockadeAccount) { a.Tick = 2 * economy.TicksPerMonth },
		func(a *blockadeAccount) { a.Crates = 0 },
		func(a *blockadeAccount) { a.Port = "missing" },
		func(a *blockadeAccount) { a.Good = economy.GoodCloth },
		func(a *blockadeAccount) { a.Seized = false },
	} {
		s := gs.snapshot()
		alter(&s.Diplomacy.Passage.Receipt)
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatal("restored a false receipt", s.Diplomacy.Passage.Receipt)
		}
	}
}

func TestBlockadeTalksOfficeAdvice(t *testing.T) {
	gs := searchedAtSantaLuz(t)
	s := gs.audienceSpeech()
	if !strings.Contains(s.advice, "1 May 1691") || !strings.Contains(s.advice, "unsigned") {
		t.Fatal("the captain needs a deadline and a way to decline", s.advice)
	}
	for _, b := range gs.buttons {
		if b.label == mediateReply && (!strings.Contains(b.hint, "Spanish") || !strings.Contains(b.hint, "Dutch") || strings.Contains(b.hint, "Return")) {
			t.Fatal("explain both standings without asking for a letter the captain never took", b.hint)
		}
	}
	touch(t, gs, endorseSearch)
	press(gs, "Escape", "Escape")
	waitForTalks(t, gs)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	s = gs.audienceSpeech()
	if !strings.Contains(s.words, "signed receipt") || !strings.Contains(s.advice, "Dutch port") || !strings.Contains(s.advice, "won’t come to your aid") {
		t.Fatal("the Spanish collector should explain where Dutch protection applies", s)
	}
	touch(t, gs, askWatch)
	s = gs.audienceSpeech()
	if !strings.Contains(s.words, "both ships") || !strings.Contains(s.words, "14 tiles") || !strings.Contains(s.words, "4 tiles") {
		t.Fatal("the collector should explain the patrol limits on request", s)
	}
}
