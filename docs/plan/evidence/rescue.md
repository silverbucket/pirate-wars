# Eight months back to Old Lantern

26 December 2026. CA-4 against `393b816`. Automated Chromium play and Go tests.

## Try it in three minutes

Drop [Jasper's save](ca-4-rescue.sav) on the desktop title. Press **R**, select **Jasper Plaqard** and press **Enter**. This save starts in the defeat scene from the seed 8 battle practice voyage. The fixture supplies a sinking, 80g in the [strongbox](strongbox.md), eight rum and three powder.

1. Advance with **Enter** to *What it cost you*. Choose **3**, then click **Take sloop**. You lose 50g aboard. It is now November at Old Lantern. You have 20g, eight hands, a ration and 60% hull.
2. Leave with **Esc**. Open the chart with **M**. The wreck is beside your new berth. Close the chart and press **Enter** to recover two rum.
3. Press **Enter** again to dock, then **M**, **2**, **V** to sell both crates. Open **G**. Of 12g, the harbour took 3g. You have 29g aboard, 80g ashore and 57g of debt.

![The two replacement offers](ca-4-terms.webp)
![The most recent wreck at Old Lantern](ca-4-chart.webp)
![The sale and first debt payment](ca-4-paid.webp)

## What ran

Chromium reached those balances with keyboard and mouse. The first click at the new quay opened the merchant. Reloading at the end restored Jasper at Old Lantern with a 60% hull and no rum.

`RESCUE_SOAK=1 go test . -run '^TestRepeatedRescue$' -timeout 20m` covers 200 seeds for each of rocks, desertion, sinking, pirate capture, hostile court and ordinary surrender. We ran each subtest in a separate process. Each captain lost three ships starting each loss with no gold. All 3,600 recoveries reached an open port, restored a working sloop and round-tripped through save validation. Debt reached 60g, 120g and 120g. The regular suite samples two seeds per cause. The tests inject the cause, then run the actual time ashore and rescue. The pirate case uses a battle report until WP-1 supplies a hunter.

Other tests cover a paid court release, surrender with ransom, tending wounds, autosave after sinking, blocked berths, fractional repayments, repeated salvage and a [year ashore](year-ashore.md). No human playtest yet.

## Decisions

A hostile flag taking the ship triggers court. Existing patrol fines still work as before. A paid replacement costs the bare sloop price from 03 and includes the same hands and food as the loan. Rescuers tend open wounds before time passes. A following sloop rejoins at the rescue port. Other trading voyages continue. Only the latest wreck remains available. The log keeps the captor's name. Personal memories and roaming pirates come later in 06.
