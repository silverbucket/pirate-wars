package npc

import (
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/ship"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/window"
	"pirate-wars/cmd/world"
	"sort"

	"go.uber.org/zap"
)

// ChanceToMove is deprecated; NPC skip percent now comes from sailing.cfg.
const ChanceToMove = 50
const GoalTypeTrade = 1

type Agenda struct {
	goal        int
	tradeTarget int
	tadeRoute   []town.Town
}

type Npc struct {
	vessel       ship.Ship
	id           string
	name         string
	eType        string
	flag         string
	ship         common.ShipType
	logger       *zap.SugaredLogger
	avatar       entities.Avatar
	agenda       Agenda
	traderGood   economy.Good
	traderAmount int
	response     DemandResponse
	sparedBy     int // Captain ID plus one. Zero means no favor.
	waiting      bool
}

type Npcs struct {
	rng    *rand.Rand
	logger *zap.SugaredLogger
	list   []Npc
}

func (n *Npc) TraderGood() economy.Good {
	return n.traderGood
}

func (n *Npc) TraderAmount() int {
	return n.traderAmount
}

func (n *Npc) dumpCargoAtTown(t *town.Town, cfg economy.Config) {
	if n.traderAmount <= 0 || t == nil {
		return
	}
	t.Market().AddStock(n.traderGood, n.traderAmount)
	t.Market().RecalcBuyPrices(cfg)
	if n.logger != nil {
		n.logger.Infof("[%v] dumped %d %s at %s", n.GetID(), n.traderAmount, n.traderGood, t.GetName())
	}
	n.traderAmount = 0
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
		agenda: Agenda{goal: GoalTypeTrade, tadeRoute: []town.Town{first, second}},
	}
}

// SetTestState configures trader fields for unit tests.
func (n *Npc) SetTestState(name string, dest town.Town, good economy.Good, amount int) {
	n.name = name
	n.agenda.tadeRoute = []town.Town{dest}
	n.agenda.tradeTarget = 0
	n.traderGood = good
	n.traderAmount = amount
}

// Keep the two original draws per leg so market changes don't reroll
// traffic. At sea on day one they describe cargo already aboard. In port
// they set a preferred good for ties and a freight limit.
func freightTerms(cfg economy.Config, rng *rand.Rand) (economy.Good, int) {
	preferred := economy.AllGoods[rng.IntN(len(economy.AllGoods))]
	limit := cfg.TraderCargoMin
	if cfg.TraderCargoMax > limit {
		limit += rng.IntN(cfg.TraderCargoMax - limit + 1)
	}
	return preferred, limit
}

func (n *Npc) DestinationTown() (town.Town, bool) {
	if len(n.agenda.tadeRoute) == 0 {
		return town.Town{}, false
	}
	idx := n.agenda.tradeTarget
	if idx < 0 || idx >= len(n.agenda.tadeRoute) {
		return town.Town{}, false
	}
	return n.agenda.tadeRoute[idx], true
}

// AppointCaptain keeps the same vessel, passage and cargo under new command.
func (n *Npc) AppointCaptain(name string) { n.name = name; n.sparedBy = 0 }

func (n *Npc) GetName() string {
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

func (ns *Npcs) Create(towns *town.Towns, world *world.MapView, cfg economy.Config) {
	// Keep the original route draws so unrelated ships retain their seeded
	// names, cargo and destinations. Use the spare port if the first pair overlaps.
	first, err := towns.GetRandomTown(ns.rng)
	if err != nil {
		return
	}
	second, _ := towns.GetRandomTown(ns.rng)
	for attempt := 0; ; attempt++ {
		spare, _ := towns.GetRandomTown(ns.rng)
		if first.GetID() != spare.GetID() {
			if !separatePorts(first, second, world.IsPassableByBoat) {
				second = spare
			}
			if separatePorts(first, second, world.IsPassableByBoat) {
				break
			}
		}
		if attempt >= 18 {
			return
		}
	}
	_, _ = towns.GetRandomTown(ns.rng) // original final draw
	pos := world.ReserveDeepWaterSpawn()
	flag := common.GetRandomFlag(ns.rng)

	npc := Npc{
		eType:  "NPC",
		vessel: ship.New(ship.Sloop),
		logger: ns.logger,
		name:   common.GenerateCaptainName(ns.rng),
		flag:   flag.Name,
		ship:   flag.Ship,
		avatar: entities.CreateAvatar(pos, flag.Ship, flag.Color),
		agenda: Agenda{
			goal:        GoalTypeTrade,
			tradeTarget: 0,
			tadeRoute:   []town.Town{first, second},
		},
	}
	npc.traderGood, npc.traderAmount = freightTerms(cfg, ns.rng)
	ns.logger.Infof("[%v] NPC created at %d, %d", npc.id, pos.X, pos.Y)
	ns.list = append(ns.list, npc)
}

func Init(towns *town.Towns, world *world.MapView, logger *zap.SugaredLogger, cfg economy.Config, rng *rand.Rand) *Npcs {
	ns := Npcs{
		rng:    rng,
		logger: logger,
	}
	for i := 0; i < common.TotalNpcs; i++ {
		ns.Create(towns, world, cfg)
	}
	logger.Infof("NPCs initialized: %d", len(ns.list))
	return &ns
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

func (ns *Npcs) ResolveMovements(cfg sailing.Config, econCfg economy.Config, wind *sailing.Wind, world *world.MapView, towns *town.Towns, occupancy sailing.Occupancy, battle Engagement) {
	for i := range ns.list {
		if ns.rng.IntN(100) < cfg.NPCSkipPercent {
			continue
		}

		npc := &ns.list[i]
		targetTown := &npc.agenda.tadeRoute[npc.agenda.tradeTarget]

		// Shallow water adds ten to route cost even at the quay.
		if npc.GetID() != battle.ID && targetTown.Alongside(npc.GetPos()) {
			oldTown := npc.agenda.tadeRoute[npc.agenda.tradeTarget]
			npc.agenda.tradeTarget ^= 1
			targetTown = &npc.agenda.tadeRoute[npc.agenda.tradeTarget]
			preferred, limit := freightTerms(econCfg, ns.rng)
			npc.tradeAt(towns.GetByID(oldTown.GetID()), towns.GetByID(targetTown.GetID()), econCfg, preferred, limit)
			ns.logger.Info(fmt.Sprintf("[%v] NPC movement trade route switch town %v to town %v", npc.id, oldTown.GetPos(), targetTown.GetPos()))
		}

		sailingCfg := cfg
		sailingCfg.HullSpeed = npc.vessel.BaseSpeed(cfg.HullSpeed, econCfg.SailUpgradeHullBonus)
		npcpos := npc.GetPos()
		var target common.Coordinates
		var ok bool
		if npc.GetID() == battle.ID {
			target, ok = battle.next(npc, sailingCfg, wind, occupancy, world.IsPassableByBoat)
		} else {
			target, ok = traderStep(npcpos, targetTown, occupancy, world.IsPassableByBoat)
		}
		npc.waiting = !ok
		if !ok {
			npc.avatar.SetLastSpeed(0)
			continue
		}
		facing, _ := common.FacingFromDelta(target.X-npcpos.X, target.Y-npcpos.Y)
		npc.avatar.SetHeading(facing)

		speed := sailingCfg.EffectiveSpeed(npc.avatar.GetFacing(), npc.avatar.GetSail(), wind)
		if npc.GetID() == battle.ID {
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
}

func (ns *Npcs) GetByID(id string) *Npc {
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

func (ns *Npcs) GetVisible(c common.Coordinates, vr window.Dimensions) Npcs {
	vp := window.GetViewportRegion(c)
	sorted := Npcs{}
	for _, ship := range ns.list {
		if vp.IsPositionWithin(ship.GetPos()) {
			sorted.list = append(sorted.list, ship)
		}
	}
	sort.SliceStable(sorted.list, func(i, j int) bool { return sorted.list[i].GetPos().X < sorted.list[j].GetPos().X })
	return sorted
}

// Passage records the current leg of the route generated from the voyage seed.
type Passage struct {
	Ship        entities.Navigation
	Target      int
	Destination string
	Good        economy.Good
	Amount      int
	Response    DemandResponse
	SparedBy    int
}

func (n *Npc) Passage() Passage {
	dest, _ := n.DestinationTown()
	return Passage{n.avatar.Navigation(), n.agenda.tradeTarget, dest.GetID(), n.traderGood, n.traderAmount, n.response, n.sparedBy}
}

func (n *Npc) RestorePassage(p Passage) bool {
	if p.Response > SafePassage || p.Amount < 0 || p.Good < economy.GoodRum || p.Good > economy.GoodCloth {
		return false
	}
	if p.Target < 0 || p.Target > 1 || p.Target >= len(n.agenda.tadeRoute) || n.agenda.tadeRoute[p.Target].GetID() != p.Destination {
		return false
	}
	if p.SparedBy < 0 || p.SparedBy != 0 && p.Response != NoDemand && p.Response != SafePassage {
		return false
	}
	n.sparedBy = p.SparedBy
	n.response = p.Response
	n.agenda.tradeTarget = p.Target
	n.traderGood, n.traderAmount = p.Good, p.Amount
	return n.avatar.RestoreNavigation(p.Ship)
}

func (n *Npc) Waiting() bool { return n.waiting }

// Follow the port's shared cost field offshore. If traffic blocks the
// preferred step, look past the queue for a way back onto the route.
// Near port search for any free berth, even across a cost ridge.
func traderStep(start common.Coordinates, port *town.Town, occupied sailing.Occupancy, water func(common.Coordinates) bool) (common.Coordinates, bool) {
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
	if _, blocked := occupied[common.CoordToKey(next)]; best < cost && !blocked {
		return next, true
	}

	const radius = 9
	center := port.GetPos()
	near := max(center.X-start.X, start.X-center.X, center.Y-start.Y, start.Y-center.Y) <= radius-2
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
