# WP-8 · Draw the brig away

**The helm revision is playable on desktop, 30 December 2026.** Both trials open isolated copies of paused wide-sea careers. In the first replay the initial course delivered Cordelia’s shipment in 2.25 seconds without a helm order. The revised approach pauses when the brig changes targets. The nearby action runs at one-fifth speed. Steering responds at the usual rate.

## Get Cordelia into Port Indigo

Run `make play-runner`. The blue wheel marks your sloop, the red anchor marks the Dutch brig and the gold ship marks Cordelia. The number beside her name is the powder still aboard. Your sloop carries three crates of the same cargo. The red arrow shows whom the brig is chasing. The blue arrows project your next four moves and change as you steer, even while paused.

![The brig holds the red line as Cordelia approaches Port Indigo.](wp-8-runner.webp)

Press **M** for the [world chart with bearings from your ship](wp-8-bearings.webp). Press **M** again to return. You can click the orders beside the water or use their keys.

1. Press **Space**. After 2.5 seconds the brig turns from Cordelia to you. The game pauses and waits for orders. Pressing **Space** again on the same heading lets the brig get alongside for an inspection.
2. To draw the brig out, tap **A** once at the pause. The blue course bends south across the red buoys. Press **Space** and hold that course. The brig follows the sloop south. After 7.5 more seconds the buoys turn green and hollow. Cordelia still carries all 13 crates.
3. At tick 392 Cordelia unloads. The market gains exactly 13 powder. The green report explains how your turn helped. The game stays paused with all three ships and the quay in sight.
4. Restart and press **3** to furl before the first **Space**. At tick 389 the brig draws alongside Cordelia, takes all 13 crates and turns home. Port Indigo receives none. The red report shows who lost the cargo and who took it.

![The brig switches targets and the game waits for a turn at the buoys.](wp-8-turn.webp)

![The Dutch seize Cordelia’s cargo and set off home.](wp-8-taken.webp)

![The brig follows the sloop outside the buoys. Cordelia still carries the powder.](wp-8-gap.webp)

![The port receives the powder when Cordelia unloads.](wp-8-landed.webp)

The [runner save](wp-8-runner.sav) starts at tick 383 on seed 3. It stages the flagship’s approach, hold and mark. The market month, orders, wind and inbound merchant came from the simulation. The same interception happens without moving the flagship there.

## Take your own powder through Santa Luz

Run `make play-patrol`. This [crossing](wp-8-patrol.sav) starts at tick 400 on seed 10 with six powder, a marked destination and a fresh following wind. Press **M** to see the restricted good and request on the chart. Press **M** again to return.

![The chart shows the powder restriction and three-crate request before departure.](wp-8-chart.webp)

- **Surrender.** Press **Space**. After five seconds the brig draws alongside and the game pauses. Press **3**, then **Space**. The Dutch take six powder. The brig sails home with the load. Its home market gains the crates only when it docks.
- **Run the line.** Restart and press **Space**. When challenged, tap **A** once and press **Space**. The red bar shows the 7.5 seconds available to clear the brig. Keeping the original course costs the cargo when the bar runs out. With the turn, you break contact and arrive with all six crates. At full sail the shoals take one point of hull. The arrival message holds the result and the next order together.
- **Deliver.** Press **Enter** to dock, **M** to trade and **Down** to select powder. Press **V** three times to sell three crates. The third sale earns 12 Spanish standing and one service toward Harbour Protector. Sell the rest with **3**, **V**. Stock rose from 5 to 11 and the purse from 50g to 109g. Docking alone paid nothing. The remaining crates earned no further standing. The merchant keeps the relief result and current standing beside the goods.

![Only an adjacent brig can start the timed search.](wp-8-search.webp)

![The sloop reaches the quay with the cargo and a damaged hull.](wp-8-quay.webp)

![The market holds eleven powder after the sale.](wp-8-sale.webp)

## Orders and saves

Phase two sends the free patrol to the opposing port with the most goods landed last month. Ties go to the lower port ID. The opening pair and the defender’s last port are exempt. A front skips the order without imports, a free berth or a crossing within one month’s estimated sailing distance in a fresh following wind. Weather and traffic can still delay arrival. The single ship stays committed until it returns, including across a change of month. It cannot provide an escort at the same time.

The brig watches a four-tile perimeter. Other merchants approaching with the restricted good choose the nearest reachable alternative buyer. The first loaded runner keeps the original shipment. Departures, empty ships and unrelated goods pass. An eligible Harbour Protector gets one inspection-free flagship passage per issuer per year. Market prices still follow stock. The smaller legacy chart and both Coral Gate trials keep their existing routes.

The desktop build, focused tests and full test suite passed. Scripted desktop play captured the approach, turn, inspection, delivery, seizure, arrival and sale. At 60 updates per second the pointer test clicked Resume, waited ten seconds at the forced pause and compared resuming straight with clicking Turn left and resuming. The inspection test verified that the cargo was still aboard at frame 449 of the search and was seized at frame 450. Human feedback on the revised timing is still due. The browser-only save test is separate and was not run.

Optional save fields hold the current month’s imports, orders on the existing navy ship and the year of each patent passage. The optional `DrewOff` flag records whether the player drew the brig off station. Older saves default to false. The [game tests](../../../internal/game/line_test.go) cover natural dispatch, the two routes, saves during a search and return, capacity, stolen goods, the annual exemption and the standing award. The ten-year escort run now uses seed 3. Dutch patrols escorted French shipping at tick 1,521 and English shipping at tick 15,509. The [merchant test](../../../internal/npc/port_calls_test.go) checks the diversion preserves the shipment.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 240 go test ./internal/npc ./internal/game -run 'TestDivertLoadedTrader|TestPortCallsAtExchange|TestLine|TestNaval|TestNavy|TestTraderReplay|TestBlockade|TestSiege|TestRelief|TestBosunOrdersAcrossReload|TestPaydayAcrossSaveAndDock' -count=1
CAPTURE_ONLY=wp-8 CAPTURE_DIR="$PWD/captures" timeout 240 go test -tags capture -count=1 ./internal/game
timeout 240 make
timeout 2400 make test
```

## Integration

The local orders and markings live in [line_helm.go](../../../internal/game/line_helm.go). The shared hooks are the sailing draw pass and stop state in [main.go](../../../internal/game/main.go), the [travel clock](../../../internal/game/travel.go), [helm speed](../../../internal/game/helm.go), [notices and hit targets](../../../internal/game/notice.go), [patrol sighting](../../../internal/game/navy_sight.go), [chart guide](../../../internal/game/chart_course.go) and [merchant](../../../internal/game/dock_ui.go). Treasure clues and lighthouse directions keep their space on the chart when present. The blue course projects a heading over water. It cannot predict traffic or the wind speed on a later tick.

## Next playable step

Give the runner a choice of approaches based on the visible patrol and the profit on the shipment. Compare the same merchant seeking cover and taking a clear gap. The current runner stays on a normal trade route. Longer-term changes of calling and a privateer with a specific letter remain with the nations and people lane. Company sloop sales count as imports, while inspection and the patent passage currently apply to the flagship. Fighting the inspecting brig still requires a handoff to the duel system. The [Coral Gate trial](career-blockade.md) remains available for tactical gunnery.
