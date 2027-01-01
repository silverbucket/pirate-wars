//go:build capture

package game

import (
	"fmt"
	"image"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"pirate-wars/internal/beach"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/user_action"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"go.uber.org/zap"
)

type shotSpec struct {
	name  string
	setup func(gs *GameState)
	hover string // the button the pointer rests on
}

type captureRunner struct {
	gs    *GameState
	shots []shotSpec
	dir   string
	idx   int
	ready bool
	wait  int
	done  bool
}

func (c *captureRunner) Update() error {
	if c.done {
		return ebiten.Termination
	}
	// The engine can run multiple updates between draws, or draw twice without an update.
	if !c.ready && c.idx < len(c.shots) {
		c.ready = true
		c.shots[c.idx].setup(c.gs)
		c.gs.refreshActionBar()
		for i := range c.gs.buttons {
			b := &c.gs.buttons[i]
			b.hovered = c.shots[c.idx].hover != "" && strings.HasPrefix(b.label, c.shots[c.idx].hover)
		}
	}
	return nil
}

func (c *captureRunner) Draw(screen *ebiten.Image) {
	c.gs.Draw(screen)
	if !c.ready || c.done || c.idx >= len(c.shots) {
		return
	}
	c.wait++
	if c.wait < 2 {
		return
	}
	// Include the final frame around fixed-size pages at the requested size.
	if w, h := toolWindow(); screen.Bounds().Size() != image.Pt(w, h) {
		final := ebiten.NewImage(w, h)
		defer final.Deallocate()
		sw, sh := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
		scale := min(float64(w)/sw, float64(h)/sh)
		var geo ebiten.GeoM
		geo.Scale(scale, scale)
		geo.Translate((float64(w)-sw*scale)/2, (float64(h)-sh*scale)/2)
		c.gs.DrawFinalScreen(final, screen, geo)
		screen = final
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
	// Also emit a crisp 2× zoomed close-up centered on the sailing ship in shot 17,
	// and 3× zoomed crops of the seawall joins at Coral Gate, Pearl Reach, and Port Indigo.
	switch c.shots[c.idx].name {
	case "17-sailing-shallow-coast":
		saveShipCloseup(img, filepath.Join(c.dir, "22-ship-closeup-wake.png"))
	case "22b-sailing-nw":
		saveShipCloseup(img, filepath.Join(c.dir, "22b-bow-nw-2x.png"))
	case "22c-sailing-east":
		saveShipCloseup(img, filepath.Join(c.dir, "22c-bow-east-2x.png"))
	case "01-harbour-start":
		saveZoomCrop(img, 240, 110, 230, 230, 3, filepath.Join(c.dir, "23a-seawall-coral-gate-3x.png"))
	case "20-second-port-highland":
		saveZoomCrop(img, 290, 175, 240, 220, 3, filepath.Join(c.dir, "23b-seawall-pearl-reach-3x.png"))
		saveZoomCrop(img, 540, 330, 220, 210, 3, filepath.Join(c.dir, "23d-seawall-pearl-reach-se-3x.png"))
	case "21-third-port-bay":
		saveZoomCrop(img, 210, 170, 240, 200, 3, filepath.Join(c.dir, "23c-seawall-port-indigo-3x.png"))
	case "24-highland-cluster":
		saveZoomCrop(img, 560, 300, 250, 235, 3, filepath.Join(c.dir, "24b-coast-highland-3x.png"))
	}
	c.idx++
	c.ready = false
	c.wait = 0
	if c.idx >= len(c.shots) {
		c.done = true
	}
}

func (c *captureRunner) Layout(w, h int) (int, int) {
	return c.gs.Layout(w, h)
}

func saveShipCloseup(src *image.RGBA, outPath string) {
	// Player ship sits near the center of viewportRect (0, 0, 819, 540).
	cx, cy := viewportRect.Dx()/2, viewportRect.Dy()/2
	saveZoomCrop(src, cx-150, cy-110, 300, 220, 2, outPath)
}

func saveZoomCrop(src *image.RGBA, x0, y0, w, h, scale int, outPath string) {
	b := src.Bounds()
	zoom := image.NewRGBA(image.Rect(0, 0, w*scale, h*scale))
	for y := 0; y < h; y++ {
		sy := min(max(y0+y, b.Min.Y), b.Max.Y-1)
		for x := 0; x < w; x++ {
			sx := min(max(x0+x, b.Min.X), b.Max.X-1)
			p := src.RGBAAt(sx, sy)
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					zoom.SetRGBA(x*scale+dx, y*scale+dy, p)
				}
			}
		}
	}
	if f, err := os.Create(outPath); err == nil {
		_ = png.Encode(f, zoom)
		f.Close()
		fmt.Printf("captured %s\n", outPath)
	}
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
		ViewType = world.ViewTypeMainMap
		gs.refreshActionBar()
		return gs
	}

	sail := func(gs *GameState) {
		dummy := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
		tickSec := gs.sailingCfg.TickDuration().Seconds()
		for range 15 {
			gs.processTick()
			gs.world.Draw(dummy, gs.ownAvatar(), gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{
				Time:        float64(gs.clock.CurrentTick()) * tickSec,
				TickSeconds: tickSec,
			})
		}
		gs.tickProgress = gs.sailingCfg.TickMS * ebiten.TPS() / 2
	}
	runner := &captureRunner{
		gs:  base(),
		dir: dir,
		shots: []shotSpec{
			{name: "pursuit-card", setup: func(gs *GameState) {
				*gs = *base()
				ship := &gs.npcs.GetList()[0]
				ship.AppointCaptain("Captain Falk The Cutthroat of Isle of Rackham")
				pos := gs.player.GetPos()
				ship.SetPos(common.Coordinates{X: pos.X + 3, Y: pos.Y + 2})
				gs.pursuit = pursuit{ID: ship.GetID(), Mode: intercept, Trend: 1}
			}},
			{name: "pursuit-longest-name", setup: func(gs *GameState) {
				gs.quarry().AppointCaptain("First Mate Shauntelle \"Soft Heart\" Woolworth of Isle of Klappertown Harbour")
			}},
			{name: "pursuit-alongside", setup: func(gs *GameState) {
				pos := gs.player.GetPos()
				gs.quarry().SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y + 1})
			}},
			{name: "far-pirate", setup: func(gs *GameState) {
				*gs = *base()
				at := gs.player.GetPos()
				at.X += hullRange + 1
				gs.pirate.Ship.SetPos(at)
				at.Y += 5
				gs.npcs.GetList()[0].SetPos(at)
				at.X, at.Y = at.X-5, at.Y-10
				gs.npcs.GetList()[1].SetPos(at)
				gs.sighted = sightings{}
				gs.tickSightings()
			}},
			{name: "scene-defeat-long-name", setup: func(gs *GameState) {
				*gs = *base()
				gs.beginBattleVoyage()
				ship := gs.quarry()
				ship.AppointCaptain("First Mate Shauntelle \"Soft Heart\" Woolworth of Isle of Klappertown Harbour")
				endBattle(gs, func(you, _ *rules.After) { you.H, you.Outcome = 0, rules.Sunk })
				gs.sceneAge = 1000
			}},
			{name: "scene-defeat-cost", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.beginBattleVoyage()
				endBattle(gs, func(you, _ *rules.After) { you.H, you.Outcome = 0, rules.Sunk })
				gs.turnPage()
				gs.sceneAge = 1000
			}},
			{name: "scene-career-lost", setup: func(gs *GameState) { gs.sceneAge = 1000; gs.handleKeyPress("4") }},
			{name: "scene-win", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.beginBattleVoyage()
				endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Struck })
				gs.sceneAge = 1000
			}},
			{name: "scene-word", setup: func(gs *GameState) {
				*gs = *base()
				gs.guided = true
				gs.handleKeyPress("Enter")
				gs.startScene(scene{Kind: wordScene})
				gs.sceneAge = 1000
			}},
			{name: "scene-defeat-fort", setup: func(gs *GameState) {
				gs.scene.Battle.Fort = "Crown Reef"
				gs.sceneAge = 1000
			}},
			{name: "choices-sloop", setup: func(gs *GameState) {
				*gs = *base()
				for _, key := range []string{"Enter", "H", "Down", "Enter", "Escape", "Escape", "Enter", "S", "L"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "choices-patrol", setup: func(gs *GameState) {
				setTrust(&gs.company, &gs.company.Officers[1], 3)
				for _, key := range []string{"B", "P"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "choices-watch", setup: func(gs *GameState) { *gs = *base(); gs.handleKeyPress("V"); gs.handleKeyPress("W") }},
			{name: "choices-supper", setup: func(gs *GameState) {
				*gs = *base()
				gs.company.Officers[0].FavorDone = true
				for _, key := range []string{"K", "Enter", "Space"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "choices-mutiny", setup: func(gs *GameState) {
				gs.stores.Morale = 12
				setTrust(&gs.company, &gs.company.Officers[0], 1)
				ViewType = world.ViewTypeMutiny
			}},
			{name: "crew-warning-pay", setup: func(gs *GameState) {
				crewScene(gs, base())
				warnShot(gs, 420, 2, 75, 3)
			}},
			{name: "crew-warning-hungry", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.player.SetPos(common.Coordinates{X: 60, Y: 30})
				warnShot(gs, 480, 0, 75, 0)
			}},
			{name: "crew-warning-worst", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.player.SetPos(common.Coordinates{X: 60, Y: 30})
				gs.company.MissedMeal, gs.stores.Arrears, gs.banked = true, 6, 40
				warnShot(gs, 720, 9, 75, 0)
			}},
			{name: "crew-warning-mutiny", setup: func(gs *GameState) {
				*gs = *base()
				gs.company.Officers, gs.stores.Heard = nil, true
				warnShot(gs, 480, 0, 35, 4)
			}},
			{name: "crew-start", setup: func(gs *GameState) { *gs = *base(); gs.handleKeyPress("K") }},
			{name: "crew-hired", setup: func(gs *GameState) {
				*gs = *base()
				for _, key := range []string{"Enter", "H", "Down", "Enter", "Escape", "Escape", "K"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "crew-muster", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.company.Hands, gs.company.Wounded, gs.company.Experience = 15, 2, 58
				gs.handleKeyPress("K")
				gs.handleKeyPress("N")
			}},
			{name: "crew-muster-start", setup: func(gs *GameState) {
				*gs = *base()
				gs.handleKeyPress("K")
				gs.handleKeyPress("N")
			}},
			{name: "crew-muster-spare", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.company.Hands, gs.company.Experience = 18, 82
				gs.handleKeyPress("K")
				gs.handleKeyPress("N")
			}},
			{name: "crew-muster-short", setup: func(gs *GameState) {
				crewScene(gs, base())
				gs.company.Hands, gs.company.Wounded, gs.company.Experience = 9, 3, 12
				gs.handleKeyPress("K")
				gs.handleKeyPress("N")
			}},
			{name: "crew-post", setup: func(gs *GameState) {
				*gs = *base()
				for _, key := range []string{"Enter", "H", "Down", "Enter", "Escape", "Escape", "K", "P"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "crew-vacant", setup: func(gs *GameState) {
				for _, key := range []string{"Escape", "Up", "Enter"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "crew-person", setup: func(gs *GameState) {
				*gs = *base()
				gs.handleKeyPress("K")
				gs.handleKeyPress("Enter")
			}},
			{name: "crew-full", setup: func(gs *GameState) { crewScene(gs, base()); gs.handleKeyPress("K") }},
			{name: "crew-person-full", setup: func(gs *GameState) {
				gs.handleKeyPress("Right")
				gs.handleKeyPress("Right")
				gs.handleKeyPress("Enter")
			}},
			{name: "crew-captain", setup: func(gs *GameState) { gs.handleKeyPress("C") }},
			{name: "crew-sloop", setup: func(gs *GameState) { gs.companyPage = sloopPage }},
			{name: "crew-memorial", setup: func(gs *GameState) { gs.handleKeyPress("M") }},
			{name: "crew-busy", setup: func(gs *GameState) {
				gs.companyPage = crewPage
				gs.company.Training, gs.company.Teacher = trainingGoal, gs.company.Captain
				gs.company.Officers[0].Profile.Health, gs.company.Officers[0].Profile.TreatBy = 20, 100
			}},
			{name: "crew-port-recruit", setup: func(gs *GameState) {
				*gs = *base()
				gs.company.Officers = append(gs.company.Officers, gs.recruits[0], gs.recruits[1])
				gs.company.Officers[1].Post = quartermaster
				ViewType = world.ViewTypeMainMap
				for _, key := range []string{"Enter", "K", "Down", "Enter", "W", "K", "H"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "crew-port", setup: func(gs *GameState) { gs.handleKeyPress("K") }},
			{name: "crew-port-person", setup: func(gs *GameState) { gs.openPerson(1) }},
			{name: "crew-port-letters", setup: func(gs *GameState) { gs.handleKeyPress("K"); gs.handleKeyPress("Escape"); gs.handleKeyPress("O") }},
			{name: "crew-port-fleet", setup: func(gs *GameState) {
				gs.fleet.Port = gs.dockTown.GetID()
				gs.company.Officers[1].FavorDone = true
				setTrust(&gs.company, &gs.company.Officers[1], 3)
				gs.handleKeyPress("S")
				gs.handleKeyPress("L")
			}},
			{name: "quay-1-sale", setup: func(gs *GameState) { quayCrew(gs, base()) }},
			{name: "quay-2-pick", setup: func(gs *GameState) { quayCrew(gs, base(), "N") }},
			{name: "quay-3-compare", setup: func(gs *GameState) { quayCrew(gs, base(), "N", "N") }},
			{name: "quay-4-refuse", setup: func(gs *GameState) { quayCrew(gs, base(), "N", "N", "N") }},
			{name: "quay-5-bought", setup: func(gs *GameState) { quayCrew(gs, base(), "N", "N", "B"); gs.order.age = 200 }},
			{name: "quay-6-trade", setup: func(gs *GameState) { quayCrew(gs, base(), "N", "N", "B", "O", "Right", "Right") }},
			{name: "quay-7-raid", setup: func(gs *GameState) {
				quayCrew(gs, base(), "N", "B", "A", "Right", "Space")
				gs.issueLetter("French")
			}},
			{name: "quay-7-patrol", setup: func(gs *GameState) { quayCrew(gs, base(), "N", "B", "P", "Left") }},
			{name: "quay-7-follow", setup: func(gs *GameState) { quayCrew(gs, base(), "N", "B", "F") }},
			{name: "quay-8-sent", setup: func(gs *GameState) {
				quayCrew(gs, base(), "N", "N", "B", "O", "Right", "Right", "D")
				gs.order.age = 400
				for range 20 {
					gs.fleetTick()
				}
			}},
			{name: "quay-9-back", setup: func(gs *GameState) {
				quayCrew(gs, base(), "N", "N", "B", "O", "D")
				gs.order.age, gs.fleet.ReturnPort, gs.fleet.Route = 400, gs.dockTown.GetID(), nil
			}},
			{name: "crew-old-voyage", setup: func(gs *GameState) {
				*gs = *base()
				for _, h := range gs.recruits[1:9] {
					gs.company.Officers = append(gs.company.Officers, h)
				}
				gs.company.Officers[1].Post, gs.company.Officers[2].Post = quartermaster, gunner
				gs.handleKeyPress("K")
			}},
			{name: "41-journal", setup: func(gs *GameState) { gs.handleKeyPress("G") }},
			{name: "crew-midnight", setup: func(gs *GameState) {
				*gs = *base()
				for range 2 * economy.TicksPerMonth {
					gs.processTick()
				}
				gs.company.Wounded = 5
				gs.handleKeyPress("K")
			}},
			{name: "32-creator", setup: func(gs *GameState) {
				*gs = *base()
				ViewType = world.ViewTypeTitle
				gs.handleKeyPress("Enter")
				gs.handleKeyPress("R")
			}},
			{name: "33-sign", setup: func(gs *GameState) { gs.handleKeyPress("C"); gs.creator.typeName([]rune("Grace Pike")) }},
			{name: "30-pursuit", setup: func(gs *GameState) {
				*gs = *base()
				for range 577 {
					gs.processTick()
				}
				gs.handleKeyPress("X")
				gs.handleKeyPress("T")
				gs.notice = notice{}
			}},
			{name: "31-fast-travel", setup: func(gs *GameState) {
				*gs = *base()
				gs.handleKeyPress("1")
				sail(gs)
				gs.handleKeyPress("8")
			}},
			{name: "26-quay", setup: func(gs *GameState) {
				*gs = *newVoyage(logger, 10)
				ViewType = world.ViewTypeMainMap
				gs.handleKeyPress("Enter")
			}},
			{name: "26-poor", setup: func(gs *GameState) { gs.hold.Gold = 2; gs.handleKeyPress("H") }},
			{name: "26-request", setup: func(gs *GameState) { gs.handleKeyPress("K"); gs.handleKeyPress("Enter") }},
			{name: "26-recruit", setup: func(gs *GameState) { *gs = *base(); gs.handleKeyPress("Enter"); gs.handleKeyPress("H") }},
			{name: "26-hired", setup: func(gs *GameState) { gs.handleKeyPress("Down"); gs.handleKeyPress("Enter"); gs.handleKeyPress("B") }},
			{name: "26-favor", setup: func(gs *GameState) {
				for _, key := range []string{"M", "B", "K", "Enter", "Tab", "Enter"} {
					gs.handleKeyPress(key)
				}
			}},
			{name: "27-stores", setup: func(gs *GameState) { *gs = *base(); gs.handleKeyPress("Enter"); gs.handleKeyPress("U") }},
			{name: "28-loss", setup: func(gs *GameState) { *gs = *base(); gs.flagship.H = 0; gs.checkLoss() }},
			{name: "29-letter", setup: func(gs *GameState) { *gs = *base(); gs.handleKeyPress("Enter"); gs.handleKeyPress("J") }},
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
					sail(gs)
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
			{name: "05-tavern-sailor", setup: func(gs *GameState) { tavernScene(gs, base(), "Right") }},
			{name: "05-tavern-plotted", setup: func(gs *GameState) { tavernScene(gs, base(), "Right", "Enter") }},
			{name: "05-tavern-fisher", setup: func(gs *GameState) { tavernScene(gs, base(), "Left") }},
			{name: "05-tavern-trader", setup: func(gs *GameState) { tavernScene(gs, base(), "Right", "Right") }},
			{name: "05-tavern-given", setup: func(gs *GameState) { tavernScene(gs, base(), "Left", "Enter") }},
			{name: "05-tavern-stranger", setup: func(gs *GameState) {
				tavernScene(gs, base())
				gs.contrabandOpen = true
				gs.hold.Cargo.Add(gs.dockTown.Industry().Demand, contrabandLot)
				gs.handleKeyPress("Left")
			}},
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
			{name: "07-minimap-closed", setup: func(gs *GameState) {
				// The English have closed their ports to you.
				gs.relations[factionIndex("English")].Score = hostileScore
				gs.pinPort(gs.customsPort("English"))
				ViewType = world.ViewTypeMiniMap
			}},
			{name: "07-minimap-stranger", setup: func(gs *GameState) {
				gs.relations[factionIndex("English")].Score = 0
				ports := gs.towns.GetTowns()
				i := slices.IndexFunc(ports, func(p town.Town) bool { return p.GetFlag() == "English" && !gs.sheltered(p.GetPos()) })
				gs.pinPort(&ports[i])
				ViewType = world.ViewTypeMiniMap
			}},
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
					for range 577 {
						gs.processTick()
					}
					gs.handleKeyPress("H")
				},
			},
			{
				name: "12-splash",
				setup: func(gs *GameState) {
					*gs = *base()
					ViewType = world.ViewTypeTitle
				},
			},
			{
				name:  "12b-splash-hint",
				hover: "The first quay",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.settings.Begun = true
					ViewType = world.ViewTypeTitle
				},
			},
			{
				name:  "12c-options",
				setup: func(gs *GameState) { *gs = *base(); ViewType = world.ViewTypeTitle; gs.openOptions() },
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
					tickSec := gs.sailingCfg.TickDuration().Seconds()
					for range 6 {
						gs.processTick()
						gs.world.Draw(dummy, gs.ownAvatar(), gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{
							Time:        float64(gs.clock.CurrentTick()) * tickSec,
							TickSeconds: tickSec,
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
					gs.merchantSel = 1 // Ammunition
					gs.merchantQty = 2
				},
			},
			{
				name: "20-second-port-highland",
				setup: func(gs *GameState) {
					*gs = *base()
					// Pick a different port near Highland/Rock terrain to verify biome & port diversity.
					startPort := gs.adjacentDockTown()
					bestScore := -1
					bestWater := gs.player.GetPos()
					for _, t := range gs.towns.GetTowns() {
						if startPort != nil && t.GetName() == startPort.GetName() {
							continue
						}
						pos := t.GetPos()
						var wpos common.Coordinates
						ok := false
						for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
							c := common.Coordinates{X: pos.X + d[0], Y: pos.Y + d[1]}
							if c.X < 0 || c.Y < 0 || c.X >= gs.world.GetWidth() || c.Y >= gs.world.GetHeight() {
								continue
							}
							tt := gs.world.GetPositionType(c)
							if tt == common.TerrainTypeShallowWater || tt == common.TerrainTypeOpenWater || tt == common.TerrainTypeDeepWater {
								wpos = c
								ok = true
								break
							}
						}
						if !ok {
							continue
						}
						score := 0
						for dy := -5; dy <= 5; dy++ {
							for dx := -6; dx <= 6; dx++ {
								c := common.Coordinates{X: wpos.X + dx, Y: wpos.Y + dy}
								if c.X < 0 || c.Y < 0 || c.X >= gs.world.GetWidth() || c.Y >= gs.world.GetHeight() {
									continue
								}
								tt := gs.world.GetPositionType(c)
								if tt == common.TerrainTypeHighland || tt == common.TerrainTypeRock || tt == common.TerrainTypePeak {
									score++
								}
							}
						}
						if score > bestScore {
							bestScore = score
							bestWater = wpos
						}
					}
					gs.player.SetPos(bestWater)
					gs.player.SetHeading(common.FacingSE)
					gs.handleKeyPress("1")
				},
			},
			{
				name: "21-third-port-bay",
				setup: func(gs *GameState) {
					*gs = *base()
					// Pick a third port nestled into a bay with natural land on >= 2 sides.
					startPort := gs.adjacentDockTown()
					bestScore := -1
					bestWater := gs.player.GetPos()
					seen := map[string]bool{}
					if startPort != nil {
						seen[startPort.GetName()] = true
					}
					seen["Pearl Reach"] = true
					for _, t := range gs.towns.GetTowns() {
						if seen[t.GetName()] {
							continue
						}
						pos := t.GetPos()
						var wpos common.Coordinates
						ok := false
						for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
							c := common.Coordinates{X: pos.X + d[0], Y: pos.Y + d[1]}
							if c.X < 0 || c.Y < 0 || c.X >= gs.world.GetWidth() || c.Y >= gs.world.GetHeight() {
								continue
							}
							tt := gs.world.GetPositionType(c)
							if tt == common.TerrainTypeShallowWater || tt == common.TerrainTypeOpenWater {
								wpos = c
								ok = true
								break
							}
						}
						if !ok {
							continue
						}
						// Score ports surrounded by both land and bay water on multiple sides.
						landSides := 0
						waterSides := 0
						for dy := -2; dy <= 2; dy++ {
							for dx := -2; dx <= 2; dx++ {
								c := common.Coordinates{X: pos.X + dx, Y: pos.Y + dy}
								if c.X < 0 || c.Y < 0 || c.X >= gs.world.GetWidth() || c.Y >= gs.world.GetHeight() {
									continue
								}
								tt := gs.world.GetPositionType(c)
								if tt == common.TerrainTypeBeach || tt == common.TerrainTypeLowland {
									landSides++
								} else if tt == common.TerrainTypeShallowWater || tt == common.TerrainTypeOpenWater {
									waterSides++
								}
							}
						}
						score := min(landSides, waterSides)
						if score > bestScore {
							bestScore = score
							bestWater = wpos
						}
					}
					gs.player.SetPos(bestWater)
					gs.player.SetHeading(common.FacingSW)
					gs.handleKeyPress("1")
				},
			},
			{
				name: "24-highland-cluster",
				setup: func(gs *GameState) {
					*gs = *base()
					// Find the water cell whose viewport (12×8 tiles) frames the
					// richest Highland + Rock/Peak mountain ridge on the map.
					bestScore := -1
					bestWater := gs.player.GetPos()
					w, h := gs.world.GetWidth(), gs.world.GetHeight()
					for y := 8; y < h-8; y += 2 {
						for x := 8; x < w-8; x += 2 {
							tt := gs.world.GetPositionType(common.Coordinates{X: x, Y: y})
							if tt != common.TerrainTypeShallowWater && tt != common.TerrainTypeOpenWater {
								continue
							}
							hiCount, rockCount := 0, 0
							for dy := -4; dy <= 4; dy++ {
								for dx := -6; dx <= 6; dx++ {
									nt := gs.world.GetPositionType(common.Coordinates{X: x + dx, Y: y + dy})
									if nt == common.TerrainTypeHighland {
										hiCount++
									} else if nt == common.TerrainTypeRock || nt == common.TerrainTypePeak {
										rockCount++
									}
								}
							}
							score := hiCount*2 + rockCount*8
							if score > bestScore {
								bestScore = score
								bestWater = common.Coordinates{X: x, Y: y}
							}
						}
					}
					gs.player.SetPos(bestWater)
					gs.player.SetHeading(common.FacingE)
					gs.handleKeyPress("1")
				},
			},
			{
				name: "25-voyage-quarters",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.handleKeyPress("V")
				},
			},
			{
				name: "22b-sailing-nw",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingNW, 2)
					gs.player.SetPos(common.Coordinates{X: 112, Y: 70})
					// Ensure open water for a 6-step NW full-sail run
					for dy := -10; dy <= 10; dy++ {
						for dx := -10; dx <= 10; dx++ {
							cx, cy := gs.player.GetPos().X+dx, gs.player.GetPos().Y+dy
							if cx < 10 || cy < 10 || cx >= gs.world.GetWidth()-10 || cy >= gs.world.GetHeight()-10 {
								continue
							}
							ok := true
							for k := 0; k <= 6; k++ {
								tt := gs.world.GetPositionType(common.Coordinates{X: cx - k, Y: cy - k})
								if tt != common.TerrainTypeOpenWater && tt != common.TerrainTypeDeepWater && tt != common.TerrainTypeShallowWater {
									ok = false
									break
								}
							}
							if ok {
								gs.player.SetPos(common.Coordinates{X: cx, Y: cy})
								goto foundNW
							}
						}
					}
				foundNW:
					gs.player.SetHeading(common.FacingNW)
					gs.handleKeyPress("1")
					dummy := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
					tickSec := gs.sailingCfg.TickDuration().Seconds()
					for range 6 {
						gs.processTick()
						gs.world.Draw(dummy, gs.ownAvatar(), gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{
							Time:        float64(gs.clock.CurrentTick()) * tickSec,
							TickSeconds: tickSec,
						})
					}
					gs.tickProgress = gs.sailingCfg.TickMS * ebiten.TPS() / 2
				},
			},
			{
				name: "22c-sailing-east",
				setup: func(gs *GameState) {
					*gs = *base()
					gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
					gs.player.SetHeading(common.FacingE)
					gs.handleKeyPress("1")
					dummy := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
					tickSec := gs.sailingCfg.TickDuration().Seconds()
					for range 6 {
						gs.processTick()
						gs.world.Draw(dummy, gs.ownAvatar(), gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{
							Time:        float64(gs.clock.CurrentTick()) * tickSec,
							TickSeconds: tickSec,
						})
					}
					gs.tickProgress = gs.sailingCfg.TickMS * ebiten.TPS() / 2
				},
			},
		},
	}

	runner.shots = append(runner.shots, cargoShots(base, dir)...)
	runner.shots = append(runner.shots, shipShots()...)
	runner.shots = append(runner.shots, chaseShots()...)
	runner.shots = append(runner.shots, brawlShots()...)
	runner.shots = append(runner.shots, beachShots()...)
	runner.shots = append(runner.shots, plunderShots()...)
	if strings.HasPrefix(os.Getenv("CAPTURE_ONLY"), "career-fleet") {
		trial := func(keys ...string) func(*GameState) {
			return func(gs *GameState) {
				gs.saves.dir = filepath.Join(dir, "trial-saves")
				if err := gs.openTrial("../../docs/plan/evidence/career-fleet.sav"); err != nil {
					panic(err)
				}
				press(gs, "Y")
				press(gs, keys...)
			}
		}
		runner.shots = []shotSpec{
			{name: "career-fleet-quay", setup: trial()},
			{name: "career-fleet-mixed", setup: func(gs *GameState) {
				trial()(gs)
				gs.hold.Cargo.Set(economy.GoodRum, 0)
				gs.hold.Cargo.Set(economy.GoodTimber, 5)
				p := gs.shownShip()
				p.Cargo, p.Stolen = economy.Manifest{economy.GoodMedicine: 5}, economy.Manifest{}
				gs.refreshActionBar()
			}},
			{name: "career-fleet-sale", setup: trial("G", "X")},
			{name: "career-fleet-flag", setup: trial("C", "G")},
			{name: "career-fleet-order", setup: trial("R", "H", "T")},
		}
	}
	if strings.HasPrefix(os.Getenv("CAPTURE_ONLY"), "renown-") {
		runner.shots = renownShots(dir)
	}
	if strings.HasPrefix(os.Getenv("CAPTURE_ONLY"), "cf-6") {
		runner.shots = shipmentShots(filepath.Join(dir, "trial-saves"))
	}
	if strings.HasPrefix(os.Getenv("CAPTURE_ONLY"), "career-crew") {
		runner.shots = careerCrewShots()
	}
	if only := os.Getenv("CAPTURE_ONLY"); only != "" {
		if strings.HasPrefix(only, "fleet-payday") {
			runner.shots = paydayShots(filepath.Join(dir, "trial-saves"))
		}
		if strings.HasPrefix(only, "people-") {
			runner.shots = peopleShots()
		}
		if strings.HasPrefix(only, "prize-sale") {
			runner.shots = prizeSaleShots(filepath.Join(dir, "trial-saves"))
		}
		if strings.HasPrefix(only, "fleet-season") {
			runner.shots = seasonShots(filepath.Join(dir, "trial-saves"))
		}
		if strings.HasPrefix(only, "hunt-") {
			runner.shots = huntShots(filepath.Join(dir, "trial-saves"))
		}
		switch {
		case strings.HasPrefix(only, "freight-"):
			trial := func(save string, keys ...string) func(*GameState) {
				return func(gs *GameState) {
					gs.saves.dir = filepath.Join(dir, "trial-saves")
					if err := gs.openTrial("../../docs/plan/evidence/brig-" + save + ".sav"); err != nil {
						panic(err)
					}
					if save == "rival" {
						// Match TestCoastingReceipt's staged rescue balance.
						gs.debt = rescueDebt{Owed: 60}
					}
					for _, k := range keys {
						if k == "Restock" {
							press(gs, "M")
							gs.chooseGoods(slices.Index(economy.AllGoods, economy.GoodProvisions))
							gs.merchantQty = 4
							press(gs, "B", "Escape")
						} else if k == "Cross" {
							for i := 0; i < 800 && gs.course.Active; i++ {
								gs.processTick()
							}
						} else {
							press(gs, k)
						}
					}
				}
			}
			voyage := func(keys ...string) func(*GameState) { return trial("freight", keys...) }
			runner.shots = []shotSpec{
				{name: "freight-restock", setup: voyage("Enter", "R", "B", "Cross", "Enter", "R", "Restock", "N", "Cross", "Enter", "R")},
				{name: "freight-log", setup: voyage("Enter", "R", "B", "Cross", "Enter", "R", "N", "Cross", "Enter", "R", "G")},
				{name: "freight-debt", setup: trial("rival", "Enter", "C")},
				{name: "freight-debt-paid", setup: trial("rival", "Enter", "C", "B", "Cross", "Enter", "R")},
				{name: "freight-late", setup: trial("orla", "Enter", "C", "B", "Cross", "Enter", "R")},
				{name: "freight-1-quay", setup: voyage("Enter")},
				{name: "freight-2-choice", setup: voyage("Enter", "R")},
				{name: "freight-3-loaded", setup: voyage("Enter", "R", "B")},
				{name: "freight-4-first", setup: voyage("Enter", "R", "B", "Cross", "Enter")},
				{name: "freight-5-onward", setup: voyage("Enter", "R", "B", "Cross", "Enter", "R")},
				{name: "freight-6-last", setup: voyage("Enter", "R", "B", "Cross", "Enter", "R", "N", "Cross", "Enter")},
				{name: "freight-7-paid", setup: voyage("Enter", "R", "B", "Cross", "Enter", "R", "N", "Cross", "Enter", "R")},
				{name: "freight-9-local", setup: voyage("Enter", "R", "B", "Cross", "Enter", "R", "C")},
				{name: "freight-8-short", setup: voyage("Enter", "R", "A", "Cross", "Enter", "R")},
			}
		case strings.HasPrefix(only, "brig-"):
			trial := func(save string, keys ...string) func(*GameState) {
				return func(gs *GameState) {
					gs.saves.dir = filepath.Join(dir, "trial-saves")
					if err := gs.openTrial("../../docs/plan/evidence/brig-" + save + ".sav"); err != nil {
						panic(err)
					}
					press(gs, keys...)
				}
			}
			runner.shots = []shotSpec{
				{name: "brig-start", setup: trial("start", "Enter", "S", "V")},
				{name: "brig-waterfront", setup: func(gs *GameState) {
					trial("earned", "Enter")(gs)
					gs.dockFocus = dockPageShipwright
					gs.refreshActionBar()
				}},
				{name: "brig-yard", setup: trial("earned", "Enter", "S")},
				{name: "brig-offer", setup: trial("earned", "Enter", "V")},
				{name: "brig-confirm", setup: trial("earned", "Enter", "V", "E")},
				{name: "brig-bought", setup: trial("earned", "Enter", "V", "F", "Enter")},
				{name: "brig-pair", setup: func(gs *GameState) {
					trial("earned", "Enter", "V", "E", "Enter")(gs)
					gs.order.age += 60 // Let the escort hoist her pennant.
				}},
				{name: "brig-letter", setup: trial("earned", "Enter", "V", "E", "Enter", "Escape", "L")},
				{name: "brig-watch", setup: func(gs *GameState) {
					gs.saves.dir = filepath.Join(dir, "trial-saves")
					if err := gs.openTrial("../../docs/plan/evidence/career-fleet.sav"); err != nil {
						panic(err)
					}
					press(gs, "Y", "C", "Enter", "Enter", "V", "F")
				}},
				{name: "brig-guard", setup: trial("earned", "Enter", "V", "E", "Enter", "Escape", "J", "Y")},
				{name: "brig-hand", setup: trial("earned", "Enter", "V", "E", "Enter", "Escape", "J", "Y", "Right")},
				{name: "brig-flag", setup: trial("earned", "Enter", "V", "E", "Enter", "Escape", "J", "Y", "C")},
				{name: "brig-sale", setup: trial("earned", "Enter", "V", "F", "Enter", "X")},
				{name: "brig-shortfall", setup: func(gs *GameState) {
					trial("earned", "Enter", "V", "E", "Enter", "Escape", "J", "Y", "P", "Enter", "V", "J")(gs)
					for i := 0; i < 3500 && gs.course.Active; i++ {
						sailTick(gs)
					}
					press(gs, "Enter")
				}},
				{name: "brig-demand", setup: trial("challenge", "H")},
				{name: "brig-response", setup: trial("challenge", "H", "V")},
			}
		case strings.HasPrefix(only, "wp-8"):
			runner.shots = lineShots(filepath.Join(dir, "trial-saves"))
		case strings.HasPrefix(only, "shore-"):
			runner.shots = shoreShots(filepath.Join(dir, "trial-saves"))
		case strings.HasPrefix(only, "cf-1"):
			runner.shots = siegeShots(filepath.Join(dir, "trial-saves"))
			runner.shots = append(runner.shots, blockadeShots(filepath.Join(dir, "trial-saves"))...)
		case strings.HasPrefix(only, "cf-8"):
			runner.shots = settlementShots(filepath.Join(dir, "trial-saves"))
		case strings.HasPrefix(only, "cf-2"):
			runner.shots = pilotShots(filepath.Join(dir, "trial-saves"))
		}
		runner.shots = slices.DeleteFunc(runner.shots, func(s shotSpec) bool { return !strings.HasPrefix(s.name, only) })
	}
	ebiten.SetWindowSize(toolWindow())
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetWindowTitle("Pirate Wars Capture")
	opts := &ebiten.RunGameOptions{InitUnfocused: true}
	if err := ebiten.RunGameWithOptions(runner, opts); err != nil && err != ebiten.Termination {
		fmt.Fprintf(os.Stderr, "capture failed: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func tavernScene(gs, fresh *GameState, keys ...string) {
	*gs = *fresh
	for _, key := range append([]string{"Enter", "T"}, keys...) {
		gs.handleKeyPress(key)
	}
}

// quayCrew puts three officers ashore with one who won't take orders yet.
func quayCrew(gs, fresh *GameState, keys ...string) {
	*gs = *fresh
	c := &gs.company
	c.Officers = c.Officers[:1]
	for i, past := range []string{"Former smuggler", "Sailmaker"} {
		h := gs.recruits[slices.IndexFunc(gs.recruits[:], func(o officer) bool { return o.Background == past })]
		h.Post, h.XP = []assignment{gunner, bosun}[i], 2
		setTrust(&gs.company, &h, 3-3*i)
		c.Officers = append(c.Officers, h)
	}
	c.Officers[0].XP, c.Officers[0].FavorDone = 2, true
	setTrust(c, &c.Officers[0], 3)
	gs.hold.Gold = 27
	gs.hold.Cargo.Add(economy.GoodRum, 8)
	ViewType = world.ViewTypeMainMap
	for _, key := range append([]string{"Enter", "S", "L"}, keys...) {
		gs.handleKeyPress(key)
	}
}

// crewScene is a crew some way into a career, with somebody hurt, somebody
// lost and one officer away.
// warnShot runs one tick with the ship too short of gold and food.
func warnShot(gs *GameState, tick, gold, morale, food int) {
	gs.clock = economy.ClockAt(tick - 1)
	gs.hold.Gold, gs.stores.Morale, gs.stores.Food = gold, morale, food
	gs.processTick()
	gs.sceneAge = 1000
}

func crewScene(gs, fresh *GameState) {
	*gs = *fresh
	c := &gs.company
	for i, h := range gs.recruits[1:4] {
		h.Post = []assignment{bosun, firstMate, ""}[i]
		h.XP = 2 + i
		setTrust(&gs.company, &h, 2-2*i)
		c.Officers = append(c.Officers, h)
	}
	c.Officers[0].XP, c.Officers[0].FavorDone = 4, true
	c.Officers[2].Profile.Health = 60
	c.Away = c.Officers[3]
	c.Officers = c.Officers[:3]
	gs.fleet = tradeSloop{Port: gs.towns.GetTowns()[0].GetID(), Destination: gs.towns.GetTowns()[2].GetID(), Units: 5, Route: make([]common.Coordinates, 9)}
	gone := gs.recruits[6]
	c.Memorial = []memorialEntry{{Home: gone.Home, Share: gone.Share, Tick: 200, XP: 3, Age: gone.Profile.Age, Name: gone.Name, Background: gone.Background, Post: string(gunner), FavorDone: true}}
}

// shipShots follow one ship from her surrender to the quay.
func shipShots() []shotSpec {
	win := func(gs *GameState, hull ship.HullID) *npc.Npc {
		gs.beginBattleVoyage()
		foe := gs.quarry()
		gs.player.SetPos(common.Coordinates{X: 60, Y: 30})
		foe.SetPos(common.Coordinates{X: 61, Y: 30})
		n := foe.Passage()
		n.Vessel = ship.Ship{Hull: hull, H: 58, S: 41, G: 80}
		*foe = *npcFrom(gs, n)
		gs.duel = gs.newBattle(foe)
		s := gs.battleSetup(foe)
		r := rules.Result{EncounterID: s.EncounterID, Cause: rules.Surrendered}
		for i, p := range s.Ships {
			r.Ships[i] = rules.After{ShipID: p.ShipID, H: p.H, S: p.S, G: p.G, R: 50, Ready: p.Ready, Position: p.Position, Heading: p.Heading}
		}
		r.Ships[rules.B].Outcome = rules.Struck
		gs.settleBattle(r)
		gs.closeBattle()
		gs.turnPage()
		gs.sceneAge = 9999
		return gs.npcs.GetByID(gs.scene.Battle.Rival)
	}
	take := func(gs *GameState, hull ship.HullID) *prizeShip {
		p := gs.takeTrader(win(gs, hull))
		gs.scene = scene{}
		gs.openShips(p)
		gs.ships.clock = 3
		return p
	}
	dock := func(gs *GameState, p *prizeShip) {
		port := gs.towns.GetByID(p.Port)
		gs.player.SetPos(p.Route[len(p.Route)-1])
		for p.Order == toPort {
			gs.sailPrize(p)
		}
		gs.hold.Gold += 40
		gs.openDock(port)
		gs.openShips(p)
	}
	return []shotSpec{
		{name: "ships-prize", setup: func(gs *GameState) { win(gs, ship.Brig) }},
		{name: "stolen-1-yields", setup: func(gs *GameState) {
			foe := win(gs, ship.Brig)
			gs.scene = scene{}
			gs.hailShip(foe)
		}},
		{name: "ships-crossing", setup: func(gs *GameState) {
			take(gs, ship.Brig)
			gs.ships.boats = []longboat{{true, .2}, {true, .55}, {false, .4}}
		}},
		{name: "ships-company", setup: func(gs *GameState) { gs.keepCompany(take(gs, ship.Merchantman)) }},
		{name: "ships-muster", setup: func(gs *GameState) {
			gs.takeCommand(take(gs, ship.Brig))
			gs.closeShips()
			gs.openCrew()
			gs.openMuster()
		}},
		{name: "ships-quay", setup: func(gs *GameState) { dock(gs, take(gs, ship.Brig)) }},
		{name: "ships-dock", setup: func(gs *GameState) { dock(gs, take(gs, ship.Brig)); gs.closeShips() }},
		{name: "ships-sea", setup: func(gs *GameState) {
			gs.keepCompany(take(gs, ship.Merchantman))
			gs.closeShips()
		}},
		{name: "ships-chart", setup: func(gs *GameState) {
			take(gs, ship.Brig)
			gs.closeShips()
			for range 12 {
				gs.sailPrize(gs.prizes[0])
			}
			ViewType = world.ViewTypeMiniMap
		}},
	}
}

// brawlShots follow a mutiny from its first page to its last.
func brawlShots() []shotSpec {
	practice := func(pick int, seed uint32, done func(b *brawl) bool) func(*GameState) {
		return func(gs *GameState) {
			gs.practiseBrawl(pick)
			crew := practiceCrews[pick].crew
			crew.Leader, crew.Seed = "Pike", seed
			gs.brawl.fight = mutiny.New(crew)
			if done != nil {
				playBrawl(gs, ableCaptain, done)
			}
		}
	}
	after := func(secs float64) func(*brawl) bool { return func(b *brawl) bool { return b.fight.T >= secs } }
	rise := func(gs *GameState) {
		*gs = *newVoyage(gs.logger, 42)
		ViewType = world.ViewTypeMainMap
		gs.company.Officers[0].FavorDone = true
		setTrust(&gs.company, &gs.company.Officers[0], 3)
		gs.stores.Arrears, gs.stores.Morale = 30, 0
		gs.checkLoss()
	}
	return []shotSpec{
		{name: "brawl-00-practice", setup: practice(1, 1, nil)},
		{name: "brawl-01-rising", setup: rise},
		{name: "brawl-01-officer", setup: func(gs *GameState) {
			rise(gs)
			h := gs.recruits[2]
			setTrust(&gs.company, &h, -3)
			gs.company.Officers = append(gs.company.Officers, h)
			gs.beginBrawl()
		}},
		{name: "brawl-01-meeting", setup: func(gs *GameState) {
			rise(gs)
			gs.brawl, gs.stores.Morale = nil, 12
			gs.checkMutiny()
		}},
		{name: "brawl-01-meeting-full", setup: func(gs *GameState) {
			rise(gs)
			gs.brawl, gs.stores.Morale, gs.company.Hands = nil, 12, 45
			gs.checkMutiny()
		}},
		{name: "brawl-01-duel", setup: func(gs *GameState) { gs.beginDuel() }},
		{name: "brawl-02-start", setup: practice(1, 1, after(1))},
		{name: "brawl-03-early", setup: practice(0, 2, after(4))},
		{name: "brawl-04-blow", setup: practice(0, 3, func(b *brawl) bool { return b.fight.T > 2 && b.blockNow() })},
		{name: "brawl-05-open", setup: practice(1, 4, func(b *brawl) bool { return b.fight.T > 8 && b.openNear() })},
		{name: "brawl-06-haul", setup: practice(1, 5, func(b *brawl) bool { return b.hauling() && b.fight.Haul.Time > 1 })},
		{name: "brawl-07-helm", setup: practice(1, 6, func(b *brawl) bool { return b.fight.Pike.Move == mutiny.Helm })},
		{name: "brawl-08-last", setup: practice(1, 7, func(b *brawl) bool { return b.lastBlow() && b.fight.Pike.Wind > 0 })},
		{name: "brawl-09-won", setup: practice(1, 8, func(b *brawl) bool { return b.state == brawlEnding && b.age > .6 })},
		{name: "brawl-10-end", setup: practice(1, 8, func(b *brawl) bool { return b.state == brawlOver })},
		{name: "brawl-11-kept", setup: func(gs *GameState) { rise(gs); playBrawl(gs, ableCaptain, nil) }},
		{name: "brawl-12-lost", setup: func(gs *GameState) { rise(gs); playBrawl(gs, standStill, nil) }},
		{name: "brawl-13-loss", setup: func(gs *GameState) { rise(gs); playBrawl(gs, standStill, nil); gs.handleKeyPress("Enter") }},
	}
}

// beachShots follow an old ship ashore, and the people who live there after.
func beachShots() []shotSpec {
	bayChart().Paint(time.Minute)
	practice := func(seed uint32, able bool, then func(gs *GameState)) func(*GameState) {
		return func(gs *GameState) {
			gs.practiseBeach()
			gs.beach.seed = seed
			gs.beach.offer(gs, 0)
			if then != nil {
				gs.handleKeyPress("Enter")
				playBeach(gs, able, then)
			}
		}
	}
	visit := func(seed uint32, visits int, who beach.Who) func(*GameState) {
		return practice(seed, seed%2 == 1, func(gs *GameState) {
			for range visits {
				gs.handleKeyPress("B")
				gs.handleKeyPress("Enter")
			}
			if who != "" {
				walkTo(gs, who)
			}
		})
	}
	promise := func(gs *GameState) { gs.sceneAge = 1000; gs.chooseScene(0) }
	career := func(then func(*GameState)) func(*GameState) {
		return func(gs *GameState) {
			own, _ := besideBeach(new(testing.T), 42)
			*gs = *own
			then(gs)
		}
	}
	offBeach := func(gs *GameState) {
		promise(gs)
		site, _ := gs.markedBeach()
		sailTo(new(testing.T), gs, site)
	}
	return []shotSpec{
		{name: "beach-00-duel", setup: func(gs *GameState) { gs.beginDuel() }},
		{name: "beach-01-brief", setup: practice(1, true, nil)},
		{name: "beach-02-run-in", setup: func(gs *GameState) {
			practice(1, true, nil)(gs)
			gs.handleKeyPress("Enter")
			for range 60 * 4 {
				gs.beach.wheel = gs.beach.land.Pilot()
				gs.advanceBeach(60)
			}
		}},
		{name: "beach-03-near", setup: func(gs *GameState) {
			practice(1, true, nil)(gs)
			gs.handleKeyPress("Enter")
			for gs.beach.land.State == beach.Sailing {
				gs.beach.wheel = gs.beach.land.Pilot()
				gs.advanceBeach(60)
			}
		}},
		{name: "beach-04-raising", setup: func(gs *GameState) {
			practice(1, true, nil)(gs)
			gs.handleKeyPress("Enter")
			for gs.beach.state != beachRaising || gs.beach.age < 5 {
				gs.beach.wheel = gs.beach.land.Pilot()
				gs.advanceBeach(60)
			}
		}},
		{name: "beach-05-opening", setup: visit(1, 0, "")},
		{name: "beach-06-mags", setup: visit(1, 0, beach.Mags)},
		{name: "beach-07-party", setup: practice(1, true, func(gs *GameState) { lightFire(gs); walkTo(gs, beach.Nan) })},
		{name: "beach-08-months", setup: practice(1, true, func(gs *GameState) { gs.handleKeyPress("B") })},
		{name: "beach-09-first", setup: visit(1, 1, "")},
		{name: "beach-10-quarrel", setup: visit(1, 1, beach.Tobias)},
		{name: "beach-11-second", setup: visit(3, 2, "")},
		{name: "beach-12-later", setup: visit(3, 5, beach.Pip)},
		{name: "beach-13-cracked", setup: visit(2, 6, "")},
		{name: "beach-14-long", setup: visit(5, 9, beach.Ines)},
		{name: "beach-20-ask", setup: career(func(gs *GameState) { gs.sceneAge = 1000 })},
		{name: "beach-21-chart", setup: career(func(gs *GameState) { promise(gs); gs.handleKeyPress("M") })},
		{name: "beach-22-off", setup: career(offBeach)},
		{name: "beach-23-brief", setup: career(func(gs *GameState) { offBeach(gs); gs.handleKeyPress("Enter") })},
		{name: "beach-24-home", setup: career(func(gs *GameState) {
			offBeach(gs)
			gs.handleKeyPress("Enter")
			gs.handleKeyPress("Enter")
			playBeach(gs, true, nil)
			gs.handleKeyPress("B")
		})},
	}
}

// chaseShots follow a patrol from sighting to its way home, then customs in port.
func chaseShots() []shotSpec {
	step := func(gs *GameState, done func() bool) {
		sea := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
		tick := gs.sailingCfg.TickDuration().Seconds()
		for range 60 {
			gs.processTick()
			gs.world.Draw(sea, gs.ownAvatar(), gs.visibleNPCs(), ExamineData.GetFocusedEntity(), world.Motion{Reduced: true, Time: float64(gs.clock.CurrentTick()) * tick, TickSeconds: tick})
			gs.tickSightings()
			if done() {
				return
			}
		}
	}
	chase := func(flag string) func(*GameState) {
		return func(gs *GameState) {
			*gs = *newVoyage(gs.logger, 42)
			ViewType = world.ViewTypeMainMap
			gs.paused = false
			gs.player.SetPos(common.Coordinates{X: 60, Y: 30})
			gs.hold.Gold = 50
			gs.hold.Cargo.Add(economy.GoodRum, 5)
			i := factionIndex(flag)
			gs.changeStanding(flag, -60)
			gs.relations[i].Patrolled = true
			gs.cutter = newPatrol(common.Coordinates{X: 66, Y: 30}, common.Flags[i])
			step(gs, func() bool { return gs.cutter.ticks >= 3 })
		}
	}
	caught := func(flag string, choice int) func(*GameState) {
		return func(gs *GameState) {
			chase(flag)(gs)
			step(gs, gs.inScene)
			gs.sceneAge = 9999
			if choice >= 0 {
				gs.chooseScene(choice)
				gs.sceneAge = 9999
			}
		}
	}
	customs := func(flag string, choice int) func(*GameState) {
		return func(gs *GameState) {
			*gs = *newVoyage(gs.logger, 42)
			gs.dockTown = gs.customsPort(flag)
			gs.player.SetPos(gs.dockTown.GetPos())
			gs.hold.Gold = 50
			gs.hold.Cargo.Add(gs.dockTown.Industry().Demand, contrabandLot)
			gs.caughtByCustoms(false)
			gs.sceneAge = 9999
			if choice >= 0 {
				gs.chooseScene(choice)
				gs.sceneAge = 9999
			}
		}
	}
	return []shotSpec{
		{name: "chase-1-closing", setup: chase("English")},
		{name: "chase-2-french", setup: caught("French", -1)},
		{name: "chase-2-english", setup: caught("English", -1)},
		{name: "chase-2-dutch", setup: caught("Dutch", -1)},
		{name: "chase-2-spanish", setup: caught("Spanish", -1)},
		{name: "chase-2-pirate", setup: caught("Pirate", -1)},
		{name: "chase-3-yielded", setup: caught("English", 0)},
		{name: "chase-3-fight", setup: caught("English", 1)},
		{name: "chase-4-leaving", setup: func(gs *GameState) {
			caught("English", 0)(gs)
			gs.turnPage()
			gs.togglePause()
			gs.notice = notice{}
			step(gs, func() bool { return gs.cutter == nil || gs.cutter.ticks >= 10 })
		}},
		{name: "customs-1-caught", setup: customs("Spanish", -1)},
		{name: "customs-2-fined", setup: customs("Spanish", 0)},
		{name: "customs-2-bribed", setup: customs("English", 1)},
		{name: "customs-3-merchant", setup: func(gs *GameState) {
			customs("English", -1)(gs)
			gs.scene = scene{}
			gs.pastCustoms = false
			gs.hold.Cargo.Add(economy.GoodRum, 8)
			gs.hold.Cargo.SetStolen(economy.GoodRum, 6)
			gs.hold.Cargo.SetStolen(gs.dockTown.Industry().Demand, 3)
			gs.merchantQty = 2
			gs.dockPage = dockPageMerchant
			ViewType = world.ViewTypeDock
		}},
		{name: "customs-4-stolen", setup: func(gs *GameState) {
			customs("French", -1)(gs)
			gs.hold.Cargo.Add(economy.GoodRum, 8)
			gs.hold.Cargo.SetStolen(economy.GoodRum, 6)
			gs.caughtByCustoms(true)
			gs.sceneAge = 9999
		}},
	}
}

// plunderShots sink a crippled brig with real broadsides, then go back for what
// she left.
func plunderShots() []shotSpec {
	sink := func(gs *GameState, at common.Coordinates) {
		gs.beginBattleVoyage()
		foe := gs.quarry()
		gs.player.SetPos(at)
		foe.SetPos(common.Coordinates{X: at.X + 1, Y: at.Y})
		n := foe.Passage()
		n.Vessel = ship.Ship{Hull: ship.Brig, H: 1, S: 1, G: 1}
		*foe = *npcFrom(gs, n)
		gs.duel = gs.newBattle(foe)
		for range 60 * 240 {
			if gs.duel.fight.Done() {
				return
			}
			gs.duel.trigger()
			gs.advanceDuel(60)
		}
		panic("she never sank")
	}
	leave := func(gs *GameState) {
		gs.closeBattle()
		gs.advanceTravel(60)
		gs.paused = false
	}
	shoal, deep := common.Coordinates{X: 60, Y: 30}, common.Coordinates{X: 60, Y: 30}
	probe := newVoyage(zap.NewNop().Sugar(), 42)
	for i := range common.WorldRows * common.WorldCols {
		at, all := common.Coordinates{X: i % common.WorldCols, Y: i / common.WorldCols}, true
		for d := range 25 {
			p := common.Coordinates{X: at.X + d%5 - 1, Y: at.Y + d/5 - 2}
			all = all && common.Inbounds(p) && probe.world.InOcean(p) && probe.world.GetPositionType(p) == common.TerrainTypeShallowWater
		}
		if all {
			shoal = at
			break
		}
	}
	for probe.shoalWater(deep) || probe.shoalWater(common.Coordinates{X: deep.X + 3, Y: deep.Y}) {
		deep.X++
	}
	shots := []shotSpec{}
	for i, name := range []string{"shoal", "deep"} {
		at := []common.Coordinates{shoal, deep}[i]
		shots = append(shots,
			shotSpec{name: "plunder-" + name + "-1-sunk", setup: func(gs *GameState) { sink(gs, at) }},
			shotSpec{name: "plunder-" + name + "-2-after", setup: func(gs *GameState) { sink(gs, at); leave(gs) }},
			shotSpec{name: "plunder-" + name + "-3-chart", setup: func(gs *GameState) { sink(gs, at); leave(gs); gs.notice = notice{}; ViewType = world.ViewTypeMiniMap }},
			shotSpec{name: "plunder-" + name + "-4-taken", setup: func(gs *GameState) {
				sink(gs, at)
				leave(gs)
				if at := gs.sunk[0]; at.Adrift {
					gs.player.SetSail(sailing.SailFurled)
					gs.player.SetPos(at.Pos)
					gs.worldTick()
				} else {
					gs.player.SetPos(at.Pos)
					gs.handleKeyPress("3")
					gs.handleKeyPress("Enter")
				}
			}})
	}
	return shots
}

func npcFrom(gs *GameState, p npc.Passage) *npc.Npc {
	ns, ok := npc.Restore([]npc.Passage{p}, gs.towns, gs.logger, rand.New(gs.traderSource), gs.world.IsPassableByBoat)
	if !ok {
		panic("no such trader")
	}
	return ns.GetByID(p.Ship.ID)
}

func TestCaptureDummy(t *testing.T) {}
