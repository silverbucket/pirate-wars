# What helps and blocks the pivot, and what order to build it in

Labels: **[M]** measured, **[C]** read in the code, **[O]** opinion. Sizes are relative (S/M/L), not time estimates.
Machine: Apple M4 Pro, Go 1.26.4. All work was done in `opus-build`.

## Answer

The simulation core is in good shape for this pivot. It is seeded, runs without a window, is cheap per tick, and a battle survives save and load. Four things block the pivot:

1. **The game cannot currently threaten the player.** A merchant alone cannot sink a full-hull starting ship, even if every shot hits: 9 shots, 81 hull at worst, across 1,691 refusing merchants on 30 seeds [M]. The "0 sinkings" in the brief comes from the rules, not from bot skill. The cause is `battleLimit = 120` with `enemyPeriod = 13` (`battle.go:16,21`).
2. **Combat is written for exactly one opponent** (`pursuit.go:17-23`, `battle.go:27-33`).
3. **Saves break on every balance change** (`voyage_save.go:202,208`). A small fix is prototyped in section 3.
4. **No recorded playtest shows a first-time player using the game unaided.** The roadmap says so itself in several places.

Fix the fight first, using the existing battle scene. Then change map size, density and prices **once, together**, because that is the change that invalidates saves and tests. Build upgrades, the pressure clock and permadeath on top of the new map.

### Corrections and additions to the shared figures

- **I could not check "about 99 commits on 2026-12-15".** The copy has no `.git`, and the brief forbids running git in the real repo. I treat it as given.
- **More ships gives the same density as a smaller map, at far lower cost.** See section 2.
- **Neither one fixes trade.** The best trade from 50g to the nearest port stays at a median of -1g to 1g in every variant I tried [M]. Prices need their own fix.
- The brief's courier, trade, prize and battle figures reproduced when I reran the probes.

---

## 1. Candidate changes

| Change | Size | Reuse | Main blocker | Main risk |
| --- | --- | --- | --- | --- |
| Longer, riskier battle | S to tune, M to make good | Whole battle loop, `B` start | Limits at `battle.go:15-22` | Longer but still dull |
| Ship and fitting upgrades | M | Fine Sails, capstan | No fittings model | Prices set before the economy is fixed |
| Second hostile (customs cutter that shoots) | S-M | Cutter already acts during battles | One `danger` slot for enemies | Unfair crossfire |
| Many hostiles | L | `danger`, `Engagement` | Single target throughout | UI and targeting rewrite |
| Denser sea by adding ships | S | One constant | Save check | Clutter, blocked berths |
| Smaller map | M | Compile-time constants | 54 tests, seeded starts, saves | Loses the sense of a voyage |
| Pressure clock and boss | M | Clock, notoriety, squall track | Notoriety has no escalating effect | Timer punishes learning |
| Ironman saves | S-M | Atomic, checksummed save | No autosave, reload offered on loss | Deaths that feel unfair |
| Interrupting crew events | S each, M for a system | Mutiny screen | Four view switches per screen | Nagging |
| Hiding systems | M | Key maps, `guided` flag | Deliberate "grey out, never hide" rule | Players think features are missing |
| Audio | S for one-shots | Ebitengine audio | No event hooks | Repeats the bell mistake |
| Balance simulation in CI | S-M | Probe files | World generation cost, global view state | Bots mistaken for players |
| Web build | S | **Runs today** | Saving fails | Download size |
| Desktop builds for itch.io | S | Cross-compiles today | Packaging script rejects Windows | Unsigned builds |

### Smaller, denser sea
- Size, ports and ships are constants (`cmd/common/common.go:11-14`). Terrain, survey and search arrays derive from them, so a new square size compiles.
- Changing the port count does not compile: 30 names are listed in a fixed-size array (`cmd/town/town.go:197-204`) [M]. The port count also separates recruit IDs from promoted-hand IDs (`company.go:202,214,232`, `training.go:18`), so changing it changes what saved crew IDs mean.
- Two player-facing starts depend on seeds chosen for this map: the guide on seed 42 (`guide.go:17`) and the battle on seed 8 (`battle.go:69`). At 480x480 the battle start fails with "Battle start unavailable". At 400x400 it runs at Red Bluff, while the title still says Crown Reef (`splash.go:19`) [M].
- The squall radius is a fixed 32 tiles (`squall.go:17`), so storms cover about four times the share of a 400x400 map [C].

### Multiple hostile ships
- **Reuse:** `chaseTick` runs in the same tick as `battleTick` (`sailing_tick.go:44-53`), so a customs cutter can already chase you mid-battle. Today it only fines you up to 8g (`customs.go:15,83`).
- **Blocks:** one pursuit holds one battle (`pursuit.go:17-23`). There is one enemy shot and one fort shot (`battle.go:32`). One `Engagement` is passed to all NPC movement (`cmd/npc/npc.go:256`). The renderer takes one target (`cmd/world/exchange.go:14-23`). One cutter exists with a fixed ID (`main.go:115`, `customs.go:13`), and it is referenced 42 times in 16 files.
- **Advice [O]:** give the cutter a gun before generalizing to N ships. That tests whether a second threat is fun at a fraction of the cost.

### Longer, riskier battles and fittings
- Raising `battleRange` from 5 to 9 broke **0 of 245** root tests [M]. The brief measured the same change moving bot wins from 33-42% to 87-98%. **The test suite cannot see a major balance change.** That is the best argument for a balance simulation.
- Two strings hard-code five tiles (`battle.go:191`, `battle_ui.go:122`), as does `docs/PLAY.txt`.
- Enemy damage reuses the peaceful "clash" price (`battle.go:249-250`, `clash.go:14`), so the two cannot be tuned separately.
- Clash still offers a certain win for a known hull cost (`clash.go:30-44`). It competes with any riskier battle, so remove it or price it as a clear last resort.
- Upgrades are two unrelated flags: `Hold.FineSailsPurchased` and `Capstan`. Fine Sails mutates the shared sailing config (`dock_ui.go:592`), which other ships must then undo (`customs.go:114-115`, `fleet.go:335-336`). Do not copy that pattern. Use one list of fittings and derive ship stats from it.

### Pressure clock and end boss
- **Reuse:** the squall position is a pure function of seed and clock (`squall.go:19-27`). War and truce work the same way (`diplomacy.go:7-21`). A threat level built like this needs no new save field.
- Notoriety is saved but never falls, and its only pressure effect is one cutter per three points (`customs.go:30-35`).
- A boss can start as a purpose-built ship like the cutter. It needs the fight and fittings to work first.
- There is no victory state besides career titles. The default title is three letters (`career.go:24`), which finishes before any clock could matter.

### Ironman saves
- **Reuse:** writes are atomic and checksummed (`voyage_save.go:486-509`). Random state is saved, so reloading does not reroll traders or wind. A save is 44 KB and takes 0.5 ms [M], so saving daily and at every dock is free.
- A sunk voyage is already rejected on load (`voyage_save.go:197`).
- **Blocks:** saving is manual. Quitting does not save (`docs/PLAY.txt:21`). The loss screen offers "Load save" (`hull.go:83`). There is one slot (`voyage_menu.go:70`).
- **Order matters [O]:** autosave helps now. Permadeath is only fair once deaths are readable.

### Interrupting crew events
- Mutiny is a working template: it stops the tick, resets travel speed and shows choices with consequences (`mutiny.go:13-72`).
- Each new screen needs entries in four switches: `overlay.go:345`, `input.go:277`, `input.go:1118` and `action_bar.go:268`. Build one generic event screen that takes data, not one view per event.
- More than 30 places reset travel speed themselves. A single `interrupt(reason)` helper should come first, because audio needs the same hook.

### Hiding systems until relevant
- The current rule is deliberate: a command greys out and keeps its place so buttons do not shift (`input.go:36-40`). Tests assert exact labels (`action_bar_test.go`).
- Start with the dock list (`dock_ui.go:239-255`) and the hail screen, where rows can be left out without moving anything the player is steering with. Leave the sailing bar alone.

### Audio
- No audio code or direct dependency exists. The cached `oto` v3.5.1 loads ALSA at run time (`driver_alsa_unix.go:77`), so CI should not need a new package [C, not built].
- The roadmap's one piece of real player feedback is about sound: "Players heard the looping bells as beeping" (`docs/ROADMAP.md:1167`).
- Use short one-shots only: cannon, hit, splash, surrender. Natural hooks are `volley` (`battle.go:174`) and the impact branch in `battleTick` (`battle.go:240-253`). Add mute at the same time.

### Balance simulation in CI
- The probe files are most of it. The 30-seed courier run took 14 s [M].
- World generation dominates. The battle probe took 103 s for 300 fights, and about 90 s of that is building 300 worlds at 0.3 s each.
- Shard it by process, not goroutine. `processTick` reads the global `ViewType` (`main.go:37,203`), so parallel voyages in one process would race.
- Report changes in ranges. Fail the build only on structural facts, such as "a merchant can sink you" or "no seed leaves the player stuck".

### Web and itch.io builds
See section 2. The web build is much closer than expected.

---

## 2. What I tried

### Web build [M]
`GOOS=js GOARCH=wasm go build` **succeeds with no source changes**, and the game plays in headless Chrome (`_out/web-06-M.png`).

| Item | Result |
| --- | --- |
| Size | 40.7 MB stripped, 20.1 MB gzipped |
| Build world in browser | about 0.9 s |
| Animation callbacks | 42-44 per second in headless Chrome; retest on a real browser and a weak laptop |
| Save | **Broken:** "Cannot locate the save folder." (`voyage_menu.go:64`, `_out/web-04-S.png`) |
| Settings, career unlock | Same cause (`main.go:677`), so not kept between visits |
| Tunable `.cfg` files | Not found, so the matching built-in defaults apply |
| Console | Over 1,400 log lines in a short session |

**Save fix prototyped** in `_variants/web`: two small storage files plus about 17 changed lines, using browser `localStorage`. Saving and loading in the same session worked (`_out/web2-04-S.png`, `web2-07-R.png`). I did not test a page reload, and the unlock file still needs the same treatment.

### Desktop builds [M]
With `CGO_ENABLED=0`, Windows, Linux and Intel Mac binaries all cross-compile from this Mac. I did not run them. `scripts/package.sh:33` rejects Windows, and CI covers only Ubuntu and macOS (`compliance.yml:19`).

### Startup, tick cost and density [M]
10 seeds for cost, 1,000 ticks each. 30 seeds for density and the courier bot.

| World | Boot ms | Tick µs (median) | Ocean views with a ship | Courier crossing at 1x | Ship visible on crossing | Longest empty gap | Root tests broken |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 800x800, 150 ships (today) | 299 | 47 | 6% | 38 s | 11% | 119 s | 0 |
| 800x800, 300 ships | not run | not run | 11% | 38 s | 20% | 72 s | not run |
| 800x800, 600 ships | 302 | 189 | 19% | 38 s | 30% | 65 s | **4** |
| 480x480, 150 ships | 119 | 46 | 14% | 23 s | 20% | 66 s | **49** |
| 400x400, 150 ships | 86 | 45 | 19% | 20 s | 27% | 51 s | **54** |

- Performance does not constrain any of these options. A tick has a 250,000 µs budget.
- Adding ships fills the sea but does not shorten crossings. Shrinking the map does both.
- Four times the ships makes trade harder: profitable port pairs fall from 21% to 10%.
- Debug logging ships enabled (`main.go:34-35`). Every NPC step is logged (`cmd/npc/npc.go:302`). It raises the median tick from 47 to 222 µs and writes about 4.6 KB per tick, or roughly 66 MB per hour at 1x. Turn it down before giving anyone a build.

### Test coupling [M]
There are 338 tests, 245 of them in the root package (excluding probes).

| Static count | Tests |
| --- | --- |
| Build a real voyage | 167 |
| Use a literal seed | 157 (149 use seed 42) |
| Literal map coordinates | 45 |
| Name a specific port | 12 |
| Literal gold or price | 29 |

Literal seeds overstate the damage, so I made each change and ran every root test in its own process:

| Change | Tests broken |
| --- | --- |
| Map 400x400 | 54 (9 by panic) |
| Map 480x480 | 49 (47 the same) |
| All goods prices doubled | 10 (9 root, 1 economy) |
| Starting gold 50 to 80 | 7 |
| 600 ships | 4 |
| `battleRange` 5 to 9 | 0 |

Run normally, one panic aborts the root package and hides the rest: the 400x400 run reported 5 failures, not 54.

**Suite speed:** the root package took 155 s and built 491 worlds taking 151 s, **97% of the time**. About half of world building is port distance maps (`cmd/town/heatmap.go:34`). Reusing generated worlds in tests, or a smaller map, would speed up tests and simulations together.

---

## 3. Save compatibility

A save stores the seed and changed state. Loading rebuilds the world from the seed, then checks the save against it (`voyage_save.go:200`). I loaded a real save into changed builds [M]:

| Change | Result | What the player sees |
| --- | --- | --- |
| Map size, version not raised | Rejected as damaged | "Cannot read save." Misleading |
| 600 ships | Rejected as damaged | Same |
| Prices or starting gold in `economy.cfg` | Rejected | "Restore the original economy.cfg" |
| **A new tunable, nothing else** | Rejected | Same, though the player changed nothing |
| Letter pay formula in Go code | **Rejected as damaged** if a letter is aboard | "Cannot read save." |

- The config check is exact equality on the whole struct (`voyage_save.go:202,208`), so adding any tunable with a nonzero default breaks every save.
- The letter case comes from recomputing pay on load (`voyage_save.go:373-397`).
- Constants outside the config, such as `battleRange` and `foodPrice`, change silently under an existing voyage.

**Fix prototyped** in `_variants/cfgsave`: a voyage finishes under the config it started with, and missing tunables take defaults. A save then loaded after a price change, a starting gold change and a new tunable. The full root suite passed except `TestRejectedSaveKeepsLiveVoyage`, which asserts the old rejection. It still needs range checks on the saved config, since a value such as zero ticks per day would crash.

**Recommended policy**
1. **Before 1.0, promise nothing across world changes, but say so clearly.** Raise `voyageVersion` (`voyage_save.go:22`) whenever map size, port count, ship count or generation changes. Add a test that hashes the world for one seed and fails if it changes without a version bump.
2. **Balance changes must not end a voyage.** Adopt the prototype.
3. **Never overwrite an incompatible save.** Name files by version, for example `voyage-v3.sav`, and keep the previous build downloadable.
4. **Make world changes once.** Batch map size, ship count and port count into one release.
5. **Write no migration code before 1.0.** Keep `testdata/voyage-88b2ee7.sav` until the first bump, then replace it.

---

## 4. Process

**What the record shows**
- The roadmap is 2,270 lines. Of its 128 sections, 118 mention scripts, seeds or captures (keyword count) [M].
- It is candid about the gap: "The scripted runs do not cover first-time comprehension" (`docs/ROADMAP.md:237`), repeated at lines 1151, 1266 and 2225. One "screen-guided run" was played between captured frames with the clock stopped (line 369).
- The bells are the one clear case of player feedback I found, and that feedback removed a feature. The scripted check had only confirmed that the clips were playing.
- The issue template asks for seed, inputs and outcome, which a script can always satisfy (`.github/ISSUE_TEMPLATE/playable-change.md`).
- About 99 commits in a day (given, unverified) is far faster than anyone can play the result [O].

**Changes I recommend**
1. **Rename the evidence.** Use "scripted check" for scripts and reserve "playtest" for a person at the controls who did not build the feature.
2. **Gate on people.** Do not start the next slice until about five people, mostly first-timers, have played the last one. Watch silently and record where they stop, what they misread and whether they start again unprompted.
3. **Write the kill criterion first**, in the issue, before any code. Add "What result would make us remove this?" to the template.
4. **One open gameplay slice at a time.** Fixes can continue alongside.
5. **Budget complexity.** A new system must replace or hide one. Count dock rows and sailing commands in CI and show the change in each pull request.
6. **Move history out of the roadmap.** Keep one page of current priorities and archive the logs. A 2,270-line file cannot steer anything.
7. **Play it yourself weekly** from a fresh start, without a script, and write down the first boring minute.

---

## 5. Recommended sequence

Each slice is playable. Thresholds are starting points [O]: with five players they are warnings, not statistics. Fix them before the test, not after.

| # | Slice | Depends on | Kill or change course if |
| --- | --- | --- | --- |
| 0 | **Shareable build and baseline.** Web save fix, quieter logs, Windows zip, saves that survive balance changes. Test today's game on five people. | None | The web build is unplayable on an ordinary laptop. Drop web and use desktop zips. |
| 1 | **A fight you can lose.** Tune range, time limit and enemy damage in the `B` start. Separate battle damage from clash. Add four one-shot sounds. Run battle simulation in CI. | 0 | Fewer than 3 of 5 choose a second fight unprompted after two tuning rounds. Stop and rethink combat before building on it. |
| 2 | **A second threat.** The customs cutter shoots during battle. | 1 | Players cannot say what hit them, or fights are no more interesting than slice 1. Remove it and never build N hostiles. |
| 3 | **One world reset.** Choose map size, ship count and prices together. Raise the save version. Replace seed-42 lookups with fixtures that find a port or ship by its properties. Fix nearest-port trade. | 1 | Players still fast-forward through most of a crossing. Cut free sailing between ports rather than shrinking again. |
| 4 | **Prize money buys fittings.** Three slots, each changing how a fight plays. Hide dock rows that are not yet relevant. | 2, 3 | Most players buy the same fitting, or cannot name what it changed. Cut to one meaningful upgrade. |
| 5 | **Pressure and an ending.** Threat grows with time and notoriety and ends in one boss. Replace the three-letter title as the main goal. | 4 | Players finish or quit without noticing the clock, or feel rushed before understanding the fight. Make it depend on notoriety only. |
| 6 | **Runs that matter.** Autosave for all, with ironman as an option at first. | 5 | Players blame the game for their deaths, or do not start a second run. Keep it optional. |
| 7 | **Crew interruptions.** One generic event screen and three events tied to fights or the clock. | 5 | Players dismiss events without reading. Stop at three. |

**Why this order**
- Slices 1 and 2 use a fixed battle scene, so they need no map change and break few tests.
- Slice 3 comes before fittings and the clock because prices and crossing time set both. Tuning them earlier means tuning twice.
- Slice 3 comes after the fight because a denser sea only adds more of whatever an encounter is. If encounters are dull, density makes that worse.
- Permadeath comes late because it multiplies the cost of every unfair death.

**Do not start yet:** general multi-ship combat, save migration, new crew systems, looping music, or a rewrite to remove the global `ViewType` (126 references, with 351 writes in tests). Work around that global instead.

---

## Reproducing this

Run from `opus-build`. Go ignores `_variants/` and `_out/`.

```sh
go test ./...                                                # baseline, all packages pass
go test -run 'TestBuildCost|TestBuildDensity|TestBuildLogCost' -v .
python3 -I _out/scan.py                                      # static test coupling
_out/iso.sh size400                                          # each root test in its own process
bash _out/trace.sh                                           # reference counts
GOOS=js GOARCH=wasm go build -o _out/web/game.wasm .
node _out/drive.mjs _out/web2 _out web2 Space,V,S            # drive the browser build
PW_SAVE=$PWD/_out/base.sav go test -run 'TestBuildSave$' -v .
```

- `iso.sh` accepts any folder name in `_variants/`: `base`, `size400`, `size500` (480x480), `ships600`, `prices`, `starting`, `range9`, `cfgsave`.
- `_out/zz_sink_test.go`, `zz_start_test.go` and `zz_letter_test.go` hold the sinking, seeded-start and letter-save checks. Copy one into a variant to run it.
- I added `zz_build_test.go`, `_variants/`, `_out/` and this report. No game source in the `opus-build` root was changed.

## Limits

- No human played anything for this report. Every bot result describes rules and rates, not fun.
- The sinking bound covers one merchant against a full-hull starting crew. It excludes forts, customs and existing damage.
- The browser check used headless Chrome on a fast machine, with no real itch.io upload, touch input or audio.
- I read `dock_ui.go`, `overlay.go` and `input.go` in part, focusing on the paths these changes touch.
