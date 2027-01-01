package game

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"time"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	patrolScene sceneKind = "patrol"

	cutterID    = "patrol"
	patrolRange = 7
	escapeRange = 9
	chaseLimit  = 60
	homeLimit   = 240

	// Half as many again as a new captain has, and well drilled.
	patrolHands = 16
	patrolSkill = 3

	resistInfamy   = 20
	resistStanding = 18
)

// patrolShip is a nation's warship, sent after you once its ports are closed.
type patrolShip struct {
	entities.Avatar
	label string // A hunter's own name. Patrols go by their flag.
	ticks int    // Since the chase began, or since it ended.
	flag  string
	home  string // The port it returns to. Set once the chase is over.
	foe   string // Its ship's number once you fight, since you might take it.
	tell  bool   // The captain has yet to hear the chase was called off.
}

// Each nation sends the same captain every time, in the order of common.Flags.
// The pirates' own harbour master is painted with the customs officers.
var patrolCaptains = [...]official{
	{
		name: "Crispin Gull", role: "Harbour master of the pirate ports, by his own appointment", sheet: "customs.jpg", tile: 0,
		demands: [3]string{
			"“Hats off! You are addressing the law. I have the robe. I have the wig. Pay the court.”",
			"“Court is in session. Where I am standing is the court. You are guilty, and it’s nearly lunch.”",
			"“You see this medal? I gave it to myself for patience. You are using it up.”",
		},
		paid:  "“The court thanks you. The court would also like its hat back, if you’re standing on it.”",
		penny: "“Nothing? Not even a button? The court is embarrassed for you. Get out of my sea.”",
	},
	{
		name: "Hélène Marchais", role: "Captain in the French navy", sheet: "navy.jpg", tile: 1,
		demands: [3]string{
			"“I have a list. It was longer in the spring. Open your hold.”",
			"“You will want to say something brave now. Your crew would rather you didn’t.”",
			"“I buried nine sailors because of you. Do not make it interesting for me.”",
		},
		paid:  "“Go. I have worse than you to find before the weather turns.”",
		penny: "“Empty. So you did it all for nothing. Go and think about that.”",
	},
	{
		name: "Josiah Thorne", role: "Captain in the English navy", sheet: "navy.jpg", tile: 2,
		demands: [3]string{
			"“I’ve followed you eleven days. I haven’t slept. Think carefully about what you say next.”",
			"“There’s a rope aboard with your name on it. Today I’ll take the cargo instead.”",
			"“I can see you with the one eye well enough. Hands where I can count them.”",
		},
		paid:  "“That’s that. If I have to come out again, I won’t bring a ledger.”",
		penny: "“Not a crumb aboard. Then I’ve lost eleven days, and you’ve lost any kindness I had.”",
	},
	{
		name: "Elias Vreede", role: "Captain in the Dutch navy", sheet: "navy.jpg", tile: 3,
		demands: [3]string{
			"“My guns are loaded. Yours are not. We both know how this goes.”",
			"“I do not shout. If you hear shouting, it is the broadside.”",
			"“Somebody put a rope across my face once. I am still here. Open the hold.”",
		},
		paid:  "“Good. Everybody lives. I prefer those days.”",
		penny: "“Nothing in the hold. Nothing in the purse. Then go, before I change my mind.”",
	},
	{
		name: "Rodrigo de Ayala", role: "Captain in the Spanish navy", sheet: "navy.jpg", tile: 4,
		demands: [3]string{
			"“Forty years I have hunted people like you. You are not the best of them.”",
			"“Pray if you like. I will wait. Then you will open the hold.”",
			"“The last one who ran from me is still out there. Under it, I should say.”",
		},
		paid:  "“Take your ship and your life. I am too old to carry both home.”",
		penny: "“You are poorer than the fish. Go. God can have the rest of you.”",
	},
}

func newPatrol(pos common.Coordinates, flag common.Flag) *patrolShip {
	return &patrolShip{Avatar: entities.CreateAvatarWithID(cutterID, pos, flag.Ship, flag.Color), flag: flag.Name}
}

func (c *patrolShip) name() string {
	if c.label != "" {
		return c.label
	}
	return c.flag + " patrol"
}

func (c *patrolShip) title() string { return "the " + c.name() }

// chaser is the warship after you, whether a port's patrol or a hunter. One on
// its way home is still at sea, but no longer in anyone's way.
func (gs *GameState) chaser() *patrolShip {
	if gs.cutter != nil && gs.cutter.home == "" {
		return gs.cutter
	}
	if h := gs.hunter; h != nil && h.Mode == hunterChase {
		return &h.patrolShip
	}
	return nil
}

func (gs *GameState) chaseTick(occupied sailing.Occupancy) {
	c := gs.cutter
	if c == nil {
		return
	}
	c.ClearMovedFlag()
	c.ticks++
	player := gs.player.GetPos()
	if !common.IsPositionAdjacent(c.GetPos(), player) {
		gs.moveCutter(occupied, player)
	}
	if common.IsPositionAdjacent(c.GetPos(), player) {
		gs.caughtByPatrol()
		return
	}
	if c.ticks < chaseLimit && cutterRange(c.GetPos(), player) < escapeRange {
		return
	}
	gs.sendHome()
	text := "You escaped " + c.title()
	gs.record(logEntry{Event: logEvent(text)})
	gs.interrupt(Stop{Reason: stopHostile, Text: text, logged: true})
}

// sendHome ends the chase but leaves the ship at sea. It makes for a port
// some way off, so the captain sees it go.
func (gs *GameState) sendHome() {
	c := gs.cutter
	c.ticks = 0
	const far = float64(common.WorldCols + common.WorldRows)
	best := math.Inf(1)
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		d := cutterRange(c.GetPos(), p.GetPos())
		if cutterRange(gs.player.GetPos(), p.GetPos()) < escapeRange {
			d += far
		}
		if p.GetFlag() != c.flag {
			d += far
		}
		if d < best {
			best, c.home = d, p.GetID()
		}
	}
}

// callOffChase follows a pardon or a reopened port. Whatever brought it about
// has its own message, so this one waits for a quiet moment at sea.
func (gs *GameState) callOffChase() {
	c := gs.chaser()
	if c != gs.cutter {
		gs.recallHunter(c.flag)
		return
	}
	gs.sendHome()
	c.tell = true
	gs.record(logEntry{Event: logEvent(c.calledOff())})
}

func (c *patrolShip) calledOff() string {
	s := c.title() + " gave up the chase"
	return strings.ToUpper(s[:1]) + s[1:]
}

func (gs *GameState) homeTick(occupied sailing.Occupancy) {
	c := gs.cutter
	c.ClearMovedFlag()
	c.ticks++
	if c.tell && time.Since(gs.notice.shownAt) > noticeDuration {
		c.tell = false
		gs.setNotice(c.calledOff())
	}
	at, port := c.GetPos(), gs.towns.GetByID(c.home)
	if port.Alongside(at) || c.ticks >= homeLimit || tilesApart(at, gs.player.GetPos()) > sailRange {
		gs.dropCutter()
		return
	}
	cfg := gs.sailingCfg
	cfg.PointOfSailIrons = cfg.PointOfSailClose // Don't let her hang about head to wind.
	c.SetLastSpeed(0)
	if next, ok := gs.portStep(cutterID, at, port, occupied, cfg); ok {
		heading, _ := common.FacingFromDelta(next.X-at.X, next.Y-at.Y)
		c.SetHeading(heading)
		speed := cfg.EffectiveSpeed(heading, sailing.SailFull, gs.wind)
		c.SetLastSpeed(speed)
		if c.AccumulateSpeed(speed) {
			c.SetPos(next)
		}
	}
}

func cutterRange(from, to common.Coordinates) float64 {
	return math.Hypot(float64(from.X-to.X), float64(from.Y-to.Y))
}

func (gs *GameState) moveCutter(occupied sailing.Occupancy, player common.Coordinates) {
	c := gs.cutter
	// A cutter can be shaken off behind land. Only take steps that close
	// the distance, preferring a direct line when the water is clear.
	best := c.GetPos()
	for f := common.FacingN; f <= common.FacingNW; f++ {
		next, ok := sailing.TryStep(c.GetPos(), f, cutterID, occupied, gs.world.IsPassableByBoat)
		if ok && cutterRange(next, player) < cutterRange(best, player) {
			best = next
		}
	}
	c.SetLastSpeed(0)
	if best != c.GetPos() {
		heading, _ := common.FacingFromDelta(best.X-c.GetPos().X, best.Y-c.GetPos().Y)
		c.SetHeading(heading)
		cfg := gs.sailingCfg
		// Fast running downwind, sluggish on a beam reach.
		cfg.HullSpeed *= 1.15
		cfg.PointOfSailBeam *= .55
		speed := cfg.EffectiveSpeed(heading, sailing.SailFull, gs.wind)
		c.SetLastSpeed(speed)
		if c.AccumulateSpeed(speed) {
			c.SetPos(best)
		}
	}
}

// Each hostile flag can send one patrol during its closure. Launch from
// a free berth with room for a reaction, using the live ship positions.
func (gs *GameState) checkPatrol(occupied sailing.Occupancy) {
	if gs.chaser() != nil || !gs.player.MovedThisTick() {
		return
	}
	at := gs.player.GetPos()
	p := gs.petitionPort()
	if p == nil {
		gs.buoyWarning = ""
		return
	}
	flag := p.GetFlag()
	// First contact is a chance to answer. The patrol can launch only
	// after the captain resumes sailing without accepting passage.
	if gs.buoyWarning != p.GetID() {
		gs.buoyWarning = p.GetID()
		gs.interrupt(Stop{Reason: stopHostile, Level: stopPause, Text: gs.buoyHint(p)})
		return
	}
	if !gs.portClosed(p) || gs.petition.Flag == flag || gs.petition.Destination == p.GetID() || gs.standing(flag).Patrolled {
		return
	}
	if gs.cutter != nil {
		return // Let the last one sail out of sight first.
	}
	best := float64(escapeRange)
	var launch common.Coordinates
	for _, d := range common.Directions {
		pos := common.AddDirection(p.GetPos(), d)
		dist := cutterRange(pos, at)
		if dist < 4 || dist >= best || !common.Inbounds(pos) || !gs.world.IsPassableByBoat(pos) || occupied.IsOccupied(pos, cutterID) {
			continue
		}
		launch, best = pos, dist
	}
	if best == escapeRange {
		return
	}
	idx := factionIndex(flag)
	gs.relations[idx].Patrolled = true
	gs.cutter = newPatrol(launch, common.Flags[idx])
	msg := fmt.Sprintf("%s from %s is after you", gs.cutter.name(), p.GetName())
	gs.interrupt(Stop{Reason: stopHostile, Text: msg + " · Sail across the wind to escape"})
	gs.record(logEntry{Event: logEvent(msg)})
}

func (gs *GameState) buoyHint(p *town.Town) string {
	if p.GetID() == gs.petition.Destination {
		return p.GetName() + " · P to deliver apology"
	}
	hint := fmt.Sprintf("%s · %s %+d · P to petition", p.GetName(), p.GetFlag(), gs.portScore(p))
	if gs.portClosed(p) && !gs.standing(p.GetFlag()).Patrolled {
		hint += " or their patrol comes after you"
	}
	return hint
}

func (gs *GameState) approachNote(port *town.Town, normal string) string {
	if gs.petition.Destination == port.GetID() {
		return "P to deliver apology within seven tiles"
	}
	if !gs.portClosed(port) {
		if gs.termsAt(port) && normal == "Press Enter to dock." {
			return "Fort count on " + gs.nextCount() + ". Press Enter to dock."
		}
		return normal
	}
	return gs.portStatus(port) + "\nP to petition within seven tiles"
}

// drawCutterSight marks a patrol with the pirates' chase mark.
// The masthead's own board names one beyond the view.
func (gs *GameState) drawCutterSight(dst *ebiten.Image) {
	c := gs.chaser()
	if c == nil || !gs.openWater(gs.player.GetPos(), c.GetPos()) {
		return
	}
	at, player := gs.world.LastShipCenter(c), gs.world.LastShipCenter(gs.player)
	area := overlayRegion().Inset(12)
	aboard := at.In(area.Inset(24))
	if !aboard {
		at, _ = gs.edgePoint(c.GetPos(), image.Pt(118, 84))
	}
	drawChase(dst, at, player, aboard)
	// A ship farther off has a lookout's board.
	if !gs.canExamine(c.GetPos()) || slices.ContainsFunc(gs.sighted.sails, func(s sail) bool { return s.id == c.GetID() }) {
		return
	}
	f := gfx.FaceMedium()
	title := c.name() + " · Chasing you"
	width := gfx.TextWidthFace(title, f) + 24
	left := max(area.Min.X, min(at.X-width/2, area.Max.X-width))
	top := at.Y - 68
	if top < area.Min.Y || aboard && at.Y > player.Y && at.Y+68 <= area.Max.Y {
		top = at.Y + 38
	}
	r := clearOf(image.Rect(left, top, left+width, top+30), gs.sailBoards())
	fillRoundedRect(dst, r, 5, colorNoticeBg)
	strokeRoundedRect(dst, r, 5, 1.5, colorDanger)
	drawTextFace(dst, title, r.Min.X+12, r.Min.Y+(r.Dy()-gfx.TextHeightFace(f))/2, f, colorDanger)
}

// asCaptain is the patrol as the battle sees it.
func (gs *GameState) asCaptain(id string) *npc.Npc {
	c := gs.cutter
	i := factionIndex(c.flag)
	return npc.NewPatrol(id, patrolCaptains[i].name, common.Flags[i], c.GetPos(), c.GetFacing(), c.GetLastSpeed(), ship.Armed(ship.Sloop), patrolHands)
}

func (gs *GameState) dropCutter() {
	gs.cutter = nil
	gs.npcs.SetPatrol(nil)
}

// tribute is the gold a patrol takes, along with everything in your hold.
func (gs *GameState) tribute() int { return (gs.hold.Gold + 1) / 2 }

// caughtByPatrol brings their captain aboard. You lose nothing until you answer.
func (gs *GameState) caughtByPatrol() {
	flag := gs.cutter.flag
	who := patrolCaptains[factionIndex(flag)]
	gs.startScene(scene{Kind: patrolScene, Battle: battleReport{
		Law: true, Captain: who.name, Flag: flag, Place: gs.placeName(gs.player.GetPos()), Share: gs.tribute(),
	}, Picks: map[string]int{"demand": gs.wording("demand", len(who.demands))}})
}

func (gs *GameState) validCaught() bool {
	s, c := gs.scene, gs.cutter
	if c == nil || c.flag != s.Battle.Flag || !s.Battle.Law || !s.Battle.valid() || s.Battle.Captain != patrolCaptains[factionIndex(c.flag)].name ||
		!s.picked("demand", len(patrolCaptains[0].demands)) || gs.fighting() {
		return false
	}
	if s.Page == 0 {
		return gs.chaser() != nil && len(s.Answers) == 0 && s.Battle.Share == gs.tribute() && common.IsPositionAdjacent(c.GetPos(), gs.player.GetPos())
	}
	return gs.chaser() == nil && slices.Equal(s.Answers, []string{"yield"}) && gs.hold.Cargo.Total() == 0
}

// resistReason is what stops you fighting your way out.
func (gs *GameState) resistReason(foe *npc.Npc) string {
	if gs.company.readyHands() < 2 {
		return "Too few of your hands are fit to fight."
	}
	if _, err := rules.New(gs.battleSetup(foe)); err != nil {
		return "There’s no clear water here to fight in."
	}
	return ""
}

// booty is what a patrol takes, in words. Empty when you have nothing.
func booty(cargo, gold int) string {
	switch {
	case cargo == 0 && gold == 0:
		return ""
	case cargo == 0:
		return fmt.Sprintf("%dg", gold)
	case gold == 0:
		return crates(cargo)
	}
	return fmt.Sprintf("%s and %dg", crates(cargo), gold)
}

func (gs *GameState) patrolPage() scenePage {
	s, r := gs.scene, gs.scene.Battle
	who := patrolCaptains[factionIndex(r.Flag)]
	p := scenePage{
		art: eveningDeck, kicker: gs.sceneMoment(r.Place), face: gs.captainFace(), speaker: who.speaker(who.demands[s.Picks["demand"]]),
	}
	if s.Page == 1 {
		p.title, p.speaker.words = "They took "+booty(r.Crates, r.Share), who.paid
		if booty(r.Crates, r.Share) == "" {
			p.title, p.speaker.words = "They let you go", who.penny
		}
		p.lines = []string{fmt.Sprintf("You have %dg left. %s ports are still closed to you, but they won’t send another patrol unless you make peace and then turn them against you again.", gs.hold.Gold, r.Flag)}
		return p
	}
	cargo := gs.hold.Cargo.Total()
	p.title = "The " + r.Flag + " patrol has caught you"
	want := "You have no cargo or gold for them to take."
	switch {
	case cargo > 0 && r.Share > 0:
		want = fmt.Sprintf("They want everything in your hold (%s) and half your gold (%dg).", gs.holdList(), r.Share)
	case cargo > 0:
		want = fmt.Sprintf("They want everything in your hold (%s).", gs.holdList())
	case r.Share > 0:
		want = fmt.Sprintf("They want half your gold (%dg).", r.Share)
	}
	p.lines = []string{
		"You’ve made an enemy of the " + nationals(r.Flag) + ", and their ports are closed to you. " + want,
		fmt.Sprintf("If you fight, they have %d trained hands and you have %d. You’ll gain %d infamy and lose %d standing with the %s, even if you win. If you lose, they take your ship.", patrolHands, gs.company.readyHands(), resistInfamy, resistStanding, nationals(r.Flag)),
	}
	yield := sceneChoice{id: "yield", label: "Give up " + booty(cargo, r.Share), note: "They let you go", do: gs.yieldToPatrol}
	if booty(cargo, r.Share) == "" {
		yield.label = "Turn out your empty pockets"
	}
	note := gs.gunReport()
	if note == "" {
		note = "Try to sink or take their ship."
	} else if gs.roundsAboard() > 0 && gs.flagship.G > 0 && gs.canSendBoarders() {
		note += " Try to sink or take their ship."
	}
	p.choices = []sceneChoice{yield, {id: "fight", label: "Fight", note: note, disabled: gs.resistReason(gs.asCaptain(cutterID)), stay: true, do: gs.fightPatrol}}
	return p
}

func nationals(flag string) string {
	if flag == "Pirate" {
		return "pirates"
	}
	return flag
}

func (gs *GameState) yieldToPatrol() {
	r := &gs.scene.Battle
	r.Crates = gs.hold.Cargo.Total()
	text := "The " + gs.cutter.name() + " caught you, but you had nothing to take"
	if took := booty(r.Crates, r.Share); took != "" {
		text = "The " + gs.cutter.name() + " caught you and took " + took
	}
	for _, g := range economy.AllGoods {
		gs.hold.Cargo.Remove(g, gs.hold.Cargo.Amount(g))
	}
	gs.hold.Cargo.Parcel = economy.Parcel{}
	gs.checkCargoPlan()
	gs.hold.Gold -= r.Share
	gs.sendHome()
	gs.record(logEntry{Event: logEvent(text), Gold: -r.Share})
	gs.paused = true
}

func (gs *GameState) fightPatrol() {
	foe := gs.asCaptain(gs.shipIDs.Next())
	gs.npcs.SetPatrol(foe)
	d := gs.newBattle(foe)
	if d == nil {
		gs.npcs.SetPatrol(nil)
		return
	}
	gs.cutter.foe = foe.GetID()
	gs.scene = scene{}
	gs.enterBattle(foe, d)
	gs.addInfamy(foe.GetFlag(), resistInfamy)
	gs.changeStanding(foe.GetFlag(), -resistStanding)
}

// settlePatrol decides what becomes of the ship. One that gets home tells its
// port what you did.
func (gs *GameState) settlePatrol(foe *npc.Npc, beaten, lost bool) {
	gs.rest.Ship = ""
	if gs.hunterFoe(foe.GetID()) {
		gs.settleHunter(foe, beaten, lost)
		return
	}
	if beaten {
		if gs.company.LastFought == foe.GetID() {
			gs.company.LastFought = ""
		}
		gs.dropCutter()
		return
	}
	c := gs.cutter
	c.SetPos(foe.GetPos())
	c.SetHeading(foe.GetFacing())
	gs.sendHome()
	if !lost { // The defeat still has to name them.
		c.foe = ""
		gs.npcs.SetPatrol(nil)
	}
	gs.knownCharge(c.home, foe.GetFlag(), resistInfamy)
}

// restorePatrolFoe brings back a ship you were fighting, or that beat you.
func (gs *GameState) restorePatrolFoe(id string) bool {
	if id == "" {
		return true
	}
	if !gs.shipIDs.Issued(id) || id == gs.player.GetID() || gs.npcs.GetByID(id) != nil {
		return false
	}
	gs.cutter.foe = id
	gs.npcs.SetPatrol(gs.asCaptain(id))
	return true
}
