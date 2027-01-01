package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
)

const decadeScene sceneKind = "decade"

var decadeNames = [decades]string{"Thirty", "Forty", "Fifty", "Sixty"}

// askDecade opens the scene for a decade birthday once the water is quiet.
// Every other birthday stays one line in the log.
func (gs *GameState) askDecade() {
	if !gs.quietWater() {
		return
	}
	if i := gs.dueDecade(); i >= 0 {
		s := scene{Kind: decadeScene, Decade: i}
		if decadeTakes(i) && gs.company.Profile.Decades[i].Gift != noGift {
			s.Page = 1 // The gift is already chosen.
		}
		gs.startScene(s)
	}
}

func decadePages(i int) int {
	if i > 0 && i < decades {
		return 2
	}
	return 1
}

// takesNow reports whether this page asks for a mark. The gift comes first.
func (s scene) takesNow() bool { return !decadeGives(s.Decade) || s.Page > 0 }

// sendsOff reports the page at sixty that follows the mark.
func (s scene) sendsOff() bool { return !decadeGives(s.Decade) && s.Page > 0 }

func (gs *GameState) validDecade() bool {
	s := gs.scene
	if s.Decade >= 0 && s.Decade < decades && s.sendsOff() {
		return gs.company.Profile.Decades[s.Decade].Mark != noMark
	}
	if s.Decade < 0 || s.Decade >= decades || gs.dueDecade() != s.Decade {
		return false
	}
	return s.takesNow() == (gs.company.Profile.Decades[s.Decade].Gift != noGift || !decadeGives(s.Decade))
}

func (gs *GameState) decadePage() scenePage {
	i := gs.scene.Decade
	p := scenePage{art: eveningDeck, kicker: gs.sceneMoment("at sea"), title: decadeNames[i], face: gs.captainFace()}
	p.speaker = &sceneSpeaker{name: "An old hand", role: "Speaks for the crew", words: birthdayToasts[i]}
	if h := gs.company.spokesman(); h != nil {
		p.speaker.name, p.speaker.role, p.speaker.portrait = h.Name, sentence(h.yourPost()), gs.shipmateFace(h)
	}
	if gs.scene.sendsOff() {
		return gs.sendOffPage(p)
	}
	if !gs.scene.takesNow() {
		p.lines = []string{"The years at sea have taught you something. What do you rely on from now on?"}
		for _, g := range giftsAt[i] {
			p.choices = append(p.choices, sceneChoice{id: fmt.Sprintf("gift-%d", g), label: g.name(), note: gs.giftNote(g), do: func() { gs.takeGift(i, g) }})
		}
		return p
	}
	p.speaker.words = markWords[i]
	offered := gs.marksOffered()
	p.lines = []string{"The years have taken something too. Which do you feel most?"}
	if len(offered) == 1 {
		p.lines[0] = "The years have taken something more."
	}
	var causes []string
	for _, k := range offered {
		causes = append(causes, gs.markCause(k))
		p.choices = append(p.choices, sceneChoice{id: fmt.Sprintf("mark-%d", k), label: k.name(), note: k.cost() + "\n" + gs.markCover(k), do: func() { gs.takeMark(i, k) }})
	}
	p.lines = append(p.lines, strings.Join(causes, " "))
	return p
}

var birthdayToasts = [decades]string{
	"“Thirty, Captain! The cook found a bottle and the hands found a song. Most of it’s even the right words.”",
	"“Forty, Captain. There’s a cake, of sorts. I’d eat around the middle.”",
	"“Fifty! Half the hands weren’t born when you first put to sea. They’ve asked for a story.”",
}

var markWords = [decades]string{
	"",
	"“You came up that ladder slowly today. Nobody else saw. Tell me what hurts and we’ll work around it.”",
	"“You don’t have to do all of it yourself any more. That’s what we’re here for.”",
	"“Sixty, Captain! The hands drew lots to carry your sea chest. The loser won, if you take my meaning.”",
}

func (g gift) name() string {
	return [...]string{"", "A weather eye", "A known face", "The patience to teach", "A steady voice", "An old friend", "A long memory"}[g]
}

func (k mark) name() string {
	return [...]string{"", "A bad knee", "Dim eyes", "An old fever"}[k]
}

func (gs *GameState) giftNote(g gift) string {
	c := &gs.company
	switch g {
	case weatherEye:
		return fmt.Sprintf("You see which way the wind will turn\nup to %s before it does.", economy.CountDays(economy.Days(gs.sailingCfg.WindDriftTicks)))
	case knownFace:
		return fmt.Sprintf("Merchant captains you haven’t met yet start at\n+%d regard. At +20 they’re your friends.", knownRegard)
	case teacher:
		return "Your hands gain experience 25% faster.\nEvery fourth lesson at work teaches an officer twice."
	case steadyVoice:
		calm := *c
		calm.Profile.Decades[1].Gift = steadyVoice
		return fmt.Sprintf("A hungry month or a missed payday\ncosts %d morale instead of %d.", calm.hardship(), c.hardship())
	case oldFriend:
		who := "You have no friend that close yet."
		if name := gs.closeFriend(); name != "" {
			who = name + " would write today."
		}
		return fmt.Sprintf("Once a year, a captain at +%d regard writes with today’s\nprices at %d ports. %s", closeRegard, friendPorts, who)
	case longMemory:
		return "Mark a port on your chart to see\nwhat it usually runs short of."
	}
	return ""
}

// giftLine is the same gift on the captain’s own page.
func (gs *GameState) giftLine(g gift) string {
	switch g {
	case weatherEye:
		return "You see which way the wind will turn before it does."
	case knownFace:
		return fmt.Sprintf("Merchant captains you meet for the first time start at +%d regard.", knownRegard)
	case teacher:
		return "Hands gain experience 25% faster. Every fourth lesson at work teaches an officer twice."
	case steadyVoice:
		return fmt.Sprintf("Hungry months and missed paydays cost %d morale, a third less than before.", gs.company.hardship())
	case oldFriend:
		return fmt.Sprintf("Once a year, a friend at +%d regard writes with prices at %d ports.", closeRegard, friendPorts)
	}
	return "Mark a port on your chart to see what it usually runs short of."
}

func (k mark) cost() string {
	switch k {
	case badKnee:
		return "You can’t lead a boarding yourself."
	case dimEyes:
		return fmt.Sprintf("You make out ships %d tiles later.", dimTiles)
	}
	return "Your own wounds heal at half the speed."
}

// markCover says who makes up for a mark today, or who would.
func (gs *GameState) markCover(k mark) string {
	h := gs.company.stepsIn(k)
	switch {
	case k == badKnee && h == nil:
		return "Any fit officer could, but you have none aboard."
	case k == badKnee:
		return h.Name + " will lead for you."
	case k == dimEyes && h == nil:
		return "A Navigator would spot them in time."
	case k == dimEyes:
		return h.Name + " spots them in time as Navigator."
	case h == nil:
		return "A Quartermaster would put that right."
	}
	return h.Name + " puts that right as Quartermaster."
}

// marksOffered puts a mark this life explains ahead of one that only comes
// with the years. Nobody gets the same mark twice.
func (gs *GameState) marksOffered() []mark {
	var out []mark
	for k := badKnee; k <= lastMark; k++ {
		if !gs.company.Profile.hasMark(k) {
			out = append(out, k)
		}
	}
	rank := func(k mark) int {
		if k != dimEyes && gs.markStory(k) == "" {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(out, func(a, b mark) int { return rank(a) - rank(b) })
	return out[:min(2, len(out))]
}

// markStory finds the cause in the captain’s own log, or returns nothing.
func (gs *GameState) markStory(k mark) string {
	for _, e := range gs.history {
		year := careerDate(e.Tick).Year
		switch {
		case k == badKnee && strings.HasPrefix(string(e.Event), "Boarded and took "):
			return fmt.Sprintf("Your knee has ached since you %s in %d.", strings.Replace(string(e.Event), "B", "b", 1), year)
		case k == oldFever && strings.HasPrefix(string(e.Event), "Hungry month"):
			return fmt.Sprintf("The fever from the hungry months of %d still comes back.", year)
		}
	}
	if k == oldFever && gs.company.Profile.Scars > 0 {
		return "The wound you left too long still brings a fever."
	}
	return ""
}

func (gs *GameState) markCause(k mark) string {
	if s := gs.markStory(k); s != "" {
		return s
	}
	switch k {
	case badKnee:
		return "Your knee complains on every ladder."
	case dimEyes:
		return "Years of glare off the water have tired your eyes."
	}
	return "A fever comes back whenever the nights turn damp."
}

func (gs *GameState) takeGift(i int, g gift) {
	m := &gs.company.Profile.Decades[i]
	if m.Gift != noGift || !slices.Contains(giftsAt[i], g) {
		return
	}
	m.Gift = g
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("At %d you relied on %s", decadeAge(i), lowerFirst(g.name())))})
	if !decadeTakes(i) {
		gs.setNotice(g.name() + " · " + gs.giftLine(g))
	}
}

func (gs *GameState) takeMark(i int, k mark) {
	m := &gs.company.Profile.Decades[i]
	if m.Mark != noMark || !decadeTakes(i) || gs.company.Profile.hasMark(k) {
		return
	}
	m.Mark = k
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("At %d you felt %s", decadeAge(i), lowerFirst(k.name())))})
	gs.setNotice(k.name() + " · " + k.cost() + " " + gs.markCover(k))
}

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }

// turnYears turns the captain’s page over to what the decades gave and took.
func (gs *GameState) turnYears() {
	switch gs.companyPage {
	case yearsPage:
		gs.companyPage = captainPage
	case captainPage:
		if reason := gs.yearsReason(); reason != "" {
			gs.setNotice(reason)
			return
		}
		gs.companyPage = yearsPage
	}
}

func (gs *GameState) yearsReason() string {
	if gs.company.Profile.Decades == ([decades]milestone{}) {
		if gs.captainAge() >= decadeAge(decades-1) {
			return "You took command too late in life to have much here."
		}
		return fmt.Sprintf("Your next decade is at %d.", max(firstDecade, (gs.captainAge()/10+1)*10))
	}
	return ""
}

// captainFoot is the same two buttons on both sides of the captain’s page.
func (gs *GameState) captainFoot() overlayRow {
	reason, label := gs.yearsReason(), "Your years (Y)"
	if gs.companyPage == yearsPage {
		reason, label = "", "Your record (Y)"
	}
	return overlayRow{buttons: []overlayAction{
		{label: label, style: btnInfo, minWidth: 190, disabled: reason != "", disabledReason: reason, do: gs.turnYears},
		{label: "Back (Esc)", style: btnGhost, minWidth: 190, do: gs.backFromCrew},
	}}
}

func (gs *GameState) yearsScreen() overlayScreen {
	c := &gs.company
	rows := []overlayRow{gs.captainCard(), {kind: rowSection, text: "What the years have given you"}}
	for i, m := range c.Profile.Decades {
		if m.Gift != noGift {
			rows = append(rows, overlayRow{height: 21, text: fmt.Sprintf("At %d, %s. %s", decadeAge(i), lowerFirst(m.Gift.name()), gs.giftLine(m.Gift))})
		}
	}
	if row, ok := gs.friendRow(); ok {
		rows = append(rows, row)
	}
	first := true
	for i, m := range c.Profile.Decades {
		if m.Mark == noMark {
			continue
		}
		if first {
			rows, first = append(rows, overlayRow{kind: rowSection, text: "What they have taken"}), false
		}
		rows = append(rows, overlayRow{height: 21, text: fmt.Sprintf("At %d, %s. %s %s", decadeAge(i), lowerFirst(m.Mark.name()), m.Mark.cost(), gs.markCover(m.Mark))})
	}
	rows = append(rows, gs.captainFoot())
	return overlayScreen{icon: hatIcon, title: "Your years", subtitle: "Captain " + c.Captain, rows: rows}
}
