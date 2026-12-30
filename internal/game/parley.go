package game

import (
	"fmt"
	"image"
	"strings"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Keep the same merchant to port and the flagship to starboard as on
// the cargo screen. The usual hail rows still own the terms and orders.
func (gs *GameState) drawParley(dst *ebiten.Image, panel image.Rectangle, n *npc.Npc) {
	t := float64(gs.order.age) / 60
	if gs.settings.ReducedMotion {
		t = 0
	}
	wx, wy := facingVector(gs.wind.Facing)
	look := world.DuelLook{Time: t, WindX: wx, WindY: wy, Breeze: float64(gs.wind.Strength) / 3, Reduced: gs.settings.ReducedMotion}
	sea := &gs.ships.scene
	sea.Sea(dst, t*3, 0, look, nil, 0, 0, 1)
	r, g, b, _ := n.GetColor().RGBA()
	flag := r>>8<<16 | g>>8<<8 | b>>8
	top := panel.Min.Y
	y := float64(top-60) * .5
	scale := min(4.5, y/30)
	left, right := n.Condition().Specs(), gs.flagship.Specs()
	sea.Hull(dst, world.DuelHull{Class: strings.ToLower(left.Name), Flag: flag, X: 246, Y: y, Heading: .35, Canvas: .3, Scale: scale}, look)
	sea.Hull(dst, world.DuelHull{Class: strings.ToLower(right.Name), Flag: 0x13798b, X: 1034, Y: y, Heading: -.35, Canvas: .3, Scale: scale}, look)
	tint := nrgba(4, 23, 29, 229)
	labels := []string{fmt.Sprintf("%s %s   ·   %d guns   ·   %s", n.GetFlag(), strings.ToLower(left.Name), hailGuns(n.Condition()), countHands(n.TraderHands())), fmt.Sprintf("Your %s   ·   %d guns   ·   %s", strings.ToLower(right.Name), hailGuns(gs.flagship), countHands(gs.company.readyHands()))}
	for i, s := range labels {
		x := 246 + 788*i
		v := n.Condition()
		if i == 1 {
			v = gs.flagship
		}
		drawCard(dst, image.Rect(x-196, top-70, x+196, top-8), 7, tint, colorBrassDim)
		drawTextCentered(dst, s, x, top-63, gfx.FaceHeading(), colorText)
		wear := fmt.Sprintf("Hull %d%%   ·   Sails %d%%   ·   Guns %d%%", v.H, v.S, v.G)
		drawTextCentered(dst, wear, x, top-36, gfx.FaceMedium(), menuGold)
	}
	reply := "“What business have you with us, Captain?”"
	switch n.Response() {
	case npc.NoDemand:
		if gs.yieldsShip(n) {
			reply = "“Spare my crew and we’ll give you the ship.”"
		} else if n.TraderHands() >= gs.demandStrength(n) {
			reply = "“You’ll have a fight on your hands if you try to take my cargo.”"
		} else {
			reply = "“I’ll part with some cargo, Captain. I’ll fight for my ship.”"
		}
	case npc.ShipRefused:
		reply = "“If you want my ship, come and take her!”"
	case npc.Refused:
		reply = "“You’ve had my answer. Keep clear of us!”"
	case npc.Yielded:
		reply = "“Take your share, Captain. Let us pass.”"
	case npc.Claimed, npc.SafePassage:
		reply = "“Fair winds, Captain.”"
	case npc.Robbed:
		reply = "“The pirates got here first.”"
	}
	lines := wrapTextPixels(reply, 350, gfx.FaceStory())
	h := 68 + 25*len(lines)
	cy := top / 2
	if h < top-12 {
		drawCard(dst, image.Rect(444, cy-h/2, 836, cy+h/2), 10, tint, colorBrass)
		drawTextCentered(dst, n.GetName(), 640, cy-h/2+6, menuHeadingSmall, menuGold)
		for i, line := range lines {
			drawTextCentered(dst, line, 640, cy-h/2+51+25*i, gfx.FaceStory(), colorText)
		}
	}
	fillRect(dst, image.Rect(0, top, 1280, 800), nrgba(4, 18, 24, 239))
	drawDivider(dst, 0, 1280, top, colorBrass)
	drawTextFace(dst, n.GetName()+" is bound for "+gs.hailData.Dest+".", panel.Min.X+overlayPadding, top+9, menuHeadingSmall, menuGold)
	drawTextRight(dst, fmt.Sprintf("You have %dg and %d free spaces.", gs.hold.Gold, gs.hold.Cargo.FreeSpace()), panel.Max.X-overlayPadding, top+19, gfx.FaceTitle(), colorText)
}
