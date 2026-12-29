package mutiny

import "math"

type RaidRival int

const (
	Merchant RaidRival = iota
	WarBrig
	Pirate
	Smuggler
	Privateer
)

func (r *Raid) Watch(m *Man) bool {
	return m != nil && (m == r.Guards[0] || m == r.Guards[1])
}

// Send the closest available shipmate, or recall them. The rest can keep
// following the captain. No new hand appears if the runner goes down.
func (r *Raid) OrderRunner() {
	if r.Setup.Defend || r.Ending != Fighting {
		return
	}
	if r.Runner != nil {
		r.Runner = nil
		return
	}
	best := math.Inf(1)
	for _, m := range r.Men {
		if m.Kind == Hand && m.Side == With && m.Up() && dist(m.Vec, r.Flag) < best {
			r.Runner, best = m, dist(m.Vec, r.Flag)
		}
	}
}

func (r *Raid) workRopes() {
	r.Contested, r.Reclaiming, r.HaulingFlag = false, false, nil
	present, defender := false, false
	for _, m := range r.Men {
		d := dist(m.Vec, r.Flag)
		if !m.Up() || d >= FlagRadius {
			continue
		}
		free := m.Stun == 0 && m.Flash == 0 && m.Swing == 0 && m.Wind <= 0
		if m == r.You && (r.Blocking || r.busy) {
			free = false
		}
		if !r.attacking(m) {
			r.Contested = true
			if free {
				defender = true
			}
			continue
		}
		present = true
		if free && d < RopeReach && (m == r.You || m == r.Runner || r.Setup.Defend) {
			r.HaulingFlag = m
		}
	}
	if r.Contested {
		r.HaulingFlag = nil
	}
	if !present && defender && r.Taken > 0 {
		r.Reclaiming = true
		r.Taken = max(0, r.Taken-Step/4)
	}
	if r.HaulingFlag == nil {
		return
	}
	r.Taken = min(1, r.Taken+Step/FlagTime)
	if !r.Alarm && r.Taken >= .5 {
		r.Alarm = true
		r.FallingBack = 0
		r.nextCall[r.defender()] = r.T
		r.say(Event{Kind: FlagAlarm, Vec: r.Flag})
	}
	if r.Taken >= 1 {
		r.Finish("The colours changed hands", true)
	}
}

// Only a boarder can trip the fuse. The blast can catch either party.
func (r *Raid) tickTrap() {
	if r.Setup.Rival != Smuggler || r.Fuse < 0 {
		return
	}
	if r.Fuse == 0 {
		for _, m := range r.Men {
			if m.Up() && r.attacking(m) && dist(m.Vec, r.Trap) < TrapRadius {
				r.Fuse = 2
				r.say(Event{Kind: PowderLit, Vec: r.Trap})
				break
			}
		}
		return
	}
	r.Fuse -= Step
	if r.Fuse > 0 {
		return
	}
	r.Fuse = -1
	for _, m := range r.Men {
		if m.Up() && dist(m.Vec, r.Trap) < TrapRadius {
			m.Wind, m.Stun = 0, 1
			r.wound(m, 5)
		}
	}
	r.say(Event{Kind: TrapBurst, Vec: r.Trap})
}
