package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	rules "pirate-wars/cmd/battle"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/ship"
	"pirate-wars/cmd/window"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// shipsView is the close view of your own ship and one you took. Nothing in
// it is saved. Every order takes effect as it is given.
type shipsView struct {
	id       string // The ship shown beside yours.
	boarding string // Taken in the fight on screen, to show once it closes.
	back     int
	scene    world.DuelScene
	clock    float64
	boats    []longboat
	said     string // Why the last key did nothing.
}

// longboat carries one hand across. The hand already counts where they're going.
type longboat struct {
	toHer bool
	at    float64 // From -1 for a boat still waiting its turn to 1 landed.
}

const (
	rowTime    = 70. // Updates a crossing takes.
	boatGap    = .22 // Between two boats, as a share of the crossing.
	shipsWater = 470
	handsInRow = 25
)

var (
	shipsChipRect = image.Rect(16, 12, 230, 42)
	yourCard      = image.Rect(24, 480, 628, 664)
	herCard       = image.Rect(652, 480, 1256, 664)
	yourMoor      = image.Pt(470, 250)
	herMoor       = image.Pt(810, 250)
)

func (gs *GameState) openFirstShip() {
	if len(gs.prizes) == 0 {
		gs.setNotice("You have one ship. Beat another and take her.")
		return
	}
	for _, p := range gs.prizes {
		if gs.alongside(p) {
			gs.openShips(p)
			return
		}
	}
	gs.openShips(gs.prizes[0])
}

func (gs *GameState) openShips(p *prizeShip) {
	if ViewType != world.ViewTypeShips {
		gs.ships.back = world.ViewTypeMainMap
		if gs.dockTown != nil {
			gs.ships.back = world.ViewTypeDock
		}
	}
	gs.ships.id, gs.ships.said, gs.ships.boats, gs.armed = p.ID, "", nil, ""
	gs.slowDown()
	ViewType = world.ViewTypeShips
}

func (gs *GameState) closeShips() {
	gs.armed = ""
	gs.ships.id, gs.ships.boats = "", nil
	ViewType = gs.ships.back
	if ViewType == world.ViewTypeMainMap {
		ViewType = gs.seaView()
	}
}

// shownShip is the ship beside yours. It only runs out when you part with
// your last one.
func (gs *GameState) shownShip() *prizeShip {
	if p := gs.prizeByID(gs.ships.id); p != nil {
		return p
	}
	if len(gs.prizes) > 0 {
		return gs.prizes[0]
	}
	return nil
}

func (gs *GameState) nextShip() {
	if p := gs.shownShip(); p != nil {
		i := slices.Index(gs.prizes, p)
		gs.openShips(gs.prizes[(i+1)%len(gs.prizes)])
	}
}

// shipOrder runs an order on the ship shown, or says why it can't.
func shipOrder(reason func(*GameState, *prizeShip) string, do func(*GameState, *prizeShip)) func(*GameState) {
	return func(gs *GameState) {
		p := gs.shownShip()
		if p == nil {
			return
		}
		if gs.ships.said = reason(gs, p); gs.ships.said != "" {
			return
		}
		do(gs, p)
	}
}

func rowHands(n int) func(*GameState) {
	return shipOrder(func(gs *GameState, p *prizeShip) string { return gs.moveHandsReason(p, n) }, func(gs *GameState, p *prizeShip) {
		if !gs.moveHands(p, n) || gs.settings.ReducedMotion {
			return
		}
		at := 0.
		for _, b := range gs.ships.boats {
			at = min(at, b.at-boatGap)
		}
		gs.ships.boats = append(gs.ships.boats, longboat{toHer: n > 0, at: at})
	})
}

func shipsKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"Right", "D"}, label: "Send one over", exec: rowHands(1)},
		{key: []string{"Left", "A"}, label: "Bring one back", exec: rowHands(-1)},
		{key: []string{"P"}, label: "Nearest port", exec: shipOrder((*GameState).sendReason, (*GameState).sendToPort)},
		{key: []string{"W"}, label: "Sail with me", exec: shipOrder((*GameState).followReason, (*GameState).keepCompany)},
		{key: []string{"R"}, label: "Repair", exec: shipOrder((*GameState).mendReason, (*GameState).mendPrize)},
		{key: []string{"G"}, label: "Take goods", exec: shipOrder((*GameState).takeGoodsReason, (*GameState).takeGoods)},
		{key: []string{"H"}, label: "Give goods", exec: shipOrder((*GameState).giveGoodsReason, (*GameState).giveGoods)},
		{key: []string{"C"}, label: "Take command", exec: shipOrder((*GameState).commandReason, (*GameState).takeCommand)},
		{key: []string{"X"}, label: "Part", exec: shipOrder((*GameState).leavePrizeReason, (*GameState).confirmPart)},
		{key: []string{"Tab", "Down", "Up", "N"}, label: "Next ship", exec: (*GameState).nextShip},
		{key: []string{"Enter", "Escape"}, label: "Cast off", exec: (*GameState).closeShips},
		quitItem(),
	}
}

func (gs *GameState) confirmPart(p *prizeShip) {
	if gs.armed != "part "+p.ID {
		gs.armed = "part " + p.ID
		return
	}
	gs.armed = ""
	gs.partWith(p)
	if len(gs.prizes) == 0 {
		gs.closeShips()
		return
	}
	gs.openShips(gs.shownShip())
}

// shipsButtons keep one place each. A button that can't be used says why.
func (gs *GameState) shipsButtons() []button {
	p := gs.shownShip()
	if p == nil {
		return nil
	}
	inPort := gs.adjacentDockTown() != nil
	small := func(i int) image.Rectangle { return image.Rect(24+i*154, 726, 170+i*154, 760) }
	type face struct {
		rect   image.Rectangle
		label  string
		reason string
		style  buttonStyle
	}
	on := func(o prizeOrder) buttonStyle {
		if p.Order == o {
			return btnSuccess
		}
		return btnDefault
	}
	port, portStyle := "Nearest port (P)", on(toPort)
	if inPort {
		port, portStyle = "Stay here (P)", on(berthed)
	}
	mend := "Repair (R)"
	if cost := p.yardCost(); cost > 0 && inPort {
		mend = fmt.Sprintf("Repair %dg (R)", cost)
	}
	part, partStyle := "Leave her (X)", btnDefault
	if inPort {
		part = fmt.Sprintf("Sell for %dg (X)", p.salePrice())
	}
	if gs.armed == "part "+p.ID {
		part, partStyle = "Press X again (X)", btnDanger
	}
	done := "Cast off (Enter)"
	if inPort || !gs.alongside(p) {
		done = "Done (Enter)"
	}
	next := ""
	if len(gs.prizes) < 2 {
		next = "You have no other ship."
	}
	faces := map[string]face{
		"Send one over":  {image.Rect(yourCard.Max.X-184, yourCard.Min.Y+8, yourCard.Max.X-12, yourCard.Min.Y+38), "Send one over (→)", gs.moveHandsReason(p, 1), btnDefault},
		"Bring one back": {image.Rect(herCard.Max.X-184, herCard.Min.Y+8, herCard.Max.X-12, herCard.Min.Y+38), "Bring one back (←)", gs.moveHandsReason(p, -1), btnDefault},
		"Nearest port":   {small(0), port, gs.sendReason(p), portStyle},
		"Sail with me":   {small(1), "Sail with me (W)", gs.followReason(p), on(withYou)},
		"Repair":         {small(2), mend, gs.mendReason(p), btnDefault},
		"Take goods":     {small(3), "Take goods (G)", gs.takeGoodsReason(p), btnDefault},
		"Give goods":     {small(4), "Give goods (H)", gs.giveGoodsReason(p), btnDefault},
		"Take command":   {small(5), "Command her (C)", gs.commandReason(p), btnDefault},
		"Part":           {small(6), part, gs.leavePrizeReason(p), partStyle},
		"Next ship":      {small(7), "Next ship (N)", next, btnGhost},
		"Cast off":       {image.Rect(1054, 12, 1256, 50), done, "", btnPrimary},
	}
	var out []button
	for _, item := range shipsKeyMap() {
		f, ok := faces[item.label]
		if !ok {
			continue
		}
		// A held-back order still answers a click with the reason.
		b := button{rect: f.rect, label: f.label, enabled: f.reason == "", disabledReason: f.reason, style: f.style, action: func() { item.exec(gs) }}
		out = append(out, b)
	}
	return out
}

func (gs *GameState) tickShips() {
	v := &gs.ships
	if ViewType != world.ViewTypeShips {
		return
	}
	if !gs.settings.ReducedMotion {
		v.clock += 1. / 60
	}
	for i := range v.boats {
		v.boats[i].at += 1 / rowTime
	}
	v.boats = slices.DeleteFunc(v.boats, func(b longboat) bool { return b.at >= 1 })
}

func (gs *GameState) passageSpan(p *prizeShip) string {
	return "about " + strings.TrimPrefix(economy.Span(gs.passageDays(p)*economy.TicksPerDay), "about ")
}

// afloat is how many hands are still in the boats, and so on neither deck.
func (v *shipsView) afloat(toHer bool) (n int) {
	for _, b := range v.boats {
		if b.toHer == toHer {
			n++
		}
	}
	return n
}

func (gs *GameState) drawShips(dst *ebiten.Image) {
	p, v := gs.shownShip(), &gs.ships
	if p == nil {
		return
	}
	dst.Fill(menuInk)
	wx, wy := facingVector(gs.wind.Facing)
	look := world.DuelLook{Time: v.clock, WindX: wx, WindY: wy, Breeze: float64(gs.wind.Strength) / 3, Reduced: gs.settings.ReducedMotion}
	water := dst.SubImage(image.Rect(0, 0, window.Window.Width, shipsWater)).(*ebiten.Image)
	v.scene.Sea(water, v.clock*3, 0, look, nil, 0, 0, 1)

	near := gs.alongside(p)
	class := func(s ship.Ship) string { return strings.ToLower(s.Specs().Name) }
	v.scene.Hull(water, world.DuelHull{Class: class(gs.flagship), Flag: 0x13798b, X: float64(yourMoor.X), Y: float64(yourMoor.Y), Canvas: 0, Scale: 4.6}, look)
	if near {
		canvas := 0.
		if p.Order == toPort {
			canvas = .4
		}
		v.scene.Hull(water, world.DuelHull{Class: class(p.Vessel), Flag: 0x13798b, X: float64(herMoor.X), Y: float64(herMoor.Y), Canvas: canvas, Scale: 4.6}, look)
		for _, b := range v.boats {
			drawLongboat(water, b)
		}
	} else {
		drawTextCentered(water, gs.alongsideReason(p), 900, herMoor.Y, gfx.FaceTitle(), colorText)
	}
	fillRect(dst, image.Rect(0, 0, window.Window.Width, 62), nrgba(5, 19, 21, 190))
	drawTextFace(dst, "Your ships", 24, 12, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, fmt.Sprintf("%s   ·   %d gold", gs.shipsSummary(), gs.hold.Gold), 190, 21, gfx.FaceMedium(), colorText)

	c := &gs.company
	yours := gs.flagName
	if yours == "" {
		yours = "Your ship"
	}
	gs.drawShipCard(dst, yourCard, shipCard{name: yours, vessel: gs.flagship, hands: c.aboardHands() - v.afloat(false), fit: c.readyHands(),
		watch: c.fullWatch(), berths: c.berths(), goods: gs.hold.Cargo.Total(), hold: gs.hold.Cargo.Capacity(), speed: gs.ownPace(), guns: gs.firstReload()})
	bill := ""
	if p.Bill > 0 {
		bill = fmt.Sprintf("The yard is owed %d gold", p.Bill)
	}
	gs.drawShipCard(dst, herCard, shipCard{name: p.Name, vessel: p.Vessel, hands: p.Hands - v.afloat(true), fit: p.Hands,
		watch: p.watch(), berths: p.berths(), goods: p.goods(), hold: p.hold(), speed: p.share(), guns: bill})

	line, ink := gs.shipsLine(p), color.Color(menuGold)
	if v.said != "" {
		line, ink = v.said, colorWarn
	}
	for _, b := range gs.buttons {
		if b.hovered && b.disabledReason != "" {
			line, ink = b.disabledReason, colorWarn
		}
	}
	drawTextCentered(dst, line, window.Window.Width/2, 684, gfx.FaceHeading(), ink)
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}

// ownPace is your share of a whole and fully crewed ship's speed.
func (gs *GameState) ownPace() float64 {
	c := &gs.company
	return c.sailFactor(c.readyHands()) * float64(100-gs.flagship.Slowed()) / 100
}

func (gs *GameState) firstReload() string {
	hull, c := battleHulls[gs.flagship.Hull], &gs.company
	at := hull.Stations(rules.SailFirst, c.readyHands())
	if at[rules.Guns] == 0 {
		return "Nobody to load the guns"
	}
	you := rules.ShipView{Hull: hull, At: at}
	return fmt.Sprintf("Guns reload in %.0f seconds", you.LoadSeconds(rules.Round)/c.drill(c.holder(gunner)))
}

// shipsLine says what her orders come to.
func (gs *GameState) shipsLine(p *prizeShip) string {
	switch p.Order {
	case toPort:
		line := fmt.Sprintf("She makes for %s and should be there in %s.", gs.towns.GetByID(p.Port).GetName(), gs.passageSpan(p))
		if cost := p.yardCost(); cost > 0 {
			line += fmt.Sprintf(" The yard there mends her for %d gold. Meet her there.", cost)
		} else {
			line += " Meet her there."
		}
		return line
	case berthed:
		line := "She waits at the quay in " + gs.towns.GetByID(p.Port).GetName() + "."
		if p.Bill > 0 {
			line += fmt.Sprintf(" She is mended. Pay the yard %d gold to take her out.", p.Bill)
		}
		return line
	}
	own := gs.flagship.BaseSpeed(gs.sailingCfg.HullSpeed, gs.economyCfg.SailUpgradeHullBonus) * gs.company.sailFactor(gs.company.readyHands())
	if s := gs.slowestInCompany(own); s != nil {
		return fmt.Sprintf("Your ships sail together at the pace of the slowest, the %s: %d%% slower than you could.", s.Name, int(math.Round(100*(1-gs.prizeSpeed(s)/own))))
	}
	return "She sails in your wake and keeps up with you."
}

func (gs *GameState) shipsSummary() string {
	count := [3]int{}
	for _, p := range gs.prizes {
		count[p.Order]++
	}
	var parts []string
	for i, words := range [...]string{"with you", "bound for port", "in port"} {
		if n := count[i]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, words))
		}
	}
	if len(parts) == 0 {
		return "Only your own"
	}
	return strings.Join(parts, ", ")
}

type shipCard struct {
	name                                   string
	vessel                                 ship.Ship
	hands, fit, watch, berths, goods, hold int
	speed                                  float64
	guns                                   string
}

func (gs *GameState) drawShipCard(dst *ebiten.Image, r image.Rectangle, c shipCard) {
	fillRect(dst, r, nrgba(7, 23, 30, 255))
	strokeRect(dst, r, colorBrassDim)
	x, y := r.Min.X+14, r.Min.Y+10
	drawTextFace(dst, c.name, x, y, gfx.FaceTitle(), menuGold)
	specs := c.vessel.Specs()
	drawTextFace(dst, fmt.Sprintf("%s, %d guns", specs.Name, specs.Guns), x+gfx.TextWidthFace(c.name, gfx.FaceTitle())+14, y+8, gfx.FaceMedium(), colorTextMuted)
	for i, m := range []struct {
		name string
		left int
	}{{"Hull", c.vessel.H}, {"Sails", c.vessel.S}, {"Guns", c.vessel.G}} {
		mx := x + i*130
		drawTextFace(dst, m.name, mx, y+36, gfx.FaceSmall(), colorTextMuted)
		ink := color.Color(colorGood)
		if m.left < 60 {
			ink = colorWarn
		}
		drawProgressBar(dst, image.Rect(mx+42, y+40, mx+116, y+50), float64(m.left)/100, ink)
	}
	drawTextFace(dst, fmt.Sprintf("%d of %d goods aboard", c.goods, c.hold), x+400, y+36, gfx.FaceSmall(), colorTextMuted)

	// A place for every hand she needs to sail, then whoever is over.
	size := (r.Dx() - 28) / handsInRow
	for i := range max(c.watch, c.hands) {
		cell := image.Rect(x+i%handsInRow*size, y+62+i/handsInRow*34, x+i%handsInRow*size+size-2, y+94+i/handsInRow*34)
		shirt := nrgba(143, 208, 238, 255)
		if i >= c.watch {
			shirt = nrgba(255, 154, 107, 255)
		}
		if i >= c.fit {
			shirt = nrgba(150, 150, 150, 255)
		}
		drawSailor(dst, cell, shirt, i < c.hands)
	}
	speed, ink := fmt.Sprintf("%d of %d hands to sail her: %.0f%% of full speed", min(c.fit, c.watch), c.watch, 100*c.speed), color.Color(colorText)
	if c.fit < c.watch {
		ink = colorWarn
	}
	if c.hands == 0 {
		speed = fmt.Sprintf("Nobody aboard. She needs %d hands to sail at full speed", c.watch)
	}
	drawTextFace(dst, speed, x, r.Max.Y-25, gfx.FaceMedium(), ink)
	drawTextRight(dst, c.guns, r.Max.X-14, r.Max.Y-25, gfx.FaceMedium(), colorText)
}

func drawSailor(dst *ebiten.Image, cell image.Rectangle, shirt color.Color, aboard bool) {
	if !aboard {
		strokeRoundedRect(dst, cell.Inset(2), 5, 1, colorBrassDim)
		return
	}
	cx, top := float32(cell.Min.X+cell.Max.X)/2, float32(cell.Min.Y)
	fillRoundedRect(dst, image.Rect(int(cx)-7, cell.Min.Y+15, int(cx)+7, cell.Max.Y-2), 5, shirt)
	vector.DrawFilledCircle(dst, cx, top+10, 6, nrgba(196, 138, 92, 255), true)
	fillRoundedRect(dst, image.Rect(int(cx)-6, cell.Min.Y+3, int(cx)+6, cell.Min.Y+9), 3, nrgba(194, 47, 42, 255))
}

// drawLongboat rows one hand between the hulls.
func drawLongboat(dst *ebiten.Image, b longboat) {
	if b.at < 0 {
		return
	}
	from, to, way := yourMoor, herMoor, float32(1)
	if !b.toHer {
		from, to, way = herMoor, yourMoor, -1
	}
	const clear = 62 // Leave from the ship's side, not her deck.
	x := float32(from.X) + way*clear + (float32(to.X-from.X)-2*way*clear)*float32(b.at)
	y := float32(from.Y) + 26 + 3*float32(math.Sin(b.at*18))
	stroke := float32(math.Sin(b.at*40)) * 5
	vector.StrokeLine(dst, x-way*34, y, x-way*14, y, 5, nrgba(220, 245, 250, 90), true)
	for _, side := range []float32{-1, 1} {
		vector.StrokeLine(dst, x, y+side*4, x+stroke*way, y+side*17, 2, nrgba(222, 190, 140, 255), true)
	}
	fillRoundedRect(dst, image.Rect(int(x)-16, int(y)-7, int(x)+16, int(y)+7), 7, nrgba(74, 38, 20, 255))
	fillRoundedRect(dst, image.Rect(int(x)-13, int(y)-5, int(x)+13, int(y)+5), 5, nrgba(150, 90, 48, 255))
	vector.DrawFilledCircle(dst, x, y, 5, nrgba(194, 47, 42, 255), true)
}

// prizeAvatar shows a ship of yours on the chart in her own hull.
type prizeAvatar struct {
	entities.Avatar
	vessel ship.Ship
}

func (a *prizeAvatar) Condition() ship.Ship { return a.vessel }
func (a *prizeAvatar) OwnedByPlayer() bool  { return true }

// ownAvatar shows the hull you command, so a bigger ship looks like one.
func (gs *GameState) ownAvatar() entities.AvatarReadOnly {
	return &prizeAvatar{Avatar: *gs.player, vessel: gs.flagship}
}

func (gs *GameState) appendPrizes(list []entities.AvatarReadOnly) []entities.AvatarReadOnly {
	for _, p := range gs.prizes {
		if !p.atSea() || p.Order == withYou && gs.months.remaining > 0 {
			continue
		}
		a := &prizeAvatar{Avatar: entities.CreateAvatarWithID(p.ID, p.Position, common.ShipWhite, colorBrass), vessel: p.Vessel}
		a.SetHeading(p.Heading)
		if p.Order == withYou {
			a.SetSail(gs.player.GetSail())
		} else if gs.world.GetPositionType(p.Position) == common.TerrainTypeShallowWater {
			a.SetSail(sailing.SailHalf)
		}
		list = append(list, a)
	}
	return list
}

// drawPrizeMarks puts each ship that isn't with you on the chart.
func (gs *GameState) drawPrizeMarks(screen *ebiten.Image, project func(common.Coordinates) image.Point) {
	for _, p := range gs.prizes {
		at, label := p.Position, p.Name
		switch p.Order {
		case withYou:
			continue
		case berthed:
			at = gs.towns.GetByID(p.Port).GetPos()
		default:
			goal := project(gs.towns.GetByID(p.Port).GetPos())
			pt := project(at)
			vector.StrokeLine(screen, float32(pt.X), float32(pt.Y), float32(goal.X), float32(goal.Y), 1.5, nrgba(255, 215, 132, 130), true)
			label += " · " + gs.passageSpan(p)
		}
		pt := project(at)
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 6, colorBgDeep, true)
		vector.StrokeCircle(screen, float32(pt.X), float32(pt.Y), 5, 2, menuGold, true)
		drawTextFace(screen, label, pt.X+9, pt.Y+4, gfx.FaceMedium(), menuGold)
	}
}

// drawShipsChip opens the close view from the helm.
func (gs *GameState) drawShipsChip(screen *ebiten.Image) {
	if len(gs.prizes) == 0 {
		return
	}
	drawCard(screen, shipsChipRect, 6, nrgba(9, 43, 44, 225), colorBrassDim)
	drawTextFace(screen, fmt.Sprintf("Your ships · %d", len(gs.prizes)+1), shipsChipRect.Min.X+12, shipsChipRect.Min.Y+6, gfx.FaceMedium(), colorText)
	drawKeycap(screen, "Y", shipsChipRect.Max.X-32, shipsChipRect.Min.Y+4, true)
}
