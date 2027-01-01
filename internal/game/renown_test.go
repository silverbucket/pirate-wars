package game

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/people"
	"pirate-wars/internal/sailing"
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

// The plan's tables give these sums in section 3.4, plus the first aim's 10
// and the last voyage's 40.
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
	if total != 252 {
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
	buy := func(units, gold int) {
		gs.hold.Cargo.Add(economy.GoodRum, units)
		gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: units, Gold: -gold})
	}
	sell := func(units, gold int) int {
		before := gs.renown()
		gs.hold.Cargo.Remove(economy.GoodRum, units)
		gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodRum, Quantity: units, Gold: gold})
		gs.closeSale()
		return gs.renown() - before
	}
	if sell(20, 500) != 0 {
		t.Fatal("plunder made a trader's name")
	}
	hold := gs.plainHold()
	buy(hold, 100)
	if sell(hold/2, 60) != 0 {
		t.Fatal("half a hold counted as full")
	}
	buy(hold-hold/2, 50)
	if got := sell(hold, 120); got != 10 {
		t.Fatalf("a full hold at 20%% paid %d", got)
	}
	buy(hold, 100)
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

func TestFullHoldCountsSpace(t *testing.T) {
	gs := renownVoyage()
	port := gs.towns.GetTowns()[0].GetID()
	n := gs.plainHold() / 2 // Timber takes two spaces.
	gs.hold.Cargo.Add(economy.GoodTimber, n)
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodTimber, Quantity: n, Gold: -100})
	gs.hold.Cargo.Remove(economy.GoodTimber, n)
	gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodTimber, Quantity: n, Gold: 120})
	gs.closeSale()
	if countFeats(gs, fullHold) != 1 {
		t.Fatal("a hold full of timber didn't count", gs.feats())
	}
}

func TestPirateRunBelongsToTheLoadThatMadeIt(t *testing.T) {
	gs := renownVoyage()
	port := gs.towns.GetTowns()[0].GetID()
	hold := gs.plainHold()
	buy := func(units int) {
		gs.hold.Cargo.Add(economy.GoodRum, units)
		gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: units, Gold: -5 * units})
	}
	sell := func(units int) {
		gs.hold.Cargo.Remove(economy.GoodRum, units)
		gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodRum, Quantity: units, Gold: 5*units + 1})
	}
	for _, tc := range []struct {
		name string
		call func()
		want int
	}{
		{"sold in two lots", func() { sell(hold / 2); sell(hold - hold/2); buy(hold) }, 1},
		{"its replacement", func() { sell(hold) }, 0},
	} {
		gs.progress.Fame.Feats = nil
		if tc.name != "its replacement" {
			buy(hold - gs.hold.Cargo.Total())
			gs.progress.Fame.Ran = gs.hold.Cargo.Manifest() // Through pirate waters.
		}
		tc.call()
		gs.closeSale()
		if n := countFeats(gs, pirateRun); n != tc.want {
			t.Errorf("%s counted %d, want %d", tc.name, n, tc.want)
		}
		gs.clock.Tick()
		gs.watchRenown()
	}

	// Half the load is rum from the passage. The cloth came aboard in port.
	gs = renownVoyage()
	buy(hold)
	gs.progress.Fame.Ran = gs.hold.Cargo.Manifest()
	sell(hold / 2)
	gs.hold.Cargo.Add(economy.GoodCloth, hold/2)
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodCloth, Quantity: hold / 2, Gold: -50})
	gs.hold.Cargo.Remove(economy.GoodCloth, hold/2)
	gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodCloth, Quantity: hold / 2, Gold: 60})
	gs.closeSale()
	if countFeats(gs, pirateRun) != 0 {
		t.Error("cargo bought in port was paid for the passage")
	}
}

// The harbour keeps a quarter of each sale until the rescue is paid for. That
// buys your ship back. It says nothing about how well you trade.
func TestRescueDebtDoesNotHideAProfit(t *testing.T) {
	gs := renownVoyage()
	gs.debt.Owed = 60
	port := gs.towns.GetTowns()[0].GetID()
	hold := gs.plainHold()
	gs.hold.Cargo.Add(economy.GoodRum, hold)
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -60})
	gs.progress.Fame.Ran = gs.hold.Cargo.Manifest()
	gs.hold.Cargo.Remove(economy.GoodRum, hold)
	if paid := gs.completeSale(port, economy.GoodRum, hold, 72); paid != 54 || gs.history[len(gs.history)-1].Gold != 54 {
		t.Fatal("the purse got", paid)
	}
	sale := gs.progress.Fame.Sale
	if paid, _ := sale.earned(); paid != 72 || len(sale.claims("")) != 2 {
		t.Fatalf("a 20%% profit looked like %+v", sale)
	}

	// 400g for 240g of rum. The harbour's 100g would hide a rich voyage.
	gs = renownVoyage()
	gs.debt.Owed = 120
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -240})
	gs.completeSale(port, economy.GoodRum, hold, 400)
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	old, err := s.restore(gs.logger)
	if err != nil || countFeats(old, richVoyage) != 1 {
		t.Fatal("an older sale lost the harbour's share", err, old.feats())
	}
}

func TestPassageStaysWithItsCargo(t *testing.T) {
	gs, p := captainTrial(t)
	port := gs.adjacentDockTown()
	hold := gs.plainHold()
	sell := func() {
		t.Helper()
		gs.hold.Cargo.Remove(economy.GoodRum, hold)
		gs.record(logEntry{Event: "Rescue debt · 5g of 20g withheld · 0g left"}) // Logged before the sale.
		gs.record(logEntry{Event: soldCargo, PortID: port.GetID(), Good: economy.GoodRum, Quantity: hold, Gold: 6 * hold})
		gs.closeSale()
		if countFeats(gs, pirateRun) != 0 {
			t.Fatal("other rum was paid for the passage")
		}
	}
	load := func() {
		gs.hold.Cargo.Set(economy.GoodRum, hold)
		gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -5 * hold})
	}
	load()
	gs.progress.Fame.Ran = gs.hold.Cargo.Manifest()
	p.Cargo = economy.Manifest{}
	gs.giveGoods(p)
	moved := p.Cargo[economy.GoodRum]
	if moved == 0 || gs.progress.Fame.Ran[economy.GoodRum] != hold-moved {
		t.Fatalf("moved %d of %d, %s", moved, hold, gs.giveGoodsReason(p))
	}
	load()
	sell()

	load()
	gs.progress.Fame.Ran = gs.hold.Cargo.Manifest()
	p.Cargo = economy.Manifest{economy.GoodRum: hold}
	gs.openShips(p)
	was := gs.flagship
	gs.takeCommand(p)
	if gs.flagship == was && gs.hold.Cargo.Amount(economy.GoodRum) != hold {
		t.Fatal("still on the old ship")
	}
	sell()
}

func TestLostCargoLeavesNoCost(t *testing.T) {
	gs := renownVoyage()
	hold := gs.plainHold()
	gs.hold.Cargo.Add(economy.GoodRum, hold)
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -100})
	gs.loss = lossPlan{months: 1, cause: "Shipwreck"}
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeLoss
	gs.acceptRescue(false)
	if c := gs.progress.Fame.Costs[economy.GoodRum]; c != (goodCost{}) {
		t.Fatal("still counting lost rum", c)
	}

	// An older log tells the same story.
	gs = renownVoyage()
	port := gs.towns.GetTowns()[0].GetID()
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -100})
	gs.record(logEntry{Event: "Ship lost · 0g paid ashore"})
	gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodRum, Quantity: hold, Gold: 400})
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	next, err := s.restore(gs.logger)
	if err != nil || countFeats(next, richVoyage) != 0 {
		t.Fatal("plunder passed for the lost cargo", err)
	}
}

func TestProofKnowsTheCaptainAfterTheShipIsGone(t *testing.T) {
	gs := renownVoyage()
	n := gs.npcs.GetList()[0]
	gs.registerPrize(&n, "English", true)
	r := gs.papers.Receipts
	gs.provedPrizes(r)
	gs.npcs.Remove(n.GetID())
	gs.provedPrizes(r)
	r[0].Captain = "" // An older receipt.
	gs.provedPrizes(r)
	if countFeats(gs, letterPrize) != 1 {
		t.Fatal("one captain counted twice", gs.feats())
	}
}

func TestOlderBountyUnderLetterIsOneStory(t *testing.T) {
	for _, bountyFirst := range []bool{true, false} {
		gs := renownVoyage()
		n := &gs.npcs.GetList()[0]
		gs.rememberSeizure(n)
		lines := []string{"Bounty paid · " + n.GetName(), "English prize confirmed · Letter #1 · Standing +10"}
		if !bountyFirst {
			slices.Reverse(lines)
		}
		for _, l := range lines {
			gs.record(logEntry{Event: logEvent(l)})
		}
		s := gs.snapshot()
		s.Progress.Fame = fame{}
		old, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		if countFeats(old, paidCommission) != 1 || countFeats(old, letterPrize) != 0 || countFeats(old, prize) != 0 {
			t.Fatal(old.feats())
		}
	}
}

func TestOlderLetterFitsTheBountyBeforeALaterPrize(t *testing.T) {
	gs := renownVoyage()
	wanted, other := &gs.npcs.GetList()[0], &gs.npcs.GetList()[1]
	gs.rememberSeizure(wanted)
	gs.clock.Tick()
	gs.rememberSeizure(other)
	gs.clock.Tick()
	gs.record(logEntry{Event: "English prize confirmed · Letter #1 · Standing +10"})
	gs.record(logEntry{Event: logEvent("Bounty paid · " + wanted.GetName())})
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	old, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if countFeats(old, paidCommission) != 1 || countFeats(old, letterPrize) != 0 || countFeats(old, prize) != 1 {
		t.Fatal(old.feats())
	}
}

// Each letter covers one demand, and the ledger says who it was made to.
func TestOlderLetterFindsTheShipItCovered(t *testing.T) {
	for _, line := range []logEntry{
		{Event: "Trader yields · English commission used · French −12 on receipt"},
		{Event: "Sloop · 4 rum · Letter spent · French −12 if reported · "},
	} {
		for _, gone := range []bool{false, true} {
			gs := renownVoyage()
			lawful, robbed := &gs.npcs.GetList()[0], &gs.npcs.GetList()[1]
			// The first letter went on a captain you then let go.
			gs.record(logEntry{Event: "English letter #1 · One demand · French −10"})
			gs.record(logEntry{Event: "Trader yields · English commission used · French −12 on receipt", Witness: "Let Go"})
			gs.record(logEntry{Event: "English letter #2 · One demand · French −10"})
			if strings.HasPrefix(string(line.Event), "Sloop") {
				line.Event = logEvent("Sloop · 4 rum · Letter spent · French −12 if reported · " + lawful.GetName())
			} else {
				line.Witness = lawful.GetName()
			}
			gs.record(line)
			if !gone {
				gs.rememberSeizure(lawful)
			}
			gs.clock.Tick()
			gs.rememberSeizure(robbed)
			gs.clock.Tick()
			gs.record(logEntry{Event: "English prize confirmed · Letter #2 · Standing +10"})
			s := gs.snapshot()
			s.Progress.Fame = fame{}
			old, err := s.restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			if old.worth(claim{letterPrize, captainKey(lawful), ""}) != 0 || old.worth(claim{prize, captainKey(robbed), ""}) != 0 ||
				countFeats(old, letterPrize) != 1 || countFeats(old, prize) != 1 {
				t.Fatal(line.Event, gone, old.feats())
			}
		}
	}
}

func TestOlderCargoKeepsItsCost(t *testing.T) {
	gs := renownVoyage()
	hold := gs.plainHold()
	gs.hold.Cargo.Add(economy.GoodRum, hold)
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold + 5, Gold: -5 * (hold + 5)}) // Five went overboard.
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	old, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if c := old.progress.Fame.Costs[economy.GoodRum]; c != (goodCost{hold, 5 * hold}) {
		t.Fatal("rum aboard cost", c)
	}
	old.hold.Cargo.Remove(economy.GoodRum, hold)
	old.record(logEntry{Event: soldCargo, PortID: old.towns.GetTowns()[0].GetID(), Good: economy.GoodRum, Quantity: hold, Gold: 6 * hold})
	old.closeSale()
	if countFeats(old, fullHold) != 1 {
		t.Fatal("a load bought before renown earned nothing")
	}
}

func TestNewsAddsUp(t *testing.T) {
	gs := renownVoyage()
	earn(gs, prize, "a")
	earn(gs, prize, "b")
	if n := gs.deedNews; len(n.lines) != 2 || n.from != 0 || n.to != gs.renown() {
		t.Fatalf("%+v, renown %d", n, gs.renown())
	}
}

// Deeds of a tick are read after it, and the captain can die during it.
func TestLastDeedsBelongToTheCaptainWhoDied(t *testing.T) {
	gs := renownVoyage()
	gs.company.Officers[0].Post = firstMate
	gs.collectStops = true
	gs.happened(Deed{Kind: "test", Claims: []claim{{brokeBlockade, "", ""}, {raisedWreck, "a", "a"}}})
	gs.loseCaptain()
	gs.collectStops = false
	gs.finishDeeds()
	all := gs.progress.Fame.Feats
	if gs.company.Command.ID == 0 || len(all) != 1 || all[0].By != 0 || gs.renown() != all[0].Renown/4 {
		t.Fatalf("captain %d, renown %d, %+v", gs.company.Command.ID, gs.renown(), all)
	}
	if len(gs.deedNews.lines) != 0 {
		t.Fatal("the new captain is told what “you” did", gs.deedNews)
	}
}

func TestFirstTaskDoneOnTheLastDayCounts(t *testing.T) {
	gs := renownVoyage()
	gs.company.Officers[0].Post = firstMate
	gs.company.Profile.Background = "Merchant"
	gs.collectStops = true
	for _, p := range gs.towns.GetTowns()[:3] {
		gs.progress.SalePorts = append(gs.progress.SalePorts, p.GetID())
	}
	gs.loseCaptain()
	gs.collectStops = false
	gs.finishDeeds()
	gs.watchRenown()
	all := gs.progress.Fame.Feats
	if gs.company.Command.ID == 0 || len(all) != 1 || all[0].Kind != firstAim || all[0].By != 0 {
		t.Fatalf("captain %d, %+v", gs.company.Command.ID, all)
	}
}

func TestPlunderLeavesStoredGoodsTheirDeed(t *testing.T) {
	for _, sameCall := range []bool{true, false} {
		gs := renownVoyage()
		port := gs.towns.GetTowns()[0].GetID()
		hold := gs.plainHold()
		sell := func(gold int) {
			gs.hold.Cargo.Remove(economy.GoodRum, hold)
			gs.record(logEntry{Event: soldCargo, PortID: port, Good: economy.GoodRum, Quantity: hold, Gold: gold})
		}
		gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: hold, Gold: -100})
		gs.home.Goods[economy.GoodRum] = hold // Put by at home.
		gs.hold.Cargo.Set(economy.GoodRum, 0)
		gs.movedOut()
		gs.hold.Cargo.Set(economy.GoodRum, hold)
		sell(110) // Plunder.
		if !sameCall {
			gs.closeSale()
			if countFeats(gs, fullHold) != 0 {
				t.Fatal("a 10% profit counted")
			}
		}
		gs.home.Goods[economy.GoodRum] = 0
		gs.hold.Cargo.Set(economy.GoodRum, hold)
		gs.tookAboard()
		sell(150)
		gs.closeSale()
		if countFeats(gs, fullHold) != 1 {
			t.Fatalf("same call %v: the rum you bought earned nothing", sameCall)
		}
		if c := gs.progress.Fame.Costs[economy.GoodRum]; c != (goodCost{}) {
			t.Fatal("one load can earn twice", c)
		}
	}
}

// Grok's case: an unremarkable sale must not pass its cost on to plunder.
func TestPlunderNeverPassesForAPurchase(t *testing.T) {
	const rum = economy.GoodRum
	for _, tc := range []struct {
		name                                string
		bought, plundered, stored, sold, in int
	}{
		{"in the same hold", 15, 5, 0, 5, 0},
		{"half a hold of each", 10, 10, 0, 10, 0},
		{"plunder in the warehouse", 15, 0, 15, 15, 15},
		{"bought goods lost at sea", 15, 0, 15, 0, 15},
	} {
		gs := renownVoyage()
		port := gs.towns.GetTowns()[0].GetID()
		sell := func(units, gold int) {
			gs.hold.Cargo.Remove(rum, units)
			gs.record(logEntry{Event: soldCargo, PortID: port, Good: rum, Quantity: units, Gold: gold})
			gs.closeSale()
		}
		gs.home.Goods[rum] = tc.stored
		gs.hold.Cargo.Set(rum, tc.bought+tc.plundered)
		gs.record(logEntry{Event: boughtCargo, Good: rum, Quantity: tc.bought, Gold: -5 * tc.bought})
		if tc.sold > 0 {
			sell(tc.sold, 5*tc.sold)
		} else {
			gs.hold.Cargo.Set(rum, 0)
			gs.watchRenown()
		}
		gs.clock.Tick()
		if tc.in > 0 {
			gs.home.Goods[rum] -= tc.in
			gs.hold.Cargo.Set(rum, gs.hold.Cargo.Amount(rum)+tc.in)
			gs.tookAboard()
		}
		left := gs.hold.Cargo.Amount(rum)
		loaded, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(tc.name, err)
		}
		gs = loaded
		sell(left, 8*left)
		if countFeats(gs, fullHold) != 0 || gs.progress.Fame.Costs[rum] != (goodCost{}) {
			t.Errorf("%s: plunder earned %+v, cost left %+v", tc.name, gs.feats(), gs.progress.Fame.Costs[rum])
		}
	}
}

// Bought crates leave in many ways. None may leave their cost to plunder.
func TestGoodsGivenAwayTakeTheirCost(t *testing.T) {
	const rum = economy.GoodRum
	for _, reload := range []bool{false, true} {
		gs, _ := captainTrial(t)
		gs.dockTown = gs.adjacentDockTown()
		c := &gs.hold.Cargo
		c.Set(rum, 15)
		gs.record(logEntry{Event: boughtCargo, Good: rum, Quantity: 15, Gold: -15})
		gs.ownFirst(rum, func() { c.Remove(rum, 3) }) // A gift, a contract or a toll.
		if reload {
			s := gs.snapshot()
			next, err := s.restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			gs, c = next, &next.hold.Cargo
			gs.dockTown = gs.adjacentDockTown()
		}
		c.Add(rum, 5) // Plunder.
		n := c.Amount(rum)
		gs.sellLot(rum, n)
		f := gs.progress.Fame
		if f.Sale.Sold[rum] != n || f.Sale.Goods[rum] != 12 || f.Costs[rum] != (goodCost{}) {
			t.Fatalf("reload %v: sold %d, counted %d as bought, cost left %+v", reload, f.Sale.Sold[rum], f.Sale.Goods[rum], f.Costs[rum])
		}
	}
}

func TestCargoPlanKeepsTheBoughtCount(t *testing.T) {
	const rum = economy.GoodRum
	for _, tc := range []struct{ out, back, aboard, cost int }{
		{1, 0, 8, 8}, // The stolen crate goes first.
		{4, 0, 6, 8},
		{4, 4, 8, 8},
	} {
		gs, p := captainTrial(t)
		p.Cargo, p.Stolen = economy.Manifest{}, economy.Manifest{}
		c := &gs.hold.Cargo
		c.Set(rum, 8)
		gs.record(logEntry{Event: boughtCargo, Good: rum, Quantity: 8, Gold: -56})
		c.Add(rum, 2)
		c.SetStolen(rum, 2)
		f := gs.nearbyHolds()
		if len(f) != 2 {
			t.Fatal("no ship alongside")
		}
		move := func(a, b *fleetHold, n int) {
			_, hot := a.hold.Unload(rum, n)
			b.hold.Load(rum, n, hot)
		}
		move(f[0], f[1], tc.out)
		move(f[1], f[0], tc.back)
		f.commit(gs)
		if fame := gs.progress.Fame; fame.Bought[rum] != tc.aboard || c.Bought() != fame.Bought || fame.Costs[rum].Units != tc.cost {
			t.Errorf("%+v: %d bought aboard, hold says %d, cost for %d", tc, fame.Bought[rum], c.Bought()[rum], fame.Costs[rum].Units)
		}
	}
}

// Stolen crates go first unless customs are looking. The hold knows which.
func TestStolenCratesAreNeverBought(t *testing.T) {
	c := economy.NewCargoHold(20)
	c.Set(economy.GoodRum, 20)
	c.SetStolen(economy.GoodRum, 5)
	c.SetBought(economy.GoodRum, 20)
	for _, want := range []int{15, 11} {
		if got := c.Bought()[economy.GoodRum]; got != want {
			t.Fatalf("%d bought, want %d", got, want)
		}
		c.Remove(economy.GoodRum, 9) // Five stolen, then four bought.
	}
}

func TestTradingBoatSellsWhatSheCarried(t *testing.T) {
	const rum = economy.GoodRum
	for _, plunder := range []bool{false, true} {
		gs, p := captainTrial(t)
		port := gs.adjacentDockTown().GetID()
		gs.dockTown = nil
		gs.hold.Cargo.Set(rum, 10)
		gs.record(logEntry{Event: boughtCargo, Good: rum, Quantity: 10, Gold: -50})
		p.Cargo = economy.Manifest{rum: 10}
		if !plunder {
			gs.hold.Cargo.Set(rum, 0) // All of it went into the boat.
			gs.movedOut()
		}
		gs.crossing = &shoreRun{Boat: p.ID}
		gs.record(logEntry{Event: soldCargo, PortID: port, Good: rum, Quantity: 10, Gold: 80})
		want := 10
		if plunder {
			want = 0
		}
		if got := gs.progress.Fame.Sale.Goods[rum]; got != want || gs.progress.Fame.Costs[rum].Units != 10-want {
			t.Fatalf("plunder %v: counted %d as bought, want %d", plunder, got, want)
		}
	}
}

func TestChangingShipsLeavesEachLoadItsCost(t *testing.T) {
	const rum = economy.GoodRum
	gs, p := captainTrial(t)
	gs.hold.Cargo.Set(rum, 15)
	gs.record(logEntry{Event: boughtCargo, Good: rum, Quantity: 15, Gold: -75})
	p.Cargo = economy.Manifest{rum: 12} // Plunder.
	gs.openShips(p)
	gs.takeCommand(p)
	if f := gs.progress.Fame; f.Bought[rum] != 0 || f.Costs[rum] != (goodCost{15, 75}) {
		t.Fatalf("her plunder took the cost: %+v %+v", f.Bought, f.Costs[rum])
	}
	gs.takeCommand(p)
	if f := gs.progress.Fame; f.Bought[rum] != 15 {
		t.Fatalf("back aboard with %d bought, %s", f.Bought[rum], gs.commandReason(p))
	}
}

func TestSplittingASaleChangesNothing(t *testing.T) {
	price := func(unit int) int { return 8 - unit/5 } // It falls as you sell.
	whole, split := portSale{Port: "a"}, portSale{Port: "a"}
	a, b := goodCost{15, 75}, goodCost{15, 75}
	total := 0
	for i := range 20 {
		total += price(i)
		split.add(economy.GoodRum, &a, min(1, a.Units), 1, price(i))
	}
	whole.add(economy.GoodRum, &b, 15, 20, total)
	if whole != split || !whole.valid(0) {
		t.Fatalf("one lot %+v, twenty %+v", whole, split)
	}
}

func TestLetterPrizeTwoSizesSmallerIsNoDeed(t *testing.T) {
	for _, raid := range []bool{false, true} {
		gs := renownVoyage()
		n := gs.npcs.GetList()[0]
		gs.flagship.Hull = n.Condition().Hull + 2
		gs.registerPrize(&n, "English", raid)
		if told := gs.papers.Receipts[0].Told; told == raid {
			t.Fatalf("sloop's raid %v, told %v", raid, told)
		}
	}
}

func TestOneLighthouseIsOneStory(t *testing.T) {
	gs := renownVoyage()
	c := &gs.company
	c.Officers = append([]officer{}, c.Officers[0], c.Officers[0])
	for i := range c.Officers {
		h := &c.Officers[i]
		h.Home, h.Background, h.FavorDone, h.AmbitionDone = i, "Reef pilot", true, false
		if h.goal() != chartLight {
			t.Fatal("wants something else", h.goal())
		}
	}
	at := gs.wrecks[0].light.pos
	gs.player.SetPos(common.Coordinates{X: at.X + 1, Y: at.Y})
	gs.sightLights()
	if countFeats(gs, chartedCoast) != 1 || countFeats(gs, friendsStory) != 1 {
		t.Fatal(gs.feats())
	}
}

func TestTwoGoalsInOneDayAreTwoStories(t *testing.T) {
	gs := renownVoyage()
	c := &gs.company
	c.Officers = append([]officer{}, c.Officers[0], c.Officers[0])
	for i, past := range []string{"Packet runner", "Sailmaker"} {
		h := &c.Officers[i]
		h.Home, h.Background, h.FavorDone, h.AmbitionDone = i, past, true, false
	}
	gs.collectStops = true // The trading boat sells rum and cloth on one tick.
	gs.achieve(supplyInn)
	gs.achieve(supplyLoft)
	gs.collectStops = false
	gs.finishDeeds()
	if countFeats(gs, friendsStory) != 2 {
		t.Fatal(gs.feats())
	}
}

func TestSecondStrongboxFinishesTheSurvivorsTask(t *testing.T) {
	gs := renownVoyage()
	gs.company.Profile.Background = "Shipwreck survivor"
	gs.progress.Fame.Start = titleAt[captain] - 40
	gs.player.SetSail(sailing.SailFurled)
	gs.wrecks[0].recovered = true
	gs.salvage(&gs.wrecks[1])
	if !gs.wrecks[1].recovered {
		gs.salvage(&gs.wrecks[1]) // They asked about a companion's box first.
	}
	if countFeats(gs, firstAim) != 1 || !gs.unlocks.hardship {
		t.Fatal("the task waited for another day at sea", gs.feats())
	}
}

func TestDeedThatMakesACaptainUnlocksHardship(t *testing.T) {
	gs := renownVoyage()
	gs.progress.Fame.Start = titleAt[captain] - 1
	earn(gs, chartedCoast, "a")
	if !gs.unlocks.hardship {
		t.Fatal("a Captain without Hardship")
	}
}

// A bounty covers the robbery before it. A later robbery is its own story.
func TestOlderBountyDoesNotHideALaterPrize(t *testing.T) {
	gs := renownVoyage()
	n := &gs.npcs.GetList()[0]
	gs.clock.Tick()
	gs.record(logEntry{Event: logEvent("Bounty paid · " + n.GetName())})
	gs.clock.Tick()
	gs.rememberSeizure(n)
	s := gs.snapshot()
	s.Progress.Fame = fame{}
	old, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if countFeats(old, paidCommission) != 1 || countFeats(old, prize) != 1 {
		t.Fatal(old.feats())
	}
}

// The deeds page gives this line 750 pixels beside your portrait.
func TestNextAimFitsItsLine(t *testing.T) {
	gs := renownVoyage()
	aims := []string{}
	for _, b := range backgrounds {
		gs.company.Profile.Background = b
		aims = append(aims, gs.nextAim())
	}
	for _, r := range featRules {
		aims = append(aims, "To be better known: "+r.aim)
	}
	for _, a := range aims {
		if w := gfx.TextWidthFace(a, gfx.FaceHeading()); w > 740 {
			t.Errorf("%d pixels: %s", w, a)
		}
	}
}

func TestLastDeedCanUnlockHardship(t *testing.T) {
	gs := renownVoyage()
	gs.company.Officers[0].Post = firstMate
	gs.collectStops = true
	gs.progress.Fame.Start = titleAt[captain] - 1
	gs.happened(Deed{Kind: "test", Claims: []claim{{chartedCoast, "a", "a"}}})
	if gs.unlocks.hardship {
		t.Fatal("unlocked too soon")
	}
	gs.loseCaptain()
	if !gs.unlocks.hardship {
		t.Fatal("the last deed made a Captain, but Hardship stayed locked")
	}
}

func TestLetterPrizeYouLetGoThisYearIsNoDeed(t *testing.T) {
	for months, want := range map[int]int{6: 0, 13: 1} {
		gs := renownVoyage()
		n := gs.npcs.GetList()[0]
		gs.clock = economy.ClockAt(20 * economy.TicksPerMonth)
		gs.skipper(&n).Released = gs.clock.CurrentTick() - months*economy.TicksPerMonth
		gs.registerPrize(&n, "English", true)
		gs.tookPrize(&n)
		gs.clock = economy.ClockAt(40 * economy.TicksPerMonth) // The proof is slow to reach port.
		gs.provedPrizes(gs.papers.Receipts)
		if got := countFeats(gs, letterPrize); got != want {
			t.Fatalf("released %d months before: %d deeds, want %d", months, got, want)
		}
	}
}

func TestStoredGoodsKeepTheirCost(t *testing.T) {
	gs := renownVoyage()
	const n = 10
	gs.hold.Cargo.Add(economy.GoodRum, 3*n)
	gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: 3 * n, Gold: -150})
	gs.hold.Cargo.Remove(economy.GoodRum, 3*n)
	gs.home.Goods[economy.GoodRum] = 2 * n
	gs.fleet.Good, gs.fleet.Units = economy.GoodRum, n
	gs.movedOut()
	gs.watchRenown()
	if c := gs.progress.Fame.Costs[economy.GoodRum]; c != (goodCost{3 * n, 150}) {
		t.Fatal("ashore and on the sloop", c)
	}
	gs.fleet.Delivered = true
	gs.watchRenown()
	if c := gs.progress.Fame.Costs[economy.GoodRum]; c != (goodCost{2 * n, 100}) {
		t.Fatal("once the sloop delivered", c)
	}
}

func TestRetiredCaptainSeesTheirPartner(t *testing.T) {
	gs := renownVoyage()
	gs.patents[0].Granted, gs.patents[1].Granted = 1, 1
	c := &gs.company
	o := c.Officers[0]
	for i := range 4 {
		id := "prize" + strconv.Itoa(i)
		gs.prizes = append(gs.prizes, &prizeShip{ID: id, Name: "Ship " + id})
		c.PrizeCaptains = append(c.PrizeCaptains, prizeCaptain{ShipID: id, Officer: o})
	}
	c.Officers[0].Supper.Reply = partners
	gs.dockTown = &gs.towns.GetTowns()[0]
	gs.ending = retiredCareer
	s := gs.careerScreen()
	_, rows := gs.overlayPanel(s)
	if len(rows) != len(s.rows) || !slices.ContainsFunc(rows, func(r overlayRow) bool { return strings.HasPrefix(r.text, "Life with ") }) {
		t.Fatalf("showed %d of %d rows", len(rows), len(s.rows))
	}
}
