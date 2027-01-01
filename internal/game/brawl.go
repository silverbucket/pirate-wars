package game

import (
	"fmt"
	"hash/fnv"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// maxOnDeck keeps the deck readable. In a bigger crew the others stay below.
const maxOnDeck = 16

type brawlState int

const (
	brawlReady brawlState = iota
	brawlOn
	brawlEnding // the last blow plays out
	brawlOver   // the page that says what it cost
)

// brawl is a mutiny being fought, in earnest or for practice. The rules live in
// internal/mutiny. This half carries the player's orders in and shows what
// happens. Nothing here is saved: a reloaded mutiny starts again.
type brawl struct {
	fight    *mutiny.Fight
	raid     *deckBattle
	practice bool
	pick     int      // which practice crew
	leader   *officer // nil when one of the hands leads
	friends  []*officer
	below    int // hands who don't fit on deck
	state    brawlState
	age      float64 // seconds in this state
	clock    float64
	paused   bool
	progress float64 // seconds of play not yet stepped
	was      []mutiny.Vec
	walked   []float64
	orders   mutiny.Orders
	byMouse  bool // the last strike came from the mouse, so it aims
	letGo    bool // the click that started the fight is still down
	cursor   image.Point
	moved    float64 // when the pointer last moved
	page     brawlPage
	gone     bool // the ringleader's officer has left
	wounded  int  // hands hurt in the fight
	brawlShow
}

// brawlPage is what the last page says.
type brawlPage struct {
	title string
	lines []string
}

// practiceCrews are the three ways a mutiny opens.
var practiceCrews = []struct {
	name string
	crew mutiny.Crew
}{
	{"Unpaid, no friends", mutiny.Crew{Hands: 12, Owed: true}},
	{"Unpaid, one friend", mutiny.Crew{Hands: 12, Owed: true, Friends: []string{"Mara"}}},
	{"Well treated", mutiny.Crew{Hands: 12, Seasoned: true, Friends: []string{"Mara"}}},
}

// ringleader is the officer who trusts you least, if one of them has turned.
func (c *shipCompany) ringleader() *officer {
	var worst *officer
	for i := range c.Officers {
		h := c.hero(i)
		turned := h.Promise.betrayed(c.Command.ID) || c.trustMorale(h) < 0
		if turned && h.Profile.fitToLead() && (worst == nil || c.regard(h) < c.regard(worst)) {
			worst = h
		}
	}
	return worst
}

// loyal lists the officers who would fight for you.
func (c *shipCompany) loyal() []*officer {
	var out []*officer
	for i := range c.Officers {
		if h := c.hero(i); c.trustLabel(h) == "Loyal" && h.Profile.fitToLead() {
			out = append(out, h)
		}
	}
	return out
}

// mutinySides is who would fight if the crew rose now.
func (gs *GameState) mutinySides() (crew mutiny.Crew, below int) {
	c := &gs.company
	h := fnv.New32a()
	fmt.Fprint(h, gs.seed, gs.clock.CurrentTick())
	crew = mutiny.Crew{
		Hands: max(1, c.readyHands()), Owed: gs.stores.Arrears > 0, Seasoned: c.Experience >= float64(crewGrades[2].from),
		Health: 10 + 6*float64(c.Profile.Health)/100, Seed: h.Sum32(),
	}
	if lead := c.ringleader(); lead != nil {
		crew.Leader = firstName(lead.Name)
	} else {
		crew.Hands--
	}
	for _, h := range c.loyal() {
		crew.Friends = append(crew.Friends, firstName(h.Name))
	}
	below = max(0, crew.Hands-maxOnDeck)
	crew.Hands -= below
	return crew, below
}

// beginBrawl opens the fight for the ship. It waits on its first page.
func (gs *GameState) beginBrawl() {
	c := &gs.company
	crew, below := gs.mutinySides()
	b := newBrawl(crew)
	b.leader, b.friends, b.below = c.ringleader(), c.loyal(), below
	gs.brawl = b
	gs.notice = notice{}
	ViewType = world.ViewTypeBrawl
}

func (gs *GameState) practiseBrawl(pick int) {
	crew := practiceCrews[pick].crew
	crew.Leader, crew.Seed = "Pike", rand.Uint32()
	b := newBrawl(crew)
	b.practice, b.pick = true, pick
	gs.duel, gs.brawl = nil, b
	gs.notice = notice{}
	ViewType = world.ViewTypeBrawl
}

func newBrawl(crew mutiny.Crew) *brawl {
	b := &brawl{fight: mutiny.New(crew)}
	b.reset()
	return b
}

func (b *brawl) enter(s brawlState) { b.state, b.age = s, 0 }

// leaveBrawl closes the last page.
func (gs *GameState) leaveBrawl() {
	b := gs.brawl
	if b.practice {
		gs.brawl = nil
		ViewType = world.ViewTypeTitle
		return
	}
	if b.state != brawlOver {
		return
	}
	gs.brawl = nil
	if gs.loss.months > 0 {
		ViewType = world.ViewTypeLoss
		return
	}
	gs.paused = true
	ViewType = gs.seaView()
}

func (gs *GameState) brawlKeys() KeyMap {
	b, quit := gs.brawl, quitItem()
	quit.exec = func(gs *GameState) { // the fight waits while you decide
		if b != nil {
			b.paused = b.state == brawlOn
		}
		keyQuit(gs)
	}
	if b != nil && b.raid != nil {
		return gs.raidKeys(quit)
	}
	keys := KeyMap{
		{key: []string{"Enter"}, label: "Fight", exec: func(gs *GameState) {
			switch {
			case b.state == brawlReady:
				b.start()
			case b.state == brawlOver && b.practice:
				gs.practiseBrawl(b.pick)
				gs.brawl.start()
			case b.state == brawlOver:
				gs.leaveBrawl()
			default:
				b.paused = false
			}
		}},
		{key: []string{"P"}, label: "Pause", exec: func(*GameState) {
			if b.state == brawlOn {
				b.paused = !b.paused
			}
		}},
		quit,
	}
	if b == nil || !b.practice {
		return append(keys, keyItem{key: []string{"Escape"}, exec: func(*GameState) {
			if b != nil && b.state == brawlOn {
				b.paused = !b.paused
			}
		}})
	}
	for i := range practiceCrews {
		keys = append(keys, keyItem{key: []string{strconv.Itoa(i + 1)}, exec: func(gs *GameState) {
			if b.state == brawlReady || b.state == brawlOver {
				gs.practiseBrawl(i)
			}
		}})
	}
	return append(keys, keyItem{key: []string{"Escape"}, label: "Title", exec: (*GameState).leaveBrawl})
}

func (b *brawl) start() {
	b.enter(brawlOn)
	b.letGo, b.byMouse, b.orders = true, false, mutiny.Orders{}
	b.mark()
}

// readBrawl turns the keys, the pointer and touches into orders.
func (gs *GameState) readBrawl() {
	b := gs.brawl
	if b.state != brawlOn {
		return
	}
	if !ebiten.IsFocused() && !b.paused {
		b.paused = true
		gs.refreshActionBar()
	}
	held := func(keys ...ebiten.Key) bool { return slices.ContainsFunc(keys, ebiten.IsKeyPressed) }
	hit := func(keys ...ebiten.Key) bool { return slices.ContainsFunc(keys, inpututil.IsKeyJustPressed) }
	axis := func(back, on bool) float64 { return float64(btoi(on) - btoi(back)) }
	strike, block := []ebiten.Key{ebiten.KeyJ, ebiten.KeySpace}, []ebiten.Key{ebiten.KeyK, ebiten.KeyShiftLeft, ebiten.KeyShiftRight}
	o := mutiny.Orders{
		X:      axis(held(ebiten.KeyA, ebiten.KeyArrowLeft), held(ebiten.KeyD, ebiten.KeyArrowRight)),
		Y:      axis(held(ebiten.KeyW, ebiten.KeyArrowUp), held(ebiten.KeyS, ebiten.KeyArrowDown)),
		Strike: held(strike...), Block: held(block...), Fresh: b.orders.Fresh || hit(strike...),
	}
	if hit(strike...) || hit(block...) {
		b.byMouse = false
	}
	at := image.Pt(ebiten.CursorPosition())
	if at != b.cursor {
		b.cursor, b.moved = at, b.clock
	}
	left, right := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft), ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	tapped := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if !left {
		b.letGo = false
	}
	switch {
	case b.letGo:
	case at.In(brawlBlock):
		o.Block = o.Block || left
	case at.In(brawlDeck) || at.In(brawlStrike):
		o.Strike, o.Fresh = o.Strike || left, o.Fresh || tapped
		b.byMouse = b.byMouse || tapped && at.In(brawlDeck)
	}
	o.Block = o.Block || right
	for _, id := range ebiten.AppendTouchIDs(nil) {
		p := image.Pt(ebiten.TouchPosition(id))
		switch {
		case p.In(brawlStrike):
			o.Strike, o.Fresh = true, o.Fresh || inpututil.TouchPressDuration(id) == 1
		case p.In(brawlBlock):
			o.Block = true
		case p.In(brawlDeck): // walk to the finger
			to := b.onDeck(p)
			if x, y := to.X-b.fight.You.X, to.Y-b.fight.You.Y; math.Hypot(x, y) > 12 {
				o.X, o.Y = x, y
			}
		}
	}
	if b.byMouse && b.clock-b.moved < 1.2 {
		aim := b.onDeck(at)
		o.Aim = &aim
	}
	b.orders = o
}

// mark remembers where everyone stands, so the screen can glide on from there.
func (b *brawl) mark() {
	b.was, b.walked = b.was[:0], b.walked[:0]
	for _, m := range b.fight.Men {
		b.was, b.walked = append(b.was, m.Vec), append(b.walked, m.Walk)
	}
}

// advanceBrawl runs the fight in place of the voyage.
func (gs *GameState) advanceBrawl(tps int) bool {
	b, d := gs.brawl, 1/float64(tps)
	b.sounds = b.sounds[:0] // unheard ones, if the game is muted
	if b.paused {
		return false
	}
	b.clock += d
	b.age += d
	b.shown(d, gs.settings.ReducedMotion)
	switch b.state {
	case brawlOn:
		slow := b.lesson()
		if slow == nil && b.inLesson {
			b.lessons++
		}
		b.inLesson = slow != nil
		if b.stop > 0 { // a hard blow holds the picture for a moment
			b.stop -= d
			return false
		}
		if slow != nil {
			if slow.Wind <= blockTime {
				d *= .3
			} else {
				d *= .55
			}
		}
		for b.progress += d; b.progress >= mutiny.Step && b.state == brawlOn; b.progress -= mutiny.Step {
			b.mark()
			if b.raid != nil {
				runner := b.raid.Runner
				b.stepRaid()
				if runner != b.raid.Runner {
					gs.refreshActionBar()
				}
				if b.state == brawlEnding {
					return true
				}
				continue
			}
			b.fight.Step(b.orders)
			b.orders.Fresh = false
			b.hear()
			if b.fight.Ending != mutiny.Fighting {
				if !b.practice {
					gs.settleBrawl()
				}
				b.page = b.lastPage(gs)
				b.enter(brawlEnding)
			}
		}
	case brawlEnding:
		if b.raid != nil {
			b.fight.Coast(d)
			if b.age >= 1.2 {
				b.enter(brawlOver)
				return true
			}
			return false
		}
		if b.lunging() {
			b.age = 0
			return false
		}
		b.finale(b.age, d, gs.settings.ReducedMotion)
		if b.age > b.endLength() {
			b.enter(brawlOver)
			return true
		}
	}
	return false
}

// settleBrawl carries the ending into the voyage. It runs at the last blow, so
// nobody can leave before it counts.
func (gs *GameState) settleBrawl() {
	b, c := gs.brawl, &gs.company
	f := b.fight
	leader := "one of the hands"
	if b.leader != nil {
		leader = b.leader.Name
	}
	if f.Ending != mutiny.Won {
		gs.record(logEntry{Event: logEvent("Lost the ship to a mutiny led by " + leader)})
		gs.loss = lossPlan{cause: "Turned out by the crew", months: 3}
		if b.leader != nil {
			gs.loss.cause = "Turned out by " + leader
		}
		gs.dismissMutineer()
		return
	}
	gs.moraleEvent(logEvent("Put down a mutiny led by "+leader), lowMorale-gs.stores.Morale, 0)
	gs.stores.Heard = false
	gs.heardWarning() // The fight answered the month that set it off.
	if b.leader == nil && c.readyHands() > 1 {
		c.Hands--
		b.gone = true
	}
	b.wounded = min((b.handsDown()+3)/4, c.readyHands()-1)
	c.Wounded += b.wounded
	if b.wounded > 0 {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s wounded in the mutiny", handCount(b.wounded)))})
	}
	if f.You.HP <= mutiny.BadlyOff {
		gs.hurtInBattle(captainID, officerHurt)
	}
	for i, h := range b.friends {
		if m := b.friendAt(i); !m.Up() && !m.Gone {
			gs.hurtInBattle(strconv.Itoa(h.Home), officerHurt)
		}
	}
	gs.dismissMutineer()
}

// dismissMutineer puts an officer who led the crew against you out of the
// company. If someone will give them a ship, you may meet them again.
func (gs *GameState) dismissMutineer() {
	b, c := gs.brawl, &gs.company
	if b.leader == nil {
		return
	}
	i := slices.IndexFunc(c.Officers, func(h officer) bool { return h.Home == b.leader.Home })
	h := c.Officers[i]
	b.leader = &h
	// The slice below moves the others along, so find each friend again.
	homes := make([]int, len(b.friends))
	for i, f := range b.friends {
		homes[i] = f.Home
	}
	steered := c.helmsman() != nil
	h.Post = ""
	if h.Home > 0 && h.Home <= len(gs.recruits) && c.Former.Hero.Home == 0 && len(gs.npcs.GetList()) > 0 {
		c.Former = formerCaptain{Hero: h, Due: gs.clock.CurrentTick() + economy.TicksPerMonth}
	} else if h.Home > len(gs.recruits) { // A hand you trained has no port to be found in.
		c.book.Drop(c.who(&h))
	}
	c.Officers = slices.Delete(c.Officers, i, i+1)
	for i, home := range homes {
		b.friends[i] = c.person(home + 1)
	}
	gs.watchChanged(steered)
	gs.heroIndex = 0
	gs.record(logEntry{Event: logEvent(h.Name + " left your crew after the mutiny")})
}

func handCount(n int) string {
	if n == 1 {
		return "1 hand"
	}
	return fmt.Sprintf("%d hands", n)
}

// friendAt is the i-th loyal officer on deck.
func (b *brawl) friendAt(i int) *mutiny.Man {
	for _, m := range b.fight.Men {
		if m.Kind == mutiny.Officer {
			if i == 0 {
				return m
			}
			i--
		}
	}
	return nil
}

// handsDown counts the hands who were beaten down, on either side.
func (b *brawl) handsDown() int {
	n := 0
	for _, m := range b.fight.Men {
		n += btoi(m.Kind == mutiny.Hand && !m.Up() && !m.Yielded && !m.Gone)
	}
	return n
}
