# 07 · Technical plan

Working design under the [foundation](00-foundation.md). It says how to build documents 01–06 without breaking the game or exhausting one developer. It designs no gameplay.

Labels: **[measured]** I ran it on 25 December 2026 in a copy of `cdf1eaf`, on one fast laptop (Apple M4 Pro, Go 1.26.4). **[code]** I read it. **[evidence]** comes from the [evidence folder](evidence/README.md). **[belief]** is judgement. Budgets and thresholds are **starting values**. Nobody has played any of this.

## 1. What this is for

A player should never think about this document. If it works, they feel these things:

- **My career is safe.** Close the tab, lose power, come back tomorrow. Your captain is where you left them.
- **The game stops when it matters.** At top speed a sail turns towards you, and the sea waits for your order.
- **They play by my rules.** A pirate's brig turns like your brig, because it is the same brig.
- **It remembers.** One robbery changes a purse, a friendship, a flag and a story, once each.

For the developer it must make one decision easy: *can I change this today and know by lunch whether I broke something?* Today a full test run takes over two and a half minutes, and it would not notice a large change to combat.

It serves pillar 2 (battle rules you can test alone), pillar 3 (ships that act without you), pillar 4 (one record of each deed) and pillar 5 (a career long enough to end). Pillar 1 it serves by getting out of the way.

**The three choices that matter most:**

1. **Build the duel as its own small package**, with no window, no map and no `GameState`. Leave the rest of the game's structure mostly alone.
2. **Store whole ships and people in the save.** Rebuild only the land from the seed.
3. **Give each consequence one path:** a deed is recorded once, and the log, regard, renown, sound and stopping all read that record.

## 2. What exists today

### Shape of the code

About 130 root files share one `GameState` in `main.go`. Packages under `internal/` hold sailing, markets, map, traders and drawing.

| Area | Where | Finding | Verdict |
| --- | --- | --- | --- |
| Fixed-step time | `travel.go` `advanceTravel`, `main.go` `processTick` | Whole ticks only. Drawing never moves the world. | **Keep** |
| Order inside a tick | `sailing_tick.go` `resolveSailingTick` | TP-8 shares calendar, markets, wind, captain decisions and trader movement between sailing and time ashore. Contacts and upkeep depend on who is at sea. Deeds settle before stops. | **Keep** |
| Random streams | `main.go` `newVoyage` | Separate seeded streams. Wind and traffic positions are saved. | **Keep**, add rules for new ones |
| Safe writes | `internal/storage` `Write`, `careers.go` `writeCareer` | Temporary file, flush, rename, checksum, previous copy | **Keep** |
| `ViewType` | `main.go`, declared in `internal/world/world.go` | One global: 126 uses in 27 source files, 562 in tests [measured] | **Wrap.** Do not rewrite. |
| Screens | `views.go`, `input.go`, `action_bar.go` | TP-5 routes keys, panels, full-window drawing and actions through the view table in `views.go` | **Keep** |
| Stopping travel | `travelRate` | TP-5 keeps speed writes in `travel.go`. Interruptions clear the remaining frame and the highest priority report wins at tick end. | **Keep** |
| Player's target | `pursuit.go` `pursuit`, `quarry` | One slot. Battle state lives inside it. | **Keep the slot.** Battles are one against one. Take the battle out. |
| Other ships' intent | `internal/npc/intent.go` | TP-7 gives each trader a one-tick order. Only a contested ship uses the flagship contact. The voyage battle still supplies pace and fort information. | **Keep** and extend for WP-1 |
| Customs cutter | `customs.go` `cutter`, `cutterID` | One ship with its own type. 42 uses in 16 files [measured]. | **Leave until 06 replaces it**, then delete |
| Trading sloop | `fleet.go` `tradeSloop` | Another ship type of its own | **Wrap**, then move to the shared ship record |
| Flagship and traders | `internal/ship`, `main.go`, `internal/npc/npc.go` | TP-6 shares hulls, condition and fittings. Format 4 restores the actual roster, captains, both route endpoints, cargo and navigation. Only older files need the original seeded roster. | **Keep** |
| Ship identity | `internal/ship/identity.go` | The flagship and traders draw IDs from one saved counter. Older ships keep their existing references. | **Keep** |
| History | `captains_log.go` `record` | TP-8 records letter deliveries once for the log, standing and service. The last 1,500 entries are for reading. Only older saves rebuild career totals from them. | **Keep** |

### Saves

A save is the seed plus changes. Format 4 restores the saved roster. TP-8 writes format 5 to separate files so format 4 builds keep their own checkpoint. NC-7 writes format 6 the same way, because a format 5 build would skip a battle in progress and the days it owes. WP-2 writes format 7 so format 6 builds retain their checkpoints when a pirate signals a trader or takes cargo. WP-4 writes format 8 separately for local verdicts, petitions and personal regard. Earlier scores of −2 and −1 become −50 and −12. Positive scores scale by 20. Older mail has already incurred its penalties. WP-5 writes format 9 separately to preserve shipment numbers, signed targets, proof and patent dates. Older state letters receive a serial without charging the target again. Unspent league letters lapse. Earned bounties remain payable. Format 10 stores the naval station, navigation, escort target, expiry and naval testimony separately from format 9 careers. Earlier saves start with the patrol in harbour. TP-10 writes format 12, because an older build would load the new book and quietly lose every officer’s regard. Format 5 requires `Progress` for the last deed number, deliveries, distinct ports sold at and contraband units. Until TP-3, `restore` also rejected a save if any value in `economy.cfg` or `sailing.cfg` changed, or if a tunable was added [evidence].

### What I measured

| Question | Result |
| --- | --- |
| Why are tests slow? | World building. I made tests build each seed's land once and copy it. The root package fell from **157.8 s to 15.7 s**, all 245 tests passing, also in shuffled order. |
| Does the small sea help? | Yes. With the economy patch, building a world fell from 376 to 37 ms, live memory from 85 to 8 MB and a quiet tick from 71 to 21 µs. Ship and port counts changed too. |
| Does the browser cost more? | About 3–5 times per tick: 235 µs on today's sea, 112 µs on the small one, run under Node. |
| Do seeds match across machines? | Land, ports and starting state were identical for 40 of 40 seeds on Apple, Intel and browser builds. |
| Do voyages replay across machines? | **Not to the last digit.** Over 2,000 ticks, stored fractions differed between Apple and Intel builds on 36 of 40 seeds. Ship positions, cargo and stock matched on all 40. Intel and browser hashes agreed on the 5 seeds I compared. |
| Can that be fixed for battles? | Rounding positions, heading and speed to 1/4096 after each step gave identical final values in 2,000 of 2,000 throwaway duels on all three builds. Without rounding, 1,369 differed in the last digits, though none changed its outcome. |
| How fast can duels run without the world? | 2,000 duels, 1.35 million steps, in **2.2 s**. Today's battle bots spend about 90 of 103 s building worlds [evidence]. That kernel used 01's movement and crude guns, so expect the real one to be slower. |
| Do saves survive a browser reload? | **Yes**, in headless Chrome with the browser-save patch. This was untested before. Chrome allowed about 4.8 million characters in total. A save took 60,000. |
| Can old careers take new rules? | I removed the two config checks. Saves loaded and sailed on after a new starting purse and after larger and smaller holds. Only the test that demands rejection failed. |
| Does turning the log down work? | Not to `Info`, because every trader's step is logged as `Info`. Debug and Info both wrote 3.9 MB per 1,000 ticks and made ticks four to five times slower. At 64× that is about 1 MB a second. `Warn` wrote nothing. |
| Does sound break builds? | Linking Ebitengine's audio and Vorbis packages cross-compiled for browser, Windows, Linux and Mac, adding about 0.5 MB. I played nothing. |
| Does fast travel overshoot a stop? | I suspected it. In 24 of 24 course endings at 64×, no extra tick ran. The reason for one interrupt path is consistency, not a known bug. |

Two warnings. Cross-machine agreement was tested on sampled seeds, so it is strong but not a proof. The browser timing came from Node, without drawing.

### Already possible, not finished

TP-1 landed. `make package-web` and `make package-windows` write ZIPs, and CI builds both. `internal/storage` keeps saves, settings and unlocks in files or in `localStorage`. `make test-web` saves in a real Chrome, reloads, restarts the browser and loads the same voyage. [Measurements](evidence/browser-build.md). Nobody has run the Windows build.

TP-3 landed with CA-3. `career_file.go` reads and writes the format in 3.10, `careers.go` decides when to save and which file to open, and `careers_ui.go` lists the captains. [How saves were attacked](evidence/trusted-saves.md).

TP-7 separates captain decisions from sailing. A contact shows identity, position, heading, hull class and a waterline band. Route and encounter state regenerate orders after a load. [Traffic replay and timings](evidence/trader-decisions.md).

TP-8 runs [a year ashore](evidence/year-ashore.md) from the title with **Y**. The preview uses its own voyage. CA-4 will choose the return berth and prepare the ship after a loss.

## 3. The design

### 3.1 Where code goes

![Which code may depend on which](sketches/07-boundaries.svg)

| Place | Holds | May import |
| --- | --- | --- |
| `internal/ship` (new) | Hull table, fittings, condition, derived speeds | Standard library, `internal/common`, `internal/economy` |
| `internal/battle` (new) | Setup, steps, enemy captains, moments, result | The above |
| `internal/people` (new) | Persons, regard, memories, promises | Standard library, `internal/common` |
| `internal/npc`, `internal/town`, `internal/sailing`, `internal/world` | As today | As today |
| `internal/game` | Input, screens, scenes, saves, glue | Everything |

**One rule carries most of the weight:** the three new packages never import Ebitengine, `internal/world` or `GameState`. A test runs `go list -deps` and fails if they do. Today `internal/npc`, `internal/town` and `internal/player` pull in Ebitengine through `internal/world` [measured]. Leave them.

Do not break up the game package, `internal/game`, introduce an entity system, or make the map size a run-time setting. Each is weeks of work that no player would see.

**Refactor now, wrap, or leave**

| Now, before features need it | Wrap and move on | Leave alone |
| --- | --- | --- |
| Test world building | `ViewType` behind a screen table | `internal/game` |
| Save envelope and storage | `pursuit` as "the ship I selected" | Drawing, glide, ocean shader |
| Battle outside `GameState` | `tradeSloop` until it can use `Ship` | Drawing imports in `internal/npc`, `internal/town` |
| One stop, one screen table | Old log entries | Helm, course plotting, wind |
| One ship record, before NC-7 | `cutter` until 06 WP-6 and WP-7 | The two config files for sailing and prices |

### 3.2 The battle module

The voyage hands over a `Setup`, waits, and gets one `Result`. Fields belong to [01](01-naval-combat.md).

```go
package battle

func New(s Setup) *Fight
func (f *Fight) Step(a, b Orders) []Moment // one 0.25 s step
func (f *Fight) Decide(side Side) Orders   // the enemy captain
func (f *Fight) View() View                // read-only, for drawing
func (f *Fight) Done() bool
func (f *Fight) Result() Result
```

- **Both sides use the same `Orders`.** The player's keys and the enemy captain produce the same type. Neither can do what the other can't. A bot is another source of orders.
- **`advanceTravel` branches before `processTick`.** With a fight open, only the fight steps. The voyage is frozen.
- **`Moment`s are the only output during the fight.** Drama, sound and the log read them. Ignoring them must not change the result.
- **Round once per step.** Position, heading and speed go to the nearest 1/4096 after movement. Counts, deadlines and random draws are whole numbers.
- **Settle once.** `settle(result)` checks the encounter ID against `lastSettled`, applies damage, wounds and deeds, opens the prize choice if there is one, and stores the ID. Calling it again does nothing. The time cost runs as normal ticks only after that choice is applied. Save the pending choice and the ticks still owed, so a reload resumes at the right point.
- **A battle never spans two saves.** Quitting restarts the fight from the same setup and seed, as [05](05-career.md) asks.

That last rule settles a conflict. 01 asks to save every shot in the air. That was right for today's battle and is needless here. A setup is small and always valid. Tests that need a mid-fight copy can clone the `Fight` in memory. Drop saved flight from NC-7.

If a new build changes battle rules, an unfinished fight restarts under the new ones.

### 3.3 One ship

```go
type Ship struct {
    ID, Name  string
    Hull      HullID          // sloop, brig, merchantman, frigate
    Fittings  []FittingID
    H, S, G   int             // hull, sails, guns: 0–100 remaining
    Nav       entities.Navigation
    Cargo     []Lot
    Hands, Wounded, Sick, Experience, Morale int
    CaptainID string
}
```

- The player, traders, pirates, navy and the trading sloop all hold one. [03](03-economy-ships.md) owns hull numbers, in a Go table in `internal/ship`.
- **Derive, never store:** speed, free hold, working guns, minimum crew. `sailingCfg` becomes the same for everyone, and `FineSailsPurchased` becomes a fitting.
- `damage` counts up today. Convert `H = 100 − damage` once, then delete `damage`.
- The battle's crew track C is worked out from hands. Never save both.
- `entities.Navigation` already describes a ship under way. Move the type to `internal/ship` if its image import gets in the way.

**Numbers for names.** One saved counter per voyage gives `ship-57`, `person-9`, `enc-12`. Never reuse one, never build one from a position, never look one up by list index. Ports keep their tile IDs, which are fixed within a chart.

### 3.4 Captains with intentions

[06](06-world-people.md) owns what each calling wants. The structure is small:

```go
type Intent struct {
    Goal     Goal     // cruise, close, hail, flee, return, deliver, station
    TargetID string
    LastSeen common.Coordinates
    SeenTick, GiveUpTick int
    Resume   Goal     // what they were doing before
    Ignore   map[string]int // ID → tick, never iterated
}
```

- Every other ship has one. `Engagement` and `customsCutter` disappear into it.
- **Deciding and moving are separate.** All captains decide from the same start-of-tick view. Then ships move, in list order as now. Deciding must be cheap and must not change anything.
- **The player appears as a contact**, with the visible facts 06 allows. An AI captain cannot reach `GameState`, so it cannot cheat.
- `gs.pursuit` stays as the ship *you* selected. Do not make it a list. The foundation rules out fleet battles.
- Ships fighting each other out of your sight use 06's integer rule, never the battle module.

### 3.5 People and memory

*Built in TP-10.* One book of `Person{ID, Name, Born, Flag, Calling, Home, Ship, Dead, Regard, Injury, Kindness, Meeting}` for the eight principals, officers and former officers. An ordinary trader gets a person only when something happens worth remembering. A hail isn't enough. Ordinary hands never do. Whoever beat you still needs a record.

**Regard has one home.** 04 and 06 both use it. Officers keep skills and wounds in the crew record, and `officer-<home number>` finds their person in any post or ship. Keep at most three memories each: the worst injury, the last kindness and the last meeting.

- The book is saved with the voyage and reached through `gs.company.book`. Read a ship's captain with `relationWith`, and change them through `skipper`.
- It holds at most 60 people. Past that, the stranger with the weakest feelings forgets you first. A stranger who loses their ship leaves the book.
- Regard is for the captain in command. Officers carry theirs to a successor, except for a promise the late captain broke. Everyone else starts again.
- **Added in WP-9**, all optional, so the format number did not move. A `Person` can hold one `Promise{Ship, Shipment, Port, Made, Beside, Warned}` and a `Due` tick for when they sail again. A `Memory` can name someone else (`Who`) and a `Shipment`, so one encounter is judged once.
- Bell and Bobbin are `bell` and `bobbin`. `meetPrincipals` seats them in a new career and in an older save when it loads. Bobbin takes over an existing French trader, or waits ashore until one is free, so no ship is added. `npc.Byname` holds a captain's name without touching the seeded one.
- A promise follows the ship and the shipment, not the name. `promiseTick` settles it at the berth. `principalTick` gives a captain who lost a ship a year ashore.
- Old `PayTrust` and the old score under each ship convert once, in `people_migrate.go`. [What changed and what didn't](evidence/tp-10-people.md).

### 3.6 Time and the career calendar

- One clock. `careerDate(tick)` turns it into a date. Age, months and birthdays are computed, never stored. Label changes belong to 05's CA-1.
- `TicksPerDay` keeps its name in code and comes to mean ticks per month. Rename it in CA-1, when every caller is open anyway. Its value stays 240 and is no longer read from a file.
- **`passMonths(n, reason)`** runs real ticks with your ship absent. 05 suggests 240 ticks per frame. That is about 27 ms in a browser on the small sea [from the measured 112 µs], before 06 adds work, so it would stutter. Run ticks until 8 ms have gone, draw, continue. Always finish the same total. Frame count must never affect results.

**Order within a tick.** Name these phases in `processTick` and keep them fixed:

`calendar → markets → wind → decide → move you → move others → contacts → wear, stores and crew → news → deeds → stop?`

### 3.7 One record, many readers

```go
type Deed struct {
    ID, Tick     int
    Kind         DeedKind // delivered, robbed, released, struck, sank, promised…
    Actor, Target, Port string
    Good, Amount int
    Lawful       bool
    Encounter    string
}
```

The rule that changed the world calls `gs.happened(deed)`, once. At the end of the tick each reader gets the list in fixed order: log, memory (06), renown (05), scene triggers (04), cues (02). Buying and selling keep their batched log lines and need no deed until 05 or 06 wants one.

- Readers may ask for a scene or a stop. They may not create another deed in the same pass.
- Readers save their own totals. After that the log is only for reading. Keep its last 1,500 entries.
- This is a loop over a list. No subscriptions, goroutines or registration at start-up.

**Sound** follows [02](02-battle-drama.md): battle moments, deeds and scene pages become cues. The sound layer empties the list after `Update`. In tests it is an empty function. On mute or device failure the list is thrown away. Browsers hold audio until a key or mouse button is released [code], so the title screen's first press is the natural start.

### 3.8 One way to stop

```go
gs.interrupt(Stop{Level: Slow | Pause | Screen, Reason, Text, SubjectID})
```

Only `travel.go` may set `travelRate`. A small test searches for assignments elsewhere.

1. Any phase may ask. The tick finishes, so nothing is half done.
2. `advanceTravel` sees the request, drops to 1×, clears leftover progress and runs no more ticks that frame.
3. If several arrive, the highest wins: **loss, hostile turn, danger to the ship, a crew hearing or scene, arrival, news.** The others go to the log. An unseen scene waits for the next quiet tick.
4. The player's watch settings may lower news and arrival. They can never silence the first three.
5. During `passMonths`, stops are collected and shown afterwards, unless the reason for the skip has ended.
6. In a battle, nothing from the voyage can arrive. Its clock is stopped.

Changing sail or taking the helm also slows time. That is an order, not an alarm, so it gets its own `slowDown()` with no message.

### 3.9 One scene screen

02 needs victory and defeat scenes. 04 needs crew cards. 05 needs birthdays and endings. **Build the screen once, in BD-1.** CR-5 then adds triggers and prices to it.

- Add exactly two views, `ViewTypeBattle` and `ViewTypeScene`. Move all views into one table: title, keys, screen, whether it covers the map.
- A saved scene is `{Kind, Page, Subject IDs, Seed, Answers, Result}`. Save IDs and choices, never sentences, so a typo can be fixed in an old career.
- Scene text and conditions are Go tables. The compiler catches a misspelled effect. No scripting language, no JSON editor.
- Each choice has one list of effects. The screen prints it, the check reads it, the action applies it. The price shown is therefore the price paid.

### 3.10 Saves

**What is stored whole, and what is rebuilt**

| Rebuilt from the seed | Stored |
| --- | --- |
| Land, sea, port places and names, distance maps | Ships, captains, people, markets, crew, deeds' totals, calendar tick, open promises, pending fight or scene |

**File layout.** A short text marker, a checksum, then a one-line JSON header, then the voyage as compressed JSON:

```json
{"format":3,"chart":3,"build":"0.4.1","kind":"current",
 "captain":"Mara Bell","date":"July 1697","ship":"brig"}
```

The title screen can then describe a file it cannot open.

**Policy**

1. **`chart`** goes up when the same seed makes different land or ports. A test hashes three seeds and compares them with a stored value, so nobody can forget.
2. **`format`** goes up when a field changes meaning. A new field whose empty value means "as before" needs no change.
3. **Never overwrite a file you can't read.** Names carry the format, the chart and the career: `career-f3-c2-<career>-current.sav`. A new sea then never shares a path with an old career. Say: *"Captain Mara Bell sails in version 0.4. This version can't open that career. Your file is safe."*
4. **At most one break per published build.** Batch breaking changes between releases. Write no migrations before 1.0. After 1.0, support one version back.
5. **The build's rules apply to every career.** Store what you own and what was agreed, such as a signed fee. Look up prices, wages and hull numbers in the current build. Delete both config checks.
6. **A session replaces only a file it wrote or read itself.** Anything else belongs to another window or can't be read, so the voyage carries on under a new career ID. No file is locked, and nothing is replaced in silence.

Point 5 reverses the [config-in-save patch](evidence/patches/config-in-save.patch), which froze the rules a voyage began under. A career now lasts hours. Freezing would keep a tester on a bug you fixed last week, and every balance report would describe different rules. Store the starting purse, because the log compares against it. If a smaller hold leaves you overloaded, keep the cargo and refuse more. Replays of bugs need the same build anyway, and the header names it.

**When and where**

| File | Written | Used by |
| --- | --- | --- |
| `current` | On docking and leaving, each month at sea, before and after a battle, after any choice that can't be undone, on quitting, on losing focus | Continue |
| `previous` | The last good `current`, just before it is replaced | Automatic fallback if `current` is damaged |
| `harbour` | On leaving port. Not written with 05's Iron log. | Return to last harbour |

- Desktop: flush to disk before the rename. Today `writeAtomic` doesn't, so a power cut could leave an empty file.
- Browser: the same names in `localStorage`. A closed tab gives no reliable warning, which is why monthly and lost-focus saves matter.
- Browser storage can vanish. WebKit describes [clearing a site's storage](https://webkit.org/tracking-prevention/) after seven days of Safari use without any interaction with it, and treats embedded pages more strictly. itch.io embeds games in a page. So offer **Save to a file**, and accept a dropped file, which Ebitengine supports. The download works in Chrome. A real drop hasn't been tried by hand.
- Size: 174 bytes per log entry [measured], so a capped log adds about 0.35 million characters in the browser. Aim for a career under 1 million, leaving room for three files.
- **`validate` checks, it doesn't re-derive.** Check bounds, IDs and duplicates. Do not recompute an old fee from today's formula. That is what rejects good files now.

### 3.11 Randomness and repeatability

- **Promise:** the same build on the same kind of machine, with the same seed and orders, gives the same career. Compare across machines with rounded values.
- **Two kinds of random draw.** Wind and traffic keep running streams, which are saved. Everything else draws from a hash of voyage seed, purpose and event ID. Adding a pirate then cannot change tomorrow's wind.
- Never iterate over a map to decide anything. Sort by ID first.
- Never use time of day, frame count, zoom or window size in a rule.
- Cosmetic randomness gets its own source and is never saved.

### 3.12 Tests

| Layer | Speed | Tests |
| --- | --- | --- |
| Pure packages | Milliseconds | Hulls, battle rules, regard |
| **Drawn charts** | Milliseconds | `testChart(t, "~~#", "~P~")` for sight, collisions, chases. `TestPortRoute` already builds land by hand. |
| Real worlds, shared land | About 60 ms a test | Markets, routes, whole journeys |
| Many seeds | Seconds to minutes | `make sim` |

**Shared land.** Built in TP-2. `openChart` in `chart_cache.go` keeps the last generated chart and gives each voyage its own copy, in the game as well as in tests. Distance maps never change after building, so copies share them. Traders are created fresh. `make test` splits the root tests across up to eight processes. `TestCachedChartSailsLikeAFreshOne` sails 500 ticks on a new chart and on its copy, and fails if anything differs.

**Fixtures.** `testkit_test.go` holds `testChart`, `findPort` and `findShip`. Use them in new tests. `TestChartsMatchTheirVersions` hashes the land, ports and starting traders of three seeds on every chart a save can carry. To change the sea, add a `common.Sea` with a new chart version and keep the old ones. `oldSea` opens a voyage on chart 3, for a passage scripted around one coast.

**Letting go of seed 42.** 149 root tests use it [evidence], and the smaller sea breaks about 60. Do not rewrite 149 tests. When ES-1 lands, sort only the broken ones:

1. Its feature is being removed: delete the test with the feature.
2. It needs "a port with cloth" or "a stronger trader": ask for that, with `findPort` or `findShip`, and fail clearly if there is none.
3. It needs a coastline: draw one.

Keep one long scripted journey on one seed and allow it to be re-recorded. No new test may name a port, a coordinate or a price that the test isn't about.

### 3.13 Balance simulation

Raising battle range from 5 to 9 broke no test at all [evidence]. A simulation is the only thing that will notice such changes. It says whether rules work, never whether they're fun.

| Run | Measures | Size | Expected cost |
| --- | --- | --- | --- |
| **Duels**, every pull request | Win, escape, length, hull left, for sensible and foolish captains, by hull pair and wind side | 6 captains × 4 pairings × 200 seeds | About 5 s from my kernel. Limit 60 s. |
| **Livelihoods**, nightly or `make sim` | Median and worst-quarter income, stuck voyages, months to a brig | Mail, trade, raid × 40 seeds × 24 months | About 20 s by arithmetic. Limit 5 min. |
| **Careers**, nightly | Losses, recoveries, bankruptcies, renown, memory, save size | 40 × 300 months | About 1 min now. Limit 15 min. |

**Fail the build** only on facts: a voyage ends stuck, gold appears from nowhere, two runs disagree, neither ship can ever win, a save doesn't reload to the same state.

**Report, don't fail,** on balance. Print the change against `testdata/sim-baseline.json`. If a median moves over 10%, the pull request updates the baseline and says why. Targets come from their owners: 01 wants 2–4 minute contested duels, 03 wants 8–12g a month.

Run separate processes, not goroutines, for anything touching `GameState`. `ViewType` is shared, so parallel voyages would interfere. Duels have no such limit.

### 3.14 Keeping today's game playable

**No branch that lives for months, and no pile of switches.** The trunk always holds one playable game.

- **New combat grows in the title screen's Battle entry.** It is a practice fight. Voyages keep the old battle until NC-7 swaps them, and the same change deletes the old one.
- **One development switch, `-preview`,** turns on unfinished voyage features. At most two at a time. Each names the slice that removes it.
- **The sea changes once.** Map size is fixed at compile time, so old and new seas can't share a build. Before ES-1, tag the last old-sea build and keep it downloadable as *Classic*. Don't maintain it.

### 3.15 Builds

| Target | Now | Do |
| --- | --- | --- |
| Browser | Plays and saves. | First choice for testers. ZIP with [`index.html` at its root](https://itch.io/docs/creators/html5), `wasm_exec.js` and the game. Show loading progress. |
| Windows | ZIP builds, never run | ZIP with `.exe`, configs, licences. Test by hand on a real PC. Unsigned, so expect a warning. |
| macOS | `make package` works, ad hoc signed | Keep. Add an Intel build when someone asks. |
| Linux | `make package` works | Keep |

CI builds both the browser and Windows ZIPs and compiles for macOS. A nightly run tests and packages the game on a Mac. Every build logs at `Warn`. `-log=debug` shows more.

### 3.16 Budgets

| Thing | Today | Limit |
| --- | --- | --- |
| Tick, desktop p95 | 47–71 µs average | 300 µs, including 06's 200 µs |
| Tick, browser p95 | 235 µs average | 1.5 ms. At 64× that is about 6.5 of 16.7 ms per frame. |
| New career | 0.38 s desktop, 0.76 s browser | 0.2 s, 0.5 s |
| A skipped year | – | 1 s desktop, 5 s browser behind a scene |
| Save | 0.08–0.5 ms to gather | 5 ms with writing, so no visible hitch |
| Browser download | 20.2 MB | 25 MB with 02's 4 MB of audio |
| `make test`, all packages | About 10 s. The root package alone took 158 s before TP-2. | 30 s |
| Log | Nothing in 1,000 ticks | Nothing in normal play |

Averages came from quiet runs on a fast laptop. TP-1 could only slow down that laptop, so p95 on an ordinary one is still unknown.

### 3.17 Keeping the plan true

- Code beats this folder about the present. The foundation beats everything about the future.
- Each pull request for a slice updates that slice's row in [README](README.md): *planned, building, playable, played, cut*. **Played** needs a person who didn't build it.
- When a slice lands, its document's section 2 changes in the same pull request. Only the owner document may change a number.
- A changed foundation number gets its own commit with the reason.
- New measurements go in `evidence/`, dated, with a commit hash. Never edit old ones. Mark them wrong in the index.
- `scripts/check-plan.sh` checks that links resolve, slice IDs are unique and every dependency exists.
- Reduce `docs/ROADMAP.md` to one page pointing here. Move its 2,270 lines to an archive.
- Add one question to the issue template: *What result would make us remove this?*

### 3.18 Worked example: the closed laptop

You are playing in a browser in July 1697, sailing for Moon Key at 64×.

1. Tick 21,310. A pirate's intent changes to *close* on you. The phase calls `interrupt(hostile turn)`. The tick finishes, speed drops to 1×, and no further tick runs in that frame. You see her wake bend.
2. She catches you at tick 21,359. You refuse her demand. The game builds a `Setup`, saves `current`, and freezes the voyage. It is the last tick of the month.
3. Two minutes in, your laptop dies.
4. Tomorrow you press Continue. The header says *July 1697, brig*. The fight begins again, same wind, same water, same enemy. You try a different first turn.
5. She strikes. `settle(enc-12)` runs once. Your hull is marked, the prize offer opens, and one deed is recorded. The log shows a line, she gains a memory, your renown rises. You hear a cheer, because a cue read the same moment.
6. You take the cloth. The game saves. You close the tab on that very screen. Tomorrow the cloth is still aboard, once.
7. Sixteen voyage ticks pass, ending at 21,375. The month turned at 21,360, so wages are due once.

## 4. Sketches

**A save the game can't open**

```
┌──────────────────────────────────────────────────────────────┐
│  Continue                                                    │
│    Captain Tobias Reed · March 1694 · sloop          Enter   │
│                                                              │
│  From an older version                                       │
│    Captain Mara Bell · July 1697 · brig                      │
│    Sails in version 0.4. This version can't open her career. │
│    The file is safe.                    [ Save to a file ]   │
│                                                              │
│  New career      Practice fight      Load from a file        │
└──────────────────────────────────────────────────────────────┘
```

**What one frame does**

```
Update
  │ input ─► orders
  ├─ scene open? ──► scene keys only ───────────────┐
  ├─ fight open? ──► fight.Step ─► moments ─────────┤
  ├─ skipping? ────► ticks for 8 ms ────────────────┤
  └─ sailing ──────► tick ─► deeds ─► stop? ──yes──►│ 1×, no more ticks
                       ▲               │no          │
                       └── more due? ──┘            │
                                                    ▼
                              log · memory · renown · scenes · cues
                                                    ▼
                                                  sound        Draw reads,
                                                               never changes
```

**Who holds a ship today, and after**

```
today                                    after
 player  = Avatar+hold+damage+company     ┐
 trader  = Npc                            │   Ship ◄── player commands
 cutter  = customsCutter                  ├─►  "   ◄── Intent (trader, pirate, navy)
 sloop   = tradeSloop                     │    "   ◄── sloop orders
 enemy   = pursuit.Battle                 ┘   Setup copies two of them into a fight
```

## 5. How it connects

| Document | It gives 07 | 07 gives it |
| --- | --- | --- |
| [01 Combat](01-naval-combat.md) | `BattleSetup`, `BattleResult`, `Moment`, `Orders`, rules, enemy decisions | `internal/battle` shell, stepping, seed, local map copied from the chart, `settle`, replay test, duel simulation. Restart instead of mid-fight saves. |
| [02 Drama](02-battle-drama.md) | `Scene`, `Cue`, scene screen (BD-1), sound layer (BD-4) | `interrupt`, view table, live moments in order, saved scene, audio that compiles on every target |
| [03 Economy](03-economy-ships.md) | Hull and fitting tables, `Lot`, bank, signed terms, income targets | `internal/ship`, chart version, stable IDs, conservation checks, livelihood simulation |
| [04 Crew](04-crew.md) | Skills, scene conditions and effects, officer records, `Ready` count | Triggers from deeds, keyed random draws, `answerScenes(t)` for tests, person IDs |
| [05 Career](05-career.md) | `Career`, `Deed` scoring, autosave moments, `careerDate`, loss table | Storage on every platform, three save files, `passMonths` loop, chronicle stored apart from careers |
| [06 World](06-world-people.md) | Goals and rules per calling, `Person` fields, postings, papers | `Intent`, decide/move phases, contact view, person table, time budget |

**Clashes between drafts, settled here**

| Clash | Ruling |
| --- | --- |
| 01 saves every shot in flight, 05 restarts the fight | Restart. Remove the flight-saving work from NC-7. |
| 01 lists `battle.go` and `steering.go` for NC-1 | Rules go in `internal/battle`. Root files only connect input and drawing. |
| 02 BD-1 and 04 CR-5 each describe a scene engine | BD-1 builds the screen. CR-5 extends it. |
| 05 runs 240 ticks per frame when skipping | Run for 8 ms per frame, same total |
| 05 and 06 both use `Deed` | One type, in 3.7. 05 scores it, 06 spreads it. |
| 04 and 06 both store regard | One value on `Person`, owned by 06 |
| [Build evidence](evidence/build-and-saves.md) freezes config in a save | Careers follow the build |

## 6. Build slices

Run `make` and `make test` for each. *Player* says what a person should notice. Several rightly say "nothing", so land those beside a slice that shows something.

| ID | Goal and scope | Likely files | A script checks | Player | Stop rule | Needs |
| --- | --- | --- | --- | --- | --- | --- |
| **TP-1 Send someone a link** | Browser saves, including when the browser blocks storage, settings and unlocks. Quiet log. Browser and Windows ZIPs. CI compiles both. | new `storage_js.go`, `storage_other.go`; `settings.go`, `career.go`, `voyage_menu.go`, `logger.go`, `internal/npc/npc.go`, `scripts/package.sh`, `compliance.yml` | Save, reload the page, load, same tick. With storage blocked, the title screen still opens and says careers can't be kept. Sailing 1,000 ticks logs nothing. ZIP holds licences. | It opens and still has their save | An ordinary laptop can't hold 30 frames a second: hand out desktop ZIPs and stop web work | – |
| **TP-2 Tests in seconds** | Shared land, drawn charts, `findPort`, `findShip`, chart hash | new `chart_build.go`, `testkit_test.go`; `main.go`, `internal/world`, `internal/town` | Same tests pass, shuffled too. A cached and a fresh voyage match after 500 ticks. Under 30 s. | Nothing | Any cached result differs: remove the cache, keep the rest | – |
| **TP-3 A save you can trust** | Header, versions, previous copy, flush, older-file message, file export. Careers follow the build. | `voyage_save.go`, `voyage_menu.go`, `splash.go` | Damage each file in turn, and the next one loads. Old v2 file survives byte for byte. New tunable, price or hold still loads. | Their old captain, by name | Export takes over two days: ship without it and say saves live in this browser | TP-1. Pair with CA-3. |
| **TP-4 A room for the duel** | `internal/battle` shell, rounding, order recorder, replay, import check, practice entry, first duel table | new `internal/battle/`; `travel.go`, `splash.go` | No forbidden imports. Same orders give identical results on Mac, Linux and browser builds. Voyage tick doesn't move. | A brig to escape from (NC-1) | The package needs `GameState`: stop and fix the setup | One PR ahead of NC-1 |
| **TP-5 One stop, one table** | `interrupt`, `slowDown`, view table | `travel.go`, `input.go`, `overlay.go`, `action_bar.go`, and 27 files of one-line changes | No outside writes to `travelRate`. Two stops in a tick show the higher and log the other. Every view has keys, title and a way out. | Alarms feel the same everywhere | Behaviour changes in more than wording: split by file | Before BD-1 grows a second scene |
| **TP-6 One ship** | `internal/ship`, player and traders use it, fine sails become a fitting, whole ships in saves, saved ID counter | new `internal/ship/`; `main.go`, `internal/npc/npc.go`, `hull.go`, `dock_ui.go`, `customs.go`, `fleet.go`, `voyage_save.go` | A sloop sails at the same speed as before. Remove a trader, save, load: it stays gone. IDs never repeat. | Another sloop handles exactly like theirs | Over two PRs: leave the trading sloop wrapped | TP-3. Before NC-7 and ES-4. |
| **TP-7 Minds of their own** | `Intent`, decide and move phases, contact view. Traders first, same behaviour. | new `internal/npc/intent.go`; `npc.go`, `sailing_tick.go`, `engagement.go` | Traders alone match the old run tick for tick. Reversing decision order changes nothing. Tick budget holds. | Nothing until WP-1's pirate turns | Matching old traffic takes over a week: accept new traffic, bump nothing, re-record one journey | TP-6. Before WP-1. |
| **TP-8 Months go by** | `passMonths`, named phases, deed list | `main.go`, new `deeds.go`, `captains_log.go` | A skipped year equals a stepped one. Frame size changes nothing. One deed reaches each reader once, across a reload. | A year passes behind a scene without a freeze | Skipping needs its own rules: stop, it must be the same tick | TP-5, TP-6. With CA-4. |
| **TP-9 The night watch** | `make sim`, baseline, nightly job, conservation and stuck checks | new `sim_test.go`, `Makefile`, workflow | Two runs give the same report. Creating 1g fails it. | Nothing | A report nobody reads for a month: delete that run | TP-2, ES-3 |
| **TP-10 One book of people** | `internal/people`, one regard value, memories, old trust converted | new `internal/people/`; `trust.go`, `former.go`, `company.go`, `voyage_save.go` | An officer leaves, returns as a captain, reloads: one person, same regard | A former officer knows them | More than 60 people stored after a career: tighten who earns a record | TP-8. With CR-7 and WP-9. |

### The order, across all documents

The [working order](README.md) is right in spirit. The code says to change three things.

1. **Two small slices go before the duel.** TP-1 and TP-2 cost little. Every later slice then runs tests ten times faster and can be sent to a person.
2. **Losing a ship must be fixed before anyone hunts you.** Loss today offers *Load save* or *New voyage*. The working order puts pirates in step 3 and recovery in step 4. Move recovery (CA-4) into step 3.
3. **Relabel the calendar before tuning income.** Monthly pay and dates (CA-1) change what "8–12g a month" means. CA-1 is cheap.

| Stage | Land in this order | Publish |
| --- | --- | --- |
| **A. Share** | TP-1 → TP-2 → TP-3 with CA-3 | **Build A.** Five new people play today's game. |
| **B. The duel** | TP-4 → NC-1 → NC-2 → TP-5 → BD-1 → NC-3 → BD-3 → BD-4 → NC-4 → NC-5 → NC-6 | **Build B** after NC-2, then as often as you like. Practice only. No save break. |
| **C. It counts** | CR-2 → CA-1 → TP-6 → NC-7 → TP-8 with CA-4 → BD-5 → BD-6 | Hold. Saves break here, and again in D's first step. |
| **D. One rung up** | *Tag Classic* → ES-1 → ES-2 → ES-3 → TP-9 → CR-1 → ES-4 → TP-7 → WP-1 → NC-8 → ES-5 → CA-2 → CA-5 | **Build C** after ES-3, one break. **Build D** at the end. |
| **E. A life** | CR-3 → CR-4 → CA-6 → CR-5 → CA-7 → CR-6 → CA-8 | One break at most |
| **F. Nations and names** | WP-2 to WP-8, with TP-10 before CR-7, WP-9 and CA-9 | By demand |
| **G. Long haul** | ES-6 to ES-9, WP-10, WP-11, CA-10, CR-8, remaining BD | When people ask for more |

**Watch the gate after NC-2.** If the duel fails its checks, stop there. [The README](README.md#gates-without-outside-players) says how to judge it without outside players. Stages C to G assume they do.

**What can run beside the main line:** BD-1 works with today's battle, CR-2 only removes screens, CA-1 only relabels. For parallel work, follow [the lanes](lanes.md).

**If time runs short, cut in this order:** TP-9's nightly careers, save export, TP-10 as a separate package, the Windows ZIP. Never cut TP-2, TP-3 or TP-6.

## 7. Risks and what would prove us wrong

| Risk | How we'd know | What to do |
| --- | --- | --- |
| **The plan is too big for one person.** The biggest risk. There are 66 slices across seven documents. | Stage B isn't playable after ten slices, or two stages pass with no outside player | Finish the current stage, publish, and cut stages F and G to one nation and three people |
| Groundwork becomes the hobby | Two TP slices in a row with nothing a player can see | Stop. The next slice must change something on screen. |
| The battle needs more of the voyage than a setup | `Setup` keeps growing after NC-3, or needs a callback | Add plain data. If a callback seems essential, the battle is trying to run the world. |
| TP-6 turns into a rewrite | Over two PRs, or over 40 tests changed | Give the player and enemies `Ship` first. Leave the sloop and cutter wrapped. |
| Shared land hides a bug between tests | A test passes alone and fails in company | CI runs one shuffled pass a night with the cache off |
| Following the build upsets players | They complain a career got harder overnight | Announce changes on the title screen. Freeze rules per career only after 1.0. |
| Browser is too slow on ordinary machines | Under 30 frames a second on a five-year-old laptop | Fewer distant decisions first, then a desktop download |
| Rounding doesn't keep replays in step | TP-4's three-build test fails | Compare outcomes, not digits. Wrap products in `float64()`, which stops the compiler combining operations. |
| Simulated balance replaces play | A pull request says "bots confirm it's fun" | Reject it. That sentence is banned by the foundation. |

## 8. Open questions for the owner

1. **Should the browser be the main way people play before 1.0?** I recommend yes, with desktop ZIPs beside it. A link gets more testers than a download.
2. **Should balance changes reach careers already under way?** I recommend yes until 1.0, announced on the title screen.
3. **May the large 800×800 sea retire as a "Classic" download, with no further fixes?** I recommend yes. Keeping two seas alive would double the work.
4. **Are unsigned desktop builds acceptable for now?** I recommend yes. Players will see a warning. Pay for signing only if testers turn away.

## 9. Requested changes to the foundation

1. **Change "Before 1.0, saves may break when the world changes"** to: *"Before 1.0, a published build may break saves at most once. Balance changes never break them, and apply to careers already under way. Always keep the old file."* The current wording says nothing about balance, and today a balance change does break them.
2. **Add to the battle contract:** *"The voyage is frozen during a battle. Quitting restarts the battle from its setup. A result is applied once."* Documents 01 and 05 disagree without it.
3. **Add to P5:** combat is the first *gameplay* built, after a shareable build and fast tests. Recovery from losing a ship comes before pirates who hunt you.
4. **Add three shared things to "Who owns what":** the scene screen (02), the `Deed` record (07, scored by 05 and spread by 06), and the regard value (06, also used by 04).
