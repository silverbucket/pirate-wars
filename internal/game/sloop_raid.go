package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

const raidRange = 8

// Both ships draw on the same letter. A replacement must never reactivate
// orders the captain gave under an earlier commission.
func (gs *GameState) spendCommission() {
	gs.commission = ""
	gs.papers.Enemy = ""
	f := &gs.fleet
	if f.Mission == raidMission && f.RaidShip == "" && !f.Delivered && f.ReturnPort == "" {
		f.RaidIssuer = ""
		f.RaidSerial = 0
		gs.record(logEntry{Event: "Sloop raid cancelled · Letter gone"})
	}
}

// A recalled or completed raid still has its original papers on file.
func (gs *GameState) raidAwaitingTarget() bool {
	f := &gs.fleet
	return f.Mission == raidMission && !f.Delivered && f.RaidShip == "" && f.ReturnPort == "" &&
		f.RaidIssuer != "" && f.RaidSerial == gs.papers.Serial && f.RaidIssuer == gs.commission
}

func (gs *GameState) raidMerchant() {
	f := &gs.fleet
	flag := gs.papers.Enemy
	if !gs.raidAwaitingTarget() || !gs.licensed(flag) {
		return
	}
	ships := gs.npcs.GetList()
	for i := range ships {
		n := &ships[i]
		if gs.signalling(n.GetID()) || n.GetFlag() != flag || n.Response() != npc.NoDemand || n.TraderAmount() < 2 || !closeTo(f.Position, n.GetPos(), raidRange) {
			continue
		}
		// Leave personal encounters and named bounties to the flagship.
		if gs.namedAboard(n) != nil || gs.bountyTarget(n.GetID()) || gs.company.Former.Ship == n.GetID() || n.RemembersRelease(f.OrderedBy) || gs.pursuit.ID == n.GetID() {
			continue
		}
		f.RaidShip = n.GetID()
		gs.spendCommission()
		gs.cancelPetition(flag)
		strength := raidStrength(gs.company.SloopHands, &gs.company.Away)
		if gs.personalEnemy(n) {
			strength = 0
		}
		n.AnswerDemand(strength)
		gs.happened(Deed{Kind: demandMade, At: f.Position, Actor: common.SloopID, Victim: n.GetID(), Flag: flag, Authority: f.RaidIssuer})
		hold := economy.NewCargoHold(sloopCapacity)
		f.Units = n.TransferPrize(&hold)
		result := "Refused"
		if f.Units > 0 {
			gs.registerPrize(n, f.RaidIssuer, true)
			gs.rememberSeizure(n)
			f.Good = n.TraderGood()
			result = fmt.Sprintf("%d %s", f.Units, f.Good)
		}
		msg := fmt.Sprintf("Sloop · %s · Letter spent · %s −12 if reported", result, flag)
		gs.record(logEntry{Event: logEvent(msg + " · " + n.GetName())})
		gs.interrupt(Stop{Reason: stopNews, Text: msg})
		return
	}
}

func (gs *GameState) validRaid() bool {
	f := gs.fleet
	if f.Mapped != 0 || f.Units < 0 || f.Units > (economy.Manifest{}).Fits(f.Good, sloopCapacity) || !slices.Contains(economy.AllGoods, f.Good) {
		return false
	}
	if f.Units == 0 && (f.Good != 0 || f.Proceeds != 0) {
		return false
	}
	if f.RaidIssuer == "Pirate" && f.RaidShip != "" {
		return gs.knownShip(f.RaidShip) && f.RaidSerial == 0 && (!f.Delivered || f.Units == 0 || gs.company.Away.XP > 0)
	}
	if f.RaidSerial < 0 || f.RaidSerial > gs.papers.Serial || f.RaidIssuer != "" && rivalFlag(f.RaidIssuer) == "" {
		return false
	}
	if f.RaidShip == "" {
		return f.Units == 0 && (f.Delivered || f.ReturnPort != "" || f.RaidIssuer == "" || gs.commission == f.RaidIssuer && gs.papers.Serial == f.RaidSerial)
	}
	ship := gs.npcs.GetByID(f.RaidShip)
	return gs.knownShip(f.RaidShip) && f.RaidIssuer != "" && (ship == nil || ship.GetFlag() == rivalFlag(f.RaidIssuer)) && (!f.Delivered || f.Units == 0 || gs.company.Away.XP > 0)
}

func (gs *GameState) raidReport(expenses int) []overlayRow {
	f := gs.fleet
	title := "Raid · " + rivalFlag(f.RaidIssuer) + " shipping"
	detail := fmt.Sprintf("%s. Ships with fewer than %d hands give in. Cost %dg.", gs.warStatus(f.RaidIssuer), raidStrength(gs.company.SloopHands, &gs.company.Away), expenses)
	switch {
	case f.RaidIssuer == "":
		title, detail = "Raid cancelled", "You lost the letter or used it yourself."
	case f.RaidShip == "" && (f.Delivered || f.ReturnPort != ""):
		detail = "The sloop met no target and didn’t use your letter."
	case f.RaidShip != "" && f.Units == 0:
		detail = "The captain refused. The letter is used up and there’s no cargo."
	case f.Units > 0:
		title = fmt.Sprintf("Raid took %d %s and used the letter", f.Units, f.Good)
		detail = "The sloop sells them at its destination. Recall it to keep them."
		if f.Delivered {
			detail = fmt.Sprintf("Sold for %dg, or %+dg after costs. The sloop captain earned 1 XP.", f.Proceeds, f.Proceeds-expenses)
		} else if f.ReturnPort != "" {
			detail = "Unload when the officer rejoins."
		}
	}
	rows := []overlayRow{{kind: rowCallout, icon: shipIcon, text: title, subtext: detail}}
	if f.RaidShip != "" {
		rows = append(rows, overlayRow{text: gs.shipName(f.RaidShip)})
	}
	return rows
}
