//go:build capture

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/hail"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/user_action"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"go.uber.org/zap"
)

type shotSpec struct {
	name  string
	setup func(gs *GameState)
}

type captureRunner struct {
	gs    *GameState
	shots []shotSpec
	dir   string
	idx   int
	wait  int
	done  bool
}

func (c *captureRunner) Update() error {
	if c.done {
		return ebiten.Termination
	}
	if c.wait == 0 && c.idx < len(c.shots) {
		c.shots[c.idx].setup(c.gs)
		c.gs.refreshActionBar()
	}
	return nil
}

func (c *captureRunner) Draw(screen *ebiten.Image) {
	c.gs.Draw(screen)
	if c.done || c.idx >= len(c.shots) {
		return
	}
	c.wait++
	if c.wait < 2 {
		return
	}
	b := screen.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	screen.ReadPixels(pix)
	img := &image.RGBA{
		Pix:    pix,
		Stride: 4 * b.Dx(),
		Rect:   image.Rect(0, 0, b.Dx(), b.Dy()),
	}
	outPath := filepath.Join(c.dir, c.shots[c.idx].name+".png")
	f, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create %s: %v\n", outPath, err)
	} else {
		if err := png.Encode(f, img); err != nil {
			fmt.Fprintf(os.Stderr, "encode %s: %v\n", outPath, err)
		}
		f.Close()
		fmt.Printf("captured %s\n", outPath)
	}
	c.idx++
	c.wait = 0
	if c.idx >= len(c.shots) {
		c.done = true
	}
}

func (c *captureRunner) Layout(w, h int) (int, int) {
	return c.gs.Layout(w, h)
}

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	dir := os.Getenv("CAPTURE_DIR")
	if dir == "" {
		dir = "/tmp/pw-shots"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", dir, err)
		os.Exit(1)
	}

	logger := zap.NewNop().Sugar()
	base := func() *GameState {
		ExamineData = user_action.Examine()
		gs := newVoyage(logger, 42)
		gs.startedAt = time.Now().Add(-20 * time.Second)
		gs.splashImage = loadSplash()
		ViewType = world.ViewTypeMainMap
		gs.refreshActionBar()
		return gs
	}

	runner := &captureRunner{
		gs:  base(),
		dir: dir,
		shots: []shotSpec{
			{
				name: "01-harbour-start",
				setup: func(gs *GameState) {
					*gs = *base()
				},
			},
			{
				name: "02-sailing",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.handleKeyPress("J")
					gs.handleKeyPress("Escape")
					gs.handleKeyPress("1") // full sail
					dummy := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
					for range 16 {
						gs.processTick()
						gs.world.Draw(dummy, gs.player, gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{
							Time:        float64(gs.clock.CurrentTick()) * gs.sailingCfg.TickDuration().Seconds(),
							TickSeconds: gs.sailingCfg.TickDuration().Seconds(),
						})
					}
					gs.tickProgress = gs.sailingCfg.TickMS * ebiten.TPS() / 2
				},
			},
			{
				name: "03-dock-menu",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
				},
			},
			{
				name: "04-merchant",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.openDockPage(dockPageMerchant)
					market := gs.dockTown.Market()
					before := gs.hold.Gold
					if n := economy.BuyFromTown(market, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, economy.GoodRum, 2); n > 0 {
						gs.record(logEntry{Event: boughtCargo, Good: economy.GoodRum, Quantity: n, Gold: gs.hold.Gold - before})
					}
				},
			},
			{
				name: "05-tavern",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.openTavern()
				},
			},
			{
				name: "06-shipwright",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.openDockPage(dockPageShipwright)
				},
			},
			{
				name: "07-minimap",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.handleKeyPress("J")
					gs.handleKeyPress("Escape")
					gs.handleKeyPress("M")
				},
			},
			{
				name: "08-captains-log",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.handleKeyPress("J")
					dest := gs.markedPort()
					// Buy 2 rum at Coral Gate (50g -> 38g)
					gs.buyGoodAtDock(economy.GoodRum)
					gs.buyGoodAtDock(economy.GoodRum)
					// Simulate arriving at destination port to deliver letter & sell rum profitably
					if dest != nil {
						for range 120 {
							gs.clock.Tick()
						}
						gs.enterDock(dest)
						gs.sellGoodAtDock(economy.GoodRum)
						gs.sellGoodAtDock(economy.GoodRum)
						gs.buyFineSails()
					}
					gs.handleKeyPress("G")
				},
			},
			{
				name: "09-examine",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("X")
				},
			},
			{
				name: "10-help",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("?")
				},
			},
			{
				name: "11-hail",
				setup: func(gs *GameState) {
					*gs = *base()
					npcs := gs.npcs.GetList()
					if len(npcs) > 0 {
						gs.openHail(hail.PayloadFromNPC(&npcs[0]))
					} else {
						gs.openHail(hail.Payload{
							Name:  "Captain Vance",
							Dest:  "Port Indigo",
							Cargo: "Rum x6",
						})
					}
				},
			},
			{
				name: "12-splash",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.startedAt = time.Now()
				},
			},
			{
				name: "13-paused-sailing",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("1")
					gs.player.SetSail(sailing.SailHalf)
					gs.paused = true
				},
			},
			{
				name: "14-quit-confirm",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("ctrl+q")
				},
			},
			{
				name: "15-examine-ship",
				setup: func(gs *GameState) {
					*gs = *base()
					npcs := gs.npcs.GetList()
					if len(npcs) > 0 {
						ship := &npcs[0]
						p := gs.player.GetPos()
						spot := common.Coordinates{X: p.X + 3, Y: p.Y - 1}
						if gs.world.IsPassableByBoat(spot) {
							ship.SetPos(spot)
						}
						ExamineData = user_action.Examine()
						ExamineData.AddItem(ship)
						if port := gs.adjacentDockTown(); port != nil {
							ExamineData.AddItem(port)
						}
						ViewType = world.ViewTypeExamine
					}
				},
			},
			{
				name: "16-sailing-in-irons",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("1")
					gs.player.SetHeading(common.OppositeFacing(gs.wind.Facing))
					gs.processTick()
				},
			},
			{
				name: "17-sailing-shallow-coast",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("1") // full sail along Coral Gate coastline
					dummy := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
					for range 5 {
						gs.processTick()
						gs.world.Draw(dummy, gs.player, gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{
							Time:        float64(gs.clock.CurrentTick()) * gs.sailingCfg.TickDuration().Seconds(),
							TickSeconds: gs.sailingCfg.TickDuration().Seconds(),
						})
					}
					gs.tickProgress = gs.sailingCfg.TickMS * ebiten.TPS() / 2
				},
			},
			{
				name: "18-compass-cardinal-north",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
					gs.player.SetHeading(common.FacingN)
					gs.handleKeyPress("1")
					gs.processTick()
				},
			},
			{
				name: "19-merchant-batch",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("Enter")
					gs.openDockPage(dockPageMerchant)
					gs.buyGoodAtDock(economy.GoodRum)
					gs.buyGoodAtDock(economy.GoodRum)
					gs.merchantSel = 1 // Powder (with 38g, x5 batch previews exact affordable qty & cost!)
					gs.merchantQty = 5
				},
			},
		},
	}

	ebiten.SetWindowSize(runner.gs.Layout(0, 0))
	ebiten.SetWindowTitle("Pirate Wars Capture")
	opts := &ebiten.RunGameOptions{InitUnfocused: true}
	if err := ebiten.RunGameWithOptions(runner, opts); err != nil && err != ebiten.Termination {
		fmt.Fprintf(os.Stderr, "capture failed: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func TestCaptureDummy(t *testing.T) {}
