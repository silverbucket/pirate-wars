# What did the voyage earn?

## Council review

| Reviewer | Round 1 | Round 2 | Round 3 |
| --- | --- | --- | --- |
| Astra | 8.5/10 | 8.8/10 | 9.4/10 |
| Opus | 8/10 | 9.2/10 | 9.4/10 |

**Consensus in round 3.** Both reviewers recommended shipping `3c25f6bd` after the rebase onto `6b5fb200`. Astra checked the 22 desktop frames. Opus independently tested 112 combinations of purse, protected pay, arrears and rescue debt. Every shortfall matched the yard’s decision, and every accepted repair cost exactly 8g.

[See the final repair comparison](#round-3--how-much-do-we-need-to-sail) or [try the voyage](#sail-to-cape-finch).

### Round 1 · From cargo to cash

Both reviewers verified the nine captures in the first build. Astra found that the shipwright counted mixed cargo twice where its weight and bulk balanced, and that a second voyage could be charged for the first voyage’s overdue wages. Opus bought food at Silver Sound and found the missing 20g in the purse comparison. Opus also wanted to see how much rescue debt remained at Palmwater.

![The first receipt balanced when we made no extra purchases.](voyage-receipts/r1-freight-7-paid.webp)

![Buying four rations mid-voyage reduced the purse by 20g without an explanation.](voyage-receipts/r1-freight-restock.webp)

![The original quote incorrectly predicted a full sloop after transferring the medicine.](voyage-receipts/r1-career-fleet-mixed.webp)

### Round 2 · Settle the bill once

Repeat the [Cape Finch voyage](#sail-to-cape-finch). After selling the timber at Silver Sound, press **M**, select provisions and set the quantity to four. Press **B** to buy them for 20g, then **Esc**, **N**. At Cape Finch press **Enter**, **R**. The cargo still earned 55g. You arrive with **244g** and six rations. The receipt and log group unrelated cash changes under “Other business”. Press **G** to see the individual purchases.

![The new receipt shows where the extra 20g went.](voyage-receipts/freight-restock.webp)

In a second replay we started with 8g in arrears. The crew received 16g, including 8g for the last run. That left 236g in cash. Only the new payday counted against this voyage. The forecast and result both stayed at 55g. The reserve still protects the full wages owed.

At Red Bluff we staged five timber aboard the sloop and five medicine aboard the brig. Each takes ten spaces on its own ship. After **G**, the medicine’s weight balances the timber’s bulk and together they take fifteen spaces. The shipwright now predicts **five spaces free**. The ordinary trial below still fills the sloop. The [Palmwater sale](#race-for-palmwater-with-a-rescue-debt) also shows the remaining 45g owed.

![The corrected quote predicts five free spaces before taking the medicine.](voyage-receipts/career-fleet-mixed.webp)

Opus replayed the freight routes with earlier debts, new purchases and missed paydays. Both reviewers confirmed all four fixes in the second build. Astra then tried to repair Unicorn with only 2g aboard and 6g in protected wages. The shipwright said another 8g would suffice. Even after earning that, the captain would be 4g short.

![The old quote counted only the two gold already in the purse toward wages.](voyage-receipts/r2-career-fleet-short.webp)

### Round 3 · How much do we need to sail?

These three Red Bluff captures used a temporary test overlay to set a low purse and enable the wage reserve. The regular capture command uses the original 50g checkpoint. The crew needs 6g and the yard wants 8g. With **2g** aboard, the shipwright now says we need **12g more**. The crew’s hint also names the **Take 12 crates** button.

![The shipwright names the wages, repair bill and full shortfall.](voyage-receipts/career-fleet-short.webp)

At **13g** the yard still refuses the order. At **14g** either repair order becomes available. Choose **Pay 8g for repairs** or press **R**.

![The shipwright can accept the order at exactly 14g.](voyage-receipts/career-fleet-exact.webp)

![The bill is paid and all six gold for wages remain.](voyage-receipts/career-fleet-settled.webp)

A temporary check compared the quote with the repair order for 58 combinations of purse, wage reserve and back pay. Eighteen failed before this change. All 58 passed afterwards. The original Red Bluff trial still starts with 50g.

The receipt now treats other money entering or leaving the purse as cash movement. This also covers strongbox transfers. The [Palmwater receipt](#race-for-palmwater-with-a-rescue-debt) now names the 36g kept from the sale.

![At Cape Finch the 20g change in cash stays separate from the return on the cargo.](voyage-receipts/r3-freight-restock.webp)

## Play the current build

**Playable on 31 December 2026.** The crew now compares a cargo’s earnings with the estimate they gave before setting sail. The shipwright also tells you how much you can spend on your next load if you keep the prize or sell her. Try the two choices below in temporary copies of the same careers.

## Sail to Cape Finch

Run `make play-brig-freight`. Press **Enter**, **R**, **B** at Tern Haven. Wait for the navigator to stop at Silver Sound. Press **Enter**, **R** to sell the timber, then **N** to carry the rum onward. At Cape Finch press **Enter**, **R**. Keep the pointer off the other signs if using keys.

On master at `6b5ce42c`, the crew reported 73g before wages and food. The purse grew by 67g. You had to reconstruct the difference.

![The previous Cape Finch receipt reported a margin and the purse.](voyage-receipts/previous.webp)

Now look for **55g after upkeep**, exactly what the crew forecast at Tern Haven. Sales of 139g covered the cargo’s 66g cost and 8g in wages. Replacing the two rations the crew opened would have cost 10g at departure. We already carried that food, so no gold changed hands for it. The harbourmasters also paid 2g for news. That explains why the purse grew by **67g**, from 197g to 264g. We’ve earmarked 8g for the next payday, leaving **256g free**.

![The two cargo spaces become the freight result and the food the crew used.](voyage-receipts/freight-7-paid.webp)

Press **G** to see the same settlement after leaving the market. The log survives a reload. Any unrelated purchases or rewards during a detour change the purse independently.

![The captain’s log keeps earnings, cash, sales and the individual payments.](voyage-receipts/freight-log.webp)

### Turn back early

Restart and choose **Enter**, **R**, **B**. At Silver Sound press **Enter**, **R**, **C**. You should see **36g** earned here, with the **55g** estimate identified as the plan for both stops. There’s no order to Cape Finch left to execute.

![The captain sells both loads at Silver Sound.](voyage-receipts/freight-9-local.webp)

Restart again and take just timber with **Enter**, **R**, **A**. At Silver Sound press **Enter**, **R**. This time the crew expected 47g. They earned **53g** in one crossing.

![The direct run finishes with 251g in the purse.](voyage-receipts/freight-8-short.webp)

## Reach Port Indigo after payday

Run `go run . -trial docs/plan/evidence/brig-orla.sav`. Press **Enter**, **C**. This older save starts halfway through a run. Its receipt can only report the margin before wages and food. Press **B** to buy 17 bundles of timber and sail. At Port Indigo press **Enter**, **R**.

The crew expected a 7g profit. Arriving on 6 September meant paying 8g in wages and opening three rations worth 15g. The cargo **lost 6g** even though news and the sale raised the purse from 122g to 133g.

![Port Indigo shows the cost of the longer crossing.](voyage-receipts/freight-late.webp)

## Race for Palmwater with a rescue debt

The [ordinary rum trial](brig-freight.md#race-a-rum-trader) still offers 21 barrels. These next two captures stage **60g of rescue debt** in that same trial before pressing **Enter**, **C**. Run `timeout 120 go test ./internal/game -run '^TestCoastingReceipt$/^rival$' -count=1 -v` to reproduce this case.

The harbour took 3g from our sugar sale. With 57g still owed, 16 barrels cost 37g and 20 cost 52g. Both could earn 32g after the harbour’s share and food. The crew chose 16 to keep 15g and four spaces free. At the rival bid we might earn only 3g.

![The crew compares the two payments after debt for the same 16 barrels.](voyage-receipts/freight-debt.webp)

The rum fetched just 48g. After the harbour took 12g, we kept 36g. Replacing our ration would cost 3g, leaving a **4g loss**. A rival estimate only models known incoming shipments. More trade can still change the price.

![The harbour deduction and cash outcome at Palmwater.](voyage-receipts/freight-debt-paid.webp)

## Keep Unicorn or sell her

Run `go run . -trial docs/plan/evidence/career-fleet.sav` and press **Y**. Compare the [previous shipwright’s offer](career-fleet-quay.webp) with today’s quote.

![The shipwright at Red Bluff compares repairing and selling the prize.](voyage-receipts/career-fleet-quay.webp)

* **Keep her.** Press **C**. Paying the 8g repair bill leaves 42g to trade and 28 spaces on the brig. Press **G** to move the sloop’s eight rum aboard. Twenty spaces remain.
* **Sell her.** Restart, press **Y**, then **G**. The twelve cloth fill your sloop. Press **X** once to check the offer and again to accept. You keep 70g of the 78g offer and now have 120g. All twelve hands still draw wages.
* **Send her ahead.** Restart, then press **Y**, **R**, **H**, **T**. The existing order sends the repaired brig with both loads to Needle Rock. She waits for you to meet her there.

With 40g of rescue debt, two carried quarters and wages protected, the automated replay quoted 36g free after taking command and 96g after selling. Both matched the actual orders.

## Feedback that will change the next build

1. At Cape Finch, which figure would you use to judge the voyage and which would you spend? Did the food look like a second payment?
2. At Silver Sound, what made you sell or sail on? Note the current date, bid, remaining food and the next payday if you got a different result.
3. At Red Bluff, would you give up 70g to keep Unicorn? What would you send her to do while the sloop is elsewhere?

## Verification and handoff

The desktop build and full test suite passed. Desktop capture played the orders above. The tests also covered pointer orders, the ordinary market, cancellation, a reload between sales, the entire first payment going to rescue debt, arrears, unrelated cash and older saves. The [two-year and twelve-chart comparisons](brig-freight.md#what-the-scripts-measured) reproduced their earlier results. Six of twelve starts offered a pair needing more than 20 spaces. All six favoured the direct run per day. That sample leaves the long-term value of a second hull open.

```sh
timeout 240 make
timeout 1500 make test
BRIG_TRIALS=1 timeout 350 go test ./internal/game -count=1 -run '^Test(Coasting|Shipwright|Prize)' -v
CAPTURE_DIR="$PWD/dist/receipts" CAPTURE_ONLY=freight- timeout 210 go test -tags capture -count=1 -v ./internal/game
CAPTURE_DIR="$PWD/dist/receipts" CAPTURE_ONLY=career-fleet timeout 210 go test -tags capture -count=1 -v ./internal/game
```

New orders carry an optional `Coasting.Account` with the accepted estimate, departure food stock remaining on the pricing curve, rations opened, their value, opening arrears, wages paid, withheld proceeds and news income. The existing log keeps completed results. Old saves need no conversion. The market, pay schedule and cargo rules are unchanged. These are desktop checks. Browser play and human feedback remain open.

**Next playable step.** Follow the same captain for a season after the sale and after sending Unicorn ahead. Measure time waiting, crew costs, deliveries and cash available for the next load before adding an independent trade order. Keep the existing destination order and separate trading sloop. Coordinate provisions with Crew, cargo transfers with Hold and encounter risk with Blockade.
