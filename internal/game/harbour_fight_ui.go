package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func bayPoint(v rules.Vec) image.Point { return image.Pt(int(v.X), int(v.Y)) }

func (gs *GameState) drawHarbourFight(dst *ebiten.Image) {
	h := gs.harbourFight
	water := dst.SubImage(image.Rect(0, 0, 1280, 655)).(*ebiten.Image)
	t := h.Time
	if gs.settings.ReducedMotion {
		t = 0
	}
	look := world.DuelLook{Time: t, WindX: .2, WindY: 1, Breeze: .8, Reduced: gs.settings.ReducedMotion}
	h.land.Paint(100 * time.Millisecond)
	h.sea.Sea(water, 0, 0, look, &h.land, -80, -72, 30)
	if !gs.settings.ReducedMotion {
		for _, x := range []int{98, 390, 835, 1187} {
			smokeColumn(water, image.Pt(x, 57), t+float64(x))
		}
	}
	if h.East {
		for y := 103; y < 312; y += 13 {
			r := image.Rect(606, y, 674, y+13)
			fillRect(water, r, colorBgDeep)
			fillRect(water, r.Inset(1), nrgba(161, 110, 66, 255))
			if y%2 == 0 {
				for _, x := range []int{607, 673} {
					vector.DrawFilledCircle(water, float32(x), float32(y), 6, colorBrass, true)
				}
			}
		}
	}
	if h.Defend {
		fieldBattery(water, image.Pt(640, 76))
	}
	for i := range 2 {
		pos := bayPoint(h.Fort(i))
		destroyed := !h.Defend && h.Hits[i] == 2
		guns := 2
		if !h.Defend {
			guns -= h.Hits[i]
		}
		stoneBattery(water, pos, h.defender, destroyed, guns)
		if destroyed {
			burningRoof(water, pos, t)
		}
	}
	if !h.Done() {
		h.drawAim(water)
	}
	h.sea.Wake(water, h.trail, 22)
	if h.East {
		p := h.Guard()
		nation := h.attacker
		if !h.Defend {
			nation = h.defender
		}
		r, g, b, _ := common.Flags[factionIndex(nation)].Color.RGBA()
		flag := (r>>8)<<16 | (g>>8)<<8 | b>>8
		patrol := h.Time + h.GuardPhase
		h.sea.Hull(water, world.DuelHull{Class: "sloop", X: p.X, Y: p.Y, Heading: rules.Bearing(p, rules.Vec{X: p.X + 78*math.Cos(.23*patrol), Y: p.Y - 30*math.Sin(.46*patrol)}) * math.Pi / 180, Flag: flag, Hostile: h.Defend, Canvas: .7, Scale: 1.35}, look)
		if h.GuardDown {
			burningRoof(water, bayPoint(p), t)
		} else {
			assaultLabel(water, bayPoint(p).Add(image.Pt(0, -46)), nation+" escort", colorWarn)
			drawPortFlag(water, water.Bounds(), bayPoint(p).Add(image.Pt(8, 1)), nation)
		}
	}
	for i := range 2 {
		p := bayPoint(h.Boat[i])
		if !h.Defend || h.Hits[i] < 2 {
			rowLaunch(water, p, t, -math.Pi/2, h.attacker)
			if h.Defend && h.Hits[i] == 1 {
				burningRoof(water, p, t)
			}
		} else {
			launchWreck(water, p)
			for k, dx := range []int{-28, 23, 9} {
				x, y := float32(p.X+dx), float32(p.Y+7*k-6)+float32(2*math.Sin(t*4+float64(k)))
				vector.StrokeLine(water, x-6, y+3, x+6, y+3, 4, colorBrass, true)
				vector.DrawFilledCircle(water, x, y, 4, colorBgDeep, true)
				vector.DrawFilledCircle(water, x, y+1, 3, nrgba(222, 160, 103, 255), true)
				vector.StrokeLine(water, x-9, y+5, x+9, y+5, 1.5, colorText, true)
			}
		}
		if h.Done() || !h.Live(i) {
			continue
		}
		target := h.Target(i)
		lead := h.Lead(i)
		ink := color.Color(colorWarn)
		if side, _, ok := h.Aim(lead); ok && h.Reload[side] == 0 && h.At.Distance(lead) <= rules.LandingReach+h.Radius() {
			ink = colorGood
		}
		vector.StrokeCircle(water, float32(target.X), float32(target.Y), float32(h.Radius()), 2, ink, true)
		if h.Defend {
			x, y := float32(lead.X), float32(lead.Y)
			vector.StrokeLine(water, float32(target.X), float32(target.Y), x, y, 1.5, colorText, true)
			vector.StrokeCircle(water, x, y, 9, 4, colorBgDeep, true)
			vector.StrokeCircle(water, x, y, 9, 2, colorText, true)
			vector.DrawFilledCircle(water, x, y, 2, colorText, true)
		}
		tag := "Boat"
		if !h.Defend {
			tag = "Gun"
		}
		if h.Hits[i] == 1 {
			tag = "One hit left"
		}
		if h.briefing && (i == 1) == h.East {
			tag = "First target"
		}
		at := bayPoint(target).Add(image.Pt(0, 27))
		if !h.Defend {
			at.Y = 32
		}
		assaultLabel(water, at, fmt.Sprintf("%s · %ds", tag, h.SecondsLeft(i)), colorWarn)
	}
	h.sea.Hull(water, world.DuelHull{Class: string(battleHulls[gs.flagship.Hull]), X: h.At.X, Y: h.At.Y, Heading: h.Heading * math.Pi / 180, Flag: 0x13798b, Canvas: float64(h.Trim) / 2, Torn: 1 - float64(gs.flagship.S)/100, Scale: 1.7}, look)
	if s := h.Shell; s != nil && s.Hit && !gs.settings.ReducedMotion {
		smokeColumn(water, bayPoint(h.At), s.Age-s.Flight)
	}
	if !h.Done() {
		vector.StrokeCircle(water, float32(h.At.X), float32(h.At.Y), 45, 2, colorGood, true)
		for j := range 5 {
			p := h.At.Add(rules.Forward(h.Heading).Scale(54 + float64(j)*14))
			if !h.Pier(p, 0) && h.Trim > 0 {
				vector.DrawFilledCircle(water, float32(p.X), float32(p.Y), 3, colorGood, true)
			}
		}
	}
	if h.Time < 2 {
		assaultLabel(water, bayPoint(h.At).Add(image.Pt(0, -56)), "You", colorGood)
	}
	for _, s := range h.Shots {
		if s != nil {
			drawBayShot(water, s, false)
		}
	}
	if h.Shell != nil {
		drawBayShot(water, h.Shell, true)
	}
	if h.briefing {
		gs.drawLandingPlan(dst)
		return
	}
	h.drawOrders(dst, gs.roundsAboard()-h.Rounds)
	if h.paused && !h.Done() {
		b := helmBrief{"Silence the " + h.defender + " batteries", h.aimAdvice(), shipIcon, menuGold}
		if h.Defend {
			b.title = "Sink the boats before they land"
		}
		b.body += " Align the dots before firing with Q or E. A and D steer. W raises sail and S shortens it. Dodge the red circles to reload faster. Press P to resume."
		if h.withdrawing {
			b.title = "Break off the attack?"
			b.body = "The damage on both sides will stand. We can’t fight this landing again. Press Escape to withdraw or P to keep fighting."
		}
		box := image.Rect(380, 235, 900, 410+b.extraHeight(520))
		if bayPoint(h.At).In(box.Inset(-64)) {
			x := 24
			if h.At.X < 640 {
				x = 1280 - box.Dx() - 24
			}
			box = box.Add(image.Pt(x-box.Min.X, 0))
		}
		drawHelmBrief(dst, box, b)
	}
}

var (
	backLandingButton  = image.Rect(818, 723, 978, 775)
	startLandingButton = image.Rect(994, 723, 1253, 775)
)

func (h *harbourFight) aimAdvice() string {
	if h.Defend {
		return "Bring the white mark ahead of the boat into a gold arc. When the boat’s ring turns green, click the white mark to fire."
	}
	return "Turn until the gun is inside a gold arc. When its ring turns green, click the gun to fire."
}

// Keep the guns, boats, pier and both firing arcs visible on the actual
// opening frame. These orders disappear before the first sailing update.
func (gs *GameState) drawLandingPlan(dst *ebiten.Image) {
	h := gs.harbourFight
	title, enemy := "Cover the "+h.attacker+" landing", h.defender
	goal := "Hit each " + h.defender + " battery twice before the boat on that side reaches shore. Both crews need cover."
	keys := "For Q or E, line up the dots with the gun."
	if h.Defend {
		title, enemy = "Defend "+h.port, h.attacker
		goal = "Sink both " + h.attacker + " boats before they reach the beach. The first hit slows a boat. The second sinks her."
		keys = "For Q or E, line up the dots with the white mark."
	}
	if h.career {
		goal = "Hit each battery twice before its boat lands. Each battery you silence forces the fort to find one extra crate."
		if h.Defend {
			goal = "Hit each boat twice before it lands. Each sinking saves the fort a crate of ammunition."
			if h.East {
				goal = "Hit each boat twice before it lands. Sink both and the fort holds even without ammunition."
			}
		}
	}
	course := "Sail left and turn to bring the first target alongside. Turn again to use the other guns while we reload."
	if h.East {
		course = "Race right first, then sail below the pier. If the escort crosses our guns, one hit slows enemy fire."
	}
	course += " Sail clear of red circles to reload faster."
	drawHelmBrief(dst, image.Rect(26, 170, 448, 358), helmBrief{"Your first pass", course, wheelIcon, menuGold})
	drawHelmBrief(dst, image.Rect(832, 170, 1254, 358), helmBrief{"Fire a broadside", h.aimAdvice(), powderIcon, menuGold})
	drawTextFace(dst, "A and D steer. W raises sail and S shortens it.", 47, 319, gfx.FaceHeading(), colorBrassBright)
	drawTextFace(dst, keys, 853, 319, gfx.FaceHeading(), colorBrassBright)

	drawHelmBrief(dst, image.Rect(0, 651, 640, 800), helmBrief{title, goal, flagIcon, menuGold})
	drawBoard(dst, image.Rect(640, 651, 1280, 800))
	drawTextFace(dst, "Paused", 665, 671, gfx.FaceHeading(), colorGood)
	terms := fmt.Sprintf("We have %d%% hull and %s left.", h.Hull, counted(h.Rounds, "round"))
	if h.career && !gs.navy.Line.Landings.Fought[0] || !h.career && gs.siege.Assault.Side == "" {
		loss := min(reliefStanding, gs.standing(enemy).Score+100)
		terms = fmt.Sprintf("Joining the fight costs %d standing with the %s.", loss, enemy)
	}
	drawTextFace(dst, terms, 742, 671, gfx.FaceHeading(), colorText)
	drawDivider(dst, 664, 1253, 705, colorBrassDim)
	drawTextFace(dst, "P pauses combat.", 665, 740, gfx.FaceHeading(), colorBrassBright)
	cursor := image.Pt(ebiten.CursorPosition())
	gs.drawMenuButton(dst, button{rect: backLandingButton, label: "Back (Esc)", enabled: true, hovered: cursor.In(backLandingButton), style: btnGhost})
	gs.drawMenuButton(dst, button{rect: startLandingButton, label: "Start battle (Enter)", enabled: true, hovered: cursor.In(startLandingButton), style: btnPrimary})
}

func (h *harbourFight) drawAim(dst *ebiten.Image) {
	for i := range 2 {
		side := rules.Battery(i)
		dir := h.Beam(side)
		ink := color.Color(colorBrassBright)
		fill := nrgba(248, 191, 71, 35)
		if h.Reload[i] > 0 || h.Rounds == 0 {
			ink = nrgba(193, 217, 225, 105)
			fill = nrgba(20, 40, 50, 45)
		}
		drawGunArc(dst, h.At.X, h.At.Y, dir, rules.LandingArc, 47, rules.LandingReach, fill, ink)
		for j := 62.; j <= rules.LandingReach; j += 17 {
			p := h.At.Add(rules.Forward(dir).Scale(j))
			if h.Pier(p, 0) {
				break
			}
			vector.DrawFilledCircle(dst, float32(p.X), float32(p.Y), 2.3, ink, true)
		}
		p := bayPoint(h.At.Add(rules.Forward(dir).Scale(106)))
		assaultLabel(dst, p, []string{"Q", "E"}[i], ink)
	}
	if h.briefing {
		return
	}
	x, y := ebiten.CursorPosition()
	aim := rules.Vec{X: float64(x), Y: float64(y)}
	if side, dir, ok := h.Aim(aim); ok && h.Reload[side] == 0 && y < 651 && h.At.Distance(aim) <= rules.LandingReach+h.Radius() {
		stop := h.At.Add(rules.Forward(dir).Scale(rules.LandingReach))
		vector.StrokeLine(dst, float32(h.At.X), float32(h.At.Y), float32(stop.X), float32(stop.Y), 2, colorText, true)
		vector.StrokeCircle(dst, float32(x), float32(y), 11, 2, colorText, true)
	}
}

func drawBayShot(dst *ebiten.Image, s *rules.LandingShot, enemy bool) {
	p := s.Position()
	u := s.Age / s.Flight
	if enemy && u < 1 {
		x, y := float32(s.At.X), float32(s.At.Y)
		vector.DrawFilledCircle(dst, x, y, rules.LandingBlast, nrgba(210, 30, 20, 78), true)
		vector.StrokeCircle(dst, x, y, rules.LandingBlast, 3, colorDanger, true)
		vector.StrokeCircle(dst, x, y, float32((1-u)*rules.LandingBlast), 3, colorText, true)
		vector.DrawFilledCircle(dst, x, y, 6, colorDanger, true)
		p.Y -= 300 * u * (1 - u)
	}
	x, y := float32(p.X), float32(p.Y)
	if u < 1 {
		vector.DrawFilledCircle(dst, x, y, 8, colorBrassBright, true)
		vector.DrawFilledCircle(dst, x, y, 5, colorBgDeep, true)
		if s.Age < .22 {
			vector.DrawFilledCircle(dst, float32(s.From.X), float32(s.From.Y), float32(28-80*s.Age), colorBrassBright, true)
		}
		return
	}
	age := (s.Age - s.Flight) / .65
	ink := nrgba(201, 247, 255, uint8(255*(1-age)))
	if s.Hit {
		ink = nrgba(255, 136, 35, uint8(255*(1-age)))
	}
	for i := range 14 {
		a := float64(i) * 2 * math.Pi / 14
		vector.DrawFilledCircle(dst, x+float32(45*age*math.Cos(a)), y+float32(45*age*math.Sin(a)), float32(10-8*age), ink, true)
	}
}

func (h *harbourFight) drawOrders(dst *ebiten.Image, fired int) {
	title := "Cover the " + h.attacker + " landing"
	line := "Hit each " + h.defender + " battery twice before its boat reaches the beach."
	if h.Defend {
		title = "Defend " + h.port
		line = "Hit each boat twice. Aim at the white mark ahead of her."
	}
	if h.East {
		line = "Race to the right beach. Hit the escort if she crosses our guns."
		if !h.Live(1) {
			line = "Sail below the pier and turn for the other beach."
			if h.At.X < 570 {
				line = "Silence the last gun before the boat reaches shore."
				if h.Defend {
					line = "Sink the last boat. Aim for the white mark."
				}
			}
		}
	}
	if h.Pier(h.At.Add(rules.Forward(h.Heading).Scale(40)), 0) {
		line = "The pier blocks us. Turn south until we clear the pilings."
	} else if h.Call != "" {
		line = h.Call
	}
	if h.Shell != nil && h.Shell.Age < h.Shell.Flight {
		title = "Turn clear of the red circle!"
		if h.Trim == 0 {
			title = "Set sail with W! They’ve got our range!"
		}
		if h.SafeCourse() {
			title = "Hold this course to dodge!"
		}
	}
	if h.Impact != "" {
		line = h.Impact
	}
	if h.Done() {
		title = "The fight is over"
		line = "We’re heading back to the harbour."
		if h.Hull <= 15 {
			line = "We’re taking on water. We have to break off!"
		} else if h.Stopped() == 2 {
			line = "Both batteries are silent. The " + h.attacker + " can land!"
			if h.Defend {
				line = "Both boats are down. The " + h.defender + " hold this beach!"
			}
		}
	}
	drawHelmBrief(dst, image.Rect(0, 651, 632, 800), helmBrief{title, line, shipIcon, menuGold})
	drawBoard(dst, image.Rect(632, 651, 1280, 800))
	drawTextFace(dst, fmt.Sprintf("Hull %d%%    ·    %s    ·    %d rounds", h.Hull, []string{"Furled", "Half sail", "Full sail"}[h.Trim], h.Rounds), 660, 670, gfx.FaceHeading(), colorText)
	if h.Done() {
		drawTextFace(dst, fmt.Sprintf("We fired %s and dodged %s.", counted(fired, "round"), counted(h.Dodges, "shell")), 660, 713, gfx.FaceHeading(), menuGold)
		return
	}
	drawTextFace(dst, "A / D   Steer      W / S   Sail      P   Pause      Esc   Withdraw", 22, 765, gfx.FaceHeading(), colorBrassBright)
	if h.Shell != nil && h.Shell.Age >= h.Shell.Flight {
		if h.Shell.Hit {
			drawTextRight(dst, fmt.Sprintf("Hit!  −%d hull", rules.LandingDamage), 1250, 670, gfx.FaceHeading(), colorDanger)
		} else {
			drawTextRight(dst, "Dodged!  Faster reload", 1250, 670, gfx.FaceHeading(), colorGood)
		}
	}
	for i := range 2 {
		x := 660 + 305*i
		label := []string{"Q   Port", "E   Starboard"}[i]
		if h.Reload[i] > 0 {
			label += fmt.Sprintf("   %.1f s", h.Reload[i])
		}
		drawTextFace(dst, label, x, 704, gfx.FaceHeading(), menuGold)
		drawProgressBar(dst, image.Rect(x, 734, x+270, 743), 1-h.Reload[i]/rules.LandingReload, colorGood)
	}
	drawTextFace(dst, "Click in a gold arc to fire, or use Q or E along the dotted lines.", 660, 757, gfx.FaceHeading(), colorText)
}
