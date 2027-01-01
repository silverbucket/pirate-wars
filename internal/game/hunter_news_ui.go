package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const markSighting = "Mark the sighting"

func (gs *GameState) hunterSpeech() audienceSpeech {
	w, _ := gs.hunterNews()
	words := fmt.Sprintf("The %s %s is hunting you, Captain. She was %s %s, heading %s. That’s the last we heard.",
		hullNoun(w.Hull), w.Name, gs.placeName(w.At), gs.seenAgo(w), headingWords(w.Heading))
	advice := "She’ll have moved on since " + careerDate(w.Tick).DayMonth() + ". Choose a route that keeps clear of those waters, or go looking for her."
	if gs.oldWord(w) {
		words += " It’s old news. She could be anywhere by now."
		advice = "Another league port may have heard something newer. Each one only knows what visiting ships have told it."
	}
	return audienceSpeech{"Word of a hunter", words, advice, skullIcon}
}

// leagueSpeech is the harbour master's ordinary greeting. He says plainly when
// no news has come, and what it takes for him to share it.
func (gs *GameState) leagueSpeech() audienceSpeech {
	s := audienceSpeech{"A free harbour", "The crowns can fight over who owns the sea. Here we buy what comes off it. No king’s seal on my desk, Captain.", "You can sell captured cargo here. If you want permission to take cargo from enemy ships, ask for a letter of marque at a port whose nation is at war.", skullIcon}
	if !gs.leagueAlly() {
		s.advice += fmt.Sprintf(" At +%d standing, the harbour master will also warn you of any ship sent to hunt you.", protectorStanding)
	} else if _, ok := gs.hunterNews(); !ok {
		s.title = "No word of a hunter"
		s.words = "No ship has brought me word of a hunter after you, Captain. If one does, you’ll hear where she was last seen, and when."
		s.advice = "That doesn’t mean the sea is clear. Each league port only knows what visiting ships have told it."
	}
	return s
}

func (gs *GameState) hunterButtons() []button {
	o := audienceOrigin()
	w, _ := gs.hunterNews()
	seen := careerDate(w.Tick).DayMonth()
	mark := button{label: markSighting, icon: chartIcon, enabled: gs.canMarkHunter(w), rect: image.Rect(505, 553, 1212, 641).Add(o), action: gs.markHunter,
		displayLabel: "Mark where she was seen on my chart.",
		hint:         "The mark shows where she was on " + seen + ". It won’t follow her."}
	if m := gs.hunterMark; m != nil {
		switch {
		case m.Tick > w.Tick:
			mark.displayLabel = "My chart has a newer sighting."
			mark.hint = "You marked where " + m.Name + " was on " + careerDate(m.Tick).DayMonth() + ". This report is older."
		case m.Hunt != w.Hunt:
			mark.hint += " It replaces your mark for " + m.Name + "."
		case m.Tick < w.Tick:
			mark.hint += " It replaces your older mark from " + careerDate(m.Tick).DayMonth() + "."
		default:
			mark.displayLabel = "The spot is marked on my chart."
			mark.hint = "The mark shows where she was on " + seen + ". Open the chart (M) at sea to plan around it."
		}
	}
	footer := gs.officeFooter(o)
	footer[0].hint = "Ask about cargo and letters of marque."
	return append([]button{mark}, footer...)
}

// drawHunterNews shows the spot on the harbour master's chart, beside what
// little is known about her.
func (gs *GameState) drawHunterNews(dst *ebiten.Image) {
	w, _ := gs.hunterNews()
	box := image.Rect(505, 290, 1212, 539).Add(audienceOrigin())
	chart := image.Rect(box.Min.X, box.Min.Y, box.Min.X+430, box.Max.Y)
	fillRect(dst, box, nrgba(5, 31, 38, 214))

	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.surveyedMap())
	}
	home := gs.dockTown.GetPos()
	// Fit both this quay and the sighting, with room for their names.
	dx, dy := max(home.X-w.At.X, w.At.X-home.X), max(home.Y-w.At.Y, w.At.Y-home.Y)
	scale := min(6, float64(chart.Dx()-150)/float64(max(dx, 1)), float64(chart.Dy()-110)/float64(max(dy, 1)))
	// Keep the edge of the sea out of the picture.
	side := float64(gs.world.Sea().Side) * scale
	left := min(0, max(float64(chart.Dx())-side, float64(chart.Dx())/2-float64(home.X+w.At.X)/2*scale))
	top := min(0, max(float64(chart.Dy())-side, float64(chart.Dy())/2-float64(home.Y+w.At.Y)/2*scale))
	point := func(at common.Coordinates) image.Point {
		return chart.Min.Add(image.Pt(int(left+float64(at.X)*scale), int(top+float64(at.Y)*scale)))
	}
	sea := dst.SubImage(chart).(*ebiten.Image)
	fillRect(sea, chart, colorBgDeep)
	origin := point(common.Coordinates{})
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	factor := scale * float64(gs.world.Sea().Side) / float64(gs.minimapTex.Bounds().Dx())
	op.GeoM.Scale(factor, factor)
	op.GeoM.Translate(float64(origin.X), float64(origin.Y))
	sea.DrawImage(gs.minimapTex, op)
	quay := point(home)
	drawPortFlag(sea, chart, quay, gs.dockTown.GetFlag())
	drawPortName(sea, image.Pt(quay.X-gfx.TextWidthFace(gs.dockTown.GetName(), gfx.FaceHeading())/2, quay.Y+6), gs.dockTown.GetName(), gfx.FaceHeading(), colorText)
	drawSightingMark(sea, chart, point(w.At), quay, w)
	strokeRect(dst, chart, colorBrassDim)
	strokeRect(dst, box, colorBrass)

	x, y := chart.Max.X+22, box.Min.Y+20
	drawTextFace(dst, w.Name, x, y, menuHeadingSmall, menuGold)
	y += 40
	for _, line := range []string{w.Flag + " " + hullNoun(w.Hull), "Heading " + headingWords(w.Heading), tilesAway(home, w.At) + " of here"} {
		drawTextFace(dst, line, x, y, gfx.FaceTitle(), colorText)
		y += 27
	}
	drawDivider(dst, x, box.Max.X-22, y+8, colorBrassDim)
	drawTextFace(dst, "Last seen "+gs.seenAgo(w), x, y+22, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, careerDate(w.Tick).Full(), x, y+49, gfx.FaceTitle(), colorText)
}

// drawSightingMark is a broken ring, unlike the whole ring of a port, with an
// arrow for her heading and the date beside her name.
func drawSightingMark(dst *ebiten.Image, chart image.Rectangle, at, ship image.Point, w hunterSighting) {
	x, y := float32(at.X), float32(at.Y)
	for i := range 8 {
		a := float32(i) * 3.14159 / 4
		var arc vector.Path
		arc.Arc(x, y, 10, a, a+.5, vector.Clockwise)
		for _, pen := range []struct {
			width float32
			ink   color.Color
		}{{5, colorBgDeep}, {2.2, colorDanger}} {
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(pen.ink)
			vector.StrokePath(dst, &arc, &vector.StrokeOptions{Width: pen.width}, op)
		}
	}
	fx, fy := facingVector(w.Heading)
	hx, hy := float32(fx), float32(fy)
	for _, pen := range []struct {
		size float32
		ink  color.Color
	}{{9, colorBgDeep}, {6.5, colorDanger}} {
		drawTriangle(dst, x+hx*pen.size, y+hy*pen.size, x-hx*pen.size*.7-hy*pen.size*.7, y-hy*pen.size*.7+hx*pen.size*.7, x-hx*pen.size*.7+hy*pen.size*.7, y-hy*pen.size*.7-hx*pen.size*.7, pen.ink)
	}
	drawMarkLabel(dst, chart, at, ship, w.Name+" · last seen "+careerDate(w.Tick).Full(), colorDanger)
}

func (gs *GameState) drawHunterMark(dst *ebiten.Image, chart image.Rectangle) {
	if w := gs.hunterMark; w != nil {
		drawSightingMark(dst, chart, gs.chartPoint(chart, w.At), gs.chartPoint(chart, gs.player.GetPos()), *w)
	}
}
