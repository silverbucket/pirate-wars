package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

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
	if h.Supper.Choice != privateTable || h.Supper.Captain != id || h.Promise.betrayed(id) {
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
	for i := range c.Officers {
		h := c.hero(i)
		if p == &h.Profile || p == &c.Profile {
			affection = max(affection, h.affection(c.Command.ID))
		}
	}
	heals := 10*c.recoveryRate() + 5*affection
	if p == &c.Profile && c.suffers(oldFever) {
		heals /= 2
	}
	return heals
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
		return "My partner · " + name, "We fell in love after the watch. We each recover +10 a month."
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
	n := h.affection(id)
	return title, fmt.Sprintf("Affection +%d · We help each other recover (+%d a month).", n, 5*n)
}

func (gs *GameState) canInvite() bool {
	h := gs.company.hero(gs.heroIndex)
	return h.FavorDone && h.Supper.Choice == noSupper
}

func (gs *GameState) supperReason(choice supperChoice) string {
	h := gs.company.hero(gs.heroIndex)
	switch {
	case gs.rations() == 0:
		return "Need one unopened ration."
	case h.Profile.TreatBy != 0 || gs.company.Profile.TreatBy != 0:
		return "Treat serious wounds first (X)."
	case choice == crewFeast && gs.stores.Morale == 100:
		return "Crew morale is already full."
	case choice == privateTable && h.Promise.betrayed(gs.company.Command.ID):
		return "I remember your broken promise."
	case choice == privateTable && gs.company.regard(h) < talksAt:
		return fmt.Sprintf("We can talk alone when my regard for you reaches +%d.", talksAt)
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
	gs.changeRations(-1)
	msg := h.Name + " and " + gs.company.Captain + " became friends"
	if choice == crewFeast {
		msg = h.Name + " shared supper with the crew"
		gs.moraleEvent(logEvent(msg), feastMorale, 0)
	} else {
		gs.record(logEntry{Event: logEvent(msg)})
	}
	gs.setNotice(msg)

	gs.companyPage = personPage
	gs.storyPage = 0
}

func (gs *GameState) supperScreen() overlayScreen {
	h := gs.company.hero(gs.heroIndex)
	after := gs.mealsFrom(gs.galleyHands(), max(0, gs.rations()-1))
	supplies := fmt.Sprintf("You’ll have enough food for %s afterward.", economy.CountMonths(after))
	if gs.rations() == 0 {
		supplies = "You have none left. Buy provisions at the market."
	} else if after == 0 {
		supplies = "You won’t have enough food left for next month."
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
		{kind: rowSection, text: "Supper costs one ration. " + supplies},
		{kind: rowSpeaker, height: 222, speaker: &sceneSpeaker{portrait: gs.shipmateFace(h), name: h.Name, role: sentence(h.yourPost()), words: "“I’ve saved you a seat, Captain. " + supperStories[h.goal()] + "”"}},
		option(privateTable, lanternIcon, "Just the two of us", fmt.Sprintf("Become friends. You recover up to %d extra health each fed month.", bonus), "Stay and talk"),
		option(crewFeast, mugIcon, "Supper with the whole watch", fmt.Sprintf("Crew morale %d → %d now.", gs.stores.Morale, min(100, gs.stores.Morale+feastMorale)), "Invite them"),
		{text: "You can accept this invitation only once."},
		{text: "Only your closest friend aboard improves your recovery. Fulfilling their ambition raises the bonus to 10 health."},
		{buttons: []overlayAction{{label: "Decide later (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}
