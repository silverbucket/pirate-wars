# Price news carried by ships

26 December 2026, OS-3 on top of OS-2. Scripted play and Go simulation. No human playtest yet.

## Try it in five minutes

Dock at the first quay, open the merchant (`M`) and press `D`. Three ports have word, the rest have none. Buy the best five crates and sail there. Open the same page: your first port is now on it, told by you. Sail on for a few months and watch names, dates and ranges change.

## How fast news ages

Every board on seeds 1–4, 38 and 42, sampled monthly over the second half of a year. The average sale price is about 5g.

| Age in months | Share of reports | Off by |
| ---: | ---: | ---: |
| 0 | 1% | 0.8g |
| 1 | 7% | 0.8g |
| 2–4 | 38% | 0.8g |
| 5 | 13% | 1.0g |
| 6 | 14% | 1.3g |
| 8 | 7% | 1.5g |
| 10 | 3% | 1.8g |

So a price stands for two months, a range for six, and then it's history. The range holds the true price 77% of the time and is about 1g wide.

After a year the median board knows 13 to 15 of the other 15 ports, above the plan's floor of six. Letting ships carry fifteen reports instead of four changed almost nothing when captains wanted 2g. News is slow because ships are.

## Freight

[40 matched starts](os-3-crossings.csv), measured as in [ES-3](es-3-crossings.md). The trader reads the board and takes the best load to one of the three nearest ports.

| Gold per month | OS-2 | OS-3, captains want 2g | **OS-3, captains want 3g** |
| --- | ---: | ---: | ---: |
| Trade, 18 crossings | 9.69 | 8.73 | **10.92** |
| Trade, 300 months | 9.57 | 7.26 | **11.23** |
| Mail, 18 crossings | 3.11 | 3.74 | **3.75** |
| Mail, 300 months | 2.02 | 2.61 | **2.63** |

At 2g the long run fell under the 8g floor. Loads fetched 8.7g a crossing against 10.6g promised, and 15% of crossings sailed empty. OS-2's stop rule says to raise the captains' margin first, and 3g brought it back. Mail includes what harbourmasters pay for news. Five of 40 traders ended in mutiny, against three before. None got stuck.

Chasing the best advertised profit across all fifteen ports paid worse, 5.89g a month. A price that looks too good is often just old.

Traders spend 52–66% of their time loaded (65–79% under OS-2) and still call at 4 to 6 ports a year. None got stuck.

Repeat with `ES3=1 go test . -run '^TestFreightTrial$' -count=1 -timeout 40m -v`.

## Played

Needle Rock on seed 38, at the start and after nine months of trade, with `PLAY_MONTHS=9`.

![Nine months in, one port in full](os-3-ports.webp)
![The tavern quotes the board](os-3-tavern.webp)
