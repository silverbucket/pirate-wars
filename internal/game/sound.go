package game

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"strings"
	"time"

	"pirate-wars/assets"
	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

// Sound only listens. Once an update it looks at where the voyage stands and
// decides what should be heard. The rules never call it or wait for it.

const (
	audioRate = 48000
	// Loops repeat from inside their files, clear of the ragged MP3 edges.
	loopLead  = audioRate / 2
	musicGain = 0.5 // Leaves the guns about 12 dB above the music.
	fadeRate  = 0.8 // gain per second
	maxVoices = 12
	detune    = 0.07 // how far a single sound may stray from its own pitch
	quietest  = 0.8  // how far a single sound may fall below its own gain
	// The sailing song plays once through. Then the sea has the water to itself.
	songRest = 3 * time.Minute
	// A song that was away longer than this starts from the top.
	songMemory = time.Minute
	portNoise  = 6 // tiles at which a harbour's gulls carry
)

// volumes are how loud the player wants it. The first is the default.
var volumes = [...]loudness{{"Full", 1}, {"Medium", 0.55}, {"Low", 0.25}, {"Off", 0}}

type loudness struct {
	name string
	gain float64
}

func volume(steps int) loudness { return volumes[uint(steps)%uint(len(volumes))] }

// soundscape is everything that should be heard at one moment. Beds and music
// sound together. Chatter is single sounds dropped in at uneven gaps, each time
// at a slightly different pitch, so that a place never plays the same way twice.
// Anything a player would notice coming round again belongs there, not in a bed.
type soundscape struct {
	music   string
	bed     string
	bedGain float64
	chatter []chatter
}

type chatter struct {
	name     string
	gain     float64
	min, max float64 // seconds between one and the next
}

var (
	// The sea always has its gulls, but one cry goes a long way.
	seaGulls     = chatter{"gull", 0.65, 20, 55}
	coastGulls   = chatter{"gull", 0.65, 12, 35}
	harbourGulls = chatter{"gull", 0.6, 8, 22}
	timbers      = chatter{"creak", 0.35, 11, 30}
	breakers     = chatter{"crash", 0.9, 5, 11}
	harbourNoise = []chatter{breakers, harbourGulls}
	townNoise    = []chatter{{"gull", 0.5, 8, 22}}
	tavernNoise  = []chatter{{"glass", 0.75, 4, 13}, {"mug", 0.9, 6, 17}, {"pour", 0.6, 20, 50}}
)

var townSongs = map[string]string{
	"French":  "town-french",
	"English": "town-english",
	"Dutch":   "town-dutch",
	"Spanish": "town-spanish",
	"Pirate":  "town-pirate",
}

func inTown(flag string) soundscape {
	return soundscape{music: townSongs[flag], chatter: townNoise}
}

// onWater is a song, or none, over the sea and its gulls.
func onWater(music string, gain float64, more ...chatter) soundscape {
	return soundscape{music, "sea", gain, append(more, chatter{"swell", gain, 4, 9}, seaGulls)}
}

// soundscape reads the screen and the voyage. Menus that can open anywhere
// report false, and whatever was playing carries on behind them.
func (gs *GameState) soundscape() (soundscape, bool) {
	switch ViewType {
	case world.ViewTypeTitle, world.ViewTypeCreator, world.ViewTypeCareers:
		return onWater("title", 0.5), true
	case world.ViewTypeDock:
		switch gs.dockPage {
		case dockPageTavern, dockPageLessons, dockPagePirates: // all at the same table
			return soundscape{"tavern", "crowd", 0.55, tavernNoise}, true
		}
		return inTown(gs.dockTown.GetFlag()), true
	case world.ViewTypeBattle:
		// Nothing but water until the first gun.
		s := onWater("", 0.8, timbers)
		if d := gs.duel; d != nil {
			if c, ok := d.fight.Channel(); ok && d.fight.Done() {
				return onWater(gs.crossingReport(c).song(), 0.4), true
			}
			if len(d.reports) > 0 && !d.fight.Done() {
				s.music = "battle"
			}
		}
		return s, true
	case world.ViewTypeBrawl:
		s := onWater("", 0.6, timbers)
		if b := gs.brawl; b != nil && b.state == brawlOn {
			s.music = "battle"
		}
		return s, true
	case world.ViewTypeBeach:
		return gs.beach.soundscape(), true
	case world.ViewTypeScene:
		switch gs.scene.Kind {
		case victoryScene:
			return onWater("victory", 0.4), true
		case defeatScene:
			return onWater("lost-ship", 0.4), true
		case endingScene:
			return soundscape{"retirement", "harbour", 0.6, harbourNoise}, true
		case wreckOpened:
			return onWater("treasure", 0.3), true
		}
	case world.ViewTypeLoss:
		return onWater("lost-ship", 0.4), true
	case world.ViewTypeCareer, world.ViewTypeDeeds:
		switch gs.ending {
		case retiredCareer:
			return soundscape{"retirement", "harbour", 0.6, harbourNoise}, true
		case lostCareer:
			return onWater("lost-ship", 0.4), true
		}
	case world.ViewTypeVoyage:
		if gs.expeditionOpen {
			return onWater("treasure", 0.3), true
		}
	case world.ViewTypeMainMap:
		if h := gs.harbourFight; h != nil {
			music := ""
			if h.opened {
				music = "battle"
			}
			return onWater(music, .8, timbers), true
		}
		if gs.siegeDispatch() {
			return onWater(gs.defenceReport().song(), 0.4), true
		}
		return gs.seaSound(), true
	}
	return soundscape{}, false
}

func (gs *GameState) seaSound() soundscape {
	s := onWater("set-sail", 0.4)
	switch gs.player.GetSail() {
	case sailing.SailHalf:
		s = onWater("set-sail", 0.55, timbers)
	case sailing.SailFull:
		s = onWater("set-sail", 0.7, timbers)
	}
	if gs.chaser() != nil || gs.pirateClosing() && gs.pirateRange() <= hullRange {
		s.music = "chase"
	}
	for _, port := range gs.towns.GetTowns() {
		if tilesApart(gs.player.GetPos(), port.GetPos()) <= portNoise {
			s.chatter[len(s.chatter)-1] = coastGulls
			break
		}
	}
	return s
}

// shotSounds are the reports of each load.
var shotSounds = map[rules.Shot]string{rules.Round: "cannon-round", rules.Chain: "cannon-chain", rules.Grape: "cannon-grape"}

// report is how loud a broadside is. More guns are louder, and hers fade with
// distance.
func report(m rules.Moment) float64 {
	gain := min(1, 0.7+0.1*float64(m.Pieces))
	if m.Actor != rules.A {
		gain *= max(0.35, 0.9-0.08*m.Range)
	}
	return gain
}

// speaker plays soundscapes. A nil speaker is silent, as in every test.
type speaker struct {
	ctx     *audio.Context
	loops   map[string]*loop
	lengths map[string]int64 // frames in each loop
	voices  []voice
	last    map[string]int           // the take each effect used last
	due     map[string]time.Duration // when each chatter speaks next
	now     time.Duration
	scape   soundscape
}

// voice is one effect in the air. Its volume follows the settings as it plays.
type voice struct {
	*audio.Player
	name string
	gain float64
}

// loop is one endless track and how loud it is on its way to being.
type loop struct {
	player *audio.Player
	gain   float64
	played time.Duration
	left   time.Duration // when it last fell silent
}

func newSpeaker() (*speaker, error) {
	s := &speaker{loops: map[string]*loop{}, last: map[string]int{}, due: map[string]time.Duration{}}
	data, err := assets.Audio.ReadFile("audio/loops.json")
	if err == nil {
		err = json.Unmarshal(data, &s.lengths)
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// open reports that the sound device is in use.
func (s *speaker) open() bool { return s != nil && s.ctx != nil }

// unsavedEnv tells the restarted game that the voyage could not be saved, so
// its title says so. It empties the old log.
const unsavedEnv = "PIRATE_WARS_UNSAVED"

func restartMuted(unsaved bool, checkpoint string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{"-mute"}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "trial" && checkpoint != "" {
			args = append(args, "-trial="+checkpoint)
		} else if f.Name != "mute" {
			args = append(args, "-"+f.Name+"="+f.Value.String())
		}
	})
	again := exec.Command(exe, args...)
	again.Stdout, again.Stderr = os.Stdout, os.Stderr
	if unsaved {
		again.Env = append(os.Environ(), unsavedEnv+"=1")
	}
	return again.Run()
}

// playSound runs after every update. The game is silent behind other windows.
func (gs *GameState) playSound(tps int, focused bool) {
	s := gs.sound
	if s == nil || tps <= 0 {
		return
	}
	music, effects := volume(gs.settings.Music).gain, volume(gs.settings.Effects).gain
	if s.ctx == nil {
		if music == 0 && effects == 0 {
			return // Muted from the start, so leave the sound device alone.
		}
		s.ctx = audio.NewContext(audioRate)
	}
	if !focused {
		music, effects = 0, 0
	}
	if scape, ok := gs.soundscape(); ok {
		s.scape = scape
	}
	d := gs.duel
	if gs.paused && ViewType == world.ViewTypeMainMap && !gs.siegeDispatch() && (gs.harbourFight == nil || gs.harbourFight.paused) || d != nil && d.paused || gs.brawl != nil && gs.brawl.paused {
		music *= 0.4
	}
	if h := gs.harbourFight; h != nil {
		for _, n := range h.sounds {
			s.play(n.name, n.gain, effects)
		}
		h.sounds = h.sounds[:0]
	}
	if d != nil {
		for ; d.heard < len(d.reports); d.heard++ {
			m := d.reports[d.heard]
			s.play(shotSounds[m.Shot], report(m), effects)
		}
	}
	if b := gs.brawl; b != nil {
		for _, n := range b.sounds {
			s.play(n.name, n.gain, effects)
		}
		b.sounds = b.sounds[:0]
	}
	if b := gs.beach; b != nil {
		for _, n := range b.sounds {
			s.play(n.name, n.gain, effects)
		}
		b.sounds = b.sounds[:0]
	}
	s.advance(time.Second/time.Duration(tps), music, effects)
}

func (s *speaker) advance(step time.Duration, music, effects float64) {
	s.now += step
	for i := range s.voices {
		v := &s.voices[i]
		// A swell can last seven seconds. Fade it out with the sea on arrival.
		if v.name == "swell" && s.scape.bed != "sea" {
			v.gain = max(0, v.gain-fadeRate*step.Seconds())
		}
		v.SetVolume(v.gain * effects)
	}
	if s.scape.music != "" {
		s.loop(s.scape.music)
	}
	if s.scape.bed != "" {
		s.loop(s.scape.bed)
	}
	for name, l := range s.loops {
		want := 0.0
		switch name {
		case s.scape.music:
			want = music * musicGain
			if name == "set-sail" && s.resting(l) {
				want = 0
			}
		case s.scape.bed:
			want = effects * s.scape.bedGain
		}
		s.fade(l, want, step)
	}
	for _, c := range s.scape.chatter {
		due, waiting := s.due[c.name]
		if s.now > due+time.Second {
			waiting = false // It fell due somewhere else. Don't greet every arrival with it.
		}
		if waiting && s.now >= due {
			s.play(c.name, c.gain*(quietest+(1-quietest)*rand.Float64()), effects)
		}
		if !waiting || s.now >= due {
			wait := c.min + (c.max-c.min)*rand.Float64()
			if !waiting {
				wait = c.min * (0.2 + 0.8*rand.Float64()) // The first comes soon.
			}
			s.due[c.name] = s.now + time.Duration(wait*float64(time.Second))
		}
	}
}

// resting reports that the song has been through once and is catching its
// breath. The rest goes on ashore too, so short hops don't restart it.
func (s *speaker) resting(l *loop) bool {
	if l.played < s.length("set-sail")-4*time.Second {
		return false
	}
	if l.player.IsPlaying() || s.now-l.left < songRest {
		return true
	}
	l.played = 0
	return false
}

func (s *speaker) length(name string) time.Duration {
	return time.Duration(s.lengths[name]) * time.Second / audioRate
}

// fade moves a loop towards the volume it should have, over about a second.
func (s *speaker) fade(l *loop, want float64, step time.Duration) {
	if want == 0 && l.gain == 0 {
		return
	}
	if want > 0 && !l.player.IsPlaying() {
		if l.left > 0 && s.now-l.left > songMemory {
			_ = l.player.Rewind()
			l.played = 0
		}
		l.player.Play()
	}
	change := fadeRate * step.Seconds()
	l.gain += max(-change, min(change, want-l.gain))
	l.player.SetVolume(l.gain)
	l.played += step
	if l.gain == 0 {
		l.player.Pause()
		l.left = s.now
	}
}

// loop opens a track the first time it is wanted.
func (s *speaker) loop(name string) *loop {
	if l := s.loops[name]; l != nil {
		return l
	}
	src, err := openLoop(loopFile(name), s.lengths[name])
	if err != nil {
		panic(err) // The files are part of the program, and a test opens each one.
	}
	player, err := s.ctx.NewPlayer(src)
	if err != nil {
		panic(err)
	}
	if strings.HasPrefix(loopFile(name), "effects/") { // A bed starts anywhere.
		if err := player.SetPosition(time.Duration(rand.Int64N(int64(s.length(name))))); err != nil {
			panic(err)
		}
	}
	l := &loop{player: player}
	s.loops[name] = l
	return l
}

func loopFile(name string) string {
	switch name {
	case "sea", "harbour", "crowd":
		return "effects/" + name
	}
	return "music/" + name
}

// play starts one effect, never the same take twice running.
func (s *speaker) play(name string, gain, effects float64) {
	n := effectTakes[name]
	if effects == 0 || n == 0 {
		return
	}
	playing := s.voices[:0]
	for _, v := range s.voices {
		if v.IsPlaying() {
			playing = append(playing, v)
		}
	}
	s.voices = playing
	if len(s.voices) == maxVoices {
		s.voices[0].Pause()
		s.voices = s.voices[1:]
	}
	take := 1 + rand.IntN(n)
	if take == s.last[name] {
		take = 1 + take%n
	}
	s.last[name] = take
	src, err := openClip(fmt.Sprintf("effects/%s-%d", name, take))
	if err != nil {
		panic(err)
	}
	pitch := 1 + detune*(2*rand.Float64()-1)
	player, err := s.ctx.NewPlayer(audio.ResampleReader(src, src.Length(), int(audioRate*pitch), audioRate))
	if err != nil {
		panic(err)
	}
	player.SetVolume(gain * effects)
	player.Play()
	s.voices = append(s.voices, voice{player, name, gain})
}

// effectTakes counts the recordings of each single sound.
var effectTakes = map[string]int{"cannon-round": 3, "cannon-chain": 3, "cannon-grape": 3, "glass": 8, "mug": 5, "pour": 2, "gull": 5, "creak": 4, "swell": 5, "crash": 6,
	"blow": 4, "swing": 4, "fall": 3, "grab": 3, "break": 3, "blade": 4, "parry": 3, "chest": 2, "join": 2, "bell": 1}

func openClip(name string) (*mp3.Stream, error) {
	data, err := assets.Audio.ReadFile("audio/" + name + ".mp3")
	if err != nil {
		return nil, err
	}
	return mp3.DecodeWithoutResampling(bytes.NewReader(data))
}

func openLoop(name string, frames int64) (io.ReadSeeker, error) {
	src, err := openClip(name)
	if err != nil {
		return nil, err
	}
	const frame = 4 // two channels of 16 bits
	if src.Length() < (loopLead+frames)*frame {
		return nil, fmt.Errorf("%s is shorter than its loop", name)
	}
	return audio.NewInfiniteLoopWithIntro(runUp{src}, loopLead*frame, frames*frame), nil
}

// runUp seeks to a little before the mark and reads up to it. An MP3 frame
// borrows from the ones before it, so landing cold on one gives a click.
type runUp struct{ *mp3.Stream }

func (r runUp) Seek(offset int64, whence int) (int64, error) {
	const lead = 8 * 1152 * 4
	if whence != io.SeekStart || offset < lead {
		return r.Stream.Seek(offset, whence)
	}
	if _, err := r.Stream.Seek(offset-lead, io.SeekStart); err != nil {
		return 0, err
	}
	if _, err := io.CopyN(io.Discard, r.Stream, lead); err != nil {
		return 0, err
	}
	return offset, nil
}

func (gs *GameState) turnMusic() {
	gs.settings.Music = (gs.settings.Music + 1) % len(volumes)
	gs.saveSettings()
}

func (gs *GameState) turnEffects() {
	gs.settings.Effects = (gs.settings.Effects + 1) % len(volumes)
	gs.saveSettings()
}
