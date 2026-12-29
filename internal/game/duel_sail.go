package game

import (
	"fmt"
	"image"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

// The tactical chart has no geographic scale. For a common log reading,
// take one length as a hundredth of a nautical mile, in battle time.
func battleSpeed(lengthsPerSecond float64) string {
	knots := lengthsPerSecond * 3600 / 100
	if knots > 0 && knots < .1 {
		return "<0.1 kn"
	}
	return fmt.Sprintf("%.1f kn", knots)
}

// Compare the visible ship's actual pace with our best pace on her course.
// The gap alone can mislead while either captain is turning.
func (d *duel) chaseAdvice() string {
	v := d.now
	ahead := rules.Bearing(v.You.Position, v.Foe.Position)
	if v.Hidden > 0 || v.Range <= rules.RakeRange || d.gaining() <= .005 ||
		math.Abs(rules.Turn(v.You.Heading, ahead)) >= 60 || math.Abs(rules.Turn(v.Foe.Heading, ahead)) >= 60 {
		return ""
	}
	v.You.At = v.You.Hull.Stations(rules.PressSail, v.You.Crew)
	if v.TargetSpeed(v.Foe.Heading, rules.Full) <= v.Foe.Speed+.003 {
		return "You can't gain on her course. Cut across her next turn or let her go."
	}
	if d.duty() != rules.PressSail && v.You.CanPressSail() {
		return "She's pulling away. Press C to put the gunners on the sails and give chase."
	}
	return ""
}

func (d *duel) courseTrack(steps int) ([]rules.Vec, rules.Hazard) {
	v := d.now
	v.You.Duty = d.duty()
	return v.Track(d.heading(), d.trim(), steps)
}

func (d *duel) pressSail() {
	switch {
	case d.fight.Done() || d.asking || d.now.Grapple.On:
	case d.duty() == rules.PressSail:
		d.assign(rules.SailFirst)
		d.refuse("The crew are returning to their stations.")
	case d.now.You.S == 0:
		d.refuse("You've lost all your sails.")
	case !d.now.You.CanPressSail():
		d.refuse("You need more hands to set extra sail.")
	default:
		d.setTrim(rules.Full)
		d.assign(rules.PressSail)
	}
}

// Show the speed after the crew arrive, even while the order is paused.
func (d *duel) steadySpeed(trim rules.Trim, duty rules.Duty) float64 {
	v := d.now
	if duty == rules.PressSail && trim != rules.Full {
		duty = rules.SailFirst
	}
	v.You.At = v.You.Hull.Stations(duty, v.You.Crew)
	return v.TargetSpeed(d.heading(), trim)
}

func (d *duel) sailStatus() string {
	v := d.now
	switch {
	case d.fight.Done() || v.Grapple.On:
		return ""
	case v.You.Stuck > 0:
		return "Aground"
	case v.You.S == 0:
		return "Dismasted"
	case d.trim() == rules.Furled:
		if v.You.Speed < rules.FurledHelmSpeed {
			return "No steerage"
		}
		return "Coasting"
	}
	return "Target " + battleSpeed(d.steadySpeed(d.trim(), d.duty()))
}

// Leave room for both ships, the shot guide and the surrender button.
func (d *duel) sailGuideRect() image.Rectangle {
	var shots image.Rectangle
	if !d.now.You.Ammo.Empty() {
		shots = d.shotGuideRect()
	}
	for _, corner := range [...]image.Point{{650, 80}, {766, 96}, {740, 304}, {230, 350}} {
		r := image.Rect(0, 0, 480, 148).Add(corner)
		if !r.Overlaps(shots) && !d.coversShip(r) {
			return r
		}
	}
	return image.Rectangle{}
}

// Compare trims on the ordered course while paused, before committing the turn.
func (d *duel) drawSailGuide(dst *ebiten.Image) {
	r := d.sailGuideRect()
	if d.now.You.S == 0 || r.Empty() {
		return
	}
	fillRoundedRect(dst, r, 8, nrgba(7, 23, 30, 232))
	x, y := r.Min.X+14, r.Min.Y+12
	drawTextFace(dst, fmt.Sprintf("Speed once steady on %03.0f°", d.heading()), x, y, gfx.FaceHeading(), menuGold)
	for i, row := range [...]struct {
		trim       rules.Trim
		name, hint string
	}{
		{rules.Full, "Full", "Chase her or break away."},
		{rules.Half, "Half", "Turn tighter but slower. Match her speed."},
		{rules.Furled, "Furl", "Let her pass. You lose steering as you slow."},
	} {
		cy := y + 37 + i*28
		if row.trim == d.trim() {
			fillRoundedRect(dst, image.Rect(x-5, cy-13, r.Max.X-9, cy+13), 4, nrgba(22, 97, 81, 200))
		}
		drawMenuKey(dst, fmt.Sprint(i+1), x, cy, true)
		drawTextFace(dst, row.name, x+30, cy-8, gfx.FaceHeading(), menuGold)
		drawTextRight(dst, battleSpeed(d.steadySpeed(row.trim, d.duty())), x+131, cy-8, gfx.FaceHeading(), colorText)
		drawTextFace(dst, row.hint, x+147, cy-8, gfx.FaceMedium(), colorText)
	}
	foot := "The gold dots show where your orders will take you."
	if d.duty() == rules.PressSail {
		foot = "All hands work the sails. Press C to call them back."
	} else if d.now.You.CanPressSail() {
		foot = "Press C for extra speed. The guns fall silent until you recall the crew."
	}
	if d.now.Wind.OffWind(d.heading()) <= d.now.You.Hull.NoGo() {
		foot = "You're aiming into the wind. Turn the ring out of the red."
	}
	drawTextFace(dst, foot, x, y+114, gfx.FaceMedium(), colorTextMuted)
}
