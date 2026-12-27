package world

import (
	"math"
	"testing"

	"pirate-wars/internal/common"
)

func TestRepeatedTurnsFollowBow(t *testing.T) {
	for _, speed := range []float64{.055, .33, .68} {
		w := &MapView{}
		ship := &stubShip{id: "turn", pos: common.Coordinates{X: 400, Y: 400}, speed: speed}
		h := &HelmMotion{ID: ship.id}
		m := Motion{Helm: h, TickSeconds: .25, WindX: 1, Breeze: 1}
		prev := w.visualPos(ship, m)
		var worst, sum, furthest float64
		// Integrate a reference track directly in world coordinates.
		// Change tack repeatedly, then sail straight after release.
		x, y := 400., 400.
		for frame := 1; frame <= 1500; frame++ {
			if frame > 60 && frame < 1260 {
				sign := 1.
				if frame%360 > 220 {
					sign = -1
				}
				h.Bearing += sign * math.Pi / 128
			}
			m.Time = float64(frame) / 60
			if frame%15 == 0 {
				dx, dy := math.Sincos(h.Bearing)
				scale := speed / max(math.Abs(dx), math.Abs(dy))
				x += dx * scale
				y -= dy * scale
				ship.pos = common.Coordinates{X: int(math.Round(x)), Y: int(math.Round(y))}
				h.ErrorX = x - float64(ship.pos.X)
				h.ErrorY = y - float64(ship.pos.Y)
			}
			h.Progress = (float64(frame%15)/15 - 1) * speed
			v := w.visualPos(ship, m)
			dx, dy := v.x-prev.x, v.y-prev.y
			forward := prev.heading + arc(prev.heading, v.heading)*.5
			slip := math.Abs(arc(forward, math.Atan2(dx, -dy))) * 180 / math.Pi
			worst = max(worst, slip)
			sum += slip

			furthest = max(furthest, math.Hypot(v.x-x, v.y-y))
			prev = v
		}
		t.Logf("speed %.3f, worst slip %.2f°, mean %.2f°, max track error %.2f", speed, worst, sum/1500, furthest)
		if worst > 2.001 || furthest > 1.1 {
			t.Fatal("hull slid across or left the simulated track")
		}
	}
}
