package game

import (
	"fmt"
	"image"
	"slices"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// sheetOfficer is the officer whose page is open, or nil.
func (gs *GameState) sheetOfficer() *officer {
	switch gs.companyPage {
	case personPage, supperPage, talkPage, homecomingPage, partPage:
		if gs.heroIndex < len(gs.company.Officers) {
			return gs.company.hero(gs.heroIndex)
		}
	}
	return nil
}

func (gs *GameState) sheetProfile() (*character, string) {
	if gs.companyPage == captainPage {
		return &gs.company.Profile, gs.company.Captain
	}
	if h := gs.sheetOfficer(); h != nil {
		return &h.Profile, h.Name
	}
	return nil, ""
}

func (gs *GameState) openPerson(index int) {
	gs.heroIndex = index
	gs.storyPage = 0
	gs.companyPage = personPage
	gs.selectOfficer(index)
}

// crewOrder lists officers the way the crew screen reads, posts first.
func (c *shipCompany) crewOrder() []int {
	var order []int
	for _, post := range append(posts[:], "") {
		for i, h := range c.Officers {
			if h.Post == post {
				order = append(order, i)
			}
		}
	}
	return order
}

func (gs *GameState) cycleHero(step int) {
	order := gs.company.crewOrder()
	n := len(order)
	if n == 0 {
		return
	}
	at := 0
	for i, index := range order {
		if index == gs.heroIndex {
			at = i
		}
	}
	gs.heroIndex = order[(at+n+step)%n]
	gs.storyPage = 0
	if n > 1 && ViewType == world.ViewTypeCrew {
		gs.notice.text = ""
	}
}

func (gs *GameState) heroControls() overlayRow {
	return overlayRow{buttons: []overlayAction{
		{label: "Previous (←)", do: func() { gs.cycleHero(-1) }},
		{label: "Next (→)", do: func() { gs.cycleHero(1) }},
	}}
}

// paragraph wraps plain text to the width of the panel.
func paragraph(text string) []overlayRow {
	var rows []overlayRow
	for _, line := range wrapTextPixels(text, overlayWidth-2*overlayPadding-8, gfx.FaceBody()) {
		rows = append(rows, overlayRow{text: line, height: 21})
	}
	return rows
}

func (gs *GameState) drawPerson(dst *ebiten.Image, r image.Rectangle, row overlayRow) {
	size := r.Dy() - 4
	strokeRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Min.X+size+4, r.Min.Y+size+4), menuGold)
	gs.drawPortrait(dst, int(row.icon-portraitIcon), r.Min.X+2, r.Min.Y+2, size)
	x := r.Min.X + size + 24
	drawTextFace(dst, row.text, x, r.Min.Y+4, menuLabel, menuGold)
	drawTextFace(dst, row.subtext, x, r.Min.Y+32, gfx.FaceBody(), colorText)
	drawTextFace(dst, row.detail, x, r.Min.Y+54, gfx.FaceBody(), menuGold)
	for i, col := range row.cols {
		y := r.Min.Y + 78 + i*22
		drawTextFace(dst, col.text, x, y, gfx.FaceHeading(), col.color)
		drawTextFace(dst, row.quoteLines[i], x+gfx.TextWidthFace(col.text, gfx.FaceHeading())+12, y, gfx.FaceBody(), colorText)
	}
}

func (gs *GameState) healthLine(p *character) string {
	switch {
	case p.TreatBy != 0:
		return "Treat them within " + gs.daysLeft(p.TreatBy) + "."
	case p.Health < p.maxHealth():
		return fmt.Sprintf("Mending. Stronger by %d after each fed month.", gs.company.mealHealing(p))
	case p.Scars == 1:
		return "One old scar. Another untreated wound would kill them."
	case p.Scars > 1:
		return fmt.Sprintf("%d old scars. Another untreated wound would kill them.", p.Scars)
	}
	return "Ready for anything."
}

func (gs *GameState) personRow(face int, name, about string, p *character) overlayRow {
	word, ink := p.healthWord()
	return overlayRow{kind: rowPerson, height: 122, icon: portraitIcon + menuIcon(face), text: name, subtext: about, detail: gs.pastOf(face),
		cols: []tableCol{{text: word, color: ink}}, quoteLines: []string{gs.healthLine(p)}}
}

func (gs *GameState) personScreen() overlayScreen {
	c := &gs.company
	h := gs.sheetOfficer()
	if h == nil {
		return gs.crewBoardScreen()
	}
	post := string(h.Post)
	if post == "" {
		post = "No post"
	}
	about := fmt.Sprintf("%s   ·   %s   ·   Age %d   ·   %d XP", post, h.Background, gs.age(&h.Profile), h.XP)
	card := gs.personRow(gs.face(h.Home+1), h.Name, about, &h.Profile)
	card.cols = append([]tableCol{{text: c.trustLabel(h), color: c.trustColor(h)}}, card.cols...)
	card.quoteLines = append([]string{c.trustReason(h) + fmt.Sprintf(" Regard %+d.", c.regard(h))}, card.quoteLines...)
	voice := map[assignment]string{
		navigator:     "I’ll take the helm when you set a course.",
		gunner:        "I’ll keep the guns loaded.",
		bosun:         "I’ll keep the hull sound while we sail.",
		firstMate:     "I’ll lead the boarding party.",
		quartermaster: "I’ll see to the stores and the wounded.",
		"":            "Where do you need me, Captain?",
	}
	rows := []overlayRow{card, {kind: rowSection, text: "“" + voice[h.Post] + "”"}}
	rows = append(rows, paragraph(gs.postWork(h.Post, h))...)
	if extra := gs.postExtra(h); extra != "" {
		rows = append(rows, paragraph(extra)...)
	}
	if perk := h.Profile.HelmPerk; perk != noHelmPerk && h.Post == navigator {
		rows = append(rows, overlayRow{text: "Helm skill · " + perk.label(), height: 21})
	}
	rows = append(rows, overlayRow{kind: rowSection, text: firstName(h.Name) + "’s ambition"})
	rows = append(rows, paragraph(h.ambitionText())...)
	entries := 3
	add := func(row overlayRow) {
		rows = append(rows, row)
		entries = max(1, entries-1)
	}
	if h.Profile.TreatBy != 0 {
		add(gs.treatmentRow(&h.Profile)) // A wound comes before any favor.
	} else if !h.FavorDone {
		add(gs.favorRow(h))
	}
	if row, ok := gs.practiceRow(&h.Profile); ok {
		add(row)
	}
	if h.Post == bosun {
		add(gs.seaRepairRow())
	}
	if h.Post == quartermaster && gs.dockTown == nil { // The quay shows them itself.
		if letters := gs.letterRows(); len(letters) > 0 {
			rows = append(rows, letters...)
			entries = max(1, entries-1)
		}
	}
	story := gs.bondEntries(h)
	pages := (len(story) + entries - 1) / entries
	gs.storyPage = max(0, min(gs.storyPage, pages-1))
	heading := "Their story"
	if pages > 1 {
		heading = fmt.Sprintf("Their story   ·   %d of %d", gs.storyPage+1, pages)
	}
	rows = append(rows, overlayRow{kind: rowSection, text: heading})
	rows = append(rows, story[gs.storyPage*entries:min(len(story), (gs.storyPage+1)*entries)]...)
	// Every officer gets the same buttons in the same places, so Next can be
	// clicked again and again. What does not apply is disabled.
	turn := overlayAction{label: "More story (↓)", do: func() { gs.turnStory(1) }}
	if pages < 2 {
		turn.disabled, turn.disabledReason = true, "You have read their whole story."
	} else if gs.storyPage+1 == pages {
		turn = overlayAction{label: "Earlier story (↑)", do: func() { gs.turnStory(-1) }}
	}
	turn.minWidth = widestLabel("More story (↓)", "Earlier story (↑)")
	actions := []overlayAction{{label: "Change post (P)", style: btnInfo, do: gs.changePost}, gs.togetherAction(h), turn}
	var browse []overlayAction
	if len(c.Officers) > 1 {
		browse = gs.heroControls().buttons
	}
	browse = append(browse, overlayAction{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew})
	if gs.dockTown == nil {
		rows = append(rows, overlayRow{buttons: append(actions, browse...)})
	} else {
		wait, part := gs.waitReason(h), gs.partReason(h)
		actions = append(actions,
			overlayAction{label: "Wait ashore (W)", disabled: wait != "", disabledReason: wait, do: gs.leaveAshore},
			overlayAction{label: "Part ways (L)", style: btnWarn, disabled: part != "", disabledReason: part, do: gs.askPartWays})
		rows = append(rows, overlayRow{buttons: actions}, overlayRow{buttons: browse})
	}
	return overlayScreen{icon: flagIcon, title: "Your crew", subtitle: h.Name, rows: rows}
}

func (gs *GameState) turnStory(step int) { gs.storyPage = max(0, gs.storyPage+step) }

func (gs *GameState) togetherLabel(h *officer) string {
	return map[companyPage]string{supperPage: "Supper", talkPage: "Talk", homecomingPage: "Homecoming"}[gs.togetherPage(h)]
}

func (gs *GameState) togetherAction(h *officer) overlayAction {
	action := overlayAction{label: "Supper (Space)", style: btnSuccess, do: gs.openConversation,
		minWidth: widestLabel("Supper (Space)", "Talk (Space)", "Homecoming (Space)")}
	if label := gs.togetherLabel(h); label != "" {
		action.label = label + " (Space)"
	} else if h.FavorDone {
		action.disabled, action.disabledReason = true, "You have already shared supper."
	} else {
		action.disabled, action.disabledReason = true, "Do the favor they asked for first."
	}
	return action
}

// togetherPage picks the next personal scene. Being home comes before
// supper, which can happen anywhere.
func (gs *GameState) togetherPage(h *officer) companyPage {
	finale := h.AmbitionDone && h.Homecoming == noHomecoming
	switch {
	case gs.company.wantsToTalk(h):
		return talkPage
	case finale && gs.homecomingReason(h) == "":
		return homecomingPage
	case gs.canInvite():
		return supperPage
	case finale:
		return homecomingPage
	}
	return personPage
}

// Next to a port, the Quartermaster compares both letters and what a full
// load could earn on the way.
func (gs *GameState) letterRows() []overlayRow {
	if gs.job.accepted || gs.offers[0].destination == "" || gs.adjacentDockTown() == nil {
		return nil
	}
	var rows []overlayRow
	for _, offer := range gs.offers {
		if offer.destination == "" || offer.reward <= 0 {
			continue
		}
		line := fmt.Sprintf("Letter to %s, %d tiles, pays %dg.", gs.towns.GetByID(offer.destination).GetName(), offer.steps, gs.letterPayout(offer))
		if tip := gs.tradeAdvice(offer); tip != "" {
			line += " " + tip
		}
		rows = append(rows, overlayRow{text: line, height: 21})
	}
	return rows
}

// changePost works from the crew screen and from an officer's own page.
func (gs *GameState) changePost() {
	switch gs.companyPage {
	case crewPage:
		card := gs.selectedCard()
		if card.index < 0 {
			if card.post != "" {
				gs.pickOfficer(card.post)
			}
			return
		}
		gs.heroIndex = card.index
	case personPage:
		if gs.sheetOfficer() == nil {
			return
		}
	default:
		return
	}
	// Start on their own post, or on the first empty one.
	c := &gs.company
	gs.pickedPost = ""
	gs.pickIndex = max(0, slices.IndexFunc(posts[:], func(post assignment) bool {
		if own := c.hero(gs.heroIndex).Post; own != "" {
			return own == post
		}
		return c.holder(post) == nil
	}))
	gs.companyPage = postPage
}

func (gs *GameState) pickOfficer(post assignment) {
	c := &gs.company
	order := c.crewOrder()
	gs.pickedPost = post
	gs.pickIndex = max(0, slices.IndexFunc(order, func(i int) bool { return c.hero(i).Post == "" }))
	gs.companyPage = postPage
}

type postChoice struct {
	hero int
	post assignment
	row  overlayRow
}

func postIcon(post assignment) menuIcon {
	return [...]menuIcon{wheelIcon, skullIcon, hammerIcon, hatIcon, purseIcon}[slices.Index(posts[:], post)]
}

// postChoices lists posts for one officer, or officers for one post.
func (gs *GameState) postChoices() []postChoice {
	c := &gs.company
	var choices []postChoice
	add := func(hero int, post assignment, icon menuIcon, title, detail string) {
		h := c.hero(hero)
		row := overlayRow{kind: rowCallout, height: 60, icon: icon, text: title, subtext: detail}
		if h.Post == post {
			row.badge = "Current"
		} else if reason := c.postReason(h, post); reason != "" {
			row.subtext = reason
			row.badge = "Full"
		} else if post != "" {
			row.badge = "Assign"
		}
		choices = append(choices, postChoice{hero, post, row})
	}
	if gs.pickedPost != "" {
		for _, i := range c.crewOrder() {
			h := c.hero(i)
			from := "No post"
			if h.Post != "" {
				from = "Leaves " + string(h.Post)
			}
			add(i, gs.pickedPost, portraitIcon+menuIcon(gs.face(h.Home+1)), h.Name+" · "+from, gs.postWork(gs.pickedPost, h))
		}
		return choices
	}
	if gs.heroIndex >= len(c.Officers) {
		return nil
	}
	h := c.hero(gs.heroIndex)
	for _, post := range posts {
		title := string(post)
		if prior := c.holder(post); prior != nil && prior != h {
			if h.Post == "" {
				title += " · " + prior.Name + " stays aboard without a post"
			} else {
				title += " · " + prior.Name + " becomes " + string(h.Post)
			}
		}
		add(gs.heroIndex, post, postIcon(post), title, gs.postWork(post, h))
	}
	add(gs.heroIndex, "", anchorIcon, "Stand down", "Keep "+firstName(h.Name)+" aboard without a post.")
	return choices
}

func (gs *GameState) choosePost(i int) {
	choices := gs.postChoices()
	if gs.companyPage != postPage || i < 0 || i >= len(choices) {
		return
	}
	choice := choices[i]
	gs.pickIndex = i
	if gs.company.hero(choice.hero).Post != choice.post && !gs.setPost(choice.hero, choice.post) {
		return
	}
	gs.companyPage = crewPage
	gs.selectOfficer(choice.hero)
}

func (gs *GameState) postScreen() overlayScreen {
	const shown = 7
	choices := gs.postChoices()
	back := overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew}}}
	title := "Who will be " + string(gs.pickedPost) + "?"
	if gs.pickedPost == "" && len(choices) > 0 {
		title = "Choose a post for " + gs.company.hero(gs.heroIndex).Name
	}
	s := overlayScreen{icon: flagIcon, title: title}
	if len(choices) == 0 {
		s.rows = []overlayRow{{kind: rowCallout, icon: anchorIcon, text: "No officers aboard", subtext: "Visit the Hiring Pier in port to hire an officer."}, back}
		return s
	}
	start := max(0, min(gs.pickIndex-shown+1, len(choices)-shown))
	for i := start; i < min(len(choices), start+shown); i++ {
		row := choices[i].row
		row.selected = i == gs.pickIndex
		row.cardAction = func() { gs.choosePost(i) }
		s.rows = append(s.rows, row)
	}
	s.rows = append(s.rows, back)
	return s
}

func (gs *GameState) captainRow() overlayRow {
	c := &gs.company
	return overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(c.Command.ID)), text: c.Captain, subtext: fmt.Sprintf("Captain (you)   ·   %s   ·   %d hands", officerCount(len(c.Officers)), c.aboardHands())}
}

func (gs *GameState) captainCard() overlayRow {
	c := &gs.company
	p := &c.Profile
	card := gs.personRow(gs.face(c.Command.ID), c.Captain, fmt.Sprintf("Captain (you)   ·   %s   ·   Age %d   ·   %d XP", p.Background, gs.age(p), c.captainXP()), p)
	if p.TreatBy == 0 && p.Scars > 0 {
		card.quoteLines[0] = "Another untreated wound would kill you."
	} else if p.TreatBy != 0 {
		card.quoteLines[0] = "Treat it within " + gs.daysLeft(p.TreatBy) + "."
	}
	return card
}

func (gs *GameState) captainScreen() overlayScreen {
	c := &gs.company
	p := &c.Profile
	card := gs.captainCard()
	plot := "Deliver a letter or help an officer to learn to plot port routes."
	if c.captainCanPlot() {
		plot = "You can plot port routes yourself. T on the chart."
	}
	glass := "No spyglass yet. Ask in a harbour tavern."
	if c.hasGlass() {
		glass = fmt.Sprintf("Your spyglass examines ships up to %d tiles away. It shows cargo and hands.", c.examineRange())
	}
	rows := []overlayRow{card, {kind: rowSection, text: "Your name"},
		{kind: rowCallout, height: 58, icon: hatIcon, text: gs.fameStatus(), subtext: gs.nextAim()}}
	if p.TreatBy != 0 {
		rows = append(rows, gs.treatmentRow(p))
	}
	if row, ok := gs.practiceRow(p); ok {
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{kind: rowSection, text: "What you bring"},
		overlayRow{height: 21, text: fmt.Sprintf("Navigation. %d%% faster close to the wind. Each letter adds 1%%, up to 10%%.", c.navigation())},
		overlayRow{height: 21, text: fmt.Sprintf("Leadership. Payday lifts morale %d more. Each favor adds 1, up to 5.", c.leadership())},
		overlayRow{height: 21, text: plot}, overlayRow{height: 21, text: glass})
	if p.HelmPerk != noHelmPerk {
		rows = append(rows, overlayRow{height: 21, text: "Helm skill · " + p.HelmPerk.label()})
	}
	rows = append(rows, overlayRow{kind: rowSection, text: "Your record"},
		overlayRow{kind: rowKPI, kpis: []kpiCell{
			{label: "LETTERS", value: fmt.Sprint(c.Deliveries)},
			{label: "FAVORS", value: fmt.Sprint(c.favors())},
			{label: "INFAMY", value: fmt.Sprint(gs.notoriety)},
			{label: "GOLD SINCE START", value: fmt.Sprintf("%+dg", gs.totalGold()-gs.purse)},
		}}, overlayRow{text: c.successionHint()})
	if gs.fleet.Port == "" {
		rows = append(rows, gs.homeRows()...)
	}
	rows = append(rows, gs.captainFoot())
	return overlayScreen{icon: hatIcon, title: "Your record", subtitle: "Captain " + c.Captain, rows: rows}
}

func (gs *GameState) homeRows() []overlayRow {
	h := gs.home
	if h.Port == "" {
		return nil
	}
	return []overlayRow{{text: fmt.Sprintf("Home · %s · %d of %d goods stored (S, O in port)", gs.towns.GetByID(h.Port).GetName(), h.total(), sloopCapacity)}}
}

// sloopScreen reports on the officer away in the sloop, or on the idle hull.
func (gs *GameState) sloopScreen() overlayScreen {
	f := gs.fleet
	s := overlayScreen{icon: shipIcon, title: "Trading sloop"}
	if f.Destination != "" {
		s.rows = gs.sloopReport()
		if f.ReturnPort == "" && !(f.following() && len(f.Route) <= 1) {
			s.rows = append(s.rows, overlayRow{text: fmt.Sprintf("Recall at a shipwright (S, L) for %dg.", gs.company.sloopCostPerLeg())})
		}
	} else if port := gs.towns.GetByID(f.Port); port != nil {
		orders := "Visit the shipwright there (S, L) and choose who captains her."
		if h := gs.appointedCaptain(); h != nil {
			orders = h.Name + " will captain her. They stay on your flagship until you send her out."
		}
		s.rows = []overlayRow{
			{kind: rowCallout, icon: anchorIcon, text: "Berthed at " + port.GetName(), subtext: bearingTo(gs.player.GetPos(), port)},
			{text: orders},
		}
	}
	s.rows = append(s.rows, gs.homeRows()...)
	s.rows = append(s.rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew}}})
	return s
}
