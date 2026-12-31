# Who keeps watch on the way to Cape Finch?

**31 December 2026 · Round 1 is ready for review.** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**, **I** to dock at Tern Haven and buy 15 barrels of rum on Good Intent. You have 48g left. The postmaster offers 13g if you and your escort can keep watch. Tern has one sailor. Is it worth giving her five more?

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
