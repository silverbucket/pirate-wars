package main

type personalReply uint8

const (
	undecided personalReply = iota
	partners
	closeFriends
)

var watchStories = [...]string{
	earnShare:  "I can afford my own ship now. I still look for you on deck.",
	chartLight: "I finished the chart. All my routes lead back to you.",
	supplyInn:  "The inn has a full cellar again. Come see it with me?",
	supplyLoft: "The loft is open. I saved you the window seat by the harbour.",
	findWreck:  "We found the wreck. You stayed while I read out every name.",
	teachWatch: "The new watch can sail without us. Walk the deck with me?",
}

var homeStories = [...]string{
	earnShare:  "You buy a little cutter together and sail where the wind takes you.",
	chartLight: "Together you chart a safe passage through the outer reefs.",
	supplyInn:  "You make your home above the family inn, facing the harbour.",
	supplyLoft: "The two of you raise a new sign over the sail loft.",
	findWreck:  "Every year you row out together to lay flowers over the wreck.",
	teachWatch: "You teach the harbour pilots together, one watch at a time.",
}

func (h *officer) partnerOf(id int) bool {
	return h.Supper.Reply == partners && h.Supper.Captain == id && !h.Promise.betrayed(id)
}

// A posting to the sloop or a command of their own keeps the relationship.
func (c *shipCompany) partner() *officer {
	for i := 0; i <= len(c.Companions); i++ {
		if h := c.hero(i); h.partnerOf(c.Command.ID) {
			return h
		}
	}
	if c.Away.partnerOf(c.Command.ID) {
		return &c.Away
	}
	if c.Former.Hero.partnerOf(c.Command.ID) {
		return &c.Former.Hero
	}
	return nil
}

func (c *shipCompany) wantsToTalk(h *officer) bool {
	return h.Supper.Reply == undecided && h.affection(c.Command.ID) == 2 &&
		h.Profile.Age >= 18 && c.Profile.Age >= 18 && h.Profile.TreatBy == 0 && c.Profile.TreatBy == 0 &&
		h.trust(c.Command.ID) >= 3 && c.partner() == nil
}

func (gs *GameState) openConversation() {
	if gs.companyPage != bondsPage || gs.sheetOpen {
		return
	}
	if gs.canInvite() {
		gs.companyPage = supperPage
	} else if gs.company.wantsToTalk(gs.company.hero(gs.heroIndex)) {
		gs.companyPage = talkPage
	}
}

func (gs *GameState) replyAfterWatch(reply personalReply) {
	if gs.companyPage != talkPage || (reply != partners && reply != closeFriends) {
		return
	}
	c := &gs.company
	h := c.hero(gs.heroIndex)
	if !c.wantsToTalk(h) {
		return
	}
	h.Supper.Reply = reply
	msg := c.Captain + " and " + h.Name + " chose to stay friends"
	if reply == partners {
		msg = c.Captain + " and " + h.Name + " fell in love"
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
	gs.companyPage = bondsPage
	gs.bondPage = 0
}

func (gs *GameState) talkScreen() overlayScreen {
	h := gs.company.hero(gs.heroIndex)
	return overlayScreen{title: "After the watch", subtitle: h.Name, rows: []overlayRow{
		{kind: rowSection, text: "A quiet moment with " + gs.company.Captain},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: "There’s something I’d like to tell you.", subtext: watchStories[h.goal()]},
		{text: "I’ve fallen for you. Do you feel the same way?"},
		{kind: rowCallout, icon: sunIcon, text: "I love you too.", subtext: "Become partners and plan a future together.", buttons: []overlayAction{{label: "Partners (1)", style: btnInfo, do: func() { gs.replyAfterWatch(partners) }}}},
		{kind: rowCallout, icon: anchorIcon, text: "You’re a dear friend.", subtext: "Keep your friendship. I won’t ask again.", buttons: []overlayAction{{label: "Friends (2)", style: btnInfo, do: func() { gs.replyAfterWatch(closeFriends) }}}},
		{text: "Either answer keeps your trust and recovery bonuses."},
		{buttons: []overlayAction{{label: "Decide later (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}

func (c *shipCompany) partnerEnding(h *officer) overlayRow {
	line := homeStories[h.goal()]
	switch {
	case h == &c.Former.Hero:
		line = "Your partner still sails. You meet on the quay between voyages."
	case h == &c.Away:
		line = "You keep a lantern lit for the sloop that will bring your partner home."
	case h.afraidOf(c.Command.ID):
		line = "You put the ship behind you. Trust will take longer to mend."
	}
	return overlayRow{kind: rowCallout, icon: sunIcon, text: "Life with " + h.Name, subtext: line}
}
