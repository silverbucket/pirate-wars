# Bring Unicorn back to Red Bluff

**31 December 2026 · Both reviewers approved in round 2.** Gladwin can sell two bales of indigo at Needle Rock while you carry the mail. Should he wait for you there or bring the brig back to Red Bluff? On the direct crossing, meeting him at home gets the ships together nearly nine days sooner. Meeting him at the buyer earns another 9g.

Run `make play-fleet-payday`. This is the [same opening save](fleet-payday.sav) as [Two cargoes and a letter](fleet-payday.md). Start paused. Press **Y**, **J** to hear the offer. **Q** orders one return after the sale. **J** asks him to wait with the brig at Needle Rock. **T** sends her there without selling anything.

**Feedback that would help.** Before choosing, which port did you expect to meet at? Did you expect the 6g to come out of Gladwin’s payment? At Windward, could you tell which ship the dotted course belonged to? After the reunion, what would you do with the brig and those extra days? Please include the port, date, cash and a screenshot of any order that surprised you.

## Council review

| Reviewer | Round 1 | Round 2 |
| --- | ---: | ---: |
| Astra | 8/10 | 9/10 |
| Opus | 7/10 | 9/10 |

At `1e88d921` both reviewers chose to wait at Needle Rock for the extra pay. Astra favoured the Heron Bay route for the courier title. Both found a second tap could undo a sale or move hands. Astra also spotted a projected passage to a closed buyer. Opus wanted to know whether the wages were an extra charge for coming home.

At `8010f025` both reviewers independently reproduced the five balances and preferred to meet at Needle Rock via Heron Bay. Both would consider returning for another job at Red Bluff. They approved the pointer and save tests. I addressed two remaining issues after the vote.

## Final checks · A stray key and a late closure

Press **Y**, **J**, **1**. Previously that last key moved all four hands off the brig and dismissed Gladwin’s offer. The offer temporarily replaces five crew and command controls with the three cargo orders. The hidden controls now lose their shortcuts too. I checked **1**, **2**, **S**, **B** and **C** separately. All five kept the same offer, ships and hands. **Q** then sent Gladwin home after the sale. Close the offer with **Escape** and reopen **Y** to use the ordinary controls.

![Before the fix, a stray 1 emptied the brig.](prize-return/post-before-key.webp)

![After the fix, four hands remain aboard Unicorn. Gladwin explains that we have to sail to the buyer if he waits.](prize-return/post-after-key.webp)

I also staged a closure at Red Bluff just after Gladwin sent the 36g. The old chart still circled Red Bluff. The new chart keeps the solid course he is actually sailing and withdraws the promise to meet there. I advanced the brig until she diverted to Needle Rock. The purse stayed at 166g and the sold indigo stayed off the ship.

![Before the fix, the heading promised a meeting that the navigator said was impossible.](prize-return/post-before-later.webp)

![After the fix, the navigator asks us to wait for word of Unicorn’s next berth.](prize-return/post-after-later.webp)

## Round 2 · Keep the captain’s order

Press **Y** to see both ships. Click **Trade**, or press **J**. Compare the offer with the [first version](#round-1--give-gladwin-his-orders) and [the old deck](#before--he-always-waited-at-the-buyer).

![The ordinary controls are below the ship descriptions.](prize-return/round2-open.webp)

Gladwin now quotes both sailing times together. In the opening wind he estimates 65 days to the buyer and 95 days for the whole trip. Whichever order you choose, the fleet draws three rations and 6g in wages over those 95 days. Astra held the wind steady and measured 756 ticks, or 94½ days. With the changing wind in the trial, Unicorn was home almost 28 days sooner than forecast.

![Gladwin explains the shared expenses before we choose a quay.](prize-return/round2-offer.webp)

**Try two quick taps.** Double-click **Sell and return to Red Bluff**. The crew stays at eight hands on the sloop and four on the brig. Restart and try the other two orders. Each second tap now lands on a description or open water. The crew and flagship orders have their own space.

![Return formerly moved seven hands on a second click. The sloop now keeps all eight.](prize-return/round2-sent.webp)

![Wait formerly changed the flagship on a second click. Gladwin now keeps his sale.](prize-return/round2-wait.webp)

![Carry only formerly left one hand aboard Unicorn. She now keeps all four.](prize-return/round2-carry.webp)

Follow [steps 3 through 7](#round-1--give-gladwin-his-orders) after choosing **Q**. The flags now name both ports. The gold dots show the proposed return. Gladwin plots the actual course after the sale.

![The Windward chart names both Red Bluff and Needle Rock.](prize-return/round2-windward.webp)

![The view from Heron Bay just before the sale.](prize-return/round2-heron.webp)

**Two staged closures.** In separate checks at Windward I closed Needle Rock and then Red Bluff. Neither closure is part of the ordinary trial. The chart withdraws the dotted course and the meeting circle. If Needle Rock stays closed, Unicorn seeks another berth with the cargo. If only Red Bluff stays closed, Gladwin can sell and wait at Needle Rock.

![Needle Rock has closed to Gladwin before he can sell.](prize-return/round2-buyer.webp)

![Red Bluff has closed and Gladwin explains where to find him after the sale.](prize-return/round2-home-port.webp)

![On the ordinary run both ships meet at Red Bluff on 10 May.](prize-return/round2-home.webp)

`TestPrizeSaleDoubleClick` reproduced all three mistakes before the fix. It now taps each choice twice and checks the whole former button for overlapping actions. The existing button test covers the ordinary deck and distant chart. I repeated all five voyages, both fast-travel returns, the twelve separate order checks and the seven earlier payday runs. The cash and arrival dates below were unchanged.

## Before · He always waited at the buyer

At `93da3737`, selling meant sailing to Needle Rock to get the brig back. The only other choice on the offer was to carry the goods there unsold.

![The old offer at Red Bluff.](prize-return/before-offer.webp)

![Gladwin promises to sell and wait at Needle Rock.](prize-return/before-sent.webp)

## Round 1 · Give Gladwin his orders

1. At Red Bluff on 3 March, **Y**, **J** opens the new offer. Read Gladwin’s terms. The local merchant would pay 26g. The most recent report suggests 40g abroad. Gladwin would keep 4g and send us 36g. The fleet already has four rations. In this wind he expects the whole round trip to take 95 days, spanning three draws of food and one payday. Both ships draw from our existing stores and payroll wherever they are. Returning adds no separate fee.

![The three orders name the two quays and show their keys.](prize-return/round1-offer.webp)

2. Press **V** to compare the rum. Its higher offer still leaves less than selling it here. Press **V** again to return to indigo, then **Q**. The order names Needle Rock as the buyer and Red Bluff as the meeting place.

![Gladwin compares the other cargo.](prize-return/round1-rum.webp)

![The brig will sell only the indigo. The rum is still aboard.](prize-return/round1-sent.webp)

3. Before time moves, press **L** to bring the rum aboard your sloop. Press **Enter** to close the fleet view and **Enter** to dock. Use **M**, **A**, **V** to sell all eight barrels for 43g. You should have 120g.

![The other load comes across while both ships are still alongside.](prize-return/round1-back.webp)

4. Press **Escape**, **O**, **J** to accept the Windward letter. Press **Escape**, **M**, **N**, **Space**, **8**. Dock with **Enter** on 23 March. The 10g delivery brings the purse to 130g. Open **Y**. The green line is your course to Red Bluff. The solid gold line is Gladwin’s current passage to Needle Rock. The gold dots show where he plans to sail after selling.

![At Windward there is no matching letter to Red Bluff. The navigator can still take us home.](prize-return/round1-windward.webp)

5. Press **U**, **8**. On 24 April Gladwin sends 36g from Needle Rock. Press **G** at sea to read his account and **Escape** to close it. Press **Y** to see the actual course home. Close the chart with **Escape**. Press **8** again if travel slowed. On 1 May the crew takes 6g in wages.

![The sale is booked at Needle Rock. Gladwin is already heading home.](prize-return/round1-sale.webp)

![The projected return is now the brig’s actual passage.](prize-return/round1-return.webp)

6. On 9 May you reach Red Bluff just ahead of the brig. Press **Y** to check on Gladwin and **Escape** to close. If docked, leave the dock with **Escape**. Keep your sails furled and press **8**. Resume with **Space** only if paused. Five ticks later, on 10 May, Unicorn berths. She covered both legs in 539 ticks, just over 67 days, as the wind changed.

![The sloop gets there first.](prize-return/round1-first.webp)

![The brig is back with all four hands.](prize-return/round1-home.webp)

7. Press **Y**, **W** to sail together. Alternatively use **C** to take command of the brig. With only four hands her speed is worth checking before you move off.

![Unicorn can follow us again.](prize-return/round1-together.webp)

## Five runs to 3 June

I replayed the same 90 days from tick 16 to 736. Every crew sold the rum at Red Bluff and sent the indigo to Needle Rock. All finished with 12 hands, one ration, no arrears and both hulls at the same quay. I left sails furled after each reunion for the common end date. Each ship’s berth and our available days differ. The table does not price another job we might accept with that time.

| Gladwin’s order | Our stops after Red Bluff | Both at the quay | Reunion tick | Cash on 3 June |
| --- | --- | --- | ---: | ---: |
| Return | Stay home | 10 May | 555 | 150g |
| Return | Windward, Red Bluff | 10 May | 555 | 160g |
| Return | Windward, Heron Bay, Red Bluff | 16 May | 606 | 167g |
| Wait | Windward, Needle Rock | 19 May | 624 | 169g |
| Wait | Windward, Heron Bay, Needle Rock | 22 May | 654 | 175g |

**Stay home.** After step 3, leave the merchant and dock with **Escape** twice. Resume and press **8**. Check the sale and speed up again. The Windward delivery fits inside the same wait and earns 10g.

![Without the Windward job we finish with 150g.](prize-return/round1-end-stay.webp)

![We can earn 10g at Windward and still beat the brig home.](prize-return/round1-end-straight.webp)

**Try the detour.** At Windward, after docking in step 4, press **J** before opening the fleet chart. Use **Escape**, **M**, **N**, **8** to deliver to Heron Bay. Dock with **Enter**, **Y** on 21 April. Press **U**, **8** to sail home, speed up after the sale and dock again on 16 May. Gladwin has been waiting since 10 May.

![At Heron Bay we can see both passages before Gladwin sells.](prize-return/round1-heron.webp)

![An extra delivery and news raise the return route to 167g.](prize-return/round1-end-detour.webp)

**Meet at the buyer.** Replace **Q** with **J** in step 2. Use **E** on the fleet chart at Windward or after the Heron Bay detour. Follow the [previous rendezvous](fleet-rendezvous.md) to collect the final fee. The direct run trades 69 ticks for 9g. The longer run trades 48 ticks for 8g. Neither comparison proves a steady income.

![The direct Needle Rock run ends with 169g.](prize-return/round1-end-buyer.webp)

![Three letters and a meeting at Needle Rock bring 175g.](prize-return/round1-end-heron.webp)

## Verification and remaining limits

Run `timeout 150 go test -count=1 ./internal/game -run '^Test(PrizeSale.*|MeetPrizeWithLetter|ShipsButtonsHoldStill)$'`. The pointer replay restores the voyage once on the way out and once after payment. It checks the buyer’s receipt, an actual route home, the final balance and **W**. Old orders omit the optional `Sale.ReturnTo` field and still wait at the buyer. Only the outward sale carries this instruction. The homeward leg uses the existing port order.

In local keyboard replays I ran the five comparisons above, both return routes at fast travel and all seven earlier payday routes. I also staged a closed buyer, a closed home port, a full purse, a repair bill, a changed chart mark, cancelled orders and the other load. If the buyer turns her away she keeps the cargo and seeks an open berth. If the sale fails at the quay she waits there with the load. A closed home port or repair bill at settlement leaves her at the buyer after payment. Once she sails home normal diversion rules apply. The captures come from the desktop game and the recorded voyages. On macOS, `make` and `make test` passed. The separate web reload suite and an owner playtest remain open.

**Next recommendation.** Measure a second job in the time saved at Red Bluff. Coordinate any separate ration accounts with Crew and Hold and any danger to a lone prize with Blockade. Test the return on a real capture before adding standing trade orders.
