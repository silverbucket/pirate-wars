# Freight and mail over 25 years

26 December 2026. ES-3 working tree against `948c04d`. [All 80 runs](es-3-crossings.csv).

## Realized gold per month

| Horizon | Median for five-crate trade | Median for mail | Seeds where trade beat mail |
| --- | ---: | ---: | ---: |
| 18 crossings | 9.58g | 2.99g | 35 of 40 |
| 300 months | 10.03g | 2.02g | 37 of 40 |

Trade cleared 8g at both horizons. Its results varied more. Three traders lost money and reached mutiny (screen 14) on seeds 16, 33 and 36. Two more traders, on seeds 10 and 22, exhausted the retry budget with five crates aboard. Replaying those stops showed an open diversion in each case. In all, 35 traders finished 300 months.

Of the mail captains, 39 finished. In the first trial a fork on seed 38 trapped the flagship on its fourth crossing. Traders now give way when other ships occupy all but one exit. The fourth crossing succeeded on tick 987. The table and CSV use the rerun with that fix.

The mail script on seed 38 still stopped after eight deliveries, on tick 2,570. It kept trying the same port. In a separate replay there was no diversion immediately available. A waypoint one tile west, from (243, 266) to (242, 266), opened a route back to Needle Rock on tick 2,598. The script never issues that order and its result includes the stop.

## How to repeat it

Run from the repository root, with the same economy and sailing configuration as the game. Use `xvfb-run` before the Go command on headless Linux.

```sh
ES3=1 go test . -run '^TestFreightTrial$' -count=1 -timeout 40m -v
```

Each line beginning with `ES3,` gives one row in the CSV, after removing that prefix. The test also checks both median thresholds when all 40 pairs run. The ordinary test suite plays the first 18 legs on seed 0 for each policy.

Each captain starts on the same chart as their counterpart, with 12 hands, four rations, 50g and one navigator XP. They reserve wages, clear arrears when possible and restock toward four rations. The mail captain takes the harbourmaster's letter, waiting at sea for funding if needed. The trader chooses the best positive five-crate margin in the three nearby reports, taking the first on ties. An unprofitable board means an empty run to the nearest port. The script uses the current bid and ignores the rival estimate. It sells the whole hold on arrival.

Both captains use normal sailing ticks, resume pauses and keep their destination through traffic. They stop on any other screen, after 40 failed starts 12 ticks apart, after 3,000 ticks on one crossing or after 1,500 crossings. The long sample includes the entire leg crossing tick 72,000. A captain who stops early contributes the result at that tick to any unfinished horizon.

Net gold equals cash minus 50g and unpaid wages, plus 2g for each ration above four or minus 2g for each below. Unsold cargo contributes zero. Multiply each run's net by 240 and divide by its elapsed ticks before taking the median. These runs assume instant port decisions and a trained navigator. They do not measure human play time.
