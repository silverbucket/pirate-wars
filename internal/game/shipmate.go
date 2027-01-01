package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/world"
)

// The first story of a first career. An officer thinks the wreck off the home
// port is their old ship. Either answer opens the box. Only one finds the names.
const (
	wordScene   sceneKind = "word"
	wreckAsk    sceneKind = "wreck-ask"
	wreckOpened sceneKind = "wreck-opened"
)

// firstWreck is the one off the port where the career began.
func (gs *GameState) firstWreck() *wreck {
	for i := range gs.wrecks {
		if w := &gs.wrecks[i]; w.port == gs.quay.Home && !w.recovered {
			return w
		}
	}
	return nil
}

func (gs *GameState) canTalkWreck() bool {
	h, _ := gs.shipmate()
	return h != nil && !h.FavorDone && gs.brigInPort() && gs.firstWreck() != nil
}

func (gs *GameState) hearShipmate() {
	h, i := gs.shipmate()
	if h == nil {
		return
	}
	if gs.canTalkWreck() {
		gs.startScene(scene{Kind: wordScene})
		return
	}
	if h.AmbitionDone && h.Homecoming == noHomecoming {
		gs.openCrew()
		gs.openPerson(i)
		gs.companyPage = homecomingPage
	}
}

// toastPrice is what the rum costs here, and why it can't be bought if it can't.
func (gs *GameState) toastPrice() (cost int, blocked string) {
	if gs.hold.Cargo.Amount(economy.GoodRum) > 0 {
		return 0, ""
	}
	market := gs.dockTown.Market()
	cost = market.BuyPrice(economy.GoodRum)
	switch {
	case market.Stock(economy.GoodRum) == 0:
		return cost, "No rum for sale here"
	case gs.hold.Cargo.FreeSpace() == 0:
		return cost, "No room in the hold"
	}
	return cost, gs.purchaseReason(cost)
}

func (gs *GameState) wordPage() scenePage {
	h, _ := gs.shipmate()
	if h == nil {
		return scenePage{}
	}
	cost, blocked := gs.toastPrice()
	purse := gs.hold.Gold
	return scenePage{
		art: wheelAndSail, kicker: gs.sceneMoment("the quay, " + gs.dockTown.GetName()), title: firstName(h.Name) + " wants a word", face: gs.shipmateFace(h),
		lines: []string{
			"“There’s a wreck a week east. I think I know her. I was ashore with a fever the night she sailed, and nobody came back.”",
			"“If it’s them, I’d like to drink to them before we touch anything.”",
		},
		choices: []sceneChoice{
			{id: "toast", label: "Buy the rum", note: fmt.Sprintf("%dg → %dg", purse, purse-cost), disabled: blocked, stay: true, do: func() { gs.answerShipmate(true) }},
			{id: "gold", label: "“We need the gold.”", note: fmt.Sprintf("Keep your %dg", purse), stay: true, do: func() { gs.answerShipmate(false) }},
		},
	}
}

func (gs *GameState) answerShipmate(toast bool) {
	h, _ := gs.shipmate()
	gs.scene, gs.menuFocus = scene{}, image.Rectangle{}
	ViewType = world.ViewTypeDock
	gs.dockFocus = dockPageSail
	if !gs.job.accepted {
		gs.dockFocus = dockPageMenu // The letter is still on the quay.
	}
	if h == nil {
		return
	}
	if !toast {
		gs.quay.Spoken = true
		gs.setNotice(firstName(h.Name) + " nods, and goes to see to the sails.")
		return
	}
	cost, blocked := gs.toastPrice()
	if blocked != "" {
		gs.setNotice(blocked)
		return
	}
	if cost > 0 {
		before := gs.hold.Gold
		economy.BuyFromTown(gs.dockTown.Market(), &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, economy.GoodRum, 1)
		gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: 1, Gold: gs.hold.Gold - before})
	}
	gs.grantFavor(h)
	gs.setNotice(firstName(h.Name) + " wraps the bottle in a shirt and stows it.")
}

func (gs *GameState) shipmateFace(h *officer) menuIcon {
	return portraitIcon + menuIcon(gs.face(h.Home+1))
}

// askBeforeBox stops the player once if they are about to open the first box
// without the toast. It reports whether it asked.
func (gs *GameState) askBeforeBox(w *wreck) bool {
	h, _ := gs.shipmate()
	if h == nil || h.FavorDone || gs.quay.Warned || w != gs.firstWreck() {
		return false
	}
	gs.quay.Warned = true
	gs.startScene(scene{Kind: wreckAsk})
	return true
}

func (gs *GameState) wreckAskPage() scenePage {
	h, _ := gs.shipmate()
	w := gs.nearbyWreck()
	if h == nil || w == nil {
		return scenePage{}
	}
	port := gs.towns.GetByID(w.port).GetName()
	return scenePage{
		art: shipGraves, kicker: gs.sceneMoment(gs.placeName(w.pos)), title: "Two masts under the water", face: gs.shipmateFace(h),
		lines: []string{"“That’s her. That’s the rail I painted.”", firstName(h.Name) + " looks at the box, and then at you."},
		choices: []sceneChoice{
			{id: "open", label: "Open the box", note: fmt.Sprintf("+%dg. The names stay down there", wreckGold), stay: true, do: func() {
				gs.leaveScene()
				gs.salvage(w)
			}},
			{id: "back", label: "Leave it for now", note: "Rum is sold in " + port, stay: true, do: gs.leaveScene},
		},
	}
}

func (gs *GameState) leaveScene() {
	gs.scene, gs.menuFocus = scene{}, image.Rectangle{}
	ViewType = world.ViewTypeMainMap
	if gs.dockTown != nil {
		ViewType = world.ViewTypeDock
	}
}

func (gs *GameState) wreckOpenedPage() scenePage {
	h, _ := gs.shipmate()
	if h == nil {
		return scenePage{}
	}
	name := firstName(h.Name)
	p := scenePage{
		art: shipGraves, kicker: gs.sceneMoment(gs.placeName(gs.player.GetPos())), title: "The box, and nothing else", face: gs.shipmateFace(h),
		lines: []string{"The lid gives on the second pull.", "“We got the money. I still don’t know who was aboard.”"},
		tally: []kpiCell{{label: "IN THE BOX", value: fmt.Sprintf("+%dg", wreckGold)}, {label: "IN THE PURSE", value: fmt.Sprintf("%dg", gs.hold.Gold)}, {label: "THE NAMES", value: "Not found"}},
	}
	if h.AmbitionDone {
		p.title = "It was them"
		p.lines = []string{"The rum goes over the side first. Nobody speaks until the bottle’s empty.", "There’s a slate under the box with the watch written on it. " + name + " reads out every name."}
		p.tally[2].value = "Found"
	}
	for _, w := range gs.wrecks {
		if l := w.light; w.recovered && w.port == gs.quay.Home && l != nil && !l.visited {
			p.lines = append(p.lines, "A chart in the box marks "+l.name+". Look for it on yours.")
		}
	}
	stay := sceneChoice{id: "stay", label: "Take the wheel", note: "Sail where you like", stay: true, do: gs.leaveScene}
	if gs.job.accepted {
		port := gs.towns.GetByID(gs.job.destination).GetName()
		p.choices = []sceneChoice{
			{id: "sail", label: "Make for " + port, note: fmt.Sprintf("The letter pays %dg", gs.letterPayout(gs.job)), stay: true, do: func() {
				gs.leaveScene()
				gs.sailWithLetter()
			}},
			stay,
		}
	} else if home := gs.towns.GetByID(gs.quay.Home); home != nil {
		p.choices = []sceneChoice{
			{id: "sail", label: "Back to " + home.GetName(), note: "Where you began", stay: true, do: func() {
				gs.leaveScene()
				gs.markedLead = tavern.Rumor{TownID: home.GetID(), Text: "The port you began from."}
				gs.sailTo(home.GetID())
			}},
			stay,
		}
	}
	return p
}

// Only the pages at sea can be open in a saved voyage.
func (gs *GameState) validWreckScene() bool {
	h, _ := gs.shipmate()
	return h != nil && (gs.scene.Kind != wreckAsk || gs.nearbyWreck() != nil)
}

func neverSaved(*GameState) bool { return false }
