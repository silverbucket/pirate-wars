package game

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/hail"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/player"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/storage"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"go.uber.org/zap"
)

var ViewType = world.ViewTypeMainMap

type GameState struct {
	siege                    portSiege
	harbourFight             *harbourFight
	blockade                 blockade
	pilots                   pilotRecord
	pilotCall                pilotCall
	pirateRoutes             map[string]*pirateRoute // Ways home to each port they use.
	pirates                  []*pirateState
	quiet                    []quietWater
	pirateCount              int
	soldFitting              ship.Fitting // This visit, at this yard page.
	pirate                   *pirateState
	diversion                diversionOffer
	retryDue                 int
	waitPort                 string
	merchantPassage          merchantPassage
	zones                    *seaZones
	startingBerth            common.Coordinates
	chartSeed                uint64
	months                   monthPassage
	season                   seasonAshore
	yearPreview              *yearAshore
	deeds                    []Deed
	readingDeeds             bool
	event                    string // See oneEvent.
	talk                     []Deed // Waiting to be told. See readRenown.
	deedNews                 deedNews
	deedPage                 int
	progress                 careerTotals
	guided                   bool // A first career, which opens on the short quay.
	quay                     quayMemory
	unlocks                  careerUnlocks
	settings                 gameSettings
	sound                    *speaker
	storageNote              string // Shown on the title when careers cannot be kept.
	windSource, traderSource *rand.PCG

	ending         careerEnd
	captainLost    bool
	foundered      bool // The last of the hull went to a squall, not the shoals.
	watch          watchSettings
	course         shipCourse
	company        shipCompany
	creator        creatorState
	watchOpen      bool
	expeditionOpen bool
	trip           expedition
	hideout        hideout
	fleet          tradeSloop
	prizes         []*prizeShip
	crossing       *shoreRun
	roads          map[common.Coordinates]*town.Town
	orderBoat      boatOrder
	flagName       string // Yours, once you command a ship you took.
	ships          shipsView
	home           homePort
	banked         int
	debt           rescueDebt
	wreckage       lostCargo
	sunk           []lostCargo // What ships you sank left behind.
	loss           lossPlan
	lastVoyage     lastVoyage
	order          fleetOrder
	companyPage    companyPage
	heroIndex      int
	crewIndex      int // Selected card on the crew screen.
	pickedPost     assignment
	pickIndex      int
	memorialIndex  int
	storyPage      int
	recruits       []officer // One waits in each port, in port order.
	faces          []int
	portraits      map[int]int
	stores         upkeep
	flagship       ship.Ship
	shipIDs        ship.Counter
	offers         letterOffers

	saves         careerSaves
	careers       []careerEntry // What the title screen offers.
	careerSel     int
	armed         string // A command that needs a second press.
	focused       bool
	purse         int // Gold on the first day.
	mail          shipMail
	history       []logEntry
	logPage       int
	logReturnView int

	seed         uint64
	paused       bool
	initialized  bool
	logger       *zap.SugaredLogger
	world        *world.MapView
	player       *entities.Avatar
	npcs         *npc.Npcs
	towns        *town.Towns
	sailingCfg   sailing.Config
	wind         *sailing.Wind
	economyCfg   economy.Config
	clock        *economy.Clock
	hold         player.Hold
	storePassage passageEstimate

	letterPassage  passageEstimate
	dockTown       *town.Town
	dockPage       dockPage
	yard           yardVisit
	tavernRumor    tavern.Rumor
	buyers         []buyerReport
	coasting       coastingRun
	compareLoads   bool
	freightReceipt string
	freightResult  freightResult
	freightLead    coastalLot
	buyerSel       int
	news           npc.News              // What each port knows of the others.
	heard          map[string]bool       // Ports whose speciality you know.
	specials       map[string]*special   // Dealt from the chart, like the zones.
	sightings      map[string]npc.Report // Ports as you last left them.
	newsPaid       int
	markedLead     tavern.Rumor
	post           postAccount
	job            courierJob
	courierPaid    int
	guardPaid      int
	guardLoss      string
	shareResult    string
	contrabandOpen bool
	pastCustoms    bool // They have had their one look on this visit.
	contractResult string
	hailData       hail.Payload
	pursuit        pursuit
	rest           rest // Days a battle still owes the voyage.
	scene          scene
	told           map[string][]int // Recent wordings by slot, so scenes do not repeat.
	sighted        sightings
	sceneAltEnter  bool
	sceneAge       int // Frames the current page has been open. Presentation only.
	duel           *duel
	brawl          *brawl      // A mutiny being fought. Never saved.
	beach          *beachScene // The beach while you're on it. Never saved.
	tavern         *beachTavern
	oldShip        oldShip
	notoriety      int
	relations      standings
	offices        offices
	petition       petition
	buoyWarning    string
	defending      string // The trader you are fighting a pirate for.
	diplomacy      diplomacy
	commission     string
	papers         papers
	patents        [5]patent
	bounty         bounty
	navy           *navalPatrol
	covered        escortLeg
	imports        map[string]int
	accords        []portAccord
	lineReport     lineEvent
	lineTrial      string // Read-only escort replay, never part of a career save.
	cutter         *patrolShip
	hunter         *navyHunter
	hunt           huntRecord
	heldNotice     string // Why the game paused itself. Stays up until you resume.

	buttons           []button
	auxTargets        []auxHitTarget
	dockFocus         dockPage
	audience          int
	envoyPort         string // Reachable rival office for this visit.
	waterfront        waterfront
	menuFocus         image.Rectangle
	focusPointer      image.Point
	confirmDelivery   int
	merchantSel       int
	merchantDelivery  bool
	tradeReceipt      string
	workSite          int
	hullOrder         *ship.HullID // An unsigned order at the selected yard.
	worksBack         dockPage
	merchantQty       int
	tavernVisited     bool
	room              tavernRoom
	optionsReturnView int
	helpReturnView    int
	travelRate        int
	collectStops      bool
	pendingStop       Stop
	tickProgress      int
	minimapTex        *ebiten.Image
	survey            survey
	wrecks            []wreck
	rainFrame         int
	chartCursor       *common.Coordinates
	preview           *passagePreview

	// notice is the transient banner shown for commands that would otherwise
	// fail silently.
	notice       notice
	helm         manualHelm
	pointerTurn  int
	pointerPress bool
	lastTurn     int
	shiftTick    int
	oldWind      common.Facing
	// Suppress duplicate tacks without delaying an opposite correction.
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

// initGameState builds a new voyage, with as few faces already met as it can.
func initGameState(logger *zap.SugaredLogger, met ...int) *GameState {
	return newVoyage(logger, strangerSeed(met))
}

func newVoyage(logger *zap.SugaredLogger, seed uint64) *GameState {
	return voyageOn(logger, seed, common.WideSea, nil)
}

// voyageOn can also put the seed's people and weather on another seed's chart.
func voyageOn(logger *zap.SugaredLogger, seed uint64, sea common.Sea, chart *uint64) *GameState {
	gs := voyageChart(logger, seed, sea, chart)
	id := gs.shipIDs.Next()
	gs.player = player.Create(gs.world, gs.towns, gs.wind.Facing, id)
	gs.startingBerth = gs.player.GetPos()
	// Each nation with access to the open sea starts with a naval berth.
	// Commercial traffic can build more, and an unused berth can close.
	established := map[string]bool{}
	ports := gs.towns.GetTowns()
	for i := range ports {
		port := &ports[i]
		if port.Deep() && !established[port.GetFlag()] {
			port.Harbour.DeepQuay = town.Developed
			established[port.GetFlag()] = true
		}
	}
	gs.npcs = npc.Init(gs.towns, gs.world, logger, gs.economyCfg, rand.New(gs.traderSource), &gs.shipIDs)
	gs.news = npc.OpenNews(gs.towns, 0)
	gs.launchPirates()
	gs.surveyAround(gs.player.GetPos())
	return gs
}

// Restore builds the chart without rolling a new set of ships or reserving
// their starting tiles. The save supplies every ship still afloat.
func voyageChart(logger *zap.SugaredLogger, seed uint64, sea common.Sea, resolved *uint64) *GameState {
	windSource, traderSource := rand.NewPCG(seed, 1), rand.NewPCG(seed, 4)
	sailingCfg := sailing.LoadConfig(gameConfigPath("sailing.cfg"))
	economyCfg := economy.LoadConfig(gameConfigPath("economy.cfg"))
	gs := GameState{
		seed:         seed,
		diplomacy:    openingTreaties(),
		windSource:   windSource,
		traderSource: traderSource,
		initialized:  false,
		sailingCfg:   sailingCfg,
		flagship:     ship.New(ship.Sloop),
		wind:         sailing.NewWindWithRNG(sailingCfg, rand.New(windSource)),
		economyCfg:   economyCfg,
		clock:        economy.NewClock(),
		hold:         player.NewHold(economyCfg),
	}
	gs.slowDown()
	gs.purse = economyCfg.StartingGold
	gs.faces = dealFaces(seed)
	gs.company, gs.recruits = generateCompany(seed, gs.faces, sea.Ports)
	gs.stores = upkeep{Food: 4, Morale: 75}
	gs.logger = logger
	if resolved == nil {
		gs.world, gs.towns = openChart(gs.logger, seed, sea, economyCfg)
		gs.chartSeed = lastChart.resolved
	} else {
		gs.world, gs.towns = openResolvedChart(gs.logger, *resolved, sea, economyCfg)
		if gs.world == nil {
			return nil
		}
		gs.chartSeed = *resolved
	}
	for _, port := range gs.towns.GetTowns() {
		gs.surveyAround(port.GetPos())
	}
	gs.placeWrecks()
	for i := range gs.wrecks {
		gs.wrecks[i].light = gs.findLight(&gs.wrecks[i])
	}
	gs.buryTreasure()
	gs.initialized = true
	return &gs
}

// processTick advances the entire voyage together. Reading a screen is free.
func (gs *GameState) processTick() {
	if gs.paused || ViewType != world.ViewTypeMainMap {
		return
	}
	gs.heldNotice = ""
	// A higher-priority alert can delay a scene, never its settlement.
	// Return to the choice before the prize can sail or trade again.
	if gs.inScene() {
		gs.interrupt(Stop{Level: stopScreen, Reason: stopCrew})
		ViewType = world.ViewTypeScene
		return
	}
	boats := gs.siege.Assault.Side != "English"
	watch := gs.assaultUnderway() && gs.shotBlocked(boats) != ""
	gs.worldTick()
	if watch && gs.assaultUnderway() && !gs.paused && gs.shotBlocked(boats) == "" {
		msg := boatsInRange
		if gs.clock.CurrentTick() >= firstLanding {
			msg = eastInRange
		}
		gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: msg})
	}
	gs.checkBlockade()
	gs.checkLastVoyage()
	gs.askOldShip()
	gs.hearTitle()
	gs.askDecade()
	gs.tellLastYear()
}

// Calendar and markets precede wind, orders, movement and contacts.
// Ship upkeep follows contact. News and deeds settle before any stop.
func (gs *GameState) worldTick() {
	gs.checkMailGuard()
	if !gs.validPortWait(gs.waitPort, gs.retryDue) {
		gs.waitPort, gs.retryDue = "", 0
		gs.slowDown()
	}
	gs.collectStops = true
	defer gs.finishStops()
	defer gs.finishDeeds()
	defer gs.watchRenown()
	ashore := gs.months.remaining > 0
	warned := !ashore && gs.inSquall(gs.player.GetPos(), gs.squallWarningRange())
	gs.calendarAndMarkets()
	if ashore {
		gs.resolveSailingTick()
		gs.eachPirate(func(*pirateState) { gs.pirateContact() })
		if !gs.fleet.following() {
			gs.fleetTick()
		}
		gs.prizeTick()
		gs.formerTick()
		gs.woundTick()
		if !gs.captainLost {
			gs.expeditionTick()
			gs.birthdayTick()
		}
		return
	}
	from, own := gs.player.GetPos(), gs.nearWreckage()
	near := gs.nearbyWreck()
	gs.resolveSailingTick()
	// A ship with only loose rounds can reach the quay without triggering
	// a cargo search. Give that captain the same pause to choose a side.
	if gs.player.MovedThisTick() && gs.atBattlements() && !gs.linePort().Alongside(from) && gs.battleUnavailable() == "" {
		gs.interrupt(Stop{line: fortDemand, Reason: stopArrival, Level: stopPause, Text: "The landing boats are in reach."})
	}
	if gs.retryDue != 0 {
		gs.retryPassage()
	}
	if near == nil && gs.nearbyWreck() != nil || !own && gs.nearWreckage() {
		gs.interrupt(Stop{Reason: stopArrival, Text: "Wreck alongside", discovery: true})
	}
	if !gs.resting() {
		gs.gatherCrates(from)
	}
	gs.surveyAround(gs.player.GetPos())
	gs.sightLights()
	if gs.player.MovedThisTick() && gs.nearbyChest() != nil {
		gs.interrupt(Stop{Reason: stopArrival, Text: "Treasure ashore", discovery: true})
	}
	gs.checkHull()
	if !gs.resting() { // A battle's last days pass with sails furled.
		gs.squallTick(warned)
	}
	if gs.flagship.H > 0 {
		gs.fleetTick()
		gs.prizeTick()
		gs.formerTick()
		gs.upkeepTick()
		gs.woundTick()
		if gs.captainLost {
			return
		}
		if gs.stores.Morale > 0 {
			gs.expeditionTick()
		}
		gs.birthdayTick()
	}
	// A battle that just ended speaks first. Any other crisis waits a tick.
	if gs.inScene() {
		ViewType = world.ViewTypeScene
	} else if !gs.checkMutiny() {
		gs.checkLoss()
		gs.warnOfCrew()
	}
	gs.eachPirate(func(*pirateState) { gs.pirateContact() })
	if !gs.settings.ReducedMotion {
		gs.world.AdvanceAnimation()
	}
}

// visibleNPCs adapts the NPC list to the read-only view the renderer takes.
func (gs *GameState) visibleNPCs() []entities.AvatarReadOnly {
	list := gs.npcs.GetList()
	visible := make([]entities.AvatarReadOnly, 0, len(list))
	// A large window shows water past the range where the lookout can tell one
	// ship from another. Out there every hull looks alike.
	add := func(ship entities.AvatarReadOnly, known bool) {
		if !known {
			ship = world.Distant{AvatarReadOnly: ship}
		}
		visible = append(visible, ship)
	}
	if d := gs.navyRange(); d <= sailRange {
		add(gs.navy, gs.madeOut(d) <= hullRange)
	}
	for _, p := range gs.pirates {
		if d := gs.rangeToPirate(p); d <= sailRange {
			add(p.Ship, gs.madeOut(d) <= hullRange)
		}
	}
	for i := range list {
		add(&list[i], gs.canExamine(list[i].GetPos()))
	}
	if f := gs.fleet; f.AtSea {
		ship := entities.CreateAvatarWithID(common.SloopID, f.Position, common.ShipWhite, colorBrass)
		next := f.Route[0]
		heading, _ := common.FacingFromDelta(next.X-f.Position.X, next.Y-f.Position.Y)
		ship.SetHeading(heading)
		if f.Blocked > 0 || f.following() && len(f.Route) == 1 {
			ship.SetSail(sailing.SailFurled)
		} else if gs.world.GetPositionType(next) == common.TerrainTypeShallowWater {
			ship.SetSail(sailing.SailHalf)
		}
		visible = append(visible, &ship)
	}
	visible = gs.appendPrizes(visible)
	if gs.cutter != nil {
		visible = append(visible, gs.cutter)
	}
	if d := gs.hunterRange(); d <= sailRange {
		visible = append(visible, gs.hunterView(d))
	}
	return visible
}

// Update implements ebiten.Game.
func (gs *GameState) Update() error {
	defer func() { gs.playSound(ebiten.TPS(), ebiten.IsFocused()) }()
	if gs.buttons == nil {
		gs.refreshActionBar()
	}
	if gs.months.remaining > 0 {
		gs.advanceMonths(gs.months.remaining)
		return nil
	}
	if gs.atLanding() {
		gs.readLanding()
	} else {
		gs.handleInput()
	}
	gs.stopAtPort()
	if gs.yearPreview != nil {
		preview := gs.yearPreview.voyage
		// Keep each month visible for at least ten updates in practice.
		preview.advanceMonths(economy.TicksPerMonth / 10)
	}

	gs.acceptDrop()
	if desktop {
		gs.syncFullscreen(ebiten.IsFullscreen())
	}
	gs.watchWindow()
	if gs.quitting {
		// Termination unwinds Ebiten cleanly and lets main flush the logger,
		// which the old os.Exit in the quit handler skipped.
		return ebiten.Termination
	}

	if gs.atLanding() {
		return nil
	}
	if !gs.settings.ReducedMotion && !gs.paused && ViewType == world.ViewTypeMainMap {
		gs.rainFrame++
	}
	gs.order.age++
	if gs.advanceTravel(ebiten.TPS()) {
		gs.refreshActionBar()
	}
	gs.tickScene()
	gs.tickShips()
	gs.tickSightings()
	gs.autosave()
	gs.applyHover()
	return nil
}

// watchWindow saves when a desktop player looks away, and before the window
// closes. A close that can't save asks first.
func (gs *GameState) watchWindow() {
	focused := ebiten.IsFocused()
	if gs.focused && !focused {
		_ = gs.saveAway()
	}
	gs.focused = focused
	if ebiten.IsWindowBeingClosed() {
		if ViewType != world.ViewTypeQuitConfirm {
			keyQuit(gs)
		}
		gs.confirmQuit()
		gs.refreshActionBar()
	}
}

// Draw implements ebiten.Game.
func (gs *GameState) Draw(screen *ebiten.Image) {
	if canvas != gs.wantedCanvas() {
		return // The view just changed. Hold the last frame until Layout catches up.
	}
	screen.Fill(colorBgDeep)
	if gs.atLanding() {
		gs.drawHarbourFight(screen)
		return
	}

	if draw := views[ViewType].draw; draw != nil {
		draw(gs, screen)
		gs.drawNotice(screen)
		return
	}

	if hasOverlay() {
		gs.drawOverlay(screen)
		if ViewType != world.ViewTypeCrew { // Crew notices share the menu heading.
			gs.drawNotice(screen)
		}
		if debugOverlayVisible {
			gs.drawDebugOverlay(screen)
		}
		return
	}
	viewport := screen.SubImage(viewportRect).(*ebiten.Image)
	highlight := ExamineData.GetFocusedEntity()
	motion := world.Motion{
		Reduced:     gs.settings.ReducedMotion,
		TravelRate:  gs.travelRate,
		Time:        float64(gs.clock.CurrentTick())*gs.sailingCfg.TickDuration().Seconds() + float64(gs.tickProgress)/(1000*float64(ebiten.TPS())),
		TickSeconds: gs.sailingCfg.TickDuration().Seconds(),
	}
	motion.ShiftAge = gs.shiftAge()
	motion.Helm = gs.helmMotion()
	if n := gs.navy; n != nil && n.Line.Runner != "" && n.Line.Month == gs.month() && ViewType == world.ViewTypeMainMap {
		port := gs.towns.GetByID(n.Line.Port).GetPos()
		motion.Watch = &port
	}
	if gs.wind.Strength > 0 {
		motion.Breeze = min(1, float64(gs.wind.Strength)/3)
		motion.WindX, motion.WindY = facingVector(gs.wind.Facing)
	}
	focus := highlight
	if ship := gs.quarry(); ship != nil && ViewType == world.ViewTypeMainMap {
		focus = ship
	}
	gs.world.Draw(viewport, gs.ownAvatar(), gs.visibleNPCs(), focus, motion)
	gs.drawLine(viewport)
	gs.drawAssault(viewport, motion.Time)
	gs.drawFinalWatch(viewport, motion.Time)
	gs.drawLighthouses(viewport)
	gs.drawDevelopedQuays(viewport)
	gs.drawWreckSites(viewport)
	gs.drawChests(viewport, image.Rectangle{})
	gs.drawBeachMark(viewport, image.Rectangle{})
	gs.drawRain(viewport)

	showHarbourBanner := !gs.fortPanelVisible() && !gs.assaultUnderway() && !gs.paused && ViewType == world.ViewTypeMainMap && gs.player.GetSail() == sailing.SailFurled && gs.activeNotice() == ""
	var harbourPort *town.Town
	if showHarbourBanner {
		harbourPort = gs.adjacentDockTown()
	}

	// Subtle atmospheric edge framing along the ocean viewport perimeter.
	drawViewportVignette(screen, overlayRegion())

	// Draw subtle floating port nameplates locked to the renderer's smoothed camera.
	if ViewType == world.ViewTypeMainMap || ViewType == world.ViewTypeExamine {
		gs.drawViewportPortLabels(screen, harbourPort)
		gs.drawCutterSight(viewport)
		gs.drawHunterSight(viewport)
		gs.drawNavySight(viewport)
		var pirateBoards []image.Rectangle
		gs.eachPirate(func(*pirateState) {
			if r := gs.drawPirateSight(viewport); !r.Empty() {
				pirateBoards = append(pirateBoards, r)
			}
		})
		if ViewType == world.ViewTypeMainMap {
			gs.drawBearing(viewport)
			gs.drawShipsChip(screen)
			gs.drawOffshore(viewport)
			gs.drawSightings(viewport)
			gs.drawLineShips(viewport, pirateBoards)
		}
	}

	if ViewType == world.ViewTypeMiniMap {
		gs.drawMinimap(screen)
	}

	// The panel and bar are chrome and draw last, so nothing can paint over
	// their borders or captions.
	gs.drawSidePanel(screen, highlight)
	gs.drawActionBar(screen)

	if harbourPort != nil {
		drawHarbour(screen, gs.harbourName(harbourPort))
	}
	gs.drawDeedNews(screen)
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
		minX, maxX, minY, maxY := positions[0].X, positions[0].X, positions[0].Y, positions[0].Y
		for _, p := range positions[1:] {
			minX, maxX = min(minX, p.X), max(maxX, p.X)
			minY, maxY = min(minY, p.Y), max(maxY, p.Y)
		}
		cx := int(math.Round((float64(minX+maxX)/2.0+0.5)*cell - camX))
		topY := int(math.Round(float64(minY)*cell - camY))
		if cx < 44 || cx > viewportRect.Dx()-44 || topY < 28 || topY > actionBarRect.Min.Y-24 {
			continue
		}
		name := gs.harbourName(&t)
		if gs.siege.Port != "" && t.GetID() == gs.siege.Port {
			gs.drawFortLabel(screen, cx, topY, name, t.GetFlag())
			continue
		}
		tw := gfx.TextWidthFace(name, f)
		w := tw + 18
		h := th + 8
		r := image.Rect(cx-w/2, topY-h-8, cx+w/2, topY-8)
		if t.Alongside(gs.player.GetPos()) && gs.player.GetPos().Y < minY {
			y := int(float64(maxY+1)*cell-camY) + 8
			r = image.Rect(cx-w/2, y, cx+w/2, y+h)
		} else if r.Min.Y < 8 {
			r = image.Rect(cx-w/2, topY+int(cell)+8, cx+w/2, topY+int(cell)+8+h)
		}
		drawDropShadow(screen, r, 6)
		fillRoundedRect(screen, r, 6, nrgba(15, 22, 33, 226))
		strokeRoundedRect(screen, r, 6, 1, colorBrass)
		drawTextFace(screen, name, r.Min.X+9, r.Min.Y+(h-th)/2, f, colorBrassBright)
	}
}

const (
	minimapHeaderHeight = 40
	minimapLegendHeight = 32
	chartColumn         = 204
)

// drawMinimap renders the world chart framed by dedicated top header and bottom
// legend bars so zero UI badges can ever obscure islands, ports, or ship markers.
func (gs *GameState) drawMinimap(screen *ebiten.Image) {
	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.surveyedMap())
	}

	region := overlayRegion()
	drawBoards(screen, region)
	drawBoard(screen, image.Rect(1, 6, gs.minimapBounds().Min.X-2, region.Max.Y-6))
	drawBoard(screen, image.Rect(gs.minimapBounds().Max.X+2, 6, sidePanelRect.Min.X-1, region.Max.Y-6))
	fullCard := gs.minimapBounds()
	originX, topY := fullCard.Min.X, fullCard.Min.Y
	w := fullCard.Dx()
	h := fullCard.Dy() - minimapHeaderHeight - minimapLegendHeight
	scale := float64(w) / float64(gs.minimapTex.Bounds().Dx())
	mapY := topY + minimapHeaderHeight
	headerRect := image.Rect(originX, topY, originX+w, mapY)
	mapRect := image.Rect(originX, mapY, originX+w, mapY+h)
	legendRect := image.Rect(originX, mapRect.Max.Y, originX+w, mapRect.Max.Y+minimapLegendHeight)

	gs.drawPortList(screen, fullCard)
	drawDropShadow(screen, fullCard, 6)

	// Top chart header bar (keeps title & compass medallion cleanly outside map data).
	fillRect(screen, headerRect, menuInk)
	drawDivider(screen, headerRect.Min.X, headerRect.Max.X, headerRect.Max.Y-1, colorBrassDim)
	tf := menuLabel
	drawTextFace(screen, "World Chart", headerRect.Min.X+14, headerRect.Min.Y+(minimapHeaderHeight-gfx.TextHeightFace(tf))/2, tf, colorBrassBright)

	if port := gs.chartPortAt(image.Pt(ebiten.CursorPosition())); port != nil {
		drawTextCentered(screen, port.GetName()+"   ·   "+bearingTo(gs.player.GetPos(), port), headerRect.Min.X+w/2, topY+12, gfx.FaceHeading(), colorText)
	} else {
		drawTextCentered(screen, gs.surveyCoverage()+"   ·   Dark striped areas are not charted yet", headerRect.Min.X+w/2+28, topY+12, gfx.FaceSmall(), colorText)
	}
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
		return gs.chartPoint(mapRect, pos)
	}

	gs.drawPortRims(screen, mapRect)
	gs.drawSquall(screen, mapRect)
	gs.drawWrecks(screen, mapRect)
	gs.drawLights(screen, mapRect)

	// Highlight the same port when pointing at its name or its marker.
	hover := gs.chartPortAt(image.Pt(ebiten.CursorPosition()))
	for _, t := range gs.towns.GetTowns() {
		pt := project(t.GetPos())
		if hover != nil && hover.GetID() == t.GetID() {
			vector.StrokeCircle(screen, float32(pt.X), float32(pt.Y), 12, 2, menuGold, true)
		}
		ink := color.Color(colorText)
		if gs.portClosed(&t) {
			ink = colorDanger
		}
		drawPortFlag(screen, mapRect, pt, t.GetFlag())
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 4.5, colorBgDeep, true)
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 3.0, ink, true)
	}

	// On-screen viewport frame with comfortable minimum footprint so the cyan
	// frame stays clearly separated around the white directional ship chevron.
	vpr := window.GetViewportRegion(gs.player.GetPos(), gs.world.Sea().Side)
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

	var dots []image.Point
	var names []string
	for _, t := range gs.towns.GetTowns() {
		dots, names = append(dots, project(t.GetPos())), append(names, t.GetName())
	}
	for i, r := range placePortNames(mapRect, dots, names, gfx.FaceSmall(), vpRect) {
		// A marked port carries its name on the mark.
		if marked := gs.markedPort(); marked == nil || marked.GetName() != names[i] {
			drawPortName(screen, r.Min, names[i], gfx.FaceSmall(), colorText)
		}
	}

	// Marked port beacon & dashed bearing line.
	if port := gs.markedPort(); port != nil {
		drawChartMark(screen, mapRect, project(port.GetPos()), project(gs.player.GetPos()), port.GetName(), gs.preview == nil && len(gs.course.Points) == 0 && len(gs.course.Route) == 0)
	}
	gs.drawChartCourse(screen, mapRect)
	gs.drawChests(screen, mapRect)
	gs.drawBeachMark(screen, mapRect)
	gs.eachPirate(func(*pirateState) { gs.drawPirateMark(screen, mapRect) })
	if gs.fleet.Destination != "" {
		pt := project(gs.fleet.Position)
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 6, colorBgDeep, true)
		vector.StrokeCircle(screen, float32(pt.X), float32(pt.Y), 5, 2, menuGold, true)
		drawTextFace(screen, "Sloop", pt.X+8, pt.Y-9, menuLabel, menuGold)
	}

	gs.drawPrizeMarks(screen, project)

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
	fillRect(screen, legendRect, menuInk)
	drawDivider(screen, legendRect.Min.X, legendRect.Max.X, legendRect.Min.Y, colorBrassDim)

	lx := legendRect.Min.X + 16
	ly := legendRect.Min.Y + minimapLegendHeight/2
	sf := gfx.FaceSmall()
	sth := gfx.TextHeightFace(sf)

	drawTriangle(screen, float32(lx+5), float32(ly), float32(lx-4), float32(ly-4), float32(lx-4), float32(ly+4), color.White)
	drawTextFace(screen, "Your ship", lx+11, ly-sth/2, sf, colorText)
	lx += 96

	for i := range 4 {
		vector.DrawFilledCircle(screen, float32(lx-6+i*5), float32(ly), 1.2, rimInk, true)
	}
	drawTextFace(screen, "Warships guard", lx+16, ly-sth/2, sf, colorText)
	lx += 140

	if slices.ContainsFunc(gs.towns.GetTowns(), func(t town.Town) bool { return gs.portClosed(&t) }) {
		vector.StrokeLine(screen, float32(lx-6), float32(ly-2), float32(lx+10), float32(ly-2), 1.5, colorDanger, true)
		for i := range 3 {
			vector.StrokeLine(screen, float32(lx-3+i*5), float32(ly-2), float32(lx-3+i*5), float32(ly+3), 1, colorDanger, true)
		}
		drawTextFace(screen, "Closed to you", lx+16, ly-sth/2, sf, colorDanger)
		lx += 122
	}

	if gs.markedPort() != nil {
		vector.StrokeCircle(screen, float32(lx), float32(ly), 4.5, 1.5, colorBrassBright, true)
		drawTextFace(screen, "Marked bearing", lx+11, ly-sth/2, sf, colorBrassBright)
		lx += 142
	}
	if gs.hideout.established() && lx+120 < legendRect.Max.X {
		vector.StrokeCircle(screen, float32(lx), float32(ly), 5, 2, colorGood, true)
		drawTextFace(screen, fmt.Sprintf("Hideout H · %d/%d", gs.hideoutFood(), hideoutStock), lx+11, ly-sth/2, sf, colorGood)
	}

	strokeRect(screen, fullCard, colorBrass)
	strokeRect(screen, fullCard.Inset(-1), colorBrassDim)
}

// minimapBounds includes the header and legend, shared by drawing and picking.
func (gs *GameState) minimapBounds() image.Rectangle {
	region := overlayRegion()
	chromeH := minimapHeaderHeight + minimapLegendHeight
	// Leave a column each side for the port list and the course.
	w := min(region.Dy()-chromeH-12, region.Dx()-2*chartColumn)
	h := w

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

// Run boots the game and hands the loop to Ebiten.
func Run() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	seed := flag.Uint64("seed", 0, "replay a voyage by its F3 seed")
	escort := flag.Bool("escort", false, "fight the blockade in a temporary merchant trial")
	trial := flag.String("trial", "", "open a desktop career file with temporary saves until exit")
	level := defaultLogLevel
	mute := flag.Bool("mute", false, "never open a sound device")
	flag.TextVar(&level, "log", level, "log `level`: debug, info, warn or error")
	flag.Parse()
	if *escort && *trial == "" {
		return fmt.Errorf("-escort requires -trial")
	}
	logger, closeLogger := createLogger(level)
	defer closeLogger()
	logger.Info("Starting...")

	var settings gameSettings
	dir, dirErr := storage.ConfigDir()
	if *trial != "" {
		dir, dirErr = os.MkdirTemp("", "pirate-wars-trial-*")
		if dirErr != nil {
			return fmt.Errorf("cannot create trial directory: %w", dirErr)
		}
		defer os.RemoveAll(dir)
	}
	if dirErr == nil {
		settings = readSettings(filepath.Join(dir, "pirate-wars"))
	}
	flag.Visit(func(f *flag.Flag) { settings.seeded = settings.seeded || f.Name == "seed" })
	if !settings.seeded {
		*seed = strangerSeed(settings.Met)
	}
	gs := newVoyage(logger, *seed)
	gs.settings = settings
	gs.storageNote = storage.Warning()
	if dirErr == nil {
		gs.unlocks = readUnlocks(filepath.Join(dir, "pirate-wars"))
		gs.saves.dir = filepath.Join(dir, "pirate-wars")
		gs.refreshCareers()
		storage.OnHide(func() { _ = gs.saveAway() })
	} else {
		gs.storageNote = storage.SaveFailed
	}
	if os.Getenv(unsavedEnv) != "" {
		gs.storageNote = storage.SaveFailed
	}
	if !*mute {
		var err error
		if gs.sound, err = newSpeaker(); err != nil {
			logger.Warn(fmt.Sprintf("No sound: %v", err))
		}
	}
	ViewType = world.ViewTypeTitle
	title := "Pirate Wars"
	if *trial != "" {
		if err := gs.openTrial(*trial); err != nil {
			return fmt.Errorf("cannot open trial %q: %w", *trial, err)
		}
		if *escort {
			if err := gs.beginEscort(); err != nil {
				return err
			}
		}
		title += " · Trial · Saves discarded on exit"
	}
	gs.refreshActionBar()

	ebiten.SetWindowSize(window.Page.Width, window.Page.Height)
	ebiten.SetWindowSizeLimits(window.Page.Width/2, window.Page.Height/2, -1, -1)
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowIcon(windowIcons())
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.MaximizeWindow()
	if desktop && gs.settings.Fullscreen {
		ebiten.SetFullscreen(true)
	}
	ebiten.SetScreenClearedEveryFrame(false) // Draw holds the last frame while the canvas changes.

	if err := ebiten.RunGame(gs); err != nil && !errors.Is(err, ebiten.Termination) {
		// Ebitengine stops the whole game when it can't use a sound device, and
		// it can only run once. Start again without sound.
		if gs.sound.open() {
			checkpoint, unsaved := gs.saveForRestart(*trial != "")
			logger.Warn(fmt.Sprintf("Starting again without sound: %v", err))
			if restartErr := restartMuted(unsaved, checkpoint); restartErr != nil {
				return fmt.Errorf("pirate-wars exited: %w; muted restart failed: %w", err, restartErr)
			}
			return nil
		}
		return fmt.Errorf("pirate-wars exited: %w", err)
	}
	logger.Info("Exiting...")
	return nil
}
