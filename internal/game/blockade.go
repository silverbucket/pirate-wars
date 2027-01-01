package game

import (
	"fmt"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// Only the staged career carries a station. The voyage saves the start
// of each attempt, never the positions of ships halfway through a fight.
type blockade struct {
	ID, Trader string
	Brig       ship.Ship
	Hands      int
	Roads      common.Coordinates
}

func (gs *GameState) reliefTrader() *npc.Npc {
	if gs.blockade.Trader == "" || !gs.siegePending() {
		return nil
	}
	n := gs.npcs.GetByID(gs.blockade.Trader)
	if n != nil && n.TraderGood() == economy.GoodPowder && n.TraderAmount() > 0 {
		if dest, ok := n.DestinationTown(); ok && dest.GetID() == gs.siege.Port {
			return n
		}
	}
	return nil
}

// Register Thorne just as for an English patrol fight. No customs chase,
// demand or infamy is attached to breaking a wartime blockade.
func (gs *GameState) blockader() *npc.Npc {
	i := factionIndex("English")
	b := gs.blockade
	return npc.NewPatrol(b.ID, patrolCaptains[i].name, common.Flags[i], gs.player.GetPos(), common.FacingW, 0, b.Brig, b.Hands)
}

func (gs *GameState) restoreBlockade(b blockade) bool {
	if b == (blockade{}) {
		return true
	}
	if gs.siege.Port != "t069019" || !gs.world.InOcean(b.Roads) || !gs.shipIDs.Issued(b.ID) ||
		b.ID == gs.player.GetID() || gs.npcs.GetByID(b.ID) != nil || gs.prizeByID(b.ID) != nil ||
		!b.Brig.Valid() || b.Brig.Hull != ship.Brig || b.Brig.H == 0 || b.Hands < 1 || b.Hands > 32 ||
		b.Trader != "" && (b.Trader == b.ID || b.Trader == gs.player.GetID() || !gs.shipIDs.Issued(b.Trader)) {
		return false
	}
	gs.blockade = b
	if gs.pursuit.ID == b.ID {
		if !gs.pursuit.Fighting || gs.cutter != nil || !gs.siegePending() || gs.resting() || gs.pursuit.Mode != 0 || gs.pursuit.Waiting != 0 {
			return false
		}
		gs.npcs.SetPatrol(gs.blockader())
	}
	return true
}

func (gs *GameState) runBlockade() bool {
	foe := gs.blockader()
	d := gs.newBattle(foe)
	if d == nil {
		return false
	}
	gs.takeHelm()
	gs.course = shipCourse{}
	gs.slowDown()
	gs.tickProgress = 0
	gs.npcs.SetPatrol(foe)
	gs.pursuit = pursuit{ID: foe.GetID(), Fighting: true}
	gs.duel = d
	gs.notice = notice{}
	ViewType = world.ViewTypeBattle
	return true
}

func (gs *GameState) checkBlockade() {
	if gs.crossesBlockade() && !gs.inScene() {
		gs.runBlockade()
	}
}

// On the return passage a ship can approach from any bearing. An empty
// ship can pass unless she is escorting the waiting powder carrier.
func (gs *GameState) crossesBlockade() bool {
	if gs.blockade.ID == "" || !gs.siegePending() || ViewType != world.ViewTypeMainMap || gs.resting() || gs.cutter != nil || !gs.player.MovedThisTick() {
		return false
	}
	p := gs.towns.GetByID(gs.siege.Port)
	return cutterRange(gs.player.GetPos(), p.GetPos()) <= 4 && cutterRange(gs.player.GetPreviousPos(), p.GetPos()) > 4 && (gs.reliefTrader() != nil || gs.hold.Cargo.Amount(economy.GoodPowder) > 0)
}

func (gs *GameState) channelSetup(s *rules.Setup) {
	hands := 0
	if n := gs.reliefTrader(); n != nil {
		hands = n.TraderHands()
	}
	s.AtCoralGate(gs.hold.Cargo.Amount(economy.GoodPowder) > 0, hands)
}

// Use real, distinct berths. Neither reaching cover nor beating Thorne
// adds stock. The trader exchanges on her next voyage tick at the quay.
func (gs *GameState) channelBerth(portID, id string) (common.Coordinates, bool) {
	port := gs.towns.GetByID(portID)
	taken := gs.buildOccupancy()
	for _, tile := range port.GetPositions() {
		for _, dir := range common.Directions {
			at := common.AddDirection(tile, dir)
			if gs.world.InOcean(at) && !taken.IsOccupied(at, id) && gs.towns.AdjacentTown(at, gs.world) == port {
				return at, true
			}
		}
	}
	return common.Coordinates{}, false
}

func (gs *GameState) partBlockade(foe *npc.Npc, them rules.After, cause rules.Cause) {
	b := &gs.blockade
	v, _ := gs.duel.fight.Channel()
	if v.Landed || them.Outcome != rules.Afloat {
		if n := gs.reliefTrader(); n != nil {
			gs.siege.Escort = n.GetID()
			gs.duel.escortThanks = gs.creditRescue(n)
			if v.Landed {
				if at, ok := gs.channelBerth(gs.siege.Port, n.GetID()); ok {
					n.SetPos(at)
				}
				gs.record(logEntry{PortID: gs.siege.Port, Event: "The powder ship passed the English brig and made for the quay."})
			}
			b.Trader = ""
		}
	}
	gs.player.SetSail(sailing.SailFurled)
	gs.helm = manualHelm{}
	gs.alongsideNpcID, gs.lastHailedNpcID = "", ""
	if cause == rules.Alongside {
		if at, ok := gs.channelBerth(gs.siege.Port, gs.player.GetID()); ok {
			gs.player.SetPos(at)
			gs.surveyAround(at)
		}
	} else if them.Outcome == rules.Afloat {
		at := b.Roads
		if gs.buildOccupancy().IsOccupied(at, gs.player.GetID()) {
			at = gs.waterNear(at, gs.player.GetID())
		}
		gs.player.SetPos(at)
	}
	gs.callSloop()
	b.Brig, b.Hands = foe.Condition(), max(1, them.Ready)
	if them.Outcome != rules.Afloat {
		*b = blockade{}
	}
	// The defeat scene still needs its opposing captain until rescue.
	if gs.duel.fight.Result().Ships[rules.A].Outcome == rules.Afloat {
		gs.npcs.SetPatrol(nil)
	}
	gs.duel.passage = gs.channelPlan(cause)
}

func passageReport(cause rules.Cause) string {
	switch cause {
	case rules.Alongside:
		return "You slipped past the brig and reached Coral Gate."
	case rules.Repulsed:
		return "The English brig cut across your bow and turned you back."
	case rules.Stalemate:
		return "You lost your rigging and had to turn back."
	default:
		return "You broke off and sailed back to the roadstead."
	}
}

func (gs *GameState) channelPlan(cause rules.Cause) string {
	c, _ := gs.duel.fight.Channel()
	you, them := settled(gs.duel.fight.Result())
	if you.Outcome != rules.Afloat {
		if c.Landed {
			return "The merchant reached the quay despite the loss of your ship."
		}
		return "Press Enter to see what happened to your crew."
	}
	left := gs.siege.Deadline - battleTicks
	if gs.clock.CurrentTick() >= left {
		return "The garrison will count its powder before you can sail again."
	}
	if c.Landed {
		return "The crew will unload the powder. The garrison counts its stores on " + dueDate(gs.siege.Deadline) + "."
	}
	if cause == rules.Alongside {
		if gs.adjacentDockTown() == nil {
			return "The berths are busy. Sail in when a ship leaves."
		}
		if gs.hold.Cargo.Amount(economy.GoodPowder) == 0 {
			return "The merchant still needs a way past the brig."
		}
		return "At the helm, press Enter to dock and M to sell your powder."
	}
	if them.Outcome != rules.Afloat && c.Relief {
		return "The merchant can sail in now. The powder only counts once she unloads."
	}
	e := gs.estimatePassage(gs.portRoute(gs.siege.Port, false))
	p := gs.towns.GetByID(gs.siege.Port)
	missing := max(0, fortPowder-p.Market().Stock(economy.GoodPowder))
	if missing == 0 {
		return "The fort has enough powder. The garrison counts its stores on " + dueDate(gs.siege.Deadline) + "."
	}
	if !e.Valid || gs.markedPort() != p {
		return fmt.Sprintf("The fort needs %d crates. You have %s left. Check the chart for another way in.", missing, gs.daysLeft(left))
	}
	return fmt.Sprintf("The fort needs %d crates. You have %s left. Allow %s to return with N and Space.", missing, gs.daysLeft(left), e.span())
}
