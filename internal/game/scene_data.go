package game

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

const (
	defeatScene  sceneKind = "defeat"
	victoryScene sceneKind = "victory"

	defeatPages  = 2
	victoryPages = 3

	// Ports this close give their name to the water. Farther out, say which way.
	offPort = 8
)

// battleReport keeps the facts a battle scene states, as they were when the
// guns stopped.
type battleReport struct {
	Rival    string // Opposing ship ID.
	HeldFire bool   `json:",omitempty"` // You won without firing a gun.
	Boarded  bool   `json:",omitempty"` // Took the merchant by force on deck.
	Pirate   bool   `json:",omitempty"` // Calling, independent of the flag.
	Law      bool   `json:",omitempty"` // A patrol, or customs.
	Captain  string
	Flag     string
	Place    string
	Fort     string // The port whose fort landed the last shot, if one did.
	Good     economy.Good
	Share    int    // What was demanded.
	Crates   int    `json:",omitempty"` // What a patrol took from your hold, or the stolen crates customs found.
	Sale     bool   `json:",omitempty"` // Customs caught you at the merchant, not smuggling.
	Hull     int    // What the guns cost you.
	Hurt     int    // Hands wounded.
	Loss     string `json:",omitempty"` // How you lost a ship that still floats.
	Yielded  bool   `json:",omitempty"` // You gave up before a shot was fired.
}

// One painting for each mood. Crops leave out the skull flags on the deck and
// the fort, since neither the captain nor the port need be pirates.
var (
	shipGraves   = painting{sheet: "harbor", tile: 2, crop: image.Rect(330, 226, 764, 498), tint: [3]float32{.5, .56, .74}}
	fortAtNight  = painting{sheet: "island", tile: 2, crop: image.Rect(250, 90, 764, 411)}
	emptyBunks   = painting{sheet: "ship", tile: 2, tint: [3]float32{.44, .54, .72}}
	eveningDeck  = painting{sheet: "ship", tile: 1, crop: image.Rect(236, 40, 764, 370)}
	wheelAndSail = painting{sheet: "ship", tile: 3, tint: [3]float32{1, .84, .7}}
)

func (gs *GameState) reportBattle(ship *npc.Npc) battleReport {
	return battleReport{
		Rival: ship.GetID(), Pirate: ship.GetType() == "Pirate", Law: ship.GetType() == "Patrol", Captain: ship.GetName(), Flag: ship.GetFlag(), Place: gs.placeName(gs.player.GetPos()),
		Good: ship.TraderGood(), Share: gs.prizeSize(ship),
	}
}

// placeName reads as part of a sentence, such as "off Crown Reef".
func (gs *GameState) placeName(at common.Coordinates) string {
	var nearest *town.Town
	best := math.Inf(1)
	for _, port := range gs.towns.GetTowns() {
		p := port.GetPos()
		if d := math.Hypot(float64(at.X-p.X), float64(at.Y-p.Y)); d < best {
			best, nearest = d, &port
		}
	}
	if nearest == nil {
		return "in open water"
	}
	if best <= offPort {
		return "off " + nearest.GetName()
	}
	return bearingWords(nearest.GetPos(), at) + " of " + nearest.GetName()
}

// a Dutch merchant, an English merchant.
func (r battleReport) vessel() string {
	article := "a "
	if strings.ContainsRune("AEIOU", rune(r.Flag[0])) {
		article = "an "
	}
	return article + r.Flag + " merchant"
}

func (r battleReport) prize() string {
	return fmt.Sprintf("%d %s", r.Share, strings.ToLower(r.Good.Label()))
}

// The paintings keep their own light, so the page gives the day and no hour.
func (gs *GameState) sceneMoment(place string) string {
	return strings.ToUpper(place + "   ·   " + gs.clock.Date().Full())
}

// captainFace is yours. A page about what happened to you shows you, even when
// an officer does the talking.
func (gs *GameState) captainFace() menuIcon {
	return portraitIcon + menuIcon(gs.face(gs.company.Command.ID))
}

// rollCaller names whoever reads the muster. A ship can sail without officers.
func (gs *GameState) rollCaller() string {
	if h := gs.company.spokesman(); h != nil {
		return firstName(h.Name)
	}
	return "An old hand"
}

// rollCall says who the officer is the first time a line names them.
func (gs *GameState) rollCall(line string) string {
	who := gs.rollCaller()
	if h := gs.company.spokesman(); h != nil {
		line = strings.Replace(line, "{officer}", who+", "+h.yourPost()+",", 1)
	}
	return strings.ReplaceAll(line, "{officer}", who)
}

// yourPost says what somebody is to you, such as your navigator.
func (h *officer) yourPost() string {
	if h.Post == "" {
		return "your officer"
	}
	return "your " + strings.ToLower(string(h.Post))
}

func firstName(name string) string {
	first, _, _ := strings.Cut(name, " ")
	return first
}

func sentence(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// ---- Losing ----

var (
	sinkingLines = [...]string{
		"The pumps kept up until they didn’t. After that there was only the question of which side she’d lie on.",
		"Your ship went by the bow with her colours still up. Nobody had thought to cut them down.",
		"Somebody was still loading when the deck went. You could hear them counting.",
	}
	reckoningLines = [...]string{
		"{officer} reads the muster to a dark shore and stops after each name, in case.",
		"{officer} has the muster book. It is the only thing that came away dry.",
		"{officer} starts the list twice. The second time they get to the end of it.",
	}
)

func (gs *GameState) defeatScene(r battleReport) scene {
	return scene{Kind: defeatScene, Battle: r, Picks: map[string]int{
		"sinking":   gs.wording("sinking", len(sinkingLines)),
		"reckoning": gs.wording("reckoning", len(reckoningLines)),
	}}
}

func (gs *GameState) validDefeat() bool {
	s := gs.scene
	return (gs.flagship.H <= 0) == (s.Battle.Loss == "") && len(s.Answers) == 0 && s.Battle.valid() && gs.npcs.GetByID(s.Battle.Rival) != nil &&
		s.picked("sinking", len(sinkingLines)) && s.picked("reckoning", len(reckoningLines))
}

func (r battleReport) valid() bool {
	return r.Captain != "" && r.Flag != "" && r.Place != "" && r.Share >= 0 && r.Hull >= 0 && r.Hurt >= 0 && r.Crates >= 0 && slices.Contains(economy.AllGoods, r.Good)
}

func (s scene) picked(slot string, variants int) bool {
	i, ok := s.Picks[slot]
	return ok && i >= 0 && i < variants
}

func (gs *GameState) defeatPage() scenePage {
	s := gs.scene
	r := s.Battle
	if s.Page == 0 {
		p := scenePage{
			art: shipGraves, kicker: gs.sceneMoment(r.Place), title: r.Captain + " sank you", hold: 50,
			lines: []string{
				sinkingLines[s.Picks["sinking"]],
				fmt.Sprintf("The wreck lies %s. %s put her there, in %s, over the %s you wanted.", r.Place, r.Captain, r.vessel(), r.prize()),
			},
		}
		if r.Loss != "" {
			p.art, p.title = eveningDeck, "You surrendered to "+r.Captain
			p.lines[0] = "Your colours come down. Nobody on deck looks at anybody else."
			if r.Loss == string(rules.Captured) {
				p.title = r.Captain + " took your ship"
				p.lines[0] = "Their crew have the deck. Somebody hands your sword over the rail."
			}
			p.lines[1] = fmt.Sprintf("It happened %s, over the %s you wanted. They keep the ship. You and your people keep your lives.", r.Place, r.prize())
		}
		if r.Pirate {
			p.lines[1] = "The wreck lies " + r.Place + ". " + r.Captain + " wanted our cargo. The sea took all of it."
			if r.Loss != "" {
				p.lines[1] = "They leave us " + r.Place + " with a water keg and a scrap of sail. We watch our ship go over the horizon."
			}
		}
		if r.Law {
			p.lines[1] = "The wreck lies " + r.Place + ". " + r.Captain + " is already sailing home."
			if r.Loss != "" {
				p.lines[1] = "It happened " + r.Place + ". " + r.Captain + " keeps your ship. You and your people keep your lives, for the court."
			}
		}
		if r.Fort != "" {
			p.art = fortAtNight
			p.title = "The guns of " + r.Fort + " sank you"
			p.lines[1] = fmt.Sprintf("The last shot came from the fort. %s had you under its guns, in %s, over the %s you wanted.", r.Captain, r.vessel(), r.prize())
		}
		return p
	}
	item := lossKeyMap()
	noSave := ""
	if !gs.saves.owns {
		noSave = "No saved voyage"
	}
	lastSave := "As this battle began"
	if r.Yielded {
		lastSave = "As the hunter came alongside"
	}
	return scenePage{
		art: emptyBunks, kicker: "AFTERWARDS", title: "What it cost you", face: gs.captainFace(),
		lines: []string{gs.rollCall(reckoningLines[s.Picks["reckoning"]])},
		tally: []kpiCell{
			{label: "HANDS ON THE MUSTER", value: fmt.Sprint(gs.company.aboardHands())},
			{label: "IN THE HOLD", value: gs.holdList()},
			{label: "IN THE PURSE", value: fmt.Sprintf("%dg", gs.hold.Gold)},
			{label: "THE VOYAGE", value: economy.Span(max(1, gs.clock.CurrentTick()))},
		},
		choices: []sceneChoice{
			{id: "load", label: "Go back to your last save", note: lastSave, disabled: noSave, stay: true, do: func() { item[1].exec(gs) }},
			{id: "harbour", label: "Go back to your last harbour", note: "As you left port", disabled: noSave, stay: true, do: func() { gs.returnToHarbour() }},
			{id: "rescue", label: "Keep this captain", note: "See the terms for a new ship", stay: true, do: func() { gs.loss = gs.battleLoss(r); gs.scene = scene{}; ViewType = world.ViewTypeLoss }},
			{id: "career", label: "Look back on this career", note: "What you made of it", stay: true, do: func() { item[4].exec(gs) }},
			{id: "log", label: "Read the log", note: "How it came to this", stay: true, do: func() { item[0].exec(gs) }},
		},
	}
}

func (gs *GameState) holdList() string {
	var parts []string
	for _, g := range economy.AllGoods {
		if n := gs.hold.Cargo.Amount(g); n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, strings.ToLower(g.Label())))
		}
	}
	if c := gs.hold.Cargo.Parcel; c.Space() > 0 {
		parts = append(parts, c.Kind)
	}
	if len(parts) == 0 {
		return "Nothing"
	}
	return strings.Join(parts, ", ")
}

// ---- Winning ----

var (
	coloursLines = [...]string{
		"Their colours come down, stick halfway, and come down again.",
		"The flag is let go rather than lowered. It takes its time reaching the water.",
		"Somebody over there hauls the colours down hand over hand, as if it were washing.",
	}
	boardingLines = [len(coloursLines)]string{
		"Your colours go up over the stern. A hand on the far side of the deck starts gathering swords.",
		"The last of their crew lay down their blades. Your lookout cheers from across the water.",
		"Your hands have the wheel. Someone ties the two rails together so the wounded can cross.",
	}
	rollLines = [...]string{
		"{officer} reads the roll by the wheel, because the light is better there. Every name answers.",
		"{officer} calls the roll. Every name answers. {officer} reads it again, to hear it.",
		"Every name on the roll answers, one of them from up the mast. {officer} shuts the book.",
	}
	surrenderLines = [...][2]string{
		{"{captain} climbs the side without help and holds out a sword, hilt first. There is a thumb missing from the glove.", "“You asked politely enough. I’ll give you that.”"},
		{"{captain} has put on a clean shirt for this.", "“{hands} hands. I’d like them kept together, if it’s all one to you.”"},
		{"{captain} comes over the rail with the cargo list folded open at the right page.", "“You’ll want to count it. Everybody does.”"},
	}
	prizeLines = [len(surrenderLines)][2]string{
		{"{captain} sits on a coil of rope as your hands search the hold.", "“You’ll find the manifest under the chart.”"},
		{"{captain} looks up from a row of wounded hands.", "“You have the ship. Let me see to my people.”"},
		{"A sailor brings you the keys to the hold. {captain} points to the smallest one.", "“That one. Mind the step.”"},
	}
	takenLines = [...]string{
		"Their hands pass it down to yours, carefully, like something they might be asked about later.",
		"It is stacked on your deck by the people who loaded it. They square off the corners.",
		"Somebody over there is already counting what’s left. It doesn’t take long.",
	}
	sharedLines = [...]string{
		"One goes forward to the hands. Nobody aft asks how they divided it.",
		"You leave one on the main hatch and turn your back. The hands do the rest.",
		"The hands get theirs. Somebody starts a song about {captain}, and it’s nearly kind.",
	}
	releasedLines = [...]string{
		"The boat pulls away in good order. After a while somebody starts counting the stroke out loud. It’s {captain}.",
		"{captain} waits for the rest of it. There isn’t any more. The boat goes back as full as it came.",
		"They make sail slowly, as if you might change your mind. Your hands find some rope that needs coiling.",
	}
)

func (gs *GameState) victoryScene(r battleReport) scene {
	return scene{Kind: victoryScene, Battle: r, Picks: map[string]int{
		"colours":   gs.wording("colours", len(coloursLines)),
		"roll":      gs.wording("roll", len(rollLines)),
		"surrender": gs.wording("surrender", len(surrenderLines)),
		"parting":   gs.wording("parting", len(takenLines)),
	}}
}

func (gs *GameState) validVictory() bool {
	s := gs.scene
	ship := gs.npcs.GetByID(s.Battle.Rival)
	if gs.flagship.H <= 0 || ship == nil || !s.Battle.valid() ||
		!s.picked("colours", len(coloursLines)) || !s.picked("roll", len(rollLines)) ||
		!s.picked("surrender", len(surrenderLines)) || !s.picked("parting", len(takenLines)) {
		return false
	}
	if s.Page < 2 {
		return len(s.Answers) == 0 && ship.Response() == npc.Yielded && gs.validOrder(ship)
	}
	if len(s.Answers) != 1 {
		return false
	}
	switch s.Answers[0] {
	case "take", "share":
		return ship.Response() == npc.Claimed
	case "release":
		return ship.Response() == npc.SafePassage
	}
	return false
}

func (gs *GameState) victoryPage() scenePage {
	s := gs.scene
	r := s.Battle
	ship := gs.npcs.GetByID(r.Rival)
	fill := strings.NewReplacer("{captain}", r.Captain, "{hands}", sentence(countWord(ship.TraderHands())))
	switch s.Page {
	case 0:
		cost, hurt := "Untouched", "None"
		if r.Hurt > 0 {
			hurt = fmt.Sprint(r.Hurt)
		}
		if r.Hull > 0 {
			cost = fmt.Sprintf("%d%%", r.Hull)
		}
		title, line := r.Captain+" strikes the colours", coloursLines[s.Picks["colours"]]
		if r.Boarded {
			title, line = "You took "+r.Captain+"’s ship", boardingLines[s.Picks["colours"]]
		}
		return scenePage{
			art: eveningDeck, kicker: gs.sceneMoment(r.Place), title: title, face: gs.captainFace(), hold: 12,
			lines: []string{line, gs.rollCall(rollLines[s.Picks["roll"]])},
			tally: []kpiCell{
				{label: "HULL LOST", value: cost},
				{label: "YOUR HULL NOW", value: fmt.Sprintf("%d%%", gs.flagship.H)},
				{label: "HANDS HURT", value: hurt},
			},
		}
	case 1:
		if gs.splitLoot(ship) {
			return gs.manifestPage(ship)
		}
		title, words := r.Captain+" comes aboard", surrenderLines[s.Picks["surrender"]]
		if r.Boarded {
			title, words = "The deck is yours", prizeLines[s.Picks["surrender"]]
		}
		lines := []string{fill.Replace(words[0]), fill.Replace(words[1])}
		if !gs.lawfulPrize(ship) {
			lines = append(lines, "What you take is stolen cargo. Customs take it if they catch you selling it.")
		}
		return scenePage{
			art: eveningDeck, kicker: strings.ToUpper(r.Flag + " merchant   ·   " + r.Place), title: title,
			lines:    lines,
			numbered: true, choices: gs.prizeChoices(ship),
		}
	}
	p := scenePage{art: wheelAndSail, kicker: strings.ToUpper(r.Place)}
	pick := s.Picks["parting"]
	switch s.Answers[0] {
	case "release":
		p.title = "You let them go"
		p.lines = []string{fill.Replace(releasedLines[pick]), "They will remember it. Hail them after they’ve delivered."}
	case "share":
		p.title = "A share for everyone"
		p.lines = []string{fill.Replace(sharedLines[pick]), fmt.Sprintf("The hold has %s.", gs.holdList())}
	default:
		if gs.scene.totalOrder().Size() > 0 {
			return gs.lootReceipt(ship)
		}
		p.title = sentence(r.prize()) + " richer"
		p.lines = []string{fill.Replace(takenLines[pick]), fmt.Sprintf("The hold has %s.", gs.holdList())}
	}
	return p
}

// The same three answers a hail offers, with their prices on the row.
func (gs *GameState) prizeChoices(ship *npc.Npc) []sceneChoice {
	n, good := gs.prizeSize(ship), strings.ToLower(ship.TraderGood().Label())
	take := sceneChoice{id: "take", label: fmt.Sprintf("Take %d %s and let them sail", n, good), note: fmt.Sprintf("They keep %d", ship.TraderAmount()-n), do: gs.claimCargo}
	share := sceneChoice{id: "share", label: fmt.Sprintf("Take it, and give 1 %s to the crew", good), do: gs.sharePrize,
		note: fmt.Sprintf("You keep %d   ·   Morale %d → %d", n-1, gs.stores.Morale, gs.stores.Morale+gs.shareBonus())}
	switch {
	case n == 0:
		take.label, take.disabled = "Take the cargo", "Your hold is full"
		share.disabled = "Your hold is full"
	case n < 2:
		share.disabled = "Too little to divide"
	case gs.shareBonus() == 0:
		share.disabled = "Morale is as high as it goes"
	}
	if gs.bountyTarget(ship.GetID()) {
		take.note += fmt.Sprintf("   ·   Earns the %dg bounty", bountyPay)
	}
	return []sceneChoice{take, share, gs.releaseChoice(ship), gs.seizeChoice(ship)}
}

func (gs *GameState) releaseChoice(ship *npc.Npc) sceneChoice {
	release := sceneChoice{id: "release", label: "Send them home with all of it", note: "They will remember it.", do: gs.grantPassage}
	if gs.bountyTarget(ship.GetID()) {
		release.note = fmt.Sprintf("They will remember it   ·   Loses the %dg bounty", bountyPay)
	}
	return release
}

func (gs *GameState) seizeChoice(ship *npc.Npc) sceneChoice {
	vessel := ship.Condition()
	cargo := fmt.Sprintf("%d %s aboard", ship.TraderAmount(), ship.TraderGood())
	if ship.Mixed() {
		cargo = fmt.Sprintf("All %d crates stay aboard.", ship.LoadSize())
	}
	return sceneChoice{id: "ship", label: "Take the " + strings.ToLower(vessel.Specs().Name) + " herself", stay: true,
		note:     fmt.Sprintf("%d guns   ·   Hull %d%%   ·   %s", vessel.Specs().Guns, vessel.H, cargo),
		disabled: gs.takeReason(), do: func() {
			if p := gs.takeTrader(ship); p != nil {
				gs.scene = scene{}
				gs.openShips(p)
			}
		}}
}

func countWord(n int) string {
	small := [...]string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty"}
	if n >= 0 && n < len(small) {
		return small[n]
	}
	return fmt.Sprint(n)
}
