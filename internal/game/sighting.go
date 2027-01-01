package game

import (
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// How much the lookout can tell, in tiles. The foundation counts range along
// the longer axis.
const (
	sailRange = 14
	hullRange = 10
	loadRange = 8
	flagRange = 6

	maxSails = 3

	// Frames at 60 a second.
	nameDelay  = 90
	speechGap  = 600
	speechTime = 270
)

// sightings is what the masthead can see beyond the edge of the view. It
// belongs to the screen, not the voyage. Nothing here may write to the
// clock, the log or the sails, so a replay is the same without it.
type sightings struct {
	sails  []sail
	spoken map[string]bool // Ships already announced since the last port.
	line   string
	last   int // The last wording used, plus one.
	age    int // Frames since the lookout last spoke.
}

type sail struct {
	id    string
	pos   common.Coordinates
	at    image.Point // Centre of its board.
	x, y  float64     // The same, before rounding, so it can slide.
	named int         // Frames since the flag could be read.
	title string
	alarm bool
}

func tilesApart(a, b common.Coordinates) int {
	return max(max(a.X-b.X, b.X-a.X), max(a.Y-b.Y, b.Y-a.Y))
}

// openWater walks the line of sight one tile at a time.
func (gs *GameState) openWater(from, to common.Coordinates) bool {
	n := tilesApart(from, to)
	for i := 1; i < n; i++ {
		u := float64(i) / float64(n)
		at := common.Coordinates{
			X: int(math.Round(float64(from.X) + u*float64(to.X-from.X))),
			Y: int(math.Round(float64(from.Y) + u*float64(to.Y-from.Y))),
		}
		if gs.world.IsLand(at) {
			return false
		}
	}
	return true
}

// beyondView lists the nearest ships in sight from the masthead that the
// player cannot see yet, or that a large window shows too far off to examine.
func (gs *GameState) beyondView() []sail {
	from := gs.player.GetPos()
	view := window.GetViewportRegion(from, gs.world.Sea().Side)
	var out []sail
	add := func(id string, at common.Coordinates, title string, alarm bool) {
		if tilesApart(from, at) <= sailRange && (!view.IsPositionWithin(at) || !gs.canExamine(at)) && gs.openWater(from, at) {
			out = append(out, sail{id: id, pos: at, title: title, alarm: alarm})
		}
	}
	list := gs.npcs.GetList()
	for i := range list {
		if gs.navy != nil && gs.navy.Line.Runner == list[i].GetID() && gs.showLineShips() && gs.visibleRunner() != nil {
			continue
		}
		add(list[i].GetID(), list[i].GetPos(), "", false)
	}
	if gs.chaser() != nil {
		add(gs.chaser().GetID(), gs.chaser().GetPos(), gs.chaser().name(), true)
	}
	slices.SortStableFunc(out, func(a, b sail) int { return tilesApart(from, a.pos) - tilesApart(from, b.pos) })
	return out[:min(maxSails, len(out))]
}

// acquaintance is a captain the crew has a reason to know by the cut of the
// sails. One you released counts once that shipment is delivered, so the
// lookout does not greet a ship that has only just left you.
func (gs *GameState) acquaintance(ship *npc.Npc) bool {
	return gs.bountyTarget(ship.GetID()) || gs.namedAboard(ship) != nil || ship.Response() == npc.NoDemand && ship.RemembersRelease(gs.company.Command.ID)
}

// sailTitle climbs the ladder. Each rung replaces the last.
func (gs *GameState) sailTitle(ship *npc.Npc, named int) string {
	switch d := tilesApart(gs.player.GetPos(), ship.GetPos()); {
	case d <= hullRange && gs.acquaintance(ship), d <= flagRange && named >= nameDelay:
		return ship.GetName()
	case d <= flagRange:
		return ship.GetFlag() + " merchant"
	case d <= loadRange && 2*ship.LoadSize() >= gs.economyCfg.TraderCargoMax:
		return "Merchant, sits low"
	case d <= loadRange:
		return "Merchant, rides high"
	case d <= hullRange:
		return "A merchant"
	}
	return "A sail"
}

// tickSightings runs once per update, after the voyage has moved.
func (gs *GameState) tickSightings() {
	w := &gs.sighted
	if ViewType == world.ViewTypeDock {
		*w = sightings{}
		return
	}
	if ViewType != world.ViewTypeMainMap || gs.paused || gs.player == nil || gs.npcs == nil {
		return
	}
	w.age++
	if gs.fighting() {
		w.sails, w.line = nil, ""
		return
	}
	before := w.sails
	w.sails = gs.beyondView()
	if gs.guided && gs.quay.Seen&contactReveal == 0 {
		inSight := func(n npc.Npc) bool { return tilesApart(gs.player.GetPos(), n.GetPos()) <= flagRange }
		if len(w.sails) > 0 || slices.ContainsFunc(gs.npcs.GetList(), inSight) {
			gs.quay.Seen |= contactReveal
		}
	}
	seen := func(s sail) int { return slices.IndexFunc(before, func(o sail) bool { return o.id == s.id }) }
	// Boards keep their order, so two that share a bearing do not swap places.
	slices.SortStableFunc(w.sails, func(a, b sail) int {
		return int(uint8(seen(a))) - int(uint8(seen(b))) // A new one is -1, which sorts last.
	})
	for i := range w.sails {
		s := &w.sails[i]
		old := seen(*s)
		if old >= 0 {
			s.named = before[old].named
		}
		if ship := gs.npcs.GetByID(s.id); ship != nil {
			if tilesApart(gs.player.GetPos(), s.pos) <= flagRange {
				s.named++
			}
			s.title = gs.sailTitle(ship, s.named)
			if gs.adjacentDockTown() == nil { // The boards are hidden beside a port.
				gs.announce(ship)
			}
		}
		var ship entities.AvatarReadOnly
		if n := gs.npcs.GetByID(s.id); n != nil {
			ship = n
		} else {
			ship = gs.chaser()
		}
		at, aboard := gs.farBoard(ship)
		s.x, s.y = float64(at.X), float64(at.Y)
		if old >= 0 && !aboard && !gs.settings.ReducedMotion {
			s.x = before[old].x + (s.x-before[old].x)*.12
			s.y = before[old].y + (s.y-before[old].y)*.12
		}
		s.at = image.Pt(int(math.Round(s.x)), int(math.Round(s.y)))
	}
}

var (
	huntedLines = [...]string{
		"“Sail, {bearing}. You said to say.”",
		"“There’s a sail, {bearing}. Too far to tell you whose.”",
		"“One sail, {bearing}. That’s all I can swear to from here.”",
	}
	huntedNearLines = [...]string{
		"“Merchant, {bearing}. You said to say.”",
		"“There’s a merchant for you, {bearing}.”",
		"“A merchant, {bearing}, and no great distance.”",
	}
	bountyLines = [...]string{
		"“{captain}, {bearing}. That’s the one with a price on the cargo.”",
		"“I know that sail, {bearing}. {captain}. We’re being paid for this one.”",
		"“{captain}, {bearing}. It’s the name on the notice.”",
	}
	sparedLines = [...]string{
		"“{captain}, {bearing}. That’s the one we sent home.”",
		"“I know that sail, {bearing}. {captain}. We let them keep the lot.”",
		"“{captain}, {bearing}. If they wave, I’m waving back.”",
	}
)

// announce speaks only for a ship the captain has a reason to care about,
// once between ports. Customs already has its own warning.
func (gs *GameState) announce(ship *npc.Npc) {
	w := &gs.sighted
	var lines []string
	near := tilesApart(gs.player.GetPos(), ship.GetPos()) <= hullRange
	switch {
	case gs.acquaintance(ship) && !near:
		return // Wait until the lookout can put a name to it.
	case gs.bountyTarget(ship.GetID()):
		lines = bountyLines[:]
	case gs.acquaintance(ship):
		lines = sparedLines[:]
	case gs.course.Active && gs.course.Order == "Hunt" && gs.watch[watchPrizes] != watchIgnore:
		lines = huntedLines[:]
		if near {
			lines = huntedNearLines[:]
		}
	default:
		return
	}
	if w.spoken[ship.GetID()] || len(w.spoken) > 0 && w.age < speechGap {
		return
	}
	if w.spoken == nil {
		w.spoken = map[string]bool{}
	}
	w.spoken[ship.GetID()] = true
	h := fnv.New32a()
	h.Write([]byte(ship.GetID() + strconv.Itoa(gs.clock.CurrentTick())))
	pick := int(h.Sum32() % uint32(len(lines)))
	if pick+1 == w.last {
		pick = (pick + 1) % len(lines)
	}
	w.last, w.age = pick+1, 0
	w.line = strings.NewReplacer("{captain}", ship.GetName(), "{bearing}", bearingWords(gs.player.GetPos(), ship.GetPos())).Replace(lines[pick])
}

func bearingWords(from, to common.Coordinates) string {
	octant := int(math.Round(math.Atan2(float64(to.X-from.X), float64(from.Y-to.Y)) * 4 / math.Pi))
	words := [...]string{"north", "north-east", "east", "south-east", "south", "south-west", "west", "north-west"}
	return words[(octant+8)%8]
}

func (gs *GameState) drawSightings(dst *ebiten.Image) {
	if ViewType != world.ViewTypeMainMap || gs.fighting() || gs.adjacentDockTown() != nil {
		return
	}
	for i, r := range gs.sailBoards() {
		gs.drawSail(dst, r, gs.sighted.sails[i])
	}
	gs.drawLookoutLine(dst)
}

// sailBoards places one board for each sail, clear of the marked port, the
// lookout's words and each other.
func (gs *GameState) sailBoards() []image.Rectangle {
	var taken, out []image.Rectangle
	if gs.boatAway() || gs.offshorePort() != nil {
		taken = append(taken, offshorePanel())
	}
	if r, ok := gs.bearingBoard(); ok {
		taken = append(taken, r)
	}
	if r, _, _ := gs.lookoutStrip(); !r.Empty() {
		taken = append(taken, r)
	}
	for _, s := range gs.sighted.sails {
		r := clearOf(sailBoard(s), taken)
		taken, out = append(taken, r), append(out, r)
	}
	return out
}

// farBoard places the board of a ship too far off to know. It rides above her
// when a large window shows her, and otherwise waits on the edge of the view.
func (gs *GameState) farBoard(ship entities.AvatarReadOnly) (at image.Point, aboard bool) {
	if at := gs.world.LastShipCenter(ship); at.In(overlayRegion().Inset(84)) {
		return at.Sub(image.Pt(0, 64)), true
	}
	at, _ = gs.edgePoint(ship.GetPos(), image.Pt(104, 84))
	return at, false
}

func sailBoard(s sail) image.Rectangle {
	w := max(118, 58+gfx.TextWidthFace(s.title, gfx.FaceHeading()))
	r := image.Rect(-w/2, -23, w-w/2, 23).Add(s.at)
	visible := overlayRegion()
	// A long name must not run off the side.
	x := max(visible.Min.X+26, min(r.Min.X, visible.Max.X-26-w))
	return r.Add(image.Pt(x-r.Min.X, 0))
}

// clearOf slides a board down, or up near the bottom, until it covers no other.
func clearOf(r image.Rectangle, taken []image.Rectangle) image.Rectangle {
	up := r.Min.Y > overlayRegion().Dy()/2
	for range len(taken) + 1 {
		for _, t := range taken {
			if r.Inset(-3).Overlaps(t) {
				y := t.Max.Y + 6
				if up {
					y = t.Min.Y - 6 - r.Dy()
				}
				r = r.Add(image.Pt(0, y-r.Min.Y))
			}
		}
	}
	return r
}

func (gs *GameState) drawSail(dst *ebiten.Image, r image.Rectangle, s sail) {
	drawBoards(dst, r)
	ink, canvas := color.Color(menuGold), color.Color(colorText)
	if s.alarm {
		ink, canvas = colorDanger, colorDanger
		strokeRect(dst, r, colorDanger)
	}
	x, y := float32(r.Min.X+24), float32(r.Min.Y)
	drawTriangle(dst, x, y+8, x-9, y+30, x+9, y+30, canvas)
	fillRect(dst, image.Rect(r.Min.X+11, r.Min.Y+33, r.Min.X+37, r.Min.Y+36), ink)
	drawTextFace(dst, s.title, r.Min.X+46, r.Min.Y+3, gfx.FaceHeading(), ink)
	from := gs.player.GetPos()
	drawTextFace(dst, compass(from, s.pos)+"   "+strconv.Itoa(tilesApart(from, s.pos))+" tiles", r.Min.X+46, r.Min.Y+24, gfx.FaceMedium(), colorText)
}

// lookoutStrip lays out the spoken line along the foot of the view, clear of
// the banners that carry warnings.
func (gs *GameState) lookoutStrip() (r image.Rectangle, name string, lines []string) {
	w := gs.sighted
	if w.line == "" || w.age > speechTime {
		return image.Rectangle{}, "", nil
	}
	name = "Masthead"
	if scout := gs.company.holder(navigator); scout != nil {
		name = firstName(scout.Name)
	}
	visible := overlayRegion()
	lines = wrapTextPixels(w.line, visible.Dx()-240, gfx.FaceStory())
	width := gfx.TextWidthFace(name, gfx.FaceHeading())
	for _, line := range lines {
		width = max(width, gfx.TextWidthFace(line, gfx.FaceStory()))
	}
	mid, foot := visible.Min.X+visible.Dx()/2, visible.Max.Y-24
	return image.Rect(mid-width/2-20, foot-34-len(lines)*sceneLineHeight, mid+width/2+20, foot), name, lines
}

func (gs *GameState) drawLookoutLine(dst *ebiten.Image) {
	r, name, lines := gs.lookoutStrip()
	if r.Empty() {
		return
	}
	fillRoundedRect(dst, r, 8, colorNoticeBg)
	strokeRoundedRect(dst, r, 8, 1.2, colorBrassDim)
	drawTextFace(dst, name, r.Min.X+20, r.Min.Y+7, gfx.FaceHeading(), menuGold)
	for i, line := range lines {
		drawTextFace(dst, line, r.Min.X+20, r.Min.Y+27+i*sceneLineHeight, gfx.FaceStory(), colorText)
	}
}
