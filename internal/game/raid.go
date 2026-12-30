package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"

	"pirate-wars/internal/battle"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/world"
)

// The naval battle waits while both decks are in view. Only the battle
// settles the voyage, even when the player loses their ship.
type deckBattle struct {
	*mutiny.Raid
	sea    *duel
	linked bool
	ship   string
	cut    bool
}

var raidStarts = []struct {
	name, ship string
	hands      [2]int
	resolve    float64
	defend     bool
	rival      mutiny.RaidRival
}{
	{"Trader", "Trader", [2]int{7, 6}, 84, false, mutiny.Merchant},
	{"After grape", "Trader", [2]int{4, 6}, 54, false, mutiny.Merchant},
	{"War brig", "Brig", [2]int{14, 6}, 84, false, mutiny.WarBrig},
	{"Defend", "Pirate", [2]int{8, 6}, 82, true, mutiny.Pirate},
	{"Smuggler", "Smuggler", [2]int{7, 6}, 75, false, mutiny.Smuggler},
	{"Privateer", "Privateer", [2]int{10, 6}, 94, false, mutiny.Privateer},
}

func (gs *GameState) practiceRaid(pick int) {
	s := raidStarts[pick]
	gs.openRaid(mutiny.RaidSetup{Seed: rand.Uint32(), Hands: s.hands, Rival: s.rival, Resolve: [2]float64{s.resolve, 84}, Defend: s.defend,
		Opposed: rand.IntN(2) == 1, Offset: rand.Float64()*76 - 38}, pick, s.ship, false)
}

func (gs *GameState) raidFromDuel() {
	d := gs.duel
	v := d.now
	// A hand at another station contributes part of a defender. Use the
	// actual strength at the hooks, including casualties and resolve.
	s := mutiny.RaidSetup{Defend: !v.Grapple.Mine, Resolve: [2]float64{v.Foe.R, v.You.R},
		Opposed: math.Abs(battle.Turn(v.You.Heading, v.Foe.Heading)) > 90,
		Offset:  v.Foe.Position.Sub(v.You.Position).Dot(battle.Forward(v.You.Heading)) * 50}
	s.Rival = d.foe.deck
	p := d.fight.DeckParties()
	s.Hands = [2]int{p.Hands[battle.B], p.Hands[battle.A]}
	if d.voyage || d.escort != nil {
		s.Seed, s.Captain = p.Seed, d.foe.name
		s.Drill = [2]float64{p.Drill[battle.B], p.Drill[battle.A]}
	} else {
		s.Seed = rand.Uint32()
	}
	gs.openRaid(s, 0, d.foe.ship, true)
}

func (gs *GameState) openRaid(s mutiny.RaidSetup, pick int, ship string, linked bool) {
	sea := gs.duel
	if sea == nil || sea.voyage && !linked {
		return
	}
	r := &deckBattle{Raid: mutiny.NewRaid(s), sea: sea, ship: ship, linked: linked}
	// A returning opponent keeps their signature move.
	if sea.voyage {
		h := fnv.New32a()
		h.Write([]byte(s.Captain))
		r.Style = int(h.Sum32() % 3)
		r.You.Name = sea.leader
	} else {
		names := [3][3]string{{"Bess Flint", "Ivo Pike", "Mina Shaw"}, {"Joss Reed", "Kit Dacre", "Nell Ward"}, {"Tomas Grey", "Ada Voss", "Sal Cross"}}
		name := names[r.Style][s.Seed%3]
		r.Pike.Name, r.Setup.Captain = name, name
	}
	b := &brawl{fight: r.Fight, practice: !sea.voyage, pick: pick, raid: r}
	b.reset()
	gs.brawl, gs.duel = b, nil
	ViewType = world.ViewTypeBrawl
}

// Holding the flag until time runs out only repels the attack. With
// their captain down, we can cross before anyone cuts the hooks.
func (r *deckBattle) canTakeShip() bool {
	return r.linked && r.Setup.Defend && r.Ending == mutiny.Won && !r.Pike.Up()
}

func (gs *GameState) leaveRaid(takeShip bool) {
	b := gs.brawl
	r := b.raid
	d := r.sea
	gs.duel, gs.brawl = d, nil
	ViewType = world.ViewTypeBattle
	if !r.linked {
		return
	}
	d.delegated = true
	if b.state == brawlReady {
		return
	}
	result := battle.DeckResult{Played: true, Captured: (r.Ending == mutiny.Won) != r.Setup.Defend, Cut: r.cut}
	result.CounterCapture = takeShip && r.canTakeShip()
	for i, side := range []mutiny.Side{mutiny.Against, mutiny.With} {
		result.Wounded[1-i] = r.Setup.Hands[i] - r.Remaining(side)
	}
	d.orders = battle.Orders{Deck: result}
	gs.stepDuel()
	d.paused = !d.fight.Done()
	if d.paused && !d.asking {
		d.refuse("Hooks free. Press Space to resume sailing.")
	}
}

func (gs *GameState) raidKeys(quit keyItem) KeyMap {
	b := gs.brawl
	r := b.raid
	if b.state == brawlOver && r.canTakeShip() {
		return KeyMap{
			quit,
			{key: []string{"Enter"}, exec: func(gs *GameState) { gs.leaveRaid(true) }},
			{key: []string{"X"}, exec: func(gs *GameState) { gs.leaveRaid(false) }},
		}
	}
	keys := KeyMap{
		quit,
		{key: []string{"Enter"}, exec: func(gs *GameState) {
			switch b.state {
			case brawlReady:
				b.start()
			case brawlOver:
				if r.linked {
					gs.leaveRaid(false)
				} else {
					gs.duel = r.sea
					gs.practiceRaid(b.pick)
				}
			case brawlOn:
				b.paused = false
			}
		}},
		{key: []string{"Escape"}, exec: func(gs *GameState) {
			if !r.linked || b.state == brawlOver {
				gs.leaveRaid(false)
			} else if b.state == brawlOn {
				b.paused = !b.paused
			}
		}},
		{key: []string{"P"}, exec: func(*GameState) {
			if b.state == brawlOn {
				b.paused = !b.paused
			}
		}},
		{key: []string{"E"}, exec: func(*GameState) {
			if b.state != brawlOn || b.paused || r.Setup.Defend {
				return
			}
			recall := r.Runner != nil
			r.OrderRunner()
			switch {
			case recall:
				b.tell("Leave the ropes! Back to the fight.", brawlBlue, 7, 2, nil)
			case r.Runner == nil:
				b.tell("No spare hands. Stand still at the pole to haul.", brawlGold, 7, 2, nil)
			default:
				b.pop("To the ropes!", r.Runner.Vec, brawlBlue)
				b.tell("Escort the hand marked in blue. Clear the gold hats from the flag.", brawlBlue, 7, 2, nil)
			}
		}},
		{key: []string{"F"}, exec: func(*GameState) {
			if b.state == brawlOn && !b.paused {
				r.Follow = !r.Follow
				b.sound("join", .65)
				if r.Follow {
					b.tell("With me! The crew will follow you.", brawlBlue, 6, 2, nil)
				} else {
					b.tell("Spread out! Cover both routes.", brawlBlue, 6, 2, nil)
				}
			}
		}},
		{key: []string{"X"}, exec: func(gs *GameState) {
			if b.state == brawlReady && r.linked && !r.Setup.Defend {
				gs.leaveRaid(false)
				gs.duel.cutFree()
				return
			}
			if b.state != brawlOn || b.paused || r.Setup.Defend {
				return
			}
			if !r.CanRetreat() {
				b.tell("Get back to the rail to cut free.", brawlGold, 8, 2, nil)
				return
			}
			r.cut = true
			r.Finish("You cut the hooks", false)
		}},
	}
	if r.linked {
		return append(keys, keyItem{key: []string{"Space"}, exec: func(gs *GameState) {
			if b.state == brawlReady {
				gs.leaveRaid(false)
			}
		}})
	}
	if b.state == brawlReady || b.state == brawlOver {
		for i := range raidStarts {
			keys = append(keys, keyItem{key: []string{fmt.Sprint(i + 1)}, exec: func(gs *GameState) { gs.duel = r.sea; gs.practiceRaid(i) }})
		}
		keys = append(keys, keyItem{key: []string{"R"}, exec: func(gs *GameState) { gs.duel = r.sea; gs.openRaid(r.Setup, b.pick, r.ship, false); gs.brawl.start() }})
	}
	return keys
}

func (b *brawl) stepRaid() {
	r := b.raid
	r.Step(b.orders)
	b.orders.Fresh = false
	for _, e := range r.Events {
		switch e.Kind {
		case mutiny.RunnerDown:
			b.tell("Your hand is down! Send another with E or take the ropes.", brawlRed, 10, 2.3, nil)
		case mutiny.FlagAlarm:
			b.sound("bell", 1)
			b.pop("To the colours!", r.Flag, brawlGold)
			b.burst(r.Flag, 25, brawlGold, 140)
			msg := r.Pike.Name + " shouts “Save the colours!” Hold off the counterattack."
			if r.Setup.Defend {
				msg = "Your colours are down! Drive them out and take back the flag."
			}
			b.tell(msg, brawlGold, 11, 2.4, nil)
		case mutiny.PowderLit:
			b.sound("grab", .9)
			b.pop("Fuse lit!", e.Vec, brawlRed)
		case mutiny.TrapBurst:
			b.sound("cannon-grape", .8)
			b.burst(e.Vec, 45, brawlGold, 345)
			b.shake, b.stop = 11, .12
		case mutiny.Signature:
			if r.Pike.At == r.You {
				b.pop(raidBlows[r.Style], e.Vec, brawlRed)
			}
		case mutiny.LastExchange:
			b.stop = .18
			b.sound("blade", .95)
			b.pop("Last blow!", e.Vec, brawlGold)
		case mutiny.Protected:
			b.pop("Protected!", e.Vec, brawlGold)
			b.tell("A hand took the blow! Draw the captain away or clear the guard.", brawlGold, 9, 2.2, nil)
		case mutiny.LastStand:
			b.shake, b.stop = 5, .23
			b.sound("parry", 1)
			b.burst(e.Vec, 24, brawlGold, 195)
			b.pop("Last stand!", e.Vec, brawlGold)
			if r.FallingBack > r.T {
				b.tell(r.Pike.Name+" falls back! Chase or take the flag.", brawlGold, 9, 2.2, nil)
			} else {
				b.tell(r.Pike.Name+" makes a last stand! Watch for a sweep.", brawlGold, 9, 2.2, nil)
			}
		case mutiny.BrokenPlank:
			b.shake = 9
			b.burst(e.Vec, 28, brawlGold, 240)
			b.sound("break", 1)
			if r.Powder {
				b.stop = .14
				b.burst(e.Vec, 40, brawlRed, 380)
			}
			b.tell("Plank gone! Use the other crossing.", brawlGold, 7, 2, nil)
		case mutiny.FromHatch:
			b.sound("join", .6)
			if e.Who.Side == mutiny.Against {
				b.tell("More of them from the hatch!", brawlRed, 4, 1.4, nil)
			}
		case mutiny.Broken:
			b.sound("break", .8)
			b.tell("Guard broken! Step out of reach.", brawlRed, 7, 1.4, nil)
		default:
			b.happen(e)
		}
	}
	r.Events = nil
	if r.Ending != mutiny.Fighting {
		b.enter(brawlEnding)
		if r.Ending == mutiny.Won {
			b.sound("join", 1)
		} else {
			b.sound("fall", .9)
		}
		b.shake = 10
		at := r.Flag
		if !r.Pike.Up() {
			at = r.Pike.Vec
		} else if !r.You.Up() || r.cut {
			at = r.You.Vec
		}
		b.burst(at, 40, brawlGold, 300)
	}
}
