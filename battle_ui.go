package main

import (
	"fmt"
	"image"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/window"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

func (gs *GameState) helmKeys() KeyMap {
	normal := sailingKeyMap()
	if !gs.fighting() {
		return normal
	}
	keys := KeyMap{
		{key: []string{"F"}, label: "Broadside", cat: KeyCatAction, exec: func(g *GameState) { g.volley(false) }},
		{key: []string{"R"}, label: "Rigging", cat: KeyCatAction, exec: func(g *GameState) { g.volley(true) }},
		{key: []string{"T"}, label: "Break off", cat: KeyCatAction, exec: func(g *GameState) { g.leaveBattle("Withdrew from battle") }},
	}
	for _, k := range normal {
		switch k.key[0] {
		case "A", "D", "W", "S", "Left", "Right", "1", "2", "3", "Space", "V", "G", "ctrl+q":
			keys = append(keys, k)
		}
	}
	return keys
}

func (gs *GameState) battleMotion() *world.Exchange {
	if !gs.fighting() {
		return nil
	}
	ship := gs.quarry()
	if ship == nil {
		return nil
	}
	b := gs.pursuit.Battle
	fraction := float64(gs.tickProgress) / float64(max(1, gs.sailingCfg.TickMS*ebiten.TPS()))
	impact := func(d danger) world.Impact {
		if d.Splash > 0 && !gs.settings.ReducedMotion {
			return world.Impact{At: d.At, Splash: (float64(volleyTicks-d.Splash) + fraction) / volleyTicks}
		}
		if d.Ticks == 0 {
			return world.Impact{}
		}
		phase := (float64(warningTicks-d.Ticks) + fraction) / warningTicks
		if gs.settings.ReducedMotion {
			phase = .5
		}
		return world.Impact{From: d.From, At: d.At, Ally: d.Ally, Phase: max(.01, phase)}
	}
	e := &world.Exchange{Target: gs.pursuit.ID, Bearing: gs.bearing(), Ready: gs.opening(ship) == "", Torn: b.Torn, Escort: gs.escortInRange(), Enemy: impact(b.Enemy), Shore: impact(b.Shore)}
	if b.Volley > 0 && !gs.settings.ReducedMotion {
		e.Volley = (float64(volleyTicks-b.Volley) + fraction) / volleyTicks
	}
	if f := gs.nearFort(ship); f.port != nil {
		e.Fort = f.port.GetPos()
		e.Side = f.side
		e.FortRadius = fortRange
	}
	return e
}

func (gs *GameState) drawBattle(dst *ebiten.Image) {
	ship := gs.quarry()
	if ship == nil {
		return
	}
	b := gs.pursuit.Battle
	r := image.Rect(22, actionBarRect.Min.Y-109, viewportRect.Max.X-22, actionBarRect.Min.Y-14)
	_, cy := gs.world.LastCamera()
	if (float64(max(ship.GetPos().Y, gs.player.GetPos().Y))+.5)*float64(window.CellSize)-cy > float64(r.Min.Y-40) {
		r = r.Add(image.Pt(0, 72-r.Min.Y))
	}
	drawDropShadow(dst, r, 8)
	fillRoundedRect(dst, r, 9, nrgba(7, 23, 30, 242))
	strokeRoundedRect(dst, r, 9, 1.5, colorBrass)
	left, y := r.Min.X+18, r.Min.Y+9
	mid, right := left+318, left+644
	skullIcon.draw(dst, left, y, 32)
	drawTextFace(dst, truncateText(ship.GetName(), 254, menuLabel), left+42, y, menuLabel, menuGold)
	intent := "Circling"
	if b.Resolve <= 3 {
		intent = "Fleeing"
	}
	if b.Rigging > 0 {
		intent = "Torn sails"
	}
	drawTextFace(dst, fmt.Sprintf("%s  ·  Resolve %d/%d  ·  %.1f tiles", intent, b.Resolve, fullResolve, gs.rangeTo(ship)), left, y+38, gfx.FaceMedium(), colorText)
	drawProgressBar(dst, image.Rect(left, y+66, left+284, y+74), float64(b.Resolve)/fullResolve, colorWarn)
	advice, ink := gs.opening(ship), colorWarn
	if advice == "" {
		advice, ink = "Ready · F or R", colorGood
	}
	drawTextFace(dst, advice, mid, y, menuLabel, ink)
	wind := "Hold F or R · Turn until arcs glow"
	if _, weather := gs.battleAngle(ship); weather {
		wind = "Weather gauge · Faster recovery"
	}
	if b.Volley > 0 {
		wind = "Broadside away"
		if b.Torn {
			wind = "Rigging volley away"
		}
	}
	drawTextFace(dst, wind, mid, y+38, gfx.FaceMedium(), colorText)
	drawProgressBar(dst, image.Rect(mid, y+66, mid+284, y+74), 1-float64(b.Reload)/reloadTicks, colorGood)
	f := gs.nearFort(ship)
	tint := colorBrassBright
	if f.active() {
		if f.side > 0 {
			tint = colorGood
		} else {
			tint = colorDanger
		}
	}
	drawTextFace(dst, truncateText(f.label(), 310, menuLabel), right, y, menuLabel, tint)
	hint := "Stay within 5 tiles"
	if b.Enemy.Ticks > 0 || b.Shore.Ticks > 0 && !b.Shore.Ally {
		hint = "Evade the red water!"
	}
	drawTextFace(dst, hint, right, y+38, gfx.FaceHeading(), colorText)
	drawTextRight(dst, fmt.Sprintf("%.0fs", float64(battleLimit-b.Age)*gs.sailingCfg.TickDuration().Seconds()), r.Max.X-18, y+39, gfx.FaceMedium(), colorWarn)
	drawProgressBar(dst, image.Rect(right, y+66, r.Max.X-18, y+74), 1-float64(b.Age)/battleLimit, colorBrass)
}
