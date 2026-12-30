# Coral Gate siege council

## Combat at Coral Gate

**Both judges approved [Round 7](#combat-round-7).** Run `make play-campaign`, press **Space** and wait for the watch to stop. **Q** previews the French defence. **E** previews the English attack. **Enter** starts the fight and **Esc** backs out of the plan. **P** pauses to review the objective and controls.

| Combat round | Astra | Opus | Decision |
| --- | --- | --- | --- |
| [1](#combat-round-1) | 3 | 2.5 | Replace automatic hits and harmless artillery. |
| [2](#combat-round-2) | 7.5 | 7.5 | Reward dodging and leading shots. Correct the English outcome. |
| [3](#combat-round-3) | 9 | 8.5 | Let the final hit play out, show repair costs and correct the lookout. |
| [4](#combat-round-4) | 9.2 | 9 | Both approved. Playtest the English attack in the east by hand. |
| [5](#combat-round-5) | 9.4 | 8.8 | Keep the paused plan and answer orders before the ship reaches the quay. |
| [6](#combat-round-6) | 9.5 | 9.1 | Both approved the opening and the paused briefing. |
| [7](#combat-round-7) | 9.5 | 9.1 | Both approved. Fixed the missing lookout reply after returning from Voyage or Crew. |

### Combat round 1

At `17cf410`, Astra traced a shot through the code and the captured trial. The order scored a hit before the ball flew. Opus replayed the trial by script. Repeating Q and sailing east once sank all four boats in 36 seconds. Repeating E knocked out all four guns in 28 seconds. Both earned six standing and took zero damage. Standing by cost the port.

The next trial must show a moving shot that misses, an exposed ship taking lasting damage, a captain recovering, and a second landing that needs a different course. Compare those runs with repeated fire from the same start. These are scripted game captures. Human playtesting remains open.

![Both targets in reach at the quay](siege-council/watch-decision.webp)
![The first target sinks while the ship sits at anchor](siege-council/combat-1-hit.webp)
![The west wall holds after two automatic hits](siege-council/watch-defence.webp)

### Combat round 2

**Astra · 7.5/10.** The sloop now has to move. Withdrawing on the English side still produced a victory with no contribution. One wreck appeared while the lookout claimed both boats landed. Warnings obscured gun reports. The initial scripted misses left ample time to recover before the first real shot.

**Opus · 7.5/10.** Adaptive steering beat the fixed route. Aiming at the current position and ignoring incoming fire worked too well. In English service the hostile escort flew English colours. Hits need audible feedback, surviving wreckage and a clear consequence for the crew.

In Round 2, choosing Q for France or E for England and repeating it started the fight immediately. A and D turned the sloop, W and S changed sail, and P paused. Clicking inside the gold arcs aimed the shot. Q and E fired along the dotted lines. A volley used three rounds on the trial sloop. After the west landing, J at the quay set a course around the pier.

**The first pass.** The sloop wasted both opening broadsides. The ridge guns aimed ahead. Shortening sail left the shell in front of the bow. At half sail the captain broke a boat’s oars, turned north and brought the fresh starboard guns to bear. The boat sank. A second pass and an aimed shot finished the other one with the hull intact.

![The captain chooses a side at the quay](siege-council/combat-2-decision.webp)
![The sloop is already moving at the start of the fight](siege-council/combat-2-helm.webp)
![Two early shots fall wide and both sides reload](siege-council/combat-2-miss.webp)
![The shell is falling ahead of the bow](siege-council/combat-2-shell.webp)
![The port guns fire at the first launch](siege-council/combat-2-shot.webp)
![Turning north brings the fresh starboard battery around](siege-council/combat-2-turn.webp)
![The second volley sinks the damaged launch](siege-council/combat-2-hit.webp)

**The cost of standing still.** Furling and firing alternately from the opening position left the crew with 10% hull after five hits and zero targets stopped. A different captain who broke off after sinking one boat could still hold the wall by selling two crates. The campaign awards three standing for each successful intervention.

![A stationary ship takes damage](siege-council/combat-2-exposed.webp)
![One boat down and two crates needed ashore](siege-council/combat-2-mixed.webp)

**The eastern landing and the other flag.** The right boat now arrives first. One hit on the escort slows the bombardment. The defending captain turned below the breakwater and finished on the left. Playing for England meant making both passes closer to the range limit, under fire from the fort.

![The escort screens the right approach](siege-council/combat-2-escort.webp)
![The sloop clears the pier under fire](siege-council/combat-2-pier.webp)
![The French gun emplacement takes a hit](siege-council/combat-2-english.webp)
![The French hold the port](siege-council/combat-2-win.webp)
![The English take the port](siege-council/combat-2-fall.webp)

**Timing experiment.** An ad hoc Go test replayed the fixed helm inputs in `sailLanding` with two deliberate opening misses. Each subsequent firing time varied independently by up to the stated amount at 60 updates per second. Counts are fights that stopped both targets out of 200 per cell. The helm followed the same course even after missing. These numbers measure sensitivity to timing. They cannot estimate a human player’s win rate.

| Side and beach | Within 4 frames | Within 12 frames | Within 24 frames | Hull left on exact route |
|---|---|---|---|---|
| French west | 200 | 193 | 84 | 100% |
| French east | 200 | 77 | 24 | 100% |
| English west | 200 | 95 | 22 | 82% |
| English east | 200 | 41 | 9 | 46% |

The first range allowed three stationary eastern wins across 200 sampled berths. Shortening it from 335 to 282 chart pixels removed those wins. Even with instant rotation and aiming at the boats or guns from 200 positions, no stationary run stopped both targets on either side or wave. Straight sailing with repeated fire also failed. English timing is especially tight. The screenshots are scripted desktop captures, and human playtesting is still needed.

### Combat round 3

**Make the crossing shot count.** The white ring shows where the lookout expects a boat to be when the shot arrives. A full-range shot now takes just over two seconds. The green outline means the guns can bear. Turn and fire down the dotted line or click within the arc to choose the bearing. The shot can still fall short, go wide or hit the pier.

![A moving target crosses the loaded arc](siege-council/combat-3-aim.webp)
![The shot travels while the launch keeps rowing](siege-council/combat-3-shot.webp)
![The gunner reports broken oars during a warning](siege-council/combat-3-turn.webp)
![A clean dodge speeds the next broadside](siege-council/combat-3-dodge.webp)
![The wreck and survivors stay in the water](siege-council/combat-3-hit.webp)

**Recover from a real mistake.** The replay changes course every time the helmsman checks the mark. On the first attempt against the second target, the gunner deliberately shoots wide. The captain circles back and reacquires the target. Each cannon spends one round. Damage interrupts both crews and costs 23 hull. A dodge finishes the reload once the previous ball lands. The lookout's warning and the gunner's call have separate places. Gunfire, timber breaking, splashes and damage use the game's existing audio.

![The first shot at the second boat misses](siege-council/combat-3-miss.webp)
![The next pass cripples the boat](siege-council/combat-3-recover.webp)
![The defenders hold both beaches](siege-council/combat-3-win.webp)

**The captain’s job for England.** Open a safe beach for each launch. Both must get through under your cover in the final wave for personal victory. A single battery silenced earns one standing if the party gets ashore. Clearing both earns three. The town can still change hands if you do nothing. The French patrol’s position depends on when you arrive.

![The order describes the rescue before the captain commits](siege-council/combat-3-rescue.webp)
![A French patrol sails between the launches and the fort](siege-council/combat-3-guard.webp)
![The battery is down while another shell falls](siege-council/combat-3-english-hit.webp)
![A shell hit interrupts both gun crews](siege-council/combat-3-wounded.webp)
![Covering one boat earns one standing](siege-council/combat-3-partial-rescue.webp)
![England takes the town after the captain withdraws](siege-council/combat-3-failed-rescue.webp)
![The captain protects all four boats](siege-council/combat-3-fall.webp)

**Adaptive replays.** Each cell below represents 300 simulations starting at full hull. The simulated captain corrects course about every 0.4 seconds with seven degrees of aiming error. The evasive captain checks the projected path against the shell and tries alternative sail and rudder settings when exposed. The other captain only manoeuvres to bring the guns to bear. Each gets the same starting conditions. Success requires stopping both targets. Hull is the average remaining across wins and losses.

| Fight | Ignore shells · success | Dodge · success | Ignore shells · hull | Dodge · hull |
|---|---|---|---|---|
| Defend west | 96.3% | 92.3% | 77.2% | 95.3% |
| Defend east | 79.3% | 79.7% | 74.6% | 92.6% |
| Attack west | 91.3% | 96.3% | 43.6% | 90.7% |
| Attack east after a breach | 54.3% | 82.3% | 25.0% | 83.9% |

Dodging saved hull on every route. The west defence sometimes rewarded pressing the attack. In a separate aiming comparison on the eastern defence, aiming at the boats’ current positions stopped both in 60.7% of runs. Leading them raised that to 84%. Anchored, straight-line and constant-turn fire stopped neither target. Simulations show tradeoffs. They cannot establish how the first five minutes feel to someone playing by hand.

**Astra · 9/10.** Both sides recovered from a deliberate miss on the second target. Carrying damage between waves, an evasive pilot cleared both waves in 239 of 300 French runs and 225 English runs. Ignoring shells gave 217 French and just four English successes. Astra also caught a bad order. After shortening sail, the lookout predicted 83 pixels of clearance. The ship slowed to 69 pixels from impact, inside the 73-pixel blast. The hit forced withdrawal.

**Opus · 8.5/10.** The last shot froze the whole bay for 55 frames. A damaged captain had no hint the yard could help before the second wave. In a separate comparison of 1,000 English runs per row, Opus measured the effect of taking the same ship east with and without repairs.

| Pilot | Average hull after the west fight | East wins carrying damage | East wins at full hull |
| --- | --- | --- | --- |
| Ignores incoming fire | 44% | 2.5% | 47% |
| Dodges shells | 91% | 81% | 82% |

| Frozen at impact | Forced withdrawal |
| --- | --- |
| ![The last shot hangs over the wreck.](siege-council/combat-3-frozen.webp) | ![The crew reports damage without mentioning repairs.](siege-council/combat-3-break.webp) |

### Combat round 4

**The last shot.** Compare the frozen view above with these frames at impact, 0.30 seconds later and 1.25 seconds later. The sloop keeps sailing as the spray clears and the survivors bob among the wreckage. After the last hit, the crew stops taking orders. No late shot can change the outcome. The campaign resumes its watch after 1.5 seconds, paused for the captain.

![The last shot hits the second launch.](siege-council/combat-4-finish.webp)
![The burst spreads and the ship sails on.](siege-council/combat-4-burst.webp)
![Only the wreckage and survivors remain behind the sloop.](siege-council/combat-4-wake.webp)
![On the English side, the last battery burns.](siege-council/combat-4-battery.webp)

**The lookout.** The forecast now follows the ship frame by frame through acceleration, braking and contact with the pier. In 10,000 seeded cases I held the indicated course and compared the forecast with the actual impact. Every forecast matched. I also stepped through 90 further frames in each case with an incoming shell and repeated fire orders. The result, ammunition and hull stayed fixed. Smoke now rises from a hit on our own deck.

![The crew takes a hit while trying to fight at anchor.](siege-council/combat-4-exposed.webp)

**The west quay.** After two hits, I broke off with 54% hull. The crew quoted five gold for repairs. I could dock at once or wait for the landing and make the call before sailing east. I tried both flags. The shipyard took five gold and restored the hull without advancing the clock. The following views come from scripted desktop play. The two bottom frames show the immediate repair on 3 March.

| Back at the quay | Waiting until the wall falls |
| --- | --- |
| ![The crew quotes the shipwright’s price.](siege-council/combat-4-damage.webp) | ![The crew reminds us before we set off east.](siege-council/combat-4-price.webp) |
| ![The yard offers to repair the ship for five gold.](siege-council/combat-4-yard.webp) | ![The sloop is at full hull with 45 gold left.](siege-council/combat-4-repaired.webp) |

**Astra · 9.2/10.** Under both flags Astra forced a withdrawal at 8% hull, spent ten gold at the yard and recovered after a deliberate miss to earn three standing in the east. Across six keyboard steering intervals, all six cleared each French fight and the English west. Two cleared the English east with damage carried forward and four after repairs.

**Opus · 9/10.** In 3,000 simulated endings, repeated fire and steering orders after the deciding hit never changed ammunition, hull or hits. Following the lookout’s advice to hold course avoided all 27,093 incoming shells tested. Constant turning with aimed fire never cleared both targets. The average evasive pilot won 81% of eastern English fights carrying damage and 82.2% repaired. An equally responsive pilot who ignored incoming fire won 2.5% carrying damage and 47.1% repaired.

**Next human playtest.** Both judges reviewed screenshots and scripted play. Neither played by hand or listened to the audio. Try the English eastern landing with the mouse, then with Q and E. Can you reach the right battery in time, recognise a passing chance to silence the escort and recover after a miss? If the right boat consistently outruns new players, try giving it a longer crossing. Keep the current timing until we see how players fare. Other polish to watch for includes the premature report that both boats got past us after withdrawal, zero counts on the closing panel and whether the crew explains aimed fire and the escort’s effect on incoming fire clearly enough.

### Combat round 5

The captain reported that pressing Q twice failed and that reading the instructions cost precious seconds under fire. The old trial used the confirmation message to recognise the second order. Now either side opens a paused view of the harbour in one press. Only **Enter** or **Start battle** starts a fight. Press **Esc** or click **Back** to return to the same watch. The first target, position of the pier, firing arcs and enemy colours are visible before the clocks run.

| Before | After |
| --- | --- |
| ![The old plan asked for another press of the same key.](siege-council/combat-3-rescue.webp) | ![The English plan shows the French batteries before the attack begins.](siege-council/combat-5-rescue.webp) |
| ![The sloop was already moving while the crew explained the controls.](siege-council/combat-2-helm.webp) | ![The first boat and the aiming mark are visible during the French briefing.](siege-council/combat-5-confirm.webp) |

| At the quay | Under way |
| --- | --- |
| ![Choose which plan to study at the quay.](siege-council/combat-5-decision.webp) | ![The plans clear as battle starts.](siege-council/combat-5-helm.webp) |
| ![The French plan for the eastern shore shows the right boat arriving first.](siege-council/combat-5-plan-east.webp) | ![Cover the English after the breach with a French escort on patrol.](siege-council/combat-5-plan-cover.webp) |

**Keyboard replay.** A temporary test supplied key events to the desktop game loop with simulated focus. Two distinct Q presses worked on the old build in this replay, so the exact keyboard failure remains unconfirmed. On the revised build the first Q opened the chart, the second left it paused, and the sloop stayed at its starting point with all 216 rounds. I backed out, inspected the other side, then returned to the French plan. Enter started sailing. The next Q spent three rounds and P paused the fight. Separate campaign tests exercise the clickable controls, backing out, stray input and both waves under either flag.

**Astra · 9.4/10.** Repeated Q, double clicks, Space and clicking a firing arc left the preview frozen. Cancelling preserved the captain’s standing. After starting, a shot spent three rounds and withdrawal applied the six-point standing loss once. Astra asked for clearer keyboard aiming instructions.

**Opus · 8.8/10.** Our first replay only tried Q at the quay. Opus tried it before sailing and saw no response. The opening speech hid the range report. Opus also measured how much it costs to spend ten seconds reading once the fight begins. In 300 scripted trials per condition, the mouse pilot covered both eastern English boats in 93% of runs when ready at the start and 8% after the delay. The pilot started with full hull and no breach. These are simulated outcomes, not human win rates.

### Combat round 6

**From the opening frame.** I reproduced the silent Q at 3.6 tiles and the silent E at 3.5 tiles. The ship needs to get within three tiles. The crew now names the distant target and tells you to press Space to sail. The reply stays on screen while the game is paused. Once under way, the lookout tells you when to try the order again. You can approach without committing to a side.

| Before | After |
| --- | --- |
| ![Pressing Q twice left the opening speech unchanged.](siege-council/combat-5-early.webp) | ![The lookout explains how to reach the boats.](siege-council/combat-6-early.webp) |
| ![Pressing E before sailing names the French guns.](siege-council/combat-6-early-guns.webp) | ![When sailing, Q tells us to wait for the lookout.](siege-council/combat-6-approach.webp) |

**At the guns.** The green ring shows when you can aim with a click. For keyboard fire, line up the dots with the white lead mark or the gun. P recalls the objective, aiming instructions, sail controls and how to dodge. Returning focus to the game during the final burst lets the animation finish.

| Defend the French | Cover the English |
| --- | --- |
| ![The captain can line up the dots with the white mark.](siege-council/combat-6-confirm.webp) | ![Line up the dots with the French battery.](siege-council/combat-6-rescue.webp) |

![The paused fight recalls the objective and controls.](siege-council/combat-6-pause.webp)

**Astra · 9.5/10.** Repeated keys and double clicks left the plan frozen with 216 rounds. Back preserved standing. A shot spent three rounds and withdrawal applied the six-point loss once. Returning after a loss of window focus let the final burst play out. Cancelling an English preview while sailing could leave the earlier French order on screen briefly.

**Opus · 9.1/10.** The opening answered both orders. The guns came within reach at tick 4 and the lookout called at tick 16. In 300 scripted fights per condition, the pilot lined up the dots before firing with the keyboard. In the eastern English attack, 70% of keyboard runs covered both boats, compared with 74% using the mouse. These pilots started with a full hull. Neither judge tested the game by hand. The next playtest should check whether a person can recover after missing the first eastern gun.

### Combat round 7

**Astra · 9.5/10.** On `5ba1c62b`, a second press of Q left the battle clock at zero and all 216 rounds aboard. Enter started combat. The first shot spent three rounds. In scripted runs with deliberate misses, both sides reached the second landing and earned six standing. The French run finished with 77% hull and the English run with 54%.

**Opus · 9.1/10.** Opus checked the pause card throughout four scripted fights on the same build. It stayed clear of the sloop, live targets and incoming shells in every frame. Opus also found a case where leaving Voyage or Crew lost the lookout’s reply.

The crew’s advice now depends on what you can do at that moment. Furling the sails clears the previous sailing instruction. Backing out of an early preview keeps the course paused and tells you how to resume. When you need the other side of the harbour, the lookout names the order to sail east. The pause card moves aside if it would cover your sloop.

| Before | After |
| --- | --- |
| ![The range alone gave no course to the eastern landing.](siege-council/combat-6-wave2.webp) | ![Press J to round the pier, then Q to preview the defence.](siege-council/combat-7-wave2.webp) |
| ![The lookout still told us to press Space after furling.](siege-council/combat-6-furl.webp) | ![The crew explains how to set a course or raise sail.](siege-council/combat-7-furl.webp) |
| ![The pause card covered the sloop under fire.](siege-council/combat-6-pausecover.webp) | ![The ship and incoming shell stay visible together.](siege-council/combat-7-pausecover.webp) |

**Replay.** I repeated both orders before sailing, after taking the helm, at the west quay and on the way east. I tested opening the English plan while the boats were still out of range and cancelling it. I also replayed a French victory in the west and checked the next order after the landing. The six desktop captures above use the same situations before and after the changes. Combat timing and damage stayed the same.

**Follow-up after the vote.** Press Q before sailing, wait four seconds, open Voyage with V, then press Esc. The card used to come back empty. At the second landing it could show the fate of the west wall under the wrong heading. Opus tested a fix that preserves the reply while paused. I applied it and repeated the sequence with Voyage and Crew at both landings. The lookout now gives the correct order even after the usual banner timer runs out.

| Returning from Voyage before the fix | Returning from Voyage after the fix |
| --- | --- |
| ![The card lost the lookout’s instructions.](siege-council/combat-7-voyage-before.webp) | ![The lookout explains how to sail in and when to press Q.](siege-council/combat-7-voyage-after.webp) |

**Next playtest.** Try the eastern English attack by hand after missing the first gun. The scripted runs show that recovery is possible. They cannot tell us how that feels to a new player. Both judges also suggested making the Space prompt clearer when pausing halfway around the pier.

## Earlier reviews

[Approach to Sable Cove](#the-approach-to-a-besieged-port) · [Orders at the helm](#follow-up-orders-at-the-helm)

**Earlier strategic review, Round 7.** Astra gave the prototype 9.1/10 and Opus gave it 9/10. Both reviewed the same playable build (`7eed9a98`). Run `make play-campaign` to try it. Each round below preserves the view from the helm. These frames come from scripted play through the game's renderer. The separate blockade encounter is outside this review.

| Round | Astra | Opus | Decision |
| --- | --- | --- | --- |
| [1](#round-1) | 7.5 | 6.5 | Revise the tactics and the payoff. |
| [2](#round-2) | 8 | 7.5 | Make both landings count. |
| [3](#round-3) | 8.5 | 8 | Show who came ashore and when a reward is possible. |
| [4](#round-4) | 9 | 8.4 | Explain the combined shot and delivery. Require a move east. |
| [5](#round-5) | 8.6 | 8.4 | Separate the magazines and steer around the pier. |
| [6](#round-6) | 9.1 | 8.7 | Explain lost landings and avoid promising a second reward. |
| [7](#round-7) | 9.1 | 9 | Both designers approved the same build. |

## Round 1

The first prototype staged two English landings six days and at least fourteen days into the voyage. The wall, smoke and incoming boats made the attack visible. The captain could win without leaving the anchorage.

**Astra · 7.5/10.** Waiting for a breach and firing twice still saved the town. Move the second approach, make English credit depend on a decisive contribution, show the cost before firing, and keep the flag visible. Test the attack against a stocked battery.

**Opus · 6.5/10.** One opening shot earned English credit even if the player did nothing else. Selling six crates immediately also settled both waves. Split the deliveries, move the starting ship, announce the firing window, show the standing loss, match colours to allegiances and clear the fort at the end. Keep the tests focused on distinct outcomes.

### The opening and the shot

The fort is already within range. The first shot commits the player with no preview of the standing loss.

![The captain starts within gun range of the fort.](siege-council/1-opening.webp)

![The English reach firing range while the player waits.](siege-council/1-attack.webp)

![The English penalty appears after the first shot.](siege-council/1-hit.webp)

### Two ways to meet the second wave

![A breach opens and the powder ship approaches.](siege-council/1-breach.webp)

![The player has driven back the first landing.](siege-council/1-escape.webp)

### The payoff

Both dispatches hide the battery and the flag that tell you who controls the port.

![French victory with the fort obscured.](siege-council/1-win.webp)

![English victory with the fort obscured.](siege-council/1-fall.webp)

## Round 2

**Astra · 8/10.** From the west berth, the captain can silence both waves of French guns without moving. When the wall holds, the last boats enter range of that berth just three ticks before landing. At normal speed that gives the player 0.75 seconds. Move the second battery, give the lookout time to warn the player and count actual space in the magazine. Test the reload with the same gun order twice.

**Opus · 7.5/10.** The second landing alone pays the full award on every route. The captain can wait for a breach, sell six crates and gain as much standing as a captain who fought through both attacks, without losing English favour. Recognise deeds in both waves, make the political cost of supplying the garrison clear, and describe how the English benefited even when they would have won unaided. Distinguish the interception route from the supply route. Show the incoming shipment and use neutral colours until the captain takes a side.

**Verification.** Replayed the attack from one berth. The first shot alone no longer earns English credit. The award still pays six for silencing the last battery alone. The magazine checks actual stock for the sale but its spoken advice always says three. The full suite passed with 969 top-level tests and eight skips.

**What changed.** The sloop starts southwest of the fort. Let the wall fall and the second wave heads for a more distant beach. The captain can intercept it by sailing northeast to the east end of the pier. A merchant can still make a difference. The first three crates hold the wall, and the relief ship brings two of the three needed for the next attack.

### Choosing a side

![The fort now starts beyond the sloop’s range.](siege-council/2-opening.webp)

![The gunner calls when the English boats come into range.](siege-council/2-attack.webp)

The clock stops for the first order. Confirm it by clicking again or repeating the key. Space cancels. No ammunition or standing is spent until confirmation.

![The captain can back out before losing six English standing.](siege-council/2-confirm.webp)

![One boat remains after the first shot.](siege-council/2-hit.webp)

### Supplying the town

The merchant quotes the amount the fort can take. The captain keeps three crates for a return trip or a fight.

![The maximum order sells three of the six crates aboard.](siege-council/2-magazine.webp)

### Fighting on different shores

![The first landing failed. The French gained four days.](siege-council/2-escape.webp)

![With the wall breached, the boats head farther east.](siege-council/2-breach.webp)

![A northeast run puts the boats in range after the breach.](siege-council/2-intercept.webp)

![On the English side, the launches and shore camp are friendly.](siege-council/2-english.webp)

### Seeing who won

One early shot earns no English credit. Silence both guns during the final wave and the English recognise the captain. The outcome appears below the town.

![The French keep their flag over the breached wall.](siege-council/2-win.webp)

![The English take the fort and award standing.](siege-council/2-fall.webp)

**Replay evidence.** The build, focused siege and blockade tests, and all eleven rendered scenes passed. The defensive replay sailed to the east end of the pier and used two shots after the breach. The attack test silenced a stocked fort. The supply replay returned to the market after the first defence. Keyboard and pointer orders both fired.

## Round 3

**Astra · 8.5/10.** The captain now has to move and the political costs work. The English still land unopposed when the player stands aside. Let the relief shipment pay for a French volley that destroys one boat unless the captain silences the guns. Warn the captain when there is too little time for credit. Explain why filling the magazine buys four days.

**Opus · 8/10.** A single late shot can cost six standing while earning none of the advertised three. Put the condition beside the order. The first boats disappear as soon as the next wave starts, and the final dispatch leaves an empty shore. Keep the boats or wrecks visible. Explain the three-crate threshold even after a partial sale. Consider a higher second supply requirement in later balance tests.

**Replay evidence.** The 17 captures below show the west and east approaches, confirmed arms sales and the difference between one and two successful landings. The full suite passed with 969 top-level passes and eight skips.

**What changed.** The captain can earn three standing for each landing. First-wave credit survives a later defeat. The second battery lies east of the pier, beyond the range of the western berth. The first sale of ammunition requires the same political commitment as firing on the English.

### The west wall

![Both sides have brass labels while the captain is neutral.](siege-council/3-opening.webp)

![The lookout calls as the boats close on the west wall.](siege-council/3-attack.webp)

![The crew waits for confirmation before attacking the English.](siege-council/3-confirm.webp)

![After one hit the gun crew needs a day to reload.](siege-council/3-hit.webp)

### An arms deal

The quartermaster names the buyer and shows the loss of English standing before a sale. The first order for three crates pays 30 gold. The captain can back out before any gold, standing or ammunition changes hands.

![The merchant quotes the sale and the political cost.](siege-council/3-magazine.webp)

![The confirm button shows both the quantity and the payment.](siege-council/3-oath.webp)

![Selling a single crate leaves room for two.](siege-council/3-partial.webp)

![The quartermaster asks the captain to return once the magazine is full.](siege-council/3-full.webp)

### The guns move east

![The French remount their guns beyond the west berth. The first English award is already earned.](siege-council/3-shift.webp)

![After rounding the pier the captain knocks out one eastern gun.](siege-council/3-english.webp)

### Intercepting the second wave

![A successful defence buys four days.](siege-council/3-escape.webp)

![The two crates under sail are separate from the six needed ashore.](siege-council/3-breach.webp)

![The sloop intercepts the boats east of the pier.](siege-council/3-intercept.webp)

![After a first delivery and merchant relief, one shot can save the town. The clock stops at the last chance.](siege-council/3-lookout.webp)

### What the town remembers

![The captain saved the town after a breach and earned three French standing.](siege-council/3-win.webp)

![Stopping both landings earned six French standing.](siege-council/3-both.webp)

![Silencing both batteries earned six English standing.](siege-council/3-fall.webp)

## Round 4

**Astra · 9/10.** Approved the trial. A late rescue works and the boats make the difference between standing aside and covering the landing visible. Give the first battery a loaded shot too. Make the final arms reward conditional and give more precise directions around the pier.

**Opus · 8.4/10.** With six ticks left before the first landing, a captain could sink one boat and sell two crates at the quay. The order wrongly ruled out credit. The west berth also just reached the second wave. Move the approach, name the two hits needed, explain the chart controls and show landed boats closer to the sand.

**Replay evidence.** The full suite passed with 981 top-level passes and 12 skips. The desktop renderer captured 20 scenes.

**What changed.** The crew checks the time left, ammunition aboard, shots already fired and stores ashore before offering a reward. The merchant explains what a partial sale buys. Each pause shows the boats that landed, turned back or broke apart.

### When one shot matters

![Early enough to stop the landing, the order names the condition for credit.](siege-council/4-attack.webp)

![With six ticks left and the fort empty, there is no time for two volleys.](siege-council/4-late.webp)

![After a successful first defence and a delivery, one last hit can hold the fort.](siege-council/4-lookout.webp)

### Three crates or two

A short delivery buys a day per crate. With both boats afloat, three crates hold the wall, buy four days and earn up to three standing.

![The captain can see the full threshold before selling.](siege-council/4-magazine.webp)

![The political cost stays visible during confirmation.](siege-council/4-oath.webp)

![After one sale the crew explains why two more crates matter.](siege-council/4-partial.webp)

![The full magazine holds enough for the first defence.](siege-council/4-full.webp)

### A pause on the west shore

![Defending the wall leaves two wrecks beneath the west battery.](siege-council/4-defence.webp)

![Shielding the English leaves two boats ashore as the next wave approaches.](siege-council/4-shift.webp)

### Who made it ashore

With no intervention, the relief ship’s two crates let the French sink one boat. The survivors take the town. Cover both landings and all four boats reach shore. The captain earns credit for protecting them.

![French fire destroys one unprotected boat. The other reaches the wall.](siege-council/4-neutral.webp)

![Both boats reach shore under cover from the captain.](siege-council/4-fall.webp)

![A French rescue after the breach earns only the second award.](siege-council/4-win.webp)

![A defence of both shores earns the full six.](siege-council/4-both.webp)

<details>
<summary>More views from the helm</summary>

![The sloop starts beyond the battery’s range.](siege-council/4-opening.webp)

![A confirmation shows the cost before firing.](siege-council/4-confirm.webp)

![The captain hits the first boat.](siege-council/4-hit.webp)

![The wall holds.](siege-council/4-escape.webp)

![The wall falls.](siege-council/4-breach.webp)

![The captain reaches the east shore.](siege-council/4-intercept.webp)

![The English need cover against the last gun.](siege-council/4-english.webp)

</details>

**Balance to revisit.** The second defence still needs three crates with an intact wall. That leaves a single crate or one well-timed shot for the captain when the merchant arrives. Try five crates if supply runs consistently crowd out combat in human playtests.

## Round 5

**Astra · 8.6/10.** Selling three crates and sinking one boat left a spare crate for the second defence. The relief ship then finished the job with no further action. Reserve early deliveries for the western guns. Keep the final volley cost visible, describe the English objective and only suggest immediate sales at the quay.

**Opus · 8.4/10.** Sailing straight east from the west berth left time for only one shot. Sailing southeast and then northeast reached the interception early. The battery appeared to stop firing when the captain sank one boat. Explain the miss and improve reload and range calls. Suppress stale supply orders.

**Replay evidence.** The 22 rendered scenes included the combined defence with six ticks remaining. The full suite passed with 981 top-level passes and 12 skips.

**What changed.** The crew names the two hits needed and offers a combined defence when time is short. Both final approaches pass beyond the west berth. The west battery starts with a shot loaded, so protecting the first wave also saves a boat. Successful launches now come to rest at the shoreline.

### A last-minute decision at the quay

![The gunner explains that two hits sink both boats.](siege-council/5-confirm.webp)

![Only one volley remains. The order offers a shot and a sale of two crates.](siege-council/5-late.webp)

The captain fired with six ticks left, docked, sold two crates and resumed sailing. One boat sank and the other turned back. The town gained four days and the captain gained three French standing.

![The captain holds the west wall by combining gunfire and supplies.](siege-council/5-mixed.webp)

### Covering the first landing

![The west battery’s loaded shot destroys one boat when the captain stands aside.](siege-council/5-west.webp)

![With the west guns silenced, both boats make shore. The lookout describes the route around the pier.](siege-council/5-shift.webp)

### Reaching the east shore

![After the breach the lookout explains how to plot the course and sail it.](siege-council/5-breach.webp)

![A sloop east of the pier has both targets in range.](siege-council/5-intercept.webp)

![One shot is enough with two crates ashore and the wall still intact.](siege-council/5-lookout.webp)

![One wreck, one retreating boat and six standing across the two defences.](siege-council/5-both.webp)

### Late rescue, neutrality and English service

![Saving only the second landing earns three French standing.](siege-council/5-win.webp)

![The relief ship supplies a shot, but one English boat gets through.](siege-council/5-neutral.webp)

![Cover both landings and all four launches reach shore.](siege-council/5-fall.webp)

## Round 6

**Astra · 9.1/10.** Approved the prototype. The west delivery no longer pays twice, and the course around the pier works. Explain what happens when the east battery misses and account for its ammunition. Warn when the fort already has enough powder.

**Opus · 8.7/10.** The dispatch could praise a successful west defence without saying how the town fell. Show which boat got through, explain why a single hit on the west battery failed to protect the English boats, and tell the captain before committing if one shot still leaves a shortage. Both designers flagged the redundant reward on Q.

**Replay evidence.** The desktop replay rendered 27 scenes. The build and full suite passed with 981 top-level passes and 12 skips.

### Six ticks before the first landing

Compare the same order from two positions. Offshore, your last volley still leaves the French two crates short. At the quay, you have time to put that powder ashore. An amber warning marks an English shot that cannot save both boats.

![Offshore, a single hit will leave the garrison short.](siege-council/6-offshore.webp)

![At the quay, the captain can still shoot and sell two crates.](siege-council/6-late.webp)

![The west battery misses the survivor. The crew gives directions around the pier.](siege-council/6-miss.webp)

![The same shot followed by a delivery earns three French standing and four more days.](siege-council/6-mixed.webp)

### Can one trip win both landings?

The west garrison keeps its delivery. In this replay the captain sold three crates, sank one boat and waited. The relief ship brought two crates to the east battery. It needed three. The captain kept the first award, but the English took Coral Gate.

![The merchant explains where the first delivery goes.](siege-council/6-magazine.webp)

![The dispatch credits the first defence even though the second failed.](siege-council/6-reserve.webp)

### Following the guns

![The captain can confirm the cost of covering the English boats before firing.](siege-council/6-cover.webp)

![The gun crew calls out when it can fire again.](siege-council/6-reload.webp)

![After the west battery falls silent, the lookout calls for a turn around the pier.](siege-council/6-shift.webp)

![The wall is down. The French need six crates or help sinking the boats.](siege-council/6-breach.webp)

### Three endings

![The captain stops both waves with help from the relief ship and earns six French standing.](siege-council/6-both.webp)

![Standing aside costs England a boat at each landing. The town falls and the captain earns no credit.](siege-council/6-neutral.webp)

![Silencing both batteries saves all four boats and earns six English standing.](siege-council/6-fall.webp)

## Round 7

**Astra · 9.1/10.** The move east, combined defence and last-volley rescue all gave the captain meaningful decisions. Astra checked the code and all 31 captures. The five priority fixes read clearly.

**Opus · 9/10.** Opus replayed seven choices with and without the merchant’s powder. Token shots earned no standing. The breach, flags, wreckage and beached boats told the story before the dispatch appeared. Opus saw the previous round’s scores in the diff but had no access to the other Round 7 vote.

**Replay evidence.** The desktop replay rendered 31 scenes. The build and full suite passed with 981 top-level passes and 12 skips.

### Is the last shot worth it?

The lookout now tells you what one shot can do before you commit to France. At sea it still leaves the west wall two crates short. Alongside, you can land those crates yourself. If you have already stocked the fort, save your ammunition for the east.

![The captain sees the shortage and the cost in English standing before firing.](siege-council/7-warning.webp)

![A last shot and two crates at the quay buy four days.](siege-council/7-mixed.webp)

![With three crates in the magazine, Q stays available but offers no extra credit.](siege-council/7-safe.webp)

### How did the town fall?

In the first replay the west wall held. The east battery sank a boat and the other slipped through. In the second replay the wall had fallen. The captain sank the lead boat and the gunners spent their two crates trying to hit the survivor. Look for one wreck and one beached boat in both scenes.

![The west wall is intact. The crew explains how a boat got past the eastern guns.](siege-council/7-reserve.webp)

![After a breach, the captain sank one boat and the east battery missed the other.](siege-council/7-eastmiss.webp)

### Protecting the landing boats

![A single hit on the west battery leaves a gun firing. One boat reaches the beach.](siege-council/7-onegun.webp)

![Two hits protect both crews. The lookout describes the route to the eastern guns.](siege-council/7-shift.webp)

### Returning to Coral Gate

![The powder ship arrives from the west as the second attack approaches from the east.](siege-council/7-breach.webp)

![Defending both shores earns six French standing.](siege-council/7-both.webp)

![All four English boats reach shore after the captain silences both batteries.](siege-council/7-fall.webp)

### What to test before ordinary careers

- **Can the captain buy away the defence?** An English captain can buy a crate from the relief shipment at the quay. That leaves too little powder for the eastern guns and earns no extra standing. Try reserving the merchant’s delivery and compare the risk of supplying the fort with sailing east to fight.
- **Do the guns match the stores?** The eastern battery can appear to return fire with fewer than the two crates needed to fire at the landing boats. Tie those visuals to the available powder.
- **Does the crew explain partial successes?** A single English hit in the east can go unmentioned. A French captain who holds the west and then loses the east after emptying the stores can see the award without its cause. Revisit those dispatches, the two short warning captions and the label below the landed boats.

## Follow-up · The east battery

**30 December 2026 · scripted desktop replay of `7017b563`.** This follow-up covers the two powder issues from Round 7 and the crew’s account of partial successes. The votes above apply to the original prototype.

### What 24 gold used to buy

In the first replay the captain supported England and silenced both western guns. On 13 March the relief ship had landed two crates. At the west berth, **Max** and **Buy** took both for 24 gold. The east battery lost its shot without the captain ever sailing around the pier.

| Before | After |
| --- | --- |
| ![The merchant offers the two relief crates at 12 gold apiece.](siege-council/stores-before.webp) | ![The merchant marks the crates reserved and explains the course around the pier.](siege-council/stores-garrison.webp) |

In the repeat crossing the captain still had 50 gold after trying the same order. The gunners spent both crates and sank one boat. The captain kept the three standing earned at the west wall. Selecting the ammunition card by mouse showed the same reservation as the keyboard order.

### Look for the relief ship

Run `make play-campaign`. Press **Space** and watch the boats. When they come within range, press **Q** to review the French plan and **Enter** to fight. Sink the two boats. After the west wall holds, watch the eastern guns while the merchant is still sailing. Wait until she docks.

![The guns are waiting for powder. The merchant is carrying two crates.](siege-council/stores-silent.webp)

![The guns are loaded. The captain can now sink one boat or deliver one crate.](siege-council/stores-loaded.webp)

### Cover the English landing

For a fresh run, sail to the quay with **Space**. Choose **E** and **Enter** to cover the English landing. Silence the west batteries. Follow the lookout’s course around the pier. Compare silencing just one eastern battery with silencing both.

![Both English boats are on the beach. The crew gives directions around the pier.](siege-council/stores-shift.webp)

![The captain silenced one gun. The other sank a landing boat.](siege-council/stores-lastgun.webp)

### Still open

The market route is safer and pays more than firing broadsides. Test that trade-off on an active blockade before changing pay or standing. Ordinary career settlements retain their own supply rules.

## Follow-up · Orders at the helm

**30 December 2026.** The captain reported that the ship turned in place while the battle went on. The starting save had furled sails and no course. Space started the clock. The top banner said the captain could sail, even though no one had raised canvas.

### Coral Gate

Run `make play-campaign`. The captain now starts with full sails, facing the French quay. Click **Sail to the fort** or press **Space**. Follow the sloop with the blue ring. It sailed two tiles north in the desktop replay. The helmsman furled the sails on arrival. The lookout paused the action when the English boats came within three tiles. Neither side had earned our allegiance.

| Before | After |
| --- | --- |
| ![Furled sails and a banner telling us to press Space to sail.](siege-council/watch-before.webp) | ![The crew explains both sides and offers to sail to the fort.](siege-council/watch-opening.webp) |
| ![The sloop is under way toward the west wall.](siege-council/watch-sailing.webp) | ![Both boats are visible when the lookout calls for orders.](siege-council/watch-decision.webp) |

At the first pause, **Q** targets the boats and **E** targets the French guns. Repeat the order to commit. **Space** cancels the proposed shot and resumes time. The first replay covered a boat with the panel, so the orders now sit opposite the wave. The report uses the same frame and controls as the blockade.

| Take a side with a shot | Take a side with a delivery |
| --- | --- |
| ![The gunner names the standing cost before firing.](siege-council/watch-confirm.webp) | ![The fort has enough for this attack after a sale of three crates.](siege-council/watch-decision-supply.webp) |

The first landing changes the next attack. After holding the wall, the French have twelve days and need three crates. After an unopposed breach they have eight days and need six. Choose **Sail east (J)** at the west quay to round the pier. The helmsman uses the ordinary wind and traffic rules. Steering or trimming sail takes back the helm.

| Let the English ashore | Stop both boats |
| --- | --- |
| ![The wall is breached. The boats are now to the east.](siege-council/watch-west.webp) | ![The crew explains the four extra days and French standing.](siege-council/watch-defence.webp) |

![After rounding the pier the captain covers the English with a shot at the eastern battery.](siege-council/watch-english.webp)

### Sable Cove

Run `make play-settlement`. Wait through the first count. The French attack an English port here. The fort still needs three crates. The final four days of an ammunition blockade now show the threat on the water. The landing uses the existing settlement deadline. It creates no extra cargo, damage, service credit or standing.

| Before | After |
| --- | --- |
| ![The previous count reported a date above an empty stretch of water.](siege-council/watch-prior.webp) | ![The crew calls out the French boats, shortage and time remaining.](siege-council/watch-boats.webp) |

| Leave the ammunition aboard | Sell it ashore |
| --- | --- |
| ![French boats close with the burning fort.](siege-council/watch-close.webp) | ![The garrison drives the boats back to the buoys.](siege-council/watch-armed.webp) |
| ![The French flag flies over the breach and the crew accounts for our cargo.](siege-council/watch-fall.webp) | ![The garrison holds and credits the delivery.](siege-council/watch-held.webp) |

![Joint inspections keep the English flag over the quay. The French brig heads home.](siege-council/watch-treaty.webp)

**Verification.** Scripted keyboard and pointer play covered 38 campaign frames and 32 settlement frames. Save and reload kept the same deadline. A separate check moved the brig off station and confirmed that the boats disappeared. The test did not sail a full decoy chase. These follow-ups have no new council scores.

**Next question.** Does firing feel worth the risk compared with selling supplies? The landing in an ordinary career responds to the blockade, trade and negotiations. Direct attacks on the boats and guns are still exclusive to the two-wave Coral Gate trial.

## The approach to a besieged port

**Approved in Round 4.** Both judges recommend the first report at 14 tiles. At nine the crew warns about the search and gives a loaded ship more time to steer. Crossing the buoys at four still risks interception. Run `make play-approach`, then press **Space** and **R**.

| Judge | Round 1 | Round 2 | Round 3 | Round 4 |
| --- | --- | --- | --- | --- |
| GPT-6.3 Astra | 8/10 | 9/10 | 9/10 | 9/10 |
| Claude Opus 5.6 | 6.5/10 | 7.5/10 | 8.5/10 | 9/10 |

### Round 1

| Judge | Design vote | Main objection |
| --- | --- | --- |
| Astra | 8/10 | A warning helps only if the helmsman has time to act on it. Keep the chase inside the existing rules. |
| Opus | 6.5/10 | The port is off screen at 14 tiles. A fast course can skip the warning. An empty hold makes the suggested decoy impossible. |

Both judges reviewed the proposal against the code. Neither played it. Nine tiles limits a chase. An inward crossing of the four-tile buoy line with the embargoed cargo starts one. A brig that leaves its station can break the surrender count, so sending it out at nine would let a passing ship lift a siege.

**Next trial.** Approach from outside 14 under accelerated sail. Check what the crew can know, whether you have time to steer, and whether turning away leaves the siege intact. Compare a loaded run with an empty hold.

### Round 2 · Two routes to Sable Cove

Run `make play-approach`. Press **Space**, then **R**. You start 18 tiles east of an English port carrying three crates of ammunition. The French have demanded its surrender. Stay on the plotted course to pass south of the island, or take the helm with **A** or **D**. **3** furls the sails. Time still passes while you wait.

| Before | Round 2 |
| --- | --- |
| ![At 14 tiles, only the bearing gives the port away. Time is running at 64 times normal.](siege-council/look-before-far.webp) | ![The watch explains the deadline, shortage and risk. The ship is still moving.](siege-council/look-2-far.webp) |
| ![The fast course skips from 11 tiles to eight in a single update.](siege-council/look-before-near.webp) | ![At nine tiles the crew checks the hold. The red buoys come into view.](siege-council/look-2-near.webp) |

The report follows a course that will cross the buoy line. It uses public surrender terms, so a captain can learn what the fort needs without seeing a ship through land. It does not announce a sighting, add a log entry or demand acknowledgement. The fivefold slowdown starts only on a fast, loaded approach near the buoys. A slow ship gets less slowdown. Existing close encounters and merchant rescues still have their own rules.

| Take the southern passage | Approach from the north |
| --- | --- |
| ![The island hides the guard when we cross.](siege-council/look-2-buoys.webp) | ![Crossing in plain sight brings the French brig about.](siege-council/look-2-north.webp) |

![We reached the quay with all three crates. They still need to go ashore.](siege-council/look-2-arrived.webp)

| Without ammunition | Stop short |
| --- | --- |
| ![The crew suggests asking about terms at the Port Office.](siege-council/look-2-empty.webp) | ![Clicking Furl at eight tiles stops the ship and returns the helm.](siege-council/look-2-furl.webp) |

**Scripted play.** At 60 updates per second with a fresh following wind, the old 64× course took four updates from the first frame at 14 tiles to the buoys. The new southern course took 720 updates (12 seconds). It reached the quay on the same game tick, 2118. The northern course first paused at the four-tile crossing, where the guard turned. An early build missed the warning for the northern course until six tiles. Looking ahead across waypoint turns fixed it. The regression test sails both approaches.

I also tried 8×, manual steering, a headwind, a passing course and reloading at eight tiles. Holding the helm to turn away left the French on station and the original countdown running. The pass-by skipped the approach panel. The separate scheduled landing news still reached the captain who had marked the town. These are scripted observations, not a human timing study. No change to patrol movement, surrender rules, gun range or the Coral Gate opening.

**Round 2 votes.** Astra gave 9/10. Opus gave 7.5/10. Both caught the report disappearing when the captain took the helm. Opus timed the first leg at just two seconds and flagged the suggestion to fetch more ammunition. The voyage could take longer than the town had left.

### Round 3 · Time to take the helm

The crew now names the nation demanding surrender and checks what you carry before you choose a route. Taking the helm leaves the order buttons in place while the crossing is still ahead. A ship without enough cargo can ask about terms ashore. The crew makes no promise that a resupply voyage can beat the deadline.

| At 14 tiles | At nine tiles |
| --- | --- |
| ![The French demand surrender. Our three crates are enough.](siege-council/look-3-far.webp) | ![The crew warns about a search before we reach the red buoys.](siege-council/look-3-near.webp) |

| Press A to turn | Click Furl to stop |
| --- | --- |
| ![Blue arrows show the new heading and the order buttons stay visible.](siege-council/look-3-turn.webp) | ![Stopped at eight tiles with five days left and the crew report still visible.](siege-council/look-3-furl.webp) |

| One crate aboard | Empty hold |
| --- | --- |
| ![The crew warns that one crate falls short and the ship risks a search.](siege-council/look-3-partial.webp) | ![We can pass and ask the Port Office about terms.](siege-council/look-3-empty.webp) |

![On the northern route the crew tells the captain to avoid the moving red search area.](siege-council/look-3-north.webp)

**Timing.** These are real-time seconds at 60 updates per second on the same southern course, starting at 64×. The crew keeps the time and cargo figures current throughout. The ship still reaches the quay on game tick 2118.

| Run | 14 to 9 tiles | 9 to 4 tiles | Total to the buoys |
| --- | ---: | ---: | ---: |
| Round 2 with three crates | 2.0 | 10.0 | 12.0 |
| Round 3 with three crates | 6.0 | 10.0 | 16.0 |
| Round 3 with one crate | 6.0 | 10.0 | 16.0 |
| Round 3 with no cargo | 6.0 | 6.0 | 12.0 |

The game adjusts the pace with ship speed. The northern course reached the guard in 16.5 seconds. The southern passage still let us cross out of sight. I also checked a stocked fort with an empty hold, a turn away, a headwind, manual control, 8× and a reload. The town kept its original deadline. Once a turn takes us off the crossing, the approach report clears and normal sailing resumes.

**Round 3 votes.** Astra gave 9/10. Opus gave 8.5/10. Opus independently reproduced the timing and found that tapping **D** toward the island dismissed the report. The merchant in view was easy to mistake for the guard. Astra wanted the crew to name what a search could cost us and give the date of the next count.

### Round 4 · Steering past the island

| Round 3 after pressing D | Round 4 after pressing D |
| --- | --- |
| ![A turn toward the island dismissed the report and restored full speed.](siege-council/look-3-right.webp) | ![The lookout keeps the orders in view while the new heading points toward the island.](siege-council/look-4-right.webp) |

The lookout used to stop looking ahead at the first patch of land. Steering toward a nearby island on the approach now keeps the orders in place. Holding the turn until the ship heads away releases the slowdown. The crew also says when the brig is out of sight, so the merchant ahead is less likely to be mistaken for the guard.

| Off the coast | At the red buoys |
| --- | --- |
| ![The report names the French demand without claiming the distant sail is the brig.](siege-council/look-4-far.webp) | ![The garrison needs the ammunition that the patrol can seize.](siege-council/look-4-near.webp) |
| ![A turn to port keeps the orders visible.](siege-council/look-4-turn.webp) | ![The crew warns that the patrol can seize our only crate.](siege-council/look-4-partial.webp) |

![With an empty hold and a supplied fort the report gives the date of the count.](siege-council/look-4-stocked.webp)

**Replay.** The added right turn failed on the Round 3 build before the fix. On the revised build I tapped **A** and **D** separately at 14, 12, 9, 7 and 6 tiles, then held the turn. The report and the slower pace held at the instant of all ten taps. Each sustained turn cleared the report once without flicker. The brig stayed on station and the deadline held. The scripted southern run still gave six seconds to read and ten to steer. The northern crossing still drew the brig at four tiles. The permanent test includes the right turn and **N** to resume the southern course.

**Round 4 votes.** Astra and Opus each gave 9/10. Opus independently reproduced the timing and retreat in scripted play. Astra checked the code and captures. Both recommended clarifying what happens to a partial load. The final wording explains that a brig can seize the ammunition. A captain can still escape during the search.

![One crate aboard on the northern approach. The guard is in view and the crew points out the red square.](siege-council/look-4-sighted.webp)

**Limits.** On a steady course, an approaching ship or hull damage on shoals can replace the report and its buttons for 2.5 seconds. The slower pace holds. The crew can identify the nation demanding surrender from the public terms, but the merchant ahead has no nameplate at long range. The timing comes from scripted replays. A first-time player still needs to judge how it feels.
