# How the music and sound are made

The songs are written as Go code, played by FluidSynth on recorded instruments and saved as MP3s. The MP3s are committed, so building and playing the game needs none of these tools. You need them only to change a sound.

[The credits](../assets/audio/CREDITS.md) list every file and where it plays. [The evidence](plan/evidence/sound.md) records what was checked. This page explains how to change things.

## From a tune to the game

1. [`tracks.go`](../scripts/build-music/tracks.go) lists every song. The port tunes and their arrangements live in [`towns.go`](../scripts/build-music/towns.go), the rest in `tracks.go`.
2. [`instruments.go`](../scripts/build-music/instruments.go) turns a section into parts: who leads, who answers, and the bass, strums and drums behind them.
3. [`sampler.go`](../scripts/build-music/sampler.go) writes the notes as MIDI, and FluidSynth plays them with the MuseScore_General SoundFont.
4. [`synth.go`](../scripts/build-music/synth.go) brings every song to the same loudness. A note still ringing at the end is heard over the start, so the loop has no gap.
5. [`main.go`](../scripts/build-music/main.go) encodes the MP3 with LAME and writes the loop's length to `assets/audio/loops.json`.
6. [`sound.go`](../internal/game/sound.go) in the game picks what to play.

Effects skip the notes. [`effects.go`](../scripts/build-music/effects.go) computes the sea, waves, gulls, creaks and guns from noise and tones. [`recordings.sh`](../scripts/build-music/recordings.sh) cuts the tavern's sounds from CC0 recordings.

## Rebuild

This has only been run on a Mac.

```sh
brew install fluid-synth lame ffmpeg
make music
```

The first run downloads the 216 MB SoundFont and the pub recordings to `~/.cache/pirate-wars`. After that the songs and computed effects take about 10 seconds.

To rebuild one file, name it. Single effects carry their take, such as `gull-1`:

```sh
go run ./scripts/build-music -out assets/audio -only tavern
```

Songs need the SoundFont that `make music` downloads. Computed effects don't. Add `-wav` and another `-out` folder for uncompressed files. The tavern's recordings are always cut together, with `sh scripts/build-music/recordings.sh`.

**Prefer `-only`, and commit only what you meant to change.** The same tool versions give the same bytes, but another version of LAME or FluidSynth changes every file it touches. The songs shipped with FluidSynth 2.6.4 and LAME 4.1. The computed effects came from LAME 4.0, so `make music` with 4.1 rewrites all of them with no difference worth keeping.

## Write a song

A tune is a string of notes. `F#4.3` is the F sharp above middle C, held for three steps. `-.2` is a rest of two steps and `|` ends a bar. The first argument of `tune` is the steps in a bar. A bar that doesn't add up stops the build and names itself.

```go
func nightWatch() (l, r []float64) {
	calm := strain{"D G D A Bm G A D", tune(8, `D4.4 F#4.4 | G4.6 -.2 | A4.4 F#4.4 | E4.8 |
		D4.3 E4.1 F#4.4 | G4.4 B4.4 | A4.4 E4.4 | D4.8`)}
	s := arrange(8, .2, // steps in a bar, seconds in a step
		section{calm, pick, bow, "roll", 1},
		section{calm, box, lowBow, "bare", .95})
	return s.master(.25) // how much room echo
}
```

- A **strain** is eight bars: one chord a bar, then the tune. Chords are major or minor. `Dm/C` changes chord halfway through the bar.
- A **section** plays a strain once. The first player leads bars 1, 2, 5 and 6, and the second answers in the others. Then come the backing and how loud it is.
- **Players** are `pick` (guitar), `box` (concertina), `bow` (fiddle), `lowBow` (cello), `pipe` (whistle), `mando` (mandolin), `keys` and `leftHand` (harpsichord).
- **Backings** for bars of eight steps, from calm to fierce: `alone`, `drone`, `bare`, `roll`, `swell`, `offbeat`, `step`, `lift`, `stomp`, `march`, `gallop`, `charge`. For bars of six: `skip`, `feet` and `clap` for a jig, `shadow`, `stairs` and `mirror` for the harpsichord.
- `opening` and `ending` swap the first or last four bars of a strain, so a tune can come back changed.
- `s.play` lays another line over the arrangement. `chase` uses it for everything and skips `arrange`.

To put a song in the game:

1. Add the function to `tracks` in `tracks.go` and build it with `-only`.
2. Choose where it plays in `soundscape` in `sound.go`.
3. Add its name to `TestSoundsMatchTheirFiles`. If single sounds play over it, add the scene to `TestSingleSoundsAreHeardOverTheMusic` too.
4. Add it to the credits. Commit the MP3 with `loops.json`, because the game loops at the length written there.

To remove a song, delete its MP3 and its line in `loops.json` as well. The build only adds.

## How a scene is layered

Each place has a `soundscape` with up to three layers:

| Layer | What it is | Rule |
| --- | --- | --- |
| Music | One looping song | Plays at half volume, so the guns stand out |
| Bed | One loop of `sea`, `harbour` or `crowd` | Holds nothing a player would notice coming round again |
| Chatter | Single sounds such as gulls, waves and glasses | Uneven gaps, a new take each time, slightly different pitch and loudness |

Keep them in separate files. Each layer repeats on its own time, so a scene keeps changing. A gull baked into a song would cry at the same bar every time.

For a new single sound, add several takes, then set their number in `effectTakes` and give it a gain and a gap in seconds in `sound.go`. For a new bed, also add its name to `loopFile`.

## What the owner has settled

- Music uses sampled instruments. The first homemade ones were replaced.
- People, glasses and other everyday sounds must be real recordings. Synthesized talk was "ghostly and bizarre", and synthesized glasses sounded "fake". Computed waves, gulls and guns are fine.
- Use CC0 recordings. Tunes are traditional or our own.
- Creaks stay quiet and slow. Close to twenty knocks a second, they join up and grunt like a pig.
- The town's flag picks the song. Only gulls accompany it. The tavern keeps its own jig and crowd. The harbour loop and breakers play at retirement.
- A fight opens on water alone. The first broadside starts the battle song.
- A mutiny starts the battle song at once. Its blows and steel are computed, and the owner has heard them only in the browser sketch.
- The sailing song plays once, then rests for at least three minutes.

## Check it

```sh
go test ./scripts/build-music
go test ./internal/game -run 'Sound|Loops'
```

The first checks each song's peak, loudness and join. It skips the songs without FluidSynth and the SoundFont, as on CI, so run it yourself. The second plays every shipped loop past its join, matches files to names and checks that single sounds are heard over the music.

Tests can't tell whether it sounds good. **An agent can't hear it either, so send the owner a preview of each changed scene before opening a pull request.** This mixes a song and its bed at the game's volumes. Use the bed's gain from `sound.go`:

```sh
ffmpeg -i assets/audio/music/set-sail.mp3 -stream_loop -1 -i assets/audio/effects/sea.mp3 \
  -filter_complex "[0]volume=0.5[m];[1]volume=0.7[b];[m][b]amix=2:normalize=0:duration=first" preview.mp3
```

It leaves out the single sounds. To hear those, play the scene. The [play tool](../internal/game/playthrough_tool_test.go) can also script it, and its `volume:1` step prints each sound as it starts.
