# A letter in peacetime

[Latest screens](#round-3--back-to-pym-on-1-august) · [Try both voyages](#round-1--keep-the-seal-or-sail-for-spain) · [Double-click check](#the-second-click) · [Council votes](#council-votes)

At Needle Rock, Sir Horatio Pym has just signed off on the powder we took from Ada Reed. We accepted a second English letter of marque before England and France called a truce. Can we save that letter for another war? What would make us give it up?

## Before the change

The Port Office tells us about patrols. The only reply hands over the letter, even though the text beneath it tells us to keep it. Tab followed by Enter gives it away. We get no receipt for what we gave up.

![The quay after the truce](peacetime-letter/old-quay.webp)
![The only answer returns the letter](peacetime-letter/old-office.webp)
![The office changes the subject to patrols](peacetime-letter/old-result.webp)
![A second voyage on the eve of war](peacetime-letter/old-muster.webp)

## Round 1 · Keep the seal or sail for Spain

Start [the powder voyage](cf-3-paper.sav) with `go run . -trial docs/plan/evidence/cf-3-paper.sav`. Dock with **Enter** and visit the Port Office with **F**. The save stages Spanish standing at +24 so you have a choice of employers. Pym remembers the powder that helped win the truce. You can hold just one letter. He wants to know whether to leave your name in his book.

![The crew explains why we might want to visit Pym](peacetime-letter/quay.webp)
![Pym asks one question about the seal on English letter number two](peacetime-letter/office.webp)

**Keep the letter.** Choose the sea chest. Tab followed by Enter also selects this first reply. You can leave with Esc without answering. When war resumes, the original seal will cover one demand for cargo, even if the other captain refuses. Opening the ledger with L and closing it with Esc brought me back to the same answer.

![Pym explains how the seal will work and the watch offers protection](peacetime-letter/kept.webp)

**Change employers.** Return to town and visit Pym again. Give back the letter. Pym crosses your name off his list and tells you who still needs a privateer. Your French standing stays where it was. The Spanish collector at Sable Cove wants someone to stop Dutch ships. You meet the +20 requirement today. The war may end before you arrive.

![The collector introduces the Spanish opportunity](peacetime-letter/returned.webp)

I caught a double click on the original return button changing the chart as well. I moved the chart order up. Clicking twice in the old spot now leaves the chart alone. Only a separate order marks Sable Cove. Press Esc twice and open the chart with **M** to see the gold ring. We’re still at Needle Rock.

![The collector confirms the new mark](peacetime-letter/marked.webp)
![The chart shows the captain at Needle Rock and Sable Cove to the east](peacetime-letter/chart.webp)

**Wait for war.** Start [a separate voyage on the eve of war](cf-3-again.sav) with `go run . -trial docs/plan/evidence/cf-3-again.sav`. This staged captain has English letter number one and no qualifying offer elsewhere. Dock and visit the Port Office. Pym can now tell you the date because the fleets have begun to mobilise. Choose to keep the letter. Press Esc twice and Space to let the day turn. The game stops on 1 August 1692. Open the log with **G**.

![The date is public and no other office can offer this captain work](peacetime-letter/muster.webp)
![Pym explains when the letter becomes valid again](peacetime-letter/kept-again.webp)
![The watch at sea announces the return to war](peacetime-letter/war.webp)
![The log records the change of allies, suspension, mobilisation and restart](peacetime-letter/log.webp)

**Wider window.** I selected the second reply with Tab, Tab, Enter at 1440 × 850. The ordinary game window above is 1280 × 800.

![The same choice at 1440 by 850](peacetime-letter/wide.webp)

## Round 2 · The price of changing flags

**Before you hand over the seal**, you can now see what you stand to lose. Returning English letter number two is final. Pym charges nothing to take it back. Signing for Spain at Sable Cove costs 10 points of Dutch standing. If you later want another English letter, signing again costs another 10 points of French standing.

![Pym explains the choice and both costs are visible before the reply](peacetime-letter/round-two-office.webp)

**Keep the seal.** The crew puts the letter in the sea chest. The harbour panel confirms where you can return it if you change your mind. English patrols can still help either way. The ledger explains the risk of demanding cargo during the truce.

![The letter stays aboard until you use it or hand it back](peacetime-letter/round-two-kept.webp)

**Change flags.** Give the letter back and mark Sable Cove. The harbour panel now shows when Spain and the Dutch will discuss a truce. The war could continue after that meeting.

![Sable Cove and the talks on 1 November 1691](peacetime-letter/round-two-marked.webp)

**A different captain’s choice.** Start the second voyage. Your crew has heard the declaration and knows the date. You can use the letter again on 1 August, and no other port can issue you one today. When I handed it back, the office told me to earn +20 standing. I already had +24. Round 3 corrects this advice.

![The crew knows when the seal will carry authority again](peacetime-letter/round-two-muster-quay.webp)
![The second reply explains that there is no offer elsewhere](peacetime-letter/round-two-muster.webp)
![After a return without an offer the office explains the requirement](peacetime-letter/round-two-no-offer.webp)

![Both costs and both decisions at 1440 by 850](peacetime-letter/round-two-wide.webp)

**Round 2 verification.** The same two voyages passed with mouse and keyboard. I checked the repeat click and ledger return against the preceding frames again. A temporary game test checked all four issuers and the cases where a sloop is hunting, has finished, has been recalled or carries orders under an older letter. Only an active raid under this letter gets a cancellation warning. A peace pledge on the other front also rules out a new letter. All 84 focused tests, `make`, `make test` and `make test-web` passed.

## Round 3 · Back to Pym on 1 August

**What can I do if I give it back?** Start [the second voyage](cf-3-again.sav) with `go run . -trial docs/plan/evidence/cf-3-again.sav`. Press **Enter** and **F**, then choose **Here’s your letter back**. Pym crosses you off his list. Nobody else is hiring you today. Your standing at Needle Rock already qualifies you for another English letter, so the office tells you when to come back.

![The office recognises the captain’s +24 and names the day war resumes](peacetime-letter/round-three-no-offer.webp)

Leave the office and the dock with **Esc** twice. Press **Space** to let time pass with sails furled. On 1 August 1692, dock and visit Pym again. He has a prisoner list for Copper Key. You can also choose **I’ll sign the letter of marque**.

![Pym offers a choice between carrying a prisoner list and signing again](peacetime-letter/round-three-reissue.webp)

I signed. Pym gave me a new seal to use against a French merchant. My French standing fell from 0 to −10. When I [kept the original letter](peacetime-letter/log.webp), it became valid again at sea without another signature.

![Pym hands over the second letter](peacetime-letter/round-three-replaced.webp)
![The log records the returned first letter, the declaration and the new signing](peacetime-letter/round-three-replacement-log.webp)

**How long might the Spanish offer last?** On [the powder voyage](cf-3-paper.sav), Pym now shows the date of the Spanish and Dutch peace talks before you decide. The two governments could keep fighting after 1 November. If a sloop is still hunting under this letter, the reply uses that space to warn that giving it back cancels the raid.

![The price of signing and the date of talks are beside the return order](peacetime-letter/round-three-office.webp)

If you keep the letter and use it when war resumes, it covers one demand. The French can still turn against you if word of that demand reaches them.

![The office explains the separate effect on French standing](peacetime-letter/round-three-kept.webp)

**Round 3 verification.** I replayed the two saves after rebasing onto `88f305db`. A separate local check returned the letter, saved and reloaded, and verified that only a new signature issued letter number two. It also checked the advice below +20 and before the declaration was public. The earlier checks for both answers, the ledger, repeated clicks, four issuing flags, sloop orders and a peace pledge passed again. All 84 focused tests, `make`, `make test` and `make test-web` passed.

## Checks and limits

I played both saves in the WebAssembly build using the game’s playthrough driver. Opening and closing the ledger after keeping the letter gave identical frames. So did a second click on the spot where I had just returned it. The automated voyage test saves and reloads, then places the ship alongside Sable Cove to verify that the captain can sign the Spanish letter. It skips the crossing. A separate local check exercised all four issuers with and without a qualifying lead.

* `timeout 120 go test ./internal/game -run '^Test(PeaceLetterChoice|TruceSuspendsLettersAndEndsOnlyUnwonBounties)$'` covers the decision, chart, reload and renewed authority.
* In round 1, 83 focused tests passed. `make`, `make test` and `make test-web` passed. The browser test recovered the save after a reload and a browser restart.
* The full conversation belongs to ports flying the issuing flag. Local settlement business and outstanding bounties keep priority. Returning a letter elsewhere still uses the existing office. No changes to the calendar, save format, patrol range, prices or port ownership.

## Council votes

| Reviewer | Round 1 | Round 2 | Round 3 | First-round request |
| --- | --- | --- | --- | --- |
| Astra | 8/10 | 9/10 | 9/10 | Mention the sloop only if its raid is still open. Say when no other port can issue a letter. |
| Opus | 8/10 | 8.5/10 | 9/10 | Tell the captain what signing for Spain costs and what replacing the English seal would cost later. |
| Grok | 8/10 | 9/10 | 9/10 | Keep the confirmation about the letter. Explain that returning it is permanent. Move the penalty for demanding cargo out of the decision. |

All three reviewers wanted to keep the voyage test. The place to check the price of changing flags is at Pym’s desk, before the captain gives him the seal.

**Round 2.** Astra and Grok cleared the original concerns. Opus found a problem after a return in the second voyage. The captain has +24 standing here and needs only +20. Pym should say when the captain can come back. Grok also flagged his suggestion to sail for another flag when no other office has work. Astra suggested showing the other nation’s peace talks before surrender.

**Round 3.** All three reviewers voted 9/10. Pym now gives the right invitation on the second voyage. Astra also spotted a separate risk when the captain comes back to sign. I reproduced it and checked the fix below.

## The second click

After the vote I replayed the second voyage with two clicks at the same spot near the top of **I’ll sign the letter of marque**. In the old wartime layout, the first click signed the new letter. The second gave it straight back. The French still counted the signature against me.

![The captain’s log records an unwanted return immediately after signing](peacetime-letter/final-double-sign-log.webp)

I moved the single return reply below the signing area. The harbour now shows the letter number and explains that you can keep it by leaving the office. I clicked twice again at (810, 485) in the 1280 × 800 window. The frames after each click matched exactly. The log records a single new signature and I still have letter number two.

![The replacement is aboard and the return order sits below the signing area](peacetime-letter/final-double-signed.webp)
![The second click leaves the new English letter aboard](peacetime-letter/final-replacement-log.webp)
