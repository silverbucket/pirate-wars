package game

import (
	"fmt"

	"pirate-wars/internal/ship"
)

const (
	guardRate     = 6
	postCapacity  = 2400
	pointsPerGold = 240
	postRate      = 7
	maxLetterGold = postCapacity / pointsPerGold
)

// Track spent points so the zero value is a full account. The clock runs
// both at sea and ashore. Only signing changes the stored balance.
type postAccount struct {
	Spent, Updated, Peak int
}

func (gs *GameState) postPoints() int {
	if gs.post.Spent == 0 {
		return postCapacity
	}
	elapsed := gs.clock.CurrentTick() - gs.post.Updated
	return min(postCapacity, postCapacity-gs.post.Spent+min(elapsed, postCapacity)*postRate)
}

func (gs *GameState) nextLetterTick() int {
	return gs.clock.CurrentTick() + max(0, (pointsPerGold-gs.postPoints()+postRate-1)/postRate)
}

func (gs *GameState) postNotice() string {
	return "No paid letters here until " + dueDate(gs.nextLetterTick()) + "."
}

func (gs *GameState) grossLetter(steps int) int {
	return min(4+steps/11, gs.postPoints()/pointsPerGold)
}

func (gs *GameState) letterPayout(j courierJob) int {
	return gs.letterPayAtLoad(j, gs.letterLoad())
}

func (gs *GameState) letterPayAtLoad(j courierJob, load int) int {
	if j.legacy {
		return j.reward
	}
	return max(1, j.reward-max(gs.post.Peak, load)) + j.bonus + gs.guardPay(j)
}

// Above the largest possible offer the fee can no longer change.
// This bound survives reload with a smaller configured hold.
func (gs *GameState) letterLoad() int { return min(maxLetterGold, gs.hold.Cargo.Total()) }

func (gs *GameState) trackLetterCargo() {
	if gs.job.accepted {
		gs.post.Peak = max(gs.post.Peak, gs.letterLoad())
	}
}

// Older careers have no post account. Honour letters already signed
// on their fixed terms and apply the allowance to the next signature.
func (gs *GameState) restorePost(s *voyageSave) bool {
	if s.Post != nil {
		p := *s.Post
		if p.Updated < 0 || p.Updated > s.Tick || p.Spent < 0 || p.Spent > postCapacity || p.Peak < 0 || p.Peak > maxLetterGold {
			return false
		}
		gs.post = p
	}
	if s.LetterGuard < 0 || s.LetterGuard > 2 || s.LetterGuardLost < 0 || s.LetterGuardLost > 2-s.LetterGuard ||
		s.LetterGuard+s.LetterGuardLost > 0 && (s.Letter == "" || s.LegacyLetter || s.Post == nil) {
		return false
	}
	if s.Letter == "" {
		return gs.post.Peak == 0 && !s.LegacyLetter && s.Steps == 0 && s.LetterReward == 0 && s.LetterBroker == 0 && s.LetterBonus == 0 && s.ContractDue == 0
	}
	if gs.towns.GetByID(s.Letter) == nil || s.Steps <= 0 || s.LetterBonus != 0 && s.LetterBonus != firstVisit || s.LetterBroker < 0 || s.LetterBroker > gs.company.lastHero()+1 || s.ContractDue < 0 {
		return false
	}
	j := courierJob{guard: s.LetterGuard, lostGuard: s.LetterGuardLost, destination: s.Letter, steps: s.Steps, reward: s.LetterReward, broker: s.LetterBroker, bonus: s.LetterBonus, accepted: true, due: s.ContractDue, legacy: s.Post == nil || s.LegacyLetter}
	if j.legacy {
		// The earliest saves locked the signing officer in place until delivery.
		oldRate := 8 + j.steps/10
		if j.reward < 0 || j.reward > oldRate {
			return false
		}
		if j.reward == 0 {
			j.reward = oldRate
			if h := gs.company.holder(quartermaster); gs.company.oldDuty == quartermaster && h != nil {
				j.broker = h.Home + 1
				j.reward -= h.Share
			}
		}
	} else {
		if j.due != 0 || j.reward <= 0 || j.reward > min(maxLetterGold, 4+j.steps/11) {
			return false
		}
		if gs.post.Peak < gs.letterLoad() || gs.post.Spent < j.reward*pointsPerGold {
			return false
		}
	}
	gs.job = j
	return true
}

// An armed flagship earns one fee. A consort with her own watch earns
// another while she follows. A ship left at the quay cannot guard the mail.
func guardShip(v ship.Ship) bool { return v.Specs().Guns >= ship.Brig.Specs().Guns && v.G > 40 }

func (gs *GameState) mailGuard() int {
	if !guardShip(gs.flagship) || gs.company.readyHands() < gs.company.fullWatch() {
		return 0
	}
	if gs.hasGuardEscort(nil) {
		return 2
	}
	return 1
}

func (gs *GameState) hasGuardEscort(except *prizeShip) bool {
	for _, p := range gs.prizes {
		if p != except && p.Order == withYou && p.Hands >= p.watch() && p.Vessel.G > 40 {
			return true
		}
	}
	return false
}

// The postmaster contributes up to two extra gold toward each watch's
// provisions on smaller contracts. The total fee never exceeds six.
func guardFee(j courierJob) int { return min(guardRate, j.reward+2) }

func (gs *GameState) guardPay(j courierJob) int {
	if j.legacy || j.reward <= 0 {
		return 0
	}
	n := gs.mailGuard()
	if j.accepted {
		n = min(n, j.guard)
	}
	return n * guardFee(j)
}

func (j courierJob) guardLoss(lost int) string {
	reason := "our escort didn’t keep watch"
	if j.guard == 0 {
		reason = "our flagship couldn’t keep guard"
	}
	return fmt.Sprintf("We lost %dg in guard pay because %s.", lost*guardFee(j), reason)
}

// A captain can still undo fleet orders until time advances.
func (gs *GameState) guardRisk() (string, int) {
	if gs.job.guard == 0 {
		return "", 0
	}
	n := gs.mailGuard()
	gold := (gs.job.guard - n) * guardFee(gs.job)
	if gold <= 0 {
		return "", 0
	}
	if n == 0 {
		if gs.flagship.Specs().Guns < ship.Brig.Specs().Guns {
			return "We need a flagship with twelve guns.", gold
		}
		if gs.flagship.G <= 40 {
			return "Our flagship’s guns need repairs.", gold
		}
		return fmt.Sprintf("We’re short %s aboard %s.", countHands(gs.company.fullWatch()-gs.company.readyHands()), gs.flagshipLabel()), gold
	}
	for _, p := range gs.prizes {
		if p.Order == withYou {
			if p.Vessel.G <= 40 {
				return p.Name + " needs her guns repaired.", gold
			}
			return fmt.Sprintf("We’re short %s aboard %s.", countHands(p.watch()-p.Hands), p.Name), gold
		}
	}
	return "We have no escort following us.", gold
}

// A watch can be restored for the next contract, never retroactively.
func (gs *GameState) checkMailGuard() {
	j := &gs.job
	reason, gold := gs.guardRisk()
	if gold == 0 {
		return
	}
	lost := j.guard - gs.mailGuard()
	j.guard -= lost
	j.lostGuard += lost
	msg := fmt.Sprintf("%s We lost %dg in guard pay.", reason, gold)
	gs.record(logEntry{Event: logEvent(msg)})
	if gs.dockTown == nil {
		gs.setNotice(msg)
	}
}
