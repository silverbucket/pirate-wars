# Who gets through the blockade?

**[Crown Reef and Bitter Bay](#crown-reef-and-bitter-bay)** · See a merchantman draw fire in a headwind, then follow a different shipment into the Port Office.

**[Career settlement council](#career-settlement-council)** · Astra and Opus both scored [round 3](#settlement-round-3) 9/10. Follow the cargo through boarding, prize orders and the merchant’s statement.

**[Voyage escort council](#voyage-escort-council)** · Start on the voyage map, choose **Engage the brig** and fight off the actual coast of Port Indigo.

**[Taking the brig on defence](#taking-the-brig-on-defence)** · When their captain falls on your deck, you can take the brig or cast off.

**[Escort variation council](#escort-variation-council)** · Press **N** before sailing to compare three [approaches to Port Indigo](#variation-round-5).

**[After the crossing](#after-the-crossing)** · Cordelia can deliver while you’re still fighting. Break away, stay for the fight or board a brig carrying stolen cargo.

**[Did the brig hit us?](#did-the-brig-hit-us)** · The brig can fire while pursuing Cordelia. The sloop now shows how much damage the broadside caused.

**[Battle camera](#battle-camera)** · Start wide, fight up close and press **V** to check on Cordelia. The comparisons below come from desktop replays.

**[Tactical replay](#second-tactical-playtest)** · The owner drew the brig off and got Cordelia through on the revised approach. Run `make play-escort` to try it.

[The search and the statement](#the-search-and-the-statement) · How surrendering cargo on the voyage map can help Cordelia reach the quay and give evidence.

**[Escort council](#escort-council)** · Astra and Opus both scored [round 3](#escort-round-3) 9/10. The first live playtest exposed a problem the scripted runs missed. Those scores apply to the earlier build.

**[Second human playtest](#second-human-playtest)** · Why would the brig leave Cordelia? Compare its choice when only your cargo changes. Run `make play-flank` to try the wider approach.

[First human playtest](#first-human-playtest) · The owner could identify the ships but could not tell how to help or who won. That revision added the wheel and named the outcome. The second playtest retired the wheel.

**The [merchant council](#merchant-council) reached three votes of 9/10 in round 4.** [Compare the final orders and outcomes](#merchant-round-4) or run `make play-flank` to try the southern approach.

**The original crossing reached three votes of 9/10 in round 6.** Each designer votes independently. The target is at least 9/10 from every reviewer. The council reviewed scripted desktop captures. The owner later played the southern approach.

| Game design review | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 | Round 6 |
| --- | --- | --- | --- | --- | --- | --- |
| GPT-6.3 Astra · First play | 7/10 | 9/10 | 9/10 | 9/10 | 9/10 | 9/10 |
| Claude Opus 5.6 · Visual feedback | 5/10 | 8/10 | 8/10 | 9/10 | 9/10 | 9/10 |
| Claude Opus 5.6 · Tactics | 6/10 | 7/10 | 8/10 | 8/10 | 8/10 | 9/10 |

[Jump to the final comparison](#round-6--the-next-ship) · [Play the trials](wp-8-patrol.md) · [See the new merchant approach](#follow-up--cordelia-chooses-a-berth)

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
| ![Cordelia carries thirteen crates and you carry three](blockade/round-3/runner.webp) | ![The brig changes course and waits for orders](blockade/round-3/turn.webp) |

The red arrow follows the target. When the brig turns back, the action slows to one-tenth speed for 2.5 seconds. The loss report stays until you resume. The panel stays on the left and a late steering click cannot dismiss it.

| You stayed inside | The brig takes Cordelia’s cargo |
| --- | --- |
| ![The brig switches to Cordelia](blockade/round-3/reversal.webp) | ![The report explains the turn back](blockade/round-3/straight.webp) |

| You held back from the start | You offered a smaller prize at the turn |
| --- | --- |
| ![The brig stayed at its post](blockade/round-3/taken.webp) | ![The brig took three and Cordelia landed thirteen](blockade/round-3/sacrifice.webp) |

### Run the blockade

| Your projected course | Cordelia starts for the quay |
| --- | --- |
| ![The helm warns you about the hooks](blockade/round-3/preview.webp) | ![The green line shows a gap with all the cargo still aboard](blockade/round-3/gap.webp) |

| The brig hooks your rigging | You can still change your mind |
| --- | --- |
| ![The brig is one tile away and Resume waits for an order](blockade/round-3/hooks.webp) | ![The preview tells you what cutting loose costs](blockade/round-3/cut.webp) |

| Cut loose and keep the cargo | Hand over three crates and spare your sails |
| --- | --- |
| ![Port Indigo gains thirteen crates and your sails fall to ninety percent](blockade/round-3/landed.webp) | ![Your hold is empty when Cordelia delivers](blockade/round-3/spared.webp) |

**A clean escape.** The same turn at a wider angle kept the sloop beyond the brig’s reach when Cordelia reached the quay. The delivery still required the trader to unload.

![A heading of 231 degrees keeps the sloop clear](blockade/round-3/clear.webp)

### Break off the search at Santa Luz

Furling during a running inspection now pauses before the next tick. You can raise sail again without resetting the search clock. The square moves with the brig until it stops to search you.

| Furl while under way | Turn to escape |
| --- | --- |
| ![The six crates are still aboard at confirmation](blockade/round-3/confirm.webp) | ![The green ring marks the nearest escape on this heading](blockade/round-3/escape.webp) |

| Fail to break contact | Reach the quay under half sail |
| --- | --- |
| ![The search ends in seizure](blockade/round-3/expired.webp) | ![The sloop arrives with the hull intact and six crates aboard](blockade/round-3/safe.webp) |

**Replay evidence.** The pointer replay held the turn for ten seconds and followed five choices to a verified seizure or change in market stock. It also tried a late steering click at the result, a double click on Left, a reload at the hooks and a change of orders after resuming. In a separate sweep of 17 heading offsets at two sail settings, 21 Port Indigo runs delivered and 13 lost the shipment. Six delivered without sacrificing cargo or sail condition. Nine reached the hooks. At Santa Luz the projection matched 17 escapes and 17 seizures. The sweep ended at the end of the search. The [play instructions](wp-8-patrol.md) include a separate route to the quay and sale.

### Round 3 votes

- **First play, 9/10.** The ships and outcomes are clear. A captain still has to discover by trial and error which courses avoid the hooks.
- **Visual feedback, 8/10.** The arrow disappears as the brig closes in. Crossing the buoys earns a green ring even when the brig can catch you. Cut loose looks selected before the captain has chosen an order.
- **Tactics, 8/10.** Both trials offer real decisions. At Port Indigo the 10 points of sail damage cost just 1g to repair on this ship. Yielding three crates rarely looks worthwhile. The helm needs to show interception risk.

## Round 4 · See the danger before you commit

### Port Indigo

You can steer at the first pause and watch the forecast change. The red arrow follows the target beyond the buoys. A green channel means Cordelia can run for the quay. The brig can still be closing on you.

| The brig is after Cordelia | The brig turns to chase you |
| --- | --- |
| ![The first target has a name](blockade/round-4/runner.webp) | ![The brig points at the sloop and waits for orders](blockade/round-4/turn.webp) |

| At 253° the brig can catch you | At 231° you can outrun it |
| --- | --- |
| ![The amber ring and warning show the interception risk](blockade/round-4/preview.webp) | ![A wider turn gives room to escape in this wind](blockade/round-4/wide.webp) |

| The brig closes to two tiles | The hooks catch your rigging |
| --- | --- |
| ![The red arrow stays visible and time drops to one-tenth speed](blockade/round-4/gap.webp) | ![Both orders start unselected and Resume is disabled](blockade/round-4/hooks.webp) |

The order heading and highlighted button now agree. You can compare the cost of each order before resuming. Cutting free now costs up to 40 points of sail condition, up from 10 in round 3. For the undamaged sloop that means sailing 30% slower until a 2g repair. The speed loss matters most if you still need to outrun another ship. Keeping the crates can still be the better bargain close to a friendly shipyard.

| Save the cargo | Save the rigging |
| --- | --- |
| ![Cut loose is selected and the preview shows the speed loss](blockade/round-4/cut.webp) | ![Yield cargo is selected and the sloop keeps its sails](blockade/round-4/give.webp) |
| ![The sloop kept three crates and has sixty percent sails](blockade/round-4/landed.webp) | ![Cordelia arrived while the brig took the sloop’s three crates home](blockade/round-4/spared.webp) |

| Outrun the brig | Stay inside the buoys |
| --- | --- |
| ![The whole shipment arrives without damage or surrender](blockade/round-4/clear.webp) | ![The brig turns back and Port Indigo gets nothing](blockade/round-4/straight.webp) |

### Santa Luz

The search still shows the escape route under the current wind. These captures compare a search and an escape with a safe arrival and a sale.

| The brig searches the sloop | A turn across the shoals |
| --- | --- |
| ![The search begins with six crates at stake](blockade/round-4/search.webp) | ![The ring shows the way out and half sail protects the hull](blockade/round-4/escape.webp) |
| ![All six crates and an intact hull reach Santa Luz](blockade/round-4/safe.webp) | ![Selling the cargo earns standing at the merchant](blockade/round-4/sale.webp) |

### What the forecast can tell you

A second sweep tested 32 finer turns to port at full sail, spaced 2.8125° apart. All 21 green courses escaped cleanly. Of the 11 amber courses, nine ended at the hooks. On the two shallowest turns the brig turned back before the sloop could draw it out. The first warning wrongly promised that the brig would leave Cordelia. The revised wording below explains both dangers.

| A shallow turn may cross too late | The brig doubles back |
| --- | --- |
| ![The amber warning covers both risks](blockade/round-4/shallow.webp) | ![The brig switches to Cordelia when you stay inside](blockade/round-4/reversal.webp) |

The forecast sails copies of the two ships for up to nine ticks. It assumes the current wind and the positions of other traffic hold. It cannot guarantee delivery. In the original sweep of 17 headings at each of two sail settings, all eight marked full-sail crossings matched the forecast. Two ended at the hooks and six got clear. The pointer replay now holds the turn through a clean escape as well as trying the two orders at contact. [Play both trials](wp-8-patrol.md).

### Round 4 votes

- **First play, 9/10.** The ring, reversible orders and search controls are clear. A nearby repair makes cutting loose attractive.
- **Visual feedback, 9/10.** The pursuit arrow, colour changes and selection are readable. The clean route can still show a false alarm after crossing the buoys.
- **Tactics, 8/10.** The best course looks free. The reason to give up your cargo is unclear. The inside-course warning overlooks an early search, and the evidence needs a recovery under way.

## Round 5 · Who can get through after Cordelia?

The previous replay ended at the quay. Sailing on revealed why surrendering three crates can matter. You can draw the brig away to save one shipment, or send it home with a prize to end the patrol. This round makes that choice visible at the helm and follows both outcomes to 24 April. The patrol and repair rules stayed the same.

| The opening plan | The brig turns toward the sloop |
| --- | --- |
| ![One crossing or an end to the patrol](blockade/round-5/runner.webp) | ![The inside course now warns of a search or a reversal](blockade/round-5/turn.webp) |

| Outrun the brig | End its patrol early |
| --- | --- |
| ![The wide course buys time for Cordelia](blockade/round-5/wide.webp) | ![Furling at the turn offers three crates for a clear channel](blockade/round-5/offer.webp) |

### Change course during the chase

These first two frames are at the same tick, two ticks after resuming at the turn. Only the helm order changed. The brig is directly north of the sloop. Turning from 253° to 217° at full sail changes amber to green. The scripted replay continued without pausing until the delivery.

| Stay on 253° | Swing to 217° |
| --- | --- |
| ![The first order still leads to the hooks](blockade/round-5/before-swing.webp) | ![The forecast changes while time runs](blockade/round-5/swing.webp) |
| ![The brig closes on the original heading](blockade/round-5/gap.webp) | ![The new heading saves the shipment without surrender or damage](blockade/round-5/swing-landed.webp) |

**Timing matters.** A separate sweep tried 32 corrections at each of six moments after resuming on 253°. Three corrections in the first tick and one in the second saved both cargoes and the sails. Waiting longer missed the chance in these runs. You can pause while steering. There is no countdown at the first decision.

The 231° course from round 4 now keeps its forecast and the identity of the ship you are protecting through the gap. A captain pulling away no longer gets the same alarm as one about to be caught.

| The clean chase | The delivery |
| --- | --- |
| ![The brig is pursuing but the green projection stays visible](blockade/round-5/opening.webp) | ![The delivery report warns the gap is temporary](blockade/round-5/clear.webp) |

### Keep your cargo or clear the channel

| Cut free | Give up three crates |
| --- | --- |
| ![Cutting loose lets the brig go back on watch](blockade/round-5/cut.webp) | ![Yielding sends the brig home with its prize](blockade/round-5/give.webp) |
| ![Cordelia delivers thirteen, the sloop keeps three and loses speed](blockade/round-5/landed.webp) | ![Cordelia delivers thirteen, the sloop loses three and the blockade ends](blockade/round-5/spared.webp) |

After both deliveries the captain furled sail and waited. The two captures below show **the same day and tick**. The first brig guards the approach again. The second is still visible, but has orders to take the cargo home. The red perimeter and inspection area have disappeared. A future patrol can receive fresh orders.

| 24 April · The brig is back on watch | 24 April · The channel is open |
| --- | --- |
| ![After cutting loose the sloop still faces a search on return](blockade/round-5/back.webp) | ![After surrender the brig is homeward bound and cannot stop another cargo](blockade/round-5/withdrawn.webp) |

The pointer test now follows both decisions and the wide escape through tick 426. It checks which patrol is actually on station after unloading. It also checks that the clean escape keeps its forecast. The separate Santa Luz lure test covers opening a channel during an inspection without another runner. [Play the two trials](wp-8-patrol.md).

### Round 5 votes

- **First play, 9/10.** Recovery is real but unforgiving. Santa Luz explains that surrender opens the channel only after you give up your cargo.
- **Visual feedback, 9/10.** The forecast stays visible and the false alarm is gone. The advice to widen the turn persists after the last successful correction in the replay.
- **Tactics, 8/10.** The open channel lasts until the next patrol. Show what happens to an actual merchant arriving after Cordelia. The amber advice also needs to reflect the short recovery window.

## Round 6 · The next ship

**Zimoslav carries two crates of ammunition.** He is a second trader in the Port Indigo trial. The trial save sets his starting position and destination so he arrives after Cordelia. The cargo was already aboard. The ordinary trade simulation handles the voyage, choice of another buyer and exchange at the quay. The captain can see the effect of the earlier decision on 24 April, before the patrol’s orders expire on 1 May.

| What you do | Your sloop keeps | What happens to Zimoslav | Total from the two traders |
| --- | --- | --- | --- |
| Outrun the brig | Three crates and full sails | He diverts to Windward | 13 crates |
| Cut loose | Three crates and 60% sails | He diverts to Windward | 13 crates |
| Yield to the hooks | Full sails and no cargo | He lands two more crates | 15 crates |

### Before and after contact

| The first turn | The moment to prepare for contact |
| --- | --- |
| ![The captain can still make a wider turn](wp-8-preview.webp) | ![Beyond the buoys the panel prepares you for the hooks](wp-8-pursuit.webp) |

At 253° the advice changes on tick five as the sloop leaves the perimeter. The amber ring stays on the water. Steering still works. The warning no longer assumes another turn will save the rigging.

| Keep the cargo | End the patrol |
| --- | --- |
| ![The rigging will cost two gold to repair](wp-8-cut.webp) | ![Yielding leaves the channel clear for the next ship](wp-8-give.webp) |
| ![Cordelia delivers and the brig can return](wp-8-landed.webp) | ![Cordelia delivers while the brig takes your cargo home](wp-8-spared.webp) |

### On 24 April

| The patrol resumes | The patrol ends |
| --- | --- |
| ![The red perimeter returns around the guarded harbour](wp-8-back.webp) | ![The homeward brig has given up its watch](wp-8-withdrawn.webp) |
| ![Zimoslav leaves with two crates for Windward](wp-8-diverted.webp) | ![Zimoslav lands his two crates at Port Indigo](wp-8-second.webp) |

The two reports follow actual events. The first names the alternate buyer when the trader changes destination. The second appears only after the exchange. The replay verifies that the diverted ship has both crates and the local stock stays unchanged. After surrender it verifies a two-crate gain at the port. No standing is granted for another captain’s trade.

### At Santa Luz

| Reconsider surrender | Complete the surrender |
| --- | --- |
| ![Furling now explains why surrender opens the channel before the decision](wp-8-confirm.webp) | ![The Dutch take the six crates when the captain resumes](wp-8-yield.webp) |

[Play both trials and follow the second shipment](wp-8-patrol.md)

### Round 6 votes

All three reviewers inspected build `f7ceab30`. The desktop replays and tests were run separately.

- **First play, 9/10.** The player can identify the target and change the outcome. The window for a late correction is narrow. The first delivery report gives little reason to stay nearby.
- **Visual feedback, 9/10.** The chase and surrender hints now match the replay. The later merchant remains unlabelled until the result. A deliberate surrender at Santa Luz still uses the red seizure heading.
- **Tactics, 9/10.** Following the second merchant proves that sending the brig home matters. In this example the captain gives up three crates to let two more land. The captain earns no standing for another merchant’s delivery.

### Reading the results

The comparison counts only the traders’ deliveries. Keeping your three crates leaves them available to sell on another run. Giving them up clears this patrol, even if you leave the area and miss the next report. At Santa Luz both surrender and a failed escape cost six crates. Surrender ends the wait sooner.

Arrival timing matters. In a separate check of 16 nearby starting positions, Zimoslav still unloaded after cutting loose in 13 cases. The temporary gap often lasts long enough for more than one ship. The trial uses a later approach to show what happens when the brig gets back first.

For a first playtest, watch whether a captain understands why the brig turned and whether they stay to see the second merchant. To reproduce the comparison, furl at Cordelia’s delivery report and resume. Stay near Port Indigo until 24 April.

## Follow-up · Cordelia chooses a berth

This playthrough follows the six scored rounds. The council scores above apply to the earlier build. [Try the new approach](wp-8-patrol.md#watch-cordelia-choose-a-berth) with `make play-flank`.

Cordelia carries the same 13 crates as before. This time she starts south of Port Indigo. Look for the gold dots leading to the western quay. The blue arrows belong to your sloop. The red arrow shows who the brig is after.

![Cordelia starts south of the guarded quay and plots a course around the Dutch brig.](wp-8-flank.webp)

### Hold back or draw the brig out

| Furl before you cross | Cross the buoys and turn wide |
| --- | --- |
| ![Cordelia sails west outside the buoys.](wp-8-flank-west.webp) | ![The guard turns toward your sloop.](wp-8-flank-turn.webp) |
| The brig closes on the western approach. | Cordelia turns north as the brig follows you south. |
| ![The guard cuts across the gold route.](wp-8-flank-cutoff.webp) | ![Green buoys and the new gold route show the crossing.](wp-8-flank-gap.webp) |
| The brig takes all 13 crates. Port Indigo gets nothing. | The quay gets all 13 crates. You keep your cargo and sails. |
| ![Cordelia loses her cargo at the line.](wp-8-flank-lost.webp) | ![The delivery report points northeast to the harbour after the sloop escapes.](wp-8-flank-delivered.webp) |

### Give up your own cargo

Furl when the brig turns toward you. The Dutch take your three crates and head home. Stay to see Cordelia cross the open water. The goods still belong to her until she unloads.

| Cordelia still carries 13 crates | Port Indigo has received all 13 |
| --- | --- |
| ![The gold trail leads to a berth while the Dutch carry your cargo home.](wp-8-flank-passage.webp) | ![Cordelia unloads beside the quay and the game pauses on the result.](wp-8-flank-unloaded.webp) |

In the first replay the orders panel clipped the trail and the brig’s label covered the intended berth. The camera now leaves room on the west side of the harbour and the ship labels avoid the gold markers. A wide escape can take the quay out of view. The delivery card then stays up with a gold bearing at the edge of the screen.

## Merchant council

The three reviewers independently read the code, tests and native desktop captures. These votes concern the southern approach. They did not play the trial live.

| Reviewer | Round 1 | Round 2 | Round 3 | Round 4 |
| --- | --- | --- | --- | --- |
| GPT-6.3 Astra · First play | 8/10 | 9/10 | 9/10 | 9/10 |
| Claude Opus 5.6 · Visual feedback | 8/10 | 8/10 | 8/10 | 9/10 |
| Claude Opus 5.6 · Tactics | 7/10 | 8/10 | 8/10 | 9/10 |

### Merchant round 1

The [nine screenshots above](#follow-up--cordelia-chooses-a-berth) show the first build, `791de200`. The tenth frame below is one tick before Cordelia unloads. The ship that looks like Cordelia near the sloop is another merchant.

![The captain loses sight of Cordelia just before the delivery.](blockade/merchant-1/quay.webp)

- **First play, 8/10.** Furling left the instruction to cross at full sail on screen. The first turn picture already had the right heading. Show how to find it from the untouched pause.
- **Visual feedback, 8/10.** The gold trail vanished at the turn. The wide escape lost Cordelia’s marker and the Dutch brig changed to a blue navy label. The loss report left the patrol’s departure unexplained.
- **Tactics, 7/10.** The red arrow implied a chase before the brig moved. When the western approach closed, Cordelia sailed into the brig’s reach. The guard should have to catch her.

The reviewers also found repeated route and reload assertions. Keep the checks that distinguish this approach from the original crossing.

### Merchant round 2

Run `make play-flank` and compare the same order at two moments. Furling at the start leaves the brig free to catch Cordelia. Furling after the chase starts offers the captain’s three crates to the Dutch.

| Furl before crossing | Furl once the brig turns |
| --- | --- |
| ![The captain holds back while Cordelia looks for a way round.](blockade/merchant-2/furled.webp) | ![The Dutch can take the captain’s three crates instead.](blockade/merchant-2/offer.webp) |

At the first pause during the chase the helm still reads 264°. Hollow gold rings trace a possible route for Cordelia. Keep turning left while paused to see where the brig could intercept you and where you have room to escape.

| The guard cuts off the west side | The guard turns toward the captain in the second run |
| --- | --- |
| ![The brig moves to cut off Cordelia’s approach.](blockade/merchant-2/cutoff.webp) | ![The captain has yet to steer at the forced pause.](blockade/merchant-2/decision.webp) |
| The brig has to sail alongside Cordelia. | One tap of A still puts the sloop in reach. |
| ![Cordelia waits while the brig closes the last tile.](blockade/merchant-2/close.webp) | ![The amber ring warns of an interception.](blockade/merchant-2/amber.webp) |
| The port gets nothing. The Dutch take the cargo home. | A little more turn gives the sloop a clear run. |
| ![The loss report explains why the channel is now open.](blockade/merchant-2/lost.webp) | ![The green ring lies outside the buoys at 231 degrees.](blockade/merchant-2/turn.webp) |

After a wide escape the brig and Cordelia keep their colours and names even at the edge of the screen. The quay only gets the goods when the merchant unloads.

| The gap opens | One tick before unloading |
| --- | --- |
| ![The gold trail now runs through the gap.](blockade/merchant-2/gap.webp) | ![Cordelia is at the quay. Her marker points back to the harbour.](blockade/merchant-2/quay.webp) |
| You escape with your cargo. The guard can return. | You give up three crates. The guard goes home. |
| ![Port Indigo receives 13 crates after a clean escape.](blockade/merchant-2/delivered.webp) | ![Cordelia unloads all 13 crates after the captain yields.](blockade/merchant-2/unloaded.webp) |

The desktop replay captured 17 frames of this approach. The focused run passed 40 tests. The build and full suite passed with 995 top-level passes and 12 skips. The keyboard and pointer replays check the orders and the cargo exchange. A first-time captain still needs to try the encounter without instructions.

- **First play, 9/10.** All three outcomes made sense. The reviewer wanted the 13 crates visible during the decision and noticed that the Dutch were still sailing home when the report said they had returned.
- **Visual feedback, 8/10.** The gold trail pointed straight into the brig. The actual berth lay two tiles west. A selected Furl also looked like a second Resume button.
- **Tactics, 8/10.** After a short wait the helm still recommended full sail. Replaying that order showed the brig could start and abandon the chase in the same tick.

### Merchant round 3

Compare [the previous turn](blockade/merchant-2/decision.webp) with the new one. The hollow gold trail now ends in a large ring at a free berth. Cordelia’s cargo stays beside her name while you compare the cost of yielding your own three crates.

| The brig starts the chase | The sloop turns to 231° |
| --- | --- |
| ![The gold trail ends at an empty berth west of the guard.](blockade/merchant-3/decision.webp) | ![The green exit and the gold berth are visible together.](blockade/merchant-3/turn.webp) |
| You select Furl at the turn. | The brig takes your cargo home. |
| ![Furl is selected in teal. Resume is the orange button.](blockade/merchant-3/offer.webp) | ![The Dutch are still returning while Cordelia sails on.](blockade/merchant-3/passage.webp) |

#### Change your mind after holding back

In `make play-flank`, press **3**, then **Space**. Wait until Cordelia moves one tile west, about 2.5 seconds, then press **1**. On the old build, the chase was already over when the game paused. In this run the sloop and merchant cross together and the brig waits for your order.

| Cordelia heads west | Full sail brings you to the buoys |
| --- | --- |
| ![The sloop is still furled when the merchant moves west.](blockade/merchant-3/west.webp) | ![The game pauses for the captain even though Cordelia has already entered the perimeter.](blockade/merchant-3/late.webp) |
| You turn toward the green ring. | The brig follows and the crossing opens. |
| ![The late turn still offers a way out at 231 degrees.](blockade/merchant-3/late-turn.webp) | ![The green perimeter shows the brig has left its station.](blockade/merchant-3/late-gap.webp) |
| The brig breaks off. You can furl here. | A headwind slows Cordelia. |
| ![The helm offers a chance to stay in sight of the quay.](blockade/merchant-3/late-clear.webp) | ![The captain waits at ordinary speed and can watch both ships.](blockade/merchant-3/late-wait.webp) |
| The guard returns as Cordelia reaches the quay. | Port Indigo receives the crates one tick later. |
| ![Cordelia still has 13 crates aboard as the brig closes in.](blockade/merchant-3/late-quay.webp) | ![The delivery report confirms 13 crates landed even though the guard is back.](blockade/merchant-3/late-landed.webp) |

The brig now looks for an exit in the next two moves, the same moves the blue arrows show. Looking four moves ahead let the sloop drift through on its starting course. The original pointer replay caught that mistake. Holding that course still costs Cordelia her cargo. The delayed rescue above reaches the quay at tick 46 and unloads at tick 47, counting from the start of the trial.

#### What changed in the wider sea

The third round includes the new ammunition display and harbour depth labels from the main branch. The first combined run exposed a change in the five-year warehouse recovery test. On chart 42, Windward never built the warehouse that had previously closed in month 36 and reopened in month 42.

I replayed charts 42, 43, 3, 10, 1 and 2 for five years on the main branch at `9bb5f591` and with the new merchant routes. Both runs produced 20 reopenings across those six charts. The ports and dates varied. On chart 2, both runs produced the same five reopenings, starting at Rum Harbour in month 36. The [recovery test](../../../internal/game/living_ports_test.go) now uses that chart with the original five-year limit and assertions. No warehouse rules changed.

The integrated build and full suite passed with 1,041 top-level passes and 13 skips. All 42 focused checks and three port tests passed. The desktop replay produced 24 frames, including seven of the late rescue.

- **First play, 9/10.** The late rescue made sense. The reviewer wanted the offer to explain how to change your mind.
- **Visual feedback, 8/10.** The returning brig erased credit for the rescue. The calm quay card conflicted with the red pursuit arrow. Left, Right and Furl all looked selected.
- **Tactics, 8/10.** The offer omitted its biggest cost. These three crates supply all 108 rounds for the sloop’s guns.

### Merchant round 4

Start `make play-flank` and resume. When the brig turns, press **3**. Compare [the previous offer](blockade/merchant-3/offer.webp) with the new one. The highlighted control shows your order. You can still change it while paused.

| Offer all three crates | Press 1 to reconsider |
| --- | --- |
| ![Furl is selected and the captain learns the guns will be empty.](blockade/merchant-4/flank-offer.webp) | ![Full sail restores the steering forecast. All 108 rounds remain aboard.](blockade/merchant-4/flank-reconsider.webp) |
| If you yield, the Dutch take your ammunition. | Cordelia gets through and the blockade ends. |
| ![The hold is empty and the brig is heading home.](blockade/merchant-4/flank-passage.webp) | ![The report confirms that your three crates bought passage for Cordelia’s 13.](blockade/merchant-4/flank-unloaded.webp) |

On the original `make play-runner` crossing, steering to 253° puts the sloop in reach of the hooks. The same warning appears before the captain commits.

| The brig catches your rigging | Yielding spares the sails and empties the guns |
| --- | --- |
| ![The choice shows the cost of cutting loose or surrendering the ammunition.](blockade/merchant-4/hooks.webp) | ![Yield cargo is highlighted. The captain can still choose Cut loose.](blockade/merchant-4/give.webp) |

#### Hold course or draw the brig out

In the southern trial, press **Space** at the turn without steering. The brig turns back at tick 5 and seizes the shipment at tick 6. Compare that with [the late rescue](#change-your-mind-after-holding-back). In both runs the brig reaches Cordelia’s side of the channel. The extra time you bought her decides who takes the cargo.

| You hold 264° inside the buoys | You lure the brig out after a late start |
| --- | --- |
| ![The brig abandons the chase to intercept the larger shipment.](blockade/merchant-4/flank-straight.webp) | ![The returning brig threatens Cordelia while the cargo is still aboard.](blockade/merchant-4/flank-late-quay.webp) |
| Port Indigo gets nothing. | Port Indigo gets all 13 crates. |
| ![The loss report explains why the Dutch took the cargo.](blockade/merchant-4/flank-straight-lost.webp) | ![The delivery report credits your diversion and explains that the guard is back.](blockade/merchant-4/flank-late-landed.webp) |

The desktop replay captured 65 scenes across the three trials. A separate replay saved and restored the late rescue one tick before unloading. The report still credited the captain. An offer with seven rounds in an open crate showed seven remaining. Yielding cloth gave no ammunition warning.

#### Final votes

All three reviewers scored the same build, `6164a518`. Each inspected 27 southern approach frames and three related surrender screens.

- **First play, 9/10.** The ships and orders were easy to identify. Reversing the offer kept all 108 rounds and restored the steering forecast.
- **Visual feedback, 9/10.** The selected order stands out. The warning at the quay matches the pursuit arrow. The delivery report credits the captain and the red perimeter shows the patrol has returned.
- **Tactics, 9/10.** The wide turn saves this shipment and keeps your ammunition. Yielding buys passage for later ships at the cost of your rounds. Holding back and sailing straight fail for visibly different reasons.

The build passed. The focused run passed 42 tests, including ten blockade patrol tests. The full suite recorded 1,041 passes and 13 skips. The browser-only save test was outside this desktop run.

## First human playtest

The owner could tell who was who and preferred the lower box to the brief messages at the top. The order to furl sails was unclear, the blue arrows had no explanation, the ship barely moved and “cross the buoys” gave no useful direction. The final message reported a loss and an open channel together. It left the owner guessing whether they had helped.

### Before and after

| What the owner played | Revised desktop trial |
| --- | --- |
| ![The opening asks the captain to cross the buoys.](wp-8-flank.webp) | ![Protect Cordelia names the objective and explains the two routes.](blockade/playtest-1/opening.webp) |
| ![The turn asks for a green ring that is not visible yet.](blockade/playtest-1/before-turn.webp) | ![A wheel on the water offers a turn while the player can still choose a different course.](blockade/playtest-1/decision.webp) |
| ![The Dutch took the cargo and opened the channel.](blockade/merchant-4/flank-straight-lost.webp) | ![Delivery failed. Cordelia lost 13 crates and Port Indigo received none. The trial offers a retry.](blockade/playtest-1/straight-lost.webp) |

### Steering while paused

The previous test called the steering helper directly. The live input loop ignored a held turn while paused, and the helm ignored a second tap in the same direction until time advanced. Both inputs now turn the ship at the decision. At 60 updates per second the brig turns after 60 frames. The pause still lasts as long as the captain needs.

| Preview the turn | Sail the new course |
| --- | --- |
| ![Clicking the wheel changes the heading and leaves the clock paused.](blockade/playtest-1/wheel.webp) | ![The brig follows the player south as Cordelia turns north.](blockade/playtest-1/chase.webp) |
| ![Cordelia reaches port with the goods still aboard.](blockade/playtest-1/quay.webp) | ![Delivery succeeded. Cordelia unloaded 13 crates and the player kept all three.](blockade/playtest-1/delivered.webp) |

### Whose cargo did the brig take?

| Hold back before the chase | Offer cargo after the brig turns |
| --- | --- |
| ![Stopping now leaves Cordelia exposed.](blockade/playtest-1/furled.webp) | ![The player can cancel the offer or give up all three ammunition crates.](blockade/playtest-1/offer.webp) |
| ![The player's three crates have gone, and Cordelia still carries 13.](blockade/playtest-1/price.webp) | ![Only unloading triggers delivery success. Later merchants can now get through.](blockade/playtest-1/unloaded.webp) |

The last two pictures follow the offer. The desktop replay captured 67 scenes. The build, 56 focused tests and the full suite passed (1,054 passes and 13 skips). The pointer replay sailed straight, lost the shipment, retried, clicked the wheel and sailed the new course. It verified that the market gained exactly 13 crates on the second run. [Play the trial](wp-8-patrol.md#watch-cordelia-choose-a-berth) to check whether the orders and result now make sense unaided. This revision has had scripted desktop verification only.


## Second human playtest

The owner found the harbour cramped and felt steered toward a prescribed answer. The clock sped up after the turn and the sloop sailed away while the report was still on screen. Most importantly, why would a brig ordered to stop ammunition chase a sloop carrying three crates and leave a merchant carrying 13?

### Which shipment is worth chasing?

Previously, crossing the line gave the sloop priority. Now the brig checks the ships’ distance and cargo while it can see the merchant inside its perimeter. An immediate seizure beats a chase. The brig knows the actual quantities aboard each ship. This is a simplification. It does not have to discover them through scouting.

These two runs start in the same wind with the same positions and orders. Only the sloop’s load changes. Five ticks later the red arrow points at a different ship.

| Three crates aboard the sloop | Sixteen crates aboard the sloop |
| --- | --- |
| ![The brig heads toward Cordelia’s 13 crates.](blockade/playtest-2/light.webp) | ![The brig closes on the larger shipment and the game pauses for orders.](blockade/playtest-2/turn.webp) |

The old save is still playable. Repeating the old 231° turn shows how the brig responds once Cordelia comes within reach.

| The brig abandons the chase | The sloop escapes but the delivery fails |
| --- | --- |
| ![The brig turns back for Cordelia.](blockade/playtest-2/old-turn.webp) | ![The Dutch take 13 crates. Port Indigo receives none.](blockade/playtest-2/old-loss.webp) |

### Room to steer and time to read

The new southern trial starts the sloop two tiles farther east. It takes 2.5 seconds to reach the first decision on the starting course. You can steer before or during the pause. The blue arrows show where your bow points. The crossing stays at half speed, with a separate slower clock for an inspection.

| Last playtest | Revised crossing |
| --- | --- |
| ![The earlier sloop starts close to the buoys.](blockade/playtest-1/opening.webp) | ![The sloop starts eight tiles from Port Indigo with 16 crates at risk.](blockade/playtest-2/start.webp) |
| ![The wheel offered a particular turn.](blockade/playtest-1/decision.webp) | ![The captain sets a course with the helm while paused.](blockade/playtest-2/helm.webp) |
| ![The previous result showed the port 15 tiles away by direct distance.](blockade/playtest-1/delivered.webp) | ![The game pauses when the brig breaks off. The quay and all three ships remain in view.](blockade/playtest-2/return.webp) |

### Watch the race back to port

A gap buys time. The market gains nothing until Cordelia unloads. The replay left the game paused for 900 frames at 60 updates per second. Neither the ship nor the clock moved. **Hold position** then **Watch** kept the sloop in place through delivery.

| Getting clear | Watching from the sloop |
| --- | --- |
| ![Cordelia slips behind the pursuing brig.](blockade/playtest-2/chase.webp) | ![The captain furls sails at the pause and can choose Watch.](blockade/playtest-2/wait.webp) |
| ![The brig races back while Cordelia still carries all 13 crates.](blockade/playtest-2/race.webp) | ![Port Indigo receives 13 crates and the captain keeps all 16. The brig is back on watch.](blockade/playtest-2/landed.webp) |

### What can the captain lose?

| Stay outside the patrol | Risk the larger shipment |
| --- | --- |
| ![Holding back lets the brig take Cordelia’s shipment.](blockade/playtest-2/lost.webp) | ![A shallower turn lets the brig hook the sloop. The captain must choose between sails and cargo.](blockade/playtest-2/hook.webp) |

![After a voluntary surrender the sloop has no ammunition. Cordelia still has to land her own 13 crates.](blockade/playtest-2/price.webp)

The desktop replay captured 36 scenes across the trials. The build, 57 focused tests and full suite passed (1,055 passes and 13 skips). The separate browser save test was outside this run. The new crossing has had scripted keyboard and pointer checks only. The earlier council scores apply to their pictured versions. The next human check is whether the captain can anticipate the brig’s choice and follow the outcome without reading the [replay instructions](wp-8-patrol.md#watch-cordelia-choose-a-berth).

## Escort council

The owner wanted room to improvise and a reason for the Dutch to fight. In this separate tactical trial, the brig can take Cordelia’s shipment unless you occupy its captain. Your sloop starts with the original three crates. The merchant steers herself. The entire crossing plays out in one view.

| Reviewer | [Round 1](#escort-round-1) | [Round 2](#escort-round-2) | [Round 3](#escort-round-3) |
| --- | --- | --- | --- |
| GPT-6.3 Astra | 8/10 | 9/10 | **9/10** |
| Claude Opus 5.6 | 7/10 | 8/10 | **9/10** |

### Escort round 1

Run `make play-escort` to try it without the walkthrough. The older map encounter remains available with `make play-flank`. Both use temporary saves.

| Before | Tactical crossing |
| --- | --- |
| ![The map trial asks for a decision when the brig takes the bait.](blockade/playtest-2/turn.webp) | ![The brig heads for Cordelia. The water is open and the guns are loaded.](blockade/escort-1/start.webp) |

The trial opens paused. Once under way the brig needs eight uninterrupted seconds alongside Cordelia to seize her cargo. This run took just over 27 seconds.

| Holding fire | Consequence |
| --- | --- |
| ![The Dutch start searching the merchant.](blockade/escort-1/search.webp) | ![The Dutch take all 13 crates. Port Indigo receives none.](blockade/escort-1/seized.webp) |

The next run starts on exactly the same heading. Under fire the Dutch captain manoeuvres to bring the guns to bear, then returns to the merchant. Cordelia still has to make the quay. At normal speed she reaches port in just over a minute.

| The captain’s action | What happens on the water |
| --- | --- |
| ![The brig enters the starboard arc.](blockade/escort-1/ready.webp) | ![The sloop fires chain.](blockade/escort-1/broadside.webp) |
| ![The brig engages the sloop.](blockade/escort-1/defense.webp) | ![The brig resumes the interception.](blockade/escort-1/return.webp) |
| ![The merchant approaches Port Indigo.](blockade/escort-1/arrival.webp) | ![Cordelia delivers 13 crates. Both armed ships survive.](blockade/escort-1/landed.webp) |

A close pass also forces the brig to defend itself. The two runs below used different approaches. Neither required firing the sloop’s guns.

| Cross the brig’s bow | Buy enough time |
| --- | --- |
| ![The sloop draws the Dutch into a close engagement.](blockade/escort-1/pass.webp) | ![The merchant unloads while the captain has spent zero rounds.](blockade/escort-1/cover.webp) |

![After a shorter diversion the brig catches Cordelia again before she can unload.](blockade/escort-1/caught.webp)

The keyboard and pointer replay checked retry, both ships’ ammunition use, the patrol’s return and the exact stock change at the quay. The desktop capture ran separately. These are scripted plays. The tactical trial has no persistent career consequences.

**Astra voted 8/10.** The ships and goal were clear, but one broadside left about 45 seconds with little to do. The reviewer asked for persistent feedback on changes of target and a correction to the firing shortcut during a pause.

**Opus voted 7/10.** The reviewer could see a reason to cross the brig’s bow, then found that almost every course that got a shot away succeeded. The fort appeared armed but never fired. The orders also left out the reason the Dutch wanted the cargo. The next comparison needs to show a brig that returns after one broadside and a second action that changes the result.

### Escort round 2

**Can one more order change the result?** This time the Dutch break off after six seconds without a fresh threat. They respond to a sloop bearing down on them as well as a shot. The lower panel reports the last volley and who has an opening. The captain controls time throughout.

| The first round | The revised opening |
| --- | --- |
| ![The old shore battery had guns but did not fire.](blockade/escort-1/start.webp) | ![Warehouses line the quay. The panel names the blockade and the cargo.](blockade/escort-2/start.webp) |
| ![At sea Space fires the starboard guns when they bear.](blockade/escort-2/ready.webp) | ![Paused on the same frame, only Resume advertises Space.](blockade/escort-2/paused.webp) |

At 14.5 seconds the captain fires the starboard guns. The brig responds to the shot and then returns to Cordelia. Keeping the original course costs her all 13 crates.

| The first exchange | Stay on course |
| --- | --- |
| ![The brig fights the sloop. The report stays below the action.](blockade/escort-2/defense.webp) | ![The Dutch get the shipment after one broadside.](blockade/escort-2/seized.webp) |

The two runs below share the same first volley and the same turn to port. By 27 seconds, the Dutch are seizing the cargo and the port guns bear. The sloop’s starboard guns are still loading. In one run the captain holds fire. In the other, the port guns fire.

| The same approach | Hold fire |
| --- | --- |
| ![The port battery bears during the seizure.](blockade/escort-2/second.webp) | ![The turn alone leaves the Dutch in possession of all 13 crates.](blockade/escort-2/caught.webp) |

| Fire the port guns | Watch from the sloop |
| --- | --- |
| ![The second broadside interrupts the seizure. The red arrow switches back to the player.](blockade/escort-2/rescue.webp) | ![The captain furled sails and chose four times speed. The brig turns back again.](blockade/escort-2/arrival.webp) |

![Cordelia unloads all 13 crates. The captain spent six rounds and has 44 percent hull left.](blockade/escort-2/landed.webp)

**A second route remains open.** The player can also threaten a close pass under sail. The outcome varies with course and timing. A well-timed single volley can still suffice, and a passing threat can end too early.

| A different approach | No ammunition spent |
| --- | --- |
| ![A course set by clicking on the sea pulls the brig off station.](blockade/escort-2/pass.webp) | ![The merchant unloads without the player firing.](blockade/escort-2/cover.webp) |

A scripted desktop replay used keyboard and pointer orders. It checked that the market stayed unchanged during the seizure and gained 13 crates at the exchange. Both combatants stayed afloat and the captain spent six rounds. The capture run produced 15 scenes. All 53 focused tests passed.

**Astra voted 9/10.** The second decision mattered, the brig had a reason to return and the captain controlled the pace. The previous volley’s hit count was still on screen when the next broadside fired.

**Opus voted 8/10.** The gunnery worked, but the successful close pass above took just one click before sailing. The Dutch stayed occupied even as the sloop sailed away. Cordelia got through and the sloop kept 90 percent hull. The reviewer asked for a comparison with a second turn and a view of the intervening chase.

### Escort round 3

**What keeps the brig occupied?** The Dutch now judge where the sloop is heading even at close quarters. A sloop passing astern no longer renews the threat just by being nearby. The Dutch can still fight off an approaching ship or answer a broadside. They turn back after six seconds without a fresh threat.

![At 16 seconds both captains have made the same opening click. The sloop is on a course of 105 degrees.](blockade/escort-3/approach.webp)

Both runs start on the course that won round 2. At 16 seconds one captain holds course and the other turns towards the brig. Neither fires. The first pair shows the same instant six seconds later.

| Hold course | Turn towards the brig |
| --- | --- |
| ![The brig starts to seize the cargo. The starboard guns still bear.](blockade/escort-3/pass.webp) | ![The Dutch remain engaged with the sloop. Cordelia is still moving.](blockade/escort-3/turn.webp) |
| ![The old single order now loses all 13 crates.](blockade/escort-3/miss.webp) | ![At 33 seconds the brig turns back, with the sloop in the way.](blockade/escort-3/duck.webp) |

| The chase at 48.5 seconds | The cost at the quay |
| --- | --- |
| ![Cordelia has pulled ahead. The sloop has taken a second broadside.](blockade/escort-3/clear.webp) | ![All 13 crates landed. The captain spent no rounds and has 53 percent hull left.](blockade/escort-3/cover.webp) |

This comparison tests a specific opening. The brig reacts to the ships and guns. It does not count orders. Other opening courses can still succeed without another turn. In a separate heading sweep, steering at 135 degrees got the cargo through with only 15 percent hull left.

| The second broadside | The report after landing |
| --- | --- |
| ![The lower panel identifies the volley in flight and says the brig can turn back.](blockade/escort-3/rescue.webp) | ![The report and the ship panel both show 95 percent sails.](blockade/escort-3/landed.webp) |

The desktop capture recorded 20 scenes. The keyboard and mouse replays and all 53 focused tests passed. The two gunnery runs still diverge at the second broadside. The ammunition check compares the hold with the actual shots spent so a change to the battery size need not change the test.

**Astra voted 9/10.** The opening made it possible to choose a plan independently. The paired replays showed that a turn or a second battery can save the cargo. The reviewer wanted a cue beside the speed when the sloop stalls in the wind.

**Opus voted 9/10.** The brig had a reason to engage and a reason to leave. Even while the seizure was underway, the starboard guns still offered a way out. The reviewer noted the quiet finish of the run without gunfire, the lingering hit report and the unexplained green stern arc.

**Next playtest.** Both reviewers assessed the same screenshots, code and scripted replays. Neither played live. Run `make play-escort` before reading the walkthrough. Check whether the player notices the brig turning back in time to respond. On the route without gunfire the sloop ends up 30 degrees off the wind, inside its 32-degree no-go zone. Can the player tell why full sail gives so little speed?

**Verification.** `make` and `make test` passed with 1,056 tests passing and 13 skipped. Both reviewers would keep the paired replays and cargo checks. They noted that the fixed timing of the failed interception may need adjusting if ship handling changes.

### First tactical playtest

The owner lost every run. Steering towards the brig seemed impossible, and even a shot appeared to do nothing. The council’s two successful replays had hidden how much depended on timing. This revision follows the live playtest and has no council score.

**What happened?** In the previous opening, the captain could turn straight into the wind. Even without touching the helm, the sloop briefly drew the brig’s attention. A shot at the first opportunity extended the same short diversion. On the original course the Dutch took the cargo at 27.25 seconds without a shot and 28.75 seconds with one. Both results looked much the same.

| The earlier opening | The new opening |
| --- | --- |
| ![The sloop is two lengths ahead. The wind blows away from the brig.](blockade/escort-2/start.webp) | ![The sloop starts abreast of Cordelia. The wind blows towards the Dutch.](blockade/escort-playtest/start.webp) |
| ![Full sail used to leave the sloop almost motionless on the way across.](blockade/escort-3/duck.webp) | ![The label warns when the ordered course points into the wind, even while paused.](blockade/escort-playtest/wind.webp) |

**Hold course and fire.** On this heading the starboard guns bear from 20 seconds until the seizure ends at 29.75 seconds. The Dutch now commit to defence for twelve seconds after a broadside or hit while the sloop remains in range. Sailing close still threatens them for six seconds. The new approach leaves the Dutch focused on Cordelia until the captain acts.

| Wait for the Dutch | Hold fire |
| --- | --- |
| ![The starboard battery bears.](blockade/escort-playtest/ready.webp) | ![The Dutch take all 13 crates.](blockade/escort-playtest/seized.webp) |

| At 27 seconds | Less than a second later |
| --- | --- |
| ![The brig is two thirds of the way through the seizure. The starboard guns bear.](blockade/escort-playtest/search.webp) | ![The broadside breaks up the seizure immediately. The arrow now points at the sloop.](blockade/escort-playtest/broadside.webp) |

| The brig fights | Cordelia gets away |
| --- | --- |
| ![The panel gives the result of the volley.](blockade/escort-playtest/defense.webp) | ![The brig turns back, but Cordelia has pulled ahead.](blockade/escort-playtest/return.webp) |
| ![The captain is heading for the beach while Cordelia approaches the quay.](blockade/escort-playtest/arrival.webp) | ![All 13 crates landed. The captain spent three rounds and kept 75 percent hull.](blockade/escort-playtest/landed.webp) |

**Close under sail instead.** In this run the captain clicked the approaching brig at 15 seconds. The sloop crossed the Dutch captain’s path under full sail. She took more damage but never fired.

| Draw the brig off | Make room for Cordelia |
| --- | --- |
| ![The sloop bears down on the brig.](blockade/escort-playtest/turn.webp) | ![The sloop makes seven knots across the path of the Dutch.](blockade/escort-playtest/pass.webp) |
| ![Cordelia slips ahead while the brig turns.](blockade/escort-playtest/clear.webp) | ![The sloop spent no rounds and kept 60 percent hull.](blockade/escort-playtest/cover.webp) |

**How forgiving is the opening?** A temporary replay repeated the same save at quarter-second intervals. Each run gave just one order after starting. Firing from 20 through 29.5 seconds saved the shipment in 38 of 39 runs. At 28 seconds the shot broke the seizure but the brig caught up again. Clicking the brig from 8 through 19.75 seconds worked in 44 of 48 runs. The other four ended in two seizures and two retreats. These counts describe the timing of this particular opening. They do not predict how often players will win.

**What to watch next.** A well-placed broadside can now be enough. In the illustrated run the sloop continued straight onto the shore while Cordelia finished the crossing. The captain can turn away, shorten sail or choose faster time. Check whether a player can see the moment the diversion works and whether the rest of the passage holds their interest.

**Verification.** All 53 focused tests passed. The desktop replay captured 14 frames with the new wind and both approaches. `make` and `make test` passed with 1,056 tests passing and 13 skipped. The [replay test](../../../internal/game/escort_test.go) checks the brig’s target and the cleared seizure on the first step after firing, then checks the transfer at the quay.

### Second tactical playtest

The owner confirmed that they drew the brig off and got Cordelia through on the revised build at `0d85c8a2`. In the [first playtest](#first-tactical-playtest), every attempt had ended in a seizure. Keep the new starting positions and wind. The owner did not say which manoeuvre worked or how the rest of the crossing felt.

The screenshots above are from scripted replays. The live result confirms that the diversion worked in the temporary trial. The [next step](wp-8-patrol.md#next-playable-step) is to carry a fight with the actual patrol back into a career.

### The search and the statement

The newer patrol rules broke the voyage that earns Cordelia’s statement. When both ships were equally close, the brig abandoned the captain’s confirmed offer of three crates to chase Cordelia’s thirteen. The player had already struck sail and was waiting for the search.

**Try the crossing.** Run `go run . -trial docs/plan/evidence/wp-8-runner.sav`. Press **Space** and wait for the brig to turn towards you. Offer your cargo with **3**, then confirm with **Space**. Resume at the inspection and watch Cordelia reach the quay. Compare sailing straight on without making an offer. In that run the brig takes Cordelia’s shipment.

| Offer your cargo | Clear the way |
| --- | --- |
| ![The captain can offer three crates or cancel before surrendering.](blockade/testimony-offer.webp) | ![The brig heads home with three crates. Cordelia still carries all thirteen.](blockade/testimony-receipt.webp) |

Inside the patrol area, the brig now accepts a surrender when it has already turned towards the captain and the merchant is no closer. A merchant already alongside the brig still takes priority. The crew must reach the captain’s ship to take the cargo. A search can earn a receipt. Cordelia can offer a statement only after unloading.

**Check the evidence.** The [diplomacy replay](career-diplomacy.md#cordelias-statement) runs the crossing before the May talks. The rebuilt [trial](cf-4-witness.sav) starts at Port Indigo. Press **G** to see the log, then close it and press **Enter** and **F** to see both offers at the Port Office. The standalone `make play-escort` battle still uses a disposable trial.

![The captain’s log shows the surrender, receipt, successful delivery and statement.](cf-4-witness-log.webp)

**Integration checks.** All 88 focused tests passed, including the original merchant testimony replay and both tactical approaches. `make` and `make test` passed with 1,082 tests passing and 15 skipped. A 1280 × 800 capture showed the full delivery entry and both choices at the Port Office. Comparing the rebuilt voyage with the previous trial found only two changed log messages in the voyage data.

## Battle camera

Run `make play-escort`. The captain can see the wind, the retreat line and the route into Port Indigo before the first order. Press **Space** to sail. The ordinary battle camera follows the sloop and the brig as they close. The lower-right panel keeps reporting what the brig is doing.

| Before sailing | Starboard guns in range |
| --- | --- |
| ![The opening view shows the three ships, the quay and the retreat line.](blockade/escort-camera/start.webp) | ![The camera has closed in on the ships. The white arrow shows the direction to Port Indigo.](blockade/escort-camera/ready.webp) |

### The same manoeuvres at two scales

| Previous fixed view | Battle camera |
| --- | --- |
| ![The old view of the broadside kept the harbour on screen.](blockade/escort-playtest/broadside.webp) | ![The sloop fires chain across the gap. The brig breaks off the seizure.](blockade/escort-camera/broadside.webp) |
| ![The old view of the close pass showed the whole crossing.](blockade/escort-playtest/pass.webp) | ![The brig turns to fight the sloop. Cordelia slips past on the far side.](blockade/escort-camera/pass.webp) |

### Where did Cordelia go?

In this replay the captain clicked the brig 17 seconds into the crossing. Later both Cordelia and the quay went out of view to the north-east. The gold arrow showed Cordelia 4.6 lengths from the sloop. The white arrow put the quay 6.4 lengths away. The lookout reported that Cordelia had just 1.9 lengths left to sail.

| Following the fight | The same instant after pressing **P** and **V** |
| --- | --- |
| ![Two arrows beneath the controls point towards Cordelia and Port Indigo.](blockade/escort-camera/bearing.webp) | ![The wide view reveals Cordelia almost at the pier and the brig well behind.](blockade/escort-camera/overview.webp) |

**V** changes the view without changing the course, speed or pause state. The overview stays wide until you switch back. With reduced motion enabled the camera cuts between views.

| The broadside buys time | The captain holds fire and sails straight on |
| --- | --- |
| ![The port received 13 crates. The captain fired three rounds.](blockade/escort-camera/landed.webp) | ![The brig took all 13 crates and the port received none.](blockade/escort-camera/seized.webp) |

The [desktop replay](../../../internal/game/line_capture_test.go) captured 16 frames. The [camera test](../../../internal/game/escort_test.go) checks the opening, close approach, pointer and keyboard controls, pause and reduced motion. This camera change applies to the standalone trial. It has no new council score.

**Verification.** All 35 focused tests passed. `make` and `make test` passed with 1,088 tests passing and 15 skipped.

## Did the brig hit us?

The captain could hardly tell when the sloop took a hit. The brig can fire at the sloop while heading for Cordelia. The escort hid the usual battle captions and showed a gunnery report only while the brig was fighting the captain. A return volley could also replace the report of the captain’s own shots.

**Try it.** Run `make play-escort`, press **Space** once and hold course. At normal speed the brig fires about 20 seconds in. Five of six shots strike the sloop about a second and a half later. The hull falls from 100% to 75%. The crew can still fire the starboard guns to save Cordelia.

| The brig opens fire | The broadside strikes |
| --- | --- |
| ![The lower-right panel warns that the brig has fired while pursuing Cordelia.](blockade/escort-hit/ready.webp) | ![A red ring marks the sloop. The hull drops from 100% to 75% and the seizure is underway.](blockade/escort-hit/hit.webp) |

**Return fire.** On the next run, fire as the starboard guns first bear. When both volleys land together, the lower-right panel shows both results. The damage label and incoming report stay visible for five seconds of unpaused play, even at four times speed. The final report totals the hits taken over the crossing.

| Simultaneous broadsides | A close pass without firing |
| --- | --- |
| ![Three shots hit the brig’s rigging. Four of its six shots hit the sloop.](blockade/escort-hit/exchange.webp) | ![Cordelia delivers the cargo. The sloop takes eight hits and finishes with 60% hull.](blockade/escort-hit/cover.webp) |

**Replay check.** A temporary test replayed the same save 88 times. One run held course, 39 fired once from 20 to 29.5 seconds, and 48 turned towards the brig from 8 to 19.75 seconds. The orders varied by a quarter second. Every run took at least one hit. In 36 of those runs the brig was pursuing Cordelia at every impact, so the old panel missed all incoming hits. These are repeatable timings for this save. They do not measure a random player’s chances or establish what happened on the owner’s run.

The [replay test](../../../internal/game/escort_test.go) checks the passing broadside, simultaneous impacts, the result and retry. The change leaves accuracy, damage and steering alone.

**Verification.** All 59 focused tests passed. The desktop replay captured 18 frames. `make` and `make test` passed with 1,088 tests passing and 15 skipped.

## After the crossing

*This earlier playtest used retreat lines after delivery and a staged deck victory. See [the new replay](#variation-round-2) for the current escape and boarding rules.*

The owner got Cordelia to safety while the brig was still in reach. The result screen cut the fight short. Now the lower-right panel turns green when the quay receives the cargo. You keep the helm. If you were sailing at four times speed, the game returns to normal speed.

| Before, the close pass ended here | Now, the brig is still fighting |
| --- | --- |
| ![The result screen interrupts the battle as Cordelia unloads.](blockade/escort-hit/cover.webp) | ![The green panel confirms that Port Indigo received 13 crates. The captain can still steer.](blockade/escort-aftermath/safe.webp) |

**Try the close pass.** Run `make play-escort`, press **Space** and click the approaching brig about 15 seconds into the run. Hold fire. When Cordelia is safe, staying on that course takes the sloop across the southern retreat line in about 14 seconds. Turn back towards the brig to keep fighting. Even if you lose the sloop, the 13 crates stay in Port Indigo.

| Turn back towards the brig | Hold course and break away |
| --- | --- |
| ![The sloop closes on the brig again with the delivery confirmed.](blockade/escort-aftermath/fight.webp) | ![The sloop broke away. Cordelia delivered 13 crates.](blockade/escort-aftermath/cover.webp) |

**Try a passing broadside.** Hold the opening course and fire as the brig searches Cordelia. In this replay the ships were already 10.1 lengths apart when Cordelia unloaded. With no shots in flight and the brig beyond the 7.5-length escape range, the crossing ended immediately.

| Surrender after a successful escort | Finish with the brig already far astern |
| --- | --- |
| ![The sloop surrendered, but the port kept the shipment.](blockade/escort-aftermath/yield.webp) | ![The delivery ends the encounter because the ships are already clear.](blockade/escort-aftermath/landed.webp) |

### Can we take the cargo back?

Leave the brig alone and she seizes Cordelia’s cargo. Her crew spends 12 seconds stowing it, then sails west at half sail for 24 seconds before setting full sail. She can fire on a pursuer. Sinking her costs the shipment.

| The Dutch stow the crates | The sloop gives chase |
| --- | --- |
| ![Cordelia sails on empty as the brig takes the cargo.](blockade/escort-aftermath/seized.webp) | ![The captain prepares to board while closing on the brig.](blockade/escort-aftermath/pursue.webp) |

The [replay](../../../internal/game/escort_test.go) steered southwest when the seizure finished, then west alongside the brig and ordered **B** to board. The ships grappled and opened the deck fight through normal play. The test supplied a winning deck result to check the transfer. The sloop’s hold gained 13 crates. Port Indigo received none.

| The crew reaches the brig’s deck | The captain wins the staged deck fight |
| --- | --- |
| ![The boarding party is ready to fight on deck.](blockade/escort-aftermath/deck.webp) | ![The result distinguishes recovered crates from a delivery.](blockade/escort-aftermath/recover.webp) |

![If you let the brig go, she escapes with the cargo.](blockade/escort-aftermath/away.webp)

**Next playtest.** Does the close pass give you enough time to decide whether to turn back? Can you catch the laden brig by watching her sails? This trial has no new council vote.

**Verification.** All 76 focused tests passed. The desktop replay captured 25 frames. `make` and `make test` passed with 1,090 tests passing and 15 skipped.

## Escort variation council

**Both reviewers voted 9/10 in [round 5](#variation-round-5) and recommended a human playtest.** The three approaches use different entry positions, wind, coastlines and berths at the same town. They are authored for this trial. A future voyage encounter will need to read these conditions from the world.

| Reviewer | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 |
| --- | --- | --- | --- | --- | --- |
| GPT-6.3 Astra | 7.5/10 | 8.5/10 | 9/10 | 9/10 | 9/10 |
| Claude Opus 5.6 | 7/10 | 8/10 | 8.5/10 | 8/10 | 9/10 |

### Variation round 1

Both reviewers found the delivery and combat outcomes clear. Both identified the same problem with replaying the crossing. Every run opens with the same wind, straight coast and starboard shot. Opus tested 40 seeds with a captain who held course and fired whenever the guns bore. Cordelia delivered on all 40. She delivered on none of the 40 runs without fire. These were scripted runs.

| The lookout recommends the shot | A nearby fight can end at the retreat line |
| --- | --- |
| ![The sloop can fire on the brig while holding course.](blockade/escort-hit/ready.webp) | ![The panel confirms delivery and the retreat line still cuts across the fight.](blockade/escort-aftermath/safe.webp) |

Astra flagged the brig’s fixed westward escape and the risk of losing a boarding attempt at the boundary. Opus asked for proof that a captain could win the deck fight. Both recommended letting the player read the situation from the ships and the wind. The next comparison keeps this crossing as a control.

### Variation round 2

Run `make play-escort`. At the opening or the result, press **N** for the next approach. **R** retries the current one. The three approaches use the same captain, merchant, shipment and town. Each stages a different entry, wind, shoreline and berth. They are repeatable trials. Using the voyage’s actual position, chart and weather remains a separate integration step.

| The original roadstead | A southern approach to the north quay |
| --- | --- |
| ![Cordelia starts abreast of the sloop. The wind favours a starboard shot.](blockade/escort-variation/open.webp) | ![The sloop enters from the south. A shoal separates her from the brig.](blockade/escort-variation/shoal.webp) |
| ![Holding the opening course at the shoal leaves Cordelia empty.](blockade/escort-variation/shoal-miss.webp) | ![Turning towards the brig takes the sloop over the shoal and pulls the Dutch off the merchant.](blockade/escort-variation/shoal-turn.webp) |
| ![After a turn the port battery bears. The sloop fires chain across the shoal.](blockade/escort-variation/shoal-guns.webp) | ![A close pass alone gets the shipment through. Crossing the shoal costs a point of hull.](blockade/escort-variation/shoal-out.webp) |

| A strong wind off the headland | Intercepting early |
| --- | --- |
| ![The sloop enters astern and to the north of Cordelia. The headland juts across the sloop’s opening course.](blockade/escort-variation/point.webp) | ![The brig turns while Cordelia runs south of the headland.](blockade/escort-variation/point-turn.webp) |
| ![A later turn and a starboard broadside can still save the shipment.](blockade/escort-variation/point-fire.webp) | ![The early interception succeeds. Holding that course puts the sloop against the shore.](blockade/escort-variation/point-out.webp) |

#### Which plans travel well?

A temporary rules probe ran 40 combat seeds per approach and plan. These counts measure Cordelia reaching the quay with cargo. The probe stopped at delivery, seizure, battle end or 150 seconds. The [desktop tests](../../../internal/game/escort_test.go) separately check actual market stock. A turn means steering once towards the brig’s position at that instant and holding fire. The timings are samples from the probe. They are not deadlines.

| Plan | Roadstead | Shoal | Headland |
| --- | ---: | ---: | ---: |
| Hold course without firing | 0/40 | 0/40 | 0/40 |
| Hold course and fire whenever a battery bears | 40/40 | 0/40 | 0/40 |
| Turn at the start | 0/40 | 0/40 | 40/40 |
| Turn after 10 seconds | 40/40 | 40/40 | 0/40 |
| Turn after 20 seconds | 40/40 | 40/40 | 0/40 |
| Turn after 25 seconds | 0/40 | 40/40 | 0/40 |

A separate desktop run at the headland turned after ten seconds and fired when the starboard guns bore. Cordelia got through. The firing arcs and lookout now leave the decision to you.

#### The brig can choose her escape

Only the approach has retreat lines. After delivery or seizure, the ordinary battle rules decide when the ships lose contact. When you draw away from the harbour, a brig outside close fighting range can abandon pursuit. The control run took about a minute from unloading to separation at normal speed. Use **F** to accelerate. The brig with a captured cargo chooses a course using the wind, coast and your position.

| The fight continues with no retreat line | The brig gives up the pursuit |
| --- | --- |
| ![The lookout confirms delivery while the brig remains in range.](blockade/escort-variation/safe.webp) | ![The result offers the same crossing or the next approach.](blockade/escort-variation/cover.webp) |
| ![The sloop turns south and then southwest to intercept the departing brig.](blockade/escort-variation/pursue.webp) | ![The captain crosses the left plank and parries a blow.](blockade/escort-variation/deck-fight.webp) |

![Winning the fight puts the 13 crates in the sloop’s hold. Port Indigo received none.](blockade/escort-variation/recover.webp)

The recovery replay now uses movement, strikes and timed parries all the way through the deck fight. It beat the opposing captain with four hands against nine. It demonstrates a possible win with precise timing. A person still needs to judge the difficulty.

**Verification.** All 77 focused tests passed. The desktop capture run produced 40 frames. `make` and `make test` passed with 1,091 tests passing and 15 skipped.

**Round 2 votes.** Astra flagged the retreat boundary outside the overview, the boarding prompt recommending grape shot, and gunfire taking credit for a diversion already underway. Opus found a missing comparison. Turning straight at the brig and firing whenever the guns bore delivered 40 times in 40 combat seeds at every berth. I reproduced that result. The shoal barely slowed this plan, and a close chase could carry the patrol far out to sea while it still claimed to be fighting.

### Variation round 3

**Run `make play-escort`.** Press **N** once for the shoal or twice for the headland. **R** retries the same approach. These are three authored views of Port Indigo. The game still uses the original trial’s captain, trader and market. The live voyage’s geography and weather are future work.

#### What the shoal costs

The sloop now comes up from the south in a wind blowing north-northeast. The patch of pale water slows her just as the brig cuts across her bow. Steering at the brig’s starting position leaves the sloop chasing a ship that has already turned. You can steer to meet her or let her cross your battery.

| Opening | Press **V** at sea |
| --- | --- |
| ![The shoal lies across the bow and the lookout reports the loss of speed.](blockade/escort-shoal/shoal.webp) | ![The entire approach fits between the north, south and west retreat lines.](blockade/escort-shoal/shoal-wide.webp) |
| ![The sloop turns straight at the brig. Three hits land after she turns to fight.](blockade/escort-shoal/shoal-turn.webp) | ![The Dutch return to Cordelia and take the crates while the sloop sails on.](blockade/escort-shoal/shoal-taken.webp) |
| ![The captain sails northeast and lets the brig cross the port battery. Gunfire draws her away.](blockade/escort-shoal/shoal-guns.webp) | ![The port receives all 13 crates. The sloop finishes with 99 percent hull in this replay.](blockade/escort-shoal/shoal-out.webp) |

#### Turn and fire

This time each pilot fires whenever a battery bears. Every cell shows deliveries out of 40 combat seeds and the mean hull remaining **at delivery**, rounded to the nearest percent. A dash means no ship delivered. These are repeatable rules simulations. The screenshots use the desktop trial, which has its own fixed seed.

| One helm order, then hold course | Roadstead | Shoal | Headland |
| --- | --- | --- | --- |
| Keep the opening heading | 40/40 · 87% | 0/40 · — | 0/40 · — |
| Turn at the brig immediately | 40/40 · 80% | 0/40 · — | 40/40 · 95% |
| Turn at the brig after 5 seconds | 40/40 · 83% | 0/40 · — | 40/40 · 97% |
| Turn at the brig after 10 seconds | 40/40 · 79% | 19/40 · 90% | 40/40 · 98% |
| Turn at the brig after 15 seconds | 38/40 · 84% | 0/40 · — | 40/40 · 96% |
| Turn at the brig after 20 seconds | 40/40 · 87% | 0/40 · — | 0/40 · — |
| Steer northeast immediately | 0/40 · — | 40/40 · 96% | 0/40 · — |
| Steer north immediately | 0/40 · — | 40/40 · 66% | 0/40 · — |

**Control run.** With only the shoal changed to deep water, the immediate turn at the brig succeeded 23 times. With the shoal present it succeeded zero times. The Dutch seized 22 shipments and 18 runs ended or reached the 150-second limit without either outcome. A failed delivery does not always mean seizure. A captain can also leave the crossing.

**Room to react.** At the shoal, separate turns north after 2.5, 5, 7.5 and 10 seconds each delivered in all 40 runs. The crew can take more damage on this course. Those timings sample a window a captain can use while reading the water.

#### When the fight changes

The brig withdraws once she is more than 12 lengths from the quay, even if a pursuing captain is close on her stern. In the replay below the gap is just 1.3 lengths. You can still pursue, board or sail away. A sustained pursuit can last several minutes.

| The patrol breaks off at close range | The boarding party weighs the odds |
| --- | --- |
| ![The label changes to Withdrawing while the sloop remains close enough to try the hooks.](blockade/escort-shoal/shoal-chase.webp) | ![The crew reports that the opposing party is stronger. The captain decides how to proceed.](blockade/escort-shoal/pursue.webp) |

![Off the headland the sloop fires after the brig has already turned. The lookout keeps the original explanation and reports the shot separately.](blockade/escort-shoal/point-fire.webp)

The boarding replay still proves one recovery in open water. The difficulty of recovering the cargo at the other two berths needs human playtesting.

**Verification.** All 77 focused tests passed. The desktop replay produced 46 frames. `make` and `make test` passed with 1,091 tests passing and 15 skipped.

**Round 3 votes.** Astra accepted the different routes and the clearer decisions after delivery. Opus found that a captain who repeatedly steered towards the brig could keep her away on all three approaches without ever firing. The old rule treated a bow pointing at her four lengths away as a fresh boarding threat on every step. The single-turn table above missed this.

### Variation round 4

Run `make play-escort`. At the opening or result, press **N** to change approaches. **R** retries the same passage. The brig now waits until a sloop bearing down on her comes within two lengths. Hooks reach 1.35 lengths. At longer range, a broadside can still make her break off the seizure.

#### What happens if you keep steering at the brig?

The pilot turns towards the brig’s current position at regular intervals. I ran each route with 40 combat seeds twice, once holding fire and once firing whenever the guns bore. Each cell gives **deliveries holding fire / deliveries firing when possible**, followed by mean hull remaining on delivery. The hull means agreed to one decimal place in the two runs. A dash means no deliveries.

| First turn and interval | Roadstead | Shoal | Headland |
| --- | --- | --- | --- |
| Immediately, every 3 seconds | 40 / 40 · 66.9% | 40 / 40 · 96.5% | 29 / 29 · 96.7% |
| After 5 seconds, every 3 seconds | 40 / 40 · 34.0% | 24 / 24 · 98.2% | 0 / 0 · — |
| After 10 seconds, every 3 seconds | 40 / 40 · 38.6% | 0 / 0 · — | 0 / 0 · — |
| Immediately, every 5 seconds | 40 / 40 · 100% | 18 / 18 · 93.4% | 29 / 29 · 96.7% |
| After 5 seconds, every 5 seconds | 40 / 40 · 42.6% | 40 / 40 · 96.5% | 0 / 0 · — |
| After 10 seconds, every 5 seconds | 40 / 40 · 66.4% | 0 / 0 · — | 0 / 0 · — |

**Where the missing cargo went.** At the shoal, the two partial results above came from 16 and 22 retreats respectively. The brig seized none of those shipments. All other missing deliveries in this table were seizures, including 11 in each immediate pursuit off the headland. These counts apply to each firing policy separately.

**Why the firing columns match.** A sloop pointing her bow straight at the brig rarely brings a battery to bear. In the first row the guns never bore on any approach. The early pursuit is still effective, especially in open water. Waiting five seconds costs roughly a third of the hull there and lets the Dutch finish the seizure at the headland.

**Giving the guns room.** The same rules probe steered once and fired when a battery bore. At the shoal, a 40° course taken at the start, 2.5 seconds or 5 seconds gave 40 deliveries in each set with about 96% hull. At the headland one tap to starboard at the start delivered 40 times with about 97% hull. Turning to 115° after 5, 7.5 or 10 seconds delivered 39, 39 and 40 times respectively. These are sample approaches. The player can set the helm while paused.

These are simulations of the same three authored approaches. Human timing and recovery after a seizure still need a playtest. Integrating a voyage’s actual entry, town, chart and wind remains separate work.

#### The same ships, different decisions

| Keep steering at the brig off the headland | Too late to stop the seizure |
| --- | --- |
| ![The captain has been steering at the brig every three seconds. She keeps searching while both batteries face away.](blockade/escort-intercept/point-reaim.webp) | ![The Dutch have the 13 crates. The sloop arrives in time to give chase.](blockade/escort-intercept/point-seized.webp) |
| ![The captain turns to starboard once and the starboard guns interrupt the seizure.](blockade/escort-intercept/point-fire.webp) | ![The brig withdraws. All 13 crates reach the quay. Holding the firing course has put the sloop against shore.](blockade/escort-intercept/point-out.webp) |

| Port guns across the shoal | The cost of the crossing |
| --- | --- |
| ![The sloop fires to port across the shallows.](blockade/escort-intercept/shoal-guns.webp) | ![The port receives the shipment. The sloop spends three rounds and one point of hull.](blockade/escort-intercept/shoal-out.webp) |
| ![In the roadstead a close pass under sail turns the brig away without a shot.](blockade/escort-intercept/pass.webp) | ![The lookout confirms delivery while the brig begins to withdraw. The sloop can still pursue.](blockade/escort-intercept/safe.webp) |

**Verification.** All 77 focused tests passed. `make` and `make test` passed with 1,091 tests passing and 15 skipped. The desktop replay produced 41 frames. The display was asleep, so the capture build used a temporary copy of Ebitengine that included sleeping monitors in display discovery. The game, tests and project dependencies used the regular build.

**Round 4 votes.** Astra accepted the different approaches and recommended human playtesting. Opus found a pursuit where both ships sailed over the retreat line while the brig was fighting the player. The game reported that the brig held the passage, even though Cordelia was about to dock.

### Variation round 5

Run `make play-escort`, press **N** twice for the headland and **Space** to sail. Click the brig straight away and keep clicking her every three seconds. Hold fire. **V** shows the whole harbour, even when the fight has moved beyond the retreat line.

#### Same helm orders, two seconds from the quay

The retreat lines now disappear while the brig fights you. They return if she turns back towards Cordelia before the crossing ends. Crossing a marked line while disengaged still ends the escort. Once the cargo lands or is seized, the two armed ships use ordinary battle rules.

| Before, 61 seconds into the run | After, at the same instant |
| --- | --- |
| ![The game calls a retreat with the Dutch brig still just ahead of the sloop.](blockade/escort-retreat/before.webp) | ![The lookout reports that the brig is fighting us. The two ships are 1.6 lengths apart.](blockade/escort-retreat/point-stern.webp) |
| **The overview at 61 seconds** | **The battle at 63 seconds** |
| ![Cordelia has nearly reached the quay while the brig and sloop are fighting south of the headland.](blockade/escort-retreat/point-wide.webp) | ![Port Indigo received 13 crates. The brig is still fighting us.](blockade/escort-retreat/point-stern-land.webp) |

At step 244, Cordelia was 1.51 lengths from the quay and had unloaded nothing. By step 252 she had delivered 13 crates. The fight continued. The desktop replay uses clicks at screen coordinates, so its headings differ slightly from the exact bearings in the simulations below.

#### How often did the line end a fight?

Each cell gives **deliveries / seizures / retreats** in 40 combat seeds. The pilot kept turning to the brig’s exact bearing. Holding fire and firing whenever a battery bore produced identical counts. Human players may find different routes.

| Entry and steering | Before | After |
| --- | --- | --- |
| Shoal, after 5 seconds and every 3 seconds | 24 / 0 / 16 | 40 / 0 / 0 |
| Shoal, immediately and every 5 seconds | 18 / 0 / 22 | 40 / 0 / 0 |
| Headland, immediately and every second | 10 / 11 / 19 | 29 / 11 / 0 |
| Headland, immediately and every 3 seconds | 29 / 11 / 0 | 29 / 11 / 0 |
| Roadstead, after 10 seconds and every 3 seconds | 40 / 0 / 0 | 40 / 0 / 0 |
| Shoal, after 10 seconds and every 3 seconds | 0 / 40 / 0 | 0 / 40 / 0 |
| Headland, after 10 seconds and every 3 seconds | 0 / 40 / 0 | 0 / 40 / 0 |

An early pursuit works reliably at the shoal. Waiting ten seconds costs the shipment there and off the headland. The same late pursuit still works in open water, where the sloop averages 39% hull at delivery.

| The lookout covered the port name | The bearing stays clear of the lookout |
| --- | --- |
| ![The panel obscures Port Indigo during a starboard broadside.](blockade/escort-intercept/point-fire.webp) | ![A bearing beside the action points to the quay during the same broadside.](blockade/escort-retreat/point-fire.webp) |

**Verification.** All 77 focused tests passed. `make` and `make test` passed with 1,091 tests passing and 15 skipped. The desktop replay produced 44 frames. Human timing and cargo recovery outside the roadstead still need a playtest.

#### Round 5 votes

Astra confirmed that the extra time for Cordelia to land preserved genuine seizures. Opus independently reproduced all seven pursuit results above and found no sudden retreats when the brig broke off in the runs sampled. Both reviewed the desktop replays of `db845c2e`. Neither played the encounter live.

Opus also compared three opening courses. I repeated each course over 40 seeds, firing whenever the guns bore and leaving the helm alone after the initial order. Each cell gives **deliveries / seizures / retreats**.

| Course | Roadstead | Shoal | Headland |
| --- | --- | --- | --- |
| 45° northeast | 0 / 40 / 0 | 40 / 0 / 0 | 0 / 0 / 40 |
| 90° east | 40 / 0 / 0 | 0 / 40 / 0 | 0 / 40 / 0 |
| 135° southeast | 1 / 0 / 39 | 0 / 40 / 0 | 40 / 0 / 0 |

**Next playtest.** Can a captain spot the short interception window at the headland without a hint? When the brig draws away, does “Fighting you” still describe what the captain sees? If the Dutch seize the cargo at the shoal or headland, is the chase worth pursuing?

Opus also flagged square edges on the overview coast and the retreat report saying the brig holds the passage even when Cordelia is close to port. An early departure leaves her eventual fate unknown.

## Taking the brig on defence

The owner beat the brig’s boarding party and its captain, then found both ships fighting again at sea. The first hooks decide which ship is defending, even when both captains give the order to board. Previously, every successful defence released the hooks. Defeating the enemy captain now leaves the planks in place for one last order.

| Before | After |
| --- | --- |
| ![The captain falls. The crew cuts the hooks and the only order returns to the duel.](blockade/escort-boarding/before-won.webp) | ![The brig has full hull and sails. The player can take the brig or cast off.](blockade/escort-boarding/won.webp) |
| ![The sloop is low on resolve. The crew asks whether to surrender immediately after winning on deck.](blockade/escort-boarding/before-taken.webp) | ![The player takes the brig. The battle ends with Cordelia’s delivery of 13 crates intact.](blockade/escort-boarding/taken.webp) |

**Desktop replay.** In the opening roadstead of `make play-escort`, the pilot clicked the brig after 11 seconds and held fire. Cordelia delivered 13 crates. When the Dutch gathered at the rail, the pilot pressed **B**. The Dutch hooked on first. Six hands helped the captain defend against eight boarders. After five parries and 18 seconds, Bess Flint fell. Three of our hands and seven of hers were wounded.

**Enter** takes the brig and ends the battle. **X** releases the hooks and returns to the paused fight. If the attacking captain is still standing when the minute runs out, the boarders withdraw with their ship.

The [escort replay](../../../internal/game/escort_test.go) checks the mouse and keyboard orders, a single delivery and the capture on replay. The [voyage test](../../../internal/game/raid_test.go) also verifies that a captured pirate ship gets a prize crew. The escort trial still resets on retry and adds nothing to a saved fleet.

**Verification.** All 42 focused tests passed. `make` and `make test` passed with 1,092 tests passing and 15 skipped. The screenshots use the same scripted approach and deck fight before and after the change.

## Voyage escort council

The first pair of changes brings the encounter onto the voyage map and builds the battle around the ships already there. The [second pair](#career-settlement-council) settles the fight in the career and checks what the merchant can testify to after landing.

**Current controls.** Use **C** to engage and **G** to read the log. See [round 2](#voyage-round-2) for the approach from further out.

| Council member | Voyage round 1 | Voyage round 2 |
| --- | --- | --- |
| Astra | 8/10 | 9/10 |
| Opus | 7/10 | 9/10 |

### Voyage round 1

The first build used **G** for **Engage the brig** in `make play-crossing`. **Space** sets sail, **V** changes the view and **P** pauses the action. Choose **Sail ahead** on the map to keep sailing without starting a battle. This round uses disposable voyage saves. The separate `make play-escort` trial still has its original three staged crossings.

![The Dutch brig, Cordelia and the captain on the voyage map with the new order above the ordinary sailing controls](blockade/voyage-1/map.webp)

**The same port from two directions.** The first picture uses the southern save above. The second uses `make play-runner`. The ships keep their positions and headings. Each tile spans four ship lengths. The shore, shallows and wind come from the voyage. The pier points out from town into a free berth chosen for the incoming merchant. The overview fits all three ships and the berth.

| Cordelia comes from the south | Cordelia comes from the north |
| --- | --- |
| ![Southern approach with the merchant and escort seaward of the brig](blockade/voyage-1/south.webp) | ![Northern approach with the brig between the two ships and the pier to the west](blockade/voyage-1/north.webp) |

**Two outcomes from the southern save.** I replayed the same opening through the normal helm and gun controls. As the Dutch came alongside, the starboard guns bore on the brig. Firing at that moment drew the brig off. I turned two points to starboard shortly afterwards. Cordelia sailed on and harbour boats took her the final tile against the wind. She remained vulnerable until she reached the berth.

| Sail straight on | Fire during the search |
| --- | --- |
| ![The brig begins the search while the starboard guns bear](blockade/voyage-1/search.webp) | ![The broadside is in flight and the Dutch turn to fight the captain](blockade/voyage-1/shot.webp) |
| ![The brig holds all 13 crates and the merchant is empty](blockade/voyage-1/seized.webp) | ![The merchant delivers 13 crates at the pier and the escort has 68 percent hull left](blockade/voyage-1/delivered.webp) |

The replay checks the market directly. Without intervention the brig seized 13 crates and the market received none. With cover, the stock rose by 13 at the berth. During development, a headwind stranded the merchant short of the pier and the new order displaced the usual resume action in the helm test. Both cases passed on replay after the fixes.

**Checks.** 70 focused tests passed. `make` passed and `make test` recorded 1,094 passes and 15 skips. The desktop capture harness replayed seven frames from map entry to the result. The northern save checks the opening geometry. The two cargo outcomes above were verified on the southern approach.

**Votes.** Astra gave 8/10 and Opus gave 7/10. Both flagged the conflict with the log and the distant approach. Opus also wanted time to give chase after a seizure and a retreat marker that stays clear of the orders. Both recommended keeping the two original replay tests.

### Voyage round 2

**Approach from the east.** In the first build, `make play-flank` offered battle at 23.3 lengths. I replayed the opening at full sail. Even heading straight west, I was still 7 lengths away when the brig took the cargo. Round shot reaches 6 and the loaded chain reaches 4.

Now choose **Sail ahead**. The brig closes on our larger load. At the first pause, choose **Engage the brig** or press **C**. The ships have closed to 8.9 lengths. **G** still opens the log. The game uses a three-tile engagement range on the map. It does not predict a win or move either ship into position.

| Out of reach | The brig turns towards us |
| --- | --- |
| ![The order is disabled while the brig is five tiles away](blockade/voyage-2/distant.webp) | ![Combat and log have separate keys at the first pause](blockade/voyage-2/closer.webp) |

**Keep the pursuit across the change of view.** Comparing the two screens revealed a second problem. The lookout reported that the Dutch had turned towards us. In battle the brig immediately switched targets. The patrol now continues that approach for six seconds before weighing the threat again. Leave it alone and it returns to its assignment.

![The opening view keeps the brig heading for the player. Cordelia is free to run towards the pier.](blockade/voyage-2/convoy.webp)

**Same course, different result.** Ten seconds into the fight I turned north, bringing the brig onto my port beam. I tried holding fire and then replayed the turn with one broadside while she was in range. Both times I took three hits. The cargo changed hands only on the silent run.

| Hold fire | Fire the port battery |
| --- | --- |
| ![The brig is stowing 13 crates while the captain can still give chase](blockade/voyage-2/convoy-chase.webp) | ![The port broadside draws the brig away from Cordelia](blockade/voyage-2/convoy-shot.webp) |
| ![The Dutch escaped with the shipment and the town received nothing](blockade/voyage-2/convoy-lost.webp) | ![Cordelia delivered 13 crates and the sloop has 85 percent hull left](blockade/voyage-2/convoy-landed.webp) |

The brig was 12.3 lengths away at seizure. Instead of ending immediately, the fight continued for nearly 18 seconds. The Dutch spent the first 12 seconds stowing the crates before the usual separation countdown. A closer escort can still fight for the cargo. In a separate simulation, a close pass after a single starboard turn drew the guard away without firing.

**Compare the openings.** The retreat boundary now appears only within one tile of the edge, with a clear spot for its label. The port bearing no longer covers a visible pier.

| Southern approach | Northern approach |
| --- | --- |
| ![The southern view leaves the course and order card clear](blockade/voyage-2/south.webp) | ![The northern view shows the coast without a gold ring crossing the land](blockade/voyage-2/north.webp) |

**Checks.** The desktop replay captured both cargo outcomes, the change of target and the two other approaches. I also opened and closed the log with **G** at the first pause before engaging with **C**. All 71 focused tests passed. `make` passed and `make test` recorded 1,095 passes and 15 skips. These replays still run on disposable saves until career settlement is in place.

**Votes.** Both reviewers approved the first pair at 9/10. Astra asked for a successful northern replay. Opus confirmed both cargo outcomes and pointed out that steering towards the brig alone would not hold its attention. The next build names firing and closing in as ways to keep her occupied.

## Career settlement council

| Council member | Settlement round 1 | Settlement round 2 | Settlement round 3 |
| --- | --- | --- | --- |
| Astra | 8/10 | 8/10 | **9/10** |
| Opus | 8/10 | 9/10 | **9/10** |

### Settlement round 1

Choose **Engage the brig** on a voyage when the merchant and patrol are in sight within engagement range. Disposable saves still work for comparisons. In both cases **Enter** after battle now leads back to the voyage or to the ships and crew affected by the fight. The staged practice fight in `make play-escort` still offers retries.

**From the north.** In `make play-runner`, choose **C** and then **Space**. Starting at 17 lengths, I held course for 20 seconds, turned three times to starboard and fired two broadsides. The Dutch hit us six times. The first frame below shows the second exchange and the next shows Cordelia making the quay. The fight was still live. A save at that point reopened the same encounter with all 13 crates still aboard and neither magazine charged.

| Under fire beside the pier | The merchant reaches safety |
| --- | --- |
| ![The brig responds to the second broadside while Cordelia approaches from the north](blockade/settlement-1/guns.webp) | ![Cordelia alongside while the two captains have yet to lose contact](blockade/settlement-1/quay.webp) |
| ![Delivery succeeded, the sloop has 68 percent hull and the statement is ready](blockade/settlement-1/north.webp) | ![The log names the delivery, port, statement and deadline for Spanish protection](blockade/settlement-1/log.webp) |

The voyage settles both ships together. The sloop spent six rounds. The surviving brig retained her identity, ammunition, 95 percent hull and 63 percent sails. The town received 13 crates once. **G** opens the log after **Enter** returns to sea. Sending the statement remains the captain’s choice at the Port Office.

**From the south.** In `make play-crossing`, I let the search finish. In one run I sailed on. In the next I furled my sails as the ships came alongside, ordered **B** for boarding and took the brig on deck. Neither run supplied Port Indigo.

| Let the shipment go | Take her back |
| --- | --- |
| ![The brig escaped with 13 crates, leaving nothing for the port](blockade/settlement-1/loss.webp) | ![The crew cross the planks to take the Dutch colours](blockade/settlement-1/deck.webp) |
| ![The capture report says exactly where the cargo went](blockade/settlement-1/prize.webp) | ![Orders for the captured Unicorn, with the ammunition crates aboard the prize](blockade/settlement-1/orders.webp) |

The captured brig became the **Unicorn**. Her 498 rounds comprise 13 sealed crates of 36 rounds and 30 left in her magazine. The flagship retained 108 rounds. **Enter** opened prize orders, including **Make flagship**. I verified the cargo and both magazines after a reload.

**Taking her on defence.** In `make play-flank`, sail ahead to the first pause and engage. I turned once to starboard after 15 seconds. The Dutch hooked first. Winning on deck let me take their ship before Cordelia reached port.

| The Dutch close on our sloop | Their captain falls on our deck |
| --- | --- |
| ![The lookout describes how to hold the brig’s attention](blockade/settlement-1/start.webp) | ![Defenders choose between taking the brig and casting off](blockade/settlement-1/choice.webp) |
| ![The brig has fallen, but Cordelia still has the cargo](blockade/settlement-1/clear.webp) | ![The log opened on 21 April records the capture, unloading and statement on 19 April](blockade/settlement-1/later.webp) |

At capture the statement was absent. A reload kept the protected shipment. The merchant completed her voyage while the crew patched up the ship. Her statement appeared when the port recorded that shipment. The protection applies only to that merchant, destination, cargo and leg during the blockade month.

**Checks.** All 73 focused tests passed. `make` passed and `make test` recorded 1,097 passes and 15 skips. The desktop capture harness produced the 12 frames above. Tests also replayed surrender, duplicate settlement, both days of recovery and loading older saves without the optional brig and shipment fields. All three approaches use Port Indigo. These checks do not establish balance for every port or flagship.

**Votes.** Astra and Opus each scored this round 8/10. Astra found that an open bounty on the merchant could prevent an immediate reload. Opus took a Dutch brig under a Dutch letter of marque and kept the letter. Both agreed that the statement appeared only after the merchant unloaded.

### Settlement round 2

**Before you fire.** I gave the captain a Dutch letter of marque in the southern replay. The orders card now warns that engaging the Dutch voids it. I chose **C**, let the brig seize the shipment, boarded and took her. The log records the loss of the letter, Cordelia’s loss of 13 crates and our capture of the brig.

| The cost of engaging | The captain’s log after taking the prize |
| --- | --- |
| ![The order warns that attacking the brig voids the Dutch letter of marque](blockade/settlement-2/letter.webp) | ![Read from the bottom up to see the letter voided, the seizure and the capture](blockade/settlement-2/void.webp) |

I replayed the capture with a letter and a sealed apology, then reloaded. The Dutch papers were both gone. In a second run the Spanish papers survived the same attack. Dutch standing and infamy stayed at zero in both runs. A captain helping the merchant can still lose the authority of the navy they attack.

**When the merchant arrives later.** In the eastern approach the brig was already ours when Cordelia delivered. On 19 April she landed 13 crates at Port Indigo and signed a statement. After two days of repairs, the captain saw the report on 21 April. The first pass left that news in a thin banner. The final version uses the same delivery card as a crossing watched from the helm. Read it at your own pace, then press **Space** to sail on.

| First pass during this round | After the same recovery |
| --- | --- |
| ![The top banner squeezes the delivery and next order into one line](blockade/settlement-2/banner.webp) | ![Delivery succeeded stays beside the ships, with the cargo, port and next order](blockade/settlement-2/recovery.webp) |

**Save check.** I put a valid open bounty on the runner’s shipment. Before the fix, both unloading and seizure produced a “damaged voyage” error on immediate reload. The [settlement replay](../../../internal/game/voyage_escort_test.go) now loads both results before any time passes. The old posting expires when the leg ends or fewer than two crates remain. A bounty already won stays payable. The seizure replay also checks that the port’s stock stays unchanged.

**Checks.** All 78 focused tests passed. The desktop replay captured 15 frames, including the order, log and delayed delivery. The recovery test resumed the voyage with **Space** after a reload. `make` passed and `make test` recorded 1,097 passes and 15 skips.

**Votes.** Opus scored 9/10 and verified that defeating the brig left the route open for the rest of the month. Astra scored 8/10 and found a second way to break a save. An active pirate demand could still refer to a merchant who had sailed off or lost all her cargo. The papers and bounty fixes passed both reviews.

### Settlement round 3

**Two captains want the same cargo.** I placed Silas Crane alongside Cordelia in the southern approach and saved during his demand. On the previous build, **C** started the fight with the Dutch anyway. The brig took 13 crates while Crane still had a claim on a loaded ship. The result failed to reload.

| Before | While Crane demands cargo |
| --- | --- |
| ![Silas Crane is demanding cargo but the order to engage the brig is available](blockade/settlement-3/overlap.webp) | ![The order now says that pirates have stopped Cordelia](blockade/settlement-3/demand.webp) |

The [new replay](../../../internal/game/voyage_escort_test.go) starts two ticks before the crews part. I reloaded, pressed **C** and confirmed the demand stayed active. I sailed ahead with **Space**. Cordelia held off Crane and the brig turned towards us. I could now press **C** and let the seizure play out. The result loaded immediately, with all 13 crates on the brig and none on Cordelia.

| The merchant is free to sail | The brig gets away with the shipment |
| --- | --- |
| ![The engagement order returns with the brig chasing our sloop](blockade/settlement-3/released.webp) | ![The captain let the brig escape and Port Indigo received nothing](blockade/settlement-3/seized.webp) |

**After a successful voyage.** The delivery card now names the captain whose statement you can send. Reloading from this pause keeps the statement and log entries. The card itself closes on reload.

![The crew report that Cordelia delivered 13 crates and name her statement at the Port Office](blockade/settlement-3/recovery.webp)

**Checks.** All 105 focused tests passed, including pirate encounters and the immediate reload after seizure. The desktop replay captured 18 frames. `make` passed and `make test` recorded 1,098 passes and 15 skips. All 37 screenshots in the two career reviews are present.

**Final votes.** Astra and Opus both scored the final settlement build 9/10. Astra confirmed that the keyboard and pointer orders respect the same demand and that the seizure reloads. Opus clicked the disabled order and verified that removing the guard made the regression test fail. In a separate replay a pirate took six crates first. The brig could take only the remaining seven. Opus reloaded during the fight, at the result and on each of the next twelve ticks.

**Integration replay.** After [the landing battles](https://github.com/silverbucket/pirate-wars/pull/319) merged, I replayed 18 escort frames and four landing frames. The watch at Sable Cove offered both **Defend fort (Q)** and **Cover boats (E)**. At Port Indigo, **Engage the brig (C)** returned as soon as the pirate let Cordelia go. All 118 focused tests passed.

## Crown Reef and Bitter Bay

After [the voyage escort merged](https://github.com/silverbucket/pirate-wars/pull/320), I replayed two English patrols at French ports. The wide sea simulation sent out the patrols and chose the merchants, cargo, wind and quays. I placed Ada North one tile west of each brig and set her ship, crew, supplies and heading. Both trials open paused in disposable copies. These are follow-up playtests. The council scores above apply to the earlier build.

### Can a merchantman intervene?

Run `make play-crown-reef` for seed 51, tick 687. The wind blows southwest. In the first attempts I started into the wind facing northeast. Turning after the fight began left me too late to cover Ironia. The trial starts on a southeast heading so the port guns can bear as the brig crosses our bow.

| Before the first shot | The English brig turns on us |
| --- | --- |
| ![Ironia has five barrels aboard and the English brig is heading for her](blockade/headwind/opening.webp) | ![The brig has turned towards our merchantman as four shots cross the water](blockade/headwind/shot.webp) |

Press **C** to engage, then **Space** to sail. Hold the course. I compared keeping the guns silent with firing one port broadside using **Space** when the brig came into the firing arc, about 6.5 seconds in at the opening speed. The brig hit us twice in each run. Only the broadside freed Ironia to unload all five barrels at Crown Reef. Both fights left our hull at 93%.

| Hold fire | Fire once |
| --- | --- |
| ![The brig escaped with five barrels and the town received none](blockade/headwind/lost.webp) | ![Ironia delivered five barrels and offered a statement](blockade/headwind/landed.webp) |

The timing depends on the ships’ bearings. One successful heading does not establish that every approach gives a slow ship enough time. I kept the existing wind, steering and pursuit rules. The recovery message now gives the two days needed to get under way without assuming the ship needs repairs.

### Who delivered the rum?

Run `make play-bitter-bay` for seed 87, tick 593. Ada commands a brig. Press **C**, **Space** to sail and **Space** again to fire immediately. This time six rounds bought a passage for seven barrels of rum. The English hit us twice and left our hull at 89%. Holding fire on the same heading cost the merchant all seven barrels.

The lookout used to call the captain “The” and count rum in crates. The chart, fight and Port Office now agree on the short name and the cargo unit. The original name stays on the signed statement and in the save.

| Before | After |
| --- | --- |
| ![The chart says Watching The and counts crates of rum](blockade/headwind/before-map.webp) | ![The chart names The Snake and identifies seven barrels](blockade/headwind/map.webp) |
| ![The delivery report says The delivered seven crates](blockade/headwind/before-delivery.webp) | ![The Snake delivered seven barrels to Bitter Bay](blockade/headwind/delivery.webp) |
| ![The reply offers to send The’s statement](blockade/headwind/before-office.webp) | ![The reply names The Snake and the statement retains the full name](blockade/headwind/office.webp) |

After the fight I pressed **Enter**, let two days pass and sailed southwest across the shoals to the quay. I furled the sails with **3**, docked with **Enter** and opened the Port Office with **F**. I sent the statement, left port and reloaded. The French had the signed account from The Snake Of East Greently for all seven barrels. I could no longer send it a second time. The [replay test](../../../internal/game/voyage_escort_test.go) checks that sequence.

**Checks.** After rebasing on [the prize and earnings update](https://github.com/silverbucket/pirate-wars/pull/321), all 129 focused tests passed. `make` passed and `make test` recorded 1,107 passes and 15 skips. All seven frames matched the previous run exactly. I also replayed the boarding at Port Indigo and confirmed the captured brig appeared in Ships with its crew, cargo and orders. I checked seven desktop frames before and after the label changes and sampled 50,000 generated names. To replay the seven frames, run `CAPTURE_ONLY=wp-8-wind CAPTURE_DIR="$PWD/captures" timeout 155 go test -tags capture ./internal/game -count=1`.
