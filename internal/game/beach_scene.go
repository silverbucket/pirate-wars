package game

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"pirate-wars/internal/beach"
	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

type beachState int

const (
	beachBrief   beachState = iota // what it costs
	beachRunIn                     // you have the wheel
	beachRaising                   // the hands make a tavern of her
	beachWalk                      // you're ashore
	beachMonths                    // practice only, between two visits
)

const (
	theOfficer   = beach.Who("officer") // whoever came ashore with you
	raisingTime  = 9.
	strollSpeed  = 112.
	earshot      = 40.
	driftwood    = 3
	practiceGap  = 4 // months
	practiceShip = "Marigold"
)

// beachScene is the beach while you're there. What lasts is in beach.Village.
type beachScene struct {
	practice bool
	site     common.Coordinates
	seed     uint32
	pick     int // which of the ships in your wake
	ship     string
	hull     string
	price    int

	state    beachState
	age      float64 // seconds in this state
	clock    float64
	progress float64
	paused   bool

	land  *beach.Landing
	wheel float64
	held  bool // the pointer is down on the water

	village *beach.Village
	facts   beach.Facts
	away    int // months since the last visit, or 0 on the same one
	ground  beach.Ground
	folk    []*villager
	officer *officer
	you     villager
	way     []beach.Vec // where you're walking, a corner at a time
	seek    beach.Who   // who you're walking up to

	talking beach.Who
	pages   []string
	page    int
	heard   map[beach.Who]bool
	wood    [driftwood]bool
	goat    beach.Vec

	beachShow
}

type villager struct {
	beach.Vec
	who   beach.Who
	home  beach.Vec
	walk  float64
	moved bool
}

func (b *beachScene) enter(s beachState) { b.state, b.age = s, 0 }

func (b *beachScene) hear(name string, gain float64) {
	b.sounds = append(b.sounds, brawlSound{name, gain})
}

// beginLanding shows what it costs before you bring her in.
func (gs *GameState) beginLanding(site common.Coordinates) {
	gs.beach = &beachScene{site: site, seed: uint32(gs.seed) ^ uint32(site.X)*73856093 ^ uint32(site.Y)*19349663}
	gs.beach.offer(gs, 0)
	gs.slowDown()
	gs.notice = notice{}
	ViewType = world.ViewTypeBeach
}

// offer sets up the approach for one of the ships in your wake.
func (b *beachScene) offer(gs *GameState, pick int) {
	b.pick = pick
	b.ship, b.hull, b.price = practiceShip, "sloop", 16
	if !b.practice {
		p := b.prize(gs)
		b.ship, b.hull, b.price = p.Name, strings.ToLower(p.Vessel.Specs().Name), p.salePrice()
	}
	b.officer = gs.company.spokesman()
	b.land = beach.Approach(b.seed)
	b.cam = b.land.Y - beach.View*.72
	b.enter(beachBrief)
}

func (b *beachScene) prize(gs *GameState) *prizeShip {
	list := gs.beachable()
	if len(list) == 0 {
		return nil
	}
	return list[b.pick%len(list)]
}

func (gs *GameState) practiseBeach() {
	gs.duel = nil
	gs.beach = &beachScene{practice: true, seed: rand.Uint32()}
	gs.beach.offer(gs, 0)
	gs.notice = notice{}
	ViewType = world.ViewTypeBeach
}

// visitTavern goes ashore at a tavern you already have.
func (gs *GameState) visitTavern() {
	t := gs.tavern
	b := &beachScene{site: t.Site, ship: t.Village.Ship, hull: t.Village.Hull, village: &t.Village, officer: gs.company.spokesman(), facts: gs.beachFacts()}
	if months := gs.monthsAway(); t.Village.Arrive(months) {
		b.away = months
		gs.steppedAshore()
		for _, s := range t.Village.News() {
			gs.record(logEntry{Event: logEvent(s)})
		}
	}
	gs.beach = b
	b.step(gs)
	gs.slowDown()
	gs.notice = notice{}
	ViewType = world.ViewTypeBeach
}

// step puts you on the sand by your boat.
func (b *beachScene) step(gs *GameState) {
	v := b.village
	b.ground = beach.Lay(v.At, v.Heading)
	b.you = villager{Vec: b.ground.Clear(b.ground.Boat)}
	b.heard, b.talking, b.pages, b.way, b.seek = map[beach.Who]bool{}, "", nil, nil, ""
	b.wood = [driftwood]bool{}
	b.folk = nil
	for _, w := range v.Here() {
		b.folk = append(b.folk, &villager{who: w})
	}
	if b.officer != nil {
		b.folk = append(b.folk, &villager{who: theOfficer})
	}
	b.settle()
	for _, f := range b.folk {
		f.Vec = f.home
	}
	b.goat = beach.Vec{X: b.ground.Fire.X - 34, Y: b.ground.Fire.Y - 10}
	b.cam = 0
	b.enter(beachWalk)
	gs.refreshActionBar()
}

// settle decides where everybody stands. It says how they're getting on before
// anybody speaks.
func (b *beachScene) settle() {
	g, v := &b.ground, b.village
	near := func(p beach.Vec, x, y float64) beach.Vec { return beach.Vec{X: p.X + x, Y: p.Y + y} }
	hut := func(i int) beach.Vec { return near(g.Huts[min(i, len(g.Huts)-1)], 0, 30) }
	at := map[beach.Who]beach.Vec{
		beach.Mags:   near(g.Door, 0, 15),
		beach.Nan:    near(g.Lookout, 0, -8),
		beach.Tobias: hut(3),
		beach.Pip:    near(g.Fire, -26, 4),
		beach.Ines:   near(g.Door, g.Side*44, 8),
		theOfficer:   near(g.Boat, g.Side*34, -18),
	}
	look := v.Look()
	if look.Keel {
		at[beach.Tobias] = near(g.Patch, 0, 30)
	}
	if look.Launched {
		at[beach.Tobias] = near(g.Boat, g.Side*150, -14)
	}
	ring := func(names ...beach.Who) {
		for i, w := range names {
			a := math.Pi * (.05 + 1.95*float64(i)/float64(len(names)))
			at[w] = near(g.Fire, 68*math.Cos(a), 38*math.Sin(a)-2)
		}
	}
	for _, w := range []beach.Who{beach.Tobias, beach.Pip, beach.Ines} {
		if v.Sore(w) != "" {
			at[w] = near(g.Far, 0, 0)
		}
	}
	switch h := v.Open(); {
	case v.Visits == 0 && v.Lit:
		ring(beach.Pip, beach.Nan, beach.Tobias, theOfficer, beach.Mags)
	case look.Wedding:
		at[beach.Tobias], at[beach.Ines] = near(g.Fire, -30, 26), near(g.Fire, 30, 26)
		at[beach.Mags], at[beach.Nan], at[beach.Pip], at[theOfficer] = near(g.Fire, -66, -2), near(g.Fire, -40, -32), near(g.Fire, 64, -4), near(g.Fire, 34, -34)
	case h == nil:
	case h.Beat == "ground":
		at[beach.Mags], at[beach.Tobias] = near(g.Patch, -36, 6), near(g.Patch, 36, 6)
	case h.Beat == "goat":
		at[beach.Mags] = near(g.Fire, 34, 6)
	case h.Beat == "stranger":
		at[beach.Ines], at[beach.Nan] = near(g.Fire, 30, 4), near(g.Fire, 62, -16)
	case h.Beat == "bell":
		at[beach.Tobias] = near(g.Mound, 30, 10)
	}
	for _, f := range b.folk {
		f.home = g.Clear(at[f.who])
	}
	for range 6 { // nobody stands on anybody's feet
		for i, f := range b.folk {
			for _, o := range b.folk[:i] {
				if d := beach.Dist(f.home, o.home); d < 27 {
					f.home = g.Clear(beach.Vec{X: f.home.X + 9 + float64(i), Y: f.home.Y + 3})
				}
			}
		}
	}
}

// leaveBeach goes back to your ship, or to the title from practice.
func (gs *GameState) leaveBeach() {
	b := gs.beach
	gs.beach = nil
	if b.practice {
		ViewType = world.ViewTypeTitle
		return
	}
	gs.paused = true
	ViewType = gs.seaView()
}

func (gs *GameState) beachKeys() KeyMap {
	b, quit := gs.beach, quitItem()
	if b == nil {
		return KeyMap{quit}
	}
	quit.exec = func(gs *GameState) {
		b.paused = b.state == beachRunIn
		keyQuit(gs)
	}
	sail := func(s beach.Sail) func(*GameState) {
		return func(*GameState) {
			if b.state == beachRunIn {
				b.paused, b.land.Sail = false, s
			}
		}
	}
	trim := func(by beach.Sail) func(*GameState) {
		return func(gs *GameState) { sail(max(beach.Furled, min(beach.FullSail, b.land.Sail+by)))(gs) }
	}
	keys := KeyMap{
		{key: []string{"Enter"}, label: "Go on", exec: b.press},
		{key: []string{"P"}, label: "Pause", exec: func(*GameState) { b.paused = b.state == beachRunIn && !b.paused }},
		{key: []string{"Escape"}, label: "Leave", exec: b.escape},
		quit,
	}
	switch b.state {
	case beachBrief:
		keys = append(keys, keyItem{key: []string{"N"}, label: "Another ship", exec: func(gs *GameState) {
			if !b.practice && len(gs.beachable()) > 1 {
				b.offer(gs, (b.pick+1)%len(gs.beachable()))
			}
		}})
	case beachRunIn:
		keys = append(keys,
			keyItem{key: []string{"1"}, label: "Full sail", exec: sail(beach.FullSail)},
			keyItem{key: []string{"2"}, label: "Half sail", exec: sail(beach.HalfSail)},
			keyItem{key: []string{"3"}, label: "Furl", exec: sail(beach.Furled)},
			keyItem{key: []string{"W", "Up"}, exec: trim(1)}, keyItem{key: []string{"S", "Down"}, exec: trim(-1)})
	case beachWalk:
		keys = append(keys,
			keyItem{key: []string{"1"}, exec: func(gs *GameState) { b.decide(gs, 0) }},
			keyItem{key: []string{"2"}, exec: func(gs *GameState) { b.decide(gs, 1) }},
			keyItem{key: []string{"B"}, label: "Back aboard", exec: b.aboard})
	}
	return keys
}

// press is Enter: the next thing to do, whatever that is here.
func (b *beachScene) press(gs *GameState) {
	switch b.state {
	case beachBrief:
		if b.block(gs) == "" {
			b.enter(beachRunIn)
		}
	case beachRunIn:
		b.paused = false
	case beachRaising:
		b.age = max(b.age, raisingTime)
	case beachMonths:
		b.away = practiceGap
		b.village.Arrive(practiceGap)
		b.step(gs)
	case beachWalk:
		switch {
		case b.more():
			b.page++
		case b.canLight():
			b.village.Lit = true
			b.settle()
			b.pages, b.talking = nil, ""
			b.heard = map[beach.Who]bool{}
			b.lit = b.clock
			b.hear("join", .8)
			b.hear("mug", .9)
		case b.talking != "":
			b.page = 0
		}
	}
}

func (b *beachScene) escape(gs *GameState) {
	if b.practice || b.state == beachBrief {
		gs.leaveBeach()
		return
	}
	switch b.state {
	case beachRunIn:
		if b.land.State == beach.Sailing { // until she touches, you can still think better of it
			gs.leaveBeach()
			gs.setNotice("You turned the " + b.ship + " away. She is still yours.")
		}
	case beachWalk:
		b.aboard(gs)
	}
}

// aboard leaves the beach. In practice the months pass while you wait.
func (b *beachScene) aboard(gs *GameState) {
	if b.practice {
		b.talking, b.pages = "", nil
		b.enter(beachMonths)
		return
	}
	gs.leaveBeach()
}

// block is why you can't bring this ship in.
func (b *beachScene) block(gs *GameState) string {
	if b.practice {
		return ""
	}
	return gs.foundReason(b.prize(gs))
}

func (b *beachScene) more() bool { return b.page < len(b.pages)-1 }

func (b *beachScene) carried() (n int) {
	for _, got := range b.wood {
		n += btoi(got)
	}
	return n
}

func (b *beachScene) canLight() bool {
	return b.state == beachWalk && b.village.Visits == 0 && !b.village.Lit && b.carried() == driftwood && beach.Dist(b.you.Vec, b.ground.Fire) < earshot+14
}

// choices are the answers you can give whoever you're talking to, once they've
// said their piece.
func (b *beachScene) choices() []beach.Choice {
	if b.state != beachWalk || b.talking == "" || b.more() {
		return nil
	}
	return b.village.Choices(b.talking)
}

func (b *beachScene) decide(gs *GameState, i int) {
	list := b.choices()
	if i >= len(list) || !b.village.Decide(list[i].ID) {
		return
	}
	if said := b.village.Decided(); !b.practice && len(said) > 0 {
		gs.record(logEntry{Event: logEvent(said[len(said)-1])})
	}
	b.hear("join", .7)
	b.heard = map[beach.Who]bool{b.talking: true} // everyone has something to say about it
	b.settle()
	b.speak(b.talking)
}

// speak starts somebody talking.
func (b *beachScene) speak(w beach.Who) {
	b.talking, b.page, b.heard[w] = w, 0, true
	if w == theOfficer {
		b.pages = b.officerSays()
		return
	}
	b.village.Met[w] = true
	b.pages = b.village.Talk(w, b.facts)
}

// readBeach takes the keys that are held, and the pointer.
func (gs *GameState) readBeach() {
	b := gs.beach
	if b == nil {
		return
	}
	held := func(keys ...ebiten.Key) bool { return slices.ContainsFunc(keys, ebiten.IsKeyPressed) }
	x := float64(btoi(held(ebiten.KeyD, ebiten.KeyArrowRight)) - btoi(held(ebiten.KeyA, ebiten.KeyArrowLeft)))
	y := float64(btoi(held(ebiten.KeyS, ebiten.KeyArrowDown)) - btoi(held(ebiten.KeyW, ebiten.KeyArrowUp)))
	switch b.state {
	case beachRunIn:
		if !ebiten.IsFocused() && !b.paused {
			b.paused = true
			gs.refreshActionBar()
		}
		at, down := image.Pt(ebiten.CursorPosition()), ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		for _, id := range ebiten.AppendTouchIDs(nil) {
			at, down = image.Pt(ebiten.TouchPosition(id)), true
		}
		if b.held = b.held && down; b.held { // steer for the pointer
			x = max(-1, min(1, (float64(at.X)/beachScale-b.land.X)/40))
		}
		b.wheel = x
	case beachWalk:
		if x != 0 || y != 0 {
			b.way, b.seek = nil, ""
		}
		b.stride = beach.Vec{X: x, Y: y}
	}
}

// tapBeach steers at sea and walks ashore.
func (gs *GameState) tapBeach(p image.Point) {
	b := gs.beach
	if b == nil || !p.In(beachSea) {
		return
	}
	switch b.state {
	case beachRunIn:
		b.held = true
	case beachWalk:
		to := beach.Vec{X: float64(p.X) / beachScale, Y: float64(p.Y)/beachScale + b.cam}
		who := beach.Who("")
		for _, f := range b.folk {
			if beach.Dist(to, beach.Vec{X: f.X, Y: f.Y - 8}) < 24 {
				who = f.who
			}
		}
		b.walkTo(to, who)
	}
}

// walkTo sets off for a spot, or for somebody.
func (b *beachScene) walkTo(to beach.Vec, who beach.Who) {
	if f := b.person(who); f != nil {
		to = f.home
	}
	b.seek, b.way = who, b.ground.Route(b.you.Vec, b.ground.Clear(to))
}

// advanceBeach runs the beach in place of the voyage.
func (gs *GameState) advanceBeach(tps int) bool {
	b, d := gs.beach, 1/float64(tps)
	if b == nil || b.paused {
		return false
	}
	b.clock += d
	b.age += d
	b.shake = max(0, b.shake-d*22)
	before := b.barState()
	switch b.state {
	case beachRunIn:
		b.runIn(gs, d)
	case beachRaising:
		b.raise(gs, d)
	case beachWalk:
		b.stroll(d)
	}
	return b.barState() != before
}

// barState is everything the buttons show.
func (b *beachScene) barState() string {
	light := b.canLight()
	return fmt.Sprint(b.state, b.talking, b.page, b.more(), light, len(b.choices()), b.land != nil && b.land.State != beach.Sailing)
}

func (b *beachScene) runIn(gs *GameState, d float64) {
	l := b.land
	for b.progress += d; b.progress >= beach.Step; b.progress -= beach.Step {
		was := l.State
		if l.Step(b.wheel) {
			b.shake = 14
			b.hear("crash", 1)
		} else if was == beach.Sailing && l.State == beach.Sliding {
			b.shake = 4
			b.hear("creak", 1)
		}
		if was == beach.Sailing && l.State == beach.Sliding { // she's here for good
			b.village = &beach.Village{Ship: b.ship, Hull: b.hull, Seed: b.seed, Met: map[beach.Who]bool{}, Faces: gs.beachFaces()}
			if !b.practice {
				gs.foundTavern(b.prize(gs), b.site, b.seed)
				b.village = &gs.tavern.Village
			}
			b.facts = beach.Facts{Captain: firstName(gs.company.Captain)}
			b.village.At, b.village.Heading, b.village.Cracks = l.Rest(), l.Heading, l.Cracks
		}
	}
	if want := max(0, l.Y-beach.View*.72); b.cam != want {
		b.cam += (want - b.cam) * min(1, 4*d)
		if b.cam < .5 && want == 0 {
			b.cam = 0
		}
	}
	if l.State == beach.Ashore && b.cam < 2 {
		b.cam = 0
		b.ground = beach.Lay(l.Vec, l.Heading)
		b.enter(beachRaising)
	}
}

// raise is the afternoon in which a wreck becomes a tavern.
func (b *beachScene) raise(gs *GameState, d float64) {
	if int(b.age/.55) != int((b.age-d)/.55) && b.age < raisingTime-1.5 {
		b.hear([]string{"blow", "break", "blow", "creak"}[int(b.age/.55)%4], .5)
	}
	if b.age >= raisingTime {
		b.hear("mug", 1)
		b.step(gs)
	}
}

func toward(from, to beach.Vec, d float64) (beach.Vec, bool) {
	far := beach.Dist(from, to)
	if far <= d {
		return to, false
	}
	return beach.Vec{X: from.X + (to.X-from.X)/far*d, Y: from.Y + (to.Y-from.Y)/far*d}, true
}

func (b *beachScene) stroll(d float64) {
	you := &b.you
	from := you.Vec
	step := b.stride
	var met *villager // whoever you set out to see
	if n := math.Hypot(step.X, step.Y); n > 0 {
		you.Vec = b.ground.Clear(beach.Vec{X: from.X + step.X/n*strollSpeed*d, Y: from.Y + step.Y/n*strollSpeed*d})
	} else if len(b.way) > 0 {
		next, more := toward(from, b.way[0], strollSpeed*d)
		if you.Vec = b.ground.Clear(next); !more {
			b.way = b.way[1:]
		}
		if f := b.person(b.seek); f != nil && beach.Dist(you.Vec, f.Vec) < 29 || len(b.way) == 0 {
			if f != nil && beach.Dist(you.Vec, f.Vec) < earshot {
				met = f
			}
			b.way, b.seek = nil, ""
		}
	}
	gone := beach.Dist(from, you.Vec)
	you.walk, you.moved = you.walk+gone*.16, gone > .05
	for _, f := range b.folk {
		if f.who == b.talking && beach.Dist(f.Vec, you.Vec) < earshot+16 {
			f.moved = false // they finish what they're telling you first
			continue
		}
		was := f.Vec
		f.Vec, f.moved = toward(f.Vec, f.home, 58*d)
		if far := beach.Dist(f.Vec, you.Vec); far < 27 && far < beach.Dist(was, you.Vec) {
			f.Vec, f.moved = was, false // they stop beside you, not on top of you
		}
		f.walk += beach.Dist(was, f.Vec) * .18
	}
	if b.village.Visits == 0 && !b.village.Lit {
		for i, p := range b.ground.Wood {
			if !b.wood[i] && beach.Dist(you.Vec, p) < 24 {
				b.wood[i] = true
				b.hear("grab", .8)
			}
		}
	}
	// Whoever is nearest talks to you. They stop when you walk off.
	var near *villager
	if f := met; f != nil && f.who != b.talking {
		b.speak(f.who)
		return
	}
	for _, f := range b.folk {
		if far := beach.Dist(f.Vec, you.Vec); far < earshot && !f.moved && (near == nil || far < beach.Dist(near.Vec, you.Vec)) {
			near = f
		}
	}
	if f := b.person(b.talking); f != nil && beach.Dist(f.Vec, you.Vec) < earshot+16 && near != nil && (near == f || beach.Dist(near.Vec, you.Vec) > beach.Dist(f.Vec, you.Vec)-9) {
		return
	}
	switch {
	case near != nil:
		b.speak(near.who)
		b.hear("glass", .35)
	case b.talking != "":
		b.talking, b.pages, b.page = "", nil, 0
	}
}

func (b *beachScene) person(w beach.Who) *villager {
	for _, f := range b.folk {
		if f.who == w && w != "" {
			return f
		}
	}
	return nil
}

func (b *beachScene) soundscape() soundscape {
	if b == nil || b.state < beachWalk {
		return onWater("", .8, timbers)
	}
	if b.state == beachMonths {
		return onWater("", .6)
	}
	return onWater("tavern", .5, tavernNoise...)
}

// officerSays is for the officer who came ashore with you. They stay in your
// crew.
func (b *beachScene) officerSays() []string {
	v, h := b.village, b.officer
	if v.Visits == 0 {
		if v.Lit {
			return []string{"To the " + v.Ship + "! She never did like the open sea."}
		}
		if h.Background == "Packet runner" {
			return []string{"My family’s inn had four walls and a cat. This one has a keel. I like this one better.", "I’m staying with you, Captain. But I’ll know where to find a chair."}
		}
		return []string{"I gave her a year, the day I first saw her. I meant in the water.", "Say hello to everyone, Captain. They’re staying because you asked."}
	}
	pool := []string{
		"I’ll mind the boat, Captain. They’d rather tell you than me.",
		"I had to duck to get in the door. I’m not tall. The door’s just wrong.",
		"Funny. I keep checking her sails.",
		"They asked if we were stopping for supper. I said you’d decide.",
		"I counted the plates. They’d set one for you before we’d dropped anchor.",
	}
	if v.Open() != nil {
		return []string{"They’ve been waiting for you to settle something. I’d hear them both out first."}
	}
	return []string{pool[v.Visits%len(pool)]}
}
