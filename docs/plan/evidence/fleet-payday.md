# Two cargoes and a letter

**31 December 2026 · Both reviewers approved in round 4.** At Red Bluff, Gladwin has eight barrels of rum and two bales of indigo aboard Unicorn. Ripley can steer the sloop to Windward with a letter. Is the bigger offer at Needle Rock worth more to us than selling at home?

**Play it.** Run `make play-fleet-payday`. Leave time paused and press **Y**, **J**, then **V** to compare the offers. Which load would you send? [Sail both routes](#round-2--two-ships-two-destinations) or [see the original offer](#before--only-the-bigger-bid).

**What would help us improve it.** Tell us what you expected Gladwin to send home after his share, where you expected him to wait, and whether you found the order to take the other cargo before he sailed. After delivering the letter, what did you want to do with your free sloop? A screenshot of the first order that surprised you would help.

**Trial design.** Start from the same morning and settle both cargoes within 90 days. Count the money actually received after commission and wages, each ship’s final berth, food and unpaid bills. Compare selling both here, sending each cargo separately while the sloop takes the same letter and sailing to Needle Rock ourselves. Keep the yard’s one-time payment separate from trading income.

**Stop rule.** Stop if a price comes from anywhere except the local market or carried news, the officer sells the wrong goods, a payment repeats, or the captain cannot see the choice before the brig sails. Do not add repeat orders if keeping the brig wins every time on these terms.

## Council review

| Reviewer | Round 1 | Round 2 | Round 3 | Round 4 |
| --- | ---: | ---: | ---: | ---: |
| Astra | 9.1/10 | 9/10 | 9.5/10 | 9/10 |
| Opus | 8/10 | 8.7/10 | 8.8/10 | 9.3/10 |

Both reviewers chose indigo and independently replayed the first five runs at `5073b6af`. Astra found a forecast for the wrong port. Opus found a better solo route and pointed out that Gladwin never said we could keep the rum until we agreed to send him. Both recommended retaining the mixed-load test and opt-in replay.

Both reviewers replayed all seven runs at `f171b423`. They found the same broken promise when Unicorn followed another prize. Opus also spotted a diversion that quietly cancelled the sale. Astra caught a patrol warning that suggested Gladwin would try again later.

At `a20d6d02` both reviewers verified the convoy fix. Astra spotted a guard-pay warning that could hide the cost of a diversion. Opus ran the whole world through the staged patrol and found the patrol’s orders expired before Gladwin arrived. Both independently reproduced the seven balances.

Both reviewers replayed all seven runs at `ad771cb7` and chose to send the indigo. Astra found a letter whose pay could change on reload. Opus verified that the ordinary sale pays once across reloads and spotted an impossible patrol order in the capture setup. The following checks cover the fixes made after their votes.

## Final checks · Sign before or after selling?

Try **Y**, **J**, **J**, **Enter** to send the indigo. Dock with **Enter**, then press **O**, **J**, **Escape** to accept the Windward letter before taking the rum back. Press **Y**. Gladwin warns that taking eight barrels now will cut the letter’s pay from 10g to 3g. The postmaster counts the heaviest load carried since signing. The first visit still earns 2g on top of the minimum 1g fee.

![Gladwin tells us how much the letter will pay before we take the rum.](fleet-payday/final-post.webp)

Press **L**, **Enter**. Sell the rum with **Enter**, **M**, **A**, **V**. Press **Escape**, **Escape**, **M**, **N**, **Space**, **8** and dock at Windward with **Enter**. I collected 3g and had 123g in the purse. I repeated the delivery with a save and reload between taking and selling the rum. The result was identical. Before the fix the uninterrupted run paid 10g. I also checked the peak after taking everything with **G** and after moving just the two bales through **M**.

When asking Gladwin about a new buyer, both the threatened guard fee and the sale we would cancel stay visible.

![Choosing a new order for Windward cancels the previous sale at Needle Rock.](fleet-payday/final-replace.webp)

**Patrol correction.** Needle Rock demands rum. A patrol there would stop rum, so the indigo patrol in earlier screenshots was artificial. The current capture stages a rum patrol in the opening month to check the warning. Patrols cannot start that early in a career. This setup is for rendering only and cannot be reloaded. The playable trial and all seven comparison runs use the ordinary world.

![Gladwin explains the risk of sending rum while the patrol is on station.](fleet-payday/final-rum-bid.webp)

In the staged replay I chose rum with **V** and sent it with **J**. The patrol expired after 224 ticks. At tick 410 Gladwin sold the rum for 48g, kept 4g and sent back 44g. We had 121g and both bales aboard the sloop.

![The 24 April receipt shows the actual payment and the remaining cargo.](fleet-payday/final-landing.webp)

## Round 4 · Will the patrol still be there?

The original round 4 replay at `ad771cb7` used a synthetic indigo patrol. It starts with the same two loads and 77g. See [the corrected replay](#final-checks--sign-before-or-after-selling) for the rum patrol.

**Correction to round 3.** I advanced only the prize ship when checking what happens at a blockaded quay. That held the calendar and patrol still. I wrongly treated this as evidence for recommending rum on a voyage lasting more than a month. With the full calendar running, the patrol’s orders expire well before the brig arrives.

![Gladwin leads with indigo again and warns what happens if the patrol is there on arrival.](fleet-payday/round4-patrol.webp)

Gladwin compares both bids after his share, leaving the choice of risk to us. In this replay I pressed **Y**, **J**, **J**, **L**, **Enter**, **Space**, **8** and waited off Red Bluff without selling the rum. March’s patrol order expired after 224 ticks. Unicorn arrived after 410 ticks on 24 April. The merchant paid 40g. Gladwin kept 4g and sent us 36g, bringing the purse to 113g. The rum was still aboard the sloop. This is a check of the crossing alone, outside the seven 90-day runs.

![The receipt and the eight units on the sloop account for the two loads.](fleet-payday/round4-landing.webp)

**Orders that cancel a sale.** Try **Y**, **J**, **J** without taking anything back. Press **P** to keep Unicorn at Red Bluff or **W** to have her follow you. Both cancel the sale and keep all ten units aboard her.

![Unicorn stays in Red Bluff with the rum and indigo.](fleet-payday/round4-stay.webp)

![The new receipt confirms that Unicorn will follow with both loads.](fleet-payday/round4-follow.webp)

The warning for **T** now sits on Gladwin’s order. In the staged guard-pay check below, the crew can warn about losing 6g on the letter at the same time.

![The guard warning and the consequences of changing the brig’s destination are both visible.](fleet-payday/round4-guard.webp)

![The new order names Windward and confirms the cargo stays on Unicorn.](fleet-payday/round4-redirect.webp)

![The third ship in line now tells us which load we must take before dispatch.](fleet-payday/round4-convoy.webp)

## Round 3 · The last chance to move cargo

**Try a change of orders.** Start `make play-fleet-payday`. Press **Y**, **J**, **J**, **L** to send the indigo and keep the rum. Press **Enter**, **Enter**, **M**, **A**, **V** to sell the rum. Press **Escape**, **O**, **J** for Windward’s letter, then **Escape**, **M**, **N**, **Y**. Keep time paused. Unicorn is still close enough to hear us.

![Sending Unicorn to Windward with T will cancel her sale at Needle Rock.](fleet-payday/round3-course.webp)

Close with **Enter** to keep Gladwin’s orders and follow [the Windward run](#round-2--two-ships-two-destinations). Or press **T** and read the new receipt. He will carry the indigo to Windward and wait there without selling it.

![After diverting Unicorn, we see where she is taking the indigo.](fleet-payday/round3-redirect.webp)

**What changes with a third ship.** In a separate replay I added a sloop between the flagship and Unicorn and sailed the line to Windward, then repeated from the start to Needle Rock. At each port I marked Red Bluff and asked Gladwin for a price. He was two tiles away. We could pass cargo along the line only while he was still following us.

![The earlier build promised we could bring the indigo back after sending him.](fleet-payday/issue-convoy.webp)

![Now the crew warns us to move cargo before Unicorn leaves the line.](fleet-payday/round3-convoy.webp)

I tried both orders at both ports. Pressing **J** to send immediately left all ten units on Unicorn and **L** moved nothing. In a fresh replay, **M**, **↓** three times, **←** twice and **Enter** brought the two bales back. **J**, **J** then sent just the rum. The regular trial still offers **L** while the ships are within rowing distance.

![Sending without transferring leaves both loads on Unicorn, beyond rowing range.](fleet-payday/round3-convoy-sent.webp)

**Earlier recommendation, replaced in round 4.** A patrol at Needle Rock put the rum first in this build even though the older bid left us 2g worse off. This ignored the time it takes to sail there.

![The patrol is holding up the indigo. We can still compare it with V.](fleet-payday/round3-patrol.webp)

![Gladwin will keep both bales if the patrol is still there on arrival.](fleet-payday/round3-blocked.webp)

In a separate check with the calendar frozen, only Unicorn advanced. This isolated the rule for a patrol still on station at the instant of sale. The purse stayed at 77g, both bales remained aboard and the order cleared. Moving the patrol away afterward did not trigger a second attempt. See [round 4](#round-4--will-the-patrol-still-be-there) for the actual voyage.

## Round 2 · Two ships, two destinations

**Try it now.** Run `make play-fleet-payday`. Press **Y**, **J**. Read Gladwin’s proposal before committing. He will sell the indigo and wait at Needle Rock. We can still take the rum back. The shortcut depends on a whole load fitting and the ships being close enough to row across.

![The offer names the meeting place and tells us we can still take the rum home.](fleet-payday/round2-offer.webp)

Choose **Rum** or press **V**. Check the 2g disadvantage. Choose **Indigo** or press **V** again. Nothing has moved yet.

![The comparison button names the next load.](fleet-payday/round2-compare.webp)

![In a staged blockade, Gladwin warns us and still offers to compare the rum.](fleet-payday/round2-patrol.webp)

Press **J**, then **L**. Gladwin keeps the indigo and sends the rum back to the sloop. **Enter**, **Enter**, **M**, **A**, **V** sells all eight barrels in Red Bluff. **Escape**, **O** brings up the other letter.

![Gladwin now gives the keyboard order for the transfer.](fleet-payday/round2-sent.webp)

![The Windward offer includes the first visit bonus in the 10g.](fleet-payday/round2-letter.webp)

Press **J**, **Escape**, **M**, **N**, then **Y** before resuming time. In the first build, marking Windward put a hypothetical 37-day passage on Unicorn despite her orders for Needle Rock. Now each ship names its own destination. Only a new sale proposal previews a diversion.

![Round one showed two different times for Unicorn.](fleet-payday/round1-course.webp)

![Ripley plots 21 days to Windward. Gladwin expects 65 days to Needle Rock in the current wind.](fleet-payday/round2-course.webp)

Press **Enter**, **Space**, **8**. Dock at Windward with **Enter**, leave with **Escape** and wait offshore with **8**. Press **G** after 1 May for the receipts. The [first walkthrough](#round-1--what-would-you-send) shows every step through payday.

**Try Opus’s longer solo route.** Restart. Press **Y**, **G**, **Enter** to take both loads and leave Unicorn at Red Bluff. To sell her instead, use **Y**, **G**, **X**, **X**. Dock with **Enter**, then **M**, **A**, **V** to sell the rum. Press **Escape**, **O**, **J** for the Windward letter. With the indigo aboard the letter pays 8g. Press **Escape**, **M**, **N**, **Space**, **8**. At Windward, dock with **Enter**, leave with **Escape**, press **M**, click Needle Rock and press **N**. At Needle Rock press **Enter**, **M**, **↑**, **A**, **V** to sell both bales. Open the log after leaving the market.

![The 1g news payment at Needle Rock makes this 163g after payroll.](fleet-payday/round2-via.webp)

![Selling Unicorn first raises the longer route’s cash to 241g. The sloop is now alone.](fleet-payday/round2-sell-via.webp)

## Before · Only the bigger bid

The old order always picked the highest reported total. At Needle Rock, 45g for the rum beat 40g for the indigo. Gladwin offered only rum. To send the indigo we had to remove all eight barrels first. Nothing on this screen told us the other price.

![The original offer in the new trial at 67d657b1 only priced the rum.](fleet-payday/before-offer.webp)

![After accepting, taking everything back would cancel the sale.](fleet-payday/before-sent.webp)

## Round 1 · What would you send?

Run `make play-fleet-payday`. Each launch uses a temporary copy of [3 March at Red Bluff](fleet-payday.sav). Leave the game paused while you give the orders.

1. Press **Y**, then **J**. Gladwin offers to sell the indigo. The last buyer paid enough to leave us 36g after Gladwin’s 4g share. Our merchant offers 26g now. The extra 10g is an estimate based on news from four days ago.

![Gladwin puts the smaller overseas offer first because it beats selling here by more.](fleet-payday/round1-offer.webp)

2. Press **V** or click **Rum** (called **Other** in this first build). The rum would bring back 41g. We could take 43g here. Press **V** again to return to indigo. You can still press **Escape** without sending either load.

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

## Seven runs to 3 June

Each run starts with 77g, pays 6g on 1 May and finishes with twelve hands, one ration, no arrears and empty holds. The last column includes the 77g. The two sale columns show the money that reached us, after any commission. Each sloop delivers one letter and stops off its last port once the cargo is sold. The replay checks both destinations, cargo, payroll, repairs and ownership.

| Decision | At Red Bluff | At Needle Rock | Letter | Hull sold | Cash after 90 days |
| --- | ---: | ---: | ---: | ---: | ---: |
| Sell both here | 69g | — | Windward 10g | — | 150g |
| Send rum | 26g | 44g | Windward 10g | — | 151g |
| Send indigo | 43g | 36g | Windward 10g | — | 160g |
| Carry indigo ourselves | 43g | 40g | Needle Rock 6g | — | 160g |
| Sell Unicorn and carry indigo | 43g | 40g | Needle Rock 6g | 78g | 238g |
| Carry indigo via Windward | 43g | 40g + 1g news | Windward 8g | — | 163g |
| Sell Unicorn and go via Windward | 43g | 40g + 1g news | Windward 8g | 78g | 241g |

**Selling Unicorn and sailing via Windward leaves the most cash of the seven runs.** The 78g is a one-time sale of the hull. Keep her and the same voyage still beats sending Gladwin by 3g. In the first five runs the direct personal delivery tied Gladwin at 160g. That comparison missed the chance to earn more on the longer route.

**What the 3g buys.** In both Windward runs the letter arrives after 161 ticks. Our empty sloop is then free for other work, while Gladwin lands the indigo after 410 ticks. Carrying the indigo ourselves ties up the sloop until tick 608, when Needle Rock pays 40g and another 1g for news. That gives us 447 ticks, nearly 56 days, to earn more than 3g net on a second job. We finish in different places. Gladwin waits at Needle Rock after a sale and our sloop stays at Windward. On the longer personal route we finish at Needle Rock and the unsold brig stays at Red Bluff.

![The local merchant buys both lots. We keep Unicorn at Red Bluff.](fleet-payday/round1-local.webp)

![The buyer raised his rum offer from 45g to 48g. Gladwin sends back 44g.](fleet-payday/round1-rum.webp)

![Selling the indigo personally earns 40g. The letter brings only 6g.](fleet-payday/round1-solo.webp)

![Selling the empty brig brings in another 78g once.](fleet-payday/round1-sell.webp)

**Where the trial came from.** We started with [the earlier season](fleet-season.md). Its older reports covered only rum, ammunition and cloth. We staged Red Bluff’s opening board with the same full reports a new career gets, before trading. No distant price was fixed. From 50g we spent 17g to hire and train Ripley Yorben, sold twelve captured bales of cloth for 78g, bought two bales of indigo for 26g and paid 8g for repairs. Gladwin left the navigator’s post to command Unicorn. Ripley took the helm. The log’s departure purse predates those transactions.

**Limits and next test.** This is one opening, with a trained relief officer and enough food already aboard. It does not price a new hire on each trip, the time to collect Gladwin or attacks on a lone brig. Try a second paid sloop job and measure what it costs to meet Gladwin before considering standing orders. The captain should see where the ships will meet and what the return costs before agreeing.

## Replay evidence

On macOS, `make`, `make test`, the seven opt-in crossings and a separate fast-travel replay through payday passed. I checked the orders with keyboard and pointer input in the game harness and inspected the rendered desktop sequence. The separate web reload suite and an owner playtest remain open. The preview is temporary. Existing voyages save only the confirmed cargo and quantity, as before.

From the repository root, reproduce the seven runs and render their checkpoints with the following commands. The convoy, guard-pay and diversion images came from separate one-off replays. Earlier rounds show the builds reviewed at the time.

```sh
export FLEET_PAYDAY_FRAMES="$PWD/dist/fleet-payday/replay"
mkdir -p "$FLEET_PAYDAY_FRAMES"
timeout 180 go test -count=1 -v ./internal/game -run '^Test(FleetPayday|PrizeSale.*|ShipsButtons.*)$'
CAPTURE_DIR="$PWD/dist/fleet-payday/shots" CAPTURE_ONLY=fleet-payday timeout 240 go test -tags capture -count=1 -v ./internal/game
```

To rebuild the starting trial in a separate file, run the following after creating the replay directory above. The regenerated voyage matched the original payload byte for byte. Saving it again changed the timestamp, sort order and checksum.

```sh
FLEET_PAYDAY_SAVE="$FLEET_PAYDAY_FRAMES/rebuilt.sav" timeout 120 go test -count=1 ./internal/game -run '^TestFleetPayday$'
```
