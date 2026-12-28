package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/mutiny"

	"github.com/hajimehoshi/ebiten/v2"
)

// brawlBox is a patch of deck, in deck units.
type brawlBox struct{ x0, y0, x1, y1 float64 }

func (a brawlBox) hits(b brawlBox) bool {
	return a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1
}

func (a brawlBox) grown(n float64) brawlBox { return brawlBox{a.x0 - n, a.y0 - n, a.x1 + n, a.y1 + n} }

func bodyOf(m *mutiny.Man) brawlBox { return brawlBox{m.X - 24, m.Y - 36, m.X + 24, m.Y + 18} }
func coreOf(m *mutiny.Man) brawlBox { return brawlBox{m.X - 9, m.Y - 20, m.X + 9, m.Y + 1} }

func wordBox(s string, x, y, size float64) brawlBox {
	w := float64(gfx.TextWidthFace(s, gfx.FaceBold(size*brawlScale)))/brawlScale/2 + 3
	return brawlBox{x - w, y - size*.6, x + w, y + size*.6}
}

type spot = [2]float64

// place puts words at the first spot that leaves you, the ringleader and other
// words clear. If there is none it says nothing.
func (b *brawl) place(p deckPen, s string, spots []spot, size float64, ink color.Color, clear func(brawlBox) bool) (int, bool) {
	g := b.fight
	for i, at := range spots {
		q := wordBox(s, at[0], at[1], size)
		half := (q.x1 - q.x0) / 2
		x, y := max(10+half, min(890-half, at[0])), at[1]
		q = wordBox(s, x, y, size)
		bad := q.y0 < 10 || q.y1 > 380 || clear != nil && !clear(q)
		for _, m := range []*mutiny.Man{g.You, g.Pike} {
			bad = bad || m.Up() && q.hits(bodyOf(m))
		}
		for _, u := range b.used {
			bad = bad || q.hits(u)
		}
		if bad {
			continue
		}
		b.used = append(b.used, q)
		px, py := p.geo.Apply(x, y)
		words(p.dst, s, px, py, gfx.FaceBold(size*brawlScale), ink, true)
		return i, true
	}
	return 0, false
}

func faded(ink color.NRGBA, part float64) color.NRGBA {
	ink.A = uint8(float64(ink.A) * clamp01(part))
	return ink
}

// tooLate reports whether the last blow is coming and you can't block it.
func (b *brawl) tooLate() bool {
	p, c := b.fight.Pike, b.fight.You
	return b.lastBlow() && p.Wind > 0 && max(c.Stun, c.Swing) >= p.Wind
}

func (b *brawl) lastBlow() bool { return b.fight.Pike.Move == mutiny.Last && b.fight.Pike.Up() }

func (b *brawl) apart() float64 { return mutiny.Dist(b.fight.You.Vec, b.fight.Pike.Vec) }

// openNear reports whether the ringleader is open and close enough to matter.
func (b *brawl) openNear() bool {
	g := b.fight
	return g.Open() && !g.Rising && g.You.Stun <= 0 && b.apart() < 130
}

func (b *brawl) inReach() bool {
	g := b.fight
	reach := 58.
	if g.Pike.Finish {
		reach = 150
	}
	if g.Open() && b.apart() < reach {
		return true
	}
	for _, m := range g.Upright(mutiny.Against) {
		if g.Counter > 0 && mutiny.Dist(m.Vec, g.You.Vec) < 72 {
			return true
		}
	}
	return false
}

// close reports whether your name and the ringleader's would collide. Then
// whoever is higher on the deck has words above, and the other below.
func (b *brawl) close() bool { return b.apart() < 84 && b.fight.Pike.Up() }

func (b *brawl) drawWords(p deckPen) {
	g := b.fight
	c, pike := g.You, g.Pike
	if b.state == brawlReady || b.state == brawlOver || b.done() {
		return
	}
	if c.Y < pike.Y-10 {
		b.capAbove = true
	} else if c.Y > pike.Y+10 {
		b.capAbove = false
	}
	b.labelYou(p)
	if pike.Up() {
		b.labelLeader(p)
	}
	for _, m := range g.Men {
		if m.Up() && m != c && m != pike {
			b.labelMan(p, m)
		}
	}
	if g.Busy && len(g.Upright(mutiny.Waiting)) > 0 {
		b.place(p, "They won’t choose while "+b.lead()+" is on you", []spot{{mutiny.Watch.X, 344}, {mutiny.Watch.X, 200}}, 13, brawlRed, nil)
	}
	b.firstSteps(p)
	if g.Stage < 3 && mutiny.Dist(pike.Vec, mutiny.Wheel) > 90 {
		ink := color.Color(hexInk(0xf6ead2))
		if g.Losing {
			ink = brawlRed
		}
		b.place(p, "Wheel", []spot{{mutiny.Wheel.X, mutiny.Wheel.Y + 44}}, 12, ink, nil)
	}
	if g.Armed == mutiny.Waiting {
		b.place(p, "Weapons", []spot{{mutiny.Chest.X, mutiny.Chest.Y - 24}}, 12, hexInk(0xf6ead2), nil)
	}
	b.drawHaul(p)
	b.drawBar(p)
	for _, w := range b.pops {
		rise := (.8 - min(.8, w.life)) * 26
		if (g.Open() || b.tag != nil) && math.Abs(w.at.X-pike.X) < 120 && math.Abs(w.at.Y-rise-pike.Y+50) < 20 {
			continue // the words over the ringleader come first
		}
		x, y := w.at.X, max(18, w.at.Y-rise)
		b.place(p, w.text, []spot{{x, y}, {x, y - 18}, {x - 86, y + 20}, {x + 86, y + 20}, {x, y + 92}}, 14, faded(w.ink, w.life*2.5), nil)
	}
}

// firstSteps names the three things you can do, where they are.
func (b *brawl) firstSteps(p deckPen) {
	g := b.fight
	if g.T > 3.4 || b.lesson() != nil {
		return
	}
	part := (3.4 - g.T) * 2
	if g.Armed == mutiny.Waiting && mutiny.Dist(g.You.Vec, mutiny.Chest) > 90 {
		b.place(p, "One blow drops a man", []spot{{mutiny.Chest.X, mutiny.Chest.Y + 30}}, 13, faded(brawlGold, part), nil)
	}
	if !g.Rallied && mutiny.Dist(g.You.Vec, mutiny.Watch) > 90 && len(g.Upright(mutiny.Waiting)) > 0 {
		b.place(p, "Stand here: they join you", []spot{{mutiny.Watch.X, mutiny.Watch.Y + 44}}, 13, faded(brawlBlue, part), nil)
	}
	if g.Story == mutiny.Dragged || g.Open() || b.tag != nil {
		return
	}
	text := "Break up this speech"
	if g.Story == mutiny.Held {
		text = g.Mara.Name + " is holding them off"
	}
	b.place(p, text, []spot{{g.Pike.X, g.Pike.Y - 54}}, 13, faded(brawlRed, part), nil)
}

// labelYou keeps "You" where it is until it has covered somebody who isn't
// yours for a fifth of a second. Your own hands fade beside you.
func (b *brawl) labelYou(p deckPen) {
	g := b.fight
	c := g.You
	if !c.Up() {
		return
	}
	if g.Counter > 0 {
		p.dashes(c.X, c.Y, 66, 2, brawlGold)
	}
	if c.Stun > 0 && !b.kneeling() {
		at := []spot{{c.X, c.Y - 46}, {c.X, c.Y - 60}, {c.X, c.Y + 46}}
		if b.close() && b.capAbove {
			at = []spot{{c.X, c.Y - 64}}
		}
		b.place(p, "Stunned", at, 12, brawlGold, nil)
	}
	at := []spot{{c.X, c.Y + 31}, {c.X, c.Y - 46}, {c.X - 44, c.Y + 4}, {c.X + 44, c.Y + 4}, {c.X - 52, c.Y - 22}, {c.X + 52, c.Y - 22}, {c.X, c.Y + 45}, {c.X, c.Y - 62}}
	other := func(m *mutiny.Man) bool { return m != c && m.Up() && (m.Side != mutiny.With || m.Name != "") }
	free := func(pad float64) func(brawlBox) bool {
		return func(q brawlBox) bool {
			for _, m := range g.Men {
				if other(m) && q.hits(coreOf(m).grown(pad)) {
					return false
				}
			}
			return pad == 0 || !g.Pike.Up() || !q.hits(bodyOf(g.Pike).grown(pad))
		}
	}
	const size = 13
	gold := hexInk(0xffd45e)
	settled := b.clock-b.youMoved < .3
	if free(0)(wordBox("You", at[b.youAt][0], at[b.youAt][1], size)) {
		b.youBad = b.clock
	}
	if settled || b.clock-b.youBad < .2 {
		if _, ok := b.place(p, "You", at[b.youAt:b.youAt+1], size, gold, nil); ok || settled {
			return
		}
	}
	for _, clear := range []func(brawlBox) bool{free(14), free(0), nil} {
		best, far := -1, -1.
		for i, s := range at {
			if i == b.youAt || clear != nil && !clear(wordBox("You", s[0], s[1], size)) {
				continue
			}
			away := 0.
			if b.apart() < 100 && g.Pike.Up() {
				away = min(70, math.Hypot(s[0]-g.Pike.X, s[1]+4-g.Pike.Y))
			}
			if away > far {
				best, far = i, away
			}
		}
		if best < 0 {
			continue
		}
		if _, ok := b.place(p, "You", at[best:best+1], size, gold, nil); ok {
			b.youAt, b.youBad, b.youMoved = best, b.clock, b.clock
			return
		}
	}
	b.youBad = b.clock
	b.place(p, "You", at[b.youAt:b.youAt+1], size, gold, nil)
}

func (b *brawl) labelLeader(p deckPen) {
	g := b.fight
	m := g.Pike
	over := []spot{{m.X, m.Y - 64}, {m.X, m.Y - 78}, {m.X - 78, m.Y - 14}, {m.X + 78, m.Y - 14}, {m.X - 78, m.Y + 30}, {m.X + 78, m.Y + 30}, {m.X - 96, m.Y - 50}, {m.X + 96, m.Y - 50}, {m.X, m.Y + 50}}
	if b.close() && b.capAbove {
		over = []spot{{m.X, m.Y + 50}, {m.X, m.Y + 64}, {m.X - 78, m.Y + 6}, {m.X + 78, m.Y + 6}, {m.X - 90, m.Y + 34}, {m.X + 90, m.Y + 34}, {m.X, m.Y - 64}}
	}
	if b.openNear() {
		reach := 58.
		if g.Counter > 0 {
			reach = 72
		}
		hot := !b.blockNow() && b.apart() < reach
		text, size := "Open", 14.
		switch {
		case m.Finish:
			text, size = "FINISH IT!", 21
		case hot && g.HeldOpen():
			text, size = "STRIKE!", 21
		case m.Move == mutiny.Helm, hot && m.Room >= 2 && (m.Stun > 0 || m.Late > 0):
			text, size = "OPEN!", 21
		}
		b.place(p, text, over, size, hexInk(0xffd45e), nil)
	} else if b.tag != nil {
		b.place(p, b.tag.text, over, 14, b.tag.ink, nil)
	}
	if m.Finish && b.openNear() {
		return
	}
	at := []spot{{m.X, m.Y - 46}, {m.X, m.Y + 31}}
	if b.close() {
		at = []spot{{m.X, m.Y + 31}, {m.X, m.Y + 44}}
		if !b.capAbove {
			at = []spot{{m.X, m.Y - 46}, {m.X, m.Y - 60}}
		}
	}
	name := m.Name
	if name == "" {
		name = "Ringleader"
	}
	b.place(p, name, at, 13, hexInk(0xffc0ae), nil)
}

func (b *brawl) labelMan(p deckPen, m *mutiny.Man) {
	g := b.fight
	if m.Stun > 0 && m.Side == mutiny.Against {
		b.place(p, "Stunned", []spot{{m.X, m.Y - 32}}, 11, brawlGold, nil)
	}
	if m.Name != "" && !m.Hauled && mutiny.Dist(m.Vec, g.You.Vec) >= 46 {
		ink := hexInk(0xffc0ae)
		if m.Side == mutiny.With {
			ink = hexInk(0xbfe0ff)
		}
		b.place(p, m.Name, []spot{{m.X, m.Y + 29}, {m.X, m.Y - 46}}, 13, ink, nil)
	}
	if b.openNear() && m == b.lesson() && m.Wind <= blockTime {
		b.place(p, "Block!", []spot{{m.X, m.Y - 40}, {m.X, m.Y + 31}, {m.X - 44, m.Y}, {m.X + 44, m.Y}}, 14, brawlGold, nil)
	}
	if m.ForChest() && g.Armed == mutiny.Waiting && mutiny.Dist(m.Vec, mutiny.Chest) > 66 {
		b.place(p, "To the weapons!", []spot{{m.X, m.Y - 38}}, 11, brawlRed, nil)
	}
}

func (b *brawl) drawHaul(p deckPen) {
	if !b.hauling() {
		return
	}
	v, part := b.fight.Haul.Man, b.fight.Haul.Time/mutiny.HaulTime
	p.circle(v.X, v.Y, 54, 7, nrgba(18, 10, 6, 153))
	p.gauge(v.X, v.Y, 54, part, 5, hexInk(0xff5a3c))
	text := "Save them!"
	if v.Name != "" {
		text = "Save " + v.Name + "!"
	}
	side := -1.
	if v.Y > 190 {
		side = 1
	}
	b.place(p, text, []spot{{v.X, v.Y + side*75}, {v.X, v.Y - side*75}, {v.X - 106, v.Y}, {v.X + 106, v.Y}}, 17*(1+math.Sin(b.clock*12)*.07), brawlRed, nil)
	h := mutiny.Hatch
	for _, l := range [][4]float64{{-37, -40, 37, -40}, {37, -40, 37, 40}, {37, 40, -37, 40}, {-37, 40, -37, -40}} {
		p.line(h.X+l[0], h.Y+l[1], h.X+l[2], h.Y+l[3], 3, hexInk(0xff5a3c))
	}
}

// drawBar shows how much longer your hands can hold the ladder.
func (b *brawl) drawBar(p deckPen) {
	g := b.fight
	if !b.barred() {
		return
	}
	y := mutiny.Ladders[0]
	if math.Abs(g.Pike.Y-mutiny.Ladders[1]) < math.Abs(g.Pike.Y-y) {
		y = mutiny.Ladders[1]
	}
	for _, off := range []float64{0, -34, 34} {
		q := brawlBox{mutiny.Rail - 138, y + off - 8, mutiny.Rail - 46, y + off + 8}
		bad := q.hits(bodyOf(g.You)) || q.hits(bodyOf(g.Pike))
		for _, u := range b.used {
			bad = bad || q.hits(u)
		}
		if bad {
			continue
		}
		b.used = append(b.used, q)
		p.line(q.x0, y+off, q.x1, y+off, 16, nrgba(12, 8, 5, 184))
		p.line(q.x0, y+off, q.x0+92*(1-g.BarT/mutiny.BarTime), y+off, 16, hexInk(0x6db6ff))
		x, py := p.geo.Apply(mutiny.Rail-92, y+off)
		words(p.dst, "Barred", x, py, gfx.FaceBold(12*brawlScale), colorText, true)
		return
	}
}

// drawHints fills the strip above the deck and says one thing below it.
func (b *brawl) drawHints(dst *ebiten.Image) {
	g := b.fight
	if b.state != brawlOn {
		return
	}
	if w := b.badge; w != nil {
		f := gfx.FaceHeading()
		r := image.Rect(16, 12, 48+gfx.TextWidthFace(w.text, f), 42)
		fillRoundedRect(dst, r, 6, nrgba(12, 8, 5, 217))
		strokeRoundedRect(dst, r, 6, 1.5, menuGold)
		drawDiamond(dst, 32, 27, 5, menuGold)
		drawTextFace(dst, w.text, 42, 18, f, menuGold)
	}
	if b.wheelShown() {
		r := image.Rect(350, 10, 930, 44)
		fillRoundedRect(dst, r, 7, nrgba(12, 8, 5, 217))
		ink := hexInk(0x7a5a48)
		if g.Losing {
			ink = hexInk(0xd8442f)
		}
		if g.Wheel > 0 {
			fillRoundedRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Min.X+max(12, int(580*g.Wheel)), r.Max.Y), 7, ink)
		}
		words(dst, b.wheelLine(), 640, 27, gfx.FaceTitle(), color.White, true)
	}
	line, ink := b.hint()
	if line == "" {
		return
	}
	f := gfx.FaceBold(25)
	w := gfx.TextWidthFace(line, f)
	fillRoundedRect(dst, image.Rect(640-w/2-22, 608, 640+w/2+22, 656), 9, nrgba(12, 8, 5, 200))
	words(dst, line, 640, 632, f, ink, false)
}

func (b *brawl) wheelLine() string {
	g := b.fight
	switch {
	case g.Pike.Move == mutiny.Helm && g.HelmAt > 0:
		return fmt.Sprintf("%s has the wheel! %.1f s left", b.Lead(), max(0, (1-g.Wheel)*g.HelmFor))
	case g.Pike.Move == mutiny.Helm && b.inReach() && g.You.Stun <= 0:
		return b.Lead() + " has the wheel! Strike!"
	case g.Pike.Move == mutiny.Helm:
		return b.Lead() + " has the wheel! Get there!"
	case g.Losing:
		return "They are taking the wheel!"
	case b.hauling():
		return "Dragging " + one(g.Haul.Man) + " to the hatch: the wheel holds"
	case g.Shout > g.T && g.Freed != nil:
		return capital(one(g.Freed)) + " is free: the wheel holds"
	case g.Holding:
		return "You are holding " + b.lead() + " off the wheel"
	}
	return "You are winning the wheel back"
}

// hint is the one line below the deck: what to do now, or what just happened.
func (b *brawl) hint() (string, color.NRGBA) {
	g := b.fight
	c, p := g.You, g.Pike
	soon := .6
	if p.Move == mutiny.Helm {
		soon = .1
	}
	lesson := b.lesson()
	switch {
	case b.blockNow():
		return "Block now! (K or right click)", brawlGold
	case g.Stuck > 0 && g.Stuck > g.T-soon && g.Open() && c.Stun <= 0 && c.Swing <= 0:
		if g.StuckOn {
			return "Let go of Block, then strike!", brawlGold
		}
		return "Release Strike, then press it again!", brawlGold
	case lesson != nil && !b.openNear():
		return "Wait for it…", brawlWhite
	case b.tooLate() && (c.Swing > 0 || g.T-b.slipped < .9):
		return "You struck too soon! You can’t block this one!", brawlRed
	case b.tooLate():
		return "You are still reeling! You can’t block this one!", brawlRed
	case p.Wind > 0 && b.lastBlow() && g.LastDone:
		return "Once more! Block at the very end!", brawlRed
	case p.Wind > 0 && b.lastBlow():
		return "One last blow! Block at the very end!", brawlRed
	case g.T < 1.2 && g.Story == mutiny.Held && !(b.msg != nil && b.msg.pri > 7):
		return b.opening(), brawlGold
	case p.Move == mutiny.Helm && b.inReach() && c.Stun <= 0:
		return "Strike now! Their hands are full!", brawlGold
	case b.msg != nil:
		text, ink := b.msg.text, b.msg.ink
		// An order to strike needs the ringleader in reach.
		if end := calling(text); end != "" && ink == brawlGold && (c.Stun > 0 || !b.inReach()) {
			text = text[:len(text)-len(end)]
			if c.Stun <= 0 && g.Open() && b.apart() < 130 {
				text += " Get in close!"
			}
		}
		return text, ink
	case p.Move == mutiny.Helm:
		return b.helmCry(), brawlRed
	case c.Stun > 0:
	case g.T < 2.4 && (g.Story != mutiny.Dragged || g.Open() && b.apart() < 130):
		return b.opening(), brawlGold
	case g.T < 5 && g.Armed == mutiny.Waiting:
		if g.Rush {
			return "They are running for the weapons chest!", brawlRed
		}
		return "The mutineers are rushing the wheel!", brawlRed
	}
	return "", brawlWhite
}

func (b *brawl) opening() string {
	g := b.fight
	switch g.Story {
	case mutiny.Dragged:
		return "Your hands have dragged " + b.lead() + " before you. Strike!"
	case mutiny.Held:
		return g.Mara.Name + " has " + b.lead() + ". Run for the weapons, the waiting hands, or the fight!"
	}
	near, soon := false, false
	for _, m := range g.Upright(mutiny.Against) {
		if m != g.Pike {
			near = near || mutiny.Dist(m.Vec, g.You.Vec) < 58
			soon = soon || g.Reaching(m)
		}
	}
	switch {
	case !near || g.You.X >= mutiny.Rail:
		return "Run for the weapons, the waiting hands, or " + b.lead() + "!"
	case !soon:
		return "You are cornered! Keep close!"
	}
	return "You are cornered! Strike whoever is beside you!"
}

// drawEnding says how it ended while the last blow plays out.
func (b *brawl) drawEnding(dst *ebiten.Image) {
	g := b.fight
	line, ink := b.Lead()+" is down! The ship is yours.", color.NRGBA(brawlGold)
	if len(g.Upright(mutiny.Against)) > 0 {
		line = b.Lead() + " is down! The rest drop their weapons."
	}
	if g.Ending == mutiny.LostWheel {
		line, ink = "They have the wheel.", brawlRed
	} else if g.Ending == mutiny.Fell {
		line, ink = "You are down.", brawlRed
		if s := b.seize; s != nil {
			line = "One of the mutineers stands over you."
			if s.by == g.Pike {
				line = b.Lead() + " has a blade at your throat."
			}
			if s.age > 1.7 {
				line += " Your side gives up to save you."
			}
		}
	}
	f := gfx.FaceBold(27)
	w := gfx.TextWidthFace(line, f)
	fillRoundedRect(dst, image.Rect(640-w/2-24, 6, 640+w/2+24, 60), 9, nrgba(12, 8, 5, 200))
	words(dst, line, 640, 33, f, ink, false)
}
