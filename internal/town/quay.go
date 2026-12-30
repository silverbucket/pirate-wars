package town

import "pirate-wars/internal/economy"

// A facility keeps its site through a lean spell.
type Facility uint8

const (
	Landing Facility = iota
	Developed
	Idle

	SeasonMonths = 6
	ShortMonths  = 4
	SupplyMonths = 3
	SupplyLot    = 5
	ExtraStorage = 8
	ExtraLoad    = 5
)

// Facilities is also what a visiting captain sees. Older books used
// "Quay" for the combined storage and loading allowance.
type Facilities struct {
	Warehouse  Facility `json:",omitempty"`
	Quay       Facility `json:"LoadingQuay,omitempty"`
	DeepQuay   Facility `json:",omitempty"`
	Boatyard   Facility `json:",omitempty"`
	Shipyard   Facility `json:",omitempty"`
	LegacyQuay Facility `json:"Quay,omitempty"`
}

func (f Facilities) Current(deep bool) Facilities {
	if f.LegacyQuay != Landing {
		f.Warehouse, f.Quay = f.LegacyQuay, f.LegacyQuay
		if deep {
			f.DeepQuay = f.LegacyQuay
		}
		f.LegacyQuay = Landing
	}
	return f
}

func (f Facilities) Valid(deep bool) bool {
	if f.LegacyQuay != Landing {
		return f.LegacyQuay <= Idle && f == (Facilities{LegacyQuay: f.LegacyQuay})
	}
	return max(f.Warehouse, f.Quay, f.DeepQuay, f.Boatyard, f.Shipyard) <= Idle &&
		(deep || f.DeepQuay == Landing && f.Shipyard == Landing)
}

// Opening figures are stock after production and consumption, before
// any ship has traded in the new month. The export is never consumed
// here and the staple is never produced here.
type Harbour struct {
	Facilities
	Opening, ExportOpening          int
	Months, Supplied, Loaded, Short int
	PreviousGood, PreviousBad       bool
	PreviousBusy, PreviousQuiet     bool
}

func (h Harbour) Valid() bool {
	return h.Facilities.Valid(true) && h.Opening >= 0 && h.ExportOpening >= 0 && h.Months >= 0 && h.Months < SeasonMonths &&
		h.Supplied >= 0 && h.Supplied <= h.Months && h.Short >= 0 && h.Short <= h.Months-h.Supplied &&
		h.Loaded >= 0 && h.Loaded <= h.Months && !(h.PreviousBusy && h.PreviousQuiet) && !(h.PreviousGood && h.PreviousBad)
}

func (t *Town) StillNeeded() int {
	return max(0, SupplyLot-(t.market.Stock(t.Industry().Demand)-t.Harbour.Opening))
}

func (t *Town) StillToLoad() int {
	return max(0, SupplyLot-(t.Harbour.ExportOpening-t.market.Stock(t.Industry().Product)))
}

func (t *Town) SettleMonth(cfg economy.Config, campaign bool) {
	h := &t.Harbour
	if t.StillNeeded() == 0 {
		h.Supplied++
	} else if t.market.Stock(t.Industry().Demand) < SupplyLot {
		h.Short++
	}
	if t.StillToLoad() == 0 {
		h.Loaded++
	}
	h.Months++
	if h.Months == SeasonMonths {
		h.finishSeason(t.Deep())
	}
	t.advanceMarket(cfg, campaign)
	h.Opening = t.market.Stock(t.Industry().Demand)
	h.ExportOpening = t.market.Stock(t.Industry().Product)
}

func reopen(f *Facility, active, stalled bool) {
	switch {
	case stalled && *f == Developed:
		*f = Idle
	case active && *f == Idle:
		*f = Developed
	}
}

func (h *Harbour) finishSeason(deep bool) {
	good, bad := h.Supplied >= SupplyMonths, h.Short >= ShortMonths
	busy, quiet := h.Loaded >= SupplyMonths, h.Loaded == 0
	starved, deserted := bad && h.PreviousBad, quiet && h.PreviousQuiet
	reopen(&h.Warehouse, good, starved)
	reopen(&h.Boatyard, good, starved)
	reopen(&h.Quay, busy, deserted)
	reopen(&h.DeepQuay, busy, deserted)
	reopen(&h.Shipyard, good && busy, starved || deserted)

	// A town funds one new project per review. Either path can start
	// first. Restoring an existing service doesn't use the building slot.
	supplied, shipping := good && h.PreviousGood, busy && h.PreviousBusy
	switch {
	case supplied && h.Warehouse == Landing:
		h.Warehouse = Developed
	case shipping && h.Quay == Landing:
		h.Quay = Developed
	case supplied && h.Boatyard == Landing:
		h.Boatyard = Developed
	case deep && shipping && h.DeepQuay == Landing:
		h.DeepQuay = Developed
	case deep && good && busy && h.Boatyard == Developed && h.DeepQuay == Developed && h.Shipyard == Landing:
		h.Shipyard = Developed
	}
	h.PreviousGood, h.PreviousBad = good, bad
	h.PreviousBusy, h.PreviousQuiet = busy, quiet
	h.Months, h.Supplied, h.Short, h.Loaded = 0, 0, 0, 0
}
