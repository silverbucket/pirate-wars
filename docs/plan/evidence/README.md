# Evidence

[Follow the menu review and compare game screenshots](menu/README.md).

Kept so later work doesn't have to rediscover it. Everything here was made on 25 December 2026 against commit `cdf1eaf`, unless the file says otherwise.

**These come from scripted bots and code reading. No person has played any of it, so none of it is evidence of fun.**

| File | What it covers | Status |
| --- | --- | --- |
| [sound.md](sound.md) | BD-4 music, sea and guns, layered by place | The owner judged it from previews |
| [os-2-roaming.md](os-2-roaming.md) | OS-2 roaming traders, straits and freight income | 40 matched starts and 12 simulated years |
| [os-3-news.md](os-3-news.md) | OS-3 price news, how fast it ages and freight income | 40 matched starts and 6 simulated years |
| [os-4-letters.md](os-4-letters.md) | OS-4 short and long letters, ports seen and letter income | 40 matched starts and 20 charts |
| [os-5-pirates.md](os-5-pirates.md) | OS-5 three pirates, how often you meet one and freight income | 40 matched starts, 20 charts of voyages and 12 simulated years |
| [os-6-specialities.md](os-6-specialities.md) | OS-6 what each far port is known for and what the fittings are worth | 100 charts, 20 charts of voyages and 400 fights |
| [tp-10-people.md](tp-10-people.md) | TP-10 one regard for officers and captains, and how old trust converts | 164 careers from the build before |
| [wp-7-hunters.md](wp-7-hunters.md) | WP-7 navy hunters, escape odds and how often they find you | Playable save and screenshots |
| [wp-6-escort.md](wp-6-escort.md) | WP-6 naval protection | Crane breaks off as England changes partners |
| [wp-5-letters.md](wp-5-letters.md) | WP-5 rival fronts and proof | Take a bounty with or without a letter |
| [wp-4-friends.md](wp-4-friends.md) | WP-4 personal regard and national standing | A French friend and a closed Spanish harbour |
| [wp-3-reed.md](wp-3-reed.md) | WP-3 eyewitnesses and port mail | A race to Silver Sound |
| [wp-2-crossing.md](wp-2-crossing.md) | WP-2 interception and split deliveries | Playable save and twelve simulated years |
| [wp-1-crane.md](wp-1-crane.md) | WP-1 turn, escape, toll and duel | Playable save and screenshots |
| [combat-prototype.md](combat-prototype.md) | Longer fights, shot roles, upwind advantage | Useful numbers. The design is now [01](../01-naval-combat.md). |
| [boarding-on-deck.md](boarding-on-deck.md#voyage-integration) | Fight across two ships or delegate at the hooks | Playable in voyages and practice. Scripted capture, transfer and crew exchanges |
| [naval-duel.md](naval-duel.md) | The duel after NC-2 to NC-7: tactics, tricks, captains, shot, crew, boarding, islands, real voyages, and the numbers changed | Current. Gate 2 passes. |
| [trader-decisions.md](trader-decisions.md) | TP-7 replay, decision order and tick times | Trader traffic before WP-1 |
| [year-ashore.md](year-ashore.md) | TP-8 time ashore, delivery and reload checks | Before CA-4 |
| [rescue.md](rescue.md) | CA-4 recovery from six losses, salvage and debt | 200 seeds per cause |
| [ca-6-renown.md](ca-6-renown.md) | CA-6 renown, titles and credit for older careers | Current |
| [ca-8-growing-old.md](ca-8-growing-old.md) | CA-8 decade scenes, marks, offers, the lay-up and the limit at 65 | Current |
| [ca-7-ashore.md](ca-7-ashore.md) | CA-7 coming ashore, the last voyage and endings | Current |
| [strongbox.md](strongbox.md) | CA-4 deposits, withdrawals and a year ashore | Before ship loss |
| [smaller-sea.md](smaller-sea.md) | ES-1 generation, the three zones and an opening encounter | Chart 3 |
| [wide-sea.md](wide-sea.md) | 30 ports on a larger sea, and how older careers keep theirs | Chart 4, current |
| [diversions.md](diversions.md) | ES-2 blocked passage and refused buyer, with two playable saves | Chart 3 |
| [five-crates.md](five-crates.md) | ES-3 buyer reports, letter fees and a playable freight race | Chart 3 |
| [es-3-crossings.md](es-3-crossings.md) | ES-3 freight and mail over 18 crossings and 300 months | 40 matched starts |
| [economy-prototype.md](economy-prototype.md) | Smaller sea, regional trade, income by livelihood | Starting point for [03](../03-economy-ships.md) |
| [crew-events-prototype.md](crew-events-prototype.md) | Interrupting sea events, with full event text | Starting point for [04](../04-crew.md) |
| [first-session.md](first-session.md) | Opening, interface load, playtest protocol | Hailey's opening survives in [05](../05-career.md) |
| [build-and-saves.md](build-and-saves.md) | Browser build, saves, test coupling | Starting point for [07](../07-technical.md) |
| [browser-build.md](browser-build.md) | Saves, frame rate and size of the TP-1 browser build | Current |
| [trusted-saves.md](trusted-saves.md) | How TP-3 and CA-3 were attacked, and what broke | Current |
| [run-structure-superseded.md](run-structure-superseded.md) | A 20–30 minute timed run | **Rejected by the owner.** Kept for its genre research and code notes. |
| [delegated-sailing.md](delegated-sailing.md) | Passages sailed by an officer, before and after CR-2 | Settles CR-2's stop rule |

## Where the code was

On 27 December 2026 the game moved from the repository root into `internal/game`, and the packages in `cmd/` moved into `internal/`. The reports and patches keep the old paths. To run one of their commands on newer code, use `./internal/game` for `.` and `./internal/npc` for `./cmd/npc`. A patch still applies to the commit it names.

## Known errors in these reports

- Any claim that longer battle range raises win rates from 33–42% to 87–98% is wrong. The bots behind it steered badly. A rigging-only bot already won 60 of 60 fights in the original game.
- File paths inside the reports refer to temporary folders that weren't kept. The patches below replace the code but not every helper. See *What can't be rerun*.
- The reports quote saves that freeze the rules a voyage began under. The plan now does the opposite. See [07](../07-technical.md).

- The crew events report compares policies with a Fisher test. Every policy ran on the same 40 seeds, so the runs are paired and those p-values don't hold. Treat 3 against 11 hearings as a lead, and compare seed by seed when it's rerun.

## What can't be rerun

These helpers weren't kept, so results that depend on them can't be fully reproduced from the patches:

- `_out/`, the saved output the reports mention.
- The combat `experiment/` scripts, which built the no-upwind and other variants and collected the tables. The duel bots themselves still run by hand: apply `combat.patch`, then `DUEL=mixed COUNT=60 go test -run '^TestCombatSample$' -v .`
- The economy `variant.py`, `bench.sh`, `stats.py` and `isolate.py`, which produced the step-by-step variant comparisons.
- `zz_run_test.go.txt`, behind the superseded timed-run report.

Build a fresh check in the step that needs one. TP-9 replaces the economy bots and NC-2 replaces the duel comparison.

## Known faults in the patches

They're kept as they were tested. Don't copy these mistakes:

- `browser-save.patch` reads `localStorage` without a guard. If the browser blocks storage, the game stops before the title screen. Go's `recover` in `writeFile` doesn't cover that read. TP-1 must catch it.
- `crew-events.patch` marks payday promises inside the check that a view is free. If a mutiny hearing opens on the same tick, the promise is judged at the next payday instead. CR-5 should record it before that check.

## Patches

Except where noted, each applies on its own to `cdf1eaf` with `git apply`. They are experiments, not merge candidates.

| Patch | Contents |
| --- | --- |
| `patches/combat.patch` | Combat rules, updated tests and bots |
| `patches/economy.patch` | 280×280 sea, 16 ports, 56 merchants, new prices, livelihood bots. Breaks 60 existing tests. |
| `patches/crew-events.patch` | Data-driven event engine, 12 scenes, tests and bots. With events on, 20 existing tests fail. |
| `patches/browser-save.patch` | Saves in the browser. 07 later confirmed they survive a page reload in headless Chrome. |
| `patches/config-in-save.patch` | Voyages finish under the rules they started with. **Superseded** by 07. |
| `patches/03-long-careers.patch` | 25-year livelihood test. Apply after `economy.patch`, with `patch -p1`. |
| `patches/probes.patch` | The original measurement bots |
