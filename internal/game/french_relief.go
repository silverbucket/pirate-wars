package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/tavern"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	skipSails = 16 // This audience only. Keep the ledger available over both views.
	giftShown = 32
	buySails  = "Buy sailcloth"
	markSails = "Mark the sail loft"
)

// The collector shares the relief fleet's requisition with local allies.
// Testimony, signed orders and changes of government get heard first.
func (gs *GameState) sailmakersVisit() bool {
	p := gs.dockTown
	f := &gs.diplomacy.Channel
	return p != nil && p.GetFlag() == "French" && !f.Truce && f.Next-gs.month() <= season &&
		gs.portScore(p) >= protectorStanding && gs.audience&skipSails == 0 &&
		gs.commission == "" && gs.bounty.Ship == "" && !gs.officeOrders() &&
		!gs.portClosed(gs.reliefPort()) && !gs.localTerms() && !gs.termsAt(p) && !gs.protectedQuay(p.GetID()) && !gs.siegePending()
}

func (gs *GameState) missingCloth() int {
	c := &gs.hold.Cargo
	return max(0, reliefCloth-(c.Amount(economy.GoodCloth)-c.Stolen(economy.GoodCloth)))
}

func (gs *GameState) sailmakersSpeech() audienceSpeech {
	place := gs.reliefQuay()
	if gs.audience&giftShown != 0 {
		return audienceSpeech{"A new sail", "That’s your cloth up there, Captain. I’ll send the torn sail to our governor. Let him show the English what it cost us to wait for their search.", "The governors will sign a truce on " + monthStart(gs.diplomacy.Channel.Next).Full() + ". French relief ships will pass without a search.", shipIcon}
	}
	words := "A gale tore our ship’s sail while the English searched for gunpowder. The crew patched it with their shirts. I’d show it to the governors, but it’s her only sail. Can you spare three bales of cloth?"
	if gs.dockTown != gs.reliefPort() {
		words = "A gale tore our ship’s sail while the English searched for gunpowder. The crew patched it with their shirts. Can you take three bales of cloth to " + place + "? Then I can show the governors the old sail."
	}
	if gs.missingCloth() == 0 {
		words = "That’s enough for a new sail. I’ll show the governors the torn one so they can see what it cost us to wait in a gale while the English searched for gunpowder."
		if gs.dockTown != gs.reliefPort() {
			words = "Take those three bales to " + place + ". A gale tore a supply ship’s sail while the English searched for gunpowder. With a new sail, the crew can give the old one to our governor as proof."
		}
	}
	advice := fmt.Sprintf("Give the cloth to the Port Office at %s before the talks to secure a truce. French patrols can then drive off pirates %d tiles from port instead of %d.", place, treatyLimit, stationLimit)
	return audienceSpeech{"A torn sail", words, advice, clothIcon}
}

// Use the same dated report and known departures as the merchant. Do not
// count a load bound for market as a gift to the sailmakers.
func (gs *GameState) sailmakersReport() (string, string) {
	p := gs.reliefPort()
	g := economy.GoodCloth
	if p == gs.dockTown {
		stock := gs.stockForSale(p.Market(), g)
		stockLine := "The merchant has " + storesOf(g, stock) + " for sale."
		if stock == 0 {
			stockLine = "The merchant has no cloth for sale."
		}
		why := "The sailmakers can’t pay for supplies."
		if gs.missingCloth() == 0 {
			why = "You can keep the cloth or give it to the sailmakers."
		}
		return stockLine, why
	}
	stock, ship := "We have no recent word of cloth for sale.", "We know of no cloth on the way."
	for _, r := range gs.buyers {
		if r.id != p.GetID() {
			continue
		}
		if gs.quoted(r) {
			n := r.word.Stock[g]
			amount := cargoUnits(g, n)
			if n == 0 {
				amount = "no cloth"
			}
			stock = "On " + careerDate(r.word.Tick).DayMonth() + ", the market had " + amount + "."
		}
		if load := r.incoming[g]; load.amount > 0 {
			who := "Several captains"
			if load.name != "" {
				who = load.name
				if gfx.TextWidthFace(who, gfx.FaceHeading()) > 175 {
					who = common.ShortCaptainName(who)
				}
			}
			ship = who + " left here with " + cargoUnits(g, load.amount) + " to sell there."
		}
		break
	}
	return stock, ship
}

func (gs *GameState) sailmakersButtons() []button {
	o := audienceOrigin()
	p := gs.reliefPort()
	local := p == gs.dockTown
	var replies []button
	add := func(y int, b button) {
		b.rect = image.Rect(505, y, 1212, y+91).Add(o)
		replies = append(replies, b)
	}
	if gs.audience&giftShown != 0 {
		return gs.sailmakersFooter(o)
	}
	if n := gs.missingCloth(); n > 0 {
		g := economy.GoodCloth
		m := gs.dockTown.Market()
		qty, cost, _ := gs.quoteBuy(m, g, n)
		label := fmt.Sprintf("I’ll buy %s for %d gold.", cargoUnits(g, n), cost)
		hint := fmt.Sprintf("You’ll have %d gold left. The cloth stays in your hold until you give it to the sailmakers.", gs.hold.Gold-cost)
		if qty != n {
			label = "I need " + cargoUnits(g, n) + " more."
			switch {
			case gs.stockForSale(m, g) < n:
				hint = "There isn’t enough cloth here. Try another merchant before the governors meet."
			case gs.hold.Cargo.Fits(g) < n:
				hint = "Sell some cargo to make room for the cloth."
			default:
				hint = "You don’t have enough spending money. Sell some cargo or check what you’ve set aside for wages."
			}
		}
		add(444, button{label: buySails, displayLabel: label, hint: hint, icon: coinIcon, enabled: qty == n, action: func() {
			if units, price, _ := gs.quoteBuy(m, g, n); gs.sailmakersVisit() && gs.missingCloth() == n && units == n && price == cost {
				gs.buyLot(g, n)
			}
		}})
	} else if local {
		// Keep this irreversible gift away from the previous purchase target.
		add(545, button{label: reliefReply, displayLabel: "Give the sailmakers my three bales.", hint: "You won’t be paid. The torn sail goes to the governors to help win safe passage for French supply ships.", icon: clothIcon, enabled: gs.canSendRelief(), action: func() {
			if gs.canSendRelief() {
				gs.sendRelief()
				gs.audience |= giftShown
			}
		}})
	}
	if !local {
		label := "Mark " + p.GetName() + " on my chart."
		hint := p.GetName() + " lies " + tilesAway(gs.player.GetPos(), p.GetPos()) + " from here."
		enabled := true
		if old := gs.markedPort(); old == p {
			label = p.GetName() + " is on my chart."
			hint += " Set sail when you’re ready."
			enabled = false
		} else if old != nil {
			hint += " This replaces your mark at " + old.GetName() + "."
		} else {
			hint += " Your ship will stay here."
		}
		add(545, button{label: markSails, displayLabel: label, hint: hint, icon: chartIcon, enabled: enabled, action: func() {
			gs.markedLead = tavern.Rumor{TownID: p.GetID(), Text: "Visit the French Port Office about sailcloth."}
		}})
	}
	return append(replies, gs.sailmakersFooter(o)...)
}

func (gs *GameState) sailmakersFooter(o image.Point) []button {
	return []button{
		{label: "Other business", displayLabel: "What else can I do?", hint: "Hear the governor’s other offers.", icon: scrollIcon, enabled: true, style: btnGhost, rect: image.Rect(505, 655, 852, 715).Add(o), action: func() { gs.audience = skipSails }},
		{label: "Port ledger (L)", enabled: true, style: btnGhost, rect: image.Rect(864, 665, 1024, 714).Add(o), action: func() { gs.audienceKey("L") }},
		{label: "Back to town (Esc)", enabled: true, style: btnInfo, rect: image.Rect(1036, 665, 1212, 714).Add(o), action: func() { gs.openDockPage(dockPageMenu) }}}
}

func (gs *GameState) drawSailmakers(dst *ebiten.Image) {
	o := audienceOrigin()
	r := image.Rect(505, 278, 1212, 430).Add(o)
	if gs.missingCloth() == 0 {
		r.Max.Y += 92
	}
	gift := gs.audience&giftShown != 0
	if gift {
		r.Max.Y = o.Y + 585
	}
	drawOfficeHarbour(dst, r, gs.harbourTile(gs.reliefPort()))
	size := min(r.Dy()-18, 279)
	drawReliefShip(dst, r.Max.X-size-10, r.Max.Y-size-12, size, gift)
	strokeRect(dst, r, colorBrass)
	if gift {
		x, y := r.Min.X+24, r.Min.Y+50
		drawTextFace(dst, "The crew sets sail", x, y, menuHeadingSmall, menuGold)
		drawDivider(dst, x, x+355, y+47, colorBrassDim)
		message := fmt.Sprintf("You gave the sailmakers three bales. During the truce, an open French port can send help if the watch sees you and your pursuer within %d tiles.", treatyLimit)
		for i, line := range wrapTextPixels(message, 350, gfx.FaceStory()) {
			drawTextFace(dst, line, x, y+64+i*27, gfx.FaceStory(), colorText)
		}
		return
	}
	x, y := r.Min.X+17, r.Min.Y+10
	drawTextFace(dst, "The sail loft at "+gs.reliefQuay(), x, y, menuLabel, menuGold)
	a, b := gs.sailmakersReport()
	for i, line := range []string{a, b} {
		drawTextFace(dst, line, x, y+36+20*i, gfx.FaceHeading(), colorText)
	}
	for i := range reliefCloth {
		at := image.Pt(x+47*i, y+82)
		clothIcon.draw(dst, at.X, at.Y, 42)
		if i >= reliefCloth-gs.missingCloth() {
			fillRect(dst, image.Rectangle{Min: at, Max: at.Add(image.Pt(42, 42))}, nrgba(2, 20, 25, 185))
		}
	}
	text := fmt.Sprintf("You have %d of the 3 bales.", reliefCloth-gs.missingCloth())
	if gs.missingCloth() == 0 {
		text = "All three bales are aboard."
	} else if gs.hold.Cargo.Stolen(economy.GoodCloth) > 0 {
		text = fmt.Sprintf("They’ll take %d of your %d bales.", reliefCloth-gs.missingCloth(), gs.hold.Cargo.Amount(economy.GoodCloth))
		if gs.missingCloth() == reliefCloth {
			text = "They can’t use your cloth."
		}
		drawTextFace(dst, "The office refuses stolen cloth.", x+150, y+101, gfx.FaceHeading(), colorText)
		drawTextFace(dst, text, x+150, y+79, gfx.FaceHeading(), menuGold)
		return
	}
	drawTextFace(dst, text, x+150, y+91, gfx.FaceTitle(), menuGold)
	if r.Dy() > 160 {
		drawDivider(dst, x, x+380, y+142, colorBrassDim)
		question := "Will you give them the cloth?"
		if gs.dockTown != gs.reliefPort() {
			question = "The cloth is for " + gs.reliefQuay() + "."
		}
		drawTextFace(dst, question, x, y+155, menuLabel, menuGold)
		if gs.tradeReceipt != "" {
			drawTextFace(dst, gs.tradeReceipt, x, y+190, gfx.FaceHeading(), colorText)
		}
	}
}

// The sail fits the gaff, mast and boom of quay-sloop.png on its 360px canvas.
func drawReliefShip(dst *ebiten.Image, x, y, size int, repaired bool) {
	drawShip(dst, "quay-sloop.png", float64(x), float64(y), float64(size))
	at := func(u, v int) image.Point { return image.Pt(x+size*u/360, y+size*v/360) }
	// A strip of canvas narrows towards the mast.
	for i := 0; i < 6; i++ {
		u := i * 25
		c := hexInk(0xffeac0)
		if i%2 == 0 {
			c = hexInk(0xeac083)
		}
		if !repaired && i%2 == 0 {
			c = hexInk(0xada899)
		}
		a, b, d, e := at(73+u*2/3, 66+u/2), at(73+(u+25)*2/3, 66+(u+25)/2), at(22+u, 243), at(47+u, 243)
		drawTriangle(dst, float32(a.X), float32(a.Y), float32(b.X), float32(b.Y), float32(d.X), float32(d.Y), c)
		drawTriangle(dst, float32(b.X), float32(b.Y), float32(e.X), float32(e.Y), float32(d.X), float32(d.Y), c)
	}
	if !repaired {
		for i, v := range []int{121, 161, 198} {
			u := []int{90, 114, 60}[i]
			patch := image.Rectangle{Min: at(u, v), Max: at(u+43, v+33)}
			fillRect(dst, patch, hexInk([]uint32{0x824634, 0x426378, 0x9b6340}[i]))
			strokeRect(dst, patch, hexInk(0x573926))
			for k := patch.Min.X + 2; k < patch.Max.X-1; k += 4 {
				for _, edge := range []int{patch.Min.Y + 2, patch.Max.Y - 2} {
					fillRect(dst, image.Rect(k, edge, k+2, edge+1), hexInk(0xe8d3a5))
				}
			}
		}
	}
	drawOfficeFlag(dst, "French", at(174, 5), size/5)
}
