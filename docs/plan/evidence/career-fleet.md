# A brig at the quay

**1 January 2027 · [Which ship is short of hands?](fleet-readiness.md) is playable.** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**, **I**, then **B**, **Enter** to spread the crew too thin. Falk names both short ships and the hands Tern can lend. **3** fills both watches and raises the letter from 1g to 13g. **E** sails. He gives the same advice [before you buy any cargo](fleet-readiness.md#before-you-buy-any-cargo), whether you carry only the mail or send Tern ahead.

**31 December 2026 · [Who keeps watch on the way to Cape Finch?](fleet-controls.md) is playable.** After loading the rum, press **B** to review the watch. **Escape** keeps the 13g letter. **Enter** moves five hands to Tern, leaving a 1g letter. **E** signs at the new rate and sails. The crew and command buttons stay above the berths.

**31 December 2026 · [Sail while the rum is aboard](flagship-departure.md) is playable.** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**, **I**. Falk can sail with the 13g letter immediately (**E**) or you can hear Crowther’s timber offer (**J**). Even while considering the next offer, **E** sails without spending more. The shortcut saves two actions. Both the old and new routes reached Cape Finch on 8 March with the same cargo and pay. The rum sale left 140g. Carrying timber too left 161g. The fleet needed food on arrival.

**31 December 2026 · [Two ships, one buyer](shared-buyer.md) is playable.** Run `make play-shared-buyer`. Press **Enter**, **Y**, **J**. Crowther explains how your timber sale could cut his price at Cape Finch. **Q**, **E** buys seven bundles for Tern, orders her home after the sale and sends you with the letter. Selling the brig’s cargo first left 251g. Waiting offshore for Tern to sell first left 250g. **E** at the offer skips the purchase and sails with just your own cargo and the letter, leaving 246g after the same expenses. Next, try sailing straight after loading the brig.

**31 December 2026 · [Can Tern earn her keep?](tern-trade.md) is playable.** Run `make play-tern-trade`. Press **Enter**, **Y**, **J**. Crowther can fit 15 barrels of rum beside Tern’s captured ammunition. Press **Q** to buy the rum for 48g and have him return after the sale or **J** to buy it and have him wait. **E** sails with the 14g letter. Press **I** instead to buy the rum for the brig and ask again with **J**. Filling the brig on two crossings left 253g after nine letters without hiring Crowther. Sending Tern with additional timber both times left 261g after his hire and shares. Next, check how selling to the same buyer affects the second ship’s earnings.

**31 December 2026 · [A sailor for Constant Anne](fleet-season-two.md) is playable.** Run `make play-fleet-season-two`. Press **Enter**, **V** and tap Tern (**F**) to call her last hand across, or Constant Anne (**E**) to hire. **Enter** confirms. **P** opens provisions after hiring if the next meal is short. **J** signs and sails. On the nine-letter circuit, moving the hand left 144g and three hulls after three paydays. Selling Tern left 191g and two hulls. Next, test whether a working third ship can earn her keep while the other two carry mail.

**31 December 2026 · [A second cargo for Unicorn](fleet-next-job.md) is playable.** Run `make play-fleet-next-job` and press **Enter**, **Y**, **J**. Spend 32g to send Gladwin with the rum and have him wait (**J**) or return (**Q**). After either order, press **E** to carry the letter. Splitting the work left 195g and both ships at Heron Bay after payday. Doing both jobs yourself left 192g with Unicorn still at Red Bluff.

**31 December 2026 · [Bring Unicorn back to Red Bluff](prize-return.md) is playable.** Run `make play-fleet-payday`. Press **Y**, **J**, then **Q** to sell and return once or **J** to sell and wait. After Windward the fleet reunited at home nearly nine days sooner for 9g less. Both options use the common galley and payroll. Old orders without `Sale.ReturnTo` still wait at the buyer.

**31 December 2026 · [Meet Unicorn at Needle Rock](fleet-rendezvous.md) is playable.** Run `make play-fleet-rendezvous`. Press **Enter**, **Y**, then **E** to sail with the 8g letter or **U** to go without it. Both paid direct routes finished with 169g. The third letter via Heron Bay gave the fleet a 2g advantage. Gladwin waits until you meet.

**31 December 2026 · [Two cargoes and a letter](fleet-payday.md) is playable.** Run `make play-fleet-payday`. Press **Y**, **J**, then **V** to compare cargoes. Press **J** to send one and **L** to take the other back. Sending indigo left 160g after payroll. Carrying it ourselves via Windward earned 163g but occupied the sloop nearly 56 days longer. Selling the brig first added 78g once. No save changes.

**31 December 2026 · [Gladwin’s first sale](prize-sale.md) is playable.** Run `make play-fleet-season`. Press **Y**, **R**, **H**, **O**, then **J** to hear the bid. Press **J** again to send Unicorn, then **Enter**, **Space**, **8**. Gladwin sold the rum for 48g and sent 44g home. We gave up 4g and our navigator to leave the sloop free. The optional `Sale` field travels with the prize. Older saves have no pending trade.

**31 December 2026 · [A season with Unicorn](fleet-season.md) is playable.** Run `make play-fleet-season` and press **Y**. Before paying the shipwright, send three hands across with **→** and compare both passages. After one round trip and payday, selling Unicorn left 263g and the sloop. Selling the sloop left 237g and the brig. Keeping both left 185g. At Needle Rock, press **8** with sails furled to speed up the wait. A closer rendezvous barely changed the return date.

**31 December 2026 · [Voyage receipts and trading funds](voyage-receipts.md) are playable.** At Red Bluff, press **Y** to compare 42g and 28 free spaces on Unicorn with 120g and a full sloop after selling. At Cape Finch the receipt compares 55g of freight earnings with the 55g forecast and explains the 67g rise in cash. New voyages save an optional `Coasting.Account`. Older runs finish with the original receipt. [The season trial](fleet-season.md) follows both choices through payday.

**OS-1c · Any port is playable.** 29 December 2026, verified at [525f79c](https://github.com/silverbucket/pirate-wars/commit/525f79cd026bca3018d6c618e47c6e29fc3f9906).
The [trial save](career-fleet.sav) starts at Red Bluff with a repaired prize.
The flagship is a sloop with eight rum and eight ready hands. Unicorn is a
brig with twelve stolen cloth, four hands and an 8g bill. You have 50g.

**Stop rule.** From this one capture, empty and sell her, take command,
or send her with her freight to a second quay. Stop if the captain cannot
see the cargo and watch tradeoff or predict the net sale, if a reload changes
the order, or if a transfer loses goods, hands or money.

In the [shipwright’s trial](brig-progression.md), buy or take a brig, sign on the missing hands for this repaired prize or crew two ships for paid mail duty.

**ES-4 · Large cargo playable.** On 30 December 2026 at `428dc6b1`, the [two-buyer trial and nine screenshots](brig-freight.md) follow Good Intent from Tern Haven to Cape Finch. Run `make play-brig-freight`, press **Enter**, **R**, **B**, then **Enter**, **R** at Silver Sound. Choose **C** for 47g now or **N** to sail on. Press **Enter**, **R** at Cape Finch. The [council report](freight-council.md) compares this order with **A** for timber alone. Both loads used all 40 spaces including provisions. The full brig earned 30g more than the same voyage capped at 20 spaces. The build, suite and extended trials passed. The next comparison is repairing a second prize versus selling her to finance the next cargo. The save owner should note the optional Coasting and FreightNotice fields. The market, hold and crew rules are unchanged.

Run `go run . -trial docs/plan/evidence/brig-orla.sav` and press **Enter**, **C**, **B**. Saint Orla paid 39g for the medicine. The brig loaded 17 bundles of timber for 68g and set sail with 54g. At Port Indigo, **Enter**, **R** brought in 85g. A late crossing cost 8g in wages and three rations worth 15g, leaving a 6g loss before news. The [armed replay](freight-council.md#round-9--arming-the-brig) shows the crew quoting 16 bundles for 64g after taking on ammunition.

Run `go run . -trial docs/plan/evidence/brig-rival.sav` and press **Enter**. Before selling the sugar, compare the [two Palmwater estimates](freight-council.md#round-11--what-if-they-land-first). Racing the other rum traders could leave us 61g or just 7g after upkeep. Neither order lights up green. Try **C**, **M**, **←** to [compare both bids for 20 barrels](freight-council.md#round-12--what-reaches-the-purse). Restart with **Enter**, then press **C**, **B** to race them or **N** to sail to Old Lantern. A sale now advances the plan even when the harbour withholds the full bid. The optional FirstSold flag inside Coasting records that case across reloads.

**Silver Sound after the blockade update at `49efa922`.** Take both loads and press **Enter**, **M** at Silver Sound. Select timber, then press **A**, **V**. The market receipt read “You sold 11 bundles of timber for 55 gold.” Pressing **Esc** returned to the quay with the timber marked sold, 14 barrels of rum still aboard and Cape Finch still marked as the buyer. The merchant offered 47g for the rum.

## Try it in under five minutes

From the repository root, run `go run . -trial docs/plan/evidence/career-fleet.sav`.
Press **Y**. Restart the trial for each choice. Saves are temporary.

![The shipwright explains the repairs to Unicorn and offers to take the bill out of the sale price.](voyage-receipts/career-fleet-quay.webp)

* **Sell the brig.** Press **G** to take the twelve cloth. You now have a
  full sloop. Press **X** twice. The yard deducts 8g from its 78g offer.
  You have 120g and all twelve hands. [Sale confirmation](career-fleet-sale.webp)
* **Keep the brig.** Press **C** to settle the 8g repair bill and take command, then **G** to
  bring over the rum. You have 42g and room for twenty more crates.
  With eight hands the brig makes 75% speed. Her twelve guns take 125 seconds
  to reload under sail-first orders, against 37 for the sloop's six.
  Press **C** again to return to the sloop. The cargo stays on the brig.
  [After the switch](career-fleet-flag.webp)
* **Send the brig ahead.** Press **R** to pay for the repairs, **H** to load the rum,
  then **T** to send Unicorn to Needle Rock. Press **Enter** to leave the
  fleet view and resume sailing with **Space** if paused. She sails even
  if you stay put. Mark another destination for yourself and check **Y**.
  Meet her at Needle Rock to move the cargo or take command.
  [The order and estimate](career-fleet-order.webp)

In a regular career, mark a port on the chart before giving the order.
Use **N** or **Tab** on **Y** to select a ship. She must be alongside, have
at least one hand and owe the yard nothing. **P** still sends her to the
nearest open port at sea or leaves her at your quay. **W** calls her back
while she is still alongside. If a port closes before arrival, she tries the
nearest open yard. If none is reachable she waits outside and retries daily.

## Hull trial and yard values

For the freight hauler, try twice the capacity of a frigate and three
times that of a brig. Only the merchantman changes, from 100 to 120.
With stores still separate, a 30-space sloop would put a six-crate
shipment below the quarter-load threshold for pursuit. The merchantman now
crosses that threshold at 30 visible units instead of 25. Check this again
with mixed loads and supplies. These sizes are provisional.

| Hull | Spaces | Guns | Full watch | Sound hull offer |
| --- | ---: | ---: | ---: | ---: |
| Sloop | 20 | 6 | 8 | 52g |
| Brig | 40 | 12 | 16 | 78g |
| Merchantman | 120 | 8 | 14 | 195g |
| Frigate | 60 | 24 | 35 | 390g |

The existing yard rule pays 65% of list value adjusted for hull condition,
rounded to whole gold. The sloop uses an 80g valuation. The yard adds special
fitting resale, deducts unpaid repairs, then applies the rescue debt share.
At sea a prize bound for a yard shows an estimate after repair. No sale takes
place until you meet and empty her. A different order cancels confirmation.

## Checks and boundaries

The [scripted checks](../../../internal/game/prize_orders_test.go) use the
existing surrender fixture and the fourth choice on the prize page. The
duel result, flagship's arrival at the berth and eight rum are staged.
The prize sails to the yard and incurs the actual repair charge. This small
trial isolates the capture from ordinary merchant and pirate traffic.

* Keyboard and pointer handlers gave the same order. Four hands saw an
  estimate of about four weeks, one hand about five. After an autosave
  and reload, the four-hand ship arrived on tick 454 with all twenty
  crates. A separate run changed the destination's standing en route.
  The ship diverted with her damage intact.
* In the review tests, the flagship blocked the only channel to an open
  yard. The prize still plotted a passage. A damaged brig with a missing
  route sailed to the quay before the shipwright charged 8g.
* A local test build simulated a sound failure after **Y**, **C**, **G**.
  The muted game resumed with the brig, 42g and twenty crates. Even when
  the second launch failed, both temporary directories were removed and
  the original trial stayed unchanged. Invalid trial files and an unusable
  temporary directory each produced a terminal error and exit status 1.
* With 40g owed and half a gold carried toward the next debt payment,
  the 70g sale yielded 52g and cut the debt to 22g. The bank stayed at
  100g. A repeated action paid nothing. The balances survived reload.
* All four hulls went through capture, the yard and a double switch.
  With 112 units aboard the merchantman took only eight from a full
  sloop. The twelve remaining units and stolen marks survived the switch.
  The frigate is a test fixture here. No new traffic spawns were added.
* The owner found the 8g payment unclear in the first screenshot and asked
  for a story. The shipwright at Red Bluff now explains that the repairs
  are finished, what it costs to sail and how much the yard would pay if
  you sold Unicorn instead. Both payment buttons name the repairs.
* On the scripted replay, the shipwright quoted 70g through confirmation.
  Paying for repairs first removed the bill from the offer. Taking command
  left 42g and the shipwright then offered 52g for Kestrel. The Ebiten
  capture runner rendered the four views above. Owner replay is pending.

Run from the root with a time limit. The second command writes PNGs under
`dist/fleet`. The targeted tests, capture, `make` and `make test` passed
on macOS. The separate browser suite was not run.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 go test ./internal/game -count=1 -run 'Test(ShipwrightExplains|FleetTrial|Prize|SendPrize|MerchantmanTakes|YardOffer|ShipsButtons|TakeABigger|TakingAPirate|Sound|Loops)'
GOMAXPROCS=2 GOFLAGS=-p=2 CAPTURE_DIR="$PWD/dist/fleet" CAPTURE_ONLY=career-fleet timeout 200 go test -tags capture -count=1 -v ./internal/game
```

## Next crossing

Try a second job in the days saved by returning to Red Bluff. Compare the income and ending berth with the direct and Heron Bay runs before considering repeat trade.
Repeated capture income, losing cargo to pirates and separate prize food costs remain open.
The separate 12g trading sloop keeps its own orders.

* **Hold** should keep the mixed-manifest previews and transfers on the same capacity rules for **G** and **H**, including partial stores and bullion. Keep the existing prize route and
  preserve cargo ownership on **C**. Notify Fleet if another transfer can remove a promised load.
* **Crew** owns the galley draw and watch projections. The common galley feeds prize hands even when they sail ahead. They stay on the payroll.
  Recheck the reload preview against the new stations.
* **Fleet** can then replay the crew split on **T**
  with the two food forecasts and the emergency yard charge shown before
  departure. Preserve one-hand capture. Coordinate the visible load
  threshold with Blockade before moving to 30, 60, 180 and 90 spaces.
