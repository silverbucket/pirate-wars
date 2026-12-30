# Two buyers for one voyage

**ES-4 · Playable on 30 December 2026 at `f0719cec`.** At Tern Haven, the crew of Good Intent can fill the brig for two buyers. After the timber lands at Silver Sound, the merchant offers 47g for the rum. Cape Finch might pay 84g. Would you risk another crossing for 37g more?

## Try the run in about two minutes

From the repository root, run `make play-brig-freight`. Each launch opens a temporary copy of the [checkpoint](brig-freight.sav). Start the same way for each branch. The trial continues the [earned brig](brig-progression.md) after buying the brig, selling the old sloop and trading for six more legs. The markets and purse come from those crossings.

1. Press **Enter** to dock at Tern Haven. The Market sign lights up. You have 197g, including 8g held for wages. Four barrels of provisions are already aboard. If another sign has focus, use the arrows or rest the pointer on Market. Clicking the sign or pressing **M** opens ordinary trade.

![The crew points out two buyers at Tern Haven.](brig-freight/freight-1-quay.webp)

2. Press **R** to compare. Try **Esc** once to reconsider without spending, then **R** again. The timber alone costs 22g. Adding the rum brings the bill to 66g. The crew estimates 33g or 73g in profit before upkeep. Each purchase sends the ship to sea.

![The crew explains what the captain spends and stands to earn.](brig-freight/freight-2-choice.webp)

3. Press **B** for both. The purse drops to 131g. The 11 bundles of timber take 22 spaces. With 14 rum and four provisions, the hold reads **40/40**. Let the navigator steer. Press **8** for fast travel if you like. Wait for the ship to stop alongside Silver Sound.

![The loaded brig leaves Tern Haven for Silver Sound.](brig-freight/freight-3-loaded.webp)

4. Press **Enter** to dock and **R** to sell the timber for 55g. The rum stays aboard. Nothing sells just because you dock.

![The merchant names a price for the timber.](brig-freight/freight-4-first.webp)

5. The first cargo mark turns green. The buyer offers **47g now** for the rum. At last word Cape Finch would pay **84g**. Press **N** to have the navigator sail there. **Esc** lets you steer yourself. The market remains available with **M**.

![The second choice puts the cash offer beside the reported bid.](brig-freight/freight-5-onward.webp)

6. When the brig stops at Cape Finch, press **Enter**. Check what the buyer offers, then press **R** to sell. Another merchant delivering rum first can lower the bid. On the uninterrupted trial the original 84g held.

![Cape Finch buys the fourteen barrels at its current price.](brig-freight/freight-6-last.webp)

7. The crew reports the outcome and the log retains it. The two sales brought in 139g on a 66g purchase. The purse rose from 197g to 264g after 8g in wages and 2g in news payments. Allow another 4g to replace two rations at the trial's accounting rate. That leaves **63g**. The header shows 256g free because the next 8g payday is protected. Press **B** to hear about the next cargo if another pair of buyers is available.

![The crew accounts for both sales and offers to look for more cargo.](brig-freight/freight-7-paid.webp)

### Try the two shorter voyages

* Relaunch and press **Enter**, **R**, **A**. When the brig stops, press **Enter**, **R**. The timber alone made **33g** before upkeep.

![Timber alone sold for 55g on an outlay of 22g.](brig-freight/freight-8-short.webp)

* Relaunch and press **Enter**, **R**, **B**. When the brig stops, press **Enter**, **R**, **C**. Both sales at Silver Sound made **36g** before upkeep. You saved the 319 ticks, about 40 days, to Cape Finch. Selling locally clears that destination.

![The local buyer pays for both loads.](brig-freight/freight-9-local.webp)

## What would improve the next pass?

* Which order did you choose before looking at these instructions? What did you expect it to cost, and did you expect to sail right away?
* Did you spot the 47g offer? What would have persuaded you to take it? Was it clear which buyer could change their price?
* Did the extra 20 spaces change how soon you wanted a brig? Tell us if the second stop felt worth the time or if you simply followed the best number.
* If the ship stopped unexpectedly, include the displayed port, last key, current date, purse and notice. A screenshot of that moment is useful.

## What the scripts measured

The same captain and brig sailed the same route in 422 ticks. With the hold limited to 20 spaces the script could take one bundle of timber, 14 rum and four provisions. The 40-space brig carried ten additional bundles. Both paid the same wages and used the same food. The extra room raised net income from **33g to 63g** on that crossing.

The longer comparison starts at the same chart 3 checkpoint. It keeps the 16 hands and their pay fixed, switches the hull only in the sloop case and finishes the run that crosses month 24. It buys toward five rations, counts changes in food at 2g each and deducts arrears. Income includes news and the effect of encounters. The paired strategy uses ordinary trade when there is no pair. The small-load strategy gives the existing single-buyer script five free spaces for purchases.

| Strategy | Legs | Two-buyer runs | Runs over 20 pieces | Ticks | Net | Net per month |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Brig buying up to five spaces | 32 | 0 | 0 | 5,802 | 115g | 4.8g |
| Sloop | 25 | 12 | 0 | 5,844 | 88g | 3.6g |
| Brig limited to 20 spaces | 29 | 14 | 0 | 6,674 | 71g | 2.6g |
| Brig with 40 spaces | 32 | 15 | 6 | 6,001 | 448g | 17.9g |

Routes diverge after the first trip. The comparison covers one world and excludes the initial hull purchase. The sloop carries more than its starting crew. The scores alone cannot establish typical income. A separate check earned at least 180g on each of twelve new charts, bought a brig and sold the sloop. All twelve had reports suggesting two buyers. Nine suggested loads that would use more than 20 spaces including stores. That check measures available bids before sailing. It leaves realized profit on those charts open.

## Implementation and verification

The crew considers two different goods among the five nearest ports, using reported stock, the current local price curve, hold dimensions, spendable gold and rescue debt. It skips closed ports, stale quotes, food, ammunition and goods already aboard. It visits the closer buyer first. The estimate excludes travel, wages, food, future deliveries and detours. The ordinary market remains available for different splits. If goods go missing, the crew stops offering the sale. Ordinary trading can still dispose of the remaining goods.

The optional Coasting save field records both lots and the first payment. Old saves have no active run. Saves contain no extra cargo or entitlement to payment. Ship loss ends the plan. No price, hold or wage rule changed.

The keyboard replay includes a reload between sales. Pointer input exercised both purchase buttons, the first sale and the local exit. The tests also cover cancellation, a changed quote, exact reserve, a rival delivery, a closed destination, missing cargo, invalid saved goods and a repeated sale. Desktop capture rendered all nine scenes above. The first pass lacked an immediate bid for the rum. A second pass added it and separated the two selling keys. A clipped steering label was shortened to **Steer**. Browser play and a human assessment are still open.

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
