package main

import (
	"image"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/window"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

var splashTitle = menuFont(146)

func titleKeyMap() KeyMap {
	seasoned := func(gs *GameState) bool { return !gs.firstCareer() } // One way in, until a career has begun.
	quit := quitItem()
	quit.hint = "Close the game. It asks you first."
	return KeyMap{
		{key: []string{"Enter"}, label: "Begin a career", hint: "Create a captain and start a new voyage. Any captains you have saved are kept.", exec: (*GameState).beginCareer},
		{key: []string{"F"}, label: "The first quay", hint: "Replay the guided opening. You start in a quiet port with a ready-made captain, and new pages and controls appear as you need them.", barEnabled: seasoned, exec: func(gs *GameState) { gs.beginGuide(); gs.careerBegun() }},
		{key: []string{"Space"}, label: "Quick voyage", hint: "Skip the captain screen. You start beside a port with a ready-made captain, and every page and control is there from the start.", barEnabled: seasoned, exec: func(gs *GameState) { gs.notice = notice{}; ViewType = world.ViewTypeMainMap }},
		{key: []string{"B"}, label: "Practice duel", hint: "Try a sea battle against a ship you choose. Nothing in it is saved.", exec: (*GameState).beginDuel},
		{key: []string{"Y"}, label: "A year ashore", hint: "Watch how port markets change over twelve months. This is only a preview, so your saved captains are safe.", exec: (*GameState).previewYear},
		{key: []string{"R"}, label: "Captains", hint: "See all your saved captains. Load, copy to a file or delete a career.", exec: (*GameState).openCareers},
		{key: []string{"F1", "?"}, label: "Controls", hint: "See which keys do what, or reduce screen motion.", exec: (*GameState).openHelp},
		quit,
	}
}

// titleKeys puts Continue first once there is a career to go back to.
func (gs *GameState) titleKeys() KeyMap {
	if gs.yearPreview != nil {
		return KeyMap{{key: []string{"Escape", "Enter"}, label: "Title", exec: func(g *GameState) { g.yearPreview = nil }}}
	}
	km := titleKeyMap()
	if gs.latest() == nil {
		return km
	}
	km[0].key = []string{"N"}
	return append(KeyMap{{key: []string{"Enter"}, label: "Continue", hint: "Return to your latest captain where you left off.", exec: (*GameState).continueCareer}}, km...)
}

func (gs *GameState) titleButtons() []button {
	if gs.yearPreview != nil {
		return []button{{rect: image.Rect(500, 610, 780, 662), enabled: true, style: btnPrimary, label: "Title (Esc)", action: func() { gs.yearPreview = nil }}}
	}
	icons := [...]menuIcon{hatIcon, compassIcon, shipIcon, skullIcon, anchorIcon, bookIcon, wheelIcon, 0}
	var buttons []button
	km := gs.titleKeys()
	height, pitch := 42, 47
	shown := icons[:]
	if len(km) > len(icons) {
		height, pitch = 38, 42
		shown = append([]menuIcon{anchorIcon}, shown...)
	}
	row := 0
	for i, item := range km {
		if !gs.isEnabled(item) {
			continue
		}
		r := image.Rect(142, 442, 470, 442+height).Add(image.Pt(0, row*pitch))
		row++
		style := btnGhost
		if i == 0 {
			style = btnPrimary
		}
		if item.label == "Quit" {
			r = image.Rect(1130, 734, 1250, 772)
		}
		buttons = append(buttons, button{
			rect: r, enabled: true, style: style, icon: shown[i],
			label:  item.label + " (" + keyDisplay(item.key[0]) + ")",
			hint:   item.hint,
			action: func() { item.exec(gs) },
		})
	}
	return buttons
}

func (gs *GameState) drawSplash(dst *ebiten.Image) {
	dst.DrawImage(menuImage("title.jpg"), nil)
	if gs.yearPreview != nil {
		gs.drawYear(dst)
		return
	}
	strokeRect(dst, dst.Bounds().Inset(8), colorBrassDim)
	for _, x := range []float32{8, 1272} {
		for _, y := range []float32{8, 792} {
			drawDiamond(dst, x, y, 6, menuGold)
		}
	}
	const cx = 306
	for i, word := range []string{"Pirate", "Wars"} {
		y := 88 + i*126
		drawTextCentered(dst, word, cx+3, y+8, splashTitle, menuInk)
		drawTextCentered(dst, word, cx, y+4, splashTitle, nrgba(137, 66, 21, 255))
		drawTextCentered(dst, word, cx, y, splashTitle, menuGold)
	}
	ornament(dst, cx, 386, 162)
	motto := "GOLD, GLORY & A FAIR WIND"
	if e := gs.latest(); e != nil {
		motto = e.summary()
	}
	drawTextCentered(dst, motto, cx, 405, gfx.FaceHeading(), colorText)
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
	if gs.storageNote != "" {
		r := image.Rect(520, 728, 1110, 772)
		fillRoundedRect(dst, r, 6, colorNoticeBg)
		strokeRoundedRect(dst, r, 6, 1.2, colorWarn)
		drawTextCentered(dst, gs.storageNote, r.Min.X+r.Dx()/2, r.Min.Y+(r.Dy()-gfx.TextHeightFace(gfx.FaceMedium()))/2, gfx.FaceMedium(), colorWarn)
	}
	for _, b := range gs.buttons {
		if b.hovered && b.hint != "" {
			drawHint(dst, b)
		}
	}
}

// hintBox sits beside its button, on whichever side has room.
func hintBox(b button) (image.Rectangle, []string) {
	lines := wrapTextPixels(b.hint, 340, gfx.FaceMedium())
	w := 0
	for _, l := range lines {
		w = max(w, gfx.TextWidthFace(l, gfx.FaceMedium()))
	}
	r := image.Rect(0, 0, w+28, len(lines)*22+18)
	x, y := b.rect.Max.X+14, b.rect.Min.Y+(b.rect.Dy()-r.Dy())/2
	if x+r.Dx() > window.Window.Width-16 {
		x = b.rect.Min.X - 14 - r.Dx()
	}
	return r.Add(image.Pt(x, min(y, window.Window.Height-16-r.Dy()))), lines
}

func drawHint(dst *ebiten.Image, b button) {
	r, lines := hintBox(b)
	fillRoundedRect(dst, r, 6, nrgba(6, 33, 38, 248))
	strokeRoundedRect(dst, r, 6, 1.2, colorBrass)
	for i, l := range lines {
		drawTextFace(dst, l, r.Min.X+14, r.Min.Y+9+i*22, gfx.FaceMedium(), colorText)
	}
}
