package game

// Memories refer to people, even after they change posts or leave the ship.
func (c *shipCompany) bondName(id int) string {
	if id == c.Command.ID {
		return c.Captain
	}
	if h := c.person(id); h != nil {
		return h.Name
	}
	for _, e := range c.Memorial {
		if e.Home+1 == id {
			return e.Name
		}
	}
	return "Unknown sailor"
}

var personalStories = [...]string{
	earnShare:  "I used to sail without lights. Now I want a ship in my own name.",
	chartLight: "I know those reefs by sound. I want the next pilot to have a chart.",
	supplyInn:  "My family kept a room for me. I want to keep the inn open.",
	supplyLoft: "I’ve mended sails in the rain. Give me a dry loft and a good needle.",
	findWreck:  "We never found the ship. I still know every name on the roll.",
	teachWatch: "Someone taught me to read a tide. It’s my turn to pass it on.",
}

func (gs *GameState) bondEntries(h *officer) []overlayRow {
	c := &gs.company
	var entries []overlayRow
	add := func(icon menuIcon, title, detail string) {
		entries = append(entries, overlayRow{kind: rowCallout, height: 66, icon: icon, text: title, subtext: detail})
	}
	portrait := func(id int) menuIcon { return portraitIcon + menuIcon(gs.face(id)) }
	if !h.AmbitionDone {
		add(bookIcon, h.Background+" · "+h.Ambition, personalStories[h.goal()])
	}
	favor, _ := h.favor()
	if h.FavorDone {
		add(mugIcon, favor+" · Favor complete", h.ambitionText())
	} // Until then the page shows the request with its own button.
	if h.AmbitionDone {
		story := homecomings[h.goal()]
		switch h.Homecoming {
		case personalLegacy:
			add(bookIcon, "For myself · +1 XP", story.personal)
		case publicLegacy:
			add(anchorIcon, "For the town · +1 standing", story.public)
		default:
			line := gs.homecomingReason(h)
			if line == "" {
				line = story.question
			}
			add(anchorIcon, "Homecoming · Final chapter", line)
		}
	}
	if h.Supper.Choice != noSupper {
		title, line := h.supperMemory(c)
		add(portrait(h.Supper.Captain), title, line)
	}
	if h.Vouched {
		p := h.Promise
		switch p.State {
		case promised:
			add(purseIcon, "My word to the hands", gs.promiseDetail(h))
		case respected, resented:
			title := "Kept the promise · " + c.bondName(p.Captain)
			line := "The hands got their wages. I still respect that captain."
			if p.State == resented {
				title = "Broke the promise · " + c.bondName(p.Captain)
				line = "I vouched for that captain. The hands went unpaid."
			}
			if p.Captain == c.Command.ID {
				line = gs.promiseDetail(h)
			}
			add(portrait(p.Captain), title, line)
		default:
			add(purseIcon, "I stood up for the captain", "I can only give the crew my word once.")
		}
	}
	if h.Profile.Scars > 0 {
		add(anchorIcon, "My scars", "A wound went untreated for a month. I’ll carry that for good.")
	}
	for id, treated := range h.CaredBy {
		if !treated {
			continue
		}
		detail := "I’ll remember that kindness."
		if id == c.Command.ID {
			detail = "I think more of my captain for it. Care counts once (+10)."
		} else if c.Former.Hero.Name != "" && id == c.Former.Hero.Home+1 {
			detail = "We sail apart now, but I remember who stood by me."
		} else if !c.fallen(id - 1) {
			detail = "If they take command, they start with my regard (+10)."
		}
		add(portrait(id), "Treated my wounds · "+c.bondName(id), detail)
	}
	if h.Sponsored {
		add(purseIcon, "My first day · +1 XP", recruitStories[h.goal()].memory)
	}
	if h.Mentor != "" {
		add(wheelIcon, "My mentor · "+h.Mentor, "I learned my trade on the watch before earning a post.")
	}
	return entries
}
