package main

import (
	"fmt"
	"image"
	"strings"
	"time"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/tavern"
	"pirate-wars/cmd/user_action"
	"pirate-wars/cmd/world"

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
	}
	m.handlePointer()
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)
	if ViewType == world.ViewTypeMainMap && !m.paused && m.manual() && !ctrl {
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
		if m.fighting() && (ebiten.IsKeyPressed(ebiten.KeyF) || ebiten.IsKeyPressed(ebiten.KeyR)) {
			m.volley(ebiten.IsKeyPressed(ebiten.KeyR))
		}
	}
}

// These pages have no vertical selection of their own. Left and right
// still browse people on the crew and recruitment pages.
func (m *GameState) actionFocusPage() bool {
	switch ViewType {
	case world.ViewTypeCrew:
		switch m.companyPage {
		case heroesPage, recordPage, handoffPage, captainPage, handsPage, postsPage, shipPage, gearPage, fleetPage,
			bondsPage, supperPage, trialPage, talkPage, homecomingPage:
			return !m.sheetOpen
		}
	case world.ViewTypeDock:
		switch m.dockPage {
		case dockPageTavern, dockPageShipwright, dockPageRecruit, dockPageRequests, dockPageStores,
			dockPageFlags, dockPageInterview, dockPageHome, dockPagePartWays:
			return true
		}
	case world.ViewTypeVoyage:
		return true
	}
	return false
}

func (m *GameState) focusHint() string {
	if ViewType == world.ViewTypeCreator || ViewType == world.ViewTypeCrew && m.companyPage == bondsPage {
		return "Tab  Choose, then Enter"
	}
	return "↑ ↓  Choose, then Enter"
}

func (m *GameState) focusAction(key string) bool {
	if ViewType == world.ViewTypeCreator && !m.creator.editingName && !m.creator.editingStats {
		if key != "Tab" && key != "Shift+Tab" && (key != "Enter" || m.menuFocus.Empty()) {
			return false
		}
	} else if !m.actionFocusPage() {
		return false
	}
	if ViewType == world.ViewTypeCrew && m.companyPage == bondsPage && key != "Tab" && key != "Shift+Tab" && key != "Enter" {
		return false // Arrows turn pages and browse heroes.
	}
	if key == "Left" || key == "Right" {
		if ViewType == world.ViewTypeCrew && (m.browsingHeroes() || m.companyPage == gearPage) || ViewType == world.ViewTypeDock && m.dockPage == dockPageRequests {
			return false
		}
	} else if key != "Up" && key != "Down" && key != "Tab" && key != "Shift+Tab" && key != "Enter" {
		return false
	}
	var choices []button
	current := -1
	for _, b := range m.buttons {
		_, shortcut, _ := splitButtonLabel(b.label)
		if (!b.enabled && b.rect != m.menuFocus) || b.action == nil || b.rect.Overlaps(actionBarRect) || shortcut == "←" || shortcut == "→" {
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
		if ViewType == world.ViewTypeCrew && m.companyPage == trialPage {
			return false
		}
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
		// Repeated purchases and cycling a watch order stay on the same control.
		for _, b := range m.buttons {
			if (b.enabled || ViewType == world.ViewTypeCreator) && b.rect == chosen.rect && b.label == chosen.label {
				m.menuFocus = b.rect
				break
			}
		}
		return true
	}
	next := (current + 1) % len(choices)
	if key == "Up" || key == "Left" || key == "Shift+Tab" {
		next = (max(0, current) + len(choices) - 1) % len(choices)
	}
	m.menuFocus = choices[next].rect
	m.focusPointer = image.Pt(ebiten.CursorPosition())
	return true
}

// handleKeyPress routes one key through the current view’s key map.
func (m *GameState) handleKeyPress(name string) {
	if m.notice.text == m.focusHint() {
		m.notice.text = ""
	}
	if name == "Z" && m.showGuide() {
		m.guided = false
		m.menuFocus = image.Rectangle{}
		m.refreshActionBar()
		return
	}
	if ViewType == world.ViewTypeCrew && m.companyPage == rolePickerPage && m.roleKey(name) {
		return
	}
	if ViewType == world.ViewTypeScene && m.sceneKey(name) {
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

	switch ViewType {
	case world.ViewTypeCreator:
		m.processInput(name, creatorKeyMap())
	case world.ViewTypeTitle:
		m.processInput(name, titleKeyMap())
	case world.ViewTypeMainMap:
		m.processInput(name, m.helmKeys())
	case world.ViewTypeMiniMap:
		if !m.chartKey(name) {
			m.processInput(name, miniMapKeyMap())
		}
	case world.ViewTypeExamine:
		m.processInput(name, examineKeyMap())
	case world.ViewTypeDock:
		if !m.handleDockSubpageKey(name) {
			m.processInput(name, dockKeyMap())
		}
	case world.ViewTypeHail:
		m.processInput(name, hailKeyMap())
	case world.ViewTypeCareer:
		m.processInput(name, careerKeyMap())
	case world.ViewTypeMutiny:
		m.processInput(name, mutinyKeyMap())
	case world.ViewTypeScene:
		m.processInput(name, sceneKeyMap())
	case world.ViewTypeLoss:
		m.processInput(name, lossKeyMap())
	case world.ViewTypeCrew:
		if !m.crewChoice(name) && (m.companyPage != gearPage || !m.gearKey(name)) {
			m.processInput(name, crewKeyMap())
		}
	case world.ViewTypeVoyage:
		if m.expeditionOpen {
			m.expeditionKey(name)
		} else if m.watchOpen {
			m.watchKey(name)
		} else {
			m.processInput(name, voyageKeyMap())
		}
	case world.ViewTypeLog:
		if m.inCompany() {
			m.processInput(name, append(logKeyMap(), companyNav()...))
		} else {
			m.processInput(name, logKeyMap())
		}
	case world.ViewTypeHelp:
		m.processInput(name, helpKeyMap())
	case world.ViewTypeQuitConfirm:
		m.processInput(name, quitConfirmKeyMap())
	}

	// The bar and overlay would otherwise show the previous view's commands for
	// the rest of this frame after a keyboard view change.
	m.refreshActionBar()
}

// handleDockSubpageKey provides keyboard navigation and transactions inside
// Merchant and Shipwright subpages while keeping global dock shortcuts active.
func (m *GameState) handleDockSubpageKey(name string) bool {
	if m.dockTown == nil {
		return false
	}
	switch m.dockPage {
	case dockPagePartWays:
		switch name {
		case "ctrl+q":
			return false
		case "Escape":
			m.dockPage = dockPageRecruit
		case "Y":
			m.partWays()
		}
		return true
	case dockPageFlags:
		if name == "B" {
			m.bountyAction()
			return true
		}
		if name == "C" {
			m.takeCommission()
			return true
		}
	case dockPageTavern:
		if name == "W" {
			m.plotWreck()
			return true
		}
		if name == "R" {
			m.smuggle()
			return true
		}
		if name == "I" {
			m.recoverGlass()
			return true
		}
	case dockPageMenu:
		if name != "Up" && name != "Down" && name != "Enter" {
			return false
		}
		var choices []overlayRow
		current := 0
		for _, r := range m.dockMenuScreen().rows {
			if r.selected {
				current = len(choices)
			}
			if r.cardAction != nil {
				choices = append(choices, r)
			}
		}
		n := len(choices)
		switch name {
		case "Up":
			m.dockFocus = choices[(current+n-1)%n].shop
		case "Down":
			m.dockFocus = choices[(current+1)%n].shop
		case "Enter":
			choices[current].cardAction()
		}
		return true
	case dockPageInterview:
		switch name {
		case "Escape":
			m.dockPage = dockPageRecruit
		case "1":
			m.hireHero()
		case "2":
			m.signHero(true)
		default:
			return false
		}
		return true
	case dockPageRecruit:
		return m.recruitKey(name)
	case dockPageRequests:
		return m.requestKey(name)
	case dockPageStores:
		switch name {
		case "Q":
			m.cycleProvisions()
			return true
		case "L":
			m.cycleLimit()
			return true
		case "R":
			m.toggleReserve()
			return true
		case "B":
			m.buyFood()
			return true
		case "O":
			m.payArrears()
			return true
		}
	case dockPageMerchant:
		n := len(economy.AllGoods)
		switch name {
		case "C":
			m.signContract()
			return true
		case "Up":
			m.merchantSel = (m.merchantSel - 1 + n) % n
			return true
		case "Down":
			m.merchantSel = (m.merchantSel + 1) % n
			return true
		case "1":
			m.merchantQty = 1
			return true
		case "2":
			m.merchantQty = 5
			return true
		case "3":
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
	case dockPageShipwright:
		if name == "O" {
			m.openDockPage(dockPageHome)
			return true
		}
		if name == "W" || name == "Y" {
			m.refitCapstan(name == "W")
			return true
		}
		if name == "L" {
			m.openFleet()
			return true
		}
		if name == "K" {
			m.buyKit()
			return true
		}
		if name == "R" {
			m.repairHull()
			return true
		}
		if name == "B" {
			m.buyFineSails()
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
	if m.notice.text == m.focusHint() {
		m.notice.text = ""
	}
	if m.showGuide() && image.Pt(x, y).In(m.guideRect()) {
		r := m.guideRect()
		if x >= r.Max.X-132 && y >= r.Max.Y-42 {
			m.handleKeyPress("Z")
		}
		return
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
	if ViewType == world.ViewTypeCrew && m.companyPage == rolePickerPage {
		m.toggleRolePicker()
		m.refreshActionBar()
	}

}

// pressedKeyNames maps this frame's just-pressed Ebiten keys to the key names
// used by the KeyMap tables.
func pressedKeyNames() []string {
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)
	shift := ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)

	var names []string
	for _, k := range inpututil.AppendJustPressedKeys(nil) {
		if ctrl {
			if k == ebiten.KeyQ {
				names = append(names, "ctrl+q")
			}
			continue
		}
		if name := keyName(k, shift); name != "" {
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
	}
	if k >= ebiten.KeyA && k <= ebiten.KeyZ {
		return string(rune('A' + int(k-ebiten.KeyA)))
	}
	return ""
}

// keyQuit opens the confirmation rather than exiting.
func keyQuit(m *GameState) {
	m.quitReturnView = ViewType
	ViewType = world.ViewTypeQuitConfirm
}

// confirmQuit ends the game loop. Returning ebiten.Termination from Update lets
// Ebiten shut the window down and the logger flush, which os.Exit skipped.
func (gs *GameState) confirmQuit() {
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
			if gs.travelRate == courseRunRate {
				gs.travelRate = 1
			} else {
				gs.travelRate = courseRunRate
			}
		}},
		{key: []string{"B"}, label: "Orders", cat: KeyCatAdmin, exec: (*GameState).cycleOrder},
		{
			key:   []string{"Enter", "O"},
			label: "Dock",
			cat:   KeyCatAction,
			barEnabled: func(gs *GameState) bool {
				return gs.adjacentDockTown() != nil || gs.nearbyWreck() != nil || gs.nearbyChest() != nil || gs.landing() != nil || gs.atHideout()
			},
			disabledReason: "No town within reach. Sail alongside one first.",
			exec: func(m *GameState) {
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
			key:   []string{"Space"},
			label: "Pause",
			cat:   KeyCatAction,
			exec:  (*GameState).togglePause,
		},
		{
			key:            []string{"F"},
			label:          "Speed",
			cat:            KeyCatAction,
			barEnabled:     func(gs *GameState) bool { return !gs.paused },
			disabledReason: "Resume with Space first.",
			exec:           func(gs *GameState) { gs.changeRate(gs.travelRate * 2) },
		},
		{
			key: []string{"8"}, label: "Fast travel", cat: KeyCatAdmin,
			barEnabled:     func(gs *GameState) bool { return !gs.paused },
			disabledReason: "Resume with Space first.",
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
		{key: []string{"K"}, label: "Company", cat: KeyCatAux, exec: (*GameState).openCrew},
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
		{key: []string{"D"}, label: "Demand", cat: KeyCatAction, barEnabled: (*GameState).canDemand, disabledReason: "No demand available for this shipment.", exec: (*GameState).demandCargo},
		{key: []string{"B"}, label: "Board", cat: KeyCatAction, barEnabled: (*GameState).canBoard, disabledReason: "Need a refusal, hold space, ready hands and a willing leader above 30 health.", exec: (*GameState).board},
		{key: []string{"F"}, label: "Battle", cat: KeyCatAction, barEnabled: (*GameState).canBattle, exec: (*GameState).startBattle},
		{key: []string{"J"}, label: "Clash", cat: KeyCatAction, barEnabled: (*GameState).canClash, disabledReason: "Requires a refusal, cargo space and enough hull.", exec: (*GameState).clash},
		{key: []string{"G"}, label: "Safe passage", cat: KeyCatAction, barEnabled: (*GameState).canGrantPassage, exec: (*GameState).grantPassage},
		{key: []string{"C"}, label: "Take cargo", cat: KeyCatAction, barEnabled: (*GameState).canClaim, disabledReason: "No cargo to claim from this ship.", exec: (*GameState).claimCargo},
		{key: []string{"S"}, label: "Share", cat: KeyCatAction, barEnabled: (*GameState).canSharePrize, disabledReason: "Needs two prize goods and morale below 100.", exec: (*GameState).sharePrize},
		{
			key:   []string{"Enter", "Escape", "X"},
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
		{key: []string{"F"}, cat: KeyCatAdmin, label: "Flags", barEnabled: func(m *GameState) bool { return m.dockTown != nil && m.dockPage == dockPageMenu }, exec: func(m *GameState) { m.openDockPage(dockPageFlags) }},
		{key: []string{"H"}, cat: KeyCatAction, label: "Recruit", barEnabled: func(gs *GameState) bool { return gs.dockTown != nil && gs.dockPage != dockPageRecruit }, exec: func(gs *GameState) { gs.openDockPage(dockPageRecruit) }},
		{key: []string{"U"}, cat: KeyCatAdmin, label: "Supplies", exec: func(gs *GameState) { gs.openDockPage(dockPageStores) }},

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
			key:   []string{"P"},
			cat:   KeyCatAction,
			label: "Mark on chart",
			barEnabled: func(m *GameState) bool {
				return m.dockPage == dockPageTavern && m.tavernRumor.TownID != "" && m.tavernRumor != m.markedLead
			},
			disabledReason: "Visit the tavern for an unmarked lead first.",
			exec:           (*GameState).markRumor,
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
	npcs := m.npcs.GetVisible(m.player.GetPos(), m.player.GetViewableRange())
	towns := m.towns.GetVisible(m.player.GetPos())
	if len(npcs.GetList()) == 0 && len(towns) == 0 {
		m.setNotice("Nothing in sight to examine.")
		return
	}

	m.notice = notice{}
	ExamineData = user_action.Examine()
	ViewType = world.ViewTypeExamine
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

// actionBarContext returns the bar title and the key map driving the current view.
func actionBarContext() (string, KeyMap) {
	switch ViewType {
	case world.ViewTypeExamine:
		return examineActionBarLabel(ExamineData.GetFocusedEntity()), examineKeyMap()
	case world.ViewTypeMiniMap:
		return "MiniMap", miniMapKeyMap()
	case world.ViewTypeDock:
		return "Dock", dockKeyMap()
	case world.ViewTypeHail:
		return "Hail", hailKeyMap()
	case world.ViewTypeVoyage:
		return "Voyage", voyageKeyMap()
	case world.ViewTypeCrew:
		return "Company", crewKeyMap()
	case world.ViewTypeCreator:
		return "Create captain", creatorKeyMap()
	case world.ViewTypeCareer:
		return "Career", careerKeyMap()
	case world.ViewTypeMutiny:
		return "Mutiny", mutinyKeyMap()
	case world.ViewTypeScene:
		return "Scene", sceneKeyMap()
	case world.ViewTypeLoss:
		return "Voyage lost", lossKeyMap()
	case world.ViewTypeLog:
		return "Captain's log", logKeyMap()
	case world.ViewTypeHelp:
		return "Help", helpKeyMap()
	case world.ViewTypeQuitConfirm:
		return "Quit", quitConfirmKeyMap()
	case world.ViewTypeMainMap:
		return "Sailing", sailingKeyMap()
	}
	return "", nil
}
