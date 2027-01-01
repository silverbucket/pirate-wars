package game

import (
	"fmt"
	"strconv"

	"pirate-wars/internal/common"
)

// The last voyage is one thing a captain wants finished before coming ashore.
// It has no deadline, and changing your mind costs nothing until it's done.
type lastVoyageKind string

const lastVoyageDone DeedKind = "last voyage"

const (
	lastStory  lastVoyageKind = "story"  // An officer's ambition.
	lastWreck  lastVoyageKind = "wreck"  // The ship you lost.
	lastPirate lastVoyageKind = "pirate" // A captain under the hook pennant.
	lastPatent lastVoyageKind = "patent" // Harbour Protector.
)

type lastVoyage struct {
	Kind    lastVoyageKind
	Target  string // The officer's Home, the pirate's ship ID or the flag.
	Name    string // Who it was, kept in case they're gone by the end.
	Goal    ambitionGoal
	Captain int  // The command it belongs to. A successor names their own.
	Named   int  // One-based ticks.
	Won     bool `json:",omitempty"` // You beat the pirate. It counts once the battle is over.
	Done    int
}

var storyErrands = [...]string{
	earnShare:  "earn %s a share of a ship",
	chartLight: "chart the shoals with %s",
	supplyInn:  "stock the inn for %s",
	supplyLoft: "supply the sail loft for %s",
	findWreck:  "find the wreck %s is looking for",
	teachWatch: "see %s train the watch",
}

// errand reads after "to", such as "beat Silas Crane".
func (v lastVoyage) errand() string {
	switch v.Kind {
	case lastStory:
		return fmt.Sprintf(storyErrands[v.Goal], firstName(v.Name))
	case lastWreck:
		return "go back to the ship you lost"
	case lastPirate:
		return "beat " + v.Name
	default:
		return "be made " + v.Name + " Harbour Protector"
	}
}

func (v lastVoyage) same(o lastVoyage) bool { return v.Kind == o.Kind && v.Target == o.Target }

// ownLastVoyage is empty when the one on record belonged to an earlier captain.
func (gs *GameState) ownLastVoyage() lastVoyage {
	if gs.lastVoyage.Captain != gs.company.Command.ID {
		return lastVoyage{}
	}
	return gs.lastVoyage
}

// unfinished is what you'd leave behind by coming ashore now, closest first.
func (gs *GameState) unfinished() []lastVoyage {
	var out []lastVoyage
	if gs.wreckage.Present {
		out = append(out, lastVoyage{Kind: lastWreck})
	}
	c := &gs.company
	var friend *officer
	for i := range c.Officers {
		if h := c.hero(i); !h.AmbitionDone && (friend == nil || h.trust(c.Command.ID) > friend.trust(c.Command.ID)) {
			friend = h
		}
	}
	if friend != nil {
		out = append(out, lastVoyage{Kind: lastStory, Target: strconv.Itoa(friend.Home), Name: friend.Name, Goal: friend.goal()})
	}
	best := -1
	for i, r := range gs.relations {
		if gs.patents[i].Granted == 0 && r.Score > 0 && rivalFlag(common.Flags[i].Name) != "" && (best < 0 || r.Score > gs.relations[best].Score) {
			best = i
		}
	}
	if best >= 0 {
		out = append(out, lastVoyage{Kind: lastPatent, Target: common.Flags[best].Name, Name: common.Flags[best].Name})
	}
	var seen *pirateState // Whoever you saw last. Nobody swears to beat a stranger.
	for _, p := range gs.pirates {
		if p.SightTick >= 0 && (seen == nil || p.SightTick > seen.SightTick) {
			seen = p
		}
	}
	if seen != nil {
		out = append(out, lastVoyage{Kind: lastPirate, Target: seen.Ship.GetID(), Name: seen.Ship.GetName()})
	}
	return out
}

func (gs *GameState) nameLastVoyage(v lastVoyage) {
	if gs.ownLastVoyage().Done != 0 {
		return
	}
	v.Captain, v.Named = gs.company.Command.ID, gs.clock.CurrentTick()+1
	gs.lastVoyage = v
	msg := "Your last voyage is to " + v.errand() + "."
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg + " Take as long as you need.")
}

// lastVoyageGone says the thing can no longer be finished.
func (gs *GameState) lastVoyageGone(v lastVoyage) bool {
	switch {
	case v.Kind == "" || v.Done != 0:
		return false
	case v.Kind == lastStory:
		h := gs.lastFriend(v)
		return h == nil || h == &gs.company.Former.Hero && !h.AmbitionDone // They left for good.
	case v.Kind == lastPirate:
		return !v.Won && gs.pirateNamed(v.Target) == nil
	}
	return false
}

func (gs *GameState) lastFriend(v lastVoyage) *officer {
	home, err := strconv.Atoi(v.Target)
	if err != nil {
		return nil
	}
	return gs.company.person(home + 1)
}

// checkLastVoyage finishes it once the voyage records show it’s done.
func (gs *GameState) checkLastVoyage() {
	v := gs.ownLastVoyage()
	if v.Kind == "" || v.Done != 0 {
		return
	}
	switch v.Kind {
	case lastStory:
		if h := gs.lastFriend(v); h == nil || !h.AmbitionDone {
			return
		}
	case lastWreck:
		if gs.wreckage.Present {
			return
		}
	case lastPatent:
		if i := factionIndex(v.Target); i < 0 || gs.patents[i].Granted == 0 {
			return
		}
	case lastPirate:
		if !v.Won {
			return
		}
	}
	gs.lastVoyage.Done = gs.clock.CurrentTick() + 1
	gs.happened(Deed{Kind: lastVoyageDone, Claims: []claim{{lastAim, "", v.errand()}}})
	gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: "Your last voyage is done. Come ashore at any open port (V, C) when you’re ready."})
}

// beatLastPirate runs when you beat the pirate in hand and your ship still floats.
func (gs *GameState) beatLastPirate() {
	if v := gs.ownLastVoyage(); v.Kind == lastPirate && v.Done == 0 && v.Target == gs.pirate.Ship.GetID() {
		gs.lastVoyage.Won = true
	}
}

func (gs *GameState) validLastVoyage() bool {
	v, now := gs.lastVoyage, gs.clock.CurrentTick()+1
	if v.Kind == "" {
		return v == lastVoyage{}
	}
	if !gs.company.knownCaptain(v.Captain) || v.Named < 1 || v.Named > now || v.Done < 0 || v.Done > now || v.Done != 0 && v.Done < v.Named || v.Won && v.Kind != lastPirate {
		return false
	}
	switch v.Kind {
	case lastStory:
		_, err := strconv.Atoi(v.Target)
		return err == nil && v.Name != "" && v.Goal >= 0 && int(v.Goal) < len(storyErrands)
	case lastWreck:
		return true
	case lastPirate:
		return v.Name != "" && v.Target != ""
	case lastPatent:
		return factionIndex(v.Target) >= 0 && v.Name == v.Target
	}
	return false
}

func (gs *GameState) lastVoyageStatus(v lastVoyage) string {
	switch {
	case v.Done != 0:
		return "Your last voyage is done. You set out to " + v.errand() + "."
	case gs.lastVoyageGone(v):
		return "You can no longer " + v.errand() + ". Come ashore, or name another last voyage."
	}
	return "Your last voyage is to " + v.errand() + "."
}
