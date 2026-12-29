# Boarding on deck

29 December 2026 · Design recommendation and scripted checks against `35b1f4e` with the local boarding guidance changes. The [two-ship prototype](#two-ship-prototype) below follows the owner’s preference for a fight across both decks. The original proposal follows the checks.

## Voyage integration

29 December 2026. The owner tried the revised flag contest and requested voyage integration. These checks used scripted input in a desktop game window. A temporary input driver supplied held movement, strikes and timed blocks on deck. The voyage used the normal starter, helm, guns and merchant AI. Neither ship was repositioned.

- From the title press **B**, **O**. Order **B**, tap **D** once and start sailing with **Space**. After 36 naval steps (4½ seconds at normal speed) tap **D** twice. The [choice at the hooks](boarding-careerhook.webp) showed Jasper Plaqard, four boarders, seven defenders, a cracked plank and Crowther Of Saint Laction’s feint. The captain’s short label left the gold hat by the flag visible.
- The script led with **Enter** and pursued Crowther. [Five parries and 12 seconds later](boarding-deckresult.webp), Crowther fell. One friendly hand and six defenders were wounded. The voyage reported one wounded hand and 16% hull damage, then offered [four prize choices](boarding-prize.webp). Choosing **4** brought up [the two ships](boarding-brig.webp) with three hands aboard the captured brig, eight fit hands on the sloop and one wounded.
- From the same approach, **Space** handed command to the crew. The [first exchange](boarding-exchange.webp) wounded two of ours and one of theirs. After the ships parted the sloop reached the choice to fight on or surrender.
- [Integration tests](../../../internal/game/raid_test.go) also cover a First mate leading, withdrawing before and after commitment, being repelled, defence against a pirate, replay, reloading before and after capture, taking cargo and spending the two days once. The defence test places the ships alongside to isolate the handoff.

The encounter and step determine the crossings and deployment. The opposing name determines the signature attack. Able captains of merchant brigs guard both ladders, patrols regroup like privateers and pirates rush the crossing. The trapped smuggler remains a practice scenario. A reload during the fight goes back to the start of the naval battle.

## Two-ship prototype

Press **B**, **G**, then **Enter**. The [manual](../../MANUAL.md#boarding-practice) covers controls. Each start varies the captain, crew formation, ship alignment, plank positions and the crossing that gives way. Some planks carry powder. A captain at half health rallies nearby hands, who can take the next blow for them. **R** after a fight retries the same setup, including its first deployment and hazard. Try changing which crossing you take or when you call for help with **F**.

At the hooks in a duel, live headcounts, resolve, heading, hull scars and the attacking side carry over. Each defender at the rail counts once. The other fit hands contribute 35% of their number, rounded up as a group. The six standalone starts are examples. After grape is a weakened trader and does not predict the damage from one volley.

The choice to lead waits for airborne shot to land, before the first automatic exchange. The naval clock waits for the result. The replay records the outcome and wounds in one order. It does not replay individual sword strokes. Choosing Space keeps the existing automatic resolution.

### Two ways to take the ship

The owner found the flag too easy. In the first prototype a sprint without striking or blocking won 10 of 40 fresh trader fights. A player could avoid the captain's whole last stand.

In this revision the watch stays on the quarterdeck. An attacker must clear the gold circle and work the ropes for five seconds. You can haul yourself or send a hand with E. The halfway bell calls surviving defenders back. A defender in the ring stops the haul. If the defenders take sole control and have a free hand, progress reverses.

For the other route, the captain can retreat to friends at half health. Each named opponent has a signature attack. A lunge closes distance, a feint can turn before the gold cue and a heavy cut costs two guard dots on an early block. In close combat the captain commits to one final swing when down to four health. A parry and immediate counter can end it.

### Second game window checks

Scripted movement, strikes and blocks in the desktop game window on 29 December 2026, using the same temporary input overlay as the first pass.

- In the trader fight the script ordered a hand to the ropes near the quarterdeck. At [the bell](raid-bell.webp) the hand had lowered the red flag and Sal Cross was fighting five blue hands just outside the circle. At [74%](raid-ropes.webp) the plank had broken and Cross was moving towards the pole. All six friendly hands went down. The player [won by defeating Cross](raid-last-survivor.webp) after 31 seconds.
- After grape, the player [hauled the colours personally](raid-colours.webp). Nell Ward was still standing outside the circle at 13 seconds. One blue hand and four defenders were down.
- The [smuggler's trap](raid-trap.webp) lit on the upper ladder as a group of blue hands arrived. The fuse countdown and blast radius were visible during the flag alarm.
- The [privateer's two guards](raid-watch.webp) stayed at the wheel while the captain fought near the ladder. The [last blow](raid-final-blow.webp) showed its arc and the prompt to dodge or wait for gold while the plank countdown was still running.

### Balance checks

[The pace test](../../../internal/mutiny/raid_test.go) runs 40 layouts per start and seven tactics, skipping the crew order on defence, for 1,640 fights. The fresh trader sprint now wins 0 of 40. Rushing the flag while striking without blocking wins 19, of which seven end by flag capture. When the script times parries precisely and sends a hand near the flag, it takes the trader by flag 29 times and by captain 11 times. The same tactic takes the war brig by flag 18 times. Its median simulation time against the trader is 15.6 seconds, excluding hit stops and slow motion.

Precise scripted parries remain very strong. Human checks should focus on whether the final swing is readable, whether the player sees who has the ropes and whether they choose to switch goals after the bell.

### First game window checks, before the new flag rules

Scripted input in the desktop game window, 29 December 2026. A temporary play-driver overlay supplied held movement, strike and block inputs while the game window was unfocused. These are observations of the prototype. Enjoyment and human difficulty still need playtesting.

- In the [war brig fight](raid-powder.webp), the warning included the edges of both decks. One crew could clear the other plank while fighters crowded the burning one. Cutting free from the rail ended the attempt. Retrying restored the same arrangement.
- In [defence](raid-defence.webp), the pirate captain fell after 12 seconds. The player had parried seven times and lost three hands. The blue flag stayed up.
- In [the weakened trader fight](raid-flag.webp), the captain was still up when the flag came down in seven seconds. The crew lost no hands.
- In a duel, select the runaway trader and the start with her astern. Order B, tap A three times, start sailing and turn back north on step 68. The [choice at the hooks](raid-hooks.webp) showed six against seven. The script [crossed with the party](raid-crossing.webp) and [returned the result to sea](raid-result.webp).

## Original recommendation

**Prototype a short fight for the enemy flag.** Give the player the mutiny controls, a handful of shipmates and two ways up to the quarterdeck. Aim for 15–25 seconds of play in a close contest. Keep the current automatic fight for captains who prefer to give the order and watch their crew carry it out.

## Original comparison with automatic boarding

**Boarding** tests sailing first. B calls the gunners away. A sloop with 12 fit hands keeps eight at the sails, leaving four to cross. The ships must stay alongside, roughly parallel and moving together for two battle seconds. Bow contact can push them apart. The owner described “bouncing off theirs” before being sunk. That happens before a deck fight can begin.

When the hooks catch, the ships stop. The game compares crew strength every four battle seconds, up to three times. At normal speed that's about two to six seconds of watching. The attacker can cut free with X for 10 resolve. A large lead can take the ship in one exchange. A narrow lead takes two consecutive wins with boarders still standing. Hands get wounded and resolve falls. A failed attempt can put the ships back at sea.

**Mutiny** is already an action game. Try **B, then M** at the title. You move, strike, block and counter. Loyal officers fight beside you. Mutineers can win by taking the wheel or dropping you. You win by bringing down the ringleader. The weapons chest, undecided hands, rescue and final rush to the wheel tell a story about a divided crew.

## What I'd put in the player's hands

1. **Pick the moment.** While B is active, show who leads and how many hands can cross. “Six ready. Their near guns just fired.” Keep the gold approach area and visible hold timer. Watch a first attempt to see whether the player turns alongside. If they still ram, show a parallel course beside the target before changing collision rules.
2. **Land on the side you approached.** Start on the defending ship, just inside the rail. Show the hooks behind you and the flag beside the wheel. Carry over the boarding party and the opposing crew's actual condition. Give a moment to release the sailing keys before the first attack.
3. **Make a gap.** Your hands pin two defenders at the near ladder. You can rush the far ladder alone or help your mates break through. With the mutiny controls, move with WASD or arrows, tap K or Shift when a blow turns gold, then counter with J or Space. A good counter knocks the guard back far enough for a shipmate to follow.
4. **Take the flag.** Hold the quarterdeck with at least one surviving boarder for two uncontested seconds. The flag visibly slides down. Beating the defending captain shakes resolve and can force surrender. A lone sprint past a fresh crew should rarely succeed.
5. **On defence, reverse the same fight.** Block the ladder, interrupt the flag capture or clear the attackers from the rail. Repelling a boarding resumes the duel. An attacker who cuts free or is driven off keeps their wounds and may still lose through surrender. Taking the flag wins the ship under the ordinary prize rules.

The choice I'd watch is whether you go back for a shipmate when the way to the flag looks clear. If a player can always sprint to the flag or always beat the captain alone, the crew has too little to do.

## What one volley changed

I used the existing battle rules to isolate the boarding outcome. A 14-hand practice sloop sent six boarders, strength 8.04. Both ships started one length apart, sailing north at full sail with 80 morale. The opponent held course and did not return fire. Each shot row assumes three hits from the side, with no rake or stationary bonus.

| Before B against the 18-hand trader | Defence at the hooks | Result | Prize hull |
| --- | ---: | --- | ---: |
| No volley | 8.44 | Repelled | 100 |
| Chain | 8.44 | Repelled | 100 |
| Round | 7.91 | Captured | 90 |
| Grape | 7.74 | Captured | 100 |

Chain took the sails to 82. Its value is catching her, which this setup deliberately skips. Round hurt the ship enough to shake resolve. Grape wounded one hand and lowered resolve without holing the hull. **The same four attempts against a fresh 32-hand fighting brig all failed.** Even after grape, its defence was 15.34. These are examples with fixed hits, not win rates.

On deck, let the player see the consequence. A wounded defender leaves a gap or one fewer reserve. Low resolve makes the remaining defenders yield earlier. A seasoned party stays together under pressure. Show reserves separately if the deck is crowded. Never refill the opposition just to prolong a fight.

## Why keep it short

I ran the existing practised mutiny script against the three practice crews, 60 seeds each. Median simulation times were 17.5 seconds unpaid and alone, 21.3 unpaid with a friend, and 15.1 well treated with a friend. The script won all 180. These times exclude introductions, slow motion and the ending. They measure pacing for one script. They say nothing about how easy or enjoyable a human will find it.

One alternative is a longer battle across both ships with a choice of defeating the captain or taking the flag. It would give more room to manoeuvre, but adds a crossing after the player already earned one at sea. A captain-only duel would make grape and crew investment harder to feel. A few orders per exchange would be cheaper, but would miss the moment when you open a path with a well-timed block. Try one deck and one clear objective first.

## Smallest useful test

Keep this in practice while the [naval plan](../01-naval-combat.md#7-risks-and-what-would-prove-us-wrong) checks whether players can read the sea fight. Start at the hooks with a fresh trader, the same trader after grape, an overwhelming brig and an incoming pirate. Then try a complete approach from open water. Compare leading the party with letting the crew fight. No new career rewards for choosing direct control.

- Can the player explain why the first attempt failed and change their approach?
- Do they notice the missing defender after grape without a tutorial?
- Can good timing swing the close trader fight while a fresh brig still usually repels a rush?
- By the fifth encounter, do they voluntarily lead another party? If they always delegate, shorten the fight or keep automatic boarding.

## What can be reused

- [Mutiny controls and timing](../../../internal/game/brawl.go), [deck drawing](../../../internal/game/brawl_ui.go), [movement and ladders](../../../internal/mutiny/fight.go), [blows and blocks](../../../internal/mutiny/blows.go) and the [wheel contest](../../../internal/mutiny/step.go) provide a starting point. The existing rules assume a particular ringleader throughout. Extract only what the prototype needs. Leave the [scripted stages and returning enemies](../../../internal/mutiny/stages.go) in mutiny.
- [Boarding](../../../internal/battle/board.go) already knows who initiated, who is stronger and when ships separate. [The naval step and replay](../../../internal/battle/battle.go) must account for shot still in flight and record the deck decisions. Suspend automatic exchanges during direct control so nobody fights twice.
- [Voyage battle settlement](../../../internal/game/battle.go) already handles the leader's injury, crew losses and prizes. Use that path once. Mutiny settlement can dismiss a friendly officer, change morale or cost a ship and three months. None belongs in a failed raid.

For reproduction, the naval check used the [duel fixture](../../../internal/battle/battle_test.go) with seed 1, positions (−1, 0) and (0, 0), and 18 or 32 ready hands aboard the brig. A three-hit volley due on step one used the [shot test technique](../../../internal/battle/shot_test.go). Order BoardHer on step two and wait for Capture or CastOff. The timing check used [play and practised](../../../internal/mutiny/fight_test.go) with each [practice crew](../../../internal/game/brawl.go), seeds 1–60, taking the median of the final simulation clock.
