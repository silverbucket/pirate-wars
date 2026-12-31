# The siege of Coral Gate

**Agreed direction, 29 December 2026.** A siege unfolds over several visits. You can help either side, change the course of the fighting and return to see who governs the port. Run `make play-campaign` on desktop to try the two landings. The [earlier trial](evidence/cf-1-coral-gate.md) covers the crossing, a single powder deadline and the next visit.

## Play the campaign

The trial opens on 1 March with sails set and the helmsman ready to sail to Coral Gate. Click **Sail to the fort** or press **Space**. Follow the blue ring around your sloop. The watch pauses when the English boats come within reach. The fort flies French colours. Resume without firing to see what the landing costs the town.

You can take the wheel by turning or changing sail. **3** furls the sails, **W** raises them and **N** puts the helmsman back on the marked course. After the first landing, **Sail east (J)** takes you around the pier from the west quay. It leaves any route you plotted yourself alone. Close and relaunch for a fresh attempt. Trial saves disappear on exit.

**Study the plan first.** Once in range, press **Q** or **E** once, or click the side you want to help. An early order tells you how to get closer. The fixed guns can come into reach before the moving boats. The harbour stays paused while you find the first target, study the guns and read the cost of joining. **Esc** returns to the paused map without committing. **Enter** or **Start battle** starts the action. The second landing has its own briefing.

- **Defend the French.** Choose **Q** or click the boats. Hit a launch to break her oars, then hit her again to sink her. Each has a separate route and time to shore. If one slips through, dock at the west quay and sell two crates to stop the other half of the landing party.
- **Support the English.** Choose **E** or click the French battery. Break each gun emplacement with two hits before the boat on that side lands. After the west fight the French remount their guns in the east.
- **Supply the fort.** Press **Enter** at the quay. Sell ammunition at the market. The first sale asks you to confirm the French alliance. Press **V** again to confirm or **Esc** to leave. The west garrison keeps the first delivery of up to three crates, even if your guns do some of the work. After the first attack, come back to supply the east battery or sail southeast past the pier, then northeast to intercept the boats.

Your first confirmed intervention or arms sale commits you for this siege. You lose up to six standing with the opposing nation once. Each landing you help repel or shield earns up to three standing immediately. The final dispatch totals the two awards. You keep the first award even if the second landing goes against you. In English service you earn one standing for opening a single beach if the landing party gets ashore. To win the final rescue you must silence both eastern batteries. England can take the fort without your help. Unused surplus and crates you buy back do not earn credit. You can also stay out of it.

### Take the helm

The harbour fight starts under sail. The campaign calendar waits. Hold **A** or **D** to turn. **W** and **S** step between furled, half and full sail. Gold fans show where the guns can reach. **Click** inside one to send a broadside along that bearing, or fire straight along the dots with **Q** on the port side and **E** on the starboard side. At full range the ball takes just over two seconds to reach its mark. Aim for the white ring ahead of the launch. The target outline turns green when a loaded battery can bear. Each working gun uses one round. The two sides load independently in 3.8 seconds.

Watch the red ring. The gunners aim for where you’re heading. Circle back to bring the opposite guns to bear, or shorten sail so the shot falls ahead. A hit costs 23 hull and delays both gun crews. A clean dodge gets the guns ready as soon as the last ball lands. **P** pauses. Press **Esc** twice to withdraw. You keep damage, spent rounds and any targets destroyed. At 15% hull or less the crew pulls away. You get one fight per landing. You can still supply the French before the campaign deadline.

Damage carries across the pier. If you’re still at the west quay, the crew quotes the shipyard’s repair price before you leave. Dock with **Enter**, open the shipyard with **S** and repair with **R**. The work costs gold and takes no campaign time.

In the east the right boat rushes the beach while the other takes the long way around. A breach gives the fast boat a head start. Hit the escort to slow enemy fire, or risk passing under its guns. Sail south of the pier to cross between beaches.

![Turning to bring the loaded guns around](evidence/siege-council/combat-3-turn.webp)

The first defence takes three crates if you leave both boats afloat. A partial delivery buys a day per crate. Repelling the first attack buys four days and keeps the wall intact. A breach doubles the second defence from three crates to six. A merchant can bring two more crates if she reaches the quay. Watch the remaining shortfall change when she unloads. Both final routes pass beyond the west berth. Press **M** to plot a course to the water east of the pier, then **N** to sail. If the wall falls, the launches head for the far beach. Waiting at anchor leaves them out of reach. The west battery starts with a shot loaded. In the east the garrison needs two crates to sink one unprotected boat even if it cannot hold the fort. Silencing both guns saves the landing party. Compare the boats and wreckage during each pause.

![The west wall fell. The English approach from the east and the crew offers a course around the pier.](evidence/siege-council/watch-west.webp)

## The east battery’s powder

After the first landing, watch the east battery. It waits for powder even if you saved the west wall. Once two crates reach shore, the guns can fire. One shot can sink a boat. The fort still needs help to turn back the other one.

The merchant marks the garrison’s ammunition **Reserved**. Until the landing, the gunners keep up to two crates from supplies you didn’t deliver yourself. Only the surplus and your own deliveries are for sale. Taking your crates back reduces your contribution. A smaller ship sent ashore gets the same terms when it arrives. [See the replay and screenshots](evidence/siege-council.md#follow-up-the-east-battery).

**Stop rule.** From the west berth, try to buy the relief shipment after it lands. Stop if a captain or a ship’s boat can take the gunners’ two crates, if the battery fires too early, or if the reserve persists after the siege. Check that the captain can still reclaim a personal delivery and loses credit for it.

## What the prototype proves

The [scripted crossings](../../internal/game/assault_test.go) cover both flags, recovery after two misses, uncontrolled fire, withdrawal, split defence, supply and saved results. The [desktop replay](../../internal/game/assault_capture_test.go) uses the same helm orders. See the [combat report](evidence/siege-council.md#combat-at-coral-gate) for the latest votes and evidence.

![The final dispatch reports the change of flag and the captain’s standing.](evidence/siege-council/combat-3-fall.webp)

The two landings follow staged approaches. The close fight uses arcade steering and range on a fixed harbour chart. No wind calculation or crew casualties apply there. The voyage receives the outcome when the fight ends. This trial starts inside the blockade and does not generate wars, link two separate saves or simulate a roaming invasion fleet.

## Where the siege meets the career

[Career blockades](evidence/wp-8-patrol.md) already put a real patrol on station. [Settlement terms](evidence/career-occupation.md#play-the-crossing) already let towns hold, surrender, negotiate or change hands again. Those ports still trade their stores freely. Coral Gate tests what happens on the beach.

**Approach trial.** Run `make play-approach` to start 18 tiles east of Sable Cove. Press Space and R. The crew warns you when your course takes you toward the buoys within 14 tiles of a port facing surrender. You can steer away or furl sails without accepting an order. At nine tiles a fast ship carrying the embargoed cargo gets more time to turn. Four tiles still marks the crossing. [Compare the two routes through the islands](evidence/siege-council.md#the-approach-to-a-besieged-port).

**Playable in wide-sea careers, 31 December 2026.** When a brig demands surrender over ammunition, sail through the patrol to the town. A search or pursuit must end before you can fight. Alongside the quay, **Q** previews the defence and **E** previews covering the invaders. Study the paused plan, then press **Enter** to join or **Esc** to back out. Docking, negotiating joint inspections and drawing the brig away remain options. Other blockades still turn on trade and diplomacy.

The garrison counts its stores after four days and again after eight. If the fort has enough at the first count, the brig withdraws. Otherwise the second wave attacks around the pier with an escort. Destroy both targets in the first fight and the fast boat loses its head start in the second. If the fort still falls short at the final count, the existing surrender rules decide who governs the port.

- **Defend the town.** Each boat sunk cuts the initial three-crate requirement by one, down to one crate. Sink both boats in the final wave and the fort can hold even with empty stores.
- **Cover the invasion.** Each battery silenced adds one crate to what the garrison needs. A trader can still bring enough to save the town. Both sides see the updated shortage at the market and the Port Office.
- **Choose once per siege.** Starting combat costs up to six standing with the enemy. Each wave earns one standing for one target or three for both. Withdrawal uses that attempt. Damage, ammunition used, allegiance and completed attacks survive a save. Combat never creates cargo or awards credit for a delivery.

**Sable Cove example.** `make play-settlement` opens the career on 21 November with the French attacking an English town. Sink both boats, then sell one sealed crate before 25 November to drive off the brig. Keep the crate and the second attack comes on 25 November. The final count is on 29 November.

| At the quay | Paused before combat |
| --- | --- |
| ![The English need three crates within four days.](evidence/siege-council/career-orders.webp) | ![The captain can review the firing arcs and the cost in French standing.](evidence/siege-council/career-plan.webp) |
| **Back from the first fight** | **Covering the invasion in a separate run** |
| ![The wrecks mark two boats sunk. The fort needs one more crate.](evidence/siege-council/career-return.webp) | ![The English escort, pier and incoming shell split the approach.](evidence/siege-council/career-pier.webp) |

These frames come from the [automated renderer](../../internal/game/settlement_capture_test.go). The [career checks](../../internal/game/career_landing_test.go) cover both flags, ammunition, partial relief, standing and reloading between landings.

**Stop rule.** Stop if a captain sees two deadlines, earns twice for the same delivery, or sees an assault continue after the blockade lifts.

## What survives the crossing

The blockade controls passage through the harbour. The naval encounter decides who gets through, who withdraws and what damage the ships take. The siege continues on the voyage calendar. It tracks who still threatens the town, what has reached the garrison and whether the fort can answer the next attack.

Drawing the brig away might save a merchant while leaving the enemy fleet intact. Driving the fleet off suspends the threat of surrender. The defenders can use the respite to repair. If the attackers withdraw for good, the siege lifts. An empty market alone can never change a flag.

## First playtest · Come back under fire

Use the same Coral Gate starting position. Give the captain a reason to return before the final assault. Keep the existing crossing available for comparison.

1. **Approach.** English guns flash on the ridge. Smoke drifts across the town. The French fort fires back. A powder ship is making for the pier. From the helm you can see which guns are firing and which ship is in danger.
2. **Intervene.** Escort the merchant, deliver powder yourself, intercept relief for the English or sail away. Count the cargo when it reaches the fort. A partial delivery should buy useful time. A ship that turns back with a full hold has delivered nothing.
3. **Return.** After a successful delivery, the shore battery answers the next bombardment and keeps the landing boats offshore. If relief failed, the battery falls silent, a breach opens and the boats move in. A second relief run can still save the defenders. Show the remaining days and a sailing estimate before the captain sets out.
4. **Decide the port.** If the attackers remain in position after repeated failures to supply the fort, announce surrender terms and give the captain a final chance to act. Show the assault, withdrawal or lowering of the flag on the water. Tell the captain which action mattered and award national standing once for each distinct deed. Keep the damage visible on the next visit.

Use the ships, guns, colours and ruined masonry to tell the story. Give the crew one useful line when the situation changes. For example, “The west battery has gone quiet, Captain. If we bring powder before the boats land, the gunners can still drive them back.”

## Playtest checks

- Sail away after the same naval victory twice. Unload the powder on only one run. On return, can you tell which fort is in trouble before opening a menu?
- Lose the first crossing, repair and come back. Is there time to make a meaningful second attempt? Can a late delivery change the outcome?
- Turn back the merchant for the attackers. Can you see what your intervention cost the town, and does the new authority remember it?
- Drive off the attacking fleet, or end the war before the assault. Check that the town cannot surrender to an absent enemy. Repeat across save and reload.

**Stop here if the player believes winning the duel won the siege.** Revise the approach and the return before adding more encounters.

## After the trial

Bring in reinforcements from both sides along real routes through [WP-8](06-world-people.md). Let an incoming squadron renew the attack or break it. Test a captain who never intervenes. Before enabling repeated sieges in ordinary careers, check recovery time, the last accessible refuge of each nation, outstanding contracts and the balance of flags over a full career. A war can last years and contain several distinct operations.
