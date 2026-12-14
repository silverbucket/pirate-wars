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

// SetTestState configures trader fields for unit tests.
func (n *Npc) SetTestState(name string, dest town.Town, good economy.Good, amount int) {
	n.name = name
	n.agenda.tadeRoute = []town.Town{dest}
	n.agenda.tradeTarget = 0
	n.traderGood = good
	n.traderAmount = amount
}

func (n *Npc) loadTraderCargo(cfg economy.Config, rng *rand.Rand) {
	n.response = NoDemand
	n.traderGood = economy.AllGoods[rng.IntN(len(economy.AllGoods))]
	min, max := cfg.TraderCargoMin, cfg.TraderCargoMax
	if max < min {
		max = min
	}
	amount := min
	if max > min {
		amount = min + rng.IntN(max-min+1)
	}
	n.traderAmount = amount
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
	npc.loadTraderCargo(cfg, ns.rng)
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

func (ns *Npcs) ResolveMovements(cfg sailing.Config, econCfg economy.Config, wind *sailing.Wind, world *world.MapView, towns *town.Towns, occupancy sailing.Occupancy) {
	for i := range ns.list {
		if ns.rng.IntN(100) < cfg.NPCSkipPercent {
			continue
		}

		npc := &ns.list[i]
		targetTown := &npc.agenda.tadeRoute[npc.agenda.tradeTarget]

		// Shallow water adds ten to route cost even at the quay.
		if targetTown.Alongside(npc.GetPos()) {
			oldTown := npc.agenda.tadeRoute[npc.agenda.tradeTarget]
			if live := towns.GetByID(oldTown.GetID()); live != nil {
				npc.dumpCargoAtTown(live, econCfg)
			}
			npc.agenda.tradeTarget = npc.agenda.tradeTarget ^ 1
			npc.loadTraderCargo(econCfg, ns.rng)
			targetTown = &npc.agenda.tadeRoute[npc.agenda.tradeTarget]
			ns.logger.Info(fmt.Sprintf("[%v] NPC movement trade route switch town %v to town %v", npc.id, oldTown.GetPos(), targetTown.GetPos()))
		}

		opts := []town.DirectionCost{}
		for _, dir := range common.Directions {
			n := common.AddDirection(npc.GetPos(), dir)
			if !common.Inbounds(n) {
				continue
			}
			opts = append(opts, town.DirectionCost{Pos: n, Cost: targetTown.HeatMap.GetCost(n)})
		}

		pick := town.DecideDirection(opts, targetTown.GetPos())
		target := pick.Pos
		npcpos := npc.GetPos()

		if target.X == npcpos.X && target.Y == npcpos.Y {
			ns.logger.Debug(fmt.Sprintf("[%v] NPC stuck at %+v! Travelling to town at %v (cost %v)", npc.id, npcpos, targetTown.GetPos(), pick.Cost))
			continue
		}

		dx := target.X - npcpos.X
		dy := target.Y - npcpos.Y
		if facing, ok := common.FacingFromDelta(dx, dy); ok {
			npc.avatar.SetHeading(facing)
		}

		speed := cfg.EffectiveSpeed(npc.avatar.GetFacing(), npc.avatar.GetSail(), wind)
		npc.avatar.SetLastSpeed(speed)
		if !npc.avatar.AccumulateSpeed(speed) {
			continue
		}

		newPos, moved := sailing.TryStep(npcpos, npc.avatar.GetFacing(), npc.GetID(), occupancy, world.IsPassableByBoat)
		if moved {
			ns.logger.Info(fmt.Sprintf("[%v] NPC moving from %v to %v (color: %v)", npc.id, npcpos, newPos, npc.GetColor()))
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
	return &Npcs{list: npcs}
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
}

func (n *Npc) Passage() Passage {
	dest, _ := n.DestinationTown()
	return Passage{n.avatar.Navigation(), n.agenda.tradeTarget, dest.GetID(), n.traderGood, n.traderAmount, n.response}
}

func (n *Npc) RestorePassage(p Passage) bool {
	if p.Response > Claimed || p.Amount < 0 || p.Good < economy.GoodRum || p.Good > economy.GoodCloth {
		return false
	}
	if p.Target < 0 || p.Target > 1 || p.Target >= len(n.agenda.tadeRoute) || n.agenda.tadeRoute[p.Target].GetID() != p.Destination {
		return false
	}
	n.response = p.Response
	n.agenda.tradeTarget = p.Target
	n.traderGood, n.traderAmount = p.Good, p.Amount
	return n.avatar.RestoreNavigation(p.Ship)
}
