# Two buyers for one voyage

**ES-4 · Playable on 30 December 2026 at `428dc6b1`.** At Tern Haven, the crew of Good Intent can fill the brig for two buyers. After the timber lands at Silver Sound, the merchant offers 47g for the rum. A month-old report from Cape Finch suggests 74g. Would you risk another crossing for an estimated 4g extra after upkeep? See the [council’s screenshots and votes](freight-council.md).

## Try the run in about two minutes

From the repository root, run `make play-brig-freight`. Each launch opens a temporary copy of the [checkpoint](brig-freight.sav). Start the same way for each branch. The trial continues the [earned brig](brig-progression.md) after buying the brig, selling the old sloop and trading for six more legs. The markets and purse come from those crossings before the harbour update. The trial keeps that save so captains can replay the same decision. Regenerating a voyage on today’s chart can produce different prices and destinations.

1. Press **Enter** to dock at Tern Haven. The Market sign lights up. You have 197g, including 8g held for wages. Four barrels of provisions are already aboard. If another sign has focus, use the arrows or rest the pointer on Market. Clicking the sign or pressing **M** opens ordinary trade.

![The crew points out two buyers at Tern Haven.](freight-council/r3-freight-1-quay.webp)

2. Press **R** to compare. Try **Esc** once to reconsider without spending, then **R** again. For 36g the brig can carry 18 bundles of timber. For 66g she can take 11 bundles and 14 barrels of rum. The crew favours timber alone for an estimated 47g in eight days. Both loads might earn 55g in 43 days. Both estimates allow for wages and replacing food. Each purchase sends the ship to sea. Our guns are empty. To leave room for ammunition, reconsider and buy it at the market first.

![The crew explains what the captain spends and stands to earn.](freight-council/r8-freight-2-choice.webp)

3. Press **B** for both. The purse drops to 131g. The 11 bundles of timber take 22 spaces. With 14 rum and four provisions, the hold reads **40/40**. Let the navigator steer. Press **8** for fast travel if you like. Wait for the ship to stop alongside Silver Sound.

![The loaded brig leaves Tern Haven for Silver Sound.](freight-council/r3-freight-3-loaded.webp)

4. Press **Enter** to dock and **R** to sell the timber for 55g. The rum stays aboard. Nothing sells just because you dock.

![The merchant names a price for the timber.](freight-council/r3-freight-4-first.webp)

5. The first cargo mark turns green. The buyer offers **47g now** for the rum. The report from Cape Finch is one month old. Its bid of **74g** looks tempting. The navigator now expects 47 days at sea, with 8g in wages and 15g to replace provisions at Silver Sound’s prices. The advantage has narrowed to **4g**. A small change in price could erase the gain. Neither order is highlighted. Press **C** for the cash or **N** to sail to Cape Finch. **Esc** lets you steer yourself. The market remains available with **M**.

![The second choice puts the cash offer beside the reported bid.](freight-council/r10-freight-5-onward.webp)

6. When the brig stops at Cape Finch, press **Enter**. Check what the buyer offers, then press **R** to sell. Another merchant delivering rum first can lower the bid. On the uninterrupted trial the merchant paid 84g. The tavern offers 33g for just three barrels, with a risk of discovery. Selling all fourteen here ends that offer.

![Cape Finch buys the fourteen barrels at its current price.](freight-council/r3-freight-6-last.webp)

7. The crew reports the outcome and the log retains it. The two sales brought in 139g on a 66g purchase. The purse rose from 197g to 264g after 8g in wages and 2g in news payments. The two rations we opened were worth 10g at departure. Freight earned **55g** after upkeep, matching the estimate. Press **G** to see the [full settlement](voyage-receipts.md). The header shows 256g free because the next 8g payday is protected. Press **B** to hear about the next cargo if another pair of buyers is available.

![The crew accounts for the sales and how much is left to spend.](voyage-receipts/freight-7-paid.webp)

### Try the two shorter voyages

* Relaunch and press **Enter**, **R**, **A**. When the brig stops, press **Enter**, **R**. The timber alone made **53g** before upkeep. Check that the purse reads 251g with 243g free.

![Timber alone sold for 89g on an outlay of 36g.](voyage-receipts/freight-8-short.webp)

* Relaunch and press **Enter**, **R**, **B**. When the brig stops, press **Enter**, **R**, **C**. Both sales at Silver Sound made **36g** before upkeep. You saved the 326 ticks, about 41 days, to Cape Finch. Selling locally clears that destination.

![The local buyer pays for both loads.](voyage-receipts/freight-9-local.webp)

### Follow a replacement cargo

Run `go run . -trial docs/plan/evidence/brig-orla.sav` to try the [Saint Orla checkpoint](brig-orla.sav). See [the illustrated crossing](freight-council.md#round-9--arming-the-brig).

1. Press **Enter**. We’ve sold our indigo for 72g. A rival is heading to Rose Cay, where we hoped to sell the medicine. The timber run could earn 7g, but a delay to 1 September adds 8g in wages. Press **N** to race the rival or **C** to take 39g here.
2. After **C**, look for the 57g loss on the first voyage. You should still have 122g, with 114g free. Press **B** to spend 68g on 17 bundles of timber and set sail for Port Indigo. Look for 54g and **39/40** at sea. To change the quantity or buy ammunition instead, use **M** before buying. The market selects timber. Look for Port Indigo’s four-month-old bid of 85g for all 17 bundles. Press **←** to see its 80g offer for 16. You can still choose your own course.
3. At Port Indigo, press **Enter**, **R**. Our timber fetched 85g after about 37 days. We expected to arrive in 28 days, just before payday. We arrived after it. The extra 8g in wages and 15g to replace three rations at Saint Orla turned a 17g margin into a 6g loss before news. We finished with 133g and two provisions.
4. Relaunch and press **Enter**, **N**. At Rose Cay press **Enter**, **R**. We arrived in 239 ticks with a bid of 52g instead of 67g. The purse reached 137g with three provisions. Compare the dates, prices and stores on both routes.
5. Relaunch and press **Enter**, **C**, **M**. Press **↑** three times to select ammunition, **→** once for two crates, then **B**, **Esc**. Look for 16 timber for 64g and a 6g estimate. Press **B** again. The navigator should take the helm with 72 rounds aboard, 44g and **39/40** spaces used.

The shortcut lasts for this visit. A reload puts the brig outside the dock. The purse, hold, log and any voyage already under way survive. A quote you haven’t accepted and its market selection expire.

### Race a rum trader

Run `go run . -trial docs/plan/evidence/brig-rival.sav` to open the [later Tern Haven checkpoint](brig-rival.sav). Press **Enter**. Look for two estimates for 30 days at sea. Palmwater bid 120g four months ago. After buying the rum and replacing food we could earn 61g. If the two known shipments arrive first, the same market would bid 66g and leave us 7g. Neither order should light up green. Press **C** to take 12g for the sugar, then **B** to spend 56g on 21 barrels of rum and sail. At Palmwater press **Enter**, **R**. The report suggested 120g. We received 54g and another 2g for news. Restart with **Enter**, **N** to carry the sugar to Old Lantern instead. At the buyer, press **Enter**, **R**. The [illustrated comparison](freight-council.md#round-11--what-if-they-land-first) follows both choices.

### Change the size of the order

Relaunch the rum trial. Press **Enter**, **C**, **M**. Gladwin should quote Palmwater’s 120g bid for 21 barrels and warn that the bid might fall to 66g. Press **←** once. Look for 20 barrels at 52g, a bid of 115g and a competing estimate of 65g. Press **→** to return to 21 barrels. **B** at the counter buys the goods and leaves you in charge of departure. **Esc** without buying takes you back to the quay, where **B** buys the quoted load and sets sail. See the [market screenshots and staged rescue cases](freight-council.md#round-12--what-reaches-the-purse).

## What would improve the next pass?

* Which order did you choose before looking at these instructions? What did you expect it to cost, and did you expect to sail right away?
* Did you spot the 47g offer? What would have persuaded you to take it? Was it clear which buyer could change their price?
* Did the extra 20 spaces change how soon you wanted a brig? Tell us if the second stop felt worth the time or if you simply followed the best number.
* At Saint Orla, was it clear when you were collecting 39g and when you were committing 68g to a new voyage?
* Did the September payday change your decision? After buying ammunition, did you notice that the crew offered one fewer bundle?
* When you changed the size of the order, did you see both bids change? Did the lower estimate of 7g change your order? Did you expect the buyer could pay less than 66g?
* If the ship stopped unexpectedly, include the displayed port, last key, current date, purse and notice. A screenshot of that moment is useful.

## What the scripts measured

The same captain and brig sailed the same route in 434 ticks. With the hold limited to 20 spaces the script could take one bundle of timber, 14 rum and four provisions. The 40-space brig carried ten additional bundles. Both paid the same wages and used the same food. The extra room raised net income from **33g to 63g** on that crossing under the script’s fixed 2g food valuation including news. The [playable receipt](voyage-receipts.md) values food at the departure market and reports news separately.

The longer comparison starts at the same chart 3 checkpoint. It keeps 16 hands, buys toward five rations and finishes the run crossing month 24. It counts food at 2g each so the scripts share a common measure. The crew in play instead quotes replacement at the local market price. The totals include news and encounters and deduct arrears.

| Strategy | Legs | Ticks | Net | Net per month |
| --- | ---: | ---: | ---: | ---: |
| Brig trading one cargo with its full hold | 36 | 6,018 | 636g | 25.4g |
| Brig taking only the crew’s direct orders | 40 | 5,818 | 937g | 38.7g |
| Sloop following the crew’s advice | 32 | 5,867 | 385g | 15.7g |
| Brig limited to 20 spaces following the crew | 37 | 5,813 | 562g | 23.2g |
| Brig with 40 spaces following the crew | 42 | 6,056 | 774g | 30.7g |

The ordinary single-cargo script checks three nearby ports. The direct-only comparison uses the same advice as the mixed strategy but takes the direct order whenever both are available. It earned 163g more on this chart. The mixed strategy takes the higher forecast per day even in close calls when the crew leaves both buttons unlit. It took two paired runs in each brig and none in the sloop. When the quay had no pair, the script used the ordinary single-cargo strategy. A second stop can pay more in total but consume days that another run could use. These routes diverge, omit the purchase price and give the sloop extra hands. This is one chart, so the results tell us little about typical earnings.

On twelve new charts, the script earned at least 180g, bought a brig and sold the sloop. Six charts offered paired cargo that improved the estimated total after upkeep. All six filled more than 20 spaces including stores. Direct runs looked better per day on all six. The check measures available bids before sailing.

## Implementation and verification

The crew checks reported stock at the five nearest ports against the local price curve, hold space, spendable gold and rescue debt. It skips ports where the flagship cannot berth, closed ports, stale quotes, food, ammunition and goods already aboard. It chooses the best direct return per day, then considers a different good for another buyer after that first stop. It ranks the extra profit per extra day and highlights an order only when the projected daily return beats the alternative by more than 20%. At the first stop the crew checks what else we could buy after selling here. The crew excludes the goods we would be selling and anything the log says we sold at this port on this tick. Use the market to buy those goods back or add to cargo already aboard. If another cargo would earn over 20% more per day than sailing on, they name the cargo, purchase price and destination. Otherwise a gain of up to 20% of the local cash offer leaves both orders neutral on a viable, provisioned crossing with a current report. A competing tavern offer keeps both options open with a warning. The navigator holds wind and crew performance steady for estimates. The crew quotes the whole replacement cargo and dates the bid. They leave the purchase neutral when they know of competing shipments or a delay to payday could absorb the profit. If our own bid is newer than the local board, the crew warns of a rival without guessing the effect on that price. The captain can always trade through the market.

The optional Coasting save field records both lots, their report dates, the starting purse and the first payment. FirstSold tracks the delivery even if the harbour claims the entire payment as rescue debt. Older freight saves with a positive payment restore that sale. The optional FreightNotice carries an explanation of a cancelled delivery through a reload at sea. Old saves have no active run. Saves contain no extra cargo or entitlement to payment. Ship loss ends the plan. No price, hold or wage rule changed.

The keyboard replay includes a reload between sales. A Sable Cove regression test reloads a voyage based on reports up to four days older than the career. Patrol seizure, pirate tolls and relief donations cancel a plan if they leave the hold short. A larger market sale credits the planned quantity first and keeps extra units out of the freight profit. Pointer input exercised both purchase buttons, the first sale and the local exit. The tests also cover cancellation, a changed quote, exact reserve, a rival delivery, a closed destination, missing cargo, invalid saved goods and a repeated sale. The market warns before a sale that would break either outstanding load, and the warehouse sends those orders to the counter. Selling the whole first load at its destination advances the plan. A newer bid stays with the cargo through a diversion. After six months the crew warns that the price is unreliable. Diverting cargo at the tavern, losing it at customs or transferring it off the flagship can break the plan. Double clicks on Compare, Reconsider or the first sale cannot issue the next order. Desktop capture rendered all nine scenes above. The first pass lacked an immediate bid for the rum. A second pass added it and separated the two selling keys. A clipped steering label was shortened to **Steer**. Browser play and a human assessment are still open.

From the repository root, repeat the checks with the following commands.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
mkdir -p dist/freight
BRIG_TRIALS="$PWD/dist/freight" timeout 180 go test ./internal/game -count=1 -run '^TestCoasting' -v
CAPTURE_DIR="$PWD/dist/freight" CAPTURE_ONLY=freight- timeout 180 go test -tags capture -count=1 ./internal/game
timeout 180 make
timeout 1500 make test
```

**Next test.** Before changing rates, compare the cost of repairing and keeping a second captured hull with the immediate sale and the extra freight the captain could buy with that cash. Keep the ship and the shipwright together when making that choice.
