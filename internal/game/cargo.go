package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/economy"

	"github.com/hajimehoshi/ebiten/v2"
)

func cargoIcon(g economy.Good) menuIcon {
	switch g {
	case economy.GoodRum:
		return rumIcon
	case economy.GoodAmmunition:
		return powderIcon
	case economy.GoodCloth:
		return clothIcon
	case economy.GoodProvisions:
		return breadIcon
	case economy.GoodTimber:
		return hammerIcon
	case economy.GoodSugar, economy.GoodMedicine, economy.GoodIndigo:
		return -menuIcon(g)
	}
	return 0
}

// Small cargo marks for the goods without an illustration on the menu sheet.
func drawCargoMark(dst *ebiten.Image, g economy.Good, x, y, size int) {
	box := func(left, top, right, bottom int, ink uint32) {
		fillRect(dst, image.Rect(x+left*size/20, y+top*size/20, x+right*size/20, y+bottom*size/20), hexInk(ink))
	}
	switch g {
	case economy.GoodSugar:
		for _, p := range []image.Point{{X: 7, Y: 2}, {X: 3, Y: 10}, {X: 11, Y: 10}} {
			box(p.X, p.Y, p.X+7, p.Y+7, 0xb48449)
			box(p.X, p.Y, p.X+6, p.Y+5, 0xe9cc91)
			box(p.X, p.Y, p.X+6, p.Y+2, 0xfff4ce)
		}
	case economy.GoodMedicine:
		box(8, 1, 13, 6, 0xc4914a)
		box(5, 5, 16, 19, 0x356856)
		box(6, 6, 8, 17, 0x6ab79a)
		box(5, 8, 16, 15, 0xf5ddb1)
		box(10, 9, 12, 14, 0xa52d20)
		box(8, 11, 14, 12, 0xa52d20)
	case economy.GoodIndigo:
		box(2, 7, 18, 16, 0x3c418d)
		box(3, 5, 17, 13, 0x5d69c0)
		box(5, 4, 15, 6, 0x95a3f6)
		box(6, 5, 8, 16, 0xc39357)
		box(12, 5, 14, 16, 0xe4c584)
	}
}

// Show the occupied hold in brass and the selected purchase in green.
func (gs *GameState) drawHoldPreview(dst *ebiten.Image, r image.Rectangle) {
	c := gs.hold.Cargo
	if c.Capacity() <= 0 {
		return
	}
	g := economy.AllGoods[gs.merchantSel]
	n, _, _ := gs.previewBuyTrade(gs.dockTown.Market(), g)
	used := c.Used()
	c.Add(g, n)
	fillRect(dst, r, colorPanelWell)
	bar := r.Inset(2)
	end := bar.Min.X + bar.Dx()*min(c.Capacity(), c.Used())/c.Capacity()
	now := bar.Min.X + bar.Dx()*min(c.Capacity(), used)/c.Capacity()
	fillRect(dst, image.Rect(bar.Min.X, bar.Min.Y, now, bar.Max.Y), colorBrassBright)
	fillRect(dst, image.Rect(now, bar.Min.Y, end, bar.Max.Y), colorGood)
	strokeRect(dst, r, colorBrassDim)
}

func purchaseSpace(hold economy.CargoHold, good economy.Good, n int) string {
	hold.Add(good, n)
	switch hold.FreeSpace() {
	case 0:
		return fmt.Sprintf("Buying %s will fill your hold.", storesOf(good, n))
	case 1:
		return fmt.Sprintf("Buying %s will leave one space free in your hold.", storesOf(good, n))
	}
	return fmt.Sprintf("Buying %s will leave %d spaces free in your hold.", storesOf(good, n), hold.FreeSpace())
}
