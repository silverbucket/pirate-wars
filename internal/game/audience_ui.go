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
	if gs.audience&audienceLedger != 0 {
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
	flag := gs.dockTown.GetFlag()
	official := collectors[factionIndex(flag)]
	role := flag + " customs collector"
	if flag == "Pirate" {
		official.name, official.sheet = "Crispin Gull", "customs.jpg"
		role = "Harbour master of the pirate league"
	}
	governor := gs.bellPresides()
	if governor {
		official.name, role = bellName, "Governor at "+gs.dockTown.GetName()
	}
	// Place the official beside the speech and the captain beside the replies.
	drawBoard(dst, image.Rect(26, 32, 1252, 758).Add(o))
	face := image.Rect(70, 64, 270, 264).Add(o)
	if governor {
		gs.drawPortrait(dst, bellFace, face.Min.X, face.Min.Y, face.Dx())
	} else {
		drawTile(dst, official.sheet, len(common.Flags), official.tile, face)
	}
	strokeRect(dst, face.Inset(-2), colorBrass)
	drawOfficeFlag(dst, flag, face.Max.Sub(image.Pt(68, 64)), 64)
	x := o.X + 284
	drawTextFace(dst, official.name, x, o.Y+65, menuLabel, menuGold)
	for i, line := range wrapTextPixels(role, 196, gfx.FaceHeading()) {
		drawTextFace(dst, line, x, o.Y+98+i*20, gfx.FaceHeading(), colorText)
	}
	drawDivider(dst, x, o.X+463, o.Y+145, colorBrassDim)
	drawTextFace(dst, gs.dockTown.GetName(), x, o.Y+164, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, gs.portStatus(gs.dockTown), x, o.Y+196, gfx.FaceHeading(), colorText)
	drawTextFace(dst, gs.clock.Date().Full(), x, o.Y+222, gfx.FaceHeading(), colorText)
	ornament(dst, o.X+267, o.Y+292, 187)
	gs.drawPlayerCaptain(dst, o.X+267, o.Y+723, 366)
	if gs.audience&(keptLetter|returnedLetter) == 0 && !gs.treatyVisit() && gs.audience&giftShown == 0 && !(gs.navy != nil && gs.watchVisit()) && len(gs.buttons) > 2 {
		drawTextCentered(dst, "Your decision", o.X+267, o.Y+316, menuLabel, menuGold)
	}
}

func (gs *GameState) englishTalks() string {
	f := &gs.diplomacy.Channel
	if (gs.dockTown.GetFlag() != "English" && gs.dockTown.GetFlag() != "French") || f.Truce || f.Proof || f.Relief || f.Mediated || f.Roll != "" || gs.localTerms() || f.canEndorse() || gs.witnessOffer(f) {
		return ""
	}
	when := "on " + monthStart(f.Next).Full()
	if f.Next*economy.TicksPerMonth-gs.clock.CurrentTick() <= economy.TicksPerDay {
		when = "tomorrow"
	}
	return "The governors will discuss a truce " + when + "."
}

func (gs *GameState) audienceDate() string {
	if gs.localTerms() && gs.termsAt(gs.dockTown) {
		return "Count on " + gs.nextCount()
	}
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

	s.icon.draw(dst, x, y+55, 52)
	drawTextFace(dst, s.title, x+65, y+57, menuHeading, menuGold)
	if meeting := gs.englishTalks(); meeting != "" {
		for i, line := range []string{"England and France are at war.", meeting} {
			drawTextFace(dst, line, x+707-gfx.TextWidthFace(line, gfx.FaceHeading()), y+62+22*i, gfx.FaceHeading(), colorText)
		}
	} else {
		date := gs.audienceDate()
		drawTextFace(dst, date, x+707-gfx.TextWidthFace(date, gfx.FaceHeading()), y+75, gfx.FaceHeading(), colorText)
	}
	drawDivider(dst, x, x+707, y+113, colorBrass)
	n := len(gs.buttons) - 2
	at := y + 129
	for _, line := range wrapTextPixels("“"+s.words+"”", 707, gfx.FaceStory()) {
		drawTextFace(dst, line, x, at, gfx.FaceStory(), colorText)
		at += 26
	}
	if !gs.peaceLetterVisit() && gs.treatyVisit() && gs.audience&showHarbours == 0 {
		gs.drawTreatyReward(dst, s.advice)
		return
	}
	at += 12
	for _, line := range wrapTextPixels(s.advice, 707, gfx.FaceTitle()) {
		drawTextFace(dst, line, x, at, gfx.FaceTitle(), menuGold)
		at += 23
	}
	if gs.peaceLetterVisit() {
		gs.drawPeaceLetter(dst)
	} else if gs.audience&giftShown != 0 || gs.sailmakersVisit() {
		gs.drawSailmakers(dst)
	} else if gs.watchVisit() {
		gs.drawWatch(dst)
	} else if n > 0 {
		top := gs.buttons[0].rect.Min.Y
		f := gs.diplomacy.front(gs.dockTown.GetFlag())
		if n == 1 && gs.buttons[0].label == returnReply && gs.commission == gs.dockTown.GetFlag() && top-at >= 232 {
			title := fmt.Sprintf("%s letter of marque #%d", gs.commission, gs.papers.Serial)
			gs.drawLetterHarbour(dst, image.Rect(x, top-222, x+707, top-40), gs.dockTown, title,
				"Your letter is aboard. Go back to town to keep it. You can hand it back later if you change your mind.")
		} else if orders, ok := gs.bountyOrders(); ok && top-at >= 90 && gs.canDiscussIntercept() {
			drawSailingOrders(dst, x, top-90, orders)
		} else if patrolFlag(gs.buttons[0]) != "" {
			prompt := "Would you like me to mark a harbour?"
			for _, b := range gs.buttons[:n] {
				if !b.enabled {
					prompt = "Your chart is ready."
				}
			}
			drawTextFace(dst, prompt, x, top-47, menuLabel, menuGold)
		} else if f != nil && f.Roll != "" && f.Roll != gs.dockTown.GetID() && top-at >= 78 {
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
		heading := "On these waters"
		flag := gs.dockTown.GetFlag()
		status := "No navy guards this harbour. Sail under your own protection."
		if state := gs.WarState(flag); state.Partner != "" {
			status = "Local patrols guard " + flag + " and " + state.Partner + " ships."
			if gs.portProtects(gs.dockTown, gs.player.GetID()) {
				status += fmt.Sprintf(" If pirates give chase, steer toward the patrol. It can drive them off once it gets within %d tiles of either ship.", coverRange)
			} else {
				status += " If pirates chase you here, the watch won’t send help."
			}
		}
		if who, sends := gs.wantedBill(); who != "" {
			heading, status = who, sends+" Harbours note the course you set as you leave. If you change it at sea, she’ll look in the wrong place."
		}
		drawTextCentered(dst, heading, x+354, y+386, menuHeadingSmall, menuGold)
		for i, line := range wrapTextPixels(status, 580, gfx.FaceStory()) {
			drawTextCentered(dst, line, x+354, y+442+27*i, gfx.FaceStory(), colorText)
		}
		ornament(dst, x+354, y+575, 324)
	}
	drawDivider(dst, x, x+707, y+649, colorBrassDim)
}

func drawSailingOrders(dst *ebiten.Image, x, y int, orders sailingOrders) {
	r := image.Rect(x, y, x+707, y+78)
	fillRect(dst, r, nrgba(5, 31, 38, 214))
	strokeRect(dst, r, colorBrassDim)
	drawOfficeFlag(dst, "French", image.Pt(x+286, y+8), 56)
	drawTextFace(dst, "From "+orders.from, x+20, y+9, menuLabel, menuGold)
	departure := "The sailing date is unknown."
	if orders.date != "" {
		departure = "The ship left on " + orders.date + "."
	}
	drawTextFace(dst, departure, x+20, y+45, gfx.FaceBody(), colorText)
	drawCourseArrow(dst, image.Pt(x+344, y+57), image.Pt(x+444, y+57), false, colorBrass, 0)
	drawShip(dst, "quay-sloop.png", float64(x+349), float64(y+3), 56)
	drawTextFace(dst, "To "+orders.to, x+460, y+9, menuLabel, menuGold)
	drawTextFace(dst, "The crew plans to unload here.", x+460, y+45, gfx.FaceBody(), colorText)
}

// Use the waterfront outside this office. The reward is already in force,
// so it has no button or hover state.
func (gs *GameState) drawTreatyReward(dst *ebiten.Image, advice string) {
	r := image.Rect(505, 242, 1212, 516).Add(audienceOrigin())
	drawOfficeHarbour(dst, r, gs.harbourTile(gs.dockTown))
	drawShip(dst, "quay-flagship.png", float64(r.Max.X-297), float64(r.Min.Y+22), 220)
	strokeRect(dst, r, colorBrass)
	x, y := r.Min.X+26, r.Min.Y+30
	title := "You’ve earned protection"
	if gs.helpingNavies(gs.dockTown.GetFlag(), " and ") == "" {
		title = "Protection suspended"
	}
	drawTextFace(dst, title, x, y, menuHeadingSmall, menuGold)
	drawDivider(dst, x, x+367, y+49, colorBrassDim)
	for i, line := range wrapTextPixels(advice, 379, gfx.FaceStory()) {
		drawTextFace(dst, line, x, y+69+i*27, gfx.FaceStory(), colorText)
	}
}

func drawOfficeHarbour(dst *ebiten.Image, r image.Rectangle, harbour int) {
	name, tile := harbourScene(harbour)
	sheet := menuImage("scene-" + name + ".jpg")
	w, h := sheet.Bounds().Dx()/2, sheet.Bounds().Dy()/2
	cell := image.Rect(0, 0, w, h).Add(image.Pt(tile%2*w, tile/2*h)).Inset(4)
	inset := (cell.Dy() - cell.Dx()*r.Dy()/r.Dx()) / 2
	cell.Min.Y += inset
	cell.Max.Y -= inset
	drawPainting(dst, sheet.SubImage(cell).(*ebiten.Image), r)
	for i := 0; i < r.Dx(); i += 8 {
		alpha := max(0, 234-max(i-325, 0))
		fillRect(dst, image.Rect(i, 0, min(i+8, r.Dx()), r.Dy()).Add(r.Min), nrgba(2, 20, 25, uint8(alpha)))
	}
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
	if flag := patrolFlag(b); flag != "" {
		drawOfficeFlag(dst, flag, image.Pt(r.Min.X+10, mid-31), 62)
	} else {
		b.icon.draw(dst, r.Min.X+12, mid-27, 54)
	}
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
	drawTextFace(dst, "Captain "+gs.company.Captain+"  ·  "+gs.clock.Date().Full(), x+370, y+14, gfx.FaceTitle(), colorText)
	y += 52
	rows := gs.flagsScreen().rows
	// Use the room left by shorter ledgers to separate each offer.
	gap := max(4, min(22, 16-(len(rows)-12)*4))
	body := gfx.FaceStory()
	if gs.localMail() != "" {
		gap = 4
	}
	for _, r := range rows {
		if gfx.TextWidthFace(r.text, body) > 965 || gfx.TextWidthFace(r.subtext, body) > 965 {
			body = gfx.FaceTitle()
			break
		}
	}
	// Keep the town's own record distinct from national standing. News travels by ship.
	for i, r := range rows {
		if r.heading || r.kind == rowTableRow {
			fillRoundedRect(dst, image.Rect(x, y-2, x+1038, y+22), 3, nrgba(4, 32, 36, 185))
		}
		switch r.kind {
		case rowKPI:
			drawDivider(dst, x, x+1038, y+5, colorBrassDim)
			y += 16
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
				at := x + 515*i
				drawPortFlag(dst, dst.Bounds(), image.Pt(at+12, y+20), c.flag)
				drawTextFace(dst, c.text, at+43, y, gfx.FaceBody(), ink)
			}
			y += 23
		case rowSection:
			drawDivider(dst, x, x+1038, y+7, colorBrassDim)
			drawTextFace(dst, r.text, x, y+17, gfx.FaceHeading(), menuGold)
			y += 43
			if i > 0 && i == len(rows)-1 {
				drawShip(dst, "quay-flagship.png", float64(x+36), float64(y+14), 226)
				drawTextFace(dst, "Trading under your own flag", x+304, y+38, menuLabel, menuGold)
				for j, line := range wrapTextPixels("No navy guards this harbour. You can trade prizes here. To earn a letter of marque, deliver letters to a nation at war until you reach +20 standing there.", 690, gfx.FaceStory()) {
					drawTextFace(dst, line, x+304, y+84+27*j, gfx.FaceStory(), colorText)
				}
				y += 218
			}
		case rowCallout:
			if r.heading {
				drawPortFlag(dst, dst.Bounds(), image.Pt(x+12, y+20), gs.dockTown.GetFlag())
				drawTextFace(dst, r.text, x+43, y, gfx.FaceHeading(), menuGold)
				y += 25
				if r.subtext != "" {
					drawTextFace(dst, r.subtext, x+43, y, gfx.FaceBody(), colorText)
					y += 23
				}
				continue
			}
			if r.icon != 0 {
				r.icon.draw(dst, x, y+3, 45)
			}
			drawTextFace(dst, r.text, x+59, y, menuLabel, menuGold)
			y += 29
			if r.subtext != "" {
				drawTextFace(dst, r.subtext, x+59, y, body, colorText)
				y += 24
			}
			y += gap
		default:
			if r.text != "" {
				left := x + 59
				if i > 0 && rows[i-1].kind == rowTableRow {
					left = x
				}
				drawTextFace(dst, r.text, left, y, body, colorText)
				y += 24
			}
		}
	}
}
