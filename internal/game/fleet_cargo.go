package game

import (
	"fmt"
	"image"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
)

// Empty ship IDs mean the flagship. Save instructions, never extra copies
// of the holds. Replay against the actual ships on load and on confirmation.
type cargoMove struct {
	From, To string
	Good     economy.Good
	Seal     bool
}

type cargoPlan struct {
	fromShips bool                      // Back returns to Your ships when the list opened there.
	Crew      map[string]int            `json:",omitempty"`
	roster    int                       // One-based page of the temporary ship list.
	Target    string                    `json:",omitempty"`
	Source    string                    `json:",omitempty"`
	Sorting   bool                      `json:",omitempty"`
	Orders    map[string]npc.CargoOrder `json:",omitempty"`
	Moves     []cargoMove               `json:",omitempty"`
}

type fleetHold struct {
	deckCrew
	id, name string
	vessel   ship.Ship
	before   int
	hold     economy.CargoHold
	order    npc.CargoOrder
	prize    *prizeShip
}

// Include incoming loot in both weight and bulk without mixing it with
// goods that can already be transferred between the two ships.
func (h *fleetHold) projected() (economy.Manifest, int) {
	m := h.hold.Manifest()
	for g, n := range h.order.Goods {
		m[g] += n
	}
	room := h.hold.Capacity() - h.hold.Reserved()
	if h.order.Seal {
		room--
	}
	return m, room
}

func (h *fleetHold) free() int {
	m, room := h.projected()
	return max(0, room-m.Used())
}
func (h *fleetHold) fits(g economy.Good) int {
	m, room := h.projected()
	return m.Fits(g, room)
}
func (h *fleetHold) guarded() bool { return h.hold.Parcel.Space() != 0 || h.order.Seal }

type cargoFleet []*fleetHold

func (f cargoFleet) get(id string) *fleetHold {
	for _, h := range f {
		if h.id == id {
			return h
		}
	}
	return nil
}

func (p *prizeShip) cargoView() *fleetHold {
	c := economy.NewCargoHold(p.hold())
	c.Parcel = p.Parcel
	c.OpenCrate = p.Vessel.OpenRounds > 0
	for _, g := range economy.AllGoods {
		c.Set(g, p.Cargo[g])
		c.SetStolen(g, p.Stolen[g])
	}
	crew := deckCrew{fit: p.Hands, watch: p.watch(), maxFit: p.berths()}
	if p.atSea() {
		crew.keep = 1
	}
	return &fleetHold{deckCrew: crew, id: p.ID, name: p.Name, vessel: p.Vessel, before: c.Used(), hold: c, prize: p}
}

func (gs *GameState) nearbyHolds() cargoFleet {
	name := gs.flagName
	if name == "" {
		name = "Your flagship"
	}
	c := &gs.company
	crew := deckCrew{fit: c.readyHands(), watch: c.fullWatch(), maxFit: c.berths() - c.Wounded - c.Sick, keep: 1}
	f := cargoFleet{{deckCrew: crew, name: name, vessel: gs.flagship, before: gs.hold.Cargo.Used(), hold: gs.hold.Cargo, order: gs.scene.Order}}
	for _, p := range gs.prizes {
		if !gs.alongside(p) {
			continue
		}
		h := p.cargoView()
		h.order = gs.scene.Orders[p.ID]
		f = append(f, h)
	}
	return f
}

// Rearrangement only moves existing cargo. A selected merchant crate
// reserves room until it is returned on the Leave / Take page.
func (gs *GameState) plannedHolds() cargoFleet {
	f := gs.nearbyHolds()
	s := &gs.scene
	if f.get(s.Target) == nil || f.get(s.Source) == nil || s.Sorting && s.Source == s.Target {
		return nil
	}
	if !f.planCrew(s) {
		return nil
	}
	for id := range s.Orders {
		if id == "" || f.get(id) == nil {
			return nil
		}
	}
	for _, m := range s.Moves {
		a, b := f.get(m.From), f.get(m.To)
		if a == nil || b == nil || a == b || b.hold.FreeSpace() < 1 {
			return nil
		}
		if m.Seal {
			if !a.hold.Parcel.MoveTo(&b.hold.Parcel, b.hold.FreeSpace()) {
				return nil
			}
		} else {
			n, hot := a.hold.Unload(m.Good, 1)
			if n != 1 {
				return nil
			}
			if added, _ := b.hold.Load(m.Good, n, hot); added != n {
				return nil
			}
		}
	}
	return f
}

func (f cargoFleet) commit(gs *GameState) {
	gs.dropLost()
	for _, h := range f {
		p := h.prize
		if p == nil {
			// A crate moved away and back never left. Stolen ones aren't yours to count.
			was := gs.hold.Cargo
			for g, n := range was.Bought() {
				good := economy.Good(g)
				left := was.Amount(good) - was.Stolen(good) - h.hold.Amount(good) + h.hold.Stolen(good)
				h.hold.SetBought(good, n-max(0, left))
			}
			gs.hold.Cargo = h.hold
			gs.trackLetterCargo()
			continue
		}
		p.Hands = h.fit
		p.Parcel = h.hold.Parcel
		for _, g := range economy.AllGoods {
			p.Cargo[g], p.Stolen[g] = h.hold.Amount(g), h.hold.Stolen(g)
		}
		gs.checkSaleLoad(p)
	}
	gs.movedOut()
	gs.tookAboard()
	gs.countPrizeHands()
	gs.checkContrabandLot()
}

func (s *scene) setOrder(o npc.CargoOrder) {
	if s.Target == "" {
		s.Order = o
		return
	}
	if o.Size() == 0 {
		delete(s.Orders, s.Target)
		return
	}
	if s.Orders == nil {
		s.Orders = make(map[string]npc.CargoOrder)
	}
	s.Orders[s.Target] = o
}

func (s *scene) totalOrder() npc.CargoOrder {
	o := s.Order
	for _, p := range s.Orders {
		for i, q := range p.Goods {
			o.Goods[i] += q
		}
		o.Seal = o.Seal || p.Seal
	}
	return o
}

func (gs *GameState) switchHold(left bool, step int) {
	f := gs.nearbyHolds()
	s := &gs.scene
	active, other := &s.Target, &s.Source
	if left {
		active, other = other, active
	}
	i := slices.Index(f, f.get(*active))
	for range f {
		i = (i + step + len(f)) % len(f)
		if !s.Sorting || f[i].id != *other {
			*active = f[i].id
			return
		}
	}
}

const cargoScene sceneKind = "fleetCargo"

// Looking over the crew and cargo gives no order until the captain confirms.
func (gs *GameState) openCargo(p *prizeShip) {
	gs.armed = ""
	if p == nil {
		return
	}
	if gs.ships.said = gs.alongsideReason(p); gs.ships.said != "" {
		return
	}
	gs.startScene(scene{Kind: cargoScene, cargoPlan: cargoPlan{Sorting: true, Target: p.ID}})
	gs.sceneAge = sceneGuard // This menu opens by explicit command.
}

func (gs *GameState) openAllShips() {
	f := gs.nearbyHolds()
	if len(f) == 1 {
		gs.startScene(scene{Kind: cargoScene})
		return
	}
	p := gs.shownShip()
	if !gs.alongside(p) {
		p = f[1].prize
	}
	gs.openCargo(p)
	gs.scene.fromShips = true
	gs.scene.roster = slices.Index(f, f.get(p.ID))/rosterRows + 1
}

func (gs *GameState) closeCargo() {
	// Inspecting another watch is a detour. Return to the captain who
	// offered the cargo and let the navigator price the new watch.
	if gs.ships.loaded.Units > 0 {
		gs.scene = scene{}
		gs.showShips(gs.shownShip())
		return
	}
	p := gs.prizeByID(gs.scene.Target)
	if p == nil {
		p = gs.prizeByID(gs.scene.Source)
	}
	if p == nil {
		p = gs.shownShip()
	}
	gs.scene = scene{}
	gs.openShips(p)
}

func (gs *GameState) validCargoScene() bool {
	s := &gs.scene
	if s.TakeHull || s.Order != (npc.CargoOrder{}) || len(s.Orders) > 0 || gs.fighting() || len(gs.prizes) == 0 {
		return false
	}
	f := gs.plannedHolds()
	return s.Sorting && len(f) >= 2 || !s.Sorting && len(f) == 1
}

func (gs *GameState) sortCargo() {
	s := &gs.scene
	gs.menuFocus = image.Rectangle{}
	if s.Sorting {
		s.Sorting = false
		s.Source = ""
		return
	}
	for _, h := range gs.nearbyHolds() {
		if h.id != s.Target {
			s.Source, s.Sorting = h.id, true
			return
		}
	}
}

func (gs *GameState) cargoPage() scenePage {
	f := gs.plannedHolds()
	s := &gs.scene
	if !s.Sorting {
		return scenePage{holds: f, choices: []sceneChoice{{label: "Back", stay: true, do: gs.closeCargo}}}
	}
	a, b := f.get(s.Source), f.get(s.Target)
	var rows []lootRow
	move := func(g economy.Good, seal bool, right int) func(int) {
		return func(q int) {
			if q == right {
				return
			}
			m := cargoMove{From: a.id, To: b.id, Good: g, Seal: seal}
			if q < right {
				m.From, m.To = m.To, m.From
			}
			s.Moves = append(s.Moves, m)
		}
	}
	for _, g := range economy.AllGoods {
		l, r := a.hold.Amount(g), b.hold.Amount(g)
		if l+r == 0 && g >= economy.GoodProvisions {
			continue
		}
		row := lootRow{name: g.Label(), icon: cargoIcon(g), total: l + r, taken: r, limit: r, min: r, set: move(g, false, r)}
		if b.fits(g) > 0 {
			row.limit += l
		}
		if a.fits(g) > 0 {
			row.min = 0
		}
		if hot := a.hold.Stolen(g) + b.hold.Stolen(g); hot > 0 {
			row.detail = fmt.Sprintf("Stolen    %d left    ·    %d right", a.hold.Stolen(g), b.hold.Stolen(g))
		}
		rows = append(rows, row)
	}
	for _, h := range (cargoFleet{a, b}) {
		c := h.hold.Parcel
		if c.Space() == 0 {
			continue
		}
		r := lootRow{name: sentence(c.Kind), icon: purseIcon, total: 1, detail: gs.parcelTerms(c)}
		if c.Kind == economy.Wine {
			r.icon = mugIcon
		}
		if h == a {
			if !b.guarded() && b.free() > 0 {
				r.limit = 1
			}
		} else {
			r.taken, r.limit = 1, 1
			if a.guarded() || a.free() <= 0 {
				r.min = 1
			}
		}
		r.set = move(0, true, r.taken)
		rows = append(rows, r)
	}
	rows = append(rows, gs.crewRow(a, b))
	done := sceneChoice{label: "Back to loot", stay: true, do: gs.sortCargo}
	if s.Kind == cargoScene {
		done.label = "Confirm"
		done.do = func() {
			// A barrel can move out and back. Only the final hold matters.
			// Commit after returning so a cancelled sale stays visible.
			if !f[0].hold.SameGoods(gs.hold.Cargo) {
				gs.ships.clearReceipt()
			}
			gs.closeCargo()
			f.commit(gs)
		}
	}
	return scenePage{transfer: rows, choices: []sceneChoice{done}, holds: f}
}
