package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

// A hunter is a warship sent after you by name. A port has to have shut you
// out, heard enough of your crimes and heard lately where you were. She sails
// to that place, not to you.
const (
	hunterID = "hunter"

	// What one port must have heard, in infamy against its own flag.
	brigCharges    = 40
	frigateCharges = 70

	leadLifetime = economy.TicksPerMonth
	hunterRest   = economy.TicksPerMonth // Before another is sent.
	// A chase at 60 ticks lasted fifteen seconds. This is half a minute, over
	// the whole cruise, however many times she finds you.
	hunterPatience = 120
	hunterBlind    = 8  // Ticks out of sight before she loses you.
	hunterSearch   = 60 // Ticks spent round the last place she heard of.
	hunterReach    = 6  // How far she searches from it.
	hunterCruise   = 6 * economy.TicksPerMonth

	brigHunters    = 30
	frigateHunters = 60
)

type hunterMode string

const (
	hunterSail  hunterMode = "sail"
	hunterSeek  hunterMode = "search"
	hunterChase hunterMode = "chase"
	hunterHome  hunterMode = "home"
)

// hunterOrders are what she knows. She never learns where you are now.
type hunterOrders struct {
	Hull    ship.HullID
	Post    string // The port that sent her.
	Mode    hunterMode
	Goal    common.Coordinates
	Lead    int                // When somebody last knew you were there.
	Seen    common.Coordinates // Where she last saw you, and your heading.
	Heading common.Facing
	Blind   int `json:",omitempty"`
	Chased  int `json:",omitempty"`
	Left    int `json:",omitempty"` // Ticks of searching left.
	Out     int // Ticks at sea.
}

type navyHunter struct {
	patrolShip
	hunterOrders
	route     *pirateRoute // Rebuilt after a reload.
	routeGoal common.Coordinates
}

// huntRecord outlives any one hunter.
type huntRecord struct {
	Sightings []sighting
	Seen      int               // Sightings recorded so far.
	Sent      int               // Hunters sent so far. Picks the next ship's name.
	Next      int               // No new hunter before this tick.
	Quiet     map[string][5]int // When each port last filed a charge. "" is the public ledger.
}

// In the order of common.Flags. The free ports have no navy.
var hunterNames = [...][3]string{
	{},
	{"Vigilante", "Sévère", "Belle Justice"},
	{"Resolute", "Constable", "Long Memory"},
	{"Trouw", "Waakzaam", "Zeven Eiken"},
	{"San Telmo", "Santa Justa", "Perseverancia"},
}

func newHunter(at common.Coordinates, flag common.Flag, name string, orders hunterOrders) *navyHunter {
	return &navyHunter{
		patrolShip:   patrolShip{Avatar: entities.CreateAvatarWithID(hunterID, at, flag.Ship, flag.Color), flag: flag.Name, label: name},
		hunterOrders: orders,
	}
}

func (h *navyHunter) vessel() string { return strings.ToLower(h.Hull.Specs().Name) }

func (h *navyHunter) hands() int {
	if h.Hull == ship.Frigate {
		return frigateHunters
	}
	return brigHunters
}

// wantedBy is true once a nation has both shut its ports to you and enough
// against you to send a warship.
func (gs *GameState) wantedBy(i int) bool {
	r := gs.relations[i]
	return rivalFlag(common.Flags[i].Name) != "" && r.Score <= hostileScore && r.Infamy >= brigCharges
}

func (gs *GameState) wanted() bool {
	for i := range common.Flags {
		if gs.wantedBy(i) {
			return true
		}
	}
	return false
}

func (gs *GameState) hunterTick(atSea bool) {
	gs.keepWatch(atSea)
	h := gs.hunter
	if h == nil {
		gs.sendHunter(atSea)
		return
	}
	h.ClearMovedFlag()
	h.SetLastSpeed(0)
	h.Out++
	if h.Mode == hunterHome {
		gs.hunterSailsHome(atSea)
		return
	}
	if h.Out >= hunterCruise {
		gs.standDown("")
		return
	}
	if h.Mode == hunterChase {
		if atSea { // Like a patrol, she waits while you patch up after a fight.
			gs.hunterCloses()
		}
		return
	}
	if atSea && h.Chased < hunterPatience && gs.canBeHunted() && gs.hunterRange() <= hullRange {
		gs.hunterTurns()
		return
	}
	gs.hunterAsks()
	if h.Mode == hunterSail {
		if tilesApart(h.GetPos(), h.Goal) <= 1 || !gs.hunterCourse(h.Goal) {
			h.Mode, h.Left = hunterSeek, hunterSearch
		}
		return
	}
	if h.Left--; h.Left <= 0 {
		gs.standDown("")
		return
	}
	// Quarter the water round the spot, a leg at a time.
	d := common.Directions[(h.Left/12*3)%len(common.Directions)]
	goal := common.Coordinates{X: h.Goal.X + d.X*hunterReach, Y: h.Goal.Y + d.Y*hunterReach}
	gs.hunterSteer(goal)
}

// hunterAsks takes newer word of you from the ships and ports she passes.
func (gs *GameState) hunterAsks() {
	h := gs.hunter
	you := gs.player.GetID()
	best := lead{Tick: h.Lead}
	hear := func(s sighting) {
		if s.Tick > best.Tick {
			best = gs.follow(s)
		}
	}
	for _, n := range gs.crews() {
		if tilesApart(n.GetPos(), h.GetPos()) > flagRange || !gs.openWater(n.GetPos(), h.GetPos()) {
			continue
		}
		for _, s := range gs.hunt.Sightings {
			if s.Ship == you && s.Carriers[n.GetID()] {
				hear(s)
			}
		}
	}
	for _, p := range gs.towns.GetTowns() {
		if tilesApart(p.GetPos(), h.GetPos()) <= flagRange {
			if s, ok := gs.newestAt(you, p.GetID()); ok {
				hear(s)
			}
		}
	}
	if best.Tick == h.Lead {
		return
	}
	h.Lead = best.Tick
	if goal, ok := gs.nearestWater(h.Hull, best.At); ok && goal != h.Goal {
		h.Mode, h.Goal, h.Left = hunterSail, goal, 0
	}
}

// canBeHunted keeps her from joining trouble you're already in.
func (gs *GameState) canBeHunted() bool {
	if gs.chaser() != nil || gs.fighting() || gs.inScene() || gs.boatAway() || gs.trip.Due != 0 || gs.lineClose() || gs.assaultUnderway() || gs.petition.Flag == gs.hunter.flag {
		return false
	}
	for _, p := range gs.pirates {
		if p.Target == gs.player.GetID() {
			return false
		}
	}
	return true
}

func (gs *GameState) hunterTurns() {
	h := gs.hunter
	h.Mode, h.ticks, h.Blind = hunterChase, 0, 0
	h.Seen, h.Heading = gs.player.GetPos(), gs.player.GetFacing()
	gs.takeHelm()
	gs.pursuit = pursuit{}
	msg := fmt.Sprintf("%s, %s, is hunting you", h.title(), h.described())
	msg = strings.ToUpper(msg[:1]) + msg[1:]
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopHostile, Level: stopPause, Text: msg + " · " + gs.lossHeadings() + " to lose her", logged: true})
}

// described is "an English navy brig".
func (h *navyHunter) described() string {
	article := "a "
	if strings.ContainsRune("AEIOU", rune(h.flag[0])) {
		article = "an "
	}
	return article + h.flag + " navy " + h.vessel()
}

func (gs *GameState) hunterCloses() {
	h := gs.hunter
	player := gs.player.GetPos()
	h.ticks++
	h.Chased++
	if gs.hunterRange() <= sailRange {
		h.Seen, h.Heading, h.Blind = player, gs.player.GetFacing(), 0
	} else {
		h.Blind++
	}
	// The blockade gets you first. A catch now would let you slip past it.
	caught := func() bool { return common.IsPositionAdjacent(h.GetPos(), player) && !gs.crossesBlockade() }
	if caught() {
		gs.caughtByHunter()
		return
	}
	goal := h.Seen
	if h.Blind > 0 {
		goal = gs.projected()
	}
	gs.hunterSteer(goal)
	switch {
	case caught():
		gs.caughtByHunter()
	case h.Blind >= hunterBlind:
		h.Mode, h.Goal, h.Blind, h.Lead = hunterSail, gs.projected(), 0, gs.clock.CurrentTick()
		msg := h.title() + " has lost sight of you"
		msg = strings.ToUpper(msg[:1]) + msg[1:]
		gs.record(logEntry{Event: logEvent(msg)})
		gs.interrupt(Stop{Reason: stopHostile, Text: msg + " · She’ll search along your last heading, so change course", logged: true})
	case h.Chased >= hunterPatience:
		gs.standDown(" has given up the chase")
	}
}

// projected is two steps along the last course she saw you steer.
func (gs *GameState) projected() common.Coordinates {
	h := gs.hunter
	at := h.Seen
	for range 2 {
		next := common.AddDirection(at, common.FacingToDelta(h.Heading))
		if !gs.hullPasses(h.Hull, next) {
			break
		}
		at = next
	}
	return at
}

// standDown ends the cruise. She tells you why only if you could know.
func (gs *GameState) standDown(why string) {
	h := gs.hunter
	h.Mode, h.Out, h.Left, h.Blind = hunterHome, 0, 0, 0
	gs.hunt.Next = gs.clock.CurrentTick() + hunterRest
	if why == "" {
		return
	}
	gs.dropHunterNews(h.flag)
	msg := h.title() + why
	msg = strings.ToUpper(msg[:1]) + msg[1:]
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopHostile, Text: msg, logged: true})
}

// recallHunter follows a nation's pardon, even if its hunter has already gone
// home unseen. What brought it about has its own message, so a chase called off
// waits for a quiet moment, as a patrol does.
func (gs *GameState) recallHunter(flag string) {
	gs.dropHunterNews(flag)
	h := gs.hunter
	if h == nil || h.flag != flag || h.Mode == hunterHome {
		return
	}
	h.tell = h.Mode == hunterChase
	gs.standDown("")
	if h.tell {
		gs.record(logEntry{Event: logEvent(h.calledOff())})
	}
}

func (gs *GameState) hunterSailsHome(atSea bool) {
	h := gs.hunter
	if h.foe != "" {
		return // You lost to her. She stays until the court has you.
	}
	if atSea && gs.hunterRange() <= flagRange {
		gs.dropHunterNews(h.flag) // You can read her name and see her going home.
	}
	if h.tell && time.Since(gs.notice.shownAt) > noticeDuration {
		h.tell = false
		gs.setNotice(h.calledOff())
	}
	port := gs.towns.GetByID(h.Post)
	if !atSea && !gs.resting() || gs.hunterRange() > sailRange || port.Alongside(h.GetPos()) || h.Out >= homeLimit {
		gs.hunter = nil
		return
	}
	gs.hunterCourse(port.GetPos(), port.GetPositions()...)
}

// Warships carry more canvas than you do and fly downwind. They can't point as
// high, so a sloop beating to windward leaves them behind.
func (gs *GameState) hunterSailing() sailing.Config {
	cfg := gs.sailingCfg
	cfg.HullSpeed *= 1.25
	cfg.PointOfSailBeam *= .9
	cfg.PointOfSailClose *= .5
	return cfg
}

// With time to tack, the wind matters less to her.
func (gs *GameState) hunterPassage() sailing.Config {
	cfg := gs.sailingCfg
	cfg.HullSpeed *= 1.25
	cfg.PointOfSailIrons = cfg.PointOfSailClose
	return cfg
}

// A frigate keeps to deep water. A brig can cross a shoal under half sail.
func (gs *GameState) hullPasses(hull ship.HullID, at common.Coordinates) bool {
	if deepDraught(hull) {
		return gs.world.DeepApproach(at)
	}
	return gs.world.InOcean(at)
}

// hunterCourse follows the coast to a place, whatever lies between. She never
// crosses water too shallow for her. A port is every tile of its quay.
func (gs *GameState) hunterCourse(goal common.Coordinates, quay ...common.Coordinates) bool {
	h := gs.hunter
	if h.route == nil || h.routeGoal != goal {
		h.route, h.routeGoal = new(pirateRoute), goal
		h.route.flood(append([]common.Coordinates{goal}, quay...), func(at common.Coordinates) bool { return gs.hullPasses(h.Hull, at) })
	}
	if h.route.distance[common.CoordToKey(h.GetPos())] == 0 {
		return false
	}
	cfg := gs.hunterPassage()
	if next, ok := gs.downhill(hunterID, h.GetPos(), h.route, gs.buildOccupancy(), cfg); ok {
		gs.hunterMoves(next, cfg)
	}
	return true
}

// hunterSteer makes the best of the wind toward something in sight. Land in
// the way stops her, as it does a patrol.
func (gs *GameState) hunterSteer(goal common.Coordinates) {
	h := gs.hunter
	cfg := gs.hunterSailing()
	occupied := gs.buildOccupancy()
	best, next := 0.0, h.GetPos()
	for f := common.FacingN; f <= common.FacingNW; f++ {
		at, ok := sailing.TryStep(h.GetPos(), f, hunterID, occupied, func(at common.Coordinates) bool { return gs.hullPasses(h.Hull, at) })
		if !ok {
			continue
		}
		if gain := (cutterRange(h.GetPos(), goal) - cutterRange(at, goal)) * cfg.EffectiveSpeed(f, sailing.SailFull, gs.wind); gain > best {
			best, next = gain, at
		}
	}
	if best > 0 {
		gs.hunterMoves(next, cfg)
	}
}

func (gs *GameState) hunterMoves(next common.Coordinates, cfg sailing.Config) {
	h := gs.hunter
	heading, _ := common.FacingFromDelta(next.X-h.GetPos().X, next.Y-h.GetPos().Y)
	h.SetHeading(heading)
	sail := sailing.SailFull
	if gs.world.GetPositionType(next) == common.TerrainTypeShallowWater {
		sail = sailing.SailHalf
	}
	speed := cfg.EffectiveSpeed(heading, sail, gs.wind)
	h.SetLastSpeed(speed)
	if h.AccumulateSpeed(speed) {
		h.SetPos(next)
	}
}

// sendHunter launches from the port with the freshest word of you. Only one
// is at sea at a time.
func (gs *GameState) sendHunter(atSea bool) {
	now := gs.clock.CurrentTick()
	if gs.hunter != nil || now < gs.hunt.Next || !gs.wanted() {
		return
	}
	var post *town.Town
	var found lead
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		f := factionIndex(p.GetFlag())
		if !gs.wantedBy(f) || !gs.portClosed(p) || gs.petition.Flag == p.GetFlag() || gs.offices.Charges[p.GetID()][f] < brigCharges {
			continue
		}
		if l, ok := gs.leadAt(p); ok && now-l.Tick < leadLifetime && (post == nil || l.Tick > found.Tick) {
			post, found = p, l
		}
	}
	if post == nil {
		return
	}
	i := factionIndex(post.GetFlag())
	hull := ship.Brig
	if gs.offices.Charges[post.GetID()][i] >= frigateCharges && hasDeepQuay(post) {
		hull = ship.Frigate
	}
	for {
		goal, reached := gs.nearestWater(hull, found.At)
		berth, free := gs.hunterBerth(post, hull, atSea)
		if reached && free {
			gs.hunter = newHunter(berth, common.Flags[i], hunterNames[i][gs.hunt.Sent%len(hunterNames[i])], hunterOrders{Hull: hull, Post: post.GetID(), Mode: hunterSail, Goal: goal, Lead: found.Tick})
			break
		}
		if hull == ship.Brig {
			return
		}
		hull = ship.Brig // No frigate can go. Send the brig.
	}
	gs.hunt.Sent++
	gs.hunt.Next = now + hunterRest
	if atSea && gs.hunterRange() <= sailRange {
		msg := "A navy " + gs.hunter.vessel() + " is leaving " + post.GetName()
		gs.interrupt(Stop{Reason: stopHostile, Text: msg})
	}
}

func (gs *GameState) hunterBerth(p *town.Town, hull ship.HullID, atSea bool) (common.Coordinates, bool) {
	occupied := gs.buildOccupancy()
	for _, tile := range p.GetPositions() {
		for _, d := range common.Directions {
			at := common.AddDirection(tile, d)
			if gs.hullPasses(hull, at) && !occupied.IsOccupied(at, hunterID) && (!atSea || tilesApart(at, gs.player.GetPos()) >= 4) {
				return at, true
			}
		}
	}
	return common.Coordinates{}, false
}

// nearestWater is the closest place to a report that she can float in.
func (gs *GameState) nearestWater(hull ship.HullID, to common.Coordinates) (common.Coordinates, bool) {
	best, where := math.Inf(1), to
	for y := to.Y - searchBox; y <= to.Y+searchBox; y++ {
		for x := to.X - searchBox; x <= to.X+searchBox; x++ {
			at := common.Coordinates{X: x, Y: y}
			if d := cutterRange(to, at); d < best && gs.hullPasses(hull, at) {
				best, where = d, at
			}
		}
	}
	return where, !math.IsInf(best, 1)
}

const searchBox = 6

// filed notes when a charge was last laid, so a quiet year can be counted.
func (r *huntRecord) filed(port string, flag, tick int) {
	if r.Quiet == nil {
		r.Quiet = make(map[string][5]int)
	}
	q := r.Quiet[port]
	q[flag] = max(1, tick) // Zero means nothing was filed.
	r.Quiet[port] = q
}

// forgiveCharges takes ten off a ledger for each full year without a new
// charge in it. Careers from before hunters start counting now.
func (gs *GameState) forgiveCharges() {
	now := gs.clock.CurrentTick()
	quiet := func(port string, i, points int) int {
		if points == 0 {
			return 0
		}
		last := gs.hunt.Quiet[port][i]
		if last == 0 || now-last >= economy.MonthsPerYear*economy.TicksPerMonth {
			gs.hunt.filed(port, i, now)
		}
		if last == 0 || now-last < economy.MonthsPerYear*economy.TicksPerMonth {
			return points
		}
		return max(0, points-10)
	}
	for port, charges := range gs.offices.Charges {
		for i := range charges {
			charges[i] = quiet(port, i, charges[i])
		}
		gs.offices.Charges[port] = charges
	}
	for i := range gs.relations {
		gs.relations[i].Infamy = quiet("", i, gs.relations[i].Infamy)
	}
	gs.totalInfamy()
}

// serveSentence closes a nation's cases. Accounts already filed can still
// travel, but nobody can charge you for them again.
func (gs *GameState) serveSentence(flag string) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	gs.relations[i].Infamy = 0
	for port, charges := range gs.offices.Charges {
		charges[i] = 0
		gs.offices.Charges[port] = charges
	}
	for j := range gs.mail.Reports {
		if r := &gs.mail.Reports[j]; r.Flag == flag && r.Received != 0 {
			r.Legacy = true
		}
	}
	gs.totalInfamy()
	gs.recallHunter(flag)
	gs.record(logEntry{Event: logEvent("The " + flag + " court closed its cases against you")})
}
