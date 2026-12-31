# Who will wait at Needle Rock?

**31 December 2026.** At Red Bluff, the shipwright wants 8g for repairing Unicorn. She can carry twice what your sloop can, but you have twelve hands between the two ships. Should you sell her, command her or send her ahead with the rum?

Run `make play-fleet-season` and press **Y**. Each launch opens a temporary copy of [the same morning at Red Bluff](fleet-season.sav).

**Stop rule.** Before you pay, try to tell which ship will reach Needle Rock first. Move hands between the ships and watch the estimate. Stop if the order changes the quoted time without a change of course, crew, load or wind. Stop the season if cargo, money or hands go missing, or if a ship misses the 90-day cutoff.

## Council review

Round 1 is ready for Astra and Opus. The build, full test suite and focused checks passed on top of `fc218f8f`. I replayed the five orders through the game controls and inspected the desktop captures. The shipping threshold is 9/10 from each reviewer in the same round.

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

On a fresh run, try **Y**, **R**, **H**, **O**. Gladwin speeds up the brig, but nobody on the sloop can plot this crossing for us. We only see Unicorn’s estimate. Press **O** again to recall him. The five timed runs all kept Gladwin on the flagship.

![Gladwin takes command and the flagship loses her forecast.](fleet-season/alone.webp)

## Sail the same season

Restart for each order. Press **Y** and choose one.

* **Sell.** Press **G** to fill the sloop. Press **X** twice. The yard takes 8g out of its 78g bid. All twelve hands and 120g sail with you.
* **Command.** Press **C**, **G**, **Enter**. You’ve paid the yard, taken command and moved the rum over. Leave the sloop at Red Bluff. If asked what to do with her, choose **Keep her**.
* **Send Unicorn.** Press **R**, **H**. Leave four hands aboard her, or tap **→** three times for seven hands or four times for eight. Press **T**, then **Enter**. The brig sails for Needle Rock carrying both goods. Her crew will wait there for you to sell them.

![The sale leaves 120g and no room for another crate.](fleet-season/sale.webp)

![The brig has twenty spaces left after taking the rum.](fleet-season/command.webp)

![With four hands the order still quotes 73 days at departure.](fleet-season/sent.webp)

1. From the sea, press **Enter** to visit Red Bluff, then **Esc**. Press **M**, **N** to sail to the marked Needle Rock. Press **Space** whenever paused at sea. **R** speeds up a plotted passage.
2. If you sent Unicorn, press **Y** at Needle Rock. If she’s still sailing, close the fleet view with **Enter**. Stay outside with sails furled (**3**) and the clock running. Once she docks, press **Y**, **G**, **Enter** to take her cargo. Leave her there.
3. Press **Enter**, **M** to visit the merchant. Select rum and press **A**, **V** to sell all eight barrels for 48g. Keep the cloth. Select timber, press **1** and then **→** three times. Buy four bundles with **B** for 8g.
4. Press **Esc** twice, then **M**. Click Red Bluff on the chart and press **N**. Once home, press **Enter**, **M**. Select timber and press **A**, **V**. Repeat for cloth. The merchant pays 12g and 96g respectively.
5. Press **Esc** twice. Stay offshore with sails furled until 3 June. Press **G** at sea for the log. Note the date of the last sale as well as your purse. The scripted comparison stops at exactly 720 ticks, eight per day.

### Arriving first

The first build of the forecast told us to meet Unicorn at Needle Rock while we were already there. Leaving the dock open would stop the clock indefinitely.

![The first build repeated the destination even after we reached it.](fleet-season/before-wait.webp)

![The crew now explains where to wait. The remaining estimate changes with the wind.](fleet-season/end-arrival.webp)

## What we actually earned

One round trip from the same morning on 3 March, with identical cargo and no second run. After the last sale each captain waited outside Red Bluff through the same three monthly food draws and one payday. Timings are elapsed ticks so the shortest wait stays visible.

| Order | Flagship reached Needle Rock | Flagship waited | Back at Red Bluff | Free gold on 3 June | Other ship on 3 June |
| --- | ---: | ---: | ---: | ---: | --- |
| Sell Unicorn | 239 | 0 | 385 | 263g | None |
| Command Unicorn | 301 | 0 | 445 | 185g | Sloop at Red Bluff |
| Send four hands | 239 | 205 | 525 | 185g | Unicorn at Needle Rock |
| Send seven hands | 401 | 2 | 524 | 185g | Unicorn at Needle Rock |
| Send eight hands | 442 | 0 | 607 | 185g | Unicorn at Needle Rock |

**Selling finished first.** This load fits the sloop. The brig’s twenty extra spaces earned nothing here. The 78g difference equals Unicorn’s yard value after repairs. A captain keeping her still owns that hull. Selling it later requires meeting her, unloading her and finding a buyer.

**The shorter wait saved one tick overall.** Seven hands cut the wait by 203 ticks, but the sloop took 162 more ticks outward and another 40 on the way back. Eight hands eliminated the wait and got us home last. The wind changed while the ships were sailing.

**All five purses grew by 143g after the yard.** Selling the opening rum and cloth brought in 144g. Buying timber for 8g and selling it for 12g earned 4g. News paid 1g. All twelve hands drew 6g on 1 May. The common galley used three of four existing rations. We bought no food. The 143g includes liquidating opening stock, so it cannot repeat on an empty ship.

![Selling put 263g in the purse after payday.](fleet-season/end-sell.webp)

![Commanding the brig left 185g, one ration and a forty-space hold.](fleet-season/end-command.webp)

![The four-hand log shows the rum sale, timber purchase, wages, news and two final sales.](fleet-season/end-four.webp)

![The seven-hand crew is still at Needle Rock at season’s end.](fleet-season/end-seven.webp)

![The sloop made it home with four hands aboard in the final run.](fleet-season/end-eight.webp)

## Reproduce the comparison

The [original Red Bluff trial](career-fleet.sav) has a novice navigator. This separate trial gives Gladwin one experience point to plot ports. Its four legacy rations sit outside the hold. The captured trader, light traffic, existing goods and known prices make this a controlled example. There is no evidence here about repeated capture income, pirate losses or the best trade in a busy career. [The larger load](brig-freight.md) tests the brig’s extra space.

Run these from the repository root on a desktop. The first command group replays live orders, market purchases and world ticks. The last command opens the desktop capture tool and renders the decisions and saved arrivals.

```sh
export FLEET_SEASON_FRAMES="$PWD/dist/season/frames"
mkdir -p "$FLEET_SEASON_FRAMES"
timeout 180 go test ./internal/game -count=1 -v -run '^Test(FleetSeason|SendPrizeToChartMark)$'
CAPTURE_DIR="$PWD/dist/season/screens" CAPTURE_ONLY=fleet-season timeout 220 go test -tags capture -count=1 ./internal/game
```

**Feedback.** Which ship did you expect to wait before you paid? How many hands did you send? Note the estimate, the actual arrival dates and anything you could do with the time saved. A screenshot of **Y** at departure and **G** after the last sale gives us enough to compare your run.

**Next order.** Let the captain authorize one sale at a marked port while the flagship trades elsewhere. Compare it with the manual rendezvous. Preserve plain **T**, the separate hired trading sloop and offshore boat trips. Hold owns cargo accounting, Crew owns feeding and pay, and Blockade owns encounter risk. This trial adds no save fields.
