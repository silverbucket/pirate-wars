# Thirty ports

29 December 2026. Automated Go runs on macOS. No person has judged it yet.

The owner found 16 ports too few and the map too small. New careers sail a 384×384 sea with 30 ports, 105 traders and five pirates. Ports and traders are as dense as before, because [an earlier test](economy-prototype.md) found that more water without more ports weakened trade.

![The first career's chart, with 30 ports](wide-sea-chart.webp)

## What changed

Medians over seeds 0–39, or six of them for tick times.

| | Chart 3 | Chart 4 |
| --- | ---: | ---: |
| Tiles, ports, traders | 280², 16, 56 | 384², 30, 105 |
| Home, trade lane and pirate ports | 4, 8, 4 | 7, 16, 7 |
| Pirates | 3 | 5 |
| Steps to the nearest port | 46 | 45 |
| Steps to the furthest port | 265 | 360 |
| New world | 49 ms | 98 ms |
| One tick | 86 µs | 197 µs |
| New save | 9 KB | 16 KB |

All 30 port names and 36 seeded faces are now in use. A squall takes five months to cross instead of four, at nearly the same speed. There is still one at a time, so any one place sees fewer.

## Older careers

A save keeps its chart number, and chart 3 is still drawn as it was. Its three terrain hashes and the 640-tick traffic recording are unchanged. Copies of 19 real chart 3 careers all opened, sailed for a month and saved again. *Same seed* after retiring reopens the sea you sailed.

## The first career

Seed 42 still supplies Hailey and the captain. On its own wide chart the wreck lies south, though she says east, and rum costs 7g instead of 2g. The opening now uses chart 566: 2g rum, an 8g letter, the wreck 26 tiles east and 100 ticks to the first delivery, against 99 before.

## Checks

- Seeds 0–99 each had 30 connected ports and two industries in reach. None of seeds 0–39 needed a second attempt.
- Eight seas ran for four years, saving and reloading every month. News reached up to 24 ports. A report could count only 16, which would have made such a save unreadable. It now has room for 32.
- On eight seeds over three years, at most 2.1% of traders were in the same place a month later, against 1.5% on chart 3. None stayed longer than three months.
- Three wide seas in headless Chrome, 2,000 ticks each: the average tick took 0.32–0.39 ms and the slowest one in 20 took at most 0.6 ms, against 0.14–0.20 ms and 0.3 ms on chart 3. The budget is 1.5 ms. `make test-web` also passed.
- Scripted keys in a real window, on a new first career: took the letter at Needle Rock, let Hailey steer, opened the chart on the way, anchored at Old Lantern and was paid 8g.

## Not checked

Income by livelihood and how often you meet a pirate haven't been measured on this sea.
