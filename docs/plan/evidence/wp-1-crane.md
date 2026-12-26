# Silas Crane turns for your cargo

26 December 2026, WP-1 on top of `a46a9c6`. Scripted play with the browser build.

## Try it in three minutes

Drop [this staged career](wp-1-crane.sav) on the desktop title screen. Open Captains with **R**, select **Salvodor Ripley** and press **Enter**. The save places two sloops five tiles apart on chart seed 2. You have seven rum and five cloth, sails furled and a following wind.

1. Press **Space**. Look for the red line and the hook. Time stops as Crane turns.
2. Press **Space** again without setting sail. Give him about four seconds to come alongside.
3. Click **Run**, press **1** for full sail and **Space** to resume. Keep heading west. In about 16 seconds the hook turns away and you still have 12 units.
4. Import a fresh copy for each other choice. **G** hands over six rum. **F** opens the voyage duel. Try running with sails furled to see what happens when he catches you.

## Observations

The warning interrupted the crossing. Clicking Run and sailing west kept the entire load. After payment the lookout identified Crane as laden. Reloading preserved his cargo band and our six remaining units. Fight opened a paused sloop duel with the ships facing each other. No human playtest yet. Whether the turn reads clearly on a crowded crossing remains open.

![First turn](wp-1-warning.webp)
![Terms alongside](wp-1-toll.webp)
![Clear with the full load](wp-1-free.webp)
![Crane carries the six rum](wp-1-paid.webp)
![Defending the cargo](wp-1-duel.webp)

## Checks

`make`, `make test` and `make test-web` passed. Run `TRAFFIC_TIMING=1 go test . -run 'TestPirate|TestTrafficTickBudget' -v` for focused checks including swapped loads, the first tick at 64×, broken sight, repeated contact, combat and voyage replay. On macOS the 95th percentile was 66.75 µs across 6,400 ticks with Crane present. The older trader replay removes his hull to preserve its pre-pirate reference sequence.

A shorter head start let Crane catch a full-sail sloop even with the wind behind it. Eight ticks until he can catch you again gave a working escape on this crossing. This is one wind and starting position. Trader cargo transfer and the effect on markets belong to WP-2.
