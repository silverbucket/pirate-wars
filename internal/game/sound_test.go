package game

import (
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"math"
	"strings"
	"testing"

	"pirate-wars/assets"
	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Play each loop past its join, twice, through the game's own decoder. What
// follows the join must match what follows the start.
func TestLoopsJoinWithoutASeam(t *testing.T) {
	s, err := newSpeaker()
	if err != nil {
		t.Fatal(err)
	}
	for name, frames := range s.lengths {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src, err := openLoop(loopFile(name), frames)
			if err != nil {
				t.Fatal(err)
			}
			const window = audioRate / 5
			at := func(frame int64) []float64 {
				if _, err := src.Seek(frame*4, io.SeekStart); err != nil {
					t.Fatal(err)
				}
				raw := make([]byte, window*4)
				if _, err := io.ReadFull(src, raw); err != nil {
					t.Fatal(err)
				}
				out := make([]float64, window)
				for i := range out {
					out[i] = float64(int16(binary.LittleEndian.Uint16(raw[4*i:]))) / 32768
				}
				return out
			}
			first := at(loopLead)
			// Start short of the join so that the loop itself has to cross it.
			joined := append(at(loopLead+frames-window), make([]float64, window)...)
			raw := make([]byte, window*4)
			if _, err := io.ReadFull(src, raw); err != nil {
				t.Fatal(err)
			}
			for i := range window {
				joined[window+i] = float64(int16(binary.LittleEndian.Uint16(raw[4*i:]))) / 32768
			}
			var off, power, rough float64
			for i, v := range first {
				off += (joined[window+i] - v) * (joined[window+i] - v)
				power += v * v
				if i > 0 {
					rough = max(rough, math.Abs(v-first[i-1]), math.Abs(joined[i]-joined[i-1]))
				}
			}
			if db := 10 * math.Log10(off/power); db > -20 {
				t.Errorf("after the join the loop is %.0f dB from its start", db)
			}
			if jump := math.Abs(joined[window] - joined[window-1]); jump > rough {
				t.Errorf("the join jumps by %.4f, the sound around it by %.4f", jump, rough)
			}
		})
	}
}

// Every sound the game can ask for has a file, and every file is asked for.
func TestSoundsMatchTheirFiles(t *testing.T) {
	s, err := newSpeaker()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, name := range []string{"title", "set-sail", "tavern", "chase", "battle", "victory", "lost-ship", "treasure", "retirement"} {
		want["music/"+name] = true
	}
	for _, flag := range common.Flags {
		want["music/"+townSongs[flag.Name]] = true
	}
	want["effects/sea"], want["effects/harbour"], want["effects/crowd"] = true, true, true
	if len(want) != len(s.lengths) {
		t.Errorf("%d loops have lengths, want %d", len(s.lengths), len(want))
	}
	for name, takes := range effectTakes {
		for i := range takes {
			want[fmt.Sprintf("effects/%s-%d", name, i+1)] = true
		}
	}
	for name := range want {
		if clip, err := openClip(name); err != nil {
			t.Error(err)
		} else if clip.SampleRate() != audioRate {
			t.Errorf("%s is at %d Hz", name, clip.SampleRate())
		}
	}
	_ = fs.WalkDir(assets.Audio, ".", func(path string, d fs.DirEntry, err error) error {
		name, isClip := strings.CutSuffix(strings.TrimPrefix(path, "audio/"), ".mp3")
		if isClip && !want[name] {
			t.Errorf("nothing plays %s", path)
		}
		return err
	})
}

// Every single sound must stand clear of the music and the bed it lands on,
// in the range small speakers can play, even at its quietest.
func TestSingleSoundsAreHeardOverTheMusic(t *testing.T) {
	// loudness gives the power from 500 Hz to 6 kHz: the average, and the
	// loudest tenth of a second.
	loudness := func(name string) (mean, top float64) {
		clip, err := openClip(name)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(clip)
		if err != nil {
			t.Fatal(err)
		}
		const window = audioRate / 10
		low, high := 1-math.Exp(-2*math.Pi*500/audioRate), 1-math.Exp(-2*math.Pi*6000/audioRate)
		var a, b, c, sum, total float64
		frames := len(raw) / 4
		for i := range frames {
			l, r := int16(binary.LittleEndian.Uint16(raw[4*i:])), int16(binary.LittleEndian.Uint16(raw[4*i+2:]))
			x := (float64(l) + float64(r)) / 65536
			a += high * (x - a)
			b += low * (a - b)
			c += low * (a - b - c)
			sum += (a - b - c) * (a - b - c)
			if i%window == window-1 {
				top, total, sum = max(top, sum/window), total+sum, 0
			}
		}
		return total / float64(frames), top
	}
	places := []soundscape{
		onWater("set-sail", 0.7, timbers), onWater("battle", 0.8, timbers), onWater("chase", 0.7, timbers), onWater("title", 0.5),
		onWater("victory", 0.4), onWater("lost-ship", 0.4),
		{"retirement", "harbour", 0.6, harbourNoise},
		{"tavern", "crowd", 0.55, tavernNoise},
	}
	for _, flag := range common.Flags {
		places = append(places, inTown(flag.Name))
	}
	for _, place := range places {
		t.Run(place.music, func(t *testing.T) {
			t.Parallel()
			music, _ := loudness(loopFile(place.music))
			music *= musicGain * musicGain
			bed := 0.0
			if place.bed != "" {
				bed, _ = loudness(loopFile(place.bed))
				bed *= place.bedGain * place.bedGain
				t.Logf("%s is %.1f dB against the music", place.bed, 10*math.Log10(bed/music))
			}
			for _, c := range place.chatter {
				if c.name == "swell" {
					continue // Part of the sea, not a sound on top of it.
				}
				want := 2.0
				if c.name == "creak" || c.name == "mug" {
					want = -2 // Its knocks are sharp enough to carry. Set by the owner's ear.
				}
				for take := range effectTakes[c.name] {
					_, top := loudness(fmt.Sprintf("effects/%s-%d", c.name, take+1))
					gain := c.gain * quietest
					db := 10 * math.Log10(top*gain*gain/(music+bed))
					t.Logf("%s-%d: %+.1f dB", c.name, take+1, db)
					if db < want {
						t.Errorf("%s-%d is %+.1f dB against what it lands on, want at least %+.0f", c.name, take+1, db, want)
					}
				}
			}
		})
	}
}

func TestSoundFollowsTheVoyage(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	hear := func(view int) soundscape {
		t.Helper()
		ViewType = view
		s, ok := gs.soundscape()
		if !ok {
			t.Fatalf("view %d has no sound of its own", view)
		}
		return s
	}
	has := func(s soundscape, name string) bool {
		for _, c := range s.chatter {
			if c.name == name {
				return true
			}
		}
		return false
	}
	if s := hear(world.ViewTypeTitle); s.music != "title" || s.bed != "sea" {
		t.Errorf("title: %+v", s)
	}
	gs.player.SetSail(sailing.SailFurled)
	idle := hear(world.ViewTypeMainMap)
	gs.player.SetSail(sailing.SailFull)
	if s := hear(world.ViewTypeMainMap); s.music != "set-sail" || s.bed != "sea" || !has(s, "gull") || s.bedGain <= idle.bedGain {
		t.Errorf("sailing: %+v, furled: %+v", s, idle)
	}
	gs.cutter = newPatrol(gs.player.GetPos(), common.Flags[1])
	if s := hear(world.ViewTypeMainMap); s.music != "chase" {
		t.Errorf("chased by a patrol: %+v", s)
	}
	gs.sendHome()
	if s := hear(world.ViewTypeMainMap); s.music != "set-sail" {
		t.Errorf("a patrol sailing home: %+v", s)
	}
	gs.cutter = nil
	for _, flag := range common.Flags {
		gs.dockTown = findPort(t, gs, flag.Name, func(p *town.Town) bool { return p.GetFlag() == flag.Name })
		for _, page := range []dockPage{dockPageMenu, dockPageMerchant, dockPageShipwright, dockPageFleet} {
			gs.dockPage = page
			s := hear(world.ViewTypeDock)
			if s.music != "town-"+strings.ToLower(flag.Name) || s.bed != "" || len(s.chatter) != 1 || !has(s, "gull") {
				t.Errorf("%s port page %d: %+v", flag.Name, page, s)
			}
		}
	}
	for _, page := range []dockPage{dockPageTavern, dockPageLessons, dockPagePirates} {
		gs.dockPage = page
		if s := hear(world.ViewTypeDock); s.music != "tavern" || s.bed != "crowd" || !has(s, "glass") || !has(s, "mug") || !has(s, "pour") {
			t.Errorf("tavern page %d: %+v", page, s)
		}
	}
	ViewType = world.ViewTypeHelp
	if _, ok := gs.soundscape(); ok {
		t.Error("help should leave the sound behind it alone")
	}

	// The water is quiet until the first gun, and each load has its own report.
	gs.beginDuel()
	if s := hear(world.ViewTypeBattle); s.music != "" || s.bed != "sea" || !has(s, "gull") {
		t.Errorf("before the first gun: %+v", s)
	}
	for shot, name := range map[rules.Shot]string{rules.Round: "cannon-round", rules.Chain: "cannon-chain", rules.Grape: "cannon-grape"} {
		gs.duel.tell(rules.Moment{Kind: rules.Fire, Actor: rules.A, Shot: shot, Pieces: 2})
		if m := gs.duel.reports[len(gs.duel.reports)-1]; shotSounds[m.Shot] != name || report(m) <= 0 {
			t.Errorf("shot %d: %+v", shot, m)
		}
	}
	if s := hear(world.ViewTypeBattle); s.music != "battle" {
		t.Errorf("after the first gun: %+v", s)
	}
	near, far := rules.Moment{Actor: rules.B, Range: 1}, rules.Moment{Actor: rules.B, Range: 6}
	if report(near) <= report(far) {
		t.Error("her guns should fade with distance")
	}
}

func TestVolumesPersist(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeTitle
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	dir := t.TempDir()
	gs.settings = readSettings(dir)
	for _, key := range []string{"F2", "U", "U", "U", "E"} {
		gs.handleKeyPress(key)
	}
	if s := readSettings(dir); volume(s.Music).name != "Off" || volume(s.Effects).name != "Medium" {
		t.Errorf("saved %+v", s)
	}
	gs.handleKeyPress("U")
	if volume(gs.settings.Music).name != "Full" || volume(-1).name == "" {
		t.Error("volume should come round to full")
	}
}
