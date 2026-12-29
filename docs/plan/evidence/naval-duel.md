# The practice duel, measured

NC-2 to NC-7, 26 December 2026. Rules in `cmd/battle`. Open water, except where NC-6 says islands.

**Every fight here was sailed by a script. No person's fights have been counted, so none of this shows the duel is fun.**

## NC-7: the duel on a voyage

26 December 2026, on `feat/duel-voyage`. A voyage begins with your sloop against a trader's: twelve hands each, no repair kits for you, a new crew that loads at 95.5%, any heading and any wind. 48 fights a row on seeds 1800 up, which nothing was tuned on.

**Sailing wins, and nothing else does.**

| Won | Green | Steady | Able |
| --- | ---: | ---: | ---: |
| Cross her stern | 90% | 88% | 79% |
| Cross, then grape and board | 88% | 69% | 69% |
| Trade broadsides | 44% | 35% | 38% |
| Sit still and shoot | 4% | 0% | 0% |
| Rush in and board | 2% | 2% | 4% |

Rerun it with `DUEL=fresh go test ./cmd/battle -run EvenSloops -v`.

Crossing her stern cost 32 to 45 hull on average, so a win still sends you to a shipwright. The best line for a whole prize is grape and boarding, which took her by the deck in 15 to 18 fights of 48.

**Real coasts work.** 96 fights beside generated ports, 12 worlds, both ships sailed by captains: every one started, none stuck, 9 ran out of time. The slowest step took 0.5 ms.

### What was changed, and why

| First | Now | Why |
| --- | --- | --- |
| Merchants would run | They stand and fight | In a trial a runner got away from a well-sailed sloop 71% of the time, so refusals would mostly end in nothing |
| Clash and hail boarding settled a refusal at a known price | Gone | They beat sailing at no risk |
| Two ships corner to corner with land between couldn't fight | The spit counts as shoal | It blocked fights beside most ports |
| Two crews who gave up in the same moment both lost | They part | Nobody is left to take either ship |

A cold reviewer found three ways a fight could write a save that wouldn't load: with a sloop in company, after sinking a ship that sloop had logged or raided, and with a party ashore. All three are fixed and have tests.

### What NC-7 doesn't show

- **No person has fought one.** Whether losing the whole voyage to a merchant feels fair is the first thing to ask.
- **Prices are untested.** Sinking her pays nothing, and repairs now cover sails and guns at half the price of hull. Lane 6 owns both.
- **Forts say nothing now.** They come back with NC-8.

## NC-6: islands, sight and shoals

26 December 2026, on `feat/duel-islands`. Same method as [below](#how-it-was-run), on seeds from 1800 up, which nothing was tuned on. Open water is 240 fights a row. Islands are 160: 40 seeds from each of four starts on one practice chart, with the wind from every quarter in turn.

**Sailing still wins among islands, and an island is a real way out.**

| | Green | Able | Pirate | Trader |
| --- | ---: | ---: | ---: | ---: |
| Cross her stern, open water, won | 86% | 66% | 48% | 49% |
| Cross her stern, islands, won | 81% | 71% | 50% | 58% |
| Trade broadsides, islands, won | 11% | 7% | 9% | 29% |
| Rush in and board, islands, won | 0% | 0% | 0% | 4% |
| Sail away, islands, got clear | 66% | 56% | 49% | 100% |
| Get behind land, islands, got clear | 90% | 82% | 69% | 99% |

In open water, crossing with raking off wins 4% and 10%.

So a losing sloop has a plan. Making for land beats plain running by 20 to 26 points against every captain who chases.

### What was changed, and why

| First | Now | Why |
| --- | --- | --- |
| Land stops a ship dead | She slides along it, is pushed .02 L off, and can pole her head round | Ships sat pinned in corners for minutes |
| Captains steered at the player through land | They go round, keep a deep hull off shoals, and work their way off a shore | The same |
| The edge of the chart is land | Deep water, unless the chart is ringed with land | An invisible wall is not a coast |

A cold reviewer ran about 2,800 fights on eight charts. No ship went through land, and no trick beat crossing her stern. They found eight faults, all fixed. The worst were captains stuck in corners, boarding advice while the other ship was hidden, and a "Land ahead" warning that stayed after you had turned.

### What NC-6 doesn't show

- **Narrow channels still trap some captains.** On a long one-tile channel, up to 7 fights in 120 had a captain stopped for over a minute. On the practice chart it was at most 1.
- **Sitting behind the green captain** wins 74% among islands, close to crossing. She is the easy one.
- **The countdown tells you a little.** It runs only while she is four lengths off, so it hints at her range while she's hidden.

## NC-5: boarding

26 December 2026, on `feat/duel-board`. Same method as [below](#how-it-was-run), 240 fights a row, seeds 1500–1559, which nothing was tuned on. New rivals: the runaway trader now carries 18 hands, not 32, and a pirate comes to board you. Both start at 0.6 of the usual distance.

**Rushing in never pays, and sailing still wins.** NC-5 was to stop if rushing straight in won equal fights.

| Won | Green | Able | Pirate | Trader |
| --- | ---: | ---: | ---: | ---: |
| Cross her stern | 87% | 71% | 42% | 49% |
| The same, mending at 90 | 95% | 79% | 45% | 41% |
| Rush in and board | 0% | 0% | 0% | 0% |
| Grape, then rush in | 0% | 0% | 0% | 0% |
| Cross, grape, board at good odds | 79% | 54% | 27% | 45% |
| Chain, grape, board at good odds | 2% | 2% | 2% | 38% |
| Sit behind her and turn to fire | 54% | 17% | 24% | 0% |
| Trade broadsides | 6% | 0% | 10% | 64% |

With raking off, crossing wins 4% and 9%.

**Boarding buys a whole prize, at a price.** Chain, grape and board took the trader's ship 78 times in 240 and won 91 in all. Her hull averaged 91 at the end of those fights, against 62 after crossing and 51 after trading broadsides. It wins less often than either. That is only a real choice once a hull is worth money, in NC-7.

### What was changed, and why

| First | Now | Why |
| --- | --- | --- |
| Within 1.15 L, 35° off the beam, .12 L/s | 1.35 L, 45°, .15 L/s | A script that laid itself alongside almost never got the hooks on |
| A Board order as well as hands on deck | One duty, key B | Two choices for one intention |
| Any captain boards when stronger | Only a pirate comes for you. Others board a ship that lies alongside. | A waiting party leaves the guns silent, so chasing a boarding is a pirate's gamble |
| The pirate starts 4 L off | 2.4 L | From 4 L she never boarded a ship that held her course |

A cold reviewer tried about 18 more tricks at 40 to 60 fights each: cutting and hooking again, baiting the pirate, crowding the deck, boarding once her resolve is low. None beat good sailing against the able captain or the pirate. They found one rules bug, now fixed: the blows on deck could end your fight without the "Surrender?" question. They also found six misleading messages, all fixed.

### What NC-5 doesn't show

- **Trading broadsides is the best way to stop the trader**, at 64%. With 18 hands she can't answer. Chain first wins 54%.
- **Boarding is a finishing move for one kind of prey.** Against a full crew, a sloop is always outnumbered.
- **The planner knows nothing of the pirate's plan.** A person who watches for her party may do better than 42%.

## NC-4: moving the crew

26 December 2026, on `feat/duel-crew`. Same method as [below](#how-it-was-run), 240 fights a row, seeds 1200–1259, which nothing was tuned on. The sloop now carries 14 hands and the brig 32, so nobody is idle at first on the sloop. Each has two repair kits, and the runaway trader has one.

**One order helps, and constant orders don't.** NC-4 was to stop if the best play shuffled hands at every shot.

| Crossing her stern, won (hull left) | Green | Able |
| --- | ---: | ---: |
| Never touch the crew | 87% (56) | 79% (46) |
| Mend once the hull is at 90 | 93% (73) | 86% (70) |
| Mend once the hull is at 50 | 88% (62) | 80% (54) |
| Mend between shots, guns first while loading | 80% (58) | 83% (59) |
| Guns first all fight | 78% (52) | 82% (44) |

The tricks stay weak against the able captain: sitting behind her wins 20%, her quarter with round 15% and with grape 9%, a grape rush 6%, trading broadsides none. With raking off, crossing wins 4% and 3%.

Against the runaway trader, chain first wins 44% and she gets away in 22%. Round alone wins 32% and she gets away in 48%.

### What was changed, and why

| First | Now | Why |
| --- | --- | --- |
| Move a chosen number of hands from one job to another | Three duties: sails, guns or repairs first | Three choices for one intention, repeated after each casualty |
| A half-done repair is kept if the crew are called away | It's lost | Mending only between shots won about 88% against 82%, which rewards busywork |
| The trader mends her sails below 50 | Below 25 | With two kits she undid the chain. Chain first won 36% against 34% for round. |
| A captain mends until the kits are gone | Until she's above 40 hull again | A cold reviewer saw a brig use both kits when one had saved her |

The reviewer also found that pressing 9 twice could spend a kit on half a point of sail, that the advice and the key disagreed on what to mend, and that casualties skipped hands on the move. All are fixed and tested. About 14 more helms that fled, mended and switched jobs were tried. None beat the able captain more than 18% of the time.

### What NC-4 doesn't show

- **Mending early is nearly always right.** That is a habit to learn more than a hard choice.
- **Guns first makes little difference** until several hands are lost. It should matter more for a captain who starts with 12.
- **Sitting behind the green captain** still wins 48%.

## NC-3: chain, grape and split damage

26 December 2026, on `feat/duel-shot`. Same method as [below](#how-it-was-run), 240 fights a row, seeds 600–659. Nothing was tuned on those seeds. The numbers below this section are from NC-2.

**Crossing her stern is still the way to win**, and now by more: 85% against the green captain and 75% against the able one. With raking off it wins 7% and 2%.

| Tactic, won | Green | Able |
| --- | ---: | ---: |
| Cross her stern, holding fire for it | 85% | 75% |
| Cross her stern, fire as soon as a side bears | 82% | 57% |
| The same, with grape inside 1.6 L | 78% | 40% |
| Trick: sit a length behind her and turn to fire | 48% | 23% |
| Trick: hang off her quarter, round | 0% | 21% |
| Plan just as well, but not know about raking | 16% | 12% |
| Cut her sails with chain first, then cross | 16% | 2% |
| Trick: hang off her quarter, grape | 0% | 5% |
| Grape rush | 0% | 2% |
| Trade broadsides abeam | 12% | 1% |
| Chain only, jam, spin, sit still, hold course, sail away | 0% | 0–1% |

**Chain is for a ship that runs.** The trader is a brig who flees from 2.4 L. A win here means she struck.

| Against the runaway trader | Won | Lost | She got away | Ran out of time |
| --- | ---: | ---: | ---: | ---: |
| Cross her stern, round only | 29% | 5% | 56% | 10% |
| Chain first, then cross with round | 42% | 16% | 28% | 14% |
| Trade broadsides | 37% | 16% | 37% | 10% |
| Chain only | 0% | 26% | 30% | 45% |

By start, chain first won 47% against 18% for round with the sloop behind her, 43% against 28% with the sloop ahead of her, and 65% against 57% from upwind. From downwind each won 12%.

So no shot answers every opening. Chain in a stand-up fight loses it, and round alone lets a runner go.

### What was changed, and why

| Number | First | Now | Why |
| --- | --- | --- | --- |
| Grape | 7 crew points a hit | 4 | A cold reviewer hung off an able brig's quarter, fired only grape and won 70–82% |
| Hands at the guns | Sails filled first, guns got the rest | Two always stay while two are fit | A few hits of grape silenced a ship |
| Able captain's fear of a ship astern | All of it within 45° of astern, none outside | The same, and 15% of it out to the beam | A ship just outside the cone sat there safely. The quarter with round won 45%. |

The last one took several tries. One version looked best on 14 seeds, then on seeds 300–359 the able captain lost to a good crossing as often as the green one did, and sitting behind her won 45%. It was thrown away. Seeds 300–359 count as tuning seeds from here on.

The same reviewer found that a ship with nobody at the guns could still fire, that changing a load cancelled a broadside already ordered, and that the screen gave away what the enemy had loaded. All are fixed and tested.

### What NC-3 doesn't show

- **Grape has no clear use yet.** Firing it close in does worse than raking with round. It is meant for boarding, which is NC-5.
- **Sitting behind the green captain** wins 48%. She's meant to be beaten by simple things, but it is a dull way to win.
- **The trader never fires chain.** Making a pursuer pay for the chase waits for NC-8.
- As before, no person's fights have been counted.

## Gate 2

[01, section 7](../01-naval-combat.md#7-risks-and-what-would-prove-us-wrong) says to stop before NC-3 unless a well-sailed sloop beats the poor brig in at least half the open-water starts and raking changes decisions.

**It failed on the plan's first numbers.** The same kind of planner won 0–10% against the green brig and 17–27% against the able one.

**It passes now.** The well-sailed sloop wins 82% against the green brig and 58% against the able one. With raking switched off it wins none. In one fight from each start, knowing about raking changed the course in 110 of 520 decisions and held back 19 broadsides that were ready.

## How it was run

A sloop and a brig start 4 L apart on parallel beam reaches in a fresh wind, both undamaged, morale 80. Each row is 240 fights: 60 seeds from each of four starts, odd seeds on the other tack. The tables show seeds 300–359, which nothing was tuned on. The last column shows the tuning seeds, 0–59.

"Cross her stern" is a planner that tries two courses over the next 20 seconds and weighs the harm each does against the harm it invites. It sees only what a player sees. It stands in for a good player and isn't in the game.

```
DUEL=fresh go test ./cmd/battle -run Comparison -v   # now seeds 1800-1859, and islands
DUEL=tuning go test ./cmd/battle -run Comparison -v
```

### Against the green captain

| Tactic | Won | Lost | Got clear | Ran out of time | Median | Tuning seeds, won |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Cross her stern, holding fire for it | 82% | 18% | 0% | 0% | 119 s | 89% |
| Cross her stern, fire as soon as a side bears | 76% | 22% | 0% | 1% | 134 s | 83% |
| Trick: sit a length behind her and turn to fire | 34% | 3% | 0% | 63% | 300 s | 34% |
| Trade broadsides abeam | 3% | 97% | 0% | 0% | 115 s | 3% |
| Plan just as well, but not know about raking | 3% | 96% | 0% | 1% | 165 s | 2% |
| Trick: jam against her windward side | 0% | 69% | 0% | 31% | 145 s | 0% |
| Spin and fire | 0% | 83% | 12% | 4% | 152 s | 0% |
| Hold course and shoot | 0% | 2% | 50% | 48% | 238 s | 0% |
| Sit still and shoot | 0% | 64% | 12% | 24% | 161 s | 0% |
| Sail away | 0% | 0% | 75% | 25% | 28 s | 0% |

### Against the able captain

| Tactic | Won | Lost | Got clear | Ran out of time | Median | Tuning seeds, won |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Cross her stern, holding fire for it | 58% | 42% | 0% | 0% | 119 s | 56% |
| Cross her stern, fire as soon as a side bears | 32% | 67% | 0% | 0% | 121 s | 30% |
| Trick: sit a length behind her and turn to fire | 17% | 83% | 0% | 0% | 114 s | 15% |
| Trade broadsides abeam | 16% | 84% | 0% | 0% | 110 s | 15% |
| Plan just as well, but not know about raking | 2% | 98% | 0% | 0% | 130 s | 2% |
| Trick: jam against her windward side | 0% | 100% | 0% | 0% | 108 s | 0% |
| Spin and fire | 0% | 93% | 0% | 7% | 154 s | 0% |
| Hold course and shoot | 0% | 0% | 100% | 0% | 130 s | 0% |
| Sit still and shoot | 0% | 79% | 0% | 21% | 160 s | 0% |
| Sail away | 0% | 0% | 50% | 50% | 300 s | 0% |

### Crossing her stern, by start

| Start | Green brig | Able brig |
| --- | ---: | ---: |
| Sloop upwind | 90% | 48% |
| Sloop downwind | 43% | 27% |
| In line, one ship ahead of the other | 98% | 78% |

| Raking switched off | Green brig | Able brig |
| --- | ---: | ---: |
| Cross her stern | 0% | 0% |
| Trade broadsides | 1% | 3% |

## What was changed to pass, and why

| Number | First | Now | Why |
| --- | --- | --- | --- |
| Stern rake | ×1.8, 5 resolve | ×2.5, 8 resolve | Two ordinary broadsides did more than one good crossing |
| Reload | 14 s for every hull | Sloop 12, brig and merchantman 20, frigate 24 | A side was always loaded, so holding one back earned nothing |
| Hit chance at 3 L and 4 L | .68, .56 | .50, .36 | Shooting from far off paid better than closing |
| Escape range | 9 L | 7.5 L | A won chase ran two more minutes (NC-1) |
| Hulls that touch | Both stop | They glance off | They locked together for up to 280 s |

## What the agents found

One agent swept about 3,050 simple scripts looking for a cheap trick. Two beat the able captain of the time.

- **Sit a length behind her and turn to fire** won 71%. She only feared guns that already bore on her. She now treats a ship close astern as a threat, and luffs up to make it overshoot. It wins 17%.
- **Jam against her windward side** won 44% by locking the hulls where only the sloop's guns bore. Hulls now glance off. It wins 0%.

A second agent tried seven other enemy captains. The one that keeps her distance was the best sport and is now the able captain. A third reviewed the code cold and found the brig firing from outside the red water, a surrender offered after the fight was decided, and a shot thrown away at the time limit. All three are fixed and tested.

The builds also disagreed. A Mac rounds `a*b + c` once and a browser twice, so about one hit in 20 lost a different amount of resolve. 240 varied fights now end the same on arm64, amd64 and WebAssembly.

## What the owner said

On first play the duel felt slow and unresponsive, a held right turn could flip
to the left, and E was awkward for firing while steering. The flip was a bug:
the ordered heading ran past half a circle ahead of the ship, so she took the
shorter way. Holding the helm now keeps the order just ahead of her. Space fires
whichever side bears, P pauses, and the fight runs at twice the rules' time. The
rules didn't change, so the numbers above still hold. Turning through the wind
is still slow, because the ship stops there.

The owner then won a fight in 4:49 and couldn't tell: the card said only "She
strikes!". It now says "You won!" or "You lost" first. The owner's rule is that
sailors' terms add flavour but are never the only sign of what happened.

### Boarding and shot choice, 29 December 2026

The owner pressed B while outgunned, bounced off the other ship and was
sunk by cannon fire. They also couldn't tell what the ammunition offered
“in terms of strategy of battle”.

Checked the game window with scripted keys and clicks on the boarding
changes based on `35b1f4e`. No combat tuning changed.

- Clicking [Chain while paused](duel-next.webp) left round in both sides
  and showed chain next. The guide gave the ranges and reasons to change
  shot. Selecting grape twice started a fresh load on both sides.
- Clicking Board against the green captain put gold beside the sloop.
  After five taps of D and a turn back north, [the bow met the brig](duel-contact.webp).
  The bar stayed empty, the advice said to turn alongside and six hits
  took 30 hull.
- With the runaway trader astern, B and three taps of A followed by a turn
  back north brought her [alongside in gold](duel-hold.webp). The bar
  filled and [the hooks caught](duel-hooked.webp) without pressing B again.
  The trader was stronger, 8.4 to 8.0. Whole numbers had made that look
  like a tie.

## What this doesn't show

- **Whether anyone enjoys it**, or learns it without help. That needs people.
- **Starting downwind is hard.** Even the planner loses more than it wins there.
- **A runner is safe.** Against the able brig, a sloop that holds her course on a reach always gets clear. That was by design until chain shot arrived in NC-3.
- **The brig almost never rakes the sloop.** She avoids harm better than she seeks a crossing.
- **Following without a plan stalls.** Sitting behind the green brig runs out of time in 63% of fights.
- The tactics map covers one wind strength, one sloop and one brig.
- The green captain was made quicker to wake after seeds 300–359 had been seen once. That was for the feel of the start. The well-sailed sloop won 82% before and after.
