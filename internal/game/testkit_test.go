package game

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"

	"go.uber.org/zap"
)

func at(x, y int) common.Coordinates { return common.Coordinates{X: x, Y: y} }

var chartKey = map[rune]common.TerrainType{
	'~': common.TerrainTypeDeepWater,
	'-': common.TerrainTypeOpenWater,
	':': common.TerrainTypeShallowWater,
	'=': common.TerrainTypeBeach,
	'#': common.TerrainTypeRock,
}

// oldSea opens a voyage on chart 3, which careers under way still sail. Use it
// for a passage scripted around one coast. Everything else belongs on newVoyage.
func oldSea(seed uint64) *GameState {
	return voyageOn(zap.NewNop().Sugar(), seed, common.SmallSea, nil)
}

// testChart opens a voyage on a drawn chart instead of a generated one. The top
// left character is tile (0,0) and everything outside the drawing is rock.
//
//	~ deep   - open   : shallow   = beach   # rock
//	P the player   T a trader   1-9 ports, in order
//
// Ships stand in deep water. Traders have empty holds and shuttle between the
// first two ports, so moving them needs two. The sea has no wrecks.
func testChart(t testing.TB, rows ...string) *GameState {
	t.Helper()
	gs := oldSea(42)
	gs.pirate, gs.pirates, gs.zones = nil, nil, nil // The drawing supplies all traffic and replaces the coast.
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			gs.world.SetPositionType(at(x, y), common.TerrainTypeRock)
		}
	}
	var player *common.Coordinates
	var traders []common.Coordinates
	ports := map[rune]common.Coordinates{}
	for y, row := range rows {
		if len(row) != len(rows[0]) {
			t.Fatalf("chart row %d is %d wide, want %d", y, len(row), len(rows[0]))
		}
		for x, mark := range row {
			pos := at(x, y)
			terrain, ok := chartKey[mark]
			_, taken := ports[mark]
			switch {
			case ok:
			case mark == 'P' && player == nil:
				player = &pos
			case mark == 'T':
				traders = append(traders, pos)
			case mark >= '1' && mark <= '9' && !taken:
				ports[mark] = pos
				terrain = common.TerrainTypeRock
			default:
				t.Fatalf("chart has an unknown or repeated %q at %v", mark, pos)
			}
			gs.world.SetPositionType(pos, terrain)
		}
	}
	if player == nil {
		t.Fatal("chart has no player")
	}
	gs.player.SetPos(*player)
	gs.player.ClearMovedFlag()
	gs.wrecks = nil

	var towns []town.Town
	for mark := '1'; mark <= '9'; mark++ {
		if pos, ok := ports[mark]; ok {
			towns = append(towns, town.NewChartedTownForTest(pos, gs.world, gs.economyCfg))
		}
	}
	gs.towns = town.TestTownsWith(towns...)
	var ships []npc.Npc
	for _, pos := range traders {
		if len(towns) == 0 {
			t.Fatal("a trader needs a port")
		}
		ships = append(ships, npc.NewForTest(pos, towns[0], towns[min(1, len(towns)-1)]))
	}
	gs.npcs = npc.TestNpcsWith(ships...)
	return gs
}

// findPort returns the first port a test can use. Ask for what the test is
// about, never for a name or a coordinate, so a new sea can't break it.
func findPort(t testing.TB, gs *GameState, want string, ok func(*town.Town) bool) *town.Town {
	t.Helper()
	ports := gs.towns.GetTowns()
	for i := range ports {
		if ok(&ports[i]) {
			return &ports[i]
		}
	}
	t.Fatalf("seed %d has no port with %s", gs.seed, want)
	return nil
}

// findShip is findPort for traders.
func findShip(t testing.TB, gs *GameState, want string, ok func(*npc.Npc) bool) *npc.Npc {
	t.Helper()
	ships := gs.npcs.GetList()
	for i := range ships {
		if ok(&ships[i]) {
			return &ships[i]
		}
	}
	t.Fatalf("seed %d has no ship with %s", gs.seed, want)
	return nil
}

// chartHash covers what older saves rebuild from their seed: land, ports and the
// traders' starting tiles and routes.
func chartHash(gs *GameState) string {
	h := sha256.New()
	side := gs.world.Sea().Side
	for x := range side {
		row := make([]byte, side)
		for y := range row {
			row[y] = byte(gs.world.GetPositionType(at(x, y)))
		}
		h.Write(row)
	}
	for _, p := range gs.towns.GetTowns() {
		fmt.Fprintln(h, p.GetID(), p.GetName(), p.GetPositions())
	}
	for _, n := range gs.npcs.GetList() {
		// Keep the original spawn coordinate encoding independent of ship IDs.
		fmt.Fprintln(h, "s"+common.GenID(n.GetPos()), n.Passage().Destination)
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

var heard int // Warnings answered by sailTick.

// sailTick is a tick for a captain who hears the crew's warnings and sails on.
func sailTick(gs *GameState) {
	gs.processTick()
	if gs.scene.Kind == crewWarning {
		heard++
		gs.sceneAge = gs.currentScenePage().revealed()
		gs.chooseScene(1)
	}
}

// setTrust gives an officer a history of paydays on top of what you did for
// them. One kept payday is worth ten.
func setTrust(c *shipCompany, h *officer, paydays int) {
	p := c.who(h)
	if p == nil {
		p = c.enlist(h)
	}
	p.Regard = 10*paydays + h.kindRegard(c.Command.ID)
}
