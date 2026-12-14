package main

import (
	"image"
	"image/color"
	"math"
	"strings"

	"pirate-wars/cmd/gfx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// buttonStyle gives interactive controls clear visual hierarchy.
type buttonStyle int

const (
	btnDefault buttonStyle = iota
	btnPrimary             // Warm nautical brass emphasis (primary modal CTAs, Buy)
	btnSuccess             // Emerald accent (Dock/Hail ready, Sell earnings, positive actions)
	btnWarn                // Amber accent (active Pause/Resume, caution)
	btnInfo                // Sea-cyan accent (accelerated travel speed)
	btnDanger              // Muted crimson accent (Quit confirm)
	btnGhost               // Quiet secondary navigation (Back / Close)
)

// button is a tap-friendly text button drawn by the Ebiten UI.
type button struct {
	label        string
	displayLabel string // optional visual override (e.g. "Resume (Space)" while paused)
	rect         image.Rectangle
	// enabled false keeps the button on the bar but greys it out and ignores
	// taps, so an unavailable command does not reflow the row.
	enabled        bool
	disabledReason string
	hovered        bool
	style          buttonStyle
	action         func()
}

// auxHitTarget is a clickable region outside the main action bar button list
// (such as top-strip Help/Quit/Sail preset pills, banner CTAs, or full dock cards).
type auxHitTarget struct {
	rect   image.Rectangle
	action func()
}

const (
	buttonHeight         = 36
	buttonPadding        = 8
	buttonGap            = 4
	actionBarLabelHeight = 26
)

// Maritime Brass & Deep Sea Slate design system palette.
var (
	// Layered deep oceanic slate surfaces (warm-tinted, low glare).
	colorBgDeep      = color.RGBA{R: 13, G: 18, B: 26, A: 255}
	colorPanel       = color.RGBA{R: 19, G: 26, B: 37, A: 255}
	colorPanelRaised = color.RGBA{R: 26, G: 36, B: 50, A: 255}
	colorPanelWell   = color.RGBA{R: 14, G: 20, B: 29, A: 255}
	colorModalBg     = color.RGBA{R: 21, G: 29, B: 41, A: 255}
	colorModalHeader = color.RGBA{R: 28, G: 38, B: 54, A: 255}
	colorRowStripe   = color.RGBA{R: 25, G: 34, B: 48, A: 255}
	colorScrim       = color.NRGBA{R: 8, G: 12, B: 19, A: 185}

	// Borders & nautical brass trim.
	colorPanelEdge   = color.RGBA{R: 52, G: 68, B: 90, A: 255}
	colorSubtleEdge  = color.RGBA{R: 38, G: 52, B: 70, A: 255}
	colorBrass       = color.RGBA{R: 206, G: 168, B: 96, A: 255}
	colorBrassBright = color.RGBA{R: 240, G: 210, B: 134, A: 255}
	colorBrassDim    = color.RGBA{R: 122, G: 100, B: 60, A: 255}

	// Warm parchment typography hierarchy (high contrast, easy on the eyes).
	colorText      = color.RGBA{R: 240, G: 234, B: 220, A: 255}
	colorTextMuted = color.RGBA{R: 174, G: 188, B: 208, A: 255}
	colorTextDim   = color.RGBA{R: 144, G: 158, B: 180, A: 255}
	colorHeading   = color.RGBA{R: 240, G: 210, B: 130, A: 255}
	colorNoticeBg  = color.NRGBA{R: 18, G: 25, B: 37, A: 242}

	// Semantic accents.
	colorGood       = color.RGBA{R: 96, G: 216, B: 156, A: 255}
	colorGoodBg     = color.RGBA{R: 22, G: 54, B: 44, A: 255}
	colorGoodEdge   = color.RGBA{R: 72, G: 170, B: 122, A: 255}
	colorWarn       = color.RGBA{R: 244, G: 180, B: 92, A: 255}
	colorWarnBg     = color.RGBA{R: 56, G: 40, B: 21, A: 255}
	colorWarnEdge   = color.RGBA{R: 190, G: 132, B: 58, A: 255}
	colorDanger     = color.RGBA{R: 238, G: 116, B: 120, A: 255}
	colorDangerBg   = color.RGBA{R: 58, G: 26, B: 31, A: 255}
	colorDangerEdge = color.RGBA{R: 180, G: 78, B: 84, A: 255}
	colorInfoBg     = color.RGBA{R: 20, G: 49, B: 63, A: 255}
	colorInfoEdge   = color.RGBA{R: 80, G: 182, B: 210, A: 255}

	// Button surface tokens.
	colorButton          = color.RGBA{R: 34, G: 47, B: 64, A: 255}
	colorButtonEdge      = color.RGBA{R: 70, G: 90, B: 118, A: 255}
	colorButtonHover     = color.RGBA{R: 47, G: 65, B: 90, A: 255}
	colorButtonHoverEdge = color.RGBA{R: 142, G: 170, B: 206, A: 255}
	colorButtonOff       = color.RGBA{R: 22, G: 30, B: 41, A: 255}
	colorButtonOffEdge   = color.RGBA{R: 44, G: 56, B: 74, A: 255}
	colorTextOff         = color.RGBA{R: 118, G: 132, B: 152, A: 255}

	colorPrimaryBg        = color.RGBA{R: 64, G: 52, B: 29, A: 255}
	colorPrimaryHoverBg   = color.RGBA{R: 86, G: 69, B: 38, A: 255}
	colorPrimaryEdge      = color.RGBA{R: 200, G: 162, B: 88, A: 255}
	colorPrimaryHoverEdge = color.RGBA{R: 240, G: 210, B: 134, A: 255}

	colorGoodHoverBg   = color.RGBA{R: 30, G: 72, B: 58, A: 255}
	colorWarnHoverBg   = color.RGBA{R: 76, G: 54, B: 28, A: 255}
	colorInfoHoverBg   = color.RGBA{R: 28, G: 66, B: 85, A: 255}
	colorDangerHoverBg = color.RGBA{R: 82, G: 36, B: 42, A: 255}

	colorKeycapBg   = color.NRGBA{R: 13, G: 19, B: 28, A: 232}
	colorKeycapEdge = color.RGBA{R: 68, G: 85, B: 110, A: 255}
	colorKeycapText = color.RGBA{R: 208, G: 220, B: 236, A: 255}
)

// nrgba returns a non-premultiplied color so alpha-blended strokes and fills
// composite smoothly in Ebiten without additive brightening.
func nrgba(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

// fillRect paints a solid rectangle.
func fillRect(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	if r.Empty() {
		return
	}
	vector.DrawFilledRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}

// strokeRect outlines a rectangle with a one-pixel border.
func strokeRect(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	if r.Empty() {
		return
	}
	vector.StrokeRect(dst, float32(r.Min.X)+0.5, float32(r.Min.Y)+0.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, c, false)
}

// roundedRectPath builds a closed clockwise rounded-rectangle vector path.
func roundedRectPath(r image.Rectangle, radius float32) *vector.Path {
	return roundedRectPathFloat(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), radius)
}

func roundedRectPathFloat(x0, y0, x1, y1, radius float32) *vector.Path {
	w := x1 - x0
	h := y1 - y0
	if radius > w/2 {
		radius = w / 2
	}
	if radius > h/2 {
		radius = h / 2
	}
	if radius < 0 {
		radius = 0
	}
	var p vector.Path
	p.MoveTo(x0+radius, y0)
	p.LineTo(x1-radius, y0)
	p.Arc(x1-radius, y0+radius, radius, -math.Pi/2, 0, vector.Clockwise)
	p.LineTo(x1, y1-radius)
	p.Arc(x1-radius, y1-radius, radius, 0, math.Pi/2, vector.Clockwise)
	p.LineTo(x0+radius, y1)
	p.Arc(x0+radius, y1-radius, radius, math.Pi/2, math.Pi, vector.Clockwise)
	p.LineTo(x0, y0+radius)
	p.Arc(x0+radius, y0+radius, radius, math.Pi, 3*math.Pi/2, vector.Clockwise)
	p.Close()
	return &p
}

// fillRoundedRect paints a smooth antialiased rounded rectangle.
func fillRoundedRect(dst *ebiten.Image, r image.Rectangle, radius float32, c color.Color) {
	if r.Empty() {
		return
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, roundedRectPath(r, radius), nil, op)
}

// strokeRoundedRect strokes a smooth antialiased rounded rectangle border.
func strokeRoundedRect(dst *ebiten.Image, r image.Rectangle, radius, width float32, c color.Color) {
	if r.Empty() {
		return
	}
	inset := width / 2
	p := roundedRectPathFloat(
		float32(r.Min.X)+inset,
		float32(r.Min.Y)+inset,
		float32(r.Max.X)-inset,
		float32(r.Max.Y)-inset,
		radius,
	)
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, p, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, op)
}

// drawDropShadow paints a soft layered shadow beneath floating panels and banners.
func drawDropShadow(dst *ebiten.Image, r image.Rectangle, radius float32) {
	layers := []struct {
		expand int
		dy     int
		alpha  uint8
	}{
		{expand: 10, dy: 6, alpha: 28},
		{expand: 6, dy: 4, alpha: 42},
		{expand: 2, dy: 2, alpha: 65},
	}
	for _, l := range layers {
		sr := image.Rect(r.Min.X-l.expand, r.Min.Y-l.expand+l.dy, r.Max.X+l.expand, r.Max.Y+l.expand+l.dy)
		fillRoundedRect(dst, sr, radius+float32(l.expand)/2, nrgba(3, 6, 11, l.alpha))
	}
}

// drawCard renders an elevated slate-navy surface with a subtle top bevel sheen.
func drawCard(dst *ebiten.Image, r image.Rectangle, radius float32, bg, edge color.Color) {
	fillRoundedRect(dst, r, radius, bg)
	if r.Dx() > int(radius*2)+4 {
		vector.StrokeLine(dst,
			float32(r.Min.X)+radius, float32(r.Min.Y)+1.5,
			float32(r.Max.X)-radius, float32(r.Min.Y)+1.5,
			1, nrgba(255, 245, 220, 22), false)
	}
	strokeRoundedRect(dst, r, radius, 1, edge)
}

// drawDivider paints a crisp 1px horizontal hairline.
func drawDivider(dst *ebiten.Image, x0, x1, y int, c color.Color) {
	vector.StrokeLine(dst, float32(x0), float32(y)+0.5, float32(x1), float32(y)+0.5, 1, c, false)
}

// drawText draws one line of UI text with the default body face.
func drawText(dst *ebiten.Image, s string, x, y int, c color.Color) {
	drawTextFace(dst, s, x, y, gfx.Face(), c)
}

// drawTextFace draws one line of UI text with the given face at (x, y).
func drawTextFace(dst *ebiten.Image, s string, x, y int, f text.Face, c color.Color) {
	if s == "" {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

// drawTextRight draws one line of UI text right-aligned to rightX.
func drawTextRight(dst *ebiten.Image, s string, rightX, y int, f text.Face, c color.Color) {
	w := gfx.TextWidthFace(s, f)
	drawTextFace(dst, s, rightX-w, y, f, c)
}

// drawTextCentered draws one line of UI text horizontally centered around cx.
func drawTextCentered(dst *ebiten.Image, s string, cx, y int, f text.Face, c color.Color) {
	w := gfx.TextWidthFace(s, f)
	drawTextFace(dst, s, cx-w/2, y, f, c)
}

// drawTextBlock draws multi-line text and returns the y below the last line.
func drawTextBlock(dst *ebiten.Image, s string, x, y int, c color.Color) int {
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		drawText(dst, line, x, y, c)
		y += gfx.LineHeight
	}
	return y
}

// truncateText shortens s with an ellipsis if it exceeds maxW pixels in face f.
func truncateText(s string, maxW int, f text.Face) string {
	if gfx.TextWidthFace(s, f) <= maxW {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + "…"
		if gfx.TextWidthFace(cand, f) <= maxW {
			return cand
		}
	}
	return "…"
}

// wrapTextPixels breaks s into lines that each fit within maxW pixels in face f.
func wrapTextPixels(s string, maxW int, f text.Face) []string {
	var lines []string
	cur := ""
	for _, word := range splitWords(s) {
		switch {
		case word == "\n":
			lines = append(lines, cur)
			cur = ""
		case cur == "":
			cur = word
		case gfx.TextWidthFace(cur+" "+word, f) <= maxW:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// drawPill draws a rounded status pill and returns its total width.
func drawPill(dst *ebiten.Image, label string, x, y int, bg, edge, fg color.Color) int {
	f := gfx.FaceMicro()
	tw := gfx.TextWidthFace(label, f)
	th := gfx.TextHeightFace(f)
	padX := 8
	h := th + 6
	w := tw + padX*2
	r := image.Rect(x, y, x+w, y+h)
	fillRoundedRect(dst, r, float32(h)/2, bg)
	strokeRoundedRect(dst, r, float32(h)/2, 1, edge)
	drawTextFace(dst, label, x+padX, y+(h-th)/2, f, fg)
	return w
}

// drawKeycap renders a compact recessed keyboard shortcut badge and returns its width.
func drawKeycap(dst *ebiten.Image, keyText string, x, y int, enabled bool) int {
	f := gfx.FaceKeycap()
	tw := gfx.TextWidthFace(keyText, f)
	th := gfx.TextHeightFace(f)
	padX := 5
	w := tw + padX*2
	h := th + 4
	bg := color.Color(colorKeycapBg)
	edge := color.Color(colorKeycapEdge)
	fg := color.Color(colorKeycapText)
	if !enabled {
		bg = nrgba(15, 20, 28, 180)
		edge = colorButtonOffEdge
		fg = colorTextOff
	}
	r := image.Rect(x, y, x+w, y+h)
	fillRoundedRect(dst, r, 4, bg)
	strokeRoundedRect(dst, r, 4, 1, edge)
	drawTextFace(dst, keyText, x+padX, y+(h-th)/2, f, fg)
	return w
}

// drawProgressBar draws a sleek rounded bar filled to frac in [0, 1].
func drawProgressBar(dst *ebiten.Image, r image.Rectangle, frac float64, fill color.Color) {
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	rad := float32(r.Dy()) / 2
	fillRoundedRect(dst, r, rad, colorPanelWell)
	strokeRoundedRect(dst, r, rad, 1, colorSubtleEdge)
	fillW := int(math.Round(float64(r.Dx()-2) * frac))
	if fillW >= 3 {
		fr := image.Rect(r.Min.X+1, r.Min.Y+1, r.Min.X+1+fillW, r.Max.Y-1)
		fillRoundedRect(dst, fr, rad, fill)
	}
}

// drawCoinIcon draws a crisp golden doubloon pip.
func drawCoinIcon(dst *ebiten.Image, cx, cy, r float32) {
	vector.DrawFilledCircle(dst, cx, cy, r, colorBrass, true)
	vector.DrawFilledCircle(dst, cx-0.5, cy-0.5, r*0.72, colorBrassBright, true)
	vector.StrokeCircle(dst, cx, cy, r, 1, colorBrassDim, true)
}

// splitButtonLabel separates "Action (Key)" into ("Action", "Key", true) when a
// trailing parenthesized shortcut is present.
func splitButtonLabel(label string) (name, keys string, ok bool) {
	if !strings.HasSuffix(label, ")") {
		return label, "", false
	}
	idx := strings.LastIndex(label, " (")
	if idx <= 0 {
		return label, "", false
	}
	return label[:idx], label[idx+2 : len(label)-1], true
}

// buttonContentWidth measures the exact rendered pixel width of a button's label,
// accounting for the separate FaceButton text and FaceKeycap badge when split.
func buttonContentWidth(label string) int {
	f := gfx.FaceButton()
	if name, keys, ok := splitButtonLabel(label); ok {
		kf := gfx.FaceKeycap()
		nw := gfx.TextWidthFace(name, f)
		kw := gfx.TextWidthFace(keys, kf) + 8
		return nw + 5 + kw
	}
	return gfx.TextWidthFace(label, f)
}

// buttonPalette resolves the fill, border, and text color for a button's style and state.
func buttonPalette(b button) (fill, edge, fg color.Color) {
	if !b.enabled {
		return colorButtonOff, colorButtonOffEdge, colorTextOff
	}
	switch b.style {
	case btnPrimary:
		if b.hovered {
			return colorPrimaryHoverBg, colorPrimaryHoverEdge, colorBrassBright
		}
		return colorPrimaryBg, colorPrimaryEdge, colorHeading
	case btnSuccess:
		if b.hovered {
			return colorGoodHoverBg, colorGood, colorText
		}
		return colorGoodBg, colorGoodEdge, colorGood
	case btnWarn:
		if b.hovered {
			return colorWarnHoverBg, colorWarn, colorText
		}
		return colorWarnBg, colorWarnEdge, colorWarn
	case btnInfo:
		if b.hovered {
			return colorInfoHoverBg, colorHeadingNeedle, colorText
		}
		return colorInfoBg, colorInfoEdge, colorHeadingNeedle
	case btnDanger:
		if b.hovered {
			return colorDangerHoverBg, colorDanger, colorText
		}
		return colorDangerBg, colorDangerEdge, colorDanger
	case btnGhost:
		if b.hovered {
			return colorButton, colorButtonEdge, colorText
		}
		return colorPanelRaised, colorSubtleEdge, colorTextMuted
	default:
		if b.hovered {
			return colorButtonHover, colorButtonHoverEdge, colorText
		}
		return colorButton, colorButtonEdge, colorText
	}
}

// drawButton renders a rounded beveled button with balanced keycap-pill formatting.
func drawButton(dst *ebiten.Image, b button) {
	fill, edge, fg := buttonPalette(b)
	const radius = 6
	fillRoundedRect(dst, b.rect, radius, fill)
	if b.enabled {
		sheenAlpha := uint8(24)
		if b.hovered {
			sheenAlpha = 46
		}
		vector.StrokeLine(dst,
			float32(b.rect.Min.X)+radius, float32(b.rect.Min.Y)+1.5,
			float32(b.rect.Max.X)-radius, float32(b.rect.Min.Y)+1.5,
			1, nrgba(255, 248, 230, sheenAlpha), false)
	}
	strokeRoundedRect(dst, b.rect, radius, 1, edge)

	shown := b.label
	if b.displayLabel != "" {
		shown = b.displayLabel
	}

	f := gfx.FaceButton()
	th := gfx.TextHeightFace(f)
	if name, keys, ok := splitButtonLabel(shown); ok {
		kf := gfx.FaceKeycap()
		nw := gfx.TextWidthFace(name, f)
		kw := gfx.TextWidthFace(keys, kf) + 8
		gap := 5
		total := nw + gap + kw
		if total <= b.rect.Dx()-4 {
			startX := b.rect.Min.X + (b.rect.Dx()-total)/2
			ty := b.rect.Min.Y + (b.rect.Dy()-th)/2
			drawTextFace(dst, name, startX, ty, f, fg)

			kh := gfx.TextHeightFace(kf) + 4
			ky := b.rect.Min.Y + (b.rect.Dy()-kh)/2
			kr := image.Rect(startX+nw+gap, ky, startX+nw+gap+kw, ky+kh)
			kbg := color.Color(colorKeycapBg)
			kedge := color.Color(colorKeycapEdge)
			kfg := color.Color(colorKeycapText)
			if !b.enabled {
				kbg = nrgba(15, 20, 28, 175)
				kedge = colorButtonOffEdge
				kfg = colorTextOff
			} else {
				switch b.style {
				case btnSuccess:
					kedge = colorGoodEdge
					kfg = colorGood
				case btnPrimary:
					kedge = colorPrimaryEdge
					kfg = colorHeading
				case btnWarn:
					kedge = colorWarnEdge
					kfg = colorWarn
				case btnInfo:
					kedge = colorInfoEdge
					kfg = colorHeadingNeedle
				case btnDanger:
					kedge = colorDangerEdge
					kfg = colorDanger
				}
			}
			fillRoundedRect(dst, kr, 4, kbg)
			strokeRoundedRect(dst, kr, 4, 1, kedge)
			drawTextFace(dst, keys, kr.Min.X+4, kr.Min.Y+(kh-gfx.TextHeightFace(kf))/2, kf, kfg)
			return
		}
	}

	tw := gfx.TextWidthFace(shown, f)
	tx := b.rect.Min.X + (b.rect.Dx()-tw)/2
	ty := b.rect.Min.Y + (b.rect.Dy()-th)/2
	drawTextFace(dst, shown, tx, ty, f, fg)
}

// barSpec is one command's worth of action bar button.
type barSpec struct {
	label          string
	displayLabel   string
	minWidth       int // reserves stable width across dynamic label swaps (e.g. Pause/Resume)
	enabled        bool
	disabledReason string
	style          buttonStyle
	groupBreak     bool // adds a subtle visual divider gap before this button
	action         func()
}

// buttonRow lays buttons out left to right inside bounds, measuring each button's
// actual drawn width (including keycap pills) and adding subtle group spacing.
func buttonRow(bounds image.Rectangle, specs []barSpec) []button {
	buttons := make([]button, 0, len(specs))
	x := bounds.Min.X + 8
	y := bounds.Min.Y + actionBarLabelHeight + (bounds.Dy()-actionBarLabelHeight-buttonHeight)/2
	for _, spec := range specs {
		if spec.groupBreak && len(buttons) > 0 {
			x += 9
		}
		shown := spec.label
		if spec.displayLabel != "" {
			shown = spec.displayLabel
		}
		w := max(gfx.TextWidth(spec.label), buttonContentWidth(shown)) + buttonPadding*2
		if spec.minWidth > w {
			w = spec.minWidth
		}
		if x+w > bounds.Max.X-buttonGap {
			break
		}
		buttons = append(buttons, button{
			label:          spec.label,
			displayLabel:   spec.displayLabel,
			rect:           image.Rect(x, y, x+w, y+buttonHeight),
			enabled:        spec.enabled,
			disabledReason: spec.disabledReason,
			style:          spec.style,
			action:         spec.action,
		})
		x += w + buttonGap
	}
	return buttons
}

// applyHover marks the button under the pointer and switches the cursor, so a
// mouse gets the same affordance feedback the keyboard gets from the legend.
func (gs *GameState) applyHover() {
	x, y := ebiten.CursorPosition()
	shape := ebiten.CursorShapeDefault
	for i := range gs.buttons {
		b := &gs.buttons[i]
		b.hovered = x >= b.rect.Min.X && x < b.rect.Max.X && y >= b.rect.Min.Y && y < b.rect.Max.Y
		if b.hovered && b.enabled {
			shape = ebiten.CursorShapePointer
		}
	}
	if shape == ebiten.CursorShapeDefault {
		for _, aux := range gs.liveAuxTargets() {
			if x >= aux.rect.Min.X && x < aux.rect.Max.X && y >= aux.rect.Min.Y && y < aux.rect.Max.Y {
				shape = ebiten.CursorShapePointer
				break
			}
		}
	}
	ebiten.SetCursorShape(shape)
}
