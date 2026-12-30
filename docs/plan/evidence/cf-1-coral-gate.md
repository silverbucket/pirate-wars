# The siege of Coral Gate

Run `make play-blockade` on desktop. Closing the game discards the trial saves. Start again for a different crossing.

English troops are bombarding the French fort. Captain Thorne's brig guards the harbour. You and the merchant each carry enough powder to save the town. The garrison needs six crates in the market at dawn on 21 March. You have 20 days. Time at sea counts toward the deadline. The calendar stops during combat and each fight costs two days afterwards.

![The fort fires while the English brig turns to intercept the two powder carriers.](cf-1c-fire.webp)

## CF-1C · Three ways through the channel

1. **Test the guard.** Press **Space** and hold course. When Thorne crosses your bow, read the time left. Press **Enter**, then **N** and **Space** to try again. Both ships keep their damage.
2. **Escort the merchant.** From a fresh start, press **A** twice and **Space**. When Thorne follows you northeast, about ten seconds at default speed, pause with **P**. Tap **A** seven times to turn west to 248° and resume with **Space**. Watch the merchant slip behind the brig as you cross the retreat line. Press **Enter** and resume sailing so the merchant can unload.
3. **Run your own powder in.** Press **A** four times and **Space**. After about eight seconds click the gold diamond by the pier. Correct your course as the ship turns. Press **Space** when your guns bear to fire chain. At the quay, press **Enter** to return to the helm and **Enter** again to dock. Press **M**, **Down**, **3**, **V** to sell all six crates of powder. Leave with **Esc** twice. Compare with keeping the powder aboard when the merchant is still outside.

The crossing report explains who got through. Press **Enter** to return to the helm. The fort decides the siege separately at dawn. See [the results and scripted crossings](career-blockade.md) for both outcomes.

![An escort gets French credit before the merchant unloads.](cf-1c-escort.webp)

## CF-2 · Return after the decision

If the French hold, your help earns up to six points of French standing. Protecting the merchant earns another twelve at the crossing. On the next visit press **W** to hear the collector. The French want powder and Kit to escort the wounded. The English want the name of Kit’s captain. If you saved the merchant, Kit offers a safe landing without asking for cloth. [Follow Kit to the next port](career-occupation.md#round-8) to see how each decision plays out.

![Coral Gate acknowledges the supply run and invites you to speak to the collector.](cf-2-defence.webp)

## Earlier trials

Run `make play-siege` to compare with the open harbour. **CF-1A** changed how torn sails affect speed and turning. A duel can continue after five minutes. **CF-1B** lets you cover the merchant against Crane, a pirate who wants part of her cargo. In that encounter the harbour itself stays open.

## What we checked

Scripted play used the game's keyboard and pointer handlers, battle simulation and desktop renderer. On a straight course the brig turned us back with 18 days left. The escort got through without firing a shot and kept the French flag flying. On the solo run the English took the town when we kept our cargo. Selling the same six crates saved the fort. The dock showed the reward beside the invitation without running into the frame.

The [crossing tests](../../../internal/game/blockade_test.go) cover repeat attempts, replay, checkpoints and both flags. The [siege tests](../../../internal/game/siege_test.go) check the deadline and credit. The [pilot tests](../../../internal/game/occupation_test.go) follow decisions into the next port.

This trial uses a fixed channel and wind. Fort fire makes the brig turn away and deals no hull damage. Ordinary careers do not generate sieges yet. Before expanding to career patrols, play the approach without the directions above and check whether you can tell who is being chased, how to draw the guard away and what saved the town.
