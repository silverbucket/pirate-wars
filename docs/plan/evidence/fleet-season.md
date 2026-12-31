# Who will wait at Needle Rock?

**31 December 2026.** At Red Bluff, the shipwright wants 8g for repairing Unicorn. She can carry twice what your sloop can, but you have twelve hands between the two ships. Should you sell her, command her or send her ahead with the rum?

Run `make play-fleet-season` and press **Y**. Each launch opens a temporary copy of [the same morning at Red Bluff](fleet-season.sav).

**Stop rule.** Before you pay, try to tell which ship will reach Needle Rock first. Move hands between the ships and watch the estimate. Stop if the order changes the quoted time without a change of course, crew, load or wind. Stop the season if cargo, money or hands go missing, or if a ship misses the 90-day cutoff.

## Council review

| Reviewer | Round 1 | Round 2 |
| --- | ---: | ---: |
| Astra | 8.5/10 | 9/10 |
| Opus | 8/10 | 9/10 |

**Consensus in round 2 at `15ff397d`.** Opus independently replayed all seven seasons and matched every figure. Astra caught a shallow harbour where the flagship could only anchor offshore. Opus spotted two ways to lose the estimate and an unnecessary wait in the manual instructions. [The final checks](#final-checks) show the follow-up fixes.

Both reviewers checked the first 17 frames at `15df0fb3`. Astra replayed all five orders and caught a 51-second wait, an arrival message that sent us back to our own port and a forecast hidden under the pointer. Opus tried selling the old sloop, found that sailing in company hid the forecast and asked how the estimates compared with actual arrivals. [Round 2](#round-2--what-would-you-sell) adds both ways to put all twelve hands on the brig and follows the wait through to docking.

## Before the trial

We knew that four hands gave Unicorn 62% speed. We had to send her away to learn how long the passage might take.

![After loading the rum the captain could see the crew split and the destination.](fleet-season/before-four.webp)

![The old estimate after dispatch averaged all winds and put Unicorn about four weeks away.](fleet-season/before-sent.webp)

## Round 1 · Who gets the extra hand?

The forecast is now on the ships while the shipwright waits for an answer. The navigator plots the flagship’s course. The brig takes her own route. Both use the wind blowing right now, and both round up to whole days. The gap compares those rounded estimates. Traffic and a change of wind can move either arrival.

![The captain can compare the crossing before paying for repairs.](fleet-season/offer.webp)

Press **R** to settle the 8g repair bill, then **H** to put the eight barrels of rum beside the twelve bolts of cloth. We have 42g left and all twenty units of cargo are on Unicorn. With the wind we have now, the sloop could reach Needle Rock in 32 days and the brig in 73. We might wait 41 days with an empty hold.

![The two crews predict their passages under the same wind.](fleet-season/four.webp)

Press **→** three times. The sloop now has five hands and Unicorn has seven. Our forecast wait falls to 13 days. Look at how many hands the sloop can still put on the sails before giving the order.

![Seven hands on Unicorn bring the estimated arrivals closer.](fleet-season/seven.webp)

Move one more hand. Unicorn could now beat us by two days. Our sloop is at half speed. Press **←** to take a hand back.

![The eighth hand puts Unicorn ahead of the sloop.](fleet-season/eight.webp)

On a fresh run, try **Y**, **R**, **H**, **O**. Gladwin speeds up the brig, but nobody on the sloop can plot this crossing for us. We only see Unicorn’s estimate. Press **O** again to recall him. The seven timed runs all kept Gladwin on the flagship.

![Gladwin takes command and the flagship loses her forecast.](fleet-season/alone.webp)

## Round 2 · What would you sell?

**Try the brig with all twelve hands.** From **Y**, press **C**, **G**. The brig now holds both cargoes. The old sloop is empty. Press **X** once to see the 52g offer. Press **X** again to accept it. You’ll sail with 94g for trade, all twelve hands and room for twenty more crates.

![The shipwright offers 52g for the old sloop after the captain takes command of Unicorn.](fleet-season/sell-sloop.webp)

Try the same **C**, **G** from a fresh start. Instead of selling, press **←** four times and **Enter**. You sail just as fast but leave a second hull at home. If asked about her, choose **Keep her**.

![Twelve hands on the brig leave the sloop safely berthed.](fleet-season/twelve.webp)

**Try sending her from your line.** Press **Y**, **R**, **H**, **W**. The first build lost both estimates here. The current build predicts what happens if the ships split up. The flagship can sail at its own pace once Unicorn leaves.

![In round one the time disappeared when she joined the line.](fleet-season/r1-company.webp)

![With the ships still together, the crew forecasts the result of separating them.](fleet-season/company.webp)

**Try the pointer.** Click **Send to Needle Rock** and leave the pointer where it is. The original warning covered the result. Now the same 73-day estimate stays visible.

![The first round reported that she was already sailing there.](fleet-season/r1-hover.webp)

![The confirmation remains visible after a click.](fleet-season/hover.webp)

## Sail the same season

Restart for each order. Press **Y** and choose one.

* **Sell.** Press **G** to fill the sloop. Press **X** twice. The yard takes 8g out of its 78g bid. All twelve hands and 120g sail with you.
* **Command.** Press **C**, **G**. Press **Enter** to leave four hands at home. For twelve hands on the brig, press **←** four times then **Enter** to keep the sloop, or **X** twice immediately after **G** to sell her. If asked what to do with her, choose **Keep her**.
* **Send Unicorn.** Press **R**, **H**. Leave four hands aboard her, or tap **→** three times for seven hands or four times for eight. Press **T**, then **Enter**. The brig sails for Needle Rock carrying both goods. Her crew will wait there for you to sell them.

![The sale leaves 120g and no room for another crate.](fleet-season/sale.webp)

![The brig has twenty spaces left after taking the rum.](fleet-season/command.webp)

![With four hands the order still quotes 73 days at departure.](fleet-season/sent.webp)

1. From the sea, press **Enter** to visit Red Bluff, then **Esc**. Press **M**, **N** to sail to the marked Needle Rock. Press **Space** whenever paused at sea. **R** speeds up a plotted passage.
2. If you sent Unicorn, press **Y** at Needle Rock. If she’s still sailing, close the fleet view with **Enter**. Stay outside with sails furled (**3**) and the clock running. Press **8** to speed up the wait. Once she docks, press **Y**, **G**, **Enter** to take her cargo. Leave her there.
3. Press **Enter**, **M** to visit the merchant. Select rum and press **A**, **V** to sell all eight barrels for 48g. Keep the cloth. Select timber, press **1** and then **→** three times. Buy four bundles with **B** for 8g.
4. Press **Esc** twice, then **M**. Click Red Bluff on the chart and press **N**. Once home, press **Enter**, **M**. Select timber and press **A**, **V**. Repeat for cloth. The merchant pays 12g and 96g respectively.
5. **Stop after the last sale.** Press **Esc** twice, pause with **Space** if still sailing, and press **G** for the log. Note the sale date and your purse. If you got home before 1 May, set aside 6g for payday when comparing your result with the table. Only the automated replay waits until 3 June, exactly 720 ticks at eight per day.

### Arriving first

The first build of the forecast told us to meet Unicorn at Needle Rock while we were already there. Leaving the dock open would stop the clock indefinitely.

![The first build repeated the destination even after we reached it.](fleet-season/before-wait.webp)

![In round one the crew explained where to wait. The remaining estimate changes with the wind.](fleet-season/end-arrival.webp)

In the second round we waited at eight times normal speed. The same 205 ticks took about 6.4 seconds of uninterrupted play. The crew still eats and draws wages while you wait. Nearby fighting and pursuit can prevent fast travel. Unicorn’s arrival returns you to normal speed.

![The crew explains how to speed up the wait outside the port.](fleet-season/r2-arrival.webp)

![The sloop sits still with sails furled at eight times normal speed.](fleet-season/fast.webp)

![The arrival banner directs us to our ships and time returns to normal.](fleet-season/docked.webp)

### Did the forecast hold?

The first two columns of times show the sloop followed by Unicorn. Each ship’s crossing rounds up to the next whole day. The last column uses exact ticks so you can see the two-tick wait even though both passages round to 51 days.

| Hands sent | Forecast days | Actual days | Forecast gap | Actual gap |
| ---: | --- | --- | --- | --- |
| 4 | 32 / 73 | 30 / 56 | We wait 41 days | We waited 25.625 days |
| 7 | 51 / 64 | 51 / 51 | We wait 13 days | We waited 0.25 day |
| 8 | 63 / 61 | 56 / 49 | She leads by 2 days | She led by 6.375 days |

Changing wind shortened the brig’s crossing in all three runs. The departure forecast put the ships in the right order but overstated our waits by about 15 and 13 days. The ships reached Needle Rock at ticks 239 and 444, 401 and 403, and 442 and 391, measured from departure.

## What we actually earned

One round trip from the same morning on 3 March, with identical cargo and no second run. After the last sale each captain waited outside Red Bluff until 3 June. Across the whole season each crew drew food three times and got paid once. Timings are elapsed ticks so the shortest wait stays visible.

| Order | Flagship reached Needle Rock | Flagship waited | Back at Red Bluff | Free gold on 3 June | Other ship on 3 June |
| --- | ---: | ---: | ---: | ---: | --- |
| Sell Unicorn | 239 | 0 | 385 | 263g | None |
| Command with eight hands | 301 | 0 | 445 | 185g | Sloop at Red Bluff |
| Command with twelve hands | 267 | 0 | 415 | 185g | Sloop at Red Bluff |
| Command and sell the sloop | 267 | 0 | 415 | 237g | None |
| Send four hands | 239 | 205 | 525 | 185g | Unicorn at Needle Rock |
| Send seven hands | 401 | 2 | 524 | 185g | Unicorn at Needle Rock |
| Send eight hands | 442 | 0 | 607 | 185g | Unicorn at Needle Rock |

**The sloop finished first after we sold Unicorn.** This load fits the sloop. The brig’s twenty extra spaces earned nothing here. For 26g less cash at season’s end, you can command the brig and sell the sloop instead. Your empty sloop is also worth 52g if you leave her at Red Bluff and sell her on your return. If you sent Unicorn ahead, her 78g yard value stays tied up at Needle Rock until you meet her there.

**Bringing the last four hands aboard saved 30 ticks on the round trip.** Once you take command, the navigator estimates 42 days outward with eight hands and 36 with twelve. These are flagship estimates after switching. The paired forecasts before payment describe sending Unicorn independently.

![Selling the sloop left 237g after payday and a forty-space hold.](fleet-season/end-sell-sloop.webp)

**Every choice left 315g in cash plus nominal hull value.** The sloop is worth 52g and Unicorn 78g in this trial. A second hull gives you options but ties up money, and where you leave her matters. The sale values assume the same condition and no outstanding bills or debt.

**The shorter wait saved one tick overall.** Seven hands cut the wait by 203 ticks, but the sloop took 162 more ticks outward and another 40 on the way back. Eight hands eliminated the wait and got us home last. The wind changed while the ships were sailing.

**All seven purses grew by 143g after the yard.** Selling the opening rum and cloth brought in 144g. Buying timber for 8g and selling it for 12g earned 4g. News paid 1g. The twelve hands drew a total of 6g on 1 May. The common galley used three of four existing rations. We bought no food. The 143g includes liquidating opening stock, so it cannot repeat on an empty ship.

![Selling put 263g in the purse after payday.](fleet-season/end-sell.webp)

![Commanding the brig left 185g, one ration and a forty-space hold.](fleet-season/end-command.webp)

![The four-hand log shows the rum sale, timber purchase, wages, news and two final sales.](fleet-season/end-four.webp)

![The seven-hand crew is still at Needle Rock at season’s end.](fleet-season/end-seven.webp)

![The sloop made it home with four hands aboard in the final run.](fleet-season/end-eight.webp)

## Final checks

On a fresh run press **Y**, **C**, **G**, then **←** four times. The forecast for Unicorn stays on screen as the last hand comes aboard. We gain six days on the estimate for the outward leg.

![The navigator predicts 36 days with all twelve hands aboard. The berthed sloop has no sailing time.](fleet-season/final-twelve.webp)

Restart and press **Y**, **R**, **H**, **T**, **T**. The second keypress leaves the existing order and its estimate in place.

![Unicorn still has one order to Needle Rock with a 73-day estimate.](fleet-season/repeat.webp)

The desktop tool also stages a frigate with 64 hands in the fleet after **Y**, **R**, **H**, **W**. This separate check uses the same shallow destination. We can still send the brig, but our frigate must anchor offshore and cannot collect her cargo at the quay. To meet her, mark a working deepwater quay before dispatch.

![The frigate’s crew warns that the quay is out of reach. Unicorn can still sail there in an estimated 73 days.](fleet-season/offshore.webp)

## Reproduce the comparison

The [original Red Bluff trial](career-fleet.sav) has a novice navigator. This separate trial gives Gladwin one experience point to plot ports. Its four legacy rations sit outside the hold. The captured trader, light traffic, existing goods and known prices make this a controlled example. There is no evidence here about repeated capture income, pirate losses or the best trade in a busy career. [The larger load](brig-freight.md) tests the brig’s extra space.

The build, full test suite, seven opt-in replays and 21 desktop captures passed in round 2 on top of `fc218f8f`. After the final fixes, the build, full suite, seven replays and 23 desktop captures passed again. The regular suite keeps the steady-wind forecast, dispatch and reload checks. Set the frame directory to run the longer comparison.

Run these from the repository root on a desktop. The first command group replays live orders, market purchases and world ticks. The last command opens the desktop capture tool and renders the decisions and saved arrivals.

```sh
export FLEET_SEASON_FRAMES="$PWD/dist/season/frames"
mkdir -p "$FLEET_SEASON_FRAMES"
timeout 180 go test ./internal/game -count=1 -v -run '^Test(FleetSeason|SendPrizeToChartMark)$'
CAPTURE_DIR="$PWD/dist/season/screens" CAPTURE_ONLY=fleet-season timeout 220 go test -tags capture -count=1 ./internal/game
```

**Feedback.** Which ship did you expect to wait before you paid? How many hands did you send? Note the estimate, the actual arrival dates and anything you could do with the time saved. A screenshot of **Y** at departure and **G** after the last sale gives us enough to compare your run.

**Next order.** Let the captain authorize one sale at a marked port while the flagship trades elsewhere. Compare it with the manual rendezvous. Preserve plain **T**, the separate hired trading sloop and offshore boat trips. Hold owns cargo accounting, Crew owns feeding and pay, and Blockade owns encounter risk. This trial adds no save fields.
