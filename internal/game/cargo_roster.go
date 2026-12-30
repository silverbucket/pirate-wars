package game

import (
	"fmt"
	"image"
	"maps"
	"slices"
	"strconv"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

const rosterRows = 6

func (s *scene) onlyRoster() bool { return s.Kind == cargoScene && !s.Sorting }
func (s *scene) rosterOpen() bool { return s.roster > 0 || s.onlyRoster() }

// Distant ships can be inspected but never receive a transfer.
func (gs *GameState) rosterPage(near cargoFleet) cargoFleet {
	f := slices.Clone(near)
	for _, p := range gs.prizes {
		if !gs.alongside(p) {
			f = append(f, p.cargoView())
		}
	}
	start := (max(1, gs.scene.roster) - 1) * rosterRows
	return f[start:min(len(f), start+rosterRows)]
}

// Opening a ship changes the pair on screen. No goods or hands move.
func (s *scene) openRosterShip(id string) {
	if s.Sorting && s.Source == id {
		s.Source = s.Target
	}
	s.Target, s.roster, s.fromShips = id, 0, false
}

func (gs *GameState) leaveRoster() {
	if gs.scene.onlyRoster() || gs.scene.fromShips {
		gs.closeCargo()
		return
	}
	gs.scene.roster = 0
}

func (gs *GameState) rosterKey(f cargoFleet, key string) bool {
	s := &gs.scene
	switch key {
	case "F", "Escape":
		gs.leaveRoster()
	case "Enter":
		if s.Kind == cargoScene && s.Sorting && (len(s.Crew) > 0 || len(s.Moves) > 0) {
			gs.chooseScene(0)
		} else {
			gs.leaveRoster()
		}
	case "Left", "Up":
		s.roster = max(1, s.roster-1)
	case "Right", "Down":
		s.roster = min(1+len(gs.prizes)/rosterRows, max(1, s.roster)+1)
	default:
		i, err := strconv.Atoi(key)
		if err != nil || i < 1 || i > rosterRows {
			return false
		}
		i += (max(1, s.roster) - 1) * rosterRows
		if i <= len(f) && !s.onlyRoster() {
			s.openRosterShip(f[i-1].id)
		}
	}
	return true
}

func (gs *GameState) rosterButtons(f cargoFleet) []button {
	s := &gs.scene
	var out []button
	add := func(r image.Rectangle, label string, style buttonStyle, action func()) {
		out = append(out, button{rect: r, label: label, enabled: true, style: style, action: action})
	}
	for i, h := range gs.rosterPage(f) {
		y := 153 + i*80
		out = append(out, button{rect: image.Rect(114, y, 1166, y+74), label: h.name, enabled: f.get(h.id) != nil && !s.onlyRoster(),
			action: func() { s.openRosterShip(h.id) }})
	}
	if len(gs.prizes) >= rosterRows {
		if s.roster > 1 {
			add(image.Rect(948, 73, 1048, 114), "Previous", btnGhost, func() { gs.rosterKey(f, "Left") })
		}
		if max(1, s.roster) <= len(gs.prizes)/rosterRows {
			add(image.Rect(1055, 73, 1153, 114), "Next", btnGhost, func() { gs.rosterKey(f, "Right") })
		}
	}
	if len(f) > 1 {
		proposal := scene{}
		proposal.balanceWatches(f)
		if !maps.Equal(proposal.Crew, s.Crew) {
			add(image.Rect(126, 666, 322, 716), "Balance crew", btnInfo, func() { s.Crew = proposal.Crew })
		}
		if len(s.Crew) > 0 {
			add(image.Rect(335, 666, 506, 716), "Reset crew", btnGhost, func() {
				s.Crew = nil
				if gs.company.readyHands() < 2 {
					s.TakeHull = false
				}
			})
		}
	}
	label := "Back"
	if s.Sorting && !s.fromShips {
		label = "Back to crew & cargo"
	}
	if s.Kind != cargoScene && !s.Sorting {
		label = "Back to loot"
	}
	x := 1154
	if s.Kind == cargoScene && (len(s.Crew) > 0 || len(s.Moves) > 0) {
		add(image.Rect(x-187, 666, x, 716), "Apply changes", btnPrimary, func() { gs.chooseScene(0) })
		x -= 201
		if s.fromShips {
			label = "Cancel"
		}
	}
	add(image.Rect(x-199, 666, x, 716), label, btnGhost, gs.leaveRoster)
	return out
}

func (gs *GameState) rosterHint(f cargoFleet) string {
	switch {
	case len(f) == 1:
		return "Meet your other ships to move crew or cargo."
	case !gs.scene.Sorting:
		return "Choose which ship will receive the loot."
	default:
		return "Click a ship to open Crew & cargo."
	}
}

func (gs *GameState) crewSummary(f cargoFleet) string {
	var from, to []string
	count := 0
	for _, h := range f {
		d := h.fit - h.originalFit(gs)
		name := h.name
		if name == "Your flagship" {
			name = "your flagship"
		}
		if d < 0 {
			from = append(from, name)
		}
		if d > 0 {
			to = append(to, name)
			count += d
		}
	}
	if count == 0 {
		return ""
	}
	if len(from) == 1 && len(to) == 1 {
		return fmt.Sprintf("%s will move from %s to %s.", handCount(count), from[0], to[0])
	}
	if len(to) == 1 {
		return fmt.Sprintf("%s will move from %d ships to %s.", handCount(count), len(from), to[0])
	}
	return fmt.Sprintf("%s will change ships. Review the new crew counts before confirming.", handCount(count))
}

func (gs *GameState) drawRoster(dst *ebiten.Image, near cargoFleet) {
	page := gs.rosterPage(near)
	buttons := gs.buttons
	if len(buttons) < len(page) {
		buttons = gs.rosterButtons(near)
	}
	drawBoard(dst, image.Rect(64, 35, 1216, 765))
	drawTextFace(dst, "All ships", 126, 66, menuHeading, menuGold)
	drawTextFace(dst, gs.rosterHint(near), 352, 84, gfx.FaceHeading(), colorText)
	for _, col := range []struct {
		x     int
		title string
	}{{209, "SHIP"}, {436, "FIT CREW"}, {659, "HOLD"}, {793, "CARGO"}} {
		drawTextFace(dst, col.title, col.x, 125, gfx.FaceSmall(), menuGold)
	}
	for i, h := range page {
		row := buttons[i]
		r := row.rect
		y := r.Min.Y
		if row.hovered && row.enabled {
			drawCard(dst, r, 6, nrgba(101, 58, 18, 195), menuGold)
		} else {
			fillRect(dst, r, nrgba(6, 18, 20, 145))
		}
		gs.ships.scene.Hull(dst, world.DuelHull{Class: strings.ToLower(h.vessel.Specs().Name), X: 159, Y: float64(y + 35), Heading: .72, Flag: 0x13798b, Canvas: .25, Scale: 1.26}, world.DuelLook{Reduced: true})
		drawTextFace(dst, truncateText(h.name, 210, gfx.FaceTitle()), 209, y+3, gfx.FaceTitle(), menuGold)
		where := h.vessel.Specs().Name + " · Flagship"
		captain := "Captain · " + gs.company.Captain
		berths := gs.company.berths()
		if p := h.prize; p != nil {
			where = p.Vessel.Specs().Name + " · With you"
			berths = p.berths()
			captain = "No captain"
			if a := gs.company.prizeCommand(p.ID); a != nil {
				captain = "Captain · " + a.Officer.Name
			}
			if p.Order == berthed {
				where = "At " + gs.towns.GetByID(p.Port).GetName()
			}
			if p.Order == toPort {
				where = "Bound for " + gs.towns.GetByID(p.Port).GetName()
			}
		}
		drawTextFace(dst, truncateText(where, 210, gfx.FaceMedium()), 209, y+28, gfx.FaceMedium(), colorText)
		drawTextFace(dst, truncateText(captain, 210, gfx.FaceMedium()), 209, y+49, gfx.FaceMedium(), colorTextMuted)
		status, ink := "Full sails", colorGood
		if h.fit < h.watch {
			status, ink = fmt.Sprintf("Full sails need %d more", h.watch-h.fit), colorWarn
		}
		if h.fit > h.watch {
			status = fmt.Sprintf("%d to spare", h.spare())
		}
		crew := handCount(h.fit)
		if old := h.originalFit(gs); old != h.fit {
			crew = fmt.Sprintf("%d → %s", old, crew)
		}
		drawTextFace(dst, crew, 436, y+3, gfx.FaceTitle(), colorText)
		drawTextFace(dst, status, 436, y+28, gfx.FaceMedium(), ink)
		// Sick and wounded hands keep their berths through a transfer.
		occupied := berths - (h.maxFit - h.fit)
		drawTextFace(dst, fmt.Sprintf("%d of %d berths filled", occupied, berths), 436, y+49, gfx.FaceMedium(), colorTextMuted)
		c := &h.hold
		drawTextFace(dst, fmt.Sprintf("%d / %d", c.Capacity()-h.free(), c.Capacity()), 659, y+10, gfx.FaceTitle(), colorText)
		drawProgressBar(dst, image.Rect(659, y+45, 749, y+55), float64(c.Capacity()-h.free())/float64(c.Capacity()), menuGold)
		x := 789
		parcel := c.Parcel
		if h.order.Seal {
			parcel = gs.hailedTrader().Parcel()
		}
		dy := y + 19
		if parcel.Space() != 0 {
			drawTextFace(dst, sentence(parcel.Kind), 793, y+43, gfx.FaceMedium(), menuGold)
			dy = y + 5
		}
		manifest, _ := h.projected()
		kinds := 0
		for _, q := range manifest {
			if q > 0 {
				kinds++
			}
		}
		if c.OpenCrate && parcel.Space() == 0 && kinds <= 3 {
			dy = y + 5
			drawTextFace(dst, "Open crate · "+counted(h.vessel.OpenRounds, "round"), 793, y+43, gfx.FaceMedium(), menuGold)
		}
		if kinds > 3 {
			dy = y + 3
			if parcel.Space() > 0 {
				dy = y
			}
		}
		i := 0
		for _, g := range economy.AllGoods {
			q := manifest[g]
			if q == 0 {
				continue
			}
			if kinds > 3 {
				spacing := 30
				if parcel.Space() > 0 {
					spacing = 21
				}
				cx, cy := x+i%4*55, dy+i/4*spacing
				cargoIcon(g).draw(dst, cx, cy, spacing)
				drawTextFace(dst, strconv.Itoa(q), cx+spacing+2, cy+(spacing-16)/2, gfx.FaceMedium(), colorText)
				i++
				continue
			}
			cargoIcon(g).draw(dst, x, dy, 36)
			drawTextFace(dst, strconv.Itoa(q), x+39, dy+9, gfx.FaceHeading(), colorText)
			x += 68
		}
		if !c.OpenCrate && c.Total()+h.order.Size() == 0 {
			drawTextFace(dst, "Empty", 793, y+27, gfx.FaceHeading(), colorTextMuted)
		}
		if row.enabled {
			action := "Crew & cargo  →"
			if !gs.scene.Sorting {
				action = "Choose loot  →"
			}
			drawTextRight(dst, action, 1144, y+27, gfx.FaceHeading(), colorGood)
		} else if h.prize != nil {
			drawTextRight(dst, "Out of reach", 1144, y+27, gfx.FaceMedium(), colorTextMuted)
		}
	}
	summary := gs.crewSummary(near)
	for _, b := range buttons[len(page):] {
		if b.label == "Balance crew" && summary == "" {
			summary = "Balance crew previews a split based on how many hands each ship needs."
		}
		gs.drawMenuButton(dst, b)
	}
	drawTextFace(dst, summary, 129, 634, gfx.FaceMedium(), colorText)
}
