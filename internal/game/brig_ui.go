package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"

	"github.com/hajimehoshi/ebiten/v2"
)

// A quote is only a preview. Leave the quay or change the order and
// nothing moves until the captain signs for the displayed amount.
type yardVisit struct {
	choice, receipt, other string
	raised                 int
	quote                  yardQuote
	source                 *prizeShip // Keep both ships in view after either order.
}

func (gs *GameState) yardKey(key string) bool {
	y := &gs.yard
	switch key {
	case "F", "E":
		if q := gs.quoteWatch(key == "E"); y.receipt == "" && q.reason == "" {
			y.choice, y.quote = key, q
		}
	case "Enter":
		if y.choice != "" {
			gs.signWatch(y.choice == "E")
		} else if y.receipt != "" {
			gs.openDockPage(dockPageMenu)
		}
	case "Escape":
		if y.choice != "" {
			y.choice = ""
		} else {
			gs.openDockPage(dockPageMenu)
		}
	case "P":
		if y.source == nil || gs.mealsLeft() > 0 {
			return false
		}
		gs.openProvisions()
		gs.merchantQty = min(gs.orderLimit(), gs.rationsFor(1)-gs.rations())
	case "J":
		gs.sailFromYard()
	case "Y", "X":
		if y.receipt == "" {
			y.choice = ""
			return false
		}
		p := gs.prizeByID(y.other)
		if key == "X" && (p == nil || p.Order != berthed || gs.leavePrizeReason(p) != "") {
			return true
		}
		gs.openDockPage(dockPageMenu)
		if p != nil {
			gs.openShips(p)
			if key == "X" {
				gs.confirmPart() // Ask for confirmation through the existing sale.
			}
		} else {
			gs.openFirstShip()
		}
	default:
		return false
	}
	return true
}

func (gs *GameState) yardButtons() []button {
	var out []button
	add := func(r image.Rectangle, label, key, why string, style buttonStyle) {
		out = append(out, button{rect: r, label: label + " (" + key + ")", style: style, enabled: why == "", disabledReason: why, action: func() { gs.yardKey(key) }})
	}
	y := gs.yard
	back := "Back to town"
	if y.receipt == "" {
		relief := gs.quoteWatch(false)
		for i, key := range []string{"F", "E"} {
			q := gs.quoteWatch(i == 1)
			label := "Fill my watch"
			if q.buy {
				label = "Sail the brig alone"
			}
			if i == 1 {
				label = "Crew both ships"
			}
			if relief.from != nil {
				label = "Move " + countHands(relief.transfer) + " at no cost"
				if i == 1 {
					label = "Hire " + countHands(q.hires)
				}
			}
			if i == 1 && !q.buy && q.escort == nil {
				continue
			}
			if q.cost > 0 {
				label += fmt.Sprintf(" for %dg", q.cost)
			}
			style := btnPrimary
			if key == y.choice {
				style = btnSuccess
			}
			add(image.Rect(94+740*i, 595, 446+740*i, 647), label, key, q.reason, style)
		}
	} else if len(gs.prizes) > 0 {
		if y.source != nil && gs.mealsLeft() == 0 {
			add(image.Rect(834, 595, 1186, 647), "See provisions", "P", "", btnPrimary)
		} else if p := gs.prizeByID(y.other); p != nil && p.Order == berthed {
			net, _ := gs.debt.split(p.salePrice())
			add(image.Rect(834, 595, 1186, 647), fmt.Sprintf("Sell %s for %dg", p.Name, net), "X", gs.leavePrizeReason(p), btnDanger)
		}
		add(image.Rect(94, 595, 446, 647), "Give fleet orders", "Y", "", btnInfo)
	}
	if y.choice != "" {
		back = "Reconsider"
		q := gs.quoteWatch(y.choice == "E")
		label := fmt.Sprintf("Pay %dg", q.cost)
		if q.cost == 0 {
			label = "Give the order"
		}
		if q.from != nil {
			label = "Send " + countHands(q.escortHands) + " across"
		}
		add(image.Rect(490, 595, 790, 647), label, "Enter", q.reason, btnSuccess)
	} else if gs.yardLetter() {
		pay, _ := gs.yardDeparture()
		label := fmt.Sprintf("Sail to %s for %dg", gs.towns.GetByID(gs.job.destination).GetName(), pay)
		add(image.Rect(685, 716, 1046, 772), label, "J", "", btnSuccess)
	}
	add(image.Rect(1060, 716, 1250, 772), back, "Escape", "", btnGhost)
	return out
}

func (gs *GameState) yardSpeech() string {
	y := gs.yard
	if y.receipt != "" {
		return y.receipt
	}
	crew := ""
	if n := y.quote.fromFlagship(); n > 0 && !y.quote.buy {
		crew = fmt.Sprintf(" %s will send %s and keep %d fit aboard.", gs.flagshipLabel(), countHands(n), gs.company.readyHands()-n)
	}
	relief := gs.quoteWatch(false)
	if q := relief; q.from != nil && y.choice != "E" {
		if y.choice == "" {
			if q.escortHands == 1 {
				return fmt.Sprintf("%s is ready, Captain. %s needs one more sailor to guard the mail. Shall I call one over from %s or hire here?", gs.flagshipLabel(), q.escort.Name, q.from.Name)
			}
			return fmt.Sprintf("%s needs %s to fill her watch. I can call %s over from %s or hire here at the quay.", q.escort.Name, countHands(q.escortHands), countHands(q.transfer), q.from.Name)
		}
		msg := fmt.Sprintf("Shall I send %s from %s to %s?", countHands(q.transfer), q.from.Name, q.escort.Name)
		return fmt.Sprintf("%s%s %s stays here. Your wage bill stays at %dg.", msg, crew, q.from.Name, q.wages)
	}
	if y.choice != "" {
		q := gs.quoteWatch(y.choice == "E")
		msg := fmt.Sprintf("I’ll sign on %s for %dg.", countHands(q.hires), q.hires*handPrice)
		if q.hires == 0 {
			msg = "Your crew can manage."
		}
		if q.buy {
			msg = fmt.Sprintf("The brig costs %dg. %s", ship.Brig.Specs().Price, msg)
			if y.choice == "F" {
				msg += " Your sloop stays here."
			}
		}
		if relief.from != nil {
			msg = fmt.Sprintf("For %dg I’ll sign on %s for %s. %s keeps her crew.", q.cost, countHands(q.hires), q.escort.Name, relief.from.Name)
		} else {
			if y.choice == "E" {
				msg += " Your escort guards the mail but stays out of battle."
			}
			msg += " Keep watches full and guns above 40% for guard pay."
		}
		msg += crew
		left := gs.hold.Gold - q.cost
		if left < q.wages {
			return fmt.Sprintf("%s You’ll be %dg short on payday. Shall we risk it?", msg, q.wages-left)
		}
		return fmt.Sprintf("%s Set aside %dg for wages and you’ll have %dg free. Agreed?", msg, q.wages, left-q.wages)
	}
	if gs.flagship.Hull == ship.Sloop {
		return fmt.Sprintf("I’ll sell you %s for %dg, Captain. I’ll move your cargo aboard. Will you bring the sloop along?", gs.brigName(), ship.Brig.Specs().Price)
	}
	if !guardShip(gs.flagship) {
		return "The postmaster wants twelve guns in fighting trim. Bring me a brig or a frigate with her guns repaired."
	}
	if q := gs.quoteWatch(true); q.escort == nil {
		return "The postmaster pays for a full watch. Bring another ship alongside with her guns in order and her repairs paid to earn a second fee."
	}
	return "The postmaster pays for a full watch. Keep both crews fit and the guns above 40% all the way or we lose guard pay."
}

func (gs *GameState) drawYard(dst *ebiten.Image) {
	y := gs.yard
	dst.DrawImage(menuImage("quay.jpg"), nil)
	bob := func(t float64) float64 {
		if gs.settings.ReducedMotion {
			return 0
		}
		return 3 * math.Sin(float64(gs.order.age)/44+t)
	}
	done := y.receipt != ""
	flag, name := gs.flagship, gs.flagshipLabel()
	solo, pair := gs.quoteWatch(false), gs.quoteWatch(true)
	from := solo.from
	if done {
		from = y.source
	}
	other := pair.escort
	buy := flag.Hull == ship.Sloop
	if buy {
		other = &prizeShip{Name: gs.flagshipLabel(), Vessel: gs.flagship, Capstan: gs.company.Capstan}
		flag, name = ship.New(ship.Brig), gs.brigName()
	} else if done && y.other != "" {
		other = gs.prizeByID(y.other)
	}
	if from != nil && from.Vessel.Hull == ship.Sloop {
		drawShip(dst, "quay-sloop.png", 124, 152+bob(0), 292)
	} else {
		drawShip(dst, "quay-flagship.png", 77, 80+bob(0), 372)
	}
	if other != nil {
		sprite := "quay-sloop.png"
		if other.Vessel.Hull != ship.Sloop {
			sprite = "quay-flagship.png"
		}
		drawShip(dst, sprite, 855, 152+bob(2), 292)
		if !buy && other.Order == withYou && other.Vessel.Hull == ship.Sloop {
			up := float32(1)
			if done && !gs.settings.ReducedMotion {
				up = min(1, float32(gs.order.age-y.raised)/42)
			}
			if up > 0 {
				drawPennant(dst, 1001, 156+float32(bob(2)), 54*up)
			}
		}
	}
	if done && y.quote.from != nil && !gs.settings.ReducedMotion {
		at := float64(gs.order.age-y.raised) / rowTime
		if at >= 0 && at < 1 {
			drawRowboat(dst, 384+512*float32(at), 353+float32(bob(1)), 1, at)
		}
	}
	for i := range 44 {
		fillRect(dst, image.Rect(0, 2*i, 1280, 2*i+2), nrgba(4, 17, 22, uint8(220-5*i)))
	}
	drawTextFace(dst, "The shipwright at "+gs.dockTown.GetName(), 32, 12, menuHeadingSmall, colorText)
	drawTextRight(dst, fmt.Sprintf("You have %dg and %s.", gs.hold.Gold, countHands(gs.galleyHands())), 1248, 22, gfx.FaceTitle(), menuGold)
	// The shipwright speaks between the two hulls, away from their rigging.
	lines := wrapTextPixels(gs.yardSpeech(), 318, gfx.FaceStory())
	r := image.Rect(459, 104, 821, 132+25*len(lines))
	fillRoundedRect(dst, r.Add(image.Pt(1, 4)), 10, nrgba(0, 0, 0, 100))
	fillRoundedRect(dst, r, 10, nrgba(250, 234, 201, 250))
	for i, line := range lines {
		drawTextCentered(dst, line, 640, 118+25*i, gfx.FaceStory(), menuInk)
	}
	paintCell(dst, cutSheet("coast-m.jpg"), 79, 494, 376, 292, 1, 1)
	for i, key := range []string{"F", "E"} {
		x := 270 + 740*i
		title := name
		spec := flag.Specs()
		watch := gs.company.fullWatch()
		hold := gs.hold.Cargo.Capacity()
		if buy {
			watch, hold = spec.MinimumHands, spec.Hold
		}
		if from != nil {
			title, spec, watch, hold = from.Name, from.Vessel.Specs(), from.watch(), from.hold()
		}
		if i == 1 {
			if other == nil {
				continue
			}
			title, spec, watch, hold = other.Name, other.Vessel.Specs(), other.watch(), other.hold()
		}
		if title != spec.Name {
			title += " · " + spec.Name
		}
		q := solo
		if i == 1 {
			q = pair
		}
		edge := color.Color(colorBrassDim)
		if y.choice == key {
			edge = menuGold
		}
		drawCard(dst, image.Rect(x-223, 454, x+223, 586), 8, nrgba(5, 23, 30, 236), edge)
		drawTextCentered(dst, title, x, 461, menuHeadingSmall, menuGold)
		if from != nil {
			p := from
			if i == 1 {
				p = other
			}
			gs.drawWatchCrew(dst, p, x, i == 0, q)
			continue
		}
		drawTextCentered(dst, fmt.Sprintf("%d guns   ·   %d spaces   ·   %d for full sail", spec.Guns, hold, watch), x, 503, gfx.FaceHeading(), colorText)
		line := fmt.Sprintf("Hire %s for %dg. Wages will be %dg.", countHands(q.hires), q.hires*handPrice, q.wages)
		if q.hires == 0 {
			line = fmt.Sprintf("No new hands needed. Wages will be %dg.", q.wages)
		}
		if buy && i == 0 {
			net, _ := gs.debt.split(other.salePrice())
			line += fmt.Sprintf(" Keep the sloop here or sell her for %dg.", net)
		}
		if i == 1 {
			line = fmt.Sprintf("Hire %s for both ships at %dg total.", countHands(q.hires), q.hires*handPrice)
			if q.hires == 0 {
				line = "Both ships can sail without new hands."
			}
			if q.cost > solo.cost {
				line += fmt.Sprintf(" Pay %dg more now and %dg more each payday.", q.cost-solo.cost, q.wages-solo.wages)
			} else {
				line += " The escort costs no extra wages."
			}
		}
		if q.reason != "" {
			line = q.reason
		}
		if done {
			line = fmt.Sprintf("%s sail with you on your flagship.", countHands(gs.company.readyHands()))
			if i == 1 {
				line = fmt.Sprintf("%s follow in your wake.", countHands(other.Hands))
				if other.Order == berthed {
					line = "She can wait here, or I can buy her from you."
				}
			}
		}
		for j, s := range wrapTextPixels(line, 412, gfx.FaceMedium()) {
			drawTextCentered(dst, s, x, 532+j*19, gfx.FaceMedium(), colorText)
		}
	}
	fillRect(dst, image.Rect(0, 660, 1280, 800), nrgba(18, 12, 8, 251))
	drawDivider(dst, 0, 1280, 660, colorBrass)
	line := fmt.Sprintf("A full watch earns up to %dg extra per ship on the next letter.", guardRate)
	var supplies provisionQuote
	if gs.job.destination != "" {
		port := gs.towns.GetByID(gs.job.destination).GetName()
		var pay int
		pay, supplies = gs.yardDeparture()
		line = fmt.Sprintf("The postmaster offers %dg for a letter to %s.", pay, port)
		if why, gold := gs.guardRisk(); gs.job.accepted && gold > 0 {
			line = fmt.Sprintf("%s Sail now and we lose %dg in guard pay.", why, gold)
		} else if supplies.buy > 0 {
			line = fmt.Sprintf("We’ll buy %s for %dg as we leave. The letter to %s will pay %dg.", countRations(supplies.buy), supplies.cost, port, pay)
		} else if gs.job.accepted {
			line = fmt.Sprintf("Your signed letter to %s pays %dg.", port, pay)
			if gs.job.guard < 2 {
				line += " A full escort can guard the next letter."
			} else {
				line += " Both watches are guarding it."
			}
		} else if buy {
			fee := guardFee(gs.job)
			line = fmt.Sprintf("The letter to %s pays %dg in your sloop, %dg with the brig or %dg with both ships.", port, pay, pay+fee, pay+2*fee)
			if gs.hasGuardEscort(nil) {
				line = fmt.Sprintf("Your escort can already guard the brig. Either purchase earns %dg on the letter to %s.", pay+2*fee, port)
			}
		} else if !done && guardShip(gs.flagship) && gs.mailGuard() < 2 {
			fee := guardFee(gs.job)
			base := pay - gs.guardPay(gs.job)
			if gs.mailGuard() == 0 {
				full := base + fee
				if gs.hasGuardEscort(nil) {
					full += fee
				}
				line = fmt.Sprintf("The letter to %s pays %dg now or %dg with a full watch.", port, pay, full)
			}
			if pair.escort != nil && !gs.hasGuardEscort(nil) {
				line += fmt.Sprintf(" With both watches you earn %dg.", base+2*fee)
			}
		} else if fee := gs.guardPay(gs.job); fee > 0 {
			line = fmt.Sprintf("Keep your watch to %s and you’ll earn %dg, including %dg for guarding the mail.", port, pay, fee)
		}
	}
	drawTextCentered(dst, line, 640, 674, gfx.FaceTitle(), menuGold)
	note := "Hail a brig with H, then choose Demand ship."
	if y.choice != "" {
		food := func(q yardQuote) string { return foodDays(gs.mealsFor(gs.galleyHands() + q.hires)) }
		note = fmt.Sprintf("Food lasts %s. Wages fall due every two months.", food(solo))
		if y.choice == "E" {
			note = fmt.Sprintf("Food lasts %s with both crews or %s with one. Wages fall due every two months.", food(pair), food(solo))
			if gs.job.destination != "" && !gs.job.accepted && !gs.hasGuardEscort(nil) {
				note += fmt.Sprintf(" The escort earns %dg extra on this letter.", guardFee(gs.job))
			}
		}
	} else if done || !buy {
		note = fmt.Sprintf("Food lasts %s. You owe %dg on payday.", foodDays(gs.mealsFrom(gs.galleyHands(), gs.rations()+supplies.buy)), gs.payDue())
	}
	ink := color.Color(colorText)
	if from != nil {
		quote := solo
		if y.choice == "E" {
			quote = pair
		}
		if done {
			quote = yardQuote{wages: gs.payDue()}
		}
		meals := gs.mealsFrom(gs.galleyHands()+quote.hires, gs.rations()+supplies.buy)
		payday, _ := gs.payday()
		note = fmt.Sprintf("You owe %dg on %s. Food runs short on %s.", quote.wages, dueDate(payday), dueDate(gs.shortfallTick(meals)))
		if meals == 0 {
			ink = menuGold
			note = fmt.Sprintf("You owe %dg on %s. We’ll go hungry on %s.", quote.wages, dueDate(payday), gs.nextStores())
			if dueDate(payday) == gs.nextStores() {
				note = fmt.Sprintf("On %s we’ll owe %dg and run short of food.", gs.nextStores(), quote.wages)
			}
		}
	}
	drawTextFace(dst, note, 31, 734, gfx.FaceHeading(), ink)
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
		if b.rect == gs.menuFocus {
			strokeRect(dst, b.rect.Inset(-2), menuGold)
		}
	}
}

// Show the hands aboard now. The empty spaces are the missing watch.
func (gs *GameState) drawWatchCrew(dst *ebiten.Image, p *prizeShip, x int, source bool, q yardQuote) {
	n := max(p.Hands, p.watch())
	w := min(30, 390/n)
	for i := range n {
		start := x - n*w/2 + i*w
		shirt := color.Color(colorGood)
		if source && gs.yard.receipt == "" && i >= p.Hands-q.transfer && gs.yard.choice != "E" {
			shirt = menuGold
		}
		drawSailor(dst, image.Rect(start, 501, start+w, 531), shirt, i < p.Hands)
	}
	msg := fmt.Sprintf("She has %s. Hiring brings wages to %dg.", countHands(p.Hands), q.wages)
	if q.reason != "" {
		msg = q.reason
	}
	if source {
		msg = fmt.Sprintf("Move %s and she’ll keep %s at the quay.", countHands(q.transfer), countHands(p.Hands-q.transfer))
		if q.transfer == p.Hands {
			msg = "She can’t sail again until you put a hand back aboard."
			if q.transfer == 1 {
				msg = "Move her last hand and she can’t sail until you crew her again."
			}
		}
		if gs.yard.choice == "E" {
			msg = fmt.Sprintf("She keeps %s aboard.", countHands(p.Hands))
		}
	}
	if gs.yard.receipt != "" {
		msg = fmt.Sprintf("Her watch is full with %s aboard.", countHands(p.Hands))
		if source {
			msg = fmt.Sprintf("She stays in port with %s aboard.", countHands(p.Hands))
			if p.Hands == 0 {
				msg = "She’s tied up here without a crew."
			}
		}
	}
	for i, line := range wrapTextPixels(msg, 412, gfx.FaceMedium()) {
		drawTextCentered(dst, line, x, 537+i*19, gfx.FaceMedium(), colorText)
	}
}
