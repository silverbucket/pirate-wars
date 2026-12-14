package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/hail"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/player"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/tavern"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/window"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"go.uber.org/zap"
)

const BASE_LOG_LEVEL = zap.DebugLevel
const DEV_MODE = true

const splashDuration = 8 * time.Second

var ViewType = world.ViewTypeMainMap

// Screen regions. The viewport keeps the historic 854×728 size; the action bar
// is drawn as an opaque strip over its bottom edge.
//
// The bar spans the full window width and the side panel stops above it, rather
// than the bar stopping at the panel. The panel's lower half is empty below the
// compass, and the bar was within 2px of overflowing once Hail joined it —
// buttonRow drops anything that does not fit, silently.
var (
	viewportRect  = image.Rect(0, 0, window.ViewPort.Dimensions.Width, window.ViewPort.Dimensions.Height)
	actionBarRect = image.Rect(0, window.Window.Height-window.ActionMenu.Height, window.Window.Width, window.Window.Height)
	sidePanelRect = image.Rect(window.Window.Width-window.SidePanel.Width, 0, window.Window.Width, actionBarRect.Min.Y)
)

type GameState struct {
	windSource, traderSource *rand.PCG

	company shipCompany
	stores  upkeep
	damage  int
	offers  [2]courierJob

	history       []logEntry
	logPage       int
	logReturnView int

	seed        uint64
	paused      bool
	initialized bool
	logger      *zap.SugaredLogger
	world       *world.MapView
	player      *entities.Avatar
	npcs        *npc.Npcs
	towns       *town.Towns
	sailingCfg  sailing.Config
	wind        *sailing.Wind
	economyCfg  economy.Config
	clock       *economy.Clock
	hold        player.Hold
	dockTown    *town.Town
	dockPage    dockPage
	tavernRumor tavern.Rumor
	markedLead  tavern.Rumor
	job         courierJob
	courierPaid int
	hailData    hail.Payload
	pursuit     pursuit
	notoriety   int

	buttons       []button
	auxTargets    []auxHitTarget
	dockFocus     int
	merchantSel   int
	merchantQty   int
	tavernVisited bool
	startedAt     time.Time
	travelRate    int
	tickProgress  int
	splashImage   *ebiten.Image
	minimapTex    *ebiten.Image

	// notice is the transient banner shown for commands that would otherwise
	// fail silently.
	notice notice
	// turnedThisTick rations the helm to one octant per sailing tick.
	turnedThisTick bool
	// alongsideNpcID is the ship the player has come up against, offered as a
	// Hail on the action bar; lastHailedNpcID stops the prompt repeating for a
	// ship already hailed.
	alongsideNpcID  string
	lastHailedNpcID string
	// quitting ends the run loop after the Ctrl+Q confirmation.
	quitting       bool
	quitReturnView int
	// forceDockable lets tests exercise the bar with a town in reach without
	// generating a world to stand beside.
	forceDockable bool
}

// initGameState builds the world, towns, NPCs and player for a new voyage.
func initGameState(logger *zap.SugaredLogger) *GameState {
	return newVoyage(logger, rand.Uint64())
}

func newVoyage(logger *zap.SugaredLogger, seed uint64) *GameState {
	windSource, traderSource := rand.NewPCG(seed, 1), rand.NewPCG(seed, 4)
	sailingCfg := sailing.LoadConfig("sailing.cfg")
	economyCfg := economy.LoadConfig("economy.cfg")
	gs := GameState{
		seed:         seed,
		windSource:   windSource,
		traderSource: traderSource,
		travelRate:   1,
		initialized:  false,
		sailingCfg:   sailingCfg,
		wind:         sailing.NewWindWithRNG(sailingCfg, rand.New(windSource)),
		economyCfg:   economyCfg,
		clock:        economy.NewClock(economyCfg.TicksPerDay),
		hold:         player.NewHold(economyCfg),
	}
	gs.company = startingCompany(seed)
	gs.stores = upkeep{Food: 4, Morale: 75}
	gs.logger = logger
	gs.world = world.Init(gs.logger, rand.New(rand.NewPCG(seed, 2)))
	gs.towns = town.Init(gs.world, gs.logger, economyCfg, rand.New(rand.NewPCG(seed, 3)))
	gs.npcs = npc.Init(gs.towns, gs.world, gs.logger, economyCfg, rand.New(traderSource))
	gs.player = player.Create(gs.world, gs.towns, gs.wind.Facing)
	gs.initialized = true
	return &gs
}

// processTick advances the entire voyage together. Reading a screen is free.
func (gs *GameState) processTick() {
	if gs.paused || ViewType != world.ViewTypeMainMap {
		return
	}
	gs.clock.Tick()
	gs.resolveSailingTick()
	gs.checkHull()
	if gs.damage < maxDamage {
		gs.upkeepTick()
	}
	gs.checkLoss()
	gs.world.AdvanceAnimation()
}

// visibleNPCs adapts the NPC list to the read-only view the renderer takes.
func (gs *GameState) visibleNPCs() []entities.AvatarReadOnly {
	list := gs.npcs.GetList()
	visible := make([]entities.AvatarReadOnly, 0, len(list))
	for i := range list {
		visible = append(visible, &list[i])
	}
	return visible
}

// Update implements ebiten.Game.
func (gs *GameState) Update() error {
	if gs.showingSplash() {
		// Any key or click skips the title card immediately.
		if len(inpututil.AppendJustPressedKeys(nil)) > 0 ||
			inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
			inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			gs.startedAt = time.Now().Add(-splashDuration)
		}
		return nil
	}

	if gs.buttons == nil {
		gs.refreshActionBar()
	}
	gs.handleInput()

	if gs.quitting {
		// Termination unwinds Ebiten cleanly and lets main flush the logger,
		// which the old os.Exit in the quit handler skipped.
		return ebiten.Termination
	}

	if gs.advanceTravel(ebiten.TPS()) {
		gs.refreshActionBar()
	}
	gs.applyHover()
	return nil
}

// showingSplash reports whether the title card still owns the screen.
func (gs *GameState) showingSplash() bool {
	return time.Since(gs.startedAt) < splashDuration
}

// Draw implements ebiten.Game.
func (gs *GameState) Draw(screen *ebiten.Image) {
	screen.Fill(colorBgDeep)

	if gs.showingSplash() {
		gs.drawSplash(screen)
		return
	}

	if hasOverlay() {
		gs.drawOverlay(screen)
		gs.drawNotice(screen)
		if debugOverlayVisible {
			gs.drawDebugOverlay(screen)
		}
		return
	}
	viewport := screen.SubImage(viewportRect).(*ebiten.Image)
	highlight := ExamineData.GetFocusedEntity()
	motion := world.Motion{
		Time:        float64(gs.clock.CurrentTick())*gs.sailingCfg.TickDuration().Seconds() + float64(gs.tickProgress)/(1000*float64(ebiten.TPS())),
		TickSeconds: gs.sailingCfg.TickDuration().Seconds(),
	}
	focus := highlight
	if ship := gs.quarry(); ship != nil && ViewType == world.ViewTypeMainMap {
		focus = ship
	}
	gs.world.Draw(viewport, gs.player, gs.visibleNPCs(), focus, motion)

	showHarbourBanner := !gs.paused && ViewType == world.ViewTypeMainMap && gs.player.GetSail() == sailing.SailFurled && gs.activeNotice() == ""
	var harbourPort *town.Town
	if showHarbourBanner {
		harbourPort = gs.adjacentDockTown()
	}

	// Subtle atmospheric edge framing along the ocean viewport perimeter.
	drawViewportVignette(screen, overlayRegion())

	// Draw subtle floating port nameplates locked to the renderer's smoothed camera.
	if ViewType == world.ViewTypeMainMap || ViewType == world.ViewTypeExamine {
		gs.drawViewportPortLabels(screen, harbourPort)
	}

	if ViewType == world.ViewTypeMiniMap {
		gs.drawMinimap(screen)
	}

	// The panel and bar are chrome and draw last, so nothing can paint over
	// their borders or captions.
	gs.drawSidePanel(screen, highlight, harbourPort != nil)
	gs.drawActionBar(screen)

	if harbourPort != nil {
		drawHarbour(screen, harbourPort.GetName())
	}
	gs.drawNotice(screen)
	if debugOverlayVisible {
		gs.drawDebugOverlay(screen)
	}
}

// drawViewportVignette applies a gentle dark-navy feather along the inner edges
// of the ocean viewport so the world sits physically inside its brass frame.
func drawViewportVignette(screen *ebiten.Image, r image.Rectangle) {
	bands := []struct {
		thickness int
		alpha     uint8
	}{
		{thickness: 18, alpha: 14},
		{thickness: 9, alpha: 24},
		{thickness: 3, alpha: 42},
	}
	for _, b := range bands {
		c := nrgba(8, 14, 22, b.alpha)
		t := b.thickness
		fillRect(screen, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t), c)
		fillRect(screen, image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y), c)
		fillRect(screen, image.Rect(r.Min.X, r.Min.Y+t, r.Min.X+t, r.Max.Y-t), c)
		fillRect(screen, image.Rect(r.Max.X-t, r.Min.Y+t, r.Max.X, r.Max.Y-t), c)
	}
}

// Layout implements ebiten.Game.
func (gs *GameState) Layout(int, int) (int, int) {
	return window.Window.Width, window.Window.Height
}

// drawViewportPortLabels places crisp floating nameplates anchored to the
// renderer's smoothed camera so labels glide seamlessly with their towns.
func (gs *GameState) drawViewportPortLabels(screen *ebiten.Image, skipPort *town.Town) {
	if gs.towns == nil || gs.player == nil || gs.world == nil {
		return
	}
	cell := float64(window.CellSize)
	camX, camY := gs.world.LastCamera()

	f := gfx.FaceSmall()
	th := gfx.TextHeightFace(f)
	for _, t := range gs.towns.GetTowns() {
		if skipPort != nil && t.GetID() == skipPort.GetID() {
			continue
		}
		positions := t.GetPositions()
		if len(positions) == 0 {
			continue
		}
		minX, maxX, minY := positions[0].X, positions[0].X, positions[0].Y
		for _, p := range positions[1:] {
			if p.X < minX {
				minX = p.X
			}
			if p.X > maxX {
				maxX = p.X
			}
			if p.Y < minY {
				minY = p.Y
			}
		}
		cx := int(math.Round((float64(minX+maxX)/2.0+0.5)*cell - camX))
		topY := int(math.Round(float64(minY)*cell - camY))
		if cx < 44 || cx > viewportRect.Dx()-44 || topY < 28 || topY > actionBarRect.Min.Y-24 {
			continue
		}
		name := t.GetName()
		tw := gfx.TextWidthFace(name, f)
		w := tw + 18
		h := th + 8
		r := image.Rect(cx-w/2, topY-h-8, cx+w/2, topY-8)
		if r.Min.Y < 8 {
			r = image.Rect(cx-w/2, topY+int(cell)+8, cx+w/2, topY+int(cell)+8+h)
		}
		drawDropShadow(screen, r, 6)
		fillRoundedRect(screen, r, 6, nrgba(15, 22, 33, 226))
		strokeRoundedRect(screen, r, 6, 1, colorBrass)
		drawTextFace(screen, name, r.Min.X+9, r.Min.Y+(h-th)/2, f, colorBrassBright)
	}
}

// drawSplash paints the clean framed maritime painting with a gilded title
// crest in the sky and a bottom prompt pill.
func (gs *GameState) drawSplash(screen *ebiten.Image) {
	screen.Fill(colorBgDeep)

	if gs.splashImage != nil {
		b := gs.splashImage.Bounds()
		availH := float64(window.Window.Height - 56)
		scale := availH / float64(b.Dy())
		dw := int(math.Round(float64(b.Dx()) * scale))
		dh := int(math.Round(float64(b.Dy()) * scale))
		ox := (window.Window.Width - dw) / 2
		oy := (window.Window.Height - dh) / 2

		frame := image.Rect(ox, oy, ox+dw, oy+dh)
		drawDropShadow(screen, frame, 4)

		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(ox), float64(oy))
		screen.DrawImage(gs.splashImage, op)

		// Single cohesive nautical double-brass frame around the canvas.
		strokeRect(screen, frame.Inset(-2), colorBrass)
		strokeRect(screen, frame.Inset(-7), colorBrassDim)

		// Gilded maritime title crest centered cleanly in the upper sky.
		midX := window.Window.Width / 2
		plateW := 410
		plateH := 92
		plateY := oy + 32
		plate := image.Rect(midX-plateW/2, plateY, midX+plateW/2, plateY+plateH)
		drawDropShadow(screen, plate, 10)
		fillRoundedRect(screen, plate, 10, nrgba(15, 22, 33, 214))
		strokeRoundedRect(screen, plate, 10, 1.5, colorBrassBright)
		strokeRoundedRect(screen, plate.Inset(4), 7, 1, nrgba(180, 148, 86, 130))

		// Subtle text shadow + bright parchment-gold title.
		title := "PIRATE WARS"
		drawTextCentered(screen, title, midX+1, plateY+15, gfx.FaceSplash(), nrgba(5, 8, 14, 180))
		drawTextCentered(screen, title, midX, plateY+14, gfx.FaceSplash(), colorBrassBright)
		drawDivider(screen, plate.Min.X+44, plate.Max.X-44, plateY+61, colorBrassDim)
		drawTextCentered(screen, "AN AGE OF SAIL ROGUELIKE", midX, plateY+68, gfx.FaceMicro(), colorText)
	} else {
		drawTextCentered(screen, "PIRATE WARS", window.Window.Width/2, window.Window.Height/2-24, gfx.FaceSplash(), colorBrassBright)
	}

	// Refined bottom prompt pill.
	prompt := "Press any key or click to set sail"
	pf := gfx.FaceMedium()
	pw := gfx.TextWidthFace(prompt, pf) + 38
	ph := gfx.TextHeightFace(pf) + 16
	pr := image.Rect((window.Window.Width-pw)/2, window.Window.Height-74, (window.Window.Width+pw)/2, window.Window.Height-74+ph)
	drawDropShadow(screen, pr, float32(ph)/2)
	fillRoundedRect(screen, pr, float32(ph)/2, nrgba(16, 23, 35, 238))
	strokeRoundedRect(screen, pr, float32(ph)/2, 1.2, colorBrass)
	drawTextCentered(screen, prompt, window.Window.Width/2, pr.Min.Y+(ph-gfx.TextHeightFace(pf))/2, pf, colorText)
}

// pointOfSailBadgeColors returns semantic pill colors for the current wind angle.
func pointOfSailBadgeColors(p sailing.PointOfSail) (bg, edge, fg color.Color) {
	switch p {
	case sailing.PointRun, sailing.PointBroad:
		return colorGoodBg, colorGoodEdge, colorGood
	case sailing.PointBeam:
		return colorInfoBg, colorInfoEdge, colorHeadingNeedle
	case sailing.PointClose:
		return colorWarnBg, colorWarnEdge, colorWarn
	case sailing.PointIrons:
		return colorDangerBg, colorDangerEdge, colorDanger
	default:
		return colorPanelWell, colorPanelEdge, colorTextMuted
	}
}

// drawSidePanel renders the ship's brass-and-slate instrument console:
// vessel header + speed pill, purse & cargo hold gauge, maritime compass rose,
// sailing telemetry, and contextual waypoint / examine / harbour card.
func (gs *GameState) drawSidePanel(screen *ebiten.Image, examine entities.ViewableEntity, harbourBannerShowing bool) {
	fillRect(screen, sidePanelRect, colorPanel)
	vector.StrokeLine(screen,
		float32(sidePanelRect.Min.X)+0.5, float32(sidePanelRect.Min.Y),
		float32(sidePanelRect.Min.X)+0.5, float32(sidePanelRect.Max.Y),
		1.5, colorBrassDim, false)
	vector.StrokeLine(screen,
		float32(sidePanelRect.Min.X)+2, float32(sidePanelRect.Min.Y),
		float32(sidePanelRect.Min.X)+2, float32(sidePanelRect.Max.Y),
		1, colorBgDeep, false)

	pad := 12
	x := sidePanelRect.Min.X + pad
	w := sidePanelRect.Dx() - pad*2
	rightX := x + w
	y := 12

	status := gs.newShipStatus()
	inMainMap := ViewType == world.ViewTypeMainMap

	// 1. Vessel Header + Speed / Paused Pill + Day/Clock.
	drawTextFace(screen, "GALLEON", x, y+1, gfx.FaceHeading(), colorBrassBright)

	rateLabel := fmt.Sprintf("%dx", gs.travelRate)
	rateBg, rateEdge, rateFg := colorPanelRaised, colorPanelEdge, colorTextMuted
	if gs.paused {
		rateLabel = "PAUSED"
		rateBg, rateEdge, rateFg = colorWarnBg, colorWarnEdge, colorWarn
	} else if ViewType == world.ViewTypeDock {
		rateLabel = "IN PORT"
		rateBg, rateEdge, rateFg = colorGoodBg, colorGoodEdge, colorGood
	} else if gs.travelRate > 1 {
		rateBg, rateEdge, rateFg = colorInfoBg, colorInfoEdge, colorHeadingNeedle
	}
	pillW := gfx.TextWidthFace(rateLabel, gfx.FaceMicro()) + 16
	drawPill(screen, rateLabel, rightX-pillW, y, rateBg, rateEdge, rateFg)

	dayNum := 1
	if gs.clock != nil && gs.clock.TicksPerDay() > 0 {
		dayNum = 1 + gs.clock.CurrentTick()/gs.clock.TicksPerDay()
	}
	y += 22
	drawTextFace(screen, fmt.Sprintf("Day %d  ·  %s", dayNum, status.TimeOfDay), x, y, gfx.FaceSmall(), colorTextMuted)
	y += 20

	// 2. Purse & Cargo Hold Card.
	purseCard := image.Rect(x, y, rightX, y+72)
	drawCard(screen, purseCard, 8, colorPanelRaised, colorSubtleEdge)

	drawCoinIcon(screen, float32(x+16), float32(y+18), 5.5)
	drawTextFace(screen, "Gold", x+28, y+11, gfx.FaceSmall(), colorTextMuted)
	drawTextRight(screen, fmt.Sprintf("%dg", status.Gold), rightX-11, y+10, gfx.FaceMonoBold(), colorHeading)

	drawDivider(screen, x+10, rightX-10, y+32, colorSubtleEdge)

	drawTextFace(screen, "Cargo Hold", x+11, y+39, gfx.FaceSmall(), colorTextMuted)
	drawTextRight(screen, fmt.Sprintf("%d / %d", status.CargoTotal, status.CargoCapacity), rightX-11, y+38, gfx.FaceMono(), colorText)
	cargoFrac := 0.0
	if status.CargoCapacity > 0 {
		cargoFrac = float64(status.CargoTotal) / float64(status.CargoCapacity)
	}
	cargoColor := color.Color(colorBrass)
	if cargoFrac >= 0.95 {
		cargoColor = colorWarn
	}
	drawProgressBar(screen, image.Rect(x+11, y+59, rightX-11, y+65), cargoFrac, cargoColor)
	y = purseCard.Max.Y + 10

	// 3. Maritime Compass Rose Card.
	compassCard := image.Rect(x, y, rightX, y+176)
	drawCard(screen, compassCard, 8, colorPanelRaised, colorSubtleEdge)

	cx := x + w/2
	compassRect := image.Rect(cx-compassSize/2, y+12, cx+compassSize/2, y+12+compassSize)
	drawCompass(screen, compassRect, status.Heading, gs.wind)

	legY := compassRect.Max.Y + 11
	vector.DrawFilledCircle(screen, float32(x+15), float32(legY+7), 3.5, colorHeadingNeedle, true)
	drawTextFace(screen, fmt.Sprintf("Helm %s", common.FacingLabel(status.Heading)), x+24, legY, gfx.FaceSmall(), colorHeadingNeedle)
	windStr := "Calm"
	if gs.wind != nil {
		windStr = fmt.Sprintf("Wind %s (%d)", gs.wind.Label(), gs.wind.Strength)
	}
	drawTextRight(screen, windStr, rightX-10, legY, gfx.FaceSmall(), colorWindNeedle)
	y = compassCard.Max.Y + 10

	// 4. Sailing Telemetry Card (4-pip Sail gauge, Point of Sail, honest Speed/tick, context-gated Stall alert).
	stall := ""
	if inMainMap && !gs.paused {
		stall = status.stallReason()
	}
	stallLines := []string{}
	stallBoxH := 0
	if stall != "" {
		stallLines = wrapTextPixels(stall, w-34, gfx.FaceSmall())
		stallBoxH = 12 + len(stallLines)*16
	}
	sailCardH := 104
	if stallBoxH > 0 {
		sailCardH += stallBoxH + 10
	}
	sailCard := image.Rect(x, y, rightX, y+sailCardH)
	drawCard(screen, sailCard, 8, colorPanelRaised, colorSubtleEdge)

	sy := y + 11
	// Sail row with true proportional 4-bar canvas gauge (0/4 Furled, 2/4 Half, 4/4 Full).
	drawTextFace(screen, "Sail", x+11, sy, gfx.FaceSmall(), colorTextMuted)
	sailVal := status.Sail.Label()
	sailClr := color.Color(colorText)
	filledPips := 0
	switch status.Sail {
	case sailing.SailFull:
		filledPips = 4
		sailClr = colorGood
	case sailing.SailHalf:
		filledPips = 2
		sailClr = colorHeading
	case sailing.SailFurled:
		filledPips = 0
		sailClr = colorWarn
	}
	drawTextRight(screen, sailVal, rightX-60, sy, gfx.FaceMedium(), sailClr)
	for i := 0; i < 4; i++ {
		pr := image.Rect(rightX-53+i*11, sy+3, rightX-53+i*11+8, sy+12)
		pc := color.Color(colorPanelWell)
		pe := color.Color(colorSubtleEdge)
		if i < filledPips {
			pc = sailClr
			pe = sailClr
		}
		fillRoundedRect(screen, pr, 2, pc)
		strokeRoundedRect(screen, pr, 2, 1, pe)
	}

	sy += 27
	drawTextFace(screen, "Point", x+11, sy+2, gfx.FaceSmall(), colorTextMuted)
	ptLabel := fmt.Sprintf("%s ×%.2f", status.Point.ShortLabel(), status.PointMult)
	ptBg, ptEdge, ptFg := pointOfSailBadgeColors(status.Point)
	ptW := gfx.TextWidthFace(ptLabel, gfx.FaceMicro()) + 16
	drawPill(screen, ptLabel, rightX-10-ptW, sy, ptBg, ptEdge, ptFg)

	sy += 29
	drawTextFace(screen, "Speed", x+11, sy, gfx.FaceSmall(), colorTextMuted)
	speedClr := color.Color(colorText)
	if status.Speed <= 0 {
		speedClr = colorWarn
	} else if status.Speed >= 0.45 {
		speedClr = colorGood
	}
	drawTextRight(screen, fmt.Sprintf("%.2f /tick", status.Speed), rightX-11, sy-1, gfx.FaceMonoBold(), speedClr)
	speedFrac := math.Min(1.0, status.Speed/0.75)
	drawProgressBar(screen, image.Rect(x+11, sy+20, rightX-11, sy+26), speedFrac, speedClr)

	if stallBoxH > 0 {
		sy += 34
		alertBg, alertEdge, alertFg := colorWarnBg, colorWarnEdge, colorWarn
		if status.Point == sailing.PointIrons {
			alertBg, alertEdge, alertFg = colorDangerBg, colorDangerEdge, colorDanger
		}
		ar := image.Rect(x+9, sy, rightX-9, sy+stallBoxH)
		fillRoundedRect(screen, ar, 6, alertBg)
		strokeRoundedRect(screen, ar, 6, 1, alertEdge)
		for i, line := range stallLines {
			drawTextFace(screen, line, ar.Min.X+8, ar.Min.Y+6+i*16, gfx.FaceSmall(), alertFg)
		}
	}
	y = sailCard.Max.Y + 10
	if examine.GetName() == "" && gs.clock != nil {
		drawCard(screen, image.Rect(x, y, rightX, y+92), 8, colorPanelRaised, colorSubtleEdge)
		foodColor, payColor := colorText, colorText
		if gs.stores.Food <= 1 {
			foodColor = colorWarn
		}
		_, due := gs.payday()
		if due > gs.hold.Gold || gs.stores.Arrears > 0 {
			payColor = colorWarn
		}
		drawTextFace(screen, fmt.Sprintf("Food %dd · Morale %d", gs.stores.Food, gs.stores.Morale), x+10, y+8, gfx.FaceSmall(), foodColor)
		drawTextFace(screen, gs.payForecast(), x+10, y+28, gfx.FaceSmall(), payColor)
		hint := "Supplies at port (U)"
		if gs.stores.Morale < lowMorale {
			hint = "Low morale · Speed -25%"
			foodColor = colorDanger
		}
		drawTextFace(screen, hint, x+10, y+48, gfx.FaceSmall(), foodColor)
		hullColor := colorText
		if gs.damage >= 70 {
			hullColor = colorDanger
		} else if gs.damage > 0 {
			hullColor = colorWarn
		}
		drawTextFace(screen, gs.hullLabel(), x+10, y+68, gfx.FaceSmall(), hullColor)
		y += 102
	}

	// 5. Contextual Bottom Card (Examine > Chart Mark > Docked / Calm Sea Status).
	availH := sidePanelRect.Max.Y - y - 10
	if availH < 60 {
		return
	}
	if examine.GetName() != "" {
		nameLines := wrapTextPixels(examine.GetName(), w-22, gfx.FaceHeading())
		if len(nameLines) > 2 {
			nameLines = nameLines[:2]
		}
		isTown := examine.GetType() == "Town"
		hasCycle := ExamineData.Count() > 1
		cardH := 42 + len(nameLines)*18 + 46
		if !isTown {
			cardH += 20
		}
		if hasCycle {
			cardH += 22
		}
		card := image.Rect(x, y, rightX, min(sidePanelRect.Max.Y-10, y+cardH))
		drawCard(screen, card, 8, colorPanelRaised, colorBrassDim)

		header := "EXAMINING"
		if ExamineData.Count() > 0 {
			header = fmt.Sprintf("EXAMINING  %d / %d", ExamineData.CurrentIndex(), ExamineData.Count())
		}
		drawTextFace(screen, header, x+11, y+10, gfx.FaceMicro(), colorBrass)
		ny := y + 26
		for _, line := range nameLines {
			drawTextFace(screen, line, x+11, ny, gfx.FaceHeading(), colorBrassBright)
			ny += 18
		}
		drawDivider(screen, x+11, rightX-11, ny+4, colorSubtleEdge)

		ey := ny + 12
		vesselType := examine.GetType()
		if isTown {
			vesselType = "Harbour Port"
		} else if vesselType == "NPC" {
			vesselType = "Merchant Vessel"
		}
		drawTextFace(screen, "Type", x+11, ey, gfx.FaceSmall(), colorTextMuted)
		drawTextRight(screen, vesselType, rightX-11, ey, gfx.FaceSmall(), colorText)
		ey += 20

		if !isTown {
			drawTextFace(screen, "Flag", x+11, ey, gfx.FaceSmall(), colorTextMuted)
			drawTextRight(screen, examine.GetFlag(), rightX-11, ey, gfx.FaceSmall(), colorHeading)
			ey += 20
		}
		if gs.player != nil {
			dx := float64(examine.GetPos().X - gs.player.GetPos().X)
			dy := float64(examine.GetPos().Y - gs.player.GetPos().Y)
			dist := int(math.Round(math.Hypot(dx, dy)))
			unit := "tiles"
			if dist == 1 {
				unit = "tile"
			}
			drawTextFace(screen, "Distance", x+11, ey, gfx.FaceSmall(), colorTextMuted)
			drawTextRight(screen, fmt.Sprintf("%d %s", dist, unit), rightX-11, ey, gfx.FaceMono(), colorHeadingNeedle)
		}
		if hasCycle {
			drawTextFace(screen, "Use ← / → to cycle targets", x+11, card.Max.Y-21, gfx.FaceSmall(), colorTextDim)
		}
		return
	}

	if ship := gs.quarry(); ship != nil && ViewType == world.ViewTypeMainMap {
		gs.drawPursuit(screen, ship, image.Rect(x, y, rightX, y+72))
		return
	}
	if port := gs.markedPort(); port != nil {
		noteLines := wrapTextPixels(gs.markedLead.Text, w-22, gfx.FaceSmall())
		cardH := 78 + len(noteLines)*16 + 10
		card := image.Rect(x, y, rightX, min(sidePanelRect.Max.Y-10, y+cardH))
		drawCard(screen, card, 8, colorPanelRaised, colorBrassDim)
		drawTextFace(screen, "CHART MARK", x+11, y+10, gfx.FaceMicro(), colorBrass)
		drawTextFace(screen, truncateText(port.GetName(), w-22, gfx.FaceHeading()), x+11, y+26, gfx.FaceHeading(), colorText)

		bearing := bearingTo(gs.player.GetPos(), port)
		bBg, bEd, bFg := colorInfoBg, colorInfoEdge, colorHeadingNeedle
		if strings.HasPrefix(bearing, "Within") {
			bBg, bEd, bFg = colorGoodBg, colorGoodEdge, colorGood
		}
		drawPill(screen, bearing, x+11, y+48, bBg, bEd, bFg)

		noteY := y + 76
		for i, line := range noteLines {
			if noteY+i*16+14 > card.Max.Y-6 {
				break
			}
			drawTextFace(screen, line, x+11, noteY+i*16, gfx.FaceSmall(), colorTextMuted)
		}
		return
	}

	// Avoid duplicating the big Harbour Anchorage arrival banner on opening frame.
	if harbourBannerShowing {
		return
	}

	card := image.Rect(x, y, rightX, min(sidePanelRect.Max.Y-10, y+78))
	drawCard(screen, card, 8, colorPanelWell, colorSubtleEdge)
	switch {
	case ViewType == world.ViewTypeDock && gs.dockTown != nil:
		drawTextFace(screen, "DOCKED IN PORT", x+11, y+10, gfx.FaceMicro(), colorGood)
		drawTextFace(screen, truncateText(gs.dockTown.GetName(), w-22, gfx.FaceHeading()), x+11, y+27, gfx.FaceHeading(), colorText)
		drawTextFace(screen, "Voyage clock paused", x+11, y+49, gfx.FaceSmall(), colorTextMuted)
	case !inMainMap:
		drawTextFace(screen, "VOYAGE PAUSED", x+11, y+10, gfx.FaceMicro(), colorBrass)
		drawTextFace(screen, "Time holds while reading", x+11, y+29, gfx.FaceSmall(), colorTextMuted)
		drawTextFace(screen, "Press Esc to return", x+11, y+49, gfx.FaceSmall(), colorTextDim)
	case gs.adjacentDockTown() != nil:
		port := gs.adjacentDockTown()
		drawTextFace(screen, "HARBOUR ALONGSIDE", x+11, y+10, gfx.FaceMicro(), colorGood)
		drawTextFace(screen, truncateText(port.GetName(), w-22, gfx.FaceHeading()), x+11, y+27, gfx.FaceHeading(), colorText)
		drawTextFace(screen, "Press Enter to visit port", x+11, y+49, gfx.FaceSmall(), colorTextMuted)
	default:
		drawTextFace(screen, "OPEN WATERS", x+11, y+10, gfx.FaceMicro(), colorTextDim)
		drawTextFace(screen, "No waypoint charted", x+11, y+29, gfx.FaceSmall(), colorTextMuted)
		drawTextFace(screen, "Press M for chart · ? for help", x+11, y+49, gfx.FaceSmall(), colorTextDim)
	}
}

// drawActionBar renders the maritime command console: top status & clickable
// shortcut strip above the grouped button row.
func (gs *GameState) drawActionBar(screen *ebiten.Image) {
	fillRect(screen, actionBarRect, colorPanel)
	vector.StrokeLine(screen,
		float32(actionBarRect.Min.X), float32(actionBarRect.Min.Y)+0.5,
		float32(actionBarRect.Max.X), float32(actionBarRect.Min.Y)+0.5,
		1.5, colorBrassDim, false)

	pillText, pillSub, presets, admins := gs.layoutTopStrip()
	topY := actionBarRect.Min.Y + 4
	x := actionBarRect.Min.X + 8
	mx, my := ebiten.CursorPosition()

	if pillText != "" {
		w := drawPill(screen, pillText, x, topY, colorPrimaryBg, colorBrassDim, colorBrassBright)
		x += w + 12
	}
	sf := gfx.FaceSmall()
	sth := gfx.TextHeightFace(sf)
	kh := gfx.TextHeightFace(gfx.FaceKeycap()) + 4

	if pillSub != "" {
		drawTextFace(screen, pillSub, x, topY+(kh-sth)/2, sf, colorText)
		x += gfx.TextWidthFace(pillSub, sf) + 16
	}

	if len(presets) > 0 {
		drawTextFace(screen, "Sail:", x, topY+(kh-sth)/2, sf, colorTextDim)
		for _, p := range presets {
			hovered := mx >= p.rect.Min.X && mx < p.rect.Max.X && my >= p.rect.Min.Y && my < p.rect.Max.Y
			if hovered {
				fillRoundedRect(screen, p.rect, 4, colorPanelRaised)
			}
			px := p.rect.Min.X + 3
			kw := drawKeycap(screen, p.item.keyList(), px, topY, true)
			lblClr := colorTextMuted
			if hovered {
				lblClr = colorText
			}
			drawTextFace(screen, p.item.label, px+kw+4, topY+(kh-sth)/2, sf, lblClr)
		}
	}

	for _, a := range admins {
		hovered := mx >= a.rect.Min.X && mx < a.rect.Max.X && my >= a.rect.Min.Y && my < a.rect.Max.Y
		if hovered {
			fillRoundedRect(screen, a.rect, 4, colorPanelRaised)
		}
		ax := a.rect.Min.X + 4
		kw := drawKeycap(screen, a.item.keyList(), ax, topY, true)
		lblClr := colorTextMuted
		if hovered {
			lblClr = colorText
		}
		drawTextFace(screen, a.item.label, ax+kw+5, topY+(kh-sth)/2, sf, lblClr)
	}

	// Draw action bar buttons and subtle vertical group separators.
	var prevRight int
	for _, b := range gs.buttons {
		if !b.rect.Overlaps(actionBarRect) {
			continue
		}
		if prevRight > 0 && b.rect.Min.X-prevRight >= buttonGap+8 {
			divX := float32(prevRight+b.rect.Min.X) / 2
			vector.StrokeLine(screen, divX, float32(b.rect.Min.Y+6), divX, float32(b.rect.Max.Y-6), 1, colorSubtleEdge, false)
		}
		drawButton(screen, b)
		prevRight = b.rect.Max.X
	}
}

const (
	minimapHeaderHeight = 28
	minimapLegendHeight = 32
)

// drawMinimap renders the world chart framed by dedicated top header and bottom
// legend bars so zero UI badges can ever obscure islands, ports, or ship markers.
func (gs *GameState) drawMinimap(screen *ebiten.Image) {
	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.world.MinimapBase())
	}

	region := overlayRegion()
	fillRect(screen, region, colorScrim)
	chromeH := minimapHeaderHeight + minimapLegendHeight
	b := gs.minimapTex.Bounds()

	scale := 1.0
	if avail := float64(region.Dy() - chromeH - 12); avail < float64(b.Dy()) {
		scale = avail / float64(b.Dy())
	}
	w := int(float64(b.Dx()) * scale)
	h := int(float64(b.Dy()) * scale)

	originX := region.Min.X + (region.Dx()-w)/2
	topY := region.Min.Y + (region.Dy()-chromeH-h)/2
	mapY := topY + minimapHeaderHeight

	headerRect := image.Rect(originX, topY, originX+w, mapY)
	mapRect := image.Rect(originX, mapY, originX+w, mapY+h)
	legendRect := image.Rect(originX, mapRect.Max.Y, originX+w, mapRect.Max.Y+minimapLegendHeight)
	fullCard := image.Rect(originX, topY, originX+w, legendRect.Max.Y)
	drawDropShadow(screen, fullCard, 6)

	// Top chart header bar (keeps title & compass medallion cleanly outside map data).
	fillRect(screen, headerRect, colorModalHeader)
	drawDivider(screen, headerRect.Min.X, headerRect.Max.X, headerRect.Max.Y-1, colorBrassDim)
	tf := gfx.FaceMicro()
	drawTextFace(screen, "WORLD CHART", headerRect.Min.X+14, headerRect.Min.Y+(minimapHeaderHeight-gfx.TextHeightFace(tf))/2, tf, colorBrassBright)

	// Compact North pointer inside top-right of the header bar.
	ncx := float32(headerRect.Max.X - 24)
	ncy := float32(headerRect.Min.Y + minimapHeaderHeight/2)
	drawTriangle(screen, ncx, ncy-6, ncx+3.5, ncy+4, ncx-3.5, ncy+4, colorBrassBright)
	drawTextRight(screen, "N", int(ncx)-8, headerRect.Min.Y+(minimapHeaderHeight-gfx.TextHeightFace(tf))/2, tf, colorBrassBright)

	// Chart terrain raster.
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(originX), float64(mapY))
	screen.DrawImage(gs.minimapTex, op)

	// Subtle cartographic lat/lon rhumb grid over the chart.
	gridClr := nrgba(238, 222, 182, 32)
	for i := 1; i < 8; i++ {
		gx := float32(originX + w*i/8)
		gy := float32(mapY + h*i/8)
		vector.StrokeLine(screen, gx, float32(mapY), gx, float32(mapY+h), 1, gridClr, false)
		vector.StrokeLine(screen, float32(originX), gy, float32(originX+w), gy, 1, gridClr, false)
	}

	cw, ch := gs.world.MinimapCellSize()
	cw, ch = cw*float32(scale), ch*float32(scale)
	project := func(pos common.Coordinates) image.Point {
		return image.Pt(originX+int(float32(pos.X)*cw), mapY+int(float32(pos.Y)*ch))
	}

	// Crisp circular town dots with dark navy halos.
	for _, t := range gs.towns.GetTowns() {
		pt := project(t.GetPos())
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 4.5, colorBgDeep, true)
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 3.0, color.RGBA{R: 236, G: 112, B: 88, A: 255}, true)
	}

	// On-screen viewport frame with comfortable minimum footprint so the cyan
	// frame stays clearly separated around the white directional ship chevron.
	vpr := window.GetViewportRegion(gs.player.GetPos())
	vpRect := image.Rect(
		originX+int(float32(vpr.X)*cw),
		mapY+int(float32(vpr.Y)*ch),
		originX+int(float32(vpr.X+vpr.Cols)*cw),
		mapY+int(float32(vpr.Y+vpr.Rows)*ch),
	)
	if vpRect.Dx() < 28 {
		pad := (28 - vpRect.Dx()) / 2
		vpRect.Min.X -= pad
		vpRect.Max.X += pad
	}
	if vpRect.Dy() < 22 {
		pad := (22 - vpRect.Dy()) / 2
		vpRect.Min.Y -= pad
		vpRect.Max.Y += pad
	}
	vpRect = vpRect.Intersect(mapRect.Inset(2))
	fillRect(screen, vpRect, nrgba(86, 214, 236, 36))
	strokeRoundedRect(screen, vpRect.Inset(-1), 3, 1.5, colorBgDeep)
	strokeRoundedRect(screen, vpRect, 3, 1.8, colorHeadingNeedle)

	// Marked port beacon & dashed bearing line.
	if port := gs.markedPort(); port != nil {
		drawChartMark(screen, mapRect, project(port.GetPos()), project(gs.player.GetPos()), port.GetName())
	}

	// High-contrast directional player ship chevron drawn last for top priority,
	// comfortably centered inside the cyan On screen viewport frame.
	shipPt := project(gs.player.GetPos())
	sx, sy := float32(shipPt.X), float32(shipPt.Y)
	hx, hy := facingVector(gs.player.GetFacing())
	hpx, hpy := -hy, hx
	drawTriangle(screen,
		sx+float32(hx)*7.5, sy+float32(hy)*7.5,
		sx-float32(hx)*4.5+float32(hpx)*5.2, sy-float32(hy)*4.5+float32(hpy)*5.2,
		sx-float32(hx)*4.5-float32(hpx)*5.2, sy-float32(hy)*4.5-float32(hpy)*5.2,
		colorBgDeep)
	drawTriangle(screen,
		sx+float32(hx)*6.0, sy+float32(hy)*6.0,
		sx-float32(hx)*3.2+float32(hpx)*3.8, sy-float32(hy)*3.2+float32(hpy)*3.8,
		sx-float32(hx)*3.2-float32(hpx)*3.8, sy-float32(hy)*3.2-float32(hpy)*3.8,
		color.White)

	// Bottom legend strip with actual visual swatches.
	fillRect(screen, legendRect, colorModalHeader)
	drawDivider(screen, legendRect.Min.X, legendRect.Max.X, legendRect.Min.Y, colorBrassDim)

	lx := legendRect.Min.X + 16
	ly := legendRect.Min.Y + minimapLegendHeight/2
	sf := gfx.FaceSmall()
	sth := gfx.TextHeightFace(sf)

	drawTriangle(screen, float32(lx+5), float32(ly), float32(lx-4), float32(ly-4), float32(lx-4), float32(ly+4), color.White)
	drawTextFace(screen, "Your ship", lx+11, ly-sth/2, sf, colorText)
	lx += 96

	vector.DrawFilledCircle(screen, float32(lx), float32(ly), 3.5, color.RGBA{R: 236, G: 112, B: 88, A: 255}, true)
	drawTextFace(screen, "Ports", lx+10, ly-sth/2, sf, colorText)
	lx += 68

	strokeRoundedRect(screen, image.Rect(lx-5, ly-5, lx+7, ly+5), 2, 1.5, colorHeadingNeedle)
	drawTextFace(screen, "On screen", lx+14, ly-sth/2, sf, colorHeadingNeedle)
	lx += 102

	if gs.markedPort() != nil {
		vector.StrokeCircle(screen, float32(lx), float32(ly), 4.5, 1.5, colorBrassBright, true)
		drawTextFace(screen, "Marked bearing", lx+11, ly-sth/2, sf, colorBrassBright)
	}

	strokeRect(screen, fullCard, colorBrass)
	strokeRect(screen, fullCard.Inset(-1), colorBrassDim)
}

// minimapBounds is the chart plus its header and legend, for the layout test.
func (gs *GameState) minimapBounds() image.Rectangle {
	region := overlayRegion()
	chromeH := minimapHeaderHeight + minimapLegendHeight
	side := window.MiniMapArea.Height

	scale := 1.0
	if avail := float64(region.Dy() - chromeH - 12); avail < float64(side) {
		scale = avail / float64(side)
	}
	w := int(float64(window.MiniMapArea.Width) * scale)
	h := int(float64(side) * scale)

	originX := region.Min.X + (region.Dx()-w)/2
	originY := region.Min.Y + (region.Dy()-chromeH-h)/2
	return image.Rect(originX, originY, originX+w, originY+h+chromeH)
}

// drawDebugOverlay prints window, viewport and world geometry behind F3.
func (gs *GameState) drawDebugOverlay(screen *ebiten.Image) {
	info := debugOverlayText(gs.player.GetPos(), gs.wind) + fmt.Sprintf("Seed: %d", gs.seed)
	lines := strings.Split(strings.TrimRight(info, "\n"), "\n")
	f := gfx.FaceMono()
	maxW := 0
	for _, l := range lines {
		if lw := gfx.TextWidthFace(l, f); lw > maxW {
			maxW = lw
		}
	}
	r := image.Rect(10, 10, 10+maxW+20, 10+len(lines)*17+16)
	fillRoundedRect(screen, r, 6, nrgba(13, 18, 26, 228))
	strokeRoundedRect(screen, r, 6, 1, colorBrassDim)
	for i, l := range lines {
		drawTextFace(screen, l, r.Min.X+10, r.Min.Y+8+i*17, f, colorHeading)
	}
}

// main boots the game and hands the loop to Ebiten.
func main() {
	logger := createLogger()
	logger.Info("Starting...")
	logger.Info(fmt.Sprintf("Window Dimensions %+v", window.Window))
	logger.Info(fmt.Sprintf("Viewable Area %+v", window.ViewPort))

	seed := flag.Uint64("seed", rand.Uint64(), "replay a voyage by its F3 seed")
	flag.Parse()
	gs := newVoyage(logger, *seed)
	gs.startedAt = time.Now()
	gs.splashImage = loadSplash()
	gs.refreshActionBar()

	ebiten.SetWindowSize(window.Window.Width, window.Window.Height)
	ebiten.SetWindowTitle("Pirate Wars")
	ebiten.SetWindowIcon(windowIcons())
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)

	if err := ebiten.RunGame(gs); err != nil && !errors.Is(err, ebiten.Termination) {
		log.Fatalf("pirate-wars exited: %v", err)
	}
	logger.Info("Exiting...")
}
