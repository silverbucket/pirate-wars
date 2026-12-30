# Who gets through the blockade?

**Round 3 is complete. Round 4 is in development.** Each designer votes independently. The target is at least 9/10 from every reviewer. These are scripted desktop captures. The scores reflect expert review, with human playtesting still due.

| Game design review | Round 1 | Round 2 | Round 3 |
| --- | --- | --- | --- |
| GPT-6.3 Astra · First play | 7/10 | 9/10 | 9/10 |
| Claude Opus 5.6 · Visual feedback | 5/10 | 8/10 | 8/10 |
| Claude Opus 5.6 · Tactics | 6/10 | 7/10 | 8/10 |

## Before the council

The original Port Indigo approach resolved in 2.25 seconds on the starting course. The player could miss the message at the top and finish without knowing who carried the powder or why the brig moved.

| Port Indigo | Santa Luz |
| --- | --- |
| ![Initial approach to Port Indigo](blockade/initial/runner.webp) | ![Initial inspection at Santa Luz](blockade/initial/search.webp) |
| ![Original delivery report](blockade/initial/landed.webp) | ![Original arrival report](blockade/initial/quay.webp) |

[View the original seizure screen](blockade/initial/taken.webp)

## Round 1 · Give the captain time to steer

The blue wheel identifies the player, the gold ship marks Cordelia and the red anchor marks the Dutch brig. Sailing slows to one-fifth speed as the action closes in. At the buoys the game waits for a helm order. The new panel keeps the result visible until the player resumes.

| Who is who? | Where are they? |
| --- | --- |
| ![Ships identified on the water](blockade/round-1/runner.webp) | ![Matching symbols and bearings on the chart](blockade/round-1/bearings.webp) |

| The brig turns toward the player | The brig leaves its station |
| --- | --- |
| ![The game waits for an order](blockade/round-1/turn.webp) | ![The channel opens while Cordelia still carries her cargo](blockade/round-1/gap.webp) |

| The player stays clear from the start | The player draws the brig south |
| --- | --- |
| ![The brig takes all 13 crates](blockade/round-1/taken.webp) | ![Port Indigo receives 13 crates](blockade/round-1/landed.webp) |

| An inspection at Santa Luz | Arrival with six crates |
| --- | --- |
| ![A timed inspection threatens the player's powder](blockade/round-1/search.webp) | ![The player reaches the quay with 99 percent hull](blockade/round-1/quay.webp) |

![The merchant records the player's standing after the sale](blockade/round-1/sale.webp)

### What the council found

- **First play.** The opening offers a prominent furl order without explaining what Cordelia stands to lose. At Santa Luz the straight route looks safe even though it ends within reach of the brig.
- **Visual feedback.** The turn button can change into surrender under the pointer. The reviewer also played beyond the first inspection and saw Cordelia deliver on several headings, with inconsistent credit for the player.
- **Tactics.** All 34 combinations of heading and sail in the reviewer’s sweep saved Cordelia. The inspection advice also predicted escape on five courses that lost the cargo.
- **Verification.** The build, full suite, keyboard captures and pointer tests passed. The straight-course pointer test ended at inspection. A replay through unloading confirmed that straight, left and right all delivered 13 crates while the player kept three. Furling at the turn saved 13 but cost three, with no report when Cordelia landed.

## Round 2 · The course decides whose cargo arrives

The brig turns back for the larger shipment when the player stays inside the buoys. Cordelia waits at the line while the player draws the brig out. The player can also strike sail and offer a smaller prize. The same buttons stay under the pointer while steering. The solid red arrow points at the brig’s target. The buoys still form a dashed boundary.

| Order at the turn | Your three crates | Port Indigo receives |
| --- | --- | --- |
| Hold course | Kept | Nothing |
| Turn past the southern buoys at full sail | Kept | 13 crates |
| Furl and let the brig take your cargo | Seized | 13 crates |

| Before crossing | The brig takes the bait |
| --- | --- |
| ![Both cargoes are at risk](blockade/round-2/runner.webp) | ![The chase switches to you](blockade/round-2/turn.webp) |

| A turn in preview | Staying on the original course |
| --- | --- |
| ![The green ring marks the projected crossing](blockade/round-2/preview.webp) | ![The brig intercepts Cordelia if you do not leave the perimeter](blockade/round-2/straight.webp) |

| Cordelia waits at the line | The gap opens |
| --- | --- |
| ![The brig follows the sloop south](blockade/round-2/pursuit.webp) | ![Cordelia sets off while the brig stays outside](blockade/round-2/gap.webp) |

| Offer your own three crates | The cost of the diversion |
| --- | --- |
| ![Furling at the turn offers the cargo](blockade/round-2/offer.webp) | ![The report connects three lost crates to thirteen delivered](blockade/round-2/sacrifice.webp) |

![Drawing the brig out at full sail saves both shipments](blockade/round-2/landed.webp)

### Santa Luz

The brig’s red square shows where it can search. The blue course now uses the ship’s current speed, remaining headway, rudder and search time. The green ring marks the first reachable tile outside the search. Traffic and changing wind can still affect the route.

| The first warning | The brig comes alongside |
| --- | --- |
| ![A pause before contact](blockade/round-2/warning.webp) | ![The straight course ends within reach](blockade/round-2/search.webp) |

| An escape across the shoals | The search runs out |
| --- | --- |
| ![The turn clears the red square](blockade/round-2/escape.webp) | ![Staying within reach costs six crates](blockade/round-2/expired.webp) |

| Full sail through the shoals | Half sail through the shoals |
| --- | --- |
| ![Full sail costs one point of hull](blockade/round-2/quay.webp) | ![Half sail takes one more tick and saves the hull](blockade/round-2/safe.webp) |

![The merchant confirms the sale and the standing award](blockade/round-2/sale.webp)

**Replay evidence.** An exploratory sweep compared 17 headings under full and half sail in each trial. At Santa Luz the projection matched 17 escapes and 17 seizures. At Port Indigo 21 runs delivered and 13 lost the shipment. One half-sail route crossed too late, so half sail now carries a warning. A separate test follows the pointer orders through to physical unloading or seizure, including a double click on Left. The green gap lasted five seconds in the full-sail replay, up from 1.25 seconds.

[Play both trials and reproduce the captures](wp-8-patrol.md)

### Round 2 votes

- **First play, 9/10.** The delivery routes and the search preview now communicate the stakes. Furling under way during a search could still commit a surrender before the promised pause.
- **Visual feedback, 8/10.** Resume and Dock could replace a steering target as the outcome arrived. The brig’s reversal lasted only 1.25 seconds, and holding back and holding course gave the same explanation.
- **Tactics, 7/10.** The brig could catch the player outside the buoys without consequence. Turning left saved both shipments without a second order or a cost.

## Round 3 · The brig can catch you

At Port Indigo the first pause still gives you as much time as you need. The next decision depends on where you sail. One tap to port draws the brig away but lets it catch you. A wider turn, timed at the same pause, can keep you out of reach.

| Your order | Your cargo | Your sails | Port Indigo receives |
| --- | --- | --- | --- |
| Hold back or stay inside the buoys | 3 crates | 100% | Nothing |
| Offer your cargo at the turn | Empty | 100% | 13 crates |
| Turn to 253° and cut loose | 3 crates | 90% | 13 crates |
| Turn to 253° and yield when caught | Empty | 100% | 13 crates |
| Turn to 231° at full sail | 3 crates | 100% | 13 crates |

### Watch the brig change targets

| The game opens paused | The brig picks you as its target |
| --- | --- |
| ![Cordelia carries thirteen crates and you carry three](wp-8-runner.webp) | ![The brig changes course and waits for orders](wp-8-turn.webp) |

The red arrow follows the target. When the brig turns back, the action slows to one-tenth speed for 2.5 seconds. The loss report stays until you resume. The panel stays on the left and a late steering click cannot dismiss it.

| You stayed inside | The brig takes Cordelia’s cargo |
| --- | --- |
| ![The brig switches to Cordelia](wp-8-reversal.webp) | ![The report explains the turn back](wp-8-straight.webp) |

| You held back from the start | You offered a smaller prize at the turn |
| --- | --- |
| ![The brig stayed at its post](wp-8-taken.webp) | ![The brig took three and Cordelia landed thirteen](wp-8-sacrifice.webp) |

### Run the blockade

| Your projected course | Cordelia starts for the quay |
| --- | --- |
| ![The helm warns you about the hooks](wp-8-preview.webp) | ![The green line shows a gap with all the cargo still aboard](wp-8-gap.webp) |

| The brig hooks your rigging | You can still change your mind |
| --- | --- |
| ![The brig is one tile away and Resume waits for an order](wp-8-hooks.webp) | ![The preview tells you what cutting loose costs](wp-8-cut.webp) |

| Cut loose and keep the cargo | Hand over three crates and spare your sails |
| --- | --- |
| ![Port Indigo gains thirteen crates and your sails fall to ninety percent](wp-8-landed.webp) | ![Your hold is empty when Cordelia delivers](wp-8-spared.webp) |

**A clean escape.** The same turn at a wider angle kept the sloop beyond the brig’s reach when Cordelia reached the quay. The delivery still required the trader to unload.

![A heading of 231 degrees keeps the sloop clear](wp-8-clear.webp)

### Break off the search at Santa Luz

Furling during a running inspection now pauses before the next tick. You can raise sail again without resetting the search clock. The square moves with the brig until it stops to search you.

| Furl while under way | Turn to escape |
| --- | --- |
| ![The six crates are still aboard at confirmation](wp-8-confirm.webp) | ![The green ring marks the nearest escape on this heading](wp-8-escape.webp) |

| Fail to break contact | Reach the quay under half sail |
| --- | --- |
| ![The search ends in seizure](wp-8-expired.webp) | ![The sloop arrives with the hull intact and six crates aboard](wp-8-safe.webp) |

**Replay evidence.** The pointer replay held the turn for ten seconds and followed five choices to a verified seizure or change in market stock. It also tried a late steering click at the result, a double click on Left, a reload at the hooks and a change of orders after resuming. In a separate sweep of 17 heading offsets at two sail settings, 21 Port Indigo runs delivered and 13 lost the shipment. Six delivered without sacrificing cargo or sail condition. Nine reached the hooks. At Santa Luz the projection matched 17 escapes and 17 seizures. The sweep ended at the end of the search. The [play instructions](wp-8-patrol.md) include a separate route to the quay and sale.

### Round 3 votes

- **First play, 9/10.** The ships and outcomes are clear. A captain still has to discover by trial and error which courses avoid the hooks.
- **Visual feedback, 8/10.** The arrow disappears as the brig closes in. Crossing the buoys earns a green ring even when the brig can catch you. Cut loose looks selected before the captain has chosen an order.
- **Tactics, 8/10.** Both trials offer real decisions. At Port Indigo the 10 points of sail damage cost just 1g to repair on this ship. Yielding three crates rarely looks worthwhile. The helm needs to show interception risk.
