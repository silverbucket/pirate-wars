package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Starting discharges for the sloop and her rival. A full practice
// magazine is one crate. No cargo moves in practice.
var practiceAmmo = [...][2]int{{ship.RoundsPerCrate, ship.RoundsPerCrate}, {5, 5}, {0, 5}}

func (d *duel) emptyAdvice() string {
	v := d.now
	switch {
	case v.You.S == 0 && v.You.Kits > 0:
		if d.duty() == rules.MendSails {
			return "Your crew is rigging a jury sail. Be ready to turn away."
		}
		return "Your guns are empty. Press 9 to mend the sails."
	case v.Clear > 0:
		return "Keep clear for another " + counted(int(math.Ceil(v.ClearIn)), "second") + " to escape."
	case v.You.S == 0:
		return "You're adrift without ammunition. Board if you can or press Y to surrender."
	case v.You.Led && v.You.Crew >= v.You.Hull.BoardHands():
		return "You're out of ammunition. Press B to board or sail clear."
	default:
		return "You're out of ammunition. Sail clear or press Y to surrender."
	}
}

// Show one common stock above the ship's condition. Each ball along
// the foot is a working gun in the next volley, from either side.
func (d *duel) drawAmmo(dst *ebiten.Image) {
	you := d.now.You
	n, guns := you.Ammo.Rounds, you.WorkingGuns()
	bg, ink := nrgba(7, 23, 30, 238), color.Color(menuGold)
	line := "No working guns"
	switch {
	case n == 0:
		bg, ink, line = nrgba(65, 20, 17, 246), colorDanger, "Out of ammunition"
	case guns == 0:
	case n <= guns:
		bg, ink = nrgba(88, 39, 13, 246), colorWarn
		line = fmt.Sprintf("Last volley · %d of %d guns", n, guns)
	default:
		line = counted(n/guns, "broadside")
		if n%guns != 0 {
			line += " + " + counted(n%guns, "round")
		}
		if n <= 2*guns {
			bg, ink = nrgba(74, 44, 13, 246), colorWarn
		}
	}
	r := image.Rect(12, 554, 212, 626)
	fillRoundedRect(dst, r, 8, bg)
	strokeRoundedRect(dst, r, 8, 1.5, ink)
	drawTextFace(dst, counted(n, "round"), 26, 561, gfx.FaceTitle(), ink)
	drawTextFace(dst, line, 26, 584, gfx.FaceMedium(), colorText)
	for i := range guns {
		x := float32(32 + 14*i)
		if i < n {
			vector.DrawFilledCircle(dst, x, 611, 5, ink, true)
		} else {
			vector.StrokeCircle(dst, x, 611, 4.5, 1.5, colorTextMuted, true)
		}
	}
}
