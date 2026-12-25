package main

// Wages only count while the hero is aboard. Their personal favor
// remains part of the relationship even after a change of duty.
func (o officer) favorTrust() int {
	if o.FavorDone {
		return 2
	}
	return 0
}

func (o officer) trust(id int) int {
	score := o.PayTrust + o.favorTrust()
	if o.AmbitionDone {
		score++
	}
	if o.CaredBy[id] {
		score++
	}
	return score
}

func (c *shipCompany) rememberPay(delta int) {
	for i := range c.Officers {
		h := c.hero(i)
		h.PayTrust = max(-5, min(3, h.PayTrust+delta))
	}
}

func (o officer) trustMorale(id int) int {
	switch {
	case o.trust(id) >= 3:
		return 2
	case o.trust(id) <= -3:
		return -2
	}
	return 0
}

func (o officer) trustLabel(id int) string {
	if o.Promise.betrayed(id) {
		return "Betrayed"
	}
	switch o.trustMorale(id) {
	case 2:
		return "Loyal"
	case -2:
		return "Resentful"
	}
	if o.trust(id) < 0 {
		return "Wary"
	}
	if o.trust(id) > 0 {
		return "Friendly"
	}
	return "Neutral"
}

// trustReason is the strongest memory behind the word on the sheet.
func (o officer) trustReason(id int) string {
	switch {
	case o.Promise.betrayed(id):
		return "You broke your word to the hands."
	case o.PayTrust < 0 && o.trust(id) <= 0:
		return "They remember the missed pay."
	case o.AmbitionDone:
		return "You helped them get what they wanted."
	case o.CaredBy[id]:
		return "You tended their wounds."
	case o.FavorDone:
		return "You helped when they asked."
	case o.PayTrust > 0:
		return "You pay on time."
	}
	return "Help them and pay on time to earn their trust."
}
