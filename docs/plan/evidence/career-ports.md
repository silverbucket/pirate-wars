# CF-7 · The returning captain

**Playable in every career, 30 December 2026.** A warehouse stores cargo. A cargo quay speeds loading. A deepwater quay lets large ships dock. A town can have all three if its channel runs deep enough.

See the [design council report](port-council.md) for before-and-after screenshots, votes and two further voyages supplying Moon Key and buying a sloop at Pearl Reach.

## Sailing into port

Start a career. Press **Enter** alongside a town, then **I** to visit the harbourmaster. Select a building to see what the town needs and when the next shipment counts. Sell the requested goods with **F**. Leave them ashore until market day. Look for the new building on a return visit.

* A sloop can cross the shoals. A brig crosses at half sail.
* A merchantman or frigate can dock at a working deepwater quay. Each nation with a suitable harbour starts with one. Later quays depend on sustained trade. Any of them can close and reopen.
* After taking a larger ship, use **C** to take command, **W** to keep your old sloop with you and **Enter** to cast off. Keep the sloop when your crew asks about her.

![Bitter Bay has a deepwater quay and wants ammunition for its warehouse.](port-r2-works.webp)

## A crossing at Moon Key

I played the desktop game from a new voyage on chart 69 with the starting sloop, twelve hands and 50 gold. At Bitter Bay I challenged a passing merchantman, won the battle and took command. The original sloop, Unicorn, stayed with me. The desktop harness automated sailing and combat. The ships, cargo, crew and ports came from play.

At Moon Key the merchantman had to anchor. **Enter** showed three hands aboard Unicorn and nine aboard the merchantman. A sloop has twenty berths and needs eight hands for a full watch. Damage limited Unicorn to 75% speed even with all eight. Giving her more hands would slow the flagship. The crew could make this crossing as they were.

Choose an amount in the upper row to buy or the lower row to sell. Use **←** and **→** to adjust it. Press **L** to keep the first good and pick another in the same row. The load must fit by both weight and bulk. **P** prepares enough provisions for the next fleet issue, subject to space, funds and stock. **Enter** sends the boat.

![Unicorn can fetch rum and provisions in one crossing.](port-r3-order.webp)

Unicorn bought a barrel of rum and a barrel of provisions for 13 gold. I started with six barrels of rum from the prize. She returned to a hold of eight items. The purse held 31 gold because six gold in wages also fell due while she was away.

![Unicorn returns to the merchantman with both barrels.](career-ports-back.webp)

After I moved the cargo onto Unicorn, the crew offered two ways forward. **Y** opens the ships so you can take the goods back with **G**. **M** marks a reachable deepwater quay. A lone merchantman gets the same option to mark a quay when one is open.

![The crew explains why Unicorn cannot leave and can mark Bitter Bay on the chart.](career-ports-laden.webp)

## Delivery, scarcity and recovery

* At Old Lantern, five cloth completed the warehouse. It held 48 rum and a load of twenty cost 52 gold. Keeping the cloth left the town with a cargo quay, 40 rum and a price of 73 gold for twenty. The difference came from stock. Buying back the delivery before settlement cancels its contribution.
* Ordinary traffic gave Cape Finch all five facilities after 30 months. Rum Harbour’s warehouse was idle in month 30 and reopened in month 36. A change of flag preserves the town’s works.
* A garrison with 30 ammunition drew 21 during war and bid 10 gold. In a truce it drew 14 and bid 8 gold. Peace alone left an empty market empty.
* Across 40 fresh charts with live blockades, war raised the first bid on 29, one below the proposed target. A five-crate sale paid more on 35. A warehouse opened on 39 charts in the first year. All 39 closed after twelve months without deliveries. Ordinary traffic reopened 38 within a year. Median opening freight earnings were 22.47 gold per month, including voyages cut short by losses.
* Port Indigo on chart 15 stayed idle. Two months in its second season had met the target. In the final month it received four bales of cloth. I compared the same market just before settlement with and without one extra bale. Selling that bale earned eight gold and reopened the warehouse. Without it, the warehouse stayed closed for another two years of ordinary traffic.

## Verification

The build, full test suite, targeted checks and 40-chart comparison passed on macOS. The last command compares the same starting inventories in war and peace. It only runs measurements.

```sh
make
make test
timeout 240 go test -count=1 -run 'Test(Ammo|SpanishCourt|Anchorage|Harbour|TradeScenes|Quay|OldLantern|Prize|Campaign|Market|Merchant|PortButtons|Line|Hunt|News|Shore)' ./internal/game
PORT_TRIAL=1 timeout 1100 go test -timeout 18m ./internal/game -run '^TestPortTradeTrial$' -v -count=1
```

The mixed shipment test buys and sells five timber and seven medicine in a sloop. Other checks cover all eight goods, crew and provisioning, a closed port, a lone flagship, detached prizes and navigable approaches. Browser play remains unchecked.

## Integration and next voyage

* Shared code touched for this change includes voyage creation and persistence, port entry, the helm and lookout, course planning, fleet orders and rescue. The crossing exists only while a boat is away.
* Keep the same town through surrender. The regional import and export fund development. Secondary goods affect prices and buyer reports. Keep `Report.Facilities` beside `FullMarket`.
* `calendarAndMarkets` calls `SettleMonth` after surrender and before treaty talks. `campaignOrder` reads `WarState`. No additional war clock is needed.
* The Coral Gate dispatch and buyer estimates use the current treaty to project the last reported stock. At Coral Gate, 24 crates leave ten after the peacetime draw or three during war. I replayed both wartime outcomes on desktop. Lark landed three crates and the fort held with six. When Crane took one, the fort fell with five. Selling two stolen crates counted both imports once and earned no commendation.
* During the [two landings](../siege-campaign.md), the harbourmaster and merchant put the threatened battery first. On desktop I saw the west wall ask for three crates by 7 March. **F** opened the quote. Selling required a separate confirmation showing the cost in English standing. The merchant paid 30 gold and asked me to keep the other three crates for the east wall. A separate crossing test checks that a boat returns with its cargo and no penalty if another ship fills the magazine first.
* With [live blockades](wp-8-patrol.md), both the counter and the boat record imports when goods land. The five barrels sold at Moon Key took its import count from zero to five. The personal relief award still requires the captain to run the blockade and sell at the dock. In the Santa Luz check the crew reported +12 Spanish standing beside the ammunition order while the merchant confirmed the warehouse delivery. A patrol search or chase keeps the helm available until the captain decides how to respond.
* With [finite ammunition](career-ammo.md), an open crate stays with its ship. On desktop, a sloop with one round left could load 19 sealed crates in her 20 spaces. The order showed how many rounds the flagship would keep. Selling the last sealed crates at the counter left two rounds with the gunner. When the sale would empty the guns, **F** brings up the price and warning. **V** still lets the captain sell. New hulls from the harbour works need both crew and ammunition.
* The trading boat is a real crewed fleet ship. Each trip buys or sells clean goods at landfall. Loading by hand costs a quarter day per five items or part thereof. Independent merchants and patrols retain their existing navigation. The brig still uses a larger rendering of the sloop painting.
* Next, use the live patrol and carrier records to compare the price after an interception. Show a dated report naming the ship and let the captain pick another buyer. Coordinate the route with CF-4. Revisit the balance if the last delivery no longer changes the town, stock or price, or if a round trip can manufacture progress.
