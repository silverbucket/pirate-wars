package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

// Title practice has its own clock, markets and ships. It cannot save over a career.
type yearAshore struct {
	voyage  *GameState
	opening [3][len(sampleGoods)]int
}

// The practice panel compares the same three goods at three ports.
var sampleGoods = [...]economy.Good{economy.GoodRum, economy.GoodAmmunition, economy.GoodCloth}

func (gs *GameState) previewYear() {
	v := newVoyage(gs.logger, gs.seed)
	p := &yearAshore{voyage: v}
	ports := v.towns.GetTowns()
	for i := range p.opening {
		for j, g := range sampleGoods {
			p.opening[i][j] = ports[i].Market().Stock(g)
		}
	}
	v.passMonths(economy.MonthsPerYear, "A year ashore")
	gs.yearPreview = p
}

func (gs *GameState) drawYear(dst *ebiten.Image) {
	p := gs.yearPreview
	v := p.voyage
	panel := image.Rect(168, 94, 1112, 698)
	fillRoundedRect(dst, panel, 14, nrgba(6, 33, 38, 248))
	strokeRoundedRect(dst, panel, 14, 2, colorBrassDim)
	drawTextCentered(dst, v.months.reason, 640, 134, gfx.FaceDisplay(), menuGold)
	drawTextCentered(dst, v.dateLine(), 640, 205, gfx.FaceHeading(), colorText)
	ornament(dst, 640, 260, 280)
	drawTextCentered(dst, "Goods on the quay   ·   Departure  →  Today", 640, 286, gfx.FaceHeading(), menuGold)
	ports := v.towns.GetTowns()
	for j, g := range sampleGoods {
		x := 580 + j*180
		drawTextCentered(dst, g.Label(), x, 345, gfx.FaceMedium(), menuGold)
		for i, row := range p.opening {
			y := 390 + 45*i
			if j == 0 {
				drawTextFace(dst, ports[i].GetName(), 230, y, gfx.FaceBody(), colorText)
			}
			drawTextCentered(dst, fmt.Sprintf("%d  →  %d", row[j], ports[i].Market().Stock(g)), x, y, gfx.FaceMono(), colorText)
		}
	}
	drawTextCentered(dst, "Practice voyage   ·   Your saved careers are untouched.", 640, 554, gfx.FaceMedium(), colorText)
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}
