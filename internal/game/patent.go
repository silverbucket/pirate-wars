package game

import "pirate-wars/internal/economy"

// The flag's slot records the issuer. Granted is one-based so the first
// tick of a career can be distinguished from a title never awarded.
type patent struct {
	Service     int
	Granted     int
	PassageYear int `json:",omitempty"`
}

const (
	protectorService  = 3
	protectorStanding = 60
)

// Call honour when a rescue, relief lot or prize is settled. Neither replaying the log nor hearing another report counts.
func (gs *GameState) honour(flag string) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	p := &gs.patents[i]
	p.Service = min(protectorService, p.Service+1)
	gs.checkPatent(flag)
}

func (gs *GameState) checkPatent(flag string) {
	i := factionIndex(flag)
	if i < 0 || gs.relations[i].Score < protectorStanding {
		return
	}
	p := &gs.patents[i]
	if p.Service == protectorService && p.Granted == 0 {
		p.Granted = gs.clock.CurrentTick() + 1
		gs.record(logEntry{Event: logEvent(flag + " · Awarded Harbour Protector")})
	}
}

func (gs *GameState) patentLabel(flag string) string {
	i := factionIndex(flag)
	if i < 0 || gs.patents[i].Granted == 0 {
		return ""
	}
	if gs.relations[i].Score < protectorStanding {
		return "Harbour Protector suspended"
	}
	return "Harbour Protector"
}

func (gs *GameState) validPatents() bool {
	for i, p := range gs.patents {
		if p.PassageYear < 0 || p.PassageYear > gs.month()/economy.MonthsPerYear+1 || p.PassageYear > 0 && p.Granted == 0 {
			return false
		}
		if p.Service < 0 || p.Service > protectorService || p.Granted < 0 || p.Granted > gs.clock.CurrentTick()+1 {
			return false
		}
		if p.Granted != 0 && p.Service < protectorService {
			return false
		}
		if p.Granted == 0 && p.Service == protectorService && gs.relations[i].Score >= protectorStanding {
			return false
		}
	}
	return true
}
