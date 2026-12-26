# A merchant five tiles away

26 December 2026. ES-1 working tree against `782b576`. Automated Go and Chromium runs.

## Try in two minutes

Drop [the opening career](es-1-opening.sav) on the desktop title screen, then continue it. Press **X** and **Right** to pick the Dutch merchant south of you. Press **Esc**, then **M**. Click open water across a boundary and watch the highlighted zone change. **N** sets sail for the waypoint.

The save comes from seed 3 after 60 ticks at full sail. No ships were repositioned. The spyglass identified the second merchant five tiles away, bound for Gull Point. The simulation recorded five rum aboard. Clicking in the trade lanes put a waypoint on the chart. From a fresh title, **B** then **O** opened the harbour battle at Old Lantern.

![The second merchant in the spyglass](es-1-ship.webp)
![A waypoint in the trade lanes](es-1-plot.webp)
![Harbour battle at Old Lantern](es-1-battle.webp)

## Checks

Seeds 0 through 99 each had 16 connected ports, at least two other industries among reachable markets, and 56 traders on distinct ocean tiles clear of the flagship. Every tenth seed was generated again without the cache and reloaded. Other tests exercise single-channel rejection, all eight winds on the fallback, the 20,000-candidate bound, stock conservation, chart edges and zone ties. The 640-tick traffic recording now starts on chart 3.

Chart 2 stays with [Classic](https://github.com/silverbucket/pirate-wars/releases/tag/Classic). Chart 3 saves the resolved terrain seed and opening berth, so travelling and reloading cannot move the boundaries. Tests check that opening or importing a Classic save leaves it intact. The Classic archives passed ZIP checks. Windows launch and human play remain unchecked.
