# A second cargo for Unicorn

**31 December 2026 · Both reviewers approved in round 2.** [Gladwin came home](prize-return.md) on 10 May with an empty brig. The yard will buy her for 78g. Gladwin knows a merchant who will sell him eleven barrels of rum for 32g. If you give him the cargo, you can race ahead with the post.

[Start at Red Bluff](fleet-next-job.sav) with `make play-fleet-next-job`. This save comes from the direct Windward crossing with an order to return after selling the indigo. No one has moved a hand, changed the prices or topped up the purse since the reunion.

## Council review

| Reviewer | Round 1 | Round 2 |
| --- | --- | --- |
| Astra | 8/10 | 9/10 |
| Opus | 8/10 | 9/10 |

At `5c14e442`, both reviewers chose to keep Unicorn, send Gladwin to sell and wait, and carry the letter themselves. Both would reconsider if they needed the cash on 22 May. Both would keep the journey test.

Astra traced a lost 9g when signing for mail first, spotted a captain promising to wait with cargo on the empty return and asked for a clearer explanation when wages tied up the purse. Opus found no lead to a job when sailing together, a missing mail comparison after signing and a longer path to sail after ordering Gladwin home. Opus also flagged mismatched cargo units and asked what the sloop might do while waiting at Heron Bay.

At `74e0605d` both reviewers verified the fixes and again chose the letter and a rendezvous at Heron Bay. Both recommended keeping the two tests. Astra wanted to compare the sloop’s arrival with Gladwin’s before paying. Opus spotted a berth hint that could send a deep ship away and a tight fit for the letter button under a long order. The final checks below follow those votes.

## Final checks · Compare the passages before paying

Run `make play-fleet-next-job`, then press **Enter**, **Y**, **J**. The sloop’s estimate now appears beneath her guns. In this wind she could reach Heron Bay in 15 days. Gladwin expects 28 days to reach the buyer or 75 days for the round trip. Those are forecasts. In the replay the sloop arrived on 22 May and the brig on 3 June.

![The sloop’s estimate beside the price and the two orders](fleet-next-job/final-offer.webp)
![The order leaves 128g and offers the letter between the ships](fleet-next-job/final-wait.webp)

I staged a merchantman at Palmwater to check a hull that cannot berth there. Before the fix the game told me to press **P** to stay, even though the order looks for another port. Now **P** says **Nearest port** and the captain explains that a fresh load needs a working deepwater quay. In this case no suitable port was reachable. The brig can still berth at Red Bluff.

![Before the fix a merchantman at Palmwater was told to berth here](fleet-next-job/review-shallow.webp)
![After the fix the order requires a working deepwater quay](fleet-next-job/final-shallow.webp)

I also staged longer captain and ship names with Needle Rock marked. The letter button sits below the order card with room for a fourth line. Clicking it set the sloop’s course for Heron Bay. The brig kept her order to return to Red Bluff.

![Longer names with a separate chart mark and a matching Heron Bay letter](fleet-next-job/final-long.webp)

## Round 2 · Take the letter first

Run `make play-fleet-next-job`. Press **Enter**, **O**, **J** to sign for Heron Bay. Press **Y**, **J** to hear Gladwin’s offer. He should explain why letting him take the rum keeps your letter at 12g. Choose **J** to have him wait or **Q** to send him home after selling. Press **E** in either case. The sloop sails for Heron Bay with the letter already signed. Dock on arrival and check **G** after the sale on 3 June.

### Before the fix

The purchase briefly put all eleven barrels aboard the sloop. The postmaster remembered its heaviest load, even after the transfer. The letter paid just 3g, leaving 192g on 3 June. There was no shortcut to sail.

![The offer lost its mail comparison after signing](fleet-next-job/issues-signed.webp)
![The sloop was empty but had no letter button](fleet-next-job/issues-dispatch.webp)
![Signing first cost 9g, leaving 192g after the sale](fleet-next-job/issues-receipt.webp)

### After the fix

The same merchant now loads Unicorn directly. The sloop’s cargo record stays intact. I tried all four combinations of signing before or after buying and choosing wait or return. Each paid 12g plus 1g for news on 22 May, then 60g from Gladwin on 3 June. Signing a Windward letter instead kept its 8g fee and offered no shortcut to the wrong port. I also staged an earlier load of four units. The already reduced 8g fee stayed at 8g.

![Gladwin explains why eleven barrels would cut the signed letter to 3g](fleet-next-job/round2-signed.webp)
![The existing letter is ready to sail while Gladwin waits at the buyer](fleet-next-job/round2-dispatch.webp)
![Ordering a return still lets the sloop carry the letter to Heron Bay](fleet-next-job/round2-return.webp)
![The log now shows 12g for mail even though the letter was accepted before the purchase](fleet-next-job/round2-receipt.webp)
![The empty brig names Red Bluff as her destination after selling](fleet-next-job/round2-back.webp)
![An unrelated Windward letter stays on the sloop without an invitation to sail elsewhere](fleet-next-job/round2-other.webp)

### Finding work and paying the crew

Restart, then press **Enter**, **Y**, **W**. The ships are sailing together. Look for **Stay here** at the bottom left. Try **J** before berthing, then **P**, **J**. Gladwin can now price the load. I staged a second check with only 6g in the purse, all set aside for wages. The order explains why that money is unavailable.

![Previously the blocked order only mentioned the chart destination](fleet-next-job/issues-company.webp)
![The yard now points to Stay here before the player tries Trade](fleet-next-job/round2-alongside.webp)
![The blocked order explains how to berth and ask for work](fleet-next-job/round2-company.webp)
![Previously the merchant blamed a lack of work](fleet-next-job/issues-reserve.webp)
![The crew’s reserved pay explains the empty trading budget](fleet-next-job/round2-reserve.webp)
![Dispatching before signing also gives the sloop a letter button and a consistent barrel count](fleet-next-job/round2-wait.webp)

## Before · The shipwright had the floor

The sloop and Unicorn were empty. The shipwright offered 78g, but **Trade** was disabled. A captain could buy the goods personally, transfer them, find a buyer on the chart and come back to give orders.

![The shipwright at Red Bluff and the two empty holds](fleet-next-job/before-deck.webp)
![Asking to trade with the chart still pointing at Red Bluff](fleet-next-job/before-offer.webp)

## Round 1 · Give Gladwin another job

Run `make play-fleet-next-job` once for each route. The game opens paused just outside Red Bluff with 160g. The trial uses a temporary save directory.

1. Press **Enter** to dock, then **Y**. Read the shipwright’s offer between the ships. Gladwin is aboard Unicorn on the right. Click **Find work** or press **J**. Check both holds and your purse. **Escape** walks away with all 160g. Reopen with **Y**, **J**.
2. Decide what to do with 32g. Heron Bay offered 60g two months ago. At that price Gladwin would keep 6g and you would make 22g on the cargo before upkeep. He can wait there or try to bring Unicorn back. The 6g on 1 July pays the whole crew either way.
3. Choose **Buy for 32g, sell and wait at Heron Bay** with **J**. Look for 128g, eleven barrels on Unicorn and an empty sloop. You can still leave the mail ashore. Click **Sail with the 12g letter** or press **E** to take it and cast off. Use **8** to speed up.
4. Press **Enter** at Heron Bay. On 22 May the postmaster paid 12g and the town paid 1g for news. **Y** shows where Gladwin is. Close the ship view, leave the dock with **Escape** and wait offshore with sails furled. If paused, press **Space**, then **8**.
5. Open **G** when the brig arrives. On 3 June the merchant paid 66g. Gladwin kept 6g, so 60g reached the purse. Check for **201g**. Dock again with **Enter**, **Y**, **J**. Today the merchant has no promising return load. Nothing is bought automatically.

![Gladwin has found rum while the yard still offers cash for Unicorn](fleet-next-job/round1-deck.webp)
![The cost, older bid, shares, mail advantage and two sailing orders](fleet-next-job/round1-offer.webp)
![The new cargo aboard Unicorn and the matching letter offered between the ships](fleet-next-job/round1-wait.webp)
![Both ships leave Red Bluff on their own orders](fleet-next-job/round1-sailing.webp)
![The post at Heron Bay after the sloop arrives](fleet-next-job/round1-posted.webp)
![Ripley tracks the brig while the sloop waits offshore](fleet-next-job/round1-waiting.webp)
![The log records the purchase, the orders, the mail and the actual sale](fleet-next-job/round1-sold.webp)
![The merchant has no promising load for the next crossing](fleet-next-job/round1-again.webp)

### Send her home instead

Repeat **Enter**, **Y**, **J** and choose **Q**. The rum goes to Heron Bay, then Gladwin sets course for Red Bluff if the sale succeeds. A failed sale leaves him waiting at the buyer with the cargo. In round 1 the same mail run took **Enter**, **O**, **J**, **Escape**, **M**, **N**. In round 2, press **E**. After delivering the letter, wait offshore again.

![The paid cargo and the order to come home](fleet-next-job/round1-home.webp)
![The sloop at Heron Bay as the empty brig heads for Red Bluff](fleet-next-job/round1-back.webp)

### Is the second ship worth keeping?

I held the other decisions steady through 3 July. Each route takes one Heron Bay letter and then waits. Each crew costs 6g on 1 July and uses the last ration that day. A captain could fit more work into that time.

| Who carries the rum? | Cash after the letter and any immediate sale on 22 May | After Gladwin docks on 3 June or the same date alone | After payday | Where is Unicorn? |
| --- | ---: | ---: | ---: | --- |
| Nobody | 173g | 173g | 167g | Red Bluff |
| You | 198g | 198g | 192g | Red Bluff |
| Gladwin, then wait | 141g | 201g | 195g | Heron Bay |
| Gladwin, then come home | 141g | 201g | 195g | Still sailing to Red Bluff |
| You, after selling Unicorn | 276g | 276g | 270g | Sold for 78g |

**The extra ship earned 3g on this run.** The empty sloop earns 9g more on the letter and Gladwin keeps 6g. Carrying the rum yourself puts 57g more in hand on 22 May. Selling the brig gives you the most cash and gives up a ship still worth 78g at Heron Bay. Gladwin reached Red Bluff at tick 1190, after payday.

To carry the rum yourself, dock with **Enter**, open the merchant with **M** and press **→** ten times to select eleven barrels. Press **B**, **Escape**, **O**, **J**, **Escape**, **M**, **N** to buy, sign for Heron Bay and plot the passage. Unpause if needed. On arrival, press **Enter**, **M**, **A**, **V** to sell all eleven. For the cash-out run, sell the brig with **Y**, **X**, **X** after docking at Red Bluff and before visiting the merchant.

![The sloop earns 3g for mail and the captain collects the entire rum sale](fleet-next-job/round1-personal.webp)
![Selling Unicorn puts another 78g in the purse](fleet-next-job/round1-sold-brig.webp)
![The full fleet after the 1 July payroll](fleet-next-job/round1-wages.webp)

### Was it worth coming home nine days early?

The [previous trial](prize-return.md) reunited the fleet at Red Bluff at tick 555 with 160g or at Needle Rock at tick 624 with 169g. The earlier start **did not** earn back 9g before that second reunion. The short Windward letter and news paid 9g at tick 633. The longer Heron Bay letter and news paid 13g at tick 654. The rum order tied up 32g until tick 737.

I replayed the other reunion too. Needle Rock’s merchant offered four timber for 8g. Sending the timber to Red Bluff brought 11g back. Taking the longer letter to Heron Bay added 12g with news. After the same payday the fleet had 178g, with the brig at Red Bluff and the sloop at Heron Bay. Red Bluff’s better cargo mattered more than the head start. The two routes also reached different markets on different dates. This comparison covers one more job at each quay.

### What to look for

Before pressing **J** a second time, what did you expect to spend, earn and risk? Which ship did you expect to wait, and where? Did you see how to take the letter? Was the extra 3g and a brig at the buyer worth waiting for? If you find a different price or an unclear order, please include the port, date, cash, ship orders and a screenshot of the offer or log.

### Scope and handoff

**Verification.** I ran `make`, `make test` and the focused prize, meeting and button tests. The separate browser restart test was skipped. I played the trial through the game’s keyboard and pointer handlers, captured the rendered game and replayed both sailing orders through a save and reload. I checked the return button twice in succession, a changed budget before confirmation, no mark, no funds and walking away. The budget checks used staged changes. The receipts above come from the unmodified career. The permanent tests are `TestPrizeSaleFreshLoad` and `TestPrizeSaleSignedBeforePurchase`. I did not test physical touch controls.

The merchant offers the existing direct freight suggestion when both holds are empty, a captain and hands are aboard the berthed ship and the whole load fits both decks. A different route might be better for that hull. The shortcut uses the usual market purchase, sale, meeting and payroll. The sloop keeps its chart mark until you choose to sail. There are no new save fields, automatic purchases or repeat orders. The mail shortcut appears only for a matching letter on an eligible outward passage without another transfer, a provisioning bill or a shortage.

Crew and Hold still need to agree how food travels separately before a distant brig can run out on her own. Blockade owns encounters away from the flagship. The next independent test is to repeat this progression from a starting sloop through multiple captures and paydays, including a market where selling the brig wins.
