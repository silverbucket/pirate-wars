package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Everything about the crew opens from crewPage and closes back to it.
type companyPage int

const (
	crewPage companyPage = iota
	personPage
	postPage
	captainPage
	sloopPage
	memorialPage
	supperPage
	talkPage
	homecomingPage
	partPage
	musterPage
	yearsPage
)

const (
	postHeight  = 238
	spareHeight = 72
	captainSize = 128 // Bigger than any officer.
	postTop     = captainSize + 12 + 8
	spareTop    = postTop + postHeight + 34
	spareShown  = 3
)

const (
	captainCard = len(posts)
	firstSpare  = captainCard + 1
)

type crewCard struct {
	rect   image.Rectangle
	post   assignment // Set for the five post columns, filled or not.
	hero   *officer   // Nil for a vacant post, the captain and an idle sloop.
	index  int        // Place in Officers, or -1.
	at     int        // Place in the reading order.
	ashore bool
	title  string // Role line for the cards below the posts.
	face   int
	open   func()
}

func (gs *GameState) openCrew() {
	if gs.dockTown == nil {
		gs.notice.atSea = gs.activeNotice()
	}
	gs.notice.text = ""
	ViewType = world.ViewTypeCrew
	gs.companyPage = crewPage
	gs.crewIndex = 0
	if gs.dockTown == nil { // The quay has its own letters laid out.
		gs.offers = letterOffers{}
		if port := gs.adjacentDockTown(); port != nil && !gs.job.accepted && gs.world != nil && gs.towns != nil {
			gs.previewRoutes(port.GetID())
		}
	}
	// Somebody without a post is the reason to be here.
	c := &gs.company
	if c.postsHeld() < c.postLimit() {
		for i, h := range c.Officers {
			if h.Post == "" {
				gs.selectOfficer(i)
				return
			}
		}
	}
}

// crewCardList holds the five posts, then you, then officers without a post,
// then those ashore, then the sloop. You are drawn above everybody else.
func (gs *GameState) crewCardList() []crewCard {
	c := &gs.company
	var cards []crewCard
	add := func(card crewCard, open func()) {
		n := len(cards)
		card.at = n
		card.open = func() {
			gs.crewIndex = n
			open()
		}
		cards = append(cards, card)
	}
	for _, post := range posts {
		card := crewCard{post: post, index: -1, open: func() { gs.pickOfficer(post) }}
		for i := range c.Officers {
			if c.Officers[i].Post == post {
				card.hero, card.index = c.hero(i), i
			}
		}
		if card.hero == nil {
			add(card, func() { gs.pickOfficer(post) })
			continue
		}
		card.face = gs.face(card.hero.Home + 1)
		add(card, func() { gs.openPerson(card.index) })
	}
	add(crewCard{index: -1, title: "Captain (you)   ·   Flagship · " + gs.flagshipLabel(), face: gs.face(c.Command.ID)}, func() { gs.companyPage = captainPage })
	for i := range c.Officers {
		if h := c.hero(i); h.Post == "" {
			add(crewCard{hero: h, index: i, title: "Flagship · No post", face: gs.face(h.Home + 1)}, func() { gs.openPerson(i) })
		}
	}
	for i := range c.PrizeCaptains {
		a := &c.PrizeCaptains[i]
		p := gs.prizeByID(a.ShipID)
		add(crewCard{hero: &a.Officer, index: -1, title: "Captains " + p.Name, face: gs.face(a.Officer.Home + 1)}, func() { gs.openShips(p) })
	}
	for i, a := range c.Ashore {
		title := "Waiting here for you"
		if !gs.waitsHere(a) {
			title = "Waits at " + gs.towns.GetByID(a.Port).GetName()
		}
		add(crewCard{hero: &c.Ashore[i].Officer, index: -1, ashore: true, title: title, face: gs.face(a.Officer.Home + 1)}, func() { gs.bringAboard(i) })
	}
	if c.Away.Name != "" {
		add(crewCard{hero: &c.Away, index: -1, title: "Trading sloop captain", face: gs.face(c.Away.Home + 1)}, func() { gs.companyPage = sloopPage })
	} else if gs.fleet.Port != "" {
		title := "Waiting for a captain"
		if h := gs.appointedCaptain(); h != nil {
			title = firstName(h.Name) + " is appointed"
		}
		add(crewCard{index: -1, title: title, face: -1}, func() { gs.companyPage = sloopPage })
	}
	return cards
}

func (gs *GameState) selectedCard() crewCard {
	cards := gs.crewCardList()
	gs.crewIndex = max(0, min(gs.crewIndex, len(cards)-1))
	return cards[gs.crewIndex]
}

func (gs *GameState) selectOfficer(index int) {
	for i, card := range gs.crewCardList() {
		if card.index == index {
			gs.crewIndex = i
			return
		}
	}
}

func (gs *GameState) crewBoardHeight() int {
	if len(gs.crewCardList()) == firstSpare {
		return postTop + postHeight + 6
	}
	return spareTop + spareHeight + 6
}

// Drawing and pointer input share these positions. Old voyages can have more
// officers than one row holds, so the row follows the selection.
func (gs *GameState) crewCards(bounds image.Rectangle) []crewCard {
	cards := gs.crewCardList()
	n := len(posts)
	first := firstSpare
	if gs.crewIndex >= first {
		first += (gs.crewIndex - first) / spareShown * spareShown
	}
	var shown []crewCard
	const gap = 8
	place := func(card crewCard, column, columns, y, height int) {
		w := (bounds.Dx() - gap*(columns-1)) / columns
		x := bounds.Min.X + column*(w+gap)
		card.rect = image.Rect(x, y, x+w, y+height)
		shown = append(shown, card)
	}
	for i, card := range cards[:n] {
		place(card, i, n, bounds.Min.Y+postTop, postHeight)
	}
	place(cards[captainCard], 0, 1, bounds.Min.Y, captainSize+12)
	for i, card := range cards[first:min(len(cards), first+spareShown)] {
		place(card, i, spareShown, bounds.Min.Y+spareTop, spareHeight)
	}
	return shown
}

// moveCrew keeps the arrows spatial: you on top, then the posts, then
// everybody else.
func (gs *GameState) moveCrew(key string) {
	cards, n := len(gs.crewCardList()), len(posts)
	i := gs.crewIndex
	// Left and Right read from the top, though your card comes after the posts.
	step := func(by int) int {
		at := i
		if i < n {
			at++
		} else if i == captainCard {
			at = 0
		}
		at = (at + by + cards) % cards
		if at == 0 {
			return captainCard
		} else if at <= n {
			return at - 1
		}
		return at
	}
	switch key {
	case "Left":
		i = step(-1)
	case "Right":
		i = step(1)
	case "Down":
		switch {
		case i == captainCard:
			i = 0
		case i < n && cards > firstSpare:
			i = min(firstSpare+i*spareShown/n, cards-1)
		case i >= firstSpare && i+spareShown < cards:
			i += spareShown
		case i >= firstSpare && (i-firstSpare)/spareShown < (cards-firstSpare-1)/spareShown:
			i = cards - 1
		}
	case "Up":
		switch {
		case i < n:
			i = captainCard
		case i >= firstSpare+spareShown:
			i -= spareShown
		case i >= firstSpare:
			i = min(n-1, (i-firstSpare)*n/spareShown+1)
		}
	}
	gs.crewIndex = i
	gs.notice.text = ""
}

func (c *shipCompany) trustColor(h *officer) color.Color {
	switch c.trustLabel(h) {
	case "Loyal", "Friendly":
		return colorGood
	case "Wary":
		return colorWarn
	case "Resentful", "Betrayed":
		return colorDanger
	}
	return colorTextMuted
}

func (p *character) healthWord() (string, color.Color) {
	switch {
	case p.Mortal:
		return "Dying", colorDanger
	case p.TreatBy != 0:
		return "Badly hurt", colorDanger
	case p.Health < p.maxHealth():
		return "Hurt", colorWarn
	}
	return "Fit", colorGood
}

func (o officer) want() string {
	if o.AmbitionDone {
		return ambitionResults[o.goal()] + "."
	}
	return o.Ambition
}

func moraleWord(morale int) (string, color.Color) {
	switch {
	case morale >= 80:
		return "Keen", colorGood
	case morale >= lowMorale:
		return "Steady", colorGood
	case morale > mutinyThreshold:
		return "Sullen", colorWarn
	}
	return "Close to mutiny", colorDanger
}

type bandCell struct {
	label, value, detail string
	ink                  color.Color
}

// The hands are one group. Nobody assigns them one by one.
func (gs *GameState) crewBand() []bandCell {
	c, u := &gs.company, gs.stores
	hands := bandCell{label: "FLAGSHIP BERTHS", value: fmt.Sprintf("%d of %d filled", c.aboardHands(), c.berths()), detail: fmt.Sprintf("%d fit · %d free", c.readyHands(), c.berths()-c.aboardHands()), ink: colorText}
	if hurt := c.Wounded + c.Sick; hurt > 0 {
		hands.detail = fmt.Sprintf("%d hurt, fit in %s", hurt, economy.CountMonths(c.monthsToRecover(0)))
		hands.ink = colorWarn
	}
	if penalty := c.watchPenalty(c.readyHands()); penalty > 0 {
		hands.detail = fmt.Sprintf("Too few fit. %d%% slower", penalty)
		if hurt := c.Wounded + c.Sick; hurt > 0 {
			hands.detail = fmt.Sprintf("%d%% slower for %s", penalty, economy.CountMonths(c.monthsToSail()))
		}
		hands.ink = colorDanger
	}
	word, ink := moraleWord(u.Morale)
	morale := bandCell{label: "MORALE", value: fmt.Sprintf("%s %d", word, u.Morale), detail: fmt.Sprintf("Next payday +%d", c.paydayMorale()), ink: ink}
	if u.Morale < lowMorale {
		morale.detail = "25% slower below 40"
	}
	meals := gs.mealsLeft()
	food := bandCell{label: "FOOD", value: foodDays(meals), detail: fmt.Sprintf("Feeding %s", countHands(gs.galleyHands())), ink: colorText}
	if meals == 0 {
		food.detail, food.ink = "Buy rations this month", colorDanger
	}
	date, due := gs.payday()
	pay := bandCell{label: "PAY", value: fmt.Sprintf("%dg on %s", due, careerDate(date).Short()), detail: fmt.Sprintf("You have %dg", gs.hold.Gold), ink: colorText}
	if u.Arrears > 0 {
		pay.detail = fmt.Sprintf("%dg of it is overdue", u.Arrears)
		pay.ink = colorWarn
	}
	if due > gs.hold.Gold {
		pay.detail, pay.ink = fmt.Sprintf("You’re %dg short", due-gs.hold.Gold), colorDanger
	}
	return []bandCell{hands, morale, food, pay}
}

func officerCount(n int) string {
	if n == 1 {
		return "1 officer"
	}
	return fmt.Sprintf("%d officers", n)
}

func (gs *GameState) drawCrewBoard(dst *ebiten.Image, bounds image.Rectangle, mouse image.Point) {
	cards := gs.crewCards(bounds)
	selected := gs.selectedCard()
	for _, card := range cards {
		chosen := card.at == selected.at
		var edge color.Color = colorBrassDim
		bg := nrgba(8, 4, 2, 100)
		if chosen {
			edge, bg = menuGold, nrgba(159, 90, 25, 133)
		} else if mouse.In(card.rect) {
			edge, bg = menuGold, nrgba(255, 232, 175, 16)
		}
		fillRect(dst, card.rect, bg)
		strokeRect(dst, card.rect, edge)
		if card.post != "" {
			gs.drawPost(dst, card)
		} else if card.at == captainCard {
			gs.drawCaptain(dst, card)
		} else {
			gs.drawSpare(dst, card)
		}
	}
	n := len(gs.crewCardList())
	if n == firstSpare {
		return
	}
	heading := "Also in your company"
	if hidden := n - len(cards); hidden > 0 {
		arrow := "↓"
		if gs.crewIndex >= firstSpare && (gs.crewIndex-firstSpare)/spareShown == (n-firstSpare-1)/spareShown {
			arrow = "↑"
		}
		heading += fmt.Sprintf("   ·   %d more with %s", hidden, arrow)
	}
	y := bounds.Min.Y + spareTop - 25
	drawTextFace(dst, heading, bounds.Min.X, y, gfx.FaceHeading(), menuGold)
	drawDivider(dst, bounds.Min.X+gfx.TextWidthFace(heading, gfx.FaceHeading())+10, bounds.Max.X, y+7, colorSubtleEdge)
}

// drawCaptain puts you at the head of the crew, beside the state of the ship.
func (gs *GameState) drawCaptain(dst *ebiten.Image, card crewCard) {
	r, c := card.rect, &gs.company
	face := image.Rect(r.Min.X+6, r.Min.Y+6, r.Min.X+6+captainSize, r.Min.Y+6+captainSize)
	gs.drawPortrait(dst, card.face, face.Min.X, face.Min.Y, captainSize)
	strokeRect(dst, face.Inset(-1), menuGold)
	strokeRect(dst, face.Inset(-2), menuGold)
	x, y := face.Max.X+16, r.Min.Y+4
	drawTextFace(dst, c.Captain, x, y, menuLabel, menuGold)
	role := x + gfx.TextWidthFace(c.Captain, menuLabel) + 14
	drawTextFace(dst, card.title, role, y+7, gfx.FaceTitle(), colorText)
	word, ink := c.Profile.healthWord()
	if word == "Fit" {
		word, ink = gs.fameStatus(), colorText
	}
	drawTextFace(dst, truncateText(word, r.Max.X-x-10, gfx.FaceMedium()), x, y+34, gfx.FaceMedium(), ink)
	y += 58
	drawDivider(dst, x, r.Max.X-10, y, colorBrassDim)
	cells := gs.crewBand()
	w := (r.Max.X - x) / len(cells)
	for i, cell := range cells {
		x := x + i*w
		drawTextFace(dst, cell.label, x, y+6, gfx.FaceMedium(), menuGold)
		drawTextFace(dst, truncateText(cell.value, w-8, gfx.FaceTitle()), x, y+25, gfx.FaceTitle(), cell.ink)
		drawTextFace(dst, truncateText(cell.detail, w-8, gfx.FaceMedium()), x, y+51, gfx.FaceMedium(), colorText)
	}
}

func (gs *GameState) drawPost(dst *ebiten.Image, card crewCard) {
	const size = 100
	r := card.rect
	x, y := (r.Min.X+r.Max.X)/2, r.Min.Y+8
	drawTextCentered(dst, string(card.post), x, y, gfx.FaceHeading(), menuGold)
	y += 25
	frame := image.Rect(x-size/2, y, x+size/2, y+size)
	wrap := func(s string, top, limit int, ink color.Color) {
		for i, line := range wrapTextPixels(s, r.Dx()-16, gfx.FaceMedium()) {
			if i == limit {
				break
			}
			drawTextCentered(dst, line, x, top+i*18, gfx.FaceMedium(), ink)
		}
	}
	h := card.hero
	if h == nil {
		fillRect(dst, frame, nrgba(8, 4, 2, 90))
		strokeRect(dst, frame, colorBrassDim)
		postIcon(card.post).draw(dst, x-size/4, y+4, size/2)
		action := "Assign"
		if gs.company.postsHeld() >= gs.company.postLimit() {
			action = "Move here"
		}
		drawTextCentered(dst, action, x, y+size*2/3, gfx.FaceHeading(), menuGold)
		wrap(vacancy(card.post)+".", frame.Max.Y+12, 3, colorWarn)
		return
	}
	gs.drawPortrait(dst, card.face, frame.Min.X, frame.Min.Y, size)
	y = frame.Max.Y + 6
	drawTextCentered(dst, truncateText(h.Name, r.Dx()-10, gfx.FaceHeading()), x, y, gfx.FaceHeading(), colorText)
	word, ink := gs.company.trustLabel(h), gs.company.trustColor(h)
	if health, hue := h.Profile.healthWord(); health != "Fit" {
		word, ink = health, hue
	}
	drawTextCentered(dst, word, x, y+22, gfx.FaceMedium(), ink)
	wrap(postJob(card.post)+".", y+43, 1, menuGold)
	wrap(h.want(), y+63, 2, colorText)
}

func (gs *GameState) drawSpare(dst *ebiten.Image, card crewCard) {
	const size = 60
	r := card.rect
	x, y := r.Min.X+6, r.Min.Y+6
	name, word := "", ""
	var ink color.Color = colorText
	if card.face < 0 {
		shipIcon.draw(dst, x+4, y+4, 52)
		name, word = "Trading sloop", "Berthed at "+gs.towns.GetByID(gs.fleet.Port).GetName()
	} else {
		gs.drawPortrait(dst, card.face, x, y, size)
	}
	if h := card.hero; h != nil {
		name = h.Name
		word, ink = gs.company.trustLabel(h), gs.company.trustColor(h)
		if health, hue := h.Profile.healthWord(); health != "Fit" {
			word, ink = health, hue
		}
	}
	x += size + 10
	w := r.Max.X - x - 6
	drawTextFace(dst, truncateText(name, w, gfx.FaceHeading()), x, y+1, gfx.FaceHeading(), colorText)
	drawTextFace(dst, truncateText(card.title, w, gfx.FaceMedium()), x, y+21, gfx.FaceMedium(), menuGold)
	drawTextFace(dst, truncateText(word, w, gfx.FaceMedium()), x, y+40, gfx.FaceMedium(), ink)
}

func (gs *GameState) crewBoardScreen() overlayScreen {
	card := gs.selectedCard()
	open := "Officer details (Enter)"
	if card.post != "" && card.hero == nil {
		open = "Fill the post (Enter)"
	} else if card.ashore {
		open = "Bring aboard (Enter)"
	} else if card.at == captainCard {
		open = "Your record (Enter)"
	} else if card.index < 0 {
		open = "View ship (Enter)"
	}
	// The same two buttons hold still while the selection moves.
	actions := []overlayAction{
		{label: open, style: btnPrimary, do: card.open, minWidth: widestLabel("Officer details (Enter)", "Your record (Enter)", "View ship (Enter)", "Fill the post (Enter)", "Bring aboard (Enter)")},
		{label: "Change post (P)", style: btnInfo, do: gs.changePost, disabled: card.index < 0, disabledReason: "Select an officer aboard to change their post."},
	}
	if p, _, _ := gs.nextPatient(); p.TreatBy != 0 {
		actions = append(actions, overlayAction{label: "Wounded (X)", style: btnWarn, do: gs.openPatient})
	}
	if gs.company.Training == trainingGoal {
		reason := gs.promoteReason()
		actions = append(actions, overlayAction{label: "Promote (H)", style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.promoteHand})
	}
	pages := []overlayAction{{label: "Deckhands (N)", do: gs.openMuster}, {label: "Your record (C)", do: gs.openCaptain}, {label: "Fallen crew (M)", do: gs.openMemorial}, {label: "Log (G)", do: gs.openLog}, {label: gs.crewExit() + " (K)", style: btnGhost, do: gs.leaveCrew}}
	subtitle := fmt.Sprintf("%d of %d posts filled. ", gs.company.postsHeld(), gs.company.postLimit())
	if gs.dockTown == nil {
		subtitle += "Hire people in port."
	} else {
		subtitle += "Choose an officer or a vacant post."
	}
	return overlayScreen{icon: flagIcon, title: "Your crew", subtitle: subtitle, rows: []overlayRow{
		{kind: rowCrewBoard, height: gs.crewBoardHeight()},
		{buttons: actions},
		{buttons: pages},
	}}
}

func (gs *GameState) openCaptain() {
	if ViewType == world.ViewTypeCrew {
		gs.companyPage = captainPage
		gs.crewIndex = captainCard
	}
}

func (gs *GameState) openMemorial() {
	if ViewType == world.ViewTypeCrew {
		gs.companyPage = memorialPage
	}
}

func (gs *GameState) backFromCrew() {
	switch gs.companyPage {
	case crewPage:
		gs.leaveCrew()
	case supperPage, talkPage, homecomingPage, partPage:
		gs.companyPage = personPage
	case personPage:
		gs.selectOfficer(gs.heroIndex)
		gs.companyPage = crewPage
	case yearsPage:
		gs.companyPage = captainPage
	default:
		gs.companyPage = crewPage
	}
}

func (gs *GameState) crewExit() string {
	if gs.ships.id != "" {
		return "Back to ships"
	}
	if gs.dockTown != nil {
		return "Back to port"
	}
	return "Back to sea"
}

// leaveCrew returns to the page the captain came from.
func (gs *GameState) leaveCrew() {
	if gs.ships.id != "" {
		gs.armed = ""
		gs.restoreSeaNotice()
		ViewType = world.ViewTypeShips
		return
	}
	if gs.dockTown != nil {
		gs.notice.text = ""
		ViewType = world.ViewTypeDock
		return
	}
	if gs.notice.atSea != "" {
		gs.restoreSeaNotice()
	} else {
		gs.notice = notice{}
	}
	ViewType = world.ViewTypeMainMap
}

func crewKeyMap() KeyMap {
	log := logItem()
	km := KeyMap{
		{key: []string{"Escape"}, label: "Back", exec: (*GameState).backFromCrew},
		{key: []string{"K"}, label: "Close", exec: (*GameState).leaveCrew},
		{key: []string{"Enter"}, label: "Open", exec: func(gs *GameState) {
			switch gs.companyPage {
			case crewPage:
				gs.selectedCard().open()
			case postPage:
				gs.choosePost(gs.pickIndex)
			}
		}},
		{key: []string{"P"}, label: "Change post", exec: (*GameState).changePost},
		{key: []string{"C"}, label: "Captain", exec: (*GameState).openCaptain},
		{key: []string{"N"}, label: "Muster", exec: (*GameState).openMuster},
		{key: []string{"M"}, label: "Remembered", exec: (*GameState).openMemorial},
		{key: []string{"H"}, label: "Promote a hand", exec: (*GameState).promoteHand},
		{key: []string{"W"}, label: "Wait ashore", exec: func(gs *GameState) {
			if gs.companyPage == yearsPage {
				gs.writeFriend()
				return
			}
			gs.leaveAshore()
		}},
		{key: []string{"Y"}, label: "Your years", exec: (*GameState).turnYears},
		{key: []string{"L"}, label: "Part ways", exec: (*GameState).askPartWays},
		{key: []string{"X"}, label: "Treat", exec: (*GameState).treatWound},
		{key: []string{"Space"}, label: "Spend time together", exec: (*GameState).openConversation},
		log, quitItem(),
	}
	for _, key := range []string{"Left", "Right", "Up", "Down"} {
		km = append(km, keyItem{key: []string{key}, label: "Look " + key, exec: func(gs *GameState) { gs.crewArrow(key) }})
	}
	for i := range 9 {
		km = append(km, keyItem{key: []string{fmt.Sprint(i + 1)}, label: fmt.Sprintf("Choice %d", i+1), exec: func(gs *GameState) { gs.crewChoice(i) }})
	}
	return km
}

func (gs *GameState) crewArrow(key string) {
	step := 1
	if key == "Left" || key == "Up" {
		step = -1
	}
	sideways := key == "Left" || key == "Right"
	switch gs.companyPage {
	case crewPage:
		gs.moveCrew(key)
	case personPage:
		if sideways {
			gs.cycleHero(step)
		} else {
			gs.turnStory(step)
		}
	case postPage:
		if n := len(gs.postChoices()); n > 0 && !sideways {
			gs.pickIndex = (gs.pickIndex + n + step) % n
		}
	case memorialPage:
		if sideways {
			gs.turnMemorial(step)
		}
	}
}

func (gs *GameState) crewChoice(i int) {
	switch gs.companyPage {
	case musterPage:
		if i == 6 || i == 7 {
			gs.company.GunsFirst = i == 7
		}
	case postPage:
		gs.choosePost(i)
	}
}

func (gs *GameState) crewScreen() overlayScreen {
	switch gs.companyPage {
	case personPage:
		return gs.personScreen()
	case postPage:
		return gs.postScreen()
	case captainPage:
		return gs.captainScreen()
	case yearsPage:
		return gs.yearsScreen()
	case sloopPage:
		return gs.sloopScreen()
	case memorialPage:
		return gs.memorialScreen()
	case supperPage:
		return gs.supperScreen()
	case talkPage:
		return gs.talkScreen()
	case homecomingPage:
		return gs.homecomingScreen()
	case partPage:
		return gs.partScreen()
	case musterPage:
		return gs.musterScreen()
	}
	return gs.crewBoardScreen()
}
