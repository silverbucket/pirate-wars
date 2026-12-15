package main

import "fmt"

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

func (c *shipCompany) watchPenalty(ready int) int {
	return 8 * max(0, c.fullWatch()-ready)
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
	row := overlayRow{kind: rowCallout, icon: wheelIcon, text: "Geared capstan", subtext: "Full speed with 6 ready instead of 8 · Berths 18 → 12"}
	if gs.company.Capstan {
		row.text = "Geared capstan fitted · 6 ready for full speed"
		row.subtext = "Remove without refund · 18 berths · Need 8 ready"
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
