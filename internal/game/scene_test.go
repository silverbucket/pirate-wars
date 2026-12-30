package game

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

// readScene lets the page finish arriving, then turns to the next choice.
func readScene(gs *GameState) {
	gs.skipPages()
	gs.sceneAge = max(gs.sceneAge, sceneGuard)
}

func pageText(p scenePage) string {
	words := []string{p.kicker, p.title}
	words = append(words, p.lines...)
	for _, c := range p.tally {
		words = append(words, c.label, c.value)
	}
	for _, c := range p.choices {
		words = append(words, c.label, c.note, c.disabled)
	}
	return strings.Join(words, "\n")
}

func sink(t *testing.T, fort bool) *GameState {
	t.Helper()
	gs := seaBattle(t)
	gs.hold.Cargo.Add(gs.quarry().TraderGood(), 3)
	endBattle(gs, func(you, _ *rules.After) { you.H, you.Outcome = 0, rules.Sunk })
	if fort { // from a save made when forts joined in
		gs.scene.Battle.Fort = gs.adjacentDockTown().GetName()
	}
	if ViewType != world.ViewTypeScene || gs.scene.Kind != defeatScene || gs.flagship.H != 0 {
		t.Fatalf("no defeat scene: view %d, scene %q, damage %d", ViewType, gs.scene.Kind, gs.flagship.Damage())
	}
	return gs
}

func strike(t *testing.T) *GameState {
	t.Helper()
	gs := seaBattle(t)
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Struck })
	if ViewType != world.ViewTypeScene || gs.scene.Kind != victoryScene || gs.pursuit != (pursuit{}) {
		t.Fatal("no victory scene")
	}
	return gs
}

func TestDefeatNamesTheWinner(t *testing.T) {
	gs := sink(t, false)
	r := gs.scene.Battle
	rival := gs.npcs.GetByID(r.Rival)
	first := pageText(gs.currentScenePage())
	for _, fact := range []string{rival.GetName(), rival.GetFlag() + " merchant", r.Place, r.prize()} {
		if !strings.Contains(first, fact) {
			t.Errorf("defeat leaves out %q:\n%s", fact, first)
		}
	}
	if strings.Contains(first, "shoal") || !strings.Contains(string(gs.history[len(gs.history)-1].Event), rival.GetName()) {
		t.Error("wrong cause of loss")
	}
	readScene(gs)
	cost := pageText(gs.currentScenePage())
	for _, fact := range []string{gs.holdList(), fmt.Sprintf("%dg", gs.hold.Gold), fmt.Sprint(gs.company.aboardHands()), gs.rollCaller()} {
		if !strings.Contains(cost, fact) {
			t.Errorf("cost leaves out %q:\n%s", fact, cost)
		}
	}

	gs.company.Officers = nil
	if page := gs.currentScenePage(); !strings.Contains(pageText(page), "An old hand") || page.face != gs.captainFace() {
		t.Error("a ship without officers needs somebody to read the muster")
	}

	fort := sink(t, true)
	text := pageText(fort.currentScenePage())
	if !strings.Contains(text, "guns of "+fort.scene.Battle.Fort) || !strings.Contains(text, fort.scene.Battle.Captain) {
		t.Error("the fort sank you, but the scene does not say so:\n" + text)
	}
}

// Winning and losing happen to you, so the portrait is yours. Any portrait in a
// scene says who it is.
func TestScenesShowWhoYouAre(t *testing.T) {
	lost, won := sink(t, false), strike(t)
	readScene(lost)
	for _, gs := range []*GameState{lost, won} {
		page := gs.currentScenePage()
		name, role := gs.whoseFace(int(page.face - portraitIcon))
		if name != "You" || role != "Captain "+gs.company.Captain {
			t.Errorf("%s shows %q, %q", gs.scene.Kind, name, role)
		}
		h := gs.company.spokesman()
		if want := firstName(h.Name) + ", your " + strings.ToLower(string(h.Post)) + ","; !strings.Contains(pageText(page), want) {
			t.Errorf("%s does not say who reads the roll:\n%s", gs.scene.Kind, pageText(page))
		}
		name, role = gs.whoseFace(gs.face(h.Home + 1))
		if name != h.Name || role != "Your "+strings.ToLower(string(h.Post)) {
			t.Errorf("officer reads as %q, %q", name, role)
		}
	}
}

func TestOtherLossesKeepTheirCause(t *testing.T) {
	gs := seaBattle(t)
	endBattle(gs, nil)
	gs.flagship.H = 0
	gs.checkLoss()
	if ViewType != world.ViewTypeLoss || !strings.Contains(gs.lossScreen().rows[0].text, "shoals") {
		t.Fatal("a wreck no longer blames the shoals")
	}
	gs.foundered = true
	gs.checkLoss()
	if !strings.Contains(gs.lossScreen().rows[0].text, "squall") {
		t.Fatal("a squall is blamed on the shoals")
	}
}

func TestDefeatMenusReturnToTheScene(t *testing.T) {
	gs := sink(t, false)
	for _, env := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(env, t.TempDir())
	}
	readScene(gs)
	tick := gs.clock.CurrentTick()
	for _, keys := range [][]string{{"1"}, {"2"}, {"3"}, {"Up", "Up", "Enter", "Escape"}, {"Up", "Enter", "Escape"}, {"ctrl+q", "Escape"}} {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
		gs.handleKeyPress("Space")
		gs.processTick()
		if ViewType != world.ViewTypeScene || gs.scene.Page != 1 || gs.clock.CurrentTick() != tick {
			t.Fatalf("%v left the defeat", keys)
		}
	}
	touch(t, gs, "Keep this captain")
	if ViewType != world.ViewTypeLoss || gs.inScene() || gs.loss.months != 8 {
		t.Fatal("rescue terms missing after battle")
	}
}

func TestVictoryAnswers(t *testing.T) {
	for key, want := range map[string]struct {
		cargo, morale int
		response      npc.DemandResponse
	}{"1": {0, 0, npc.Claimed}, "2": {-1, 1, npc.Claimed}, "3": {0, 0, npc.SafePassage}} {
		gs := strike(t)
		cargo, morale, share := gs.hold.Cargo.Total(), gs.stores.Morale, gs.scene.Battle.Share
		if key == "3" {
			share = 0
		}
		readScene(gs)
		gs.handleKeyPress(key)
		rival := gs.npcs.GetByID(gs.scene.Battle.Rival)
		if gs.scene.Page != 2 || rival.Response() != want.response || gs.hold.Cargo.Total() != cargo+share+want.cargo || (gs.stores.Morale > morale) != (want.morale > 0) {
			t.Errorf("answer %s: page %d, response %d, cargo %d → %d", key, gs.scene.Page, rival.Response(), cargo, gs.hold.Cargo.Total())
		}
		entries := len(gs.history)
		readScene(gs)
		if ViewType != world.ViewTypeMainMap || gs.inScene() || !gs.paused || len(gs.history) != entries {
			t.Errorf("answer %s did not return to a paused sea", key)
		}
	}
}

func TestSceneInput(t *testing.T) {
	gs := strike(t)
	gs.sceneAge = 0
	gs.handleKeyPress("Enter")
	if gs.scene.Page != 0 || gs.sceneAge < gs.currentScenePage().revealed() {
		t.Fatal("Enter must finish the page before turning it")
	}
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("1") // A sail key pressed a moment too late.
	if gs.scene.Page != 1 || len(gs.scene.Answers) != 0 {
		t.Fatal("a stray key answered for the captain")
	}
	gs.skipPages()
	if gs.scene.Page != 1 {
		t.Fatal("holding Enter skipped a choice")
	}
	gs.handleKeyPress("Enter")
	if gs.scene.Page != 1 || gs.menuFocus != gs.buttons[0].rect {
		t.Fatal("the first Enter should only highlight")
	}
	gs.handleKeyPress("Up")
	if gs.menuFocus != gs.buttons[len(gs.buttons)-1].rect {
		t.Fatal("selection does not wrap")
	}
	gs.handleKeyPress("Up")
	gs.handleKeyPress("Enter")
	if !slices.Equal(gs.scene.Answers, []string{"release"}) {
		t.Fatal(gs.scene.Answers)
	}
	gs.skipPages()

	gs = strike(t)
	readScene(gs)
	at := gs.buttons[0].rect.Min
	gs.tap(at.X+5, at.Y+5)
	if !slices.Equal(gs.scene.Answers, []string{"take"}) {
		t.Fatal("click ignored")
	}
	gs.sceneAge = 1000
	at = gs.buttons[0].rect.Min
	gs.tap(at.X+5, at.Y+5)
	if gs.inScene() {
		t.Fatal("Continue ignored")
	}
}

func TestSceneSurvivesReload(t *testing.T) {
	check := func(gs *GameState) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "scene")
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
		open, text, cargo, history := gs.scene.clone(), pageText(gs.currentScenePage()), gs.hold.Cargo, len(gs.history)
		if err := gs.loadVoyage(path); err != nil {
			t.Fatalf("%s page %d: %v", open.Kind, open.Page, err)
		}
		ViewType = gs.seaView()
		gs.refreshActionBar()
		if ViewType != world.ViewTypeScene || !reflect.DeepEqual(gs.scene, open) || pageText(gs.currentScenePage()) != text || gs.hold.Cargo != cargo || len(gs.history) != history {
			t.Fatalf("%s page %d changed on load", open.Kind, open.Page)
		}
	}
	gs := sink(t, false)
	check(gs)
	readScene(gs)
	check(gs)

	gs = strike(t)
	check(gs)
	readScene(gs)
	check(gs)
	gs.sceneAge = sceneGuard
	cargo := gs.hold.Cargo.Total()
	gs.handleKeyPress("1")
	check(gs)
	if gs.hold.Cargo.Total() != cargo+gs.scene.Battle.Share {
		t.Fatal("prize taken twice, or not at all")
	}
}

func TestDamagedSceneRejected(t *testing.T) {
	gs := strike(t)
	good := gs.snapshot()
	for name, spoil := range map[string]func(*scene){
		"kind":     func(s *scene) { s.Kind = "parade" },
		"page":     func(s *scene) { s.Page = victoryPages },
		"unpaid":   func(s *scene) { s.Page = 2 },
		"answered": func(s *scene) { s.Page, s.Answers = 2, []string{"take"} },
		"rival":    func(s *scene) { s.Battle.Rival = "nobody" },
		"wording":  func(s *scene) { s.Picks["roll"] = 99 },
		"defeat":   func(s *scene) { s.Kind = defeatScene },
		"flag":     func(s *scene) { s.Battle.Flag = "" },
	} {
		bad := good
		open := good.Scene.clone()
		spoil(&open)
		bad.Scene = &open
		if _, err := bad.restore(gs.logger); err == nil {
			t.Errorf("accepted a scene with a bad %s", name)
		}
	}
	bad := good
	bad.Scene, bad.Flagship.H = nil, 0
	if _, err := bad.restore(gs.logger); err == nil {
		t.Error("accepted a sunk ship without its scene")
	}
}

func TestWordingDoesNotRepeat(t *testing.T) {
	gs := seaBattle(t)
	var picks []int
	for range 9 {
		picks = append(picks, gs.wording("roll", len(rollLines)))
	}
	for i := 2; i < len(picks); i++ {
		if picks[i] == picks[i-1] || picks[i] == picks[i-2] {
			t.Fatal("repeated within two battles", picks)
		}
	}
}

// longestCaptains returns the widest names the world can generate.
func longestCaptains(n int) []string {
	rng := rand.New(rand.NewPCG(1, 1))
	seen := map[string]bool{}
	for range 60000 {
		seen[common.GenerateCaptainName(rng)] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) })
	return append(names[:n], names[len(names)-n:]...)
}

func checkFit(t *testing.T, p scenePage) {
	t.Helper()
	l := p.layout()
	width := sceneRight - l.left
	if l.top < sceneTop || len(l.title) > 2 {
		t.Errorf("page overflows at %d with %d title lines: %s", l.top, len(l.title), p.title)
	}
	fits := func(what, s string, w int, room int) {
		t.Helper()
		if w > room {
			t.Errorf("%s is %d wide in %d: %s", what, w, room, s)
		}
	}
	for _, line := range l.title {
		fits("title", line, gfx.TextWidthFace(line, l.titleFace), width)
	}
	words := 0
	for i, wrapped := range l.lines {
		words += len(strings.Fields(p.lines[i]))
		for _, line := range wrapped {
			fits("line", line, gfx.TextWidthFace(line, gfx.FaceStory()), width)
		}
	}
	if words > 62 { // 45 written, plus the room a long name takes.
		t.Errorf("%d words before the choices on %q", words, p.title)
	}
	if n := len(p.tally); n > 0 {
		for _, cell := range p.tally {
			fits("tally", cell.value, gfx.TextWidthFace(cell.value, tallyFace(cell.value, width/n-16)), width/n-16)
			fits("tally label", cell.label, gfx.TextWidthFace(cell.label, gfx.FaceMicro()), width/n-16)
		}
		if bottom := l.tallyTop + sceneTallyHeight; bottom > l.rows[0].Min.Y {
			t.Errorf("tally ends at %d over the first choice at %d on %q", bottom, l.rows[0].Min.Y, p.title)
		}
	}
	for _, c := range p.choices {
		note := max(gfx.TextWidthFace(c.note, gfx.FaceHeading()), gfx.TextWidthFace(c.disabled, gfx.FaceHeading()))
		fits("choice", c.label+c.note, 52+gfx.TextWidthFace(c.label, gfx.FaceTitle())+30+note+16, width)
	}
}

func TestSceneTextFits(t *testing.T) {
	lost, won := sink(t, true), strike(t)
	place := ""
	for _, port := range won.towns.GetTowns() {
		if name := "north-west of " + port.GetName(); len(name) > len(place) {
			place = name
		}
	}
	for _, name := range longestCaptains(25) {
		for i := range 3 {
			for _, gs := range []*GameState{lost, won} {
				b := &gs.scene.Battle
				b.Captain, b.Place, b.Flag, b.Share, b.Hull, b.Hurt = name, place, "English", 12, 99, 88
				for slot := range gs.scene.Picks {
					gs.scene.Picks[slot] = i
				}
			}
			for _, fort := range []string{"", strings.TrimPrefix(place, "north-west of ")} {
				lost.scene.Battle.Fort = fort
				lost.scene.Page = 0
				checkFit(t, lost.currentScenePage())
			}
			for _, loss := range []rules.Outcome{rules.Struck, rules.Captured} {
				lost.scene.Battle.Fort, lost.scene.Battle.Loss = "", string(loss)
				checkFit(t, lost.currentScenePage())
			}
			lost.scene.Battle.Loss = ""
			lost.scene.Page = 1
			checkFit(t, lost.currentScenePage())
			won.bounty.Ship = won.scene.Battle.Rival
			for _, boarded := range []bool{false, true} {
				won.scene.Battle.Boarded = boarded
				for won.scene.Page = range 2 {
					checkFit(t, won.currentScenePage())
				}
			}
			won.scene.Page = 2
			for _, answer := range []string{"take", "share", "release"} {
				won.scene.Answers = []string{answer}
				checkFit(t, won.currentScenePage())
			}
			won.scene.Answers = nil
		}
	}
}

func TestClickingThroughCannotAnswer(t *testing.T) {
	gs := strike(t)
	gs.sceneAge = 1000
	next := gs.sceneButtons()[0].rect
	gs.sceneButtons()[0].action()
	if gs.scene.Page != 1 {
		t.Fatal("Continue did not turn the page")
	}
	for i, b := range gs.sceneButtons() {
		if b.rect.Overlaps(next) {
			t.Errorf("choice %d sits where Continue was", i+1)
		}
	}
	gs.sceneAge = sceneGuard + 1
	gs.sceneButtons()[2].action()
	if gs.scene.Page != 1 || len(gs.scene.Answers) != 0 {
		t.Fatal("a click answered a page that was still appearing")
	}
	gs.sceneButtons()[2].action()
	if gs.scene.Page != 2 {
		t.Fatal("a click on a finished page did nothing")
	}
}

// The way back from a defeat is the battle's first moment or the last port.
func TestDefeatOffersSavesThatExist(t *testing.T) {
	keepView(t)
	gs := sink(t, false)
	readScene(gs)
	if gs.currentScenePage().choices[0].disabled == "" {
		t.Fatal("offers a save that does not exist")
	}
	dir := t.TempDir()
	gs = atTitle(t, dir, 1)
	gs.handleKeyPress("B")
	gs.handleKeyPress("O")
	gs.saves.left = true
	gs.autosave()
	start := gs.snapshot()
	before := files(t, dir)
	lose := func() {
		endBattle(gs, func(you, _ *rules.After) { you.H, you.Outcome = 0, rules.Sunk })
		gs.autosave()
		_ = gs.saveAway()
		readScene(gs)
		if ViewType != world.ViewTypeScene || !reflect.DeepEqual(files(t, dir), before) {
			t.Fatal("the defeat replaced a save")
		}
	}
	lose()
	touch(t, gs, "Go back to your last save")
	if !gs.fighting() || !reflect.DeepEqual(gs.snapshot(), start) {
		t.Fatal("did not go back to the start of the battle")
	}
	lose()
	touch(t, gs, "Go back to your last harbour")
	if !gs.inScene() || !strings.Contains(gs.activeNotice(), "again to confirm") {
		t.Fatalf("said %q", gs.activeNotice())
	}
	touch(t, gs, "Go back to your last harbour")
	if gs.inScene() || !gs.fighting() { // This save left port already fighting.
		t.Fatal("did not go back to port")
	}
}

func TestVictorySceneContinuesFromTheTitle(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := strike(t)
	gs.saves = careerSaves{dir: dir, started: true}
	for page := range victoryPages {
		gs.autosave()
		again := atTitle(t, dir, 1)
		press(again, "Enter")
		if ViewType != world.ViewTypeScene || again.scene.Page != page || !reflect.DeepEqual(again.snapshot(), gs.snapshot()) {
			t.Fatalf("page %d did not come back", page)
		}
		gs.sceneAge = 1000
		if len(gs.currentScenePage().choices) > 0 {
			gs.handleKeyPress("1")
		} else {
			gs.turnPage()
		}
	}
}
