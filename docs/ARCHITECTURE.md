# A repeatable voyage

The first target is a voyage two people can replay on the same build with the same configuration, seed and commands at the same ticks. That makes a missed turn, an empty starting bay or an unprofitable route reproducible. Cross-version replay is outside this first milestone.

## Where the state lives today

| Boundary | Existing behavior | Change when needed |
| --- | --- | --- |
| [Boot and time](../internal/game/main.go) | GameState creates wind, clock, hold, map, towns, traders and player. Update clears pause after the splash and runs at most one tick per update. The global ViewType gates ticking. | Keep Ebitengine responsible for elapsed time and input. Give each voyage its own pause and view policy. |
| [Sailing](../internal/game/sailing_tick.go) | A tack changes heading immediately and locks the helm until the next sailing tick. Wind advances before movement. The player moves before traders using a shared occupancy index. A collision can emit a hail notice. | Preserve resolution order. Return the encounter fact to the UI so the simulation can run without notices or drawing. |
| [Map](../internal/world/world.go) | MapView combines terrain, a minimap, overlays and glide state. Generation draws a noise seed and random positions. | Expose passability and positions to simulation. Rebuild display caches when loading. |
| [Markets](../internal/town/town.go) and [routes](../internal/npc/npc.go) | Initial stock uses a coordinate seed. Traders carry town values in their routes but resolve a live town by ID before delivery. | Keep one authoritative stock record per town. Persist route endpoints by ID and retain trader iteration order. |
| [Identity](../internal/common/common.go) | GenID combines a random letter with spawn coordinates. NPC GetID returns the avatar ID. | Allocate unique voyage IDs in creation order, persist the next ID and separate ship ownership from hero identity before transfers are possible. |

## Sequence for 0.1

Each step can land separately. Run the existing build and tests alongside the specific checks below.

1. **Correct trade incentives.** A temporary probe of [pricing](../internal/economy/pricing.go) with the shipped [settings](../economy.cfg) gave best purchase and resale quotes of 4 and 4 for rum, 6 and 7 for powder and 4 and 5 for cloth. Even perfect information cannot earn a coin on rum. Check all goods across stock levels, including selling back at the same port after purchase changes stock. Verify gold, inventory and visible quotes in an actual dock visit.
2. **Reproduce the opening.** Accept an optional seed and make the chosen value visible for reports. Pass owned random sources through terrain, placement, names, flags, IDs, routes, cargo, NPC movement skips and wind. Keep cosmetic randomness separate. Reserve occupied cells during placement. Force two ships to draw the same cell in a replay test and check that the second gets a different, repeatable spawn before occupancy is built. Compare terrain, starting positions, names, markets and routes across two boots in one process and a fresh process. Vary the seed to confirm variety.
3. **Replay a passage.** Drive the production tick with ordered commands and no drawing. Compare snapshots across wind changes and a delivery. Include fractional movement, heading, sail and helm lock. Exercise two voyages interleaved with a nonzero NPC skip rate to catch shared state. Keep [the existing sailing simulation](../internal/game/playpass_test.go) as a mechanics check since it mirrors movement.
4. **Give time controls clear rules.** Today dock and hail advance the economy clock while ship movement and wind stop. Decide explicitly how time passes before charging wages. Clear the splash pause only once, then pause both clocks while reading. Verify that a loaded game stays paused through repeated updates until explicit resume. Bound accelerated steps per update and check for interruption after each step. Test one tack per tick, no catch-up on resume and a return to normal speed on coming alongside. Play with keyboard and mouse and inspect glide and heading feedback at each speed.
5. **Record consequences.** Start with a delivery and a trade. Record tick, participants, good, quantity and actual gold change when the transaction succeeds. A rejected trade or a redraw must never duplicate history. Derive log text from these facts.
6. **Resume safely.** Save at a tick boundary. Compare a continuous voyage with one restored just before wind drift and a trader arrival. Verify the next random outcomes and subsequent trades as well as the opening frame.

## Save boundary

Use a versioned snapshot with explicit fields for private state. Include effective configuration, generation version and seed, mutable terrain changes, random stream states, clock, wind drift counter, vessels, routes, market stocks, [player hold and upgrades](../internal/player/hold.go), history and ID allocation. A seed alone cannot resume a running random stream. Choose a generator with serializable state before promising saves.

Write to a temporary sibling file, check write and close results, then rename into place. Decode into a separate candidate voyage. Validate versions, references, positions and quantities before replacing live state. Exercise broken and unsupported snapshots and failed writes while preserving the previous valid voyage. Rebuild occupancy, minimap, animation and wall-clock timestamps. Resume paused on the sailing map.

Keep packages in place while these boundaries develop. A menu-free test that calls real movement and trading is the first useful separation. Removing graphics dependencies from the simulation can follow as those dependencies are isolated.
