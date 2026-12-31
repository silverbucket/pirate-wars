package game

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// helmStep is one tap of the helm, two compass points.
	helmStep = 22.5
	// helmLimit is how far ahead of the ship an order can get. She turns the
	// shorter way, so an order past half a circle would swing her back.
	helmLimit = 170
	// failing is the hull at which mending it comes first.
	failing = 50
)

var (
	duelWater = image.Rect(0, 0, 1280, 640)
	duelPanel = image.Rect(0, 640, 1280, 800)
)

// duel is a fight, for practice on the title screen or in earnest on a
// voyage. The rules live in internal/battle. This half carries the player's orders
// in and draws what a captain could see. The voyage behind it never moves.
type duel struct {
	escort       *escortEncounter
	escortThanks string
	relief       *reliefRun
	passage      string // After a blockade run, how long to return or what to sell.
	fight        *rules.Fight
	last, now    rules.View // the two steps the screen glides between
	orders       rules.Orders
	paused       bool
	progress     int
	clock        float64 // seconds under way, for waves and canvas
	trails       [2][]rules.Vec
	bank         [2]float64
	camera       rules.Vec
	drift        rules.Vec // how far the camera has moved over the sea, in pixels
	zoom         float64   // pixels to a tactical length
	opening      int
	stores       int // starting ammunition choice in practice
	slow         bool
	ranges       []float64 // recent distances, to tell who is gaining
	rival        int       // which of the practice rivals she is
	foe          rival
	voyage       bool   // a real fight, which the voyage is waiting on
	leader       string // name of the officer leading the boarding party
	delegated    bool   // let the crew resolve this grapple
	opened       int    // Sealed crates broken during the fight.
	remains      string // what she left if you sank her
	effects      []duelEffect
	reports      []rules.Moment // every broadside you could hear
	heard        int            // how many of them have been played
	refusal      duelEffect     // brief feedback on the last order
	asking       bool           // surrender or fight on?
	scene        world.DuelScene
	land         *world.DuelChart // nil on open water
}

// openings are the places the practice brig can start from.
var openings = []struct {
	name string
	you  rules.Vec
	sea  rules.Sea
}{
	{name: "You start upwind", you: rules.Vec{X: -2}},
	{name: "You start downwind", you: rules.Vec{X: 2}},
	{name: "She's ahead", you: rules.Vec{Y: 2}},
	{name: "She's astern", you: rules.Vec{Y: -2}},
	{"Islands, chased", rules.Vec{Y: -2}, rules.PracticeSea},
	{"Islands, upwind", rules.Vec{X: -2}, rules.PracticeSea},
}

// rival is the captain across the water.
type rival struct {
	name, ship, fight string
	skill             int
	flees, boards     bool
	deck              mutiny.RaidRival
}

// rivals are the captains you can practise against.
var rivals = []rival{
	{"Green captain", "Brig", "Fight green captain", 1, false, false, mutiny.WarBrig},
	{"Able captain", "Brig", "Fight able captain", 3, false, false, mutiny.WarBrig},
	{"Runaway trader", "Trader", "Chase a trader", 3, true, false, mutiny.Merchant},
	{"Boarding pirate", "Pirate", "Fight a pirate", 3, false, true, mutiny.Pirate},
}

// shotNames are what the crew call each load, in the order of the keys.
var shotNames = map[rules.Shot]string{rules.Round: "Round", rules.Chain: "Chain", rules.Grape: "Grape"}

var shotTactics = map[rules.Shot]string{
	rules.Round: "Hit hull and guns. Fire from behind.",
	rules.Chain: "Tear sails to catch her or escape.",
	rules.Grape: "Wound crew before boarding.",
}

// duelEffect is smoke, a splash or a hit, kept only for the screen.
type duelEffect struct {
	kind  rules.Kind
	at    rules.Vec
	born  float64
	text  string
	mine  bool // good news for you
	raked bool
	chain bool
	beam  rules.Vec // direction of a broadside when it fired
	guns  int
}

func practiceSetup(opening, rival int) rules.Setup {
	you := openings[opening].you
	if rivals[rival].flees || rivals[rival].boards {
		you = you.Scale(.6) // a chase starts closer than a fight, and so does a pirate
	}
	kits, hands := 2, 32
	if rivals[rival].flees {
		kits, hands = 1, 18 // merchants carry small crews
	}
	return rules.Setup{
		Version: rules.SetupVersion, RulesID: rules.RulesID, EncounterID: "practice", Seed: 1,
		Wind: rules.Wind{Downwind: 90, Strength: 2}, Sea: openings[opening].sea,
		Ships: [2]rules.Ship{
			{ShipID: "practice-sloop", CaptainID: "you", Hull: rules.Sloop, Position: you, Trim: rules.Full, MakingWay: true, H: 100, S: 100, G: 100, Hands: 14, Ready: 14, Leader: "you", Kits: 2, Morale: 80, Skill: 3},
			{ShipID: "practice-brig", CaptainID: "practice-captain", Hull: rules.Brig, Position: you.Scale(-1), Trim: rules.Full, MakingWay: true, H: 100, S: 100, G: 100, Hands: hands, Ready: hands, Leader: "practice-captain", Boards: rivals[rival].boards, Kits: kits, Morale: 80, Skill: rivals[rival].skill, Flees: rivals[rival].flees},
		},
	}
}

func (gs *GameState) beginDuel() { gs.openDuel(0, 0) }

func (gs *GameState) openDuel(opening, rival int) {
	stores := 0
	if old := gs.duel; old != nil && !old.voyage {
		stores = old.stores
	}
	setup := practiceSetup(opening, rival)
	for side, rounds := range practiceAmmo[stores] {
		setup.Ships[side].Ammo = rules.Magazine{Limited: true, Rounds: rounds}
	}
	fight, err := rules.New(setup)
	if err != nil {
		gs.setNotice("Practice duel unavailable")
		return
	}
	d := newDuel(&duel{fight: fight, opening: opening, rival: rival, foe: rivals[rival], stores: stores})
	if old := gs.duel; old != nil && old.land != nil && slices.Equal(old.now.Sea.Rows, d.now.Sea.Rows) {
		d.land = old.land // already painted
	}
	gs.duel = d
	gs.notice = notice{}
	ViewType = world.ViewTypeBattle
}

// newDuel waits at the first moment of a fight.
func newDuel(d *duel) *duel {
	d.paused, d.now = true, d.fight.View(rules.A)
	d.last = d.now
	d.land = duelLand(d.now.Sea)
	d.frame(1, false)
	return d
}

// duelLand is the chart cut into tiles for drawing.
func duelLand(sea rules.Sea) *world.DuelChart {
	if len(sea.Rows) == 0 {
		return nil
	}
	const n = int(rules.CellSize) / world.DuelSpan
	c := &world.DuelChart{Wide: n * len(sea.Rows[0]), High: n * len(sea.Rows)}
	for y := range c.High {
		for x := range c.Wide {
			c.Tiles = append(c.Tiles, sea.Rows[y/n][x/n])
		}
	}
	return c
}

func (gs *GameState) leaveDuel() {
	gs.duel = nil
	ViewType = world.ViewTypeTitle
}

func (gs *GameState) duelKeyMap() KeyMap {
	d := gs.duel
	// Some keys only work before or after a fight, when their buttons show.
	ashore := func(run func(*GameState)) func(*GameState) {
		return func(gs *GameState) {
			if !d.underway() {
				run(gs)
			}
		}
	}
	keys := KeyMap{
		{key: []string{"A", "Left"}, label: "Port", exec: func(*GameState) { d.nudge(-helmStep) }},
		{key: []string{"D", "Right"}, label: "Starboard", exec: func(*GameState) { d.nudge(helmStep) }},
		{key: []string{"1"}, label: "Full sail", exec: func(*GameState) { d.setTrim(rules.Full) }},
		{key: []string{"2"}, label: "Half sail", exec: func(*GameState) { d.setTrim(rules.Half) }},
		{key: []string{"3"}, label: "Furl", exec: func(*GameState) { d.setTrim(rules.Furled) }},
		{key: []string{"4"}, label: "Round", exec: func(*GameState) { d.choose(rules.Round) }},
		{key: []string{"5"}, label: "Chain", exec: func(*GameState) { d.choose(rules.Chain) }},
		{key: []string{"6"}, label: "Grape", exec: func(*GameState) { d.choose(rules.Grape) }},
		{key: []string{"7"}, label: "Sailing", exec: func(*GameState) { d.assign(rules.SailFirst) }},
		{key: []string{"8"}, label: "Gunnery", exec: func(*GameState) { d.assign(rules.GunsFirst) }},
		{key: []string{"9"}, label: "Repairs", exec: func(*GameState) { d.repair() }},
		{key: []string{"B"}, label: "Board", exec: func(*GameState) { d.party() }},
		{key: []string{"X"}, label: "Cut free", exec: func(*GameState) { d.cutFree() }},
		{key: []string{"W", "Up"}, exec: func(*GameState) { d.setTrim(min(rules.Full, d.trim()+1)) }},
		{key: []string{"S", "Down"}, exec: func(*GameState) { d.setTrim(max(rules.Furled, d.trim()-1)) }},
		{key: []string{"Space"}, exec: func(*GameState) { d.trigger() }},
		{key: []string{"P"}, label: "Pause", exec: func(*GameState) { d.paused, d.asking = !d.paused, false }},
		{key: []string{"F"}, label: "Slower", exec: func(*GameState) { d.slow = !d.slow }},
		{label: "Fire port", exec: func(*GameState) { d.fire(rules.Port) }},
		{label: "Fire starboard", exec: func(*GameState) { d.fire(rules.Starboard) }},
		{key: []string{"Y"}, label: "Surrender", exec: func(*GameState) { d.yield() }},
		quitItem(),
	}
	if d != nil {
		if _, guarded := d.fight.Channel(); !guarded || d.escort != nil && d.escort.resolved {
			keys = append(keys, keyItem{key: []string{"C"}, label: "Press sail", exec: func(*GameState) { d.pressSail() }})
		}
	}
	if d != nil && d.escort != nil {
		keys = append(keys, keyItem{key: []string{"V"}, label: "Overview", exec: (*GameState).toggleEscortView})
	}
	if d != nil && d.escort != nil && !d.voyage {
		if d.fight.Done() || d.paused && d.now.Step == 0 {
			keys = append(keys, keyItem{key: []string{"N"}, label: "Next approach", exec: func(gs *GameState) { gs.restartEscort(d.escort.approach + 1) }})
		}
		return append(keys, keyItem{key: []string{"R"}, label: "Retry escort", exec: (*GameState).retryEscort}, keyItem{key: []string{"Enter"}, label: "Carry on", exec: func(gs *GameState) {
			if d.fight.Done() {
				gs.retryEscort()
			} else {
				d.paused, d.asking = false, false
			}
		}}, keyItem{key: []string{"Escape"}, label: "Title", exec: (*GameState).leaveDuel})
	}
	if d != nil && d.voyage {
		return append(keys, keyItem{key: []string{"Enter"}, label: "Carry on", exec: func(gs *GameState) {
			d.paused, d.asking = false, false
			if d.fight.Done() {
				gs.closeBattle()
			}
		}})
	}
	return append(keys, KeyMap{
		{key: []string{"Enter"}, exec: func(*GameState) { d.paused, d.asking = false, false }},
		{key: []string{"R"}, label: "Restart", exec: func(gs *GameState) { gs.openDuel(d.opening, d.rival) }},
		{key: []string{"N"}, label: "Opening", exec: ashore(func(gs *GameState) { gs.openDuel((d.opening+1)%len(openings), d.rival) })},
		{key: []string{"V"}, label: "Rival", exec: ashore(func(gs *GameState) { gs.openDuel(d.opening, (d.rival+1)%len(rivals)) })},
		{key: []string{"L"}, label: "Ammunition", exec: ashore(func(gs *GameState) {
			d.stores = (d.stores + 1) % len(practiceAmmo)
			gs.openDuel(d.opening, d.rival)
		})},
		{key: []string{"Escape"}, label: "Title", exec: (*GameState).leaveDuel},
		{key: []string{"O"}, label: "Voyage battle", exec: ashore((*GameState).beginBattleVoyage)},
		{key: []string{"M"}, label: "Mutiny", exec: ashore(func(gs *GameState) { gs.practiseBrawl(1) })},
		{key: []string{"G"}, label: "Boarding fight", exec: ashore(func(gs *GameState) { gs.practiceRaid(0) })},
		{key: []string{"T"}, label: "Tavern", exec: ashore((*GameState).practiseBeach)},
	}...)
}

// underway is from the first step to the last.
func (d *duel) underway() bool { return d.now.Step > 0 && !d.fight.Done() }

// Orders wait for the next step, so a paused captain can plan and change
// their mind. The last order wins.
func (d *duel) nudge(deg float64) {
	ship := d.now.You.Heading
	d.steer(ship + max(-helmLimit, min(helmLimit, rules.Turn(ship, d.heading())+deg)))
}

// hold keeps the helm over to one side, -1 for port or 1 for starboard. The
// order stays a step ahead of the ship, so she turns that way for as long as
// it's held and steadies soon after. While paused it repeats taps instead.
func (d *duel) hold(side float64, updates int) {
	if updates < 12 {
		return
	}
	ship := d.now.You.Heading
	if d.paused {
		if updates%10 == 0 {
			d.nudge(side * helmStep)
		}
	} else if side*rules.Turn(ship, d.heading()) < helmStep {
		d.steer(ship + side*helmStep)
	}
}

func (d *duel) steer(heading float64) {
	d.orders.Helm, d.orders.Heading = true, rules.Compass(heading)
}

func (d *duel) setTrim(t rules.Trim) {
	if t != rules.Full && d.duty() == rules.PressSail {
		d.assign(rules.SailFirst)
	}
	d.orders.Sail, d.orders.Trim = true, t
}

// heading and trim are what the ship will answer to, counting orders not
// yet carried out.
func (d *duel) heading() float64 {
	if d.orders.Helm {
		return d.orders.Heading
	}
	return d.now.You.Ordered
}

func (d *duel) trim() rules.Trim {
	if d.orders.Sail {
		return d.orders.Trim
	}
	return d.now.You.Trim
}

// holdDuelHelm steers while a key or helm button is held.
func (gs *GameState) holdDuelHelm() {
	held := func(left, right int) {
		if left > 0 && right == 0 {
			gs.duel.hold(-1, left)
		} else if right > 0 && left == 0 {
			gs.duel.hold(1, right)
		}
	}
	held(max(inpututil.KeyPressDuration(ebiten.KeyA), inpututil.KeyPressDuration(ebiten.KeyArrowLeft)),
		max(inpututil.KeyPressDuration(ebiten.KeyD), inpututil.KeyPressDuration(ebiten.KeyArrowRight)))
	at, n := image.Pt(ebiten.CursorPosition()), inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft)
	if at.In(duelHelm(-1)) {
		held(n, 0)
	} else if at.In(duelHelm(1)) {
		held(0, n)
	}
}

// tapDuel steers for a point on the water.
func (gs *GameState) tapDuel(at image.Point) {
	d := gs.duel
	if !at.In(duelWater) {
		return
	}
	x, y := d.screen(d.now.You.Position)
	if math.Hypot(float64(at.X)-x, float64(at.Y)-y) > 20 {
		d.steer(rules.Bearing(rules.Vec{X: x, Y: y}, rules.Vec{X: float64(at.X), Y: float64(at.Y)}))
	}
}

// advanceDuel runs the fight in place of the voyage. Each update adds a
// fixed share of a step, so a slow screen never changes the result.
func (gs *GameState) advanceDuel(tps int) bool {
	d := gs.duel
	d.frame(.12, gs.settings.ReducedMotion)
	if d.fight.Done() {
		d.clock += 1 / float64(tps) // let the last smoke clear
		return false
	}
	if d.paused {
		return false
	}
	// Twice the rules' own time. At that time a turn felt like waiting.
	pace := 2
	if d.slow {
		pace = 1
	} else if d.escort != nil {
		pace = 4
	}
	d.clock += 1 / float64(tps)
	d.progress += pace * int(1/rules.StepSeconds)
	if d.progress < tps {
		return false
	}
	d.progress -= tps
	gs.stepDuel()
	return true
}

// stepDuel brings a finished battle home whether the last order was fired
// from the ship or came back across a boarding plank.
func (gs *GameState) stepDuel() {
	d := gs.duel
	d.step()
	if d.escort != nil {
		gs.advanceEscort()
	}
	if !d.now.Grapple.On {
		d.delegated = false
	} else if !d.delegated && !d.asking && d.fight.CanLeadDeck() {
		gs.raidFromDuel()
	}
	if d.voyage && d.fight.Done() {
		gs.settleBattle(d.fight.Result())
		ViewType = world.ViewTypeBattle // read the ending first
	}
}

// trigger is the one fire key. Only one side can bear on a single enemy, so
// it fires that one. It also sets sail and resumes, but never answers the
// question of striking, which could come up in mid-press.
func (d *duel) trigger() {
	switch {
	case d.asking || d.fight.Done():
	case d.paused:
		d.paused = false
	case d.now.You.Ammo.Empty():
		d.refuse(d.emptyAdvice())
	case d.faces(rules.Port):
		d.fire(rules.Port)
	case d.faces(rules.Starboard):
		d.fire(rules.Starboard)
	case d.now.Hidden > 0:
		d.refuse("She's out of sight")
	case d.now.Range > rules.GunRange:
		d.refuse("Out of range")
	default:
		d.refuse("No guns bear")
	}
}

// faces reports that a side points at her, whether or not its shot carries.
func (d *duel) faces(b rules.Battery) bool {
	beam := d.now.You.Heading + [2]float64{-90, 90}[b]
	return d.now.Aim(b).Bears || math.Abs(rules.Turn(beam, rules.Bearing(d.now.You.Position, d.now.Foe.Position))) <= rules.ArcWidth
}

// choose picks the shot to load after the next broadside. Choosing it again
// draws whatever else is loaded and starts over, which costs the wait.
func (d *duel) choose(k rules.Shot) {
	if d.fight.Done() {
		return
	}
	if d.now.You.Ammo.Empty() {
		d.refuse(d.emptyAdvice())
		return
	}
	loaded := d.now.You.Shot
	if d.nextShot() != k {
		// A change of mind also calls off a swap that hasn't begun.
		d.orders.Next, d.orders.Load, d.refusal = [2]rules.Shot{k, k}, [2]rules.Shot{}, duelEffect{}
		switch {
		case d.now.Grapple.On:
			d.refuse(shotNames[k] + " next, once you're free of her.")
		case loaded != [2]rules.Shot{k, k}:
			d.refuse(shotNames[k] + " next. " + shotTactics[k] + " Press again to restart loading.")
		}
		return
	}
	if d.now.Grapple.On {
		d.refuse("Locked together")
		return
	}
	if loaded != [2]rules.Shot{k, k} {
		d.orders.Load = [2]rules.Shot{k, k}
		if d.duty() == rules.BoardHer {
			d.refuse(shotNames[k] + " ordered. Press B to bring the gunners back.")
		} else {
			d.refuse("Loading " + strings.ToLower(shotNames[k]) + " now")
		}
	} else {
		d.refuse(shotNames[k] + " · " + shotTactics[k])
	}
}

func (d *duel) nextShot() rules.Shot {
	if d.orders.Next[0] != rules.Same {
		return d.orders.Next[0]
	}
	return d.now.You.Next[0]
}

// assign tells the crew what to see to first, and says what it will cost.
func (d *duel) assign(duty rules.Duty) {
	if duty == rules.GunsFirst && d.now.You.Ammo.Empty() {
		d.refuse(d.emptyAdvice())
		return
	}
	if d.fight.Done() || d.duty() == duty {
		return
	}
	if d.now.Grapple.On {
		d.refuse("Nobody can leave the fight on deck")
		return
	}
	d.orders.Crew = duty
	if duty == rules.PressSail {
		d.orders.Fire = [2]bool{}
		d.refuse("All hands to the sails. Your guns fall silent. Press C again to call the crew back.")
		return
	}
	if duty == rules.BoardHer {
		d.refusal = duelEffect{} // the boarding advice stays up until cancelled
		return
	}
	you := d.now.You
	say := map[rules.Duty]string{rules.SailFirst: "Hands to the sails first.", rules.GunsFirst: "Hands to the guns first.",
		rules.MendHull: "Mending the hull.", rules.MendSails: "Mending the sails."}[duty]
	at, full := you.Hull.Stations(duty, you.Crew), you.Hull.Stations(rules.SailFirst, 1000)
	slow := at[rules.Sails] < full[rules.Sails]
	late := !you.Ammo.Empty() && at[rules.Guns] < full[rules.Guns]
	switch {
	case slow && late:
		say += " You'll sail and load slower."
	case slow:
		say += " You'll sail slower."
	case late:
		say += " Your guns load slower."
	case !duty.Mends() && !you.Ammo.Empty():
		say = "You have hands enough for sails and guns."
	}
	d.refuse(say)
}

// party calls hands from the guns to the rail, or sends them back.
func (d *duel) party() {
	you := d.now.You
	switch {
	case d.duty() == rules.BoardHer:
		d.assign(rules.SailFirst)
	case d.fight.Done():
	case !you.Led:
		d.refuse("No captain or first mate fit to lead the boarders")
	case you.Crew < you.Hull.BoardHands():
		d.refuse(fmt.Sprintf("Boarding needs %d fit hands. You have %d.", you.Hull.BoardHands(), you.Crew))
	default:
		d.assign(rules.BoardHer)
	}
}

// odds says how a boarding would go, before anyone is committed.
func (d *duel) odds() string {
	attack, defence := d.now.Party(), d.now.Foe.Defence()
	switch {
	case d.now.Hidden > 0:
		return "Out of sight."
	case attack >= 1.25*defence:
		return "You're much the stronger."
	case attack > defence:
		return "You're a little stronger."
	case attack == defence:
		return "Even fight."
	case d.escort != nil:
		return "They have the stronger party."
	case d.now.You.Ammo.Empty():
		return "They're stronger. You can still break off."
	}
	return "They're stronger. Try grape (6) first."
}

// cutFree calls the boarders back.
func (d *duel) cutFree() {
	switch g := d.now.Grapple; {
	case d.fight.Done():
	case !g.On:
		d.refuse("You aren't hooked to her")
	case !g.Mine:
		d.refuse("Only her boarders can cast off")
	default:
		d.orders.Cut = true
		d.refuse("Cutting free")
	}
}

// lay is what to do next to get a party across.
func (d *duel) lay() string {
	v := d.now
	switch v.BoardBar() {
	case rules.Clear:
		return fmt.Sprintf("Hold her there! Hooks catch in %.1f s.", (1-v.You.Alongside)*rules.BoardSeconds)
	case rules.NoParty:
		if v.You.Crew < v.You.Hull.BoardHands() {
			if v.You.Ammo.Empty() {
				return "Too few hands can board. Press B to call them back and sail clear."
			}
			return "Too few hands left to board. Press B to man your guns again."
		}
		return "Boarders to the rail. Sail parallel with her in gold and match her speed."
	case rules.NoLeader:
		if v.You.Ammo.Empty() {
			return "No one can lead. Press B to call the party back and sail clear."
		}
		return "No one fit to lead. Press B to man your guns again."
	case rules.Rebuffed:
		return fmt.Sprintf("Your boarders need %.0f s before they can try again.", math.Ceil(v.You.Rebuff))
	case rules.TooFar:
		return fmt.Sprintf("Sail parallel within %.2f lengths. Keep her in gold and match her speed.", rules.BoardRange)
	case rules.NotAbeam:
		return "Ramming pushes you apart. Turn so she's beside you in the gold water."
	case rules.NotLevel:
		return fmt.Sprintf("Turn parallel to her. Match her heading of %03.0f° and speed.", v.Foe.Heading)
	case rules.TooFast:
		switch {
		case math.Abs(rules.Turn(v.You.Heading, v.Foe.Heading)) > 90:
			return "You're sailing opposite ways. Turn to her course to stay beside her."
		case v.You.Speed > v.Foe.Speed:
			return "You're passing her. Press 2 or 3 to slow down."
		case v.You.Trim != rules.Full:
			return "She's passing you. Press 1 for full sail."
		}
		if v.You.Ammo.Empty() {
			return "She's too fast for you. Cut across her course or break off."
		}
		return "She's too fast for you. Press B to man your guns, then tear her sails with chain (5)."
	}
	return ""
}

// repair mends the hull if it's failing, else whichever is worse. Asked again
// it turns to the other, if that has lost enough to be worth a kit.
func (d *duel) repair() {
	you := d.now.You
	if d.fight.Done() {
		return
	}
	hull, sails := you.H < 100, you.S < 100
	want := rules.MendHull
	if sails && (you.S == 0 || !hull || you.S < you.H && you.H > failing) {
		want = rules.MendSails
	}
	if d.duty() == want {
		if max(you.H, you.S) > 90 {
			d.refuse("They're already mending")
			return
		}
		want = rules.MendHull + rules.MendSails - want
	}
	switch {
	case you.Kits == 0:
		d.refuse("No repair kits left")
	case !hull && !sails:
		d.refuse("Nothing to mend")
	default:
		d.assign(want)
	}
}

func (d *duel) duty() rules.Duty {
	if d.orders.Crew != rules.Steady {
		return d.orders.Crew
	}
	return d.now.You.Duty
}

// crewLine is where your hands are, or what they're busy with.
func (d *duel) crewLine() string {
	you := d.now.You
	line := fmt.Sprintf("Crew: %d at sails, %d at guns", you.At[rules.Sails], you.At[rules.Guns])
	if n := you.At[rules.Deck]; n > 0 {
		line += fmt.Sprintf(", %d %s", n, [2]string{"spare", "to board"}[btoi(you.Boarding)])
	}
	moving := 0
	for _, n := range you.Walking {
		moving += n
	}
	switch {
	case moving > 0:
		line += fmt.Sprintf(", %d moving", moving)
	case you.Duty.Mends():
		line += fmt.Sprintf(", %d mending %.0f%%", you.At[rules.Repairs], 100*you.Mended)
	}
	return line
}

// fire orders one side to let go on the next step. A side that can't fire
// says why instead of waiting for a target to cross it.
func (d *duel) fire(b rules.Battery) {
	if d.fight.Done() {
		return
	}
	if d.now.You.Ammo.Empty() {
		d.refuse(d.emptyAdvice())
		return
	}
	if d.now.Aim(b).Ready() && d.duty() != rules.BoardHer && d.duty() != rules.PressSail {
		d.orders.Fire[b] = true
		return
	}
	d.refuse(d.blocked(b))
}

func (d *duel) refuse(why string) {
	d.refusal = duelEffect{born: d.clock, text: why}
}

// blocked is why a side can't fire, or nothing if it can.
func (d *duel) blocked(b rules.Battery) string {
	a := d.now.Aim(b)
	switch {
	case d.now.You.Ammo.Empty():
		return "No ammunition"
	case d.now.Grapple.On:
		return "Locked together"
	case d.duty() == rules.BoardHer:
		return "Gunners at the rail"
	case d.duty() == rules.PressSail:
		return "All hands at sails"
	case d.now.You.Boarding || d.now.You.Duty == rules.PressSail || a.Guns == 0 && d.now.You.Walking[rules.Guns] > 0:
		return "Gunners returning"
	case a.Guns == 0:
		return "No guns left"

	case d.now.Hidden > 0:
		return "Out of sight"
	case a.Loaded < 1:
		return fmt.Sprintf("Loading, %.0f s", math.Ceil((1-a.Loaded)*d.now.You.LoadSeconds(a.Shot)))
	case a.Range > rules.GunRange:
		return "Out of range"
	case a.Range > a.Shot.Reach():
		return "Too far for " + strings.ToLower(shotNames[a.Shot])
	case a.Masked:
		return "Land in the way"
	case !a.Bears:
		return "Doesn't bear"
	}
	return ""
}

// yield asks first and strikes the second time.
func (d *duel) yield() {
	if !d.asking && !d.fight.Done() {
		d.asking, d.paused = true, true
		return
	}
	d.asking, d.paused = false, false
	d.orders.Strike = true
}

// tell turns what happened into something to see.
func (d *duel) tell(m rules.Moment) {
	e := duelEffect{kind: m.Kind, at: m.At, born: d.clock, mine: m.Actor == rules.A}
	if m.Unseen && !e.mine && m.Kind != rules.Impact && m.Kind != rules.Miss {
		return // land hid it from you
	}
	switch m.Kind {
	case rules.Ashore:
		if !e.mine {
			return
		}
		e.text, e.mine = "Against the land", false
	case rules.Aground:
		e.text, e.mine = fmt.Sprintf("Scraped a shoal, hull -%.0f", m.Harm.Hull), !e.mine
		if draughtOf := d.now.You; m.Actor == rules.B {
			draughtOf = d.now.Foe
			if draughtOf.Stuck > 0 {
				e.text = fmt.Sprintf("She's aground! Hull -%.0f", m.Harm.Hull)
			}
		} else if draughtOf.Stuck > 0 {
			e.text = fmt.Sprintf("Aground! Hull -%.0f", m.Harm.Hull)
		}
	case rules.Fire:
		heading := d.last.You.Heading
		if !e.mine {
			heading = d.last.Foe.Heading
		}
		e.beam = rules.Forward(heading + [2]float64{-90, 90}[m.Battery])
		e.guns = m.Pieces
		d.reports = append(d.reports, m)
	case rules.Miss:
		e.text = "Missed"
	case rules.Impact:
		part, loss := "hull", m.Harm.Hull
		switch m.Shot {
		case rules.Chain:
			part, loss, e.chain = "sails", m.Harm.Sails, true
		case rules.Grape:
			part, loss = "crew", m.Harm.Crew
		}
		e.text = fmt.Sprintf("%d of %d hit, %s -%.0f", m.Hits, m.Pieces, part, loss)
		if e.chain {
			before, after := d.last.Foe.S, d.now.Foe.S
			if !e.mine {
				before, after = d.last.You.S, d.now.You.S
			}
			switch {
			case before == 0:
				e.text = "No canvas left!"
			case after == 0:
				e.text = "Dismasted!"
			case before > 25 && after <= 25:
				e.text = "Rigging crippled!"
			}
		}
		switch m.Rake {
		case rules.SternRake:
			e.text, e.raked = "STERN RAKE! "+e.text, true
		case rules.BowRake:
			e.text = "Bow rake. " + e.text
		}
	case rules.LastStand:
		if m.Actor == rules.A {
			d.asking, d.paused = true, true
		}
		return
	case rules.Grapple:
		e.text = "She has hooked on!"
		if e.mine {
			e.text = "Hooked on!"
		}
	case rules.Exchange:
		yours, hers := m.Wounded[1], m.Wounded[0]
		if !e.mine {
			yours, hers = hers, yours
		}
		e.mine = (m.Attack > m.Defence) == e.mine
		e.text = fmt.Sprintf("%d of hers hurt, %d of yours", hers, yours)
	case rules.CastOff:
		e.text, e.mine = "The ships are free", true
	case rules.Mended:
		if m.Actor != rules.A {
			if d.now.Hidden == 0 && d.last.Foe.S == 0 && d.now.Foe.S > 0 {
				e.text = "Jury sail up!"
				d.effects = append(d.effects, e)
			}
			return
		}
		e.text = fmt.Sprintf("Hull +%.0f", m.Harm.Hull)
		if m.Harm.Sails > 0 {
			e.text = fmt.Sprintf("Sails +%.0f", m.Harm.Sails)
		}
	default:
		return
	}
	d.effects = append(d.effects, e)
}

func (d *duel) step() {
	seen := d.fight.Step(d.orders, d.fight.Decide(rules.B))
	d.orders = rules.Orders{}
	d.last, d.now = d.now, d.fight.View(rules.A)
	if d.relief != nil {
		d.relief.advance(d.now, seen)
	}
	if d.last.Hidden > 0 && d.now.Hidden == 0 { // she's back, so don't slide her there
		d.last.Foe, d.trails[rules.B], d.ranges = d.now.Foe, nil, nil
	}
	d.ranges = append(d.ranges, d.now.Range)
	if len(d.ranges) > 16 {
		d.ranges = d.ranges[1:]
	}
	if d.escort != nil {
		d.escort.observe(d, seen)
	}
	for _, m := range seen {
		d.tell(m)
	}
	for i, pair := range [2][2]rules.ShipView{{d.last.You, d.now.You}, {d.last.Foe, d.now.Foe}} {
		turn := rules.Turn(pair[0].Heading, pair[1].Heading) / 3.5
		d.bank[i] += (turn*min(1, pair[1].Speed/.16) - d.bank[i]) * .4
		d.trails[i] = append(d.trails[i], pair[1].Position)
		if len(d.trails[i]) > wakeSteps {
			d.trails[i] = d.trails[i][1:]
		}
	}
}

// gaining is how fast the gap between the ships is opening, in L/s.
func (d *duel) gaining() float64 {
	if len(d.ranges) < 2 {
		return 0
	}
	return (d.ranges[len(d.ranges)-1] - d.ranges[0]) / (float64(len(d.ranges)-1) * rules.StepSeconds)
}

func (d *duel) underFire() bool {
	v := d.now
	return v.Range <= d.herReach() && (v.Threat(rules.Port).Ready() || v.Threat(rules.Starboard).Ready())
}

// advice is one line on what matters now, so nobody needs the manual.
func (d *duel) advice() string {
	v := d.now
	port, starboard := v.Aim(rules.Port), v.Aim(rules.Starboard)
	ready := port
	if starboard.Ready() {
		ready = starboard
	}
	turn := d.bringToBear()
	chase := d.chaseAdvice()
	flees, whole := d.foe.flees, v.Foe.S > 50
	loaded := func(s rules.ShipView) bool { return s.Load[0] >= 1 || s.Load[1] >= 1 }
	switch {
	case v.You.S > 0 && v.Hidden == 0 && v.Foe.Boarding && v.Foe.Rebuff == 0 && v.Range < 2.5 && v.Foe.Attack() > v.You.Defence():
		return "She's sending a party to board you. Turn away from her!"
	case v.You.S == 0 && v.You.Kits > 0 && !d.duty().Mends():
		return "Dismasted! Press 9 to send hands to repairs."
	case v.You.S > 0 && d.trim() == rules.Furled && v.You.Speed < rules.FurledHelmSpeed && v.You.Stuck == 0 && d.duty() != rules.BoardHer:
		if v.Step == 0 {
			if d.foe.boards {
				return "She means to board you. Press 1 to make sail and Space to start."
			}
			return "Set sail with 1 or 2 to steer. Press Space to start."
		}
		return "You're too slow to steer with sails furled. Press 2 to turn or 1 to give chase."
	case v.You.Ammo.Empty() && d.duty() != rules.BoardHer:
		if warning := d.hazard(); warning != "" {
			return warning
		}
		return d.emptyAdvice()
	case v.You.S == 0 && d.duty() == rules.MendSails:
		return "The crew are rigging a jury sail. Keep the guns ready."
	case v.You.S == 0:
		return "Adrift. Fire when she crosses your guns or board alongside."
	case v.Step == 0 && d.foe.boards && d.duty() != rules.BoardHer:
		return "She means to board you. Keep off her sides and rake her from behind."
	case v.Step == 0 && d.voyage && d.duty() != rules.BoardHer: // before any shoal, since most fights start on one
		return "Get into the green water behind her and fire up her stern."
	case d.hazard() != "":
		return d.hazard()
	case v.Hidden > 0 && flees:
		return "She's behind the land. Go round after her before she gets away."
	case v.Clear > 0 && v.Hidden > 0:
		return fmt.Sprintf("She can't see you. Stay hidden %.0f s more to get away.", math.Ceil(v.ClearIn))
	case v.Hidden > 0:
		return "She can't see you. Get four lengths off to slip away, or wait for her."
	case d.duty() == rules.BoardHer:
		return d.lay()
	case d.duty() == rules.PressSail:
		if chase != "" {
			return chase
		}
		return "You're pressing sail. Press C again to man the guns before you turn to fire."
	case v.You.Boarding || v.You.Pieces() == 0 && v.You.Walking[rules.Guns] > 0:
		return "Your gunners are going back to the guns. Keep out of the red water."
	case v.You.Pieces() == 0:
		return "None of your guns will fire. Get away from her, or surrender with Y."

	case d.trim() == rules.Furled:
		return "You're coasting. Turn now or set half sail with 2 to keep steering."
	case port.Ready() && port.Rake == rules.SternRake, starboard.Ready() && starboard.Rake == rules.SternRake:
		return "Her stern is open. Fire with Space!"
	case v.You.Ammo.Limited && v.You.Ammo.Rounds <= 2*v.You.WorkingGuns() && ready.Ready() && ready.Shot == rules.Round && ready.Range > rules.RakeRange:
		return "Save your shot. Close to three lengths and fire up her stern in the green water."
	case v.Step == 0 && len(v.Sea.Rows) > 0 && !flees && !d.voyage:
		return "Get behind an island to slip away. The pale shallows are safe for you at half sail (2)."
	case v.Step == 0 && flees:
		return "She means to run. Press 5 to load chain next, fire, then go after her."
	case v.Step == 0:
		return "She has twice your guns. Get into the green water behind her and fire up her stern."
	case flees && whole && ready.Ready() && ready.Shot == rules.Chain:
		return "Your chain bears. Fire with Space to tear her sails."
	case v.Wind.OffWind(v.You.Heading) <= v.You.Hull.NoGo()+3 && v.You.Speed < .1:
		return "Too close to the wind. Turn the ring out of the red."
	case d.underFire():
		return "Her guns may be loaded. Turn out of the red."
	case v.Clear > 0:
		return "You're losing touch with her. Turn back if you want this fight."
	case d.duty() == rules.SailFirst && chase != "":
		return chase
	case v.Foe.S <= 50 && d.nextShot() == rules.Chain:
		return "Her rig is torn. Sail clear or load round (4) and cross her stern."
	case v.Foe.S == 0 && !ready.Ready():
		return "She's adrift. Stay clear of her sides and turn across her stern."
	case ready.Ready() && ready.Shot != rules.Round:
		return "Fire " + strings.ToLower(shotNames[ready.Shot]) + " with Space. " + shotTactics[ready.Shot]
	case flees && whole && v.Range > 2 && d.nextShot() != rules.Chain:
		return "She's trying to get away. Press 5 for chain to slow her down."
	case flees && whole && !port.Ready() && !starboard.Ready():
		return "Go after her. Bring a side round within four lengths and use the chain."
	case v.Range < 3 && v.You.Rebuff == 0 && v.You.Led && v.You.Crew >= v.You.Hull.BoardHands() && v.Party() >= 1.1*v.Foe.Defence():
		return "You're stronger hand to hand. Press B and lay your ship beside her."
	case !loaded(v.Foe):
		return "She has fired both sides. Get behind her now."
	case v.You.H <= failing && v.You.Kits > 0 && !d.duty().Mends() && v.Range > 2:
		return "Your hull is failing. Get clear of her guns and press 9 to mend it."
	case !loaded(v.You):
		return "Both sides are loading. Stay out of the red water."
	case v.Behind() && turn != "":
		return "You're behind her. " + turn
	case ready.Ready() && v.Range > rules.RakeRange:
		return "Long range. Close to three lengths, or few shots will tell."
	case ready.Ready():
		return "You can hit her. Round shot from the green water does far more."
	}
	return "Work round behind her. Only round shot gets the bonus in green."
}

// hazard warns of land or a shoal close ahead on the course ordered now.
func (d *duel) hazard() string {
	v := d.now
	if v.You.Stuck > 0 {
		return fmt.Sprintf("You're aground. She'll float off in %.0f s.", math.Ceil(v.You.Stuck))
	}
	track, h := d.courseTrack(40)
	switch {
	case v.You.Ashore && track[len(track)-1].Distance(v.You.Position) > .6:
		return "Coming off the land."
	case v.You.Ashore:
		return "You're against the land. Turn away from it."
	case h.Seconds > 6:
		return ""
	case h.Ashore:
		return fmt.Sprintf("Land ahead in %.0f s. Turn away!", math.Ceil(h.Seconds))
	case h.Any():
		return fmt.Sprintf("Shoal ahead costs %.0f hull at full sail. Press 2 for half sail.", h.Hull)
	}
	return ""
}

// herReach is how far off she'll open fire. A ship that runs tries any shot
// that carries, and the others wait until it's likely to tell.
func (d *duel) herReach() float64 {
	if _, guarded := d.fight.Channel(); guarded || d.foe.flees || d.now.You.S == 0 && d.now.Foe.S == 0 {
		return rules.GunRange
	}
	return rules.FightingRange
}

// bringToBear says which way to turn for the nearest loaded side to bear.
func (d *duel) bringToBear() string {
	v := d.now
	foe, best, say := rules.Bearing(v.You.Position, v.Foe.Position), 180., ""
	for b, heading := range []float64{foe + 90, foe - 90} {
		turn := rules.Turn(v.You.Heading, heading)
		if v.You.Load[b] < 1 || math.Abs(turn) >= best {
			continue
		}
		best, say = math.Abs(turn), "Turn to starboard with D until your guns bear."
		if turn < 0 {
			say = "Turn to port with A until your guns bear."
		}
	}
	return say
}

// frame keeps both ships on the water with room to see where they're going.
//
// With still set the view holds and cuts to a new place only when a ship
// nears the edge or they have closed enough to look much bigger.
func (d *duel) frame(ease float64, still bool) {
	if e := d.escort; e != nil {
		if e.view == escortOpening && !d.paused {
			e.view = escortBattle
			if still {
				d.zoom = 0
			}
		}
		if e.view != escortBattle {
			if d.voyage {
				d.harbourView(ease, still)
				return
			}
			mid, zoom := rules.Vec{X: -1}, 46.
			if e.view == escortOverview && !e.resolved {
				// Both retreat lines fit between the controls and the gun crews.
				zoom = 250 / rules.EscortFlank
			}
			// A chase can leave the roadstead even before the merchant lands.
			for _, p := range []rules.Vec{d.now.You.Position, d.now.Foe.Position} {
				zoom = min(zoom, 500/max(1, math.Abs(p.X-mid.X)), 245/max(1, math.Abs(p.Y)))
			}
			d.frameAt(mid, zoom, ease, still)
			return
		}
	} else if _, ok := d.fight.Channel(); ok {
		d.zoom = 56
		return
	}
	you, foe := d.now.You.Position, d.now.Foe.Position
	middle := you.Add(foe).Scale(.5)
	gap := foe.Sub(you)
	most := 92.
	if d.land != nil {
		most = 58 // room to see land coming
	}
	// Close in as the ships enter chain range. Keep the wide view of
	// approaching land during a chase.
	most += (144 - most) * min(1, max(0, (5-gap.Length())/2.5))
	want := min(most, float64(duelWater.Dx()-360)/max(1, math.Abs(gap.X)), float64(duelWater.Dy()-250)/max(1, math.Abs(gap.Y)))
	d.frameAt(middle, want, ease, still)
}

func (d *duel) frameAt(middle rules.Vec, want, ease float64, still bool) {
	if d.zoom == 0 {
		d.zoom, d.camera = want, middle
	}
	pan := middle.Sub(d.camera)
	if still {
		inside := true
		for _, p := range []rules.Vec{d.now.You.Position, d.now.Foe.Position} {
			x, y := d.screen(p)
			inside = inside && image.Pt(int(x), int(y)).In(duelWater.Inset(80))
		}
		if inside && want < 1.5*d.zoom {
			return
		}
		d.zoom = want
	} else {
		d.zoom += (want - d.zoom) * ease * .4
		pan = pan.Scale(ease * .5)
	}
	d.camera, d.drift = d.camera.Add(pan), d.drift.Add(pan.Scale(d.zoom))
}

// screen places a point of the fight on the water.
func (d *duel) screen(p rules.Vec) (float64, float64) {
	p = p.Sub(d.camera).Scale(d.zoom)
	return float64(duelWater.Dx())/2 + p.X, float64(duelWater.Dy())/2 + 2 + p.Y
}
