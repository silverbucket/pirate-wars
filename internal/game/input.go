package game

import (
	"fmt"
	"image"
	"strings"
	"time"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/user_action"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var ExamineData = user_action.Examine()

const KeyCatAdmin = 0

// KeyCatSailPreset marks the 1/2/3 shortcuts that jump straight to a sail state.
// Their buttons sit under the compass.
const KeyCatSailPreset = 1
const KeyCatAction = 3
const KeyCatAux = 4

type keyItem struct {
	key []string
	cat int
	// label is the action name shown on the action bar; the bound key is appended
	// automatically so the bar doubles as the key cheat-sheet.
	label string
	// barEnabled gates context-dependent commands such as dock. A disabled
	// command keeps its place on the bar and greys out, rather than vanishing:
	// removing a button reflows every button to its right, so the bar shifted
	// under the pointer whenever the player drifted past a town.
	barEnabled func(gs *GameState) bool
	// disabledReason is shown as a notice when the player runs the command
	// anyway, so the key never fails silently.
	disabledReason string
	hint           string // shown beside a title option under the pointer
	exec           func(m *GameState)
}

type KeyMap []keyItem

var keyDisplayNames = map[string]string{
	"Escape": "Esc",
	"Left":   "←",
	"Right":  "→",
	"Up":     "↑",
	"Down":   "↓",
	"ctrl+q": "Ctrl+Q",
}

// keyDisplay renders a key name for the player, e.g. "Escape" as "Esc".
func keyDisplay(key string) string {
	if name, ok := keyDisplayNames[key]; ok {
		return name
	}
	return key
}

// keyList renders every binding for the command, e.g. "←/H/A".
func (k keyItem) keyList() string {
	shown := make([]string, 0, len(k.key))
	for _, key := range k.key {
		shown = append(shown, keyDisplay(key))
	}
	return strings.Join(shown, "/")
}

// barLabel is the action bar button text, e.g. "Full sail (1)". Every binding is
// listed so no way of running the command is hidden from the player.
func (k keyItem) barLabel() string {
	if len(k.key) == 0 {
		return k.label
	}
	return fmt.Sprintf("%s (%s)", k.label, k.keyList())
}

// isBarButton reports whether the command gets its own button. Sail presets and
// admin keys are listed in the bar legend instead, to keep the bar from growing
// too wide.
func (k keyItem) isBarButton() bool {
	return k.label != "" && k.cat != KeyCatSailPreset && k.cat != KeyCatAdmin
}

// legend lists the commands that have no button of their own: the sail presets and
// the admin keys. It stays on one line so the bar fits the action menu area.
func (km KeyMap) legend() string {
	var presets, admin []string
	for _, k := range km {
		if k.label == "" {
			continue
		}
		switch k.cat {
		case KeyCatSailPreset:
			presets = append(presets, k.barLabel())
		case KeyCatAdmin:
			admin = append(admin, k.barLabel())
		}
	}

	sections := []string{}
	if len(presets) > 0 {
		sections = append(sections, "Sail "+strings.Join(presets, "  "))
	}
	if len(admin) > 0 {
		sections = append(sections, strings.Join(admin, "  "))
	}
	return strings.Join(sections, "   ·   ")
}

// barLabelFor looks up a command's bar label by action name, so overlay buttons
// show the same key hints as the action bar without duplicating the bindings.
func barLabelFor(km KeyMap, label string) string {
	for _, k := range km {
		if k.label == label {
			return k.barLabel()
		}
	}
	return label
}

// handleInput dispatches this frame's key presses and pointer taps.
func (m *GameState) handleInput() {
	if ViewType == world.ViewTypeCreator {
		m.creatorText()
	}
	for _, name := range pressedKeyNames() {
		m.handleKeyPress(name)
		if m.atLanding() {
			return
		}
	}
	m.handlePointer()
	if ViewType == world.ViewTypeBattle {
		m.holdDuelHelm()
		return
	}
	if ViewType == world.ViewTypeBrawl {
		m.readBrawl()
		return
	}
	if ViewType == world.ViewTypeBeach {
		m.readBeach()
		return
	}
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)
	if ViewType == world.ViewTypeMainMap && m.manual() && !ctrl {
		left := max(inpututil.KeyPressDuration(ebiten.KeyA), inpututil.KeyPressDuration(ebiten.KeyArrowLeft))
		right := max(inpututil.KeyPressDuration(ebiten.KeyD), inpututil.KeyPressDuration(ebiten.KeyArrowRight))
		if duration := inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft); duration > 0 && m.pointerTurn != 0 {
			if m.pointerTurn < 0 {
				left = max(left, duration)
			} else {
				right = max(right, duration)
			}
		}
		m.holdHelm(left, right)
	}
}

// These pages have no vertical selection of their own. Left and right
// still browse people on the crew and recruitment pages.
func (m *GameState) actionFocusPage() bool {
	switch ViewType {
	case world.ViewTypeCrew:
		return m.companyPage != crewPage && m.companyPage != postPage
	case world.ViewTypeDock:
		switch m.dockPage {
		case dockPageTavern, dockPageBrig, dockPageShipwright, dockPageRecruit, dockPageStores,
			dockPageFlags, dockPageHome, dockPageFleet, dockPageLessons, dockPagePirates:
			return true
		}
	case world.ViewTypeTitle:
		return m.yearPreview == nil
	case world.ViewTypeVoyage, world.ViewTypeOptions, world.ViewTypeMutiny, world.ViewTypeToll, world.ViewTypePetition, world.ViewTypeHail:
		return true
	}
	return false
}

func (m *GameState) focusHint() string {
	if ViewType == world.ViewTypeCreator || ViewType == world.ViewTypeCrew && m.companyPage == personPage || m.atQuay() {
		return "Tab  Choose, then Enter"
	}
	return "↑ ↓  Choose, then Enter"
}

func (m *GameState) focusAction(key string) bool {
	if m.atTownPage(dockPageBrig) && key == "Enter" && m.menuFocus.Empty() {
		return false
	}
	// At the beach arrows walk and an unfocused Enter carries on talking.
	if ViewType == world.ViewTypeBeach && (m.beach == nil || len(m.beach.choices()) == 0) {
		return false
	}
	if ViewType == world.ViewTypeTitle && (m.yearPreview != nil || key == "Enter" && m.menuFocus.Empty()) {
		return false
	}
	if ViewType == world.ViewTypeBeach || ViewType == world.ViewTypeCreator && !m.creator.editingName {
		if key != "Tab" && key != "Shift+Tab" && (key != "Enter" || m.menuFocus.Empty()) {
			return false
		}
	} else if !m.actionFocusPage() {
		return false
	}
	if ViewType == world.ViewTypeCrew && m.companyPage == personPage && key != "Tab" && key != "Shift+Tab" && key != "Enter" {
		return false // Arrows turn the story and browse officers.
	}
	if m.atQuay() && key != "Tab" && key != "Shift+Tab" && key != "Enter" {
		return false // Arrows choose the port and cargo.
	}
	if key == "Left" || key == "Right" {
		if ViewType == world.ViewTypeCrew && m.companyPage == memorialPage || m.atTavern() || ViewType == world.ViewTypeHail {
			return false
		}
	} else if key != "Up" && key != "Down" && key != "Tab" && key != "Shift+Tab" && key != "Enter" {
		return false
	}
	var choices []button
	current := -1
	for _, b := range m.buttons {
		_, shortcut, _ := splitButtonLabel(b.label)
		if ViewType == world.ViewTypeBeach {
			if b.rect != beachChoice(0) && b.rect != beachChoice(1) {
				continue
			}
		} else if (!b.enabled && b.rect != m.menuFocus) || b.action == nil || (ViewType != world.ViewTypeTitle && b.rect.Overlaps(actionBarRect) && !m.atTownPage(dockPageBrig)) || shortcut == "←" || shortcut == "→" {
			continue
		}
		if b.rect == m.menuFocus {
			current = len(choices)
		}
		choices = append(choices, b)
	}
	if len(choices) == 0 {
		return false
	}
	// Enter must not select a new action after a purchase changes the page.
	if key == "Enter" && current < 0 {
		if m.activeNotice() == "" {
			// Keep the pending sea alert for when this menu closes.
			m.notice.text, m.notice.shownAt = m.focusHint(), time.Now()
		}
		return true
	}
	if key == "Enter" {
		chosen := choices[current]
		if !chosen.enabled {
			return true // At an age limit, Enter must not fall through to Take command.
		}
		m.menuFocus = image.Rectangle{}
		chosen.action()
		m.refreshActionBar()
		if m.atTownPage(dockPageBrig) {
			return true // Enter now confirms the selected watch.
		}
		// Repeated purchases and cycling a watch order stay on the same control.
		for _, b := range m.buttons {
			if (b.enabled || ViewType == world.ViewTypeCreator) && b.rect == chosen.rect && (b.label == chosen.label || ViewType == world.ViewTypeOptions) {
				m.menuFocus = b.rect
				break
			}
		}
		return true
	}
	next := (current + 1) % len(choices)
	if ViewType == world.ViewTypeVoyage && m.watchOpen && (key == "Down" || key == "Up") {
		// Move between events without changing the response column.
		columns := int(watchIgnore) + 1
		last := len(choices) - 1
		switch {
		case current < 0:
			next = 0
		case current == last && key == "Up":
			next = last - columns
		case key == "Down" && current < last:
			next = min(last, current+columns)
		case key == "Up" && current < columns:
			next = last
		case key == "Up":
			next = current - columns
		}
	} else if key == "Up" || key == "Left" || key == "Shift+Tab" {
		next = (max(0, current) + len(choices) - 1) % len(choices)
	}
	m.menuFocus = choices[next].rect
	m.focusPointer = image.Pt(ebiten.CursorPosition())
	return true
}

// handleKeyPress routes one key through the current view’s key map.
func (m *GameState) handleKeyPress(name string) {
	if desktop && name == "Fullscreen" {
		toggleFullscreen()
		return
	}
	if m.atLanding() && m.harbourFight.briefing {
		m.briefingKey(name)
		return
	}
	if m.notice.text == m.focusHint() {
		m.notice.text = ""
	}
	if ViewType == world.ViewTypeScene && m.sceneKey(name) {
		m.refreshActionBar()
		return
	}
	if m.atTavern() && name == "Enter" && m.menuFocus.Empty() {
		offer := m.tavernTalk().offer
		if offer.disabled {
			m.setNotice(offer.disabledReason)
		} else {
			offer.do()
		}
		m.refreshActionBar()
		return
	}
	if m.focusAction(name) {
		return
	}
	m.menuFocus = image.Rectangle{}
	if name == "F3" {
		debugOverlayVisible = !debugOverlayVisible
		return
	}

	if !m.handleSubpageKey(name) {
		m.processInput(name, views[ViewType].keys(m))
	}

	// The bar and overlay would otherwise show the previous view's commands for
	// the rest of this frame after a keyboard view change.
	m.refreshActionBar()
}

func (m *GameState) handleSubpageKey(name string) bool {
	switch ViewType {
	case world.ViewTypeMainMap:
		if name == "C" && m.linePanelVisible() && m.canEngageBrig() {
			m.engageBrig()
			return true
		}
		if (name == "Q" || name == "E") && m.landingOrders() {
			m.joinCareerLanding(name == "Q")
			return true
		}
		if name == "J" && m.canRoundPier() {
			m.roundPier()
			return true
		}
		if m.assaultUnderway() && (name == "Q" || name == "E") {
			m.joinLanding(name == "Q")
			return true
		}
	case world.ViewTypeMiniMap:
		return m.chartKey(name)
	case world.ViewTypeDock:
		return m.handleDockSubpageKey(name)
	case world.ViewTypeVoyage:
		if m.expeditionOpen {
			m.expeditionKey(name)
			return true
		}
		if m.watchOpen {
			m.watchKey(name)
			return true
		}
	}
	return false
}

// handleDockSubpageKey provides keyboard navigation and transactions inside
// Merchant and Shipwright subpages while keeping global dock shortcuts active.
func (m *GameState) handleDockSubpageKey(name string) bool {
	if m.dockTown == nil {
		return false
	}
	if name == "I" && (m.dockPage == dockPageShipwright || m.dockPage == dockPageMerchant || m.dockPage == dockPageMenu) {
		m.openWorks()
		return true
	}
	switch m.dockPage {
	case dockPageWorks:
		return m.worksKey(name)
	case dockPageFlags:
		return m.audienceKey(name)
	case dockPageTavern:
		if m.tavernKey(name) {
			return true
		}
	case dockPageLessons, dockPagePirates:
		if name == "Escape" {
			m.openDockPage(dockPageTavern)
			return true
		}
	case dockPageMenu:
		return m.townKey(name)
	case dockPageRecruit:
		return m.recruitKey(name)
	case dockPageStores:
		switch name {
		case "4":
			m.reviewProvisions()
			return true
		case "R":
			m.toggleReserve()
			return true
		case "B":
			m.openProvisions()
			return true
		case "O":
			m.payArrears()
			return true
		}
	case dockPageBuyers:
		switch name {
		case "Up", "Down":
			if n := len(m.buyers); n > 0 {
				step := 1
				if name == "Up" {
					step = n - 1
				}
				m.buyerSel = (m.buyerSel + step) % n
			}
			return true
		case "Enter":
			m.markBuyer()
			return true
		case "Escape":
			m.openDockPage(dockPageMerchant)
			return true
		}
	case dockPageMerchant:
		if name == "F" {
			m.fillRequest()
			return true
		}
		n := len(economy.AllGoods)
		switch name {
		case "E":
			if m.hold.Cargo.Parcel.Space() > 0 {
				m.exchangeParcel()
				return true
			}
		case "D":
			m.openDockPage(dockPageBuyers)
			return true
		case "N":
			m.buyAndSail()
			return true
		case "Up":
			m.chooseGoods((m.merchantSel - 1 + n) % n)
			return true
		case "Down":
			m.chooseGoods((m.merchantSel + 1) % n)
			return true
		case "1":
			m.merchantQty = 1
			return true
		case "Left":
			m.adjustTrade(-1)
			return true
		case "Right":
			m.adjustTrade(1)
			return true
		case "P":
			m.chooseGoods(int(economy.GoodProvisions))
			return true
		case "A", "3":
			m.merchantQty = -1
			return true
		case "B", "Enter":
			if m.merchantSel >= 0 && m.merchantSel < n {
				m.buyGoodAtDock(economy.AllGoods[m.merchantSel])
			}
			return true
		case "V", "X":
			if m.merchantSel >= 0 && m.merchantSel < n {
				m.sellGoodAtDock(economy.AllGoods[m.merchantSel])
			}
			return true
		}
	case dockPageHome:
		return m.homeKey(name)
	case dockPageFleet:
		return m.fleetKey(name)
	case dockPageBrig:
		return m.yardKey(name)
	case dockPageShipwright:
		if name == "V" {
			m.openDockPage(dockPageBrig)
			return true
		}
		if name == "O" {
			m.openDockPage(dockPageHome)
			return true
		}
		if name == "L" {
			m.openFleet()
			return true
		}
		if name == "D" {
			m.layUp()
			return true
		}
		if name == "C" {
			m.buyKit()
			return true
		}
		if name == "R" {
			m.repairHull()
			return true
		}
	}
	return false
}

// refreshActionBar rebuilds the tap targets for the current view. Ebiten hit-tests
// these rectangles every frame, so rebuilding cannot orphan a live button the way
// swapping Fyne widgets under the pointer did.
func (m *GameState) refreshActionBar() {
	m.buttons = m.buildButtons()
	m.auxTargets = m.buildAuxTargets()
}

// processInput runs the command bound to name, or reports why it cannot run.
func (m *GameState) processInput(name string, km KeyMap) {
	for _, e := range km {
		for _, k := range e.key {
			if name != k {
				continue
			}
			if e.barEnabled != nil && !e.barEnabled(m) {
				if e.disabledReason != "" {
					m.setNotice(e.disabledReason)
				}
				return
			}
			e.exec(m)
			return
		}
	}
}

// handlePointer resolves mouse clicks and touch taps against the current buttons.
func (m *GameState) handlePointer() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		m.pointerTurn = 0
		m.pointerPress = true
		m.tap(x, y)
		m.pointerPress = false
		return
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		x, y := ebiten.TouchPosition(id)
		m.tap(x, y)
	}
}

// tap runs the command under a pointer press, or explains a disabled one.
func (m *GameState) tap(x, y int) {
	if m.atLanding() && m.harbourFight.briefing {
		switch at := image.Pt(x, y); {
		case at.In(startLandingButton):
			m.briefingKey("Enter")
		case at.In(backLandingButton):
			m.briefingKey("Escape")
		}
		return
	}
	if m.notice.text == m.focusHint() {
		m.notice.text = ""
	}
	m.menuFocus = image.Rectangle{}
	if ViewType == world.ViewTypeMiniMap && m.tapChart(image.Pt(x, y)) {
		m.refreshActionBar()
		return
	}
	for _, b := range m.buttons {
		if x >= b.rect.Min.X && x < b.rect.Max.X && y >= b.rect.Min.Y && y < b.rect.Max.Y {
			if !b.enabled {
				if b.disabledReason != "" {
					m.setNotice(b.disabledReason)
				}
				return
			}
			if b.action != nil {
				b.action()
			}
			m.refreshActionBar()
			return
		}
	}
	for _, aux := range m.liveAuxTargets() {
		if x >= aux.rect.Min.X && x < aux.rect.Max.X && y >= aux.rect.Min.Y && y < aux.rect.Max.Y {
			if aux.action != nil {
				aux.action()
			}
			m.refreshActionBar()
			return
		}
	}
	if ViewType == world.ViewTypeBattle {
		m.tapDuel(image.Pt(x, y))
		m.refreshActionBar()
	}
	if ViewType == world.ViewTypeBeach {
		m.tapBeach(image.Pt(x, y))
	}
}

// pressedKeyNames maps this frame's just-pressed Ebiten keys to the key names
// used by the KeyMap tables.
func pressedKeyNames() []string {
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)
	shift := ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)

	alt := ebiten.IsKeyPressed(ebiten.KeyAlt)
	var names []string
	for _, k := range inpututil.AppendJustPressedKeys(nil) {
		if ctrl {
			if k == ebiten.KeyQ {
				names = append(names, "ctrl+q")
			}
			continue
		}
		if name := displayKey(k, alt, shift); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// keyName maps an Ebiten key to the name used in the key map tables.
//
// The slash key reports "?" only with shift held. Reporting "?" unconditionally
// meant plain "/" opened help while the bar, the README and the help screen all
// named the binding as "?" — a key doing something nothing advertised.
func keyName(k ebiten.Key, shift bool) string {
	if k == ebiten.KeySlash {
		if shift {
			return "?"
		}
		return "/"
	}
	switch k {
	case ebiten.KeyTab:
		if shift {
			return "Shift+Tab"
		}
		return "Tab"
	case ebiten.KeyBackspace:
		return "Backspace"
	case ebiten.KeySpace:
		return "Space"
	case ebiten.KeyArrowLeft:
		return "Left"
	case ebiten.KeyArrowRight:
		return "Right"
	case ebiten.KeyArrowUp:
		return "Up"
	case ebiten.KeyArrowDown:
		return "Down"
	case ebiten.KeyEnter, ebiten.KeyNumpadEnter:
		return "Enter"
	case ebiten.KeyEscape:
		return "Escape"
	case ebiten.KeyF1:
		return "F1"
	case ebiten.KeyF2:
		return "F2"
	case ebiten.KeyF3:
		return "F3"
	case ebiten.KeyDigit8, ebiten.KeyNumpad8:
		return "8"
	case ebiten.KeyDigit1, ebiten.KeyNumpad1:
		return "1"
	case ebiten.KeyDigit2, ebiten.KeyNumpad2:
		return "2"
	case ebiten.KeyDigit3, ebiten.KeyNumpad3:
		return "3"
	case ebiten.KeyDigit4, ebiten.KeyNumpad4:
		return "4"
	case ebiten.KeyDigit5, ebiten.KeyNumpad5:
		return "5"
	case ebiten.KeyDigit6, ebiten.KeyNumpad6:
		return "6"
	case ebiten.KeyDigit7, ebiten.KeyNumpad7:
		return "7"
	case ebiten.KeyDigit9, ebiten.KeyNumpad9:
		return "9"
	}
	if k >= ebiten.KeyA && k <= ebiten.KeyZ {
		return string(rune('A' + int(k-ebiten.KeyA)))
	}
	return ""
}

// keyQuit opens the confirmation rather than exiting.
func keyQuit(m *GameState) {
	m.armed = ""
	m.quitReturnView = ViewType
	ViewType = world.ViewTypeQuitConfirm
}

// confirmQuit ends the game loop. Returning ebiten.Termination from Update lets
// Ebiten shut the window down and the logger flush, which os.Exit skipped.
func (gs *GameState) confirmQuit() {
	if err := gs.saveAway(); err != nil && gs.armed != "quit" {
		gs.armed = "quit"
		return
	}
	gs.quitting = true
}

// The key maps are functions rather than package variables: a variable holding
// handlers that reach the action bar, which reads the key maps back, is an
// initialization cycle, and working around that meant routing handlers through a
// global game state instead of the one they are called with.

// quitItem is the Ctrl+Q entry shared by every view.
func quitItem() keyItem {
	return keyItem{
		key:   []string{"ctrl+q"},
		cat:   KeyCatAdmin,
		label: "Quit",
		exec:  keyQuit,
	}
}

// miniMapKeyMap drives the world chart view.
func miniMapKeyMap() KeyMap {
	return KeyMap{
		{
			// Escape backs out of every screen, so it is bound here as well as on
			// the modal overlays rather than only on some of them.
			key:   []string{"M", "Enter", "Escape"},
			cat:   KeyCatAux,
			label: "Exit minimap",
			exec: func(m *GameState) {
				m.chartCursor = nil
				m.preview = nil
				ViewType = world.ViewTypeMainMap
			},
		},
		{key: []string{"N"}, cat: KeyCatAction, label: "Set course", exec: func(m *GameState) {
			m.chartCursor = nil
			m.startCourse()
		}},
		{key: []string{"V"}, cat: KeyCatAction, label: "Estimate", exec: func(m *GameState) {
			if m.preview != nil {
				m.preview = nil
				return
			}
			m.comparePassages()
		}},
		{key: []string{"T"}, cat: KeyCatAction, label: "Plot yourself", barEnabled: func(gs *GameState) bool { return gs.company.CaptainPlots || gs.company.captainCanPlot() }, disabledReason: captainPlotRequirement, exec: (*GameState).switchPlanner},
		{key: []string{"B"}, cat: KeyCatAction, label: "Orders", exec: (*GameState).cycleOrder},
		{
			key:   []string{"C"},
			cat:   KeyCatAction,
			label: "Clear chart",
			barEnabled: func(m *GameState) bool {
				return m.markedLead.TownID != "" || len(m.course.Points) > 0 || m.course.PortID != "" || m.chartCursor != nil
			},
			disabledReason: "No course or destination marked.",
			exec: func(m *GameState) {
				m.chartCursor = nil
				m.clearCourse()
				m.markedLead = tavern.Rumor{}
			},
		},
		quitItem(),
	}
}

// sailingKeyMap drives the main map: steering, sail, and the world commands.
func sailingKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"P"}, label: "Petition", cat: KeyCatAdmin, exec: (*GameState).offerPetition},
		{key: []string{"N"}, label: "Set course", cat: KeyCatAdmin, exec: (*GameState).startCourse},
		{key: []string{"Left"}, cat: KeyCatAux, exec: func(gs *GameState) { gs.turnMarks(-fineTurn) }},
		{key: []string{"Right"}, cat: KeyCatAux, exec: func(gs *GameState) { gs.turnMarks(fineTurn) }},
		{key: []string{"R"}, label: "Run course", cat: KeyCatAdmin, exec: func(gs *GameState) {
			if !gs.course.Active || gs.paused {
				gs.setNotice("Resume a course first · N to set course, Space to unpause")
				return
			}
			if reason := gs.slowReason(); reason != "" {
				gs.setNotice(reason)
				return
			}
			gs.toggleCourseRate()
		}},
		{key: []string{"B"}, label: "Orders", cat: KeyCatAdmin, exec: (*GameState).cycleOrder},
		{
			key:   []string{"Enter", "O"},
			label: "Dock",
			cat:   KeyCatAction,
			barEnabled: func(gs *GameState) bool {
				if _, beach := gs.beachHere(); beach || gs.atVillage() {
					return true
				}
				return gs.offshorePort() != nil || gs.nearWreckage() || gs.adjacentDockTown() != nil || gs.nearbyWreck() != nil || gs.nearbyChest() != nil || gs.landing() != nil || gs.atHideout()
			},
			disabledReason: "No town within reach. Sail alongside one first.",
			exec: func(m *GameState) {
				if m.nearWreckage() {
					m.salvageCargo()
					return
				}
				if m.atHideout() {
					m.collectHideout()
					return
				}
				if m.landing() != nil {
					m.openExpedition()
					return
				}
				if c := m.nearbyChest(); c != nil {
					m.dig(c)
					return
				}
				if w := m.nearbyWreck(); w != nil {
					m.salvage(w)
					return
				}
				if m.goAshore() {
					return
				}
				m.tryOpenDock()
			},
		},
		{
			key:            []string{"H"},
			label:          "Hail",
			cat:            KeyCatAction,
			barEnabled:     func(gs *GameState) bool { return gs.hailTarget() != nil },
			disabledReason: "No ship alongside to hail.",
			exec: func(m *GameState) {
				m.tryHailAdjacent()
			},
		},
		{
			key:   []string{"W"},
			label: "More sail",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				trimPlayerSailMore(m)
			},
		},
		{
			key:   []string{"S"},
			label: "Less sail",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				trimPlayerSailLess(m)
			},
		},
		{
			key:   []string{"A"},
			label: "Tack port",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				tackPlayerPort(m)
			},
		},
		{
			key:   []string{"D"},
			label: "Tack starboard",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				tackPlayerStarboard(m)
			},
		},
		{
			key: []string{"T"}, label: "Track / stop", cat: KeyCatAdmin, exec: (*GameState).togglePursuit,
		},
		{
			key:   []string{"X"},
			label: "Examine",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				m.openExamine()
			},
		},
		{
			key:   []string{"M"},
			label: "Minimap",
			cat:   KeyCatAux,
			exec: func(m *GameState) {
				ViewType = world.ViewTypeMiniMap
			},
		},
		{
			key:        []string{"Space"},
			label:      "Pause",
			cat:        KeyCatAction,
			barEnabled: func(gs *GameState) bool { return !gs.needsHookOrder() },
			exec:       (*GameState).togglePause,
		},
		{
			key:            []string{"F"},
			label:          "Speed",
			cat:            KeyCatAction,
			barEnabled:     func(gs *GameState) bool { return !gs.paused && !gs.lineClose() },
			disabledReason: lineSpeedLocked,
			exec:           func(gs *GameState) { gs.changeRate(gs.travelRate * 2) },
		},
		{
			key: []string{"8"}, label: "Fast travel", cat: KeyCatAdmin,
			barEnabled:     func(gs *GameState) bool { return !gs.paused && !gs.lineClose() },
			disabledReason: lineSpeedLocked,
			exec:           func(gs *GameState) { gs.changeRate(8) },
		},
		{
			key:   []string{"1"},
			label: "Full",
			cat:   KeyCatSailPreset,
			exec: func(m *GameState) {
				setPlayerSail(m, sailing.SailFull)
			},
		},
		{
			key:   []string{"2"},
			label: "Half",
			cat:   KeyCatSailPreset,
			exec: func(m *GameState) {
				setPlayerSail(m, sailing.SailHalf)
			},
		},
		{
			key:   []string{"3"},
			label: "Furled",
			cat:   KeyCatSailPreset,
			exec: func(m *GameState) {
				setPlayerSail(m, sailing.SailFurled)
			},
		},
		{
			key:   []string{"?", "F1"},
			label: "Help",
			cat:   KeyCatAdmin,
			exec:  (*GameState).openHelp,
		},
		logItem(),
		{key: []string{"K"}, label: "Crew", cat: KeyCatAux, exec: (*GameState).openCrew},
		{key: []string{"Y"}, exec: (*GameState).openFirstShip},
		{key: []string{"V"}, label: "Voyage", cat: KeyCatAux, exec: func(gs *GameState) {
			gs.notice.atSea, gs.notice.text = gs.activeNotice(), ""
			ViewType = world.ViewTypeVoyage
		}},
		quitItem(),
	}
}

// helpKeyMap drives the controls screen.
func helpKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"M"}, label: "Toggle reduced motion", cat: KeyCatAction, exec: (*GameState).toggleMotion},
		{
			key:   []string{"Escape", "Enter", "?", "F1"},
			label: "Close help",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				m.closeHelp()
			},
		},
		optionsItem(),
		quitItem(),
	}
}

// quitConfirmKeyMap drives the "abandon the voyage?" guard on Ctrl+Q.
func quitConfirmKeyMap() KeyMap {
	return KeyMap{
		{
			key:   []string{"Escape", "N"},
			label: "Keep sailing",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				m.cancelQuit()
			},
		},
		{
			key:   []string{"Y"},
			label: "Quit",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				m.confirmQuit()
			},
		},
	}
}

// hailKeyMap drives the hail overlay.
func hailKeyMap() KeyMap {
	cycle := func(key, label string, step int) keyItem {
		return keyItem{key: []string{key}, label: label, cat: KeyCatAction,
			barEnabled:     func(gs *GameState) bool { return len(gs.nearbyShips()) > 1 },
			disabledReason: "Only one ship alongside.",
			exec:           func(gs *GameState) { gs.cycleHail(step) }}
	}
	return KeyMap{
		cycle("Left", "Previous ship", -1), cycle("Right", "Next ship", 1),
		{
			key:   []string{"Escape"},
			label: "Dismiss",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				m.closeHail()
			},
		},
		quitItem(),
	}
}

// dockKeyMap drives the dock overlay and its pages.
func dockKeyMap() KeyMap {
	return KeyMap{
		{
			key:   []string{"Escape"},
			label: "Leave dock",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				if m.dockPage != dockPageMenu {
					m.openDockPage(dockPageMenu)
					return
				}
				m.closeDock()
			},
		},
		{key: []string{"E"}, cat: KeyCatAdmin, label: "More", barEnabled: func(gs *GameState) bool { return gs.guided && gs.dockPage == dockPageMenu }, exec: (*GameState).toggleQuay},
		{key: []string{"F"}, cat: KeyCatAdmin, label: "Port Office", barEnabled: func(m *GameState) bool { return m.dockTown != nil && m.dockPage == dockPageMenu }, exec: func(m *GameState) { m.openDockPage(dockPageFlags) }},
		{key: []string{"H"}, cat: KeyCatAction, label: "Recruit", barEnabled: func(gs *GameState) bool { return gs.dockTown != nil && gs.dockPage != dockPageRecruit }, disabledReason: "Already on the recruiting quay.", exec: func(gs *GameState) { gs.openDockPage(dockPageRecruit) }},
		{key: []string{"K"}, cat: KeyCatAdmin, label: "Crew", barEnabled: func(gs *GameState) bool { return gs.dockTown != nil }, exec: (*GameState).openCrew},
		{key: []string{"U"}, cat: KeyCatAdmin, label: "Pay & orders", barEnabled: func(gs *GameState) bool { return gs.dockTown != nil && gs.dockPage != dockPageStores }, disabledReason: "You are already giving orders.", exec: func(gs *GameState) { gs.openDockPage(dockPageStores) }},
		{key: []string{"Y"}, label: "Your ships", cat: KeyCatAdmin, barEnabled: func(gs *GameState) bool { return len(gs.prizes) > 0 }, exec: (*GameState).openFirstShip},

		{
			key:            []string{"M"},
			cat:            KeyCatAction,
			label:          "Merchant",
			barEnabled:     func(m *GameState) bool { return m.dockTown != nil && m.dockPage != dockPageMerchant },
			disabledReason: "Already at the merchant exchange.",
			exec:           func(m *GameState) { m.openDockPage(dockPageMerchant) },
		},
		{
			key:            []string{"T"},
			cat:            KeyCatAction,
			label:          "Tavern",
			barEnabled:     func(m *GameState) bool { return m.dockTown != nil && m.dockPage != dockPageTavern },
			disabledReason: "Already in the harbour tavern.",
			exec:           (*GameState).openTavern,
		},
		{
			key:            []string{"S"},
			cat:            KeyCatAction,
			label:          "Shipwright",
			barEnabled:     func(m *GameState) bool { return m.dockTown != nil && m.dockPage != dockPageShipwright },
			disabledReason: "Already at the shipwright yard.",
			exec:           func(m *GameState) { m.openDockPage(dockPageShipwright) },
		},
		{
			key:   []string{"J"},
			cat:   KeyCatAction,
			label: "Courier letter",
			barEnabled: func(m *GameState) bool {
				return m.dockPage == dockPageMenu && m.job.destination != "" && (!m.job.accepted || m.markedLead.TownID != m.job.destination)
			},
			disabledReason: "Check the dock menu for an available letter or an active delivery.",
			exec:           (*GameState).takeLetter,
		},
		logItem(),
		optionsItem(),
		quitItem(),
	}
}

// examineKeyMap drives the examine view and its focus cycling.
func examineKeyMap() KeyMap {
	shipAction := func(key, label string, run func(*GameState)) keyItem {
		return keyItem{
			key: []string{key}, label: label, cat: KeyCatAction,
			barEnabled:     func(*GameState) bool { return ExamineData.GetFocusedEntity().GetType() == "NPC" },
			disabledReason: "Select a merchant ship first.",
			exec:           run,
		}
	}
	return KeyMap{
		{key: []string{"Space"}, label: "Hail", cat: KeyCatAdmin,
			barEnabled:     func(gs *GameState) bool { return gs.selectedContact() != nil },
			disabledReason: "Select a merchant one tile away, including diagonally.",
			exec:           (*GameState).hailSelected},
		shipAction("T", "Track ship", (*GameState).followShip),
		shipAction("S", "Shadow", func(gs *GameState) { gs.orderPursuit(shadow) }),
		shipAction("I", "Intercept", func(gs *GameState) { gs.orderPursuit(intercept) }),
		{
			key:   []string{"X", "Enter", "Escape"},
			label: "Exit examine",
			cat:   KeyCatAction,
			exec: func(m *GameState) {
				m.closeExamine()
			},
		},
		{
			key:            []string{"Left", "H", "A"},
			label:          "Examine left",
			cat:            KeyCatAux,
			barEnabled:     func(*GameState) bool { return ExamineData.Count() > 1 },
			disabledReason: "Only one target in sight.",
			exec: func(m *GameState) {
				ExamineData.FocusLeft()
			},
		},
		{
			key:            []string{"Right", "L", "D"},
			label:          "Examine right",
			cat:            KeyCatAux,
			barEnabled:     func(*GameState) bool { return ExamineData.Count() > 1 },
			disabledReason: "Only one target in sight.",
			exec: func(m *GameState) {
				ExamineData.FocusRight()
			},
		},
		quitItem(),
	}
}

// openExamine focuses the ships and towns in sight, or says why it cannot.
func (m *GameState) openExamine() {
	area := window.Around(m.player.GetPos(), m.company.examineRange())
	npcs := m.npcs.GetVisible(area)
	towns := m.towns.GetVisible(area)
	distance := m.madeOut(m.pirateRange())
	if len(npcs.GetList()) == 0 && len(towns) == 0 && distance > hullRange {
		m.setNotice(fmt.Sprintf("Nothing within %d tiles to examine.", m.company.examineRange()))
		return
	}

	m.notice = notice{}
	ExamineData = user_action.Examine()
	ViewType = world.ViewTypeExamine
	for _, p := range m.pirates {
		if d := m.madeOut(m.rangeToPirate(p)); d <= hullRange {
			// The examine caption uses the ship name even before we can read it.
			contact := *p.Ship
			if d > flagRange {
				contact.AppointCaptain("Pirate sloop")
			}
			ExamineData.AddItem(&contact)
		}
	}
	npcs.ForEach(func(n npc.Npc) {
		ExamineData.AddItem(&n)
	})
	for i := range towns {
		ExamineData.AddItem(&towns[i])
	}
}

// closeExamine drops the focus and returns to sailing.
func (m *GameState) closeExamine() {
	ViewType = world.ViewTypeMainMap
	ExamineData = user_action.Examine()
}
