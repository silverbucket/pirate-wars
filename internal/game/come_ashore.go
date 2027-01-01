package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

const (
	ashoreScene sceneKind = "come-ashore" // Asking whether this is the end.
	endingScene sceneKind = "ending"      // What became of you.

	youngCaptain = 30 // Before this, stopping is giving up the sea.
)

func (gs *GameState) considerAshore() {
	if ViewType != world.ViewTypeCareer || gs.ending != sailingCareer || gs.retirementReason() != "" {
		return
	}
	gs.checkLastVoyage()
	gs.startScene(scene{Kind: ashoreScene})
}

func (gs *GameState) portPainting(port *town.Town) painting {
	sheet, tile := harbourScene(gs.harbourTile(port))
	return painting{sheet: sheet, tile: tile}
}

// boatman is whoever waits at the steps, in their own words.
func (gs *GameState) boatman() string {
	h := gs.company.spokesman()
	if h == nil {
		return "The boat is waiting at the steps. Nobody in it will meet your eye."
	}
	return fmt.Sprintf("%s, %s, is holding the boat at the steps. “Shall we wait, Captain?”", h.Name, h.yourPost())
}

func (gs *GameState) ashorePage() scenePage {
	port := gs.adjacentDockTown()
	if port == nil {
		return scenePage{}
	}
	s := gs.lifeStory()
	p := scenePage{
		art: gs.portPainting(port), kicker: gs.endingMoment(port.GetName()), title: "Come ashore for good?", face: gs.captainFace(),
		lines: []string{gs.boatman(), "If you stop now, you’ll be remembered as " + inSentence(s.title()) + "."},
	}
	v := s.Last
	switch {
	case v.Done != 0:
		p.lines = append(p.lines, "You set out to "+v.errand()+" before you stopped, and you did it.")
	case s.LastGone:
		p.lines = append(p.lines, "You meant to "+v.errand()+" first. That can’t be done any more.")
	case v.Kind != "":
		p.lines = append(p.lines, "You meant to "+v.errand()+" first. It isn’t done yet.")
	}
	if offer := gs.offerChoice(); offer != "" {
		p.lines = append(p.lines, offer)
	}
	if gs.mustStop() {
		p.title = "Time to come ashore"
		p.lines[0] = fmt.Sprintf("You’re %d, and your sea chest is already in the boat.", gs.captainAge())
		p.lines[1] = "You’ll be remembered as " + inSentence(s.title()) + "."
		p.choices = []sceneChoice{{id: "ashore", label: "Come ashore for good", note: "This ends your career", stay: true, do: gs.retire}}
		return p
	}
	if v.Done == 0 {
		for _, u := range gs.unfinished() {
			if u.same(v) {
				continue
			}
			p.choices = append(p.choices, sceneChoice{id: string(u.Kind), label: "One last voyage, to " + u.errand(), note: gs.errandNote(u), stay: true, do: func() {
				gs.leaveScene()
				gs.nameLastVoyage(u)
			}})
		}
	}
	if len(p.choices) > 0 && v.Kind == "" {
		p.lines = append(p.lines, fmt.Sprintf("A last voyage has no deadline. Finish it and your renown rises by %d.", gs.worth(claim{Kind: lastAim})))
	}
	stop := "Come ashore for good"
	if gs.captainAge() < youngCaptain {
		stop = "Give up the sea"
	}
	p.choices = append(p.choices,
		sceneChoice{id: "ashore", label: stop, note: "This ends your career", stay: true, do: gs.retire},
		sceneChoice{id: "later", label: "Not yet", note: "Back aboard", stay: true, do: gs.leaveScene})
	return p
}

// errandNote says what an errand takes.
func (gs *GameState) errandNote(v lastVoyage) string {
	switch v.Kind {
	case lastWreck:
		return "She lies " + gs.placeName(gs.wreckage.Pos)
	case lastStory:
		if h := gs.lastFriend(v); h != nil && !h.FavorDone {
			return "First do the favor they asked for"
		}
		return "Their story is in Crew (K)"
	case lastPatent:
		i := factionIndex(v.Target)
		return fmt.Sprintf("Standing %d of %d · Services %d of %d", gs.relations[i].Score, protectorStanding, gs.patents[i].Service, protectorService)
	}
	if p := gs.pirateNamed(v.Target); p != nil {
		return fmt.Sprintf("Hunts from %s to %s", gs.towns.GetByID(p.Ports[0]).GetName(), gs.towns.GetByID(p.Ports[1]).GetName())
	}
	return ""
}

func (gs *GameState) endingPage() scenePage {
	port := gs.adjacentDockTown()
	if port == nil {
		return scenePage{}
	}
	e := gs.lifeStory().ending()
	return scenePage{
		art: gs.portPainting(port), kicker: gs.endingMoment(port.GetName()), title: e.title, face: gs.captainFace(), lines: e.lines,
		choices: []sceneChoice{{id: "accounts", label: "Close the book", note: "See your accounts, or start another captain", stay: true, do: gs.closeBook}},
	}
}

func (gs *GameState) closeBook() {
	gs.scene, gs.menuFocus = scene{}, image.Rectangle{}
	ViewType = world.ViewTypeCareer
}

func (gs *GameState) readEnding() {
	if ViewType == world.ViewTypeCareer && gs.ending == retiredCareer {
		gs.startScene(scene{Kind: endingScene})
	}
}

// inSentence keeps a title's capitals but not its opening article.
func inSentence(title string) string {
	for _, a := range []string{"The ", "A "} {
		if len(title) > len(a) && title[:len(a)] == a {
			return string(a[0]+32) + title[1:]
		}
	}
	return title
}
