package game

const (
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
	return max(1, j.reward-max(gs.post.Peak, load)) + j.bonus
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
	if s.Letter == "" {
		return gs.post.Peak == 0 && !s.LegacyLetter && s.Steps == 0 && s.LetterReward == 0 && s.LetterBroker == 0 && s.LetterBonus == 0 && s.ContractDue == 0
	}
	if gs.towns.GetByID(s.Letter) == nil || s.Steps <= 0 || s.LetterBonus != 0 && s.LetterBonus != firstVisit || s.LetterBroker < 0 || s.LetterBroker > gs.company.lastHero()+1 || s.ContractDue < 0 {
		return false
	}
	j := courierJob{destination: s.Letter, steps: s.Steps, reward: s.LetterReward, broker: s.LetterBroker, bonus: s.LetterBonus, accepted: true, due: s.ContractDue, legacy: s.Post == nil || s.LegacyLetter}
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
