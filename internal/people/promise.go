package people

// The principals. These IDs are saved, so they never change.
const (
	Bell   = "bell"
	Bobbin = "bobbin"
)

const (
	BrokeWord     Event = "broke word"     // You turned on a ship you had promised to guard.
	MissedEscort  Event = "missed escort"  // You promised to guard them and weren't there.
	DroppedBounty Event = "dropped bounty" // You gave up a letter they had signed.

	Escorted Event = "escorted"
	Proved   Event = "proved" // You brought back proof of a prize.
	Repaid   Event = "repaid" // You made good an old wrong.
)

// An escort has to be beside the ship for the last day's run into port.
const (
	EscortRange = 8
	EscortTicks = 24
)

// Promise is your word to guard one shipment until it is delivered. A person
// holds one at a time, and it ends when they lose the ship.
type Promise struct {
	Ship     string
	Shipment int    `json:",omitempty"`
	Port     string // Where the shipment is bound.
	Made     int    // Counts from one, like a memory.
	Beside   int    `json:",omitempty"` // Ticks in range without a break.
	Warned   bool   `json:",omitempty"` // You know they are nearing port without you.
}

func (p Promise) Held() bool { return p != (Promise{}) }

// Watch records whether you are in range as one tick passes.
func (p *Promise) Watch(distance int) {
	if distance <= EscortRange {
		p.Beside++
		p.Warned = false
	} else {
		p.Beside = 0
	}
}

// Kept says whether you have guarded them long enough, if they made port now.
// A promise made late in the voyage asks only for the time that was left.
func (p Promise) Kept(tick int) bool {
	return p.Held() && p.Beside >= min(EscortTicks, tick+1-p.Made)
}

func (p Promise) valid(now int) bool {
	return !p.Held() || p.Ship != "" && p.Port != "" && p.Shipment >= 0 && p.Made > 0 && p.Made <= now && p.Beside >= 0 && p.Beside <= now-p.Made
}

// Betrayed means you broke your word and haven't made it good. However much
// they liked you, they won't help until you rescue them or repay them.
func (p Person) Betrayed() bool { return p.Injury.What == BrokeWord || p.Injury.What == BrokePay }

// Helps says whether they will do a friend's favour.
func (p Person) Helps() bool { return p.Friend() && !p.Betrayed() }
