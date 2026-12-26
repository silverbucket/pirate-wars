package main

import (
	"fmt"
	"math"
)

const (
	capstanPrice  = 8
	capstanBerths = 12
)

func (c *shipCompany) berths() int {
	if c.Capstan {
		return capstanBerths
	}
	return maxHands
}

func (c *shipCompany) fullWatch() int {
	if c.Capstan {
		return 6
	}
	return 8
}

// sailFactor follows the plan: sail hands over the hull's minimum. One hand
// can always bring the ship home.
func (c *shipCompany) sailFactor(ready int) float64 {
	return min(1, float64(max(1, ready))/float64(c.fullWatch()))
}

func (c *shipCompany) watchPenalty(ready int) int {
	return int(math.Round(100 * (1 - c.sailFactor(ready))))
}

func (gs *GameState) capstanReason() string {
	if gs.company.Hands > capstanBerths {
		return fmt.Sprintf("%d hands on payroll · Only %d berths after fitting.", gs.company.Hands, capstanBerths)
	}
	return gs.purchaseReason(capstanPrice)
}

func (gs *GameState) refitCapstan(fit bool) {
	c := &gs.company
	if gs.dockTown == nil || gs.dockPage != dockPageShipwright || c.Capstan == fit {
		return
	}
	if fit {
		if reason := gs.capstanReason(); reason != "" {
			gs.setNotice(reason)
			return
		}
		gs.hold.Gold -= capstanPrice
		gs.record(logEntry{Event: "Fitted geared capstan", Gold: -capstanPrice})
	} else {
		gs.record(logEntry{Event: "Restored standard rigging"})
	}
	c.Capstan = fit
	gs.setNotice(fmt.Sprintf("%d berths · %d ready for full speed", c.berths(), c.fullWatch()))
}

func (gs *GameState) capstanRow() overlayRow {
	row := overlayRow{kind: rowCallout, icon: wheelIcon, text: "Geared capstan", subtext: fmt.Sprintf("Reach full speed with 6 fit hands instead of 8. Room for hands drops from %d to %d.", maxHands, capstanBerths)}
	if gs.company.Capstan {
		row.text = "Geared capstan fitted"
		row.subtext = fmt.Sprintf("6 fit hands give full speed. Removing it needs 8, but makes room for %d. No refund.", maxHands)
		row.buttons = []overlayAction{{label: "Remove (Y)", do: func() { gs.refitCapstan(false) }}}
	} else {
		reason := gs.capstanReason()
		if reason != "" {
			row.subtext = reason
		}
		row.buttons = []overlayAction{{label: fmt.Sprintf("Fit %dg (W)", capstanPrice), style: btnInfo, disabled: reason != "", disabledReason: reason, do: func() { gs.refitCapstan(true) }}}
	}
	return row
}
