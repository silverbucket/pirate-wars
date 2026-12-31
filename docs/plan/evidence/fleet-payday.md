# Two cargoes and a letter

**31 December 2026 · Trial in progress.** At Red Bluff, Gladwin has eight barrels of rum and two bales of indigo aboard Unicorn. Ripley can steer the sloop to Windward with a letter. Is the bigger offer at Needle Rock worth more to us than selling at home?

**Before the first vote.** Start from the same morning and settle both cargoes within 90 days. Count the money actually received after commission and wages, each ship’s final berth, food and unpaid bills. Compare selling both here, sending each cargo separately while the sloop takes the same letter and sailing to Needle Rock ourselves. Keep the yard’s one-time payment separate from trading income.

**Stop rule.** Stop if a price comes from anywhere except the local market or carried news, the officer sells the wrong goods, a payment repeats, or the captain cannot see the choice before the brig sails. Do not add repeat orders if keeping the brig wins every time on these terms.

## Council review

| Reviewer | Round 1 |
| --- | --- |
| Astra | Pending |
| Opus | Pending |

## Before · Only the bigger bid

The old order always picked the highest reported total. At Needle Rock, 45g for the rum beat 40g for the indigo. Gladwin offered only rum. To send the indigo we had to remove all eight barrels first. Nothing on this screen told us the other price.

![The original offer in the new trial at 67d657b1 only priced the rum.](fleet-payday/before-offer.webp)

![After accepting, taking everything back would cancel the sale.](fleet-payday/before-sent.webp)

## Round 1 · What would you send?

Run `make play-fleet-payday`. Each launch uses a temporary copy of [3 March at Red Bluff](fleet-payday.sav). Leave the game paused while you give the orders.

1. Press **Y**, then **J**. Gladwin offers to sell the indigo. The last buyer paid enough to leave us 36g after Gladwin’s 4g share. Our merchant offers 26g now. The extra 10g is an estimate based on news from four days ago.

![Gladwin puts the smaller overseas offer first because it beats selling here by more.](fleet-payday/round1-offer.webp)

2. Press **V** or click **Other**. The rum would bring back 41g. We could take 43g here. Press **V** again to return to indigo. You can still press **Escape** without sending either load.

![Gladwin would have to beat the old offer to justify sending rum.](fleet-payday/round1-compare.webp)

3. With indigo showing, press **J** or click **Sell load**. Unicorn raises sail. Press **L** or click **Bring back 8 barrels of rum** while you’re still alongside. That leaves both bales on Unicorn. The shortcut appears only for a single other lawful lot that fits in full. Use **Crew & cargo** for a different split.

![Unicorn has orders to sell indigo. We can still take the rum.](fleet-payday/round1-sent.webp)

![The sloop now holds eight barrels and Unicorn has two bales.](fleet-payday/round1-back.webp)

4. Press **Enter** to close Ships, **Enter** to dock, then **M**, **A**, **V** to sell all the rum. The purse rises from 77g to 120g.

![The merchant pays 43g at Red Bluff.](fleet-payday/round1-home.webp)

5. Press **Escape**, then **O** for the other letter. Check that the postmaster names **Windward**. Press **J** to accept. **Escape**, **M**, **N** puts Ripley at the helm. Press **Space** to resume, then **8** to speed up.

![With the sloop empty, we can earn the full 10g including the first visit bonus.](fleet-payday/round1-letter.webp)

6. When you reach Windward, press **Enter** to collect 10g. Press **Escape** to go back to sea. Leave the sails furled. **Y** shows where Unicorn is going. Close with **Enter**, then press **8** to wait offshore. The game slows when Gladwin sends 36g on 24 April. Stay at sea until 1 May and press **G** to check the 6g payroll. The replay continues to 3 June.

![After the mail run we have 130g. Unicorn is still at sea.](fleet-payday/round1-mail.webp)

![Gladwin’s 36g reaches the purse before payday. The log shows the full season.](fleet-payday/round1-indigo.webp)

**Feedback that would change the next build.** Tell us which load you chose before reading the results, what you expected to keep, whether you found the way to bring the other cargo back and what you wanted Gladwin to do after the sale. If the handoff was confusing, a screenshot of the moment you hesitated will help.

## Five runs to 3 June

Each run starts with 77g, pays 6g on 1 May and finishes with twelve hands, one ration, no arrears and empty holds. The last column includes the 77g. The two sale columns show the money that reached us, after any commission. The sloop stays off the letter’s destination after the first job. No one spends the remaining days on extra runs.

| Decision | At Red Bluff | At Needle Rock | Letter | Hull sold | Cash after 90 days |
| --- | ---: | ---: | ---: | ---: | ---: |
| Sell both here | 69g | — | Windward 10g | — | 150g |
| Send rum | 26g | 44g | Windward 10g | — | 151g |
| Send indigo | 43g | 36g | Windward 10g | — | 160g |
| Carry indigo ourselves | 43g | 40g | Needle Rock 6g | — | 160g |
| Sell Unicorn and carry indigo | 43g | 40g | Needle Rock 6g | 78g | 238g |

**The two 160g finishes leave different opportunities.** Our empty sloop delivers the Windward letter after 161 ticks. Carrying indigo to Needle Rock takes 248 ticks and cuts the short letter from 8g to 6g. The extra mail pay covers Gladwin’s 4g share exactly. With two ships working we are free to take another job nearly eleven days sooner, but the indigo money arrives later, after 410 ticks. Gladwin waits at Needle Rock after either sale. If we do the trading ourselves or sell both loads at home, Unicorn stays at Red Bluff unless sold.

![The local merchant buys both lots. We keep Unicorn at Red Bluff.](fleet-payday/round1-local.webp)

![The buyer raised his rum offer from 45g to 48g. Gladwin sends back 44g.](fleet-payday/round1-rum.webp)

![Selling the indigo personally earns 40g. The letter brings only 6g.](fleet-payday/round1-solo.webp)

![Selling the empty brig brings in another 78g once.](fleet-payday/round1-sell.webp)

**Where the trial came from.** We started with [the earlier season](fleet-season.md). Its older reports covered only rum, ammunition and cloth. We staged Red Bluff’s opening board with the same full reports a new career gets, before trading. No distant price was fixed. From 50g we spent 17g to hire and train Ripley Yorben, sold twelve captured bales of cloth for 78g, bought two bales of indigo for 26g and paid 8g for repairs. Gladwin left the navigator’s post to command Unicorn. Ripley took the helm. The log’s departure purse predates those transactions.

**Limits and next test.** This is one opening, with a trained relief officer and enough food already aboard. It does not price a new hire on each trip, the time to collect Gladwin or attacks on a lone brig. The comparison supports trying one return voyage and a second paid job for the sloop before offering standing orders. The captain should see where the ships will meet and what the return costs before agreeing.

## Replay evidence

On macOS, `make`, `make test`, the five opt-in crossings and a separate fast-travel replay through payday passed. I checked the orders with keyboard and pointer input in the game harness and inspected the rendered desktop sequence. The separate web reload suite and an owner playtest remain open. The preview is temporary. Existing voyages save only the confirmed cargo and quantity, as before.

From the repository root, reproduce the runs and render their checkpoints with the following commands.

```sh
export FLEET_PAYDAY_FRAMES="$PWD/dist/fleet-payday/replay"
mkdir -p "$FLEET_PAYDAY_FRAMES"
timeout 180 go test -count=1 -v ./internal/game -run '^Test(FleetPayday|PrizeSale.*|ShipsButtons.*)$'
CAPTURE_DIR="$PWD/dist/fleet-payday/shots" CAPTURE_ONLY=fleet-payday timeout 240 go test -tags capture -count=1 -v ./internal/game
```
