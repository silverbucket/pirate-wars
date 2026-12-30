package game

import (
	"testing"

	"go.uber.org/zap"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

func TestTavernMarkSurvivesDeparture(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	cfg := economy.DefaultConfig()
	port := town.NewTownForTest(common.Coordinates{X: 10, Y: 10}, cfg)
	port.Market().SetStock(economy.GoodRum, cfg.RumStockMin, cfg)
	gs := testGameStateAt(common.Coordinates{X: 13, Y: 14}, town.TestTownsWith(port))
	gs.clock = economy.NewClock()
	gs.economyCfg = cfg
	home := town.NewTownForTest(common.Coordinates{X: 13, Y: 15}, cfg)
	gs.news = npc.News{home.GetID(): {port.GetID(): npc.Sighting(&port, "Anne", 0)}}
	gs.enterDock(&home)
	for _, key := range []string{"T", "Enter", "Escape", "Escape", "M"} {
		gs.handleKeyPress(key)
	}
	target := gs.markedPort()
	if ViewType != world.ViewTypeMiniMap || target == nil || target.GetID() != port.GetID() {
		t.Fatal("lost the tavern mark on the way to the chart")
	}
	if got := bearingTo(gs.player.GetPos(), target); got != "NW   5 tiles" {
		t.Fatal(got)
	}
	gs.handleKeyPress("C")
	if gs.markedPort() != nil {
		t.Fatal("mark survived clearing the chart")
	}
}

func TestPlotAndReplaceCourseOnChart(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := testChart(t,
		"1~~~~~~~~~~~~2",
		"~P~~~~~~~~~~~~",
		"~~~~~~~~~~~~~~",
		"~~~~~~~~~~~~~~",
		"~~~~~~~~~~~~~~",
	)
	ViewType = world.ViewTypeMainMap
	gs.handleKeyPress("M")
	r := gs.chartWaterBounds()
	p := gs.chartPoint(r, at(7, 2))
	gs.tap(p.X, p.Y)
	if len(gs.course.Points) != 1 || gs.chartPoint(r, gs.course.Points[0]) != p {
		t.Fatalf("chart tap at %v plotted %v", p, gs.course.Points)
	}
	second := gs.course.Points[0]
	second.Y++
	gs.handleKeyPress("Down")
	gs.handleKeyPress("Space")
	if len(gs.course.Points) != 2 || gs.course.Points[1] != second {
		t.Fatalf("expected exact one-tile correction to %v, got %v", second, gs.course.Points)
	}
	for _, key := range []string{"B", "N", "M", "P"} {
		gs.handleKeyPress(key)
	}
	if gs.course.Active || len(gs.course.Points) > 0 || gs.markedPort() == nil || gs.course.Order != "Avoid" {
		t.Fatalf("new mark should replace the course and preserve orders: %+v", gs.course)
	}
	gs.handleKeyPress("C")
	if gs.markedPort() != nil || gs.chartCursor != nil || gs.course.Order != "Avoid" {
		t.Fatal("clearing chart should leave only standing orders")
	}
}

func TestMarketReportAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 0)
	for _, key := range []string{"Enter", "M", "D", "Enter", "Escape", "Escape"} {
		gs.handleKeyPress(key)
	}
	lead := gs.markedLead
	if lead.Quote == "" {
		t.Fatal("missing trade quote")
	}
	for range economy.TicksPerMonth {
		gs.processTick()
	}
	s := gs.snapshot()
	loaded, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.markedLead != lead || loaded.markedLead.HelmNote(loaded.clock) != lead.Quote+" · 1 month old" {
		t.Fatal("reload refreshed the quote")
	}
	s.Mark.HeardAt = s.Tick + 1
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("accepted a report from the future")
	}
	s.Mark.Quote, s.Mark.HeardAt = "", 0
	legacy, err := s.restore(gs.logger)
	if err != nil || legacy.markedLead.HelmNote(legacy.clock) != lead.Text {
		t.Fatal("changed a legacy mark", err)
	}
}
