# From a sloop to a working brig

**30 December 2026 · ES-4, OS-1a and OS-1c.** You can buy a brig, take one at sea and earn guard pay with either. A second watch earns a second fee. The figures below come from scripted play. We still need a captain to tell us how the choices feel.

See the [council’s illustrated review](brig-council.md) for the decisions and screenshots from each round.

## Try the same delivery three ways

From the repository root, start the [earned voyage](brig-earned.sav) with the command below. Each command builds the game and opens the selected save.

```sh
make play-brig-earned
```

From a different directory, use `make -C /path/to/this/checkout play-brig-earned`. Each launch uses a temporary copy. Quit and run the same command for each choice. You are outside Tern Haven with an empty hold, four rations, twelve hands and 209g earned from mail and trade. Your quartermaster has set 6g aside for wages, so the harbour shows 203g free.

1. Press **Enter** to dock at Tern Haven. Point at the Shipyard and choose **Inspect the brig**, or press **V** from the waterfront. The shipwright introduces Good Intent. Compare what each ship can carry and what the postmaster offers for Cape Finch.
2. Tap the brig or press **F**. The shipwright quotes 120g for the hull and 16g for four hands. Press **Esc** to reconsider. The purse should still hold 209g. Tap the sloop or press **E**. Now twelve hires cost 48g. Before paying, predict how much you will have free after payday.
3. Choose **F** or **E** and press **Enter** to pay. Watch for the pennant on the escort if you chose both. For the sloop alone, press **Esc** to clear the quote and leave both offers unsigned.
4. Press **J** at the shipwright’s quay. You sign for Cape Finch and the helmsman sets off immediately. **R** speeds up the crossing. Press **Enter** on arrival. Compare the receipt with the prediction. Keep your hold empty on this first run.

| Choice | Spend today | Purse after purchase | Next wages | Letter pays | Purse on arrival | Free to spend |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Stay with the sloop | 0g | 209g | 6g | 6g | 215g | 209g |
| Buy the brig | 136g | 73g | 8g | 12g | 85g | 77g |
| Crew both | 168g | 41g | 12g | 18g | 59g | 47g |

![The shipwright explains what each crew costs and what the postmaster offers.](brig-offer.webp)

![The shipwright separates the price of the hull from the cost of signing twelve hands.](brig-confirm.png)

The brig costs 120g. Hiring costs 4g per missing hand. The shipwright sends spare hands to the second ship before signing on more. Your crew and cargo move to the new brig. The sloop keeps her fittings and damage. After buying the brig alone, press **X** to see the sloop sale confirmation and **X** again to accept. You can also sell her later through **Y**, **X**, **X** at her quay after unloading her. Selling a sound sloop raises 52g immediately.

![The crew raises a pennant on Unicorn. You can give her orders or sail with the letter.](brig-pair.webp)

You can also press **Esc** and visit the Post House with **L** before signing.

![The postmaster includes 12g for the two watches in his offer of 18g.](brig-letter.webp)

A brig or frigate with a full sailing watch earns up to 6g per letter. One ship following with a full watch of her own earns the same again. Each watch earns the ordinary posted rate before cargo deductions plus 2g toward provisions, up to 6g total per watch. The guns on each ship must stay above 40%. The fewest qualifying watches at signing, during travel and on delivery sets the fee. After buying both, press **Esc**, **J**, **Y** to sign at the waterfront and inspect the escort warning. Press **P**, **Enter**, **V**, **J** to leave her there and sail. Look for the 6g loss at sea and the 12g receipt on arrival. Filling a watch mid-passage helps on the next letter.

## Earn the money yourself

Run `make play-brig-start` for the [opening voyage](brig-start.sav). At Greenhook press **Enter**, then **V**. You have 50g. The shortfall is 94g for a brig or 130g for both ships when you protect the next payday. **J** accepts a 7g letter for Silver Sound and sets sail. If a ship blocks the way, let her pass and press **N** to resume. Dock with **Enter** to earn your Navigator’s first XP.

Press **M** for the Market and **D** for buyer reports. Compare the nearest three reachable buyers. Mark one, choose the quantity and check the total profit before you buy. Sell the freight on arrival. Use **P** at the Market to check provisions. Keep four rations if you can. New barrels take hold space and reduce letter pay. Repair when you can afford it.

On a fresh run of the opening chart, our best quoted loads were as follows.

1. Take 11 rum from Silver Sound to Cape Finch, then 13 ammunition back to Silver Sound.
2. Take 9 cloth to Tern Haven, 15 rum to Rum Harbour and 5 cloth back to Tern Haven.
3. Take 8 timber to Silver Sound and 16 cloth to Greenhook. Check the shipwright’s offers again.

Prices can change before you arrive. We reached Greenhook with 209g after seven freight legs and 1,598 ticks. The next letter paid 6g with four barrels aboard. The original earned checkpoint stays at Tern Haven with stores already in the galley. It lets us compare all three offers and check that older saves still work. The test writes the new run separately as `brig-freight.sav`.

## Take a brig instead

Run `make play-brig-challenge` for the [encounter](brig-challenge.sav). The game opens paused on the sea chart. Press **H** while paused to hail Anne March. Her French brig has seventeen hands, six cloth and damage to all three tracks. Click **Demand ship** or use the arrow keys and **Enter**. You can demand the ship even with a full hold. The threat counts as force. A report adds 20 infamy and costs 18 French standing. Backing away after the threat leaves that risk in place.

![Anne March will fight for her brig. The hail explains the cost before you threaten her.](brig-demand.png)

Choose **Battle** to fight. Steer with **A** and **D**. Press **6** once to load grape after your first broadside. Fire with **Space**. Close to within two ship lengths for grape. Board her or make her strike. Sinking her loses the hull.

To jump to the [actual surrender](brig-surrender.sav), run `make play-brig-surrender`. Use **Enter** until the choices appear, then **4** to take the brig. Inspect Unicorn’s hull and the estimated 11g repair bill. Press **C** while alongside to command her. You have 50g, eight ready hands on a 47% hull and six stolen cloth. The remaining four hands have your sloop. You can limp home. You still need a crew for full speed.

For a separate [repaired capture](career-fleet.sav), launch `go run . -trial docs/plan/evidence/career-fleet.sav`. Press **Y**, **C** to pay 8g for completed repairs. Press **Enter**, **Enter**, **V**, **F** to see the quote for eight more hands. Press **Enter** to pay 32g. You have 10g left and a full watch. See [the other orders](career-fleet.md) for selling or dispatching a prize.

## What to report

* Could you find the shipwright and leave with a letter without opening another menu? Which offer did you take first, and what did you expect to have free after payday? Include the actual number if it surprised you.
* How many minutes and deliveries passed before you wanted a brig, could afford one and actually bought one? Which crossing first felt repetitive?
* Did you prefer the 52g sale, a spare ship in port or the extra guard fee? Did the extra 32g up front and 4g each payday feel worth it?
* On capture, what caused you to lose the ship or decide to keep her? Include the checkpoint, last key, hull, hands and expected outcome. A screenshot helps if a price or order was unclear.

## Evidence and handoff

The opening, trading and delivery runs use game input, market transactions, sailing ticks, wages and provisions. The captain starts with the normal purse and earns the Navigator’s first XP. The longer scripts use the existing freight trial’s buyer policy, pay tolls when possible and let the battle AI steer when forced into a fight. These timings measure the voyage calendar. Time at the keyboard remains open.

* Replayed after rebasing onto `95612b8`. All three choices reached Cape Finch in 70 ticks, about nine days. Across twelve letters the sloop earned 2g, the brig 45g and the pair 80g after wages and food, excluding the purchase. The extra 35g just covered the 32g for the second watch. Selling a sound sloop for 52g still wins over this interval.
* On charts 1 through 12, the first goal was 180g for both ships including the wage reserve. All twelve reached it after 3 to 21 freight legs, with a median of 10½. The test aims for two months of provisions between deliveries and four rations at the finish. All twelve completed twelve further deliveries with food left and no overdue pay. Operating gains ranged from 2g to 70g with a median of 23g. The smallest margin leaves little room for a mistake.
* The galley now feeds the prize crews. Keeping stores back when selling freight and adding up to 2g per watch on small contracts made the escorted runs viable in this sample. The allowance is provisional. The bill for feeding prize crews still applies when they wait in port.
* The encounter places a damaged trader alongside for a repeatable fight. With the battle AI at the helm, keeping the opening broadside and setting grape as the next load won a surrender. Repeated round shot sank her in an earlier run. The surrender save was made in the victory scene. A separate test checks surrender without a fight against an overwhelmingly stronger crew.
* The keyboard and pointer tests cover the offers, keeping stolen cargo, protecting wages, moving spare hands, losing a fee, resuming a refusal, collecting once and reloading. The desktop executable opened each trial in temporary storage. Sixteen rendered views covered the waterfront, shipyard, quote, confirmation, both purchases, Post House and hail. In the paired purchase the shipwright explained the 120g hull and 48g hiring charge before payment. The crew then split 16 and 8 and the letter changed from 6g to 18g. Anne March answered the threat alongside the two ships. The browser build and human pacing remain untested.

Run from the root to repeat the longer tests and write fresh checkpoints under the ignored build directory.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
mkdir -p dist/brig
BRIG_TRIALS="$PWD/dist/brig" timeout 180 go test ./internal/game -count=1 -run '^Test(Brig|ShipDemand|Guard)' -v
CAPTURE_DIR="$PWD/dist/brig" CAPTURE_ONLY=brig- timeout 180 go test -tags capture -count=1 ./internal/game
make
make test
```

**Saves.** The optional LetterGuard and LetterGuardLost counts record remaining and forfeited watches. Old signed letters keep their original price. ShipRefused follows the existing response values. No format bump is required.

**Open work.** Guard rates are provisional. The escort draws wages and can slow the convoy. A guard earns pay for staying in company and does not join tactical combat. Independent trading, fleet combat and the wider change to merchant nerve remain separate work.

**Recommended next playtest.** Compare a five-crate trading circuit with a delivery of more than twenty crates split across two buyers. Measure net profit after wages and food, travel time and the first point at which the owner would sell the sloop. Use that result before raising guard fees or expanding the list of ships for sale.
