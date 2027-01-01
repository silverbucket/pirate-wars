package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

// The starter ship has no name until the captain takes another flagship.
func (gs *GameState) flagshipLabel() string {
	if gs.flagName != "" {
		return gs.flagName
	}
	return gs.flagship.Specs().Name
}

// The yard can preview another candidate, even one who can't command.
// Only show the appointed officer here. They leave the flagship on dispatch.
func (gs *GameState) appointedCaptain() *officer {
	for i := range gs.company.Officers {
		h := gs.company.hero(i)
		if h.Home+1 == gs.fleet.Captain {
			return h
		}
	}
	return nil
}

func (gs *GameState) drawShipOfficer(dst *ebiten.Image, x, y, id int, name, post string) {
	gs.drawPortrait(dst, gs.face(id), x, y, 36)
	strokeRect(dst, image.Rect(x-1, y-1, x+37, y+37), colorBrassDim)
	drawTextFace(dst, truncateText(name, 192, gfx.FaceHeading()), x+46, y, gfx.FaceHeading(), colorText)
	drawTextFace(dst, post, x+46, y+19, gfx.FaceMedium(), menuGold)
}

var manageCrewRect = image.Rect(36, 276, 280, 310)

// The people shown here are the same people who hold posts on the crew
// board. Neither the number of berths nor a longboat order changes them.
func (gs *GameState) drawShipOfficers(dst *ebiten.Image, p *prizeShip) {
	c := &gs.company
	const x = 36
	// Leave room for the captain and three officers. Older saves can have
	// more people without posts. The crew board still lists every one.
	order := c.crewOrder()
	n := min(3, len(order))
	top := manageCrewRect.Min.Y - 38 - 42*(1+n)
	bg := nrgba(5, 23, 30, 230)
	drawCard(dst, image.Rect(24, top, 292, 322), 8, bg, colorBrassDim)
	drawTextFace(dst, "Flagship · "+gs.flagshipLabel(), x, top+7, gfx.FaceHeading(), colorGood)
	gs.drawShipOfficer(dst, x, top+32, c.Command.ID, c.Captain, "Captain (you)")
	for i, index := range order[:n] {
		h := c.hero(index)
		post := string(h.Post)
		if post == "" {
			post = "No post"
		}
		gs.drawShipOfficer(dst, x, top+74+42*i, h.Home+1, h.Name, post)
	}

	const right = 1000
	drawCard(dst, image.Rect(right-12, 70, 1256, 237), 8, bg, colorBrassDim)
	title, line := p.Name+" · No captain", "Hire an officer in port to give this ship a captain."
	if a := c.prizeCommand(p.ID); a != nil {
		h := &a.Officer
		title = "Aboard " + p.Name
		gs.drawShipOfficer(dst, right, 104, h.Home+1, h.Name, fmt.Sprintf("Captain · +%d%% speed", c.helmBonus(h)))
		line = "“If you take this ship, I’ll captain your old one.”"
		if gs.armed == "trade "+p.ID {
			line = "“Give the word and I’ll sail.”"
			if terms := gs.ships.offer.letterTerms; terms != "" {
				line = terms
			}
			if next := gs.ships.offer.next; next.Units > 0 {
				line = "“Or shall I sell the " + next.Good.String() + " instead? Press V to compare.”"
			}
			lot := gs.ships.offer.lot
			if dest := gs.saleDestination(); dest != nil && dest == gs.linePort() && gs.navy.Line.Good == lot.Good {
				line = "“If the patrol is there when I arrive, I’ll keep the " + lot.Good.String() + "."
				if gs.onStation(dest) {
					line = "“The patrol blocks " + lot.Good.String() + " today. If it stays, I’ll keep the load."
				}
				if gs.ships.offer.next.Units > 0 {
					line += " Press V to compare."
				}
				line += "”"
			} else if next := gs.ships.offer.next; next.Units > 0 && gs.onStation(dest) && gs.navy.Line.Good == next.Good {
				line = "“The patrol blocks " + next.Good.String() + " today. Press V to compare.”"
			}
		} else if p.Sale.Units > 0 {
			line = "“I’ll send you the proceeds when we dock.”"
			if terms := gs.ships.offer.letterTerms; terms != "" {
				line = terms
			}
			if other := gs.otherLoad(p); other.Units > 0 {
				line = "“Press L to take the " + other.Good.String() + " back before we part.”"
				if gs.job.accepted {
					after := gs.letterPayAtLoad(gs.job, gs.hold.Cargo.Total()+other.Units)
					if before := gs.letterPayout(gs.job); after < before {
						line = fmt.Sprintf("“Take the %s back with L and the letter pays %dg instead of %dg.”", other.Good, after, before)
					}
				}
			}
		} else if p.Order == toPort && gs.alongside(p) {
			line = "“I’m bound for " + gs.towns.GetByID(p.Port).GetName() + ". I’ll wait for you there.”"
			if p.goods() > 0 {
				line = "“I’ll wait for you with the cargo. I won’t sell anything.”"
			}
		} else if !gs.alongside(p) {
			line = "“Meet me in port to bring me back aboard.”"
		} else if l := gs.ships.offer.purchase; l.Units > 0 {
			line = fmt.Sprintf("“I can buy %s for %dg and sell it at %s. Press J for terms.”", l.Good, l.Cost, gs.saleDestination().GetName())
		} else if lot := gs.ships.offer.lot; lot.Units > 0 {
			line = "“I can sell the " + lot.Good.String() + " at " + gs.markedPort().GetName() + " while you sail on.”"
		}
	} else if h := gs.prizeCandidate(); h != nil {
		role := "Candidate · No post"
		if h.Post != "" {
			role = "Candidate · " + string(h.Post)
		}
		gs.drawShipOfficer(dst, right, 104, h.Home+1, h.Name, role)
		line = gs.commandOffer(h)
		if reason := gs.appointReason(p); reason != "" {
			line = reason
		}
	}
	drawTextFace(dst, title, right, 78, gfx.FaceHeading(), menuGold)
	for i, part := range wrapTextPixels(line, 244, gfx.FaceMedium()) {
		drawTextFace(dst, part, right, 146+16*i, gfx.FaceMedium(), colorText)
	}
	if gs.fleet.Port == "" || gs.watchedEscort() != nil {
		return
	}
	drawCard(dst, image.Rect(right-12, 244, 1256, 322), 8, bg, colorBrassDim)
	drawTextFace(dst, "Trading sloop", right, 250, gfx.FaceHeading(), menuGold)
	if h := &c.Away; h.Name != "" {
		gs.drawShipOfficer(dst, right, 275, h.Home+1, h.Name, "Captain")
	} else if h := gs.appointedCaptain(); h != nil {
		role := "Appointed · Still on flagship"
		if c.prizeCommand(p.ID) == nil && gs.prizeCandidate() == h && gs.appointReason(p) == "" {
			role = "New orders cancel this post."
		}
		gs.drawShipOfficer(dst, right, 275, h.Home+1, h.Name, role)
	} else {
		drawTextFace(dst, "No captain appointed.", right, 282, gfx.FaceMedium(), colorText)
	}
}

func (gs *GameState) manageCrewLabel() string {
	if n := len(gs.company.Officers); n > 3 {
		return fmt.Sprintf("See all %d officers (K)", n)
	}
	return "Manage crew (K)"
}

func (gs *GameState) appointLabel(p *prizeShip) string {
	if a := gs.company.prizeCommand(p.ID); a != nil {
		return "Recall " + firstName(a.Officer.Name) + " (O)"
	}
	if h := gs.prizeCandidate(); h != nil {
		return "Appoint " + firstName(h.Name) + " (O)"
	}
	return "Appoint (O)"
}

func (gs *GameState) commandOffer(h *officer) string {
	cost := map[assignment]string{
		navigator:     "You’ll need a new navigator.",
		gunner:        "Your guns will reload slower.",
		firstMate:     "You’ll lose my boarding bonus.",
		bosun:         "You’ll lose repairs at sea.",
		quartermaster: "Your wounded will heal slower.",
		"":            "I have no post to leave.",
	}[h.Post]
	return fmt.Sprintf("“I can sail her %d%% faster and sell cargo. %s”", gs.company.helmBonus(h), cost)
}
