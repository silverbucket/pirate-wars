# Two ships, one buyer

**31 December 2026 · Astra and Opus approved [round 2](#round-2--what-happens-after-the-sale).** [Trial save](shared-buyer.sav). Good Intent is full. Crowther wants to send Tern with seven more bundles to the same timber merchant. If we get there first, will the buyer still want his cargo?

Run `make play-shared-buyer` and press **Enter**, **Y**, **J**. **E** takes the letter without buying. **Q** or **J** spends 21g on Tern’s timber, then **E** sails with the letter.

## Council review

| Reviewer | Round 1 | Round 2 |
| --- | ---: | ---: |
| Astra | 9/10 | 9/10 |
| Opus | 8/10 | 9/10 |

Both reviewers chose **Q**, **E** at `f5373bf9` (rebased as `724c274f`). Both would sell the brig’s cargo immediately. They agreed the position of the buttons could make **Q** look like a way to sell first and **J** a way to sell second. Astra also wanted the brig’s crossing time back when it could carry the extra load. Opus wanted to see what sending cargo already aboard Tern would earn over selling it here. Both recommended keeping the regression test.

At `27f09046` both reviewers approved the revised offer and would still send Tern home after the sale. They suggested explaining when Crowther sells on the separate screen for cargo already aboard. That screen also lets him carry the cargo without selling. Opus pointed out that “after shares” includes rescue repayments without naming them. We kept the reviewed wording for this release.

After rebasing onto `5eef1175`, the three round-two screenshots matched byte for byte, all three voyages produced the same receipts, and the focused tests, `make` and `make test` passed.

## Before · 274e3cb8

This save continues the [two full brig passages](tern-trade.md). At Tern Haven, just after the sixth delivery, we bought 18 bundles for 39g. Four provisions fill the remaining spaces. We saved at the quay, with no change to the cargo or market.

![The quay after our timber purchase.](shared-buyer/before-quay.webp)

![Crowther proposes the same goods for the same port.](shared-buyer/before-captain.webp)

Crowther expects to clear 11g after paying 21g for timber and keeping 3g for himself. That assumes he gets the full 35g from the month-old report.

![The quote ignores the timber aboard our brig.](shared-buyer/before-offer.webp)

![The order sends Tern to Cape Finch and then home.](shared-buyer/before-return.webp)

Our own sale reduced what the buyer paid him to 28g. Crowther kept 2g and sent home 26g. The extra timber earned us 5g.

![The log shows the lower price Crowther received.](shared-buyer/before-brig-sold.webp)

## Round 1 · Who sells first?

Run `make play-shared-buyer`. Press **Enter** to dock, **Y** to meet Crowther and **J** to ask him to find work. You have 165g and owe the crew 13g on 1 July. Your brig holds 18 bundles of timber and four provisions. Tern can squeeze seven more bundles beside the five crates she already carries.

Crowther has heard that Cape Finch would pay 35g. That was a month ago, and now you’re his competition. He explains why he might fetch only 28g. Look under each hull to see what you stand to gain if that ship sells first.

![The two likely sales and the chance to sail with the letter alone.](shared-buyer/r1-offer.webp)

**Q** spends 21g and orders Crowther home after the sale. **J** spends the same 21g and has him wait at Cape Finch instead. Neither order decides who sells first. **Escape** closes the proposal without spending anything.

![Crowther agrees to bring Tern home.](shared-buyer/r1-return.webp)

![The other order keeps Tern at the buyer.](shared-buyer/r1-wait.webp)

### Sell the brig’s timber first

Press **Q**, then **E** to sail with the 9g letter. You have 144g left. The navigator takes you to Cape Finch.

![Both ships leave Tern Haven.](shared-buyer/r1-sail.webp)

At Cape Finch, press **Enter** to deliver the letter, then **M**, **↓** four times to select timber, **A** for all and **V** to sell. The merchant pays 89g.

![The brig sells all 18 bundles.](shared-buyer/r1-brig-sale.webp)

Press **P**, **1**, **B**, **B** to buy two provisions for 6g, then **Escape**, **V**, **J** to take the Silver Sound letter and sail. Check **G** when Crowther sends word. He earned 28g and kept 2g, leaving us 26g for a load that cost 21g.

![The two sales, the 9g letter, wages and the new provisions leave 251g.](shared-buyer/r1-brig-end.webp)

### Let Tern sell first

Restart and press **Enter**, **Y**, **J**, **Q**, **E** again. The brig still arrives first. This time stay offshore at Cape Finch with sails furled. If paused, press **Space** to resume. Use **8** to speed up. Time stops inside the port, so wait for Crowther’s sale before docking.

![Crowther receives the full 35g and keeps 3g.](shared-buyer/r1-tern-sold.webp)

Now dock, deliver the letter and sell the same 18 bundles. You get 82g. Crowther’s larger payment cost you 7g on your own sale.

![Our receipt when Tern has already sold.](shared-buyer/r1-tern-sale.webp)

Buy the same two provisions and take the Silver Sound letter. Crowther kept an extra gold piece and you spent another 15 days waiting to dock.

![The log on 22 July shows 250g after both sales.](shared-buyer/r1-tern-end.webp)

### Keep the gold and take the letter

Restart and press **Enter**, **Y**, **J**, **E**. The letter button now lets you leave at once. Crowther stays at Tern Haven. You keep all 165g and the merchant keeps the extra timber.

![The brig leaves with a full hold and all 165g.](shared-buyer/r1-decline.webp)

Sell at once on arrival and repeat the same provisions and Silver Sound orders.

![The brig still gets 89g.](shared-buyer/r1-decline-sale.webp)

![Without the second cargo the purse holds 246g.](shared-buyer/r1-decline-end.webp)

### What changed by 22 July?

| Decision | Our timber | Crowther sent | Extra spent | Purse | Gain over going alone |
| --- | ---: | ---: | ---: | ---: | ---: |
| Sell ours first | 89g | 26g | 21g | 251g | 5g |
| Let Crowther sell first | 82g | 32g | 21g | 250g | 4g |
| Leave Tern in port | 89g | 0g | 0g | 246g | — |

All three runs ended at tick 4010 with four provisions, morale at 100, no arrears and the next letter still aboard. Each paid 13g in wages, earned 2g for news and collected 9g for the letter. Taking the first sale saved both time and money. The extra 5g has to justify risking 21g and giving up use of Tern until she returns.

### When the warning stays quiet

In `make play-tern-trade`, press **Enter**, **Y**, **J**, **I**, **J**, **I**, **J**. The buyer would still pay 35g for each of two smaller timber lots. Crowther gives the usual offer.

![Seven bundles on each ship leave the reported price unchanged.](shared-buyer/r1-same.webp)

In `make play-fleet-next-job`, press **Enter**, **Y**, **J**. Gladwin can still take the original direct run with both holds empty.

![Gladwin’s original offer.](shared-buyer/r1-direct.webp)

### Evidence and limits

The focused fleet, prize, mail and trade tests, `make` and `make test` passed. The three journeys used the same saved voyage, game controls and sailing ticks. The screenshots show the live offer and the receipts from each route. The regression test clicks through the offer, checks both forecasts and leaves with the letter. It checks both markets, the purse, the course and the cargo left aboard each ship.

Separate checks covered existing cargo bound for a marked port, stolen timber, an empty hold, rescue debt, an already signed letter, spare space on the brig, waiting after sale, missing price reports and a projected meal shortage. The shortcut stayed closed when the passage estimate required food we lacked. The initial estimate assumes steady wind. In these runs the crossing took us past 1 July, so keep the food aboard.

Both prices use copies of the last report. Other traders and changes at the port can still alter the actual sale. The comparison assumes both captains sell their lawful cargo in full. It doesn’t change the merchant’s stock, the captain’s tenth, the saved orders or the fleet’s shared costs.

**Next playtest.** Buy on the brig with **I** and try to leave with the letter. Count how many steps it takes to choose between sailing now and asking Crowther for another load.

## Round 2 · What happens after the sale?

Crowther now tells you he’ll sell as soon as he docks. Both forecasts start with “If” because either ship can sell first under either order. **Q** tells him to come home afterward. **J** tells him to wait there.

![Crowther explains when the sale happens. The two hulls show what each captain might get.](shared-buyer/r2-offer.webp)

Try **Q**, **E** twice. Sell on arrival the first time. On the second run, stay outside the harbour until Crowther sells. The [two receipts](#what-changed-by-22-july) show why waiting costs a gold piece even though his cargo earns more.

### What if the brig has room?

The next two frames use temporary changes to cargo in memory to check less common offers. The playable save still starts with 18 bundles aboard the brig.

With 11 bundles aboard instead, the brig has space for seven more. Crowther estimates six days to Cape Finch. You could clear 13g by carrying the extra load yourself or 10g by sending Tern. The 9g letter pays the same either way.

![The offer beside Crowther shows the brig’s crossing time, gain and mail pay.](shared-buyer/r2-room.webp)

### What if Tern already has timber?

With seven bundles already on Tern and Cape Finch marked, her cargo would fetch 11g here. Selling hers here and ours at Cape Finch would leave 100g from timber. Sending her to join us instead would bring in 115g if we sell first or 114g if she does. Both ships now show the difference after shares.

![Both forecasts compare the proceeds with selling Tern’s timber here.](shared-buyer/r2-marked.webp)

The comparison prices the offered lot. Crowther still chooses what to offer from the reported prices before considering the brig’s cargo. On other routes a different cargo might do better if both ships sell to the same merchant.

The focused tests, `make` and `make test` passed again. We replayed all three journeys and checked the extra room and local sale figures separately.
