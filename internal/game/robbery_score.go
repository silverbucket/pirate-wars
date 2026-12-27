package game

import (
	"cmp"
	"fmt"
	"hash/fnv"

	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
)

// Resolve only the unattended fight. Positive means the pirate wins, negative
// means the trader wins, and zero means they separate without a prize.
func (gs *GameState) robberyWinner(trader *npc.Npc) int {
	pirate := gs.pirate.Ship
	// The pair and resolution tick identify this encounter across reloads.
	// Neither ship draws from the wind or traffic stream.
	score := func(n *npc.Npc, hands, skill int) int {
		h := fnv.New64a()
		fmt.Fprintf(h, "%d/%d/%s/%s/%s", gs.seed, gs.clock.CurrentTick(), pirate.GetID(), trader.GetID(), n.GetID())
		v := n.Condition()
		guns := (v.Specs().Guns*v.G + 99) / 100
		return guns*3 + hands + 4*skill + int(h.Sum64()%11)
	}
	a, b := pirate.GetPos(), trader.GetPos()
	w := common.FacingToDelta(gs.wind.Facing) // points downwind
	projection := (b.X-a.X)*w.X + (b.Y-a.Y)*w.Y
	margin := score(pirate, 10, 1) - score(trader, trader.TraderHands(), merchantSkill(trader)) + 6*cmp.Compare(projection, 0)

	damage := func(n *npc.Npc, lost bool) {
		v := n.Condition()
		v.H -= 5
		if lost {
			v.H -= 10
		}
		n.SetCondition(max(1, v.H), v.S, v.G)
	}
	damage(pirate, margin <= -6)
	damage(trader, margin >= 6)
	switch {
	case margin >= 6:
		return 1
	case margin <= -6:
		return -1
	default:
		return 0
	}
}
