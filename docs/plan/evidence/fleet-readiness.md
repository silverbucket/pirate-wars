# Which ship is short of hands?

**1 January 2027 · Opus approved [round 2](#round-2).** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**, **I** to dock at Tern Haven and buy 15 barrels of rum on Good Intent. Press **B**, **Enter** to spread the crew across three ships. The letter to Cape Finch drops from 13g to 1g. Your navigator now names the ships that need hands and offers to fill their watches. Press **3** to agree, then **E** to sail.

Falk Johnson is the navigator in this save. Whoever holds the post in your career says the same words.

## Council review

Opus scored both rounds. The owner later asked Grok to review the departures without cargo.

| Reviewer | Round 1 | Round 2 |
| --- | ---: | ---: |
| Opus | 8/10 | 9/10 |

In round 1 Opus found that promoting a sailor after filling the watches left the old “full watches” message on screen. It also found that a second ship tied up at the quay would not lend her whole crew. Both are fixed in [round 2](#round-2), which Opus approved at `0ebf4fd9`. Its one remaining note is that Constant Anne is out of view when two of the hands go to her, so only the words say where they went.

The council scored the version for a loaded flagship. The [departures without cargo](#before-you-buy-any-cargo) were added later and have not had a council round. Grok 4.7 reviewed them at `688a9a72` and found [three problems](#after-groks-review), all now fixed.

## Before · a580b995

Falk said “we’re short 3 hands”. He didn’t mention that Constant Anne was short too, or that Tern had five hands to lend.

![The letter pays 1g and only the flagship’s shortage is mentioned.](fleet-readiness/before-short.webp)

After bringing three hands back, the brig had a full watch and the letter paid 7g. Nothing on this screen explained the missing 6g.

![The letter pays 7g with no reason given.](fleet-readiness/before-escort.webp)

## Round 1

### Fill both watches

Falk names both ships, how many hands each needs, where to find them and what the letter would pay. The full crew would also reach Cape Finch three days sooner. His food warning moves below the ships.

![Good Intent needs three hands and Constant Anne needs two. One order fills both watches for 13g.](fleet-readiness/r1-short.webp)

Press **3**. Five hands leave Tern in boats. Two of them go on to Constant Anne, who is out of view. You stay at the quay until you choose to sail.

![The boats cross while the letter already offers 13g.](fleet-readiness/r1-boats.webp)

![Both watches are full. Tern has one hand left.](fleet-readiness/r1-filled.webp)

**E** signs for the 13g on the order and sets course.

![The fleet leaves for Cape Finch with the 13g letter.](fleet-readiness/r1-signed.webp)

### Only the escort is short

Restart, repeat the split and press **←** three times. Falk now explains the 7g fee.

![Constant Anne needs two more hands. Filling her watch raises the fee from 7g to 13g.](fleet-readiness/r1-escort.webp)

![Constant Anne has a full watch.](fleet-readiness/r1-escort-filled.webp)

### After giving Tern a full crew

From the rum purchase, press **2** to send seven hands to Tern. The same order brings them back.

![Good Intent needs seven hands and Tern can lend them.](fleet-readiness/r1-speed.webp)

## Round 2

After pressing **3**, press **K**, **H** to promote a sailor, then **Escape** twice. Good Intent is one hand short again. The old message about full watches is gone and Falk offers the last hand from Tern.

![The message about full watches is gone. Falk offers one hand from Tern for the 13g letter.](fleet-readiness/r2-promoted.webp)

A second ship tied up at the quay now lends all her hands too. In a probe with four hands on her and none on Tern, the order filled Good Intent’s watch and quoted 13g.

## Before you buy any cargo

Until now he only spoke up once rum was aboard Good Intent. Two other departures could still lose 12g without a word. Both start with **Enter**, **Y**, **B**, **Enter** at Tern Haven.

### Carry only the mail

**Before.** The shipwright offers to buy Tern. Nothing says that the letter has dropped from 14g to 2g.

![The shipwright makes an offer for Tern and nobody mentions the letter.](fleet-readiness/before-mail.webp)

**After.** Falk names both ships and the five hands Tern can lend. **3** fills the watches. **E** sails with the letter from here too, so you no longer have to go back to the quay to sign for it.

![Falk offers to fill both watches for 14g. The order to sail short pays 2g.](fleet-readiness/r3-mail.webp)

![Both watches are full and the same order now sails for 14g.](fleet-readiness/r3-mail-filled.webp)

He makes the same offer if you press **N** to look at Constant Anne.

![Constant Anne is on screen and Falk still finds the hands on Tern.](fleet-readiness/r3-anne.webp)

### Send Tern ahead

Press **J**, **J** to send Tern off with the rum. **J**, **Q** does the same and brings her home afterward.

**Before.** The order to sail says 2g and gives no reason.

![Tern has her orders and the letter pays 2g with no reason given.](fleet-readiness/before-sent.webp)

**After.** Tern doesn’t cast off until you leave, so she can still lend hands. No other ship here has any to spare, and Tern can’t earn guard pay herself while she sails to a buyer. Giving up five hands slows her, so Falk says what that costs before you agree.

![Filling both watches raises the letter from 2g to 14g and lengthens Tern’s passage from 34 days to 53.](fleet-readiness/r3-sent.webp)

![Five hands leave Tern in boats. Her orders stand and the letter pays 14g.](fleet-readiness/r3-sent-boats.webp)

![All three ships leave Tern Haven.](fleet-readiness/r3-sent-sea.webp)

The order to sail used to sit under Tern’s orders, where **3** now goes. It has moved below the flagship, the same place it has after loading the rum.

### After Grok’s review

**The order to sail stays.** After **3**, opening the crew page, pressing **N** or moving a hand used to take **E** away and bring the shipwright back. Falk now keeps the offer open until you leave “Your ships”. If you shift hands and a watch falls short again, he says so and the fee drops with it.

![Back from the crew page, the order still sails for 14g.](fleet-readiness/r4-crew.webp)

**Constant Anne’s page warns you too.** After sending Tern off, pressing **N** used to hide the 2g fee. Falk now gives the same advice beside either ship, including Tern’s longer passage.

![Constant Anne is on screen. Falk names Tern’s hands and her 53-day passage.](fleet-readiness/r4-sent-anne.webp)

**The food warning stays.** It used to vanish once the watches were full and Tern had orders. It now stays below the ships while the order to sail is there.

![Tern has her orders, the letter pays 14g and the food warning is still there.](fleet-readiness/r4-sent-filled.webp)

## How the order works

* The flagship’s watch comes first because she earns the first guard fee. Next comes the escort who needs the fewest hands.
* Ships staying at the quay lend hands first, starting with the one on screen. Any ship that sails with you only lends hands beyond her own full watch.
* If there are enough hands for the flagship but not the escort, the order fills the flagship and quotes that fee. If nobody can lend enough, Falk says how much guard pay we lose and there is no order.
* The quote prices the letter with the new crew using the same rules as the signature. Pay rules and saves did not change.
* A ship about to leave for a buyer lends hands last, whichever ship is on screen. Falk always says how much longer her passage would take. She keeps at least one hand and all of her orders.
* With cargo aboard, or after sending a ship to the letter’s port, Falk explains a low fee even when nobody can help. With only the mail to carry he speaks up when he can fix it. Otherwise the shipwright keeps the floor. Once you fill a watch, the order to sail stays until you leave the screen.
* A signed letter that no longer pays for an escort ignores her. If it pays for no guard at all, there is no order.

## Verification

`make` and `make test` passed. A temporary probe tried 20 arrangements, each with the letter unsigned and signed. They covered no spare hands, enough for only one ship, hands lent by the flagship, wounded hands, an escort with damaged guns and long ship names. The fee after the order matched the quote each time and no hands were gained or lost. The regression test double-clicks the order, checks every crew, then signs for the quoted fee.

For the two departures without cargo, a second probe tried ten crew splits on six sets of orders. Each ran with the letter unsigned and signed for no guard, one ship and two. Every quote matched the fee after the order and the fee on leaving. No hands were lost, no buttons overlapped and every delay to Tern was announced. A regression test plays the mail alone and both of Tern’s orders, double-clicks the order, then signs for the quoted 14g. No save fields changed.

After Grok’s review a third probe tried 2,592 arrangements, including both of Tern’s orders seen from Constant Anne’s page. Again every quote matched, no hands were lost, no buttons overlapped and every delay was announced. The regression test now opens the crew page, looks at the other ship and moves a hand before it sails. It fails on `688a9a72`.

In a replay, tell us whether you understood why the fee was low before pressing anything, and whether you would fill the watch or sail short.
