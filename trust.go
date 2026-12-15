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

func (o officer) trust() int {
	score := o.PayTrust + o.favorTrust()
	if o.AmbitionDone {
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

func (o officer) trustMorale() int {
	switch {
	case o.trust() >= 3:
		return 2
	case o.trust() <= -3:
		return -2
	}
	return 0
}

func (o officer) trustLabel() string {
	switch o.trustMorale() {
	case 2:
		return "Loyal"
	case -2:
		return "Resentful"
	}
	if o.trust() < 0 {
		return "Wary"
	}
	if o.trust() > 0 {
		return "Friendly"
	}
	return "Neutral"
}

func (o officer) trustSummary() string {
	summary := fmt.Sprintf("%s · Trust %+d · Favor +%d · Pay %+d", o.trustLabel(), o.trust(), o.favorTrust(), o.PayTrust)
	if o.AmbitionDone {
		summary += " · Goal +1"
	}
	return summary
}
