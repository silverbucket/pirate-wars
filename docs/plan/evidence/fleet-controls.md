# Who keeps watch on the way to Cape Finch?

**31 December 2026 · Astra and Opus approved [round 2](#round-2).** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**, **I** to dock at Tern Haven and buy 15 barrels of rum on Good Intent. You have 48g left. The postmaster offers 13g if you and your escort can keep watch. Tern has one sailor. Is it worth giving her five more?

## Council review

| Reviewer | Round 1 | Round 2 |
| --- | ---: | ---: |
| Astra | 9/10 | 9.5/10 |
| Opus | 9.2/10 | 9.4/10 |

Both reviewers chose to keep the two full watches, carry timber on Good Intent and sail with the 13g letter. They agreed the departure was easier to spot and wanted to keep the regression test. Both spotted that moving a barrel out and back lost the letter. Opus also found that inspecting Constant Anne ended the conversation and that Stay here had lost its green highlight. Astra found it hard to explain the 7g fee from the brig’s deck because the escort’s watch was out of sight.

At `e1aff5b6` both reviewers confirmed all three fixes. Opus replayed 28 sequences and confirmed that the signed fees matched the quotes. Both captains still wanted to carry the timber themselves. Both would like Falk to explain when an escort is short of hands. Press **F** to see Constant Anne’s watch if the letter pays only 7g.

## Before · ed0bd0c2

Look at the Battle, Prize speed and Make flagship buttons above the berths. Buying the rum moved them down 19 pixels. The new sailing order competed with Done and Make flagship for attention.

![The yard before buying rum.](fleet-controls/before-yard.webp)

![Three orange buttons after the purchase.](fleet-controls/before-rum.webp)

Pressing **B** to consider a new watch split and **Escape** to keep everyone in place brought the shipwright back. Pressing **E** did nothing.

![After cancelling, the shipwright asks to buy Tern.](fleet-controls/before-cancel.webp)

Confirming the split with **Enter** cost us guard pay, but the shipwright had nothing to say about the mail.

![The crew has moved and the letter is missing.](fleet-controls/before-confirm.webp)

## Round 1 · 0f30fca5

### Load the brig

The crew and command buttons stay just above the berths. When the postmaster has a letter we can take, the orange button belongs to the sailing order.

![The order row at the yard before buying.](fleet-controls/r1-yard.webp)

![Good Intent has the rum. Falk offers the 19 day crossing for 13g.](fleet-controls/r1-rum.webp)

### Divide the watch

Press **B**. Tern would get three hands from Good Intent and two from Constant Anne. The rum stays on the brig. Nothing moves until you confirm.

![The proposed watch for all three ships.](fleet-controls/r1-board.webp)

Press **Escape**. Falk still offers 13g. Press **P** to tell Tern to stay here. She’s already berthed, so the letter remains available. **E** now signs and sails.

![Cancelling keeps the full watch, the receipt and the 13g order.](fleet-controls/r1-cancel.webp)

Restart and repeat **Enter**, **Y**, **J**, **I**. Press **B**, **Enter** to apply the split. With 13 fit hands on Good Intent, Falk now expects 22 days. The unguarded letter pays only 1g. **E** still works.

![Falk explains why sailing short costs 12g and three days.](fleet-controls/r1-confirm.webp)

![Falk sets course for Cape Finch after signing for 1g.](fleet-controls/r1-signed.webp)

Try the same split again. Before signing, press **←** three times. The brig has her full watch back. Constant Anne has only six of the eight hands she needs. The postmaster will pay 7g for one guard ship. We signed at all three prices in separate runs.

![A full watch on Good Intent restores half the guard pay.](fleet-controls/r1-recover.webp)

### Move a sailor or a barrel

Restart from the rum purchase. Press **M**, **C**, **→**, **Enter** to move one sailor to Tern. Falk expects 20 days and quotes 1g. Press **←** to reverse this move.

![The brig is one sailor short.](fleet-controls/r1-move.webp)

From the original purchase, try **M**, **→**, **Escape**. Cancelling keeps the 13g offer. Repeat with **Enter** in place of **Escape**. One barrel actually changes ships. The old receipt closes. Switching ships also ends this conversation. You can still take the mail through the quay with **Escape**, **V**, **J**.

![Tern has one barrel and Good Intent has fourteen.](fleet-controls/r1-transfer.webp)

### Hear Crowther out

After buying the rum, press **J** once. The orange letter lets you leave without spending another 14g. Another **J** buys the timber for Tern and orders her to wait at Cape Finch.

![The letter stands out above the three ways to buy timber.](fleet-controls/r1-timber.webp)

Try **I** instead. Both loads go on Good Intent. You have 34g and can still sail with the letter.

![The brig carries rum and timber.](fleet-controls/r1-both.webp)

On a fresh run choose **Q** at the timber offer. Crowther will sell the timber and bring Tern home. **E** takes the letter on Good Intent.

![Tern has independent orders and Falk can take the mail.](fleet-controls/r1-sent.webp)

### Verification and feedback

The targeted tests, `make` and `make test` passed. The capture runner replayed both versions with the [same save](tern-trade.sav). A separate check played 16 input sequences and checked the sailing order, the signed fee, the rum and the command button position. The regression test clicks the revised letter after cancelling a cargo move and confirming a watch split. No save format or pay rules changed.

During a replay, tell us which order you noticed first after loading, what fee you expected after balancing the watches, and whether you could explain the difference between 7g and 13g. Include the keys or buttons you used and a screenshot if any order moved unexpectedly.

## Round 2

At `3798d67d`, the crew board brings you back to Crowther even after you visit another deck. Falk checks what’s aboard when you finish. The green Stay here button shows Tern’s current order again.

![The green order shows that Tern is already berthed.](fleet-controls/r2-yard.webp)

![After buying the rum, the orange order takes the letter and Tern still stays here.](fleet-controls/r2-rum.webp)

### Check on Constant Anne

Press **B**, **3** after loading the rum. Look at the two numbers on the crew row. Good Intent would lose three hands and Constant Anne would lose two.

![The escort would have six fit hands left.](fleet-controls/r2-escort.webp)

Press **Escape**. Crowther is back beside your brig. Nobody has moved and **E** still signs for 13g. The same goes for **M**, **E**, **Escape**. On the cargo board, **E** changes which ship you inspect.

![Tern is beside the brig again, and both watches are full.](fleet-controls/r2-look.webp)

Confirm the proposed split with **B**, **Enter**. Falk still has to offer the unguarded rate. To check the escort’s watch without proposing another split, press **F**. **Escape** returns you to the letter.

![The new watch earns 1g. The green berth order remains visible.](fleet-controls/r2-confirm.webp)

### Put the barrel back

Restart and buy the rum. Press **M**, **→**, **←**, **Enter**. You put a barrel on Tern and returned it before confirming. All 15 barrels are still on Good Intent, so Falk keeps the 13g offer open.

![The captain can still take the original letter.](fleet-controls/r2-return.webp)

Try **M**, **→**, **←**, **C**, **→**, **Enter**. Only a sailor moves. The 15 barrels stay on the brig and the letter now pays 1g.

![The receipt stays while the sailing time and fee change.](fleet-controls/r2-combined.webp)

For comparison, press **M**, **→**, **Enter** after a fresh purchase. The brig now has 14 barrels. The old receipt and shortcut close. Choosing **Next ship** directly also ends the conversation.

![The holds have changed and the previous receipt is gone.](fleet-controls/r2-transfer.webp)

### Leave Tern in port

After buying the rum, press **J** to hear the timber offer. **P** dismisses it and leaves Tern berthed. As Astra noticed, the earlier rum receipt stays hidden. You still have 48g, the rum and the option to sign for 13g with **E**.

![The letter stays orange while the green Stay here order shows that Tern is berthed.](fleet-controls/r2-timber.webp)

The four sequences that lost the letter in round 1 now pass. We checked 20 sequences, including dispatching Tern, taking the second load ourselves, inspecting the escort and actually transferring cargo. The regression test now visits Constant Anne and puts a barrel back before confirming the new watch. The focused tests, `make` and `make test` passed again. The separate browser suite was not run.
