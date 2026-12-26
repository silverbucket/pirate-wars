# One tick from an ally

26 December 2026, WP-6 on top of `acb0ef3`. Scripted play in Chromium with keyboard and mouse, plus Go simulation. No human playtest yet.

## Try it in two minutes

Drop [the staged career](wp-6-escort.sav) on the desktop title screen. Press **R**, select **Storm Oiltown** and press **Enter**. The fixture places you north of Needle Rock on seed 42. It sets Spanish standing to +60 and starts Crane’s pursuit on the last tick of August.

1. Stay paused. You have 12 rum. The red hook belongs to Silas Crane. Needle Rock is English and its Dutch treaty gives you no cover.
2. Click **Resume**. On 1 September England switches to Spain. Watch for the green anchor and the escort message. Crane turns northeast. Your hold still reads 12/20.
3. Press **Space** to pause, then **G**. The log names the English navy. The 6g went to wages.

![Crane closing in August](wp-6-crane.webp)
![The English patrol drives him off](wp-6-escort.webp)
![The September log](wp-6-log.webp)

To sail in under escort, close the log, raise half sail with **W** and resume with **Space** if paused. Hold the starting southerly course. At Needle Rock press **3** to furl, **Enter** to dock and **F** for Flags. I saw Spain at +60 and England at zero. The English harbour still offered cover within nine tiles.

![Sailing south under escort](wp-6-berth.webp)
![The treaty and offer of protection](wp-6-flags.webp)

## What changed in ordinary traffic

A ten-year run on each of seeds 1–12 and 42 advanced 374,400 ticks with the player ashore. I counted 94 periods with a patrol at sea and 3,571 ticks escorting traders. The longest deployment lasted 174 ticks. No patrol grounded, overlapped Crane or a merchant, exceeded the station limit or escorted a foreign merchant outside the current alliance.

The retained test runs seed 6. A Dutch patrol escorted English shipping at Coral Gate on tick 780 and French shipping at Moon Key on tick 21,670. Neither encounter was staged. Other tests cover an intervention on the last signal tick, no interference in a duel, a hostile station, a reload during escort, blocked routes and a patrol delivering its own testimony after the merchant sinks.

Run `go test . -run 'TestNavy|TestNaval' -v`. The staged crossing isolates the treaty change. It does not measure how easily a new player learns where to seek help.
