# Evidence

Kept so later work doesn't have to rediscover it. Everything here was made on 25 December 2026 against commit `cdf1eaf`.

**These come from scripted bots and code reading. No person has played any of it, so none of it is evidence of fun.**

| File | What it covers | Status |
| --- | --- | --- |
| [combat-prototype.md](combat-prototype.md) | Longer fights, shot roles, upwind advantage | Useful numbers. The design is now [01](../01-naval-combat.md). |
| [economy-prototype.md](economy-prototype.md) | Smaller sea, regional trade, income by livelihood | Starting point for [03](../03-economy-ships.md) |
| [crew-events-prototype.md](crew-events-prototype.md) | Interrupting sea events, with full event text | Starting point for [04](../04-crew.md) |
| [first-session.md](first-session.md) | Opening, interface load, playtest protocol | Hailey's opening survives in [05](../05-career.md) |
| [build-and-saves.md](build-and-saves.md) | Browser build, saves, test coupling | Starting point for [07](../07-technical.md) |
| [run-structure-superseded.md](run-structure-superseded.md) | A 20–30 minute timed run | **Rejected by the owner.** Kept for its genre research and code notes. |

## Known errors in these reports

- Any claim that longer battle range raises win rates from 33–42% to 87–98% is wrong. The bots behind it steered badly. A rigging-only bot already won 60 of 60 fights in the original game.
- File paths inside the reports refer to temporary folders that weren't kept. The patches below replace them.
- The reports quote saves that freeze the rules a voyage began under. The plan now does the opposite. See [07](../07-technical.md).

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
