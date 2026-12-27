# Playable milestones

**Superseded for future work by [the career plan](plan/README.md) on 25 December 2026.** Keep this file as the record of what was built and tried before it.

These are planning labels. Each row describes a playtest to pass before expanding that system. Start with the [vision](VISION.md) and [first voyage](GAME_DESIGN.md).

| Stage | Deliver | Playtest |
| --- | --- | --- |
| 0.1 Foundations | Assess state ownership, then ship seeded voyages, clock controls, event log, save/resume and price fixes in small PRs | Repeat a route after reload. Confirm the same wind, traders and prices. See a helm response immediately and stop accelerated travel safely. |
| 0.2 Life at sea | Captain, ordinary crew, first officer identity, morale, food, pay, repairs and loss | Budget a profitable round trip. Explain a failed voyage from visible warnings. |
| 0.3 Piracy | Pursuit, demands, [naval battles](#naval-battles), surrender, abstract boarding, casualties, prizes and notoriety | Make a living by interception. Escape a stronger vessel by reading the wind. |
| 0.4 The company | [Delegate sailing](#delegating-a-crossing), hire and promote heroes, combine duties, earn specializations and survive injuries | Replay a crossing with different recruits and change what you delegate. |
| 0.5 Living markets | Regional production, consumption, merchant decisions, contraband and contracts | Compare prices after a trader arrives and after it is diverted. |
| 0.6 Allegiances | Reputation, patrols, commissions, bounties, wars and truces | Return to a friendly harbour and find a rival port closed for a known reason. |
| 0.7 Uncharted waters | Partial charts, storms, wrecks, landmarks, treasure and expeditions | Fund a voyage through discoveries alone. |
| 0.8 Rivals | Relationships, ambitions, mutiny, independent captains and delayed events | Meet a former companion whose choices reflect shared history. |
| 0.8a [Independent commands](#independent-commands) | Promote a trusted officer and dispatch a second ship | Weigh the proceeds of a trading mission against losing that officer aboard your ship. |
| 0.9 Careers | Backgrounds, ambitions, retirement, summaries, seeds and alternate starts | Finish a career and choose a different strategy for the next. |
| 1.0 Release | Balance, onboarding, audio, accessibility, performance, save compatibility and packaging | Start from a clean install, learn unaided, resume and finish a career. |

## Delegating a crossing

The seed 0 replay still needed 11 speed commands after #75. Players report that steering remains tedious. Start [crew delegation](GAME_DESIGN.md#giving-orders-at-sea) with a crossing before expanding the roster.

1. **Hand over the helm.** On seed 42, take the Port Indigo letter and plot waypoints on the chart. A trained helmsman should follow them without repeated helm or speed inputs. Take over mid-leg, hand back the course and reload. Check that the ship stops safely at the berth or explains a blocked leg. Repeat with green hands who can only hold a heading.
2. **Set course.** Repeat with a capable navigator and helmsman. Select Port Indigo without plotting turns. Compare arrival time, damage and interventions with manual sailing. Replay seed 0 and count speed commands on the longer crossing.
3. **Choose when to intervene.** Replay the same contact under Avoid contact and Hunting. Check that the first crew keeps clear and the second offers a pursuit decision. Compare real time, accelerated travel and running until interrupted from the same save.

### First delegated sailing playtest

On the working build based on `3bb12fa`, the scripted 1280×800 game on seed 42
started with Enter, J, Escape, M. From Coral Gate, Right, W three times, Down
twice and Space placed (348,147). A, Left twice, Down and Space placed
(336,148). N and R handed off and accelerated. D took the helm, then N and R
returned it. The crew reached Port Indigo at tick 348. Enter, J, Escape, M,
N and R sent the newly qualified navigator back to Coral Gate. Arrival was
tick 707 with full hull. Enter left 66 gold after two deliveries and payday.

With 1 XP supplied at departure, the seed 0 test used one R command. The
navigator planned 112 steps and arrived at Coral Gate on tick 818 with full
hull. A one-ration warning restored normal speed. The earlier full-sail
script arrived in 724 ticks. Test whether a first-time captain can place
precise waypoints near a port dot and understand the time cost of safe trim.
The starting watch can follow points. A separate green watch, individual
helmsman progression and specialist abilities remain future work.

After integrating recruitment on `1294d89`, the same seed 42 handback
exposed a rounding error. Resuming without moving shifted the plotted line
into the coast at tick 82. The helm now keeps the original leg until the
captain moves. The 1280×800 replay reached Port Indigo at tick 348 and
Coral Gate at tick 706 with full hull and 66 gold. K showed Hailey Xensor
as navigator with 2 XP. The seed 0 test now reached Coral Gate at tick 821.

### Reading a wind shift

On a working build based on `1a9b85b`, a scripted 1280×800 run gave seed
0's Falk Johnson 1 XP and the Explorer attribute allocation. Tapping Crew
showed the wind perk. Escape, Enter, J, Escape, N and R sent the ship to
Coral Gate. A banner named Falk when he adjusted course at tick 200.
The crew stayed at 64× and arrived on tick 548 with full hull. Reloading
at tick 199 produced the same final voyage state.

Across seeds 0 through 11, compare with the Merchant allocation and two
extra close-hauled bonus points to match sailing speed. Reading wind shifts
saved time on four crossings, tied on seven and cost 11 ticks on seed 10.
Seed 0 took 767 ticks without the perk. All ships arrived with full hull.
The crew can only estimate the current wind. Check whether players notice
the benefit at high speed before adding more alerts.

### Comparing passages

On the working build based on `eb07458`, seed 42 at 1280×800 started with
a test navigator at 1 XP. Enter, J, Escape, M and a tap on Estimate showed
45 tiles with four shoals in 18 hours for Follow wind. Fewest tiles showed
37 tiles with 31 shoals in 83 hours. With two rations and 2 gold aboard,
the second card warned of a shortfall of one ration and 4 gold. Tapping
that card, then pressing N and R, slowed the ship at the one-ration warning.
R resumed acceleration. The ship reached Port Indigo on tick 341 with full
hull. This was about 34 hours. The chart now shows the next wind shift so
the player can judge how long the departure conditions will last.

### Watch orders

On the build based on `ac1bdf9`, a scripted run at 1280×800 on seed 42
used V and a tap on Watch orders. Keys 1, 3 twice and 4 three times set
merchant sightings to Pause, ports to Notify and wind corrections to Log.
W, Escape, Enter, J, Escape, N and R sent a navigator with 1 XP to Port
Indigo. Placing a trader alongside during 64× travel paused the voyage at
tick 13. G showed the sighting. Escape, Space and R resumed the passage
without repeating the alert. Arrival was tick 357 with full hull. The save
test repeated this with two traders in range and one leaving and returning.

After integrating the specialist lookout from `eeb2d79`, the same crossing
with B twice for Hunt and two traders appearing together at tick 13 showed
one banner with a count of two. G showed both names. Escape, N and R
resumed without a second stop and reached Port Indigo at tick 357.

### Following a merchant

On the build based on `fa7b402`, a scripted 1280×800 run on seed 42
waited off Coral Gate until tick 570. X and the arrow keys selected
Admiral Nolif Crowther six tiles away. S put the crew in charge and the
helm showed Shadowing. At tick 573, X and I changed the order to Intercept.
The crew furled sail and paused alongside at tick 575. H opened the hail
screen for the selected merchant. The captain still had to choose a demand.

Separate tests resumed an interception after reload, held two to three
tiles from a repositioned merchant and used T then N to return to the
Port Indigo course.

### Staffing the helm

On the build based on `c02e22b`, two scripted 1280×800 runs on seed 42
hired Barbara Morse in Coral Gate and gave navigator Hailey Xensor 1 XP.
K, A, Right and a tap on Assign (E) put Barbara at the helm. B added
galley duty. The helm bonus fell from +12% to +2%. The ship page showed
Barbara, the active bonus and the Port Indigo course. Both runs used N
and R and stopped at full hull. Barbara arrived at tick 348 on helm duty
alone and tick 355 when she also cooked. The navigator covering the helm
without a recruit reached the same port at tick 355 in the route test.

On a fresh voyage K, A, E, K, 2 and N gave green hands the current
heading at half sail. D returned control to the captain. Tests also
checked a reload at sea, stops before rocks, shoals and waypoint turns,
and relieving and replacing the helmsman mid-passage.

### Captain-led navigation

Three scripted 1280×800 voyages on seed 42 based on `43e743f` used an
Explorer captain, Hailey Xensor with 1 XP at the helm and the default
wind-aware passage. Enter, J, Escape, M, V, N and R reached Port Indigo
on tick 354. Tapping Plot yourself (T) before V changed the chart and
estimate to Captain plots. The same ship reached Port Indigo on tick 354.

K, Q and K before accepting the letter made Hailey quartermaster and
kept her at the helm. The chart showed Waypoints only until the captain
took over plotting. The ship reached Cape Finch on tick 504. All three
arrivals had full hull. A separate test reloaded the shortest passage to
Cape Finch and confirmed the crew could not take over without a navigator.

### Quartermaster provisioning

Two scripted 1280×800 voyages on seed 42 based on `b10e6c7` started
with an Explorer captain, empty stores and 50 gold. K, Q, K, Enter, J
and U opened Supplies with a letter for Cape Finch. Tapping Order and
pressing R set Passage + 2 and protected 6 gold. L set the cap to 4 gold.
The preview showed two rations and a shortfall of one. M showed 44 gold
free at the merchant. U and L raised the cap to 8. Leaving port bought
three rations for 6 gold in one log entry. The manual run used B three times.

Both runs used M, T, N and R to sail and arrived at tick 519 with full
hull, 38 gold, 80 morale, one ration and no debt. The shift in wind meant
two meals were needed on a passage initially estimated at one. Keep the
extra meals visible when comparing the cook’s contribution.

### Galley and endurance

Two scripted 1280×800 runs on seed 42 based on `0091579` hired Barbara
Morse with Enter, H and R. Both used the Merchant attribute preset and
1 XP for Barbara, four rations and 50 morale. In one run K, A, Right
and a tap on Assign (B) put Barbara in the galley. U showed six meals.
After four midnights, the crew had one ration, two meals left and 72 morale.
G showed the extra meal saved on day 3 and served on day 4. With Barbara
off watch the crew had no meals left and 60 morale. Both had 27 gold.

### Repairs at sea

Two scripted 1280×800 runs on seed 42 based on `5b532d2` hired Barbara
Morse and bought one 2g kit at the shipwright. The test gave Barbara
1 XP and Explorer attributes. In one run K, A, Right and a tap on Assign (T)
put her on boatswain duty. S and O set the repair threshold to 75% hull.

Starting at 76% hull, crossing one shallow tile at full sail took both
ships to 75%. After two midnights the staffed ship had 95% hull and no
kits. The other had 75% and one kit. Both had 31 gold. G showed one
repair. In a separate run starting at 50%, Barbara reached 70% on the
first midnight and stayed there on the second with the locker empty.

### Training the watch

On the build based on `41b9288`, two scripted 1280×800 runs on seed 42
hired Barbara Morse and gave Hailey Xensor 1 XP as navigator. Both took
the Port Indigo letter and arrived at tick 355 using N and R. Without a
first mate the watch had 45 of 80 points. Assigning Barbara with K, A,
Right and F gave two points per tile. The watch trial passed on tile 40
without interrupting the crossing.

After saving and reloading, K and U showed the candidate. Tapping Promote
turned one of 12 hands into a hero with 1 XP. P showed Barbara as mentor
and zero deliveries. Escape, A and E placed the new hero at the helm.
G showed both the trial and the promotion. A replay test then delivered
the letter, made the graduate navigator and reloaded with the helm intact.

### Helm specializations

On the build based on `edd78fd`, a scripted 1280×800 voyage on seed 0
gave Falk Johnson 1 XP and took the Coral Gate letter. Enter, J, Escape
and N put Falk at the helm. He earned a specialization on tile 60 at
tick 283. Three replays loaded this save and opened K, P. Tapping the
full sail bonus led to arrival at tick 735. Pressing 2 for half sail
led to tick 739. Leaving the choice open led to tick 762. All three
runs ended at the berth with full hull. Tests checked the captain’s
manual practice, the last waypoint, shadowing, reload and shoal estimates.

### Delegating a refused demand

On the build based on `60cac5f`, two scripted 1280×800 runs used seed 42
with 11 hands and hired Barbara Morse. At tick 577 the trader carrying
11 cloth refused the demand. In the first run the captain led the clash
and finished with 84 hull. In the second, K, A, Right and a tap on Assign
(J) put Barbara in charge. The hail preview showed 92 hull remaining and
the Clash button produced that result. Both runs ended at 3 notoriety.
Only C moved the five cloth. G showed the refusal, who forced surrender,
the cost and the separate claim.

### Naval battles

On the working build based on `8738f25`, a scripted 1280×800 run tapped
Battle at Crown Reef (seed 8), resumed with Space and tapped Broadside at
tick 4. The red fort ring covered the harbour. Turning left 45° at ticks
8, 18 and 28 (16 fine turns each) and pressing F at 18, 26 and 34 took the
fight beyond the fort. The last incoming splash landed astern. The Cutthroat
struck colors at tick 37 with 86% of our hull left. Customs collected 8 gold.
Space let the helmsman close and H offered the prize. A separate straight
run pressing F every tick lost the trader at tick 43 with 77% hull left.
Saving at tick 5 preserved both incoming warnings and the outgoing volley.
In eight simulated held-key runs, holding F and making three half-second
A turns ten ticks apart led to four surrenders and four escapes as the
first turn moved from tick 5 to tick 12.

In a regular seed 8 voyage at tick 683, with French standing set to +1,
H and D brought up Morse's refusal. Tapping Battle and pressing 2 brought
up a green fort ring. The fort missed the moving trader. Tapping Rigging
at tick 688 slowed Morse and reduced resolve to 8. Break off at tick 692
returned the helm to ordinary sailing.

Next, watch an unaided player try the opening. Check whether they can read
the arcs, evade the first warning and understand why the fort intervenes.
The scripted runs do not cover first-time comprehension or release sign-off.

### Boarding and recovery

Three scripted 1280×800 runs on the build based on `0bd3042` repeated
the seed 42 refusal with 11 hands at tick 577. Tapping Board after D left
four wounded under the captain and three after assigning Barbara Morse
as master-at-arms with K, A, Right and Assign (V). C claimed five cloth
each time. K, U showed the ready hands and recovery forecast. At tick 720
one hand returned on each watch without a surgeon. In a third run the
captain led, then Barbara took the surgeon post with D before midnight.
Three returned, leaving ten ready and one wounded. Both encounter posts
fit the assignments screen after moving the selected hero into the heading.

### One merchant under Avoid and Hunt

Three 1280×800 replays loaded the same seed 42 save at tick 570 with a
Rum Harbour letter and a 1 XP navigator. Under Avoid, Admiral Nolif
Crowther closed the gap at tick 579. The watch originally stayed silent.
It now reports the close pass once and logs it without interrupting 64×
travel. No course input was needed through tick 585.

Under Hunt the watch stopped for orders at tick 573. X and S kept the
merchant under observation through tick 585. Replaying with X and I
paused travel alongside at tick 577. H hailed the same merchant. Neither
order made a demand. The regression test also reloads alongside and
checks the Ignore preference.

### Watch limits, voyage costs and repeated encounters

The following checks ran on the build based on `56336b1`. See the
[company plan](COMPANY.md) and [crew design](GAME_DESIGN.md#giving-orders-at-sea).

**Watch limits.** In two scripted 1280×800 runs on seed 42, the first
tile ahead was set to shallow water. K, A, E, K put green hands in charge.
Full sail, N and R brought the ship to a stop on tick 1 before entering
the shoals. The banner and G explained both options. With 2 then N the
watch crossed at tick 5 without damage. Taking manual control with 1
crossed at tick 3 and cost one hull. Tests also checked separate calls
for land, traffic and a required turn.

Two follow-up 1280×800 runs on seed 42 used deep water for the first
two tiles ahead. With green hands available, the captain sailed manually
to the first plotted waypoint at tick 4. Pressing 2 then N there ended a
one-point course at tick 5 without moving again. With a second waypoint
straight ahead, the watch carried on and stopped there at tick 8. Both
runs showed “Final waypoint reached” and no spurious turn in the log.

**Tight budget.** In the seed 42 voyage test, 12 gold covered a 2 gold
repair kit, two rations at 2 gold each and 6 gold in protected wages.
The quartermaster’s order bought food on departure. A second kit was
blocked. The boatswain restored 90 hull to 100 at midnight. After a reload
the watch reached the marked port, made payroll without arrears and
served a third meal from the cook’s savings.

**Repeated encounters.** The seed 42 replay started with 11 hands.
Barbara Morse led a boarding at tick 577. Three were wounded and one
recovered at tick 720. A nine-hand trader refused at tick 864. Withdrawing
cost only the demand. Barbara’s 1 XP reduced the next equal boarding to
two injuries, or carried over to save hull when reassigned as master
gunner. A third merchant with 13 hands appeared at tick 938. Repeated
boarding left three ready hands and full hull. Two clashes left nine ready
and 82 hull. Barbara reached 3 XP on both paths.

## Independent commands

The [first trading voyage](#a-second-ship-under-independent-command)
for [#119](https://github.com/silverbucket/pirate-wars/issues/119)
put a trusted helmsman in command of a sloop. The two ships
[share the channel](#sharing-the-channel). Check the
[fleet report](#reading-the-fleet-report-at-sea) for delays, expenses,
proceeds and the meeting port. A [recall](#recall-the-trading-sloop)
before delivery returns the goods. After delivery the captain brings
back the empty sloop and keeps the experience.

### Who should sail to Port Indigo?

On `f5109f0`, seed 42 at 1280×800, use the Coral Gate setup from
[sharing hands](#sharing-hands-across-two-ships). Save after buying
the sloop with B. Jorge Hunter has the helm. The flagship has eight
hands, eight rations, five rum and 67 gold. Reload for each row and
resume with Space. Make the sale or dispatch choice described below.
Take the same letter to Old Lantern with Enter, J, Escape, N, R.
Press Enter on arrival to collect 8 gold. Leave port, wait at sea,
save and reload at tick 500. Compare balances at tick 2369.

| Sale of five rum | Sloop fee | Old Lantern arrival tick | Gold left | Meals left |
| --- | ---: | ---: | ---: | ---: |
| Coral Gate before departure | 0 | 44 | 79 | 3 |
| Old Lantern on arrival | 0 | 44 | 69 | 3 |
| Port Indigo with two hired hands | 3 | 47 | 76 | 3 |
| Port Indigo with one hired hand and one company hand | 2 | 51 | 77 | 3 |
| Port Indigo with two company hands | 1 | 55 | 78 | 7 |

Keep Jorge aboard for the first two runs. Enter, M, 3, V sold all
five rum for 20 gold at Coral Gate or 10 at Old Lantern. Escape
twice returned to sea.

For Port Indigo, press Enter, S, L and cycle Left to the destination.
The default hires both sailors. Tap Hands once for a mixed watch
or twice for two company hands. Tap Dispatch or press D. Green
hands took the helm. Escape twice, K, A, E, K put Hailey in charge.
On tick 2368 Port Indigo's stock rose from zero to five and the purse
rose by 20 gold. Save, reload and advance one tick. K, W showed the
same sale and expenses. Stock stayed at five and Jorge kept 1 XP.

Selling at Coral Gate left the most gold and kept Jorge aboard.
Sending two company hands left enough food for seven meals for the
six hands aboard. The flagship arrived 11 ticks later. Jorge and
both hands were still at Port Indigo. Show the projected meals with
the speed penalty before dispatch.

## Tracking

The [Pirate Wars project](https://github.com/users/silverbucket/projects/2) tracks each playable change through Backlog, Ready, In progress, Review, Playtest and Done. Use the [issue template](../.github/ISSUE_TEMPLATE/playable-change.md). Link the merge and observed playtest result before marking an issue done.

[Life at sea](https://github.com/silverbucket/pirate-wars/milestone/2) starts with crew identity (#76) and officer choices (#77), followed by food (#78), wages and morale (#79), repairs (#80) and a profitable and failed voyage (#81).

## Opening playtest

The [architecture assessment](ARCHITECTURE.md) covers the simulation boundaries. Trade quotes and repeatable seeds have landed. On build `d5c2648`, seed 42 showed only open sea on the first frame at 1280×800. The captain had no visible destination.

The harbour change starts with sails furled and a choice between visiting a named port and setting sail. At 1280×800, seeds 0, 42 and 43 opened within docking range. Enter opened the dock, Escape returned to the ship and 1 sent it into open water. On seed 42 the first berth crowded the left edge, so placement now leaves room to centre the ship.

At Coral Gate a tavern lead named Port Indigo. The chart showed unlabelled dots. A chart mark now carries the report and bearing back to sea. On seeds 42 and 43 the sampled leads were 415 and 503 tiles away. Two of five sampled openings had no profitable outbound trade at initial quotes. A courier letter now offers a paid passage to the nearest other dock reachable by water.

A scripted helm test at 1280×800 used Enter, J, Escape and M, then changed sail and heading through the input handler. Seed 42 paid 11 gold for 37 steps to Port Indigo. Seed 0 needed 724 ticks for 105 steps to Coral Gate, about three minutes at normal speed. The script furled sails to turn and did not measure human play time. Replaying that route with the fixed update clock took 10,859 updates at normal speed and 1,949 when the script requested 8× in clear water. Both runs took 724 voyage ticks and paid 18 gold. The script pressed F 33 times. Test a single-command speed toggle if repeated inputs prove distracting in manual play.

The captain’s log playtest on seed 42 at 1280×800 used G in the merchant screen. The starting 50 gold dropped to 38 for two rum, rose to 49 on delivery and 57 on sale, then fell to 17 for fine sails. The letter covered the trading loss. After eight more trades, tapping Older showed the original five entries with their original balances.

The save playtest on seed 42 at 1280×800 opened V and tapped Save at tick 99. Loading held the ship at tick 99 until Space. The uninterrupted and resumed traces matched for all 285 ticks across ship movement, wind, traders, markets and the log. Launching again with seed 43 and pressing V then R restored seed 42, the letter for Port Indigo and 38 gold. The arrival check exposed a trade bug. Shallow water cost ten movement points, so traders looking for a cost below three could miss the quay. Traders now use the same harbour adjacency rule as the player.

For #75, a screen-guided run of seed 9 at 1280×800 used Enter, J, Escape, D, 1, V then S, F and Enter. I chose commands between captured frames with the clock stopped for observation. The wind and compass showed a turn from running to close hauled, but three F presses were needed for 8× and the arrival banner only said the ship slowed down. Silver Sound paid 8 gold. The 8 key now toggles fast travel and a marked arrival shows the port and docking key alongside any warning. The scripted seed 0 replay took 11 speed commands instead of 33 with the same 724 ticks, 1,949 updates and 18 gold. Seed 42 paid 11 gold in 285 ticks. Check learnability separately with a first-time player.

## Life at sea playtests

For #76 and #77 the 1280×800 scripted run on seed 5 used Enter, K, N or a tap on Quartermaster, then J. Both runs saved and reloaded before sailing. Captain Anne Reed had twelve hands and Finch, a reef pilot. As navigator, Finch helped deliver to Old Lantern for 20 gold. The script rerouted around traffic twice and spent 842 ticks covering a route quoted at 129 steps. As quartermaster, Finch offered Port Marigold at 159 steps. It took 384 ticks, paid 21 after Finch’s share and earned 3 more on five rum. Each run gave Finch one XP. On seed 42 Magpie found no profitable five-unit shipment to either port. The local letter alone paid 11 gold.

Next, show food endurance and the time until payday before departure. A route’s step count cannot promise an arrival time. Test a delay at sea and leave room for a diversion.

## First contact

On seed 42 at 1280×800, leave the sails furled at Coral Gate. On day 3
at 09:42 (tick 577), Admiral Nolif Crowther passes one tile southeast
with 11 cloth. H previously required a collision. H now opens the passing
ship’s manifest. With a second trader placed to the west, clicking Next ship
and pressing Left switched between the two manifests without advancing time.

Follow [Piracy](https://github.com/silverbucket/pirate-wars/milestone/3)
from adjacent contact (#21) to pursuit (#88), demands (#89), contested prizes
(#90), notoriety (#91) and a voyage funded by captured goods (#92).

## First demand

For #89, a scripted run on seed 42 at 1280×800 saved beside Admiral Nolif
Crowther at tick 577, then replayed that save. Letting the trader pass put 11
cloth into Coral Gate's market at tick 582. Pressing D and clicking Take cargo
moved five into the hold, and the same trader delivered six on the same tick. A
reload and a second hail offered nothing more. With a second trader placed to
the west, 13 hands refused the captain's 12 and kept all 15 rum. Each demand
cost one notoriety.

Two limits to carry forward. The panel predicts the answer exactly, so the only
open question is whether the cargo is worth the notoriety, which has no effect
until #91. While the player's ship sat at the Coral Gate berth, the arriving
trader waited outside for 500 ticks. Check whether blocking a quay should be
possible before prices depend on deliveries.

## After each playtest

Record the build, seed, controls, window size, intended decision, observed result and next adjustment. Separate measured outcomes from impressions. Check the game in motion for visual changes. Include a quiet crossing and a busy harbour. Can the player identify heading, danger and the next action without opening help?

Update the next slice with the evidence. Remove a mechanic if it consistently adds clicks without changing decisions. Keep detailed plans close to implementation.

## Provisioning playtest

On seed 42 at 1280×800, Enter → U → B bought one extra ration at Coral Gate.
Two letters paid 11 gold each. Saving and restoring before sailing back from
Port Indigo preserved the next payday. The crew ate two rations and received
6 gold by tick 529. The ship returned with 64 gold, three rations and 80 morale.
Replacing the missing ration would leave a 12 gold profit. Use that margin to
judge the cost of repairs in #80.

With a test purse of 2 gold, Supplies showed a 4 gold shortfall before departure.
Waiting through day 7 left 12 gold overdue. G showed two missed paydays and one
missed meal, each costing 20 morale. The helm showed the 25% speed penalty.

## Life at sea acceptance playtest

On seed 42 at 1280×800, take the letter at Coral Gate (Enter, J), leave
with Escape and use full sail (1) on the shortest passable route. At Port
Indigo the shipwright (S) quoted 3 gold for 72% hull and a 10% speed penalty.
Repairing (R) cut the return from 281 to 266 ticks. Two letters earned 22 gold.
Two repairs cost 6, wages cost 6 and replacing two rations (U, B twice) cost 4.
Both the original run and a replay from the departure save finished on tick
541 with 56 gold, full hull, four rations and 80 morale.

Skipping repairs for three legs left 22% hull. Save before the fourth leg
(V, S). Ignoring the shoal warnings at full sail sank the ship eight tiles from
Coral Gate on tick 1068. Reloading (R, Space) reproduced the loss. Switching
to half sail (2) instead preserved 22% hull and got the crew home on tick
1272, at the cost of a missed meal. The shipwright quoted 8 gold.

Waiting with sails furled and ignoring empty stores also ended a voyage on
day 10. The log (G) showed missed meals. Loading the departure save reproduced
the loss. N started a fresh company. These timings use a scripted helm in the
running game. Manual steering and traffic can change the outcome.

## Recruitment and captain playtest

On the crew branch based on `3bb12fa`, the scripted 1280×800 run used seed
42 to compare a local hire with the starting officer. At Coral Gate, Enter,
H, R and B hired Barbara Morse and one deckhand. The purse fell from 50 to
34 gold. M and B bought one rum. H, Right and F gave it to Barbara for a
toast to a lost crew. The hold was empty and 28 gold remained.

Escape twice, K and Right showed Barbara with 1 XP and a 34% navigator
bonus. N and C showed Captain Storm Oiltown with 1 XP and 1 extra morale
per payday. After closing both pages and sailing at full sail for 15 ticks,
K still showed Barbara on duty and 13 hands. The route quotes had disappeared
in open water.

Both heroes were pearl divers with the same favor. Try more varied requests
before expanding the number of favors per hero. Check whether a full crew
of 18 hands makes trader demands too easy at the current flat wage.

The [company implementation plan](COMPANY.md) tracks the next playable steps from captain creation through independent commands.

### Two hires for the return to Moon Key

On the 1280×800 build based on `8c3a5ca`, save at the start of seed
42. Press Enter, J, M, 1, B, H, F to take the letter, buy rum and
grant Hailey’s favor. Tap Hire to bring Barbara Morse aboard for 11g.
Press Escape twice, N, R and dock at Rum Harbour with Enter. On the
second run, reload the starting save, resume with Space and wait until
Rum Harbour to hire Anous Klappertown with H, R. Both runs reached
tick 358 with 44g after hiring.

Leave port and save. Press K, A, Right. Barbara offered +12% speed
at the helm and Anous +10%. Tap Assign beside Helmsman for Barbara
or press E for Anous. Press K, Enter, J, Escape, N, R. Save at tick
410, reload, resume with Space and press R. Dock at Moon Key and
press Escape, K, U to check the crew.

Barbara arrived at tick 589 and Anous at 586. The larger speed bonus
did not guarantee an earlier arrival. Both crews reached 83 morale.
Reload the Rum Harbour save with Anous and tap Assign beside First
mate (F) instead. Hailey steered home by tick 610. Morale reached 86
and the crew page credited Anous with training Gaylord Pud. All three
runs finished two deliveries with 49g, two meals and full hull.

## Captain creation and advancement

In the character build based on `cb5c1f9`, a scripted 1280×800 run on
seed 42 used Enter and R to roll Morse Xensor. C opened a blank signature.
After typing Grace Pike, Enter, Right, Up and B chose a different face,
age 31 and the Merchant background. A, Left, Down and Right moved one
point from Leadership to Seamanship. Enter twice started the voyage.

K, C and P showed Grace’s portrait, 4 Leadership and 5 Seamanship.
Returning to the record showed a combined hiring discount of 2 gold.
The quick voyage on the same seed offered a 1 gold discount instead.
The save test restored a custom portrait and the edited attributes while
the wind, traders and markets matched the unedited seed.

The delivery test advanced both captain and first officer after three
letters. Spending one point on each improved close-hauled speed and
reduced hiring costs. Repeated inputs spent nothing extra. Check how
easily a player notices an available point during a longer voyage.

## Sailing presentation playtest

On the visual revision based on `3bb12fa`, the scripted 1280×800 seed 42
run left Coral Gate with 1, turned with D, reduced sail with 2, turned
back with A, furled with 3 and paused with Space. The bow cue followed
the turn while the compass showed the ordered course. Foam stayed on the
old track and faded after stopping. Three successive paused captures
matched byte for byte. An 8× departure from open water returned to 1×
between ticks 42 and 53.

With ten traders staged off the quay, a single triangular sail, mixed rig
and wide paired squares distinguished traders under the same flag. The
player kept the three-mast galleon. Under fixed southeast and northwest
winds, the pod surfaced in sequence and gulls banked independently.
The next manual check is whether a player can recognise a returning
trader by its rig and colours before hailing it.

The follow-up run added a strong east wind, a close-up of westbound
dolphins and four staged traders on intersecting courses. The pods kept
their backs uppermost. Crossing wakes stayed below the hulls, and the
faction marks stayed on the same panel through the tack. At tick 53 the game
reported land ahead and normal speed. The next shoal warning at 05:36
recommended half sail.

## Specialist watch playtest

In the company build based on `1a9b85b`, a scripted 1280×800 run on seed
42 used Enter, H and R to hire Barbara Morse for 11 gold at Coral Gate.
Escape twice, K, A, Right and B put her on cook duty. U showed 75 morale
and four rations. S showed a furled ship at full hull and G showed the hire.
K returned to the helm. After 240 ticks at anchor, K and U showed three
rations and 76 morale. The navigation bar kept the crew, ship and journal
within one tap of Assignments.

In a controlled Hunt test a trader seven tiles away triggered a lookout
report. The same contact passed unnoticed without a lookout. Resuming the
order did not repeat the report. With no specialists, the automatic port
crossings reached Port Indigo at tick 357 on seed 42 and Coral Gate at tick
817 on seed 0, both with full hull.

Next, compare the cost of carrying extra hands against the benefits of
specialists before revisiting the 18-hand limit.

After rebasing onto `eb07458`, the seed 42 favor run used K, Right and A
after returning to the helm. Assignments showed Barbara Morse at 1 XP
with a 34% close-hauled bonus and the ability to reroute on wind shifts.

On the build based on `3a7ccf6`, multiple engine updates before a draw
repeated the capture script’s commands. The midnight shot showed day 6.
After running each setup once, the same seed 42 sequence showed day 2,
39 gold, 76 morale and three rations. The separate favor sequence left
29 gold and one XP for Barbara. The fix is confined to the capture runner.

### Finer helm steps

On the working build based on `edd78fd`, a scripted 1280×800 replay
on seed 42 started at (362,175) under a strong east wind. At full sail
east, D ordered 101.25° and Left trimmed that to 98.44°. Holding A for
32 updates ordered 87.19° on the tap, then 24 steps of about 1.41° each
after the tap interval. The bow and wake curved through the turn.
Releasing at 53.44° held that course until 3 furled sail. Check whether
the smaller taps make it easier to line up a harbour entrance by hand.

### Sideways drift on repeated turns

On the working build based on `edd78fd`, a scripted 1280×800 replay on
seed 42 started at (362,175) under a fixed strong east wind. At full sail
east, holding D for 150 updates followed by A for 150 updates swept through
the headwind and returned to east. The wake followed the bend. Over the
last 30 updates before furling with 3, the ship travelled 79 pixels east
and less than a tenth of a pixel sideways.

In a separate 60 Hz frame test, the earlier low-speed trace reached 40°
between the bow and the direction of travel. Preserving partial movement
through a turn and limiting lateral correction kept the angle within 2°
at 0.055, 0.33 and 0.68 tiles per tick over 1,500 frames each. This checks
normal speed. At high acceleration a frame can span whole sailing ticks.

### Sailing and traffic after the seas were connected

On the build based on `88b2ee7`, the same seed 42 turn reversal returned
the bow to east. The wake curved behind the stern. From frame 393 to 420
the camera followed the ship 70 pixels east with 0.07 pixels of sideways
movement. In a fresh voyage, Set Course took the 45-step passage to Rum
Harbour and arrived at tick 358 with no damage.

With the player anchored for 2,000 ticks on each of seeds 0, 1, 5, 9, 42
and 43, the longest observed pause among the 150 traders per voyage was
66 ticks. On seed 42 the incoming trader completed its Moon Key delivery
while the player occupied a berth.

### Withdrawing or contesting a prize

For #90, a scripted 1280×800 run based on `bd59c66` used seed 42 and
11 hands at Moon Key. At tick 577, H and D showed five cloth above both
choices. Escape left the ship undamaged with all hands ready, an empty
hold and one notoriety. Replaying from before the demand, tapping Board
then pressing C left seven ready and four nights of recovery. J then C
left 84 hull and 5% drag. Both contests ended with five cloth and three
notoriety. Repeating each and reloading the results matched the previews.

At 10 hull the prize stayed visible even though Clash was unsafe. For #91,
test whether the drag changes which heading lets the ship escape pursuit.

### Escaping customs

For #91, a scripted 1280×800 game based on `b4e1662` used seed 42 with
11 hands at Moon Key. At tick 577, H and Escape let the trader pass with
no pursuit. H and D warned of customs at three notoriety. Tapping Clash,
then C and Escape left five cloth, 84 hull and a cutter six tiles south.
G recorded the cause. The helm showed N and S across the fresh westward
wind. The cutter was still below the bottom of the map at first sighting.

From that save, tapping A once per tick twelve times and pressing 1 sent
the ship north. The cutter gave up at tick 637 with 44 gold and 82 hull
aboard. Four taps and 1 pointed east into the wind. Customs collected
8 gold at tick 597, leaving 36 gold. Reloading four ticks after setting
sail matched the uninterrupted outcomes. Turning north before advancing
the clock instead opened a nine-tile gap by tick 595.

Each three points of notoriety can draw one cutter if it has a clear
approach. It gives up after 60 ticks. Compare the fine and shoal repairs
against selling the first prize immediately in #92.

### Paying for a voyage with prizes

For #92, scripted 1280×800 games based on `263012d` started with 50 gold,
four rations and full hull. Every settled run restored those stores and
paid 6 gold in wages. The hail screen shows a local sale quote only within
docking range. Once claimed, it prices all units of that good aboard.

**Seed 42, Moon Key, 11 hands.** At tick 577, H, D and J followed by a
tap on Take cargo claimed five cloth. The merchant paid the quoted 21 gold
with Escape, Enter, M, Up, 3 and V. That was the gross sale before customs
caught up. Replaying from the claim, turn north with one A per tick for
12 ticks, press 1 and reload at tick 593. The cutter gave up at tick 637.
Use 3, M, S, Down four times, Space, Escape and N to return to (347,175).
The merchant now paid 17 gold. S and R repaired 18 damage for 2 gold.
U and B three times replaced three rations for 6 gold.

| Choice | Tick | Gold after expenses | Net | Ready hands |
| --- | ---: | ---: | ---: | ---: |
| Let the trader pass and sail the same loop | 722 | 37 | −13 | 11 |
| Deliver two letters instead | 722 | 60 | +10 | 11 |
| Sell the cloth on return | 722 | 53 | +3 | 11 |
| Wait for a second prize before selling both | 864 | 65 | +15 | 11 |

The peaceful loop returned at tick 716 and waited through midnight.
The courier used the first delegated sailing waypoints and earned 11 gold
each way. The second prize came from H, D and C at tick 864. Three rum
sold for 12 gold and raised notoriety to four before payday at tick 960.

**Seed 9, Needle Rock, 12 hands.** Save at tick 236. H, D and C took three
cloth. Selling immediately paid 12 gold. Waiting until tick 480 paid 9.
After replacing two rations for 4 gold, the immediate sale left 52 gold,
the delayed sale 49 and letting the ship pass 40. All 12 remained ready.

Keep the current prices. A single prize can cover expenses or fall short,
and courier work beat the first prize on seed 42. For living markets,
measure how much of the price change comes from the remaining delivery
and how much comes from other traffic.

### A recovered spyglass

For #97, a scripted 1280×800 game based on `1b10eba` used seed 42 at
Moon Key. Enter, T and a tap on Recover picked up one brass spyglass.
H, R, Escape twice, K, A, Right and L hired Barbara Morse and posted her
as lookout. Gear (I) compared the captain’s cargo view with Barbara’s
nine-tile Hunt range. Pressing 1 kept the glass with the captain.

At tick 573, X showed Admiral Nolif Crowther four tiles away with 11 hands,
11 cloth and Moon Key as destination. Escape, K, I, Right and a tap on
Transfer gave Barbara the glass. With a merchant staged nine tiles east,
Hunt stopped and named the contact. Back in the company, A, Right, B
and I showed Barbara as cook with a six-tile range. Reloading preserved
the wearer and range. Tapping Stow restored five tiles.

The test also moved the wearer into the first officer slot and checked
the first tile beyond each sighting limit. The glass belongs to the
company. When departures and deaths become playable, return it to the
locker before removing its holder. Check whether a distant report gives
enough direction to follow a merchant outside the visible chart.

### Hailing a selected ship

For #21, a scripted 1280×800 game based on `894c5e4` used seed 42.
Wait at Moon Key until tick 570. X and the arrows selected Admiral Nolif
Crowther. Space explained the one-tile limit. I closed the gap and paused
at (348,176) on tick 575 without a bump. H showed 11 cloth.

After Escape, a second merchant was staged one tile east. X selected
Traitor Gladwin Zell. Tapping Hail showed 15 rum. Right returned to
Crowther’s 11 cloth. Reloading the two-ship save and using X and Space
on Zell showed the same 15 rum without changing the pursuit. Escape,
Space, D and 1 took the ship to (353,184) by tick 605. H reported no
ship alongside.

Keep both Clash and Board within one tile, including diagonals. The
decision after refusal is whether to risk hull or ready hands. Neither
option skips the approach or allows a demand from shadowing range.

### Paying a larger crew

On the build based on `f8257d4`, scripted 1280×800 games on seed 42
compared 12 hands with 18. Enter, H, a tap on Hire 1 and five presses
of B filled the berths at Moon Key. The first hire changed the two-day
payroll from 6 to 7 gold. The second kept it at 7. A full crew cost 9.
Wounded hands still draw pay. With 10 gold, Enter, U, R, H and B blocked
the first hire because it would leave only 6 gold for the larger watch.

Both crews used the first delegated sailing waypoints for two letters,
reloaded on tick 479 and returned on tick 572. Enter, U and B twice
restored four rations. Both had full hull. Twelve hands finished with
62 gold. Eighteen finished with 35 after 24 gold in hiring fees and
3 extra gold in wages.

In separate runs waiting at Moon Key until tick 938, H and D brought
a refusal from Admiral Salvodor against 12 hands. Both 14 and 18 won
surrender. With 14, C claimed seven rum. Selling for 21 gold, paying
twice and replacing four rations left 41 gold on tick 960. The extra
four hires would have bought no advantage against this trader. Keep the
18-hand limit and compare food endurance on the next long crossing.

### Feeding a larger crew

On the build based on `6eddf5c`, scripted 1280×800 games on seed 15
took the first letter with J, checked Supplies with U, then sailed with
N under a navigator with 1 XP. Each run started with four rations,
reloaded after the first meal on tick 240 and reached Port Ember on tick
719. Waiting one tick to dock made the difference visible in K, U.

- Twelve hands had one meal left and 81 morale.
- After Enter, H and six hires with B, 18 hands had three saved portions
  after the first night. They used those on the second. One ration alone
  could not feed them on the third. Morale fell from 81 to 62 and the
  crew page called for one more ration.
- With a recruit assigned to the galley and given Merchant attributes
  and 1 XP for this comparison, 18 hands had one meal left and 90 morale.
  They had only 6 gold against the next payroll of 9.

On seed 42 the first hire previewed four meals dropping to three.
With 18 hands and one ration, tapping Buy 1 restored one full meal.
From empty stores, Passage + 2 quoted five rations and kept 9 gold
for wages. Keep the shortage warning even when the hold still has food.

### Sailing short-handed

On the build based on `b55b17f`, two scripted 1280×800 games on seed 42
started with 11 hands and a navigator with 1 XP. Enter, H, R hired a
companion. At Moon Key on tick 577, H and D drew a refusal. Tapping
Board left four wounded. The boarding preview, Crew (K, U), Ship (S),
dock and sailing display agreed on seven ready and 8% less speed.
With a completed trial supplied for the preview, promotion would have
left six ready and cost 16% speed in total.

C claimed five cloth. Enter, J, Escape and N sent the letter to Rum
Harbour. After a reload on tick 617 the penalty lasted until one hand
recovered on tick 720. Arrival on tick 722 left one meal. Replaying
the refusal with the companion assigned via K, A, Right, V and boarding
with B left eight ready. After the same reload tick, arrival on tick
717 left two meals and time to dock before midnight. Keep eight as the
full-speed watch. The first hand back can matter before everyone heals.

### Regional markets and a diverted delivery

On the build based on `dcb7cc4`, the scripted 1280×800 game on seed 42
opened Moon Key's merchant with Enter, M. Without local industry the
opening stocks of 13 rum, 8 powder and 16 cloth stayed fixed through
tick 577. With industry, reloading on tick 239 and advancing once left
10 rum and 11 powder. Powder fell from 10 to 9 gold. Cloth stayed at 16.

Compare two runs from tick 577. Waiting for the merchant to deliver all
11 cloth left 27 at 4 gold on tick 720. After H, D, C and Escape diverted
five, the port had 22 at 5 gold instead. In both runs local demand left
four rum and production brought powder to 17. Enter, M, Up, 3 and a tap
on Sell paid 17 gold for the five cloth and restored the other run's
stock and price. Next, have traders source their next cargo from real
surpluses so repeated arrivals cannot create goods from nothing.

### Merchants buying the return cargo

On the build based on `a28c56e`, a scripted 1280×800 game on seed 42
used Enter, T, I for the spyglass and K, I, 1 to equip it. Reloading
on tick 579, resuming with Space and examining with X showed Admiral
Nolif Crowther leaving Moon Key empty for Port Cinder. The town had
received 11 cloth. Tapping Hail and pressing D left notoriety at zero.
After a separate reload on tick 943, Admiral Salvodor delivered 14 rum
and left for Windward with seven cloth. The market went from 27 cloth
at 4 gold to 20 at 6. The spyglass showed seven cloth and nine hands.

In ten simulated days on seed 42 with the player kept supplied at Moon
Key, current prices alone filled 87 of 203 departures. Allowing one
night of production and demand on long routes filled 90. Estimating
one night per 80 tiles up to three nights filled 93 with 517 units.
Keep that forecast for now. Empty return legs give the spyglass a use
before pursuit. Watch for too few prizes once the initial cargoes arrive.

### Contraband under cover of a dispatch

On the build based on `851f75e`, a scripted 1280×800 game on seed 42
started with a navigator at 1 XP. Enter, J, T revealed a buyer for three
cloth in Rum Harbour. The first tip gave only the premium, which hid a
bad trade. The revised tip quoted 12 gold at departure prices. M, Up
and B three times cost 21 gold. Escape twice and N reached the berth
on tick 358. Reloading there and docking paid 11 gold for the letter.

At the tavern the new quote was 15 gold against a legal 9. Tapping
Smuggle left 55 gold and started a chase. R did not pay again. Staying
put cost 8 gold, leaving 47. From the same save, Enter, M, Up, 3 and V
left 49 gold and no pursuit. On the return letter with eight rum aboard,
the Moon Key tavern offered 18 instead of 12 on tick 593. R sold only
three and left five aboard. Keep the buyer optional at arrival and show
the current quote before departure. A premium alone cannot promise profit.

### A fixed price with a deadline

On the build based on `cf63e62`, a scripted 1280×800 game on seed 42
with a navigator at 1 XP opened Enter, M, Up. The revised contract row
showed 21 gold to buy the missing three cloth and 18 on delivery. B three
times, 3 and a tap on Sign accepted the letter and fixed the price for
48 hours. Escape twice and N set course. After a reload on tick 160 the
helm still showed day 3 at midnight as the deadline.

Enter on tick 358 paid 11 for the letter and 18 for the cloth, leaving
58 gold. The same cargo had fetched 9 legally or 15 before customs at
the tavern. Taking just the letter would still have saved 3 gold over
the contract. From the same arrival save, waiting until tick 481 paid
the letter alone and left 34 gold after wages, with all three cloth
available to trade. Keep the missing cargo cost beside the offer so
players can decline a poor deal or fill it with goods already aboard.

### A flag remembers a demand

On the build based on `339809d`, scripted 1280×800 games on seed 42
started with a navigator at 1 XP. Enter, J, Escape and N reached French
Rum Harbour on tick 358. Enter paid 11 gold and showed Friendly +1.

For the comparison, Enter, J, U and three purchases with B allowed a
longer wait off English Moon Key. H, D on tick 577 left French standing
at −1. H on tick 938 warned that another demand would close French ports.
Tapping Demand and opening M showed Rum Harbour shut, with English and
Dutch ports still neutral. A one-day closure ended before arrival, so
the second demand made no difference to this trip. Try two days.

After reloading on tick 938 and using N, the revised run arrived on
tick 1316. Enter showed hostile standing and reopening on day 6 at
21:48, matching the chart. The letter stayed aboard. Enter on tick
1418 paid 11 gold and brought French standing back to neutral while
notoriety stayed at two. Dismissing the second hail instead allowed
immediate delivery on tick 1316. Keep the two-day closure and show the
same deadline when plotting, arriving and trying to enter.

### A patrol from the closed harbour

On the build based on `ab1eef3`, a scripted 1280×800 game repeated
the two seed 42 demands at Moon Key. After tapping Demand on tick 938,
Escape, M showed the French closure and a patrol within seven tiles on
the marked destination. Escape, N and R sent the crew to Rum Harbour.
On tick 1301 a French patrol left the berth at (335,147) with the ship
at (340,146). Time returned to normal. Notoriety was still only two.

Reloading at launch and staying on course cost 8 gold on tick 1309.
From the same save, turning starboard with D once per tick for twelve
ticks and pressing 1 took the ship east across the wind. It escaped on
tick 1350 with all 32 gold. The short response window made a warning
on approach important. Keep the range visible before departure and
limit each flag to one patrol per closure.

### A letter of marque

On the build based on `dc3e6c9`, a scripted 1280×800 game on seed 42
started with a navigator at 1 XP. Enter, F, C at Moon Key showed that
neutral standing could not earn a commission. Two letters with J and
delegated passages with N brought the ship to Rum Harbour on tick 358
and back on tick 593. The Flags page showed Friendly +1 with both
the French and English. Tapping Accept spent the English point.

After a reload, waypoints (347,173) and (347,175) brought the ship
alongside Admiral Salvodor on tick 938. H showed a licensed demand,
no notoriety and a loss of one French standing. D used the commission
despite the refusal. B and C took seven rum and left notoriety at two.
Replaying the same approach without the commission kept the English
standing but reached three notoriety and drew customs. Keep the
commission limited to the demand. Escalation still carries a cost.

### Bounty on an inbound merchant

On the build based on `1f7bf49`, the scripted 1280×800 game on seed 42
repeated the two-letter voyage with a navigator at 1 XP. At Moon Key
on tick 593, F and C took the English commission. Tapping Take bounty
named Admiral Salvodor for 10 gold. The notice gave a bearing southeast
and a distance of 100 tiles. After a reload, the same two waypoints
led to the south berth. The lookout announced the target in sight.
On tick 938 the helm showed Alongside and H confirmed the bounty.

D, B, C earned the reward but left the purse at 66 gold. After another
reload the trader unloaded. Enter on tick 948 paid the promised 10 gold.
In a replay without claiming cargo the bounty expired at unloading and
the unused commission remained valid. Keep the two offers independent.

### Wars and truces

On the build based on `f750e0c`, repeat the 1280×800 seed 42 bounty
voyage. On day 3 the English letter showed war until day 5 and the
posting gave both deadlines, unloading and day 5. From tick 938, leave
the merchant alone. The cargo unloaded first. At tick 960 the last
meal warning took priority at sea. After reload, Enter and F showed the
letter suspended until day 7 with no new postings. At tick 1440 the
same letter covered French ships again. Replaying H, D, B, C on tick
938 instead secured the prize. Docking during the truce on tick 960
raised the purse from 60 to 70 gold after payroll. Keep earned rewards
safe and show treaty dates before the captain commits.

### A chart that fills in under sail

On the build based on `abde7eb`, play seed 42 at 1280×800 with the
navigator at 1 XP. M showed 5.3% charted with detailed port approaches
and muted, approximate coasts farther out. Six presses of D moved the
cursor to 407,175. It read Uncharted and coverage stayed at 5.3%.
Escape, Enter, J, Escape, N sailed the letter route to Rum Harbour.
At tick 358, M showed 5.4% charted. Reloading preserved the newly
surveyed channel and the destination mark. Keep public port bearings
and route planning available for the first voyage.

### A squall overtakes Moon Key

On the build based on `a6469c9`, leave the ship furled at Moon Key
on seed 42, 1280×800. M at tick 350 showed a squall west of port
moving east. Close the chart and advance at 8×. By tick 382 the
lookout had returned travel to 1× and recommended half sail.
Save on tick 399. Pressing 1 brought the hull to 97% at 16:00
even while the ship was in irons. Reloading and pressing 2 instead
kept the hull at 100%. Rain darkened the water without obscuring
the ship or the safe sail message. By tick 480 the sky cleared.

### A voyage paid for by salvage

On the build based on `5fcfe6a`, start seed 42 at 1280×800. Enter,
T and a tap on Plot wreck gave a waypoint 25 tiles east of Moon Key.
After a reload, N brought the ship alongside the broken mast at tick
54. The first playtest hid the wreck under the ship. Ending the route
one tile short kept both in view and the helm offered Salvage.
Enter recovered 12 gold. Reloading and pressing Enter again paid
nothing. M, A twice, Left five times, Space, Escape and N sailed back
to the starting berth. Enter at tick 276 showed 62 gold, three rations
and an intact hull. Replacing the one ration for 2 gold would leave
10 gold profit, without accepting a letter or selling cargo.

### From the wreck to Moon Key Light

On the build based on `7e0daa3`, repeat the 1280×800 seed 42 wreck
hunt. The strongbox named Moon Key Light. After a reload, M showed
the light 29 tiles southwest and 5.5% charted. Tapping its triangle
plotted two waypoints. C then L drew the same approach. Escape and N
brought the ship alongside the striped tower at tick 120. The lookout
reported a coastal survey and the chart reached 6.0%. Another reload
preserved the survey and the visited marker. The chart can guide a
second leg without sending the captain back to a tavern.

### The silver chest

On the build based on `93cb87c`, repeat the 1280×800 seed 42 crossing
to Moon Key Light. After a reload, M and G placed the cursor on the
tower and showed 7 west, 11 south. A, Right three times, S, Down and
Space marked the beach at 341,202. Clearing and tapping that chart
pixel plotted the same three waypoints. Reload and press N. At tick
182 the ship stopped beside a red cross. Enter raised the purse
from 62 to 80 gold. Enter after another reload left it at 80.
Keep the clue visible while moving the cursor and use the exact tile
for keyboard answers, since chart pixels can span several tiles.

### Shore parties on Treasure Beach

On the build based on `f0319e4`, play the 1280×800 seed 42 silver
chest hunt. At tick 182 press Enter again. With four meals aboard,
the four-hour spring trail quoted one meal. Tapping Go (1) and
pressing 8 returned the party at 22:12 with a repair kit, morale
up from 75 to 87 and three meals left. On a separate replay, setting
half sail recalled the party without refunding the packed meal.

From the same beach save, Enter, 2 and 8 sent the ridge party inland.
The preview included the midnight meal. The helm showed the return
time and warned about recalling the party. Reload on tick 214 and
resume. On tick 302 the wider survey and 16 gold arrived at 06:12
as promised, with one meal left and travel back at 1×. Keep the
clock running so long expeditions compete with trading deadlines.

### Trust survives a change of duty

On the build based on `065f739`, play seed 42 at 1280×800. Buy rum
and cloth at Moon Key, hire Barbara Morse and tap Give 1. K, Right
and Q put her in charge as quartermaster. Tapping Hero profile showed
+2 trust for the favor. Reload and reach tick 480 with 26 gold.
Paying six gold on time made Barbara loyal at +3 and raised morale
to 83. Hailey Xensor gained just the +1 for wages.

Replay with a maximum rum purchase leaving two gold. Missing pay
left Barbara neutral and Hailey wary at −2. Sell the rum, pay arrears
in Supplies and assign Hailey as navigator. The pay warning now
confirms settlement and her profile still remembers the missed wages.
Keep favors personal and pay history tied to who was aboard.

### A diver’s ambition

On the build based on `34b0ea6`, play seed 42 at 1280×800. Buy rum
at Moon Key, hire Barbara Morse and tap Give 1. Her profile now
asks her to salvage a wreck as first officer. Save before assigning
duties. With Hailey in command, the wreck paid 12 gold on tick 54
and Barbara stayed at 1 XP and +2 trust. Reload and use K, Right,
Q to appoint Barbara. The same recovery paid the same gold on
tick 48 and Barbara reached 2 XP and +3 trust. G recorded her
recovery. Reassigning Hailey after another reload kept Barbara’s
achievement on her profile. Keep the reward tied to the person
who did the work.

### A hearing before desertion

On the build based on `498cecd`, play seed 42 at 1280×800. Wait at
Moon Key without resupplying. On day 10 at tick 2160, the hands
stopped work with 9 morale and no meals left. Hailey had gained
enough trust from wages to vouch for the captain.

Replay from tick 239 with 32 morale and no food at 8×. The missed
meal paused travel at 14 morale. Tapping Pay spent six of 50 gold
and restored morale to 40. On a second run, G, Escape and R refused
the demand. Reloading and missing the next meal ended the voyage at
tick 480. With no gold and Hailey at +3 trust, V raised morale to
34 and her guarantee stayed spent after reload. At zero morale with
no gold or trusted officer, only refusal ended the meeting. Keep
the guarantee personal and let the crew reopen talks only after
morale recovers to 40.

### A familiar captain

On the build based on `9021e39`, play seed 42 at 1280×800. Buy
one rum at Moon Key, hire Barbara Morse and give her the rum. Tap
Part ways on her card and try R again. Barbara stayed ashore and
the captain kept credit for the favor. Reload and wait a day. At
tick 240, Recruit identified Barbara as captain of a French trader
bound for Moon Key. The nearest merchant in an earlier replay sailed
away from the port. Prefer ships already inbound so waiting at home
gives the player a chance to see their old companion again.

At tick 838 the lookout spotted Barbara. X, select Barbara, then I
brought us alongside on tick 852. H revealed seven rum in her hold
and a toast that raised morale from 81 to 91. Reloading and hailing
again kept morale at 91. Replay from the departure save with pay
trust set to −4. The favor left her wary at −2. She remembered the
missed wages and refused D with nine hands against our twelve.

### A second ship under independent command

For [#119](https://github.com/silverbucket/pirate-wars/issues/119),
use the build based on `86ed6c8`, seed 42, 1280×800. The test starts
at Coral Gate (192,157) with 120 gold, eight meals, Hailey at 1 XP
and the local recruit set to +3 pay trust after hiring. Hire Jorge
Hunter with H, R. Buy five rum with M, 2, B. Leave port and use
K, A, Right, E, K to give Jorge the wheel. Enter, S and tap Fleet.
Buy the sloop with B for 12 gold. Tap Cargo and use Up to return
to rum. Use Left to select Port Indigo, 564 tiles away. Both markets
offered 20 gold. The sloop's three gold expenses made this shipment
worse than a local sale. Keep the comparison visible before dispatch.

Tap Dispatch. The purse fell from 67 to 64 and green hands took
over. Reassign Hailey with K, A, E, K. Take the letter and sail
with N, R to Old Lantern. Hailey arrived on tick 47. Reload the
pre-dispatch save and keep Jorge aboard to arrive on tick 44.

In the dispatch run, the chart showed the sloop underway. Reload
on tick 497 with 431 tiles left. At tick 2368 Port Indigo's stock
rose from zero to five rum and the purse rose from 48 to 68. Reload
and advance another tick. Both balances held. The Fleet report
showed 20 gold proceeds and three expenses. R at Old Lantern could
not recall Jorge. For the pickup check place the flagship at the
sloop's berth in Port Indigo. Tap Rejoin. Jorge returned with 1 XP
and the sloop stayed in port. This first order uses a hired crew
and tracks the sloop on the chart. Test recall and shared traffic
before extending orders to escort and exploration.

### A captain’s ambition

On the build based on `e03c655`, play seed 42 at 1280×800. Press
Enter, cycle B to Naval officer and tap Take command. V showed
zero of three sealed letters delivered. Buy rum and cloth, help
Hailey with H, F and accept a letter. Leave port, N, R and Enter
delivered it at Rum Harbour on tick 358. K, C showed one of three.
Reload, return to Moon Key on tick 610 and repeat to Rum Harbour.
The third delivery on tick 728 earned Fleet courier with 64 gold
aboard. G recorded the title once. Reloading and opening V retained
the title, as did a controlled hull loss.

Count work already recorded on a voyage, including saves made before
these goals existed. Merchant sales count distinct ports. Smugglers
count lots sold, explorers count lighthouse surveys and survivors
count recovered strongboxes. Titles leave the player free to sail on.

### Retirement and replay

On the build based on `d18bacb`, repeat the 1280×800 seed 42 Fleet
courier run. Reload at tick 728 next to Rum Harbour. Open V and
tap Career. Escape backed out without retiring. C and a tap on
Retire closed the career. The summary showed the captain’s portrait,
64 gold, a gain of 14 after wages, three letters, one favor, 5.5%
charted and Hailey loyal at 4 XP. G and Escape returned from the
log to the retired captain. Escape could not resume sailing.

Tap Same seed, cycle B to Explorer and take command. This voyage
began with 50 gold, no history and two lighthouse surveys to make.
Plot the Moon Key wreck and sail for 20 ticks. V, C, Y left the
retirement option disabled away from port. After a controlled
shipwreck, C showed the cause and N opened creation on a fresh
seed. Keep the manual save separate from the career ending.

### Different starts on one chart

On the build based on `6103194`, play seed 42 at 1280×800. Enter
creation and tap Start. Hardship stayed locked on 4. Tap Choose
for Long passage, take command and wait until tick 480. Eight hands
left 42 gold and seven meals after payday. Replay with S, 3, Enter.
The prize crew’s sixteen hands left 26 gold and one meal. Keep the
watch and food costs visible together before the captain commits.

Earn Fleet courier at tick 728, retire and tap Same seed. S now
offered Hardship. Reopen the creator with the same temporary player
profile and tap Choose on Hardship. Six hands, two meals, 60% hull
and no gold left little margin. Reload, plot the Moon Key wreck
from the tavern and press N. At tick 79 Enter recovered 12 gold,
enough to pay and resupply. The challenge unlock belongs to the
player, separate from the voyage save. Quick voyage keeps the
standard start.

### A guided first delivery

On the build based on `1f2c7b6`, tap Guided voyage at 1280×800.
This opening uses seed 42. Enter visited Moon Key. Tap Take letter
and press M. Selecting cloth instead of rum prompted a correction.
On replay, 1, B spent six gold on rum. H and a tap on Give 1
trained Hailey. Escape twice, N and R sent the ship to Rum Harbour.
Reload on tick 100. Space resumed the crossing and the hint changed
to collecting pay on tick 358. Enter paid 11 gold, leaving 55 gold
and three meals. Escape left the port and cleared the guide.

Keep the guide optional. These scripted keyboard and pointer checks
show that the prompts follow play. A first-time player still needs
to try the opening unaided.

### Reduced motion

On the build based on `a99203c` at 1280×800, press F1 on the title
screen and tap Motion. The button changed to Reduced. Escape and F
started the guided voyage on seed 42. Repeat the rum purchase and
letter crossing above. After reloading at tick 100 the ship and
compass remained readable against still water. F1, M, Escape
restored full motion. Repeat to reduce it again. The watch reached
Rum Harbour on tick 358 and Enter left 55 gold, matching the
original crossing. Keep the preference across voyages and preserve
the storm tint even when rain streaks are hidden.

### Canvas and harbour sound

Players heard the looping bells as beeping. The game now runs silently
until we revisit sound effects. In a scripted seed 42 check, F1 showed
Motion and Close help. S left Help unchanged and M reduced motion.
Escape, F, W raised half sail and S furled it again.

#### Earlier playback test

On the build based on `bc45640`, press F1 at 1280×800 and tap Sound.
The label changed to Muted. Escape, F started seed 42 without opening
an audio device. F1, S, Escape, W enabled sound and raised sail at
Moon Key. The first snap can arrive while the device is starting.
Keep the cue until ready unless the player furls sail or mutes it.

Press 3 and repeat the guided delivery. Playback on macOS showed
both clips active as sail rose. At tick 100 the bells were silent.
After reload, bell volume reached one seventh at tick 311 and full
volume on tick 358. Enter left 55 gold. Escape, F1, S, Escape stopped
both clips. This checks playback state and levels. Listening on
speakers and headphones remains a separate mix check.

### Budgeting a first letter

On the build based on `8b31983`, use seed 10 at 1280×800. Enter
at Heron Bay. The 16g offer to Copper Key estimated 6g wages and
4g food, leaving 6g or a loss of 1g with the cloth favor. Tap Take
letter. M, Up, 1, B bought cloth for 7g. H, F and Escape trained the
navigator and removed the optional purchase from the estimate.
Escape, N, R and Enter delivered on tick 659. U, B, B, Escape
restored four rations with 49g left. J, Escape, N, R and Enter
delivered the return letter on tick 1006. Replacing two rations
again left 55g. Keep the one-time training tradeoff visible.

Repeat the first delivery on seeds 0–15, 42 and 99, buying the
officer’s requested good. All 18 arrived. Counting replacement
food, wages and the favor, 17 earned gold and seed 10 lost one.
The current-wind estimate matched 15 results. Seed 2 earned 2g
more, seed 42 earned 2g less and seed 15 earned 8g less. Crossing
a payday can erase the quoted margin. Keep the estimate separate
from the guaranteed payment.

### Opening a voyage

On an Apple M4 Pro, compare seed 42 on `a89bdff` with the same
build using two reusable search layers and compact town cost grids.
Run `go test -run '^$' -bench BenchmarkVoyageOpening -benchtime=8x -count=3 ./internal/game`
with the same benchmark on each build. The median time to create
a voyage fell from 369 ms to 304 ms. Total allocations per opening
fell from 1,120 MB to 113 MB. Peak memory was unmeasured.
On seeds 0, 10, 42 and 99, hashes of all 30 town
IDs and all 800×800 route costs per town matched the earlier build.
Keep the same save version and merchant routes.

### Resuming earlier voyages

On the build based on `0c436e5`, load seed 42 saves made at tick
100 by `88b2ee7`, `4a0a1c2`, `3977de4` and `a067c89`. All four
resumed a letter crossing with 44g and paid once on tick 358.
Keep the first connected-seas save in testdata. Its old route
starts the replay one tile away from the more recent saves.

At 1280×800, use a temporary profile. R on the title screen rejected
a version 1 save from `050c8b6` and explained the chart mismatch.
Tap Load voyage with a changed hull speed, then press R with a
changed day length. Each notice named the settings file to restore.
Tap Load voyage with the connected-seas save. It opened paused at
tick 100. V, S, V, R, Space resumed the newly written save. Enter at
Rum Harbour left 55g and one delivery. Keep version 1 tied to the
original chart so ships cannot resume on different terrain.

### Launching from an installed folder

The macOS build at `9de9db2` exited before the title when launched
from a read-only working folder. Creating pirate-wars.log failed.
Run the updated binary with `-seed 42` from that folder with a
read-only install and a fresh home directory. The process stayed
up and logged world creation to the user cache. Block the cache
and repeat. Standard error received the same startup messages.

Set hull speed to 0.62 and the day to 205 ticks beside the binary.
Put conflicting values of 0.11 and 17 in the working directory.
The installed voyage opened with 0.62 and 205. Keep both tunable
files next to the executable in release archives.

### A clean install

On the build based on `2afff1c`, run `make package` on macOS and
Debian Linux (both ARM64). Extract each archive into a folder with
a space in its name. Start from another directory with a fresh home.
The macOS app passed strict signature verification and logged world
creation. Its ad hoc signature covers local testing. Distribution
signing and notarization remain separate release work.

On Linux at 1280×800, use F1, M, S, Escape, F to start the guided
voyage with reduced motion and muted sound. Enter, J, M, 1, B, H,
F and Escape twice prepared Hailey. N, V, S saved at sea with 44g.
Pause, quit and launch the extracted game again. Click Load voyage,
resume with Space and use R to run the crossing. Enter paid 11g at
Rum Harbour. Escape, V, C, Y retired Storm Oiltown with 55g, no debt,
one favor and one delivery. The manual save stayed intact. This
scripted desktop check leaves unaided first-time feedback open.

### Recall the trading sloop

On the build based on `ac3e86b`, repeat the controlled seed 42
dispatch from Coral Gate at 1280×800. At Old Lantern on tick 497,
Enter, S, L and a tap on Recall changed the purse from 66g to 63g.
The sloop turned with 138 tiles to go. Leave port, advance 30 ticks
and reload. On tick 1134 the return notice named Jorge and Old
Lantern. Enter, S, L and a tap on Rejoin brought five rum and Jorge
back with no sale or extra XP. Hailey kept the helm.

Replay from tick 497 and let Jorge sell the rum for 20g on tick
2368. Enter, S, L, C, C charged once, leaving 65g. Reload. The
receipt kept the sale and showed 6g total expenses. Buy eight
rations in Supplies and leave port. On tick 3719 Jorge returned
empty with 1 XP. Enter, S, L, R collected him. The purse held 31g
after provisioning and wages. Keep the meeting port fixed when
the flagship leaves. Test shared traffic on both legs next.

### Sharing the channel

On the build based on `f145399`, repeat the 1280×800 seed 42 Coral
Gate dispatch. Tap Dispatch, Escape twice and advance 15 ticks. The
single-masted sloop was visible southeast of the flagship at (196,
161). Place a merchant on its next tile (197,162) and advance the
sloop once. Enter, S, L showed “Waiting for traffic” with 560 tiles
left. Reload and keep the merchant still. On the fourth blocked
tick the watch selected (195,162) and rejoined the original route
at (196,163). Keep the existing route while a brief obstruction
clears. A moored sloop releases its berth for pickup.

Replay with moving merchants. Tap Recall at Old Lantern on tick
497. The 139-tile return avoided the flagship’s occupied berth.
Reload and tap Rejoin on tick 939 to recover five rum. Without
recall, Port Indigo paid 20g on tick 2368. Press C to call the
sloop back and reload. The empty return took 569 tiles and ended
on tick 3725. Enter, S, L, R collected Jorge with 1 XP.

### Reading the fleet report at sea

On the build based on `d6698b5`, repeat the 1280×800 seed 42 traffic
test. Press K and tap Fleet. The report showed Jorge waiting for
traffic with 560 tiles left. In the moving replay on tick 497,
K, W, G, W returned from the journal with 431 tiles left. K returned
to the helm. Recall at Old Lantern showed 139 tiles back and 6g
spent. On tick 939 Fleet showed the officer within docking range.
Rejoin at the shipwright and check Fleet again. The sloop stayed at
Old Lantern and all five rum were aboard the flagship.

Reload tick 497 and let the sale finish. On tick 2368 Fleet showed
20g received, 17g before cargo cost and a bearing southeast to Port
Indigo, 695 tiles away. Keep orders at the shipwright so players
can check a distant sale without committing to a return voyage.

### A hungry watch

On the build based on `b37ae74` at 1280×800, use seed 42 with eight
hands, one wounded and no rations at Moon Key. At tick 240 press K
and tap Crew. The wound remained untreated. The warning identified
two hands at risk and one ration needed. Save and skip the next
meal. On tick 480 K, U showed five ready, one wounded, two sick and
a 24% speed penalty. The four-gold payroll still covered all eight.

Reload tick 480. Enter, U and a tap on Buy 1 spent two gold. Leave
port and wait for midnight. At tick 720 one sick hand had returned
and the speed penalty fell to 16%. Reload tick 240 instead and use
Enter, U, B before the second midnight. All eight were ready on tick
480, with 62 morale. Keep one missed meal as a chance to change
course before illness spreads.

### A share for the hands

On the build based on `22b76be` at 1280×800, wait at Moon Key on
seed 42 until tick 577. H, D brought up a prize of five cloth worth
21g locally. Save the surrender. Tap Share to keep four cloth worth
17g and raise morale from 80 to 88. Escape, G showed both the five
cloth taken and the one given to the hands. The purse stayed at 44g.

Reload and press H, C to keep all five at 80 morale. Reload again
and press H, S, C, S. Only the first claim counted. The merchant
kept six cloth in both cases. Offer the split only when at least
two units fit and morale can improve.

### Trading berths for a smaller watch

On the build based on `64bf92b` at 1280×800, use seed 42. Enter,
S, 2, Enter starts Long passage. For this comparison give the
navigator 1 XP and start with two wounded hands. Save at Moon Key.
Enter, S and a tap on Fit spent 8g, leaving 38g. Reload the fitted
ship. K, S showed a full watch of six. Return to the helm with K.
Enter, J, Escape, N, R reached Rum Harbour on tick 358. Enter left
49g and eight meals. Reload before fitting and repeat. The same
letter arrived on tick 364 with 57g after payment. Six ticks saved
on this run alone hardly justify the price. Keep the capstan as
insurance for crews that expect repeated shortages. Reload the
fitted ship and press Enter, S, Y. All 18 berths returned, with no
refund and a 16% speed penalty at six ready.

Restart with Prize crew (Enter, S, 3, Enter). Enter, H, B, B hired
two more hands. S, W declined the refit with all 18 still aboard
and 26g in the purse. Leave port and wait at Moon Key. After the
9g payroll, H, D, C on tick 577 took five cloth. No full meal
remained. Extra hands make the next supply stop more urgent.

### The cost of leading a boarding party

On the build based on `c4598df` at 1280×800, use seed 42 with
11 hands. Enter, H, R hired Barbara Morse at Moon Key. Leave
port and press H, D on tick 577. Save the refusal. Tap Board,
then C, Escape, K, C, P. The captain had 70 health and four
hands were wounded. A, Right, D, K put Barbara in surgery.
At tick 720 the captain was back at 100 and one hand was still
wounded.

Reload the refusal. K, A, Right, V, K, H named Barbara as leader
and showed health falling from 100 to 70. B, C, Escape, K, H,
Right, P confirmed 70 health and 1 XP. The captain stayed at 100.
Reload after the claim. On tick 720 G showed Barbara at 80 and
two hands still wounded. Repeat the refusal with the captain at
30 health. The button was absent and B explained the threshold
without taking the prize. Keep health attached to the person
when posts change.

### A day to treat a serious wound

On the build based on `e200fb8`, repeat seed 42 at 1280×800 with
11 hands. Hire Barbara Morse and assign her as master-at-arms.
At ticks 577 and 864 use H, D, B, C, Escape. At 938 press H, D.
Barbara had 50 health. The preview showed 20 after boarding and
a day to prevent a scar. Tap Board, claim and dismiss. Save here.
K and a tap on Wounds opened Barbara’s profile. The treatment
prompt initially hid Luck. With the shorter prompt all eight
attributes remained visible. Tap Treat to spend the last ration
and restore 50 health.

Reload at tick 938 and wait. Midnight used the last ration. The
six-hour reminder appeared on tick 1118. On tick 1178 Barbara
still had 20 health, now with a scar. Reload and check K, H, Right,
P. Her maximum stayed at 90. For the other treatment choice,
repeat the first refusal with the captain at 50 health. Board,
claim, dismiss and assign Barbara as surgeon. K, X, X restored
the captain from 20 to 50 and left both rations aboard.

### Remembering a lost companion

On the build based on `3ab1e44`, use seed 42 at 1280×800 with
11 hands. Hire Barbara Morse and assign both master-at-arms and
helm. For this replay give Barbara one scar, 50 health and the
spyglass at tick 577. H, D showed that another boarding would
leave 20 health and that she would die without care in 24 hours.
Tap Board, press C, Escape and save. K, X and a tap on Treat
used one ration. At tick 817 Barbara was still at the helm.

Reload after the claim. The six-hour warning appeared at tick
757. At 817 press K and tap Memorial. Barbara’s portrait, age,
background, both posts and 1 XP appeared with the cause and time
of death. The watch reverted to green hands, master-at-arms was
vacant and the spyglass was stowed. Reload and press K, Y. Her
entry remained. K, Enter, H, R at Moon Key showed In memoriam
and left the purse at 25g. Reserve lost identities even after a
deckhand earns a promotion.

### Who takes command

On the build based on `4391116` at 1280×800, use seed 42 with
11 hands. Hire Barbara Morse and wait at Moon Key until tick 577.
Give Captain Storm Oiltown one scar and 50 health for this replay.
Barbara carries the spyglass. H, D warned that the captain could
die and the voyage would end without a fit first mate. Tap Board,
press C, Escape and save. K, X and a tap on Treat saved Storm.
Health reached 60 at tick 817.

Reload and let the deadline pass. At tick 817 the loss screen
showed Storm’s portrait, 100% hull and no successor. C confirmed
death from wounds. Reload the same injury, press K, A, Right,
tap Assign (F) and press E. Return to the helm and press K, X.
The profile now named Barbara as successor. Reload at the six-hour
warning on tick 757. At 817 Barbara took command with the glass,
five cloth and 25g. Hailey remained first officer. Both first mate
and helm were vacant. Reload again and press K, Y to see Storm’s
portrait and service. At Moon Key, Enter, H, R could not hire
Barbara a second time.

### Who earned the crew’s trust

On the build based on `76f3b80`, use seed 42 at 1280×800 with
11 hands. Hire Barbara Morse and assign her master-at-arms.
At tick 577 set her health to 50. H, D, B, C, Escape left her at
20 health. For the comparison add Anous Klappertown to the roster,
set Barbara’s pay trust to +2 and save with two rations.

Press K, X and tap Treat. Storm spent a ration and Barbara’s
profile showed Loyal at +3, including Care +1. Reload and press
K, A, Right twice, D, K to assign Anous as surgeon. K, X, X
restored the same 30 health and kept both rations. Barbara stayed
Friendly at +2 and named Anous as the person she would trust in
command. All eight attributes remained visible.

Reload, press K, A, Right twice, F, K and give Storm a mortal
wound due at tick 578. Anous took command. Reload and press
K, H, Right, P. Barbara now showed Loyal at +3 under Anous.
Each healer earns this point once. Company pay, favors and goals
still count across changes of command.

### The first officer’s word

On the build based on `0410755`, play seed 42 at Moon Key at
1280×800. At tick 239 set Hailey’s pay trust to +3, morale to 32,
gold to eight and rations to zero. At tick 240 the hands demanded
a share. Tap Vouch and press Enter, U, B, Escape twice. Save.
K, H, P showed Hailey’s promise to pay six gold on day three.
The crew had 34 morale and one meal.

Reload and wait until tick 480. The crew ate, received six gold
and reached 43 morale. Hailey’s profile showed Respect and +2 pay
morale as first officer. Reload the same save and buy a second
ration. At tick 480 the crew had food but lacked two gold for pay.
Morale fell to 16. G showed the broken promise and the unpaid
wages. After another reload the profile showed Betrayed, +1 trust
from earlier wages and −2 pay morale from resentment.

For a separate reunion check, buy cargo, hire Barbara at Moon Key,
do her favor and part ways. Give her the broken promise for this
replay and reload. Select her ship with X and the arrows, then I.
At tick 852, H showed her reason for refusing. Morale stayed at
81. D confirmed refusal despite her nine hands facing twelve.

### Confidence after a missed treatment

On the build based on `1bcb063`, play seed 42 at 1280×800 with
11 hands. Hire Barbara Morse and assign her master-at-arms.
Give her 60 health at tick 577. Press H, D, tap Board and press
C, Escape. Save and press K, X. The deadline and risk of a scar
and fear fit beside Treat. Press X, K. At tick 864 H, D offered
boarding again with Barbara at 70 health.

Reload and let the wound scar at tick 817. The profile showed
90 maximum health. At tick 864 apply one recovery meal’s healing
to isolate the effect of fear at 40 health. H, D, B left the
encounter unresolved. Barbara asked to steer for 20 tiles.

Press Escape, K, A, select Barbara and tap Assign (E). Give the
navigator 1 XP for this replay. K, Enter, J, Escape, N, R set a
course to Rum Harbour. Save at tick 999. K, H, select Barbara
and press P. Confidence showed 10 of 20 tiles and helm practice
10 of 60. Reload and resume. At tick 1057 the helm reported that
Barbara had overcome her fear. The scar stayed. Count actual
course movement under that hero, even after helm practice is full.

### A hero’s account of the voyage

On the build based on `334c2bf` at 1280×800, use seed 42. Press
Enter, M, B, Escape, H, R, F, Escape twice and K. Tap Bonds to
see Hailey’s request. Tap Next. Barbara recalled the lost crew,
showed the completed toast and asked to salvage a wreck as first
officer. Escape, P opened her profile with Bonds next to Back.
The Captain tab and C still open the captain’s sheet.

For the longer account, at tick 240 give Barbara a pending wage
promise, a scar, 12 tiles of confidence left to earn and four
people who have treated her. Reload. K, Right, P and a tap on
Bonds showed both the day three payroll and the fear of boarding.
Tap More to see Hailey, Anous and Rackham with their portraits.
Left returned to Hailey’s first page. Browsing spent no points.

Replay with Storm’s promise broken and Anous as first mate. After
succession and reload, K, Right, Z showed Anous as captain with
Care +1. Barbara still named Storm in the accounts of her scar
and unpaid wages. Keep the voyage log for dated events and the
Bonds page for what each hero remembers.

### A seat at supper

On the build based on `f057100`, use seed 42 at 1280×800. Press
Enter, M, B, Escape, H, R, F and Escape twice. Give Barbara Morse
and Storm Oiltown 60 health each for this comparison. Save with
four rations and 75 morale. Press K, Right, Z and tap Supper.
Barbara offered to tell a story about her lost crew. The choice
showed one ration spent and three meals left. Tap Together.
Bonds showed Affection +1 and named Storm. Return to the helm,
reload and wait until midnight. At tick 240 both had 75 health,
two rations remained and morale stayed at 75.

Reload before supper. Press K, Right, Z, Space, Escape. Deferring
kept all four rations. Press Space, 2. Feast raised morale to 83.
Return to the helm, reload and wait until tick 240. Both had
70 health. Repeat with one ration. The invitation warned that
supper would leave too little for tonight. With no rations both
choices stayed disabled. A friend’s ambition doubles their help
at midnight. Only the strongest friendship aboard helps the captain.

### Rival watches

On the build based on `3724068`, play seed 42 at 1280×800.
Enter, M, B, Escape, H, F, R, Escape, J, Escape gave Hailey the
experience to plot a course and brought Barbara aboard. Press K,
A, Right, tap Helm trial and tap Start trial. Hailey kept the
wheel. Press K, N, R. The voyage paused at tick 38 with Hailey
ten tiles ahead. The prompt named Barbara and explained how to
change watches. Save here.

Press Space and keep Hailey at the helm. She won 20 to zero at
tick 73. Her watch bonus went from 2% to 8%. K, Z and a tap on
Next showed Barbara’s account of the longer watch.

Reload, resume, press K, A, Right and tap Assign (E). Press 3 to
see Barbara’s zero against Hailey’s ten. Return to the helm. At
tick 69 the trial ended in a draw. Reload again and press K,
Right, Z. Barbara remembered the equal watches. Hailey now had
6% and Barbara 16%, up from 2% and 12%. The shared bonus depends
on both heroes remaining aboard. A solo winner keeps their bonus
on independent command.

### After the watch

On the 1280×800 build based on `f7be2e6`, seed 42, press Enter, M,
B, Escape, H, R, F, Escape twice. Share supper with Barbara via K,
Right, Z, Space, 1. Press Escape, Q, Escape to make her first officer.
Plot the wreck with Enter, T, W, Escape twice, N. Salvage with Enter
at tick 48. Save here.

K, Z showed trust +3 and a Talk button. Tap Talk and Partners. The
journal remembered Barbara and Storm as partners. After a reload, plot
the starting berth and press N. At tick 287, V, C, Y showed them rowing
out to lay flowers over the wreck each year.

Reload the earlier save and press K, Z, Space, Escape. Barbara waited.
Space, 2 recorded close friends and removed the invitation. Both answers
kept her recovery at 20 health per midnight meal.

### Barbara’s homecoming

On the 1280×800 build based on `15a6311`, seed 42, repeat After the
watch through the wreck at tick 48. Open K, Z and tap Homecoming.
The first run exposed a missing page label that crashed the action
bar. After the fix, Barbara asked to return to Moon Key. Both buttons
were dim and pressing 1 and 2 at sea left the choice open.

Reload, plot the starting berth and press N. Save at tick 287. Open
K, Z, 4 and tap Town. English standing went from 0 to +1, Barbara
kept 2 XP and her journal described carving the names into the quay.
Reload and press K, Z, 4, Escape, 4, 1. She wrote the story in her
diver’s log and reached 3 XP. After saving and reloading, K, Z, 4, 2
left that ending intact.

### Meeting a recruit

On the 1280×800 build based on `184254d`, seed 42, save at Moon Key
before opening the dock. Press Enter, H and tap Meet. Barbara asked
for a lesson on currents. Tap Sponsor. Her hire and lesson cost 16
gold, leaving 34. Press Escape twice, save and reload. K, Right, Z
showed 1 XP and her memory of the old diver.

Reload the original save and press Enter, H, Space, Escape. Barbara
was still available. Space, 1 hired her for 11 gold, leaving 39 and
starting her at 0 XP. In a repeat with 17 gold and 6 reserved for
wages, Sponsor was dim. Pressing 2 kept all 17 gold and showed the
reserve warning. The standard hire remained available.

### Sharing hands across two ships

On the 1280×800 build based on `0803e6d`, use the seed 42 Coral
Gate setup from A second ship under independent command with eight
hands. Save before dispatch. Tap Hands, then press Space. With two
of our hands selected, the preview showed six left ready, −16% speed
and 1 gold for the passage. Tap Dispatch. Jorge left with five rum.
The purse fell from 67 to 66. Meals rose from 12 to 16. Payroll
stayed at 4 gold.

Give Hailey the helm and take the Old Lantern letter as before. She
arrived on tick 55. Reload at tick 505. Open Enter, S, L and tap Recall.
The receipt showed 2 gold total expenses. Leave port, advance 30 ticks
and reload. On tick 1156, Enter, S, L and Rejoin brought Jorge, both
hands and all five rum back aboard.

Replay the dispatch save with two hired hands. Press D without
changing the watch. The purse fell to 64 and Hailey reached Old
Lantern on tick 47. K, W showed 3 gold paid and a 3 gold recall.

### Sending a survey ahead

On the 1280×800 build based on `46a1ac6`, use the seed 42 Coral
Gate setup from Sharing hands across two ships. Leave the eight
hands aboard the flagship. Save with Port Indigo selected, tap
Survey and press D, Escape twice. Keep the flagship at Coral Gate.

At tick 497 press K, W. Jorge had charted 465 new squares, bringing
coverage from 5.3% to 6.5%. Save and reload, then Enter, S, L, C
and Escape twice. He returned on tick 844 with those discoveries
intact. Reload tick 497 and let the sloop finish. At tick 2368 the
report showed 1,970 new squares and 1 XP. All five rum stayed aboard.
Reload, advance a tick and press M. The chart showed a continuous
survey to Port Indigo, 10.2% coverage and no second reward.

Replay the dispatch save with Trade. Arrival still took 2368 ticks.
The sale brought in 20 gold and chart coverage stayed at 5.3%.

### A convoy to Old Lantern

Use the 1280×800 build based on `68952db`, seed 42, and the same
Coral Gate save as Sending a survey ahead. Tap Follow, then Dispatch.
Jorge loaded all five rum. Press Escape twice, K, A, E, K to give
Hailey the wheel. Enter, J, Escape, N, R set her sailing with the
letter. Save at tick 23. K, W showed the sloop two tiles behind.

Reload and sail on. At Old Lantern on tick 47, Enter, S, L showed
Jorge four tiles behind. Leave the dock and wait with sails furled.
The first run still had three tiles left after 80 ticks in light
headwinds. The revised build signalled when Jorge came alongside at
tick 162. Enter, S, L and a tap on Rejoin returned Jorge and all
five rum. The purse stayed at 72 gold and the sloop moved its berth
to Old Lantern.

Replay with Trade to Port Indigo. Hailey still arrived at tick 47.
K, W showed Jorge 546 tiles from his own destination.

### A storm watch off Moon Key

On the 1280×800 build based on `c98829d`, seed 42, start with 120
gold and eight rations. Hire Barbara with Enter, H, R and set her
pay trust to +3. Press Escape, M, 2, B to buy five rum. Escape twice,
K, A, Right, E, K put Barbara at the helm. Buy the sloop with Enter,
S, L, B. Save here.

Tap Escort, then Dispatch. All five rum stayed aboard the flagship.
Leave port and wait until tick 310. Press 2 and sail southeast.
The escort signalled a squall by tick 370. Save at tick 399 with
Barbara at (352,180) and the flagship at (353,181). Reload and press
1. At tick 400 the hull read 99% and the helm showed one point of
damage per hour. Reload and press 2. The hull stayed at 100%.

Replay the dispatch save with F, D. Follow loaded all five rum.
The ordinary warning appeared between ticks 380 and 385. At tick
400 the ships were in the same positions and full sail left 97% hull.

### Patrolling a trade route

On the 1280×800 build based on `da379de`, seed 42, use the Coral Gate
dispatch save from Sending a survey ahead. Tap Patrol and press D,
Escape twice. On tick 804, K, W showed two ships and a potential
4 gold. The second merchant’s name clipped the edge of the report.
The revised layout gives the last sighting its own line.

Save, reload and recall with Enter, S, L, C. Leave the dock. On tick
1704 Jorge returned with the same two sightings and no pay. Reload at
tick 804 and let him reach Port Indigo. At tick 2368, five sightings
paid 10 gold, 7 after passage expenses. Jorge earned 1 XP and all
five rum stayed aboard the flagship. Save, reload and advance one tick.
The purse stayed at 58 gold and Jorge kept 1 XP.

Replay the dispatch save with Old Lantern selected. P, D sent Jorge
on a short patrol. At tick 116 he reported one ship, The Snake.
The harbour paid 2 gold against 3 spent. He earned no XP.

### A sloop captain calls in the debt

On the 1280×800 build based on `04c12df`, seed 42, use the Coral Gate
dispatch setup with eight hands, eight rations and Jorge at +3 trust.
Select Port Indigo. Space twice, D and Escape twice sent two hands and
five rum. Set the purse to zero. At tick 480 the notice and K, W both
gave day 5 as the deadline. Save and reload with 20 gold. Enter, U,
tap Pay overdue and leave port. At tick 960 the next payment left
12 gold and Jorge was still bound for Port Indigo.

Reload the warning with zero gold. At tick 960 Jorge claimed the
sloop and turned back with 229 tiles to go and 8 gold overdue.
Save and reload with 40 gold. Payroll took 12 gold on day 7. Jorge
still owned the sloop when he reached Coral Gate at tick 1775.
Enter, S, L showed the five goods, two hands and trust cost. T
opened the tavern with all 28 gold intact. S, L, B bought the sloop
back. A second B cost nothing. Reload before the purchase and tap
Buy back and reload. All eight hands were ready, the purse held
22 gold and Fleet showed the sloop berthed at Coral Gate.

### Making room at home

Use the Coral Gate dispatch setup on the 1280×800 build based on
`a85ba15`, seed 42. With 120 starting gold the merchant only sold
eight powder after hiring Jorge, buying rum, opening a warehouse and
dispatching the sloop. Repeat with 500 starting gold to fill the hold.

At the shipwright tap Home port and press B. The purse fell from
459 to 455 gold. S, L, B, F, D sent five rum with Jorge. M, 3,
Down, B filled all 20 spaces with powder. S, L, R left Jorge alongside
and suggested storing five goods ashore. S, O, tap Store on powder,
then press 2 five times. The warehouse stopped at five and the hold
at 15. Save and reload. Enter, S, L, R brought Jorge back with five
rum. The purse stayed at 270 gold. Sell five units at the merchant
and return with S, O. Tap Load on powder and press 5 four times.
The warehouse emptied and the hold was full again.

Restore the five-unit warehouse and place the flagship at Port Indigo.
Enter, S, O, P marked Coral Gate 691 tiles northwest. The shipwright
refused to move the warehouse while the goods were still there.

### A return to the beach hideout

On the 1280×800 build based on `136d334`, seed 42, repeat the silver
chest hunt. At tick 182 press Enter to explore. Tap Go (3) and press
8. The eight-hour forecast included midnight and showed two meals.
Reload halfway through the work. At tick 262, day 2 at 02:12, food
had fallen from four to two. The green ring appeared on the beach.
Enter brought food back to four. Reload and press Enter again. The
helm gave day 6 at 02:12 as the next refill.

M, D, Space, N took the ship ten tiles east to (352,203) by tick
301. M, H plotted the return. Clear with C and tap the green ring.
The same single waypoint appeared. Close the chart and press N.
At tick 352 the crew stopped beside the hideout. Keep sails furled
through four more midnight meals. Enter at tick 1221 left food at
zero. At tick 1222 Enter supplied two rations and the helm showed
the next refill on day 10. The chart legend shows the remaining
stock so the player can check before retracing the route.

### A merchant remembers safe passage

On the 1280×800 build based on `6af3cbd`, seed 42, stay at Moon Key
until tick 577. H, D and a tap on Release left Admiral Nolif Crowther
with 11 cloth and the player at one notoriety. Dismiss, save, reload
and hail again. C could no longer take the cloth. Escape, D, 1 let
Crowther unload. At tick 580 furl with 3, save and reload. H showed
an empty hold for Port Cinder and a ration offer. Tap Agree. After
another reload, H, D, C, G left food at three and notoriety at one.

Repeat with 16 hands and eight rations from departure. At tick 943
H, D, G released Admiral Salvodor with 14 rum. Escape and advance
one tick. Save, reload and hail. He remembered the release and had
seven cloth bound for Windward. G raised food from four to five and
protected all seven cloth. Replay the same offer with D. The offer
disappeared, notoriety reached two and French ports closed for 48
hours. The new prize of three cloth was worth 12 gold at Moon Key.

### One licensed demand at sea

On the 1280×800 build based on `ddf4238`, seed 42, use the Coral Gate
dispatch setup with eight hands, eight rations and five rum. Select
Port Indigo. Tap Raid and press D. Without a letter the shipwright
directed the captain to Flags. The fifth button clipped the edge of
the order panel. Moving Raid beside Dispatch kept all choices visible.

Supply a French commission for the replay. Press Space twice, D and
Escape twice. On tick 800 Jorge took five of Seaman Lollie’s 13 rum.
The letter was spent, English standing fell to −1 and notoriety stayed
at zero. K, W showed the cargo. Save and reload. At tick 2368 Port
Indigo paid 20 gold. The report showed 19 after expenses and 1 XP.
Reload at tick 800. Enter, S, L, tap Recall and leave port. At tick
1709 Enter, S, L, R brought Jorge back and raised the hold from five
to ten rum without a sale.

Repeat with the same letter and two hired hands instead. The preview
showed that crews below 11 would yield. Lollie’s 12 refused on tick
800. The letter and standing cost were the same. Keep the forecast
visible beside the flagship speed penalty for assigning company hands.

### Eight hands or eighteen

On merged build `b764e6f` at 1280×800, use seed 42. Check both
companies at tick 577 after the first payday. Keep the starting
captain and use the departure screen to change the crew.

**Trade with eight.** Enter, S, 2, Enter chose Long passage. At Moon
Key press Enter, M, 1, B twice, Up, B to buy two rum and one cloth.
Escape, H, F gave Hailey one rum and her first XP. Escape twice,
Enter, J, Escape, N, R sent her to Rum Harbour. Reload at tick 240
and resume with Space. At tick 358 Enter paid 11 gold for the letter.
M, 3, V, Up, V sold the remaining rum and cloth for 7 gold together.
Leave port and wait until tick 577. K, U showed 41 gold after 4 in
wages, seven meals left, 45 of 80 watch training points and 83 morale.

**Intercept with eighteen.** Restart and use Enter, S, 3, Enter for
Prize crew. Enter, H, tap Hire 1 and press B to fill the berths.
Leave port and stay at Moon Key. Reload at tick 479 and resume.
Payroll took 9 gold. At tick 577 H, D made Admiral Nolif Crowther
yield. Tap Take cargo. Escape, Enter, M, Up, 3, V sold five cloth
for 21 gold. The company had 38 gold, 80 morale and one notoriety.
K, U warned that the last ration could not feed the whole crew.

**Check the same merchant.** Repeat Long passage and wait at Moon Key
until tick 577. Crowther refused eight hands. Boarding would wound
five and cut speed by 40%. The larger crew secured the prize without
injury but needed supplies before midnight. Keep the meal warning
alongside the ration count. The two voyages had different starting
budgets and jobs, so the final purses alone cannot price a new hire.

### Recovering the guided watch

On the 1280×800 build based on `7e6f173`, start Guided voyage with F.
K, Q, K made Hailey quartermaster. Enter, J accepted Santa Luz’s
letter and locked that choice. M, 1, B, H, F, Escape gave her rum.
The old hint said to sail with N, then to reassign the navigator.
Neither command could plot the route. The favor gave the captain
1 XP too, so the guide now points to captain-led plotting.

Leave port, save, reload and resume with Space. M, C, M cleared
the mark. The hint named Santa Luz. Enter, J, Escape restored the
destination. M, tap Plot yourself, N, R sent Hailey to Santa Luz
with the captain plotting. Enter at tick 476 paid 16 gold. Hailey
remained quartermaster.

Restart the guide. K, A, E, K relieved the helmsman. Repeat the
letter and favor sequence. At the quay and after reloading at sea,
the hint called for a helmsman. K, A, tap Assign (E), K restored
Hailey to the helm. N, R and Enter at tick 358 paid 11 gold at Rum
Harbour. Both replays used the normal assignment and letter rules.

### A merchant race from the tavern

On the build based on `50963ae`, play seed 0 at 1280×800. Enter, T, P
marked Port Cinder 58 tiles east. The tavern named a ship carrying 13
cloth. The port paid 5g, with a possible fall to 2g after delivery.
M, Up, 1, B, B bought two cloth for 8g. H, F spent one on a recruit.
Escape twice, N, R reached Port Cinder on tick 573. Enter, M, Up, V
sold the remaining cloth for 6g after two nights of local demand. The
purse held 42g after wages. A favorable unit price alone did not fund
the crossing.

On seed 42, Enter, T and a tap on Mark on chart selected Rum Harbour
30 tiles northwest. The first rum cost 6g against a 4g bid that could
fall to 3g. The wreck 26 tiles east was still available. Keep the
unprofitable lead honest when no merchant offers a profitable race.

### Resume directly from the pause banner

On the Linux ARM64 package based on `5e2879f`, at 1280×800 on seed 42,
start the guided letter with reduced motion and muted sound. Save with
V, S after setting course. On a fresh launch, R, Space, R left “Press
Space to resume” over a ship already sailing at 64×. The load message
also hid the clickable pause banner.

After removing the duplicate message, R immediately showed Resume
sailing. Clicking the banner resumed the crossing. R accelerated it
without a stale prompt. Enter at Rum Harbour, Escape, V, C, Y retired
Storm Oiltown with 55g and no debt. The save checksum stayed unchanged.
Repeat with R, Space, R from the title for the same keyboard behavior.

### A long name at retirement

On the 1280×800 build based on `fbed8cf`, use seed 42. Press Enter,
N, type 22 capital Ws, then press Enter twice. Open and close Crew
with K, K. Press V, C and click Retire. The full name used to push
the end of Moon Key past the right edge. With the heading fitted to
the panel, both the captain and port fit. G showed the log title
clear of the page count. Repeating V, C, Y with Storm Oiltown kept
the regular heading size.

### A dated price at the helm

On the 1280×800 build based on `5f75446`, start seed 0. Press Enter,
T, tap Mark on chart and press Escape twice. The long merchant name
previously left the helm note ending in “They” before any prices.
The two lines now show cloth at a cost of 4g, a bid of 5g and about
2g after delivery. Save on tick 280 and reload. The same prices were
one day old. Lowering standing with Port Cinder’s flag to −2 replaced
the note with the reopening time and patrol range.

On seed 42, wait one tick before Enter, T, P, Escape twice. After
30 more ticks, Rum Harbour’s report showed a powder shortage, nine
in stock and an 8g bid from three hours ago.

### Waiting instead of paying for recall

On the build based on `8676446`, repeat the 1280×800 seed 42 convoy
to Old Lantern. At tick 47 dock and open Fleet (S, L). Set the purse
to 4g with all four reserved for wages and save. C previously left
the arrival message in place. Now the row and notice explain the
reserve. With no gold, tapping Recall showed a 3g shortfall.

Reload and wait at sea with sails furled. On tick 162, Enter, S, L and
a tap on Rejoin recovered Jorge and five rum with all 4g intact.
Reload again. From Fleet use U, R to release the reserve, then S, L,
C. Jorge accepted the recall and 1g remained.

### Reading faction marks at sea

On the 1280×800 build based on `080f069`, use seed 42 with reduced
motion. Stage four traders per flag around (20, 20) in five columns.
Compare north and southeast headings. Dutch and Spanish traders
previously carried the same white X. The Spanish sail now has two
dark bars on gold. Both marks stayed visible on triangular and
square sails as the ships turned.

Press X and Right twelve times. The lookout identified the fourth
column as Dutch. Tap Next four times to check the fifth. The lookout
identified Commodore Elvira as Spanish, bound for Bell Shoal.

### Feeding the flagship after dispatch

On the 1280×800 build based on `2b11fe7`, seed 42, repeat the Coral
Gate dispatch with eight hands and eight rations. Select Port Indigo.
The preview used to show the fee and speed but left out the meals.
Tap Hands once. Seven ready hands meant an 8% speed penalty and 12
meals. Press Space. Six ready hands meant a 16% penalty and 16 meals.

Set two of the eight hands to wounded. Four could sail the flagship
after dispatch, but all six aboard still needed food. The preview
showed a 32% penalty and 16 meals. Press D and Escape twice. Save,
reload and open K, U. Crew confirmed four ready, two wounded and
16 meals. With six wounded before dispatch, the warning to keep a
ready hand aboard replaced the forecast.

### Racing a delivery

On macOS at 1280×800, press Enter then T on seeds 0, 2, 9 and 42.
The old report gave only our distance. At Sable Cove the new report
put the merchant 827 tiles from Port Cinder, with our 58 tiles below.
At Port Cinder on seed 2 the race to Saltwind looked much closer
at 216 versus 152 tiles. All four reports fit. Tap Mark on chart on
seed 0 or use P on seed 42, then Escape twice. The helm kept the
destination and dated bid.

Follow the opening merchant on seeds 0–10 and 42 while replenishing
the waiting player's food and gold. All 12 unloaded the quoted amount.
Only three opening estimates matched the eventual bid. At Saltwind on
seed 2, eight powder cut the bid from 8g to 5g at tick 539. At Rum
Harbour on seed 42 the bid had already fallen to 2g before the rum
arrived and stayed there. The tavern now says the estimate accounts
for that load alone.

### Arriving with sails already furled

On the 1280×800 build based on `2c3ced5`, play seed 42. Press Enter,
T and tap Plot wreck. Escape twice, save, reload, resume with Space
and press N. At tick 54 the crew had furled the sails, yet the banner
and helm still asked for 3 and the speed read 5.0 tiles/h beside
Stopped. Both prompts now say to press Enter and speed reads 0.0.
Press 1 then 3 without advancing time. The furl instruction appears
and clears with the sail setting. Enter recovered 12g.

Follow Moon Key Light to the [buried treasure](#the-silver-chest).
At tick 182 the crew stopped alongside the beach. Press 2 then 3.
Both prompts switched from furling to digging. Enter paid 18g once.

For a separate [salvage round trip](#a-voyage-paid-for-by-salvage),
repeat with the Hardship start unlocked. Start with no gold. Recover
12g at tick 79, reload and press Enter again. The wreck stayed empty.
Plot the starting berth and return at tick 375. Enter, U, B spent
2g on food. Escape twice and wait until tick 480 for the 3g payroll.
Buy another ration. Five gold and four meals remained, with no debt,
letters or cargo sales. The standard start finished the same test
with 52g and four meals after paying 6g in wages.

## Reading the watch and changing officers

Try seed 42 at 1280×800. The [dock](screenshots/dock.jpg), [market](screenshots/market.jpg)
and [quarters](screenshots/voyage.jpg) put the board over the scene.
Compare the [Moon Key tavern](screenshots/tavern.jpg) with the
[Rose Cay tavern](screenshots/jungle-tavern.jpg). The game selects
eight harbor views and four variations per shop by port and seed.

### Who is speaking?

At Moon Key, Enter then H showed [Hailey asking for rum](screenshots/recruit.jpg)
to toast the friends she lost. R hired Barbara, who wanted to celebrate
her diving partner’s first pearl. M, B and H bought one rum and returned to Hailey.
[Give 1 rum](screenshots/favorReady.jpg) removed one rum and showed
[her reply and both XP awards](screenshots/favorDone.jpg). In the guide,
Z and a click on End guide both recentered Recruit and Merchant. The
buttons used to stay 156 pixels to the right. All four checks now
showed zero displacement. Down moved focus on Supplies without buying.
Enter bought the selected ration. Clicking Next on Heroes cleared focus.

The [captain](screenshots/captain.jpg) has a gold frame and a You label.
In [creation](screenshots/creator.jpg), X switches sex and age crosses
five painted stages per face across 20 pairs. With Switch sex focused,
moving the pointer over Take command kept Enter on Switch sex.
After 90 Enter presses on Younger or Older the draft stayed open
at 18 or 80. Tab and Shift+Tab moved off the disabled control. Long
passage showed 46 gold and six rations before and after taking command.
A fitted capstan showed 12 berths. A captain at 70 health showed the
recovery per midnight meal.

The game picks from 150 crew paintings by age and name style, then
varies crop, direction and warmth by seed. Across 300 seeds every
35-person cast used distinct paintings. All 36 legacy captain slots
kept their sex with new art. Four graduates from an old save kept
their portraits aboard and away on the trading sloop. Jasper previously
changed paintings when away. The watch trial, promotion and mentor
profile also kept one portrait for the graduate.

Barbara beat Hailey 12–8 in the helm trial. Each account showed the
speaker’s portrait. In a separate trial, K, A, Right, E, K at the halfway
pause changed helmsmen without losing the course or repeating the alert.
Space resumed sailing and ten tiles each earned both heroes 4%.

At Supper, sharing a ration recorded a friendship. Barbara’s profile
showed 3 XP and zero deliveries. At 60/90 health it showed her scar
and 15 health per midnight meal. Raising Seamanship took the pair
with Knowledge from 13 to 14 and the speed bonus from 1% to 2%.

### Can I safely change the watch?

Enter alone on Recruit showed one hint. Down highlighted Hire and
left 50g aboard. Enter then hired Barbara for 11g. Repeated presses
and a double-click left her aboard. L opened a separate question.
Both Quit and Ctrl+Q opened the quit prompt. Esc returned to the
same question with Barbara aboard and shop shortcuts still blocked.
Down and Enter kept her aboard. L then clicking Part ways confirmed
departure. A Cook had to leave the post first and a first officer
needed a replacement. Sponsoring Barbara for 16g instead left 34g
and the guide recommended promoting her to navigate.

### Who gets paid?

On [Assignments](screenshots/letter.jpg), all eleven posts fit with
a letter aboard. Barbara’s preview showed +34% while Hailey, on duty,
gave +26%. [Keyboard focus](screenshots/focus.jpg) stayed on Promote
after one pixel of pointer movement. The previous officer kept steering
and gained the dedicated helm bonus. Assigning Barbara as Cook while
she steered cut her bonus from 12% to 2%. Replacing her as Cook restored
12%. Promoting her straight from Cook left it at 2% as shown.

After signing a timed order for three cloth and promoting Barbara,
a reload kept the deadline at tick 480. Delivery paid 11 gold for
the letter and 18 for the cargo. Barbara earned 1 XP. At tick 481 an
undelivered contract expired but the letter still paid. A save with
50 extra gold added to the quote was rejected. On the second route
a former smuggler earned share credit for brokering a 16-gold letter
even after changing duty. Taking over a navigator’s letter gave no
share credit. With a different officer delivering after a reload,
the signer and delivery officer each received the correct credit.

Switching away from the navigator [stopped the port course](screenshots/midway.jpg).
Captain-plotted courses continued. The [sailing panel](screenshots/sail.jpg)
showed 5.5 tiles/h under full sail. After helm reassignment it showed
0.0 tiles/h while furled and one N prompt to resume. Shadow and
Intercept restarted through the spyglass. The [chart](screenshots/chart.jpg)
shows Rum Harbour marked. Marking Moon Key alongside suggested M then
Enter, which docked the ship. With a staged
lighthouse clue, G then Right showed coordinates below the shortcut.

### What survives a change of plans?

- **Staffing.** Hailey’s 3g share left 16g for Santa Luz. Barbara’s
  1g share left 18g in preview, after promotion and at the dock.
  Food reduced the estimate to 16g net. With Barbara as a former
  smuggler, the receipt named Hailey for delivery XP and Barbara
  for her share, 1 XP and trust. A ration order showed the pause
  warning beside both the 1 XP requirement and the trained preview.
- **Succession.** Staged reloads paid 18g after Barbara died, took
  command or left. Another paid 14g with Jorge away on the sloop.
  Hailey earned 1 XP on each delivery. As captain Barbara kept her
  portrait, gained the gold frame and saw one active objective.
  Her receipt showed the 1g share already deducted at signing.
- **Guided crossings.** After clearing the mark and reloading, plotting
  as captain with Hailey as quartermaster paid 16g at Santa Luz.
  Starting with an empty helm and assigning Hailey paid 11g at Rum
  Harbour. Each receipt named her for the delivery XP. With no
  helmsman, clearing the mark and pressing M, 2, N held a heading.
- **Marks and trade.** After M, C, M cleared Rum Harbour, P on the
  chart or J in port restored it. With a manual waypoint set, the
  guide and chart both warned that choosing a port would replace
  it. P replaced the waypoint. From Moon Key to Rum Harbour, Heroes showed the shortest
  route (37 tiles), the dock the planned route (45 tiles), and the
  chart the direct distance (30 tiles).
  A staged detour to Santa Luz changed the remaining estimate to
  219 tiles and 75 hours. The signed quote stayed at 11g.
  After Enter without a selection, leaving Voyage or Recruit restored
  the Moon Key banner immediately. Swapping to Barbara just after departure
  kept the course and dismissed Hailey’s sailing announcement.
  Relieving the watch showed “Steering stopped” back at sea.
  After reassignment the helm panel offered N to resume.
  A staged tavern report survived
  reselecting the port and reloading. The lookout showed Anne Bonny’s
  12 crates of cloth beside the 11g letter. The Moon Key tavern
  showed the trader 238 tiles out, a 4g rum bid and an estimated
  3g bid after that shipment. The 4g rum bid aged from
  fresh to one day old across a reload. At a staged berth the bid
  stayed visible alongside, on the chart and after the 11g delivery.
- **Dock selection.** Select each shop and use T, P, Esc to mark a
  report for the letter’s port, then another port. Across all ten
  transitions Enter opened the same highlighted shop as the Mark
  destination action appeared or gave way to the Marked badge.
  At Coral Gate’s shipwright, Right changed the sloop destination
  from Old Lantern to Driftwood and Down changed rum to powder.
  Left and Up restored the original orders.

**Balance question.** A quartermaster can broker the longer route
and hand it to a navigator immediately. The agreed share still comes
out of the payment. Compare travel time and meals across more routes
before changing the incentive. Check whether players expect a replaced
first officer to keep steering when they promote a specialist.

## Can a new captain explain the choice?

The dock and Recruit screenshots exposed two problems to check before adding
more first-voyage prompts. A button covered part of the letter estimate.
A companion's request appeared beside a different sailor's hiring terms.
The player couldn't tell whether the item was needed for the delivery or
the hire. Test each decision with the guide off first. Ask the player what
the button will do, what it will cost and who benefits before they press it.

### Dock and hiring replay

In the 1280×800 capture on seed 10, the Copper Key letter paid 16g.
The estimate showed 6g for wages, 4g for food and 6g left. The route
description ended before Take letter. With the purse set to 2g, Recruit
showed a 6g shortfall for the specialist and 2g for a deckhand. The
deckhand preview showed wages rising from 6g to 7g and meals falling
from four to three. Crew requests showed Frederick's request for cloth,
the merchant's 7g price and the navigation skill he would gain.

On seed 42, hiring a specialist and a deckhand left the first officer
in place. After buying rum, H, C, Right, F gave it to Barbara. Her reply
confirmed the gift, the experience for both people and her change in trust.

### Next playtests

The [extended audit](PLAYER_CHOICES.md) covers 36 more choices, from captain creation to succession. Start with the five prediction tests at the end.

| Priority | Where the player hesitates | What the screen should explain |
| --- | --- | --- |
| High | On seed 42, both first officer buttons say “Promote”. The quartermaster “Takes 1g from pay” beside an 18g offer. | Name the role on each button. Say that the Santa Luz letter pays you 18g after Barbara takes her 1g share. The Rum Harbour letter is an alternative. |
| High | Company says “Stops port course” next to a speed bonus. | Before the player switches officers, name the current destination and say whether the ship will stop. Show how to resume. |
| High | Merchant says “With letter” and “Replaces smuggling”. | Explain that signing accepts the letter too. Separate the cargo deadline and payment from the letter payment. Say which opportunity the player gives up. |
| High | The guide says “Make room in the hold” even when the player only lacks gold. | Test a full hold, a short purse and reserved wages separately. Suggest an action that fixes the actual shortage. |
| High | Fleet compares “Here” and “There” with “Difference”. | Compare selling locally with sending the sloop. Show proceeds after dispatch costs and how much more or less the player would earn at current prices. |
| Medium | The chart changes “G starts” to “G plots”. | Say that G moves the cursor to the lighthouse before the discovery. Afterward it plots an approach to the treasure. |
| Medium | Supplies says “No estimate” and “Choose a fixed target”. | Explain that the quartermaster cannot estimate food for this crossing. Offer to stock up to four or six rations. |
| Medium | The patrol offer ends with “3 earn +1 XP”. | “Your sloop captain earns 1 XP for spotting at least three different merchant ships.” |
| Medium | A promise ends with “Respect” and “+2 pay morale as first officer”. | Keep the sailor’s reply in their own voice. Below it, say “If this sailor is first officer on payday, crew morale rises by 2 extra points.” |
| Medium | The ship page lists rations, meals and saved portions together. | Lead with how long the crew can eat. Show the purchase needed for the planned trip before explaining leftover portions. |

Repeat with long names, a disabled action and the guide visible. Check that
the explanation fits beside the button and that a keyboard player can find
the next action without hovering.

### Replaying the revised choices

These observations come from scripted play at 1280×800, with seed 42
unless otherwise specified. The [audit](PLAYER_CHOICES.md) keeps the old
wording so future playtests can compare what a new player understands.

- **Character creation.** After reallocating points, selecting Seamanship
  showed 5 Seamanship and 5 Knowledge for a total of 10. The preview
  identified 12 as the threshold for plotting a route without XP.
- **Hiring and assignments.** Meeting Barbara showed an 11g hire and a
  16g hire with training. On the cheaper path, assigning her as cook and
  previewing a promotion showed that the cook post would open and Hailey
  would keep steering. One capture exposed the surgeon description running
  into the next column. Shortening it restored the gap.
- **Trade.** At Moon Key, the merchant offered 18g for three cloth at Rum
  Harbour. The offer showed the separate 11g letter payment and the 48-hour
  cargo deadline. A test with a tavern buyer checked the warning when
  moving one of three goods into storage and its absence with four goods.
- **Fleet.** At zero trust the preview explained why Barbara could not sail.
  With trust set to 3, buying the sloop and choosing Patrol showed a 3g
  dispatch cost and the risk of losing the sloop after two missed paydays.
  The Trade button stayed visible while Patrol was selected.
- **Watch orders.** The default hunting order said the ship would furl
  sails while time continued. The button offered to pause instead.
  The control test changed the order by keyboard and then by clicking.
- **Supper and mutiny.** The supper preview showed three meals remaining
  and a choice between friendship and raising morale from 75 to 83.
  With morale set to 12, paying a bonus offered to restore morale to 40 while vouching
  offered 32. The regular 6g payday on day 3 remained visible.

Layout checks covered nine seeds, including low gold, a wage reserve,
a wound and different fleet orders. These checks measure whether the
choices fit. The next playtest should ask a first-time player to predict
the consequences before pressing a button, especially when a choice
closes another opportunity.

## Recognizing the company

Players reported losing track of people while paging through individual
records. Before expanding the roster, ask a new captain to identify who is
steering, pick a gunner and predict which post a promotion will leave open.

In a scripted 1280×800 run on seed 42, K showed Storm Oiltown as captain,
Hailey Xensor as navigator at the helm and 12 ready deckhands. At Moon Key,
the interview showed Barbara Morse could prevent 8 hull damage in a clash.
After hiring her, K, Right, A, B and Escape showed her as cook with +1
morale per meal. Her promotion preview warned that the cook post would
open. With two more recruits added for the layout check, selecting Rackham
and pressing N put him beside the captain as navigator. Hailey kept the
helm and Barbara remained cook. The longer name was shortened on the
portrait and shown in full in the selection heading.

### Giving orders from the roster

The portrait playtest left players thinking only two jobs existed. Put all
11 posts on the roster and ask a new captain to move the first officer to
their strongest specialty without visiting Assignments.

In the 1280×800 seed 42 replay, K showed all 11 posts and explained the
need for a second named sailor. After hiring Barbara, J opened the master
gunner handoff for Hailey. N put Barbara on navigation and left Hailey
steering and preventing 4 hull damage in a clash. B changed Hailey to cook,
kept her at the helm and left the gunner post vacant. A five-sailor setup
with a wound still showed all roles, treatment and both group controls.

### Comparing a sailor’s stats with a role

Showing every post at once pushed individual stats out of view. The roster
now starts with the selected sailor’s attributes and opens the roles on
demand. Assignments still shows the whole watch.

In a scripted 1280×800 run on seed 42, K showed Hailey’s eight scores.
C showed Storm’s own scores. After hiring Barbara, Right, Space and Up
twice previewed master gunner while Barbara remained off watch. Courage 7
and Luck 7 gave a total of 14. Enter closed the dropdown and her current
post showed the same 8 hull damage prevented per clash. The pointer test
selected cook, checked that previewing left the post vacant, then confirmed
the assignment. Escape kept the cook in place when previewing boatswain.
