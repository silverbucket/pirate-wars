package game

import (
	"image"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"

	"go.uber.org/zap"
)

// A mark on the chart that lies is worse than none. Inside an open port's edge
// its warships must answer. Outside a closed port's edge nobody may chase you.
func TestPortEdgesKeepTheirPromise(t *testing.T) {
	keepView(t)
	for seed := uint64(1); seed <= 4; seed++ {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		ports := gs.towns.GetTowns()
		for i := range ports {
			p := &ports[i]
			f, c, open := factionIndex(p.GetFlag()), p.GetPos(), gs.warshipReach(p)
			if (open == 0) != (p.GetFlag() == "Pirate") {
				t.Fatalf("seed %d: open %s port reaches %v", seed, p.GetFlag(), open)
			}
			gs.relations[f].Score = hostileScore
			closed := gs.warshipReach(p)
			for x := c.X - 13; x <= c.X+13; x++ {
				for y := c.Y - 13; y <= c.Y+13; y++ {
					at := common.Coordinates{X: x, Y: y}
					if !common.Inbounds(at) {
						continue
					}
					if far := cutterRange(c, at); far <= open && tilesApart(c, at) > stationLimit {
						t.Fatalf("seed %d: %s does not defend %v inside its edge", seed, p.GetName(), at)
					} else if gs.player.SetPos(at); far > closed && gs.petitionPort() == p {
						t.Fatalf("seed %d: %s challenges you at %v outside its edge", seed, p.GetName(), at)
					}
				}
			}
			gs.relations[f].Score = 0
		}
	}
}

// Thirty ports crowd the chart. No name may run into another or off the edge.
func TestPortNamesStayApart(t *testing.T) {
	keepView(t)
	for seed := uint64(1); seed <= 40; seed++ {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		for _, chart := range []image.Rectangle{gs.chartWaterBounds(), quayTrip} {
			var dots []image.Point
			var names []string
			for _, p := range gs.towns.GetTowns() {
				dots, names = append(dots, gs.chartPoint(chart, p.GetPos())), append(names, p.GetName())
			}
			f := gfx.FaceSmall()
			if chart == quayTrip {
				f = gfx.FaceHeading()
			}
			spots := placePortNames(chart, dots, names, f)
			for i, r := range spots {
				if r.Empty() || !r.In(chart) {
					t.Errorf("seed %d: %s at %v leaves the chart %v", seed, names[i], r, chart)
				}
				for j := range i {
					if r.Overlaps(spots[j]) {
						t.Errorf("seed %d: %s runs into %s", seed, names[i], names[j])
					}
				}
			}
		}
	}
}
