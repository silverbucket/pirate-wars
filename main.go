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

const splashDuration = 2 * time.Second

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

	buttons      []button
	startedAt    time.Time
	travelRate   int
	tickProgress int
	splashImage  *ebiten.Image
	minimapTex   *ebiten.Image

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
	stream := func(domain uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, domain)) }
	sailingCfg := sailing.LoadConfig("sailing.cfg")
	economyCfg := economy.LoadConfig("economy.cfg")
	gs := GameState{
		seed:        seed,
		travelRate:  1,
		initialized: false,
		sailingCfg:  sailingCfg,
		wind:        sailing.NewWindWithRNG(sailingCfg, stream(1)),
		economyCfg:  economyCfg,
		clock:       economy.NewClock(economyCfg.TicksPerDay),
		hold:        player.NewHold(economyCfg),
	}
	gs.logger = logger
	gs.world = world.Init(gs.logger, stream(2))
	gs.towns = town.Init(gs.world, gs.logger, economyCfg, stream(3))
	gs.npcs = npc.Init(gs.towns, gs.world, gs.logger, economyCfg, stream(4))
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
		// Any key or click skips the title card. A fixed unskippable wait is a
		// toll charged on every launch, and it is paid most often by whoever is
		// restarting the game the most.
		if len(pressedKeyNames()) > 0 || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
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

	viewport := screen.SubImage(viewportRect).(*ebiten.Image)
	highlight := ExamineData.GetFocusedEntity()
	motion := world.Motion{
		Time:        float64(gs.clock.CurrentTick())*gs.sailingCfg.TickDuration().Seconds() + float64(gs.tickProgress)/(1000*float64(ebiten.TPS())),
		TickSeconds: gs.sailingCfg.TickDuration().Seconds(),
	}
	gs.world.Draw(viewport, gs.player, gs.visibleNPCs(), highlight, motion)

	showHarbourBanner := !gs.paused && ViewType == world.ViewTypeMainMap && gs.player.GetSail() == sailing.SailFurled && gs.activeNotice() == ""
	var harbourPort *town.Town
	if showHarbourBanner {
		harbourPort = gs.adjacentDockTown()
	}

	// Draw subtle floating port nameplates over towns on screen when sailing or examining.
	if ViewType == world.ViewTypeMainMap || ViewType == world.ViewTypeExamine {
		gs.drawViewportPortLabels(screen, harbourPort)
	}

	if ViewType == world.ViewTypeMiniMap {
		gs.drawMinimap(screen)
	}

	// The panel and bar are chrome and draw last, so nothing can paint over
	// their borders or captions.
	gs.drawSidePanel(screen, highlight)
	gs.drawActionBar(screen)

	if hasOverlay() {
		gs.drawOverlay(screen)
	}
	if harbourPort != nil {
		drawHarbour(screen, harbourPort.GetName())
	}
	gs.drawNotice(screen)
	if debugOverlayVisible {
		gs.drawDebugOverlay(screen)
	}
}

// Layout implements ebiten.Game.
func (gs *GameState) Layout(int, int) (int, int) {
	return window.Window.Width, window.Window.Height
}

// drawViewportPortLabels places subtle floating nameplates near visible ports so
// captains can read the coast without opening Examine.
func (gs *GameState) drawViewportPortLabels(screen *ebiten.Image, skipPort *town.Town) {
	if gs.towns == nil || gs.player == nil {
		return
	}
	cell := float64(window.CellSize)
	vw := float64(viewportRect.Dx())
	vh := float64(viewportRect.Dy())
	pp := gs.player.GetPos()
	camX := math.Max(0, math.Min((float64(pp.X)+0.5)*cell-vw/2, float64(common.WorldCols)*cell-vw))
	camY := math.Max(0, math.Min((float64(pp.Y)+0.5)*cell-vh/2, float64(common.WorldRows)*cell-vh))

	f := gfx.FaceMicro()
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
		cx := int((float64(minX+maxX)/2.0+0.5)*cell - camX)
		topY := int(float64(minY)*cell - camY)
		if cx < 40 || cx > viewportRect.Dx()-40 || topY < 28 || topY > actionBarRect.Min.Y-24 {
			continue
		}
		name := t.GetName()
		tw := gfx.TextWidthFace(name, f)
		w := tw + 16
		h := th + 8
		r := image.Rect(cx-w/2, topY-h-6, cx+w/2, topY-6)
		if r.Min.Y < 8 {
			r = image.Rect(cx-w/2, topY+int(cell)+6, cx+w/2, topY+int(cell)+6+h)
		}
		fillRoundedRect(screen, r, 5, nrgba(15, 22, 33, 215))
		strokeRoundedRect(screen, r, 5, 1, colorBrassDim)
		drawTextFace(screen, name, r.Min.X+8, r.Min.Y+(h-th)/2, f, colorBrassBright)
	}
}

// drawSplash paints the framed title card over a warm maritime backdrop, or a
// clean typographic fallback when the artwork is missing.
func (gs *GameState) drawSplash(screen *ebiten.Image) {
	// Deep maritime midnight-navy backdrop matching the in-game instrument palette.
	screen.Fill(colorBgDeep)
	outer := image.Rect(14, 14, window.Window.Width-14, window.Window.Height-14)
	strokeRoundedRect(screen, outer, 10, 1, colorSubtleEdge)

	if gs.splashImage != nil {
		b := gs.splashImage.Bounds()
		availH := float64(window.Window.Height - 48)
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

		strokeRect(screen, frame.Inset(-2), colorBrass)
		strokeRect(screen, frame.Inset(-6), colorBrassDim)
	} else {
		drawTextCentered(screen, "PIRATE WARS", window.Window.Width/2, window.Window.Height/2-24, gfx.FaceDisplay(), colorBrassBright)
	}

	// Bottom prompt pill.
	prompt := "Press any key or click to set sail"
	pf := gfx.FaceMedium()
	pw := gfx.TextWidthFace(prompt, pf) + 36
	ph := gfx.TextHeightFace(pf) + 16
	pr := image.Rect((window.Window.Width-pw)/2, window.Window.Height-66, (window.Window.Width+pw)/2, window.Window.Height-66+ph)
	drawDropShadow(screen, pr, float32(ph)/2)
	fillRoundedRect(screen, pr, float32(ph)/2, nrgba(17, 24, 36, 236))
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
// sailing telemetry, and contextual waypoint / examine card.
func (gs *GameState) drawSidePanel(screen *ebiten.Image, examine entities.ViewableEntity) {
	fillRect(screen, sidePanelRect, colorPanel)
	// Subtle vertical brass-slate seam dividing the ocean viewport and console.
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

	// 1. Vessel Header + Speed / Paused Pill + Day/Clock.
	drawTextFace(screen, "GALLEON", x, y+1, gfx.FaceHeading(), colorBrassBright)

	rateLabel := fmt.Sprintf("%dx", gs.travelRate)
	rateBg, rateEdge, rateFg := colorPanelRaised, colorPanelEdge, colorTextMuted
	if gs.paused {
		rateLabel = "PAUSED"
		rateBg, rateEdge, rateFg = colorWarnBg, colorWarnEdge, colorWarn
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

	// Gold row
	drawCoinIcon(screen, float32(x+16), float32(y+18), 5.5)
	drawTextFace(screen, "Gold", x+28, y+11, gfx.FaceSmall(), colorTextMuted)
	drawTextRight(screen, fmt.Sprintf("%dg", status.Gold), rightX-11, y+10, gfx.FaceMonoBold(), colorHeading)

	drawDivider(screen, x+10, rightX-10, y+32, colorSubtleEdge)

	// Cargo row + sleek hold fill bar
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
	compassCard := image.Rect(x, y, rightX, y+174)
	drawCard(screen, compassCard, 8, colorPanelRaised, colorSubtleEdge)

	cx := x + w/2
	compassRect := image.Rect(cx-compassSize/2, y+12, cx+compassSize/2, y+12+compassSize)
	drawCompass(screen, compassRect, status.Heading, gs.wind)

	legY := compassRect.Max.Y + 12
	// Left legend: Heading
	vector.DrawFilledCircle(screen, float32(x+15), float32(legY+7), 3.5, colorHeadingNeedle, true)
	drawTextFace(screen, fmt.Sprintf("Helm %s", common.FacingLabel(status.Heading)), x+24, legY, gfx.FaceSmall(), colorHeadingNeedle)
	// Right legend: Wind
	windStr := "Calm"
	if gs.wind != nil {
		windStr = fmt.Sprintf("Wind %s (%d)", gs.wind.Label(), gs.wind.Strength)
	}
	drawTextRight(screen, windStr, rightX-10, legY, gfx.FaceSmall(), colorWindNeedle)
	y = compassCard.Max.Y + 10

	// 4. Sailing Telemetry Card (Sail setting, Point of sail, Speed + bar, Stall warning).
	stall := status.stallReason()
	sailCardH := 106
	if stall != "" {
		sailCardH += 46
	}
	sailCard := image.Rect(x, y, rightX, y+sailCardH)
	drawCard(screen, sailCard, 8, colorPanelRaised, colorSubtleEdge)

	sy := y + 11
	// Sail row with 3-step canvas pip gauge
	drawTextFace(screen, "Sail", x+11, sy, gfx.FaceSmall(), colorTextMuted)
	sailVal := status.Sail.Label()
	sailClr := color.Color(colorText)
	filledPips := 0
	switch status.Sail {
	case sailing.SailFull:
		filledPips = 3
		sailClr = colorGood
	case sailing.SailHalf:
		filledPips = 2
		sailClr = colorHeading
	case sailing.SailFurled:
		filledPips = 0
		sailClr = colorWarn
	}
	drawTextRight(screen, sailVal, rightX-56, sy, gfx.FaceMedium(), sailClr)
	// 3 sail pips
	for i := 0; i < 3; i++ {
		pr := image.Rect(rightX-48+i*13, sy+3, rightX-48+i*13+10, sy+12)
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
	// Point of sail semantic pill
	drawTextFace(screen, "Point", x+11, sy+2, gfx.FaceSmall(), colorTextMuted)
	ptLabel := fmt.Sprintf("%s ×%.2f", status.Point.ShortLabel(), status.PointMult)
	ptBg, ptEdge, ptFg := pointOfSailBadgeColors(status.Point)
	ptW := gfx.TextWidthFace(ptLabel, gfx.FaceMicro()) + 16
	drawPill(screen, ptLabel, rightX-10-ptW, sy, ptBg, ptEdge, ptFg)

	sy += 29
	// Speed numeric + mini efficiency bar
	drawTextFace(screen, "Speed", x+11, sy, gfx.FaceSmall(), colorTextMuted)
	speedClr := color.Color(colorText)
	if status.Speed <= 0 {
		speedClr = colorWarn
	} else if status.Speed >= 0.45 {
		speedClr = colorGood
	}
	drawTextRight(screen, fmt.Sprintf("%.2f kn", status.Speed), rightX-11, sy-1, gfx.FaceMonoBold(), speedClr)
	speedFrac := math.Min(1.0, status.Speed/0.75)
	drawProgressBar(screen, image.Rect(x+11, sy+20, rightX-11, sy+26), speedFrac, speedClr)

	if stall != "" {
		sy += 34
		alertBg, alertEdge, alertFg := colorWarnBg, colorWarnEdge, colorWarn
		if status.Point == sailing.PointIrons {
			alertBg, alertEdge, alertFg = colorDangerBg, colorDangerEdge, colorDanger
		}
		ar := image.Rect(x+9, sy, rightX-9, sy+38)
		fillRoundedRect(screen, ar, 6, alertBg)
		strokeRoundedRect(screen, ar, 6, 1, alertEdge)
		lines := wrapText(stall, 26)
		for i, line := range lines {
			if i >= 2 {
				break
			}
			drawTextFace(screen, line, ar.Min.X+8, ar.Min.Y+5+i*15, gfx.FaceSmall(), alertFg)
		}
	}
	y = sailCard.Max.Y + 10

	// 5. Contextual Bottom Card (Examine > Chart Mark > Quick Helm Note).
	availH := sidePanelRect.Max.Y - y - 10
	if availH < 64 {
		return
	}
	if examine.GetName() != "" {
		card := image.Rect(x, y, rightX, min(sidePanelRect.Max.Y-10, y+138))
		drawCard(screen, card, 8, colorPanelRaised, colorBrassDim)
		drawTextFace(screen, "EXAMINING", x+11, y+10, gfx.FaceMicro(), colorBrass)
		drawTextFace(screen, examine.GetName(), x+11, y+26, gfx.FaceHeading(), colorBrassBright)
		drawDivider(screen, x+11, rightX-11, y+47, colorSubtleEdge)

		ey := y + 54
		if examine.GetType() == "Town" {
			drawTextFace(screen, "Type", x+11, ey, gfx.FaceSmall(), colorTextMuted)
			drawTextRight(screen, "Harbour Port", rightX-11, ey, gfx.FaceSmall(), colorText)
			ey += 20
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
		} else {
			drawTextFace(screen, "Vessel", x+11, ey, gfx.FaceSmall(), colorTextMuted)
			drawTextRight(screen, examine.GetType(), rightX-11, ey, gfx.FaceSmall(), colorText)
			ey += 20
			drawTextFace(screen, "Flag", x+11, ey, gfx.FaceSmall(), colorTextMuted)
			drawTextRight(screen, examine.GetFlag(), rightX-11, ey, gfx.FaceSmall(), colorHeading)
		}
		drawTextFace(screen, "Use ← / → to cycle targets", x+11, card.Max.Y-22, gfx.FaceMicro(), colorTextDim)
		return
	}

	if port := gs.markedPort(); port != nil {
		card := image.Rect(x, y, rightX, min(sidePanelRect.Max.Y-10, y+148))
		drawCard(screen, card, 8, colorPanelRaised, colorBrassDim)
		drawTextFace(screen, "CHART MARK", x+11, y+10, gfx.FaceMicro(), colorBrass)
		drawTextFace(screen, port.GetName(), x+11, y+26, gfx.FaceHeading(), colorText)

		bearing := bearingTo(gs.player.GetPos(), port)
		bBg, bEd, bFg := colorInfoBg, colorInfoEdge, colorHeadingNeedle
		if strings.HasPrefix(bearing, "Within") {
			bBg, bEd, bFg = colorGoodBg, colorGoodEdge, colorGood
		}
		drawPill(screen, bearing, x+11, y+48, bBg, bEd, bFg)

		noteY := y + 76
		for i, line := range wrapText(gs.markedLead.Text, 27) {
			if noteY+i*15+14 > card.Max.Y-6 {
				break
			}
			drawTextFace(screen, line, x+11, noteY+i*15, gfx.FaceSmall(), colorTextMuted)
		}
		return
	}

	// Quiet helpful status card so the lower console feels purposeful.
	card := image.Rect(x, y, rightX, min(sidePanelRect.Max.Y-10, y+86))
	drawCard(screen, card, 8, colorPanelWell, colorSubtleEdge)
	if port := gs.adjacentDockTown(); port != nil {
		drawTextFace(screen, "HARBOUR ALONGSIDE", x+11, y+10, gfx.FaceMicro(), colorGood)
		drawTextFace(screen, port.GetName(), x+11, y+27, gfx.FaceHeading(), colorText)
		drawTextFace(screen, "Press Enter to visit port.", x+11, y+49, gfx.FaceSmall(), colorTextMuted)
	} else {
		drawTextFace(screen, "OPEN WATERS", x+11, y+10, gfx.FaceMicro(), colorTextDim)
		drawTextFace(screen, "No waypoint charted", x+11, y+27, gfx.FaceSmall(), colorTextMuted)
		drawTextFace(screen, "Press M for chart · ? for help", x+11, y+48, gfx.FaceSmall(), colorTextDim)
	}
}

// drawActionBar renders the maritime command console: top status & shortcut strip
// with a view pill, sail presets, and right-aligned utility keys, above the button row.
func (gs *GameState) drawActionBar(screen *ebiten.Image) {
	fillRect(screen, actionBarRect, colorPanel)
	// Brass hairline top trim separating the map from the command deck.
	vector.StrokeLine(screen,
		float32(actionBarRect.Min.X), float32(actionBarRect.Min.Y)+0.5,
		float32(actionBarRect.Max.X), float32(actionBarRect.Min.Y)+0.5,
		1.5, colorBrassDim, false)

	title, keyMap := actionBarContext()
	topY := actionBarRect.Min.Y + 5
	x := actionBarRect.Min.X + 8

	// View badge pill on the far left.
	if title != "" {
		w := drawPill(screen, strings.ToUpper(title), x, topY, colorPrimaryBg, colorBrassDim, colorBrassBright)
		x += w + 14
	}

	// Non-button sail presets rendered with crisp miniature keycaps.
	var presets, admin []keyItem
	for _, k := range keyMap {
		if k.label == "" {
			continue
		}
		switch k.cat {
		case KeyCatSailPreset:
			presets = append(presets, k)
		case KeyCatAdmin:
			admin = append(admin, k)
		}
	}

	sf := gfx.FaceSmall()
	sth := gfx.TextHeightFace(sf)
	kh := gfx.TextHeightFace(gfx.FaceKeycap()) + 5
	if len(presets) > 0 {
		drawTextFace(screen, "Sail:", x, topY+(kh-sth)/2, sf, colorTextDim)
		x += gfx.TextWidthFace("Sail:", sf) + 8
		for _, p := range presets {
			kw := drawKeycap(screen, p.keyList(), x, topY, true)
			x += kw + 4
			drawTextFace(screen, p.label, x, topY+(kh-sth)/2, sf, colorTextMuted)
			x += gfx.TextWidthFace(p.label, sf) + 12
		}
	}

	// Right-aligned admin shortcuts (Help, Quit) so they stay tidy and discoverable.
	rx := actionBarRect.Max.X - 10
	for i := len(admin) - 1; i >= 0; i-- {
		a := admin[i]
		lw := gfx.TextWidthFace(a.label, sf)
		rx -= lw
		drawTextFace(screen, a.label, rx, topY+(kh-sth)/2, sf, colorTextMuted)
		kw := gfx.TextWidthFace(a.keyList(), gfx.FaceKeycap()) + 10
		rx -= kw + 5
		drawKeycap(screen, a.keyList(), rx, topY, true)
		rx -= 14
	}

	for _, b := range gs.buttons {
		if b.rect.Overlaps(actionBarRect) {
			drawButton(screen, b)
		}
	}
}

// drawMinimap renders the world chart: the cached terrain raster, subtle chart
// grid, rounded town markers, viewport box, player beacon, marked route, and legend.
func (gs *GameState) drawMinimap(screen *ebiten.Image) {
	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.world.MinimapBase())
	}

	region := overlayRegion()
	fillRect(screen, region, colorScrim)
	legendHeight := 34
	b := gs.minimapTex.Bounds()

	scale := 1.0
	if avail := float64(region.Dy() - legendHeight - 16); avail < float64(b.Dy()) {
		scale = avail / float64(b.Dy())
	}
	w := int(float64(b.Dx()) * scale)
	h := int(float64(b.Dy()) * scale)

	originX := region.Min.X + (region.Dx()-w)/2
	originY := region.Min.Y + (region.Dy()-legendHeight-h)/2

	mapRect := image.Rect(originX, originY, originX+w, originY+h)
	fullCard := image.Rect(originX, originY, originX+w, originY+h+legendHeight)
	drawDropShadow(screen, fullCard, 8)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(originX), float64(originY))
	screen.DrawImage(gs.minimapTex, op)

	// Subtle cartographic lat/lon rhumb grid over the chart.
	gridClr := nrgba(238, 222, 182, 34)
	for i := 1; i < 8; i++ {
		gx := float32(originX + w*i/8)
		gy := float32(originY + h*i/8)
		vector.StrokeLine(screen, gx, float32(originY), gx, float32(originY+h), 1, gridClr, false)
		vector.StrokeLine(screen, float32(originX), gy, float32(originX+w), gy, 1, gridClr, false)
	}

	cw, ch := gs.world.MinimapCellSize()
	cw, ch = cw*float32(scale), ch*float32(scale)
	project := func(pos common.Coordinates) image.Point {
		return image.Pt(originX+int(float32(pos.X)*cw), originY+int(float32(pos.Y)*ch))
	}

	// Crisp circular town dots with dark navy halos.
	for _, t := range gs.towns.GetTowns() {
		pt := project(t.GetPos())
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 4.5, colorBgDeep, true)
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 3.0, color.RGBA{R: 236, G: 112, B: 88, A: 255}, true)
	}

	// Current on-screen viewport rectangle.
	vpr := window.GetViewportRegion(gs.player.GetPos())
	vpRect := image.Rect(
		originX+int(float32(vpr.X)*cw),
		originY+int(float32(vpr.Y)*ch),
		originX+int(float32(vpr.X+vpr.Cols)*cw),
		originY+int(float32(vpr.Y+vpr.Rows)*ch),
	)
	fillRect(screen, vpRect, nrgba(86, 214, 236, 36))
	strokeRoundedRect(screen, vpRect, 2, 1.5, colorHeadingNeedle)

	// Marked port beacon & dashed course line.
	if port := gs.markedPort(); port != nil {
		drawChartMark(screen, mapRect, project(port.GetPos()), project(gs.player.GetPos()), port.GetName())
	}

	// High-contrast player ship beacon.
	shipPt := project(gs.player.GetPos())
	vector.DrawFilledCircle(screen, float32(shipPt.X), float32(shipPt.Y), 8, nrgba(86, 214, 236, 85), true)
	drawDiamond(screen, float32(shipPt.X), float32(shipPt.Y), 6, colorBgDeep)
	drawDiamond(screen, float32(shipPt.X), float32(shipPt.Y), 4.2, color.White)

	// Miniature cartographic title pill in top-left of chart.
	tf := gfx.FaceMicro()
	titleTxt := "WORLD CHART"
	tbW := gfx.TextWidthFace(titleTxt, tf) + 22
	tbH := gfx.TextHeightFace(tf) + 10
	titleBadge := image.Rect(mapRect.Min.X+10, mapRect.Min.Y+10, mapRect.Min.X+10+tbW, mapRect.Min.Y+10+tbH)
	fillRoundedRect(screen, titleBadge, 5, nrgba(15, 22, 33, 225))
	strokeRoundedRect(screen, titleBadge, 5, 1, colorBrassDim)
	drawTextFace(screen, titleTxt, titleBadge.Min.X+11, titleBadge.Min.Y+(tbH-gfx.TextHeightFace(tf))/2, tf, colorBrassBright)

	// Miniature north compass medallion in top-right of chart.
	ncx := float32(mapRect.Max.X - 24)
	ncy := float32(mapRect.Min.Y + 32)
	vector.DrawFilledCircle(screen, ncx, ncy, 13, nrgba(15, 22, 33, 225), true)
	vector.StrokeCircle(screen, ncx, ncy, 13, 1, colorBrassDim, true)
	drawTriangle(screen, ncx, ncy-9, ncx+3.2, ncy, ncx-3.2, ncy, colorBrassBright)
	drawTriangle(screen, ncx, ncy+9, ncx+3.2, ncy, ncx-3.2, ncy, colorTextDim)
	drawTextCentered(screen, "N", int(ncx), int(ncy)-25, tf, colorBrassBright)

	// Bottom legend strip with actual visual swatches.
	legendRect := image.Rect(mapRect.Min.X, mapRect.Max.Y, mapRect.Max.X, mapRect.Max.Y+legendHeight)
	fillRect(screen, legendRect, colorModalHeader)
	drawDivider(screen, legendRect.Min.X, legendRect.Max.X, legendRect.Min.Y, colorBrassDim)

	lx := legendRect.Min.X + 16
	ly := legendRect.Min.Y + legendHeight/2
	sf := gfx.FaceSmall()
	sth := gfx.TextHeightFace(sf)

	drawDiamond(screen, float32(lx), float32(ly), 4.5, color.White)
	drawTextFace(screen, "Your ship", lx+11, ly-sth/2, sf, colorText)
	lx += 94

	vector.DrawFilledCircle(screen, float32(lx), float32(ly), 3.5, color.RGBA{R: 236, G: 112, B: 88, A: 255}, true)
	drawTextFace(screen, "Ports", lx+10, ly-sth/2, sf, colorText)
	lx += 68

	strokeRoundedRect(screen, image.Rect(lx-5, ly-5, lx+7, ly+5), 2, 1.5, colorHeadingNeedle)
	drawTextFace(screen, "On screen", lx+14, ly-sth/2, sf, colorHeadingNeedle)
	lx += 100

	if gs.markedPort() != nil {
		vector.StrokeCircle(screen, float32(lx), float32(ly), 4.5, 1.5, colorBrassBright, true)
		drawTextFace(screen, "Marked port", lx+11, ly-sth/2, sf, colorBrassBright)
	}

	// Crisp brass frame wrapping both chart and legend (square outer edges match map raster).
	strokeRect(screen, fullCard, colorBrass)
	strokeRect(screen, fullCard.Inset(-1), colorBrassDim)
}

// minimapBounds is the chart plus its legend, for the layout test.
func (gs *GameState) minimapBounds() image.Rectangle {
	region := overlayRegion()
	legendHeight := 34
	side := window.MiniMapArea.Height

	scale := 1.0
	if avail := float64(region.Dy() - legendHeight - 16); avail < float64(side) {
		scale = avail / float64(side)
	}
	w := int(float64(window.MiniMapArea.Width) * scale)
	h := int(float64(side) * scale)

	originX := region.Min.X + (region.Dx()-w)/2
	originY := region.Min.Y + (region.Dy()-legendHeight-h)/2
	return image.Rect(originX, originY, originX+w, originY+h+legendHeight)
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
