# WP-8 · Draw the brig away

**The Port Indigo escort and Santa Luz crossing are playable on desktop.** The [second human playtest](blockade-council.md#second-human-playtest) led to a wider approach, a brig that weighs both shipments and a pause when it turns back. The trials open isolated copies of paused careers. The escort runs at half speed, including the race back to the quay. A boarding search still gives you 7.5 seconds of unpaused play.

## Take the fight off the voyage map

Run `make play-crossing` and choose **Engage the brig** or press **C**. The [voyage replay](blockade-council.md#voyage-escort-council) keeps the ships on their actual bearings and uses the wind, shoals and shore around the port. Press **Space** to sail and **V** to check the whole approach. The brig can seize the cargo even on the final approach to the pier.

For a slower merchantman try `make play-crown-reef`. For a brig within range of the patrol try `make play-bitter-bay`. The [two playtests](blockade-council.md#crown-reef-and-bitter-bay) compare a broadside with holding fire and follow a delivery through the Port Office and a reload.

For the northern route try `make play-runner` and **C**. For a more distant start try `make play-flank`. Choose **Sail ahead** and press **C** when the brig turns towards you. The order becomes available within three tiles. **G** opens the log. The original map orders still work if you prefer to sail past. This order is also available in ordinary careers. The [settlement replay](blockade-council.md#career-settlement-council) follows the actual ships, crew, ammunition, cargo and merchant’s statement through the return to the voyage.

After combat, **Enter** returns to the helm, opens prize orders or shows the fate of the crew. A surviving brig keeps her remaining crew, damage and ammunition. The fight costs two days. A save taken during the fight restarts that encounter, including the original cargo. A save after the fight keeps the result. The trial commands use disposable copies.

If you have a letter of marque or an apology for the brig’s flag, the order warns you before you attack. Engaging voids those papers. A delivery during repairs pauses the voyage and reports what reached the port. When you have a statement, you can send it from the Port Office. The [second settlement replay](blockade-council.md#settlement-round-2) shows both decisions.

## Fight for Cordelia’s passage

Run `make play-escort` for the [three-ship trial](blockade-council.md#first-tactical-playtest). The original three-crate [southern save](wp-8-flank.sav) supplies the captain, ship, ammunition, trader, cargo, patrol flag and port. The trial stages three approaches to Port Indigo with a Dutch brig and 24 hands. Its captain can cut off the merchant or defend against your attack. Cordelia chooses her own course. You can win without sinking the brig. The voyage map versions below remain available.

**[Choose an approach](blockade-council.md#variation-round-5).** Before setting sail or at the result, press **N** for the next crossing. Compare the open roadstead, the shoal below the north quay and the headland above the south quay. Wind, entry position, heading and coastline change together. **R** retries the same crossing. These are authored approaches to the same town. The trial does not yet draw the coast or wind from your voyage.

**[Battle camera](blockade-council.md#battle-camera).** The crossing opens paused with all three ships and the quay in view. Once you sail, the camera follows the two fighting ships. Arrows at the edge show direction and distance from your sloop. Press **V** or click **Overview** to see the whole crossing again. Press **V** to return to the fight. Either view works while paused.

**Controls.** Press **Space** to start. Click open water or use **A** and **D** to steer. Click a battery or press **Space** while sailing to fire the side that bears. **P** pauses and **F** switches between real time and four times speed. **R** retries. At the result, **Enter** reopens the same starting position. **Escape** returns to the title.

**[Incoming fire](blockade-council.md#did-the-brig-hit-us).** A red ring marks a hit on your sloop. The ship label shows what changed, and the lower-right panel reports the brig’s volley even when it is chasing Cordelia. The result counts the shots that struck you.

**[Taking the brig on defence](blockade-council.md#taking-the-brig-on-defence).** If the Dutch hooks catch first, defend your flag. Defeat their captain on deck and press **Enter** to take the brig or **X** to cast off. Holding out for a minute sends the boarders back to their own ship.

**[After the crossing](blockade-council.md#after-the-crossing).** The green panel confirms the delivery. If the brig is nearby, the fight continues. During the crossing you can retreat across a marked line. The lines disappear while the brig fights you. After delivery or seizure they stay gone. Sail clear by 7.5 lengths, break sight behind land, keep firing or press **B** to board when you draw alongside. If the brig takes the crates, her crew stows them before she makes for open water. Capturing her lets you recover what fits in your hold. Port Indigo only receives what Cordelia unloads.

**Replay evidence.** The sloop starts abreast of Cordelia. The wind now carries the captain towards the brig. The Dutch need eight uninterrupted seconds to seize the cargo. A sloop bearing down on them inside two ship lengths distracts them for six seconds after the threat passes. They defend themselves for twelve seconds after a broadside or a hit while in reach. The [keyboard and pointer replays](../../../internal/game/escort_test.go) cover no intervention, firing at the first opportunity, interrupting a seizure and closing under sail without firing. A shot clears the seizure immediately. Only unloading adds 13 crates to the market. [See the first tactical playtest](blockade-council.md#first-tactical-playtest).

**Practice mode.** `make play-escort` stages the [tactical encounter](../../../internal/battle/escort.go) on a separate chart. At the quay the [original merchant](../../../internal/game/escort.go) exchanges her actual shipment through the [normal port transaction](../../../internal/npc/npc.go). A seizure removes the load from her hold. Retry discards the trial’s changes. No damage, stock, standing, prizes or battle state passes into a regular career. Save data and the Coral Gate battery are unchanged.

## Watch Cordelia choose a berth

Run `make play-flank`. In the [southern trial](wp-8-convoy.sav) your sloop starts two tiles farther east than in the [original](wp-8-flank.sav). You carry 16 crates of ammunition, Cordelia carries 13 and the Dutch want to stop both shipments. Blue arrows show your heading. The gold trail shows Cordelia’s approach. The red arrow shows whom the brig is chasing.

1. Choose **Hold back** and **Wait here**. The Dutch take Cordelia’s 13 crates. Port Indigo receives none. You keep all 16. Choose **Retry trial** to reset the crossing.
2. Choose **Sail ahead**. At the pause try your own course with **A** or **D**. For a reproducible escape in this wind, tap **A** six times to steer 202° and press **Space**. When the brig turns back, choose **Hold position** then **Watch**. Cordelia unloads 13 crates while you keep all 16. Choosing **Sail on** instead leaves your sails set.
3. Try a shallower turn. Three taps of **A** put you within reach of the hooks. Cut loose to keep your cargo at the cost of your sails or give up the shipment to keep your sails intact.
4. You can also choose **Offer 16 crates** at the first turn. **Set full sail** cancels the offer. Confirm it and resume through the inspection to send the brig home with your ammunition. Your guns are empty. Cordelia must still reach the quay to deliver.

The [patrol](../../../internal/game/line.go) considers Cordelia once she is inside the four-tile perimeter and in sight. It takes an immediate opportunity to seize her shipment. Inside the perimeter it prefers her when she is at least as close and carrying at least as much. Outside, it gives up a chase for a smaller load, a nearer merchant or a sloop more than three tiles away. The brig can finish a search already in progress. The model uses actual cargo counts and tile distances. It does not simulate intelligence about either ship’s manifest.

The [runner’s approach](../../../internal/game/line_approach.go) starts within one tile of the buoys when the skipper can see the guard. She looks for a short passage that stays beyond the brig’s next move and grapple or uses land to break sight. She can afford one extra tile per gold of estimated margin per crate, up to three. Without a usable pair of carried price reports she allows one extra tile. These are tuning choices. She checks again each tick. A moving guard can close the gap. With no affordable detour she heaves to within two tiles of the guard. If the reported margin is zero or worse she can wait just outside the line. Otherwise she continues on the ordinary approach. The [movement pass](../../../internal/npc/npc.go) checks the selected step against traffic and applies the same wind and speed as any other passage.

## Get Cordelia into Port Indigo

Run `make play-runner` for the [northern trial](wp-8-north.sav). It uses the [earlier crossing](wp-8-runner.sav) with 16 crates aboard the sloop and Cordelia starting one tile farther north. Press **M** to see the chart and again to return.

1. Press **Space** and wait one second. At the pause tap **A** once and press **Space**. When the brig hooks your rigging, choose **Cut loose** or **Yield cargo**, then **Space**. Cutting free leaves you with 16 crates and 60% sails. You sail 30% slower until you pay 2g for repairs. Yielding spares your sails.
2. Compare a wider turn at the first pause. Keep the brig moving away from the harbour and hold position when it turns back. Watch Cordelia unload.
3. After delivery, furl with **3** and press **Space**. The next merchant, Zimoslav, diverts with both crates when the brig returns to guard the port. If you yielded your cargo, he delivers both at Port Indigo.

## Take your own cargo through Santa Luz

Run `make play-patrol`. This [crossing](wp-8-patrol.sav) starts at tick 400 on seed 10 with six crates, a [marked destination](wp-8-chart.webp) and a following wind. Press **Space**. At the warning you can steer to avoid the red square. Press **Space** again to sail straight into the search.

- **Surrender.** Press **3**, then **Space**. Furling while the search is running also pauses for confirmation. Press **1** to reconsider. [The Dutch take six crates](wp-8-yield.webp). Their market gains the crates only when the brig docks. Holding the original course also loses the cargo after 7.5 seconds of sailing.
- **Escape.** At the search tap **A** once. The green ring shows the first tile outside the search. Press **Space**. You arrive with all six crates after five seconds, with one point of hull damage. Choosing half sail with **2** after turning adds 1.25 seconds but saves the hull.
- **Deliver.** Press **Enter** to dock, **M** to trade and **Down** to select ammunition. Press **V** three times. The third sale earns 12 Spanish standing and one service toward Harbour Protector. Sell the rest with **A**, **V**. Stock rose from 5 to 11 and the purse from 50g to 109g. Docking alone paid nothing.

## Orders and saves

During a war, phase two sends the free patrol to the opposing port with the most goods landed last month. Ties go to the lower port ID. The opening pair and the defender’s last port are exempt. A front skips the order without imports, a free berth or a crossing within one month’s estimated sailing distance in a fresh following wind. Weather and traffic can still delay arrival. The single ship stays committed until it returns, including across a change of month. It cannot provide an escort at the same time.

The brig watches a four-tile perimeter. Other merchants approaching with the restricted good choose the nearest reachable alternative buyer. The first loaded runner keeps the original shipment. Departures, empty ships and unrelated goods pass. An eligible Harbour Protector gets one inspection-free flagship passage per issuer per year. Market prices still follow stock. The smaller legacy chart and both Coral Gate trials keep their existing routes.

The [southern replay](../../../internal/game/line_approach_test.go) checks the brig’s choice with only the cargo changed, a failed delivery, retry, a 900-frame pause and a gain of exactly 13 crates at unloading. The [northern replay](../../../internal/game/line_test.go) checks the cost to the sloop and the next merchant’s route. The original three-crate saves still load. The old suggested turn now leaves Cordelia exposed. No new save fields were needed for this revision.

Optional save fields hold the current month’s imports, orders on the existing navy ship and the year of each patent passage. Optional fields on the patrol order remember the chase, the reversal, any pending hook order, the cost of the escape and which later merchant has already been reported. Older saves start with those fields unset. The [game tests](../../../internal/game/line_test.go) cover natural dispatch, the two routes, saves during a search and return, capacity, stolen goods, the annual exemption and the standing award. The fourteen-year escort run checks both Dutch partners. The [merchant test](../../../internal/npc/port_calls_test.go) checks the diversion preserves the shipment.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 240 go test ./internal/npc ./internal/game -run 'TestDivertLoadedTrader|TestPortCallsAtExchange|TestLine|TestNaval|TestNavy|TestTraderReplay|TestBlockade|TestSiege|TestRelief|TestBosunOrdersAcrossReload|TestPaydayAcrossSaveAndDock' -count=1
CAPTURE_ONLY=wp-8 CAPTURE_DIR="$PWD/captures" timeout 240 go test -tags capture -count=1 ./internal/game
timeout 240 make
timeout 2400 make test
```

## Integration

The local orders and markings live in [line_helm.go](../../../internal/game/line_helm.go) and [line_orders.go](../../../internal/game/line_orders.go). The captain steers while paused. The escort gives no suggested turn. A green escape marker still appears during an actual search. Only a temporary trial that starts with a visible runner offers a retry. The trial path stays in memory and expires on continuing past the result. The [camera](../../../internal/world/render.go) keeps the sloop clear of the lower left panel. [Pirate sightings](../../../internal/game/pirate_sight.go) reserve their label space. The shared hooks are the sailing draw pass and stop state in [main.go](../../../internal/game/main.go), the [travel clock](../../../internal/game/travel.go), [sail controls](../../../internal/game/sailing_tick.go), [orders](../../../internal/game/input.go), [helm speed](../../../internal/game/helm.go), [notices and hit targets](../../../internal/game/notice.go), [patrol sighting](../../../internal/game/navy_sight.go), [chart guide](../../../internal/game/chart_course.go) and [merchant](../../../internal/game/merchant.go). Treasure clues and lighthouse directions keep their space on the chart when present. The blue course projects a heading over water. The risk forecast runs the sloop and brig ahead for up to nine ticks under the current wind. Other traffic stays fixed in the forecast. Changes in wind, traffic or course can change the outcome.

## Next playable step

The [career crossing](../../../internal/game/voyage_escort.go) uses the ordinary [battle settlement](../../../internal/game/battle.go) and [port call](../../../internal/game/line.go). Optional fields preserve the brig and, after an early victory, the protected shipment until unloading in the same month. The [replays](../../../internal/game/voyage_escort_test.go) cover defence, prize orders, delivery, seizure, surrender, reloads and the two days of recovery. Next, play a fresh blockade away from Port Indigo and follow the signed statement into the Port Office. Watch whether the engagement range gives a slower flagship enough room in a headwind.

Longer-term changes of calling and a privateer with a specific letter remain with the nations and people lane. Company sloop sales count as imports, while inspection and the patent passage currently apply to the flagship. The [Coral Gate trial](career-blockade.md) remains available for tactical gunnery.
