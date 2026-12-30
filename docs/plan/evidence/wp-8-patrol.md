# WP-8 · Draw the brig away

**The live patrol and the new merchant approach are playable on desktop.** The [screenshot report](blockade-council.md) compares the original version with each design round. All three trials open isolated copies of paused wide-sea careers. Action runs at one-fifth speed near the blockade and drops to one-tenth when the brig turns back or closes to two tiles in pursuit outside the buoys. You can steer at the usual rate even while paused.

## Watch Cordelia choose a berth

Run `make play-flank`. This [paused career](wp-8-flank.sav) starts from the same crossing as `make play-runner`, with Cordelia moved to the southern approach and facing west. The wind, date, crew, player ship, Dutch brig and 13 crates are unchanged. The gold trail shows the berth she is aiming for while the guard and other traffic hold their present positions. When the brig turns to chase you, hollow gold rings show where Cordelia could go if you open a gap. [Compare the screenshots](blockade-council.md#merchant-council).

1. Choose **Furl** and **Resume** or press **3**, **Space**. The helm immediately shows what holding back risks. Cordelia skirts the buoys toward the western berth, then heaves to when the route closes. The brig moves alongside and takes all 13 crates. The port receives none.
2. Restart and press **Space**. At the turn press **A** once and the **left arrow** eight times to reach 231°. Resume at full sail. Cordelia cuts north behind the brig. The port gains 13 crates when she unloads. You keep all three of yours, but the brig can return.
3. Restart and choose **Resume**. When the brig turns, choose **Furl** and **Resume**. Resume after the search warning and again after the seizure. The brig takes your three crates home. Watch Cordelia unload at the quay. The patrol ends.

The [runner’s approach](../../../internal/game/line_approach.go) starts within one tile of the buoys when the skipper can see the guard. She looks for a short passage that stays beyond the brig’s next move and grapple or uses land to break sight. She can afford one extra tile per gold of estimated margin per crate, up to three. Without a usable pair of carried price reports she allows one extra tile. These are tuning choices. She checks again each tick. A moving guard can close the gap. With no affordable detour she heaves to within two tiles of the guard. If the reported margin is zero or worse she can wait just outside the line. Otherwise she continues on the ordinary approach. The [movement pass](../../../internal/npc/npc.go) checks the selected step against traffic and applies the same wind and speed as any other passage.

The [southern replay](../../../internal/game/line_approach_test.go) and [original crossing](../../../internal/game/line_test.go) use keyboard and pointer orders, compare the actual tracks, verify cargo and stock before and after the exchange, and check that a reload preserves the approach. No new save fields are needed. On 30 December, `make`, the focused tests and `make test` passed with 995 top-level passes and 12 skips in the full suite. The initial desktop run captured 48 scenes across all three trials. The second round captured 17 scenes of the southern approach. For a first human playtest, check whether a captain can predict the two turns from the arrows and tell when the 13 crates change hands.

## Get Cordelia into Port Indigo

Run `make play-runner`. The [runner save](wp-8-runner.sav) starts at tick 383 on seed 3. It stages the flagship’s approach, hold and mark. The market month, orders, wind and Cordelia’s shipment came from the simulation. The trial also sets the starting position and destination of Zimoslav, an existing merchant carrying two crates of ammunition, so he will try the same channel later. The blue wheel marks your sloop, the red anchor marks the Dutch brig and the gold ship marks Cordelia. The red arrow points at the target. Blue arrows preview your heading. Press **M** for the [world chart](wp-8-bearings.webp) and **M** again to return.

1. Press **Space**. After 2.5 seconds the brig turns to chase you. The game pauses and waits. Press **Space** again without steering and the brig turns back to intercept Cordelia when she reaches the buoys. Port Indigo receives nothing. [Holding back from the start](wp-8-taken.webp) with **3**, **Space** also loses the shipment.
2. Restart and press **Space**. At the turn tap **A** once and check that the [amber ring](wp-8-preview.webp) is south of the buoys. The brig can intercept this course. Press **Space**. The gap opens at tick 391. The brig [hooks your rigging](wp-8-hooks.webp) one tick later. Press **1** to cut loose or **3** to give up your cargo. Press **Space** to commit. After yielding, resume once more. At tick 396 the port gains 13 crates. Cutting free leaves you with three crates and 60% sails. Your speed drops 30% until you repair the ship for 2g. Yielding spares your sails.
3. For a [clean escape](wp-8-clear.webp), turn farther to port at the same pause. Press **A** once and tap the **left arrow** eight times, until the compass shows 231°. You can also hold the Left button. Look for a [green ring](wp-8-wide.webp). Stay at full sail and press **Space**. You keep all three crates and Cordelia delivers 13 at tick 395.
4. Restart, press **Space** and furl with **3** at the turn. Resume and let the inspection finish. The brig takes your three crates and sails home. Resume to watch Cordelia unload all 13 at tick 394.

5. To see the cost to the harbour, furl with **3** on the delivery report, then press **Space**. Wait until 24 April. If you got clear or cut loose, the [brig returns](wp-8-back.webp) to stop more cargo. After you yield, the [brig heads home](wp-8-withdrawn.webp) and the patrol is over. Keep watching until the report on Zimoslav. He [diverts to Windward with both crates](wp-8-diverted.webp) on the guarded route. After you yield he [unloads two crates at Port Indigo](wp-8-second.webp). The patrol’s orders expire on 1 May in either case.

You can still save a risky crossing under way. In the keyboard replay the captain resumed on 253°, waited two ticks (2.5 seconds) and [turned to 217°](wp-8-swing.webp) before the next tick. To try it yourself, pause as the brig comes directly north of you, then turn left until the heading reads 217°. The margin is narrow. On this course the brig never hooked the sloop, and Cordelia reached the quay with all 13 crates.

## Take your own cargo through Santa Luz

Run `make play-patrol`. This [crossing](wp-8-patrol.sav) starts at tick 400 on seed 10 with six crates, a [marked destination](wp-8-chart.webp) and a following wind. Press **Space**. At the warning you can steer to avoid the red square. Press **Space** again to sail straight into the search.

- **Surrender.** Press **3**, then **Space**. Furling while the search is running also pauses for confirmation. Press **1** to reconsider. [The Dutch take six crates](wp-8-yield.webp). Their market gains the crates only when the brig docks. Holding the original course also loses the cargo after 7.5 seconds of sailing.
- **Escape.** At the search tap **A** once. The green ring shows the first tile outside the search. Press **Space**. You arrive with all six crates after five seconds, with one point of hull damage. Choosing half sail with **2** after turning adds 1.25 seconds but saves the hull.
- **Deliver.** Press **Enter** to dock, **M** to trade and **Down** to select ammunition. Press **V** three times. The third sale earns 12 Spanish standing and one service toward Harbour Protector. Sell the rest with **A**, **V**. Stock rose from 5 to 11 and the purse from 50g to 109g. Docking alone paid nothing.

## Orders and saves

During a war, phase two sends the free patrol to the opposing port with the most goods landed last month. Ties go to the lower port ID. The opening pair and the defender’s last port are exempt. A front skips the order without imports, a free berth or a crossing within one month’s estimated sailing distance in a fresh following wind. Weather and traffic can still delay arrival. The single ship stays committed until it returns, including across a change of month. It cannot provide an escort at the same time.

The brig watches a four-tile perimeter. Other merchants approaching with the restricted good choose the nearest reachable alternative buyer. The first loaded runner keeps the original shipment. Departures, empty ships and unrelated goods pass. An eligible Harbour Protector gets one inspection-free flagship passage per issuer per year. Market prices still follow stock. The smaller legacy chart and both Coral Gate trials keep their existing routes.

The desktop build, focused tests and full test suite passed. Scripted desktop play captured the approach, turn, inspection, delivery, seizure, arrival and sale. At 60 updates per second the pointer test clicked Resume, waited ten seconds at the forced pause and compared resuming straight with clicking Left and resuming. The inspection test verified that the cargo was still aboard at frame 449 of the search and was seized at frame 450. Human feedback on the revised timing is still due. The browser-only save test is separate and was not run.

Optional save fields hold the current month’s imports, orders on the existing navy ship and the year of each patent passage. Optional fields on the patrol order remember the chase, the reversal, any pending hook order the cost of the escape and which later merchant has already been reported. Older saves start with those fields unset. The [game tests](../../../internal/game/line_test.go) cover natural dispatch, the two routes, saves during a search and return, capacity, stolen goods, the annual exemption and the standing award. The fourteen-year escort run checks both Dutch partners. The [merchant test](../../../internal/npc/port_calls_test.go) checks the diversion preserves the shipment.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 240 go test ./internal/npc ./internal/game -run 'TestDivertLoadedTrader|TestPortCallsAtExchange|TestLine|TestNaval|TestNavy|TestTraderReplay|TestBlockade|TestSiege|TestRelief|TestBosunOrdersAcrossReload|TestPaydayAcrossSaveAndDock' -count=1
CAPTURE_ONLY=wp-8 CAPTURE_DIR="$PWD/captures" timeout 240 go test -tags capture -count=1 ./internal/game
timeout 240 make
timeout 2400 make test
```

## Integration

The local orders and markings live in [line_helm.go](../../../internal/game/line_helm.go). The [camera](../../../internal/world/render.go) keeps the sloop clear of the lower left panel. [Pirate sightings](../../../internal/game/pirate_sight.go) reserve their label space. The shared hooks are the sailing draw pass and stop state in [main.go](../../../internal/game/main.go), the [travel clock](../../../internal/game/travel.go), [sail controls](../../../internal/game/sailing_tick.go), [orders](../../../internal/game/input.go), [helm speed](../../../internal/game/helm.go), [notices and hit targets](../../../internal/game/notice.go), [patrol sighting](../../../internal/game/navy_sight.go), [chart guide](../../../internal/game/chart_course.go) and [merchant](../../../internal/game/merchant.go). Treasure clues and lighthouse directions keep their space on the chart when present. The blue course projects a heading over water. The risk forecast runs the sloop and brig ahead for up to nine ticks under the current wind. Other traffic stays fixed in the forecast. Changes in wind, traffic or course can change the outcome.

## Next playable step

Connect a decision to fight the inspecting brig to the existing duel and its consequences. The [patrol fight](../../../internal/game/patrol.go) currently binds its opponent and settlement to the customs cutter. A blockade fight needs to carry the actual navy brig through battle, recovery and return without creating a second ship or charging twice. Coordinate the ammunition transfer with the battle lane. Longer-term changes of calling and a privateer with a specific letter remain with the nations and people lane. Company sloop sales count as imports, while inspection and the patent passage currently apply to the flagship. The [Coral Gate trial](career-blockade.md) remains available for tactical gunnery.
