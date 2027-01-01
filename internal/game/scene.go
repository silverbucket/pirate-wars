package game

import (
	"hash/fnv"
	"image"
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// A scene stops the voyage and tells the player something in pages. The
// screen only knows how to draw a scenePage. What a scene says and what its
// choices do belong to its script, so a new scene adds a script and a kind.
type sceneKind string

// scene is saved with the voyage. It holds facts and answers, never text, so
// reopening a page reads the same.
type scene struct {
	cargoPlan
	Kind     sceneKind
	TakeHull bool           `json:",omitempty"`
	Order    npc.CargoOrder `json:",omitzero"`
	Page     int
	Decade   int            `json:",omitempty"` // Which birthday, counted from 30.
	Answers  []string       // The id of each choice made so far, in order.
	Picks    map[string]int // Which wording each slot uses.
	Battle   battleReport   // Facts for the battle scenes.
}

type sceneScript struct {
	pages int
	page  func(*GameState) scenePage // Builds gs.scene.Page.
	valid func(*GameState) bool      // Checks a loaded scene against the voyage.
}

type scenePage struct {
	art      painting
	kicker   string        // Small heading. Place and time.
	title    string        // One line if it fits, otherwise two.
	face     menuIcon      // portraitIcon plus a face, or zero for none.
	speaker  *sceneSpeaker // Somebody else in the scene, across the top.
	lines    []string
	terms    string // Optional trade terms below the dialogue.
	tally    []kpiCell
	holds    cargoFleet
	transfer []lootRow     // An editable split with one final choice.
	choices  []sceneChoice // None means Enter turns the page.
	numbered bool          // Only routine commands such as handling prizes get shortcuts.
	hold     int           // Frames of darkness before the page appears.
}

// Each choice needs a note that states its price or consequence.
type sceneChoice struct {
	id, label, note string
	disabled        string // Replaces the note and blocks the choice.
	do              func()
	stay            bool // Leaves the scene on this page, for menus such as the log.
}

// painting names one quarter of a scene sheet. The crop is in that quarter's
// own pixels and an empty one shows all of it.
type painting struct {
	sheet string
	tile  int
	crop  image.Rectangle
	tint  [3]float32
}

const (
	sceneLeft        = 90
	sceneRight       = 1190
	sceneBottom      = 728
	sceneTop         = 48
	sceneFace        = 208
	scenePlate       = 54 // Room for the name under a face.
	sceneRow         = 48
	sceneRowGap      = 9
	sceneLineHeight  = 29
	sceneTallyHeight = 62

	// Frames at 60 a second.
	sceneGuard = 30 // 1 to 3 also set sails, so a late helm key must not answer.
	sceneSkip  = 36
	sceneFade  = 45
	sceneBeat  = 26
)

func (gs *GameState) sceneScript() (sceneScript, bool) {
	switch gs.scene.Kind {
	case defeatScene:
		return sceneScript{defeatPages, (*GameState).defeatPage, (*GameState).validDefeat}, true
	case cargoScene:
		return sceneScript{1, (*GameState).cargoPage, (*GameState).validCargoScene}, true
	case tollScene:
		return sceneScript{2, (*GameState).tollPage, (*GameState).validToll}, true
	case victoryScene:
		return sceneScript{victoryPages, (*GameState).victoryPage, (*GameState).validVictory}, true
	case pilotScene:
		return sceneScript{1, (*GameState).pilotPage, (*GameState).validPilotScene}, true
	case customsScene:
		return sceneScript{2, (*GameState).customsPage, (*GameState).validCustoms}, true
	case hunterScene:
		return sceneScript{1, (*GameState).hunterPage, (*GameState).validHunterScene}, true
	case patrolScene:
		return sceneScript{2, (*GameState).patrolPage, (*GameState).validCaught}, true
	case crewWarning:
		return sceneScript{1, (*GameState).crewWarningPage, func(*GameState) bool { return true }}, true
	case wordScene:
		return sceneScript{1, (*GameState).wordPage, neverSaved}, true
	case ashoreScene:
		return sceneScript{1, (*GameState).ashorePage, neverSaved}, true
	case endingScene:
		return sceneScript{1, (*GameState).endingPage, neverSaved}, true
	case decadeScene:
		return sceneScript{decadePages(gs.scene.Decade), (*GameState).decadePage, (*GameState).validDecade}, true
	case offerScene:
		return sceneScript{1, (*GameState).offerPage, neverSaved}, true
	case seasonScene:
		return sceneScript{1, (*GameState).seasonPage, neverSaved}, true
	case wreckAsk:
		return sceneScript{1, (*GameState).wreckAskPage, (*GameState).validWreckScene}, true
	case askBeach:
		return sceneScript{1, (*GameState).askBeachPage, (*GameState).validAskBeach}, true
	case titleScene:
		return sceneScript{1, (*GameState).titlePage, (*GameState).validTitle}, true
	case wreckOpened:
		return sceneScript{1, (*GameState).wreckOpenedPage, (*GameState).validWreckScene}, true
	}
	return sceneScript{}, false
}

func (gs *GameState) inScene() bool { return gs.scene.Kind != "" }

func (gs *GameState) startScene(s scene) {
	gs.scene = s
	gs.sceneAge = 0
	gs.menuFocus = image.Rectangle{}
	reason := stopCrew
	if s.Kind == defeatScene {
		reason = stopLoss
	}
	if s.Kind == patrolScene || s.Kind == hunterScene {
		reason = stopHostile
	}
	gs.interrupt(Stop{Level: stopScreen, Reason: reason, Text: string(s.Kind)})
	ViewType = world.ViewTypeScene
}

func (gs *GameState) currentScenePage() scenePage {
	script, ok := gs.sceneScript()
	if !ok {
		return scenePage{}
	}
	return script.page(gs)
}

func (gs *GameState) validScene() bool {
	if !gs.inScene() {
		return true
	}
	script, ok := gs.sceneScript()
	return ok && gs.scene.Page >= 0 && gs.scene.Page < script.pages && script.valid(gs)
}

// seaView is where a loaded voyage or a closed menu resumes.
func (gs *GameState) seaView() int {
	if gs.pirate != nil && gs.pirate.Mode == "hail" {
		return world.ViewTypeToll
	}
	if gs.fighting() {
		return world.ViewTypeBattle
	}
	if gs.inScene() {
		return world.ViewTypeScene
	}
	return world.ViewTypeMainMap
}

func (s scene) clone() scene {
	s.Crew = maps.Clone(s.Crew)
	s.Orders = maps.Clone(s.Orders)
	s.Moves = slices.Clone(s.Moves)
	s.Answers = slices.Clone(s.Answers)
	s.Picks = maps.Clone(s.Picks)
	return s
}

// wording picks one variant for a slot and remembers it, so the last two
// battles never repeat a line. It hashes facts instead of drawing from the
// wind or trader streams, which would change every replay.
func (gs *GameState) wording(slot string, variants int) int {
	recent := gs.told[slot]
	var fresh []int
	for i := range variants {
		if !slices.Contains(recent, i) {
			fresh = append(fresh, i)
		}
	}
	if len(fresh) == 0 {
		fresh = append(fresh, 0)
	}
	h := fnv.New64a()
	h.Write([]byte(slot + strconv.FormatUint(gs.seed, 10) + "/" + strconv.Itoa(gs.clock.CurrentTick())))
	pick := fresh[h.Sum64()%uint64(len(fresh))]
	recent = append(slices.Clone(recent), pick)
	if gs.told == nil {
		gs.told = map[string][]int{}
	}
	gs.told[slot] = recent[max(0, len(recent)-2):]
	return pick
}

func (gs *GameState) turnPage() {
	script, ok := gs.sceneScript()
	gs.scene.Page++
	gs.sceneAge = 0
	gs.menuFocus = image.Rectangle{}
	if !ok || gs.scene.Page >= script.pages {
		gs.scene = scene{}
		ViewType = world.ViewTypeMainMap
		if gs.dockTown != nil {
			ViewType = world.ViewTypeDock
		}
	}
}

func (gs *GameState) chooseScene(i int) {
	choices := gs.currentScenePage().choices
	if i >= len(choices) || gs.sceneAge < sceneGuard {
		return
	}
	c := choices[i]
	if c.disabled != "" {
		return
	}
	if c.do != nil {
		c.do()
	}
	if !c.stay {
		gs.scene.Answers = append(gs.scene.Answers, c.id)
		gs.turnPage()
	}
}

// finishReveal shows the rest of the page at once. It reports whether there was
// anything left to show.
func (gs *GameState) finishReveal() bool {
	end := gs.currentScenePage().revealed()
	if gs.settings.ReducedMotion || gs.sceneAge >= end {
		return false
	}
	gs.sceneAge = max(end, sceneGuard)
	return true
}

// Enter finishes the reveal first, then turns the page. It only answers a
// choice the player has already highlighted.
func (gs *GameState) sceneKey(name string) bool {
	p := gs.currentScenePage()
	if gs.scene.Kind == pilotScene && name == "Escape" {
		if len(gs.scene.Answers) > 0 {
			gs.reconsiderPilots()
		} else {
			gs.turnPage()
		}
		return true
	}
	if gs.scene.Kind == ashoreScene && name == "Escape" && !gs.mustStop() {
		gs.leaveScene()
		return true
	}
	if len(p.holds) > 0 {
		return gs.transferKey(p, name)
	}
	if name == "Enter" && gs.finishReveal() {
		return true
	}
	if len(p.choices) == 0 {
		if name == "Enter" {
			gs.turnPage()
			return true
		}
		return false
	}
	if n, err := strconv.Atoi(name); p.numbered && err == nil && n > 0 {
		gs.chooseScene(n - 1)
		return true
	}
	step := 0
	switch name {
	case "Up", "Shift+Tab":
		step = -1
	case "Down", "Tab":
		step = 1
	case "Enter":
	default:
		return false
	}
	current := -1
	for i, b := range gs.sceneButtons() {
		if b.rect == gs.menuFocus {
			current = i
		}
	}
	switch {
	case step == 0 && current >= 0:
		gs.chooseScene(current)
		return true
	case step == 0:
		step = 1
		if gs.scene.Kind == pilotScene && len(gs.scene.Answers) == 0 || gs.scene.Kind == ashoreScene {
			current = len(p.choices) - 2 // Repeated Enter can only turn back.
		}
	case current < 0 && step < 0:
		current = 0
	}
	n := len(p.choices)
	next := (current + step + n) % n
	if gs.scene.Kind == pilotScene {
		for p.choices[next].disabled != "" {
			next = (next + step + n) % n
		}
	}
	gs.menuFocus = gs.sceneButtons()[next].rect
	gs.focusPointer = image.Pt(ebiten.CursorPosition())
	return true
}

// tickScene runs once per update. Holding Enter turns pages until a choice.
func (gs *GameState) tickScene() {
	if ViewType != world.ViewTypeScene {
		return
	}
	gs.sceneAge++
	if gs.sceneSkipHeld(inpututil.KeyPressDuration(ebiten.KeyEnter), ebiten.IsKeyPressed(ebiten.KeyAlt)) {
		gs.skipPages()
	}
}

// Releasing Alt first must not turn a display shortcut into a scene skip.
func (gs *GameState) sceneSkipHeld(ticks int, alt bool) bool {
	if ticks <= 1 {
		gs.sceneAltEnter = ticks == 1 && alt
	}
	return ticks >= sceneSkip && !gs.sceneAltEnter
}

func (gs *GameState) skipPages() {
	for gs.inScene() && len(gs.currentScenePage().choices) == 0 {
		gs.turnPage()
	}
	if gs.inScene() {
		gs.sceneAge = max(gs.sceneAge, gs.currentScenePage().revealed())
	}
	gs.refreshActionBar()
}

// revealed is the frame at which the whole page is on screen.
func (p scenePage) revealed() int {
	beats := 1 + len(p.lines)
	if len(p.tally) > 0 {
		beats++
	}
	return p.hold + sceneFade + beats*sceneBeat
}

// sceneText is a page measured for the window. Content hangs from the bottom
// edge, so a short page leaves the painting clear.
type sceneText struct {
	top, left   int
	titleFace   text.Face
	title       []string
	titleHeight int
	lines       [][]string
	tallyTop    int
	rows        []image.Rectangle
}

var sceneTitles = [...]text.Face{menuFont(66), menuFont(56), menuFont(47), menuHeading}

func (p scenePage) layout() sceneText {
	t := sceneText{left: sceneLeft}
	if p.face != 0 {
		t.left += sceneFace + 34
	}
	width := sceneRight - t.left
	for _, f := range sceneTitles {
		t.titleFace = f
		if t.title = wrapTextPixels(p.title, width, f); len(t.title) == 1 {
			break
		}
	}
	t.titleHeight = gfx.TextHeightFace(t.titleFace)
	height := 24 + len(t.title)*t.titleHeight + 6
	for _, line := range p.lines {
		wrapped := wrapTextPixels(line, min(width, 900), gfx.FaceStory())
		t.lines = append(t.lines, wrapped)
		height += len(wrapped)*sceneLineHeight + 7
	}
	if p.terms != "" {
		height += 24
	}
	if len(p.tally) > 0 {
		height += sceneTallyHeight + 14
	}
	if p.face != 0 && len(p.choices) == 0 {
		height = max(height, sceneFace+scenePlate)
	}
	if n := len(p.choices); n > 0 {
		height += 12 + n*(sceneRow+sceneRowGap)
	}
	t.top = sceneBottom - height
	t.tallyTop = t.top + 24 + len(t.title)*t.titleHeight + 6 + 14
	for _, wrapped := range t.lines {
		t.tallyTop += len(wrapped)*sceneLineHeight + 7
	}
	for i := range p.choices {
		y := sceneBottom - (len(p.choices)-i)*(sceneRow+sceneRowGap)
		t.rows = append(t.rows, image.Rect(t.left, y, sceneRight, y+sceneRow))
	}
	if len(p.choices) == 0 {
		// Below every choice row, so clicking through cannot answer the next page.
		t.rows = []image.Rectangle{image.Rect(sceneRight-196, sceneBottom+10, sceneRight, sceneBottom+52)}
	}
	return t
}

func (gs *GameState) sceneButtons() []button {
	p := gs.currentScenePage()
	if len(p.holds) > 0 {
		return gs.transferButtons(p)
	}
	rows := p.layout().rows
	if len(p.choices) == 0 {
		if !gs.inScene() {
			return nil
		}
		return []button{{label: "Continue (Enter)", rect: rows[0], enabled: true, action: func() { gs.sceneKey("Enter") }}}
	}
	var out []button
	for i, c := range p.choices {
		label := c.label
		if p.numbered {
			label += " (" + strconv.Itoa(i+1) + ")"
		}
		out = append(out, button{label: label, rect: rows[i], enabled: c.disabled == "", disabledReason: c.disabled, action: func() {
			// A click aimed at the last page must not answer this one unread.
			if !gs.finishReveal() {
				gs.chooseScene(i)
			}
		}})
	}
	return out
}

func sceneKeyMap() KeyMap { return KeyMap{quitItem()} }

func (gs *GameState) drawScene(dst *ebiten.Image) {
	p := gs.currentScenePage()
	if len(p.holds) > 0 {
		gs.drawTransfer(dst, p)
		return
	}
	t := p.layout()
	age := gs.sceneAge
	if gs.settings.ReducedMotion {
		age = p.revealed()
	}
	age = max(0, age-p.hold)
	dst.Fill(menuInk)
	drawScenePainting(dst, p.art, float32(min(age, sceneFade))/sceneFade, gs.scenePush())
	// Darken only as far up as the words reach.
	fade := max(0, t.top-150)
	for y := fade; y < dst.Bounds().Max.Y; y += 4 {
		a := min(236, (y-fade)*236/max(1, t.top+90-fade))
		fillRect(dst, image.Rect(0, y, dst.Bounds().Max.X, y+4), nrgba(3, 11, 14, uint8(a)))
	}
	strokeRect(dst, dst.Bounds().Inset(8), colorBrassDim)

	// Each part arrives a beat after the last.
	beat := sceneFade / 2
	next := func() float32 {
		a := float32(max(0, min(sceneBeat, age-beat))) / sceneBeat
		beat += sceneBeat
		return a
	}
	alpha := next()
	if p.speaker != nil {
		p.speaker.draw(gs, dst, alpha)
	}
	y := t.top
	drawSceneText(dst, p.kicker, t.left, y, gfx.FaceHeading(), menuGold, alpha)
	y += 24
	for _, line := range t.title {
		drawSceneText(dst, line, t.left+2, y+3, t.titleFace, menuInk, alpha)
		drawSceneText(dst, line, t.left, y, t.titleFace, menuGold, alpha)
		y += t.titleHeight
	}
	if p.speaker != nil && p.face != 0 && len(p.choices) > 0 {
		// Reports come from across the deck. Your portrait belongs to the orders.
		gs.drawPlayerCaptain(dst, sceneLeft+sceneFace/2, sceneBottom, sceneFace)
		drawSceneText(dst, "Your orders", sceneLeft, sceneBottom-sceneFace-34, menuLabel, menuGold, alpha)
	} else if p.face != 0 {
		r := image.Rect(sceneLeft, t.top+4, sceneLeft+sceneFace, t.top+4+sceneFace)
		fillRect(dst, r.Inset(-3), menuInk)
		if gs.scene.Kind == pilotScene {
			gs.drawCell(dst, gs.kitFace(), r.Min.X, r.Min.Y, sceneFace)
		} else {
			gs.drawPortrait(dst, int(p.face-portraitIcon), r.Min.X, r.Min.Y, sceneFace)
		}
		id := int(p.face - portraitIcon)
		var edge color.Color = colorBrass
		if gs.scene.Kind != pilotScene && id == gs.face(gs.company.Command.ID) {
			edge = menuGold
			strokeRect(dst, r.Inset(-4), edge)
		}
		strokeRect(dst, r.Inset(-3), edge)
		if gs.scene.Kind == pilotScene {
			drawPlate(dst, r.Add(image.Pt(0, scenePlate)), "Kit", "Harbour pilot", "", edge, nil)
		} else if name, role := gs.whoseFace(id); name != "" {
			drawPlate(dst, r.Add(image.Pt(0, scenePlate)), name, role, "", edge, nil)
		}
		fillRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y+scenePlate), nrgba(5, 19, 21, uint8(255*(1-alpha))))
	}
	y += 6
	for _, wrapped := range t.lines {
		alpha = next()
		for _, line := range wrapped {
			drawSceneText(dst, line, t.left, y, gfx.FaceStory(), colorText, alpha)
			y += sceneLineHeight
		}
		y += 7
	}
	if p.terms != "" {
		drawSceneText(dst, p.terms, t.left, y, gfx.FaceHeading(), menuGold, alpha)
	}
	if n := len(p.tally); n > 0 {
		alpha = next()
		w := (sceneRight - t.left) / n
		drawDivider(dst, t.left, sceneRight, t.tallyTop, colorBrassDim)
		for i, cell := range p.tally {
			x := t.left + i*w
			drawSceneText(dst, cell.label, x, t.tallyTop+10, gfx.FaceMicro(), colorTextMuted, alpha)
			drawSceneText(dst, cell.value, x, t.tallyTop+25, tallyFace(cell.value, w-16), colorHeading, alpha)
		}
	}
	gs.drawSceneChoices(dst, p)
	if len(p.choices) > 0 {
		hint := "↑ ↓ then Enter"
		if p.numbered {
			hint = "1–" + strconv.Itoa(len(p.choices)) + " to choose   ·   " + hint
		}
		drawTextFace(dst, hint, t.left, sceneBottom+16, gfx.FaceMedium(), colorTextMuted)
	}
}

// whoseFace names the person in a portrait, so nobody mistakes an officer for
// themselves. Your own always says "You", as it does on the quay.
func (gs *GameState) whoseFace(id int) (name, role string) {
	c := &gs.company
	if id == gs.face(c.Command.ID) {
		return "You", "Captain " + c.Captain
	}
	for i := range c.Officers {
		if h := c.hero(i); id == gs.face(h.Home+1) {
			return h.Name, sentence(h.yourPost())
		}
	}
	return "", ""
}

func tallyFace(s string, width int) text.Face {
	if gfx.TextWidthFace(s, menuLabel) <= width {
		return menuLabel
	}
	return gfx.FaceHeading()
}

func (gs *GameState) drawSceneChoices(dst *ebiten.Image, p scenePage) {
	for i, b := range gs.buttons {
		if len(p.choices) == 0 {
			b.style = btnGhost
			gs.drawMenuButton(dst, b)
			continue
		}
		if i >= len(p.choices) {
			break
		}
		c := p.choices[i]
		note, ink, edge, bg := c.note, colorText, colorBrassDim, nrgba(9, 43, 44, 236)
		noteInk := colorHeading
		switch {
		case !b.enabled:
			note, ink, noteInk, bg = c.disabled, colorTextOff, colorTextMuted, nrgba(12, 20, 24, 220)
		case gs.scene.Kind == pilotScene && c.id == "confirm":
			bg = nrgba(96, 29, 19, 245)
			if b.rect == gs.menuFocus || b.hovered {
				edge, bg = colorBrassBright, nrgba(143, 43, 26, 245)
			}
		case b.rect == gs.menuFocus || b.hovered:
			edge, bg = colorBrassBright, nrgba(116, 62, 20, 245)
		case gs.scene.Kind == pilotScene && c.id == "later":
			bg = nrgba(12, 20, 24, 220)
		}
		fillRect(dst, b.rect.Add(image.Pt(0, 3)), nrgba(0, 0, 0, 140))
		fillRect(dst, b.rect, bg)
		strokeRect(dst, b.rect, edge)
		if b.rect == gs.menuFocus {
			strokeRect(dst, b.rect.Inset(1), edge)
		}
		cy := b.rect.Min.Y + b.rect.Dy()/2
		left := b.rect.Min.X + 16
		if p.numbered {
			drawMenuKey(dst, strconv.Itoa(i+1), b.rect.Min.X+14, cy, b.enabled)
			left += 36
		}
		drawTextFace(dst, c.label, left, cy-gfx.TextHeightFace(gfx.FaceTitle())/2, gfx.FaceTitle(), ink)
		h := gfx.TextHeightFace(gfx.FaceHeading())
		if first, second, ok := strings.Cut(note, "\n"); ok {
			drawTextRight(dst, first, b.rect.Max.X-16, cy-h, gfx.FaceHeading(), noteInk)
			drawTextRight(dst, second, b.rect.Max.X-16, cy, gfx.FaceHeading(), noteInk)
		} else {
			drawTextRight(dst, note, b.rect.Max.X-16, cy-h/2, gfx.FaceHeading(), noteInk)
		}
	}
}

func drawSceneText(dst *ebiten.Image, s string, x, y int, f text.Face, c interface {
	RGBA() (r, g, b, a uint32)
}, alpha float32) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	op.ColorScale.ScaleAlpha(alpha)
	text.Draw(dst, strings.TrimSpace(s), f, op)
}

// scenePush creeps towards the painting for twenty seconds, then rests.
func (gs *GameState) scenePush() float64 {
	if gs.settings.ReducedMotion {
		return 1
	}
	u := min(1, float64(gs.sceneAge)/1200)
	return 1 + .07*u*(2-u)
}

func drawScenePainting(dst *ebiten.Image, art painting, alpha float32, push float64) {
	if art.sheet == "" {
		return
	}
	sheet := menuImage("scene-" + art.sheet + ".jpg")
	w, h := sheet.Bounds().Dx()/2, sheet.Bounds().Dy()/2
	// The sheets have a soft seam between quarters.
	cell := image.Rect(0, 0, w, h).Inset(4)
	if !art.crop.Empty() {
		cell = art.crop.Intersect(cell)
	}
	size := dst.Bounds()
	scale := push * max(float64(size.Dx())/float64(cell.Dx()), float64(size.Dy())/float64(cell.Dy()))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate((float64(size.Dx())-float64(cell.Dx())*scale)/2, (float64(size.Dy())-float64(cell.Dy())*scale)/2)
	if art.tint != [3]float32{} {
		op.ColorScale.Scale(art.tint[0], art.tint[1], art.tint[2], 1)
	}
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(sheet.SubImage(cell.Add(image.Pt(art.tile%2*w, art.tile/2*h))).(*ebiten.Image), op)
}
