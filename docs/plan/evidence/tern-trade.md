# Can Tern earn her keep?

**31 December 2026 · Round 1 is ready for review.** [Start at Tern Haven](tern-trade.sav). Run `make play-tern-trade`. Press **Enter** to dock, **Y** to meet Crowther and **J** to hear his proposal. Escape leaves the merchant unpaid.

## Before · 88f305db

We hired an eighth hand for Constant Anne, bought food and gave local officer Crowther Asstin command of Tern. That left 96g, including 13g due on 1 March. Falk Johnson still navigates Good Intent. Cape Finch has a letter worth 14g and a reported buyer for rum.

![The market suggests timber for Silver Sound and rum for Cape Finch.](tern-trade/before-dock.webp)

The shipwright will pay 52g for Tern. She still carries five crates of captured ammunition. There is room for 15 barrels beside them.

![Crowther has a ship and no offer.](tern-trade/before-tern.webp)

Asking Crowther about work sent us to the chart. Even marking the buyer left him with nothing lawful to sell. The merchant required two empty holds.

![The disabled Trade button sends the captain to mark a port.](tern-trade/before-offer.webp)

## Round 1 · The offer beside the shipwright

Press **Enter**, **Y**. The shipwright wants to buy Tern. Her captain wants to work her instead. Crowther has found rum for 48g, bound for the same port as the letter.

![The shipwright names his price while Crowther offers to sell rum at Cape Finch.](tern-trade/r1-tern.webp)

Press **J** or click **Find work**. The green part of Tern’s cargo bar shows how the rum will fill the remaining space. The ammunition stays aboard. The price from Cape Finch is a month old. If it holds, Crowther will keep 9g of the 90g sale. That leaves a gain of 33g before upkeep. Carrying the rum yourself would cut the letter from 14g to 13g.

![The offer gives both sailing times and the cost of each order.](tern-trade/r1-offer.webp)

Try **Escape**, then **Y**, **J**. You should still have 96g. Choose one order.

- **Q** pays 48g now. After selling, Crowther will bring Tern back to Tern Haven. The merchant takes the money, and the remaining 48g includes the 13g set aside for March wages.
- **J** pays the same 48g. This time Crowther will wait at Cape Finch. If the sale fails, either order leaves him there with the cargo.

![Crowther promises to bring Tern home after the sale.](tern-trade/r1-home.webp)

![The other order leaves Tern at Cape Finch.](tern-trade/r1-wait.webp)

Press **E** or click **Sail with the 14g letter**. Falk sets course for Cape Finch. Constant Anne’s eight hands still guard the mail. Crowther takes the slower sloop on his own passage.

![The three hulls leave Tern Haven. The brig still has just three barrels aboard.](tern-trade/r1-sea.webp)

### The first payday

Press **8** to speed up. At Cape Finch, press **Enter** once you arrive. The brig got there on 8 March with 35g after payroll. The postmaster paid 14g and the harbourmaster paid 2g for news. There was no food left. Restock before sailing on.

![The postmaster paid 12g for the guard as part of the 14g.](tern-trade/r1-finch.webp)

For the recorded route, buy up to four provisions at every stop. Press **M**, **↓** three times to select provisions, then **B** once per barrel needed and **Escape**. Skip the market if you already have four. Press **V**, **J** to take the next letter and sail. Repeat Cape Finch, Silver Sound and Tern Haven three times. For the same timing, continue immediately at each arrival and stay afloat if asked about landing.

On 27 March press **G** at sea. We were already on the way to Silver Sound when Crowther sold the rum. He sent us 81g. The 120g balance includes the four provisions we bought for 12g at Cape Finch.

![The log records the first sale, the letter fee, the food and the crew’s wages.](tern-trade/r1-log.webp)

Tern was still at sea after the third delivery. We pressed on with the post. At sea **Y** shows Constant Anne alongside. **N** cycles to the other ship.

![Constant Anne is still guarding the mail while Tern has her own orders.](tern-trade/r1-back.webp)

### A second decision at home

If you chose **Q**, after delivery six at Tern Haven press **Y**, **J** at the quay. This time the buyer wants timber. Seven bundles occupy fourteen spaces. Together with the five crates, that leaves a single space free. An eighth bundle would be too bulky. Press **Q**, **E** to buy the timber for 14g and take the letter.

![Crowther can fit seven bundles of timber in the space that held fifteen barrels.](tern-trade/r1-timber.webp)

![Crowther kept 3g of the 35g sale and sent the remaining 32g.](tern-trade/r1-log2.webp)

After the ninth letter we had 182g before restocking. Two more provisions cost 14g. We still owned three ships and all five captured crates.

![Tern is back alongside with all 180 rounds and a fresh offer.](tern-trade/r1-finish.webp)

![The next load needs a new decision. The captain has spent nothing.](tern-trade/r1-another.webp)

### What did the third ship earn?

Each run followed the same nine letters and finished with four provisions. The first five rows start with Crowther already hired. The remaining rows start from the [previous trial](fleet-season-two.md) before choosing an officer or filling the watch. These are cash balances. Tern’s resale value is separate.

| Orders | Cash after nine letters | Hulls |
| --- | ---: | ---: |
| Leave Crowther idle | 117g | 3 |
| Sell the rum and wait at Cape Finch | 150g | 3 |
| Sell the rum and return, then turn down the timber | 150g | 3 |
| Carry the 15 barrels yourself while Crowther waits at home | 158g | 3 |
| Have Crowther sell both loads and return each time | 168g | 3 |
| Move Tern’s sailor to the escort and carry only mail | 144g | 3 |
| Hire for the escort, skip hiring Crowther and carry the rum yourself | 170g | 3 |
| Sell Tern, move her sailor to the escort and carry mail | 191g | 2 |

The return order gave us another 18g because the next two visits to Cape Finch offered no profitable freight for Silver Sound. Crowther’s two sales earned 51g over leaving him idle. We could keep his share by carrying cargo ourselves. His advantage is freeing the brig’s hold and leaving us free to sail elsewhere. Prices and timing can change.

## Reproduce the starting point

Run `make play-fleet-season-two`. Press **Enter**, **V**, **E**, **Enter** to hire the eighth hand for Constant Anne. Press **P**, **B**, **Escape** to buy a barrel of provisions. Press **H** and hire Crowther Asstin for 12g. Press **Escape**, **Y**, **V**, **O** to put him on Tern. Close with **Escape**. The [trial](tern-trade.sav) comes from saving there and reopening at the quay. No edits to balances, markets, officers or ships were needed.

## Evidence and limits

The focused brig, guard, prize, fleet, merchant, coasting, letter and post tests passed with a 210-second limit. `make` and `make test` passed on macOS. The suite skips opt-in tests including the separate web restart check. The new regression plays the buttons, checks the stock and both manifests, round-trips a snapshot and follows the sale past payday. Temporary Go overlays replayed the circuits, including keyboard restocking for both orders. Frames came from the game’s capture harness. No save fields changed.

Both empty holds retain the [direct offer](fleet-next-job.md). With stores aboard, the captain considers the current letter’s destination using the local price report, the actual receiving hold, spendable gold and both shares. Trade cargo and sealed parcels keep their existing orders. The player still confirms every purchase. Crew owns detached consumption, Hold owns loading and spoilage, and Blockade owns encounters. Until those handoffs the fleet shares food and wages and no enemy intercepts a detached ship.

Next, try a second cargo on Good Intent during the same crossing and compare it with using the brig alone. Useful feedback includes which order you chose, how much you expected to spend and receive, whether you noticed the slower passage, and when you first looked for Tern again. For a different payout, include the port, date, purse, letter fee and the sale entry from **G**.
