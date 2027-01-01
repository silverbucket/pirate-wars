package game

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"pirate-wars/assets"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

func menuFile(name string) []byte {
	b, err := assets.Menu.ReadFile("menu/" + name)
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
	menuTitle        = menuFont(60)
	menuHeading      = menuFont(38)
	menuLabel        = menuFont(24)
	menuHeadingSmall = menuFont(30)
	menuGold         = nrgba(255, 215, 132, 255)
	menuInk          = nrgba(5, 19, 21, 255)
	menuSheets       = map[string]*ebiten.Image{}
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
	if icon < 0 {
		drawCargoMark(dst, economy.Good(-icon), x, y, size)
	} else if icon >= wheelIcon {
		drawTile(dst, "deck.png", 3, int(icon-wheelIcon), image.Rect(x, y, x+size, y+size))
	} else if icon != 0 {
		drawTile(dst, "icons.png", 4, int(icon)-1, image.Rect(x, y, x+size, y+size))
	}
}

func ornament(dst *ebiten.Image, x, y, half int) {
	for _, d := range []int{-1, 1} {
		drawDivider(dst, min(x+d*16, x+d*half), max(x+d*16, x+d*half), y, colorBrass)
		drawDiamond(dst, float32(x+d*half), float32(y), 3, colorBrass)
	}
	drawDiamond(dst, float32(x), float32(y), 7, menuGold)
	drawDiamond(dst, float32(x), float32(y), 3, menuInk)
}

func (gs *GameState) scenicPage() bool {
	return ViewType == world.ViewTypeVoyage && !gs.watchOpen || ViewType == world.ViewTypeDock && gs.dockPage == dockPageMenu && gs.dockTown != nil
}

// Use the same waterfront when the collector describes a distant port.
func (gs *GameState) harbourTile(port *town.Town) int {
	harbor := 0
	for i, t := range gs.towns.GetTowns() {
		if t.GetID() == port.GetID() {
			harbor = int((gs.seed + uint64(i)) % 8)
			break
		}
	}
	// Choose the waterfront before its interiors. Only pirate ports
	// fly the skull on the quay or in the smugglers’ cave.
	flag := port.GetFlag()
	if flag == "Pirate" {
		harbor = [...]int{6, 1, 4, 7}[harbor%4]
	} else if harbor == 1 || harbor == 4 || harbor == 6 || harbor == 7 {
		harbor = map[string]int{"Dutch": 8, "Spanish": 9, "French": 10, "English": 11}[flag]
	}
	return harbor
}

func harbourScene(harbor int) (string, int) {
	return [...]string{"harbor", "island", "ports"}[harbor/4], harbor % 4
}

// A port keeps the same scenery and matching shops on every visit.
func (gs *GameState) backdrop() (string, int) {
	switch ViewType {
	case world.ViewTypeDock:
		if gs.towns == nil || gs.dockTown == nil {
			break
		}
		harbor := gs.harbourTile(gs.dockTown)
		flag := gs.dockTown.GetFlag()
		// The shop paintings show a sunny fort, waterfalls, sunset or a rocky coast.
		theme := [...]int{0, 1, 2, 3, 2, 1, 3, 1, 0, 2, 0, 3}[harbor]
		switch gs.dockPage {
		case dockPageTavern, dockPageLessons, dockPagePirates:
			if flag == "Pirate" && harbor == 6 {
				return "inn", 0
			}
			if theme == 0 {
				return "inn", 3 // The timbered taproom suits the stone quays.
			}
			return "inn", theme
		case dockPageMerchant:
			return "market", theme
		case dockPageShipwright, dockPageWorks, dockPageHome, dockPageBrig:
			return "yard", theme
		case dockPageStores:
			return "stores", theme
		}
		return harbourScene(harbor)
	case world.ViewTypeHail:
		return "ship", 3
	case world.ViewTypeMutiny:
		return "ship", 2
	case world.ViewTypeCrew:
		if gs.companyPage == captainPage || gs.companyPage == yearsPage {
			return "ship", 0
		}
		return "ship", 2
	case world.ViewTypeLog, world.ViewTypeCreator, world.ViewTypeQuitConfirm, world.ViewTypeHelp:
		return "ship", 0
	}
	return "ship", 1
}

func drawPainting(dst, src *ebiten.Image, r image.Rectangle) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	dst.DrawImage(src, op)
}

// Stretch only the center and edges so the brass corners stay square.
func drawBoard(dst *ebiten.Image, r image.Rectangle) {
	wood := menuImage("board.jpg")
	fillRect(dst, r.Add(image.Pt(4, 8)), nrgba(8, 4, 0, 138))
	xs := [4]int{0, 64, wood.Bounds().Dx() - 64, wood.Bounds().Dx()}
	ys := [4]int{0, 64, wood.Bounds().Dy() - 64, wood.Bounds().Dy()}
	dx := [4]int{r.Min.X, r.Min.X + 38, r.Max.X - 38, r.Max.X}
	dy := [4]int{r.Min.Y, r.Min.Y + 38, r.Max.Y - 38, r.Max.Y}
	for i := range 3 {
		for j := range 3 {
			cell := image.Rect(xs[i], ys[j], xs[i+1], ys[j+1])
			drawPainting(dst, wood.SubImage(cell).(*ebiten.Image), image.Rect(dx[i], dy[j], dx[i+1], dy[j+1]))
		}
	}
}

func (gs *GameState) drawBackdrop(dst *ebiten.Image) {
	name, tile := gs.backdrop()
	sheet := menuImage("scene-" + name + ".jpg")
	w, h := sheet.Bounds().Dx()/2, sheet.Bounds().Dy()/2
	cell := image.Rect(0, 0, w, h).Add(image.Pt(tile%2*w, tile/2*h)).Inset(4)
	// Cover the viewport without stretching the scenery.
	scale := max(float64(dst.Bounds().Dx())/float64(cell.Dx()), float64(dst.Bounds().Dy())/float64(cell.Dy()))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate((float64(dst.Bounds().Dx())-float64(cell.Dx())*scale)/2, (float64(dst.Bounds().Dy())-float64(cell.Dy())*scale)/2)
	dst.DrawImage(sheet.SubImage(cell).(*ebiten.Image), op)
}

func (gs *GameState) drawMenuScene(dst *ebiten.Image, s overlayScreen, panel image.Rectangle) {
	if ViewType == world.ViewTypeVoyage {
		drawPainting(dst, menuImage("journal.jpg"), dst.Bounds())
	} else {
		gs.drawBackdrop(dst)
	}
	fillRect(dst, dst.Bounds(), nrgba(7, 12, 16, 56))
	for i := 0; i < 80; i++ {
		y := dst.Bounds().Max.Y - 320 + i*4
		fillRect(dst, image.Rect(0, y, dst.Bounds().Max.X, y+4), nrgba(4, 13, 16, uint8(min(234, i*3))))
	}
	if gs.scenicPage() {
		// Deepen the shadow behind the date and title on sunlit quays.
		for i := range 64 {
			y := dst.Bounds().Max.Y - 390 + i*6
			fillRect(dst, image.Rect(0, y, dst.Bounds().Max.X, y+6), nrgba(3, 10, 12, uint8(min(150, i*6))))
		}
	}
	if gs.captainScene() {
		gs.drawCaptainScene(dst, panel)
	} else {
		drawBoard(dst, panel.Inset(-14))
	}
	x, y, right := panel.Min.X+overlayPadding, panel.Min.Y, panel.Max.X-overlayPadding
	day := gs.dateLine()
	coins, food := gs.hold.Gold, gs.rations()
	if ViewType == world.ViewTypeCreator {
		start := gs.outfit(gs.creator.departure)
		coins, food = start.gold, start.food
	}
	gold := fmt.Sprintf("%d gold", coins)
	if ViewType == world.ViewTypeDock && gs.stores.Reserve {
		gold = fmt.Sprintf("%dg free", gs.spendableGold())
	}
	rations := fmt.Sprintf("%d rations", food)
	if food == 1 {
		rations = "1 ration"
	}
	if gs.captainScene() && ViewType != world.ViewTypeCreator {
		rations = "Food for " + economy.CountMonths(gs.mealsLeft())
	}
	resources := fmt.Sprintf("%s   ·   %d/%d hold   ·   %s", gold, gs.hold.Cargo.Used(), gs.hold.Cargo.Capacity(), rations)
	if ViewType == world.ViewTypeCareers {
		day, resources = "", "" // The ship behind this page is nobody's.
	}
	if gs.scenicPage() {
		cx, foot := panel.Min.X/2, dst.Bounds().Max.Y
		drawTextCentered(dst, day, cx, foot-250, gfx.FaceHeading(), menuGold)
		drawTextCentered(dst, s.title, cx+2, foot-223, menuTitle, menuInk)
		drawTextCentered(dst, s.title, cx, foot-226, menuTitle, colorText)
		ornament(dst, cx, foot-142, 185)
		for i, stat := range []struct {
			icon  menuIcon
			label string
		}{
			{coinIcon, gold}, {shipIcon, fmt.Sprintf("%d/%d hold", gs.hold.Cargo.Used(), gs.hold.Cargo.Capacity())}, {breadIcon, rations}} {
			left := cx - 226 + i*154
			stat.icon.draw(dst, left, foot-121, 38)
			drawTextFace(dst, stat.label, left+43, foot-112, gfx.FaceTitle(), menuGold)
		}
		cx = panel.Min.X + panel.Dx()/2
		s.icon.draw(dst, cx-gfx.TextWidthFace(s.subtitle, menuHeading)/2-52, y+1, 42)
		drawTextCentered(dst, s.subtitle, cx, y, menuHeading, menuGold)
		ornament(dst, cx, y+51, 218)
		if ViewType == world.ViewTypeDock {
			drawTextCentered(dst, gs.focusHint(), cx, actionBarRect.Min.Y+24, gfx.FaceMedium(), menuGold)
		}
		return
	}
	titleX := x
	if s.icon != 0 {
		s.icon.draw(dst, x, y+5, 36)
		titleX += 46
	}
	drawTextFace(dst, s.title, titleX, y+2, menuHeading, menuGold)
	sub := strings.TrimSpace(s.subtitle + "   " + s.badge)
	subX := titleX + gfx.TextWidthFace(s.title, menuHeading) + 20
	available := right - subX - gfx.TextWidthFace(resources, gfx.FaceHeading()) - 16
	if ViewType == world.ViewTypeDock && gs.dockPage == dockPageMerchant && gs.dockTown != nil && available >= 100 {
		gs.drawHoldPreview(dst, image.Rect(subX, y+21, subX+available, y+36))
	} else if msg := gs.activeNotice(); ViewType == world.ViewTypeCrew && msg != "" {
		drawTextFace(dst, truncateText(msg, available, gfx.FaceMedium()), subX, y+17, gfx.FaceMedium(), colorWarn)
	} else {
		face := gfx.FaceTitle()
		if gfx.TextWidthFace(sub, face) > available {
			face = gfx.FaceMedium()
		}
		drawTextFace(dst, truncateText(sub, available, face), subX, y+17, face, colorText)
	}
	drawTextRight(dst, day, right, y+6, gfx.FaceMedium(), colorTextMuted)
	drawTextRight(dst, resources, right, y+25, gfx.FaceHeading(), menuGold)
	drawDivider(dst, x, right, y+45, colorBrassDim)
}

// Menu footers only offer travel and commands absent from the current page.
func (gs *GameState) menuButtons() []button {
	if gs.atTownPage(dockPageBrig) {
		return gs.yardButtons()
	}
	if gs.atTownPage(dockPageFlags) {
		return gs.audienceButtons()
	}
	if gs.atTownPage(dockPageMenu) {
		return gs.townButtons()
	}
	if gs.atQuay() {
		return gs.quayButtons()
	}
	if gs.atTavern() {
		return gs.tavernButtons()
	}
	panel, buttons := gs.overlayLayout(gs.currentOverlayScreen())
	// Each interior has its own way back to town. Keep the shortcuts live
	// without hanging a second copy of the waterfront below the room.
	if ViewType == world.ViewTypeDock && gs.dockTown != nil {
		return buttons
	}
	_, km := gs.commandContext()
	x := panel.Min.X + overlayPadding
	if gs.trading() {
		x = (1280-overlayWidth)/2 + overlayPadding
	}
	if gs.scenicPage() {
		x = 32
	}
	for _, item := range km {
		enabled := gs.isEnabled(item)
		if !enabled {
			continue
		}
		switch item.label {
		case "Options", "Previous ship", "Next ship":
		case "Quit":
			if item.cat != KeyCatAdmin || gs.captainScene() || ViewType == world.ViewTypeHail || ViewType == world.ViewTypeCrew {
				continue
			}
		default:
			continue
		}
		label := item.barLabel()
		width := menuButtonWidth(label)
		if item.label == "Quit" {
			x = actionBarRect.Max.X - width - 44
		}
		y := actionBarRect.Min.Y + 14
		buttons = append(buttons, button{rect: image.Rect(x, y, x+width, y+38), label: label, enabled: enabled, disabledReason: item.disabledReason, style: btnGhost, action: func() { item.exec(gs) }})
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
	bg, edge, fg := buttonPalette(b)
	if b.enabled {
		bg = nrgba(9, 43, 44, 255)
		edge = colorBrassDim
		fg = colorText
		switch b.style {
		case btnSuccess, btnInfo:
			bg = nrgba(10, 65, 60, 255)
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
		if r == gs.menuFocus {
			bg, edge, fg = menuGold, colorBrassBright, menuInk
		} else if b.hovered {
			bg = nrgba(144, 83, 27, 255)
			edge = menuGold
		}
	}
	fillRect(dst, r.Add(image.Pt(0, 3)), nrgba(0, 0, 0, 155))
	fillRect(dst, r, bg)
	strokeRect(dst, r, edge)
	name, key, ok := splitButtonLabel(b.label)
	// Keep the order legible at rest. Only the button under the pointer
	// or keyboard focus needs to advertise its shortcut.
	crewOrder := ViewType == world.ViewTypeShips || ViewType == world.ViewTypeCrew ||
		ViewType == world.ViewTypeDock && (gs.dockPage == dockPageRecruit || gs.dockPage == dockPageStores)
	if b.icon != 0 && (ViewType == world.ViewTypeTitle && key != "Enter" || !ok && gs.atTownPage(dockPageFlags)) {
		b.icon.draw(dst, r.Min.X+17, r.Min.Y+2, r.Dy()-4)
		drawTextFace(dst, name, r.Min.X+78, r.Min.Y+(r.Dy()-gfx.TextHeightFace(gfx.FaceTitle()))/2, gfx.FaceTitle(), fg)
		return
	}
	if !ok || crewOrder && !b.hovered && r != gs.menuFocus && b.icon == 0 {
		f := gfx.FaceMedium()
		if ok && gfx.TextWidthFace(name, f)+12 > r.Dx() {
			f = gfx.FaceButton()
		}
		drawTextCentered(dst, name, r.Min.X+r.Dx()/2, r.Min.Y+(r.Dy()-gfx.TextHeightFace(f))/2, f, fg)
		return
	}
	f := gfx.FaceMedium()
	kw := gfx.TextWidthFace(key, gfx.FaceHeading()) + 10
	if b.icon != 0 {
		cy := r.Min.Y + r.Dy()/2
		size := min(46, r.Dy())
		b.icon.draw(dst, r.Min.X+37-size/2, cy-size/2, size)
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
