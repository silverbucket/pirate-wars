//go:build play

package game

import (
	"fmt"
	"image"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"go.uber.org/zap"
)

// Play the real game loop in a real window from a written list of steps and
// keep pictures. Saves go to a temporary folder, never to yours. Add
// WINDOW=1920x1080 to try another window. Example:
//
//	PLAY="B O shot:start fight wait:60 shot:end Enter wait:200 shot:scene" PLAY_DIR=/tmp/shots go test -tags play -run TestPlay ./internal/game
//
// Steps are a key name, wait:frames, ticks:n of the sailing
// clock, until:scene, fight, land, click:x,y, meet:dx,dy to bring a merchant that
// many tiles away, volume:x to hear the game and print what it plays,
// raid:i to stand laden five tiles downwind of
// pirate i (0 is Crane) with the hull they look for,
// call:kind to lie off a port with a yard (0), an old hand (1) or an ear (2),
// loyal for three trusting officers, bounty to put a price on the nearest
// sail, wanted to make an enemy of the nearest port, so its
// patrol comes out, smuggle to lie off a customs port with a lot it wants,
// stolen to mark all your cargo stolen, or
// shot:name.
type playthrough struct {
	*GameState
	steps      []string
	dir        string
	wait, idle int
	from, met  int
	asked      int
	shot       string
	speaker    *speaker
	heard      string
}

// listen plays the game's sound although its window stays in the background.
func (p *playthrough) listen() {
	if p.speaker == nil {
		return
	}
	before := maps.Clone(p.speaker.last)
	p.sound = p.speaker
	p.playSound(ebiten.TPS(), true)
	p.sound = nil
	at := p.speaker.now.Round(100 * time.Millisecond)
	for name, take := range p.speaker.last {
		if before[name] != take {
			fmt.Printf("%8v  %s-%d\n", at, name, take)
		}
	}
	var on []string
	for name, l := range p.speaker.loops {
		if l.player.IsPlaying() {
			on = append(on, name)
		}
	}
	slices.Sort(on)
	if now := strings.Join(on, " + "); now != p.heard {
		p.heard = now
		fmt.Printf("%8v  [%s]\n", at, now)
	}
}

func (p *playthrough) Update() error {
	if err := p.GameState.Update(); err != nil {
		return err
	}
	p.listen()
	if p.shot != "" {
		return nil
	}
	if p.wait > 0 {
		p.wait--
		return nil
	}
	if len(p.steps) == 0 {
		return ebiten.Termination
	}
	step := p.steps[0]
	verb, arg, _ := strings.Cut(step, ":")
	switch verb {
	case "wait":
		fmt.Sscan(arg, &p.wait)
	case "ticks":
		var n int
		fmt.Sscan(arg, &n)
		if p.idle == 0 {
			p.from = p.clock.CurrentTick()
		}
		if p.idle++; p.clock.CurrentTick() < p.from+n && p.idle < 3600 {
			return nil
		}
		p.idle = 0
	case "fight": // An able captain takes the helm until it ends.
		if d := p.duel; d != nil && !d.fight.Done() {
			d.paused, d.asking = false, false
			if p.asked != d.now.Step+1 { // once a step, or the helm order is lost
				p.asked, d.orders = d.now.Step+1, d.fight.Decide(rules.A)
			}
			return nil
		}
	case "land": // A careful captain brings her onto the beach.
		if b := p.beach; b != nil && b.state == beachRunIn {
			b.paused, b.wheel = false, b.land.Pilot()
			p.advanceBeach(ebiten.TPS())
			b.paused = b.state == beachRunIn // the game itself mustn't move her too
			return nil
		}
	case "until":
		if p.idle++; ViewType != world.ViewTypeScene && p.idle < 3600 {
			return nil
		}
		p.idle = 0
	case "click":
		var x, y int
		fmt.Sscanf(arg, "%d,%d", &x, &y)
		p.tap(x, y)
	case "meet":
		var dx, dy int
		fmt.Sscanf(arg, "%d,%d", &dx, &dy)
		at := p.player.GetPos()
		at.X, at.Y = at.X+dx, at.Y+dy
		p.npcs.GetList()[p.met].SetPos(at)
		p.met++
	case "loyal": // Two more officers, and everybody would follow you anywhere.
		p.company.Officers = append(p.company.Officers, p.recruits[0], p.recruits[1])
		for i := range p.company.Officers {
			p.company.hero(i).XP = 2
			setTrust(&p.company, p.company.hero(i), 3)
		}
		p.company.Officers[1].Post, p.company.Officers[2].Post = gunner, bosun
	case "raid":
		var i int
		fmt.Sscan(arg, &i)
		if p.pirates[i].Way == prefersWeak {
			p.flagship.H = 40
		}
		from, taken := p.pirates[i].Ship.GetPos(), p.buildOccupancy()
		for d := range common.Facing(8) {
			at := from
			for range 5 {
				at = common.AddDirection(at, common.FacingToDelta((p.wind.Facing+d)%8))
			}
			if p.world.InOcean(at) && p.openWater(from, at) && !p.sheltered(at) && !taken.IsOccupied(at, "") {
				p.player.SetPos(at)
				p.hold.Cargo.Set(economy.GoodRum, 12)
				break
			}
		}
	case "call":
		var kind specialKind
		fmt.Sscan(arg, &kind)
		ports := p.towns.GetTowns()
		for i := range ports {
			if s := p.special(ports[i].GetID()); s != nil && s.Kind == kind {
				layAlongside(p.GameState, &ports[i])
			}
		}
	case "volume":
		fmt.Sscan(arg, &volumes[0].gain)
		if p.speaker == nil { // The sound device opens only once.
			var err error
			if p.speaker, err = newSpeaker(); err != nil {
				return err
			}
		}
	case "wanted":
		ports := p.towns.GetTowns()
		near := &ports[0]
		for i := range ports {
			if buoyDistance(&ports[i], p.player.GetPos()) < buoyDistance(near, p.player.GetPos()) {
				near = &ports[i]
			}
		}
		p.changeStanding(near.GetFlag(), -60)
	case "league": // league:60 lies off the nearest league port with that standing.
		var score int
		fmt.Sscan(arg, &score)
		port := p.leaguePorts()[0]
		layAlongside(p.GameState, port)
		p.changeStanding("Pirate", score-p.standing("Pirate").Score)
	case "hunter": // hunter:days,dx,dy gives that port word of a hunter.
		var days, dx, dy int
		fmt.Sscanf(arg, "%d,%d,%d", &days, &dx, &dy)
		port := p.leaguePorts()[0]
		p.hearOfHunter(port, days, common.Coordinates{X: dx, Y: dy})
	case "stolen":
		for _, g := range economy.AllGoods {
			p.hold.Cargo.SetStolen(g, p.hold.Cargo.Amount(g))
		}
	case "smuggle":
		port := p.customsPort("English")
		layAlongside(p.GameState, port)
		p.hold.Cargo.Add(port.Industry().Demand, contrabandLot)
	case "bounty":
		p.bounty = bounty{Ship: p.sighted.sails[0].id}
	case "shot":
		p.shot = arg
	default:
		p.handleKeyPress(step)
	}
	p.steps = p.steps[1:]
	return nil
}

func (p *playthrough) Draw(screen *ebiten.Image) {
	p.GameState.Draw(screen)
	if p.shot == "" {
		return
	}
	b := screen.Bounds()
	img := image.NewRGBA(b)
	screen.ReadPixels(img.Pix)
	path := filepath.Join(p.dir, p.shot+".png")
	if f, err := os.Create(path); err == nil {
		err = png.Encode(f, img)
		f.Close()
		fmt.Println(path, err)
	}
	p.shot = ""
}

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	home := os.Getenv("PLAY_HOME") // Set it to carry careers over to another run.
	if home == "" {
		var err error
		if home, err = os.MkdirTemp("", "pirate-wars-play"); err != nil {
			panic(err)
		}
	}
	for _, env := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		os.Setenv(env, home)
	}
	dir := os.Getenv("PLAY_DIR")
	if dir == "" {
		dir = home
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeTitle
	// PLAY_SEED starts at the first quay of another chart, with a navigator.
	var seed uint64
	if _, err := fmt.Sscan(os.Getenv("PLAY_SEED"), &seed); err == nil {
		gs = newVoyage(zap.NewNop().Sugar(), seed)
		gs.company.Officers[0].XP = 1
		ViewType = world.ViewTypeMainMap
	}
	// PLAY_MONTHS lets the sea trade that long before you come aboard.
	var months int
	fmt.Sscan(os.Getenv("PLAY_MONTHS"), &months)
	gs.months.remaining = 1
	for range months * economy.TicksPerMonth {
		gs.calendarAndMarkets()
		gs.resolveSailingTick()
	}
	gs.months.remaining = 0
	gs.settings.ReducedMotion = os.Getenv("PLAY_STILL") != ""
	gs.saves.dir = filepath.Join(home, "pirate-wars")
	gs.refreshCareers()
	gs.refreshActionBar()
	ebiten.SetWindowSize(toolWindow())
	ebiten.SetScreenClearedEveryFrame(false)
	game := &playthrough{GameState: gs, steps: strings.Fields(os.Getenv("PLAY")), dir: dir, wait: 5}
	if err := ebiten.RunGameWithOptions(game, &ebiten.RunGameOptions{InitUnfocused: true}); err != nil {
		panic(err)
	}
	os.Exit(0)
}

func TestPlay(t *testing.T) {}
