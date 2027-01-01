# Which ship is short of hands?

**1 January 2027 · Opus approved [round 2](#round-2).** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**, **I** to dock at Tern Haven and buy 15 barrels of rum on Good Intent. Press **B**, **Enter** to spread the crew across three ships. The letter to Cape Finch drops from 13g to 1g. Your navigator now names the ships that need hands and offers to fill their watches. Press **3** to agree and [see who takes the hands](#round-3--see-who-takes-the-hands), then **E** to sail.

Falk Johnson is the navigator in this save. Whoever holds the post in your career says the same words.

## Council review

Opus reviewed rounds 1 and 2. Grok 4.7 reviewed round 3, at the owner’s request.

| Reviewer | Round 1 | Round 2 |
| --- | ---: | ---: |
| Opus | 8/10 | 9/10 |

In round 1 Opus found that promoting a sailor after filling the watches left the old “full watches” message on screen. It also found that a second ship tied up at the quay would not lend her whole crew. Both are fixed in [round 2](#round-2), which Opus approved at `0ebf4fd9`. Its one remaining note is that Constant Anne is out of view when two of the hands go to her, so only the words say where they went. [Round 3](#round-3--see-who-takes-the-hands) brings her into view. Grok reviewed round 3 at `3c7f97ea` and found nothing that must be fixed. It noted that the new test checked where boats left from but not where they went, so the test now checks both.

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

## Round 3 · See who takes the hands

Constant Anne used to be out of view when two hands went to her. Now she lies astern of Tern, the boats row to her and her card says what happened. She stays there until your next order. If you own a trading sloop, this covers her card until then.

![Three boats row to Good Intent and two to Constant Anne. Her card says her watch is full.](fleet-readiness/r3-both.webp)

After pressing **3** you can still press **E** straight away. The boats don’t hold you up.

If only Good Intent is short, every boat goes to her and Constant Anne stays out of view. If only Constant Anne is short, no boats go to Good Intent.

![Three boats row to Good Intent. No escort is shown.](fleet-readiness/r3-flagship.webp)

![Two boats row from Tern to Constant Anne.](fleet-readiness/r3-escort.webp)

If a ship out of view lends the hands, her boats come in from the right and the words name her. No boats leave Tern. When she fills both watches, only the boats for Constant Anne are drawn. The others would have to row past Constant Anne and look like hers.

![Unicorn’s boats reach Constant Anne from the right. The words say 5 hands came from Unicorn.](fleet-readiness/r3-beyond.webp)

With reduced motion there are no boats. Constant Anne and her card appear at once.

![Constant Anne has a full watch with reduced motion on.](fleet-readiness/r3-still.webp)

I played these in the game window with the test voyage. For the flagship-only and Unicorn pictures I set the crew numbers directly, and added Unicorn. I also played hands lent by Good Intent, a brig as escort, ship names of up to 26 letters, the timber offer with boats still crossing, and both orders by mouse. Nothing overlapped. The offer’s words now stay above the boats.

## How the order works

* The flagship’s watch comes first because she earns the first guard fee. Next comes the escort who needs the fewest hands.
* Ships staying at the quay lend hands first, starting with the one on screen. Any ship that sails with you only lends hands beyond her own full watch.
* If there are enough hands for the flagship but not the escort, the order fills the flagship and quotes that fee. If nobody can lend enough, Falk says how much guard pay we lose and there is no order.
* The quote prices the letter with the new crew using the same rules as the signature. Pay rules and saves did not change.
* It appears once the flagship has loaded cargo for the letter’s port, where Falk already offers to sail.

## Verification

`make` and `make test` passed. A temporary probe tried 20 arrangements, each with the letter unsigned and signed. They covered no spare hands, enough for only one ship, hands lent by the flagship, wounded hands, an escort with damaged guns and long ship names. The fee after the order matched the quote each time and no hands were gained or lost. The regression test double-clicks the order, checks every crew, then signs for the quoted fee.

In a replay, tell us whether you understood why the fee was low before pressing anything, and whether you would fill the watch or sail short.
