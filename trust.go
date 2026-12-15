package main

import "fmt"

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
	for i := 0; i <= len(c.Companions); i++ {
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

func (o officer) trustSummary(id int) string {
	summary := fmt.Sprintf("%s · Trust %+d · Favor +%d · Pay %+d", o.trustLabel(id), o.trust(id), o.favorTrust(), o.PayTrust)
	if o.AmbitionDone {
		summary += " · Goal +1"
	}
	if o.CaredBy[id] {
		summary += " · Care +1"
	}
	return summary
}

func (c *shipCompany) trustDetail(h *officer) string {
	for i := 0; i <= len(c.Companions); i++ {
		other := c.hero(i)
		if h.CaredBy[other.Home+1] {
			return other.Name + " treated my wounds · +1 trust if captain"
		}
	}
	return "First officer · At +3 trust, +2 payday morale. At −3, −2 morale."
}
