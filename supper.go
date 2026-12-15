package main

import "fmt"

type supperChoice uint8

const (
	noSupper supperChoice = iota
	privateTable
	crewFeast
)

const feastMorale = 8

var supperStories = [...]string{
	earnShare:  "A customs man once hid in my hold. I’ll tell you how he got out.",
	chartLight: "Put that salt cellar here. I’ll show you where the reef turns.",
	supplyInn:  "This stew comes close to the one we served back at the inn.",
	supplyLoft: "See this tablecloth? It was my first attempt at a topsail.",
	findWreck:  "We toasted the crew. Let me tell you about the cook.",
	teachWatch: "Ask me how I ran aground on my first watch. Everyone else does.",
}

type sharedSupper struct {
	Captain int
	Choice  supperChoice
	Reply   personalReply
}

func (h *officer) validSupper(c *shipCompany) bool {
	s := h.Supper
	if s.Reply != undecided && (s.Reply > closeFriends || s.Choice != privateTable || !h.AmbitionDone || h.Profile.Age < 18) {
		return false
	}
	if s.Choice == noSupper {
		return s.Captain == 0
	}
	return h.FavorDone && s.Choice <= crewFeast && s.Captain != h.Home+1 && c.knownCaptain(s.Captain)
}

func (h *officer) affection(id int) int {
	if h.Supper.Choice != privateTable || h.Supper.Captain != id || h.Promise.betrayed(id) || h.afraidOf(id) {
		return 0
	}
	return h.friendshipStrength()
}

func (h *officer) friendshipStrength() int {
	if h.AmbitionDone {
		return 2
	}
	return 1
}

// A friend looks after the captain and receives the same care in return.
// Only the closest friend aboard contributes to the captain's recovery.
func (c *shipCompany) mealHealing(p *character) int {
	affection := 0
	for i := 0; i <= len(c.Companions); i++ {
		h := c.hero(i)
		if p == &h.Profile || p == &c.Profile {
			affection = max(affection, h.affection(c.Command.ID))
		}
	}
	return 10*c.recoveryRate() + 5*affection
}

func (h *officer) supperMemory(c *shipCompany) (string, string) {
	id := h.Supper.Captain
	name := c.bondName(id)
	if h.Supper.Choice == crewFeast {
		return "A feast with " + name, "We passed the dishes down the deck. Even the last watch sang."
	}
	title := "My friend · " + name
	if h.Supper.Reply == partners {
		if h.Promise.betrayed(id) {
			return "Love lost · " + name, "You broke your promise to the hands. I couldn’t stay."
		}
		if id != c.Command.ID {
			return "In memory of " + name, "I miss our walks on deck after the last watch."
		}
		if h.afraidOf(id) {
			return "My partner · " + name, "I still love you, but I need time to trust you again."
		}
		return "My partner · " + name, "We fell in love after the watch. We each recover +10 per meal."
	}
	if h.Supper.Reply == closeFriends {
		title = "Close friends · " + name
	}
	if h.Promise.betrayed(id) {
		return "A friendship lost · " + name, "I can’t forget the wages you promised."
	}
	if id != c.Command.ID {
		return title, "I still miss our talks after the watch."
	}
	if h.afraidOf(id) {
		return "Friendship strained · " + name, "I need to regain my confidence before we can help each other."
	}
	n := h.affection(id)
	return title, fmt.Sprintf("Affection +%d · We help each other recover (+%d per midnight meal).", n, 5*n)
}

func (gs *GameState) canInvite() bool {
	h := gs.company.hero(gs.heroIndex)
	return h.FavorDone && h.Supper.Choice == noSupper
}

func (gs *GameState) supperReason(choice supperChoice) string {
	h := gs.company.hero(gs.heroIndex)
	switch {
	case gs.stores.Food == 0:
		return "Need one unopened ration."
	case h.Profile.TreatBy != 0 || gs.company.Profile.TreatBy != 0:
		return "Treat serious wounds first (X)."
	case choice == crewFeast && gs.stores.Morale == 100:
		return "Crew morale is already full."
	case choice == privateTable && h.Promise.betrayed(gs.company.Command.ID):
		return "I remember your broken promise."
	case choice == privateTable && h.afraidOf(gs.company.Command.ID):
		return "I need to regain my confidence first."
	case choice == privateTable && h.trust(gs.company.Command.ID) < 2:
		return "I need +2 trust before we talk alone."
	}
	return ""
}

func (gs *GameState) shareSupper(choice supperChoice) {
	if gs.companyPage != supperPage || !gs.canInvite() || (choice != privateTable && choice != crewFeast) {
		return
	}
	if reason := gs.supperReason(choice); reason != "" {
		gs.setNotice(reason)
		return
	}
	h := gs.company.hero(gs.heroIndex)
	h.Supper = sharedSupper{Captain: gs.company.Command.ID, Choice: choice}
	gs.stores.Food--
	msg := h.Name + " and " + gs.company.Captain + " became friends"
	if choice == crewFeast {
		msg = h.Name + " shared supper with the crew"
		gs.moraleEvent(logEvent(msg), feastMorale, 0)
	} else {
		gs.record(logEntry{Event: logEvent(msg)})
	}
	gs.setNotice(msg)

	gs.companyPage = bondsPage
	gs.bondPage = 0
}

func (gs *GameState) supperScreen() overlayScreen {
	h := gs.company.hero(gs.heroIndex)
	after := gs.mealsFrom(gs.company.aboardHands(), max(0, gs.stores.Food-1))
	supplies := fmt.Sprintf("The crew will have %s left.", mealCount(after))
	if gs.stores.Food == 0 {
		supplies = "No unopened ration · Restock in Supplies"
	} else if after == 0 {
		supplies = "Too little food left for tonight’s meal"
	}
	option := func(choice supperChoice, icon menuIcon, title, detail, label string) overlayRow {
		reason := gs.supperReason(choice)
		if reason != "" {
			detail = reason
		}
		return overlayRow{kind: rowCallout, icon: icon, text: title, subtext: detail, buttons: []overlayAction{{label: label, style: btnInfo, disabled: reason != "", disabledReason: reason, do: func() { gs.shareSupper(choice) }}}}
	}
	bonus := 5 * h.friendshipStrength()
	return overlayScreen{title: "Supper", subtitle: h.Name, rows: []overlayRow{
		{kind: rowSection, text: "Supper    " + supplies},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: "I’ve saved you a seat, Captain.", subtext: supperStories[h.goal()]},
		option(privateTable, lanternIcon, "Stay and talk", fmt.Sprintf("Become friends. Your midnight meals restore up to %d extra health.", bonus), "Together (1)"),
		option(crewFeast, mugIcon, "Invite the whole watch", fmt.Sprintf("Crew morale %d → %d now.", gs.stores.Morale, min(100, gs.stores.Morale+feastMorale)), "Feast (2)"),
		{text: "You can accept this invitation only once. Either choice uses one ration."},
		{text: "Only your closest friend aboard improves your recovery. Fulfilling their ambition raises the bonus to 10 health."},
		{buttons: []overlayAction{{label: "Decide later (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}
