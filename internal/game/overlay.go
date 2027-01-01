package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// overlayAction is one tap target inside an overlay screen.
type overlayAction struct {
	label          string
	do             func()
	disabled       bool
	disabledReason string
	style          buttonStyle
	minWidth       int // reserves stable width across state changes (e.g. Merchant Buy/Sell)
}

type rowKind int

const (
	rowNormal rowKind = iota
	rowSection
	rowTableHeader
	rowTableRow
	rowCallout
	rowKeycap
	rowKPI
	rowSpacer
	rowMorale
	rowCrewBoard
	rowPerson
	rowSpeaker
	rowMuster
	rowExperience
)

type tableCol struct {
	flag  string
	x     int
	maxW  int
	text  string
	color color.Color
	right bool
	mono  bool
	bold  bool
}

type kpiCell struct {
	label string
	value string
	color color.Color
}

// overlayRow is a line or structured block of overlay content.
type overlayRow struct {
	text    string
	subtext string
	detail  string
	dim     bool
	heading bool
	italic  bool
	buttons []overlayAction

	kind        rowKind
	height      int
	striped     bool
	selected    bool
	icon        menuIcon
	accentColor color.Color
	badge       string
	badgeColor  color.Color
	badgeBg     color.Color
	badgeEdge   color.Color
	keycap      string
	desc        string
	speaker     *sceneSpeaker
	quoteLines  []string // multi-line uniform quote paragraph inside rowCallout
	shop        dockPage
	cardAction  func() // makes an entire rowCallout card clickable
	cols        []tableCol
	kpis        []kpiCell
}

type overlayScreen struct {
	trade    *tradeScene
	icon     menuIcon
	title    string
	subtitle string
	badge    string
	rows     []overlayRow
}

const (
	overlayWidth   = 920
	overlayPadding = 22
	overlayRowGap  = 6
)

// Full-screen menus use the instrument area as well as the map, above the footer.
func overlayRegion() image.Rectangle {
	r := viewportRect
	if hasOverlay() {
		r.Max.X = actionBarRect.Max.X
	}
	if r.Max.Y > actionBarRect.Min.Y {
		r.Max.Y = actionBarRect.Min.Y
	}
	return r
}

func overlayRowHeight(r overlayRow) int {
	if r.height > 0 {
		return r.height + overlayRowGap
	}
	h := gfx.LineHeight
	switch r.kind {
	case rowSection:
		h = 22
	case rowTableHeader:
		h = 38
	case rowTableRow:
		h = 50
	case rowCallout:
		switch {
		case r.icon >= portraitIcon:
			h = 104
		case len(r.quoteLines) > 0:
			h = 56 + len(r.quoteLines)*34
		case r.subtext != "":
			h = 76
		default:
			h = 46
		}
	case rowKeycap:
		h = 21
	case rowKPI:
		h = 54
	case rowSpacer:
		h = 8
	}
	if len(r.buttons) > 0 && buttonHeight > h {
		h = buttonHeight
	}
	return h + overlayRowGap
}

func rowButtonWidth(label string) int {
	return max(menuButtonWidth(label), buttonContentWidth(label)+28)
}

// widestLabel is the minWidth for a button whose label changes, so its
// neighbours stay where they are.
func widestLabel(labels ...string) int {
	w := 0
	for _, label := range labels {
		w = max(w, rowButtonWidth(label))
	}
	return w
}

// overlayLayout returns the panel rect, the rows that fit inside it, and the tap
// targets for those rows.
func (gs *GameState) overlayLayout(s overlayScreen) (image.Rectangle, []button) {
	panel, rows := gs.overlayPanel(s)
	if s.trade != nil {
		return panel, s.trade.buttons
	}

	// Pre-compute uniform column widths for tabular row buttons (e.g. Merchant
	// Buy/Sell columns) so buttons align vertically across every row and never
	// shift horizontally when a row transitions between disabled and enabled.
	tableColWidths := map[int]int{}
	for _, r := range rows {
		if r.kind != rowTableRow {
			continue
		}
		for i, b := range r.buttons {
			w := max(gfx.TextWidth(b.label), buttonContentWidth(b.label)) + buttonPadding*2 + 8
			if b.minWidth > w {
				w = b.minWidth
			}
			if w < 66 {
				w = 66
			}
			if w > tableColWidths[i] {
				tableColWidths[i] = w
			}
		}
	}

	var buttons []button

	y := panel.Min.Y + overlayPadding + gfx.LineHeight + overlayRowGap + 4
	for _, r := range rows {
		rowH := overlayRowHeight(r) - overlayRowGap
		if r.kind == rowTableRow && r.detail != "" {
			rowH -= 22
		}
		buttonH := buttonHeight
		if r.kind == rowTableRow {
			buttonH = min(buttonH, rowH-6)
		}
		btnY := y + (rowH-buttonH)/2
		if btnY < y {
			btnY = y
		}

		if r.text == "" && r.kind == rowNormal && len(r.buttons) > 0 {
			widths := make([]int, len(r.buttons))
			totalW := 0
			for i, b := range r.buttons {
				w := max(rowButtonWidth(b.label), b.minWidth)
				if len(r.buttons) == 1 && w < 220 {
					w = 220
				} else if len(r.buttons) > 1 && len(r.buttons) < 6 && w < 140 {
					w = 140
				}
				widths[i] = w
				totalW += w
			}
			totalW += (len(r.buttons) - 1) * 10
			x := panel.Min.X + (panel.Dx()-totalW)/2
			for i, b := range r.buttons {
				rect := image.Rect(x, btnY, x+widths[i], btnY+buttonH)
				buttons = append(buttons, button{
					label:          b.label,
					rect:           rect,
					enabled:        !b.disabled,
					disabledReason: b.disabledReason,
					style:          b.style,
					action:         b.do,
				})
				x += widths[i] + 10
			}
		} else {
			x := panel.Max.X - overlayPadding
			if r.kind == rowCallout || r.kind == rowTableRow {
				x -= 10
			}
			start := len(buttons)
			for i := len(r.buttons) - 1; i >= 0; i-- {
				b := r.buttons[i]
				w := max(gfx.TextWidth(b.label), buttonContentWidth(b.label)) + buttonPadding*2 + 8
				if r.kind == rowCallout && len(r.buttons) < 4 && w < 138 {
					// Uniform right-aligned CTA column on dock & service cards.
					w = 138
				} else if r.kind == rowTableRow && tableColWidths[i] > 0 {
					w = tableColWidths[i]
				} else if w < 66 {
					w = 66
				}
				rect := image.Rect(x-w, btnY, x, btnY+buttonH)
				buttons = append(buttons, button{
					label:          b.label,
					rect:           rect,
					enabled:        !b.disabled,
					disabledReason: b.disabledReason,
					style:          b.style,
					action:         b.do,
				})
				x -= w + 8
			}
			// Right-aligned actions are laid out backwards. Traverse them in reading order.
			slices.Reverse(buttons[start:])
		}
		y += overlayRowHeight(r)
	}
	return panel, buttons
}

// overlayCardTargets returns clickable full-card regions for interactive callout rows.
func (gs *GameState) overlayCardTargets(s overlayScreen) []auxHitTarget {
	if s.trade != nil {
		return s.trade.targets
	}
	panel, rows := gs.overlayPanel(s)
	innerX := panel.Min.X + overlayPadding
	innerW := panel.Dx() - overlayPadding*2
	y := panel.Min.Y + overlayPadding + gfx.LineHeight + overlayRowGap + 4
	var out []auxHitTarget
	for _, r := range rows {
		rowH := overlayRowHeight(r) - overlayRowGap
		if r.kind == rowCrewBoard {
			for _, card := range gs.crewCards(image.Rect(innerX, y, innerX+innerW, y+rowH)) {
				out = append(out, auxHitTarget{rect: card.rect, action: card.open})
			}
		}
		if r.cardAction != nil {
			out = append(out, auxHitTarget{
				rect:   image.Rect(innerX, y, innerX+innerW, y+rowH),
				action: r.cardAction,
			})
		}
		y += overlayRowHeight(r)
	}
	return out
}

// overlayPanel sizes the panel and returns the rows to render in it.
func (gs *GameState) overlayPanel(s overlayScreen) (image.Rectangle, []overlayRow) {
	if s.trade != nil {
		return image.Rect(0, 0, 1280, 800), s.rows
	}
	region := overlayRegion()
	maxHeight := region.Dy() - 36
	chrome := overlayPadding*2 + gfx.LineHeight + overlayRowGap

	height := chrome
	fitted := 0
	for _, r := range s.rows {
		if height+overlayRowHeight(r) > maxHeight {
			break
		}
		height += overlayRowHeight(r)
		fitted++
	}

	rows := s.rows[:fitted]
	if fitted < len(s.rows) {
		keep := fitted - 1
		if keep < 0 {
			keep = 0
		}
		rows = append(append([]overlayRow{}, s.rows[:keep]...), s.rows[len(s.rows)-1])
	}

	height = chrome
	for _, r := range rows {
		height += overlayRowHeight(r)
	}

	w := overlayWidth
	if ViewType == world.ViewTypeHail && gs.hailData.NpcID != "" {
		w = 1100
	}
	if availW := region.Dx() - 40; availW > 200 && w > availW {
		w = availW
	}

	// Panels grow upward from a fixed bottom edge. The buttons at the foot stay
	// under the pointer when the next page has more or less to say.
	panel := image.Rect(0, 0, w, height).
		Add(image.Point{
			X: region.Min.X + (region.Dx()-w)/2,
			Y: region.Max.Y - 18 - height,
		})
	if gs.captainScene() && region.Dx() >= 1280 {
		panel = panel.Add(image.Pt(min(220, (region.Dx()-w)/2-36), 0))
	}
	if gs.scenicPage() {
		panel.Min.X = region.Max.X - 726
		panel.Max.X = region.Max.X - 46
	}
	return panel, rows
}

// drawOverlay paints the atmospheric scrim, framed maritime modal panel, structured rows, and interactive buttons.
func (gs *GameState) drawOverlay(screen *ebiten.Image) {
	if gs.atTownPage(dockPageBrig) {
		gs.drawYard(screen)
		return
	}
	if gs.atTownPage(dockPageFlags) {
		gs.drawAudience(screen)
		return
	}
	if gs.atTownPage(dockPageMenu) {
		gs.drawTown(screen)
		return
	}
	if gs.atQuay() {
		gs.drawQuay(screen)
		return
	}
	s := gs.currentOverlayScreen()
	if s.trade != nil {
		gs.drawTrade(screen, s)
		return
	}
	if s.title == "" && len(s.rows) == 0 {
		return
	}
	if gs.atTavern() {
		gs.drawTavern(screen)
		return
	}
	panel, rows := gs.overlayPanel(s)
	if ViewType == world.ViewTypeHail && gs.hailedTrader() != nil {
		gs.drawParley(screen, panel, gs.hailedTrader())
	} else {
		gs.drawMenuScene(screen, s, panel)
	}
	mx, my := ebiten.CursorPosition()
	if !gs.menuFocus.Empty() {
		mx, my = -1, -1
	}

	innerX := panel.Min.X + overlayPadding
	innerW := panel.Dx() - overlayPadding*2
	y := panel.Min.Y + overlayPadding + gfx.LineHeight + overlayRowGap + 4

	for _, r := range rows {
		rowH := overlayRowHeight(r) - overlayRowGap
		switch r.kind {
		case rowCrewBoard:
			gs.drawCrewBoard(screen, image.Rect(innerX, y, innerX+innerW, y+rowH), image.Pt(mx, my))
		case rowSpeaker:
			r.speaker.drawAt(gs, screen, image.Rect(innerX, y, innerX+innerW, y+rowH), 1)
		case rowPerson:
			gs.drawPerson(screen, image.Rect(innerX, y, innerX+innerW, y+rowH), r)
		case rowMuster:
			gs.drawMuster(screen, image.Rect(innerX, y, innerX+innerW, y+rowH))
		case rowExperience:
			gs.drawExperience(screen, image.Rect(innerX, y, innerX+innerW, y+rowH))
		case rowSection:
			drawTextFace(screen, r.text, innerX, y+4, gfx.FaceHeading(), menuGold)
			if r.subtext != "" {
				drawTextFace(screen, r.subtext, innerX, y+26, gfx.FaceMedium(), colorText)
			}
			tw := gfx.TextWidthFace(r.text, gfx.FaceHeading())
			drawDivider(screen, innerX+tw+10, innerX+innerW, y+10, colorSubtleEdge)

		case rowTableHeader:
			drawDivider(screen, innerX, innerX+innerW, y+rowH-2, colorPanelEdge)
			hf := gfx.FaceHeading()
			hy := y + (rowH-gfx.TextHeightFace(hf))/2 - 1
			for _, col := range r.cols {
				if col.right {
					drawTextRight(screen, col.text, innerX+col.x, hy, hf, menuGold)
				} else {
					drawTextFace(screen, col.text, innerX+col.x, hy, hf, menuGold)
				}
			}

		case rowTableRow:
			rowRect := image.Rect(innerX, y, innerX+innerW, y+rowH)
			if r.selected {
				fillRect(screen, rowRect, nrgba(172, 109, 31, 104))
				strokeRect(screen, rowRect, colorBrass)
			} else if r.cardAction != nil && image.Pt(mx, my).In(rowRect) {
				strokeRect(screen, rowRect, colorBrassDim)
			} else if r.striped {
				fillRect(screen, rowRect, nrgba(1, 10, 14, 124))
			}
			if r.detail != "" {
				rowH -= 22
				drawTextFace(screen, r.detail, innerX+60, y+rowH-1, gfx.FaceBody(), colorBrassBright)
			}
			iconSize := min(36, rowH-8)
			r.icon.draw(screen, innerX+12, y+(rowH-iconSize)/2, iconSize)
			for _, col := range r.cols {
				f := gfx.FaceBody()
				if col.mono && col.bold {
					f = gfx.FaceMonoBold()
				} else if col.mono {
					f = gfx.FaceMono()
				} else if col.bold {
					f = gfx.FaceHeading()
				}
				c := col.color
				if c == nil {
					c = colorText
				}
				txt := col.text
				if col.maxW > 0 {
					txt = truncateText(txt, col.maxW, f)
				}
				th := gfx.TextHeightFace(f)
				ty := y + (rowH-th)/2
				if col.right {
					drawTextRight(screen, txt, innerX+col.x, ty, f, c)
				} else {
					drawTextFace(screen, txt, innerX+col.x, ty, f, c)
				}
			}

		case rowCallout:
			cardRect := image.Rect(innerX, y, innerX+innerW, y+rowH)
			if r.selected {
				fillRect(screen, cardRect, nrgba(159, 90, 25, 133))
				strokeRect(screen, cardRect, menuGold)
				drawDiamond(screen, float32(innerX-8), float32(y+rowH/2), 6, menuGold)
			} else {
				fillRect(screen, cardRect, nrgba(8, 4, 2, 60))
				if r.cardAction != nil && image.Pt(mx, my).In(cardRect) {
					fillRect(screen, cardRect, nrgba(255, 232, 175, 16))
				}
				drawDivider(screen, innerX, innerX+innerW, y+rowH-1, nrgba(221, 179, 107, 90))
			}
			tx := innerX + 18
			if r.icon >= portraitIcon {
				size := min(108, rowH-4)
				py := y + (rowH-size)/2
				strokeRect(screen, image.Rect(innerX+11, py-1, innerX+13+size, py+size+1), colorBrass)
				id := int(r.icon - portraitIcon)
				if id == gs.face(gs.company.Command.ID) || ViewType == world.ViewTypeCreator {
					fillRect(screen, image.Rect(innerX+10, py-2, innerX+14+size, py+size+2), menuGold)
				}
				gs.drawPortrait(screen, id, innerX+12, py, size)
				tx += size + 8
			} else if r.icon != 0 {
				size := min(50, rowH-8)
				r.icon.draw(screen, innerX+12, y+(rowH-size)/2, size)
				tx += size + 8
			} else if len(r.quoteLines) == 0 && r.accentColor != nil {
				drawDiamond(screen, float32(innerX+4), float32(y+rowH/2), 4, r.accentColor)
			}
			switch {
			case len(r.quoteLines) > 0:
				qf := gfx.FaceTitle()
				lineH := 34
				totalH := len(r.quoteLines) * lineH
				startY := y + (rowH-totalH)/2
				for i, line := range r.quoteLines {
					drawTextCentered(screen, line, innerX+innerW/2, startY+i*lineH, qf, colorText)
				}
			case r.subtext != "":
				hf := gfx.FaceTitle()
				if gs.scenicPage() || r.icon >= portraitIcon {
					hf = menuLabel
				} else if ViewType == world.ViewTypeLog && gfx.TextWidthFace(r.text, hf) > cardRect.Max.X-tx {
					hf = gfx.FaceHeading()
				}
				hh := gfx.TextHeightFace(hf)
				mid := y + rowH/2
				if r.detail != "" {
					mid -= 13
				}
				headY := mid - 13 - hh/2
				drawTextFace(screen, r.text, tx, headY, hf, colorHeading)
				if r.badge != "" {
					tw := gfx.TextWidthFace(r.text, hf)
					bg := r.badgeBg
					if bg == nil {
						bg = colorPrimaryBg
					}
					ed := r.badgeEdge
					if ed == nil {
						ed = colorBrass
					}
					fg := r.badgeColor
					if fg == nil {
						fg = colorBrassBright
					}
					pillH := gfx.TextHeightFace(gfx.FaceHeading()) + 6
					pillY := headY + (hh-pillH)/2
					drawPill(screen, r.badge, tx+tw+10, pillY, bg, ed, fg)
				}
				subF := gfx.FaceBody()
				if r.italic {
					subF = gfx.FaceItalic()
				}
				drawTextFace(screen, r.subtext, tx, mid+4, subF, colorText)
				if r.detail != "" {
					drawTextFace(screen, r.detail, tx, y+rowH-34, gfx.FaceHeading(), menuGold)
				}
			default:
				f := gfx.FaceBody()
				c := colorText
				if r.heading {
					f = gfx.FaceHeading()
					c = colorHeading
				} else if r.italic {
					f = gfx.FaceItalic()
				} else if r.dim {
					c = colorTextMuted
				}
				drawTextFace(screen, r.text, tx, y+(rowH-gfx.TextHeightFace(f))/2, f, c)
			}

		case rowKeycap:
			if r.keycap != "" {
				drawMenuKey(screen, r.keycap, innerX, y+rowH/2, true)
				drawTextFace(screen, r.desc, innerX+106, y+(rowH-gfx.TextHeightFace(gfx.FaceBody()))/2, gfx.FaceBody(), colorText)
			} else {
				drawTextFace(screen, r.desc, innerX+106, y+(rowH-gfx.TextHeightFace(gfx.FaceBody()))/2, gfx.FaceBody(), colorTextMuted)
			}

		case rowKPI:
			n := len(r.kpis)
			if n > 0 {
				gap := 10
				cellW := (innerW - gap*(n-1)) / n
				for i, k := range r.kpis {
					cr := image.Rect(innerX+i*(cellW+gap), y, innerX+i*(cellW+gap)+cellW, y+rowH)
					drawDivider(screen, cr.Min.X, cr.Max.X, cr.Max.Y, colorBrassDim)
					drawTextFace(screen, k.label, cr.Min.X+12, cr.Min.Y+8, gfx.FaceMedium(), colorTextMuted)
					vc := k.color
					if vc == nil {
						vc = colorText
					}
					val := truncateText(k.value, cellW-24, gfx.FaceTitle())
					drawTextFace(screen, val, cr.Min.X+12, cr.Min.Y+25, gfx.FaceTitle(), vc)
				}
			}

		case rowMorale:
			meter := image.Rect(innerX, y, innerX+innerW, y+10)
			fill := colorGood
			if gs.stores.Morale < lowMorale {
				fill = colorDanger
			}
			drawProgressBar(screen, meter, float64(gs.stores.Morale)/100, fill)
			cut := innerX + innerW*lowMorale/100
			fillRect(screen, image.Rect(cut-1, y-2, cut+1, y+12), menuGold)
		case rowSpacer:
			// Empty vertical breathing room.

		default:
			if r.text != "" {
				f := gfx.FaceBody()
				c := colorText
				switch {
				case r.heading:
					f = gfx.FaceHeading()
					c = colorHeading
				case r.italic:
					f = gfx.FaceItalic()
					c = colorText
				case r.dim:
					f = gfx.FaceBody()
					c = colorTextMuted
				}
				drawTextFace(screen, r.text, innerX, y+(rowH-gfx.TextHeightFace(f))/2, f, c)
			}
		}
		y += overlayRowHeight(r)
	}

	// Draw authoritative overlay buttons directly from gs.buttons (single source of
	// truth for geometry and hover state).
	guide := false
	creator := ViewType == world.ViewTypeCreator && !gs.creator.editingName
	left, right := actionBarRect.Min.X, actionBarRect.Max.X
	for _, b := range gs.buttons {
		if b.rect.Overlaps(actionBarRect) {
			if b.rect.Max.X > actionBarRect.Max.X-50 {
				right = min(right, b.rect.Min.X)
			} else {
				left = max(left, b.rect.Max.X)
			}
		}
		focused := b.rect == gs.menuFocus
		if (creator || gs.actionFocusPage()) && !b.rect.Overlaps(actionBarRect) {
			name, key, _ := splitButtonLabel(b.label)
			b.hovered = b.hovered && (creator || gs.menuFocus.Empty())
			defaultEnter := creator
			if key != "←" && key != "→" && key != "↑" && key != "↓" && !strings.HasPrefix(key, "Esc") && !(defaultEnter && key == "Enter" && gs.menuFocus.Empty()) {
				guide = true
				yard := ViewType == world.ViewTypeDock && gs.dockPage == dockPageShipwright
				if !yard && !focused && ViewType != world.ViewTypeCrew && (!b.hovered || key == "Enter") {
					b.label = name
				}
			}
		}
		gs.drawMenuButton(screen, b)
		if focused {
			strokeRect(screen, b.rect.Inset(-1), colorHeadingNeedle)
			strokeRect(screen, b.rect, colorHeadingNeedle)
		}
	}
	if guide {
		hint := gs.focusHint()
		if gs.activeNotice() != hint && gfx.TextWidthFace(hint, gfx.FaceMedium())+16 <= right-left {
			drawTextCentered(screen, hint, (left+right)/2, actionBarRect.Min.Y+24, gfx.FaceMedium(), menuGold)
		}
	}
}

// hailOverlayScreen shows what a hailed ship has to say.
func (gs *GameState) hailOverlayScreen() overlayScreen {
	p := gs.hailData
	badge := "Trader"
	detail := "“Fair winds, Captain! What brings you alongside?”"
	manifest := []kpiCell{
		{label: "BOUND FOR", value: p.Dest, color: colorHeading},
		{label: "IN THE HOLD", value: p.Cargo, color: colorText},
	}
	ships := gs.nearbyShips()
	for i, ship := range ships {
		if ship.GetID() == p.NpcID {
			badge = ship.GetFlag() + " merchant"
			if ship.Mixed() {
				manifest = manifest[:1]
				for g, units := range ship.Manifest() {
					if units > 0 {
						manifest = append(manifest, kpiCell{label: strings.ToUpper(economy.Good(g).Label()), value: crates(units), color: colorText})
					}
				}
				if c := ship.Parcel(); c.Space() > 0 {
					manifest = append(manifest, kpiCell{label: "UNDER SEAL", value: sentence(c.Kind), color: colorBrass})
				}
			}
			if quote, ok := gs.prizeQuote(ship); ok {
				manifest = append(manifest, quote)
			}
			at, from := ship.GetPos(), gs.player.GetPos()
			bearing, _ := common.FacingFromDelta(at.X-from.X, at.Y-from.Y)
			detail = fmt.Sprintf("%s   ·   1 tile %s", gs.portStanding(ship.GetFlag()), common.FacingLabel(bearing))
			if gs.bountyTarget(ship.GetID()) {
				detail += fmt.Sprintf(" · %dg bounty", bountyPay)
			}
			if len(ships) > 1 {
				detail += fmt.Sprintf("    ·    Ship %d of %d", i+1, len(ships))
			}
			break
		}
	}
	rows := []overlayRow{}
	if ship := gs.hailedTrader(); ship != nil {
		// The captain's destination is already in the scene heading.
		if len(manifest) > 1 {
			rows = append(rows, overlayRow{kind: rowKPI, kpis: manifest[1:]})
		}
	} else if p.Name != "" {
		rows = append(rows,
			overlayRow{
				kind:        rowCallout,
				text:        p.Name,
				subtext:     detail,
				badge:       badge,
				icon:        shipIcon,
				badgeColor:  colorHeadingNeedle,
				badgeBg:     colorInfoBg,
				badgeEdge:   colorInfoEdge,
				accentColor: colorHeadingNeedle,
			},
			overlayRow{
				kind: rowKPI,
				kpis: manifest,
			},
		)
	} else {
		for _, line := range wrapText(p.Text(), 70) {
			rows = append(rows, overlayRow{text: line})
		}
	}
	dismiss := barLabelFor(hailKeyMap(), "Dismiss")
	if ship := gs.hailedTrader(); ship != nil {
		if ship.Response() == npc.Refused || ship.Response() == npc.ShipRefused {
			dismiss = "Withdraw (Esc)"
		}
		if gs.onRun(ship) && ship.Response() == npc.NoDemand {
			rows = append(rows,
				overlayRow{kind: rowSection, text: gs.runForecast()},
				overlayRow{kind: rowSection, text: gs.foodIssue(gs.rations()) + " A fight costs two days."},
				overlayRow{kind: rowSection, text: "“Threaten my ship or cargo and I won’t vouch for you, even if you drive off Crane.”"},
			)
		} else if c := ship.Parcel(); c.Space() > 0 && (ship.Response() == npc.NoDemand || ship.Response() == npc.Refused || ship.Response() == npc.ShipRefused) {
			terms := gs.parcelTerms(c)
			if c.Kind != economy.Wine {
				terms += " Sink the ship and the bars go down with her."
			}
			rows = append(rows, overlayRow{kind: rowSection, text: terms})
		}
		if f := gs.company.Former; f.Ship != "" && f.Ship == ship.GetID() {
			rows = append(rows, gs.company.formerGreeting())
		}
		if row, ok := gs.wordRow(ship); ok {
			rows = append(rows, row)
		} else if greeting := gs.regardGreeting(ship); greeting != "" {
			rows = append(rows, overlayRow{kind: rowSection, text: greeting})
		}
		risk := fmt.Sprintf("At −50 %s standing, their navy hunts you", ship.GetFlag())
		if gs.chaser() != nil {
			risk = "The " + gs.chaser().name() + " is after you"
		}
		rows = append(rows, overlayRow{kind: rowSection, text: fmt.Sprintf("%s    ·    Infamy %d    ·    %s", detail, gs.notoriety, risk)}, gs.demandRow(ship))
		if ship.Response() == npc.NoDemand {
			rows = append(rows, gs.shipDemandRow(ship))
		}
		if gs.canSharePrize() {
			share := fmt.Sprintf("You keep %d. Morale rises from %d to %d.", ship.ClaimLimit(&gs.hold.Cargo, false)-1, gs.stores.Morale, gs.stores.Morale+gs.shareBonus())
			if ship.TraderGood() != economy.GoodPowder && gs.needsPowder(gs.receiptFor(ship)) {
				share += " You leave the powder behind. Pym gets no proof."
			}
			rows = append(rows, overlayRow{kind: rowCallout, icon: hatIcon, text: fmt.Sprintf("Share 1 %s with the crew", ship.TraderGood().Label()), subtext: share, buttons: []overlayAction{{label: "Share", style: btnInfo, do: gs.sharePrize}}})
		}
		if ship.Response() == npc.Yielded || ship.Response() == npc.NoDemand && ship.RemembersRelease(gs.company.Command.ID) {
			rows = append(rows, gs.passageRow(ship))
		}
		if p := gs.company.Profile; (ship.Response() == npc.Refused || ship.Response() == npc.ShipRefused) && p.Scars > 0 && p.Health <= boardingInjury+officerHurt {
			rows = append(rows, overlayRow{text: gs.company.successionHint()})
		}
	}
	rows = append(rows, overlayRow{kind: rowSpacer})
	rows = append(rows, overlayRow{buttons: []overlayAction{
		{label: dismiss, style: btnGhost, do: gs.closeHail},
	}})
	return overlayScreen{
		title:    "Ship ahoy!",
		subtitle: "Alongside",
		rows:     rows,
	}
}

// currentExamineEntity is the focused entity while examining, else an empty one.
func (gs *GameState) currentExamineEntity() entities.ViewableEntity {
	if ViewType == world.ViewTypeExamine {
		return ExamineData.GetFocusedEntity()
	}
	return entities.NewEmptyViewableEntity()
}

// wrapText breaks s into lines of at most width characters on word boundaries.
func wrapText(s string, width int) []string {
	var lines []string
	line := ""
	for _, word := range splitWords(s) {
		switch {
		case word == "\n":
			lines = append(lines, line)
			line = ""
		case line == "":
			line = word
		case utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) <= width:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

// splitWords breaks s on whitespace, keeping newlines as their own tokens.
func splitWords(s string) []string {
	var words []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}

	for _, r := range s {
		switch r {
		case '\n':
			flush()
			words = append(words, "\n")
		case ' ', '\t':
			flush()
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return words
}
