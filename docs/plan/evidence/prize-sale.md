# Gladwin’s first sale

At Red Bluff, Unicorn carries stolen cloth. We can put our rum aboard her and send Gladwin to sell it at Needle Rock while we keep the sloop. Will we trust the last price that reached Red Bluff, or sail there ourselves?

**Play in under a minute.** Run `make play-fleet-season`. Press **Y**, **R**, **H**, **O**, **J** to compare Red Bluff with Needle Rock. Press **J** again to send Gladwin, then **Enter**, **Space**, **8** to wait off Red Bluff. Press **G** for the receipt.

![Gladwin compares selling now with sending the rum to Needle Rock.](prize-sale/final-offer.webp)

**Stop rule.** Try one load and one crossing from [the season trial](fleet-season.sav). Stop if the quote reveals a distant price, the captain sells anything else, a diversion lets another port buy the rum, or a reload pays twice. Compare with carrying the same rum to the quay before considering a repeat order.

![Before the order, Gladwin could only carry the rum to Needle Rock and wait for us.](fleet-season/alone.webp)

## Council review

| Reviewer | Round 1 | Round 2 | Round 3 |
| --- | ---: | ---: | ---: |
| Astra | 8.5/10 | 9.2/10 | 9.5/10 |
| Opus | 8.1/10 | 8.8/10 | 9.2/10 |

Both reviewers replayed the focused checks at `3f8dff34`. Astra found access to reports at closed quays and an invisible cancellation after a partial transfer. Opus caught the missing local price, an open channel treated as blocked and a repair bill that sounded paid. Both recommended keeping the three gameplay tests. The eight frames in round two show the revisions.

**Consensus in round three at `b2e785ce`.** Astra and Opus both approved the playable sale. The three reviewed commits replayed unchanged on `55a534e7`. The final wording pass below followed their nonblocking suggestions.

### Final changes after the vote

Astra suggested marking less reliable forecasts. For news between two and six months old Gladwin now calls the take approximate. At six months the report is too old for a sale order. The historical bid stays dated. Like the hired sloop’s sales, delegated sales bring in gold but do not count toward Merchant prince. To earn that distinction, use the merchant exchange yourself at three ports.

![With two-month-old news Gladwin says we would get about 41g.](prize-sale/final-older.webp)

Opus asked for clearer ways to change our minds. After you send Unicorn, **Sail with me** cancels the passage and the sale while she is still alongside. Taking back part of the load cancels the sale alone. **Trade** then quotes the new load.

![Gladwin has his orders and the fleet view explains how to cancel them.](prize-sale/final-sent.webp)

![After one barrel comes back the crew points to Trade for another offer.](prize-sale/final-cancel.webp)

When changing buyers, the preview names the sale we would lose. In the staged patrol example below, **Escape** keeps the original sale at Heron Bay.

![The new buyer is blockaded and either new order cancels our sale at Heron Bay.](prize-sale/final-replace.webp)

## Round 3 · One barrel back

Astra scored `b0092f05` **9.2/10** and spotted a patrol warning hidden by the old sale when changing buyers. Opus scored it **8.8/10** after finding that the captain could no longer ask for a new quote after taking back one barrel. Both reviewers repeated the focused tests and endorsed the three gameplay checks.

**Try the revised order.** Start `make play-fleet-season`. Press **Y**, **R**, **H**, **O**, **J**, **J**. Before resuming time, press **M**, **←**, **Enter**. You’ve taken a barrel back. The original sale is off, but Unicorn still has orders to carry the other seven to Needle Rock.

Press **J**. Gladwin now quotes the seven barrels on his deck. His share would leave us 36g at the last reported price. **Escape** leaves him with instructions to carry the rum and wait. **J** authorizes the revised sale without restarting the passage.

![Gladwin compares 38g at home with 36g for the smaller load.](prize-sale/r3-revised.webp)

Press **J**, **Enter**, **Space**, **8** from that offer, then **G** on arrival. Gladwin sold seven barrels for 42g. We received 38g, bringing the purse to 80g. The log shows the old order, its cancellation, the new order and just one payment. The sloop still has one barrel.

![The log accounts for all eight barrels and a single payment.](prize-sale/r3-seven.webp)

**Change the buyer.** While still alongside, the captain can mark another port and request new terms. In this staged patrol check, Unicorn already had an order for Heron Bay when we marked Needle Rock. Gladwin warns about the patrol at the proposed destination. **Escape** keeps him bound for Heron Bay.

![Gladwin explains the rum blockade at Needle Rock before we replace the Heron Bay order.](prize-sale/r3-replace.webp)

**What this trial tells us.** Sending the rum is a gamble. The full load earns 43g at home immediately. Even the best reported bid leaves only 41g after commission. We did one gold better than home because the price rose before Unicorn arrived. The next payday trial should include a buyer whose reported bid already beats the local return after commission, and measure what the sloop can earn while Gladwin is away.

## Round 2 · Would you sell at home?

**The merchant in Red Bluff offers 43g immediately.** That is 2g more than Gladwin expects to send home and just 1g less than he actually sent in this replay. He would also stay aboard the sloop as your navigator if you sold the rum here. I kept the close decision because a captain who needs cash today should have a reason to decline.

For the local price, restart `make play-fleet-season`. Press **Y**, **R**, **Enter**, **Enter**, **M**, **A**. The merchant’s first barrel is worth 6g. The price drops as he buys, so **V** sells all eight for 43g. Our 42g purse would reach 85g.

![The merchant offers 43g for all eight barrels on the morning of departure.](prize-sale/r2-local.webp)

For Gladwin’s price, restart and press **Y**, **R**, **H**, **O**. **Trade** now stays beside **Send to Needle Rock**. Before you appoint a captain it explains why you need one. **Next** still cycles through candidates in the officer’s panel.

![Gladwin offers to sell the rum. Trade sits between the two orders for Unicorn.](prize-sale/r2-captain.webp)

Press **J**. Gladwin quotes both choices after any rescue deductions. **Sell load** sends the rum to market. **Carry only** tells him to wait with the cargo. **Escape** closes the view without sending him. Try **J**, **Enter**, **Space**, **8** to replay the full crossing described below.

![Gladwin compares 43g here with 41g at the last reported bid.](prize-sale/r2-offer.webp)

### What if we change the order?

From the preview press **J**, then **M**, **←**, **Enter** before resuming time. One barrel comes back to the sloop. Gladwin sails to Needle Rock with the remaining seven but has no permission to sell them. The receipt survives the return from the cargo view.

![The crew explains that taking part of the promised load back cancelled the sale.](prize-sale/r2-cancel.webp)

### What if a port closes?

These four frames use staged conditions. The ordinary season trial starts with open quays. A closed home port or an inspection prevents access to the local price reports. The player can still give the ordinary delivery order to an open destination.

![Red Bluff refuses access to the merchants. No prices appear.](prize-sale/r2-closed.webp)

I gave Unicorn 30 points of hull damage after settling her old bill and put a patrol outside Needle Rock. The officer explains that the navy is stopping rum. The yard will charge 3g for the new damage.

![The offer warns of the patrol and the separate repair charge.](prize-sale/r2-patrol.webp)

I advanced only the prize to keep the buyer’s stock, clock and patrol fixed. When the patrol stayed on station, Unicorn kept all eight barrels and the purse stayed at 42g. The yard still repaired her.

![The blockade prevented the sale. The rum is still aboard.](prize-sale/r2-blocked.webp)

When the brig left its station, the channel opened. At the unchanged price of 45g, Gladwin sent back 41g. The purse reached 83g and the yard is still owed 3g. A separate check confirmed that a patrol stopping cloth also let the rum through.

![The payment reaches the purse before the captain settles the bill.](prize-sale/r2-open.webp)

## Round 1 · The rum or the rendezvous?

Run `make play-fleet-season`. Each launch opens a temporary copy of 3 March 1690. The game starts paused, with Needle Rock marked. These keys are also buttons on the ships.

1. Press **Y**. The shipwright has finished repairing Unicorn. Pay the 8g bill with **R** and send your eight barrels of rum over with **H**. Your sloop is empty. The brig carries twenty units, including twelve bales of stolen cloth.

![Gladwin offers to sell cargo and warns that we will lose our navigator.](prize-sale/load.webp)

2. Press **O** to put Gladwin in command. He leaves the navigator’s post on your sloop. In this wind he can cut Unicorn’s estimate from 73 days to 65. In round one, **Trade** appeared next to his portrait. It now sits beside the delivery order.

![Gladwin names the rum and its buyer.](prize-sale/captain.webp)

3. Press **J** once. Gladwin has only the news that reached Red Bluff. Four days ago Needle Rock would have paid 45g for all eight barrels. He keeps a tenth of the actual price, rounded down to whole gold. At that bid he would keep 4g and send back 41g. The price can fall as well as rise.

![The officer quotes one load, the age of the bid, his share and our return.](prize-sale/offer.webp)

4. **Escape** closes the offer and the fleet view. **T** sends the ship with all the cargo and no sale. Try **T** on a separate run. For the sale, press **J** again instead.

![Carry only leaves the cargo aboard until we meet the ship.](prize-sale/carry.webp)

![Gladwin takes the order and hoists sail. We can still recall him while alongside.](prize-sale/sent.webp)

5. Press **Enter**, **Space**, **8**. Leave your sails furled off Red Bluff. The crossing takes about 13 seconds at eight times normal speed. If you open **Y** to check his progress, close it with **Enter** and press **8** again. Pursuit and danger can interrupt fast travel.

![Unicorn has left. We can take our sloop elsewhere.](prize-sale/waiting.webp)

6. Watch the speed return to normal on 24 April. Press **G** to see the receipt, **G** again to close the log and **Y** to check the brig. The buyer paid 48g. Gladwin kept 4g. Our purse rose from 42g to 86g. The twelve bales are still aboard at Needle Rock.

![The sale reaches the flagship outside Red Bluff.](prize-sale/arrival.webp)

![The log records one order, one payment and the earlier repair bill.](prize-sale/receipt.webp)

![Unicorn waits at the quay with twelve spaces of cargo occupied.](prize-sale/moored.webp)

### What did the 4g buy?

I replayed the [manual meeting with four hands aboard Unicorn](fleet-season.md#did-the-forecast-hold). Gladwin stayed on the sloop to plot the crossing. We arrived after 239 ticks, waited another 205 ticks for the brig and sold the same rum ourselves for 48g. With Gladwin on Unicorn we received 44g after 410 ticks without leaving Red Bluff. He took the navigator’s post with him. We still have to meet him to take the cloth or bring him home.

This compares the rum receipts alone. Both crews still eat and draw pay. The manual run also made a return trade. The independent run has one sale and ends at the buyer. A repeat order needs a separate trial through payday.

**Useful feedback.** Before pressing **J** again, note which cargo you expect to leave the ship and what you think will reach the purse. After the sale, note whether the 4g felt worth giving up your navigator and what you did with the free sloop. Include the port, date, crew split and a screenshot of the log if the figures differ.

### Rules and checks

The officer proposes the lawful lot with the highest total reported bid among goods the port has priced within six months. Move goods between ships before confirming if you want a different lot. Food, ammunition, sealed consignments and stolen units stay aboard. Rescue debt applies to the remainder after commission. The optional `Sale` on a prize saves only the good and quantity. The existing passage owns the destination. Earlier saves have no sale pending.

Recalling the officer, taking back the load, changing flagship, replacing the passage or being turned away cancels the sale. A patrol stopping this good at landfall or a full purse leaves the goods aboard. The hired trading sloop and offshore boat keep their own orders. Pirates still do not attack a prize sailing independently.

The [trial](../../../internal/game/prize_sale_test.go) uses the buttons, saves during the crossing, resumes, checks the receipt and reloads again. Separate checks replace orders and turn the buyer hostile. A temporary replay also tried stale news, mixed ownership, missing officers, bad quantities, rescue debt, a full purse and a price collapse after dispatch.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 180 go test -count=1 -v ./internal/game -run '^Test(PrizeSale|PrizeCaptain|ShipsButtons|SendPrize|Shipwright)'
mkdir -p "$PWD/dist/prize-sale/replay"
FLEET_SEASON_FRAMES="$PWD/dist/prize-sale/replay" timeout 240 go test -count=1 -v ./internal/game -run '^TestFleetSeason$/^four$'
CAPTURE_DIR="$PWD/dist/prize-sale/screens" CAPTURE_ONLY=prize-sale timeout 240 go test -tags capture -count=1 -v ./internal/game
```

**Verification.** `make`, `make test`, the focused fleet tests, the four-hand comparison and the nine original desktop captures passed on macOS. After the first review I reran the build, full suite, fleet, transfer and blockade checks and captured fifteen frames, including the eight shown in round two. The full suite skips the separately invoked web reload test. The opening save predates this order.

**Round three verification.** The build, full suite, focused checks and eighteen desktop frames passed. I also tried editing a delivery after **Carry only**, recalling and reappointing Gladwin, reducing the shipment and changing buyers. Each preview left the previous order untouched on Escape. Adding a sale to the same delivery preserved the route and fractional sailing progress. A repeated **J** after confirmation explained the active order and created no second sale.

**After rebasing.** The final build, full suite, fleet, cargo and blockade checks, four-hand comparison and all nineteen desktop frames passed on macOS. The extra frame ages the report by two months to check the wording.
