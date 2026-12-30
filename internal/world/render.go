package world

import (
	"image"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/resources"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
)

// Motion carries the clocks the renderer animates against.
type Motion struct {
	Reduced bool
	// Time is interpolated voyage time in seconds. It stops while paused
	// and scales with travel speed so the camera follows the ship.
	Time         float64
	WindX, WindY float64
	Breeze       float64 // wind strength from calm (0) to strong (1)
	// TickSeconds is the sailing tick length, which converts a ship's speed
	// (cells per tick) into an on-screen rate (cells per second).
	TickSeconds float64
	TravelRate  int
	Helm        *HelmMotion
	ShiftAge    float64
	Watch       *common.Coordinates // Keep a nearby interception and the helm in the same frame.
}

// HelmMotion supplies the live course and fractional movement of the
// player ship under either helm. Traders use their recorded tracks.
type HelmMotion struct {
	ID                                string
	Bearing, Progress, ErrorX, ErrorY float64
	Blocked                           bool
}

// Heading sweep tuning. A ship's on-screen heading is a continuous angle
// that carves through each turn rather than pivoting between the eight hull
// sprites at the cell boundary.
const (
	// octantSweepSecs is how long a one-octant (45°) turn takes, centred on
	// the corner; wider turns scale up proportionally.
	octantSweepSecs = 0.3
	// maxSweepSecs caps the widest turn (an about-face) so it still reads
	// as one decisive manoeuvre.
	maxSweepSecs = 1.0
	// turnRate bounds how fast the hull can swing when the desired heading
	// changes abruptly — a turn ordered while at rest, or a corner the trail
	// only learned about late. Radians per second.
	turnRate = 4.0
	// turnEase is the time constant of the ease-out onto the desired
	// heading, so a swing settles instead of stopping dead.
	turnEase = 0.05
)

// glideState is a ship's renderer-side motion trail: the cells it stepped
// through, stamped with when the renderer saw each step land.
type glideState struct {
	lastX, lastY float64
	path         []crumb
	gap          float64 // smoothed seconds between recent steps
	lastTr       float64 // monotonic render-time cursor
	wake         wakeTrail
	canvas       float64
	bank         float64
	yaw          float64 // angular velocity of the player hull
	lastNow      float64 // voyage time of the previous frame, for rate limiting
	heading      float64 // on-screen heading, radians clockwise from north
	// prevAngle is the heading of the segment most recently dropped off the
	// front of the trail, so the sweep through that corner can finish after
	// the cursor has passed it.
	prevAngle float64
	hasPrev   bool
}

type crumb struct {
	x, y float64
	t    float64
}

// shipView is one ship resolved for this frame: where to draw it, the heading
// its hull shows, and whether it is visibly under way. The player ship
// follows the helm directly. Other ships turn along the smoothed trail.
type shipView struct {
	ship    entities.AvatarReadOnly
	x, y    float64
	heading float64 // radians clockwise from north
	wake    *wakeTrail
	canvas  float64
	bank    float64
	moving  bool
}

// Draw renders the tilemap viewport centred on the player's smoothed position
// into dst. The camera works in world pixels, not cells, so it glides with
// the player instead of stepping a cell at a time.
func (world *MapView) Draw(
	dst *ebiten.Image,
	avatar entities.AvatarReadOnly,
	npcs []entities.AvatarReadOnly,
	highlight entities.ViewableEntity,
	motion Motion,
) {
	cell := float64(window.CellSize)
	vw := float64(dst.Bounds().Dx())
	vh := float64(dst.Bounds().Dy())

	views := make([]shipView, 0, len(npcs)+1)
	for _, ship := range append([]entities.AvatarReadOnly{avatar}, npcs...) {
		views = append(views, world.visualPos(ship, motion))
	}
	player := views[0]

	// Camera top-left in world pixels, clamped to the world.
	x, y := player.x, player.y
	if p := motion.Watch; p != nil {
		// Pan with the interpolated hull. Give the helm back the whole view
		// as the watched harbour falls astern.
		dx, dy := float64(p.X)-x, float64(p.Y)-y
		bias := .62 * clamp((14-max(math.Abs(dx), math.Abs(dy)))/6, 0, 1)
		// The order panel occupies the lower left. Keep the helm clear
		// of it when the harbour is to starboard and above the ship.
		right := vw / (3 * cell)
		if dy < -2 {
			right = min(right, 1)
		}
		// Leave a lane beside the order panel for ships approaching
		// the western berth. Ease out with the rest of the watch.
		x += clamp((dx+clamp(dx, -2, 0))*bias, -vw/(3*cell), right)
		y += clamp(dy*bias, -vh/(3*cell), vh/(3*cell))
	}
	camX := clamp((x+0.5)*cell-vw/2, 0, float64(world.sea.Side)*cell-vw)
	camY := clamp((y+0.5)*cell-vh/2, 0, float64(world.sea.Side)*cell-vh)
	world.lastCamX = camX
	world.lastCamY = camY

	world.trimCellCache(camX, camY, vw, vh)
	terrain := dst
	if !motion.Reduced {
		terrain = world.ocean.begin(dst.Bounds())
	}
	visible := views[:0]
	for _, v := range views {
		x, y := (v.x+.5)*cell-camX, (v.y+.5)*cell-camY
		if x > -150 && y > -150 && x < vw+150 && y < vh+150 {
			visible = append(visible, v)
		}
	}
	views = visible
	// Terrain pass: every cell overlapping the viewport.
	var towns []common.Coordinates
	col0 := int(camX / cell)
	row0 := int(camY / cell)
	for x := col0; float64(x)*cell < camX+vw; x++ {
		for y := row0; float64(y)*cell < camY+vh; y++ {
			if x < 0 || x >= world.sea.Side || y < 0 || y >= world.sea.Side {
				continue
			}
			pos := common.Coordinates{X: x, Y: y}
			if tt := world.GetPositionType(pos); tt == common.TerrainTypeTown || tt == common.TerrainTypeGhostTown {
				towns = append(towns, pos)
				continue
			}
			blit(terrain, world.terrainTileAt(pos), float64(x)*cell-camX, float64(y)*cell-camY)
		}
	}

	world.paintAhead(image.Rect(col0, row0, int(math.Ceil((camX+vw)/cell)), int(math.Ceil((camY+vh)/cell))), motion.Reduced)

	// Keep the navigation clock live for visualPos. Freeze only scenery and canvas.
	now := motion.Time
	if motion.Reduced {
		motion.Time = 0
	} else {
		motion = world.ocean.draw(dst, camX, camY, motion)
	}
	// Town roofs and painted shutters can share the ocean palette.
	for _, pos := range towns {
		blit(dst, world.terrainTileAt(pos), float64(pos.X)*cell-camX, float64(pos.Y)*cell-camY)
	}
	// Draw overlapping foliage only after all the surrounding terrain.
	for x := max(0, col0-2); x < world.sea.Side && float64(x)*cell < camX+vw+2*cell; x++ {
		for y := max(0, row0-2); y < world.sea.Side && float64(y)*cell < camY+vh+2*cell; y++ {
			at := common.Coordinates{X: x, Y: y}
			drawScenery(dst, at, world.GetPositionType(at), float64(x)*cell-camX, float64(y)*cell-camY, cell, motion)
		}
	}
	h := highlight.GetPos()
	if h.X >= 0 && !highlight.IsHighlighted() {
		highlight.Highlight(true)
	}

	// Keep every wake below every hull in close traffic.
	if !motion.Reduced {
		for _, v := range views {
			drawWake(dst, v, camX, camY, cell, now)
		}
	}
	for _, v := range views {
		world.fleet.draw(dst, v, (v.x+.5)*cell-camX, (v.y+.5)*cell-camY, motion)
	}

	if h.X >= 0 && highlight.IsHighlighted() {
		hx, hy := float64(h.X)*cell, float64(h.Y)*cell
		// If the highlight sits on a ship, the ring rides its glide.
		for _, v := range views {
			if common.CoordsMatch(v.ship.GetPos(), h) {
				hx, hy = v.x*cell, v.y*cell
				break
			}
		}
		blit(dst, resources.GetExamineRingOverlay(window.CellSize), hx-camX, hy-camY)
	}

	// Player chrome rides the player's smoothed position. Soften the corner
	// brackets while actively sailing so they never overpower the hull or wake.
	markerAlpha := float32(.40)
	if player.moving {
		markerAlpha = 0.13
	}
	blitAlpha(dst, resources.GetPlayerMarkerOverlay(window.CellSize), player.x*cell-camX, player.y*cell-camY, markerAlpha)
	var bow ebiten.DrawImageOptions
	bow.GeoM.Translate(-cell/2, -cell/2-13)
	roll, bob := motion.swell(player.ship)
	bow.GeoM.Rotate(player.heading + roll*(.4+motion.Breeze))
	bow.GeoM.Translate((player.x+.5)*cell-camX, (player.y+.5)*cell-camY+bob*(.5+motion.Breeze))
	bow.Filter = ebiten.FilterLinear
	dst.DrawImage(gfx.Texture(resources.GetBowMarkerOverlay(window.CellSize, common.FacingN)), &bow)
}

// visualPos resolves a ship's on-screen position in fractional cells, the
// heading its hull should show, and whether it is visibly under way.
//
// For ships without live helm input, movement is quantised: a whole cell lands each time the speed
// accumulator fills, at uneven tick gaps. Rendering that directly is
// teleports; lerping only across the landing tick is glide-stop-spurt. So
// the renderer keeps a breadcrumb trail of the ship's recent steps and draws
// the hull a fixed beat behind real time, interpolating along the trail —
// entity interpolation, as netcode does it. Within each segment velocity is
// constant, so motion is fluid at any speed and any step cadence.
//
// The heading follows the trail while under way — the hull turns where the
// path turns, sweeping through each corner rather than pivoting on it — and
// the logical facing at rest, so a ship can still swing its bow around while
// stationary.
func (world *MapView) visualPos(ship entities.AvatarReadOnly, motion Motion) shipView {
	now := motion.Time
	tickSecs := motion.TickSeconds
	if tickSecs <= 0 {
		tickSecs = 1
	}
	p := ship.GetPos()
	px, py := float64(p.X), float64(p.Y)

	if world.glides == nil {
		world.glides = map[string]*glideState{}
	}
	st, ok := world.glides[ship.GetID()]
	if !ok {
		st = &glideState{path: []crumb{{px, py, now}}, lastTr: now, lastNow: now, heading: facingAngle(ship.GetFacing())}
		if h := motion.Helm; h != nil && h.ID == ship.GetID() {
			st.heading = h.Bearing
		}
		st.canvas = canvasSet(ship.GetSail())
		st.lastX, st.lastY = px, py
		world.glides[ship.GetID()] = st
	}

	dt := now - st.lastNow
	if dt < 0 {
		dt = 0
	}
	st.lastNow = now

	if h := motion.Helm; h != nil && h.ID == ship.GetID() {
		return st.sail(ship, h, motion, px, py, tickSecs, dt)
	}

	// Expected seconds per cell: observed step gaps once we have them, the
	// ship's speed as the estimate before that.
	speed := clamp(ship.GetLastSpeed(), 0.15, 2)
	gap := st.gap
	if gap == 0 {
		gap = tickSecs / speed
	}
	gap = clamp(gap, tickSecs, 3)

	last := &st.path[len(st.path)-1]
	if px != last.x || py != last.y {
		if math.Hypot(px-last.x, py-last.y) > 2.5 {
			// A respawn or desync, not sailing: snap.
			st.path = []crumb{{px, py, now}}
			st.gap = 0
			st.lastTr = now
			st.hasPrev = false
			st.heading = facingAngle(ship.GetFacing())
			st.bank = 0
			st.wake = wakeTrail{}
			st.lastX, st.lastY = px, py
			return st.resolve(ship, px, py, st.heading, false, 0)
		}
		observed := now - last.t
		if observed > 2.2*gap {
			// Setting off from rest: restart the trail close behind the
			// step so the cast-off starts promptly instead of waiting out
			// the full interpolation delay. The cursor jumps with it —
			// invisible, since the hull sits on that crumb either way.
			last.t = now - 0.7*gap
			st.lastTr = last.t
			st.gap = 0
			st.hasPrev = false
		} else if st.gap == 0 {
			st.gap = observed
		} else {
			// Smooth the cadence estimate heavily: gaps alternate between
			// whole tick counts (2,1,2,1...), and chasing each swing makes
			// the delay dip below the longer gaps — cursor underruns, which
			// read as micro-stutters.
			st.gap = 0.7*st.gap + 0.3*observed
		}
		st.path = append(st.path, crumb{px, py, now})
	}

	// Render one gap plus a generous tick behind real time. Step gaps are
	// whole numbers of ticks, so their jitter is about a tick regardless of
	// speed — that fixed slack is what absorbs it. The cursor chases the
	// delayed clock at a smoothly bounded rate — up to 1.35x when behind,
	// easing to 0.6x when ahead, never a dead stop: even a few frozen frames
	// per step read as a stutter at low speeds, where each cadence-estimate
	// correction used to halt the cursor outright.
	target := now - gap - 1.2*tickSecs
	rate := clamp(1+(target-st.lastTr)*1.5, 0.6, 1.35)
	tr := st.lastTr + rate*dt
	st.lastTr = tr

	for len(st.path) >= 2 && st.path[1].t <= tr {
		if ang, ok := segmentAngle(st.path[0], st.path[1]); ok {
			st.prevAngle = ang
			st.hasPrev = true
		}
		st.path = st.path[1:]
	}
	a := st.path[0]
	if len(st.path) == 1 {
		// Nothing to interpolate toward: hold the cursor at the trail's
		// end, so the next crumb's segment starts from f=0 — otherwise the
		// cursor drifts past a.t while the ship rests and the hull hops
		// mid-segment the moment a step lands.
		if tr > a.t {
			tr = a.t
			st.lastTr = tr
		}
		return st.resolve(ship, a.x, a.y, facingAngle(ship.GetFacing()), false, dt)
	}
	if tr <= a.t {
		return st.resolve(ship, a.x, a.y, facingAngle(ship.GetFacing()), false, dt)
	}
	b := st.path[1]
	f := (tr - a.t) / (b.t - a.t)
	x := a.x + (b.x-a.x)*f
	y := a.y + (b.y-a.y)*f

	// The desired heading is this segment's, blended through the corners at
	// either end: finishing the swing out of the previous segment, and
	// anticipating the swing into the next one once the trail knows it.
	// Each sweep is centred on its corner so the hull carves the bend.
	desired, ok := segmentAngle(a, b)
	if !ok {
		desired = st.heading
	}
	if st.hasPrev {
		desired = sweep(st.prevAngle, desired, a.t, tr)
	}
	if len(st.path) >= 3 {
		if next, ok := segmentAngle(b, st.path[2]); ok {
			desired = sweep(desired, next, b.t, tr)
		}
	}
	return st.resolve(ship, x, y, desired, true, dt)
}

// sail turns the bow first. Water flowing over the rudder and pressure
// across the sails change the rate of swing. Use the hull's course through
// the turn to advance, keeping the simulation's tile track as a soft guide.
func (st *glideState) sail(ship entities.AvatarReadOnly, h *HelmMotion, m Motion, px, py, tickSecs, dt float64) shipView {
	st.path = append(st.path[:0], crumb{px, py, m.Time})
	st.lastTr, st.gap, st.hasPrev = m.Time, 0, false
	speed := ship.GetLastSpeed() / tickSecs
	moving := ship.GetSail() != sailing.SailFurled && !h.Blocked && speed > 0
	x, y := st.lastX, st.lastY
	err := arc(st.heading, h.Bearing)
	s, c := math.Sincos(st.heading)
	cross := (c*m.WindX + s*m.WindY) * m.Breeze * st.canvas
	// Weather helm helps the bow come up into the wind. Let a
	// stationary ship still come about for a departure from the quay.
	rate := clamp(1.95+.32*min(speed, 2)-.45*cross*math.Copysign(1, err), 1.7, turnRate)
	target := clamp(err*8, -rate, rate)
	st.yaw += (target - st.yaw) * (1 - math.Exp(-dt/.08))
	step := st.yaw * dt
	if step*err < 0 || math.Abs(step) > math.Abs(err) {
		step = clamp(step, min(0, err), max(0, err))
		st.yaw = 0
	}
	if moving {
		// Move along the bow's mid-frame tangent. Heel moves the rig
		// and wake, never the keel. Resolve grid error in hull space so
		// a turn can't pull the ship sideways toward a new tile.
		sn, cs := math.Sincos(st.heading + step*.5)
		distance := speed * dt / max(math.Abs(sn), math.Abs(cs))
		tx, ty := math.Sincos(h.Bearing)
		f := h.Progress / max(math.Abs(tx), math.Abs(ty))
		goalX, goalY := px+h.ErrorX+tx*f, py+h.ErrorY-ty*f
		if dt >= tickSecs && m.TravelRate > 1 {
			x, y = goalX, goalY
		} else {
			ox, oy := goalX-x, goalY-y
			along := ox*sn - oy*cs
			across := ox*cs + oy*sn
			blend := 1 - math.Exp(-dt/.3)
			advance := distance + clamp((along-distance)*blend, -.4*distance, .4*distance)
			// Bound lateral alignment to two degrees even in light air.
			limit := math.Tan(2*math.Pi/180) * advance
			trim := clamp(across*blend, -limit, limit)
			x += sn*advance + cs*trim
			y += -cs*advance + sn*trim
		}
	} else if math.Hypot(px-x, py-y) > 1.5 {
		blend := 1 - math.Exp(-dt/.25)
		x += (px - x) * blend
		y += (py - y) * blend
	}
	return st.finish(ship, x, y, step, moving, dt)
}

// resolve eases the on-screen heading toward the desired one and builds the
// frame's view. The ease absorbs whatever the sweep could not plan for — a
// helm order at rest, or a corner the trail learned about late — bounded to
// turnRate so it is always a swing, never a snap.
func (st *glideState) resolve(ship entities.AvatarReadOnly, x, y, desired float64, moving bool, dt float64) shipView {
	d := arc(st.heading, desired)
	step := d * (1 - math.Exp(-dt/turnEase))
	if lim := turnRate * dt; math.Abs(step) > lim {
		step = math.Copysign(lim, d)
	}
	return st.finish(ship, x, y, step, moving, dt)
}

func (st *glideState) finish(ship entities.AvatarReadOnly, x, y, step float64, moving bool, dt float64) shipView {
	if dt > 0 {
		load := 0.
		if moving {
			load = step / (dt * turnRate) * min(1, st.wake.speed*1.6)
		}
		st.bank += (load - st.bank) * (1 - math.Exp(-dt/.14))
	}
	st.heading = math.Remainder(st.heading+step, 2*math.Pi)
	st.canvas += (canvasSet(ship.GetSail()) - st.canvas) * (1 - math.Exp(-dt/.14))
	cell := float64(window.CellSize)
	// Sample the transom, which swings outside the bow's track.
	// Rotating at anchor cannot lay down a trail of foam.
	sx, sy := stern(x, y, st.heading, cell, shipRig(ship).length)
	distance := math.Hypot(x-st.lastX, y-st.lastY) * cell
	if !moving {
		distance = 0
	}
	st.wake.advance(sx, sy, st.lastNow, dt, distance)
	st.lastX, st.lastY = x, y
	return shipView{canvas: st.canvas, wake: &st.wake, ship: ship, x: x, y: y, heading: st.heading, moving: moving, bank: st.bank}
}

func canvasSet(s sailing.SailSetting) float64 {
	switch s {
	case sailing.SailFull:
		return 1
	case sailing.SailHalf:
		return .4
	}
	return 0
}

// sweep blends from one heading to the next across a window centred on the
// corner time, easing in and out. Before the window it is the old heading,
// after it the new; between, the turn is under way.
func sweep(from, to, corner, tr float64) float64 {
	turn := arc(from, to)
	if turn == 0 {
		return to
	}
	w := clamp(octantSweepSecs*math.Abs(turn)/(math.Pi/4), octantSweepSecs, maxSweepSecs)
	u := clamp((tr-(corner-w/2))/w, 0, 1)
	return from + turn*u*u*(3-2*u)
}

// segmentAngle is the heading of the step from a to b.
func segmentAngle(a, b crumb) (float64, bool) {
	f, ok := common.FacingFromDelta(int(math.Round(b.x-a.x)), int(math.Round(b.y-a.y)))
	if !ok {
		return 0, false
	}
	return facingAngle(f), true
}

// facingAngle maps a sprite facing to radians clockwise from north.
func facingAngle(f common.Facing) float64 {
	return float64(f) * math.Pi / 4
}

// arc is the signed shortest rotation from one heading to another.
func arc(from, to float64) float64 {
	return math.Remainder(to-from, 2*math.Pi)
}

// swell returns the hull's roll (radians) and bob (pixels) at time t. Each
// ship gets a phase from its ID so the fleet rides the sea independently.
func (m Motion) swell(ship entities.AvatarReadOnly) (roll, bob float64) {
	if m.Reduced {
		return 0, 0
	}
	t := m.Time
	var phase float64
	for _, c := range ship.GetID() {
		phase += float64(c)
	}
	roll = 0.045 * math.Sin(t*1.4+phase)
	bob = 1.6 * math.Sin(t*2.2+phase*1.7)
	return roll, bob
}

func clamp(v, lo, hi float64) float64 {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// blit draws a cached tile image at (x, y) through the Ebiten texture cache.
func blit(dst *ebiten.Image, src image.Image, x, y float64) {
	tex := gfx.Texture(src)
	if tex == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	dst.DrawImage(tex, op)
}

// LastCamera returns the smoothed camera top-left in world pixels from the most
// recent Draw, keeping viewport overlays locked to moving terrain.
func (world *MapView) LastCamera() (float64, float64) {
	return world.lastCamX, world.lastCamY
}

func blitAlpha(dst *ebiten.Image, src image.Image, x, y float64, alpha float32) {
	tex := gfx.Texture(src)
	if tex == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(alpha)
	op.GeoM.Translate(x, y)
	dst.DrawImage(tex, op)
}

// LastShipCenter locates a marker on the hull as it was drawn, including
// the camera and hull glide between sailing ticks.
func (world *MapView) LastShipCenter(ship entities.AvatarReadOnly) image.Point {
	x, y := float64(ship.GetPos().X), float64(ship.GetPos().Y)
	if st := world.glides[ship.GetID()]; st != nil {
		x, y = st.lastX, st.lastY
	}
	return image.Pt(int((x+.5)*float64(window.CellSize)-world.lastCamX), int((y+.5)*float64(window.CellSize)-world.lastCamY))
}
