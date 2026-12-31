package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const lineSlowdown = 5
const lineSpeedLocked = "Time controls are locked while paused or at a blockade."

func (gs *GameState) brigPursuing() bool {
	l := gs.navy.Line
	p := gs.linePort()
	return p != nil && l.DrewOff && !l.TurnedBack && l.Torn == 0 && gs.lineRunner() != nil && tilesApart(gs.player.GetPos(), p.GetPos()) < stationLimit
}

func (gs *GameState) linePace() int {
	// Give fast ships time to turn without drawing out a beat into the wind.
	if p := gs.linePort(); gs.approachingFort(p) && gs.visibleRunner() == nil {
		// Allow a second per tile to read the report and twice that to
		// steer a loaded ship past the guard. Never accelerate a slow ship.
		pace := gs.sailingSpeed() / gs.sailingCfg.TickDuration().Seconds()
		if tilesApart(gs.player.GetPos(), p.GetPos()) <= stationLimit && gs.hold.Cargo.Amount(gs.navy.Line.Good) > 0 {
			pace *= 2
		}
		return max(1, min(lineSlowdown, int(math.Ceil(pace))))
	}
	// The escort pauses for orders. Keep the ships moving between
	// decisions, but leave the timed inspection at its original pace.
	l := gs.navy.Line
	if l.Inspection == 0 && gs.lineRunner() != nil {
		return 2
	}
	return lineSlowdown
}

// Only the winning stop gets to give orders. A wreck or a fight can
// supersede the blockade without leaving a stale button on the map.
type lineEvent uint8

const (
	brigTurns lineEvent = iota + 1
	brigReturns
	brigHooks
	lineSearch
	runnerLanded
	runnerCaught
	nextCarrierReport
	lineArrival
	lineLoss
	fortDemand
	fortSaved
	fortLost
	fortReprieve
	fortBattle
)

// A returning guard can reach the buoys just as the runner docks.
// Keep the lookout on the shipment until the quay takes it.
func (gs *GameState) watchingDelivery(r *npc.Npc) bool {
	return r != nil && (gs.navy.Line.DrewOff || gs.towns.GetByID(gs.navy.Line.Port).Alongside(r.GetPos()))
}

func (gs *GameState) visibleRunner() *npc.Npc {
	r := gs.lineRunner()
	if r == nil {
		return nil
	}
	// Keep tracking the shipment we drew the guard away from while
	// the lookout can still see the sail.
	limit := loadRange
	if gs.watchingDelivery(r) {
		limit = sailRange
	}
	if tilesApart(gs.player.GetPos(), r.GetPos()) > limit || !gs.openWater(gs.player.GetPos(), r.GetPos()) {
		return nil
	}
	return r
}

func (gs *GameState) lineClose() bool {
	p := gs.linePort()
	if p == nil && gs.navy != nil && gs.navy.Line.Yielded {
		return gs.visibleRunner() != nil
	}
	if p == nil || gs.months.remaining > 0 || gs.resting() || gs.pursuit.Mode != 0 || gs.chaser() != nil {
		return false
	}
	l := gs.navy.Line
	if gs.approachingFort(p) || (gs.watchingDelivery(gs.visibleRunner()) && tilesApart(gs.player.GetPos(), p.GetPos()) <= sailRange) {
		return true
	}
	if tilesApart(gs.player.GetPos(), p.GetPos()) > stationLimit {
		return false
	}
	return l.Hooked || l.Inbound || gs.brigPursuing() || gs.visibleRunner() != nil || (gs.onStation(p) && gs.navyRange() <= flagRange && gs.hold.Cargo.Amount(l.Good) > 0 && !p.Alongside(gs.player.GetPos()))
}

func (gs *GameState) showLineShips() bool {
	if gs.fortPanelVisible() {
		return false
	}
	return ViewType == world.ViewTypeMainMap && gs.navy != nil && gs.navy.Line.Port != "" && (gs.lineClose() || gs.paused && gs.lineReport != 0 && gs.heldNotice != "")
}

func (gs *GameState) needsHookOrder() bool {
	return gs.paused && gs.navy != nil && gs.navy.Line.Hooked && !gs.navy.Line.HookOrder && gs.linePort() != nil
}

func (gs *GameState) linePanelVisible() bool {
	// The merchant can arrive after the captain has taken the brig.
	if gs.lineReport == runnerLanded && gs.paused && gs.heldNotice != "" {
		return ViewType == world.ViewTypeMainMap
	}
	if gs.fortPanelVisible() {
		return true
	}
	if !gs.showLineShips() {
		return false
	}
	if gs.needsHookOrder() {
		return true
	}
	if gs.paused && gs.heldNotice != "" {
		return gs.lineReport != 0
	}
	msg := gs.activeNotice()
	return gs.adjacentDockTown() == nil && (msg == "" || msg == lineSpeedLocked || msg == helmTaken || gs.notice.watchSpecific)
}

type helmBrief struct {
	title, body string
	icon        menuIcon
	ink         color.Color
}

func (gs *GameState) lineBrief() helmBrief {
	b := gs.lineSituation()
	if gs.canEngageBrig() {
		flag := gs.navy.flag
		switch {
		case gs.commission == flag && gs.petition.Flag == flag:
			b.body += " Attacking voids your " + flag + " letter and apology."
		case gs.commission == flag:
			b.body += " Attacking voids your " + flag + " letter of marque."
		case gs.petition.Flag == flag:
			b.body += " Attacking cancels your apology to the " + flag + "."
		}
	}
	return b
}

func (gs *GameState) lineSituation() helmBrief {
	if gs.fortPanelVisible() {
		return gs.fortBrief()
	}
	n := gs.navy
	if gs.paused && gs.heldNotice != "" {
		report := strings.TrimSuffix(gs.heldNotice, " · Space to resume")
		switch gs.lineReport {
		case brigReturns:
			if gs.player.GetSail() == sailing.SailFurled {
				return helmBrief{"Holding position", report + " Watch from here to see who gets the cargo.", shipIcon, menuGold}
			}
			return helmBrief{"The brig turned back", report + " Stop here to watch the crossing or keep sailing.", anchorIcon, menuGold}
		case runnerLanded:
			return helmBrief{"Delivery succeeded", report, shipIcon, colorGood}
		case nextCarrierReport:
			if n.Line.Yielded {
				return helmBrief{"Another ship got through", report, shipIcon, colorGood}
			}
			return helmBrief{"A merchant turned away", report, shipIcon, colorWarn}
		case runnerCaught:
			return helmBrief{"Delivery failed", report, anchorIcon, colorDanger}
		case lineLoss:
			if n.Line.Yielded {
				return helmBrief{"The way is open", report, shipIcon, menuGold}
			}
			return helmBrief{"Your cargo was seized", report, anchorIcon, colorDanger}
		case lineArrival:
			return helmBrief{"You ran the blockade", report, shipIcon, colorGood}
		}
	}
	l := n.Line
	p := gs.towns.GetByID(l.Port)
	cargo := gs.hold.Cargo.Amount(l.Good)
	furled := gs.player.GetSail() == sailing.SailFurled
	loss := min(cargo, ship.Brig.Specs().Hold)
	ammo := ""
	if l.Good == economy.GoodAmmunition && loss > 0 && (furled || l.Hooked) {
		left := gs.roundsAboard() - loss*ship.RoundsPerCrate
		if left == 0 {
			ammo = " Your guns will be empty."
		} else {
			ammo = " You’ll have " + counted(left, "round") + " left."
		}
	}
	if l.Hooked {
		after := *gs
		after.flagship.S = max(0, gs.flagship.S-hookDamage)
		cost := fmt.Sprintf("Sails fall to %d%%. You sail %d%% slower until repairs (%dg).", after.flagship.S, after.flagship.Slowed(), after.repairCost())
		if !l.HookOrder {
			return helmBrief{"The brig hooked us!", fmt.Sprintf("Cut loose to keep the cargo. %s Yield %s to end the patrol.%s", cost, counted(loss, "crate"), ammo), anchorIcon, colorDanger}
		}
		if furled {
			return helmBrief{"Ready to yield", fmt.Sprintf("Resume to give up %s and end the patrol. Your sails stay at %d%%.%s Choose Cut loose to reconsider.", counted(loss, "crate"), gs.flagship.S, ammo), anchorIcon, colorWarn}
		}
		return helmBrief{"Ready to cut loose", fmt.Sprintf("You keep %d crates but the brig can return to guard the port. %s Resume to cut loose.", cargo, cost), sailIcon, colorWarn}
	}
	if l.Inspection > 0 {
		if furled {
			if ammo != "" && !gs.diplomacy.front(n.flag).backed(n.flag) {
				return helmBrief{"Give up your cargo?", fmt.Sprintf("Resume to yield %s.%s You can sign the search receipt in port. Set full sail (1) to escape.", crates(loss), ammo), anchorIcon, colorWarn}
			}
			return helmBrief{"Give up your cargo?", fmt.Sprintf("Resume to give up %s and send the brig home.%s Set full sail (1) to try to escape.", counted(loss, "crate"), ammo), anchorIcon, colorWarn}
		}
		title, body, ink := "The brig is alongside", "Steer out of the red square or surrender your cargo.", color.Color(colorDanger)
		if gs.breaksContact() {
			title, body, ink = "An escape route", "The green ring marks your way out in this wind.", colorGood
		}
		body += fmt.Sprintf(" You have %.1f seconds to save %d crates.", gs.searchSeconds(), cargo)
		if gs.lineShoals() {
			body += " Half sail (2) protects the hull on shoals."
		}
		return helmBrief{title, body, anchorIcon, ink}
	}
	if l.Cleared {
		return helmBrief{"Passage granted", "Your Harbour Protector papers cleared this crossing. You can sail into port.", scrollIcon, colorGood}
	}
	r := gs.visibleRunner()
	if r != nil && !l.Inbound && p.Alongside(r.GetPos()) {
		if gs.onStation(p) && gs.runnerInReach(p) == r {
			return helmBrief{"Danger at the quay", fmt.Sprintf("The brig is closing on %s at %s. Her %d crates are at risk until she unloads.", firstName(r.GetName()), p.GetName(), r.TraderAmount()), anchorIcon, colorDanger}
		}
		return helmBrief{"At the quay", fmt.Sprintf("%s has reached %s. Her %d crates are still aboard until she unloads.", firstName(r.GetName()), p.GetName(), r.TraderAmount()), shipIcon, menuGold}
	}
	if !gs.onStation(p) {
		body := "The brig is outside the buoys. The channel is open."
		if l.TurnedBack && r != nil {
			return helmBrief{"A race to port", fmt.Sprintf("The brig is heading back. %s still has %s aboard.", firstName(r.GetName()), counted(r.TraderAmount(), "crate")), shipIcon, menuGold}
		}
		if l.Yielded && r != nil {
			body = fmt.Sprintf("The patrol is over. The brig is taking your %d crates home. %s is running for the quay with %d.", l.Seized, firstName(r.GetName()), r.TraderAmount())
		} else if l.Torn > 0 {
			body = fmt.Sprintf("You kept all %d crates. Your sails are at %d%%. The brig is falling behind.", cargo, gs.flagship.S)
		} else if l.DrewOff && r != nil {
			if !gs.brigPursuing() {
				order := "Stop to watch her unload before you sail out of sight."
				if furled {
					order = "You can watch from here. The brig is heading back."
					if sailing.ClassifyPointOfSail(r.GetFacing(), gs.wind.Facing) == sailing.PointIrons {
						order = "A headwind is slowing her down. The brig is heading back."
					}
				}
				return helmBrief{"You shook off the brig", fmt.Sprintf("%s is making for the quay with %d crates. %s", firstName(r.GetName()), r.TraderAmount(), order), shipIcon, colorGood}
			}
			if gs.hookRisk() {
				return helmBrief{"The brig is closing!", fmt.Sprintf("%s has a gap. If the brig hooks you, cut loose and lose speed or give up your cargo to end the patrol.", firstName(r.GetName())), anchorIcon, colorDanger}
			}
			return helmBrief{"Clear of the hooks", fmt.Sprintf("%s is heading for the quay. The brig can still turn back before she unloads.", firstName(r.GetName())), sailIcon, colorGood}
		} else if l.DrewOff {
			body = "You drew the brig past the buoys. The channel is open."
		}
		return helmBrief{"A gap in the blockade", body, sailIcon, colorGood}
	}
	if r != nil {
		name := firstName(r.GetName())
		if !l.Inbound && !l.TurnedBack && gs.navyRange() <= flagRange && tilesApart(n.GetPos(), r.GetPos()) <= 2 && gs.runnerInReach(p) != nil {
			if tilesApart(n.GetPos(), r.GetPos()) == 1 {
				return helmBrief{"The brig is alongside", fmt.Sprintf("The brig has caught %s. Her %d crates are about to be seized.", name, r.TraderAmount()), anchorIcon, colorDanger}
			}
			return helmBrief{"The brig is closing", fmt.Sprintf("%s has lost her opening. If the brig comes alongside, it can seize her %d crates of %s.", name, r.TraderAmount(), l.Good), anchorIcon, colorDanger}
		}
		if l.TurnedBack {
			return helmBrief{"The brig chose " + name, fmt.Sprintf("The brig is closing on %s. She still has %d crates aboard.", name, r.TraderAmount()), anchorIcon, colorDanger}
		}
		if cargo == 0 || !l.Inbound && tilesApart(gs.player.GetPos(), p.GetPos()) <= lineRadius {
			return helmBrief{"The brig has a target", fmt.Sprintf("The brig is closing on %s and her %d crates of %s.", name, r.TraderAmount(), l.Good), anchorIcon, colorDanger}
		}
		if l.Inbound {
			if tilesApart(gs.player.GetPos(), p.GetPos()) > lineRadius && furled {
				return helmBrief{"The brig is gaining", "Set full sail (1) to keep it chasing you. If it catches you, it can hook your sails.", anchorIcon, colorWarn}
			}
			if furled {
				return helmBrief{"Offering your cargo", fmt.Sprintf("Give the brig your %s and it will leave %s alone.%s Set full sail to cancel the offer.", counted(loss, "crate"), name, ammo), anchorIcon, colorWarn}
			}
			title := "The brig spotted us first"
			if cargo > r.TraderAmount() {
				title = "We carry the bigger load"
			}
			risk := "If we get too far ahead, the brig can turn back for her."
			if !gs.sailingOut() && gs.hookRisk() {
				risk = "The brig can search us on this course. We need to buy her time."
			}
			return helmBrief{title, fmt.Sprintf("We carry %s of %s. %s has %d. %s", counted(cargo, "crate"), l.Good, name, r.TraderAmount(), risk), wheelIcon, menuGold}
		}
		if furled {
			return helmBrief{"Holding back", fmt.Sprintf("You keep your %d crates. %s risks losing all %d. Set full sail (1) to draw the brig away.", cargo, name, r.TraderAmount()), sailIcon, colorWarn}
		}
		body := fmt.Sprintf("The %s are stopping %s. Help %s get %d crates to %s. We carry %d. Blue arrows show our course.", n.flag, l.Good, name, r.TraderAmount(), p.GetName(), cargo)
		if cargo > r.TraderAmount() {
			body = fmt.Sprintf("We carry %d crates of %s. Draw the brig away so %s can land her %d at %s. Blue arrows show our course.", cargo, l.Good, name, r.TraderAmount(), p.GetName())
		}
		return helmBrief{"Protect " + name, body, shipIcon, menuGold}
	}
	if gs.approachingFort(p) {
		return gs.approachBrief(p)
	}
	if l.Sold >= reliefLot && !l.Rewarded {
		return helmBrief{"The fort has your cargo", "Leave the supplies ashore until the count on " + gs.nextCount() + ". The brig can still search you.", anchorIcon, colorWarn}
	}
	if l.Rewarded {
		return helmBrief{"The brig is on watch", fmt.Sprintf("You already relieved %s. The %s can still seize your %s.", p.GetName(), n.flag, l.Good), anchorIcon, colorWarn}
	}
	if l.Inbound {
		if gs.termsAt(p) && gs.navyRange() > flagRange {
			return helmBrief{"Inside the buoys", "We’ve crossed the buoys, Captain. We haven’t spotted the brig’s colours yet. Keep watch on the way to the quay.", wheelIcon, colorWarn}
		}
		body := "Stay out of the moving red square or the brig will search us."
		if gs.termsAt(p) {
			if need := l.fortNeed() - p.Market().Stock(l.Good); need > 0 {
				body += " The fort still needs " + storesOf(l.Good, need) + "."
			}
		} else {
			body += fmt.Sprintf(" %s needs %s.", p.GetName(), crates(reliefLot-l.Sold))
		}
		if l.Deadline == 0 && !gs.diplomacy.front(n.flag).backed(p.GetFlag()) && l.Carried >= reliefLot-l.Sold {
			body = fmt.Sprintf("Avoid the red square. If you sell %s at %s before %s, %s patrols will defend you from pirates during the truce.", crates(reliefLot-l.Sold), p.GetName(), monthStart(l.Month+1).DayMonth(), p.GetFlag())
		}
		if gs.lineShoals() {
			body += " Half sail (2) protects the hull on shoals."
		}
		return helmBrief{"Slip past the brig", body, wheelIcon, colorWarn}
	}
	return helmBrief{"Run the blockade", fmt.Sprintf("The %s want your %d crates of %s. Stay clear of its moving red square. Sell %d at %s.", n.flag, cargo, l.Good, reliefLot-l.Sold, p.GetName()), sailIcon, menuGold}
}

func (gs *GameState) searchSeconds() float64 {
	remaining := float64(gs.navy.Line.Inspection)*gs.sailingCfg.TickDuration().Seconds() - float64(gs.tickProgress)/(1000*float64(ebiten.TPS()))
	return max(0, remaining*lineSlowdown)
}

func (gs *GameState) breaksContact() bool {
	for _, at := range gs.linePath() {
		if tilesApart(at, gs.navy.GetPos()) > 1 {
			return true
		}
	}
	return false
}

func (gs *GameState) lineShoals() bool {
	for _, at := range gs.linePath() {
		if gs.shoalAt(at) {
			return true
		}
	}
	return false
}

// Only project moves the ship can make before the search ends. Use
// current wind, headway, rudder and the same step rounding as the helm.
// The guard stands still during a search. Traffic can still move.
func (gs *GameState) linePath() []common.Coordinates {
	if !gs.manual() || gs.player.GetSail() == sailing.SailFurled {
		return nil
	}
	h := gs.helm
	at := gs.player.GetPos()
	steps := 4
	// Keep the close approach preview short so it does not cover the other ships.
	if gs.navy.Line.Inbound && gs.lineRunner() != nil {
		steps = 2
	}
	if ticks := gs.navy.Line.Inspection; ticks > 0 {
		preview, player := *gs, *gs.player
		preview.player = &player
		steps = 0
		for range ticks {
			speed := preview.sailingSpeed()
			preview.helm.Rudder = 0
			player.SetLastSpeed(speed)
			if player.AccumulateSpeed(speed) {
				steps++
			}
		}
	}
	var route []common.Coordinates
	for range steps {
		at = common.AddDirection(at, h.step(gs.bearing()))
		if !gs.world.IsPassableByBoat(at) || at == gs.navy.GetPos() {
			break
		}
		route = append(route, at)
	}
	return route
}

// Forecast the risk if the brig stays in pursuit. Keep wind and traffic
// fixed, and use the same headway, rudder and guard path as a sailing tick.
func (gs *GameState) hookRisk() bool {
	v, player, guard, hull := *gs, *gs.player, *gs.navy, *gs.navy.Avatar
	v.player, v.navy, guard.Avatar = &player, &guard, &hull
	p := v.linePort()
	for range stationLimit {
		speed := v.sailingSpeed()
		v.helm.Rudder = 0
		player.SetLastSpeed(speed)
		if player.AccumulateSpeed(speed) {
			at := common.AddDirection(player.GetPos(), v.helm.step(v.bearing()))
			if !v.world.IsPassableByBoat(at) || at == guard.GetPos() {
				return true
			}
			heading := player.GetFacing()
			player.SetPos(at)
			player.SetHeading(heading)
		}
		if tilesApart(player.GetPos(), p.GetPos()) >= stationLimit || v.navyRange() > flagRange {
			return false
		}
		if v.navyRange() > 1 {
			v.sailGuard(p, player.GetPos(), false, stationLimit)
		}
		if v.navyRange() <= 1 {
			return true
		}
	}
	return false
}

func (gs *GameState) sailingOut() bool {
	p := gs.linePort()
	path := gs.linePath()
	return len(path) > 0 && tilesApart(path[len(path)-1], p.GetPos()) > lineRadius
}

func (gs *GameState) linePanel() image.Rectangle {
	v := overlayRegion().Inset(16)
	w := min(391, v.Dx()-10)
	x := v.Min.X
	height := 220 + gs.lineBrief().extraHeight(w)
	if gs.sightedCrossing() {
		height += 44
	}
	if gs.navy != nil && (gs.navy.Line.Hooked || gs.escortOrders() && gs.escortTurnButtons() || gs.landingOrders()) {
		height += 44
	}
	return image.Rect(x, v.Max.Y-height, x+w, v.Max.Y)
}

func (gs *GameState) lineButtons() []button {
	box := gs.linePanel()
	if gs.sightedCrossing() {
		buttons := gs.lineHelmButtons(box)
		row := box.Max.Y - 97
		if gs.escortOrders() && gs.escortTurnButtons() {
			row -= 44
		}
		rect := image.Rect(box.Min.X+17, row, box.Max.X-17, row+36)
		engage := button{rect: rect, enabled: gs.canEngageBrig(), label: "Engage the brig (C)", style: btnDanger,
			hovered: image.Pt(ebiten.CursorPosition()).In(rect), action: func() { gs.handleKeyPress("C") }}
		if gs.signalling(gs.navy.Line.Runner) {
			engage.label = "Pirates have stopped " + firstName(gs.lineRunner().GetName()) + "."
		} else if !engage.enabled {
			engage.label = "The brig is too far to engage."
		}
		return slices.Insert(buttons, len(buttons)-1, engage)
	}
	return gs.lineHelmButtons(box)
}

func (gs *GameState) lineHelmButtons(box image.Rectangle) []button {
	if gs.navy != nil && gs.escortOrders() {
		return gs.escortButtons(box)
	}
	left := box.Min.X + 17
	y := box.Max.Y - 53
	pause := "Pause"
	if gs.paused {
		pause = "Resume"
	}
	var out []button
	add := func(label, key string, right int, style buttonStyle) {
		r := image.Rect(left, y, right, y+36)
		out = append(out, button{rect: r, enabled: true, style: style, label: label + " (" + key + ")", hovered: image.Pt(ebiten.CursorPosition()).In(r), action: func() { gs.handleKeyPress(key) }})
		left = right + 8
	}
	// Leave steering slots empty on reports. Dock already has its
	// own permanent target in the action bar.
	if gs.fortPanelVisible() {
		if p := gs.adjacentDockTown(); p != nil && !gs.portClosed(p) && !gs.underInspection(p) {
			add("Dock", "Enter", left+126, btnInfo)
		}
		if gs.landingOrders() {
			left, y = box.Min.X+17, y-44
			b := gs.navy.Line.Landings
			if !b.Fought[0] || !b.Attack {
				add("Defend fort", "Q", left+170, btnInfo)
			}
			if !b.Fought[0] || b.Attack {
				add("Cover boats", "E", box.Max.X-17, btnDanger)
			}
			y += 44
		}
	} else if gs.navy != nil && gs.navy.Line.Hooked {
		y -= 44
		cut, yield := btnGhost, btnGhost
		if gs.navy.Line.HookOrder {
			if gs.player.GetSail() == sailing.SailFurled {
				yield = btnInfo
			} else {
				cut = btnInfo
			}
		}
		add("Cut loose", "1", left+170, cut)
		add("Yield cargo", "3", box.Max.X-17, yield)
		y += 44
	} else {
		switch gs.lineReport {
		case brigReturns:
			if gs.player.GetSail() == sailing.SailFurled {
				add("Set full sail", "1", left+147, btnGhost)
				pause = "Watch"
			} else {
				add("Hold position", "3", left+147, btnInfo)
				pause = "Sail on"
			}
		case runnerLanded, runnerCaught:
			if gs.lineTrial != "" {
				r := image.Rect(left+64, y, left+214, y+36)
				out = append(out, button{rect: r, enabled: true, style: btnInfo, label: "Retry trial", hovered: image.Pt(ebiten.CursorPosition()).In(r), action: func() {
					if err := gs.openTrial(gs.lineTrial); err != nil {
						gs.heldNotice = "Could not reopen the trial. " + gs.heldNotice
						gs.lineTrial = ""
					}
				}})
			}
		case lineArrival, lineLoss, nextCarrierReport:
		default:
			add("Left", "A", left+70, btnGhost)
			add("Right", "D", left+76, btnGhost)
			switch {
			case gs.player.GetSail() == sailing.SailFurled:
				add("Full", "1", left+68, btnGhost)
			case gs.navy.Line.Inspection > 0:
				add("Yield", "3", left+68, btnGhost)
			default:
				add("Stop", "3", left+68, btnGhost)
			}
		}
	}
	left = box.Max.X - 17 - 119
	add(pause, "Space", box.Max.X-17, btnPrimary)
	if gs.needsHookOrder() {
		out[len(out)-1].enabled = false
	}
	return out
}

func (gs *GameState) lineTargets() []auxHitTarget {
	var hits []auxHitTarget
	for _, b := range gs.lineButtons() {
		if !b.enabled {
			continue
		}
		hits = append(hits, auxHitTarget{rect: b.rect, action: b.action})
	}
	return hits
}

func (gs *GameState) drawLinePanel(dst *ebiten.Image) {
	b := gs.lineBrief()
	box := gs.linePanel()
	drawHelmBrief(dst, box, b)
	x := box.Min.X
	if gs.navy != nil && gs.navy.Line.Inspection > 0 {
		bar := image.Rect(x+19, box.Max.Y-63, box.Max.X-19, box.Max.Y-59)
		fillRect(dst, bar, colorBrassDim)
		bar.Max.X = bar.Min.X + int(float64(bar.Dx())*gs.searchSeconds()/(inspectionTicks*lineSlowdown*gs.sailingCfg.TickDuration().Seconds()))
		fillRect(dst, bar, colorDanger)
	}
	for _, btn := range gs.lineButtons() {
		gs.drawMenuButton(dst, btn)
	}
}

func (gs *GameState) drawLineShips(dst *ebiten.Image, taken []image.Rectangle) {
	if !gs.showLineShips() {
		return
	}
	n := gs.navy
	l := n.Line
	you := gs.world.LastShipCenter(gs.player)
	guard := gs.world.LastShipCenter(n)
	r := gs.visibleRunner()
	if gs.paused && (gs.lineReport == runnerLanded || gs.lineReport == runnerCaught) {
		r = gs.npcs.GetByID(l.Runner)
	} else if gs.paused && gs.lineReport == nextCarrierReport {
		r = gs.npcs.GetByID(l.Follow)
	}
	if r != nil && !l.Hooked && (gs.lineReport == 0 || gs.lineReport == brigTurns || gs.lineReport == brigReturns) {
		taken = gs.drawRunnerRoute(dst, r, taken)
	}
	if l.Hooked {
		vector.StrokeLine(dst, float32(guard.X), float32(guard.Y), float32(you.X), float32(you.Y), 6, menuInk, true)
		vector.StrokeLine(dst, float32(guard.X), float32(guard.Y), float32(you.X), float32(you.Y), 3, menuGold, true)
	} else if gs.lineReport == 0 || gs.lineReport == brigTurns || gs.lineReport == lineSearch || gs.lineReport == brigReturns {
		cx, cy := gs.world.LastCamera()
		last := you
		p := gs.towns.GetByID(l.Port)
		clear := false
		path := gs.linePath()
		if gs.lineReport == brigReturns {
			path = nil
		}
		for _, q := range path {
			here := image.Pt(int((float64(q.X)+.5)*float64(window.CellSize)-cx), int((float64(q.Y)+.5)*float64(window.CellSize)-cy))
			lineArrow(dst, last, here, false)
			taken = append(taken, image.Rect(-12, -12, 12, 12).Add(here))
			if !clear && l.Inspection > 0 && tilesApart(q, n.GetPos()) > 1 {
				clear = true
				vector.StrokeCircle(dst, float32(here.X), float32(here.Y), 15, 4, menuInk, true)
				vector.StrokeCircle(dst, float32(here.X), float32(here.Y), 15, 2.5, colorGood, true)
			}
			if gs.shoalAt(q) {
				drawTextFace(dst, "Shoals", here.X-23, here.Y+18, gfx.FaceHeading(), menuGold)
			}
			last = here
		}
		if gs.navyRange() <= flagRange {
			if l.Inbound && !l.Cleared || gs.brigPursuing() {
				lineArrow(dst, guard, you, true)
			} else if r != nil && gs.onStation(gs.linePort()) && gs.runnerInReach(p) == r {
				lineArrow(dst, guard, gs.world.LastShipCenter(r), true)
			}
		}
	}
	taken = append(taken, gs.sailBoards()...)
	if gs.linePanelVisible() {
		taken = append(taken, gs.linePanel())
	}
	marks := []image.Point{you, guard}
	if r != nil {
		marks = append(marks, gs.world.LastShipCenter(r))
	}
	for _, at := range marks {
		taken = append(taken, image.Rect(at.X-30, at.Y-30, at.X+30, at.Y+30))
	}

	own := "You · " + gs.flagship.Specs().Name
	if r != nil {
		own = "You · " + counted(gs.hold.Cargo.Amount(l.Good), "crate")
	}
	taken = drawLineLabel(dst, taken, you, own, wheelIcon, colorHeadingNeedle, 1)
	if r != nil {
		title := fmt.Sprintf("%s · %d crates", firstName(r.GetName()), r.TraderAmount())
		if gs.lineReport == runnerLanded || gs.lineReport == nextCarrierReport && l.Yielded {
			title = firstName(r.GetName()) + " · Delivered"
		}
		if gs.lineReport == nextCarrierReport && !l.Yielded {
			title = firstName(r.GetName()) + " · Diverted"
		}
		if gs.lineReport == runnerCaught {
			title = firstName(r.GetName()) + " · Cargo lost"
		}
		at := gs.world.LastShipCenter(r)
		if !at.In(overlayRegion().Inset(30)) && (gs.lineReport == runnerLanded || gs.lineReport == 0 && gs.watchingDelivery(r)) {
			// A wide escape can put the quay beyond the edge of the view.
			port := gs.towns.GetByID(l.Port)
			if gs.lineReport == runnerLanded {
				for _, call := range gs.npcs.PortCalls() {
					if call.Ship == l.Runner && call.Port == l.Port {
						title = fmt.Sprintf("%s · %d crates landed", firstName(r.GetName()), call.Unloaded)
					}
				}
			}
			title += " · " + compass(gs.player.GetPos(), port.GetPos())
			half := gfx.TextWidthFace(title, gfx.FaceHeading())/2 + 24
			at, direction := gs.edgePoint(port.GetPos(), image.Pt(half+24, 64))
			box := image.Rect(-half, -18, half, 18).Add(at)
			box = clearOf(box, taken)
			taken = drawLineBoard(dst, taken, box, title, shipIcon, menuGold)
			drawLinePointer(dst, box, direction)
		} else {
			taken = drawLineLabel(dst, taken, at, title, shipIcon, menuGold, 1)
		}
	}
	if gs.lineBrigKnown() {
		role := "Blockading"
		if l.Inbound && !l.Cleared {
			role = "Chasing you"
		}
		if l.Inspection > 0 {
			role = "Searching you"
		}
		if !gs.onStation(gs.linePort()) {
			role = "Off station"
		}
		if l.TurnedBack && !gs.onStation(gs.linePort()) {
			role = "Returning to port"
		}
		if gs.brigPursuing() {
			role = "In pursuit"
		}
		if r != nil && gs.lineReport != nextCarrierReport && gs.lineReport != runnerLanded && !l.Inbound && gs.onStation(gs.linePort()) {
			role = "Watching " + firstName(r.GetName())
			if gs.runnerInReach(gs.linePort()) == r {
				role = "After " + firstName(r.GetName())
			}
		}
		if l.Hooked {
			role = "Hooks aboard"
		}
		if l.Seized > 0 {
			role = "Returning home"
		}
		side := -1
		if r == nil {
			side = 1
		}
		if !guard.In(overlayRegion()) {
			at, _ := gs.edgePoint(n.GetPos(), image.Pt(108, 64))
			title := n.flag + " brig · " + compass(gs.player.GetPos(), n.GetPos())
			w := gfx.TextWidthFace(title, gfx.FaceHeading())/2 + 24
			drawLineBoard(dst, taken, clearOf(image.Rect(-w, -18, w, 18).Add(at), taken), title, anchorIcon, colorDanger)
		} else {
			drawLineLabel(dst, taken, guard, n.flag+" brig · "+role, anchorIcon, colorDanger, side)
		}
	}
}

func (gs *GameState) lineBrigKnown() bool {
	d := gs.navyRange()
	return d <= flagRange || gs.navy.Line.DrewOff && d <= hullRange
}

func drawLinePointer(dst *ebiten.Image, box image.Rectangle, direction [2]float64) {
	dx, dy := direction[0], direction[1]
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	x, y := float32(dx/length), float32(dy/length)
	scale := min(float64(box.Dx())/2/math.Abs(dx), float64(box.Dy())/2/math.Abs(dy))
	u, v := float32(float64(box.Min.X+box.Dx()/2)+dx*scale), float32(float64(box.Min.Y+box.Dy()/2)+dy*scale)
	drawTriangle(dst, u+15*x, v+15*y, u-8*y, v+8*x, u+8*y, v-8*x, menuGold)
}

func lineArrow(dst *ebiten.Image, start, end image.Point, pursuit bool) {
	ink, pad := color.Color(colorHeadingNeedle), 9.0
	if pursuit {
		ink, pad = colorDanger, 32
	}
	drawCourseArrow(dst, start, end, pursuit, ink, pad)
}

func drawCourseArrow(dst *ebiten.Image, start, end image.Point, pursuit bool, ink color.Color, pad float64) {
	dx, dy := float64(end.X-start.X), float64(end.Y-start.Y)
	d := math.Hypot(dx, dy)
	if d < 2*pad+8 {
		return
	}
	x, y := float32(dx/d), float32(dy/d)
	a, b := float32(start.X)+x*float32(pad), float32(start.Y)+y*float32(pad)
	u, v := float32(end.X)-x*float32(pad), float32(end.Y)-y*float32(pad)
	if pursuit {
		vector.StrokeLine(dst, a, b, u, v, 5, menuInk, true)
		vector.StrokeLine(dst, a, b, u, v, 2.5, ink, true)
	} else {
		drawDashedLine(dst, a, b, u, v, 10, 5, 5, menuInk)
		drawDashedLine(dst, a, b, u, v, 10, 5, 2.5, ink)
	}
	drawTriangle(dst, u, v, u-x*11-y*6, v-y*11+x*6, u-x*11+y*6, v-y*11-x*6, ink)
}

func drawLineLabel(dst *ebiten.Image, taken []image.Rectangle, at image.Point, title string, icon menuIcon, ink color.Color, side int) []image.Rectangle {
	return drawShipLabel(dst, overlayRegion(), taken, at, title, icon, ink, side, 30)
}

func drawShipLabel(dst *ebiten.Image, region image.Rectangle, taken []image.Rectangle, at image.Point, title string, icon menuIcon, ink color.Color, side int, radius float64) []image.Rectangle {
	if !at.In(region) {
		return taken
	}
	for _, pen := range []struct {
		w   float32
		ink color.Color
	}{{5, menuInk}, {2.5, ink}} {
		vector.StrokeCircle(dst, float32(at.X), float32(at.Y), float32(radius), pen.w, pen.ink, true)
	}
	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(title, f) + 48
	v := region.Inset(6)
	gap := max(40, int(radius)+10)
	var box image.Rectangle
	for _, dir := range []int{side, -side, 0, 2, 3, 4, 5, 6, 7} {
		x, y := at.X-w/2, at.Y-gap-36
		switch dir {
		case 1:
			x, y = at.X+gap+2, at.Y-18
		case -1:
			x, y = at.X-gap-2-w, at.Y-18
		case 2:
			y = at.Y + gap
		case 3:
			x = at.X + gap + 2
		case 4:
			x = at.X - gap - 2 - w
		case 5:
			x, y = at.X+30, at.Y+gap
		case 6:
			x, y = at.X-30-w, at.Y+gap
		case 7:
			x, y = at.X+gap+2, at.Y+gap+41
		}
		try := image.Rect(x, y, x+w, y+36)
		if !try.In(v) {
			continue
		}
		overlap := false
		for _, o := range taken {
			if o.Overlaps(try.Inset(-3)) {
				overlap = true
				break
			}
		}
		if !overlap {
			box = try
			break
		}
	}
	if box.Empty() {
		box = clearOf(image.Rect(at.X-w/2, at.Y+gap-2, at.X+w/2, at.Y+gap+34), taken)
		box = box.Add(image.Pt(max(v.Min.X-box.Min.X, min(0, v.Max.X-box.Max.X)), max(v.Min.Y-box.Min.Y, min(0, v.Max.Y-box.Max.Y))))
	}
	end := image.Pt(max(box.Min.X, min(at.X, box.Max.X)), max(box.Min.Y, min(at.Y, box.Max.Y)))
	dx, dy := float64(end.X-at.X), float64(end.Y-at.Y)
	if d := math.Hypot(dx, dy); d > radius {
		vector.StrokeLine(dst, float32(float64(at.X)+radius*dx/d), float32(float64(at.Y)+radius*dy/d), float32(end.X), float32(end.Y), 2, ink, true)
	}
	return drawLineBoard(dst, taken, box, title, icon, ink)
}

func drawLineBoard(dst *ebiten.Image, taken []image.Rectangle, box image.Rectangle, title string, icon menuIcon, ink color.Color) []image.Rectangle {
	f := gfx.FaceHeading()
	taken = append(taken, box)
	fillRoundedRect(dst, box, 6, menuInk)
	strokeRoundedRect(dst, box, 6, 1.5, ink)
	icon.draw(dst, box.Min.X+4, box.Min.Y+3, 30)
	drawTextFace(dst, title, box.Min.X+37, box.Min.Y+(36-gfx.TextHeightFace(f))/2, f, ink)
	return taken
}

// At world scale the ships are only a few pixels apart. Give bearings
// from the flagship in the same colours as the local sailing view.
func (gs *GameState) drawLineKey(dst *ebiten.Image, cx int) {
	row := func(y int, icon menuIcon, title string, ink color.Color) {
		icon.draw(dst, cx-88, y, 27)
		drawTextFace(dst, truncateText(title, 150, gfx.FaceHeading()), cx-56, y+4, gfx.FaceHeading(), ink)
	}
	from := gs.player.GetPos()
	row(580, wheelIcon, "You · "+gs.flagship.Specs().Name, colorHeadingNeedle)
	if gs.navyRange() <= flagRange {
		row(609, anchorIcon, gs.navy.flag+" brig · "+compass(from, gs.navy.GetPos()), colorDanger)
	}
	if r := gs.visibleRunner(); r != nil {
		row(638, shipIcon, firstName(r.GetName())+" · "+compass(from, r.GetPos()), menuGold)
	}
}

func drawHelmBrief(dst *ebiten.Image, box image.Rectangle, b helmBrief) {
	x, y := box.Min.X, box.Min.Y
	drawDropShadow(dst, box, 8)
	drawBoard(dst, box)
	fillRect(dst, box.Inset(8), nrgba(5, 24, 28, 241))
	strokeRect(dst, box.Inset(8), colorBrass)
	b.icon.draw(dst, x+17, y+14, 44)
	f := menuHeadingSmall
	if gfx.TextWidthFace(b.title, f) > box.Dx()-90 {
		f = menuLabel
	}
	drawTextFace(dst, b.title, x+68, y+17, f, b.ink)
	drawDivider(dst, x+19, box.Max.X-19, y+60, colorBrassDim)
	for i, line := range wrapTextPixels(b.body, box.Dx()-42, gfx.FaceHeading()) {
		drawTextFace(dst, line, x+21, y+69+i*20, gfx.FaceHeading(), colorText)
	}
}

// Leave room for orders under a long port name or a report with a reward.
func (b helmBrief) extraHeight(width int) int {
	return max(0, len(wrapTextPixels(b.body, width-42, gfx.FaceHeading()))-4) * 20
}
