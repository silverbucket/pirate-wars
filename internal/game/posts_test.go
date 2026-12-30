package game

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// givePost changes a post the way a player does, from the crew screen.
func givePost(gs *GameState, index int, post assignment) {
	gs.handleKeyPress("K")
	gs.selectOfficer(index)
	gs.handleKeyPress("P")
	choice := slices.Index(posts[:], post) + 1
	if post == "" {
		choice = len(posts) + 1
	}
	gs.handleKeyPress(fmt.Sprint(choice))
	gs.handleKeyPress("K")
}

func crewVoyage(t *testing.T, officers int) *GameState {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers = append(gs.company.Officers, gs.recruits[:officers-1]...)
	return gs
}

func postMap(c *shipCompany) map[assignment]string {
	held := map[assignment]string{}
	for _, h := range c.Officers {
		if h.Post != "" {
			held[h.Post] = h.Name
		}
	}
	return held
}

func TestOldPostsMapToExactlyOneNewPost(t *testing.T) {
	want := map[assignment]assignment{
		"Navigator": navigator, "Helmsman": navigator, "Lookout": navigator,
		"Master gunner": gunner,
		"Boatswain":     bosun, "Carpenter": bosun,
		"First mate": firstMate, "Master-at-arms": firstMate,
		"Quartermaster": quartermaster, "Cook": quartermaster, "Surgeon": quartermaster,
	}
	if len(postFor) != len(want) {
		t.Fatalf("%d old posts mapped, want %d", len(postFor), len(want))
	}
	filled := map[assignment]bool{}
	for old, post := range want {
		if postFor[old] != post {
			t.Errorf("%s became %q, want %s", old, postFor[old], post)
		}
		filled[post] = true
	}
	if len(filled) != len(posts) {
		t.Fatal("a new post has no old equivalent")
	}
	// Load every old station as the only one aboard.
	for _, station := range oldStations {
		data := fmt.Sprintf(`{"Officer":{"Name":"Ann","Home":0},"Companions":[{"Name":"Bo","Home":1,"Station":%q}],"Duty":"Navigator"}`, station)
		var c shipCompany
		if err := json.Unmarshal([]byte(data), &c); err != nil {
			t.Fatal(err)
		}
		post := want[station]
		if post == navigator {
			post = "" // The first officer already steers.
		}
		if c.hero(0).Post != navigator || c.hero(1).Post != post {
			t.Errorf("%s loaded as %q and %q", station, c.hero(0).Post, c.hero(1).Post)
		}
	}
}

// testdata/voyage-08a4d1d.sav was written by the game just before the five
// posts. Its watch had a Quartermaster, a separate helmsman and all six
// specialists, so it has more filled posts than a sloop now holds.
func TestSaveWithEightOldPostsLoads(t *testing.T) {
	gs := crewVoyage(t, 1)
	// The Classic chart cannot be sailed here. Exercise the old watch decoder directly.
	raw, err := os.ReadFile("testdata/voyage-08a4d1d.sav")
	if err != nil {
		t.Fatal(err)
	}
	var old struct{ Company shipCompany }
	if err := json.Unmarshal(raw[sha256.Size:], &old); err != nil {
		t.Fatal(err)
	}
	gs.company = old.Company
	c := &gs.company
	held := postMap(c)
	if len(c.Officers) != 7 || len(held) != sloopPosts || held[quartermaster] != "Hailey Xensor" || held[navigator] != "Asema Shallows" || held[bosun] != "Rackham Hoplonton" {
		t.Fatalf("loaded %d officers with posts %v", len(c.Officers), held)
	}
	if !c.hasGlass() || c.hero(6).XP != 5 || !c.hero(6).FavorDone {
		t.Fatal("lost gear or service")
	}
	if c.Experience != startExperience {
		t.Fatal("hands from an old voyage should start Able")
	}
	data, err := json.Marshal(c)
	var loaded shipCompany
	if err != nil || json.Unmarshal(data, &loaded) != nil || len(postMap(&loaded)) != sloopPosts {
		t.Fatal("changed on second save")
	}
	// Officers beyond the sloop's places stay, but nobody else can join.
	if c.berthReason() == "" {
		t.Fatal("hired into a crowded ship")
	}
	gs.handleKeyPress("Space")
	gs.handleKeyPress("K")
	for range 20 {
		checkChoiceLayout(t, gs, gs.crewScreen())
		gs.handleKeyPress("Right")
	}
}

func TestPostsNeverExceedTheHull(t *testing.T) {
	gs := crewVoyage(t, 7)
	c := &gs.company
	for i, post := range posts[1:] {
		givePost(gs, i+1, post)
		if n := c.postsHeld(); n > c.postLimit() || !c.valid() {
			t.Fatalf("%d posts on a hull with %d", n, c.postLimit())
		}
	}
	if len(postMap(c)) != sloopPosts || c.hero(3).Post != "" {
		t.Fatal("filled a fourth post", postMap(c))
	}
	c.hero(3).Post = firstMate
	if c.valid() {
		t.Fatal("accepted four posts on a sloop")
	}
	c.hero(3).Post = gunner
	if c.valid() {
		t.Fatal("accepted two Gunners")
	}
	c.hero(3).Post = ""
	if !c.valid() {
		t.Fatal("rejected a full sloop")
	}

	// A full ship can still swap, with or without a post on both sides.
	givePost(gs, 0, gunner)
	if c.hero(0).Post != gunner || c.hero(1).Post != navigator {
		t.Fatal("two officers should trade posts", postMap(c))
	}
	givePost(gs, 4, bosun)
	if c.hero(4).Post != bosun || c.hero(2).Post != "" || c.postsHeld() != sloopPosts {
		t.Fatal("an officer without a post should be able to relieve one", postMap(c))
	}
	givePost(gs, 4, "")
	givePost(gs, 3, quartermaster)
	if c.hero(3).Post != quartermaster || c.postsHeld() != sloopPosts {
		t.Fatal("could not use the place that came free", postMap(c))
	}
}

func TestOfficerWaitsAshoreAndComesBack(t *testing.T) {
	gs := crewVoyage(t, 3)
	c := &gs.company
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	givePost(gs, 1, bosun)
	c.hero(1).XP, c.hero(1).FavorDone = 4, true
	hero := *c.hero(1)
	press("Enter", "H")
	if gs.canHire(gs.recruits[5]) && c.berthReason() == "" {
		t.Fatal("a sloop holds three officers")
	}
	press("K")
	gs.openPerson(1)
	checkChoiceLayout(t, gs, gs.crewScreen())
	press("W")
	if len(c.Officers) != 2 || c.holder(bosun) != nil || len(c.Ashore) != 1 || c.berthReason() != "" || c.favors() != 1 {
		t.Fatal("officer did not step ashore with their history")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs, c = loaded, &loaded.company
	ViewType = world.ViewTypeMainMap
	press("Space", "K")
	toAshore := func() {
		for !gs.selectedCard().ashore {
			press("Right")
		}
	}
	toAshore()
	press("Enter")
	if len(c.Ashore) != 1 || gs.notice.text == "" {
		t.Fatal("fetched an officer from the open sea")
	}
	press("K", "Enter", "K")
	toAshore()
	checkChoiceLayout(t, gs, gs.crewScreen())
	gold := gs.hold.Gold
	press("Enter")
	if len(c.Officers) != 3 || *c.hero(2) != hero || len(c.Ashore) != 0 || gs.hold.Gold != gold {
		t.Fatalf("came back changed: %+v", c.hero(2))
	}
	bad := gs.snapshot()
	bad.Company.Ashore = []ashoreOfficer{{Officer: hero, Port: gs.dockTown.GetID()}}
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted one officer in two places")
	}
}

func TestShipWithoutOfficers(t *testing.T) {
	gs := crewVoyage(t, 1)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("Enter", "K", "Enter", "W")
	if len(gs.company.Officers) != 0 {
		t.Fatal("the last officer should be able to go ashore")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	press("F", "Left", "Right", "W", "L", "Y", "K")
	press("S", "L", "N", "D", "Escape", "Escape")
	press("Escape", "K", "Enter")
	if gs.companyPage != postPage {
		t.Fatal("an empty post should open the picker")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	press("Enter", "1", "Down", "Escape", "P", "Escape", "X", "Space", "Right", "Left", "K", "2", "N")
	for range 3 * economy.TicksPerMonth {
		gs.processTick()
		if ViewType != world.ViewTypeMainMap {
			press("P", "V", "R", "Escape")
		}
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
}

func TestSharpEyesFollowTheNavigator(t *testing.T) {
	gs := crewVoyage(t, 2)
	c := &gs.company
	if c.eyeRange() != 7 {
		t.Fatal("a Navigator should see farther")
	}
	givePost(gs, 0, gunner)
	if c.eyeRange() != 5 || c.helmsman() != nil {
		t.Fatal("sight stayed with the person instead of the post")
	}
}

func TestCrewCardsSayWhoDoesWhat(t *testing.T) {
	gs := crewVoyage(t, 3)
	givePost(gs, 1, firstMate)
	seen := map[assignment]bool{}
	for _, card := range gs.crewCardList()[:len(posts)] {
		seen[card.post] = true
		if (gs.company.holder(card.post) == nil) != (card.hero == nil) || postJob(card.post) == "" || vacancy(card.post) == "" {
			t.Fatal("wrong card for", card.post)
		}
	}
	if len(seen) != len(posts) {
		t.Fatal("missing a post")
	}
	for _, post := range posts {
		if work := gs.postWork(post, gs.company.hero(0)); work == "" || strings.Contains(work, "%!") {
			t.Fatal(post, work)
		}
	}
}

func TestSecondLetterFollowsTheQuartermaster(t *testing.T) {
	gs := crewVoyage(t, 3)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	c := &gs.company
	c.hero(1).Share, c.hero(2).Share = 2, 4
	givePost(gs, 1, quartermaster)
	press("Enter")
	local := gs.job
	press("O", "O")
	theirs := gs.job
	if theirs.broker != c.hero(1).Home+1 {
		t.Fatal("no third letter")
	}
	for _, row := range gs.courierRows() {
		for _, b := range row.buttons {
			if b.label == "Other letter (O)" && gfx.TextWidthFace(row.text, gfx.FaceBody()) > 480 {
				t.Fatal("the other letter is cut off:", row.text)
			}
		}
	}
	press("K")
	gs.openPerson(1)
	press("W", "K")
	if gs.job != local {
		t.Fatal("kept a letter whose Quartermaster went ashore")
	}
	press("K")
	for !gs.selectedCard().ashore {
		press("Right")
	}
	press("Enter", "K")
	if c.holder(quartermaster) == nil || gs.job != local {
		t.Fatal("came back without the free post")
	}
	press("O", "O")
	if gs.job != theirs {
		t.Fatal("their letter did not come back with them")
	}
	press("O", "Escape")
	givePost(gs, 1, quartermaster) // The other officer moved up a place.
	press("Enter", "O", "O")
	if gs.job.reward != theirs.reward-2 {
		t.Fatalf("a new Quartermaster should keep their own share: %+v", gs.job)
	}
}

func TestChooseAmongOfficersWaitingInOnePort(t *testing.T) {
	gs := crewVoyage(t, 3)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("Enter", "K", "Enter", "W", "Right")
	gs.openPerson(0)
	press("W")
	c := &gs.company
	if len(c.Ashore) != 2 || len(c.Officers) != 1 {
		t.Fatal("setup")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	second := c.Ashore[1].Officer.Name
	for gs.selectedCard().hero == nil || gs.selectedCard().hero.Name != second {
		press("Right")
	}
	press("Enter")
	if len(c.Officers) != 2 || c.hero(1).Name != second {
		t.Fatal("could not choose who comes back")
	}
}

// Everything a captain can do with the crew works from any port page, and the
// screen closes back to that page.
func TestCrewScreenInPort(t *testing.T) {
	gs := crewVoyage(t, 2)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	gs.notice.text = ""
	press("Enter")
	letters := gs.offers
	for _, tc := range []struct {
		key  string
		page dockPage
	}{{"", dockPageMenu}, {"H", dockPageRecruit}, {"M", dockPageMerchant}, {"T", dockPageTavern}, {"S", dockPageShipwright}, {"U", dockPageStores}} {
		if tc.key != "" {
			press(tc.key)
		}
		tick := gs.clock.CurrentTick()
		press("K")
		if ViewType != world.ViewTypeCrew || gs.companyPage != crewPage {
			t.Fatal("K did not open the crew from port page", tc.page)
		}
		checkChoiceLayout(t, gs, gs.crewScreen())
		press("Escape")
		if ViewType != world.ViewTypeDock || gs.dockPage != tc.page || gs.clock.CurrentTick() != tick {
			t.Fatal("did not come back to port page", tc.page)
		}
	}
	if gs.offers != letters {
		t.Fatal("looking at the crew changed the letters on the quay")
	}

	h := gs.company.hero(1)
	h.Home = gs.localRecruit().Home
	press("K")
	gs.openPerson(1)
	checkChoiceLayout(t, gs, gs.crewScreen())
	press("P", "3")
	if gs.company.holder(bosun) != gs.company.hero(1) {
		t.Fatal("could not change a post in port")
	}
	gs.openPerson(1)
	press("L", "Escape")
	if gs.companyPage != personPage || len(gs.company.Officers) != 2 {
		t.Fatal("keeping them should return to their page")
	}
	press("K", "Escape", "Escape")
	if ViewType != world.ViewTypeMainMap {
		t.Fatal("could not sail")
	}

	// The favor needs only the goods, not a quay.
	press("K")
	gs.openPerson(1)
	press("F")
	if gs.company.hero(1).FavorDone {
		t.Fatal("gave goods the ship does not have")
	}
	_, good := gs.company.hero(1).favor()
	gs.hold.Cargo.Add(good, 1)
	press("W", "L")
	touch(t, gs, "Give 1 ")
	if !gs.company.hero(1).FavorDone || gs.companyPage != personPage || len(gs.company.Officers) != 2 {
		t.Fatal("wrong orders at sea")
	}
	press("K")
	if ViewType != world.ViewTypeMainMap {
		t.Fatal("K should return to the helm at sea")
	}
}
