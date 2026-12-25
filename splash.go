package main

import (
	"image"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

var splashTitle = menuFont(146)

func titleKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"Enter"}, label: "Create captain", exec: (*GameState).openCreator},
		{key: []string{"F"}, label: "Guided voyage", exec: (*GameState).beginGuide},
		{key: []string{"Space"}, label: "Quick voyage", exec: func(gs *GameState) { gs.notice = notice{}; ViewType = world.ViewTypeMainMap }},
		{key: []string{"B"}, label: "Battle at Crown Reef", exec: (*GameState).beginBattleVoyage},
		{key: []string{"R"}, label: "Load voyage", exec: func(gs *GameState) { gs.voyageFile(false) }},
		{key: []string{"F1", "?"}, label: "Controls", exec: (*GameState).openHelp},
		quitItem(),
	}
}

func (gs *GameState) titleButtons() []button {
	icons := [...]menuIcon{hatIcon, compassIcon, shipIcon, skullIcon, bookIcon, wheelIcon, 0}
	var buttons []button
	for i, item := range titleKeyMap() {
		r := image.Rect(142, 442, 470, 490).Add(image.Pt(0, i*55))
		style := btnGhost
		if i == 0 {
			style = btnPrimary
		}
		if item.label == "Battle at Crown Reef" {
			style = btnDanger
		}
		if item.label == "Quit" {
			r = image.Rect(1130, 734, 1250, 772)
		}
		buttons = append(buttons, button{
			rect: r, enabled: true, style: style, icon: icons[i],
			label:  item.label + " (" + keyDisplay(item.key[0]) + ")",
			action: func() { item.exec(gs) },
		})
	}
	return buttons
}

func (gs *GameState) drawSplash(dst *ebiten.Image) {
	dst.DrawImage(menuImage("title.jpg"), nil)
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
	drawTextCentered(dst, "GOLD, GLORY & A FAIR WIND", cx, 405, gfx.FaceHeading(), colorText)
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
	if gs.storageNote != "" {
		r := image.Rect(520, 728, 1110, 772)
		fillRoundedRect(dst, r, 6, colorNoticeBg)
		strokeRoundedRect(dst, r, 6, 1.2, colorWarn)
		drawTextCentered(dst, gs.storageNote, r.Min.X+r.Dx()/2, r.Min.Y+(r.Dy()-gfx.TextHeightFace(gfx.FaceMedium()))/2, gfx.FaceMedium(), colorWarn)
	}
}
