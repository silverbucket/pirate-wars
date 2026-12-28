package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"pirate-wars/internal/mutiny"

	"github.com/hajimehoshi/ebiten/v2"
)

// blockTime is how long before a blow lands its edge turns gold.
const blockTime = .3

var (
	brawlBlue  = nrgba(169, 213, 255, 255)
	brawlRed   = nrgba(255, 176, 154, 255)
	brawlGold  = nrgba(255, 224, 138, 255)
	brawlPale  = nrgba(223, 231, 238, 255)
	brawlWhite = nrgba(255, 255, 255, 255)
)

// brawlShow is everything the screen remembers about a fight that the rules
// don't: words, sparks, shaking and the slow last blow.
type brawlShow struct {
	msg     *brawlWord // one message at a time
	pops    []*brawlWord
	tag     *brawlWord // over the ringleader's head
	badge   *brawlWord // an earlier choice that helps you now
	late    *brawlWord // said a little after a stage begins
	sparks  []brawlSpark
	sounds  []brawlSound
	shake   float64
	stop    float64
	zoom    float64
	tip     float64
	trail   [2]float64 // the part of each health bar a blow just took
	taught  bool       // you have blocked in time once
	lessons int
	// The first few blows come slowly, until you block one in time.
	inLesson bool
	turns    int
	told     float64
	threw    float64
	slipped  float64
	rises    int
	capAbove bool
	youAt    int
	youBad   float64
	youMoved float64
	lunge    *brawlLunge
	boom     float64 // seconds since the winning blow, or below zero
	skid     *brawlSkid
	seize    *brawlSeize
	shover   *mutiny.Man
	shoving  float64
	view     ebiten.GeoM // the camera, as last drawn
	used     []brawlBox  // where words already are in this frame
}

type brawlWord struct {
	text  string
	ink   color.NRGBA
	pri   int
	life  float64
	at    mutiny.Vec
	still func() bool // it goes the moment this stops being true
}

func (w *brawlWord) holds() bool { return w != nil && w.life > 0 && (w.still == nil || w.still()) }

type brawlSpark struct {
	at, v mutiny.Vec
	ink   color.NRGBA
	life  float64
}

type brawlSound struct {
	name string
	gain float64
}

// brawlLunge carries you across to the last blow. What it does waits until you
// arrive.
type brawlLunge struct {
	from mutiny.Vec
	age  float64
	held []mutiny.Event
}

// brawlSkid is the ringleader's cutlass, spinning away.
type brawlSkid struct {
	at, v mutiny.Vec
	turn  float64
}

// brawlSeize is how a side that was still winning comes to give up: somebody
// holds a blade to your throat.
type brawlSeize struct {
	by    *mutiny.Man
	mine  []*mutiny.Man
	age   float64
	hands int
	names []string
}

func (b *brawl) reset() {
	b.brawlShow = brawlShow{boom: -1, slipped: -9, threw: -9, youMoved: -9, trail: [2]float64{1, 1}}
}

func (b *brawl) lunging() bool { return b.lunge != nil && b.lunge.age < .12 }

// lead names the ringleader inside a sentence, and Lead starts one.
func (b *brawl) lead() string {
	if n := b.fight.Pike.Name; n != "" {
		return n
	}
	return "the ringleader"
}

func (b *brawl) Lead() string { return capital(b.lead()) }

func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// one names somebody on your side inside a sentence.
func one(m *mutiny.Man) string {
	if m.Name != "" {
		return m.Name
	}
	return "one of your hands"
}

func (b *brawl) pop(text string, at mutiny.Vec, ink color.NRGBA) *brawlWord {
	at.Y -= 50
	for clash := true; clash; {
		clash = false
		for _, p := range b.pops {
			if math.Abs(p.at.X-at.X) < 150 && math.Abs(p.at.Y-at.Y) < 17 {
				at.Y -= 18
				clash = true
			}
		}
	}
	w := &brawlWord{text: text, at: at, ink: ink, life: .8}
	b.pops = append(b.pops, w)
	return w
}

func (b *brawl) over(text string, ink color.NRGBA, life float64) {
	b.tag = &brawlWord{text: text, ink: ink, life: life}
}

// tell says one thing at the foot of the deck. A weaker message never
// interrupts a stronger one.
func (b *brawl) tell(text string, ink color.NRGBA, pri int, life float64, still func() bool) {
	b.stale()
	if b.msg == nil || b.msg.life < .25 || pri >= b.msg.pri {
		b.msg = &brawlWord{text: text, ink: ink, pri: pri, life: life, still: still}
	}
}

// calls end a message with an order. Each needs the ringleader in reach.
var calls = []string{" Strike now!", " Strike!", " Finish it!"}

func calling(text string) string {
	for _, c := range calls {
		if strings.HasSuffix(text, c) {
			return c
		}
	}
	return ""
}

// stale drops a message that is no longer true.
func (b *brawl) stale() {
	if b.msg == nil || b.state != brawlOn {
		return
	}
	over := b.msg.ink == brawlGold && calling(b.msg.text) != "" && !b.fight.Open() && b.fight.Counter <= 0
	if over || !b.msg.holds() {
		b.msg = nil
	}
}

func (b *brawl) burst(at mutiny.Vec, n int, ink color.NRGBA, speed float64) {
	for range n {
		a, v := rand.Float64()*2*math.Pi, speed*(.4+rand.Float64())
		b.sparks = append(b.sparks, brawlSpark{mutiny.Vec{X: at.X, Y: at.Y - 6}, mutiny.Vec{X: math.Cos(a) * v, Y: math.Sin(a) * v}, ink, .35})
	}
}

// sound plays each kind of noise once in an update, however many people make it.
func (b *brawl) sound(name string, gain float64) {
	if slices.ContainsFunc(b.sounds, func(s brawlSound) bool { return s.name == name }) {
		return
	}
	b.sounds = append(b.sounds, brawlSound{name, gain})
}

func (b *brawl) hauling() bool { return b.fight.Haul != nil && b.fight.Haul.On }
func (b *brawl) atHelm() bool {
	return b.fight.Pike.Move == mutiny.ToHelm || b.fight.Pike.Move == mutiny.Helm
}
func (b *brawl) shut() bool { return !b.fight.Open() }

// barred reports whether the hands you won over hold the ladder just now.
func (b *brawl) barred() bool { return b.fight.Barring > b.fight.T-.1 && b.fight.BarT > 0 }

// lesson is the blow to teach you on: until you block one in time, the first
// few aimed at you come in slow motion.
func (b *brawl) lesson() *mutiny.Man {
	if b.state != brawlOn || b.atHelm() || b.taught || b.lessons >= 3 {
		return nil
	}
	return b.fight.Threat()
}

func (b *brawl) blockNow() bool {
	m := b.lesson()
	return m != nil && m.Wind <= blockTime
}

func (b *brawl) helmCry() string {
	return b.Lead() + " has thrown the wheel over! Get there while their hands are full!"
}

// hear turns what just happened into words, sparks and sounds.
func (b *brawl) hear() {
	events := b.fight.Events
	b.fight.Events = nil
	for _, e := range events {
		if b.lunging() && e.Kind != mutiny.Lunged {
			b.lunge.held = append(b.lunge.held, e)
			continue
		}
		b.happen(e)
	}
}

func (b *brawl) happen(e mutiny.Event) {
	g := b.fight
	you, lead := e.Who == g.You, e.Who == g.Pike
	switch e.Kind {
	case mutiny.Hit:
		b.sound("blow", .8)
		if you {
			b.burst(e.Vec, 12, nrgba(255, 138, 112, 255), 170)
			b.shake, b.stop = 8, .06
		} else if lead {
			b.burst(e.Vec, 12, nrgba(255, 233, 184, 255), 170)
			b.shake, b.stop = 3, .07
		} else {
			b.burst(e.Vec, 5, nrgba(255, 233, 184, 255), 100)
		}
	case mutiny.Clash:
		b.sound("blade", .5)
		b.burst(e.Vec, 6, brawlWhite, 140)
	case mutiny.Fallen:
		b.sound("fall", .8)
		if !you && !lead && e.Who.Name != "" {
			b.tell(e.Who.Name+" is down, hurt but alive.", brawlRed, 7, 2, nil)
		}
	case mutiny.Parried:
		b.sound("parry", .9)
		b.stop, b.shake, b.taught = .1, 4, true
		b.burst(e.Vec, 18, brawlGold, 230)
		switch {
		case e.Last:
			b.tell("Parried! Finish it!", brawlGold, 13, 1, nil)
		case e.First:
			b.tell("Parried! Now the second blow!", brawlGold, 8, .55, func() bool { return g.Pike.Wind > 0 })
		default:
			b.tell("Parried! Strike now!", brawlGold, 8, 1, nil)
		}
	case mutiny.Blocked:
		b.sound("blade", .7)
		b.burst(e.Vec, 6, brawlWhite, 140)
		if e.Both {
			b.pop("Both blocked!", e.Vec, brawlGold)
		} else {
			b.pop("Blocked", e.Vec, brawlPale)
		}
		if e.Tired {
			b.tell("You held your guard up too long. Raise it just before the blow.", brawlRed, 2, 1.6, nil)
		} else if !b.taught && b.lessons < 3 {
			b.tell("Blocked, but too early to knock them back.", brawlPale, 1, 1.2, nil)
		}
	case mutiny.Turned:
		b.sound("blade", .8)
		b.slipped = g.T
		b.burst(e.Vec, 11, nrgba(255, 217, 160, 255), 150)
		if !e.Last && b.told <= g.T {
			if b.turns++; b.turns < 3 {
				b.tell(b.Lead()+" blocked that. Keep striking and their guard will break!", brawlWhite, 1, 1.4, b.shut)
				b.told = g.T + 4
			}
		}
	case mutiny.Cracked:
		b.sound("break", .9)
		b.stop, b.shake = .09, 5
		b.burst(e.Vec, 20, brawlGold, 230)
		b.tell("You broke their guard! Strike now!", brawlGold, 8, 1, nil)
	case mutiny.Broken:
		b.sound("break", .8)
		if b.taught {
			b.tell(b.Lead()+" broke your guard!", brawlRed, 4, 1, nil)
		} else {
			b.tell("Too early! Your guard broke. Raise it when the edge turns gold.", brawlRed, 4, 2, nil)
		}
	case mutiny.Swung:
		b.sound("swing", .5)
	case mutiny.Behind:
		b.tell("You caught "+b.lead()+" from behind. “Not twice!”", brawlGold, 2, 1.4, nil)
	case mutiny.Rounding:
		b.over("Swings all round!", brawlRed, .7)
	case mutiny.Spun:
		b.over("Spins round!", brawlRed, .4)
	case mutiny.PressedIn:
		b.over("Presses in!", brawlRed, .6)
	case mutiny.HeldBack:
		b.over("Holds it back…", brawlWhite, .45)
	case mutiny.Joined:
		b.joined(e)
	case mutiny.Armed:
		b.sound("chest", .8)
		if mutiny.Side(e.N) == mutiny.With {
			b.tell("Your side has the cutlasses. One blow drops a man!", brawlBlue, 3, 2.2, nil)
		} else {
			b.tell("They have the cutlasses. Their blows break your guard faster!", brawlRed, 3, 2.2, nil)
		}
	case mutiny.Through:
		if b.barred() {
			b.badge = nil
			b.tell("Some slip past by the other ladder!", brawlRed, 2, 1.7, nil)
		} else {
			b.tell("They are through! The wheel is open.", brawlRed, 2, 1.7, func() bool { return !b.barred() })
		}
	case mutiny.Saving:
		switch {
		case e.Who.Name != "":
			b.tell(e.Who.Name+": “Hold on, Captain!”", brawlBlue, 5, 1.7, nil)
		case e.Turned:
			b.tell("A hand breaks ranks: “Enough! Leave the captain be!”", brawlBlue, 5, 1.7, nil)
		default:
			b.tell("One of your hands goes for "+b.lead()+"!", brawlBlue, 5, 1.7, nil)
		}
	case mutiny.Doubted:
		b.tell("One of them lowers a club: “I won’t do it. I’m with you, Captain.”", brawlBlue, 3, 2.2, nil)
	case mutiny.RallyWon:
		b.tell("Two hands join you, and run to hold the ladders!", brawlBlue, 3, 2, nil)
	case mutiny.LetGoStrike:
		b.tell("Press Strike once for each blow on their guard.", brawlRed, 4, 1.5, b.shut)
	case mutiny.GaveUp:
		b.pop("Lowers a club", e.Vec, brawlBlue)
	case mutiny.Interrupted:
		b.tell("You cut "+b.lead()+" short in front of them all. Strike!", brawlGold, 4, 1.5, nil)
	case mutiny.Relieved:
		if mutiny.Dist(g.Mara.Vec, g.You.Vec) < 150 {
			b.tell(g.Mara.Name+": “Took you long enough, Captain!”", brawlBlue, 2, 1.8, nil)
		} else {
			b.tell(g.Mara.Name+" falls back. "+b.Lead()+" goes to win over the others.", brawlBlue, 2, 1.8, nil)
		}
	case mutiny.Harried:
		if g.Armed == mutiny.With {
			b.tell("Your side’s cutlasses knock "+b.lead()+" open! Strike!", brawlGold, 3, 1.1, nil)
		} else {
			b.tell("Your side knocks "+b.lead()+" back. Strike!", brawlGold, 3, 1.1, nil)
		}
	case mutiny.Shoved:
		b.sound("blow", .6)
		b.burst(e.Vec, 6, brawlBlue, 160)
		b.pop("“Back in there!”", e.Vec, brawlBlue).still = func() bool { return !b.atHelm() }
		b.shover, b.shoving = e.Who, .25
	case mutiny.WindUp:
		near := 0
		for _, m := range g.Upright(mutiny.With) {
			near += btoi(m != g.You && mutiny.Dist(m.Vec, g.Pike.Vec) < 200)
		}
		if e.Last && !e.Again && near > 2 {
			b.pop("“Stand back! This one is mine!”", g.You.Vec, brawlGold)
		}
	case mutiny.KeepOff:
		b.sound("blade", .8)
		b.shake = 5
		b.burst(e.Vec, 20, brawlWhite, 260)
		b.tell(b.Lead()+" cuts at anyone who comes near! Finish it, Captain!", brawlBlue, 5, 2.6, nil)
	case mutiny.Reserve:
		still := func() bool { return len(g.Upright(mutiny.Against)) > 1 }
		if e.N == 1 {
			b.tell(b.Lead()+": “Up, you dogs!” The mutineers get back on their feet.", brawlRed, 3, 1.8, still)
		} else {
			b.tell("More mutineers struggle to their feet.", brawlRed, 3, 1.3, still)
		}
	case mutiny.GotUp:
		b.rises++
	case mutiny.TookBack:
		b.badge = nil
	default:
		b.turning(e)
	}
}

func (b *brawl) joined(e mutiny.Event) {
	g := b.fight
	b.sound("join", .5)
	if g.Stage != 1 {
		return
	}
	with := e.Who.Side == mutiny.With
	switch {
	case with && !g.Rallied:
		b.pop("With you, Captain!", e.Vec, brawlBlue)
	case with:
	case mutiny.Dist(e.Vec, g.Pike.Vec) < 70:
		b.over("One joins them!", brawlRed, .8)
	default:
		b.pop("Joins the mutiny!", e.Vec, brawlRed)
	}
}

// turning tells the moments that change the fight.
func (b *brawl) turning(e mutiny.Event) {
	g := b.fight
	switch e.Kind {
	case mutiny.Hauling:
		b.sound("grab", .8)
		b.shake = 6
		b.tell("They have a blade to "+one(e.Who)+"! Your hands can only slow them. Strike them yourself!", brawlRed, 8, 3, b.hauling)
	case mutiny.Loosened:
		b.sound("join", .6)
		b.shake = 4
		if e.Who.Name != "" {
			b.tell(e.Who.Name+" is free! “The wheel, Captain! I’m coming!”", brawlBlue, 8, 1.9, nil)
		} else {
			b.tell("Your hand is free, and runs to help you!", brawlBlue, 8, 1.9, nil)
		}
	case mutiny.Lurched:
		b.sound("grab", .5)
		b.shake = max(b.shake, 2)
	case mutiny.Jabbed:
		b.burst(e.Vec, 4, brawlWhite, 90)
	case mutiny.LetGo:
		all, some, up := true, false, false
		for _, m := range e.By {
			all, some, up = all && m.Yielded, some || m.Yielded, up || m.Up()
		}
		text := "They let go of " + one(e.Who)
		switch {
		case all:
			text += " and give up."
		case !some && up:
			text += " to help " + b.lead() + "."
		default:
			text += "."
		}
		b.tell(text, brawlBlue, 4, 1.4, nil)
	case mutiny.LockedBelow:
		b.sound("fall", .8)
		b.tell(capital(one(e.Who))+" is locked below. You fight on one short.", brawlRed, 6, 2.2, nil)
	case mutiny.Shamed:
		b.tell("You beat "+b.lead()+" down in front of them all!", brawlGold, 3, 1.4, nil)
	case mutiny.Paid:
		b.paidOff(e.What)
	case mutiny.ToTheHelm:
		b.shake, b.tag = 12, nil
	case mutiny.HelmTaken:
		b.shake = 9
		b.tell(b.helmCry(), brawlRed, 11, 9, b.atHelm)
	case mutiny.OffTheWheel:
		b.msg, b.tag = nil, nil
		b.tell("You knocked them off the wheel!", brawlGold, 8, 1, nil)
	case mutiny.Lunged:
		b.lunge = &brawlLunge{from: e.Vec}
	case mutiny.Threw:
		b.sound("blade", .6)
		b.burst(e.Vec, 6, brawlWhite, 140)
		if b.threw <= g.T-3 {
			b.threw = g.T
			b.pop(capital(one(e.Who))+" is thrown off!", e.Vec, brawlRed).still = b.atHelm
		}
	case mutiny.Decided:
		if g.Sided[0] > 0 {
			b.tell("The last waiting hands side with you!", brawlBlue, 2, 1.8, nil)
		} else {
			b.tell("The last waiting hands side with "+b.lead()+".", brawlRed, 2, 1.8, nil)
		}
	case mutiny.Spent:
		b.spent(e)
	case mutiny.Risen:
		b.msg = nil
		if e.Who != nil {
			b.tell(capital(one(e.Who))+" has "+b.lead()+" by the arm! Finish it!", brawlGold, 13, 1.7, nil)
		} else {
			b.tell(b.Lead()+" is wide open! Finish it!", brawlGold, 13, 1.7, nil)
		}
	case mutiny.PathCleared:
		who := "The hand you saved"
		if e.Who.Name != "" {
			who = e.Who.Name
		}
		b.tell(who+" clears your way. Get to the wheel!", brawlBlue, 11, 1.6, b.atHelm)
	case mutiny.OneMore:
		b.tell("That hurt! "+b.Lead()+" draws back for one more!", brawlRed, 12, .9, nil)
	case mutiny.Pinned:
		b.tell("Your hands have "+b.lead()+" at the ladder! Strike!", brawlGold, 8, 1.5, nil)
	case mutiny.Grabbed:
		b.sound("grab", .8)
		b.shake = 5
		who := capital(one(e.Who))
		if e.Off {
			b.msg = nil
			b.tell(who+" drags "+b.lead()+" off the wheel! Strike!", brawlGold, 9, 1.6, nil)
		} else {
			b.tell(who+" has "+b.lead()+" by the arm! Strike!", brawlGold, 5, 1.6, nil)
		}
	case mutiny.StageBegan:
		b.stage(e)
	case mutiny.Over:
		b.ended()
	}
}

func (b *brawl) spent(e mutiny.Event) {
	kneeling := func() bool { return b.fight.Rising }
	switch {
	case !e.Struck:
		b.tell(b.Lead()+" has nothing left! Finish it!", brawlGold, 13, 1.8, nil)
	case e.Who != nil:
		b.tell("You are knocked to your knees! "+capital(one(e.Who))+" runs in to help!", brawlBlue, 13, 2.3, kneeling)
	default:
		b.tell("You are knocked to your knees, but "+b.lead()+" stumbles after the swing!", brawlBlue, 13, 2.3, kneeling)
	}
}

func (b *brawl) paidOff(what string) {
	g := b.fight
	w := &brawlWord{life: 4.5}
	switch what {
	case "chest":
		w.text, w.life = "Your weapons knocked "+b.lead()+" open", 1.7
	case "watch":
		w.text = "Your hands bar the ladder"
		w.still = func() bool { return g.Pike.X > mutiny.Rail && (g.Barring > g.T-.1 || g.Pike.Stun > 0) }
		pri := 6
		if g.Haul != nil {
			pri = 1
		}
		b.tell("The hands you won over bar the ladder! "+b.Lead()+" can’t get to the wheel.", brawlBlue, pri, 2.2, func() bool { return b.barred() && g.Pike.X > mutiny.Rail })
	case "cut":
		if g.Took {
			b.badge = nil
			return
		}
		w.text = "Nobody gets up for " + b.lead()
	}
	b.badge = w
}

func (b *brawl) stage(e mutiny.Event) {
	g := b.fight
	b.sound("fall", 1)
	b.sound("break", .6)
	b.shake, b.stop = 11, .12
	for i := range 26 {
		a := float64(i) / 26 * 2 * math.Pi
		b.sparks = append(b.sparks, brawlSpark{e.Vec, mutiny.Vec{X: math.Cos(a) * 300, Y: math.Sin(a) * 300}, brawlRed, .3})
	}
	taken := ""
	if g.Below != nil {
		taken = one(g.Below)
	}
	switch {
	case e.N == 2:
		b.tell(b.Lead()+": “To the wheel! Take the ship!”", brawlRed, 5, 2.2, nil)
	case g.Cut && g.Took:
		b.tell("Nobody else gets up, but the two who took "+taken+" join "+b.lead()+".", brawlRed, 5, 2.2, nil)
	case g.Cut:
		b.tell(b.Lead()+" calls for help. After what you did, nobody gets up.", brawlGold, 5, 2.2, nil)
	default:
		text := b.Lead() + ": “Not while I can stand!” Two blows at a time now."
		if b.rises > 0 {
			text += " Mutineers get up again."
		}
		b.tell(text, brawlRed, 5, 1.8, nil)
		if g.Took {
			b.late = &brawlWord{text: "The two who took " + taken + " join " + b.lead() + "!", life: 1.5}
		}
	}
	b.rises = 0
}

// ended sets up the last few seconds.
func (b *brawl) ended() {
	g := b.fight
	if g.Ending == mutiny.Won {
		b.sound("fall", 1)
		b.sound("parry", .7)
		b.msg, b.boom, b.shake = nil, 0, 14
		a := math.Atan2(g.Pike.Y-g.You.Y, g.Pike.X-g.You.X) + .5
		b.skid = &brawlSkid{at: g.Pike.Vec, v: mutiny.Vec{X: math.Cos(a) * 260, Y: math.Sin(a) * 260}}
		b.burst(g.Pike.Vec, 40, brawlGold, 260)
		return
	}
	b.shake = 10
	g.Free()
	mine, foes := g.Upright(mutiny.With), g.Upright(mutiny.Against)
	if g.Ending != mutiny.Fell || len(foes) == 0 || len(mine) < len(foes) {
		return
	}
	s := &brawlSeize{by: g.Pike, mine: mine}
	if !g.Pike.Up() || mutiny.Dist(g.Pike.Vec, g.You.Vec) >= 240 {
		s.by = foes[0]
		for _, m := range foes {
			if mutiny.Dist(m.Vec, g.You.Vec) < mutiny.Dist(s.by.Vec, g.You.Vec) {
				s.by = m
			}
		}
	}
	for _, m := range mine {
		if m.Name != "" {
			s.names = append(s.names, m.Name)
		} else {
			s.hands++
		}
	}
	b.seize = s
}

// shown lets everything on the screen age by d seconds.
func (b *brawl) shown(d float64, calm bool) {
	g := b.fight
	b.shake = max(0, b.shake-d*26)
	if l := b.lunge; l != nil {
		if l.age += d; l.age >= .12 && len(l.held) > 0 {
			held := l.held
			l.held = nil
			for _, e := range held {
				b.happen(e)
			}
		}
		if l.age > .22 {
			b.lunge = nil
		}
	}
	if b.boom >= 0 {
		if b.boom += d; b.boom > .2 {
			b.boom = -1
		}
	}
	if b.late != nil {
		if b.late.life -= d; b.late.life <= 0 {
			b.tell(b.late.text, brawlRed, 6, 1.6, nil)
			b.late = nil
		}
	}
	b.shoving = max(0, b.shoving-d)
	for _, w := range []**brawlWord{&b.msg, &b.tag, &b.badge} {
		if *w != nil {
			if (*w).life -= d; !(*w).holds() {
				*w = nil
			}
		}
	}
	pops := b.pops[:0]
	for _, w := range b.pops {
		if w.life -= d; w.holds() {
			pops = append(pops, w)
		}
	}
	b.pops = pops
	sparks := b.sparks[:0]
	for _, s := range b.sparks {
		if s.life -= d; s.life > 0 {
			s.at.X += s.v.X * d
			s.at.Y += s.v.Y * d
			sparks = append(sparks, s)
		}
	}
	b.sparks = sparks
	for i, m := range []*mutiny.Man{g.You, g.Pike} {
		b.trail[i] = max(m.HP/b.full(i), b.trail[i]-.36*d)
	}
	tilt := g.Tilt
	if b.state != brawlOn || calm {
		tilt = 0
	}
	b.tip += (tilt - b.tip) * min(1, d*5)
	b.stale()
}

// full is what a whole health bar stands for, yours or the ringleader's.
func (b *brawl) full(i int) float64 { return [2]float64{mutiny.Health, mutiny.LeaderHP}[i] }

func (b *brawl) endLength() float64 {
	if b.seize != nil {
		return 3.6
	}
	return 2.3
}

// finale plays the last blow at a quarter speed, close up, before anybody
// cheers.
func (b *brawl) finale(age, d float64, calm bool) {
	g := b.fight
	c := g.You
	if s := b.seize; s != nil {
		s.age = age
		s.by.Halt()
		if age < 1 {
			side := 20.
			if s.by.X < c.X {
				side = -20
			}
			s.by.March(mutiny.Vec{X: c.X + side, Y: c.Y - 3}, 300*d)
		}
		s.by.Look(c.Vec)
		for _, m := range s.mine {
			m.Look(c.Vec)
			if age > .5 && age < 1 && mutiny.Dist(m.Vec, c.Vec) > 46 {
				m.March(c.Vec, 70*d)
			}
		}
	}
	if age < .9 && !calm {
		d *= .25
	}
	g.Coast(d)
	if k := b.skid; k != nil {
		k.at.X += k.v.X * d
		k.at.Y += k.v.Y * d
		k.turn += d * 14
		k.v.X *= 1 - 1.6*d
		k.v.Y *= 1 - 1.6*d
	}
	b.zoom = 0
	if !calm {
		b.zoom = min(1, age*4) * max(0, min(1, (b.endLength()-.3-age)*2.5))
	}
}

// advice is the one thing most worth trying next time.
func (b *brawl) advice() string {
	g := b.fight
	switch {
	case g.Ending == mutiny.LostWheel && g.Pike.Move == mutiny.Helm:
		return "Next time: when " + b.lead() + " takes the wheel, run straight there. One strike ends it."
	case g.Ending == mutiny.LostWheel:
		return "Next time: strike whoever is at the wheel before the bar fills."
	case g.Parries == 0:
		return "Next time: block when the red edge turns gold. That knocks " + b.lead() + " wide open."
	case g.Cracked == 0:
		return "Next time: keep striking " + b.lead() + "’s guard until it breaks."
	}
	return "Next time: step out of the red shape when you can’t block."
}

// lastPage says what happened and what it cost. It is written once, as the
// fight ends.
func (b *brawl) lastPage(gs *GameState) brawlPage {
	g := b.fight
	secs := int(math.Round(g.T))
	var p brawlPage
	add := func(lines ...string) {
		for _, l := range lines {
			if l != "" {
				p.lines = append(p.lines, l)
			}
		}
	}
	if g.Ending != mutiny.Won {
		p.title = "You lost the ship"
		if g.Ending == mutiny.LostWheel {
			add(fmt.Sprintf("The mutineers held the wheel. The fight lasted %d seconds.", secs))
		} else {
			add(fmt.Sprintf("You went down after %d seconds.", secs))
		}
		add(b.stood(), map[int]string{1: b.Lead() + " was hardly hurt.", 2: b.Lead() + " was hurt, but still standing.", 3: b.Lead() + " was nearly beaten."}[g.Stage])
		if !b.practice {
			add("The mutineers keep the ship, the cargo and the gold aboard. They put you ashore.")
		}
		p.lines = append(p.lines, "", b.advice())
		return p
	}
	p.title = "She is still your ship"
	add(fmt.Sprintf("%s is down after %d seconds.", b.Lead(), secs), b.story())
	if b.practice {
		return p
	}
	add("You keep the ship, the gold and the cargo. Morale is back to " + fmt.Sprint(gs.stores.Morale) + ".")
	switch {
	case b.leader != nil:
		add(b.leader.Name + " is put off in the ship’s boat and leaves your crew.")
	case b.gone:
		add("The ringleader is put off in the ship’s boat. You have " + handCount(gs.company.Hands) + " now.")
	}
	var hurt []string
	if b.wounded > 0 {
		hurt = append(hurt, handCount(b.wounded)+" wounded")
	}
	for i, h := range b.friends {
		if m := b.friendAt(i); !m.Up() && !m.Gone {
			hurt = append(hurt, fmt.Sprintf("%s hurt, health %d", firstName(h.Name), h.Profile.Health))
		}
	}
	if g.You.HP <= mutiny.BadlyOff {
		hurt = append(hurt, fmt.Sprintf("you are hurt, health %d", gs.company.Profile.Health))
	}
	if len(hurt) > 0 {
		add(capital(strings.Join(hurt, " · ")) + ".")
	} else {
		add("Nobody was badly hurt.")
	}
	if a := gs.stores.Arrears; a > 0 {
		add(fmt.Sprintf("You still owe the crew %dg. Pay it in port, or they will lose heart again.", a))
	}
	return p
}

// stood names who was still fighting for you when you fell.
func (b *brawl) stood() string {
	s := b.seize
	if s == nil {
		return ""
	}
	who := s.names
	if s.hands > 0 {
		who = append(who, handCount(s.hands))
	}
	if len(s.names)+s.hands == 1 {
		return who[0] + " was still standing, and gave up to save your life."
	}
	return list(who) + " were still standing. They gave up to save your life."
}

func list(s []string) string {
	if len(s) < 2 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}

// story picks what decided a fight you won.
func (b *brawl) story() string {
	g := b.fight
	switch {
	case g.Arm != nil:
		return capital(one(g.Arm)) + " caught " + b.lead() + " by the arm, and you finished it."
	case g.Freed != nil && g.Repaid != nil:
		return "You pulled " + one(g.Freed) + " back from the hatch, and they held " + b.lead() + " for you."
	case g.Freed != nil && g.Cleared != nil:
		return "You pulled " + one(g.Freed) + " back from the hatch, and they cleared your way to the wheel."
	case g.Freed != nil:
		return "You pulled " + one(g.Freed) + " back from the hatch."
	case g.Grabbed != nil:
		return capital(one(g.Grabbed)) + " held " + b.lead() + " when you were nearly beaten."
	case g.Defended && g.Rallied && g.Armed != mutiny.With:
		return "The hands you won over fought for the ladders."
	case g.Armed == mutiny.With:
		return "You got to the weapons first."
	case g.Armed == mutiny.Against:
		return "You won even though they had the weapons."
	case g.WheelMax > .6:
		return "They very nearly had the wheel."
	}
	return ""
}
