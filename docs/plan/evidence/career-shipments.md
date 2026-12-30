# CF-6 · A merchant worth chasing

[The last three crates](career-merchant-hunt.md) adds two playable Coral Gate crossings and a merchant manifest under the spyglass. See [the illustrated council report](merchant-hunt-report.md) for before and after screens and the seven replay outcomes.

**First crossing, 29 December 2026.** Demand a toll from a merchant with two paying lots and a sealed consignment. With only three spaces free, choose what to carry. After boarding, take any part of the load and decide separately whether to keep the ship. Repeat by sinking her.

**Stop rule.** Revise the crossing if the choice is invisible before settlement, if a toll or wreck gives the whole manifest, if changing ships or reloading duplicates a crate, if taking bullion pays cash, or if the port receives anything the merchant lost.

**Status, 30 December 2026.** The interception and fleet transfers are playable with the eight regular goods and shared hold from `d9d62f2`. The owner liked Crew & cargo but found the separate Send and Selected controls confusing. Clicking a ship now opens the two-ship screen directly. The quick move names both ships and shows the new crew counts before confirmation. The integration thread owns the shared plan index.

## Try a full flagship and three other ships

Open [the convoy](cf-6-convoy.sav). Kestrel and Marigold sail with you. Swallow lies at Moon Key.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 go run . -trial docs/plan/evidence/cf-6-convoy.sav
```

### Put hands on a new ship

1. Open **Your ships** with **Y**, then click **All ships**. Look for the eight hands the flagship can spare. Click anywhere on Kestrel’s row. This opens **Crew & cargo** without moving anyone.
2. Click **Move 8 hands from your flagship to Kestrel**. Check both new counts on the crew row. The flagship keeps a full watch. Use the arrows to adjust the split or move cargo. Click **Confirm** to finish or **Cancel** to discard everything.
3. For a fleet-wide split, open **All ships** and click **Balance crew**. Check each change before you click **Apply changes**. **Reset crew** keeps the cargo plan. A distant ship stays visible but cannot take part.
4. After a capture, **Your ships** opens on the new prize. The **Add crew** button names the prize. Click it to gather spare hands from across the fleet. Review where they come from, then apply or cancel. During an interception, return to the loot screen to confirm everything together.

![The new prize can draw spare hands from the fleet.](cf-6-ships.webp)
![All ships shows who can spare crew and who could use them.](cf-6-watches.webp)
![The quick move names both ships and the number of hands.](cf-6-refill.webp)
![Both counts change before confirmation.](cf-6-move.webp)
![The captain can review the whole fleet before applying changes.](cf-6-send.webp)
![Two fit hands move between escorts alongside the cargo.](cf-6-crew.webp)
![Balancing the three local ships leaves the distant crew alone.](cf-6-balanced.webp)

### Divide the loot

1. Press **H**, **D**, **C**. Your flagship has no room. Use **Q / E** or the arrows beside the ship name to change the receiving ship. Send an ammunition crate to Kestrel, then silver and cloth to Marigold.
2. Click **All ships** to see all four holds with the split applied. Click a ship to choose her loot. Use **Previous** and **Next** for larger fleets. Try clicking Swallow. She can only receive cargo once you meet her.
3. With Marigold on the right, press **M** for Crew & cargo. Select Kestrel on the left with **D**. Move an ammunition crate to Marigold. The arrows move goods already aboard. The incoming loot has reserved its own space. **Enter** returns to the merchant. **R** resets the entire plan, including any decision to keep the hull. **Enter** on Leave / Take confirms everything together.
4. After the receipt, open **Your ships** with **Y**, then **M**. Use **A / D** for the left ship and **Q / E** for the right. Move goods between the escorts. **Escape** cancels this transfer. **Enter** commits it. Use the existing ship orders for repairs and command.

![Kestrel takes powder while Marigold takes cloth and silver.](cf-6-convoy.webp)
![The list includes projected contents and the ship at Moon Key.](cf-6-roster.webp)
![Cloth moves directly between two escorts.](cf-6-holds.webp)

## Try it in under five minutes

From the repository root, open [the silver crossing](cf-6-silver.sav) in the game's isolated trial mode.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 go run . -trial docs/plan/evidence/cf-6-silver.sav
```

1. Hail Ada Bell with **H**. She carries six cloth, two ammunition crates and one case of silver. You have room for three. Press **D** to demand a toll and **C** to choose.
2. Use **↑ ↓** or the row numbers to select cargo. Press **→** to take one ammunition crate, click the right arrow by the silver, then press **2** and **→** for cloth. Try giving one back with **←** and taking it again. **R** resets the split. **Enter** confirms it. Confirming with nothing on the right grants safe passage.
3. Continue with **Enter**, dock with **Enter** and open the merchant with **M**. Check the purse, then press **E** to sell the bars. Try pressing it again.
4. Open [the boarding result](cf-6-board.sav). Try taking two cloth and the gold. Move the brig to **Take** as well. **Enter** puts three crates on your flagship and leaves six aboard your new prize. Replay and take just the brig to keep all nine aboard her, or leave her and take more than half the cargo.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 go run . -trial docs/plan/evidence/cf-6-board.sav
```

**What to judge.** Would you chase a particular cargo? With three spaces left, what tempted you to leave cloth behind? Can you tell what sinking the brig costs you?

![Ada shows the freight and the bars before the demand.](cf-6-hail.webp)
![Two of the three free spaces are spoken for.](cf-6-choose.webp)
![Two cloth and the gold go to the flagship. The brig joins the fleet with six crates.](cf-6-board.webp)

## What happened

**Desktop control replay.** The capture runner opened the three saves and drove the game through keyboard actions and pointer taps. These are staged crossings. The boarding fixture substitutes the combat outcome after a refusal. I inspected the rendered frames. Ada offers four crates. The hold starts at 17/20 and previews 19/20 with powder and silver selected. Gold on the bar marks existing cargo and green marks the selection. Taking one of each left Ada five cloth and one ammunition crate. The merchant showed 50g and a full hold until the silver sold. Then the offer disappeared, the hold showed 19/20 and the purse showed 66g. The bank stayed empty.

On the brig I took three cloth, put one back, then selected the gold and the ship. The preview showed three crates moving and six staying aboard. Tests also filled the hold, returned one crate at a time by key and click, reloaded a pending split with the brig selected, and kept a fully loaded prize at surrender with no room on the flagship. A fresh demand requires space on at least one ship in reach.

The convoy replay used a pointer tap to select Kestrel and keys to split the loot. The list showed 20/20 on the flagship, 11/40 on Kestrel and 2/20 on Marigold. Swallow was visible and unavailable. I moved one stolen ammunition crate from Kestrel to Marigold, confirmed the toll, opened Your ships and previewed moving one cloth between the escorts. Kestrel showed 9/40 and Marigold 4/20. The silver was still on Marigold. Tests also reloaded pending moves from disk, selected a ship on page two in an eight-ship fleet, checked the shared toll limit and rejected forged transfers to a distant ship or a second copy of the seal.

The desktop replay then cancelled the cloth move. I used the pointer to open All ships and click Kestrel. The two ships still had sixteen hands and one hand. The quick move named both ships and offered eight hands. Clicking it showed the flagship going from sixteen to eight and Kestrel from one to nine. All ships showed both changes and the direction of the move. I opened Marigold, changed the left ship to Kestrel and clicked the crew arrow twice. Kestrel had seven hands and Marigold had three in the preview. Balance crew previewed five, nine and four hands across the three ships. Swallow kept her lone hand. A test with a staged boarding result reserved a hand for the new prize and balanced her crew once she joined the fleet. One test reversed the two ships, then moved the flagship’s spare crew to Kestrel. Marigold kept both her spare hands. Other tests checked a capstan, an uncrewed ship in port, sick and wounded hands, a remote-only fleet, cancellation, and a disk reload with crew and stolen powder moving between escorts.

![Silver occupies one space at the quay.](cf-6-sell.webp)
![The silver has left the hold and the purse has gained 16g.](cf-6-paid.webp)

**Eight goods, 30 December 2026, `9e15ff4`.** I replayed the same three trial saves after the hold changed. In a separate staged shot I added one of each regular good to Kestrel. Moving timber and medicine to Marigold changed the two holds from 19/40 and 3/20 to 16/40 and 6/20. Marigold kept the silver. A test with only three spaces free rejected a second timber bundle, accepted a medicine case alongside the first bundle and took silver after making room. The pending split survived a save and reload.

![Kestrel carries every kind of regular cargo.](cf-6-freight.webp)
![Marigold takes the timber and medicine in three spaces.](cf-6-bulk.webp)

**Scripted evidence.** On wide sea seed 1 over twelve months, 513 loaded departures included 297 with two ordinary goods and 39 with a private parcel. These replace the three-good prototype counts of 343, 54 and 32. Those categories can overlap. In 120 controlled voyages with a surplus and a reported shortage, all loaded two ordinary goods. Five carried silver, six gold and six wine. Tests counted both source debits, what the next departing merchant saw and exactly what landed after a robbery. They also checked an oversized order, release, reload before and after transfer, duplicate seals, customs seizure, prize transfers, changing command and salvage. Solo captains still use their original controls for single-lot claims. With another ship in reach, even a single lot can be divided. Coral Gate still fell with three powder and held with six after escort or a player sale.

The first full run caught a changed traffic replay. Extra purchases change market stocks and later routes. The updated 640-tick check includes the extra lot and seal alongside the original navigation, market and random stream data. Two runs agreed on all five blocks before the expected values were updated. On the staged chase, buying three provisions after returning to port cost 19g instead of 18g. The test now checks the quote and confirms the captain keeps 47g after wages, the cloth sale, repairs and provisions.

The targeted tests, desktop captures, `make` and `make test` passed on macOS, including the old career and battle saves. After rebasing onto `efa64d2`, all 19 desktop captures matched the earlier run byte for byte. The full run reported 938 passing tests and eight skips, including optional trials and the separate browser check.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 240 go test ./internal/npc ./internal/game -run 'TestPrizeSaleBeforeAndAfterEscape|TestShipment|TestScene|TestCrew|TestFleet|TestShips|TestTakeABigger|TestManifest|TestTraderReplay|TestSiege|TestMerchantNeedsCover|TestReliefOnTheWater|TestDemand|TestSloopRaid|TestRobbery' -count=1 -v
CAPTURE_ONLY=cf-6 CAPTURE_DIR=/tmp/pw-cf6 timeout 180 go test -tags capture -count=1 -v ./internal/game
make
make test
```

To regenerate the three saves, set `SHIPMENT_SAVE`, `BOARDING_SAVE` and `CONVOY_SAVE` to absolute output paths for the targeted tests. Open the new files as trials before replacing these fixtures.

## Integration and limits

- **Trade.** Opening ships keep their original cargo. After arrival the existing roaming draw still chooses among paying routes. A lead lot must clear 3g per unit. A second lot needs 1g per unit on the same dated forecast and must fit the remaining freight allowance. Both skip short stock and goods just delivered. The lead lot stays large enough to cover a toll. A separate deterministic draw offers a private shipment on about one in eight runs with at least four lead crates and room in the hull. Private consignments originate outside ordinary market stock and leave circulation on delivery.
- **Interception.** The glass can spot a mixed load or a seal. A toll allows half rounded down. After boarding or surrender the full mixed load is available. The quick crew share, independent sloop raids and NPC robberies still draw from the lead lot. A wreck uses the existing quarter or eighth share across the load. Wine floats and counts toward that share. Bars sink. The trial allows one guarded parcel per hull, using one space. Silver pays 16g and gold 28g. The named wine buyer pays 18g and other merchants pay 6g. These are trial bids. There is no deadline or new market commodity.
- **Saves.** Optional fields are `npc.Passage.Extra`, `npc.Passage.Parcel`, `voyageSave.Parcel`, `prizeShip.Parcel`, `lostCargo.Parcel`, `scene.Order` and `scene.TakeHull`. The split stays pending until confirmation. The seal uses the original ship ID and shipment number. Duplicate custody is rejected. Existing `Good` and `Amount` remain the lead lot. No format bump. The new scene kinds are `merchantToll` and `fleetCargo`. The optional `cargoPlan` fields on a scene store the ship selections, fleet orders keyed by ship ID and the moves to replay against existing cargo. The empty ID means the flagship.
- **Crew.** The optional `scene.Crew` map records proposed headcounts by escort ID. Flagship hands are the remainder after accounting for mission crews, other ships, sick and wounded hands. The quick move uses only spare hands on the two ships shown. Add crew gathers hands above a full sailing watch across the ships in reach, drawing on escorts first. Balance shares shortages in proportion to sailing watches and skips empty ships in port. A newly captured ship still gets her initial crew from the flagship. The next screen opens on her. The crew lane can change the watch and berth rules through the existing hull and capstan functions. Named heroes keep their assignments.
- **Fleet.** Use `alongside` for eligibility, including ships berthed here. The list covers the flagship and owned prize ships. Independently dispatched mission sloops, quick crew shares, wreck salvage and direct sales retain their existing handling. Bring an escort’s seal to the flagship to exchange it in port. The trial keeps the existing bulk transfer shortcuts on Your ships.
- **Hold and goods.** `economy.Manifest` stores regular cargo on merchants, prizes and wrecks. `CargoHold.Total` counts items and `Used` accounts for weight and bulk. The fleet reserves both dimensions for incoming loot. One seal takes one space and stays outside the regular registry. Existing bulk transfers move it first if there is room. At the merchant the sale offer occupies the local production summary row while the seal is aboard.
- **Buyers and siege.** The new crossings count the powder Lark actually delivers from her second lot. The fort checks market stock at dawn. The buyer comparison and ordinary voyage routes are unchanged. Use `Npc.Manifest()[good]` to count secondary freight and `LoadSize()` for aggregate load.
- **Next playable step.** Watch a first-time captain try both crossings without coaching. Check whether they can explain what the crew will eat, how much powder will arrive and why the flag changed. Test a second buyer for the remaining silver before revisiting the one-seal limit and bids.
