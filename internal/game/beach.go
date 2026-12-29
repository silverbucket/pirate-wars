package game

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"pirate-wars/internal/beach"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// beachTavern is an old ship you ran ashore for good, and the people round her.
// You can found one in a career. It earns nothing.
type beachTavern struct {
	Site    common.Coordinates
	Founded int
	Seen    int    // the tick you last left
	Rig     string // what you sailed then
	Mourned int    // how many officers had died by then
	Village beach.Village
}

// oldShip is what you and your officer said about her.
type oldShip struct {
	Asked bool
	ID    string             `json:",omitempty"` // promised to a beach
	Beach common.Coordinates `json:",omitzero"`  // the one marked for her
}

const (
	founders      = len(beach.Founders)
	beachFromPort = 12
	askBeach      = sceneKind("old-ship")
)

// quietBeach is sand with room for a ship to run in: three tiles of open sea
// across and two deep. It is clear of ports and of anything else to find.
func (gs *GameState) quietBeach(p common.Coordinates) bool {
	if !common.Inbounds(p) || gs.world.GetPositionType(p) != common.TerrainTypeBeach {
		return false
	}
	for _, port := range gs.towns.GetTowns() {
		if closeTo(p, port.GetPos(), beachFromPort) {
			return false
		}
	}
	for _, w := range gs.wrecks {
		if closeTo(p, w.pos, 5) || w.light != nil && (closeTo(p, w.light.pos, 5) || w.light.cache != nil && closeTo(p, w.light.cache.pos, 5)) {
			return false
		}
	}
	open := func(out, across common.Coordinates) bool {
		for d := 1; d <= 2; d++ {
			for a := -1; a <= 1; a++ {
				at := common.Coordinates{X: p.X + out.X*d + across.X*a, Y: p.Y + out.Y*d + across.Y*a}
				if !common.Inbounds(at) || !gs.world.IsPassableByBoat(at) || !gs.world.InOcean(at) {
					return false
				}
			}
		}
		return true
	}
	x, y := common.Coordinates{X: 1}, common.Coordinates{Y: 1}
	return open(x, y) || open(y, x) || open(common.Coordinates{X: -1}, y) || open(common.Coordinates{Y: -1}, x)
}

// nearestQuietBeach is the closest one by sea.
func (gs *GameState) nearestQuietBeach() (common.Coordinates, bool) {
	return gs.findShore(gs.player.GetPos(), 1, common.WorldCols+common.WorldRows, gs.quietBeach)
}

// beachHere is a quiet beach alongside, while you have a ship to put on it.
func (gs *GameState) beachHere() (common.Coordinates, bool) {
	if gs.tavern != nil || len(gs.beachable()) == 0 || gs.adjacentDockTown() != nil {
		return common.Coordinates{}, false
	}
	at := gs.player.GetPos()
	if b := gs.oldShip.Beach; b != (common.Coordinates{}) && common.IsPositionAdjacent(at, b) {
		return b, true
	}
	for _, p := range gs.world.GetAdjacentCoords(at) {
		if gs.quietBeach(p) {
			return p, true
		}
	}
	return common.Coordinates{}, false
}

// beachable lists the ships in your wake, with the promised one first.
func (gs *GameState) beachable() []*prizeShip {
	var out []*prizeShip
	for _, p := range gs.prizes {
		if p.Order != withYou {
			continue
		}
		if p.ID == gs.oldShip.ID {
			out = slices.Insert(out, 0, p)
		} else {
			out = append(out, p)
		}
	}
	return out
}

// foundReason is what stops you leaving this ship here for good.
func (gs *GameState) foundReason(p *prizeShip) string {
	c := &gs.company
	switch {
	case c.readyHands()+p.Hands-founders < 1:
		return fmt.Sprintf("%d hands stay behind with her, and you need one more to sail. You have %d fit.", founders, c.readyHands()+p.Hands)
	case c.aboardHands()+p.Hands-founders > c.berths():
		return fmt.Sprintf("Your ship has berths for %d. Not all her hands would fit.", c.berths())
	case p.goods() > gs.hold.Cargo.Pack(p.Cargo).Total():
		return fmt.Sprintf("She has %d goods aboard and your hold has room for %d. Sell some first.", p.goods(), gs.hold.Cargo.Pack(p.Cargo).Total())
	}
	return ""
}

func (gs *GameState) ashoreBlock() string {
	switch {
	case gs.player.GetSail() != sailing.SailFurled || !gs.manual():
		return "Take the helm and furl sails (3)."
	case gs.chaser() != nil:
		return "Lose the patrol first."
	}
	return ""
}

func (gs *GameState) atVillage() bool {
	return gs.tavern != nil && common.IsPositionAdjacent(gs.player.GetPos(), gs.tavern.Site)
}

// goAshore answers Enter beside your tavern or a quiet beach.
func (gs *GameState) goAshore() bool {
	site, ok := gs.beachHere()
	if !ok && !gs.atVillage() {
		return false
	}
	if reason := gs.ashoreBlock(); reason != "" {
		gs.setNotice(reason)
		return true
	}
	if ok {
		gs.beginLanding(site)
	} else {
		gs.visitTavern()
	}
	return true
}

// beachCard is the panel beside the helm.
func (gs *GameState) beachCard() (title, detail, note string, ok bool) {
	if gs.atVillage() {
		note = "Enter to go ashore."
		if reason := gs.ashoreBlock(); reason != "" {
			note = reason
		}
		return gs.tavern.Village.Name(), "Your tavern", note, true
	}
	if _, here := gs.beachHere(); here {
		note = "Enter to run the " + gs.beachable()[0].Name + " ashore. Costs shown first."
		if reason := gs.ashoreBlock(); reason != "" {
			note = reason
		}
		return "Quiet beach", "Room for a ship", note, true
	}
	return "", "", "", false
}

// foundTavern puts everything the player gave up into the voyage. It runs when
// she touches the sand, so nobody can leave before it counts.
func (gs *GameState) foundTavern(p *prizeShip, site common.Coordinates, seed uint32) {
	c := &gs.company
	gs.takeGoods(p)
	gs.dropPrize(p)
	c.Hands -= founders
	gs.oldShip = oldShip{Asked: true}
	gs.tavern = &beachTavern{Site: site, Founded: gs.clock.CurrentTick(), Village: beach.Village{
		Ship: p.Name, Hull: strings.ToLower(p.Vessel.Specs().Name), Seed: seed, Met: map[beach.Who]bool{}, Faces: gs.beachFaces(),
	}}
	gs.steppedAshore()
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Ran the %s ashore for good, to be a tavern · %d hands stayed", p.Name, founders))})
}

// steppedAshore remembers how things stand, so that next time people can tell
// what changed.
func (gs *GameState) steppedAshore() {
	t := gs.tavern
	t.Seen, t.Rig, t.Mourned = gs.clock.CurrentTick(), gs.flagship.Specs().Name, len(gs.company.Memorial)
}

func (gs *GameState) monthsAway() int {
	return (gs.clock.CurrentTick() - gs.tavern.Seen) / economy.TicksPerMonth
}

// beachFacts is what people on the beach have heard.
func (gs *GameState) beachFacts() beach.Facts {
	c, t := &gs.company, gs.tavern
	f := beach.Facts{Captain: firstName(c.Captain), Wanted: gs.notoriety >= 40}
	if t == nil {
		return f
	}
	if n := len(c.Memorial); n > t.Mourned && c.Memorial[n-1].Home >= 0 {
		f.Fallen = firstName(c.Memorial[n-1].Name)
	}
	if rig := gs.flagship.Specs().Name; rig != t.Rig {
		f.Newship = strings.ToLower(rig)
	}
	return f
}

// Three faces suit each person. They get the first nobody else is wearing.
var beachLooks = map[beach.Who][3]int{
	beach.Mags:   {6, 106, 100},
	beach.Nan:    {12, 17, 112},
	beach.Tobias: {129, 139, 144},
	beach.Pip:    {143, 91, 134},
	beach.Ines:   {105, 116, 101},
}

func (gs *GameState) beachFaces() map[beach.Who]int {
	if gs.portraits == nil {
		gs.castPortraits()
	}
	used := map[int]bool{}
	for _, cell := range gs.portraits {
		used[cell] = true
	}
	out := map[beach.Who]int{}
	for _, who := range append(beach.Founders[:], beach.Ines) {
		cells := beachLooks[who]
		i := slices.IndexFunc(cells[:], func(cell int) bool { return !used[cell] })
		if i >= 0 {
			out[who] = cells[i]
		} else {
			sheet := portraits[cells[0]/25]
			out[who] = choosePortrait(gs.seed, sheet.style, sheet.ages[cells[0]%25], used, nil)
		}
		used[out[who]] = true
	}
	return out
}

func (gs *GameState) validTavern() bool {
	t, s := gs.tavern, gs.oldShip
	if s.Beach != (common.Coordinates{}) && (!common.Inbounds(s.Beach) || gs.world.GetPositionType(s.Beach) != common.TerrainTypeBeach) {
		return false
	}
	if t == nil {
		return true
	}
	now := gs.clock.CurrentTick()
	if !common.Inbounds(t.Site) || gs.world.GetPositionType(t.Site) != common.TerrainTypeBeach || t.Founded < 0 || t.Seen < t.Founded || t.Seen > now || t.Mourned < 0 || !t.Village.Valid() {
		return false
	}
	for who, cell := range t.Village.Faces {
		if _, ok := beach.People[who]; !ok || cell < 0 || cell >= officerFaces {
			return false
		}
	}
	return true
}

func (t *beachTavern) clone() *beachTavern {
	if t == nil {
		return nil
	}
	c := *t
	c.Village = *t.Village.Clone()
	return &c
}

// ---- What will become of her ----

// leftOldShip notes the ship you just moved out of.
func (gs *GameState) leftOldShip(p *prizeShip) {
	if gs.tavern == nil && !gs.oldShip.Asked {
		gs.oldShip.ID = p.ID
	}
}

// askOldShip lets an officer raise it, once a career. They wait until you're
// back at the helm with her in sight and nobody after you.
func (gs *GameState) askOldShip() {
	s := &gs.oldShip
	if s.Asked || s.ID == "" || ViewType != world.ViewTypeMainMap || gs.paused || gs.inScene() || gs.resting() || gs.months.remaining > 0 || !gs.manual() {
		return
	}
	p := gs.prizeByID(s.ID)
	if p == nil {
		s.ID = ""
		return
	}
	if !gs.alongside(p) || gs.chaser() != nil || gs.pirate != nil && gs.pirate.Target == gs.player.GetID() {
		return
	}
	s.Asked = true
	gs.startScene(scene{Kind: askBeach})
}

func (gs *GameState) validAskBeach() bool { return gs.prizeByID(gs.oldShip.ID) != nil }

func (gs *GameState) askBeachPage() scenePage {
	p := gs.prizeByID(gs.oldShip.ID)
	if p == nil {
		return scenePage{}
	}
	face := gs.captainFace()
	if h := gs.company.spokesman(); h != nil {
		face = portraitIcon + menuIcon(gs.face(h.Home+1))
	}
	price := p.salePrice()
	port := gs.adjacentDockTown()
	page := scenePage{
		art: eveningDeck, kicker: gs.sceneMoment("THE " + p.Name), title: "What about the old ship?", face: face,
		lines: []string{
			gs.rollCall("{officer} watches her from your new deck. “She brought us all this way. So what will become of her?”"),
			"You could run her up a quiet beach and make her a tavern. Some of your hands would live there, and you could visit them.",
		},
	}
	give := sceneChoice{id: "give", label: "Give her to a beach", note: fmt.Sprintf("You lose her and %d hands for good. She earns nothing.", founders), disabled: gs.followReason(p), do: gs.promiseBeach}
	sell := sceneChoice{id: "sell", label: "Send her to be sold", note: fmt.Sprintf("Meet her in port. A yard pays about %dg.", price), disabled: gs.sendReason(p), do: func() { gs.sendToPort(p) }}
	if port != nil {
		sell = sceneChoice{id: "sell", label: "Sell her here", note: fmt.Sprintf("The yard pays %dg.", price), disabled: gs.leavePrizeReason(p), do: func() { gs.partWith(p) }}
	}
	page.choices = []sceneChoice{give, sell, {id: "keep", label: "Keep her", note: "You can still give her to a beach or sell her later."}}
	return page
}

// promiseBeach marks the nearest quiet beach and brings her along.
func (gs *GameState) promiseBeach() {
	p := gs.prizeByID(gs.oldShip.ID)
	gs.keepCompany(p)
	at, ok := gs.nearestQuietBeach()
	if !ok {
		gs.setNotice("No quiet beach can be reached from here. Any with open water in front will do.")
		return
	}
	gs.oldShip.Beach = at
	me := gs.player.GetPos()
	gs.setNotice(fmt.Sprintf("Beach marked on your chart, %s. Sail there with the %s.", tileBearing(me, at), p.Name))
}

// markedBeach is still wanted while the ship you promised it is yours.
func (gs *GameState) markedBeach() (common.Coordinates, bool) {
	b := gs.oldShip.Beach
	return b, b != (common.Coordinates{}) && gs.prizeByID(gs.oldShip.ID) != nil
}

// plotBeach answers a click on either mark.
func (gs *GameState) plotBeach(at common.Coordinates, pixel *image.Point) bool {
	hit := func(p common.Coordinates) bool {
		if at == p {
			return true
		}
		return pixel != nil && pixel.Sub(gs.chartPoint(gs.chartWaterBounds(), p)).In(image.Rect(-7, -7, 8, 8))
	}
	if t := gs.tavern; t != nil && hit(t.Site) {
		gs.plotApproach(t.Site, t.Village.Name())
		return true
	}
	if b, ok := gs.markedBeach(); ok && hit(b) {
		gs.plotApproach(b, "Quiet beach")
		return true
	}
	return false
}

// drawBeachMark shows the tavern, or the beach marked for one, on the sea or
// the chart.
func (gs *GameState) drawBeachMark(dst *ebiten.Image, chart image.Rectangle) {
	at, ok := gs.markedBeach()
	label := "Quiet beach"
	if t := gs.tavern; t != nil {
		at, label, ok = t.Site, t.Village.Name(), true
	}
	if !ok {
		return
	}
	p := gs.chartPoint(chart, at)
	if chart.Empty() {
		cx, cy := gs.world.LastCamera()
		cell := float64(window.CellSize)
		p = image.Pt(int((float64(at.X)+.5)*cell-cx), int((float64(at.Y)+.5)*cell-cy))
		if !p.In(dst.Bounds().Inset(-60)) {
			return
		}
	}
	w := gfx.TextWidthFace(label, gfx.FaceSmall())/2 + 9
	x := max(dst.Bounds().Min.X+w, min(dst.Bounds().Max.X-w, p.X))
	top := p.Y - 41
	if !chart.Empty() && gs.chartPoint(chart, gs.player.GetPos()).Y < p.Y { // keep your own ship in sight
		top = p.Y + 16
	}
	fillRoundedRect(dst, image.Rect(x-w, top, x+w, top+25), 5, colorBgDeep)
	drawTextCentered(dst, label, x, top+2, gfx.FaceSmall(), colorBrassBright)
	vector.DrawFilledCircle(dst, float32(p.X), float32(p.Y), 11, colorBgDeep, true)
	vector.StrokeCircle(dst, float32(p.X), float32(p.Y), 8, 2, menuGold, true)
	if gs.tavern != nil { // a lit window
		fillRect(dst, image.Rect(p.X-3, p.Y-4, p.X+4, p.Y+5), menuGold)
	}
}
