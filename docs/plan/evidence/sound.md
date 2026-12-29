# Music, sea and guns

26 December 2026, the first part of BD-4, on top of `fe71412`. The owner asked for looping music with variety and for effects layered over it. The [credits](../../../assets/audio/CREDITS.md) list every sound and where it plays.

## How it works

`sound.go` looks at the voyage after each update and picks a song, an optional bed (sea, harbour or tavern) and the single sounds that belong there. The loops fade over about a second. The rules never call it.

- **F2** opens Options, then **U** for music and **E** for effects: Full, Medium, Low, Off ([screenshot](sound-options.webp)). With both off at the start, no sound device is opened. `-mute` does the same for one run.
- Menus that open anywhere keep the sound of the place behind them. Pausing drops the music to 40%. The game is silent while another window is in front.
- A fight opens on water alone. The first broadside starts the battle song.
- The sailing song plays once through, then rests for at least three minutes.
- Effects never play the same take twice running. Each comes at an uneven gap, with its own loudness and up to 7% off its pitch. Beds start at a random place and hold only what nobody would notice repeating. Waves and crashes are single sounds, so a scene keeps changing under its song.
- A sound that fell due elsewhere waits again, so arriving never sets several off at once.
- Ebitengine closes the game if it can't use a sound device. The game then starts again with `-mute`.

## Checks

- The owner heard no gulls or creaks in the first sailing preview. They sat about 6 and 11 dB under the music and sea. `TestSingleSoundsAreHeardOverTheMusic` now holds every gull and crash at least 2 dB over what it lands on, even at its quietest, in the range small speakers play.
- The owner asked for waves crashing on rocks, creaking boats and gulls in harbour. It had only small laps and gulls before. After playing it they asked for the shore and gulls alone in town, so nothing creaks there now.
- The owner said the second creak sounded like a pig. It pulsed at 26 to 100 a second, which is a voice. The third is separate knocks of wood, at most about 16 a second on average. The owner found that one a little loud under sail, so it came down 3.5 dB and then another 3, and the test lets it sit up to 2 dB under the music.
- The owner heard synthesized talk as ghostly and synthesized glasses as fake. The tavern now uses CC0 recordings of real pubs, pints, mugs and pours. The owner may still replace the crowd with their own recording.
- The owner asked for a better music engine. The same tunes are now played by FluidSynth on recorded instruments, in place of the homemade ones. The players never need FluidSynth, because the game ships only MP3s.
- All 12 loops, played past their join by the game's decoder, match their own start to within -20 dB and don't jump.
- Scripted play with a real sound device, logged with the play tool's `volume:` step: title, help, a whole practice duel, port, shipwright, tavern, out to sea, and a pirate closing in. The songs, beds and single sounds changed where they should.
- `go test ./...` and `make test-web` pass. The sound adds about 14 MB to every build.

## Not checked

- The owner judged every song and scene from previews mixed at the game's own volumes. **Nobody has listened to ordinary play for ten minutes yet,** which the plan asks for before this merges.
- The victory, defeat, treasure and retirement songs, and chain and grape shot, have been tested in code but not in scripted play.
- Sound in a browser, and frame rate there while it plays. Linux and Windows with sound, and the restart when a sound device fails.
- Still to do from BD-4: captions, hits and splashes, and lowering the music under a turning-point line.

## Town visits, 29 December 2026

The owner found the sea too loud on arrival. After hearing the quieter mix, they liked the five new tunes and asked to cut the waves entirely. Only gulls accompany the town tunes. The harbour loop and breakers still play at retirement.

On seed 42, scripted play with sound logged the pirate tune at Santa Luz through the merchant and shipwright pages. Clicking into the tavern brought up the jig and crowd. Escape restored the town tune, then the sailing music and sea. Placing the ship alongside Port Ember, Coral Gate, Rum Harbour and Crown Reef and pressing Enter started the French, English, Dutch and Spanish tunes respectively.

All five loops passed the decoder and level checks. In a repeat visit to Santa Luz with a swell already playing, its gain fell from 0.36 before docking to zero by the next check 1.3 seconds later. The town tune was the only loop playing on the quay.
