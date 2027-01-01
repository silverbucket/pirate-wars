package game

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const hunterScene sceneKind = "hunter"

// What each captain says when they come aboard with a warrant, in the order
// of common.Flags.
var warrantWords = [...]string{
	"",
	"“I have a warrant, signed twice. The second time was for emphasis. Strike your colours.”",
	"“I followed the stories from port to port, and every one of them was about you. Strike your colours.”",
	"“This is a warrant. It has your name on it, spelled correctly. Strike your colours, please.”",
	"“I have carried this warrant so long the ink has faded. I remember what it says. Strike your colours.”",
}

func (gs *GameState) hunterRange() int {
	if gs.hunter == nil || gs.player == nil || gs.months.remaining > 0 {
		return sailRange + 1
	}
	from, to := gs.player.GetPos(), gs.hunter.GetPos()
	if d := tilesApart(from, to); d <= sailRange && gs.openWater(from, to) {
		return d
	}
	return sailRange + 1
}

func (gs *GameState) hunterView(d int) entities.AvatarReadOnly {
	if d > hullRange {
		return world.Distant{AvatarReadOnly: gs.hunter}
	}
	return gs.hunter
}

func (gs *GameState) hunterAdvice(a, b string) string {
	h := gs.hunter
	if h.Blind > 0 {
		return "She can’t see you. Stay out of sight for another " + economy.CountDays(economy.Days(hunterBlind-h.Blind)) + "."
	}
	note := fmt.Sprintf("Steer %s or %s. She can’t sail as close to the wind. She gives up in %s.", a, b, economy.CountDays(economy.Days(hunterPatience-h.Chased)))
	if h.Hull == ship.Frigate {
		note = fmt.Sprintf("Steer %s or %s, or cross shoals. She needs deep water. She gives up in %s.", a, b, economy.CountDays(economy.Days(hunterPatience-h.Chased)))
	}
	return note
}

// drawHunterSight names a hunter in sight who isn't after you at the moment.
// The chase has its own mark.
func (gs *GameState) drawHunterSight(dst *ebiten.Image) {
	d := gs.hunterRange()
	if d > sailRange || gs.chaser() == &gs.hunter.patrolShip {
		return
	}
	h := gs.hunter
	if d > hullRange {
		at, _ := gs.farBoard(h)
		s := sail{at: at, pos: h.GetPos(), title: "A sail"}
		gs.drawSail(dst, clearOf(sailBoard(s), gs.sailBoards()), s)
		return
	}
	title := "Navy " + h.vessel()
	if d <= flagRange {
		title = h.label + " · " + h.flag + " " + h.vessel()
	}
	if h.Mode == hunterHome {
		title += " · Sailing home"
	} else {
		title += " · Searching"
	}
	f := gfx.FaceMedium()
	at := gs.world.LastShipCenter(h)
	area := overlayRegion().Inset(12)
	if !at.In(area.Inset(24)) {
		at, _ = gs.edgePoint(h.GetPos(), image.Pt(118, 84))
	}
	width := gfx.TextWidthFace(title, f) + 50
	left := max(area.Min.X, min(at.X-width/2, area.Max.X-width))
	top := at.Y - 68
	if top < area.Min.Y {
		top = at.Y + 38
	}
	r := clearOf(image.Rect(left, top, left+width, top+30), gs.sailBoards())
	fillRoundedRect(dst, r, 5, colorNoticeBg)
	strokeRoundedRect(dst, r, 5, 1.5, colorHeadingNeedle)
	drawChain(dst, float32(r.Min.X+20), float32(r.Min.Y+15), colorHeadingNeedle)
	drawTextFace(dst, title, r.Min.X+38, r.Min.Y+(r.Dy()-gfx.TextHeightFace(f))/2, f, colorText)
}

// drawChain is a hunter's pennant, three links.
func drawChain(dst *ebiten.Image, x, y float32, ink color.Color) {
	for _, dx := range []float32{-8, 0, 8} {
		vector.StrokeCircle(dst, x+dx, y, 5, 1.8, ink, true)
	}
}

func (gs *GameState) hunterCaptain(id string) *npc.Npc {
	h := gs.hunter
	i := factionIndex(h.flag)
	return npc.NewPatrol(id, patrolCaptains[i].name, common.Flags[i], h.GetPos(), h.GetFacing(), h.GetLastSpeed(), ship.Armed(h.Hull), h.hands())
}

func (gs *GameState) hunterFoe(id string) bool {
	return gs.hunter != nil && id != "" && gs.hunter.foe == id
}

func (gs *GameState) caughtByHunter() {
	h := gs.hunter
	gs.startScene(scene{Kind: hunterScene, Battle: battleReport{
		Law: true, Captain: patrolCaptains[factionIndex(h.flag)].name, Flag: h.flag, Place: gs.placeName(gs.player.GetPos()),
	}})
}

func (gs *GameState) validHunterScene() bool {
	r, h := gs.scene.Battle, gs.hunter
	return h != nil && h.Mode == hunterChase && h.foe == "" && r.Law && r.valid() && r.Flag == h.flag && r.Captain == patrolCaptains[factionIndex(h.flag)].name &&
		len(gs.scene.Answers) == 0 && !gs.fighting() && common.IsPositionAdjacent(h.GetPos(), gs.player.GetPos())
}

func (gs *GameState) hunterPage() scenePage {
	r, h := gs.scene.Battle, gs.hunter
	i := factionIndex(r.Flag)
	p := scenePage{
		art: eveningDeck, kicker: gs.sceneMoment(r.Place), face: gs.captainFace(), speaker: patrolCaptains[i].speaker(warrantWords[i]),
		title: "The " + h.label + " has caught you",
	}
	cost := "The court takes your ship and everything aboard her, and you serve a year in prison."
	if gs.banked >= 40 {
		cost = fmt.Sprintf("The court takes your ship and everything aboard her. You serve a year in prison, or pay %dg from your savings and serve three months.", max(40, gs.banked/4))
	}
	p.lines = []string{
		fmt.Sprintf("She’s %s, sent to arrest you for your crimes against %s ships. %s When you’re released, every %s case against you is closed.", h.described(), h.flag, cost, h.flag),
		fmt.Sprintf("If you fight, she has %d guns and %d trained hands. You have %d guns and %d hands. You gain %d infamy and lose %d standing with the %s, even if you win.", h.Hull.Specs().Guns, h.hands(), rules.ShipView{Hull: battleHulls[gs.flagship.Hull], G: float64(gs.flagship.G)}.WorkingGuns()*2, gs.company.readyHands(), resistInfamy, resistStanding, people(h.flag)),
	}
	note := gs.gunReport()
	if note == "" {
		note = "Try to sink or take her, or get away."
	}
	p.choices = []sceneChoice{
		{id: "yield", label: "Surrender the ship", note: "You go before the " + r.Flag + " court", stay: true, do: gs.yieldToHunter},
		{id: "fight", label: "Fight", note: note, disabled: gs.resistReason(gs.hunterCaptain(hunterID)), stay: true, do: gs.fightHunter},
	}
	return p
}

func (gs *GameState) yieldToHunter() {
	h := gs.hunter
	r := gs.scene.Battle
	h.foe = gs.shipIDs.Next()
	gs.npcs.SetPatrol(gs.hunterCaptain(h.foe))
	r.Rival, r.Loss, r.Yielded = h.foe, string(rules.Struck), true
	h.Mode = hunterHome
	gs.record(logEntry{Event: logEvent("Surrendered to " + r.Captain + " of the " + h.label + " " + r.Place)})
	gs.startScene(gs.defeatScene(r))
}

func (gs *GameState) fightHunter() {
	foe := gs.hunterCaptain(gs.shipIDs.Next())
	gs.npcs.SetPatrol(foe)
	gs.hunter.foe = foe.GetID()
	d := gs.newBattle(foe)
	if d == nil {
		gs.hunter.foe = ""
		gs.npcs.SetPatrol(nil)
		return
	}
	gs.scene = scene{}
	gs.enterBattle(foe, d)
	gs.addInfamy(foe.GetFlag(), resistInfamy)
	gs.changeStanding(foe.GetFlag(), -resistStanding)
}

// settleHunter decides what becomes of her. One who gets away from you tells
// her own port that you fired on the warrant.
func (gs *GameState) settleHunter(foe *npc.Npc, beaten, lost bool) {
	h := gs.hunter
	gs.hunt.Next = gs.clock.CurrentTick() + hunterRest
	if beaten {
		if gs.company.LastFought == foe.GetID() {
			gs.company.LastFought = ""
		}
		gs.hunter = nil
		gs.npcs.SetPatrol(nil)
		gs.dropHunterNews()
		return
	}
	h.SetPos(foe.GetPos())
	h.SetHeading(foe.GetFacing())
	h.Mode, h.Out, h.Blind = hunterHome, 0, 0
	if !lost {
		h.foe = ""
		gs.npcs.SetPatrol(nil)
	}
	gs.knownCharge(h.Post, h.flag, resistInfamy)
}

// leaveHunter lets her go once you've lost your ship, whoever took it.
func (gs *GameState) leaveHunter() {
	if h := gs.hunter; h != nil && (h.foe != "" || h.Mode == hunterChase) {
		gs.hunter = nil
		gs.npcs.SetPatrol(nil)
		gs.dropHunterNews()
		gs.hunt.Next = gs.clock.CurrentTick() + hunterRest
	}
}

// wantedRow warns a captain ashore before any hunter is in sight.
func (gs *GameState) wantedRow() (overlayRow, bool) {
	var flags []string
	worst := 0
	for i, f := range common.Flags {
		if gs.wantedBy(i) {
			flags = append(flags, f.Name)
			worst = max(worst, gs.relations[i].Infamy)
		}
	}
	if len(flags) == 0 {
		return overlayRow{}, false
	}
	hull := "a brig"
	if worst >= frigateCharges {
		hull = "a brig or a frigate"
	}
	return overlayRow{kind: rowCallout, icon: flagIcon,
		text:    "Wanted by the " + strings.Join(flags, " and ") + " navy",
		subtext: "Once their ports hear where you are, they’ll send " + hull + " to arrest you. Harbours also note the course you set as you leave.",
		detail:  "Make peace at the buoy of a port that has shut you out. A year without a new crime takes 10 off your infamy.",
	}, true
}
