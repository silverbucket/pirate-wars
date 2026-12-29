# CF-5 and CF-6 · Packing at the quay

**Playable revision, 29 December 2026.** The owner found the fixed order of five confusing and wanted one merchant for all cargo, including food. The new merchant builds on the integrated chart at `c6b33b6`. Both [trials](../11-changing-flags.md) remain open for another owner sail. The observations below come from scripted desktop play.

**Stop rule.** Revise the merchant if inspecting a row moves goods, a quantity carries into another good, a quote differs from the deal or buying food requires another shop. Check that transfers preserve both capacity limits, old cargo and Coral Gate powder.

## Try it at Santa Luz

Open the [trial save](career-hold.sav) from the repository root. The game discards trial changes on exit.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 go run . -trial docs/plan/evidence/career-hold.sav
```

1. Press **Enter**, **M**, then **P**. You started with 50g and spent 12g on one ammunition crate and two barrels of provisions. The galley has four rations. You have 38g and food for six months.
2. Press **→** once. Hailey says selling both barrels leaves four months of food. The merchant offers 4g for them or will sell two for 6g. Nothing changes hands until you decide.
3. Press **↓** for timber. The order starts at one bundle. Press **→** twice. Three cost 18g. The brass shows the load aboard and the green shows the extra space required. Press **B** for this deal to reach 9/20 with 20g left.
4. To try the larger order instead, press **A** before buying. Eight bundles fit but you can afford six. Click **Buy**. You have 2g and 15/20 occupied. Press **1**, then **V** to sell one bundle for 5g. Press **D** to inspect dated reports and **Esc** to return.
5. Press **S**, **O**, then **B** to open a warehouse for 4g. Store one bundle with **8**. Four more timber, six medicine or nine sugar now fit. Collect the timber with **I**. **U** handles wages and standing orders. Its **Visit merchant** button returns to provisions without buying anything.

![Hailey explains the effect of selling both barrels.](career-hold-food.webp)
![The captain chooses three bundles of timber for 18g.](career-hold-market.webp)
![The larger order leaves two gold and room for two bundles.](career-hold-packed.webp)
![One bundle ashore frees enough room to carry six medicine cases.](career-hold-warehouse.webp)
![The captain can protect wages and set standing orders.](career-hold-orders.webp)

## What happened

- **Food voyage.** On the 30-port chart, seed 42, the script gave the first officer one XP for navigation. With 50g, it used harbour news to mark Heron Bay, bought three barrels for 9g and sailed from Santa Luz with normal traffic. After 105 ticks the buyer paid 23g. The purse reached 64g and all four crew rations remained. No payday fell on this leg. This checks an opening margin only. On the older 16-port chart, seed 42, each regular good had at least two producers and two consumers.
- **Meals.** With an empty galley, the [merchant replay](../../../internal/game/merchant_test.go) used a pointer and keys to buy three barrels. The crew warned before a sale of all three. Selling one, saving, reloading and serving one meal left one barrel. A separate replay checked a full hold, an empty market and protected wages. The budget voyage crossed payday on a Quartermaster’s order and kept the cook’s saved portions after reloading.
- **Transfers.** A separate staged sloop carried 13 provisions. The prize had four stolen timber and four stolen medicine. The **Take** preview offered three timber and one medicine. **G** brought exactly those four across, using the last seven spaces. **H** moved goods back. The two ships still had 21 pieces, eight stolen, across both reload checks.
- **Old careers.** The [Coral Gate save](cf-1-coral-gate.sav) opened with its three powder crates, purse, bank and original market stocks. Selling at tick 77 left 80g. With the merchant's delivery the French held at tick 160. Standing by left three of six crates and the English won. A separate round trip preserved all eight goods, stolen counts aboard and ashore, a sold-out medicine market and the siege. Old reports still showed just three goods after saving again.
- **Presentation.** The [capture replay](../../../internal/game/cargo_capture_test.go) used the game's key handlers and clicked the purchase button through the overlay. Tests also measured officer advice for every good on twelve charts. At 1280×800 the **Buy** and **Sell** columns showed 3g and 2g for provisions. The buttons quoted 6g and 4g for two barrels. All eight rows and actions stayed visible, including the eight prices in a fresh report. Switching goods resets the order. The quay forecasts the effect of a sale when it would help the dockworkers. The prize screen shows the transfer count on the button and lists the goods on hover.

![A staged prize transfer previews exactly what will cross.](career-hold-prize.webp)

## Shared cargo API

[Manifest](../../../internal/economy/manifest.go) is a copyable count of regular goods. The index is the saved ID. Preserve this order when adding readers.

| ID | Good | Weight | Bulk | Base gold | Stock band |
| --- | --- | ---: | ---: | ---: | ---: |
| 0 | Rum | 1 | 1 | 5 | 10–40 |
| 1 | Ammunition, also GoodPowder | 1 | 1 | 8 | 8–35 |
| 2 | Cloth | 1 | 1 | 6 | 12–38 |
| 3 | Provisions | 1 | 1 | 6 | 10–40 |
| 4 | Timber | 1 | 2 | 4 | 10–130 |
| 5 | Sugar | 1 | 1 | 5 | 10–40 |
| 6 | Medicine | 2 | 1 | 10 | 5–25 |
| 7 | Indigo | 1 | 1 | 24 | 2–14 |

The first three prices and bands use the existing configuration. The new values are trial settings, with the 6g provision base set by [D25](../00-foundation.md). Every space accepts one unit on each axis. Whole units keep the old cargo's size and prevent another crate fitting after the meter reaches capacity.

- Use [CargoHold](../../../internal/economy/goods.go) by value for a preview. Display `Used()` over `Capacity()`. Used is the larger of the **combined** weight and bulk. `Total()` counts pieces. `FreeSpace()` is the displayed headroom. Ask `Fits(g)` how many more units of a particular good fit.
- `Manifest()` returns a copy. `Pack(from)` returns the exact subset that fits in ID order. A prize with a plain manifest uses `m.Fits(g, capacity)` and `m.Pack(from, capacity)`. For a live transfer, move only what actually fits. `Load(g, count, stolen)` and `Unload(g, count)` return the number moved and the stolen part, taking stolen goods first. Preserve the existing customs and warehouse exceptions. `Add` and `Remove` return counts. Reserve `Set` for restoring a known quantity or staging a quote. It bypasses capacity.
- Use `BuyFromTown` and `SellToTown` for actual trade and on copies for previews. Each crate changes the next price. Meals use `GoodProvisions`. The battle lane can draw `GoodAmmunition` when live combat uses cargo. `GoodPowder` aliases ammunition, including its stock and siege deliveries.

## Integration and next play

**Saves.** [The voyage](../../../internal/game/voyage_save.go) writes `MarketGoods = 8`. Missing means three. Existing holds, prizes, warehouses and wrecks gain empty slots. Only ports gain starting stock for previously unknown goods. New saves preserve true zeroes. [Format 11](../../../internal/game/career_file.go) prevents older builds silently dropping five entries. Coordinate this single bump with the save lane if another branch has also advanced format 10.

**Other ports.** Keep the coordinator's first-crate quotes and separate sell-all totals. The [buyer table](../../../internal/game/buyers.go) needs `[economy.GoodCount]shipmentReport`, `cargoIcon(g)`, and `r.word.Goods()` for both comparisons and detail rows. [Fresh reports](../../../internal/npc/news.go) set `FullMarket`. Older reports omit unobserved goods. This build shows four port rows and eight 25-pixel goods rows. Reserve the same height with spacers for missing or unknown prices. The base branch's five-crate ranking is unchanged.

**Ports and ships.** [Freight](../../../internal/town/freight.go) rotates a second export and need through the five new goods by placement order. They start at high and low stock respectively, the rest at midpoint. Monthly turnover is up to 14 units, 36 for timber and three for indigo. All eight goods have rows. The proposed narrower local inventory and wartime demand remain to test. Captains can choose any observed good but take one kind per leg. The 640-tick traffic replay now covers all eight stocks and changed trade choices. Ship specifications are unchanged. Warehouses still hold five pieces.

**Crew handoff.** Keep [ration_stock.go](../../../internal/game/ration_stock.go) from Hold when integrating Crew at `54cf06e`. Its `rations`, `rationRoom`, `changeRations`, `rationCost`, `rationQuote` and `purchaseRations` match Crew’s calls. Keep Crew’s `rationServings`, individual portions and watch calculations in `galley.go`. Use its `galleyHands()` for the forecast in `merchant.go`. Keep one definition each of `foodPrice` for the starting outfit and `maxFood` for the old locker and fixed orders. Keep the merchant entry in `input.go` and `upkeep.go`, the repriced orders in `provisions.go` and the shared counts in `crew_screen.go`, `supper.go` and `wounds.go`. Do not reintroduce a direct food purchase under Pay & orders.

Existing saves and starting outfits retain food already issued to the galley. On this branch hideout and captain gifts still go there. The cook uses it before opening cargo, so a saved full hold never loses food. Crew’s gift calls can load unopened cargo through positive `changeRations` after integration. The merchant sells only barrels in the hold. A barrel counts as one existing ration. Recheck gift capacity, a full hold, odd watches, the voyage across payday and the old save on the combined branch.

**Next playable step.** Ask the owner to buy food for the second leg and decide how much to risk selling. Compare cash after wages and a fight. Firing still costs no cargo in the main voyage. The battle lane owns the number of discharges per crate and any partial-use migration. The open-sea lane can then replace each trader's single lot with a manifest debited at departure and reduced on transfer or loss. Keep bullion and sealed shipments as separately identified lots alongside it. Add their dimensions to the shared load before calculating fit. Preserve each identity through capture and salvage. Only exchange should credit the purse, and only a deposit should credit the bank. No extra market rows are needed.

## Reproduce the checks

The targeted tests, capture replay, `make` and `make test` passed on macOS ARM64. The browser reload test requires a separate target and was not run.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 180 go test -count=1 -v ./internal/economy ./internal/npc ./internal/game -run 'TestPacking|TestManifest|TestRegularGoods|TestShortage|TestBestLoad|TestCargo|TestSiege|TestTraderReplay|TestMerchant|TestBudgetVoyage|TestProvision|TestHomePort|TestLogGroups|TestPlainWording|TestIndependentTradingVoyage|TestPrizeSaleBefore'
CAPTURE_ONLY=career-hold CAPTURE_DIR="$PWD/hold-shots" timeout 180 go test -count=1 -tags capture -v ./internal/game
timeout 180 make
timeout 1300 make test
```

The capture command writes eight PNGs and a fresh copy of the trial into the selected directory. [Game tests](../../../internal/game/cargo_test.go) also load the checked-in trial. [Packing tests](../../../internal/economy/manifest_test.go) check every pair of goods across starting quantities from zero through twenty.
