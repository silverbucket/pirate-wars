package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

// A first career opens on one tested chart and a short quay. Pages and sea
// controls appear when something makes them matter. More shows all of them.
const (
	firstQuaySeed = 42 // Hailey and the captain.
	brigPrice     = 120
	quayRows      = 6
)

// firstQuayChart has cheap rum on the first quay, a letter for 8g and Hailey's
// wreck a week east, as the opening scenes say. The whole voyage takes 100 ticks.
var firstQuayChart uint64 = 566

// reveal is one part of the game the player has met.
type reveal uint8

const (
	marketReveal reveal = 1 << iota
	yardReveal
	crewReveal
	boardReveal
	contactReveal
	allReveals = 1<<iota - 1
)

// quayMemory is saved with a first career.
type quayMemory struct {
	Home   string // The port the career began beside.
	Seen   reveal
	Full   bool // The player asked for everything.
	Spoken bool // They turned down the rum.
	Warned bool // They were asked once more beside the wreck.
}

// The three pasts a first captain can choose. Each has a goal near home.
var firstPasts = [...]string{"Shipwreck survivor", "Merchant", "Naval officer"}

// firstCareer means nobody has taken command here yet. A save proves somebody
// has, unless the practice battle left it.
func (gs *GameState) firstCareer() bool {
	return !gs.settings.Begun && !gs.settings.seeded && (gs.settings.Tried || gs.latest() == nil)
}

func (gs *GameState) beginCareer() {
	if !gs.firstCareer() {
		gs.openCreator()
		return
	}
	home := gs.seed
	gs.beginGuide()
	gs.openCreator()
	gs.creator.first, gs.creator.home = true, home
	if !slices.Contains(firstPasts[:], gs.creator.profile.Background) {
		gs.creator.profile.setBackground(slices.Index(backgrounds, firstPasts[0]))
	}
}

// beginGuide starts the first quay again with the captain it came with.
func (gs *GameState) beginGuide() {
	gs.replaceVoyage(voyageOn(gs.logger, firstQuaySeed, common.WideSea, &firstQuayChart))
	gs.guided = true
	if port := gs.adjacentDockTown(); port != nil {
		gs.quay.Home = port.GetID()
	}
	ViewType = world.ViewTypeMainMap
}

func (gs *GameState) careerBegun() {
	gs.settings.Begun = true
	gs.meetCompany() // This saves the settings too.
}

func (gs *GameState) shortQuay() bool { return gs.guided && !gs.quay.Full }

func (gs *GameState) met(r reveal) bool { return !gs.shortQuay() || gs.quay.Seen&r != 0 }

// meetOnArrival adds at most one new page for each visit, the most pressing first.
func (gs *GameState) meetOnArrival() {
	if !gs.guided {
		return
	}
	c := &gs.company
	hurt := c.Profile.Health < c.Profile.maxHealth() || c.Wounded+c.Sick > 0
	for i := range c.Officers {
		p := &c.hero(i).Profile
		hurt = hurt || p.Health < p.maxHealth()
	}
	for _, next := range []struct {
		page reveal
		due  bool
	}{
		{yardReveal, gs.flagship.Repairs() > 0 || hurt},
		{marketReveal, c.Deliveries > 0},
		{crewReveal, c.readyHands() < c.fullWatch() || gs.hold.Gold >= 90},
		{boardReveal, c.Deliveries > 1},
	} {
		if next.due && gs.quay.Seen&next.page == 0 {
			gs.quay.Seen |= next.page
			return
		}
	}
}

func (gs *GameState) shortHelm() bool {
	return gs.shortQuay() && ViewType == world.ViewTypeMainMap && !gs.fighting()
}

// hiddenAtSea leaves a helm command's place empty until it matters. Its key
// still works, and nothing else on the bar moves.
func (gs *GameState) hiddenAtSea(label string) bool {
	if !gs.shortHelm() {
		return false
	}
	switch label {
	case "Hail", "Examine", "Track / stop":
		return !gs.met(contactReveal)
	case "Speed", "Fast travel", "Run course":
		return !gs.met(marketReveal)
	case "Orders":
		return true
	}
	return false
}

func (gs *GameState) toggleQuay() {
	gs.quay.Full = !gs.quay.Full
	gs.dockFocus = dockPageMenu
}

// shipmate is the officer who came with the ship and lost a crew in a wreck.
func (gs *GameState) shipmate() (*officer, int) {
	if gs.guided {
		for i := range gs.company.Officers {
			if h := gs.company.hero(i); h.Home == 0 && h.goal() == findWreck {
				return h, i
			}
		}
	}
	return nil, -1
}

// quayScreen is the first quay: a few rows, each with one thing to do.
func (gs *GameState) quayScreen() overlayScreen {
	var rows []overlayRow
	add := func(focus dockPage, icon menuIcon, name, detail, label string, open func()) {
		style := btnGhost
		if focus == dockPageMenu {
			style = btnSuccess
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 60, icon: icon, text: name, subtext: detail, shop: focus, cardAction: open,
			buttons: []overlayAction{{label: label, style: style, do: open}}})
	}
	rows = append(rows, overlayRow{kind: rowSpacer})
	if gs.courierPaid > 0 {
		rows = append(rows, overlayRow{kind: rowSection, text: fmt.Sprintf("Letter delivered   ·   +%dg   ·   You and your officers learned from it", gs.courierPaid)})
	}
	if row, ok := gs.newsRow(); ok {
		rows = append(rows, row)
	}
	receipt := len(rows)
	if gs.job.destination != "" {
		port := gs.towns.GetByID(gs.job.destination).GetName()
		if !gs.job.accepted {
			about := "No time estimate"
			if gs.letterPassage.Valid {
				about = capitalized(gs.letterPassage.span()) + " at sea"
			}
			add(dockPageMenu, letterIcon, "A letter for "+port, about+". Each crate you carry cuts the pay by 1g.", "Take it (J)", gs.takeLetter)
			row := &rows[len(rows)-1]
			row.badge = fmt.Sprintf("+%dg", gs.letterPayout(gs.job))
			if gs.company.Deliveries > 0 && len(gs.otherLetters()) > 0 {
				row.buttons = append([]overlayAction{{label: "Other (O)", style: btnInfo, do: gs.switchLetter}}, row.buttons...)
			}
		} else {
			rows = append(rows, overlayRow{kind: rowCallout, height: 60, icon: letterIcon, text: "Letter aboard for " + port, subtext: fmt.Sprintf("Worth %dg when you arrive.", gs.letterPayout(gs.job))})
		}
	}
	if gs.job.destination == "" && gs.postPoints() < pointsPerGold {
		rows = append(rows, overlayRow{kind: rowSection, text: gs.postNotice()})
	}
	if h, _ := gs.shipmate(); h != nil {
		face := portraitIcon + menuIcon(gs.face(h.Home+1))
		switch {
		case gs.canTalkWreck():
			line := "“It’s that wreck.”"
			if gs.quay.Spoken {
				line = "“I’d still like to drink to them first.”"
			}
			add(dockPageWord, face, firstName(h.Name)+" wants a word", line, "Listen (W)", gs.hearShipmate)
		case h.AmbitionDone && h.Homecoming == noHomecoming && gs.homecomingReason(h) == "":
			add(dockPageWord, face, firstName(h.Name)+" has the names", "“Where should we put them?”", "Listen (W)", gs.hearShipmate)
		}
	}
	if gs.brigInPort() && !gs.met(yardReveal) {
		add(dockPageBrig, shipIcon, "The brig Constance", fmt.Sprintf("%dg. You have %dg.", brigPrice, gs.hold.Gold), "Look her over (B)", func() { gs.openDockPage(dockPageBrig) })
	}
	if len(gs.prizes) > 0 {
		add(dockPageShips, shipIcon, "Your ships", gs.shipsSummary(), "Your ships (Y)", gs.openFirstShip)
	}
	open := func(page dockPage) func() { return func() { gs.openDockPage(page) } }
	for _, r := range []struct {
		show         bool
		page         dockPage
		icon         menuIcon
		name, detail string
		label        string
		open         func()
	}{
		{gs.mealsLeft() <= 2, dockPageMerchant, breadIcon, "Merchant", "Buy provisions. We have food for " + economy.CountMonths(gs.mealsLeft()) + ".", "Merchant (M)", gs.openProvisions},
		{gs.met(crewReveal), dockPageRecruit, hatIcon, "Crew", berthCount(gs.company.aboardHands(), gs.company.berths()), "Recruit (H)", open(dockPageRecruit)},
		{gs.met(yardReveal), dockPageShipwright, hammerIcon, "Shipyard", gs.hullLabel() + gs.yardDetail() + ".", "Shipwright (S)", open(dockPageShipwright)},
		{gs.met(marketReveal) && gs.mealsLeft() > 2, dockPageMerchant, purseIcon, "Market", "Buy cheap here and sell dear elsewhere.", "Merchant (M)", open(dockPageMerchant)},
		{gs.met(boardReveal), dockPageTavern, mugIcon, "Tavern", gs.tavernDetail("Rumours of ships, wrecks and prices."), "Tavern (T)", gs.openTavern},
	} {
		if r.show && len(rows)-receipt < quayRows-1 {
			add(r.page, r.icon, r.name, r.detail, r.label, r.open)
		}
	}
	add(dockPageSail, wheelIcon, "Set sail", gs.sailingPlan(), "Set sail (N)", gs.setSailFromQuay)

	selected := -1
	for i, row := range rows {
		if row.cardAction != nil && (selected < 0 || row.shop == gs.dockFocus) {
			selected = i
		}
	}
	rows[selected].selected = true
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "The quay", icon: anchorIcon, rows: rows}
}

// The brig lies where the career began, as something to want.
func (gs *GameState) brigInPort() bool {
	return gs.dockTown != nil && gs.dockTown.GetID() == gs.quay.Home
}

func (gs *GameState) brigScreen() overlayScreen {
	short := "You could pay for her today."
	if n := brigPrice - gs.hold.Gold; n > 0 {
		short = fmt.Sprintf("You’re %dg short.", n)
	}
	return overlayScreen{icon: shipIcon, title: "The Constance", subtitle: "A brig at her mooring", rows: []overlayRow{
		{kind: rowCallout, icon: shipIcon, text: "Two masts, and guns along both sides", subtext: "Her deck is wide enough that nobody has to step over the cargo."},
		{kind: rowCallout, icon: purseIcon, text: fmt.Sprintf("%dg", brigPrice), subtext: fmt.Sprintf("You have %dg. %s", gs.hold.Gold, short)},
		{text: "Her owner hasn’t put her up for sale yet. “Come back when you’ve made a name.”"},
		{buttons: []overlayAction{{label: "Back to the quay (Esc)", style: btnPrimary, do: func() { gs.openDockPage(dockPageMenu) }}}},
	}}
}

// sailingPlan tells the player what Set sail will do.
func (gs *GameState) sailingPlan() string {
	name := "The watch"
	if gs.company.helmsman() != nil {
		name = firstName(gs.company.helmName())
	}
	switch {
	case gs.company.helmsman() == nil:
		return "You take the wheel."
	case gs.wreckAgreed():
		return name + " steers for the wreck."
	case gs.job.accepted:
		return name + " steers for " + gs.towns.GetByID(gs.job.destination).GetName() + "."
	}
	return "Leave with no course. You take the wheel."
}

// wreckAgreed means they have answered, and lie in the port the wreck is off.
func (gs *GameState) wreckAgreed() bool {
	h, _ := gs.shipmate()
	return h != nil && gs.brigInPort() && (h.FavorDone || gs.quay.Spoken) && !h.AmbitionDone && gs.firstWreck() != nil
}

func (gs *GameState) setSailFromQuay() {
	if gs.askBeforeLeavingKit(gs.setSailFromQuay) {
		return
	}
	wreck, letter := gs.wreckAgreed(), gs.job.accepted
	if gs.company.helmsman() == nil {
		gs.closeDock()
		return
	}
	switch {
	case wreck:
		w := gs.firstWreck()
		w.known = true
		gs.clearCourse()
		gs.plotApproach(w.pos, "Wreck")
		gs.closeDock()
		if len(gs.course.Points) > 0 {
			gs.startCourse()
		}
	case letter:
		gs.closeDock()
		gs.sailWithLetter()
	default:
		gs.closeDock()
	}
}

// sailWithLetter follows the ordinary port route when somebody aboard can plot
// one. Otherwise it lays the same water as waypoints, which any helm can follow.
func (gs *GameState) sailWithLetter() {
	if !gs.job.accepted {
		return
	}
	gs.markedLead = gs.job.mark() // Another lead may have replaced it on the chart.
	gs.sailTo(gs.job.destination)
}

// sailTo heads for a port that is already marked.
func (gs *GameState) sailTo(port string) {
	gs.sailToPort(port, false)
}

func (gs *GameState) sailToPort(port string, short bool) {
	gs.clearCourse()
	gs.course.Short = short
	if !gs.canPlotPort() {
		points := bends(gs.player.GetPos(), gs.plannedRoute(port))
		if len(points) == 0 {
			gs.offerDiversion(port)
			return
		}
		if len(points) > maxWaypoints {
			gs.setNotice("No clear passage · Plot one on the chart (M)")
			return
		}
		for _, at := range points {
			gs.addWaypoint(at)
		}
	}
	gs.startCourse()
}

// bends keeps the tiles where a route changes direction, and its end.
func bends(from common.Coordinates, route []common.Coordinates) []common.Coordinates {
	var points []common.Coordinates
	for i, at := range route {
		if i == len(route)-1 || at.X-from.X != route[i+1].X-at.X || at.Y-from.Y != route[i+1].Y-at.Y {
			points = append(points, at)
		}
		from = at
	}
	return points
}

// quayKey runs the short quay's own keys.
func (gs *GameState) quayKey(name string) bool {
	if !gs.shortQuay() {
		return false
	}
	switch name {
	case "W":
		gs.hearShipmate()
	case "N":
		gs.setSailFromQuay()
	case "B":
		if !gs.brigInPort() || gs.met(yardReveal) {
			return false
		}
		gs.openDockPage(dockPageBrig)
	default:
		return false
	}
	return true
}

// firstCreatorKey picks a past, or gives back the world the title showed.
func (gs *GameState) firstCreatorKey(key string) bool {
	switch key {
	case "1", "2", "3":
		gs.creator.profile.setBackground(slices.Index(backgrounds, firstPasts[key[0]-'1']))
	case "Escape":
		gs.replaceVoyage(newVoyage(gs.logger, gs.creator.home))
		gs.refreshCareers()
		ViewType = world.ViewTypeTitle
	case "S", "C", "R", "B", "4":
	default:
		return false
	}
	return true
}

func (gs *GameState) firstCreatorScreen(name string) overlayScreen {
	c := &gs.creator
	button := gs.creatorButton
	rows := []overlayRow{
		{kind: rowCallout, icon: portraitIcon + menuIcon(c.face), text: name, subtext: fmt.Sprintf("Age 20, with a ship and %d hands.", gs.company.Hands), detail: gs.pastOf(c.face), buttons: []overlayAction{button("Name", "N", btnGhost, false)}},
		{kind: rowTableRow, cols: []tableCol{{x: 14, bold: true, text: "Your face"}}, buttons: []overlayAction{button("Switch sex", "X", btnGhost, false), button("Previous", "Left", btnGhost, false), button("Next", "Right", btnGhost, false)}},
		{kind: rowSection, text: "Your past   ·   It decides what you want first"},
	}
	for i, past := range firstPasts {
		style, label := btnGhost, "Choose"
		if past == c.profile.Background {
			style, label = btnSuccess, "Chosen"
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 60, text: past, subtext: goalFor(past).task, selected: past == c.profile.Background, buttons: []overlayAction{button(label, fmt.Sprint(i+1), style, false)}})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{button("Back", "Escape", btnGhost, false), button("Take command", "Enter", btnPrimary, c.name == "")}})
	return overlayScreen{icon: hatIcon, title: "Captain", subtitle: "Begin a career", rows: rows}
}
