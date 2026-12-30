# 01 · Naval combat

Working design under the [foundation](00-foundation.md). Combat first (P5) is a proposal. All new numbers below are **starting values**, including test thresholds. Distances, speeds and reloads compress a sailing fight to human playing time. The important realism is what you can do to the other captain and what they can do about it.

## 1. What this is for

The brig has twice your guns. You should feel that when she turns her side towards you. You should also feel relief when she fires too early. You have time to cross her stern. Spend the loaded side now to tear canvas, or hold it for a shot down the length of her deck? That decision should be visible in her wake, your pennant and the water ahead.

- **Always wanting the next thing.** A brig can deliver a devastating first pass. Hiring enough hands to reload while tacking makes her worth keeping. A prize that costs your best deck party and next month's profit can be a bad win.
- **Seamanship wins.** Make the other captain commit first. A sloop can tack inside a brig, choose the range and win without ever matching her weight of fire. A trader can win by getting home with the cloth.
- **People with plans. People remember.** Recognise a hunter by the way they cut off your escape. Let a captain lower their flag while there is still someone to spare.
- **Every career ends.** Let me strike before losing another officer. I should know what I stand to lose when I decide to make one last pass.

Aim for two to four minutes of unpaused play in a contested duel. A clean escape or a disastrous surrender can be much quicker. The first test is whether someone wants to try the same opening again from the other side of the wind.

## 2. What exists today

**Built so far.** NC-1 to NC-6 are playable as the practice duel (B at the title). The rules are in `internal/battle`, and `duel.go` and `duel_ui.go` draw them. Round, chain and grape, raking and damage to hull, sails, guns, crew and resolve work. A runaway trader can be chased. The crew can put sails, guns or repairs first, or board. A pirate comes to board you. The fight can be in open water or among islands with shoals, where a ship can hide and slip away.

**[The last broadside](evidence/career-ammo.md) is playable in practice and ordinary voyage battles.** Press **L** before the fight to try five rounds or an empty magazine. Both sides draw from the same supply aboard each ship. In practice and ordinary voyage duels, **C** calls the gun crews to [press sail](evidence/duel-sail.md#press-sail-after-a-hit). Each crate holds 36 rounds. The gunner keeps the open crate aboard until the last round goes. The staged Coral Gate siege keeps its delivery rules.

**[The Coral Gate blockade](evidence/cf-1-coral-gate.md) is ready to try.** The player can draw an English brig away from a merchant or run powder past her guns. The earlier open harbour trial remains available for comparison. Rigging damage and gunnery feedback apply across practice and voyages. A duel can continue past five minutes. Earlier tactics tables use a five-minute observation window.

**Boarding at sea is playable.** The owner approved the two-deck fight after trying the flag watch and halfway counterattack. At the hooks, lead with Enter or leave the exchanges to the crew with Space. B then G at the title still starts practice at the rail. The [voyage checks](evidence/boarding-on-deck.md#voyage-integration) cover the approach, capture, prize and automatic fight.

**NC-7 put it to sea.** After a refusal, F fights that trader in the real water around you. `battle.go` builds the fight from the voyage and brings the result home once. The voyage waits, then pays two days. The table below describes the battle it replaced, which is gone, along with the clash, boarding from the hail screen and fort fire. Merchants stand and fight. Until CA-4, losing the ship ends the voyage. Measurements are in [the duel evidence](evidence/naval-duel.md).

The old battle, read at `cdf1eaf`. The [roadmap](../ROADMAP.md#naval-battles) records scripted sequences.

| Code | Keep | Change or remove |
| --- | --- | --- |
| `battle.go` · `beginBattleVoyage`, `canBattle`, `startBattle` | B starts paused beside a real seed 8 trader. Refusal, cargo space, helm takeover and dropping acceleration already work. | Decouple the practice opening from generated port placement. Defensive fights must work with a full hold. |
| `battle.go` · `battleAngle`, `opening`, `volley`, `battleTick` | Check bearing and downwind projection. Keep warning, launch and impact distinct. | One movement credit, either beam ±46°, one 8-tick reload (6 upwind). A three-tick flight always removes 3 of 10 resolve or 2 plus 16 ticks of slower sailing. Enemy fire marks water every 13 ticks and uses `clashCost`. Replace both paths. |
| `travel.go` · `advanceTravel`, `main.go` · `processTick`, `sailing_tick.go` · `resolveSailingTick` | Fixed updates, ordinary sailing outside battle. | Today wind, trade, cutter, upkeep and battle share time. The 120-tick limit is 30 seconds at default speed. Split clocks. |
| `steering.go` · `bearing`, `sailingSpeed`, `internal/sailing/point_of_sail.go` · `EffectiveSpeed` | Compass, sail settings, interpolation and loss of way in turns. | Held helm can rotate about 84°/s. Replace instant heading changes and whole-cell movement inside combat. |
| `internal/npc/engagement.go` · `Engagement.next`, `battle_fort.go` · `nearFort` | Route survives combat. Rival seeks cover, circles at 2.8 tiles and runs at low resolve. Keep fort allegiance. | Replace neighbour scoring with helm orders. Remove free escort pressure and simultaneous cutter fines. |
| `battle_ui.go` · `helmKeys`, `drawBattle`, `internal/world/exchange.go` · `Exchange.draw` | Map, arcs, warnings and keyboard/action bar pairing. | Remove held F/R, instant T, shared readiness and the countdown to victory by endurance. |
| `pursuit.go` · `quarry`, `updatePursuit`, `battle.go` · `winBattle`, `validBattle` | Track the chosen ID. Preserve airborne fire on save. | Viewport loss or over five tiles breaks contact before impact. Surrender can require closing within 24 ticks. Remove both races. |
| `clash.go` · `clash`, `boarding.go` · `board`, `demand.go` · `takePrize` | Keep injury, share, bounty and single-claim accounting. | Both shortcuts guarantee concession at known cost. Hide both when the new duel enters voyages. Keep peaceful demands and walking away. |

**Reported evidence.** The [combat prototype](evidence/combat-prototype.md) found aimed rigging alone won 60/60 baseline fights, median 9.75 seconds. In the experiment, wind-aware mixed fire and blind mixed fire each won 54/60. Mean hull loss was 4.2 versus 15.9. Several rules changed together. The [evidence corrections](evidence/README.md) rule out the claimed range fix. Keep the incentive to manoeuvre. Discard windward immunity, free victory gold and the idea that longer reloads alone make this fun.

## 3. The design

### From hail to open water

`Approach → paused orders → sailing ↔ grapple → settlement → voyage`. A player whose demand was refused can leave or fight. A hostile approach allows flight from the first step. No attack on a ship safely docked. An attack, demand and subsequent claim are distinct acts. Record each once.

Zoom the existing chart around the two ships. One tile spans four tactical lengths (L). Centres start at their actual cell centres, 4 L apart for cardinal neighbours. Keep headings and trim. Set speed to the equilibrium below if making way, otherwise zero. Start with round loaded on both sides. Keep the coast, shoals and wind. No random arena, teleport to opposite corners or automatic turn abeam. Require clear sight, separate navigable starts and range ≤6 L to enter. Continue ordinary interception until then.

Use 0.25 s steps. Both captains read the same start state. Accept orders, begin transfers, check fire and grapples, then move both, advance work and resolve due impacts together. Check losses before boarding progress, then escape. A new shot lands exactly its stated number of steps after release. Store integer deadlines. Use continuous geometry, degrees clockwise from north, east and south positive x and y. Use Euclidean distance even diagonally. Round display only.

### Get the weather gauge

Wind points **downwind**. With unit wind vector w, you hold the gauge when `dot(enemy − you, w) > 0.5 L` and strength is positive. Within half a length neither side holds it. The windward ship can bear away to close. The other must tack to close or run to open the gap. Project your next six seconds including the ordered turn. Extrapolate visible opponents from motion alone. No reload bonus, shot denial or flat damage buff.

Measure angle from the direction wind comes **from**. Interpolate linearly between columns. Speed is zero through the no-go angle. The next point is at 60°. Rates are maxima before steering loss.

| Hull | No-go | 60° close | 90° beam | 135° broad | 180° run | Max turn °/s | Resistance K |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Sloop | 32° | .19 | .25 | .26 | .20 | 14 | 1 |
| Brig | 45° | .13 | .24 | .28 | .23 | 9 | 1.5 |
| Merchantman | 50° | .09 | .18 | .21 | .18 | 7 | 1.4 |
| Frigate | 48° | .12 | .26 | .32 | .26 | 6 | 2.4 |

Speeds in L/s. For example, in fresh wind, undamaged and fully worked, a sloop makes .095 L/s directly upwind by alternating 60° legs before turn losses. The brig makes .065. On parallel broad reaches the brig gains .02 L/s. A bad tack can spend that entire advantage.

The [battle speed display and sail trial](evidence/duel-sail.md) use 0.01 nautical mile per tactical length and the battle clock. Pause with **P** to compare steady speeds on the ordered course. At half sail the practice sloop needs less room and more time to turn.

Pressing sail increases the speeds above toward these limits, in L/s, with the same no-go angle. Each extra hand beyond the minimum works a share of the extra canvas. The full benefit requires half a watch extra, rounded up. Wind, hull, rigging, turning losses and shoal limits still apply.

| Hull | Fit hands for maximum | 60° close | 90° beam | 135° broad | 180° run |
| --- | ---: | ---: | ---: | ---: | ---: |
| Sloop | 12 | .22 | .275 | .275 | .21 |
| Brig | 24 | .14 | .26 | .305 | .25 |
| Merchantman | 21 | .095 | .19 | .22 | .19 |
| Frigate | 53 | .125 | .28 | .35 | .29 |

- Let dt be .25 seconds and `a = min(1, sail hands / hull minimum)`. Battle stations split the sailing watch. Below minimum, emergency handling is possible with a penalty. No sail hands means no drive or helm. Let `way = min(1,speed/.16)`. Turn towards ordered heading by at most `maxTurn × (.25 + .75a) × (way + (1−way) × .22 × canvas) × point × dt`. Point factor is .65 in irons, 1 at 60° and 90°, .9 at 135°, .8 running, interpolated as above. Use pre-turn values. The slower the hull moves, the more it depends on backing the remaining canvas to turn. Furled ships lose helm at speed below .02.
- Target speed = table at new heading × wind (0/.55/1/1.25 for strengths 0–3) × trim (full 1, half .55, furled 0) × a × `canvas × (.5+.005 H)` × speed modifier. S and H are remaining sails and hull. Interpolate canvas between 100, 75, 45, 15 and 0 percent at 100, 75, 50, 25 and 0 S. At zero S the hull coasts to a stop. A repair kit restores 15 S. Voyage sailing keeps its own emergency handling.
- Each step add .08 of the difference to target, then multiply by `0.99 ^ abs(degrees turned)`. Move along the new heading by speed × dt. A late hard turn bleeds way. A tack begun slowly can leave the stern exposed for a reload. Hold wind fixed during a duel. In dead calm allow **both** to accept separation immediately if out of gun range. Otherwise use the stalemate rule.

### Sea room

Sweep a radius .35 L disc along each step. Land takes away only the part of her way that drives her onto it, and pushes her .02 L off, so she slides along the shore. A ship against land can pole her head round at .8 of her helm. (First set to stop her dead. Ships then sat pinned for minutes.) Beyond the chart is deep water, so a chart that ends in a coast must be ringed with land. If discs would overlap, the hulls glance off: each ship loses only the part of her way that drives them together, and both are pushed .02 L apart. No ram damage. (First set to stop both ships dead. That locked them together for minutes and let a sloop win by jamming alongside where the brig's guns don't bear.) Look six seconds ahead and label predicted contact. Land blocks sight and shot on any intersection of the centre ray with a closed land cell. Shoals never block shot. Hide an obscured ship behind a last-seen mark that says how long ago it was. Show the seconds left until she is lost. Neither controller gets fresh observations through rock. A captain steers round land, keeps a deep hull off shoals, and heads for where a hidden ship should be by now.

On centre entry to each shallow cell apply the table once. Use the same penalties if raising to full inside it, once per visit at each severity (charge only the difference). Grounding holds speed at zero for the listed seconds, allows turning under canvas and interrupts escape if range closes. Leaving shallow water clears the speed cap.

| Hull | Half or furled | Full | Speed cap L/s |
| --- | --- | --- | ---: |
| Sloop | free | −1 H | .22 |
| Brig | free | −5 H, 3 s aground | .14 |
| Merchantman | −2 H | −6 H, 4 s | .12 |
| Frigate | −5 H, 4 s | −12 H, 8 s | .08 |

A protecting fort is optional after the duel works. Retain the five **tile** ring, show its allegiance before commitment. Every 24 s starting at 12 s, mark the hostile ship's current position if in range and visible from the fort's seaward muzzle. After 4 s deal 8/K hull inside .65 L, with normal resolve loss. Separate shore label and impact time. Suppress fire on grappled ships. No allied finishing exception.

### Work the ship

H, S, G (guns), C (crew) and R (resolve) are remaining points, clamped to 0–100. Ordinary hands alone fill stations. C is `100 × ready / ordinary aboard` (zero aboard gives zero). Ready excludes sick and wounded. Use the foundation minimum and total guns as the staffing targets for sails and guns respectively. Start by filling sails to minimum, then guns, then put surplus on deck as boarders.  A 12-hand sloop starts 8/4/0/0. With 14 it can work both batteries at full pace. A brig needs 28 for that pace. If ready ≤ minimum, suggest shifting two to guns before resuming. AI reserves two when fighting with at least three ready.

| Station | Order and cost |
| --- | --- |
| Sails | Controls a. Moving four sloop hands to the deck halves drive with eight on sail before the order. |
| [Press sail](evidence/duel-sail.md#press-sail-after-a-hit) | **C** sets full sail and sends all hands to the sails. The speed gain depends on the hull and course. Both batteries stop firing and loading. Press **C** again to bring the gunners back. |
| Guns | Both batteries work independently at `g = min(1,gun hands/total guns)`. No gun hands means no firing or loading. Two hands always stay at the guns while two are fit, or a few hits of grape would silence a ship. |
| Repairs | Pick hull or sails. Each second accrue `min(1,repair hands/4)` work. At 12 work spend one kit for +10 H or +15 S up to 100. Never revive a sinking ship. The crew go back to their last duty when the kits or the damage run out. Leaving a repair, or switching target, loses the work done. Guns need port. |
| Boarding | Defend at full weight and supply attackers. Other hands defend at reduced weight. |

**The captain sets a duty and the hands find their places.** *Sails first* is the start. *Guns first* fills the guns before the sails, which only matters once hands are short. *Mend* puts up to four on repairs and the rest to the sails, then the guns. A pair stays at both sails and guns while there are enough. After a loss the hands spread out again by themselves. (The first design moved a chosen number from one station to another. That took three choices for one intention and had to be done again after every casualty, which is the hand shuffling NC-4's stop rule warns about.)

Move a group in 3 s. Remove it immediately, credit on arrival. One transfer at a time. A casualty takes one from the largest group, at work or in transit, ties in table order. Keep officers by person ID. They can improve output, never fill a headcount. Apply precomputed modifiers once after combining fittings, shared experience and duty conflicts in 03/04. Defaults are neutral. Cap speed, load and boarding factors separately at .85–1.15 and accuracy adjustment at ±.05.

### Commit a side

Port and starboard each hold one load and a next-shot order. After firing, accumulate `dt × g × load factor` seconds of work on that side. Round needs 12 on a sloop, 20 on a brig or merchantman and 24 on a frigate. Chain takes a sixth longer and grape a sixth less. (First set at 14 for every hull. A loaded side was then always at hand, so holding one back earned nothing and a brig could answer every crossing.) Changing the selected load discards progress on that side, including a ready charge, after a visible warning. Selecting the same load does nothing. A separate **Next** control changes only the following reload. No ammunition shopping in this slice.

Use `f=(sin θ,−cos θ)`, starboard normal `b=(cos θ,sin θ)`. At release let u point from shooter to target, normalised. Starboard may fire if `dot(b,u) ≥ cos 25°`, port if `≤ −cos 25°`. Require clear sight, loaded guns, crew, range and no grapple. Read the present centre for arc and range. No movement token. The opposing captain can see which side fired and when.

| Shot | Max L | Hit chance | H / S / G / crew points per hit |
| --- | ---: | --- | --- |
| Round | 6 | .80 at ≤1.5, .50 at 3, .36 at 4, .08 at 6 | 5 / .5 / 2 / 1 |
| Chain | 4 | .72 at ≤2, .40 at 4 | 0 / 9 / 0 / 0 |
| Grape | 2 | .85 | 0 / 0 / 0 / 4 |

Interpolate between ranges. Grape first took 7 crew points. A sloop that hung off an able brig's quarter and fired nothing else then won 70–82% of fights without a thought for the wind. Round first held .56 at 4 L, which paid a captain to shoot from far off and never close. Each side fires `ceil(total guns × G/200)` pieces. At G=0 neither works. Use the following procedure for both captains.

1. Lock origin, count, shot, side and target water. Flight is `ceil((.5 + .3 × range)/.25)` steps. Aim at current centre plus current velocity × flight seconds. Crew provide lead. Draw the predicted splash before commitment. If that ray crosses land, warn and block release.
2. Start with table chance plus accuracy. Subtract .15 if shooter turned more than 8° total over the last second. A target below .04 L/s throughout that second is **sitting**. Add .18 against it. Clamp to [.05,.95]. Seed missing history with entry motion. Roll independently per piece at launch. Hide results until impact.
3. At impact miss entirely if target centre is over .55 L from the mark or the ray to its centre now crosses land. Otherwise use the locked rolls. Rake only with round at launch range ≤3 L. Let v be the unit vector from **impact target centre back to launch origin**. If `dot(target forward at impact,v) ≤ −cos 18°`, stern rake ×2.5. If ≥cos 18°, bow rake ×1.35. Otherwise ×1. A turn can save your stern. A broadside crossing behind a target is insufficient by itself.
4. Multiply the row by hits × rake × (1.25 if sitting, else 1) / target K. Sum simultaneous volleys. Accumulate fractional crew points. Each `100/aboard` points wounds one ready hand. Carry the remainder. Stop at zero ready. No casualties from chain. For each 10 crew points a ship loses, carrying the remainder, roll once per officer aboard: a 3% chance to lose 40 health. Use the fight's own random stream in person ID order, and record each hit in `officerWounds` and as a Moment. Built in NC-3. No ordinary deaths in the duel slice. Leave recovery to 04.
5. Start R at `60 + .3 × morale`. Subtract `.65 × H lost + .25 × G lost + .5 × crew points inflicted` using actual losses before repairs can offset them. Cap crew points by remaining effective crew including fractions. Also lose 8 on first crossing down to 30 H, 6 at 25 S, and 8 per damaging stern rake. (The rake was ×1.8 and 5. A good crossing then did less than two ordinary broadsides, and crossing her stern won 0–27% of fights.) Repairs restore no nerve. Flag each threshold once. A dismasted ship can still shred boarders.

### Take the deck or let them go

*Board* is a duty like the others. It leaves the sails their minimum, sends everyone else to the rail and leaves the guns unmanned. A party needs at least two on deck and a fit First mate or captain (health >30, no blocking fear). Require range ≤1.35 L, target within 45° of either beam, headings within 30° of parallel in either direction, relative velocity ≤.15 L/s and clear water between. (First set at 1.15 L, 35° and .12 L/s with a separate Board order. A script that laid itself alongside almost never got the hooks on.) Hold all gates for 2 s. Show the failing gate. The defender can turn, fire or gather hands. Breaking contact cancels the attempt. The hooks fly by themselves once the gates have held. If both order it, the earlier attempt leads, then lower ship ID.

On contact lock hulls, stop guns, movement, repairs and new transfers. Helm, sail and next-shot orders wait until the ships part. Resolve fire already airborne before the first exchange. Let pending transfers finish. Preview attack and defence before committing.

**Lead the fight.** Once the last shot lands, offer control to a fit leader on attack or defence. Send the attackers at the rail and the defenders at the rail plus 35% of the remaining fit hands, rounded up together. Pause the duel. Beat the captain or finish the five-second haul to capture. Defenders can also hold out for 60 seconds. A repulse or withdrawal resumes the same duel with a 12 s cooldown and costs the attacker 10 resolve. Each fallen hand costs 6 resolve. Charge the leader 30 health once per attempt. Record the result and wounds as a single naval order. Settlement, prizes and the two days owed use NC-7.

**Let the crew fight.** Compare deck strength every 4 s. This also runs when nobody is fit to lead the defence.

- Attack = boarders × `(.5 + R/100)` × boarding factor.
- Defence = (boarders + .35 × other ready hands) × the same expression using defender values.
- Each side wounds `min(3,ceil(its strength/8))` opposing hands, taking boarders first. Zero strength inflicts none. Apply simultaneously. Each side with boarders commits its eligible leader if available. Charge each committed leader 30 health once per grapple at first exchange. Use existing urgent-care rules after battle.
- Lose 6 resolve per actual wound plus 12 for losing the comparison. Attack at least 1.25 times defence with surviving boarders takes the ship on that exchange. A smaller strict advantage must win twice running. Otherwise reset that streak. Check sinking and strikes first. If no attackers remain, leader became ineligible before first exchange, or three exchanges end without capture, separate with a 12 s grapple cooldown. The attacker can cut free between exchanges for 10 R. No wound refund.

In a challenge disable boarding for both sides. Voluntary strikes precede new fire on the same step. At zero H sink. Otherwise zero ready or zero R forces a strike. Either captain may strike earlier. Cease new attacks at once, including shore fire. Let committed shots land against coasting ships before settling. Sinking supersedes striking. A sole active survivor can take a prize after capture or strike. Mutual loss gives no prize. Escape gives none. Never let an airborne shot count as a deliberate breach of surrender.

Once per duel, after terminal checks, pause at R ≤20 or H ≤15 on the player's ship if fighting continues. Show 02's LastStand. Strike concedes, Fight On resumes without a bonus. Hide Boats until abandonment is agreed in the foundation and 05 supports the loss. If one step's impacts would take R from above 20 straight to 0 while the ship still floats with hands ready, hold it at 1 and show the same choice. Either captain gets that hold once per duel, and never after the warning at 20. The next loss forces the strike. Sinking or having no hands ready still ends the fight at once.

There is no withdraw order. Sailing away is the order. Either ship breaks contact at ≥7.5 L for 6 continuous seconds (first set at 9 L, which left a won chase running two minutes with nothing to decide), or behind land for 10 s with range ≥4 L. Reset each timer separately. A hit resets both. Block escape during grapple or while fire is pending. Both ships escape. Elapsed time never ends combat or bars new shots or hooks. If both rigs are down and both hulls have stopped, check for any shot still airborne, possible sail repair, gun arc within round range or viable boarding angle with enough crew and a leader. With none of those left, report a stalemate. Both ships remain afloat.

### Orders at the helm

Reuse the map and action bar. All actions also have labelled buttons, Tab/Shift+Tab focus and Enter. P or Pause freezes both simulation and effects. The fight runs at twice the rules' own time, so a turn or reload takes half as long to sit through as this document's seconds say. F drops to the rules' time. (It first ran at rules time, which the owner found slow and unresponsive.) Queue one heading, trim, transfer, repair target, load per side and one tactical action. Last edit per slot wins. Escape cancels the selected order. Preview the combined consequence. Resume explicitly. Apply in that order on the next step. Recheck legality. A blocked shot explains why and expires. Never bank a trigger until a target crosses the arc.

| Keys | Pointer | Effect |
| --- | --- | --- |
| A/D, Left/Right | Tap port/starboard helm or click water | A tap adjusts the desired heading by 22.5°. Holding keeps the order 22.5° ahead of the ship, so she turns that way until release and then steadies. The order never leads by more than 170°, or she would take the shorter way back. Click sets bearing. |
| W/S, 1/2/3 | Sail icons | Increase/decrease, full/half/furl |
| Space | Port/starboard strip | Fire the side that bears once. With one enemy only one side can, so one key does it. If neither bears, say why. Space also resumes from a pause. It never answers the Strike question. Ignore key repeat. Clicking an enemy only inspects. |
| 4/5/6 | Round, Chain, Grape | Choose what both sides load after they next fire, for free. Press the same key again to swap it in now, which starts the load over. Choosing another shot before the swap begins calls it off. The guns' panels show what is loaded and what comes next. (This replaces an L menu. A menu took the eyes off the water.) |
| 7/8/9 | Sailing, Gunnery, Repairs | Set what the crew see to first, and say what it slows. Repairs takes the hull at 50 or less, otherwise whichever is worse. A second press turns to the other, if it's at 90 or less. |
| B / X | Board / Cut free | B sends the party to the rail and says how the odds stand. The advice line then names the one thing still in the way. B again sends them back to the guns. X cuts free of a grapple you started. |
| Y | Strike | Pause and confirm surrender with consequences. |
| F1 | Help | Pause on wind, firing geometry and current blocked order. |

### Captains who sail against you

Start with one trader and one aggressive brig. Use the same movement, observations, shot tests and transfer delays as the player. No extra damage for rank. Skill 1–5 chooses again every 4/3.5/3/2.5/2 seconds. Between decisions hold course. Each step issue a fresh fire order if a loaded side bears within preferred range. Fleeing ships fire at any legal range. The player can bait that release.

A green captain (skill 1) looks six seconds ahead and wants only to bring guns to bear. He is ten seconds slow to see a fight coming. Skill 2 and up look eight seconds ahead and use every term below. Nobody but a ship that runs fires beyond 3.5 L. The water drawn red reaches as far as she'll shoot. Beyond 4.3 L captains steer to close. One who has lost her way near the wind bears off to regain it, but an able captain luffs on purpose to make a ship astern overshoot.

Predict ahead for holding course, ±30°, ±60°, ±90°, both 60° close-hauled legs, direct pursuit and both beam headings. Try full and half. Assume the other ship holds observed velocity. Reject collisions with land if any safe option exists. Score the average along the way in points.

```
+8 loaded side can fire     +5 round rake available     +2 weather gauge
−5 in enemy loaded arc      −12 exposed to rake or enemy within 4 L and 45° of astern (−1.8 to 90°)
−.1 per degree closer to the wind than 60°              −4 damaging shoal
−3 hostile fort             −abs(range − preferred)     −1 reversing turn
```

Estimate enemy loads from visible salvos and nominal reloads. Assume ready when unsure. Flee replaces range preference with +4 per L gained and adds 4 for breaking sight. Chasing outside range doubles the range penalty. Choose highest score, ties by smallest turn then port. If hidden, pursue the last sighting for one decision then seek open water. Each decision has 25/20/15/10/5% seeded chance to choose second best and hold one extra interval. Show the error in the wake. A skilled captain can still chase a tempting stern into irons.

| Calling | Preferred L | Change the decision |
| --- | ---: | --- |
| Trader | 4 | Flee from first shot or demand. Add 3 for friendly fort cover. Chain pursuer then run. Offer strike at R ≤30 if still in range. NC-3's practice trader runs, fires round at any range and strikes at R ≤30. She never loads chain. That waits for NC-8. |
| Pirate | 1.5 | Chain fast prey, load grape on fresh side, send surplus and half gun crew to board when ahead in projected deck strength. Flee below 35 H. |
| Hunter | 3 | Aim pursuit two lengths ahead. Chain until S ≤50 then round. Cut off lee exit. Board only at predicted capture ratio. |
| Renown seeker | 2.5 | Double rake reward, hold round for a crossing up to 4 s. Salute a strike. Never board in an agreed duel. |
| Privateer | 2 | Prefer prize intact. Chain, then grape below 50 S. Board at advantage. Break off inside hostile fort range. |
| Smuggler | 4 | Flee. Double sight-break reward. Take safe shallows at half sail. Fire chain astern only after turning a side to bear. |
| Navy | 3.5 | Hold range with round, seek friendly fort, turn fresh side after firing. Defend deck when approached inside 2 L. |

When seeking capture, add a parallel heading alongside the target, prefer .9 L, add 8 for a legal grapple and order Board as soon as eligible. Estimate defence from visible ready hands, assuming half are on deck. If outmatched in a grapple, cut after losing an exchange.

Default to round. Set Next according to intent. Replace a live load only outside its range with time to finish. Maintain sail minimum while chasing. If H <40 and a kit remains, mend the hull until it's back above 40, unless grappling. A fleeing ship mends her sails below 25 S. Even a green captain tries to rig a jury sail at zero S if a kit remains. When both rigs are down, open fire at full range. All callings flee below 20 R and strike at ≤10 R in gun range with no positive separation over the past six seconds. Regard and law shape the approach and aftermath in 06. They cannot bend a cannonball.

### A pass you can recognise

Wind blows east. The brig runs east. You are 2 L west of her, sailing north. Your starboard guns point east. She has no stern guns. At her full running speed of .23 L/s, the lead mark is .2875 L ahead of her for a 1.25 s flight. You press Space. She holds course. Two of three round hit straight up her stern. She loses `2 × 2.5 / 1.5 × 5 = 16.7` hull, 1.7 sails, 6.7 guns and 3.3 crew points. Resolve falls 22.2 including shock. A beam hit with the same rolls would cost 6.67 hull and 5.67 resolve.

With round next, your four gunners need 18 seconds to reload. Port is still loaded. Turning east then south brings the other side round, but costs speed and gives her room to run. Turning west enters irons. If you had loaded chain to port, you could trade the next rake for time to catch her. The damaged brig still has six guns on her near side. Watch which way she turns.

## 4. Sketches

```text
PAUSED     Wind blows E →     You hold the gauge        2.0 L opening
                                    /  limit +25°
                      ↑ YOU       /
                 port │ stbd ===> [ stern   BRIG > ] · lead
                      :           \       ↑          ↓
                  wake             \   her beams miss you
                                      (schematic, not to scale)
PORT     Round 3 ready   | STARBOARD     Round 3 ready · STERN RAKE
Load   Next              | Load   Next   Turning now may spoil aim
H100 S100 G100 C100 R84  | Sails 8   Guns 4   Repairs 0   Deck 0
[Orders C] [Board B] [Withdraw T] [Strike Y]       [Resume Space]

AFTER THE TURN                       HIDDEN BEHIND THE POINT
Port · Grape ready                   Last seen ↗   4 s ago
Starboard · Round 17s                ###### rock #####
Board blocked · closing .19 > .12    YOU ↑      ....?   break sight 4/10
[Half sail 2] [Move hands C]         shoal //// half safe for this brig

THE FLAG COMES DOWN                  Result replaces orders
Brig struck · stern rake broke her resolve       1 shot still aloft
                 ↓ after impact
2 hands wounded · 1 kit used · 5 cloth available · 16 ticks
[Take cargo] [Share] [Release]        Show witness and cost before choice
```

Keep active side, incoming water and escape progress beside the ships. Use different line patterns for arcs, danger and projected wake. At narrow widths collapse station counts into C. Preserve the reason a button is blocked. Muted, reduced-motion play must show every deadline and result.

## 5. How it connects

Only two values cross the voyage boundary. These are field lists, independent of Go layout. IDs are stable opaque strings, optional values use `?`, sequences use `[]`. Counts, ticks, steps, seed and versions are integers, angles, positions and track values are real. A side is A or B. A is the player in a live voyage. A battery is port or starboard. Supply both sides symmetrically.

```text
BattleSetup {
  version, rulesID, encounterID, seed, voyageTick, playerSide?,
  reason, initiator, authorityID?, contractID?, bountyID?, demandID?,
  ships[2]: Ship, wind:{downwindDeg,strength},
  map:{originTile,width,height,cells[],occupiedTiles[]},
  fort?:{portID,muzzleL,protects?}, observers[]:Observer
}
Ship {
  shipID, captainID, flagID, calling, skill, regardForOther,
  marks[], giftIDs[], renownTier, firstMateID?,
  hullClass, fittingIDs[], positionL, headingDeg, trim, makingWay,
  H,S,G,C, ordinaryAboard, ready, wounded, sick, sharedXP, morale,
  officers[]:{personID,roles[],level,skillIDs[],health,afraidToBoard},
  modifiers:{speed,load,accuracy,boarding}, kits,
  shipmentID?, cargo[]:{goodID,quantity}, freeHold
}
Observer {id,kind,flagID,positionL,identificationTiles}
BattleResult {
  version, rulesID, encounterID, seed, reason, initiator, authorityID?,
  contractID?, bountyID?, demandID?, startTick, elapsedSteps, costTicks,
  endCause, victor?, captorID?, captorCalling?, gunsFired,
  ships[2]: After, prize?: Prize,
  moments[]: Moment, highlightIndices[],
  witnesses[]:{momentIndex,id,kind,flagID,canReportWhen}
}
After {
  shipID, captainID, hullClass, outcome, captainAlive,
  captainWound, commandChoice?, lastStandChoice?,
  positionL, headingDeg, trim,
  H,S,G,C,R, ready, newWounded, dead, kitsUsed,
  officerWounds[]:{personID,healthLost,urgent},
  service[]:{personID,role,action,count}
}
Prize {
  fromShipID, toShipID, shipmentID?, hullClass, conditionHSG,
  available[]:{goodID,quantity}, captainID, survivingHands, boardingCapture
}
Moment {
  step, kind, actorID, targetID?, positionL, battery?, shot?, rangeL?, value?,
  hits?, geometry?, deltaHSGCR?, wounded?, personID?, cause?
}
```

- **02 Battle drama.** Read reason (refusal, raid, hunt, inspection, commission, challenge or defence), flags, positions and wind. Consume Moment in step order as events occur. Kinds include entry, force, gauge change, warning, release of fire, miss, impact, grounding, threshold, grapple, exchange, wound, strike, capture, sinking, escape and settlement. Within the battle view derive 02's read-only cues from Moment, including reload completion, side silent at zero G, mast loss at 25 S, half resolve, rake, officer hit and LastStand. Supply current range, visible loads and projected tracks. Keep decisive events and identify the two biggest by absolute resolve change, earliest first on ties. Effects never advance time or reveal hidden rolls.
- **03 Economy and ships.** Supply hull class, fittings, modifiers, stores, shipment and actual cargo. Return absolute remaining condition and kits spent. Convert today's `damage` to `100−H` once. Persist enemy losses independently of load size. Prize is an entitlement. Until 03 supplies richer terms use half total rounded down capped by free hold, largest stacks first then goods order. Offer claim, share or release in the paused result using existing hail logic. No free gold or hull resale. Challenges and sinkings pay no cargo.
- **04 Crew.** Supply counts, C as a consistency check, morale, shared XP, captain among officers, eligible leaders and duty effects. Return wounds by ID, service counts for actual work and aggregate casualties. Award XP and start treatment once outside combat. Crew loss already appears in ready. Never subtract it twice.
- **05 Career.** Outcomes per ship are afloat, captured, struck, sunk or escaped. End cause distinguishes withdrawal, lost sight, separation, stalemate, boarding, surrender, destruction or mutual loss. Set victor and captor only for decisive outcomes. 05 may reward an escape separately. Pass through marks, gifts and renown tier. Use 05's staged first pirate and one-time robbery terms in settlement. Use actual opposing hull, result and moments for renown. Loss, rescue, captivity and proposed P2's year belong here.
- **06 World and people.** Keep legal authority and encounter records in the voyage. Copy their IDs into setup. Supply regard, skill, observers and fort allegiance. Return surviving participants plus observers identifying the deed over clear water within their identification radius (base six tiles, Chebyshev). Report timing is immediate for forts, next berth for free witnesses, landing for prisoners. No reports from a sunk ship. Settle later mercy and claims as separate deeds under the same encounter. Apply 06's chase cooldown. Offscreen contests stay abstract.
- **07 Technical plan.** Supply a versioned rules snapshot, separate seeded shot and decision streams and a deterministic local map. Cells are row-major water, shallow or land in global tile coordinates. Include all reachable water and sight margins, or the whole terrain array. A voyage save holds only the setup, seed and settlement status. Quitting restarts the fight. Tests that need a copy mid-fight clone it in memory. Validate both IDs and bounds. Reload paused. Preserve incompatible old saves with an explanation.

**Grave wounds with 05.** Classify a captain's boarding injury as light above 30 remaining health, grave otherwise, and none without injury. In a continuing fight pause at the first grave wound. Offer a fit mate, Strike or Stay with the lethal warning from 05. Relieving the captain ends their exposure. If they stay, the next damaging stern rake gives a second grave wound. Record death and hand command to a fit mate or force a strike. Resolve succession in 05. Disable this later rule until succession exists.

**Clock and return.** Branch in `advanceTravel` before `processTick`. Freeze the entire voyage, including trade, wind RNG, patrols, hunger and deadlines. At resolution choose prize disposition, apply result once by encounter ID, then charge **16 voyage ticks** (two days under 05's proposed P1 calendar), even after immediate strike. Show a crossed payday before entry. Run normal calendar, wind, markets, upkeep, treatment and other traffic for those ticks with duelists reserved, no movement or fresh contacts for them. Queue interruptions and show them on return at 1× paused. Never run the loss year twice.

Map final centres back to nearest distinct unoccupied water cells reachable from their starts, ties by row then column, A first. Reserve both start cells as fallbacks. Restore heading, clear stale movement credit and rebase routes. Use shipment ID to guard settlement before an NPC can unload. Until loss recovery exists reuse the loss panel with the real cause.

**Why two.** Pursuit, visibility, range, AI scoring, grapple, fort allegiance, witness attribution and prize rights assume one opponent. IDs on shots alone cannot solve target switching, friendly fire, several simultaneous surrenders or a third captain joining a grapple. Keep other sails as observers.

## 6. Build slices

Each row is one or two PRs. Keep the previous voyage playable until NC-7. Start with B as a labelled practice fight using explicit water, headings and ship fixtures. End with replay or return to title. Run `make` and `make test` (headless Linux uses `xvfb-run make test`). Record actual keyboard and mouse play separately. Add the scripted cases as Go tests.

| ID and dependency | Playable goal, scope and likely files | Scripted acceptance | Human observation and stop rule |
| --- | --- | --- | --- |
| NC-1 · none | Escape a pursuing brig by tacking. B, fixed wind, shared movement, simple chase, pause, restart. `battle.go`, `steering.go`, `travel.go`, `battle_ui.go` | Polar endpoints, mirrored turns, escape reset, no voyage ticks while paused or moving | Point out the gaining leg from wakes alone. Stop if a stopped ship can spin to match a moving sloop. |
| NC-2 · 1 | Win the first crossing. Round only, two loads, arcs, rake, H/R, same rules for a brig seeking a beam. `battle.go`, `battle_ui.go`, `internal/world/exchange.go` | ±25° and ±18° boundaries, opposite side ready, simultaneous sinks, lead miss, strike under fire | Player saves a side for the stern. Stop here if fewer than three of five choose a replay after two revisions. |
| NC-3 · 2 | Disable a runner. S/G/C, chain, grape, load orders, fleeing trader. `battle.go`, `battle_test.go`, `battle_ui.go` | Chain cannot finish a healthy ship. Grape at 2.01 fails. Gun damage reduces count. Fractional wounds survive volleys. | Player explains a miss and changes the next load. Stop if one shot solves all openings. |
| NC-4 · 3 | Trade speed for a fresh side or a repair. Stations and kit work. `boarding.go`, `sea_repair.go`, `battle_ui.go` | Transfer under fire conserves hands. Zero staff stalls work. One kit consumed per completion. | One deliberate reassignment changes a pass. Stop if optimal play shuffles hands every shot. |
| NC-5 · 4 | Take a deck intact. Grapple, counterplay, cut, strike and leader risk. `boarding.go`, `wounds.go`, `battle_test.go` | Match velocity gates, tie, repulse, last-second strike, one injury per leader | Defender spoils a grapple by turning. Stop if rushing straight in wins fresh equal fights reliably. |
| NC-6 · 2, repeat with 5 | Escape behind a real island. Copy terrain, sight, shallows and chart projections. `internal/world/exchange.go`, `hull.go`, `battle.go` | No corner tunnelling. Same shoal at both trims. Reset sight timer on emergence. | Pick the sloop's shortcut before touching bottom. Stop on hidden damage or leaked positions. |
| NC-7 · 5, 6 | Replace refusal shortcuts, save and settle one actual trader duel. First PR round-trips practice. Second wires voyage. `pursuit.go`, `voyage_save.go`, `main.go`, `demand.go`, `input.go`, `internal/npc/demand.go` | Quit mid-fight and get the same setup back. Reload a claim at tick 239. End at 255 with one midnight and at most one claim. | Explain who paid and what reached market. Stop on duplicate goods, lost ships or skipped deadlines. |
| NC-8 · 7, 06 contacts | Add calling policies, hostile entry and optional shore fire. `internal/npc/engagement.go`, `battle_fort.go`, `battle_ui.go` | Replay all seven intents, second-choice errors, blocked fort and full-hold defence | Identify trader versus hunter from their turns. Cut forts first if people cannot tell who fired. |

## 7. Risks and what would prove us wrong

**Narrow calculation made for this plan.** Two full 20-hand sloops, morale 80, no modifiers, stationary at 1.5 L. Round every 14 s on one side. Python `random.Random(seed)`, seeds 0–999, one draw <.95 per working gun, A then B from pre-impact state. Apply the table simultaneously with one-second flight until a strike or sink. Of 1,000 pairs, 510 ended afloat/struck, 43 afloat/sunk, 210 both struck, 126 struck/sunk, 111 both sunk. Median finish 57 s. Even the less damaged ship lost at least 68.75 H in every pair. This arithmetic omits movement, AI, orders and repairs. It tests the price of sitting still. It cannot establish balance or fun.

**Required next comparison.** Run seeds 0–59, then seeds nobody has tuned on (300–359 for NC-2, 600–659 for NC-3, 1200–1259 for NC-4, 1500–1559 for NC-5, 1800–1859 for NC-6 in open water and 1800–1839 among islands, 1800–1847 for NC-7's even sloops), mirrored tacks, same loads and morale. Start a sloop and brig 4 L apart on parallel beam reaches. Swap weather gauge. Compare crossing astern against beam trading, spinning, chain only, grape rush and withdrawal. Use a poor brig holding course until fired on, then a competent one protecting its stern. Log wins, escapes, median duration, unanswered rakes, hull, wounds, kits and net cargo. Include islands and adverse wind separately. Never score an escape as a captured prize.

**Run it in stages, as each part exists.**

| After | Compare |
| --- | --- |
| NC-2 | Round shot in open water only: crossing astern against beam trading, spinning and withdrawal, with raking on and off |
| NC-3 | Add chain only and mixed loads, then grape |
| NC-4 | Add kits and moving hands |
| NC-5 | Add the grape and boarding rush |
| NC-6 | Add islands, shoals and adverse wind |

The NC-2 row passed on 26 December 2026. A well-sailed sloop won 82% of fights against the poor brig and 58% against the able one, and none with raking off. [The duel evidence](evidence/naval-duel.md) has every row.

The NC-3 row passed the same day. Crossing her stern with round won 85% and 75%. Chain first won 16% and 2% against those two, but caught a runaway trader in 42% of fights against 29% for round alone. No trick won more than 23% against the able captain. Grape doesn't earn a place until boarding.

The NC-6 row passed the same day. Crossing her stern won 81% and 71% among islands, against 86% and 66% in open water. Getting behind land got the sloop clear of the able captain in 82% of fights, against 56% for simply running.

The NC-4 row passed too. Crossing won 87% and 79%, or 93% and 86% with the kits spent early. Moving hands for every shot did worse than mending in one go.

The NC-5 row passed. Rushing straight in to board won no fight against any captain. Crossing won 87% and 71%. Boarding suits a trader with few hands, who comes away nearly whole. The boarding pirate is the hardest rival, and crossing beats her in 42%.

Rerun the earlier rows each time. Gate 2 uses the NC-2 row alone.

Reject the tuning if a crossing sloop cannot beat the poor brig in at least half the open-water starts, if removing rake changes no decisions, or if the same policy wins most prizes at lowest cost in every layout. If traders always escape, test shorter opening range before slowing every hull. If fights drag, inspect time without a viable turn or shot before increasing damage. Ask five new players to predict the next dangerous side, explain a defeat and try a different approach. No fleet, individual gun aiming, shot inventory, fires, flooding or boarding minigame until that works.

## 8. Open questions for the owner

1. Should a defeated crew ever overrule the player? I recommend forced strike at zero resolve with a warning at 20. This gives both crews the same reason to fear a rake.
2. Should a captured hull be yours to sail immediately? **Settled by the owner on 26 December 2026.** Yes, with enough crew for both ships and an officer to command her. See [08](08-open-sea.md#os-1b--taking-a-ship).

## 9. Requested changes to the foundation

None. Keep the fixed cost, two-to-four-minute target and five tracks. 02 can read live cues inside combat without a third voyage value. Captured here means taken by boarding. Taking possession after a strike is a separate settlement decision. Leave the exact tick charge here until a voyage test measures its effect on trade.
