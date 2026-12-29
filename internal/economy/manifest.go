package economy

import "strings"

// Good IDs are save indexes. Append new regular goods only. Coral Gate calls
// ammunition powder, and its stock, contracts and saves all use slot 1.
type Good int

const (
	GoodRum Good = iota
	GoodAmmunition
	GoodCloth
	GoodProvisions
	GoodTimber
	GoodSugar
	GoodMedicine
	GoodIndigo
	GoodCount = int(iota)

	GoodPowder = GoodAmmunition
)

var AllGoods = []Good{GoodRum, GoodAmmunition, GoodCloth, GoodProvisions, GoodTimber, GoodSugar, GoodMedicine, GoodIndigo}

// A space allows one unit on each axis. Long timbers run out of room
// first. Heavy cases of bottled medicine reach the weight limit first.
type dimensions struct{ weight, bulk int }

var goods = [GoodCount]struct {
	label string
	size  dimensions
}{
	GoodRum:        {"Rum", dimensions{1, 1}},
	GoodAmmunition: {"Ammunition", dimensions{1, 1}},
	GoodCloth:      {"Cloth", dimensions{1, 1}},
	GoodProvisions: {"Provisions", dimensions{1, 1}},
	GoodTimber:     {"Timber", dimensions{1, 2}},
	GoodSugar:      {"Sugar", dimensions{1, 1}},
	GoodMedicine:   {"Medicine", dimensions{2, 1}},
	GoodIndigo:     {"Indigo", dimensions{1, 1}},
}

func (g Good) Valid() bool { return g >= 0 && int(g) < GoodCount }

func (g Good) String() string { return strings.ToLower(g.Label()) }

func (g Good) Label() string {
	if !g.Valid() {
		return "?"
	}
	return goods[g].label
}

// Manifest is a copyable count of regular goods. The same layout is used
// for markets, ships, prizes and wrecks. Treasure and consignments will need
// their own identities and can contribute dimensions without adding rows.
type Manifest [GoodCount]int

func (m Manifest) Total() (n int) {
	for _, count := range m {
		n += count
	}
	return n
}

func (m Manifest) load() (d dimensions) {
	for i, n := range m {
		d.weight += n * goods[i].size.weight
		d.bulk += n * goods[i].size.bulk
	}
	return d
}

// Used is the larger of the two totals across the whole load.
func (m Manifest) Used() int {
	d := m.load()
	return max(d.weight, d.bulk)
}

// Fits returns how many more units of g can be loaded on a ship of this size.
func (m Manifest) Fits(g Good, capacity int) int {
	if !g.Valid() || capacity <= 0 {
		return 0
	}
	d, unit := m.load(), goods[g].size
	return max(0, min((capacity-d.weight)/unit.weight, (capacity-d.bulk)/unit.bulk))
}

// Pack previews a transfer in manifest order without changing either hold.
func (m Manifest) Pack(from Manifest, capacity int) (taken Manifest) {
	for g, n := range from {
		taken[g] = min(n, m.Fits(Good(g), capacity))
		m[g] += taken[g]
	}
	return taken
}
