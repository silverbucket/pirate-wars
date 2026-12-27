package game

import (
	"fmt"
	"path/filepath"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/storage"
)

// An earned challenge belongs to the player, even when they load an earlier
// save. The game loop supplies the config directory only for real play.
type careerUnlocks struct {
	path     string
	hardship bool
}

func readUnlocks(dir string) careerUnlocks {
	u := careerUnlocks{path: filepath.Join(dir, "hardship.unlocked")}
	_, err := storage.Read(u.path)
	u.hardship = err == nil
	return u
}

func (gs *GameState) unlockHardship() {
	u := &gs.unlocks
	if u.hardship {
		return
	}
	u.hardship = true
	if u.path == "" {
		return
	}
	if storage.Write(u.path, nil) == nil {
		return
	}
	gs.logger.Warn("Could not save the hardship unlock. It remains available this session.")
}

func (gs *GameState) replaceVoyage(next *GameState) {
	next.unlocks = gs.unlocks
	next.settings = gs.settings
	next.sound = gs.sound
	next.storageNote = gs.storageNote
	next.saves = careerSaves{dir: gs.saves.dir}
	*gs = *next
	if gs.careerProgress() >= goalFor(gs.company.Profile.Background).target {
		gs.unlockHardship()
	}
}

type departure int

const (
	standardStart departure = iota
	passageStart
	prizeStart
	hardshipStart
)

type outfit struct {
	name, detail              string
	hands, food, gold, damage int
}

func (gs *GameState) outfit(d departure) outfit {
	gold := gs.economyCfg.StartingGold
	switch d {
	case passageStart:
		return outfit{"Long passage", "Eight ready hands give full speed. One injury slows you.", 8, 6, gold - (6-gs.stores.Food)*foodPrice, 0}
	case prizeStart:
		return outfit{"Prize crew", "Stronger in encounters.", 16, 4, gold - (16-gs.company.Hands)*handPrice, 0}
	case hardshipStart:
		return outfit{"Hardship", "Try the tavern for a wreck to salvage.", 6, 1, 0, 40}
	default:
		return outfit{"Standard", "You need 8 ready hands for full speed.", gs.company.Hands, gs.stores.Food, gold, 0}
	}
}

func (gs *GameState) startBlock(d departure) string {
	if d == hardshipStart && !gs.unlocks.hardship {
		return "Earn a career title to unlock this challenge."
	}
	if gs.outfit(d).gold < 0 {
		return "Not enough starting gold."
	}
	return ""
}

func (gs *GameState) applyStart() {
	d := gs.creator.departure
	if d == standardStart {
		return
	}
	o := gs.outfit(d)
	delta := o.gold - gs.hold.Gold
	gs.company.Hands, gs.stores.Food, gs.hold.Gold, gs.flagship.H = o.hands, o.food, o.gold, maxDamage-o.damage
	gs.record(logEntry{Event: logEvent("Departure · " + o.name), Gold: delta})
}

func (gs *GameState) departureKey(key string) {
	if key == "Escape" {
		gs.creator.choosingStart = false
		return
	}
	if len(key) != 1 || key[0] < '1' || key[0] > '4' {
		return
	}
	d := departure(key[0] - '1')
	if gs.startBlock(d) != "" {
		return
	}
	gs.creator.departure = d
	gs.creator.choosingStart = false
}

func (gs *GameState) departureScreen() overlayScreen {
	rows := []overlayRow{{kind: rowSection, text: fmt.Sprintf("SEED %d   ·   SAME WORLD AND CAPTAIN", gs.seed)}}
	for d := standardStart; d <= hardshipStart; d++ {
		o := gs.outfit(d)
		reason := gs.startBlock(d)
		text := fmt.Sprintf("%s · %dg · %d hands · Stores %s", o.name, o.gold, o.hands, economy.CountMonths(o.food*rationPortions/handPairs(o.hands)))
		detail := fmt.Sprintf("%d%% hull. Wages of %dg due %s. %s", maxDamage-o.damage, crewPay(o.hands), monthStart(2).DayMonth(), o.detail)
		if reason != "" {
			detail = reason
		}
		key := fmt.Sprint(d + 1)
		style := btnInfo
		if d == gs.creator.departure {
			style = btnSuccess
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: text, subtext: detail, buttons: []overlayAction{gs.creatorButton("Choose", key, style, reason != "")}})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{gs.creatorButton("Back", "Escape", btnGhost, false)}})
	return overlayScreen{title: "Departure", subtitle: "Choose a starting crew", rows: rows}
}
