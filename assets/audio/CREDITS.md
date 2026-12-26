# Audio credits

Every file here is synthesized by [`scripts/build-music`](../../scripts/build-music). There are no recordings or samples, so nothing needs a third-party licence. `make music` rebuilds them all and needs `lame`.

[`sound.go`](../../sound.go) decides what plays when.

## Music

Every track is a seamless loop. `loops.json` holds the exact length of each in samples.

| File | Length | Tune | Plays |
| --- | ---: | --- | --- |
| `title` | 2:14 | "Drunken Sailor", traditional, with original strains | Title screen, creating a captain |
| `set-sail` | 2:41 | Original | At sea, once through, then at least three minutes of sea alone |
| `tavern` | 2:43 | Three original jig sets | Tavern page |
| `chase` | 1:51 | Original | A pirate or customs cutter hunting you |
| `battle` | 2:40 | "Drunken Sailor" with original strains | From the first broadside to the end of the fight |
| `victory` | 1:09 | From the "Drunken Sailor" chorus, in a major key | Victory scene |
| `lost-ship` | 1:39 | From "Drunken Sailor", slowed down | Defeat scene, a lost ship or a career's end |
| `treasure` | 1:30 | Original | An opened strongbox, or choosing a trail ashore |
| `retirement` | 2:05 | The set-sail tune, at half speed | Retirement |

## Effects

| File | Takes | Plays |
| --- | ---: | --- |
| `sea` | loop | Everywhere on the water. Louder with more sail |
| `swell` | 5 | With the sea: one wave passing under the hull |
| `harbour` | loop | Port pages, including buying a ship: small water between the hulls |
| `crash` | 6 | In harbour: one wave breaking on the rocks |
| `gull` | 5 | With the sea, rarely. A little more often near a port and in harbour |
| `creak` | 4 | Under sail, in battle, and boats moored in harbour |
| `cannon-round` | 3 | A broadside of round shot: a deep boom that rolls back |
| `cannon-chain` | 3 | Chain shot: a whirl and a rattle of links |
| `cannon-grape` | 3 | Grape shot: a sharp crack and a spray |
