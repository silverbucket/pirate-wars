package world

import (
	_ "embed"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed ocean.kage
var oceanSource []byte

// Reuse a single viewport texture. Terrain goes through the water pass
// before trees, ships, wildlife and UI, so their colours stay untouched.
type oceanSurface struct {
	terrain           *ebiten.Image
	shader            *ebiten.Shader
	time, phase, x, y float64
	windX, windY      float64
	initialized       bool
}

func (s *oceanSurface) begin(bounds image.Rectangle) *ebiten.Image {
	if s.shader == nil {
		shader, err := ebiten.NewShader(oceanSource)
		if err != nil {
			panic(err)
		}
		s.shader = shader
	}
	if s.terrain == nil || s.terrain.Bounds().Size() != bounds.Size() {
		if s.terrain != nil {
			s.terrain.Deallocate()
		}
		s.terrain = ebiten.NewImage(bounds.Dx(), bounds.Dy())
	}
	return s.terrain
}

func (s *oceanSurface) draw(dst *ebiten.Image, cx, cy float64, m Motion) Motion {
	// Keep wildlife and waves near real time during accelerated travel.
	dt := clamp((m.Time-s.time)*min(1., 1.5/float64(max(1, m.TravelRate))), 0, .25)
	// Ease weather changes without rotating the map under the camera.
	gustWind := [2]float32{float32(m.WindX), float32(m.WindY)}
	wx, wy := m.WindX*m.Breeze, m.WindY*m.Breeze
	if !s.initialized {
		s.windX, s.windY = wx, wy
		s.initialized = true
	}
	ease := 1 - math.Exp(-dt/.42)
	s.windX += (wx - s.windX) * ease
	s.windY += (wy - s.windY) * ease
	m.Breeze = math.Hypot(s.windX, s.windY)
	if m.Breeze > .001 {
		m.WindX, m.WindY = s.windX/m.Breeze, s.windY/m.Breeze
	}
	s.time = m.Time
	s.phase += dt
	m.Time = s.phase
	s.x += dt * m.WindX * m.Breeze * 29
	s.y += dt * m.WindY * m.Breeze * 29
	gust := 0.
	if m.ShiftAge > 0 && m.ShiftAge < 3 {
		gust = math.Sin(math.Pi * m.ShiftAge / 3)
	}
	var op ebiten.DrawRectShaderOptions
	op.Images[0] = s.terrain
	op.Uniforms = map[string]any{
		"GustWind": gustWind,
		"Gust":     float32(gust),
		"Camera":   [2]float32{float32(cx), float32(cy)},
		"Wind":     [2]float32{float32(m.WindX), float32(m.WindY)},
		"Drift":    [2]float32{float32(s.x), float32(s.y)},
		"Time":     float32(m.Time), "Breeze": float32(m.Breeze),
	}
	dst.DrawRectShader(dst.Bounds().Dx(), dst.Bounds().Dy(), s.shader, &op)
	return m
}
