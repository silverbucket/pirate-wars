package game

import (
	"fmt"
	"image"
	"slices"
	"time"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// spreadWord logs each new deed and holds the news until you're at the helm.
func (gs *GameState) spreadWord(before int, told []feat) {
	now := before
	for _, f := range told {
		now += f.Renown
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("You %s · Renown +%d", f.told(), f.Renown))})
		gs.deedNews.lines = append(gs.deedNews.lines, "You "+f.told()+".")
	}
	if len(told) > 0 {
		if len(gs.deedNews.lines) == len(told) { // Later news joins what is waiting.
			gs.deedNews.from = before
		}
		gs.deedNews.to = now
		gs.deedNews.shownAt = time.Time{}
	}
}

// deedNews is the word going round, shown once across the foot of the sea.
type deedNews struct {
	lines    []string
	from, to int
	shownAt  time.Time
}

const deedNewsDuration = 7 * time.Second

func (gs *GameState) drawDeedNews(screen *ebiten.Image) {
	n := &gs.deedNews
	if len(n.lines) == 0 || ViewType != world.ViewTypeMainMap {
		return
	}
	if n.shownAt.IsZero() {
		n.shownAt = time.Now()
	} else if time.Since(n.shownAt) > deedNewsDuration {
		*n = deedNews{}
		return
	}
	lines := n.lines[max(0, len(n.lines)-3):]
	head, body := gfx.FaceTitle(), gfx.FaceMedium()
	total := fmt.Sprintf("People will talk. Your renown rose from %d to %d.", n.from, n.to)
	w := gfx.TextWidthFace(total, body)
	for _, l := range lines {
		w = max(w, gfx.TextWidthFace(l, head))
	}
	w = min(w+36, viewportRect.Dx()-40)
	h := 24*len(lines) + 42
	mid, foot := viewportRect.Min.X+viewportRect.Dx()/2, viewportRect.Max.Y-18
	r := image.Rect(mid-w/2, foot-h, mid+w/2, foot)
	drawCard(screen, r, 9, colorNoticeBg, colorBrass)
	y := r.Min.Y + 10
	for _, l := range lines {
		l = truncateText(l, w-28, head)
		drawTextFace(screen, l, mid-gfx.TextWidthFace(l, head)/2, y, head, colorText)
		y += 24
	}
	drawTextFace(screen, total, mid-gfx.TextWidthFace(total, body)/2, y+2, body, colorBrassBright)
}

// bestDeed is what people know you for.
func (gs *GameState) bestDeed() (feat, bool) {
	var best feat
	for _, f := range gs.feats() {
		if f.Renown >= best.Renown {
			best = f
		}
	}
	return best, best.Kind != ""
}

func (gs *GameState) fameStatus() string {
	return fmt.Sprintf("Your title: %s   ·   %d renown", gs.title(), gs.renown())
}

// knownFor leads with a deed. The number beside it is only a measure.
func (gs *GameState) knownFor() string {
	if f, ok := gs.bestDeed(); ok {
		return "People know you as the captain who " + f.told() + "."
	}
	if gs.progress.Fame.Start > 0 {
		return "You carry the good name of the captain before you."
	}
	return "Nobody tells stories about you yet."
}

// fameRow goes in your quarters, where the button leaves no room for a story.
func (gs *GameState) fameRow() overlayRow {
	row := gs.fameCard()
	row.height = 0
	row.subtext = "You earned it by what you did. Your career lists every deed."
	if len(gs.feats()) == 0 {
		row.subtext = gs.knownFor()
	}
	row.buttons = []overlayAction{{label: "Career (C)", style: btnInfo, do: func() { careerItem().exec(gs) }}}
	return row
}

func (gs *GameState) fameCard() overlayRow {
	row := overlayRow{kind: rowCallout, height: 58, icon: hatIcon, text: gs.fameStatus(), subtext: gs.knownFor()}
	if titleTier(gs.renown()) > unknown {
		row.accentColor = colorGood
	}
	return row
}

// Infamy is a record of crimes. Never add it to renown.
func (gs *GameState) infamyRow() overlayRow {
	row := overlayRow{kind: rowCallout, height: 58, icon: skullIcon, text: fmt.Sprintf("Your crimes: %d infamy", gs.notoriety), subtext: "No port holds a crime against you."}
	if gs.notoriety > 0 {
		row.subtext = "Ports remember your crimes, and customs officers watch you more closely."
		row.accentColor = colorDanger
	}
	return row
}

// knownBy is how a captain who has never met you greets somebody with a name.
func (gs *GameState) knownBy(ship *npc.Npc) string {
	f, ok := gs.bestDeed()
	if !ok || titleTier(gs.renown()) < captain {
		return ""
	}
	return fmt.Sprintf("%s has heard of you. “You’re the captain who %s.”", firstName(ship.GetName()), f.told())
}

const deedPageSize = 7 // Leaves room for what a successor inherited.

func deedsItem() keyItem {
	return keyItem{key: []string{"D"}, label: "Deeds", cat: KeyCatAction, exec: func(gs *GameState) {
		gs.deedPage = 0
		ViewType = world.ViewTypeDeeds
	}}
}

func (gs *GameState) deedPages() int {
	return max(1, (len(gs.feats())+deedPageSize-1)/deedPageSize)
}

func deedsKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"Escape", "D"}, label: "Back", cat: KeyCatAction, exec: func(*GameState) { ViewType = world.ViewTypeCareer }},
		{key: []string{"Left"}, label: "Older", cat: KeyCatAction,
			barEnabled: func(gs *GameState) bool { return gs.deedPage+1 < gs.deedPages() },
			exec:       func(gs *GameState) { gs.deedPage++ }},
		{key: []string{"Right"}, label: "Newer", cat: KeyCatAction,
			barEnabled: func(gs *GameState) bool { return gs.deedPage > 0 },
			exec:       func(gs *GameState) { gs.deedPage-- }},
		quitItem(),
	}
}

func (gs *GameState) deedsScreen() overlayScreen {
	rows := []overlayRow{{kind: rowCallout, icon: gs.captainFace(), text: gs.company.Captain, subtext: gs.fameStatus(), detail: gs.nextAim()}}
	deeds := gs.feats()
	slices.Reverse(deeds)
	pages := gs.deedPages()
	from := min(gs.deedPage, pages-1) * deedPageSize
	if len(deeds) == 0 {
		rows = append(rows, overlayRow{kind: rowCallout, italic: true, accentColor: colorPanelEdge, text: "No deeds yet", subtext: "Do something worth retelling and it will be written here."})
	}
	for _, f := range deeds[from:min(len(deeds), from+deedPageSize)] {
		when := careerDate(f.Tick).Full()
		if f.Old {
			when = "Before you kept this list"
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 50, text: "You " + f.told(), subtext: when,
			badge: fmt.Sprintf("+%d", f.Renown), badgeColor: colorGood, badgeEdge: colorGoodEdge, badgeBg: colorGoodBg})
	}
	if n := gs.progress.Fame.Start; n > 0 && from+deedPageSize >= len(deeds) {
		rows = append(rows, overlayRow{kind: rowCallout, height: 50, text: "You took over a ship people already knew", subtext: "Part of the last captain’s name passed to you.",
			badge: fmt.Sprintf("+%d", n), badgeColor: colorGood, badgeEdge: colorGoodEdge, badgeBg: colorGoodBg})
	}
	rows = append(rows, overlayRow{kind: rowSpacer}, overlayRow{buttons: []overlayAction{
		{label: "Older (←)", disabled: gs.deedPage+1 >= pages, disabledReason: "This is the oldest page.", do: func() { gs.deedPage++ }},
		{label: "Newer (→)", disabled: gs.deedPage == 0, disabledReason: "This is the newest page.", do: func() { gs.deedPage-- }},
		{label: "Back (Esc)", style: btnGhost, do: func() { ViewType = world.ViewTypeCareer }},
	}})
	return overlayScreen{icon: bookIcon, title: "Your deeds", subtitle: "What people say you have done", badge: fmt.Sprintf("Page %d of %d", gs.deedPage+1, pages), rows: rows}
}

const titleScene = sceneKind("title")

// hearTitle tells you your new name once you're at the helm with nobody after you.
func (gs *GameState) hearTitle() {
	tier := titleTier(gs.renown())
	if tier <= gs.progress.Fame.Told || ViewType != world.ViewTypeMainMap || gs.paused || gs.inScene() || gs.resting() || gs.fighting() || gs.months.remaining > 0 || !gs.manual() ||
		gs.chaser() != nil || gs.pirate != nil && gs.pirate.Target == gs.player.GetID() {
		return
	}
	gs.progress.Fame.Told = tier
	gs.deedNews.shownAt = time.Time{} // Show the deed again after the scene.
	gs.startScene(scene{Kind: titleScene})
}

func (gs *GameState) validTitle() bool {
	return gs.progress.Fame.Told > unknown && titleTier(gs.renown()) >= gs.progress.Fame.Told
}

func (gs *GameState) titlePage() scenePage {
	p := scenePage{art: wheelAndSail, kicker: gs.sceneMoment("AT THE HELM"), face: gs.captainFace()}
	known := "{officer} has been listening in the harbours. “They know your name there. "
	if f, ok := gs.bestDeed(); ok {
		known = "{officer} has been listening in the harbours. “They were telling the one about the captain who " + f.told() + ". "
	}
	switch tier := gs.progress.Fame.Told; tier {
	case captain:
		p.title = "They call you Captain now"
		p.lines = []string{
			gs.rollCall(known + "And they meant you.”"),
			"Until today you were one more ship in the roads. From now on, merchants you have never met will know what you did.",
		}
	case feared:
		p.title = "They call you " + titleName(tier, gs.calling())
		line := "A room goes quiet when you walk in. Strangers know your face before you give your name."
		switch p.title {
		case "They call you Trusted":
			line = "Traders who have never met you take your word. Strangers know your face before you give your name."
		case "They call you Renowned":
			line = "Pilots ask to see your charts. Strangers know your face before you give your name."
		}
		p.lines = []string{gs.rollCall(known + "Half of it was even true.”"), line}
	default:
		p.title = "You are a legend"
		p.lines = []string{
			gs.rollCall(known + "The children were playing it on the quay.”"),
			"There is no greater name to win at sea. Whatever you do next, you do because you want to.",
		}
	}
	p.tally = []kpiCell{{label: "YOUR TITLE", value: titleName(gs.progress.Fame.Told, gs.calling())}, {label: "RENOWN", value: fmt.Sprint(gs.renown())}}
	return p
}
