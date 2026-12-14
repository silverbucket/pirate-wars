package main

import (
	"fmt"
	"image"
	"image/color"
	"unicode/utf8"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// overlayAction is one tap target inside an overlay screen.
type overlayAction struct {
	label          string
	do             func()
	disabled       bool
	disabledReason string
	style          buttonStyle
	minWidth       int // reserves stable column width across state changes (e.g. Merchant Buy/Sell)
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
)

type tableCol struct {
	x      int
	maxW   int
	text   string
	color  color.Color
	right  bool
	mono   bool
	bold   bool
	pillBg color.Color
	pillEd color.Color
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
	dim     bool
	heading bool
	italic  bool
	buttons []overlayAction

	kind        rowKind
	height      int
	striped     bool
	selected    bool
	dotColor    color.Color
	accentColor color.Color
	badge       string
	badgeColor  color.Color
	badgeBg     color.Color
	badgeEdge   color.Color
	keycap      string
	desc        string
	quoteLines  []string // multi-line uniform quote paragraph inside rowCallout
	cardAction  func()   // makes an entire rowCallout card clickable
	cols        []tableCol
	kpis        []kpiCell
}

type overlayScreen struct {
	title    string
	subtitle string
	badge    string
	rows     []overlayRow
}

const (
	overlayWidth   = 680
	overlayPadding = 22
	overlayRowGap  = 6
)

// overlayRegion is the area a modal panel may use: the map viewport, stopping
// above the action bar.
func overlayRegion() image.Rectangle {
	r := viewportRect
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
		h = 22
	case rowTableRow:
		h = 44
	case rowCallout:
		switch {
		case len(r.quoteLines) > 0:
			h = max(48, 22+len(r.quoteLines)*20)
		case r.subtext != "":
			h = 62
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

// overlayLayout returns the panel rect, the rows that fit inside it, and the tap
// targets for those rows.
func (gs *GameState) overlayLayout(s overlayScreen) (image.Rectangle, []button) {
	panel, rows := gs.overlayPanel(s)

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
	// Content begins 12px below the 38px header band for balanced top/bottom rhythm.
	y := panel.Min.Y + overlayPadding + gfx.LineHeight + overlayRowGap + 4
	for _, r := range rows {
		rowH := overlayRowHeight(r) - overlayRowGap
		btnY := y + (rowH-buttonHeight)/2
		if btnY < y {
			btnY = y
		}

		if r.text == "" && r.kind == rowNormal && len(r.buttons) > 0 {
			widths := make([]int, len(r.buttons))
			totalW := 0
			for i, b := range r.buttons {
				w := max(gfx.TextWidth(b.label), buttonContentWidth(b.label)) + buttonPadding*2 + 12
				if len(r.buttons) == 1 && w < 220 {
					w = 220
				} else if len(r.buttons) > 1 && w < 140 {
					w = 140
				}
				widths[i] = w
				totalW += w
			}
			totalW += (len(r.buttons) - 1) * 10
			x := panel.Min.X + (panel.Dx()-totalW)/2
			for i, b := range r.buttons {
				rect := image.Rect(x, btnY, x+widths[i], btnY+buttonHeight)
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
			for i := len(r.buttons) - 1; i >= 0; i-- {
				b := r.buttons[i]
				w := max(gfx.TextWidth(b.label), buttonContentWidth(b.label)) + buttonPadding*2 + 8
				if r.kind == rowCallout && w < 138 {
					// Uniform right-aligned CTA column on dock & service cards.
					w = 138
				} else if r.kind == rowTableRow && tableColWidths[i] > 0 {
					w = tableColWidths[i]
				} else if w < 66 {
					w = 66
				}
				rect := image.Rect(x-w, btnY, x, btnY+buttonHeight)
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
		}
		y += overlayRowHeight(r)
	}
	return panel, buttons
}

// overlayCardTargets returns clickable full-card regions for interactive callout rows.
func (gs *GameState) overlayCardTargets(s overlayScreen) []auxHitTarget {
	panel, rows := gs.overlayPanel(s)
	innerX := panel.Min.X + overlayPadding
	innerW := panel.Dx() - overlayPadding*2
	y := panel.Min.Y + overlayPadding + gfx.LineHeight + overlayRowGap + 4
	var out []auxHitTarget
	for _, r := range rows {
		rowH := overlayRowHeight(r) - overlayRowGap
		if r.kind == rowCallout && r.cardAction != nil {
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
	if availW := region.Dx() - 40; availW > 200 && w > availW {
		w = availW
	}

	panel := image.Rect(0, 0, w, height).
		Add(image.Point{
			X: region.Min.X + (region.Dx()-w)/2,
			Y: region.Min.Y + (region.Dy()-height)/2,
		})
	return panel, rows
}

func (gs *GameState) currentOverlayScreen() overlayScreen {
	switch ViewType {
	case world.ViewTypeLoss:
		return gs.lossScreen()
	case world.ViewTypeVoyage:
		return gs.voyageScreen()
	case world.ViewTypeLog:
		return gs.logScreen()
	case world.ViewTypeDock:
		return gs.dockOverlayScreen()
	case world.ViewTypeHail:
		return gs.hailOverlayScreen()
	case world.ViewTypeHelp:
		return gs.helpOverlayScreen()
	case world.ViewTypeQuitConfirm:
		return gs.quitConfirmScreen()
	default:
		return overlayScreen{}
	}
}

// drawOverlay paints the atmospheric scrim, framed maritime modal panel, structured rows, and interactive buttons.
func (gs *GameState) drawOverlay(screen *ebiten.Image) {
	s := gs.currentOverlayScreen()
	if s.title == "" && len(s.rows) == 0 {
		return
	}
	fillRect(screen, overlayRegion(), colorScrim)

	panel, rows := gs.overlayPanel(s)
	mx, my := ebiten.CursorPosition()

	// Layered shadow + nautical brass-trimmed modal body.
	drawDropShadow(screen, panel, 10)
	fillRoundedRect(screen, panel, 10, colorModalBg)

	// Distinct elevated header band (38px tall -> clean 12px gap before first row).
	headerH := 38
	headerRect := image.Rect(panel.Min.X+1, panel.Min.Y+1, panel.Max.X-1, panel.Min.Y+headerH)
	fillRoundedRect(screen, headerRect, 9, colorModalHeader)
	fillRect(screen, image.Rect(headerRect.Min.X, headerRect.Max.Y-8, headerRect.Max.X, headerRect.Max.Y), colorModalHeader)
	drawDivider(screen, panel.Min.X+1, panel.Max.X-1, headerRect.Max.Y, colorBrassDim)

	strokeRoundedRect(screen, panel, 10, 1.5, colorBrass)

	// Title + optional subtitle + right-aligned header badge.
	titleF := gfx.FaceTitle()
	titleH := gfx.TextHeightFace(titleF)
	titleY := panel.Min.Y + (headerH-titleH)/2
	drawTextFace(screen, s.title, panel.Min.X+overlayPadding, titleY, titleF, colorBrassBright)
	if s.subtitle != "" {
		tw := gfx.TextWidthFace(s.title, titleF)
		subF := gfx.FaceSmall()
		subY := panel.Min.Y + (headerH-gfx.TextHeightFace(subF))/2 + 1
		drawTextFace(screen, "·  "+s.subtitle, panel.Min.X+overlayPadding+tw+10, subY, subF, colorTextMuted)
	}
	if s.badge != "" {
		bf := gfx.FaceMonoBold()
		bw := gfx.TextWidthFace(s.badge, bf) + 18
		bh := gfx.TextHeightFace(bf) + 6
		bx := panel.Max.X - overlayPadding - bw
		by := panel.Min.Y + (headerH-bh)/2
		br := image.Rect(bx, by, bx+bw, by+bh)
		fillRoundedRect(screen, br, 6, colorPanelWell)
		strokeRoundedRect(screen, br, 6, 1, colorPanelEdge)
		drawTextFace(screen, s.badge, bx+9, by+(bh-gfx.TextHeightFace(bf))/2, bf, colorHeading)
	}

	innerX := panel.Min.X + overlayPadding
	innerW := panel.Dx() - overlayPadding*2
	y := panel.Min.Y + overlayPadding + gfx.LineHeight + overlayRowGap + 4

	for _, r := range rows {
		rowH := overlayRowHeight(r) - overlayRowGap
		switch r.kind {
		case rowSection:
			drawTextFace(screen, r.text, innerX, y+4, gfx.FaceMicro(), colorBrass)
			tw := gfx.TextWidthFace(r.text, gfx.FaceMicro())
			drawDivider(screen, innerX+tw+10, innerX+innerW, y+10, colorSubtleEdge)

		case rowTableHeader:
			drawDivider(screen, innerX, innerX+innerW, y+rowH-2, colorPanelEdge)
			hf := gfx.FaceMicro()
			hy := y + (rowH-gfx.TextHeightFace(hf))/2 - 1
			for _, col := range r.cols {
				if col.right {
					drawTextRight(screen, col.text, innerX+col.x, hy, hf, colorTextDim)
				} else {
					drawTextFace(screen, col.text, innerX+col.x, hy, hf, colorTextDim)
				}
			}

		case rowTableRow:
			rowRect := image.Rect(innerX, y, innerX+innerW, y+rowH)
			bg := colorPanelWell
			edge := colorSubtleEdge
			if r.striped {
				bg = colorRowStripe
			}
			if r.selected {
				bg = color.RGBA{R: 30, G: 42, B: 58, A: 255}
				edge = colorBrass
			}
			fillRoundedRect(screen, rowRect, 6, bg)
			strokeRoundedRect(screen, rowRect, 6, 1, edge)
			if r.selected {
				fillRoundedRect(screen, image.Rect(rowRect.Min.X+1, rowRect.Min.Y+5, rowRect.Min.X+4, rowRect.Max.Y-5), 1.5, colorBrassBright)
			}
			if r.dotColor != nil {
				vector.DrawFilledCircle(screen, float32(innerX+16), float32(y+rowH/2), 4.2, r.dotColor, true)
			}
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
				if col.pillBg != nil {
					pw := gfx.TextWidthFace(txt, f) + 14
					ph := th + 6
					px := innerX + col.x
					if col.right {
						px -= pw
					}
					pr := image.Rect(px, y+(rowH-ph)/2, px+pw, y+(rowH+ph)/2)
					fillRoundedRect(screen, pr, 5, col.pillBg)
					if col.pillEd != nil {
						strokeRoundedRect(screen, pr, 5, 1, col.pillEd)
					}
					drawTextFace(screen, txt, px+7, pr.Min.Y+(ph-th)/2, f, c)
				} else if col.right {
					drawTextRight(screen, txt, innerX+col.x, ty, f, c)
				} else {
					drawTextFace(screen, txt, innerX+col.x, ty, f, c)
				}
			}

		case rowCallout:
			cardRect := image.Rect(innerX, y, innerX+innerW, y+rowH)
			accent := r.accentColor
			if accent == nil {
				accent = colorBrass
			}
			cardBg := colorPanelRaised
			cardEdge := colorPanelEdge
			if r.cardAction != nil && mx >= cardRect.Min.X && mx < cardRect.Max.X && my >= cardRect.Min.Y && my < cardRect.Max.Y {
				cardBg = color.RGBA{R: 32, G: 44, B: 62, A: 255}
				cardEdge = colorBrassDim
			}
			drawCard(screen, cardRect, 7, cardBg, cardEdge)
			fillRoundedRect(screen, image.Rect(cardRect.Min.X+1, cardRect.Min.Y+5, cardRect.Min.X+4, cardRect.Max.Y-5), 1.5, accent)

			tx := innerX + 14
			switch {
			case len(r.quoteLines) > 0:
				qf := gfx.FaceItalic()
				lineH := 20
				totalH := len(r.quoteLines) * lineH
				startY := y + (rowH-totalH)/2
				for i, line := range r.quoteLines {
					drawTextFace(screen, line, tx, startY+i*lineH, qf, colorText)
				}
			case r.subtext != "":
				hf := gfx.FaceHeading()
				hh := gfx.TextHeightFace(hf)
				headY := y + 10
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
					pillH := gfx.TextHeightFace(gfx.FaceMicro()) + 6
					pillY := headY + (hh-pillH)/2
					drawPill(screen, r.badge, tx+tw+10, pillY, bg, ed, fg)
				}
				subF := gfx.FaceSmall()
				if r.italic {
					subF = gfx.FaceItalic()
				}
				drawTextFace(screen, r.subtext, tx, y+34, subF, colorTextMuted)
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
				kh := gfx.TextHeightFace(gfx.FaceKeycap()) + 4
				drawKeycap(screen, r.keycap, innerX, y+(rowH-kh)/2, true)
				drawTextFace(screen, r.desc, innerX+106, y+(rowH-gfx.TextHeightFace(gfx.FaceSmall()))/2, gfx.FaceSmall(), colorText)
			} else {
				drawTextFace(screen, r.desc, innerX+106, y+(rowH-gfx.TextHeightFace(gfx.FaceSmall()))/2, gfx.FaceSmall(), colorTextMuted)
			}

		case rowKPI:
			n := len(r.kpis)
			if n > 0 {
				gap := 10
				cellW := (innerW - gap*(n-1)) / n
				for i, k := range r.kpis {
					cr := image.Rect(innerX+i*(cellW+gap), y, innerX+i*(cellW+gap)+cellW, y+rowH)
					drawCard(screen, cr, 7, colorPanelWell, colorSubtleEdge)
					drawTextFace(screen, k.label, cr.Min.X+12, cr.Min.Y+8, gfx.FaceMicro(), colorTextDim)
					vc := k.color
					if vc == nil {
						vc = colorText
					}
					val := truncateText(k.value, cellW-24, gfx.FaceTitle())
					drawTextFace(screen, val, cr.Min.X+12, cr.Min.Y+25, gfx.FaceTitle(), vc)
				}
			}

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
					f = gfx.FaceSmall()
					c = colorTextMuted
				}
				drawTextFace(screen, r.text, innerX, y+(rowH-gfx.TextHeightFace(f))/2, f, c)
			}
		}
		y += overlayRowHeight(r)
	}

	// Draw authoritative overlay buttons directly from gs.buttons (single source of
	// truth for geometry and hover state).
	for _, b := range gs.buttons {
		if !b.rect.Overlaps(actionBarRect) {
			drawButton(screen, b)
		}
	}
}

// hailOverlayScreen shows what a hailed ship has to say.
func (gs *GameState) hailOverlayScreen() overlayScreen {
	p := gs.hailData
	detail := "Hailing across the water — cargo and port of call declared"
	ships := gs.nearbyShips()
	for i, ship := range ships {
		if ship.GetID() == p.NpcID {
			at, from := ship.GetPos(), gs.player.GetPos()
			bearing, _ := common.FacingFromDelta(at.X-from.X, at.Y-from.Y)
			detail = fmt.Sprintf("Alongside · 1 tile %s", common.FacingLabel(bearing))
			if len(ships) > 1 {
				detail += fmt.Sprintf("    ·    Ship %d of %d", i+1, len(ships))
			}
			break
		}
	}
	rows := []overlayRow{}
	if p.Name != "" {
		rows = append(rows,
			overlayRow{
				kind:        rowCallout,
				text:        p.Name,
				subtext:     detail,
				badge:       "TRADER",
				badgeColor:  colorHeadingNeedle,
				badgeBg:     colorInfoBg,
				badgeEdge:   colorInfoEdge,
				accentColor: colorHeadingNeedle,
			},
			overlayRow{
				kind: rowKPI,
				kpis: []kpiCell{
					{label: "BOUND FOR", value: p.Dest, color: colorHeading},
					{label: "CARGO MANIFEST", value: p.Cargo, color: colorText},
				},
			},
		)
	} else {
		for _, line := range wrapText(p.Text(), 70) {
			rows = append(rows, overlayRow{text: line})
		}
	}
	if ship := gs.hailedTrader(); ship != nil {
		rows = append(rows, overlayRow{kind: rowSection, text: fmt.Sprintf("YOUR HOLD   %d / %d    ·    NOTORIETY   %d", gs.hold.Cargo.Total(), gs.hold.Cargo.Capacity(), gs.notoriety)}, gs.demandRow(ship))
	}
	rows = append(rows, overlayRow{kind: rowSpacer})
	rows = append(rows, overlayRow{buttons: []overlayAction{
		{label: barLabelFor(hailKeyMap(), "Dismiss"), style: btnPrimary, do: gs.closeHail},
	}})
	return overlayScreen{
		title:    "Ship Hail",
		subtitle: "Traders alongside",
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
