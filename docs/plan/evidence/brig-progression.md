# From a sloop to a working brig

**30 December 2026 · ES-4, OS-1a and OS-1c.** You can buy a brig, take one at sea and earn guard pay with either. A second watch earns a second fee. The figures below come from scripted play. We still need a captain to tell us how the choices feel.

## Try the same delivery three ways

From the repository root, start the [earned voyage](brig-earned.sav) with the command below. Each command builds the game and opens the selected save.

```sh
make play-brig-earned
```

From a different directory, use `make -C /path/to/this/checkout play-brig-earned`. Each launch uses a temporary copy. Quit and run the same command for each choice. You are outside Tern Haven with an empty hold, four rations, twelve hands and 209g earned from mail and trade. Your quartermaster has set 6g aside for wages, so the harbour shows 203g free.

1. Press **Enter** to dock. For the sloop, skip to step 3. For a brig, press **S** for Shipyard and **V** to see Constance. Before choosing, predict how much you will have left to trade.
2. **F** buys the brig and leaves your sloop here. **E** hires enough hands to bring both ships. Check the ship cards and the receipt. Press **Enter** to return to the waterfront.
3. Press **L** to hear the Post House offer for Cape Finch. **J** signs for it. **Esc** returns to sea. Press **N** to set course, **Space** if paused, and optionally **R** to run the course faster. Press **Enter** when the lookout calls Cape Finch. Keep your hold empty for this comparison.

| Choice | Spend today | Purse after purchase | Next wages | Letter pays | Purse on arrival | Free to spend |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Stay with the sloop | 0g | 209g | 6g | 6g | 215g | 209g |
| Buy the brig | 136g | 73g | 8g | 12g | 85g | 77g |
| Crew both | 168g | 41g | 12g | 18g | 59g | 47g |

![The shipwright explains what each crew costs and what the postmaster offers.](brig-offer.webp)

The brig costs 120g. Hiring costs 4g per missing hand. The shipwright sends spare hands to the second ship before signing on more. Your crew and cargo move to the new brig. The sloop keeps her fittings and damage. You can sell her separately through **Y**, **X**, **X** at her quay after unloading her. Selling a sound sloop raises 52g immediately.

![The postmaster includes 12g for the two watches in his offer of 18g.](brig-letter.webp)

A brig or frigate with a full sailing watch earns up to 6g per letter. One ship following with a full watch of her own earns the same again. Each fee is capped at the ordinary posted rate before cargo deductions. The guns on each ship must stay above 40%. The fewest qualifying watches at signing, during travel and on delivery sets the fee. Try **Y**, **P** at the departure quay after signing to leave the escort there. Travel without her and the second fee is gone. Filling a watch mid-passage helps on the next letter.

## Earn the money yourself

Run `make play-brig-start` for the [opening voyage](brig-start.sav). At Greenhook press **Enter**, **S**, **V**. You have 50g. The shortfall is 94g for a brig or 130g for both ships when you protect the next payday. **J** accepts a 7g letter for Silver Sound and sets sail. Unpause if needed. If a ship blocks the way, let her pass and press **N** to resume. Dock with **Enter** to earn your Navigator’s first XP.

At the Market press **M** from the quay, then **D** to read buyer reports. Compare the three nearest ports. Use the arrows and **Enter** to mark a buyer and select five crates, then **N** to buy and sail. Sell on arrival. Refill to four rations and repair when you can. The recorded voyage took these loads.

1. Take five rum to Tern Haven, five powder back to Silver Sound and five cloth to Tern Haven.
2. Take five rum to Cape Finch, five powder to Silver Sound and five cloth to Tern Haven.
3. Repeat step 2. Check the yard again.

Prices can change before you arrive. We reached 209g on 17 September after nine freight passages. The [earned voyage](brig-earned.sav) picks up here. At a blocked port you can divert and sell to someone else. If there is no clear route for a letter, press **O** at the Post House to check the other offer before signing.

## Take a brig instead

Run `make play-brig-challenge` for the [encounter](brig-challenge.sav). The game opens paused on the sea chart. Press **H** while paused to hail Anne March. Her French brig has seventeen hands, six cloth and damage to all three tracks. **V** demands the ship even with a full hold. The threat counts as force. A report adds 20 infamy and costs 18 French standing. Backing away after the threat leaves that risk in place.

![Anne March will fight for her brig. The hail explains the cost before you threaten her.](brig-demand.webp)

Press **F** to fight. Steer with **A** and **D**. Press **6** once to load grape after your first broadside. Fire with **Space**. Close to within two ship lengths for grape. Board her or make her strike. Sinking her loses the hull.

To jump to the [actual surrender](brig-surrender.sav), run `make play-brig-surrender`. Use **Enter** until the choices appear, then **4** to take the brig. Inspect Unicorn’s hull and the estimated 11g repair bill. Press **C** while alongside to command her. You have 50g, eight ready hands on a 47% hull and six stolen cloth. The remaining four hands have your sloop. You can limp home. You still need a crew for full speed.

For a separate [repaired capture](career-fleet.sav), launch `go run . -trial docs/plan/evidence/career-fleet.sav`. Press **Y**, **C** to pay 8g for completed repairs. Press **Enter**, **Enter**, **S**, **V**, **F** to hire eight more hands for 32g. You have 10g left and a full watch. See [the other orders](career-fleet.md) for selling or dispatching a prize.

## What to report

* Which offer did you take first, and what did you expect to have free after payday? Include the actual number if it surprised you.
* How many minutes and deliveries passed before you wanted a brig, could afford one and actually bought one? Which crossing first felt repetitive?
* Did you prefer the 52g sale, a spare ship in port or the extra guard fee? Did the extra 32g up front and 4g each payday feel worth it?
* On capture, what caused you to lose the ship or decide to keep her? Include the checkpoint, last key, hull, hands and expected outcome. A screenshot helps if a price or order was unclear.

## Evidence and handoff

The opening, trading and delivery runs use game input, market transactions, sailing ticks, wages and provisions. The captain starts with the normal purse and earns the Navigator’s first XP. The longer scripts use the existing freight trial’s buyer policy, pay tolls when possible and let the battle AI steer when forced into a fight. These timings measure the voyage calendar. Time at the keyboard remains open.

* On the earned chart all three ships reached Cape Finch in 70 ticks, about nine days. Across twelve successive letters the sloop earned 28g, the brig 69g and the pair 108g after paydays and restocking to four rations. Those figures exclude the initial purchase. The extra 39g covered the 32g for the second watch but still left the pair behind a captain who sold the sloop for 52g.
* On charts 1 through 12, the first goal was 180g for both ships including the wage reserve. All twelve reached it after 6 to 25 freight legs, with a median of 10½. All completed twelve subsequent deliveries with four rations and no pay overdue. Their operating gains ranged from 95g to 126g, with a median of 114g. Chart 11 took 6,343 ticks to fund the pair. Two diversions saved the freight run and twice we chose the other letter when Port Cinder had no clear route.
* The encounter places a damaged trader alongside for a repeatable fight. With the battle AI at the helm, keeping the opening broadside and setting grape as the next load won a surrender. Repeated round shot sank her in an earlier run. The surrender save was made in the victory scene. A separate test checks surrender without a fight against an overwhelmingly stronger crew.
* The keyboard and pointer tests cover the offers, keeping stolen cargo, protecting wages, moving spare hands, losing a fee, resuming a refusal, collecting once and reloading. The desktop executable opened each trial in temporary storage. Eight rendered views covered the quote, purchase, Post House and hail. The three illustrations above come from those views. The browser build and human pacing remain untested.

Run from the root to repeat the longer tests and write fresh checkpoints under the ignored build directory.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
mkdir -p dist/brig
BRIG_TRIALS="$PWD/dist/brig" timeout 180 go test ./internal/game -count=1 -run '^Test(Brig|ShipDemand|Guard)' -v
CAPTURE_DIR="$PWD/dist/brig" CAPTURE_ONLY=brig- timeout 180 go test -tags capture -count=1 ./internal/game
make
make test
```

**Saves.** The optional LetterGuard count records zero, one or two watches. Old signed letters keep their original price. ShipRefused follows the existing response values. No format bump is required.

**Open work.** Guard rates are provisional. The escort draws wages and can slow the convoy. The existing galley counts only flagship hands. Crew and Hold own a separate provisioning decision. A guard earns pay for staying in company and does not join tactical combat. Independent trading, fleet combat and the wider change to merchant nerve remain separate work.

**Recommended next playtest.** Compare a five-crate trading circuit with a delivery of more than twenty crates split across two buyers. Measure net profit after wages and food, travel time and the first point at which the owner would sell the sloop. Use that result before raising guard fees or expanding the list of ships for sale.
