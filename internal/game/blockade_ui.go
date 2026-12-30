package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Keep the whole approach on screen. The quay and withdrawal line stay
// put while a captain aims a turn by clicking on the sea.
func (d *duel) drawChannel(dst *ebiten.Image, c rules.ChannelView, t float64, look world.DuelLook) {
	x, y := d.screen(rules.Quay)
	cx, cy := float32(x), float32(y)
	r := float32(d.zoom * rules.QuayRadius)
	fort := int(x + d.zoom*2.35)
	drawQuayWorks(dst, fort, int(y), "French", true)
	channelLabel(dst, fort+13, int(y)-96, "Coral Gate", menuGold)
	vector.DrawFilledCircle(dst, cx, cy, r, nrgba(35, 230, 182, 48), true)
	vector.StrokeCircle(dst, cx, cy, r, 2.5, colorGood, true)
	drawDiamond(dst, cx, cy, 6, menuGold)
	channelLabel(dst, int(x), int(y)+int(r)+8, "French quay", colorGood)
	left, _ := d.screen(rules.Vec{X: rules.Offing})
	for y := 110; y < 573; y += 17 {
		vector.StrokeLine(dst, float32(left), float32(y), float32(left), float32(y+9), 2, colorBrassBright, true)
	}
	channelLabel(dst, int(left)-60, 306, "← Retreat", menuGold)
	if math.Abs(d.now.You.Position.Y) > 2.8 {
		_, edge := d.screen(rules.Vec{Y: math.Copysign(rules.Flank, d.now.You.Position.Y)})
		for x := left; x < 810; x += 17 {
			vector.StrokeLine(dst, float32(x), float32(edge), float32(x+9), float32(edge), 2, colorBrassBright, true)
		}
	}
	if c.BatteryStep > 0 {
		age := (float64(d.now.Step-c.BatteryStep) + t) * rules.StepSeconds
		if age < 4 {
			x0, y0 := x+d.zoom*2.35-53, y-40
			x1, y1 := d.screen(c.BatteryMark)
			if age < 2 {
				m := age / 2
				vector.DrawFilledCircle(dst, float32(x0+(x1-x0)*m), float32(y0+(y1-y0)*m-40*m*(1-m)), 5, colorBgDeep, true)
			} else {
				vector.StrokeCircle(dst, float32(x1), float32(y1), float32(5+(age-2)*18), 3, nrgba(225, 255, 255, uint8(115*(4-age))), true)
			}
			if age < .55 && !look.Reduced {
				vector.DrawFilledCircle(dst, float32(x0), float32(y0), float32(19-age*16), nrgba(255, 172, 54, 170), true)
				vector.DrawFilledCircle(dst, float32(x0), float32(y0), 7, colorHeading, true)
			}
			for i := range 10 {
				u := age * .25
				if look.Reduced {
					u = .3
				}
				vector.DrawFilledCircle(dst, float32(x0-8+math.Sin(float64(i)*2)*u*45), float32(y0-70*u+math.Cos(float64(i)*3)*u*38), float32(6+14*u), nrgba(235, 219, 192, uint8(130*(1-u))), true)
			}
		}
	}
	if d.now.Foe.S > 50 && d.now.Hidden == 0 {
		gx, gy := d.screen(d.now.Foe.Position)
		vector.StrokeCircle(dst, float32(gx), float32(gy), float32(d.zoom*rules.Intercept), 2, colorDanger, true)
	}
	if !c.Relief {
		return
	}
	at := mix(c.Previous, c.Merchant, t)
	mx, my := d.screen(at)
	if !c.Landed {
		for i := 1; i < 20; i++ {
			px, py := d.screen(mix(at, rules.Quay, float64(i)/20))
			vector.DrawFilledCircle(dst, float32(px), float32(py), 2, nrgba(168, 237, 254, 175), true)
		}
	}
	canvas, name := 1., "Powder ship"
	if c.Waiting {
		canvas, name = .4, "Held off"
	}
	if c.Landed {
		canvas, name = 0, "At the quay"
	}
	d.scene.Hull(dst, world.DuelHull{Class: "sloop", Flag: 0x3267cb, X: mx, Y: my, Heading: c.Heading * math.Pi / 180, Canvas: canvas, Scale: d.zoom / 54}, look)
	drawPortFlag(dst, duelWater, image.Pt(int(mx), int(my)-10), "French")
	channelLabel(dst, int(mx), int(my)+33, name, colorHeadingNeedle)
}

func channelLabel(dst *ebiten.Image, x, y int, name string, ink color.Color) {
	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(name, f)/2 + 9
	fillRoundedRect(dst, image.Rect(x-w, y, x+w, y+24), 5, nrgba(6, 20, 27, 222))
	drawTextCentered(dst, name, x, y+3, f, ink)
}

// The same timber pier serves a merchant quay or a shore battery.
func drawQuayWorks(dst *ebiten.Image, x, y int, flag string, armed bool) {
	stone, dark := nrgba(206, 179, 128, 255), nrgba(66, 51, 43, 255)
	rect := func(l, t, r, b int, ink color.Color) { fillRect(dst, image.Rect(x+l, y+t, x+r, y+b), ink) }
	rect(-110, -15, 24, 17, dark)
	for a := -108; a < 0; a += 7 {
		rect(a, -12, a+6, 12, nrgba(173, 112, 62, 255))
	}
	for a := -105; a < 0; a += 24 {
		for _, b := range []int{-14, 14} {
			vector.DrawFilledCircle(dst, float32(x+a), float32(y+b), 4, stone, true)
		}
	}
	rect(-26, -55, 46, 57, dark)
	rect(-22, -51, 42, 49, stone)
	rect(-12, -47, 34, 44, nrgba(139, 109, 76, 255))
	for dy := -48; dy <= 45; dy += 12 {
		rect(32, dy, 43, dy+5, dark)
		rect(34, dy-2, 45, dy+3, stone)
	}
	for i := range 4 {
		l, t := 6+i%2*12, 12+i/2*12
		rect(l, t, l+11, t+11, dark)
		rect(l+1, t+1, l+10, t+9, colorBrass)
		rect(l+4, t+1, l+6, t+9, dark)
	}
	if armed {
		for _, dy := range []int{-40, 40} {
			cx, cy := float32(x-17), float32(y+dy)
			vector.DrawFilledCircle(dst, cx, cy+4, 27, dark, true)
			vector.DrawFilledCircle(dst, cx, cy, 25, stone, true)
			vector.DrawFilledCircle(dst, cx, cy, 18, dark, true)
			for a := 0.; a < 6.28; a += math.Pi / 6 {
				vector.DrawFilledCircle(dst, cx+float32(math.Cos(a))*24, cy+float32(math.Sin(a))*24, 4, stone, true)
			}
			rect(-53, dy-5, -12, dy+6, colorBgDeep)
			rect(-52, dy-4, -13, dy-1, colorTextMuted)
		}
	} else {
		// Red tile roofs over two warehouses beside the landing.
		for _, dy := range []int{-33, 32} {
			rect(-20, dy-15, 30, dy+17, dark)
			rect(-18, dy-13, 28, dy+14, nrgba(123, 54, 39, 255))
			rect(-18, dy-13, 28, dy, nrgba(205, 105, 66, 255))
			for i := -17; i < 28; i += 5 {
				rect(i, dy-13, i+1, dy+14, nrgba(164, 75, 47, 255))
			}
			rect(-18, dy-1, 28, dy+1, nrgba(244, 152, 90, 255))
		}
	}
	drawPortFlag(dst, duelWater, image.Pt(x+17, y-5), flag)
}

func (gs *GameState) drawChannelOrders(dst *ebiten.Image, c rules.ChannelView) {
	d := gs.duel
	if d.fight.Done() || d.asking || d.now.Grapple.On {
		return
	}
	p := gs.towns.GetByID(gs.siege.Port)
	missing := max(0, fortPowder-p.Market().Stock(economy.GoodPowder))
	title := fmt.Sprintf("Coral Gate needs %d crates of powder. You have %s.", missing, gs.siegeTimeLeft())
	line := "Thorne is chasing you. Lead him away from the powder ship."
	switch {
	case c.Landed:
		line = "The merchant reached the quay. Run in or turn back west."
	case d.now.Step == 0 && c.Relief && gs.hold.Cargo.Amount(economy.GoodPowder) == fortPowder:
		line = "Each sloop carries six. Lure the English brig away or run past her."
	case !c.Relief:
		line = "Aim for the green circle at the quay. Sail west to break off."
	case c.Waiting:
		line = "The merchant is pinned down. Hit the brig to draw her off."
	case d.now.Foe.S <= 50:
		line = "The brig has lost way. The merchant can run the channel."
	case !c.Chasing:
		line = "Thorne is cutting off the merchant. Run past or draw his fire."
	}
	r := image.Rect(192, 10, 694, 76)
	if d.coversShip(r) {
		r = r.Add(image.Pt(0, 490))
	}
	drawCard(dst, r, 7, colorNoticeBg, colorBrass)
	drawTextFace(dst, title, r.Min.X+13, r.Min.Y+10, gfx.FaceHeading(), menuGold)
	drawTextFace(dst, line, r.Min.X+13, r.Min.Y+36, gfx.FaceMedium(), colorText)
}

func (d *duel) channelAdvice(c rules.ChannelView) string {
	switch {
	case d.now.Step == 0:
		return "Press A twice to turn northeast. Press Space to sail and again to fire chain."
	case d.now.You.Position.Y < -1.9 && d.now.You.Heading == 45 && c.Chasing && c.Relief && !c.Landed:
		return "The brig is following. Turn west to draw her off, or steer for the quay."
	case math.Abs(d.now.You.Position.Y) > 3.6 && !d.now.You.Ashore && !c.Landed:
		return "You are leaving the fight. Click the green circle to turn for the quay."
	case d.now.You.Ashore:
		return "Turn away from the headland and aim for the green circle."
	case d.now.Aim(rules.Port).Ready() || d.now.Aim(rules.Starboard).Ready():
		return "Your guns bear. Press Space to fire."
	case d.now.Foe.S > 50 && d.now.Range < 2.8:
		return "Stay outside the red ring or the brig will turn you back."
	case c.Landed:
		return "The merchant will unload when the voyage resumes. Sail west to retreat or east to dock."
	case d.trim() == rules.Furled:
		return "Press 1 for full sail. Click the water to set your course."
	}
	return "Click the water to steer. Reach the green circle to dock or sail west to retreat."
}
