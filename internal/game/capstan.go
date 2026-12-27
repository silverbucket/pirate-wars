package game

import (
	"fmt"
	"math"
	"pirate-wars/internal/ship"
)

const (
	capstanPrice  = 8
	capstanBerths = 12
)

func (c *shipCompany) berths() int {
	return hullBerths(c.hull, c.Capstan)
}

func (c *shipCompany) fullWatch() int {
	return hullWatch(c.hull, c.Capstan)
}

// sailFactor follows the plan: sail hands over the hull's minimum. One hand
// can always bring the ship home. A ship bigger than a sloop follows the rule
// for the ships you took, so taking command of one never slows her.
func (c *shipCompany) sailFactor(ready int) float64 {
	share := min(1, float64(max(1, ready))/float64(c.fullWatch()))
	if c.hull != ship.Sloop {
		return leastCrew + (1-leastCrew)*share
	}
	return share
}

func (c *shipCompany) watchPenalty(ready int) int {
	return int(math.Round(100 * (1 - c.sailFactor(ready))))
}

func (gs *GameState) capstanReason() string {
	c := &gs.company
	if room := hullBerths(c.hull, true); c.aboardHands() > room {
		return fmt.Sprintf("%d hands aboard · Only %d berths after fitting.", c.aboardHands(), room)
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
	hull := gs.company.hull
	row := overlayRow{kind: rowCallout, icon: wheelIcon, text: "Geared capstan", subtext: fmt.Sprintf("Reach full speed with %d fit hands instead of %d. Room for hands drops from %d to %d.", hullWatch(hull, true), hullWatch(hull, false), hullBerths(hull, false), hullBerths(hull, true))}
	if gs.company.Capstan {
		row.text = "Geared capstan fitted"
		row.subtext = fmt.Sprintf("%d fit hands give full speed. Removing it needs %d, but makes room for %d. No refund.", hullWatch(hull, true), hullWatch(hull, false), hullBerths(hull, false))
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
