package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"
)

//go:embed assets/menu/*.jpg assets/menu/*.png assets/menu/*.ttf
var menuFiles embed.FS

func menuFile(name string) []byte {
	b, err := menuFiles.ReadFile("assets/menu/" + name)
	if err != nil {
		panic(err)
	}
	return b
}
func menuFont(size float64) text.Face {
	return &text.GoTextFace{Source: pirata, Size: size}
}

var (
	pirata = func() *text.GoTextFaceSource {
		f, err := text.NewGoTextFaceSource(bytes.NewReader(menuFile("PirataOne-Regular.ttf")))
		if err != nil {
			panic(err)
		}
		return f
	}()
	menuTitle   = menuFont(64)
	menuHeading = menuFont(38)
	menuCompact = menuFont(29)
	menuLabel   = menuFont(24)
	menuGold    = nrgba(255, 215, 132, 255)
	menuInk     = nrgba(5, 19, 21, 255)
	menuSheets  = map[string]*ebiten.Image{}
)

func menuImage(name string) *ebiten.Image {
	sheet := menuSheets[name]
	if sheet == nil {
		img, _, err := image.Decode(bytes.NewReader(menuFile(name)))
		if err != nil {
			panic(err)
		}
		sheet = ebiten.NewImageFromImage(img)
		menuSheets[name] = sheet
	}
	return sheet
}

// The paintings and inventory icons are packed in square cells.
func drawTile(dst *ebiten.Image, name string, columns, index int, r image.Rectangle) {
	sheet := menuImage(name)
	size := sheet.Bounds().Dx() / columns
	cell := image.Rect(0, 0, size, size).Add(image.Pt(index%columns*size, index/columns*size)).Inset(2)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx())/float64(cell.Dx()), float64(r.Dy())/float64(cell.Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	dst.DrawImage(sheet.SubImage(cell).(*ebiten.Image), op)
}

type menuIcon int

const (
	letterIcon menuIcon = iota + 1
	hatIcon
	purseIcon
	mugIcon
	hammerIcon
	breadIcon
	scrollIcon
	anchorIcon
	rumIcon
	powderIcon
	clothIcon
	coinIcon
	shipIcon
	skullIcon
	compassIcon
	lanternIcon
	wheelIcon
	spyglassIcon
	chartIcon
	sailIcon
	glassIcon
	bookIcon
	bellIcon
	flagIcon
	sunIcon
	portraitIcon
)

func (icon menuIcon) draw(dst *ebiten.Image, x, y, size int) {
	if icon >= portraitIcon {
		drawTile(dst, "heroes.jpg", 6, int(icon-portraitIcon), image.Rect(x, y, x+size, y+size))
	} else if icon >= wheelIcon {
		drawTile(dst, "deck.png", 3, int(icon-wheelIcon), image.Rect(x, y, x+size, y+size))
	} else if icon != 0 {
		drawTile(dst, "icons.png", 4, int(icon)-1, image.Rect(x, y, x+size, y+size))
	}
}

func (gs *GameState) menuScene() (int, menuIcon) {
	switch ViewType {
	case world.ViewTypeDock:
		switch gs.dockPage {
		case dockPageMerchant:
			return 1, purseIcon
		case dockPageTavern:
			return 2, mugIcon
		case dockPageShipwright, dockPageHome:
			return 3, hammerIcon
		case dockPageRecruit, dockPageInterview:
			return 4, hatIcon
		case dockPageStores:
			return 7, breadIcon
		}
		return 0, anchorIcon
	case world.ViewTypeHail:
		return 6, shipIcon
	case world.ViewTypeCareer:
		return 4, bookIcon
	case world.ViewTypeMutiny:
		return 4, hatIcon
	case world.ViewTypeLoss:
		return 8, skullIcon
	case world.ViewTypeQuitConfirm:
		return 5, skullIcon
	case world.ViewTypeHelp:
		return 5, compassIcon
	case world.ViewTypeCrew:
		switch gs.companyPage {
		case handsPage:
			return 4, hatIcon
		case memorialPage:
			return 8, anchorIcon
		case shipPage, fleetPage:
			return 6, shipIcon
		case gearPage:
			return 4, spyglassIcon
		case postsPage:
			return 4, wheelIcon
		}
		return 4, hatIcon
	case world.ViewTypeCreator:
		return 4, hatIcon
	case world.ViewTypeVoyage:
		return 5, lanternIcon
	}
	return 5, bookIcon
}

func ornament(dst *ebiten.Image, x, y, half int) {
	for _, d := range []int{-1, 1} {
		drawDivider(dst, min(x+d*16, x+d*half), max(x+d*16, x+d*half), y, colorBrass)
		drawDiamond(dst, float32(x+d*half), float32(y), 3, colorBrass)
	}
	drawDiamond(dst, float32(x), float32(y), 7, menuGold)
	drawDiamond(dst, float32(x), float32(y), 3, menuInk)
}

func (gs *GameState) drawMenuScene(dst *ebiten.Image, s overlayScreen, panel image.Rectangle) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	scene, icon := gs.menuScene()
	drawTile(dst, "sea.jpg", 2, 3, dst.Bounds())
	fillRect(dst, dst.Bounds(), nrgba(3, 18, 22, 171))
	// Blend the portrait into the planks along its two open edges.
	side := panel.Min.X + 26
	sheet, index, cols := "port.jpg", scene, 3
	if ViewType == world.ViewTypeCareer || ViewType == world.ViewTypeLoss && gs.captainLost {
		sheet, cols, index = "heroes.jpg", 6, gs.face(gs.company.Command.ID)
	} else if ViewType == world.ViewTypeCreator {
		sheet, cols, index = "heroes.jpg", 6, gs.creatorFace()
	} else if ViewType == world.ViewTypeCrew && gs.companyPage == memorialPage {
		if entries := gs.company.Memorial; len(entries) > 0 {
			sheet, cols, index = "heroes.jpg", 6, gs.face(entries[gs.memorialIndex].Home+1)
		} else {
			sheet, index, cols = "sea.jpg", 2, 2
		}
	} else if ViewType == world.ViewTypeCrew && gs.companyPage != shipPage && gs.companyPage != fleetPage && gs.companyPage != handsPage {
		sheet, cols, index = "heroes.jpg", 6, gs.face(gs.company.hero(gs.heroIndex).Home+1)
		if gs.companyPage == captainPage {
			index = gs.face(gs.company.Command.ID)
		}
	} else if ViewType == world.ViewTypeDock && (gs.dockPage == dockPageRecruit || gs.dockPage == dockPageInterview) {
		sheet, cols, index = "heroes.jpg", 6, gs.face(gs.localRecruit().Home+1)
	} else if scene >= 6 {
		sheet, index, cols = "sea.jpg", scene-6, 2
	}
	drawTile(dst, sheet, cols, index, image.Rect(0, 0, side, side))
	fillRect(dst, image.Rect(0, side, side, h), menuInk)
	for i := 0; i < 100; i++ {
		a := uint8(255 * i / 99)
		fillRect(dst, image.Rect(side-200+2*i, 0, side-198+2*i, side), nrgba(5, 19, 21, a))
		fillRect(dst, image.Rect(0, side-200+2*i, side, side-198+2*i), nrgba(5, 19, 21, a))
		fillRect(dst, image.Rect(side+2*i, 0, side+2*i+2, h), nrgba(5, 19, 21, 255-a))
	}
	cx := panel.Min.X + panel.Dx()/2
	title, sub, _ := strings.Cut(s.title, " — ")
	left := panel.Min.X / 2
	face := menuTitle
	if gfx.TextWidthFace(title, face) > panel.Min.X-36 {
		face = menuHeading
	}
	caption := fmt.Sprintf("DAY %d     ·     %s", 1+gs.clock.CurrentTick()/gs.clock.TicksPerDay(), gs.clock.TimeOfDay())
	if sub != "" {
		caption = strings.ToUpper(sub) + "     ·     " + caption
	}
	drawTextCentered(dst, caption, left, h-248, gfx.FaceHeading(), menuGold)
	drawTextCentered(dst, title, left+2, h-217, face, menuInk)
	drawTextCentered(dst, title, left, h-220, face, colorText)
	ornament(dst, left, h-126, 187)
	if ViewType == world.ViewTypeLoss {
		cause := "Morale 0 · The crew deserted"
		if gs.captainLost {
			cause = "No successor"
		} else if gs.damage >= maxDamage {
			cause = "Hull 0% · Lost in the shoals"
		}
		drawTextCentered(dst, cause, left, h-92, gfx.FaceTitle(), colorWarn)
	} else {
		gold := fmt.Sprintf("%d gold", gs.hold.Gold)
		if ViewType == world.ViewTypeDock && gs.stores.Reserve {
			gold = fmt.Sprintf("%dg free", gs.spendableGold())
		}
		rations := fmt.Sprintf("%d rations", gs.stores.Food)
		if gs.stores.Food == 1 {
			rations = "1 ration"
		}
		for i, stat := range []struct {
			icon  menuIcon
			label string
		}{
			{coinIcon, gold},
			{shipIcon, fmt.Sprintf("%d/%d hold", gs.hold.Cargo.Total(), gs.hold.Cargo.Capacity())},
			{breadIcon, rations}} {
			x := left - 219 + i*152
			stat.icon.draw(dst, x, h-103, 39)
			drawTextFace(dst, stat.label, x+47, h-94, gfx.FaceTitle(), menuGold)
		}
	}
	y := panel.Min.Y - 9
	size := min(72, y-24)
	if size > 30 {
		bob := 0
		if !gs.settings.ReducedMotion {
			bob = int(2 * math.Sin(float64(time.Now().UnixMilli())/420))
		}
		icon.draw(dst, cx-size/2, y-size-9+bob, size)
	}
	width := panel.Dx() - 2*overlayPadding
	if s.badge != "" {
		width -= 2 * (gfx.TextWidthFace(s.badge, gfx.FaceMedium()) + 12)
	}
	heading := menuHeading
	for _, smaller := range []text.Face{menuCompact, menuLabel} {
		if gfx.TextWidthFace(s.subtitle, heading) <= width {
			break
		}
		heading = smaller
	}
	offset := (gfx.TextHeightFace(menuHeading) - gfx.TextHeightFace(heading)) / 2
	drawTextCentered(dst, truncateText(s.subtitle, width, heading), cx, y-9+offset, heading, menuGold)
	ornament(dst, cx, y+47, 213)
	if s.badge != "" {
		drawTextRight(dst, s.badge, panel.Max.X-overlayPadding, y+8, gfx.FaceMedium(), colorText)
	}
	if ViewType == world.ViewTypeDock && gs.dockPage == dockPageMenu {
		drawTextFace(dst, "↑ ↓   Choose     Enter   Select", cx+8, h-49, gfx.FaceMedium(), menuGold)
	}
	strokeRect(dst, image.Rect(8, 8, w-8, h-8), colorBrassDim)
	for _, x := range []int{9, w - 9} {
		for _, y := range []int{9, h - 9} {
			drawDiamond(dst, float32(x), float32(y), 6, menuGold)
		}
	}
}

// Menu footers only offer travel and commands absent from the current page.
func (gs *GameState) menuButtons() []button {
	_, buttons := gs.overlayLayout(gs.currentOverlayScreen())
	if gs.inCompany() {
		buttons = append(buttons, gs.companyButtons()...)
	}
	_, km := actionBarContext()
	x := actionBarRect.Max.X - overlayWidth - 26 + overlayPadding
	for _, item := range km {
		if !gs.isEnabled(item) {
			continue
		}
		switch item.label {
		case "Leave dock", "Flags":
			if gs.dockPage != dockPageMenu {
				continue
			}
		case "Recruit", "Merchant", "Tavern", "Shipwright", "Supplies":
			if gs.dockPage == dockPageFlags || gs.dockPage == dockPageMenu || gs.dockPage == dockPageRecruit && item.label == "Recruit" || gs.dockPage == dockPageStores && item.label == "Supplies" {
				continue
			}
		case "Log":
			if ViewType != world.ViewTypeDock {
				continue
			}
		case "Quit":
			if item.cat != KeyCatAdmin {
				continue
			}
		case "Previous ship", "Next ship":
		default:
			continue
		}
		label := item.barLabel()
		width := menuButtonWidth(label)
		if item.label == "Quit" {
			x = actionBarRect.Max.X - width - 44
		}
		y := actionBarRect.Min.Y + 14
		buttons = append(buttons, button{rect: image.Rect(x, y, x+width, y+38), label: label, enabled: true, style: btnGhost, action: func() { item.exec(gs) }})
		x += width + 8
	}
	return buttons
}

func menuButtonWidth(label string) int {
	name, key, ok := splitButtonLabel(label)
	width := gfx.TextWidthFace(name, gfx.FaceMedium()) + 24
	if ok {
		width += gfx.TextWidthFace(key, gfx.FaceHeading()) + 16
	}
	return width
}

func (gs *GameState) drawMenuButton(dst *ebiten.Image, b button) {
	r := b.rect
	if ViewType == world.ViewTypeDock && gs.dockPage == dockPageMenu && !r.Overlaps(actionBarRect) && b.style == btnDefault {
		_, key, _ := splitButtonLabel(b.label)
		x, y := r.Max.X-57, r.Min.Y+r.Dy()/2
		drawMenuKey(dst, key, x, y, true)
		drawDiamond(dst, float32(x+37), float32(y), 5, menuGold)
		return
	}
	bg, edge, fg := buttonPalette(b)
	if b.enabled {
		bg = nrgba(9, 43, 44, 255)
		edge = colorBrassDim
		fg = colorText
		switch b.style {
		case btnSuccess, btnInfo:
			bg = nrgba(12, 104, 89, 255)
			edge = colorGood
			fg = colorText
		case btnPrimary:
			bg = nrgba(149, 66, 21, 255)
			edge = menuGold
		case btnDanger:
			bg = nrgba(137, 40, 28, 255)
			edge = colorDanger
		case btnGhost:
			bg = nrgba(3, 19, 21, 165)
			edge = nrgba(205, 176, 117, 95)
		}
		if b.hovered {
			bg = nrgba(144, 83, 27, 255)
			edge = menuGold
		}
	}
	fillRect(dst, r.Add(image.Pt(0, 3)), nrgba(0, 0, 0, 155))
	fillRect(dst, r, bg)
	if b.enabled {
		for i := 0; i < r.Dy()/2; i++ {
			fillRect(dst, image.Rect(r.Min.X+1, r.Min.Y+i, r.Max.X-1, r.Min.Y+i+1), nrgba(255, 221, 147, uint8(38*(r.Dy()/2-i)/(r.Dy()/2))))
			fillRect(dst, image.Rect(r.Min.X+1, r.Max.Y-i-1, r.Max.X-1, r.Max.Y-i), nrgba(0, 0, 0, uint8(72*(r.Dy()/2-i)/(r.Dy()/2))))
		}
		drawDivider(dst, r.Min.X+2, r.Max.X-2, r.Max.Y-3, nrgba(0, 0, 0, 130))
		for _, x := range []int{r.Min.X, r.Max.X - 1} {
			for _, y := range []int{r.Min.Y, r.Max.Y - 1} {
				drawDiamond(dst, float32(x), float32(y), 3, edge)
			}
		}
	}
	strokeRect(dst, r, edge)
	drawDivider(dst, r.Min.X+2, r.Max.X-2, r.Min.Y+2, nrgba(255, 232, 175, 48))
	name, key, ok := splitButtonLabel(b.label)
	if !ok {
		drawTextCentered(dst, b.label, r.Min.X+r.Dx()/2, r.Min.Y+(r.Dy()-gfx.TextHeightFace(gfx.FaceMedium()))/2, gfx.FaceMedium(), fg)
		return
	}
	f := gfx.FaceMedium()
	kw := gfx.TextWidthFace(key, gfx.FaceHeading()) + 10
	if b.icon != 0 {
		cy := r.Min.Y + r.Dy()/2
		b.icon.draw(dst, r.Min.X+14, cy-23, 46)
		drawTextFace(dst, name, r.Min.X+78, cy-gfx.TextHeightFace(gfx.FaceTitle())/2, gfx.FaceTitle(), fg)
		drawMenuKey(dst, key, r.Max.X-kw-20, cy, b.enabled)
		return
	}
	if gfx.TextWidthFace(name, f)+kw+14 > r.Dx() {
		f = gfx.FaceButton()
	}
	nw := gfx.TextWidthFace(name, f)
	x := r.Min.X + (r.Dx()-nw-kw-6)/2
	drawTextFace(dst, name, x, r.Min.Y+(r.Dy()-gfx.TextHeightFace(f))/2, f, fg)
	drawMenuKey(dst, key, x+nw+6, r.Min.Y+r.Dy()/2, b.enabled)
}

func drawMenuKey(dst *ebiten.Image, key string, x, cy int, enabled bool) {
	f := gfx.FaceHeading()
	r := image.Rect(x, cy-11, x+gfx.TextWidthFace(key, f)+10, cy+11)
	fillRoundedRect(dst, r, 4, menuInk)
	fg, edge := colorHeading, colorBrassDim
	if !enabled {
		fg, edge = colorTextOff, colorButtonOffEdge
	}
	strokeRoundedRect(dst, r, 4, 1, edge)
	drawTextFace(dst, key, x+5, cy-gfx.TextHeightFace(f)/2, f, fg)
}
