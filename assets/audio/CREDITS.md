# Audio credits

`make music` rebuilds everything here with [`scripts/build-music`](../../scripts/build-music). [How the music and sound are made](../../docs/MUSIC.md) explains how to change them.

- **Music:** arranged for this game and played by FluidSynth on the recorded instruments of MuseScore_General, a SoundFont under the MIT licence. Its notices are at the end.
- **Tavern sounds:** cut from CC0 recordings, listed below.
- **All other effects:** synthesized. No recordings or samples.

[`sound.go`](../../internal/game/sound.go) decides what plays when.

## Music

Every track is a seamless loop. `loops.json` holds the exact length of each in samples.

| File | Length | Tune | Plays |
| --- | ---: | --- | --- |
| `title` | 2:14 | "Drunken Sailor", traditional, with original strains | Title screen, creating a captain |
| `set-sail` | 2:41 | Original | At sea, once through, then at least three minutes of sea alone |
| `town-french` | 1:05 | Original minuet for harpsichord and strings | French ports |
| `town-english` | 1:02 | Original fiddle and whistle tune | English ports |
| `town-dutch` | 1:09 | Original concertina and mandolin tune | Dutch ports |
| `town-spanish` | 1:06 | Original guitar and mandolin tune | Spanish ports |
| `town-pirate` | 1:02 | Original slow jig for cello and concertina | Pirate ports |
| `tavern` | 2:43 | Three original jig sets | Tavern page |
| `chase` | 1:51 | Original | A pirate or customs cutter hunting you |
| `battle` | 2:40 | "Drunken Sailor" with original strains | From the first broadside to the end of the fight |
| `victory` | 1:09 | From the "Drunken Sailor" chorus, in a major key | Victory scene, successful blockade runs and a fort that holds |
| `lost-ship` | 1:39 | From "Drunken Sailor", slowed down | Defeat scene, a lost ship, a career's end, failed blockade runs and a fallen fort |
| `treasure` | 1:30 | Original | An opened strongbox, or choosing a trail ashore |
| `retirement` | 2:05 | The set-sail tune, at half speed | Retirement |

## Effects

| File | Takes | Plays |
| --- | ---: | --- |
| `sea` | loop | Everywhere on the water. Louder with more sail |
| `swell` | 5 | With the sea: one wave passing under the hull |
| `harbour` | loop | Water lapping at the shore in the retirement scene |
| `crash` | 6 | Waves breaking on the rocks in the retirement scene |
| `gull` | 5 | Rarely at sea, more often near a port, in town and at retirement |
| `crowd` | loop | Tavern, under the jig: two real pubs mixed |
| `glass` | 8 | Tavern: pints and beer mugs touching |
| `mug` | 5 | Tavern: a glass set down on wood |
| `pour` | 2 | Tavern: beer poured |
| `creak` | 4 | Under sail and in battle |
| `cannon-round` | 3 | A broadside of round shot: a deep boom that rolls back |
| `cannon-chain` | 3 | Chain shot: a whirl and a rattle of links |
| `cannon-grape` | 3 | Grape shot: a sharp crack and a spray |
| `blow`, `swing` | 4 each | Mutiny: a hit, and your own swing |
| `blade`, `parry` | 4, 3 | Mutiny: steel stopped by steel, and a block just in time |
| `break`, `fall`, `grab` | 3 each | Mutiny: a guard broken, somebody down, somebody seized |
| `chest`, `join` | 2 each | Mutiny: the weapons chest opened, a hand joining a side |

## Recordings

All are CC0 (public domain dedication) on Freesound.

| Used in | Recording | By |
| --- | --- | --- |
| `crowd` | [Pub in Cambridge](https://freesound.org/s/376456/) | domasmo |
| `crowd` | [Peckham Pub](https://freesound.org/s/178449/) | vinjatovix |
| `glass` | [Pint Glasses Full Clinking](https://freesound.org/s/530228/) | PlumForestPodcast |
| `glass` | [beer mugs](https://freesound.org/s/635375/) | daddy_z |
| `mug` | [Pint Glass (placed on wood and slid across surface)](https://freesound.org/s/784218/) | OverlookHotelRecords |
| `mug` | [Glass cup pick up put down on wood table](https://freesound.org/s/218333/) | SpliceSound |
| `pour` | [pouring bier](https://freesound.org/s/609679/) | Chrisfiedlermusic |
| `pour` | [Pouring a Beer from the Tap](https://freesound.org/s/428334/) | zembacraftworks |

## Instruments

MuseScore_General is shared under the [MIT licence](https://ftp.osuosl.org/pub/musescore/soundfont/MuseScore_General/MuseScore_General_License.md).

- FluidR3 (original version) by Frank Wen. Copyright (c) 2000-02
- Mono conversion (FluidR3Mono) by Michael Cowgill. Copyright (c) 2014-17
- Adaptation for MuseScore_General.sf2 by S. Christian Collins. Copyright (c) 2018-19
- Temple Blocks instrument provided by Ethan Winer. Copyright (c) 2002
- Drumline Cymbals provided by Michael Schorsch. Copyright (c) 2016
