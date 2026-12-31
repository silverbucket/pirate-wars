# Sail while the rum is aboard

**31 December 2026 · Round 1 ready for review.** Run `make play-tern-trade` with the [Tern Haven trial](tern-trade.sav). This continues [Crowther’s trading offer](tern-trade.md) with the same ships, cargo, wind and postmaster.

Press **Enter**, **Y**, **J**, **I** to dock, meet Crowther and buy 15 barrels of rum for the brig. Press **E** to sail for Cape Finch with the 13g letter. Press **J** instead to hear what else Crowther can find. Asking costs nothing.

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

The new regression test clicks through two purchases and departure, checking the cargo, letter, purse and Tern’s orders. Separate replays checked an already signed letter, a missing navigator, insufficient provisions for the next draw, a changed destination, switching ships, cancelling and an extra load that would not fit. The shortcut uses the existing departure checks. The receipt is temporary. After leaving the view, the quay and watch screen still work.

The focused fleet, trade and mail tests, `make` and `make test` passed. The three crossings use the existing trial and require no save conversion.

**What to watch for.** After the rum purchase, try to predict what **E** and **J** will do and whether Tern will come along. After the timber purchase, check whether the next offer looks like a new load. At Cape Finch, compare the guard payment and remaining food with what Falk led you to expect.
