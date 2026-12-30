package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/battle"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

var raidBlows = [...]string{"Overhead cut", "Lunging thrust", "Feint"}

func (gs *GameState) raidButtons() []button {
	b := gs.brawl
	r := b.raid
	var out []button
	add := func(box image.Rectangle, name, key string, style buttonStyle) {
		out = append(out, button{rect: box, label: name + " (" + keyDisplay(key) + ")", enabled: true, style: style, action: func() { gs.handleKeyPress(key) }})
	}
	if !r.linked {
		add(image.Rect(1140, 5, 1266, 38), "Duel", "Escape", btnGhost)
	}
	switch b.state {
	case brawlOn:
		add(brawlStrike, "Strike", "J", btnPrimary)
		add(brawlBlock, "Block", "K", btnSuccess)
		add(brawlPause, []string{"Pause", "Resume"}[btoi(b.paused)], "P", btnDefault)
		add(image.Rect(303, 704, 440, 754), []string{"Follow me", "Spread out"}[btoi(r.Follow)], "F", btnDefault)
		if !r.Setup.Defend {
			add(image.Rect(840, 704, 977, 754), []string{"Send hand", "Recall"}[btoi(r.Runner != nil)], "E", btnDefault)
			add(image.Rect(1140, 735, 1260, 770), "Cut free", "X", btnGhost)
		}
	case brawlReady, brawlOver:
		if r.linked {
			if b.state == brawlReady {
				add(image.Rect(430, 740, 615, 784), "Lead the fight", "Enter", btnPrimary)
				add(image.Rect(628, 740, 850, 784), "Let crew fight", "Space", btnDefault)
				if !r.Setup.Defend {
					add(image.Rect(865, 740, 1084, 784), "Cut free  −10 resolve", "X", btnGhost)
				}
			} else if r.canTakeShip() {
				add(image.Rect(396, 740, 650, 784), "Take the "+string(r.sea.now.Foe.Hull), "Enter", btnPrimary)
				add(image.Rect(666, 740, 862, 784), "Cast off", "X", btnDefault)
			} else {
				add(image.Rect(530, 740, 750, 784), "Back to duel", "Enter", btnPrimary)
			}
			break
		}
		for i, s := range raidStarts {
			style := btnDefault
			if b.pick == i {
				style = btnSuccess
			}
			add(image.Rect(16+i*146, 740, 156+i*146, 784), s.name, fmt.Sprint(i+1), style)
		}
		add(image.Rect(906, 740, 1055, 784), "Same fight", "R", btnDefault)
		add(image.Rect(1063, 740, 1264, 784), []string{"Lead the fight", "New fight"}[btoi(b.state == brawlOver)], "Enter", btnPrimary)
	}
	return out
}

func (gs *GameState) drawRaid(dst *ebiten.Image) {
	b := gs.brawl
	r := b.raid
	sea := dst.SubImage(brawlDeck).(*ebiten.Image)
	calm := gs.settings.ReducedMotion
	t := b.clock
	if calm {
		t = 0
	}
	r.sea.scene.Sea(sea, t*6, 0, world.DuelLook{Time: t, WindX: 1, Breeze: .8, Reduced: calm}, nil, 0, 0, 80)
	fillRect(sea, brawlDeck, nrgba(1, 20, 32, 110))
	p := deckPen{dst: sea, scale: 1}
	if !calm {
		p.geo.Translate((spray.Float64()-.5)*b.shake, 2*math.Sin(t*2)+(spray.Float64()-.5)*b.shake)
	}
	b.view = p.geo
	for i, d := range r.Ships {
		damage := 0.
		if r.linked {
			damage = 100 - []float64{r.sea.now.Foe.H, r.sea.now.You.H}[i]
		}
		drawRaidShip(p, d, i, damage)
	}
	b.drawCrossings(p, t)
	b.drawRaidFlag(p, t)
	if r.Setup.Rival == mutiny.Smuggler && r.Fuse >= 0 {
		x, y := r.Trap.X, r.Trap.Y
		p.dashes(x, y, mutiny.TrapRadius, 2, brawlRed)
		p.disc(x, y, 15, hexInk(0x542314))
		p.circle(x, y, 11, 3, brawlRed)
		if r.Fuse > 0 {
			p.disc(x, y, mutiny.TrapRadius, nrgba(236, 60, 15, 95))
			p.gauge(x, y, mutiny.TrapRadius, r.Fuse/2, 6, brawlGold)
			words(dst, fmt.Sprintf("%.0f", math.Ceil(r.Fuse)), x, y, gfx.FaceBold(19), colorText, true)
		} else {
			words(dst, "!", x, y, gfx.FaceBold(18), brawlGold, true)
		}
	}
	if r.Rallied && r.Pike.Up() && b.state == brawlOn {
		p.circle(r.Pike.X, r.Pike.Y, 23, 3+math.Sin(9*t), brawlRed)
	}
	restore := b.glide()
	b.drawPeople(p)
	if m := r.Runner; m != nil && m.Up() && b.state == brawlOn {
		p.circle(m.X, m.Y, 19, 3, brawlBlue)
		p.line(m.X-6, m.Y-38, m.X, m.Y-32, 3, brawlBlue)
		p.line(m.X+6, m.Y-38, m.X, m.Y-32, 3, brawlBlue)
	}
	if m := r.HaulingFlag; m != nil && b.state == brawlOn {
		p.line(r.Flag.X+4, r.Flag.Y-75, m.X+5, m.Y-4+3*math.Sin(t*14), 2, brawlPale)
	}
	if b.state == brawlReady || b.state == brawlOn && r.T < 3 {
		for _, m := range []*mutiny.Man{r.You, r.Pike} {
			name, ink := "YOU", brawlGold
			if m == r.Pike {
				name, ink = firstName(m.Name), brawlRed
			}
			words(dst, name, m.X, m.Y+32, gfx.FaceBold(15), ink, true)
		}
	}
	for _, w := range b.pops {
		words(dst, w.text, w.at.X, math.Max(59, w.at.Y), gfx.FaceBold(15), w.ink, true)
	}
	restore()
	b.drawRaidPanel(dst)
	for _, button := range gs.buttons {
		gs.drawMenuButton(dst, button)
	}
}

func drawRaidShip(p deckPen, d mutiny.Deck, i int, damage float64) {
	if deckArt == nil {
		deckArt = paintDeck()
	}
	xScale := mutiny.DeckX
	if d.Flip {
		xScale = -xScale
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1/brawlScale, 1/brawlScale)
	op.GeoM.Translate(-deckLeft-mutiny.Width/2, -deckAbove-mutiny.Height/2)
	op.GeoM.Scale(xScale, mutiny.DeckY)
	op.GeoM.Translate(d.X, d.Y)
	op.GeoM.Concat(p.geo)
	if i == 0 {
		op.ColorScale.Scale(1, .84, .8, 1)
	}
	p.dst.DrawImage(deckArt, op)
	// Scars in the planking carry hull damage from the approach.
	for j := 0; float64(j)*8 < damage; j++ {
		v := d.Point(mutiny.Vec{X: float64(120 + (j*149)%585), Y: float64(67 + (j*83)%244)})
		p.disc(v.X, v.Y, 17, nrgba(49, 23, 13, 85))
		p.disc(v.X, v.Y, 10, nrgba(38, 21, 10, 150))
		p.line(v.X-19, v.Y-4, v.X+22, v.Y+1, 2, hexInk(0x49281a))
	}
	w := d.Point(mutiny.Wheel)
	var turn ebiten.GeoM
	turn.Translate(w.X, w.Y)
	p.put(wheelPicture(), 28, 28, turn, 1)
	trim := [2]uint32{0xb84132, 0x2369a2}[i]
	for _, sign := range []float64{-1, 1} {
		y := d.Y + sign*120
		a, z := d.Point(mutiny.Vec{X: 60}), d.Point(mutiny.Vec{X: 690})
		p.line(a.X, y, z.X, y, 6, hexInk(trim))
		for _, x := range []float64{91, 148, 205, 315, 487, 561, 635} {
			at := d.Point(mutiny.Vec{X: x})
			p.line(at.X, y-sign*20, at.X, y-sign*6, 24, hexInk(0x54331c))
			p.line(at.X, y-sign*21, at.X, y+sign*6, 13, hexInk(0x1c2225))
			p.line(at.X-3, y-sign*19, at.X-3, y+sign*4, 3, hexInk(0x57616a))
			p.line(at.X-7, y+sign*4, at.X+7, y+sign*4, 4, hexInk(0x13181c))
		}
		for _, v := range mutiny.Masts {
			at := d.Point(v)
			for _, dx := range []float64{-38, 38} {
				p.line(at.X, at.Y, at.X+dx, y, 2, nrgba(39, 22, 12, 105))
			}
			p.disc(at.X, at.Y, 17, hexInk(0x432716))
			p.circle(at.X, at.Y, 15, 3, hexInk(0xb68d52))
			p.disc(at.X-3, at.Y-3, 9, hexInk(0x80502a))
		}
	}
}

func (b *brawl) drawCrossings(p deckPen, t float64) {
	r := b.raid
	for i, x := range r.Planks {
		warn := i == r.Weak && r.BreakAt-r.T < 3
		for _, side := range []float64{-1, 1} {
			h := x + side*(mutiny.PlankHalf+11)
			p.line(h-8, 279, h+8, 379, 7, hexInk(0x261a11))
			p.line(h-8, 279, h+8, 379, 4, hexInk(0xc09760))
			p.circle(h-8, 279, 7, 3, hexInk(0xd6c6a8))
			p.circle(h+8, 379, 7, 3, hexInk(0xd6c6a8))
		}
		if !r.OpenPlank(i) {
			for _, y := range []float64{281, 377} {
				p.line(x-42, y, x+42, y, 14, hexInk(0x5b3620))
				p.line(x-36, y-7, x+36, y+7, 6, hexInk(0xbc9254))
			}
			continue
		}
		p.line(x, 276, x, 382, 95, hexInk(0x362416))
		for j := range 9 {
			y := 281 + float64(j)*12
			p.line(x-44, y, x+44, y, 10, hexInk([2]uint32{0xc3995f, 0xe4b978}[j%2]))
			for _, dx := range []float64{-36, 36} {
				p.disc(x+dx, y, 2, hexInk(0x614327))
			}
		}
		if r.Powder && i == r.Weak {
			p.disc(x+31, 352, 14, hexInk(0x432414))
			p.disc(x+31, 352, 11, hexInk(0xa93120))
			p.circle(x+31, 352, 9, 2, hexInk(0xcb9d5f))
			p.line(x+31, 352, x+38, 339, 3, brawlPale)
			if warn {
				p.disc(x+38, 339, 5+math.Sin(t*24)*2, brawlGold)
			}
		}
		if warn {
			if r.Powder {
				p.disc(x, 329, mutiny.BlastRadius, nrgba(194, 42, 13, 103))
				p.circle(x, 329, mutiny.BlastRadius, 4, brawlRed)
				p.gauge(x, 329, mutiny.BlastRadius-5, (r.BreakAt-r.T)/3, 7, brawlGold)
			}
			p.line(x, 277, x, 381, 90, nrgba(210, 40, 12, uint8(125+50*math.Sin(t*13))))
			words(p.dst, fmt.Sprintf("%.0f", math.Ceil(r.BreakAt-r.T)), x, 329, gfx.FaceBold(24), colorText, true)
		} else if b.state == brawlReady || b.state == brawlOn && r.T < 3 {
			sign := -1.
			if r.Setup.Defend {
				sign = 1
			}
			for _, dx := range []float64{-14, 14} {
				p.line(x+dx, 329-8*sign, x, 329+8*sign, 6, hexInk(0x493223))
			}
		}
	}
}

func (b *brawl) drawRaidFlag(p deckPen, t float64) {
	r := b.raid
	x, y := r.Flag.X, r.Flag.Y
	p.disc(x, y, mutiny.FlagRadius, nrgba(255, 206, 84, 46))
	p.dashes(x, y, mutiny.FlagRadius, 2.5, menuGold)
	p.gauge(x, y, mutiny.FlagRadius-3, r.Taken, 8, brawlGold)
	if b.state == brawlOn && !r.Setup.Defend {
		p.dashes(x, y, mutiny.RopeReach, 1.4, brawlPale)
	}
	changed := r.Taken >= .5
	lowered := 1 - math.Abs(2*r.Taken-1)
	if r.Ending != mutiny.Fighting {
		// A captain falling also decides which colours fly.
		winner := (r.Ending == mutiny.Won) != r.Setup.Defend
		if b.state == brawlOver {
			changed, lowered = winner, 0
		} else if winner == changed {
			lowered *= math.Max(0, 1-b.age)
		} else if b.age < .45 {
			lowered += (1 - lowered) * b.age / .45
		} else {
			changed, lowered = winner, math.Max(0, 1-(b.age-.45)/.55)
		}
	}
	h := y - 80 + lowered*58
	p.line(x, y-86, x, y, 5, hexInk(0x382513))
	p.line(x, y-86, x, y, 2, menuGold)
	p.disc(x, y-86, 5, menuGold)
	ink := hexInk(0xc33528)
	if r.Setup.Defend != changed {
		ink = hexInk(0x196bb2)
	}
	for j := range 50 {
		k := float64(j)
		a := h + math.Sin(t*5-k*.13)*k/11
		p.line(x+k, a, x+k, a+28, 2, ink)
		p.line(x+k, a+13, x+k, a+16, 2, brawlPale)
	}
	if b.state == brawlReady || b.state == brawlOn && r.T < 3 {
		words(p.dst, []string{"TAKE", "DEFEND"}[btoi(r.Setup.Defend)], x, y+46, gfx.FaceBold(15), brawlGold, true)
	}
}

func (b *brawl) raidHint() (string, color.Color) {
	r := b.raid
	switch {
	case b.paused:
		return "Paused   ·   P to resume", menuGold
	case b.state >= brawlEnding:
		return r.Reason, menuGold
	case b.state == brawlReady:
		if r.Setup.Defend {
			return "Boarders are coming for your flag. Stop them on the planks.", colorText
		}
		return []string{
			"The trader’s crew may scatter. Watch for the guard in the gold hat at the flag.",
			"Marines hold both ladders. Draw them out or isolate the captain.",
			"Pirates rush the crossing. Keep your crew together or slip past to the flag.",
			"A powder trap covers one ladder. Draw them into the blast or use the other ladder.",
			"Veterans fall back to guard the flag together. Catch the captain before they regroup.",
		}[r.Setup.Rival], colorText
	case r.FinalBlow && r.Pike.Move == mutiny.Last && r.Pike.Wind > 0:
		if r.Pike.Wind <= blockTime {
			return "Parry now!    K", brawlGold
		}
		return "Last blow! Dodge or wait for gold, then counter.", brawlRed
	case r.Fuse > 0 && mutiny.Dist(r.You.Vec, r.Trap) < mutiny.TrapRadius+45:
		return "Powder trap! Get clear of the red circle!", brawlRed
	case b.blockNow():
		return "Block now!    K", brawlGold
	case r.Counter > 0:
		return "Parried!   Strike now for a sweeping counter.", brawlGold
	case r.FinalBlow && r.Pike.Move == mutiny.Last && r.Pike.Late > 0:
		return "Their guard is down! Strike now!", brawlGold
	case b.msg != nil && b.msg.pri >= 10:
		return b.msg.text, b.msg.ink
	case r.Reclaiming && r.Setup.Defend:
		return "Your crew is taking the flag back. Keep them clear!", brawlBlue
	case r.Taken > 0 && r.Contested && r.Setup.Defend:
		return "Hold the circle. Drive the boarders out to reclaim your flag.", brawlGold
	case r.Taken > 0 && r.Setup.Defend:
		return "They're lowering your flag! Get inside the gold circle.", brawlRed
	case !r.Broken && r.BreakAt-r.T < 3:
		if r.Powder {
			return "Burning powder! Get out of the red circle!", brawlRed
		}
		return "The red plank is splitting! Get clear!", brawlRed
	case r.Reclaiming:
		return "They're taking the flag back! Get inside the gold circle.", brawlRed
	case r.HaulingFlag == r.You:
		if r.Runner != nil {
			return "You're hauling. Step away to let your hand take over.", brawlGold
		}
		return "You're hauling. Move to let go, or press E to send a hand.", brawlGold
	case r.HaulingFlag != nil:
		return "Your hand has the ropes! Hold the ladders.", brawlBlue
	case !r.Setup.Defend && mutiny.Dist(r.You.Vec, r.Flag) < mutiny.FlagRadius:
		if r.Contested {
			return "Drive the defenders out of the gold circle!", brawlGold
		}
		if r.Runner != nil {
			return "Keep the circle clear for the hand in blue.", brawlBlue
		}
		return "Stand still inside the white ring with hands free, or send a hand with E.", brawlGold
	case b.msg != nil:
		return b.msg.text, b.msg.ink
	case r.Runner != nil:
		return "Escort your hand to the flag. Keep the circle clear while they haul.", brawlBlue
	case r.Taken > 0:
		return "Return to the ropes or send a hand with E.", brawlGold
	case r.Setup.Defend:
		return "Hold the flag or beat " + r.Pike.Name + ".", colorText
	case r.You.Y >= 372:
		return "Cross a plank with your crew. Press F to call them to you.", colorText
	}
	return "Beat " + r.Pike.Name + " or clear the guards in gold hats before sending a hand with E.", colorText
}

func (b *brawl) drawRaidPanel(dst *ebiten.Image) {
	r := b.raid
	bg := nrgba(6, 22, 29, 247)
	fillRect(dst, image.Rect(0, 0, 1280, 43), bg)
	fillRect(dst, image.Rect(0, 618, 1280, 800), bg)
	drawDivider(dst, 0, 1280, 618, colorBrass)
	drawDivider(dst, 0, 1280, 668, colorBrassDim)
	heading := []string{"Take their colours", "Defend your ship"}[btoi(r.Setup.Defend)]
	if b.state >= brawlEnding {
		heading = []string{"Boarding lost", "Boarding won!"}[btoi(r.Ending == mutiny.Won)]
		if r.cut {
			heading = "Cut free"
		} else if r.Setup.Defend && r.Ending == mutiny.Won {
			heading = "You held the deck!"
		}
	}
	drawTextFace(dst, heading, 20, 6, menuLabel, menuGold)
	trait := raidBlows[r.Style]
	if r.Rallied {
		trait += "   ·   Last stand"
	}
	words(dst, fmt.Sprintf("%s   ·   %s   ·   %s", r.ship, r.Pike.Name, trait), 640, 21, gfx.FaceBold(16), colorText, false)
	clockInk := brawlGold
	if r.T >= mutiny.RaidLimit-10 {
		clockInk = brawlRed
	}
	words(dst, fmt.Sprintf("%.0f s", math.Max(0, math.Ceil(mutiny.RaidLimit-r.T))), 1060, 21, gfx.FaceBold(16), clockInk, false)
	if b.state == brawlOver || b.state == brawlEnding && b.age >= .55 || b.paused {
		fillRoundedRect(dst, image.Rect(403, 282, 877, 376), 10, bg)
		title := heading
		sub := r.Reason
		if b.paused {
			title, sub = "Paused", "P to resume"
		}
		words(dst, title, 640, 311, menuHeading, menuGold, false)
		words(dst, truncateText(sub, 446, gfx.FaceTitle()), 640, 353, gfx.FaceTitle(), colorText, false)
	}
	line, ink := b.raidHint()
	if b.state >= brawlEnding {
		line = fmt.Sprintf("%.0f seconds   ·   Parries  %d   ·   Your wounded  %d   ·   Their wounded  %d", r.T, r.Parries, r.Setup.Hands[1]-r.Remaining(mutiny.With), r.Setup.Hands[0]-r.Remaining(mutiny.Against))
	}
	words(dst, line, 640, 643, gfx.FaceTitle(), ink, false)
	if b.state == brawlReady || b.state == brawlOver {
		danger := "One plank is cracked"
		if r.Powder {
			danger = "Powder on the left plank"
			if r.Weak == 1 {
				danger = "Powder on the right plank"
			}
		}
		summary := fmt.Sprintf("Your crew   %d     /     Their crew   %d     ·     %s", r.Setup.Hands[1], r.Setup.Hands[0], danger)
		if r.sea.voyage {
			cost := "on first exchange"
			if r.Setup.Defend && r.sea.now.You.At[battle.Deck] == 0 {
				cost = "if you lead"
			}
			summary += fmt.Sprintf("     ·     %s loses %d health %s", r.You.Name, boardingInjury, cost)
		}
		controls := "WASD to move    ·    J to strike    ·    K to parry on gold    ·    F to rally"
		if !r.Setup.Defend {
			controls += "    ·    E to send a hand to the flag"
		}
		if b.state == brawlOver {
			summary = "R to retry this fight    ·    Enter for a fresh encounter"
			controls = "Try another crossing, call your crew or choose another opponent."
			if r.linked {
				summary = "Hooks cut. Both ships keep their wounds."
				if r.canTakeShip() {
					foe := r.sea.now.Foe
					summary = fmt.Sprintf("Their captain has fallen. Their %s has %.0f%% hull and %.0f%% sails left.", foe.Hull, math.Ceil(foe.H), math.Ceil(foe.S))
				} else if r.Setup.Defend && r.Ending == mutiny.Won {
					summary = "You held them off until they withdrew. Their captain still commands the ship."
				} else if (r.Ending == mutiny.Won) != r.Setup.Defend {
					if r.Setup.Defend {
						summary = "They took your ship."
					} else {
						summary = "You took their ship."
					}
				}
				controls = "Press Enter to return to the battle."
				if r.canTakeShip() {
					controls = "Taking their ship ends the battle. Cast off to keep fighting at sea."
				}
				if r.sea.voyage {
					controls = fmt.Sprintf("%s loses %d health. ", r.You.Name, boardingInjury) + controls
				}
			}
		}
		words(dst, summary, 640, 686, gfx.FaceBold(17), menuGold, false)
		words(dst, controls, 640, 714, gfx.FaceMedium(), colorText, false)
		return
	}
	phase := "Lower their flag"
	if r.Taken >= .5 {
		phase = "Raise our flag"
	}
	if r.Setup.Defend {
		phase = "Defend our flag"
	}
	if r.Contested && (r.Taken > 0 || mutiny.Dist(r.You.Vec, r.Flag) < mutiny.FlagRadius && !r.Setup.Defend) {
		phase = "Contested"
	}
	if r.Reclaiming {
		phase = "Reclaiming"
	}
	words(dst, phase, 388, 685, gfx.FaceBold(15), menuGold, false)
	drawProgressBar(dst, image.Rect(476, 680, 920, 691), r.Taken, brawlGold)
	fillRect(dst, image.Rect(696, 676, 699, 695), brawlPale)
	words(dst, fmt.Sprintf("%d%%", int(r.Taken*100)), 950, 685, gfx.FaceBold(15), colorText, false)
	for i, m := range []*mutiny.Man{r.You, r.Pike} {
		x := 22 + i*977
		name, bar := "You", brawlBlue
		if i == 1 {
			name, bar = r.Pike.Name, brawlRed
		}
		if i == 0 && r.sea.voyage {
			name = r.You.Name
		}
		drawTextFace(dst, truncateText(name, 175, gfx.FaceBold(18)), x, 679, gfx.FaceBold(18), bar)
		drawTextRight(dst, fmt.Sprintf("%.0f / %.0f", math.Ceil(m.HP), m.Max), x+258, 680, gfx.FaceHeading(), colorText)
		drawProgressBar(dst, image.Rect(x, 710, x+258, 725), m.HP/m.Max, bar)
		drawTextFace(dst, fmt.Sprintf("%d up   ·   %d below", r.Remaining(m.Side)-r.Reserve[1-i], r.Reserve[1-i]), x, 738, gfx.FaceHeading(), colorText)
	}
	tip := "Beat the captain or stand still at the pole with hands free for 5 seconds"
	if r.Setup.Defend {
		tip = "Defeat the captain or hold your flag for 60 seconds"
	}
	words(dst, tip, 640, 780, gfx.FaceMedium(), colorTextMuted, false)
}
