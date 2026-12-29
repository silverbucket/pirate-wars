# WP-8 · Draw the brig away

**The first career blockade is playable, 30 December 2026.** The desktop replays below start paused in ordinary wide-sea careers. Each command opens an isolated copy. The scripts use the sailing controls, the live trader routes and the port markets. Human playtesting is still due.

## Get Cordelia into Port Indigo

Run `make play-runner`. Look northeast for Cordelia’s gold ring. She has 13 crates of powder. A Dutch brig sits across her route to the quay. Your sloop carries three crates of the same cargo.

![The brig holds the red line as Cordelia approaches Port Indigo.](wp-8-runner.webp)

1. Press **3** to furl and **Space** to watch. At tick 389 the brig drew alongside Cordelia, took all 13 crates and turned home. Port Indigo received none.
2. Restart the trial. Keep full sail and press **Space**. Hold the starting course across the corner of the line. The brig followed the sloop south. The buoys turned green and hollow when the guard left its station. Cordelia reached the quay with all 13 crates aboard.
3. At tick 392 Cordelia unloaded. The market gained exactly 13 powder. Both outcomes paused with the captain’s name, the quantity and where the cargo went. The camera kept the quay and both approaches in view.

![The Dutch seize Cordelia’s cargo and set off home.](wp-8-taken.webp)

![The brig follows the sloop outside the buoys. Cordelia still carries the powder.](wp-8-gap.webp)

![The port receives the powder when Cordelia unloads.](wp-8-landed.webp)

The [runner save](wp-8-runner.sav) starts at tick 383 on seed 3. It stages the flagship’s approach, hold and mark. The market month, orders, wind and inbound merchant came from the simulation. The same interception happens without moving the flagship there.

## Take your own powder through Santa Luz

Run `make play-patrol`. This [crossing](wp-8-patrol.sav) starts at tick 400 on seed 10 with six powder, a marked destination and a fresh following wind. Press **M** to see the restricted good and request on the chart. Press **M** again to return.

![The chart shows the powder restriction and three-crate request before departure.](wp-8-chart.webp)

- **Surrender.** Press **Space**. When the brig demands the cargo, press **3**, then **Space**. The Dutch take six powder. The brig sails home with the load. Its home market gains the crates only when it docks.
- **Run the line.** Restart, tap **A** once while paused and press **Space**. When challenged, press **Space** again without furling. You break contact and arrive with all six crates. At full sail the shoals take one point of hull. The arrival message holds the result and the next order together.
- **Deliver.** Press **Enter** to dock, **M** to trade and **Down** to select powder. Press **V** three times to sell three crates. The third sale earns 12 Spanish standing and one service toward Harbour Protector. Sell the rest with **3**, **V**. Stock rose from 5 to 11 and the purse from 50g to 109g. Docking alone paid nothing. The remaining crates earned no further standing.

![Only an adjacent brig can start the timed search.](wp-8-search.webp)

![The sloop reaches the quay with the cargo and a damaged hull.](wp-8-quay.webp)

![The market holds eleven powder after the sale.](wp-8-sale.webp)

## Orders and saves

Phase two sends the free patrol to the opposing port with the most goods landed last month. Ties go to the lower port ID. The opening pair and the defender’s last port are exempt. A front skips the order without imports, a free berth or a crossing within one month’s estimated sailing distance in a fresh following wind. Weather and traffic can still delay arrival. The single ship stays committed until it returns, including across a change of month. It cannot provide an escort at the same time.

The brig watches a four-tile perimeter. Other merchants approaching with the restricted good choose the nearest reachable alternative buyer. The first loaded runner keeps the original shipment. Departures, empty ships and unrelated goods pass. An eligible Harbour Protector gets one inspection-free flagship passage per issuer per year. Market prices still follow stock. The smaller legacy chart and both Coral Gate trials keep their existing routes.

The desktop build, focused tests and full test suite passed. The desktop capture run recorded both outcomes. The browser-only save test is separate and was not run.

Optional save fields hold the current month’s imports, orders on the existing navy ship and the year of each patent passage. The [game tests](../../../internal/game/line_test.go) cover natural dispatch, the two routes, saves during a search and return, capacity, stolen goods, the annual exemption and the standing award. The ten-year escort run now uses seed 3. Dutch patrols escorted French shipping at tick 1,521 and English shipping at tick 15,509. The [merchant test](../../../internal/npc/port_calls_test.go) checks the diversion preserves the shipment.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 240 go test ./internal/npc ./internal/game -run 'TestDivertLoadedTrader|TestPortCallsAtExchange|TestLine|TestNaval|TestNavy|TestTraderReplay|TestBlockade|TestSiege|TestRelief|TestBosunOrdersAcrossReload|TestPaydayAcrossSaveAndDock' -count=1
CAPTURE_ONLY=wp-8 CAPTURE_DIR="$PWD/captures" timeout 240 go test -tags capture -count=1 ./internal/game
timeout 240 make
timeout 2400 make test
```

## Next playable step

Give the runner a choice of approaches based on the visible patrol and the profit on the shipment. Compare the same merchant seeking cover and taking a clear gap. The current runner stays on a normal trade route. Longer-term changes of calling and a privateer with a specific letter remain with the nations and people lane. Company sloop sales count as imports, while inspection and the patent passage currently apply to the flagship. Fighting the inspecting brig still requires a handoff to the duel system. The [Coral Gate trial](career-blockade.md) remains available for tactical gunnery.
