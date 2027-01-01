package game

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestIndependentTradingVoyage(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func(save voyageSave) {
		t.Helper()
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	gs.hold.Gold = 120
	gs.stores.Food = 8
	gs.company.Officers[0].XP = 1
	keys("Enter", "H", "Down", "Enter", "Escape", "M", "Right", "Right", "Right", "Right", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter", "S", "L", "B")
	if gs.fleet.Port != "" {
		t.Fatal("bought a sloop with nobody to captain her")
	}
	pick := func() {
		for range gs.company.Officers {
			if keys("N"); gs.sloopCaptain() == gs.company.helmsman() {
				return
			}
		}
	}
	pick()
	keys("B")
	if gs.fleet.Port != "" {
		t.Fatal("an officer who doesn’t trust you took the sloop")
	}
	gs.company.helmsman().CaredBy[0] = true
	setTrust(&gs.company, gs.company.helmsman(), 2)
	keys("B")
	if gs.dockTown == nil || gs.fleet.Port != gs.dockTown.GetID() || gs.fleet.Captain != gs.company.helmsman().Home+1 {
		t.Fatal("missing sloop")
	}
	keys("O", "Left") // Longest passage from the home port.
	destination := gs.order.ports[gs.order.index].Port.GetID()
	gold := gs.hold.Gold
	speed := gs.watchSailing().HullSpeed
	setTrust(&gs.company, gs.company.helmsman(), 0)
	keys("D")
	if gs.fleet.Destination != "" || gs.hold.Gold != gold {
		t.Fatal("untrusted officer sailed")
	}
	setTrust(&gs.company, gs.company.helmsman(), 2)
	hero := *gs.company.helmsman()
	keys("D", "D", "R")
	if gs.fleet.Units != 5 || gs.fleet.Good != economy.GoodRum || gs.hold.Cargo.Total() != 0 || gs.hold.Gold != gold-passageCost || gs.fleet.Destination != destination {
		t.Fatal("incorrect dispatch")
	}
	if gs.company.Away != hero || gs.company.helmsman() != nil || gs.watchSailing().HullSpeed >= speed || gs.canHire(hero) {
		t.Fatal("command did not vacate the watch")
	}
	keys("Escape", "Escape", "K", "P", "1", "K", "Enter", "J", "Escape", "N", "R")
	for range 500 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if port := gs.adjacentDockTown(); port == nil || port != gs.markedPort() || port.GetID() == destination || len(gs.fleet.Route) == 0 {
		t.Fatal("flagship and sloop should take separate routes")
	}
	// A change of command cannot undo the trust that launched a voyage.
	priorView := ViewType
	branch := gs.snapshot()
	branch.Company.Officers = []officer{branch.Company.Officers[0], gs.recruits[0]}
	branch.Company.Officers[1].Post = firstMate
	next, err := branch.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.loseCaptain()
	if next.company.Command.ID == 0 || next.company.regard(&next.company.Away) != 20 {
		t.Fatal("the successor inherited personal trust")
	}
	if _, err := next.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
	branch.Fleet.OrderedBy = len(portraitStyles)
	if _, err := branch.restore(gs.logger); err == nil {
		t.Fatal("invalid dispatch captain accepted")
	}
	ViewType = priorView
	checkReport := func(want string) {
		t.Helper()
		before := gs.snapshot()
		keys("K")
		gs.crewIndex = len(gs.crewCardList()) - 1
		keys("Enter")
		screen := gs.crewScreen()
		_, buttons := gs.overlayLayout(screen)
		if screen.title != "Trading sloop" || len(buttons) != 1 || !slices.ContainsFunc(screen.rows, func(row overlayRow) bool { return strings.Contains(row.text, want) }) {
			t.Fatalf("unexpected fleet report: %+v", screen)
		}
		keys("D", "R", "K")
		if ViewType != world.ViewTypeMainMap || !reflect.DeepEqual(before.Fleet, gs.snapshot().Fleet) {
			t.Fatal("report changed orders")
		}
	}
	mid := gs.snapshot()
	t.Run("shared traffic", func(t *testing.T) { checkSloopTraffic(t, mid) })
	reload(mid)
	checkReport("tiles left")
	dest := gs.towns.GetByID(gs.fleet.Destination)
	for range 3000 {
		market := dest.Market()
		stock, balance := market.Stock(economy.GoodRum), gs.hold.Gold
		gs.processTick()
		if gs.fleet.Delivered {
			if market.Stock(economy.GoodRum) != stock+5 || gs.hold.Gold != balance+gs.fleet.Proceeds || gs.fleet.Proceeds <= 0 {
				t.Fatal("delivery did not settle with the destination market")
			}
			break
		}
	}
	if !gs.fleet.Delivered || gs.fleet.AtSea {
		t.Fatal("no delivery")
	}
	after := gs.snapshot()
	reload(after)
	checkReport("Waiting at " + dest.GetName())
	gs.processTick()
	if gs.hold.Gold != after.Gold || gs.towns.GetByID(gs.fleet.Destination).Market().Stock(economy.GoodRum) != dest.Market().Stock(economy.GoodRum) {
		t.Fatal("duplicate settlement")
	}
	keys("Enter", "S", "L", "R", "Escape", "Escape")
	if gs.company.Away.Name == "" {
		t.Fatal("collected officer in wrong port")
	}
	gs.player.SetPos(gs.fleet.Position)
	keys("Enter", "S", "L", "R", "R")
	hero.XP++
	hero.Post = "" // The first officer took the helm meanwhile.
	if gs.fleet.Port != dest.GetID() || gs.company.Away != (officer{}) || len(gs.company.Officers) != 2 || gs.company.Officers[1] != hero {
		t.Fatal("lost officer history or berth")
	}
	for _, departure := range []voyageSave{mid, after} {
		reload(departure)
		keys("Enter", "S", "L")
		home := gs.dockTown.GetID()
		balance := gs.hold.Gold
		commander := gs.company.Away
		keys("C", "C", "R")
		if gs.fleet.ReturnPort != home || len(gs.fleet.Route) < 2 || gs.hold.Gold != balance-passageCost || gs.company.Away != commander {
			t.Fatal("recall should charge once and keep the commander at sea")
		}
		keys("Escape", "Escape")
		gs.fleetTick()
		returning := gs.snapshot()
		reload(returning)
		dest := gs.towns.GetByID(gs.fleet.Destination)
		stock := dest.Market().Stock(economy.GoodRum)
		// Isolate settlement from merchant traffic, payroll and meals.
		for range 5000 {
			gs.fleetTick()
			if gs.fleet.waiting() {
				break
			}
		}
		gs.fleetTick()
		if gs.fleet.AtSea || !gs.fleet.waiting() || gs.hold.Gold != balance-passageCost || dest.Market().Stock(economy.GoodRum) != stock || gs.company.Away != commander {
			t.Fatal("return changed cargo proceeds, market or experience")
		}
		reload(gs.snapshot())
		keys("Enter", "S", "L")
		want := 0
		if !departure.Fleet.Delivered {
			want = departure.Fleet.Units
			gs.hold.Cargo.Add(economy.GoodCloth, gs.hold.Cargo.Capacity())
			keys("R")
			if gs.company.Away != commander || gs.hold.Cargo.Amount(economy.GoodRum) != 0 {
				t.Fatal("unloaded without room")
			}
			gs.hold.Cargo.Remove(economy.GoodCloth, gs.hold.Cargo.Capacity())
		}
		keys("R", "R")
		commander.Post = ""
		if gs.fleet.Port != home || gs.company.Away != (officer{}) || len(gs.company.Officers) != 2 || gs.company.Officers[1] != commander || gs.hold.Cargo.Amount(economy.GoodRum) != want {
			t.Fatal("wrong cargo or officer after recall")
		}
		returning.Fleet.ReturnPort = "unknown"
		if _, err := returning.restore(gs.logger); err == nil {
			t.Fatal("accepted unknown return port")
		}
	}
	mid.Fleet.Route[0] = mid.Fleet.Position
	if _, err := mid.restore(gs.logger); err == nil {
		t.Fatal("accepted invalid sailing step")
	}
	after.Company.Officers = append(after.Company.Officers, hero)
	if _, err := after.restore(gs.logger); err == nil {
		t.Fatal("accepted duplicate commander")
	}
}

func checkSloopTraffic(t *testing.T, mid voyageSave) {
	t.Helper()
	gs, err := mid.restore(zap.NewNop().Sugar())
	if err != nil {
		t.Fatal(err)
	}
	f := &gs.fleet
	if !f.AtSea || gs.buildOccupancy()[common.CoordToKey(f.Position)] != common.SloopID || !gs.trafficBlocks(f.Position) {
		t.Fatal("sloop missing from traffic")
	}
	// A passing trader should delay the sloop without advancing its sail progress.
	pos, next, progress := f.Position, f.Route[0], f.Progress
	ship := &gs.npcs.GetList()[0]
	old := ship.GetPos()
	ship.SetPos(next)
	gs.fleetTick()
	if f.Blocked != 1 || f.Position != pos || f.Progress != progress {
		t.Fatal("entered occupied tile")
	}
	saved := gs.snapshot()
	ship.SetPos(old)
	gs.fleetTick()
	if f.Blocked != 0 {
		t.Fatal("waited after traffic cleared")
	}
	gs, err = saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		gs.fleetTick()
	}
	f = &gs.fleet
	if f.Blocked != 0 || f.Position == next || f.Route[0] == next {
		t.Fatal("no detour after reloading into blocked passage")
	}
	// Force a conflict at the final berth, then let the flagship move away.
	f.Position = f.Route[len(f.Route)-2]
	f.Route = f.Route[len(f.Route)-1:]
	f.Progress = .999
	gs.player.SetPos(f.Route[0])
	gs.fleetTick()
	if f.Delivered || f.Blocked != 1 || !f.AtSea {
		t.Fatal("sold through occupied berth")
	}
	gs.player.SetPos(f.Position)
	if gs.validFleet() {
		t.Fatal("accepted overlapping fleet")
	}
	gs.player.SetPos(mid.Player.Position)
	gs.fleetTick()
	if !f.Delivered || f.AtSea || gs.buildOccupancy()[common.CoordToKey(f.Position)] == common.SloopID {
		t.Fatal("failed to release berth")
	}
}

func TestSloopWatch(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	gs.company.Hands = 8
	gs.hold.Gold = 120
	gs.stores.Food = 8
	keys("Enter", "H", "Down", "Enter", "Escape", "M", "Right", "Right", "Right", "Right", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter")
	setTrust(&gs.company, gs.company.helmsman(), 3)
	keys("S", "L", "N", "N", "B", "O")
	gold := gs.hold.Gold
	keys("Space")
	if gs.orderCost() != 2 || !strings.Contains(gs.sloopWatchRow().subtext, "sails 13% slower and has stores for 13 months") {
		t.Fatal("mixed watch preview")
	}
	keys("Space")
	gs.company.Wounded, gs.company.Sick = 1, 1
	if !strings.Contains(gs.sloopWatchRow().subtext, "stores for 16 months") {
		t.Fatal("the injured and sick still need meals aboard the flagship")
	}
	gs.company.Wounded = 4
	gs.company.Sick = 2
	keys("D")
	if gs.company.SloopHands != 0 || gs.hold.Gold != gold || gs.dispatchReason() == "" {
		t.Fatal("took the last ready hand")
	}
	gs.company.Wounded, gs.company.Sick = 0, 0
	gs.stores.Reserve = true
	gs.hold.Gold = gs.payDue()
	keys("D")
	if gs.company.SloopHands != 0 || gs.hold.Gold != 4 {
		t.Fatal("spent payroll")
	}
	gs.hold.Gold = gold
	keys("D", "D", "Escape", "Escape")
	if gs.hold.Gold != gold-1 || gs.company.readyHands() != 6 || gs.mealsLeft() != 16 || gs.payDue() != 4 || gs.company.SloopHands != 2 {
		t.Fatal("dispatch changed payroll or failed to transfer crew")
	}
	for range 24 {
		gs.processTick()
	}
	away := gs.snapshot()
	restored, err := away.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = restored
	ViewType = world.ViewTypeMainMap
	keys("Space", "Enter", "S", "L", "C", "C", "Escape", "Escape")
	if gs.hold.Gold != gold-2 || gs.company.readyHands() != 6 || gs.fleet.ReturnPort == "" {
		t.Fatal("recall fee or premature return")
	}
	for range 150 {
		if gs.fleet.waiting() {
			break
		}
		gs.processTick()
	}
	keys("Enter", "S", "L", "R", "R")
	if gs.company.readyHands() != 8 || gs.company.SloopHands != 0 || gs.hold.Cargo.Total() != 5 || gs.mealsLeft() != 12 {
		t.Fatal("crew or cargo did not rejoin once")
	}
	gs.company.SloopHands = 1
	if gs.company.valid() {
		t.Fatal("reserved hands without an officer")
	}
	away.Company.SloopHands = 3
	if _, err := away.restore(gs.logger); err == nil {
		t.Fatal("accepted oversized watch")
	}
	away.Company.SloopHands = 2
	away.Company.Sick = 6
	if _, err := away.restore(gs.logger); err == nil {
		t.Fatal("accepted an empty watch")
	}
}

func TestSloopSurvey(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	gs.surveyAround(gs.player.GetPos())
	gs.hold.Gold = 120
	keys("Enter", "H", "Down", "Enter", "Escape", "Escape", "K", "P", "1", "K", "Enter")
	setTrust(&gs.company, gs.company.helmsman(), 3)
	keys("S", "L", "N", "N", "B", "O", "Left") // Longest passage from the home port.
	keys("D")
	if gs.fleet.Destination != "" {
		t.Fatal("empty trade accepted")
	}
	gold := gs.hold.Gold
	initial := gs.survey.squares()
	keys("X", "D", "Escape", "Escape")
	if gs.fleet.Mission != surveyMission || gs.hold.Gold != gold-passageCost || gs.survey.squares() != initial {
		t.Fatal("survey must start without cargo or advance knowledge")
	}
	start := gs.snapshot()
	for range 500 {
		gs.processTick()
		if gs.fleet.Mapped > 0 {
			break
		}
	}
	f := gs.fleet
	if f.Mapped == 0 || f.Mapped != gs.survey.squares()-initial || f.Delivered || !gs.survey.charted(f.Position) {
		t.Fatalf("mapped %d, chart change %d, arrived %t, position charted %t", f.Mapped, gs.survey.squares()-initial, f.Delivered, gs.survey.charted(f.Position))
	}
	mid := gs.snapshot()
	reload := func(save voyageSave) {
		t.Helper()
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	finish := func() {
		t.Helper()
		for range 5000 {
			if gs.fleet.waiting() {
				return
			}
			gs.fleetTick()
		}
		t.Fatal("sloop did not arrive")
	}
	reload(mid)
	keys("Enter", "S", "L", "C", "Escape", "Escape")
	finish()
	if gs.fleet.Delivered || gs.company.Away.XP != 0 || gs.fleet.Mapped != f.Mapped {
		t.Fatal("recall lost the survey or credited completion")
	}
	reload(mid)
	market := gs.towns.GetByID(f.Destination).Market()
	before := *market
	balance := gs.hold.Gold
	finish()
	if !gs.fleet.Delivered || gs.fleet.Mapped <= f.Mapped || gs.company.Away.XP != 1 || balance != gs.hold.Gold || !reflect.DeepEqual(before, *market) {
		t.Fatal("survey should award XP without a sale")
	}
	complete := gs.snapshot()
	reload(complete)
	gs.fleetTick()
	if gs.company.Away.XP != 1 || gs.fleet.Mapped != complete.Fleet.Mapped {
		t.Fatal("repeated survey reward")
	}
	reload(start)
	for i := range gs.survey {
		gs.survey[i] = 255
	}
	finish()
	if gs.company.Away.XP != 0 || gs.fleet.Mapped != 0 {
		t.Fatal("credited known waters")
	}
	for _, bad := range []func(*tradeSloop){
		func(f *tradeSloop) { f.Units = 1 }, func(f *tradeSloop) { f.Proceeds = 1 }, func(f *tradeSloop) { f.Mapped = surveyRows * surveyCols }, func(f *tradeSloop) { f.Mission = 255 },
	} {
		invalid := mid
		bad(&invalid.Fleet)
		if _, err := invalid.restore(gs.logger); err == nil {
			t.Fatal("accepted invalid survey")
		}
	}
}

func TestSloopFoodForecast(t *testing.T) {
	for _, mission := range []sloopMission{surveyMission, tradeMission} {
		gs, keys := quayside(t)
		keys("N", "B", "O")
		gs.company.Hands, gs.stores.Food = 5, 1
		gs.order.mission = mission
		cook := gs.sloopCaptain()
		want := 2
		if mission == tradeMission {
			// Leave the cook aboard, but send the extra barrel on the sloop.
			cook = gs.company.hero(1)
			gs.hold.Cargo.Add(economy.GoodProvisions, 1)
			gs.order.good = economy.GoodProvisions
			want = 3
		}
		cook.Post, cook.XP = quartermaster, 1
		preview := gs.sloopWatchRow().subtext
		keys("D")
		if gs.fleet.Destination == "" || gs.mealsLeft() != want || !strings.Contains(preview, economy.CountMonths(want)) {
			t.Errorf("mission %v, preview %q, %d months after dispatch", mission, preview, gs.mealsLeft())
		}
	}
}
