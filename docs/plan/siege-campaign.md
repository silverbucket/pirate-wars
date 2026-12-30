# The siege of Coral Gate

**Agreed direction, 29 December 2026.** A siege unfolds over several visits. You can help either side, change the course of the fighting and return to see who governs the port. Run `make play-campaign` on desktop to try the two landings. The [earlier trial](evidence/cf-1-coral-gate.md) covers the crossing, a single powder deadline and the next visit.

## Play the campaign

The trial opens on 1 March with sails set and the helmsman ready to sail to Coral Gate. Click **Sail to the fort** or press **Space**. Follow the blue ring around your sloop. The watch pauses when the English boats come within reach. The fort flies French colours. Resume without firing to see what the landing costs the town.

You can take the wheel by turning or changing sail. **3** furls the sails, **W** raises them and **N** puts the helmsman back on the marked course. After the first landing, **Sail east (J)** takes you around the pier from the west quay. It leaves any route you plotted yourself alone. Close and relaunch for a fresh attempt. Trial saves disappear on exit.

- **Defend the French.** Click the English boats or press **Q** as they approach. Confirm the first shot by repeating the order. Space cancels. A volley sinks one boat and costs one crate of powder. Give the crew one game day to reload. Two hits stop the landing. Near the quay you can also sink one boat, dock and sell two crates to stop the other.
- **Support the English.** Click the French battery or press **E**. Two hits silence the fort for this wave. The French remount their guns between attacks. Use **J** from the west berth or plot your own course around the pier. Silence both guns at each landing to protect both waves.
- **Supply the fort.** Press **Enter** at the quay. Sell ammunition at the market. The first sale asks you to confirm the French alliance. Press **V** again to confirm or **Esc** to leave. The west garrison keeps the first delivery of up to three crates, even if your guns do some of the work. After the first attack, come back to supply the east battery or sail southeast past the pier, then northeast to intercept the boats.

Your first shot or confirmed arms sale commits you for this siege. You lose up to six standing with the opposing nation once. Each landing you help repel or shield earns up to three standing immediately. The final dispatch totals the two awards. You keep the first award even if the second landing goes against you. Unused surplus and crates you buy back do not earn credit. You can also stay out of it.

The first defence takes three crates if you leave both boats afloat. A partial delivery buys a day per crate. Repelling the first attack buys four days and keeps the wall intact. A breach doubles the second defence from three crates to six. A merchant can bring two more crates if she reaches the quay. Watch the remaining shortfall change when she unloads. Both final routes pass beyond the west berth. Press **M** to plot a course to the water east of the pier, then **N** to sail. If the wall falls, the launches head for the far beach. Waiting at anchor leaves them out of reach. The west battery starts with a shot loaded. In the east the garrison needs two crates to sink one unprotected boat even if it cannot hold the fort. Silencing both guns saves the landing party. Compare the boats and wreckage during each pause.

![The west wall fell. The English approach from the east and the crew offers a course around the pier.](evidence/siege-council/watch-west.webp)

## The east battery’s powder

After the first landing, watch the east battery. It waits for powder even if you saved the west wall. Once two crates reach shore, the guns can fire. One shot can sink a boat. The fort still needs help to turn back the other one.

The merchant marks the garrison’s ammunition **Reserved**. Until the landing, the gunners keep up to two crates from supplies you didn’t deliver yourself. Only the surplus and your own deliveries are for sale. Taking your crates back reduces your contribution. A smaller ship sent ashore gets the same terms when it arrives. [See the replay and screenshots](evidence/siege-council.md#follow-up-the-east-battery).

**Stop rule.** From the west berth, try to buy the relief shipment after it lands. Stop if a captain or a ship’s boat can take the gunners’ two crates, if the battery fires too early, or if the reserve persists after the siege. Check that the captain can still reclaim a personal delivery and loses credit for it.

## What the prototype proves

The [scripted crossings](../../internal/game/assault_test.go) cover standing aside, intervening after the breach, silencing a stocked battery, supplying the fort through the market and reloading both results. A [desktop replay](../../internal/game/assault_capture_test.go) also clicked a visible boat. The dispatch now leaves the flag and wall visible. See the [council playthroughs](evidence/siege-council.md) for the changes between rounds.

![The capture notice reports the captain's part in the assault and the change in English standing.](evidence/siege-council/7-fall.webp)

The two landings follow staged approaches. The guns on the ridge illustrate the bombardment and cannot damage your ship. A clear shot within three tiles always hits. This trial starts inside the blockade and does not generate wars, link two separate saves or simulate a roaming invasion fleet. The following sections describe the campaign we want to build toward.

## Where the siege meets the career

[Career blockades](evidence/wp-8-patrol.md) already put a real patrol on station. [Settlement terms](evidence/career-occupation.md#play-the-crossing) already let towns hold, surrender, negotiate or change hands again. Those ports still trade their stores freely. Coral Gate tests what happens on the beach.

**Approach trial.** Run `make play-approach` to start 18 tiles east of Sable Cove. Press Space and R. The crew warns you when your course takes you toward the buoys within 14 tiles of a port facing surrender. You can steer away or furl sails without accepting an order. At nine tiles a fast ship carrying the embargoed cargo gets more time to turn. Four tiles still marks the crossing. [Compare the two routes through the islands](evidence/siege-council.md#the-approach-to-a-besieged-port).

**Playable in wide-sea careers.** Run `make play-settlement` and let the first count pass without unloading. The French launch their boats on 25 November. The English have four days to get three crates of ammunition ashore. Dock and visit the Port Office (**Enter**, **F**) to sell ammunition or negotiate joint inspections. You can also lure the brig away or stand by and watch the flag change.

The boats advance during the final watch of an ammunition blockade. They turn back when the fort has the required stores. Buying the ammunition back can put the town in danger again. The blockade still owns the deadline, market, witnesses, standing and flag. The career boats show the current threat. Only Coral Gate has direct fire orders and two waves. [Compare the two trials](evidence/siege-council.md#follow-up-orders-at-the-helm).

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
