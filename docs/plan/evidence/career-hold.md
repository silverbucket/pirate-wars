# CF-5 and CF-6 · Packing at the quay

**First slice playable, 29 December 2026.** Build `e27aada` on Coral Gate `e153214`. Both [trials](../11-changing-flags.md) are still building. This is scripted desktop play. The owner has yet to try this slice.

**Stop rule.** Revise the slice if the preview differs from the purchase, a transfer can overfill either ship or lose cargo, or an old career changes its cargo or Coral Gate powder count. Leave consumption, hull changes and mixed trader itineraries with their respective lanes.

## Try it at Santa Luz

From the repository root, open the [trial save](career-hold.sav). Trial saves are discarded on exit.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 go run . -trial docs/plan/evidence/career-hold.sav
```

1. Press **Enter**, then **M**. Your sloop carries five ammunition crates and five barrels of provisions. The trial started with 120g to let you compare purchases. You have 72g left.
2. Press **↓** four times to select timber, then **3** for Max. Brass shows the space in use. Green shows what the selected purchase will take. The **Fits** column ignores prices and local stock. Ten sugar fit, or five timber. Ten indigo fit, but you can afford only two.
3. Click **Buy ×5** on the timber row or press **B**. The lot costs 30g and fills the hold. Every buy button goes dark. Press **1**, then **V**, to sell one bundle for 5g. Press **D** to see dated reports from other ports, then **Esc** to return.
4. Press **S**, **O**, then **B** to open a warehouse for 4g. Store one bundle with **8**. You now have room for two timber, three medicine or four sugar. Load the timber again with **I**.

![The merchant previews five timber beside five barrels and five ammunition crates.](career-hold-market.webp)
![Fifteen pieces fill twenty spaces. Selling the timber would return the hold to half full.](career-hold-packed.webp)
![With three timber aboard, two timber or three medicine fit.](career-hold-warehouse.webp)

## What happened

- **Food voyage.** On the 30-port chart, seed 42, the script gave the first officer one XP for navigation. With 50g, it used harbour news to mark Heron Bay, bought five barrels for 15g and sailed from Santa Luz with normal traffic. After 105 ticks the buyer paid 37g. The purse reached 72g and all four crew rations remained. No payday fell on this leg. This checks an opening margin only. On the older 16-port chart, seed 42, each regular good had at least two producers and two consumers.
- **Transfers.** A separate staged sloop carried 13 provisions. The prize had four stolen timber and four stolen medicine. The **Take** preview offered three timber and one medicine. **G** brought exactly those four across, using the last seven spaces. **H** moved goods back. The two ships still had 21 pieces, eight stolen, across both reload checks.
- **Old careers.** The [Coral Gate save](cf-1-coral-gate.sav) opened with its three powder crates, purse, bank and original market stocks. Selling at tick 77 left 80g. With the merchant's delivery the French held at tick 160. Standing by left three of six crates and the English won. A separate round trip preserved all eight goods, stolen counts aboard and ashore, a sold-out medicine market and the siege. Old reports still showed just three goods after saving again.
- **Presentation.** The [capture replay](../../../internal/game/cargo_capture_test.go) used the game's key handlers and clicked the timber button through the overlay. At 1280×800 the eight rows and actions stayed visible, including the eight prices in a fresh report. The initial full-hold hint still suggested packing more medicine. It now previews the sale. The prize screen shows the transfer count on the button and lists the goods on hover.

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
- Use `BuyFromTown` and `SellToTown` for actual trade and on copies for previews. Each crate changes the next price. Use `GoodProvisions` and `GoodAmmunition` for future consumption. `GoodPowder` aliases ammunition, including its stock and siege deliveries.

## Integration and next play

**Saves.** [The voyage](../../../internal/game/voyage_save.go) writes `MarketGoods = 8`. Missing means three. Existing holds, prizes, warehouses and wrecks gain empty slots. Only ports gain starting stock for previously unknown goods. New saves preserve true zeroes. [Format 11](../../../internal/game/career_file.go) prevents older builds silently dropping five entries. Coordinate this single bump with the save lane if another branch has also advanced format 10.

**Other ports.** Keep the coordinator's first-crate quotes and separate sell-all totals. The [buyer table](../../../internal/game/buyers.go) needs `[economy.GoodCount]shipmentReport`, `cargoIcon(g)`, and `r.word.Goods()` for both comparisons and detail rows. [Fresh reports](../../../internal/npc/news.go) set `FullMarket`. Older reports omit unobserved goods. This build shows four port rows and eight 25-pixel goods rows. Reserve the same height with spacers for missing or unknown prices. The base branch's five-crate ranking is unchanged.

**Ports and ships.** [Freight](../../../internal/town/freight.go) rotates a second export and need through the five new goods by placement order. They start at high and low stock respectively, the rest at midpoint. Monthly turnover is up to 14 units, 36 for timber and three for indigo. All eight goods have rows. The proposed narrower local inventory and wartime demand remain to test. Captains can choose any observed good but take one kind per leg. The 640-tick traffic replay now covers all eight stocks and changed trade choices. Ship specifications are unchanged. Warehouses still hold five pieces.

**Next playable step.** Repeat the Heron Bay run after the crew and battle lanes agree how many meals and discharges a barrel and crate supply. They own partial use and migration of leftovers. Until then crew rations stay separate and firing costs no cargo. Compare the second sailing after wages, and fight once with the packed hold. The open-sea lane can then replace each trader's single lot with a manifest debited at departure and reduced on transfer or loss. Keep bullion and sealed shipments as separately identified lots alongside it. Add their dimensions to the shared load before calculating fit. Preserve each identity through capture and salvage. Only exchange should credit the purse, and only a deposit should credit the bank. No extra market rows are needed.

## Reproduce the checks

The targeted tests, capture replay, `make` and `make test` passed on macOS ARM64. The browser reload test requires a separate target and was not run.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 180 go test -count=1 -v ./internal/economy ./internal/npc ./internal/game -run 'TestPacking|TestManifest|TestRegularGoods|TestShortage|TestBestLoad|TestCargo|TestSiege|TestTraderReplay|TestMerchantRemembers|TestIndependentTradingVoyage|TestPrizeSaleBefore'
CAPTURE_ONLY=career-hold CAPTURE_DIR="$PWD/hold-shots" timeout 180 go test -count=1 -tags capture -v ./internal/game
timeout 180 make
timeout 1300 make test
```

The capture command writes five PNGs and a fresh copy of the trial into the selected directory. [Game tests](../../../internal/game/cargo_test.go) also load the checked-in trial. [Packing tests](../../../internal/economy/manifest_test.go) check every pair of goods across starting quantities from zero through twenty.
