package game

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/people"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func renownVoyage() *GameState {
	return newVoyage(zap.NewNop().Sugar(), 42)
}

func earn(gs *GameState, kind featKind, who string) int {
	before := gs.renown()
	gs.happened(Deed{Kind: "test", Claims: []claim{{kind, who, who}}})
	return gs.renown() - before
}

// The plan's tables give these sums in section 3.4, plus the first aim's 10.
func TestRenownTablesAddUp(t *testing.T) {
	for tr := trade; tr <= hunting; tr++ {
		total := 0
		var bases []int
		for _, r := range featRules {
			if r.track != tr || r.opens > 0 {
				continue
			}
			bases = append(bases, r.base)
			for _, p := range repeats {
				total += (r.base*p + 50) / 100
			}
		}
		slices.Sort(bases)
		if !slices.Equal(bases, []int{10, 20, 25, 35}) || total != 227 {
			t.Errorf("track %d: %v pays %d", tr, bases, total)
		}
	}
	total := 0
	for _, r := range featRules {
		if r.track != friendship {
			continue
		}
		for i, p := range repeats {
			if !r.once || i == 0 {
				total += (r.base*p + 50) / 100
			}
		}
	}
	if total != 212 {
		t.Errorf("people pay %d", total)
	}
}

func TestRepeatedDeedStopsPaying(t *testing.T) {
	gs := renownVoyage()
	for i, want := range []int{10, 8, 5, 3, 0, 0} {
		if got := earn(gs, beatPirate, strconv.Itoa(i)); got != want {
			t.Fatalf("pirate %d paid %d, want %d", i+1, got, want)
		}
	}
	if earn(gs, prize, "a") != 10 || earn(gs, prize, "a") != 0 || earn(gs, quietPrize, "a") != 20 {
		t.Fatal("a person should count once for each kind")
	}
}

func TestOneEventScoresOnceAcrossReload(t *testing.T) {
	gs := renownVoyage()
	end := gs.oneEvent("battle")
	gs.happened(Deed{Kind: shipSaved, Claims: []claim{{savedCaptain, "t", "Tern"}}})
	gs.happened(Deed{Kind: pirateBeaten, Claims: []claim{{beatPirate, "p", "Crane"}, {biggerPirate, "p", "Crane"}}})
	gs.happened(Deed{Kind: shipFreed, Claims: []claim{{freedShip, "t", "Tern"}}})
	if gs.renown() != 0 {
		t.Fatal("scored before the battle settled")
	}
	end()
	// The best hunting deed and the one person saved.
	if gs.renown() != 35 || len(gs.feats()) != 2 {
		t.Fatalf("%d renown from %+v", gs.renown(), gs.feats())
	}
	for range 2 {
		loaded, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		gs.paused = false
		sailDays(gs, 1)
		if gs.renown() != 35 {
			t.Fatalf("reload changed renown to %d", gs.renown())
		}
	}
}

func TestGreatDeedsOpenOnceAndOutliveTheCaptain(t *testing.T) {
	gs := renownVoyage()
	claims := []claim{{beatNavy, "n", "Hale"}, {brokeBlockade, "p", "Coral Gate"}}
	gs.happened(Deed{Claims: claims})
	if gs.renown() != 25 {
		t.Fatalf("an unknown captain got %d", gs.renown())
	}
	for i, k := range []featKind{biggerPrize, guardedPrize, chartedWaters} {
		earn(gs, k, strconv.Itoa(i))
	}
	before := gs.renown()
	gs.happened(Deed{Claims: claims})
	if before < 100 || gs.renown() != before+60 {
		t.Fatalf("great deed took %d to %d", before, gs.renown())
	}
	gs.inheritFame()
	gs.company.Command.ID = 3
	if want := (before + 60) / 4; gs.renown() != want || len(gs.feats()) != 0 {
		t.Fatalf("heir starts at %d, want %d", gs.renown(), want)
	}
	gs.progress.Fame.Start = 120
	if earn(gs, brokeBlockade, "q") != 0 || earn(gs, beatPirate, "c") != 10 {
		t.Fatal("an heir repeats ordinary deeds and never a great one")
	}
}

func TestComebackPaysOnNextTrackDeed(t *testing.T) {
	gs := renownVoyage()
	gs.progress.Fame.Lost = true
	if earn(gs, savedCaptain, "a") != 10 || earn(gs, raisedWreck, "b") != 30 {
		t.Fatal("comeback should pay 20 with the next track deed")
	}
	gs.progress.Fame.Lost = true
	if earn(gs, raisedWreck, "c") != 8 {
		t.Fatal("comeback paid twice")
	}
}

func TestRenownStopsAtTheTop(t *testing.T) {
	gs := renownVoyage()
	gs.progress.Fame.Start = maxRenown - 4
	if earn(gs, guardedPrize, "a") != 4 || earn(gs, beatPirate, "b") != 0 || gs.title() != "Legend" {
		t.Fatal("went past the top")
	}
}

func TestTradeDeedNeedsBoughtGoods(t *testing.T) {
	gs := renownVoyage()
	port := gs.towns.GetTowns()[0].GetID()
	sell := func(units, gold int) int {
		before := gs.renown()
		gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodRum, Quantity: units, Gold: gold})
		gs.closeSale()
		return gs.renown() - before
	}
	if sell(20, 500) != 0 {
		t.Fatal("plunder made a trader's name")
	}
	hold := gs.plainHold()
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -100})
	if sell(hold/2, 60) != 0 {
		t.Fatal("half a hold counted as full")
	}
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold - hold/2, Gold: -50})
	if got := sell(hold, 120); got != 10 {
		t.Fatalf("a full hold at 20%% paid %d", got)
	}
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -100})
	if got := sell(hold, 260); got != 35 {
		t.Fatalf("one sale should score its best deed alone, got %d", got)
	}
}

func TestOlderCareerGetsCreditOnce(t *testing.T) {
	gs := renownVoyage()
	w := &gs.wrecks[0]
	w.known, w.recovered = true, true
	gs.wrecks[1].known, gs.wrecks[1].recovered = true, true
	gs.company.Profile.Background = "Merchant"
	gs.record(logEntry{Event: "Bounty paid · Anne March"})
	gs.record(logEntry{Event: "Boarded and took Silas Crane’s sloop"})
	gs.changeStanding("French", protectorStanding)
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	old, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	// Two wrecks 18, bounty 20, pirate 10, ally 25.
	if old.renown() != 73 {
		t.Fatalf("credited %d from %+v", old.renown(), old.feats())
	}
	again, err := old.snapshot().restore(gs.logger)
	if err != nil || !slices.Equal(again.feats(), old.feats()) {
		t.Fatal("credited again", err)
	}
	s.Progress = nil
	if older, err := s.restore(gs.logger); err != nil || older.renown() != 73 {
		t.Fatal("the oldest saves keep no totals", err)
	}
}

func TestSavedFameIsChecked(t *testing.T) {
	gs := renownVoyage()
	earn(gs, prize, "a")
	for name, spoil := range map[string]func(*fame){
		"unknown deed": func(f *fame) { f.Feats[0].Kind = "nonsense" },
		"too much":     func(f *fame) { f.Feats[0].Renown = 11 },
		"future":       func(f *fame) { f.Feats[0].Tick = 9999 },
		"stranger":     func(f *fame) { f.Feats[0].By = 5 },
		"inheritance":  func(f *fame) { f.Start = 151 },
	} {
		s := gs.snapshot()
		spoil(&s.Progress.Fame)
		if _, err := s.restore(gs.logger); err == nil {
			t.Error("accepted", name)
		}
	}
}

func TestTitleIsToldOnceAtTheHelm(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := renownVoyage()
	gs.paused = false
	gs.progress.Fame.Start = 100
	gs.hearTitle()
	if gs.scene.Kind != titleScene || ViewType != world.ViewTypeScene || !strings.Contains(pageText(gs.currentScenePage()), "They call you Captain now") {
		t.Fatal("no scene for the new title")
	}
	gs, err := gs.snapshot().restore(gs.logger)
	if err != nil || gs.scene.Kind != titleScene {
		t.Fatal("the scene was lost on reload", err)
	}
	readScene(gs)
	gs.paused = false
	gs.hearTitle()
	if gs.inScene() {
		t.Fatal("told twice")
	}
}

func TestBattlesMakeANameOnce(t *testing.T) {
	kinds := func(gs *GameState) string {
		var out []string
		for _, f := range gs.feats() {
			out = append(out, string(f.Kind))
		}
		return strings.Join(out, ", ")
	}
	t.Run("pirate", func(t *testing.T) {
		gs := pirateDuel(t)
		r := endResult(gs, func(_, them *rules.After) { them.Outcome = rules.Sunk })
		gs.settleBattle(r)
		gs.settleBattle(r)
		if kinds(gs) != "pirate" || gs.renown() != 10 {
			t.Fatal(kinds(gs), gs.renown())
		}
	})
	t.Run("escaped pirate", func(t *testing.T) {
		gs := pirateDuel(t)
		endBattle(gs, nil)
		if gs.renown() != 0 {
			t.Fatal(kinds(gs))
		}
	})
	t.Run("merchant", func(t *testing.T) {
		gs := seaBattle(t)
		endBattle(gs, func(you, them *rules.After) { you.RoundsUsed, them.Outcome = 3, rules.Struck })
		if gs.renown() != 0 {
			t.Fatal("a prize counts when you take it", kinds(gs))
		}
		takeAll(gs)
		if k := kinds(gs); k != "prize" && k != "bigger prize" {
			t.Fatal(k)
		}
	})
	t.Run("blockade", func(t *testing.T) {
		gs := atBlockade(t)
		gs.progress.Fame.Start = 100
		endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Captured })
		// Breaking it outranks beating the navy, and saving the merchant is the person.
		if kinds(gs) != "blockade, saved" || gs.renown() != 170 {
			t.Fatal(kinds(gs), gs.renown())
		}
	})
}

func TestStrangersKnowAFamousCaptain(t *testing.T) {
	gs := renownVoyage()
	n := &gs.npcs.GetList()[0]
	earn(gs, raisedWreck, "Port Ember")
	if gs.regardGreeting(n) != "" {
		t.Fatal("an unknown captain was recognised")
	}
	gs.progress.Fame.Start = 100
	if got := gs.regardGreeting(n); !strings.Contains(got, "the captain who raised the strongbox from the wreck off Port Ember") {
		t.Fatal(got)
	}
	gs.rememberSeizure(n)
	if got := gs.regardGreeting(n); !strings.Contains(got, "the goods you took") {
		t.Fatal("their own memory should come first", got)
	}
}

func countFeats(gs *GameState, kind featKind) int {
	n := 0
	for _, f := range gs.feats() {
		if f.Kind == kind {
			n++
		}
	}
	return n
}

func TestBountyUnderLetterIsOneStory(t *testing.T) {
	for _, bounty := range []bool{true, false} {
		keepView(t)
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		berthAtFlag(t, gs, "English")
		stageTrader(t, gs, 6).AppointCaptain("Rose Vale")
		if bounty {
			press(gs, "Enter", "F")
			touch(t, gs, "Take bounty")
			press(gs, "Escape", "Escape")
		}
		gs.issueLetter("English")
		press(gs, "H", "Down", "Enter", "Down", "Enter", "Escape")
		if gs.bounty.Won != bounty || gs.renown() != 0 {
			t.Fatal("a lawful prize counts when you bring it in", gs.feats())
		}
		press(gs, "Enter", "Escape")
		want := 10
		if bounty {
			want = 20
		}
		if len(gs.feats()) != 1 || gs.renown() != want {
			t.Fatalf("bounty %v: %+v", bounty, gs.feats())
		}
	}
}

func TestSuccessorIsNotPaidForWhatWasAlreadyTrue(t *testing.T) {
	gs := renownVoyage()
	for i := range gs.survey {
		gs.survey[i] = 0xff
	}
	gs.changeStanding("French", protectorStanding)
	gs.watchRenown()
	if countFeats(gs, chartedWaters) != 3 || countFeats(gs, madeAlly) != 1 || gs.allWatersTold() != true {
		t.Fatal("founder's own work", gs.feats())
	}
	if gs.company.Officers[0].Post != firstMate {
		gs.company.Officers[0].Post = firstMate
	}
	gs.loseCaptain()
	if gs.company.Command.ID == 0 {
		t.Fatal("nobody took over")
	}
	start := gs.renown()
	check := func(gs *GameState) {
		t.Helper()
		gs.changeStanding("French", 1)
		gs.watchRenown()
		if gs.renown() != start || len(gs.feats()) != 0 {
			t.Fatalf("paid again: %d to %d, %+v", start, gs.renown(), gs.feats())
		}
	}
	s := gs.snapshot()
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	check(next)
	check(gs)
	// An older save with the same heir proves no more than that.
	s.Progress.Fame = fame{}
	if next, err = s.restore(gs.logger); err != nil {
		t.Fatal(err)
	}
	start = next.renown()
	check(next)
}

func TestOlderHeirGetsOnlyDeedsSinceTakingCommand(t *testing.T) {
	gs := renownVoyage()
	gs.company.Officers[0].Post = firstMate
	gs.record(logEntry{Event: "Bounty paid · Anne March"})
	gs.loseCaptain()
	if gs.company.Command.ID == 0 {
		t.Fatal("nobody took over")
	}
	credited := func() int {
		s := gs.snapshot()
		s.Progress.Fame = fame{}
		old, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		return countFeats(old, paidCommission)
	}
	if n := credited(); n != 0 {
		t.Fatal("the heir was paid for the last captain's final day")
	}
	gs.clock.Tick()
	gs.record(logEntry{Event: "Bounty paid · Tom Vane"})
	if n := credited(); n != 1 {
		t.Fatalf("credited %d of the heir's own bounties", n)
	}
}

func TestOlderDeedsKnowTheSamePeople(t *testing.T) {
	gs := renownVoyage()
	n := &gs.npcs.GetList()[0]
	gs.rememberSeizure(n)
	gs.record(logEntry{Event: "English prize confirmed · Letter #1 · Standing +10"})
	gs.record(logEntry{Event: "Boarded and took Silas Crane’s sloop"})
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	old, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if countFeats(old, letterPrize) != 1 || countFeats(old, prize) != 0 || countFeats(old, beatPirate) != 1 {
		t.Fatal(old.feats())
	}
	if old.worth(claim{letterPrize, captainKey(n), ""}) != 0 || old.worth(claim{beatPirate, "p-1/Silas Crane", ""}) != 0 || old.worth(claim{beatPirate, "p-1/Anne Crane", ""}) != 8 {
		t.Fatal("the same person would count twice")
	}
}

// Loading forgets a stranger whose ship is gone, but not what you did to them.
func TestOlderDeedsOutliveTheShip(t *testing.T) {
	gs := renownVoyage()
	gs.clock.Tick()
	taken, saved := gs.npcs.GetList()[0], gs.npcs.GetList()[1]
	gs.rememberSeizure(&taken)
	gs.skipper(&saved).Please(gs.memory(people.Rescued), 20)
	officer := gs.company.hero(0)
	officer.FavorDone, officer.AmbitionDone, officer.XP = true, true, 3
	gs.npcs.Remove(taken.GetID())
	gs.npcs.Remove(saved.GetID())

	check := func(s voyageSave) {
		t.Helper()
		old, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		if countFeats(old, prize) != 1 || countFeats(old, savedCaptain) != 1 || countFeats(old, friendsStory) != 1 {
			t.Fatal(old.feats())
		}
		if old.worth(claim{prize, captainKey(&taken), ""}) != 0 || old.worth(claim{savedCaptain, captainKey(&saved), ""}) != 0 {
			t.Fatal("the same captain would count twice")
		}
		for _, f := range old.feats() {
			if f.Tick != 1 || f.Old {
				t.Fatalf("lost the date of %+v", f)
			}
		}
	}
	line := officer.Name + " · " + ambitionResults[officer.goal()] + " · +1 XP"
	gs.record(logEntry{Event: logEvent(line + " · Regard +10")})
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	check(s)

	// The same career as the builds before format 12 wrote it.
	gs.history[len(gs.history)-1].Event = logEvent(line + " and trust")
	s = gs.snapshot()
	s.Progress.Fame = fame{}
	body, err := json.Marshal(map[string]any{"Regard": map[string]oldRelationship{
		taken.GetID(): {Name: taken.GetName(), Score: -25, Seized: 2},
		saved.GetID(): {Name: saved.GetName(), Score: 20, Rescued: 2},
		"another":     {Name: "Somebody Else", Captain: 1, Score: -25, Seized: 2},
	}})
	if err != nil || !s.readOldPeople(body) {
		t.Fatal("could not read the old records", err)
	}
	check(s)
}

func TestChartCountsOnceTheDeedOpens(t *testing.T) {
	gs := renownVoyage()
	for i := range gs.survey {
		gs.survey[i] = 0xff
	}
	gs.watchRenown()
	if countFeats(gs, chartedSea) != 0 {
		t.Fatal("paid before it opened")
	}
	gs.progress.Fame.Start = 450
	gs.watchRenown()
	gs.watchRenown()
	if countFeats(gs, chartedSea) != 1 {
		t.Fatal("a finished chart was forgotten")
	}
}
