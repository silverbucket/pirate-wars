package main

import (
	"fmt"
	"slices"
)

type assignment string

const (
	navigator     assignment = "Navigator"
	gunner        assignment = "Gunner"
	bosun         assignment = "Bosun"
	firstMate     assignment = "First mate"
	quartermaster assignment = "Quartermaster"
)

// The crew screen shows the posts in this order on every hull.
var posts = [...]assignment{navigator, gunner, bosun, firstMate, quartermaster}

// A sloop has places for three officers. Bigger hulls bring more.
const sloopPosts = 3

func (c *shipCompany) postLimit() int { return sloopPosts }

func (c *shipCompany) holder(post assignment) *officer {
	if post == "" {
		return nil
	}
	for i := range c.Officers {
		if c.Officers[i].Post == post {
			return &c.Officers[i]
		}
	}
	return nil
}

func (c *shipCompany) postsHeld() int {
	n := 0
	for _, h := range c.Officers {
		if h.Post != "" {
			n++
		}
	}
	return n
}

func (c *shipCompany) validPosts() bool {
	seen := map[assignment]bool{}
	for _, h := range c.Officers {
		if h.Post == "" {
			continue
		}
		if seen[h.Post] || !slices.Contains(posts[:], h.Post) {
			return false
		}
		seen[h.Post] = true
	}
	return len(seen) <= c.postLimit() && (c.Away.Post == "" || slices.Contains(posts[:], c.Away.Post))
}

// berthReason explains why nobody else can join. An officer commanding the
// trading sloop keeps their place aboard.
func (c *shipCompany) berthReason() string {
	n := len(c.Officers)
	if c.Away.Name != "" {
		n++
	}
	if n >= c.postLimit() {
		return fmt.Sprintf("Only %d officers fit. In port, one can wait ashore. Open their page in Crew (K).", c.postLimit())
	}
	return ""
}

// spokesman talks to the hands for the captain.
func (c *shipCompany) spokesman() *officer {
	if h := c.holder(firstMate); h != nil {
		return h
	}
	if len(c.Officers) == 0 {
		return nil
	}
	return &c.Officers[0]
}

// postWork says what this officer adds in a post, in words a new captain can use.
func (gs *GameState) postWork(post assignment, h *officer) string {
	switch post {
	case navigator:
		work := fmt.Sprintf("Steers your routes %d%% faster, %d%% more close to the wind.", gs.company.helmBonus(h), h.CloseBonus)
		if h.XP == 0 {
			return work + " Needs 1 XP to plot port routes."
		}
		return work + " Plots port routes. Hunts 2 tiles farther."
	case gunner:
		return fmt.Sprintf("Saves %d hull when you clash with a ship.", h.hullSaved())
	case bosun:
		return fmt.Sprintf("Mends %d hull at sea for each kit. Bigger port repairs cost 1g less.", h.patchSize())
	case firstMate:
		saved := "a hand"
		if n := h.handsSaved(); n > 1 {
			saved = fmt.Sprintf("%d hands", n)
		}
		work := fmt.Sprintf("Leads boarders and saves %s. Payday lifts morale 3 more.", saved)
		if h.fitToSucceed() {
			return work + " Takes over if you fall."
		}
		return work + " Too hurt to take over."
	case quartermaster:
		return fmt.Sprintf("Heals %d hands a month. Finds a second letter for a %dg share.", h.treatmentRate(), h.Share)
	}
	return "Off watch. Give them a post to put them to work."
}

// postExtra adds what only fits on the officer's own page.
func (gs *GameState) postExtra(h *officer) string {
	switch h.Post {
	case firstMate:
		return fmt.Sprintf(" Trains hands %d times as fast.", gs.company.trainingRate())
	case quartermaster:
		c := h.cooking()
		extra := fmt.Sprintf(" Each fed month lifts morale %d. Hunger and missed pay cost less morale.", c.morale)
		if c.portions > 0 {
			extra += " Rations feed a third more hands."
		}
		return extra + " They can stock food as you leave port. Set the order in Supplies (U)."
	}
	return ""
}

// postJob is the short version for the crew screen.
func postJob(post assignment) string {
	return map[assignment]string{
		navigator:     "Steers your routes",
		gunner:        "Drills the guns",
		bosun:         "Mends at sea",
		firstMate:     "Leads boarders",
		quartermaster: "Tends the wounded",
	}[post]
}

// vacancy says what the ship goes without. Nothing else changes.
func vacancy(post assignment) string {
	return map[assignment]string{
		navigator:     "Nobody steers your routes",
		gunner:        "Nobody drills the guns",
		bosun:         "Nobody mends at sea",
		firstMate:     "Nobody takes over if you fall",
		quartermaster: "The wounded heal slowly",
	}[post]
}

// postReason explains why an officer can't take a post. Swapping two officers
// is always possible.
func (c *shipCompany) postReason(h *officer, post assignment) string {
	if post != "" && h.Post == "" && c.holder(post) == nil && c.postsHeld() >= c.postLimit() {
		return fmt.Sprintf("Your ship has %d posts to fill. Swap with somebody or free a post first.", c.postLimit())
	}
	return ""
}

// setPost moves one officer. Whoever held the post takes the one they left.
func (gs *GameState) setPost(index int, post assignment) bool {
	c := &gs.company
	h := c.hero(index)
	if h.Post == post {
		return false
	}
	if reason := c.postReason(h, post); reason != "" {
		gs.setNotice(reason)
		return false
	}
	steered := c.helmsman() != nil
	prior := c.holder(post)
	if prior != nil {
		prior.Post = h.Post
	}
	h.Post = post
	msg := h.Name + " is now " + string(post)
	if post == "" {
		msg = h.Name + " has no post now"
	} else if prior != nil && prior.Post != "" {
		msg += " · " + prior.Name + " is " + string(prior.Post)
	} else if prior != nil {
		msg += " · " + prior.Name + " has no post"
	}
	gs.setNotice(msg)
	gs.watchChanged(steered)
	return true
}

// watchChanged stops sailing orders the new watch can't carry out.
func (gs *GameState) watchChanged(steered bool) {
	c := &gs.company
	gs.refreshLetters()
	gs.preview = nil
	steers := c.helmsman() != nil
	if steered != steers && (gs.course.Active || gs.pursuit.Mode != 0) {
		msg := "Steering stopped · Choose a Navigator (K)"
		if steers {
			msg = c.helmName() + " has the helm · N to set the course again"
		} else if gs.pursuit.Mode != 0 {
			msg = "Pursuit stopped · Choose a Navigator (K)"
		}
		gs.stopCourse(msg)
		gs.notice.atSea = msg
	}
	if gs.course.PortID != "" && !gs.canPlotPort() {
		gs.clearCourse()
		msg := "Port course stopped · Navigator needs 1 XP"
		if !steers {
			msg = "Port course stopped · Choose a Navigator (K)"
		}
		gs.setNotice(msg)
		gs.notice.atSea = msg
	}
}
