# Six cloth for Windward

26 December 2026, WP-2 on top of `25b917d`. Scripted browser play and Go tests.

## Try it in two minutes

Drop [the staged crossing](wp-2-crossing.sav) on the desktop title screen. Press **R**, select **Salvodor Ripley** and press **Enter**. This seed 2 career puts you alongside Silas Crane with two traders on the chart. The demand has just begun.

* Press **Space** and wait two seconds. Look at the hook pennant and press **G**. The log names the trader, the three cloth taken and the three still bound for Windward.
* Quit and reopen the game. At the title press **R**. Select only the imported **Salvodor Ripley** test career and press **X** twice to delete that copy and its checkpoints. Drop the original file on the Captains screen again, select the imported captain and press **Enter**. In Examine, **H** cycles targets. Press **X** to return to the sea first. While paused, click **Fight pirate** or press **H**. You enter a defensive duel. The trader gets away with all six.

![Examine controls](wp-2-examine.webp)
![A chance to intervene](wp-2-signal.webp)
![Crane turns for home with a light load](wp-2-split.webp)
![What Windward will receive](wp-2-log.webp)
![Taking the trader's side](wp-2-rescue.webp)

## Checks

* The browser run showed both outcomes above using keys and the mouse. No human playtest yet. In particular, the time to intervene from under sail still needs human feedback.
* `TestRobberyDelivery` reloads one tick before settlement and follows both ships to their buyers. Each market gains exactly three cloth. The test holds market days fixed to isolate delivery. `TestRobberyReplay` reverses ship order and compares eight ordinary ticks with a 64× burst for a yield and a refusal.
* `RAID_YEAR=1 go test . -run TestNaturalRaids -v` advances traffic and markets with the captain ashore for 12 months each on seeds 1–12. Across 34,560 ticks, Crane signalled 100 times and fought 63 times. He took cargo 43 times, including victories after a refusal. He sold 41 hauls. Two were still aboard when their year ended.
* On seed 42 the 95th percentile across 6,400 ticks in 64-tick bursts was 68 µs on macOS and 200 µs in Chromium with WebAssembly. Both passed `TestTrafficTickBudget`. The standalone browser test harness reported a resize callback after the Go test exited. The packaged game and reload check ran separately.

Only eyewitnesses close enough to identify both ships see the result in their own log. Carrying a report between ports belongs to WP-3.
