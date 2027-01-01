package game

import (
	"fmt"
	"hash/fnv"
	"image"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	customsScene sceneKind = "customs"

	smugglingFine     = 8
	smugglingBribe    = 16
	smugglingInfamy   = 10
	smugglingStanding = 8
	smugglerRests     = 3 * economy.TicksPerMonth
)

// official is somebody who speaks for a nation. They turn up in person every
// time.
type official struct {
	name, role         string
	sheet              string
	tile               int
	demands            [3]string
	paid, penny, bribe string // Said after a fine, after finding an empty purse and after a bribe.
}

func (o official) speaker(words string) *sceneSpeaker {
	return &sceneSpeaker{sheet: o.sheet, tile: o.tile, name: o.name, role: o.role, words: words}
}

// collectors work at the customs houses, in the order of common.Flags. Pirate
// ports don't have one.
var collectors = [...]official{
	{},
	{
		name: "Anatole de Brissac", role: "Collector of the King’s customs, French", sheet: "customs.jpg", tile: 1,
		demands: [3]string{
			"“You will forgive me if I don’t come closer. I can smell you perfectly well from here. The fine, if you please.”",
			"“I left a warm supper for this. A duck. You will pay the King, and in your heart you will also apologise to the duck.”",
			"“Do not speak. You’ll only say something, and then I shall have to have heard it. Simply pay.”",
		},
		paid:  "“Voilà. It is only money. One day you may own something that matters, and I shall come for that too.”",
		penny: "“Empty? How dreadful. I have never seen the inside of a poor person’s purse. Take it away.”",
		bribe: "“A gift? For me? I am touched. I was never here, and I have never smelled you before in my life.”",
	},
	{
		name: "Sir Horatio Pym", role: "Collector of His Majesty’s customs, English", sheet: "customs.jpg", tile: 2,
		demands: [3]string{
			"“Do you know who I am? No? Then the evening is about to improve for one of us. Pay the fine.”",
			"“I have walked here. In the wet. Past fish. You will find that is reflected in the fine.”",
			"“Stand up straight when you’re being robbed by the Crown. It’s a privilege. People write home about it.”",
		},
		paid:  "“There. That didn’t hurt me at all. You’ll want a receipt, and you shan’t have one.”",
		penny: "“Not a farthing? Good heavens. I shall have to tell them I didn’t find you. I won’t be seen to have found this.”",
		bribe: "“I say, somebody has dropped a purse. How careless. I saw nothing, and I saw it very clearly.”",
	},
	{
		name: "Cornelis van Dolder", role: "Collector of the Republic’s tolls, Dutch", sheet: "customs.jpg", tile: 3,
		demands: [3]string{
			"“I weigh everything. I have weighed your ship with my eye. I have weighed your character. The character was quicker.”",
			"“I have it here in the book. I have you here in the book. You take up a line and a half. Now pay for the ink.”",
			"“There is a right way, a wrong way, and a fee. You have already used up two of them.”",
		},
		paid:  "“Correct to the grain. You see? You can be useful. Good day.”",
		penny: "“The scale does not move. In thirty years the scale has always moved. I need to sit down.”",
		bribe: "“This does not go in the book. I do not like it when things do not go in the book. Go away quickly.”",
	},
	{
		name: "Doña Inés de Villalobos", role: "Collector of the royal fifth, Spanish", sheet: "customs.jpg", tile: 4,
		demands: [3]string{
			"“My grandfather hanged better sailors than you before breakfast. I am merely asking for money. Be grateful for the times.”",
			"“You have one chance to impress me. It is a small one, and it is round, and it is made of gold.”",
			"“I do not raise my voice. I raise fines. Shall we see which of us tires first?”",
		},
		paid:  "“Good. I had written ‘hopeless’ beside your name. I shall change it to ‘slow’.”",
		penny: "“You have nothing. You came to my port with nothing. I am not angry. I am going to remember this at dinners.”",
		bribe: "“My grandfather never took a bribe. He was also very poor. Goodnight, whoever you are.”",
	},
}

// customsPort is the one port where a nation keeps its customs house. It is the
// port with the shortest crossings to all the others, so the busiest.
func (gs *GameState) customsPort(flag string) *town.Town {
	if flag == "Pirate" {
		return nil
	}
	ports := gs.towns.GetTowns()
	var best *town.Town
	least := 0
	for i := range ports {
		if ports[i].GetFlag() != flag {
			continue
		}
		far := 0
		for j := range ports {
			if i != j {
				far += ports[i].CrossingFrom(&ports[j])
			}
		}
		if best == nil || far < least {
			best, least = &ports[i], far
		}
	}
	return best
}

func (gs *GameState) hasCustoms(p *town.Town) bool {
	if gs.jointCustoms(p.GetID()) {
		return true
	}
	best := gs.customsPort(p.GetFlag())
	return best != nil && best.GetID() == p.GetID()
}

// A smuggler needs duty to dodge. The Coral Gate pilots can arrange one
// landing elsewhere too. Both lie low for a while after a try.
func (gs *GameState) smugglerIn() bool {
	p := gs.dockTown
	if p == nil || gs.towns == nil || gs.jointCustoms(p.GetID()) || gs.hold.Cargo.Amount(p.Industry().Demand) < contrabandLot || (!gs.pilotLanding() && !gs.hasCustoms(p)) {
		return false
	}
	tried, ok := gs.offices.Smuggled[p.GetID()]
	return !ok || gs.clock.CurrentTick()-tried >= smugglerRests
}

// slipChance is your chance in a hundred of getting past customs.
func (gs *GameState) slipChance() int {
	odds := 80 - gs.notoriety/2 - max(0, gs.hold.Cargo.Total()-contrabandLot)
	if gs.flagship.Fittings.Special == ship.FalseFloor {
		odds += 15
	}
	return max(20, min(95, odds))
}

// slipPast hashes facts rather than drawing from the wind or trader streams, so
// a reload gives the same answer.
func (gs *GameState) slipPast(what string) bool {
	h := fnv.New64a()
	fmt.Fprint(h, what, gs.seed, gs.dockTown.GetID(), gs.clock.CurrentTick())
	return int(h.Sum64()%100) < gs.slipChance()
}

// caughtByCustoms brings the collector to the quay, over a sale to the merchant
// or the lot you smuggled. You lose nothing until you answer.
func (gs *GameState) caughtByCustoms(sale bool) {
	flag := gs.dockTown.GetFlag()
	who := collectors[factionIndex(flag)]
	r := battleReport{
		Law: true, Captain: who.name, Flag: flag, Place: gs.dockTown.GetName(), Share: min(smugglingFine, gs.hold.Gold),
		Sale: sale, Good: gs.dockTown.Industry().Demand,
	}
	r.Crates = gs.otherStolen(r)
	gs.startScene(scene{Kind: customsScene, Battle: r, Picks: map[string]int{"demand": gs.wording("demand", len(who.demands))}})
}

// otherStolen counts the stolen crates customs find besides a smuggled lot.
func (gs *GameState) otherStolen(r battleReport) int {
	c := gs.hold.Cargo
	if !r.Sale {
		c.Remove(r.Good, contrabandLot)
	}
	return c.TotalStolen()
}

// customsQuay is where the scene plays out. A loaded voyage waits alongside.
func (gs *GameState) customsQuay() *town.Town {
	if gs.dockTown != nil {
		return gs.dockTown
	}
	return gs.adjacentDockTown()
}

func (gs *GameState) validCustoms() bool {
	s, p := gs.scene, gs.customsQuay()
	if p == nil || !gs.hasCustoms(p) || !s.Battle.Law || !s.Battle.valid() || s.Battle.Flag != p.GetFlag() || s.Battle.Place != p.GetName() ||
		s.Battle.Captain != collectors[factionIndex(p.GetFlag())].name ||
		!s.picked("demand", len(collectors[1].demands)) || gs.fighting() {
		return false
	}
	if s.Battle.Good != p.Industry().Demand || s.Battle.Sale && s.Battle.Crates == 0 ||
		s.Page == 0 && (s.Battle.Crates != gs.otherStolen(s.Battle) || !s.Battle.Sale && gs.hold.Cargo.Amount(s.Battle.Good) < contrabandLot) ||
		s.Page == 1 && gs.hold.Cargo.TotalStolen() != 0 {
		return false
	}
	if s.Page == 0 {
		return len(s.Answers) == 0 && s.Battle.Share == min(smugglingFine, gs.hold.Gold)
	}
	return slices.Equal(s.Answers, []string{"fine"}) && s.Battle.Share <= smugglingFine || slices.Equal(s.Answers, []string{"bribe"}) && s.Battle.Share == smugglingBribe
}

func (gs *GameState) customsPage() scenePage {
	s, r := gs.scene, gs.scene.Battle
	who := collectors[factionIndex(r.Flag)]
	title, lot, them := "Customs caught you smuggling", fmt.Sprintf("%d %s", contrabandLot, strings.ToLower(r.Good.Label())), "it"
	if r.Crates > 0 {
		stolen := "stolen crate"
		if r.Crates > 1 {
			stolen, them = fmt.Sprintf("%d stolen crates", r.Crates), "them"
		}
		if r.Sale {
			title, lot = "Customs know that cargo", stolen
		} else {
			lot, them = lot+" plus "+crates(r.Crates)+" you stole", "them"
		}
	}
	p := scenePage{
		art: fortAtNight, kicker: gs.sceneMoment(r.Place), face: gs.captainFace(), speaker: who.speaker(who.demands[s.Picks["demand"]]),
	}
	if s.Page == 1 {
		if s.Answers[0] == "bribe" {
			p.title, p.speaker.words = fmt.Sprintf("You bribed them %dg", r.Share), who.bribe
			p.lines = []string{fmt.Sprintf("They kept your %s and wrote nothing down. You gained no infamy and lost no standing. You have %dg left.", lot, gs.hold.Gold)}
			return p
		}
		p.title, p.speaker.words = fmt.Sprintf("You paid %dg", r.Share), who.paid
		if r.Share == 0 {
			p.title, p.speaker.words = "They let you go", who.penny
		}
		p.lines = []string{fmt.Sprintf("They kept your %s. You gained %d infamy and lost %d standing with the %s. You have %dg left.", lot, smugglingInfamy, smugglingStanding, r.Flag, gs.hold.Gold)}
		return p
	}
	p.title = title
	fine := fmt.Sprintf("The fine is %dg. You have %dg.", r.Share, gs.hold.Gold)
	if r.Share == 0 {
		fine = "There’s a fine too, but you have no gold."
	} else if r.Share < smugglingFine {
		fine = fmt.Sprintf("The fine is %dg, and you only have %dg.", smugglingFine, r.Share)
	}
	p.lines = []string{
		fmt.Sprintf("They found your %s and they’re keeping %s. %s", lot, them, fine),
		"If you pay the fine, they report you. If you bribe them, they forget they saw you.",
	}
	pay := sceneChoice{id: "fine", label: fmt.Sprintf("Pay the %dg fine", r.Share), note: fmt.Sprintf("+%d infamy, −%d %s standing", smugglingInfamy, smugglingStanding, r.Flag), do: gs.payFine}
	if r.Share == 0 {
		pay.label = "Turn out your empty pockets"
	}
	bribe := sceneChoice{id: "bribe", label: fmt.Sprintf("Bribe them with %dg", smugglingBribe), note: "Nobody reports you", do: gs.payBribe}
	if gs.hold.Gold < smugglingBribe {
		bribe.disabled = fmt.Sprintf("You only have %dg.", gs.hold.Gold)
	}
	p.choices = []sceneChoice{pay, bribe}
	return p
}

// seizeCargo takes the smuggled lot and every stolen crate. That was their one
// look on this visit, and the stranger won't deal with somebody they're watching.
func (gs *GameState) seizeCargo(r battleReport) {
	c := &gs.hold.Cargo
	if !r.Sale {
		c.Remove(r.Good, contrabandLot)
	}
	for _, g := range economy.AllGoods {
		c.Remove(g, c.Stolen(g)) // Those go first.
	}
	if c.Parcel.Stolen {
		c.Parcel = economy.Parcel{}
	}
	gs.contrabandOpen, gs.pastCustoms = false, true
	gs.checkContrabandLot()
}

func (gs *GameState) payFine() {
	r, port := gs.scene.Battle, gs.customsQuay()
	gs.seizeCargo(r)
	gs.hold.Gold -= r.Share
	what := "Caught smuggling at "
	if r.Sale {
		what = "Caught selling stolen cargo at "
	}
	gs.record(logEntry{Event: logEvent(what + r.Place), Good: r.Good, Gold: -r.Share})
	gs.addInfamy(r.Flag, smugglingInfamy)
	gs.knownCharge(port.GetID(), r.Flag, smugglingInfamy)
	gs.decideStanding(r.Flag, -smugglingStanding, port.GetID())
}

func (gs *GameState) payBribe() {
	r := &gs.scene.Battle
	r.Share = smugglingBribe
	gs.seizeCargo(*r)
	gs.hold.Gold -= r.Share
	gs.record(logEntry{Event: logEvent("Bribed customs at " + r.Place), Good: r.Good, Gold: -r.Share})
}

// knownCharge is what a port has heard about you.
func (gs *GameState) knownCharge(port, flag string, points int) {
	if points == 0 {
		return
	}
	o := &gs.offices
	if o.Charges == nil {
		o.Charges = make(map[string][5]int)
	}
	a := o.Charges[port]
	i := factionIndex(flag)
	a[i] = min(100, a[i]+points)
	o.Charges[port] = a
	gs.hunt.filed(port, i, gs.clock.CurrentTick())
}

// sceneSpeaker is somebody facing you in a scene.
type sceneSpeaker struct {
	sheet             string
	tile              int
	portrait          menuIcon // An officer, in place of the sheet.
	name, role, words string
}

const speakerTop = 34

func (s *sceneSpeaker) draw(gs *GameState, dst *ebiten.Image, alpha float32) {
	r := image.Rect(sceneLeft-12, speakerTop, sceneRight, speakerTop+sceneFace+24)
	s.drawAt(gs, dst, r, alpha)
}

// A conversation and a warning use the same face and reading direction.
func (s *sceneSpeaker) drawAt(gs *GameState, dst *ebiten.Image, r image.Rectangle, alpha float32) {
	fillRoundedRect(dst, r, 8, nrgba(3, 11, 14, uint8(216*alpha)))
	face := r.Inset(12)
	face.Min.X = face.Max.X - face.Dy()
	fillRect(dst, face.Inset(-3), menuInk)
	switch {
	case s.sheet != "":
		drawTile(dst, s.sheet, len(common.Flags), s.tile, face)
	case s.portrait != 0:
		gs.drawPortrait(dst, int(s.portrait-portraitIcon), face.Min.X, face.Min.Y, face.Dy())
	default:
		// An ordinary hand speaks when there is no officer aboard.
		if gs.portraits == nil {
			gs.castPortraits()
		}
		used := map[int]bool{}
		for _, id := range gs.portraits {
			used[id] = true
		}
		for cell := range officerFaces {
			if !used[cell] {
				gs.drawCell(dst, cell, face.Min.X, face.Min.Y, face.Dy())
				break
			}
		}
	}
	fillRect(dst, face, nrgba(5, 19, 21, uint8(255*(1-alpha))))
	strokeRect(dst, face.Inset(-3), colorBrassDim)
	x, y := r.Min.X+24, face.Min.Y+4
	drawSceneText(dst, s.name, x, y, menuHeading, colorText, alpha)
	y += gfx.TextHeightFace(menuHeading) + 2
	drawSceneText(dst, s.role, x, y, gfx.FaceHeading(), colorTextMuted, alpha)
	y += 34
	for _, line := range wrapTextPixels(s.words, face.Min.X-24-x, gfx.FaceStory()) {
		drawSceneText(dst, line, x, y, gfx.FaceStory(), colorHeading, alpha)
		y += sceneLineHeight
	}
}
