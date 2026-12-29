package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

func (gs *GameState) drawAudience(dst *ebiten.Image) {
	gs.drawBackdrop(dst)
	fillRect(dst, dst.Bounds(), nrgba(4, 12, 16, 112))
	if gs.audience == audienceLedger {
		gs.drawAudienceLedger(dst)
	} else {
		gs.drawOfficial(dst)
		gs.drawAudienceSpeech(dst)
	}
	for _, b := range gs.buttons {
		if b.displayLabel != "" {
			gs.drawAudienceReply(dst, b)
		} else {
			gs.drawMenuButton(dst, b)
		}
	}
}

func (gs *GameState) drawOfficial(dst *ebiten.Image) {
	o := audienceOrigin()
	cx := o.X + 237
	flag := gs.dockTown.GetFlag()
	official := collectors[factionIndex(flag)]
	role := flag + " customs collector"
	if flag == "Pirate" {
		official.name, official.sheet = "Crispin Gull", "customs.jpg"
		role = "Harbour master of the pirate league"
	}
	drawBoard(dst, image.Rect(30, 102, 444, 684).Add(o))
	face := image.Rect(48, 120, 426, 498).Add(o)
	drawTile(dst, official.sheet, len(common.Flags), official.tile, face)
	strokeRect(dst, face.Inset(-1), colorBrass)
	ornament(dst, cx, o.Y+499, 164)
	drawTextCentered(dst, official.name, cx, o.Y+511, menuHeading, menuGold)
	drawTextCentered(dst, role, cx, o.Y+560, gfx.FaceTitle(), colorText)
	ornament(dst, cx, o.Y+602, 145)
	drawTextCentered(dst, gs.dockTown.GetName()+"  ·  "+gs.clock.Date().Full(), cx, o.Y+620, gfx.FaceHeading(), colorText)
	drawTextCentered(dst, gs.portStatus(gs.dockTown), cx, o.Y+646, gfx.FaceHeading(), menuGold)
}

func (gs *GameState) audienceDate() string {
	flag := gs.dockTown.GetFlag()
	if s := gs.WarState(flag); s.AtWar {
		if s.Talks*economy.TicksPerMonth-gs.clock.CurrentTick() <= economy.TicksPerDay {
			return "Peace talks tomorrow"
		}
		return "Talks on " + monthStart(s.Talks).Full()
	}
	return gs.warStatus(flag)
}

func (gs *GameState) drawAudienceSpeech(dst *ebiten.Image) {
	o := audienceOrigin()
	x, y := o.X+505, o.Y
	s := gs.audienceSpeech()
	drawBoard(dst, image.Rect(465, 32, 1252, 758).Add(o))
	s.icon.draw(dst, x, y+55, 52)
	drawTextFace(dst, s.title, x+65, y+57, menuHeading, menuGold)
	date := gs.audienceDate()
	drawTextFace(dst, date, x+707-gfx.TextWidthFace(date, gfx.FaceHeading()), y+75, gfx.FaceHeading(), colorText)
	drawDivider(dst, x, x+707, y+113, colorBrass)
	n := len(gs.buttons) - 2
	at := y + 129
	for _, line := range wrapTextPixels("“"+s.words+"”", 707, gfx.FaceStory()) {
		drawTextFace(dst, line, x, at, gfx.FaceStory(), colorText)
		at += 26
	}
	at += 12
	for _, line := range wrapTextPixels(s.advice, 707, gfx.FaceTitle()) {
		drawTextFace(dst, line, x, at, gfx.FaceTitle(), menuGold)
		at += 23
	}
	if n > 0 {
		top := gs.buttons[0].rect.Min.Y
		f := gs.diplomacy.front(gs.dockTown.GetFlag())
		if f != nil && f.Roll != "" && f.Roll != gs.dockTown.GetID() && top-at >= 78 {
			port := gs.towns.GetByID(f.Roll)
			who := collectors[factionIndex(port.GetFlag())]
			r := image.Rect(x, top-76, x+62, top-14)
			drawTile(dst, who.sheet, len(common.Flags), who.tile, r)
			strokeRect(dst, r.Inset(-1), colorBrass)
			drawTextFace(dst, who.name, x+78, top-75, menuLabel, menuGold)
			drawTextFace(dst, port.GetName()+" lies "+bearingWords(gs.player.GetPos(), port.GetPos())+" of here.", x+78, top-43, gfx.FaceBody(), colorText)
			drawPortFlag(dst, dst.Bounds(), image.Pt(x+673, top-28), port.GetFlag())
		} else if top-at >= 33 {
			drawTextFace(dst, "Your reply", x, top-37, menuLabel, menuGold)
			drawDivider(dst, x+112, x+707, top-21, colorBrassDim)
		}
	} else {
		// Once the bargain is settled, show its practical effect at this quay.
		ornament(dst, x+354, y+352, 324)
		drawTextCentered(dst, "On these waters", x+354, y+386, menuHeadingSmall, menuGold)
		flag := gs.dockTown.GetFlag()
		status := "No navy guards this harbour. Sail under your own protection."
		if state := gs.WarState(flag); state.Partner != "" {
			status = "Our patrols guard " + flag + " and " + state.Partner + " ships."
			if gs.portProtects(gs.dockTown, gs.player.GetID()) {
				status += fmt.Sprintf(" They will defend you from pirates within %d tiles of this port.", stationLimit)
			} else {
				status += " You have no patrol protection here today."
			}
		}
		for i, line := range wrapTextPixels(status, 580, gfx.FaceStory()) {
			drawTextCentered(dst, line, x+354, y+442+27*i, gfx.FaceStory(), colorText)
		}
		ornament(dst, x+354, y+575, 324)
	}
	drawDivider(dst, x, x+707, y+649, colorBrassDim)
}

func (gs *GameState) drawAudienceReply(dst *ebiten.Image, b button) {
	r := b.rect
	var bg, edge, title, detail color.Color = nrgba(9, 53, 52, 224), colorBrass, menuGold, colorText
	switch {
	case !b.enabled:
		bg, edge, title, detail = nrgba(9, 13, 16, 124), colorBrassDim, colorTextMuted, colorTextMuted
	case b.rect == gs.menuFocus || b.hovered && gs.menuFocus.Empty():
		bg, edge = nrgba(120, 60, 14, 244), menuGold
	}
	fillRect(dst, r.Add(image.Pt(0, 3)), nrgba(0, 0, 0, 140))
	fillRect(dst, r, bg)
	strokeRect(dst, r, edge)
	x, mid := r.Min.X+81, r.Min.Y+r.Dy()/2
	b.icon.draw(dst, r.Min.X+12, mid-27, 54)
	lines := wrapTextPixels(b.hint, r.Max.X-x-20, gfx.FaceBody())
	y := mid - 16 - 9*len(lines)
	drawTextFace(dst, b.displayLabel, x, y, menuLabel, title)
	for i, line := range lines {
		drawTextFace(dst, line, x, y+32+i*18, gfx.FaceBody(), detail)
	}
}

// The ledger keeps the complete terms and standings available without mixing
// statistics and paperwork into the official's dialogue.
func (gs *GameState) drawAudienceLedger(dst *ebiten.Image) {
	o := audienceOrigin()
	drawBoard(dst, image.Rect(68, 30, 1212, 756).Add(o))
	x, y := o.X+121, o.Y+62
	bookIcon.draw(dst, x, y, 50)
	drawTextFace(dst, "Port ledger", x+65, y, menuHeading, menuGold)
	drawTextFace(dst, gs.dockTown.GetName()+"  ·  "+gs.dateLine(), x+370, y+14, gfx.FaceTitle(), colorText)
	y += 62
	for _, r := range gs.flagsScreen().rows {
		switch r.kind {
		case rowKPI:
			for i, k := range r.kpis {
				drawTextFace(dst, k.label, x+345*i, y, gfx.FaceHeading(), colorTextMuted)
				drawTextFace(dst, k.value, x+345*i, y+21, gfx.FaceTitle(), k.color)
			}
			y += 54
		case rowTableRow:
			for i, c := range r.cols {
				var ink color.Color = colorText
				if c.color != nil {
					ink = c.color
				}
				drawTextFace(dst, c.text, x+515*i, y, gfx.FaceBody(), ink)
			}
			y += 23
		case rowSection:
			drawDivider(dst, x, x+1038, y+7, colorBrassDim)
			drawTextFace(dst, r.text, x, y+17, gfx.FaceHeading(), menuGold)
			y += 43
		case rowCallout:
			if r.icon != 0 {
				r.icon.draw(dst, x, y+3, 45)
			}
			drawTextFace(dst, r.text, x+59, y, gfx.FaceTitle(), menuGold)
			y += 24
			if r.subtext != "" {
				drawTextFace(dst, r.subtext, x+59, y, gfx.FaceBody(), colorText)
				y += 20
			}
			y += 10
		default:
			if r.text != "" {
				drawTextFace(dst, r.text, x+59, y, gfx.FaceBody(), colorText)
				y += 24
			}
		}
	}
}
