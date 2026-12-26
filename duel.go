package main

import (
	"fmt"
	"image"
	"math"
	"strings"

	rules "pirate-wars/cmd/battle"
	"pirate-wars/cmd/world"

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

// duel is the practice fight on the title screen. The rules live in
// cmd/rules. This half carries the player's orders in and draws what a
// captain could see. The voyage behind it never moves.
type duel struct {
	fight     *rules.Fight
	last, now rules.View // the two steps the screen glides between
	orders    rules.Orders
	paused    bool
	progress  int
	clock     float64 // seconds under way, for waves and canvas
	trails    [2][]rules.Vec
	bank      [2]float64
	camera    rules.Vec
	drift     rules.Vec // how far the camera has moved over the sea, in pixels
	zoom      float64   // pixels to a tactical length
	opening   int
	slow      bool
	ranges    []float64 // recent distances, to tell who is gaining
	rival     int       // skill of the brig's captain
	effects   []duelEffect
	refusal   duelEffect // why the last order to fire was not obeyed
	asking    bool       // surrender or fight on?
	scene     world.DuelScene
}

// openings are the places the practice brig can start from.
var openings = []struct {
	name string
	you  rules.Vec
}{
	{"You start upwind", rules.Vec{X: -2}},
	{"You start downwind", rules.Vec{X: 2}},
	{"She's ahead", rules.Vec{Y: 2}},
	{"She's astern", rules.Vec{Y: -2}},
}

// rivals are the captains you can practise against.
var rivals = []struct {
	name, ship, fight string
	skill             int
	flees             bool
}{
	{"Green captain", "Brig", "Fight green captain", 1, false},
	{"Able captain", "Brig", "Fight able captain", 3, false},
	{"Runaway trader", "Trader", "Chase a trader", 3, true},
}

// shotNames are what the crew call each load, in the order of the keys.
var shotNames = map[rules.Shot]string{rules.Round: "Round", rules.Chain: "Chain", rules.Grape: "Grape"}

// duelEffect is smoke, a splash or a hit, kept only for the screen.
type duelEffect struct {
	kind  rules.Kind
	at    rules.Vec
	born  float64
	text  string
	mine  bool // good news for you
	raked bool
}

func practiceSetup(opening, rival int) rules.Setup {
	you := openings[opening].you
	if rivals[rival].flees {
		you = you.Scale(.6) // a chase starts closer than a fight
	}
	kits := 2
	if rivals[rival].flees {
		kits = 1
	}
	return rules.Setup{
		Version: rules.SetupVersion, RulesID: rules.RulesID, EncounterID: "practice", Seed: 1,
		Wind: rules.Wind{Downwind: 90, Strength: 2},
		Ships: [2]rules.Ship{
			{ShipID: "practice-sloop", CaptainID: "you", Hull: rules.Sloop, Position: you, Trim: rules.Full, MakingWay: true, H: 100, S: 100, G: 100, Hands: 14, Ready: 14, Kits: 2, Morale: 80, Skill: 3},
			{ShipID: "practice-brig", CaptainID: "practice-captain", Hull: rules.Brig, Position: you.Scale(-1), Trim: rules.Full, MakingWay: true, H: 100, S: 100, G: 100, Hands: 32, Ready: 32, Kits: kits, Morale: 80, Skill: rivals[rival].skill, Flees: rivals[rival].flees},
		},
	}
}

func (gs *GameState) beginDuel() { gs.openDuel(0, 0) }

func (gs *GameState) openDuel(opening, rival int) {
	fight, err := rules.New(practiceSetup(opening, rival))
	if err != nil {
		gs.setNotice("Practice duel unavailable")
		return
	}
	d := &duel{fight: fight, paused: true, opening: opening, rival: rival, now: fight.View(rules.A)}
	d.last = d.now
	d.frame(1, false)
	gs.duel = d
	gs.notice = notice{}
	ViewType = world.ViewTypeBattle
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
	return KeyMap{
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
		{key: []string{"W", "Up"}, exec: func(*GameState) { d.setTrim(min(rules.Full, d.trim()+1)) }},
		{key: []string{"S", "Down"}, exec: func(*GameState) { d.setTrim(max(rules.Furled, d.trim()-1)) }},
		{key: []string{"Space"}, exec: func(*GameState) { d.trigger() }},
		{key: []string{"P"}, label: "Pause", exec: func(*GameState) { d.paused, d.asking = !d.paused, false }},
		{key: []string{"Enter"}, exec: func(*GameState) { d.paused, d.asking = false, false }},
		{key: []string{"F"}, label: "Slower", exec: func(*GameState) { d.slow = !d.slow }},
		{key: []string{"R"}, label: "Restart", exec: func(gs *GameState) { gs.openDuel(d.opening, d.rival) }},
		{key: []string{"N"}, label: "Opening", exec: ashore(func(gs *GameState) { gs.openDuel((d.opening+1)%len(openings), d.rival) })},
		{key: []string{"V"}, label: "Rival", exec: ashore(func(gs *GameState) { gs.openDuel(d.opening, (d.rival+1)%len(rivals)) })},
		{label: "Fire port", exec: func(*GameState) { d.fire(rules.Port) }},
		{label: "Fire starboard", exec: func(*GameState) { d.fire(rules.Starboard) }},
		{key: []string{"Y"}, label: "Surrender", exec: func(*GameState) { d.yield() }},
		{key: []string{"Escape"}, label: "Title", exec: (*GameState).leaveDuel},
		// Voyages keep the older battle until NC-7, so leave a door to it here.
		{key: []string{"O"}, label: "Crown Reef voyage", exec: ashore((*GameState).beginBattleVoyage)},
		quitItem(),
	}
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

func (d *duel) setTrim(t rules.Trim) { d.orders.Sail, d.orders.Trim = true, t }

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
	}
	d.clock += 1 / float64(tps)
	d.progress += pace * int(1/rules.StepSeconds)
	if d.progress < tps {
		return false
	}
	d.progress -= tps
	d.step()
	return true
}

// trigger is the one fire key. Only one side can bear on a single enemy, so
// it fires that one. It also sets sail and resumes, but never answers the
// question of striking, which could come up in mid-press.
func (d *duel) trigger() {
	switch {
	case d.asking || d.fight.Done():
	case d.paused:
		d.paused = false
	case d.faces(rules.Port):
		d.fire(rules.Port)
	case d.faces(rules.Starboard):
		d.fire(rules.Starboard)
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
	loaded := d.now.You.Shot
	if d.nextShot() != k {
		// A change of mind also calls off a swap that hasn't begun.
		d.orders.Next, d.orders.Load, d.refusal = [2]rules.Shot{k, k}, [2]rules.Shot{}, duelEffect{}
		if loaded != [2]rules.Shot{k, k} {
			d.refuse(shotNames[k] + " next. Press again to swap it in now.")
		}
		return
	}
	if loaded != [2]rules.Shot{k, k} {
		d.orders.Load = [2]rules.Shot{k, k}
		d.refuse("Loading " + strings.ToLower(shotNames[k]) + " now")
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
	if d.fight.Done() || d.duty() == duty {
		return
	}
	d.orders.Crew = duty
	you := d.now.You
	say := map[rules.Duty]string{rules.SailFirst: "Hands to the sails first.", rules.GunsFirst: "Hands to the guns first.",
		rules.MendHull: "Mending the hull.", rules.MendSails: "Mending the sails."}[duty]
	at, full := you.Hull.Stations(duty, you.Crew), you.Hull.Stations(rules.SailFirst, 1000)
	slow, late := at[rules.Sails] < full[rules.Sails], at[rules.Guns] < full[rules.Guns]
	switch {
	case slow && late:
		say += " You'll sail and load slower."
	case slow:
		say += " You'll sail slower."
	case late:
		say += " Your guns load slower."
	case !duty.Mends():
		say = "You have hands enough for sails and guns."
	}
	d.refuse(say)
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
	if sails && (!hull || you.S < you.H && you.H > failing) {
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
		line += fmt.Sprintf(", %d spare", n)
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
	if d.now.Aim(b).Ready() {
		d.orders.Fire[b] = true
		return
	}
	d.refuse(d.blocked(b))
}

func (d *duel) refuse(why string) {
	d.refusal = duelEffect{at: d.now.You.Position, born: d.clock, text: why}
}

// blocked is why a side can't fire, or nothing if it can.
func (d *duel) blocked(b rules.Battery) string {
	a := d.now.Aim(b)
	switch {
	case a.Guns == 0:
		return "No guns left"

	case a.Loaded < 1:
		return fmt.Sprintf("Loading, %.0f s", math.Ceil((1-a.Loaded)*d.now.You.LoadSeconds(a.Shot)))
	case a.Range > rules.GunRange:
		return "Out of range"
	case a.Range > a.Shot.Reach():
		return "Too far for " + strings.ToLower(shotNames[a.Shot])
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
	switch m.Kind {
	case rules.Fire:
	case rules.Miss:
		e.text = "Missed"
	case rules.Impact:
		part, loss := "hull", m.Harm.Hull
		switch m.Shot {
		case rules.Chain:
			part, loss = "sails", m.Harm.Sails
		case rules.Grape:
			part, loss = "crew", m.Harm.Crew
		}
		e.text = fmt.Sprintf("%d of %d hit, %s -%.0f", m.Hits, m.Pieces, part, loss)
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
	case rules.Mended:
		if m.Actor != rules.A {
			return // you'd see it only in her sides and sails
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
	d.ranges = append(d.ranges, d.now.Range)
	if len(d.ranges) > 16 {
		d.ranges = d.ranges[1:]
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

// advice is one line on what matters now, so nobody needs the manual.
func (d *duel) advice() string {
	v := d.now
	port, starboard := v.Aim(rules.Port), v.Aim(rules.Starboard)
	// The rules read the same way from her deck.
	danger := false
	for _, b := range []rules.Battery{rules.Port, rules.Starboard} {
		danger = danger || v.Threat(b).Ready() && v.Range <= d.herReach()
	}
	turn := d.bringToBear()
	flees, whole := rivals[d.rival].flees, v.Foe.S > 50
	loaded := func(s rules.ShipView) bool { return s.Load[0] >= 1 || s.Load[1] >= 1 }
	switch {
	case v.You.Pieces() == 0:
		return "None of your guns will fire. Get away from her, or surrender with Y."

	case v.You.Trim == rules.Furled:
		return "Your sails are furled. Press 1 for full sail."
	case port.Ready() && port.Rake == rules.SternRake, starboard.Ready() && starboard.Rake == rules.SternRake:
		return "Her stern is open. Fire with Space!"
	case v.Step == 0 && flees:
		return "She means to run. Press 5 to load chain next, fire, then go after her."
	case v.Step == 0:
		return "She has twice your guns. Get into the green water behind her and fire up her stern."
	case flees && whole && (port.Ready() && port.Shot == rules.Chain || starboard.Ready() && starboard.Shot == rules.Chain):
		return "Your chain bears. Fire with Space to tear her sails."
	case v.Wind.OffWind(v.You.Heading) <= v.You.Hull.NoGo()+3 && v.You.Speed < .1:
		return "Too close to the wind. Turn the ring out of the red."
	case danger:
		return "Her loaded guns bear on you. Turn out of the red."
	case v.Clear > 0:
		return "You're losing touch with her. Turn back if you want this fight."

	case flees && whole && v.Range > 2 && d.nextShot() != rules.Chain:
		return "She's faster than you. Press 5 for chain and slow her down."
	case flees && whole && !port.Ready() && !starboard.Ready():
		return "Go after her. Bring a side round within four lengths and use the chain."
	case flees && !whole && d.nextShot() == rules.Chain:
		return "Her sails are in rags. Press 4 for round and get behind her."
	case !loaded(v.Foe):
		return "She has fired both sides. Get behind her now."
	case v.You.H <= failing && v.You.Kits > 0 && !d.duty().Mends() && v.Range > 2:
		return "Your hull is failing. Get clear of her guns and press 9 to mend it."
	case !loaded(v.You):
		return "Both sides are loading. Stay out of the red water."
	case v.Behind() && turn != "":
		return "You're behind her. " + turn
	case v.Range > rules.RakeRange && v.You.Shot[0] == rules.Round && (port.Ready() || starboard.Ready()):
		return "Long range. Close to three lengths, or few shots will tell."
	case port.Ready() || starboard.Ready():
		return "You can hit her. A shot from the green water does far more."
	}
	return "Work round to the green water behind her."
}

// herReach is how far off she'll open fire. A ship that runs tries any shot
// that carries, and the others wait until it's likely to tell.
func (d *duel) herReach() float64 {
	if rivals[d.rival].flees {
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
	you, foe := d.now.You.Position, d.now.Foe.Position
	middle := you.Add(foe).Scale(.5)
	gap := foe.Sub(you)
	want := min(92, float64(duelWater.Dx()-360)/max(1, math.Abs(gap.X)), float64(duelWater.Dy()-250)/max(1, math.Abs(gap.Y)))
	if d.zoom == 0 {
		d.zoom, d.camera = want, middle
	}
	pan := middle.Sub(d.camera)
	if still {
		inside := true
		for _, p := range []rules.Vec{you, foe} {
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
