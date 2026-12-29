package game

import (
	"image"
	"image/color"
	"math"
	"strings"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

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
	icon         menuIcon
	displayLabel string // optional visual override (e.g. "Resume (Space)" while paused)
	rect         image.Rectangle
	// enabled false keeps the button on the bar but greys it out and ignores
	// taps, so an unavailable command does not reflow the row.
	enabled        bool
	disabledReason string
	hint           string
	hovered        bool
	style          buttonStyle
	half           int // -1 or 1 for the left or right half of a joined tile.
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
	colorModalHeader = color.RGBA{R: 28, G: 38, B: 54, A: 255}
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

// roundedMask names a white rounded rectangle at the origin. Width zero fills it.
type roundedMask struct {
	size          image.Point
	radius, width float32
}

// Tessellating every keycap and panel edge each frame cost the browser build
// more than half its time, so draw each shape once and tint the copy.
var roundedMasks = map[roundedMask]*ebiten.Image{}

func (m roundedMask) draw(dst *ebiten.Image, at image.Point, c color.Color) {
	if m.size.X <= 0 || m.size.Y <= 0 {
		return
	}
	mask := roundedMasks[m]
	if mask == nil {
		if len(roundedMasks) >= 512 { // Bars that grow make a new shape per pixel.
			for _, old := range roundedMasks {
				old.Deallocate()
			}
			clear(roundedMasks)
		}
		mask = ebiten.NewImage(m.size.X, m.size.Y)
		op := &vector.DrawPathOptions{AntiAlias: true}
		if m.width == 0 {
			vector.FillPath(mask, roundedRectPath(mask.Bounds(), m.radius), nil, op)
		} else {
			inset := m.width / 2
			p := roundedRectPathFloat(inset, inset, float32(m.size.X)-inset, float32(m.size.Y)-inset, m.radius)
			vector.StrokePath(mask, p, &vector.StrokeOptions{Width: m.width, LineJoin: vector.LineJoinRound}, op)
		}
		roundedMasks[m] = mask
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(mask, op)
}

// fillRoundedRect paints a smooth antialiased rounded rectangle.
func fillRoundedRect(dst *ebiten.Image, r image.Rectangle, radius float32, c color.Color) {
	roundedMask{size: r.Size(), radius: radius}.draw(dst, r.Min, c)
}

// strokeRoundedRect strokes a smooth antialiased rounded rectangle border.
func strokeRoundedRect(dst *ebiten.Image, r image.Rectangle, radius, width float32, c color.Color) {
	roundedMask{size: r.Size(), radius: radius, width: width}.draw(dst, r.Min, c)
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

// wrapTextLines wraps s like wrapTextPixels but keeps at most n lines,
// ending the last one with an ellipsis when text is left over.
func wrapTextLines(s string, maxW, n int, f text.Face) []string {
	lines := wrapTextPixels(s, maxW, f)
	if len(lines) > n {
		lines[n-1] = truncateText(strings.Join(lines[n-1:], " "), maxW, f)
		lines = lines[:n]
	}
	return lines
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
	f := gfx.FaceHeading()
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

// applyHover marks the button under the pointer and switches the cursor, so a
// mouse gets the same affordance feedback the keyboard gets from the legend.
func (gs *GameState) applyHover() {
	x, y := ebiten.CursorPosition()
	if gs.atTownPage(dockPageMenu) {
		gs.pointAtTown(image.Pt(x, y))
	}
	if ViewType != world.ViewTypeCreator && !image.Pt(x, y).Sub(gs.focusPointer).In(image.Rect(-4, -4, 5, 5)) {
		gs.menuFocus = image.Rectangle{}
	}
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
	if ViewType == world.ViewTypeMiniMap {
		if gs.chartPortAt(image.Pt(x, y)) != nil {
			shape = ebiten.CursorShapePointer
		} else if image.Pt(x, y).In(gs.chartWaterBounds()) {
			shape = ebiten.CursorShapeCrosshair
		}
	}
	ebiten.SetCursorShape(shape)
}
