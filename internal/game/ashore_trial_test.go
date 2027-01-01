package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

const ashoreTrial = "../../docs/plan/evidence/ca-7-ashore.sav"

// ASHORE_SAVE=path writes the later-life trial: 27 years of a living sea around
// a staged record, with the ship this captain lost a short sail from port.
func TestWriteAshoreTrial(t *testing.T) {
	out := os.Getenv("ASHORE_SAVE")
	if out == "" {
		t.Skip("set ASHORE_SAVE to write the save")
	}
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	c.Officers = append(c.Officers, gs.recruits[3])
	c.Officers[1].Post = firstMate
	c.enlist(c.hero(1)).Regard = loyalAt
	deed := func(k featKind, name string) { gs.happened(Deed{Kind: "staged", Claims: []claim{{k, name, name}}}) }
	years := func(n int) {
		gs.months.remaining = 1
		for range n * economy.MonthsPerYear * economy.TicksPerMonth {
			gs.worldTick()
			gs.months.remaining = 1
		}
		gs.months.remaining = 0
		gs.paused, gs.pendingStop = false, Stop{}
	}
	years(2)
	deed(fullHold, "Port Marigold")
	deed(raisedWreck, "Saint Orla")
	years(4)
	deed(relievedPort, "Rum Harbour")
	deed(pirateRun, "Cape Finch")
	deed(richVoyage, "Cape Finch")
	years(5)
	deed(beatPirate, "Silas Crane")
	deed(freedShip, "Ann Mercer")
	deed(savedCaptain, "Ann Mercer")
	deed(brokeBlockade, "Coral Gate")
	years(8)
	deed(madeAlly, "English")
	deed(fullHold, "Heron Bay")
	deed(pirateRun, "Red Bluff")
	years(8)
	deed(richVoyage, "Red Bluff")
	gs.changeStanding("English", 60)
	c.Deliveries = 31
	gs.flagship, gs.flagName, gs.banked = ship.New(ship.Brig), "Constance", 640
	c.Hands = 24
	gs.stores.Food, gs.stores.Morale = 6, 80
	gs.progress.Fame.Told = titleTier(gs.renown())
	at := gs.player.GetPos()
	lee := common.FacingToDelta(gs.wind.Facing)
	for d := 7; d > 3 && !gs.wreckage.Present; d-- {
		for _, side := range []int{2, 3, 1, 4} { // Downwind and south of the quay.
			if p := (common.Coordinates{X: at.X + d*lee.X, Y: at.Y + side}); gs.world.InOcean(p) && gs.openWater(at, p) {
				gs.wreckage = lostCargo{Present: true, Pos: p, Goods: economy.Manifest{economy.GoodRum: 3}}
				break
			}
		}
	}
	if !gs.wreckage.Present {
		t.Fatal("no room for the wreck")
	}
	if err := gs.saveVoyage(out); err != nil {
		t.Fatal(err)
	}
	t.Logf("from %v to the wreck at %v, age %d, renown %d, %s, %+v", at, gs.wreckage.Pos, gs.captainAge(), gs.renown(), gs.title(), gs.lifeStory().ending())
}

// The committed save plays from the question, through a last voyage, to an
// ending that remembers it.
func TestAshoreTrialPlaysToTheEnd(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.saves.dir = t.TempDir()
	if err := gs.openTrial(ashoreTrial); err != nil {
		t.Fatal(err)
	}
	port := gs.player.GetPos()
	before := gs.renown()
	press(gs, "V", "C", "Y")
	gs.sceneAge = gs.currentScenePage().revealed()
	if c := gs.currentScenePage().choices[0]; c.id != string(lastWreck) {
		t.Fatalf("the lost ship isn't offered first: %+v", c)
	}
	press(gs, "Down", "Enter")
	gs.player.SetPos(gs.wreckage.Pos)
	gs.player.SetSail(sailing.SailFurled)
	gs.salvageCargo()
	gs.paused = false
	gs.processTick()
	if gs.renown() != before+40 || gs.ownLastVoyage().Done == 0 {
		t.Fatalf("renown %d to %d, %+v", before, gs.renown(), gs.ownLastVoyage())
	}
	gs.player.SetPos(port)
	press(gs, "V", "C", "Y")
	gs.sceneAge = gs.currentScenePage().revealed()
	press(gs, "Up", "Up", "Enter")
	e := gs.currentScenePage()
	if gs.ending != retiredCareer || !strings.Contains(strings.Join(e.lines, " "), "went back to the ship you lost") || !strings.Contains(e.lines[1], "Asema Shallows comes to supper") {
		t.Fatalf("%q %q", e.title, e.lines)
	}
}
