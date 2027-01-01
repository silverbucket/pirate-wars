package npc

import (
	"cmp"
	"image"
	"image/color"
	"math/rand/v2"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"
	"slices"
	"sort"

	"go.uber.org/zap"
)

// ChanceToMove is deprecated; NPC skip percent now comes from sailing.cfg.
const ChanceToMove = 50

type Agenda struct {
	tradeTarget int
	tradeRoute  []town.Town
}

type Npc struct {
	intent       Intent
	vessel       ship.Ship
	name         string
	byname       string // What a known captain goes by. Routes still follow name.
	eType        string
	flag         string
	ship         common.ShipType
	logger       *zap.SugaredLogger
	avatar       entities.Avatar
	agenda       Agenda
	traderGood   economy.Good
	traderAmount int
	extra        economy.Manifest
	parcel       economy.Parcel
	shipment     int
	crew         int // Fixed for ships that carry no cargo.
	response     DemandResponse
	sparedBy     int // Captain ID plus one. Zero means no favor.
	waiting      bool
	news         []Report // Own sighting of the last port first, then retold ones.
}

// PortCall identifies the berth where a trader exchanged cargo this tick,
// including ships leaving empty.
type PortCall struct {
	Ship, Port string
	Unloaded   int
	Good       economy.Good
}

type Npcs struct {
	calls   []PortCall
	pirates []*Npc
	patrol  *Npc
	rng     *rand.Rand
	logger  *zap.SugaredLogger
	list    []Npc
}

// Shipment identifies this leg together with the ship ID. Two deliveries
// of the same cargo to the same port can carry different legal claims.
func (n *Npc) Shipment() int { return n.shipment }

func (n *Npc) TraderGood() economy.Good {
	return n.traderGood
}

// Condition is the ship herself, with any damage she carries.
func (n *Npc) Condition() ship.Ship { return n.vessel }

// SetCondition keeps what a battle did to her until she reaches port.
func (n *Npc) SetCondition(hull, sails, guns int) {
	n.vessel.H, n.vessel.S, n.vessel.G = hull, sails, guns
}

func (n *Npc) SetOpenRounds(rounds int) { n.vessel.OpenRounds = rounds }

func (n *Npc) TraderAmount() int {
	return n.traderAmount
}

func (n *Npc) dumpCargoAtTown(t *town.Town, cfg economy.Config) {
	if n.LoadSize() == 0 || t == nil {
		return
	}
	for g, units := range n.Manifest() {
		t.Market().AddStock(economy.Good(g), units)
	}
	t.Market().RecalcBuyPrices(cfg)
	if n.logger != nil {
		n.logger.Infof("[%v] dumped %d %s at %s", n.GetID(), n.traderAmount, n.traderGood, t.GetName())
	}
	n.traderAmount, n.extra, n.parcel = 0, economy.Manifest{}, economy.Parcel{}
}

// NewForTest builds a trader with an empty hold, shuttling between two ports.
func NewForTest(pos common.Coordinates, first, second town.Town) Npc {
	flag := common.Flags[1]
	return Npc{
		eType:  "NPC",
		vessel: ship.New(ship.Sloop),
		logger: zap.NewNop().Sugar(),
		name:   "Trader " + common.GenID(pos),
		flag:   flag.Name,
		ship:   flag.Ship,
		avatar: entities.CreateAvatar(pos, flag.Ship, flag.Color),
		agenda: Agenda{tradeRoute: []town.Town{first, second}},
	}
}

// SetTestState configures trader fields for unit tests.
func (n *Npc) SetTestState(name string, dest town.Town, good economy.Good, amount int) {
	n.name = name
	n.agenda.tradeRoute = []town.Town{dest}
	n.agenda.tradeTarget = 0
	n.traderGood = good
	n.traderAmount = amount
}

// Keep the two original draws per leg so market changes don't reroll
// traffic. In port these set the preferred good for ties and a freight limit.
func freightTerms(cfg economy.Config, rng *rand.Rand) (economy.Good, int) {
	preferred := economy.AllGoods[rng.IntN(len(economy.AllGoods))]
	limit := cfg.TraderCargoMin
	if cfg.TraderCargoMax > limit {
		limit += rng.IntN(cfg.TraderCargoMax - limit + 1)
	}
	return preferred, limit
}

// OriginTown is the port the ship last left, when it's known.
func (n *Npc) OriginTown() (town.Town, bool) {
	if len(n.agenda.tradeRoute) != 2 {
		return town.Town{}, false
	}
	return n.agenda.tradeRoute[n.agenda.tradeTarget^1], true
}

func (n *Npc) DestinationTown() (town.Town, bool) {
	if len(n.agenda.tradeRoute) == 0 {
		return town.Town{}, false
	}
	idx := n.agenda.tradeTarget
	if idx < 0 || idx >= len(n.agenda.tradeRoute) {
		return town.Town{}, false
	}
	return n.agenda.tradeRoute[idx], true
}

// AppointCaptain keeps the same vessel, passage and cargo under new command.
func (n *Npc) AppointCaptain(name string) { n.name, n.byname = name, ""; n.sparedBy = 0 }

// KnownAs puts a familiar captain aboard. Each captain's choice of port comes
// from their name, so the ship keeps her old one for that and nobody's route
// changes.
func (n *Npc) KnownAs(byname string) { n.byname, n.sparedBy = byname, 0 }

func (n *Npc) GetName() string {
	if n.byname != "" {
		return n.byname
	}
	return n.name
}
func (n *Npc) GetType() string {
	return n.eType
}
func (n *Npc) GetShipType() common.ShipType { return n.ship }
func (n *Npc) GetSail() sailing.SailSetting { return n.avatar.GetSail() }

func (n *Npc) GetFlag() string {
	return n.flag
}

func (n *Npc) GetPos() common.Coordinates {
	return n.avatar.GetPos()
}

func (n *Npc) GetPreviousPos() common.Coordinates {
	return n.avatar.GetPreviousPos()
}

func (n *Npc) SetPos(p common.Coordinates) {
	n.avatar.SetPos(p)
}

func (n *Npc) SetHeading(f common.Facing) { n.avatar.SetHeading(f) }

func (n *Npc) GetID() string {
	return n.avatar.GetID()
}

func (n *Npc) GetTileImage() image.Image {
	return n.avatar.GetTileImage()
}

func (n *Npc) GetViewableRange() window.Dimensions {
	return window.Dimensions{Width: 20, Height: 20}
}

func (n *Npc) Highlight(b bool) {
	n.avatar.Highlight(b)
}

func (n *Npc) IsHighlighted() bool {
	return n.avatar.IsHighlighted()
}

func (n *Npc) GetColor() color.Color {
	return n.avatar.GetColor()
}

func (ns *Npcs) ForEach(fn func(n Npc)) {
	for _, n := range ns.list {
		fn(n)
	}
}

// A trader must leave its current berth before it can unload again.
func separatePorts(a, b town.Town, water func(common.Coordinates) bool) bool {
	if a.GetID() == b.GetID() {
		return false
	}
	for _, cell := range a.GetPositions() {
		for _, dir := range common.Directions {
			p := common.AddDirection(cell, dir)
			if common.Inbounds(p) && b.Alongside(p) && water(p) {
				return false
			}
		}
	}
	return true
}

func (n *Npc) GetFacing() common.Facing {
	return n.avatar.GetFacing()
}

func (n *Npc) MovedThisTick() bool {
	return n.avatar.MovedThisTick()
}

func (n *Npc) GetLastSpeed() float64 {
	return n.avatar.GetLastSpeed()
}

func (n *Npc) ClearMovedFlag() {
	n.avatar.ClearMovedFlag()
}

func (ns *Npcs) ClearMovedFlags() {
	for i := range ns.list {
		ns.list[i].ClearMovedFlag()
	}
}

// ExchangeAtQuay settles one arrival without advancing unrelated traffic.
// A tactical crossing and a normal sailing tick use the same transaction.
func (ns *Npcs) ExchangeAtQuay(npc *Npc, econCfg economy.Config, world *world.MapView, towns *town.Towns, news News, tick int) PortCall {
	target, ok := npc.DestinationTown()
	if !ok || !target.Alongside(npc.GetPos()) {
		return PortCall{}
	}
	port := towns.GetByID(target.GetID())
	if port == nil {
		return PortCall{}
	}
	npc.vessel.H, npc.vessel.S, npc.vessel.G = 100, 100, 100 // Repaired in port.
	npc.vessel.OpenRounds = ship.RoundsPerCrate
	preferred, limit := freightTerms(econCfg, ns.rng)

	npc.tellNews(news, port.GetID())
	unloaded, good := npc.traderAmount, npc.traderGood
	next := ns.roam(npc, port, towns, news[port.GetID()], econCfg, preferred, limit, world.IsPassableByBoat)
	if next != nil {
		npc.agenda = Agenda{tradeRoute: []town.Town{*next, *port}}
	} else { // Nowhere else to go, so turn back.
		npc.agenda.tradeTarget ^= 1
	}
	npc.hearNews(news, port, tick)
	return PortCall{Ship: npc.GetID(), Port: port.GetID(), Unloaded: unloaded, Good: good}
}

func (ns *Npcs) ResolveMovements(cfg sailing.Config, econCfg economy.Config, wind *sailing.Wind, world *world.MapView, towns *town.Towns, occupancy sailing.Occupancy, battle Engagement, news News, tick int) {
	ns.calls = ns.calls[:0]
	for i := range ns.list {
		if ns.rng.IntN(100) < cfg.NPCSkipPercent {
			continue
		}

		npc := &ns.list[i]
		if npc.MovedThisTick() { // Another ship has passed them already.
			continue
		}
		targetTown := &npc.agenda.tradeRoute[npc.agenda.tradeTarget]

		// Shallow water adds ten to route cost even at the quay.
		if npc.intent.Goal == Exchange {
			if call := ns.ExchangeAtQuay(npc, econCfg, world, towns, news, tick); call.Ship != "" {
				ns.calls = append(ns.calls, call)
			}
			targetTown = &npc.agenda.tradeRoute[npc.agenda.tradeTarget]
			ns.logger.Infof("[%v] trader bound for %v", npc.GetID(), targetTown.GetID())
		}

		sailingCfg := cfg
		sailingCfg.HullSpeed = npc.vessel.BaseSpeed(cfg.HullSpeed, econCfg.SailUpgradeHullBonus)
		npcpos := npc.GetPos()
		var target common.Coordinates
		var ok bool
		switch npc.intent.Goal {
		case Wait:
			// Struck ships hold position.
		case Flank:
			target = npc.intent.Target.Position
			_, ok = common.FacingFromDelta(target.X-npcpos.X, target.Y-npcpos.Y)
			ok = ok && world.IsPassableByBoat(target) && !occupancy.IsOccupied(target, npc.GetID())
		case Close, Flee:
			target, ok = battle.next(npc, sailingCfg, wind, occupancy, world.IsPassableByBoat)
		default:
			target, ok = ns.PortStep(npcpos, targetTown, occupancy, world.IsPassableByBoat)
		}
		if !ok && npc.intent.Goal == Deliver {
			npc.waiting = true
			if ns.squeezePast(npc, targetTown, sailingCfg, wind, occupancy, world.IsPassableByBoat) {
				continue
			}
		}
		npc.waiting = !ok
		if !ok {
			npc.avatar.SetLastSpeed(0)
			continue
		}
		facing, _ := common.FacingFromDelta(target.X-npcpos.X, target.Y-npcpos.Y)
		npc.avatar.SetHeading(facing)

		speed := sailingCfg.EffectiveSpeed(npc.avatar.GetFacing(), npc.avatar.GetSail(), wind)
		if npc.intent.Goal == Close || npc.intent.Goal == Flee {
			speed *= battle.Pace
		}
		npc.avatar.SetLastSpeed(speed)
		if !npc.avatar.AccumulateSpeed(speed) {
			continue
		}

		newPos, moved := sailing.TryStep(npcpos, npc.avatar.GetFacing(), npc.GetID(), occupancy, world.IsPassableByBoat)
		if moved {
			npc.SetPos(newPos)
			occupancy[common.CoordToKey(newPos)] = npc.GetID()
			delete(occupancy, common.CoordToKey(npcpos))
		}
	}
	// Deliver reports in stable order without changing movement or market order.
	slices.SortFunc(ns.calls, func(a, b PortCall) int { return cmp.Compare(a.Ship, b.Ship) })
}

// PirateCall adds an independently steered pirate to the same mail exchange.
func (ns *Npcs) PirateCall(id, port string) {
	ns.calls = append(ns.calls, PortCall{Ship: id, Port: port})
	slices.SortFunc(ns.calls, func(a, b PortCall) int { return cmp.Compare(a.Ship, b.Ship) })
}

// PortCalls is read-only until the next ResolveMovements.
func (ns *Npcs) PortCalls() []PortCall { return ns.calls }

func (ns *Npcs) GetByID(id string) *Npc {
	for _, p := range ns.pirates {
		if p.GetID() == id {
			return p
		}
	}
	if ns.patrol != nil && ns.patrol.GetID() == id {
		return ns.patrol
	}
	for i := range ns.list {
		if ns.list[i].GetID() == id {
			return &ns.list[i]
		}
	}
	return nil
}

func (ns *Npcs) GetList() []Npc {
	return ns.list
}

// TestNpcsWith returns an Npcs collection for unit tests.
func TestNpcsWith(npcs ...Npc) *Npcs {
	return &Npcs{list: npcs, rng: rand.New(rand.NewPCG(1, 2)), logger: zap.NewNop().Sugar()}
}

func (ns *Npcs) GetVisible(area window.Region) Npcs {
	sorted := Npcs{}
	for _, ship := range ns.list {
		if area.IsPositionWithin(ship.GetPos()) {
			sorted.list = append(sorted.list, ship)
		}
	}
	sort.SliceStable(sorted.list, func(i, j int) bool { return sorted.list[i].GetPos().X < sorted.list[j].GetPos().X })
	return sorted
}

// Remove preserves the sailing order of the surviving ships.
func (ns *Npcs) Remove(id string) bool {
	for i := range ns.list {
		if ns.list[i].GetID() == id {
			ns.list = slices.Delete(ns.list, i, i+1)
			return true
		}
	}
	return false
}

func (n *Npc) Waiting() bool { return n.waiting }

// downhill is the next tile on the port's own cost field, whoever is on it.
func downhill(start common.Coordinates, port *town.Town, water func(common.Coordinates) bool) (common.Coordinates, town.HeatMapCost) {
	cost := port.HeatMap.GetCost(start)
	best := cost
	var next common.Coordinates
	for _, d := range common.Directions {
		p := common.AddDirection(start, d)
		if !common.Inbounds(p) || !water(p) {
			continue
		}
		if c := port.HeatMap.GetCost(p); c >= 0 && c < cost && c <= best {
			best, next = c, p
		}
	}
	return next, best
}

// PortStep follows the port's shared cost field offshore. If traffic blocks the
// preferred step, look past the queue for a way back onto the route.
// Near port search for any free berth, even across a cost ridge.
func (ns *Npcs) PortStep(start common.Coordinates, port *town.Town, occupied sailing.Occupancy, water func(common.Coordinates) bool) (common.Coordinates, bool) {
	cost := port.HeatMap.GetCost(start)
	next, best := downhill(start, port, water)
	if best < cost && ns.channelBlocked(next, port, occupied, water) {
		return leaveChannel(start, next, occupied, water)
	}

	const radius = 9
	center := port.GetPos()
	near := max(center.X-start.X, start.X-center.X, center.Y-start.Y, start.Y-center.Y) <= radius-2
	if _, blocked := occupied[common.CoordToKey(next)]; best < cost && !blocked {
		if !near || port.Alongside(next) {
			return next, true
		}
		// A player can hold a berth indefinitely. If that is where the
		// next step leads, take an adjacent open berth now instead of
		// circling back toward the occupied deep-water approach.
		berth, _ := downhill(next, port, water)
		if id, busy := occupied[common.CoordToKey(berth)]; busy && port.Alongside(berth) && ns.GetByID(id) == nil {
			for _, d := range common.Directions {
				p := common.AddDirection(start, d)
				if !common.Inbounds(p) || !water(p) || !port.Alongside(p) {
					continue
				}
				if _, busy := occupied[common.CoordToKey(p)]; !busy {
					return p, true
				}
			}
		}
		return next, true
	}

	type node struct {
		pos, first common.Coordinates
		depth      int
	}
	var seen [2*radius + 1][2*radius + 1]bool
	seen[radius][radius] = true
	queue := []node{{pos: start}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth == radius {
			continue
		}
		for _, d := range common.Directions {
			p := common.AddDirection(cur.pos, d)
			visited := &seen[radius+p.X-start.X][radius+p.Y-start.Y]
			if *visited || !common.Inbounds(p) {
				continue
			}
			*visited = true
			if _, blocked := occupied[common.CoordToKey(p)]; blocked || !water(p) {
				continue
			}
			first := cur.first
			if cur.depth == 0 {
				first = p
			}
			c := port.HeatMap.GetCost(p)
			if port.Alongside(p) || (!near && c >= 0 && c < cost) {
				return first, true
			}
			queue = append(queue, node{p, first, cur.depth + 1})
		}
	}
	return start, false
}

// PassageTicks follows the trader's existing cost field in today's wind.
// Traffic, changes of wind and time stopped for a hail are unknowable.
func (n *Npc) PassageTicks(cfg sailing.Config, econ economy.Config, wind *sailing.Wind, water func(common.Coordinates) bool) (int, bool) {
	port, ok := n.DestinationTown()
	if !ok || n.Waiting() {
		return 0, false
	}
	cfg.HullSpeed = n.vessel.BaseSpeed(cfg.HullSpeed, econ.SailUpgradeHullBonus)
	pos := n.GetPos()
	progress := 0.0
	ticks := 0
	for !port.Alongside(pos) {
		next, cost := downhill(pos, &port, water)
		if cost >= port.HeatMap.GetCost(pos) {
			return 0, false
		}
		heading, _ := common.FacingFromDelta(next.X-pos.X, next.Y-pos.Y)
		speed := cfg.EffectiveSpeed(heading, n.GetSail(), wind)
		if speed <= 0 {
			return 0, false
		}
		for {
			ticks++
			if ticks > economy.TicksPerMonth*economy.MonthsPerYear {
				return 0, false
			}
			if sailing.AccumulateSpeed(&progress, speed) {
				break
			}
		}
		pos = next
	}
	return ticks + 1, true
}
