# The shipwright’s bargain

A captain can buy a brig, take one at sea, and decide whether to keep the sloop working. Each round follows the same voyage. The pictures are game captures, with the original 209g purse at Tern Haven and Anne March’s brig alongside in the challenge.

| Council | Round 1 | Round 2 | Round 3 |
| --- | --- | --- | --- |
| Astra | 8/10 | 9/10 | 9/10 |
| Opus | 7/10 | 8/10 | 9/10 |

**Both reviewers approved round 3 at 9/10 on `0b81319`.** The [playtest instructions](brig-progression.md) include controls, checkpoints and the twelve-chart results.

## Round 1 · What the captain saw

The first review covered revision `bbbec20`. Both reviewers liked selecting the ships at the quay and sailing directly with the letter. They found decisions that depended on information the captain had to piece together.

### 1 · Keeping the sloop

Both offers looked affordable. The captain had to work out the cost of the second watch and visit the fleet screen to discover that the sloop could fetch 52g.

![Original offer at Tern Haven](brig-council/round-1-offer.webp)

### 2 · Paying the shipwright

The quote left 41g in the purse. Only 29g was available to spend after protecting the next payday. Pay occupied the same spot as the next sailing order.

![Original confirmation for both ships](brig-council/round-1-confirm.png)

### 3 · Raising the flag

The escort’s pennant and the crew split showed what the purchase changed. The council wanted to keep this moment.

![Original receipt and escort at the quay](brig-council/round-1-pair.webp)

### 4 · Keeping the mail safe

The postmaster offered 18g. A lost watch could silently reduce that offer, even after the watch returned to duty.

![Original postmaster offer](brig-council/round-1-letter.webp)

### 5 · Challenging Anne March

A sloop faced a twelve-gun brig. The captain could see the numbers aboard but had no way to judge the brig’s damage. The 23g quote applied to half the cloth.

![Original hail and cargo valuation](brig-council/round-1-demand.png)

**Astra** prioritised showing what hiring aboard a captured brig earns, clarifying the cargo share, and pricing the alternative of selling the sloop. **Opus** prioritised the silent loss of guard fees, extra wages, the ambiguous recruiting total, the hidden damage and the risk of a double click. Opus also wanted different yards to sell differently named brigs.

## Round 2 · Playing the revised voyage

### 1 · What is the sloop worth?

The shipwright at Tern Haven now has Good Intent for sale. The captain sees the alternative of selling the sloop for 52g. Signing on twelve hands for both ships costs 32g more today and 4g more each payday than buying the brig alone.

![Comparing the sale with the second watch](brig-offer.webp)

### 2 · What is left for trade?

The captain can now see the 120g hull, the 48g hiring charge, the 12g wage reserve and the 29g left for trade. The escort adds 6g to this letter. Pay sits under the shipwright, clear of the sailing order.

![Paying the shipwright and protecting wages](brig-council/round-2-confirm.webp)

### 3 · Where did the hands go?

Sixteen hands crew Good Intent and eight follow aboard Unicorn. Her pennant rises. A second click where Pay was cannot accidentally sign the letter.

![The new flagship and escort ready for Cape Finch](brig-council/round-2-pair.webp)

### 4 · What if I captured my brig?

At Red Bluff the repaired brig has only eight ready hands. See how the Needle Rock letter changes from 1g to 7g with a full watch and to 13g with both. Eight hires cost 32g. After payday there is nothing spare.

![Comparing watch earnings aboard a repaired capture](brig-council/round-2-watch.webp)

### 5 · What if I send the escort away?

After signing, open **Your ships**. Sending Unicorn to port now risks 6g. Her crew will still eat and draw wages. A replacement escort can cover the watch if she is already sailing with you.

![Warning alongside the orders for Unicorn](brig-council/round-2-guard.webp)

### 6 · Who explains a short payment?

We left Unicorn at Tern Haven. The watch reported the loss at sea and entered it in the log. At Cape Finch the postmaster paid 12g. The receipt explains the missing 6g. The automated test also reloaded the voyage after the loss and verified that bringing the ship back did not restore her fee.

![The Cape Finch receipt after the escort stayed behind](brig-council/round-2-shortfall.webp)

### 7 · Can a sloop take that brig?

Anne March has more guns, but her hull is at 65%, sails at 55% and guns at 50%. The 23g quote now names the cargo share it prices.

![Comparing both ships before making a demand](brig-demand.png)

### 8 · Can we still walk away?

Anne has refused. The half-cargo quote disappears. Her six cloth are still aboard, and the crew warns that even if we sail away she can report the threat.

![The captain refuses to surrender her ship](brig-council/round-2-response.webp)

**Astra · 9/10.** The purchase now makes financial sense on screen. Changing flagships still risks both fees without advance warning. The shipwright could offer to buy the old sloop directly.

**Opus · 8/10.** Crew transfers can put the guard pay at risk. Keep a warning visible while the captain can still undo the transfer. Say who fights before the player buys the escort. Show what feeding two crews costs and keep the sale within reach.

## Round 3 · Orders you can still reverse

### 1 · What will the escort actually do?

The shipwright explains that the sloop will guard the mail and stand off in a fight. Stores that feed one crew for 90 days will last both crews 60 days. Payday comes every two months.

![The paired quote with duties, food and wages](brig-council/round-3-confirm.webp)

### 2 · Leave both ships ready for sea

After buying both ships, the crew splits between Good Intent and Unicorn. Sail directly with **J**, or use **Esc**, **J**, **Y** to sign the same letter and inspect the fleet before sailing.

![The crew splits between the ships at the quay](brig-pair.webp)

### 3 · Compare the two orders

The command preview above the ships warns that putting the sloop in charge risks the entire 12g guard fee. The line beside the fleet orders warns that sending the escort away costs 6g.

![Comparing a change of command and dispatch](brig-council/round-3-guard.webp)

### 4 · Move one sailor

Press **Right**. The sailor crosses to Unicorn, leaving Good Intent with fifteen hands. The warning names the ship, the missing hand and the 12g at stake. Press **Left** before sailing to restore the watch. The test verifies both fees survive the correction.

![The longboat has set out and the crew calls out the shortage](brig-council/round-3-hand.webp)

### 5 · Hoist your flag aboard the sloop

Press **C**. Unicorn now leads. The warning explains why the postmaster requires a twelve-gun flagship. Press **C** again to restore command before sailing. Once time advances, the shortfall is permanent for this letter.

![The sloop leads and the postmaster’s condition is visible](brig-council/round-3-flag.webp)

### 6 · Take the money instead

Restart the earned voyage, then press **Enter**, **V**, **F**, **Enter**. Leave Unicorn in port or choose **Sell Unicorn for 52g** beneath her hull.

![The shipwright offers to buy Unicorn](brig-council/round-3-bought.webp)

### 7 · Keep the last word

The first **X** opens the existing sale confirmation. The crew and purse have not changed. Confirm with **X** to collect the gold or press **Esc** to keep her.

![The shipwright waits for the captain’s final answer](brig-council/round-3-sale.webp)

**Astra · 9/10.** The escort’s duties and costs are clear, and the crew warning comes in time to undo the move. Astra flagged the command preview after an earlier transfer and the missing gun condition at signing.

**Opus · 9/10.** The direct sale, watch warnings, food comparison and noncombat role resolved the main concerns. Opus also wanted reminders about restoring command and confirming a sale while the guard fee is at stake. The fleet screen remains busy and still handles sale confirmation.

The council assessed game captures and code. Scripted voyages check the arithmetic and controls. Human pacing and live combat feel remain open.

## After the vote · Final checks

These five captures show the follow-up to the round 3 notes. The scores above apply to the version the reviewers saw.

### What keeps the guard fee safe?

The shipwright and the postmaster both explain that each watch must stay full and gun condition must stay above 40%.

![The shipwright includes the gun requirement in the quote](brig-confirm.png)

![The postmaster repeats the guard terms before signing](brig-letter.webp)

### Can the captain recover a watch before sailing?

The command preview compares the proposed order with the signed fee even after a crew transfer. Here, changing to Unicorn would still risk the whole 12g.

![The flagship preview keeps the original guard fee visible after a transfer](brig-council/final-hand.webp)

With the sloop in front, the brig’s preview explains how to protect the fee. Take command again before sailing.

![Switching back to Good Intent can save the guard fee](brig-council/final-flag.webp)

### Can the captain back out of a sale?

The confirmation keeps both keys in view. When a signed escort is up for sale, the same prompt also explains what sailing without a replacement would cost.

![The sale confirmation for the moored sloop](brig-council/final-sale.webp)
