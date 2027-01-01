# Pirate Wars career plan

**Status, 25 December 2026: the design is complete and merged. Building has begun; the build order below has each step's status. No person has played any of it.**

You start small, trade and raid to grow a ship and crew, make friends and enemies, grow old, and retire on your renown. This folder says how to build that game. It doesn't rely on any chat or outside page.

## Read in this order

1. **[Foundation](00-foundation.md)** includes [Play the captain](00-foundation.md#play-the-captain), the owner's decisions, default answers, shared numbers and who owns what. It wins over every other file.
2. **This page**: the build order, what to do next and how clashes were settled.
3. **The document for the step you're building.**

| Document | Covers | Steps |
| --- | --- | --- |
| [01 Naval combat](01-naval-combat.md) | Battle rules and tactics | NC-1 to NC-8 |
| [02 Battle drama](02-battle-drama.md) | Build-up, spectacle, sound, victory and defeat | BD-1 to BD-9 |
| [03 Economy and ships](03-economy-ships.md) | Trade, prices, hulls and fittings | ES-1 to ES-9 |
| [04 Crew](04-crew.md) | Hands, officers, skills and crew scenes | CR-1 to CR-9 |
| [05 Career](05-career.md) | Age, renown, loss, retirement and the first session | CA-1 to CA-10 |
| [06 World and people](06-world-people.md) | Nations, callings and personal relationships | WP-1 to WP-11 |
| [07 Technical plan](07-technical.md) | Architecture, saves, tests and builds | TP-1 to TP-10 |
| [08 The open sea](08-open-sea.md) | Roaming traders, carried news, more pirates, taking ships | OS-1 to OS-8 |
| [09 The mutiny fight](09-mutiny-fight.md) | Crew warnings, and fighting for your ship on deck | MU-1 to MU-4 |
| [10 The beach village](10-beach-village.md) | Your old ship as a tavern, its people, its flag and its defence | BV-1 to BV-5 |
| [Idea bank](ideas.md) | Pitched to the owner, not scheduled | |
| [Evidence](evidence/README.md) | Measurements and prototype patches | |

## Next step

**[The open sea](08-open-sea.md) comes first**, before the brig. The owner asked for it after playing on 26 December 2026. OS-2 to OS-6 are being built in order.

**Six more lanes can start now.** See [Working in parallel](lanes.md) for the lanes, their rules and where they wait for each other.

## The build order

This is the order for one person working alone. Parallel threads follow [the lanes](lanes.md) and the Needs column. Keep one step open per lane. Each step's scope, checks and stop rule are in its own document. **This table settles the order.** Where a document suggests another, follow this one.

| # | Step | What it adds | Needs | Status |
| ---: | --- | --- | --- | --- |
| | **Stage A · Share it** | | | |
| 1 | TP-1 | A link that works, with saves | – | playable |
| 2 | TP-2 | Tests in seconds | – | playable |
| 3 | TP-3 | Saves you can trust | TP-1 | playable |
| 4 | CA-3 | Autosave and Continue | TP-3 | playable |
| | **Gate 1: the owner opens the link and their save survives** | | | |
| | **Stage B · One great duel** | | | |
| 5 | TP-4 | A separate home for battle rules | – | playable |
| 6 | NC-1 | Escape a brig by sailing better | TP-4 | playable |
| 7 | NC-2 | Broadsides, raking, a real opponent | NC-1 | playable |
| | **Gate 2: good sailing wins, by the numbers** | | | |
| 8 | TP-5 | One way to stop time, one screen table | – | playable |
| 9 | BD-1 | The scene screen. Says who sank you. | – | playable |
| 10 | NC-3 | Chain and grape, split damage | NC-2 | playable |
| 11 | BD-3 | Smoke, scars, torn sails, falling colours | NC-2 | planned |
| 12 | BD-4 | Cannon and other sounds | BD-3 | [building](evidence/sound.md) |
| 13 | NC-4 | Moving crew between jobs | NC-3 | playable |
| 14 | BD-7 | The chase, the silence, the turning points | BD-3, BD-4 | planned |
| 15 | NC-5 | Boarding | NC-4 | playable |
| 16 | BD-5 | The victory scene | BD-1, NC-5 | planned |
| 17 | NC-6 | Islands and shoals in the fight | NC-5 | playable |
| | **Gate 3: the owner plays a full duel** | | | |
| | **Stage C · It counts** | | | |
| 18 | CR-2 | Five officer posts, one crew screen | – | playable |
| 19 | CA-1 | Months, birthdays, ageing faces | – | playable |
| 20 | TP-6 | One kind of ship for everyone | TP-3 | playable |
| 21 | NC-7 | The new duel replaces the old one at sea | NC-6, TP-6 | playable, including [boarding on deck](evidence/boarding-on-deck.md#voyage-integration) |
| 22 | TP-8 | Skipping months, one record per deed | TP-5, TP-6 | playable |
| 23 | CA-4 | Lose a ship and carry on. Bank ashore. | CA-1, CA-3, NC-7, TP-8 | [playable](evidence/rescue.md) |
| 24 | BD-6 | The defeat scene | BD-1, CA-4 | planned |
| | **Stage D · One rung up** | | | |
| 25 | ES-1 | The smaller sea. Tag "Classic" first. | TP-2, TP-3 | playable |
| 26 | ES-2 | No dead ends | ES-1 | playable |
| 27 | ES-3 | Trade that beats letters | ES-2, CA-1 | playable |
| 28 | TP-9 | Automatic balance reports | TP-2, ES-3 | planned |
| 29 | CR-1 | Crew who gain experience | NC-4, CR-2 | muster panel playable, battle effect can start |
| 29a | OS-1a | Captains who stand their ground. Demand the ship. | – | [Ship demands playable](evidence/brig-progression.md). Captain nerve planned |
| 29b | OS-2 | Traders who roam | – | [playable](evidence/os-2-roaming.md) |
| 29c | OS-3 | Price news carried by ships | OS-2 | [playable](evidence/os-3-news.md) |
| 29d | OS-4 | Letters that lead somewhere | OS-3 | [playable](evidence/os-4-letters.md) |
| 29e | OS-5 | Three pirates, and their successors | WP-6 | [playable](evidence/os-5-pirates.md) |
| 29f | OS-6 | Something special in every far port | OS-3, OS-5 | [playable](evidence/os-6-specialities.md) |
| 29g | OS-1b | Take any beaten ship and build a fleet | – | playable |
| 29h | OS-8 | Plunder from the ships you sink | OS-1b | playable |
| 30 | ES-4 | Buy and crew the brig | ES-3, TP-6, CR-1, OS-2, OS-3 | [Purchase and crew playable](evidence/brig-progression.md). Large cargo trials pending |
| 30a | OS-7 | Brigs among the traders and pirates | ES-4, OS-2, OS-5 | brigs and merchantmen trade, the rest planned |
| 30b | OS-1c | Living with a fleet | OS-1b, ES-4 | Follow, port, sale, command and [guard pay](evidence/brig-progression.md) playable. Trade and losses planned |
| 31 | TP-7 | Ships with their own intentions | TP-6 | playable |
| 32 | WP-1 | One pirate who hunts loaded ships | NC-7, TP-7, ES-3, CA-4 | [playable](evidence/wp-1-crane.md) |
| 33 | BD-2 | A sail on the horizon | BD-1 | playable |
| 34 | NC-8 | Each calling fights its own way | NC-7, WP-1 | planned |
| 35 | ES-5 | Rich cargo draws pursuit | ES-4, WP-1 | planned |
| 36 | CA-2 | A quieter first quay, and Hailey | CR-2 | playable |
| 37 | CA-5 | The first 90 minutes, ending in the brig | CA-2, CA-4, ES-4, WP-1 | planned |
| | **Gate 4: the owner plays from the first quay to the brig** | | | |
| | **Stage E · A whole life** | | | |
| 38 | CR-3 | Officer skills, levels 1–3 | CR-2, NC-6 | planned |
| 39 | CR-4 | Morale under pressure | ES-3 | planned |
| 40 | CA-6 | Renown and titles | CA-1, TP-8 | [playable](evidence/ca-6-renown.md) |
| 41 | CR-5 | Crew scenes on deck | CR-4, BD-1, TP-8 | planned |
| 41a | MU-3 | Fight a mutiny on your own deck | – | [playable](09-mutiny-fight.md) |
| 41b | MU-1 | The crew warns you before pay or food runs out | – | [playable](09-mutiny-fight.md#warnings) |
| 42 | CA-7 | Retirement and endings | CA-6 | [playable](evidence/ca-7-ashore.md) |
| 43 | CR-6 | A captain who learns from everything | CR-3 | planned |
| 44 | CA-8 | Growing old | CA-1, CA-7, CR-2 | [playable](evidence/ca-8-growing-old.md) |
| | **Gate 5: the owner plays a later-life save to retirement** | | | |
| | **Stage F · Nations and names** | | | |
| 45 | WP-2 | Pirates rob traders, and markets feel it | WP-1 | [playable](evidence/wp-2-crossing.md) |
| 46 | WP-3 | News carried by witnesses | WP-2, CA-1, TP-8 | [playable](evidence/wp-3-reed.md) |
| 47 | WP-4 | Lasting friends and enemies | WP-3 | [playable](evidence/wp-4-friends.md) |
| 48 | WP-5 | Taking sides in a war | WP-4 | [playable](evidence/wp-5-letters.md) |
| 49 | WP-6 | Navies and alliances | WP-5 | [playable](evidence/wp-6-escort.md) |
| 50 | WP-7 | Pirate hunters | WP-4, ES-4, OS-5 | [playable](evidence/wp-7-hunters.md) |
| 50a | WP-7b | [Pirate ports tell their allies where a hunter was last seen](06-world-people.md#hunter-news-at-the-league) | WP-7 | being built, unblocked by WP-7 |
| 51 | WP-8 | A blockade, a smuggler, a privateer | WP-6 | [Career patrols](evidence/wp-8-patrol.md), [settlements](evidence/career-occupation.md#play-the-crossing), [the approach to Sable Cove](evidence/siege-council.md#the-approach-to-a-besieged-port) and [two real-time landings at ammunition blockades](siege-campaign.md#where-the-siege-meets-the-career) playable in wide-sea careers. Smuggler routes and privateer orders planned. |
| 52 | TP-10 | One record for each person | TP-8 | [playable](evidence/tp-10-people.md) |
| 53 | WP-9 | The first two named people, and a former officer | WP-5, TP-10 | planned |
| 54 | CR-7 | Officers hurt, gone and back again | CR-5, WP-9 | planned |
| 55 | CA-9 | Death, and the mate takes over | CA-4, CA-7 | planned |
| | **Gate 6: can the owner name a captain they want to meet again?** | | | |
| | **Stage G · The long haul, in whatever order players ask for** | | | |
| 56 | ES-6 | Sell a captured ship | ES-5, CA-4, OS-1c | planned |
| 57 | ES-7 | Special orders and smuggling | ES-5, WP-7 | planned |
| 58 | ES-8 | The merchantman | ES-6 | planned |
| 59 | ES-9 | The frigate and blockade relief | ES-8, CA-7, WP-8 | planned |
| 60 | WP-10 | The rest of the cast, ageing | WP-7, WP-8, WP-9, CA-8 | planned |
| 61 | WP-11 | The great rival | WP-10, CA-6 | planned |
| 62 | CR-8 | Quartermaster, ambitions, old officers | CR-7, CA-1 | planned |
| 63 | CR-9 | Top skills and more scenes | CR-8 | planned |
| 64 | CA-10 | A world that remembers your last captain | CA-7, WP-9 | planned |
| 65 | BD-8 | Drums | BD-7 | planned |
| 66 | BD-9 | News that gets there first | BD-5, BD-6, WP-3 | planned |
| | **Stage H · A place of your own.** The owner asked for this. BV-1 can start now and tests the idea. | | | |
| 67 | BV-1 | Your old ship becomes a tavern on a hidden beach | – | playable |
| 68 | BV-2 | The flag it flies, and who minds | BV-1 | planned |
| 69 | BV-3 | Hold the beach against warships and take one | BV-1 | planned |
| 70 | BV-4 | The village grows, and you can retire there | BV-3 | planned |
| 71 | BV-5 | Headland guns, a harbour chain, a watchtower | BV-4 | planned |

Status moves through *planned, building, playable, played, cut*. **Played** needs a person who didn't build it.

### Gates without outside players

On 25 December 2026 the owner said nobody is available to test. Wherever a document asks for a number of outside players, use these rules until that changes:

1. The step's script checks must pass.
2. The builder plays the changed sequence and records what happened, with screenshots.
3. The pull request says what the owner should try, in under ten minutes of play. The owner's reaction is the only evidence of fun we have.
4. Work continues while a gate waits for the owner, unless its script checks fail.
5. A step is *playable* until a person who didn't build it plays it. Never record it as *played* on an agent's word.

Keep the player tests in the documents. They're postponed, not cancelled.

**Gate 2 still matters most.** Use the NC-2 row of the staged comparison in [01, section 7](01-naval-combat.md#7-risks-and-what-would-prove-us-wrong). It needs only round shot and open water. Later steps add their own rows. If a well-sailed sloop can't beat the poor brig in at least half the open-water starts, or raking changes no decisions, fix the duel before adding NC-3.

### Where to stop

81 steps is a lot, even in parallel. That's the biggest risk in this plan. Each stage is meant to be a good place to stop.

- **Stage D is the first real version of the game.** If only stages A to D are ever finished, there's a complete small game: sail, trade, fight, lose, recover, buy a brig.
- If stages E or F must shrink, keep ages, endings, one nation at a time and three named people.
- Two steps in a row that change nothing on screen is a warning. Make the next one visible.

## Rulings on clashes

The documents were written in parallel. These rulings settle where they disagreed.

| Clash | Ruling |
| --- | --- |
| Save a fight halfway, or restart it? | Restart from the setup. 01 has been changed to match. |
| Customs fine: 8g or 16g? | 8g everywhere to start, or a 16g bribe that keeps it quiet. |
| Full crews look too expensive | A full brig costs about 19g a month and a sloop earns about 8g. They're not the same ship. 03's working brig carries about 24 hands, costs about 10g and aims to clear 16g after costs. A full 45 is a fighting choice. ES-4 and ES-5 must show that a raider with a full brig can break even. If not, lower the wage rate, not the hands. |
| Letter pay: 11g in 05, about 7g in 03 | 03 owns it. Recalculate 05's first-session money table after ES-3. |
| A replacement sloop: 40g in 03, a 60g debt in 05 | Both. Pay 40g now, or take the worn one and owe 60g. |
| What a new career inherits | 05's list, with no national standing. One friend and one enemy may start at +15 and −15. |
| 05 names a lookout and a surgeon | The Navigator covers dim eyes. The Quartermaster covers old fever. |
| 01 lists a master-at-arms | The First mate leads boarders. |
| 05 needs a pirate lord and a rival merchant, and 06 has neither | Let Silas Crane, the first pirate you meet, grow into the pirate lord if he survives. Otherwise his successor takes the part. Pick the rival merchant from traders already in the world. Work out both in WP-10. |
| Regard stored in two places | One value per person, owned by 06 |
| Two scene engines, in 02 and 04 | BD-1 builds the screen. CR-5 adds triggers and prices. |
| Rules frozen in a save, or following the build? | Careers follow the build. |
| ES-1 waits for the first duel in 03 | Only as a priority. Nothing in the duel depends on the size of the sea, so parallel lanes may do both. It needs TP-3, which keeps old saves safe. |
| One pirate until a person has escaped one, in 06, or three now? | Three now. The owner played, and one felt too few. |
| Two-ended trade routes, in 03? | Gone. The owner found them dull. 08 owns routes. |
| BD-2 listed after WP-1 | It works with today's ships, so it can land early. WP-1 gives it something to fear. |
| Victory and build-up came late in 07's order | Moved into stage B, because the owner wants battles to feel epic from the first version. |

## What we know and don't

**Measured by scripts:** sharing built worlds cuts root tests from 158 to 16 seconds. In 25-year bot careers on 40 maps, trade earned a median 8.2g a month and letters 1.9g. Two ships sitting still and firing always badly hurt each other.

**Not known by anyone yet:**

- Whether people win the duel by sailing. A planner sailing the sloop does, 82% of the time against a poor brig ([evidence](evidence/naval-duel.md)). No person's fights have been counted.
- Whether income holds once pirates and dangerous fights exist.
- Whether 6–9 hours is right for a career.
- Whether any of it is fun.

## Keeping this true

- Code beats this folder about the present. The foundation beats everything about the future.
- Update a step's status in the same pull request that builds it. Update section 2 of its document too.
- Only the document that owns a number may change it. Give the reason.
- Put new measurements in `evidence/` with a date and commit. Mark old ones wrong instead of editing them.
- Write down what players did, in their words, under each gate.
