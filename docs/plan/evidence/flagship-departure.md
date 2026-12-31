# Sail while the rum is aboard

**31 December 2026 · Astra and Opus approved [round 3](#round-3--one-purchase-even-if-you-tap-twice).** Run `make play-tern-trade` with the [Tern Haven trial](tern-trade.sav). This continues [Crowther’s trading offer](tern-trade.md) with the same ships, cargo, wind and postmaster.

Press **Enter**, **Y**, **J**, **I** to dock, meet Crowther and buy 15 barrels of rum for the brig. Press **E** to sail for Cape Finch with the 13g letter. Press **J** instead to hear what else Crowther can find. Asking costs nothing. You can still press **E** to sail without buying the extra load.

## Council review

| Reviewer | Round 1 | Round 2 | Round 3 |
| --- | ---: | ---: | ---: |
| Astra | 9/10 | 8/10 | 9.5/10 |
| Opus | 8/10 | 9/10 | 9/10 |

At `61092bcd` both reviewers would carry both loads on the brig and leave Tern in port. Both found that asking about another load took away the option to sail. Opus also wanted the food warning to explain when stores would run out and the second receipt to confirm that the rum was still aboard. Both recommended keeping the click test.

At `9f2a7791` both confirmed that you could now leave after hearing the next offer. Astra would give Tern a second load of timber. Opus would keep the 14g in reserve. Astra found that a double-click could buy cargo or set sail unintentionally. Opus found that refused orders and moving a sailor dismissed the departure choice. Both wanted the controls to stay predictable.

At `c2198fae` both reviewers chose to carry the rum and timber on Good Intent and leave Tern in port. Both confirmed that a second tap was safe and that Falk kept the letter available when the watch changed. Opus also tried both dispatch orders on all three offers. Each double-click bought just one load. Both reviewers recommended keeping the regression test.

## Before · b9df90e7

Crowther will take the rum himself, but Good Intent has room. Buying it on the brig saves his commission.

![Crowther offers 15 barrels for 48g.](flagship-departure/before-offer.webp)

Pressing **I** paid 48g and left the shipwright trying to buy Tern. Neither the yard nor the receipt offered to take the post.

![The yard wants to buy Tern just after we bought the rum.](flagship-departure/before-rum.webp)

To leave with the letter you could press **Escape** to return to town, **V** to check the watch and **J** to sail.

![The return to Tern Haven.](flagship-departure/before-port.webp)

![The watch is already manned. The letter pays 13g.](flagship-departure/before-post.webp)

![Falk finally takes the helm.](flagship-departure/before-old.webp)

Buying timber for the brig as well led back to the same choice about selling Tern.

![The old screen with both loads aboard.](flagship-departure/before-both.webp)

## Round 1 · One order to leave

Navigator Falk Johnson has a course for Cape Finch. He expects the crossing to take 19 days in this wind. Of the 13g for the letter, 12g depends on keeping watch. He warns that we’ll need fresh provisions when we dock. Crowther can still get seven bundles of timber for 14g. The brig has room for them.

![Give Falk the letter or hear Crowther’s next offer without leaving the ships.](flagship-departure/r1-rum.webp)

### Leave with the rum

Press **E**. You have 48g left, with 13g due on 1 March. Good Intent carries the rum and the letter. Tern stays at Tern Haven with her five crates of captured ammunition. Constant Anne still escorts the brig.

![The brig sails for Cape Finch with Falk at the helm.](flagship-departure/r1-sail.webp)

Follow the course and resume with **Space** if paused. At Cape Finch press **Enter**. The postmaster paid 13g, the harbourmaster paid 2g for news and the crew used our last provisions.

![The letter earns the full watch fee.](flagship-departure/r1-fast-port.webp)

Press **M**, **A**, **V** to sell all the rum for 90g. The purse holds 140g before buying food.

![The merchant buys all 15 barrels.](flagship-departure/r1-fast-sold.webp)

![The log accounts for payday, the letter, news and the sale.](flagship-departure/r1-fast-log.webp)

### Fill more of the brig

Restart. After **Enter**, **Y**, **J**, **I**, press **J** to hear the timber offer. No timber changes hands yet. You still have 48g.

![The second offer compares both captains carrying the timber.](flagship-departure/r1-timber.webp)

Press **I** again. You have spent 14g more, leaving 34g. The brig now uses 32 of 40 spaces. Only four more bundles of timber would fit, so Crowther offers to look after the next full load.

![Falk is ready. The brig can’t take another seven bundles.](flagship-departure/r1-both.webp)

Press **E**. The letter still pays 13g.

![Both lots leave aboard the brig.](flagship-departure/r1-full.webp)

At Cape Finch press **Enter**, **M**, **A**, **V** for the rum. Press **↓** four times, then **A**, **V** for the timber. The extra 35g sale earned 21g over the rum run.

![The merchant pays 35g for seven bundles.](flagship-departure/r1-both-sold.webp)

![The purse now holds 161g.](flagship-departure/r1-both-log.webp)

### Put Tern to work

Restart. Press **Enter**, **Y**, **J**, **I**, **J**, **Q**. The brig carries the rum. Tern carries the timber and has orders to return after selling.

![Crowther takes the seven bundles and promises to return.](flagship-departure/r1-send.webp)

Press **E**. Falk carries the letter as before. Sending Tern costs the same 14g up front.

![The ships leave with separate cargoes.](flagship-departure/r1-two.webp)

![The brig delivers the letter before Tern arrives.](flagship-departure/r1-send-port.webp)

Sell the rum as above. The purse holds 126g with Tern’s sale still outstanding. See the [longer circuit](tern-trade.md) for her eventual payment. On all three routes, buy food before continuing. At the market use **P**, **1** and four presses of **B** for four provisions.

### Controls and evidence

| Cargo aboard the brig | Earlier keys after the final purchase | New key | Letter | Purse after local sales at Cape Finch |
| --- | --- | --- | ---: | ---: |
| Rum | Escape, V, J | E | 13g | 140g |
| Rum and timber | Escape, V, J | E | 13g | 161g |

Each pair left on tick 2801 and arrived on tick 2942. The same starting save, controls and sailing ticks produced the same payday, cargo and sales on both routes. The speedup is two fewer actions at the quay. Passage time and the economy are unchanged.

The new regression test clicks through two purchases and departure, checking the cargo, letter, purse and Tern’s orders. Separate replays checked an already signed letter, a missing navigator, insufficient provisions for the next draw, a changed destination, switching ships, pressing **Escape** at the receipt and an extra load that would not fit. The shortcut uses the existing departure checks. The receipt is temporary. After leaving the view, the quay and watch screen still work.

The focused fleet, trade and mail tests, `make` and `make test` passed. The three crossings use the existing trial and require no save conversion.

**What to watch for.** After the rum purchase, try to predict what **E** and **J** will do and whether Tern will come along. After the timber purchase, check whether the next offer looks like a new load. At Cape Finch, compare the guard payment and remaining food with what Falk led you to expect.

## Round 2 · Hear the price and walk away

In round one **E** stopped working as soon as Crowther showed you another offer. We reproduced this after buying the rum and again after buying the timber. Now you can hear his terms, decline and sail with everything you already paid for.

### Decline the first timber offer

Press **Enter**, **Y**, **J**, **I**. Falk expects to arrive in March. The crew can draw their March rations, but they’ll run short on 1 April unless you buy food.

![Falk identifies the next shortfall and the part of the fee that depends on the watch.](flagship-departure/r2-rum.webp)

Press **J**. Crowther wants 14g for seven bundles. You have 48g. Look for the sealed letter between the ships above the three ways to buy.

![The letter is still available while considering the timber.](flagship-departure/r2-timber.webp)

Press **E**. You leave with all 48g, the rum and the letter. Tern stays at the quay.

![Falk sails without spending 14g on timber.](flagship-departure/r2-decline.webp)

Deliver and sell as in the first run. The purse again holds 140g.

![Only the 15 barrels appear in the sale log.](flagship-departure/r2-decline-log.webp)

### Decline the second timber offer

Restart. Press **Enter**, **Y**, **J**, **I**, **J**, **I**. The receipt confirms that the seven bundles are stowed beside the rum. You have 34g left.

![The brig has room for only four more bundles.](flagship-departure/r2-both.webp)

Press **J**. There’s a second lot of seven bundles, enough to put Tern to work. If you’d rather keep the 14g, choose the letter.

![Crowther can stay in Tern Haven while Falk takes the mail.](flagship-departure/r2-later.webp)

Press **E**. The brig leaves with 32 spaces occupied, 34g and both loads. Crowther has no sailing orders.

![The second offer left both purchases aboard.](flagship-departure/r2-late.webp)

Sell both loads. The result is still 161g.

![The two sales, letter and payday match the immediate departure.](flagship-departure/r2-late-log.webp)

### Stay in port

Try **Enter**, **Y**, **J**, **I**, **J**, **Escape**. You’re back on the quay with the rum, 48g and no signed letter. Reopening the fleet view starts a fresh conversation. The shortcut belongs to the current purchase.

![The quay after declining to sail or buy more cargo.](flagship-departure/r2-cancel.webp)

### What we verified

We saved all four voyages just outside Cape Finch. With the same cargo, the saved game state matched whether we sailed straight away or listened to the next offer first. Only the save time and sorting time in the header changed. The earlier route through the shipwright also produced the same game state. The click test now asks about a third load and leaves without buying it.

The focused fleet, trade and mail tests, `make` and `make test` passed on the revised controls.

## Round 3 · One purchase even if you tap twice

In round two, double-clicking the rum purchase signed for the letter and set sail. Double-clicking an inquiry bought timber for 14g and sent Tern to wait at Cape Finch. We reproduced both errors and the same unintended purchase on the second timber offer.

Run `make play-tern-trade`. Press **Enter**, **Y**, **J**. Double-click **Buy for 48g and carry it**. You should still be at Tern Haven with 48g, the rum and no signed letter. The second tap lands on the brig’s name and cargo details. The sailing order sits below them.

![The navigator’s order and Crowther’s offer sit beneath the two ships’ names.](flagship-departure/r3-rum.webp)

Double-click **Hear the offer for 7 bundles of timber**. Crowther quotes a price. The second tap lands below the purchase buttons. You still have 48g. Pressing **E** here would sail with the rum alone.

![The quote leaves the purse untouched.](flagship-departure/r3-timber.webp)

Double-click **Buy for 14g and carry it**. You have 34g left. Tern still has her ammunition and no sailing orders.

![The receipt confirms the timber beside the rum.](flagship-departure/r3-both.webp)

Double-click **Ask about another load of timber**. The extra seven bundles are still ashore. Crowther says you can leave without him. Click the letter to sail with both purchases and all 34g.

![Hearing the second offer also leaves the purse untouched.](flagship-departure/r3-later.webp)

The regression test repeats all four clicks at their centres. A separate check compared the full rectangle of each action against every enabled button on the following screen. None overlapped. No timing delay applies to mouse, touch or keyboard orders.

### Does the watch still qualify?

Restart. Press **Enter**, **Y**, **J**, **I**, then **R**. Tern needs no repairs. The refusal tells you why and you can still take the letter. **V** and **T** also left the shortcut available when those orders were refused.

![A declined repair leaves the sailing order available.](flagship-departure/r3-refused.webp)

Press **→** to move one sailor to Tern. Good Intent has 15 hands and needs 16 on watch. Falk now expects 20 days. The postmaster will pay just 1g because the crew can’t earn guard pay.

![A sailor crosses to Tern and the brig loses the 12g guard fee.](flagship-departure/r3-watch.webp)

Press **←** to bring the hand back. Falk now expects 19 days and the letter pays 13g again. In separate runs we pressed **E** with each crew and checked that the signed fee matched the button.

![A full watch restores the 13g letter.](flagship-departure/r3-restored.webp)

On the keyboard, press **J** just once to hear the next offer. A second **J** accepts it and sends the other ship. The protection against a second tap applies to the pointer.

The lower crew and command buttons move down 19 pixels to fit the receipt. **Make flagship** also draws the eye in orange. Switching ships, pressing **P** when Tern is already in port or opening the crew board with **B** ends the purchase conversation. Even cancelling the board leaves the shortcut closed. From the fleet view, press **Escape**, **V**, **J** to take the letter through the quay.

The focused fleet, trade and mail tests, `make` and `make test` passed again after the layout and watch changes.
