# The Dutch watch at Rum Harbour

[Career diplomacy](career-diplomacy.md) · [Nations and people](../06-world-people.md)

**[See the final departure](#the-final-departure)** · [Compare the same crossing before and after the fix](#sail-past-the-turn) · [Council votes](#council-votes)

**The decision.** Cornelis has one warship and a quay full of merchants who want her company. You have earned the first call on her services. Should she sail north towards Port Marigold or north-east towards Saint Orla? The watch will make one pass and come home. You decide whether to sail with her.

**What would make this fail?** Stop if the collector takes you to sea without an order, a second ship appears during a rescue or blockade, the patrol forgets the route on reload, or you expect the navy to take you all the way to Saint Orla.

## Try both departures

Run `go run . -trial docs/plan/evidence/cf-3-watch.sav` to open [the trial](cf-3-watch.sav). You have twelve barrels of rum, a furled sail and a local Dutch standing of +60. The helm already points north-east. The game starts paused.

1. Press **Enter** to dock and **F** for the Port Office. Ask Cornelis to send the patrol north-east. Check how many bearings remain on the chart and where your own ship is.
2. Choose **I’ll take the helm.** Look for the Dutch ship carrying an anchor sign. Press **1** for full sail and **Space** to resume. Stay close as you leave the harbour. The patrol turns back near the edge of the watch.
3. Restart the trial. At the office, press **Tab** and **Enter** to choose north. Go back to town, leave the dock and press **Space** without raising sail. Watch the ship leave you behind. Try asking about the truce instead of placing an order.

## Round 1

| Before the watch was available | The invitation from the quay |
| --- | --- |
| ![The old waterfront at Rum Harbour.](dutch-watch/old-town.webp) | ![The crew points out a Dutch warship ready to sail.](dutch-watch/town.webp) |

| Before at the Port Office | The collector offers two routes |
| --- | --- |
| ![Cornelis used to discuss only the truce.](dutch-watch/before.webp) | ![The coast and two bearings show where the patrol can go. The orders name Port Marigold and Saint Orla.](dutch-watch/choice.webp) |

| The north-east signal | At the helm |
| --- | --- |
| ![The north route disappears. Cornelis explains when the ship will turn back.](dutch-watch/ordered.webp) | ![The ship has launched. The captain still controls the sails and the clock.](dutch-watch/launch.webp) |

![Sailing north-east out of Rum Harbour alongside the patrol.](dutch-watch/underway.webp)

| The northern approach | The watch sails away |
| --- | --- |
| ![I chose north with the keyboard.](dutch-watch/by-key.webp) | ![My sails are furled and the patrol has moved north.](dutch-watch/outbound.webp) |

![I can ask about the truce without calling out the watch.](dutch-watch/other.webp)

**What I saw.** I used the pointer at 1280 × 800 and the keyboard at 1440 × 850 in the web game. My gold stayed at 50. On the first run the Dutch ship kept close as I sailed north-east. On the second she sailed north without me. The ordinary treaty conversation remained available. Neither run required a pirate to appear. I staged an attack separately in a simulation test to check that the same ship abandons the sweep, drives off the pirate and takes up escort duty.

**Limits and handoff.** The Dutch office offers up to two routes from a free berth with open water to the edge of the station. A captain must have local ally standing and be eligible for protection. Active commissions, testimony, earned treaty visits and settlement business take precedence. A patrol already serving elsewhere cannot answer this request. While the ship is away she occupies the same navy slot as any other patrol. The usual nine-tile watch and four-tile intervention rules apply. The wider fourteen-tile watch still belongs to captains with treaty protection.

The only addition to the save is the optional `Navy.Sweep` destination during the outward leg. Old saves omit it. The ordinary navy handles rescue and return. This service does not change the war calendar or grant standing.

**Verification.** The first build passed 175 targeted tests. After rebasing onto `7c931cc1`, I replayed both choices and the earlier office with the same save in Chrome. I ran `make`, 47 focused tests, `make test` (1,126 passed and 17 skipped) and `make test-web` (the save survived a reload and a browser restart). I checked movement on the web build and used the native Go tests for the staged rescue and reload.

**What the council found.** All three reviewers chose north-east for Saint Orla. Astra spotted a green cover badge beyond the patrol’s reach and wanted to see whether a pirate would actually take the bait. Opus wanted to know how much of the voyage the ship would cover and when she would leave. Grok wanted names beside the bearings and a clear transition from giving orders to taking the helm.

## Round 2

**How far will she come with us?** Saint Orla lies 59 tiles away. The Dutch patrol turns back within 9 tiles of Rum Harbour. Each order now puts those distances together. When several ports lie in the same direction, the chart favours your plotted course, then your delivery, a mark on your chart, or a buyer for your cargo.

| Where to send the watch | How to sail with her |
| --- | --- |
| ![The two bearings now name ports. Each order compares the distance to the port with the reach of the watch.](dutch-watch/r2-choices.webp) | ![Cornelis gives the signal. The chart keeps the chosen route and the captain can take the helm.](dutch-watch/r2-orderedb.webp) |

### Will Jory Flint attack?

Run `go run . -trial docs/plan/evidence/cf-3-flint.sav` twice. In [this trial](cf-3-flint.sav) I placed Jory Flint off Rum Harbour. He starts out cruising. His decision to give chase comes from the same rules as in a normal voyage.

1. Dock with **Enter** and visit Cornelis with **F**. Leave without asking for help by pressing **Esc** twice. Press **1** and **Space** to set full sail and resume. Leave the helm alone. Watch for a red line from Flint’s ship.
2. Reload the trial and ask Cornelis to send the patrol north-east. Choose **I’ll take the helm.** Press **1** and **Space** again. Watch the same pirate cross your bow.

| With twelve barrels of rum and no patrol | With the same cargo and the Dutch watch |
| --- | --- |
| ![Flint turns to intercept the sloop. The game pauses for the captain to react.](dutch-watch/r2-unprotected.webp) | ![At the same point on the same course the patrol is alongside. Flint keeps sailing south-west.](dutch-watch/r2-protected.webp) |

![Jory Flint passes the loaded sloop with the Dutch warship close behind.](dutch-watch/r2-passing.webp)

Flint started chasing the lone sloop on tick 6, eight tiles away. With the patrol nearby, he stayed on his own course even two tiles away on tick 14. The captain still had all twelve barrels and 50 gold. **That was where I stopped the comparison.** Opus sailed on and found that Flint came back on tick 23.

### What happens if I linger?

| With the watch nearby | When the watch turns for home |
| --- | --- |
| ![A green anchor tells me to stay within four tiles.](dutch-watch/r2-closeby.webp) | ![The lookout sees the patrol turn back. The ship can still help while she is close.](dutch-watch/r2-home.webp) |

| Still at anchor after ordering the northern patrol | Back at the quay |
| --- | --- |
| ![Five tiles separate the ships. The blue anchor tells me to get closer.](dutch-watch/r2-distant.webp) | ![The crew tells me that the watch is already at sea.](dutch-watch/r2-returned.webp) |

![Cornelis tells me how far the patrol has sailed. I cannot call out a second ship.](dutch-watch/r2-revisit.webp)

The green anchor now uses the same protection check as the pirate. When I stayed behind, the ship sailed out of reach. Docking again brought me back to Cornelis, who put her six tiles north of port. When I sailed with her instead, I saw her turn on tick 19. The lookout’s message let me keep sailing.

**Verification.** I replayed the revised office, both bearings, the return to town and both departures past Flint in Chrome at 1280 × 800 or 1440 × 850. The harbour banner hid the patrol label during my first attempt. I moved the label beside the ship and replayed the sequence to check it was readable. The new build passed `make`, 175 focused tests, `make test` (1,126 passed and 17 skipped) and `make test-web` (tick 13 persisted through reload and restart).

**What the council found.** Astra and Grok could both judge the range of the watch and knew what to do next. Astra caught the spyglass telling a captain five tiles away to stay close. Grok wanted the nine-tile limit repeated after the signal. Opus found the bigger problem. Sailing alone triggered a rescue and gave the captain time to get clear. Sailing with the watch merely delayed Flint’s attack until the patrol could no longer help. I reproduced both outcomes.

## Round 3

### A fair head start

You can earn the same head start as a rescued merchant by keeping within four tiles of the patrol and inside the harbour watch when she reaches the end of her pass. Pirates give you just over a week to get clear. The ship still turns home. If she has to turn early because her route is blocked, you miss that benefit.

| What the crew tells you at the quay | What the patrol can do for you |
| --- | --- |
| ![The crew says the captain can ask for help leaving the harbour.](dutch-watch/r3-welcome.webp) | ![The chart explains how to earn a head start while the two orders show where the patrol turns.](dutch-watch/r3-decision.webp) |

| After the signal | When the patrol turns home |
| --- | --- |
| ![Cornelis repeats the nine-tile limit after I choose north-east.](dutch-watch/r3-signal.webp) | ![The watch turns back with Flint close by. The lookout gives me until 10 March.](dutch-watch/r3-head-start.webp) |

### Sail past the turn

Repeat the [two departures past Flint](#will-jory-flint-attack). When you sail alone, resume after the first warning and watch for the Dutch rescue. When you ask for the patrol, keep sailing after the lookout calls the turn. Look astern on 3 March. By 5 March, furl your sails with **3** before you run into the shoals. Let time run until 11 March.

| Round 2 at tick 23 | Round 3 at tick 23 |
| --- | --- |
| ![Flint turns north-east and gives chase as soon as I leave the watch.](dutch-watch/r3-old-chase.webp) | ![At the same spot, Flint keeps sailing south-west. The red line is gone.](dutch-watch/r3-clear.webp) |

| Round 2 farther out | Round 3 farther out |
| --- | --- |
| ![The red line follows me offshore.](dutch-watch/r3-old-trail.webp) | ![The same crossing is clear with the head start.](dutch-watch/r3-offshore.webp) |

| The navy rescues the captain who went alone | The captain who sailed with the patrol on 11 March |
| --- | --- |
| ![After Flint gives chase the Dutch ship drives him off.](dutch-watch/r3-rescued.webp) | ![I furled my sails offshore. The head start has expired. I still have my cargo and an intact hull.](dutch-watch/r3-week.webp) |

**What changed on the longer run.** I also ran the same trial through the Go simulation, keeping full sail and resuming through warnings to reproduce the original failure. The lone ship drew Flint on tick 6 and got help on tick 11. In round 2 the requested patrol turned on tick 18. Flint started chasing on tick 23 and caught the grounded ship on tick 72. In round 3 the patrol called the turn as soon as she reached the same spot on tick 17. I reloaded on tick 20 and confirmed the head start still ended at tick 77. Flint stayed on his own course through tick 112. Full sail into the shoals still damaged the hull.

**Did the starting position matter?** I moved Flint to each of 36 nearby tiles (x from 159 through 164 and y from 206 through 211) and sailed both ways through tick 40. One run caught a timing error. The captain crossed the harbour boundary in the tick between the patrol’s arrival and the lookout’s call. I moved the protection check to the instant the patrol reaches the turn and repeated all 72 departures. Flint pursued the lone ship in 26 runs and was still chasing in nine. He never pursued the ship that sailed with the watch in this sample. These trials cover one harbour, heading and wind.

**Where the benefit ends.** I sent the watch north in the quiet trial and stayed at anchor. At five tiles the spyglass now says “Get within 4 tiles for cover.” The patrol returned on tick 47 without giving me a head start. Sending her north and sailing north-east in Flint’s trial also left me exposed. Wind and traffic can slow a patrol, and she stays unavailable until she returns. The existing rescue rules still apply if she sees a ship in trouble. The head start only delays new pirate pursuits and uses the existing saved deadline.

**Verification.** The 175 focused tests passed. After rebasing onto `32c21213`, I ran `make`, 24 focused checks including the longer simulation and the missed patrol, `make test` (1,128 passed and 17 skipped) and `make test-web` (tick 13 survived a reload and restart). I replayed both departures and the return to town in Chrome. The new screenshots matched those from before the rebase. The longer simulations used temporary Go test overlays. The two permanent Dutch tests cover orders, persistence, return and rescue priority.

### The final departure

All three reviewers gave round 3 a 9. Astra wanted both distances together, Opus wanted the reward up where a captain would notice it and Grok wanted to find the date again after the lookout’s call. The gold line now gives the terms before and after you choose. At sea, press **G** to read the date in the captain’s log.

| Cornelis offers the watch | The captain gives the order |
| --- | --- |
| ![Both ranges and the head start appear together below the offer.](dutch-watch/final-choice.webp) | ![Cornelis repeats where the patrol will turn back. The gold line explains how to earn a head start.](dutch-watch/final-signal.webp) |

| The lookout’s call on 3 March | The captain’s log on 6 March |
| --- | --- |
| ![The patrol turns home and the lookout names 10 March.](dutch-watch/final-turn.webp) | ![The log keeps both my original order and the date when pirates can give chase again.](dutch-watch/dated-log.webp) |

**What if a pirate is already chasing me?** Opus found that a pirate outside the watch could keep chasing even as the lookout promised a safe departure. I staged that pursuit with the pirate beyond the navy’s reach and replayed it after reloading. The lookout now warns that the pirate is still after us. No head start is awarded. In a separate staged pursuit, the patrol was five tiles away. The spyglass told me to get closer.

| Five tiles from the patrol | A pursuit already under way |
| --- | --- |
| ![The spyglass and the blue anchor both tell me to get within four tiles.](dutch-watch/spyglass.webp) | ![Flint is outside the reach of the harbour watch. The lookout warns me as the patrol turns home.](dutch-watch/still-after.webp) |

In the first five-tile replay, the pirate’s label covered the patrol’s instructions at the edge of the screen. I moved the patrol label clear of it and played both staged pursuits again. The final build passed 23 focused checks, `make`, `make test` (1,128 passed and 17 skipped) and `make test-web`.

## Council votes

| Reviewer | Round 1 | Round 2 | Round 3 |
| --- | --- | --- | --- |
| Astra | 8/10 | 9/10 | 9/10 |
| Opus | 8/10 | 7/10 | 9/10 |
| Grok | 8/10 | 9/10 | 9/10 |
