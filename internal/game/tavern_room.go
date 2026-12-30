package game

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The tavern is a room. Everyone with something to say has their own seat, and
// you talk to one at a time. Nobody sits here without an offer or news. Seats and
// commands are buttons, so keys, focus and tests see them too.
var (
	tavernBoard = image.Rect(44, 462, 1236, 706)
	tavernOffer = image.Rect(960, 536, 1210, 582)
	tavernBack  = image.Rect(960, 638, 1210, 676)
)

const (
	tavernWide  = 230
	tavernFace  = 210
	tavernText  = 850
	tavernFirst = 45
	tavernStep  = 240
)

type tavernSeat int

const (
	barkeepSeat tavernSeat = iota
	sailorSeat
	traderSeat // Or the harbour watch, who knows more.
	teacherSeat
	fisherSeat
	strangerSeat
	tavernSeats
)

// tavernRoom lasts for one visit. Nothing in it is saved.
type tavernRoom struct {
	talk  tavernSeat
	heard [tavernSeats]bool
	gave  bool // The fisher stays to see you off with the spyglass.
}

type tavernGuest struct {
	seat  tavernSeat
	icon  menuIcon
	name  string
	hook  string // What they have for you, under their name.
	intro string
	says  string
	means []string // The same thing in plain words.
	offer overlayAction
}

// Officer portraits that suit each seat, counted 25 to a sheet. docs/CAST.md
// describes the people.
var tavernFaces = [tavernSeats][]int{
	barkeepSeat:  {44, 2, 58, 106, 53, 6},
	sailorSeat:   {126, 34, 149, 12, 42},
	traderSeat:   {135, 48, 77, 27, 9, 13},
	fisherSeat:   {141, 22, 64, 73, 117},
	strangerSeat: {87, 89, 118, 144},
}

// The harbour watch takes the trader's seat.
var watchFaces = []int{140, 29, 66, 23}

var teacherFaces = map[string][]int{
	"Old Marguerite":   {61, 15, 70},
	"Blind Tobias":     {133, 148, 96},
	"Widow Achterberg": {67, 109, 120},
	"Gaffer Pell":      {84, 92, 38},
}

func (gs *GameState) atTavern() bool {
	return ViewType == world.ViewTypeDock && gs.dockPage == dockPageTavern && gs.dockTown != nil
}

func (gs *GameState) dockTavernScreen() overlayScreen {
	return overlayScreen{title: "Tavern — " + gs.dockTown.GetName()}
}

func (gs *GameState) tavernGuests() []tavernGuest {
	out := []tavernGuest{gs.barkeep()}
	if w := gs.localWreck(); w != nil {
		out = append(out, gs.oldSailor(w))
	}
	out = append(out, gs.tavernSpecials()...)
	if !gs.company.hasGlass() || gs.room.gave {
		out = append(out, gs.fisher())
	}
	if gs.contrabandOpen {
		out = append(out, gs.stranger())
	}
	return out
}

func (gs *GameState) barkeep() tavernGuest {
	rumor := gs.tavernRumor
	g := tavernGuest{
		seat: barkeepSeat, icon: mugIcon, name: "Barkeep", hook: "Has news for you", intro: "The barkeep leans in", says: rumor.Text,
		offer: overlayAction{label: barLabelFor(dockKeyMap(), "Mark on chart"), style: btnSuccess, do: gs.markRumor},
	}
	port := gs.towns.GetByID(rumor.TownID)
	if rumor.TownID == "" || port == nil {
		if g.says == "" {
			g.says = "Haven’t heard anything worth passing on today."
		}
		g.hook, g.means = "Has no news today", []string{"The barkeep has no news for you today. Try another port."}
		g.offer.disabled, g.offer.disabledReason = true, "The barkeep hasn’t named a port to mark."
		return g
	}
	if rumor.Deal != "" {
		// Prices come from the last ship to bring word, so say how old they are.
		seen := strings.ToLower(gs.newsSpan(npc.Report{Tick: rumor.HeardAt}))
		g.means = []string{rumor.Deal, "Seen " + seen + ". " + rumor.Detail}
	} else {
		g.means = []string{"The barkeep knows of no profit in it for you. That cargo may lower its price at " + port.GetName() + "."}
	}
	course := port.GetName() + " is " + tilesAway(gs.player.GetPos(), port.GetPos()) + ". "
	switch {
	case rumor == gs.markedLead:
		g.hook = "Marked on your chart"
		g.offer.disabled, g.offer.disabledReason = true, "Already marked on your chart."
		course += "It’s marked. Press M at sea to see it."
	case gs.markedPort() != nil:
		course += "Marking it replaces your current chart mark."
	default:
		course += "Mark it to see its direction at sea."
	}
	g.means = append(g.means, course)
	return g
}

func (gs *GameState) oldSailor(w *wreck) tavernGuest {
	g := tavernGuest{
		seat: sailorSeat, icon: anchorIcon, name: "Old sailor", hook: "Knows of a wreck", intro: "An old sailor waves you over",
		says: "Everybody got off her, captain. Nobody went back for the strongbox.",
		means: []string{
			"There’s a wreck " + tilesAway(gs.player.GetPos(), w.pos) + " of here. Its strongbox holds " + strconv.Itoa(wreckGold) + "g.",
			"Pull alongside, furl your sails (3) and press Enter to take it.",
		},
		offer: overlayAction{label: "Plot wreck (W)", style: btnPrimary, do: gs.plotWreck},
	}
	if points := gs.course.Points; len(points) > 0 && common.IsPositionAdjacent(points[len(points)-1], w.pos) {
		g.hook = "Your course is set"
		g.means = append(g.means, "Your course is plotted. Leave port and press N to sail it.")
		g.offer.disabled, g.offer.disabledReason = true, "Your course to the wreck is already plotted."
	}
	return g
}

func (gs *GameState) fisher() tavernGuest {
	g := tavernGuest{
		seat: fisherSeat, icon: spyglassIcon, name: "Fisher", hook: "Has a free spyglass", intro: "A fisher sets a brass spyglass on the table",
		says: "Came up in my nets. It’s no use to me, but you could see a sail with it.",
		means: []string{
			"The spyglass is free.",
			"Examine ships (X) up to 10 tiles away, not 8, and see their cargo and crew. On a hunt, you spot ships a tile farther.",
		},
		offer: overlayAction{label: "Take it (I)", style: btnInfo, do: gs.recoverGlass},
	}
	if gs.company.hasGlass() {
		g.icon, g.hook, g.intro = 0, "Gave you the spyglass", "The fisher drains their cup"
		g.says = "Keep it dry, captain. Fair winds."
		g.means[0] = "The spyglass is aboard your ship."
		g.offer.disabled, g.offer.disabledReason = true, "The spyglass is already aboard."
	}
	return g
}

func (gs *GameState) stranger() tavernGuest {
	good := gs.dockTown.Industry().Demand
	lot := fmt.Sprintf("%d %s", contrabandLot, strings.ToLower(good.Label()))
	g := tavernGuest{
		seat: strangerSeat, icon: rumIcon + menuIcon(good), name: "Stranger", hook: "Wants " + lot, intro: "A stranger lowers their voice",
		says:  "I’ll take those crates off you tonight. Nobody writes it down.",
		offer: overlayAction{label: "Smuggle (R)", style: btnPrimary, do: gs.smuggle},
	}
	legal := gs.lotValue(*gs.dockTown.Market(), good)
	net, _ := gs.debt.split(legal + contrabandPremium)
	g.offer.label = fmt.Sprintf("Smuggle · %dg (R)", net)
	g.means = []string{fmt.Sprintf("They pay %dg for %s, this visit only. The merchant would pay %dg.", legal+contrabandPremium, lot, legal)}
	if cut := legal + contrabandPremium - net; cut > 0 {
		g.means = append(g.means, fmt.Sprintf("%dg of that goes to your rescue debt.", cut))
	}
	if gs.pilotLanding() {
		g.means[0] = fmt.Sprintf("Kit pays %dg for %s today. The merchant would pay %dg.", legal+contrabandPremium, lot, legal)
		return gs.pilotBuyer(g)
	}
	odds := fmt.Sprintf("Your chance of slipping past customs is %d%%. Infamy and a full hold make it harder, and a false floor makes it easier.", gs.slipChance())
	if gs.pastCustoms {
		g.means = append(g.means, "You’re already past customs on this visit, so nobody will stop you.")
		return g
	}
	keep := "the " + strings.ToLower(good.Label())
	if gs.hold.Cargo.TotalStolen() > 0 {
		keep += " and every stolen crate aboard,"
	}
	g.means = append(g.means, odds, fmt.Sprintf("If they catch you, they keep %s and you pay a fine or a bribe.", keep))
	return g
}

// tavernTalk is whoever you're talking to. When they leave, the barkeep steps in.
func (gs *GameState) tavernTalk() tavernGuest {
	guests := gs.tavernGuests()
	for _, g := range guests {
		if g.seat == gs.room.talk {
			return g
		}
	}
	return guests[0]
}

func (gs *GameState) talkTo(seat tavernSeat) {
	gs.room.talk = seat
	gs.room.heard[seat] = true
}

func (gs *GameState) tavernKey(name string) bool {
	guests := gs.tavernGuests()
	now := gs.tavernTalk().seat
	for i, g := range guests {
		if name == strconv.Itoa(i+1) {
			gs.talkTo(g.seat)
			return true
		}
		if g.seat == now && (name == "Left" || name == "Right") {
			step := 1
			if name == "Left" {
				step = len(guests) - 1
			}
			gs.talkTo(guests[(i+step)%len(guests)].seat)
			return true
		}
		if strings.HasSuffix(g.offer.label, "("+name+")") {
			gs.talkTo(g.seat)
			if g.offer.disabled {
				gs.setNotice(g.offer.disabledReason)
			} else {
				g.offer.do()
			}
			return true
		}
	}
	return false
}

// tavernChair is the i-th place in the room. Whoever is in when you arrive
// stays until you leave, so nobody moves during a visit.
func tavernChair(i int) image.Rectangle {
	x := tavernFirst + i*tavernStep
	return image.Rect(x, tavernBoard.Min.Y-14-tavernFace, x+tavernWide, tavernBoard.Min.Y-14)
}

func (gs *GameState) tavernButtons() []button {
	var out []button
	for i, g := range gs.tavernGuests() {
		out = append(out, button{label: fmt.Sprintf("%s (%d)", g.name, i+1), rect: tavernChair(i), enabled: true, action: func() { gs.talkTo(g.seat) }})
	}
	add := func(a overlayAction, r image.Rectangle) {
		out = append(out, button{label: a.label, rect: r, enabled: !a.disabled, disabledReason: a.disabledReason, style: a.style, action: a.do})
	}
	add(gs.tavernTalk().offer, tavernOffer)
	add(overlayAction{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}, tavernBack)
	return out
}

// tavernCast keeps the same people in a port, and never seats two alike or
// somebody who looks like one of your officers.
func (gs *GameState) tavernCast() (cast [tavernSeats]int) {
	if gs.portraits == nil {
		gs.castPortraits()
	}
	used := map[int]bool{}
	for _, cell := range gs.portraits {
		used[cell] = true
	}
	deal := func(seat tavernSeat, faces []int, start int) {
		cast[seat] = faces[start]
		for i := range faces {
			if cell := faces[(start+i)%len(faces)]; !used[cell] {
				cast[seat] = cell
				break
			}
		}
		used[cast[seat]] = true
	}
	// A teacher has a name, so they choose first.
	s := gs.localSpecial()
	if s.Kind == oldHand {
		deal(teacherSeat, teacherFaces[s.Teacher], 0)
	}
	for seat, faces := range tavernFaces {
		if tavernSeat(seat) == traderSeat && s.Kind == openEar {
			faces = watchFaces
		}
		if len(faces) == 0 {
			continue
		}
		if tavernSeat(seat) == strangerSeat && gs.pilotLanding() {
			cast[seat] = gs.kitFace()
			continue
		}
		h := fnv.New64a()
		fmt.Fprint(h, gs.seed, gs.dockTown.GetID(), seat)
		deal(tavernSeat(seat), faces, int(h.Sum64()%uint64(len(faces))))
	}
	return cast
}

func tavernCutout(cell int) *ebiten.Image {
	sheet := cutSheet(portraits[cell/25].file)
	w := sheet.Bounds().Dx() / 5
	return sheet.SubImage(image.Rect(0, 0, w, w).Add(image.Pt(cell%5*w, cell%25/5*w))).(*ebiten.Image)
}

type tavernLine struct {
	text string
	y    int
	face text.Face
	ink  color.Color
}

// tavernLines places a conversation on the board, for drawing and for tests.
func tavernLines(g tavernGuest) (out []tavernLine, bottom int) {
	y := tavernBoard.Min.Y + 20
	add := func(s string, face text.Face, ink color.Color, height int) {
		for _, line := range wrapTextPixels(s, tavernText, face) {
			out = append(out, tavernLine{line, y, face, ink})
			y += height
		}
	}
	add(g.intro, menuLabel, menuGold, 36)
	add("“"+g.says+"”", gfx.FaceStory(), colorText, 27)
	y += 12
	for _, line := range g.means {
		add(line, gfx.FaceTitle(), colorHeading, 25)
	}
	return out, y
}

func (gs *GameState) drawTavern(dst *ebiten.Image) {
	gs.drawBackdrop(dst)
	for i := range 38 {
		fillRect(dst, image.Rect(0, i*4, dst.Bounds().Max.X, i*4+4), nrgba(4, 13, 16, uint8(190-i*5)))
	}
	for y := 260; y < dst.Bounds().Max.Y; y += 4 {
		fillRect(dst, image.Rect(0, y, dst.Bounds().Max.X, y+4), nrgba(4, 13, 16, uint8(min(200, (y-260)/2))))
	}
	// Notices take the top row, so the port name sits below them.
	drawTextFace(dst, gs.dockTavernScreen().title, 40, 54, menuHeading, menuGold)
	rations := fmt.Sprintf("%d rations", gs.rations())
	if gs.rations() == 1 {
		rations = "1 ration"
	}
	drawTextRight(dst, gs.dateLine(), 1240, 18, gfx.FaceMedium(), colorText)
	drawTextRight(dst, fmt.Sprintf("%s   ·   %d/%d hold   ·   %s", gs.goldLine(), gs.hold.Cargo.Used(), gs.hold.Cargo.Capacity(), rations), 1240, 38, gfx.FaceHeading(), menuGold)

	talk := gs.tavernTalk()
	guests, cast, speaker := gs.tavernGuests(), gs.tavernCast(), 0
	if len(guests) > 1 {
		drawTextFace(dst, "Press ← or → to turn to someone else, or click them.", 42, 102, gfx.FaceMedium(), colorText)
	}
	for i, g := range guests {
		lit := i < len(gs.buttons) && (gs.buttons[i].hovered || gs.buttons[i].rect == gs.menuFocus)
		if g.seat == talk.seat {
			speaker = i
		}
		gs.drawGuest(dst, g, i, cast[g.seat], g.seat == talk.seat, lit)
	}
	drawBoard(dst, tavernBoard.Inset(-14))
	// The board points at whoever is speaking.
	x := float32(tavernChair(speaker).Min.X + tavernWide/2)
	y := float32(tavernBoard.Min.Y - 12)
	var tail vector.Path
	tail.MoveTo(x-16, y)
	tail.LineTo(x, y-15)
	tail.LineTo(x+16, y)
	tail.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(menuGold)
	vector.FillPath(dst, &tail, nil, op)

	lines, _ := tavernLines(talk)
	for _, l := range lines {
		drawTextFace(dst, l.text, tavernBoard.Min.X+32, l.y, l.face, l.ink)
	}
	for i, b := range gs.buttons {
		if i >= len(guests) {
			gs.drawMenuButton(dst, b)
			if b.rect == gs.menuFocus {
				strokeRect(dst, b.rect.Inset(-1), colorHeadingNeedle)
				strokeRect(dst, b.rect, colorHeadingNeedle)
			}
		}
	}
}

func (gs *GameState) drawGuest(dst *ebiten.Image, g tavernGuest, place, face int, talking, lit bool) {
	r := tavernChair(place)
	img := tavernCutout(face)
	shade, lift := float32(.58), 0.
	edge := color.Color(colorBrassDim)
	if lit {
		shade, edge = .82, colorBrassBright
	}
	if talking {
		shade, lift, edge = 1, 8, menuGold
		if !gs.settings.ReducedMotion {
			lift += 2 * math.Sin(float64(ebiten.Tick())/24)
		}
	}
	// Leave the bottom of the portrait behind the board, whatever the lift.
	scale := float64(tavernFace+24) / float64(img.Bounds().Dx())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(r.Min.X+2), float64(r.Min.Y+4)-lift)
	op.ColorScale.Scale(shade, shade, shade, 1)
	dst.DrawImage(img, op)

	plate := image.Rect(r.Min.X, r.Max.Y-56, r.Max.X, r.Max.Y-4)
	fillRoundedRect(dst, plate, 6, nrgba(6, 24, 29, 240))
	strokeRoundedRect(dst, plate, 6, 1.6, edge)
	if r == gs.menuFocus {
		strokeRoundedRect(dst, plate.Inset(-3), 8, 2.4, colorHeadingNeedle)
	}
	x := plate.Min.X + 12
	if g.icon != 0 {
		g.icon.draw(dst, x-4, plate.Min.Y+7, 38)
		x += 40
	}
	drawTextFace(dst, g.name, x, plate.Min.Y+6, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, g.hook, x, plate.Min.Y+29, gfx.FaceMedium(), colorText)
	drawMenuKey(dst, strconv.Itoa(place+1), plate.Max.X-30, plate.Min.Y+26, true)
	if !gs.room.heard[g.seat] && !talking {
		at := image.Pt(r.Max.X-32, r.Min.Y+30)
		vector.DrawFilledCircle(dst, float32(at.X), float32(at.Y), 17, menuInk, true)
		vector.DrawFilledCircle(dst, float32(at.X), float32(at.Y), 14, menuGold, true)
		drawTextCentered(dst, "!", at.X, at.Y-gfx.TextHeightFace(menuLabel)/2, menuLabel, menuInk)
	}
}
