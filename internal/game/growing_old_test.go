package game

import (
	"reflect"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// agedVoyage is a captain on the morning of a birthday, in open water with
// food and pay aboard. Nobody is after them.
func agedVoyage(t *testing.T, age int) *GameState {
	t.Helper()
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	advanceTreaties(gs, (age-careerAge)*economy.MonthsPerYear)
	gs.clock = economy.ClockAt((age - careerAge) * yearTicks)
	gs.pirate, gs.pirates, gs.navy = nil, nil, nil
	gs.hold.Gold, gs.stores.Food = 500, maxFood
	ViewType = world.ViewTypeMainMap
	return gs
}

func chooseDecade(t *testing.T, gs *GameState, id string) {
	t.Helper()
	gs.sceneAge = 10000
	for i, c := range gs.currentScenePage().choices {
		if c.id == id {
			gs.chooseScene(i)
			return
		}
	}
	t.Fatalf("no choice %q on %q", id, gs.currentScenePage().title)
}

func TestFourDecadeScenesInALife(t *testing.T) {
	gs := agedVoyage(t, 20)
	scenes := 0
	for age := 20; age <= 65; age++ {
		advanceTreaties(gs, (age-careerAge)*economy.MonthsPerYear)
		for range 3 {
			ViewType, gs.paused = world.ViewTypeMainMap, false
			gs.askDecade()
			if !gs.inScene() {
				continue
			}
			scenes++
			if age%10 != 0 {
				t.Fatalf("a scene at %d", age)
			}
			for gs.inScene() {
				p := gs.currentScenePage()
				if want := 2; len(p.choices) != want && !(age == 60 && len(p.choices) == 1) {
					t.Fatalf("%d choices at %d", len(p.choices), age)
				}
				loaded, err := gs.snapshot().restore(gs.logger)
				if err != nil || loaded.scene.Kind != decadeScene || loaded.scene.Page != gs.scene.Page {
					t.Fatalf("at %d the open page did not reload: %v", age, err)
				}
				gs.sceneAge = 10000
				pick := 0
				if gs.scene.sendsOff() {
					pick = len(p.choices) - 1 // Sail on.
				}
				gs.chooseScene(pick)
			}
		}
	}
	if scenes != 4 {
		t.Fatalf("%d scenes in a life", scenes)
	}
	p := gs.company.Profile
	if p.Decades[0].Mark != noMark || !p.hasMark(badKnee) || !p.hasMark(dimEyes) || !p.hasMark(oldFever) || !p.valid() {
		t.Fatalf("a life left %+v", p.Decades)
	}
}

// The game’s own tick must open the scene, after the log has the birthday.
func TestThirtiethBirthdayArrivesAtSea(t *testing.T) {
	gs := agedVoyage(t, 30)
	gs.clock = economy.ClockAt(10*yearTicks - 1)
	for range 20 {
		gs.paused = false
		gs.processTick()
		if gs.scene.Kind == decadeScene {
			break
		}
	}
	if gs.scene.Kind != decadeScene || gs.scene.Decade != 0 || len(birthdays(gs)) != 1 {
		t.Fatalf("scene %q at %s, log %q", gs.scene.Kind, gs.dateLine(), birthdays(gs))
	}
	chooseDecade(t, gs, "gift-1")
	if !gs.company.Profile.hasGift(weatherEye) || ViewType != world.ViewTypeMainMap {
		t.Fatal("the choice did not count or the ship did not sail on")
	}
}

func TestEachMarkIsCancelledByItsOfficer(t *testing.T) {
	gs := agedVoyage(t, 50)
	c := &gs.company
	h := c.hero(0)
	plain := func(post assignment) [3]any { // What each mark touches, without any.
		h.Post = post
		saved := c.Profile.Decades
		c.Profile.Decades = [decades]milestone{}
		defer func() { c.Profile.Decades = saved }()
		return [3]any{c.boardingLeader() != "", [2]int{c.examineRange(), gs.madeOut(8)}, c.mealHealing(&c.Profile)}
	}
	for i, k := range []mark{badKnee, dimEyes, oldFever} {
		c.Profile.Decades = [decades]milestone{1: {Gift: teacher, Mark: k}}
		post := [...]assignment{"", navigator, quartermaster}[i]
		now := func() [3]any {
			return [3]any{c.boardingLeader() != "", [2]int{c.examineRange(), gs.madeOut(8)}, c.mealHealing(&c.Profile)}
		}
		want := plain(post)
		if got := now(); got != want || c.suffers(k) {
			t.Fatalf("mark %d with its officer: %v, want %v", k, got, want)
		}
		kept := *h
		wrong := [...]assignment{"", bosun, navigator}[i]
		want = plain(wrong)
		if k == badKnee {
			c.Officers = nil // Anybody fit can lead, so only an empty deck hurts.
		}
		if got := now(); got == want || !c.suffers(k) {
			t.Fatalf("mark %d without its officer changed nothing: %v", k, got)
		}
		c.Officers = []officer{kept}
		h = c.hero(0)
	}
	// An officer too hurt to lead is no cover.
	c.Profile.Decades = [decades]milestone{1: {Gift: teacher, Mark: badKnee}}
	h.Profile.Health = boardingInjury
	if c.boardingLeader() != "" {
		t.Fatal("a hurt officer led the boarding")
	}
}

func TestAnyFitOfficerLeadsForABadKnee(t *testing.T) {
	gs := agedVoyage(t, 40)
	gs.beginBattleVoyage()
	c := &gs.company
	h := c.hero(0) // The Navigator. There is no First mate.
	if c.boardingLeader() != captainID {
		t.Fatal("a sound captain leads without a First mate")
	}
	c.Profile.Decades[1] = milestone{teacher, badKnee}
	if gs.duel = nil; gs.battleLeader(gs.battleSetup(gs.quarry())) != h.Name {
		t.Fatalf("expected %s to lead", h.Name)
	}
}

// Marks never touch how she sails or what she can trade.
func TestNoMarkBlocksSailingOrTrade(t *testing.T) {
	run := func(marked bool) voyageSave {
		gs := agedVoyage(t, 60)
		gs.company.Officers = nil // The worst case: nobody covers anything.
		if marked {
			gs.company.Profile.Decades = [decades]milestone{{}, {Mark: badKnee}, {Mark: dimEyes}, {Mark: oldFever}}
		}
		gs.openDock(gs.adjacentDockTown())
		gs.openDockPage(dockPageMerchant)
		gs.merchantQty = 3
		press(gs, "B")
		gs.openDockPage(dockPageMenu)
		gs.closeDock()
		gs.scene = scene{}
		press(gs, "1")
		for range 200 {
			ViewType, gs.paused, gs.scene = world.ViewTypeMainMap, false, scene{}
			gs.worldTick()
		}
		gs.company.Profile.Decades = [decades]milestone{}
		gs.history = nil
		return gs.snapshot()
	}
	sound, marked := run(false), run(true)
	if sound.Cargo.Total() == 0 || !reflect.DeepEqual(sound.Player, marked.Player) || sound.Cargo != marked.Cargo || sound.Gold != marked.Gold {
		t.Fatal("a mark changed the passage or the trade")
	}
}

func TestAMateBringsNoPastBirthdays(t *testing.T) {
	gs := agedVoyage(t, 42)
	c := &gs.company
	c.Profile.Decades = [decades]milestone{{Gift: knownFace}, {Gift: teacher, Mark: badKnee}}
	h := c.hero(0)
	h.Post, h.Profile.Age = firstMate, 24 // 46 today
	gs.loseCaptain()
	if c.Command.ID == 0 || c.Profile.Decades != ([decades]milestone{}) || gs.dueDecade() != -1 {
		t.Fatalf("the mate at %d owes decade %d and carries %+v", gs.captainAge(), gs.dueDecade(), c.Profile.Decades)
	}
	gs.clock = economy.ClockAt((26) * yearTicks) // They turn 50.
	if gs.dueDecade() != 2 {
		t.Fatalf("at %d decade %d is due", gs.captainAge(), gs.dueDecade())
	}
}

func TestGiftsDoWhatTheySay(t *testing.T) {
	gs := agedVoyage(t, 40)
	c := &gs.company
	p := &c.Profile

	if _, ok := gs.nextWind(); ok {
		t.Fatal("no gift, no forecast")
	}
	p.Decades[0].Gift = weatherEye
	for range 12 {
		next, _ := gs.nextWind()
		before := gs.wind.Facing
		for gs.wind.Facing == before {
			gs.wind.Tick()
		}
		if gs.wind.Facing != next.Facing || gs.wind.Strength != next.Strength {
			t.Fatalf("foresaw %s, got %s", next.Label(), gs.wind.Label())
		}
	}

	trader := &gs.npcs.GetList()[0]
	p.Decades[0].Gift = knownFace
	if r := gs.relationWith(trader); r.Regard != knownRegard || gs.regardGreeting(trader) == "" {
		t.Fatalf("a new acquaintance starts at %d", r.Regard)
	}
	p.Decades[0].Gift = noGift
	if gs.relationWith(trader).Regard != 0 {
		t.Fatal("no gift, no head start")
	}

	c.hero(0).Post = navigator
	p.Decades[1].Gift = steadyVoice
	if c.hardship() != 13 {
		t.Fatalf("a bad month costs %d", c.hardship())
	}
	c.hero(0).Post = quartermaster
	if c.hardship() != 11 {
		t.Fatalf("a bad month with a Quartermaster costs %d", c.hardship())
	}

	p.Decades[1].Gift = teacher
	h := c.hero(0)
	xp := h.XP
	for range 2 * lessonsExtra {
		gs.teach(h)
	}
	if h.XP-xp != 10 || h.Lent != 0 {
		t.Fatalf("8 lessons gave %d XP", h.XP-xp)
	}
	c.Experience = 50
	gs.learnFrom(4)
	if c.Experience != 55 {
		t.Fatalf("a fight taught the hands %.2f", c.Experience-50)
	}
}

func TestAnOldFriendWritesOnceAYear(t *testing.T) {
	gs := agedVoyage(t, 50)
	gs.company.Profile.Decades[2].Gift = oldFriend
	gs.openDock(gs.adjacentDockTown())
	here := gs.dockTown.GetID()
	gs.news[here] = nil
	gs.postBuyers()
	gs.writeFriend()
	if len(gs.news[here]) != 0 {
		t.Fatal("a stranger wrote")
	}
	trader := &gs.npcs.GetList()[0]
	gs.skipper(trader).Feel(closeRegard)
	press(gs, "K", "C", "Y", "W")
	if len(gs.news[here]) != friendPorts {
		t.Fatalf("prices at %d ports: %s", len(gs.news[here]), gs.activeNotice())
	}
	for _, r := range gs.news[here] {
		if r.Who != trader.GetName() || r.Tick != gs.clock.CurrentTick() {
			t.Fatalf("report %+v", r)
		}
	}
	if reason := gs.writeReason(); !strings.Contains(reason, "1 March 1721") {
		t.Fatalf("next letter: %q", reason)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestMarksNameWhatCausedThem(t *testing.T) {
	gs := agedVoyage(t, 40)
	if got := gs.marksOffered(); len(got) != 2 || got[0] != dimEyes {
		t.Fatalf("with nothing in the log: %v", got)
	}
	gs.history = append(gs.history, logEntry{Tick: 5 * yearTicks, Event: "Boarded and took Silas Crane’s sloop"}, logEntry{Tick: 6 * yearTicks, Event: "Hungry month · 2 fell ill"})
	if got := gs.markStory(badKnee); got != "Your knee has ached since you boarded and took Silas Crane’s sloop in 1695." {
		t.Fatal(got)
	}
	if got := gs.markStory(oldFever); !strings.Contains(got, "1696") {
		t.Fatal(got)
	}
}

func TestDecadesRejectNonsense(t *testing.T) {
	p := customCharacter()
	for _, d := range [][decades]milestone{{{Mark: badKnee}}, {{Gift: teacher}}, {1: {Gift: teacher, Mark: 9}}, {1: {Mark: badKnee}, 2: {Mark: badKnee}}, {3: {Gift: oldFriend}}} {
		if p.Decades = d; p.valid() {
			t.Fatalf("accepted %+v", d)
		}
	}
}

func TestSeasonAshore(t *testing.T) {
	gs := agedVoyage(t, 33)
	advanceTreaties(gs, 14*economy.MonthsPerYear-1) // A month short of 34.
	gs.openDock(gs.adjacentDockTown())
	press(gs, "S")
	if reason := gs.seasonReason(); reason != "Your ship and crew are in good order." {
		t.Fatal(reason)
	}
	c := &gs.company
	c.Hands, c.Wounded, c.Sick = 14, 3, 1
	c.Profile.Health, c.Profile.TreatBy = 20, gs.clock.CurrentTick()+50
	gs.stores.Morale, gs.flagship = 45, ship.Ship{Hull: gs.flagship.Hull, H: 40, S: 70, G: 60}
	if row := gs.seasonRow(); !strings.Contains(row.text, "You’ll be 34") {
		t.Fatal(row.text)
	}
	food, gold, at, xp, tick := gs.stores.Food, gs.hold.Gold, gs.player.GetPos(), c.Experience, gs.clock.CurrentTick()
	press(gs, "D")
	if gs.worthSaving() {
		t.Fatal("would save half a season")
	}
	for gs.months.remaining > 0 {
		gs.advanceMonths(240)
	}
	if passed := gs.clock.CurrentTick() - tick; passed < 720 || passed > 800 {
		t.Fatalf("%d ticks passed", passed)
	}
	if gs.flagship.H != 100 || gs.flagship.S != 100 || gs.flagship.G != 100 || c.Wounded+c.Sick != 0 || gs.stores.Morale != 70 || c.Experience != xp+5 || c.Profile.TreatBy != 0 || c.Profile.Health != 100 {
		t.Fatalf("after the season: %+v morale %d health %d experience %.0f", gs.flagship, gs.stores.Morale, c.Profile.Health, c.Experience)
	}
	if gs.stores.Food != food || gs.hold.Gold > gold-4 || gs.hold.Gold < gold-4 || gs.player.GetPos() != at || gs.captainAge() != 34 {
		t.Fatalf("food %d → %d, gold %d → %d, age %d", food, gs.stores.Food, gold, gs.hold.Gold, gs.captainAge())
	}
	if gs.scene.Kind != seasonScene || !strings.Contains(gs.currentScenePage().lines[1], "turned 34") {
		t.Fatal("nobody told the captain what changed")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || loaded.inScene() {
		t.Fatalf("the season did not reload: %v", err)
	}
	gs.sceneAge = 10000
	press(gs, "Enter")
	if ViewType != world.ViewTypeDock || gs.dockTown == nil {
		t.Fatal("did not return to the harbour")
	}
}

// The panel drops rows that don’t fit, so the longest pages must fit whole.
func TestTheLongestPagesFit(t *testing.T) {
	gs := agedVoyage(t, 60)
	gs.company.Profile.Decades = [decades]milestone{{weatherEye, 0}, {teacher, badKnee}, {oldFriend, dimEyes}, {0, oldFever}}
	gs.openDock(gs.adjacentDockTown())
	press(gs, "K", "C", "Y")
	s := gs.currentOverlayScreen()
	if _, rows := gs.overlayPanel(s); s.title != "Your years" || len(rows) != len(s.rows) {
		t.Fatalf("%q shows %d of %d rows", s.title, len(rows), len(s.rows))
	}
	press(gs, "Escape")
	if gs.companyPage != captainPage {
		t.Fatal("Back skipped the captain’s record")
	}
	press(gs, "Escape", "Escape")
	ports := gs.towns.GetTowns()
	for i := range ports {
		gs.openDock(&ports[i])
		gs.openDockPage(dockPageShipwright)
		s := gs.currentOverlayScreen()
		if _, rows := gs.overlayPanel(s); len(rows) != len(s.rows) {
			t.Errorf("%s yard shows %d of %d rows", ports[i].GetName(), len(rows), len(s.rows))
		}
	}
}
