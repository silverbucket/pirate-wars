# Traders who roam

26 December 2026, OS-2 on top of `dee8b2a`. Scripted play and Go simulation. No human playtest yet.

## Try it in three minutes

Start any career. Hail a merchant and note where they're bound. Watch them dock there, or meet them again later, and hail them once more. They'll be sailing somewhere else.

## Before and after

One year on each of seeds 1–12, player ashore.

| | Before | After |
| --- | ---: | ---: |
| Ports the median trader called at | 2 | 4 to 6 |
| Traders stuck for 150 ticks or more | 39 | 0 |
| Trader time spent loaded | 52–69% | 65–79% |

Freight and mail over [40 matched starts](os-2-crossings.csv), measured as in [ES-3](es-3-crossings.md). The trading captain now pays Crane's toll and sails on. Before, the script stopped at his demand. Both columns pay it.

| Gold per month | Before | After |
| --- | ---: | ---: |
| Trade, 18 crossings | 9.37 | 9.69 |
| Trade, 300 months | 10.10 | 9.57 |
| Mail, 18 crossings | 2.99 | 3.11 |
| Mail, 300 months | 2.02 | 2.02 |
| Voyages that ended blocked | 3 | 0 |

Repeat with `ES3=1 go test . -run '^TestFreightTrial$' -count=1 -timeout 40m -v`.

## What didn't work

Captains who chose among the three best-paying ports flattened every market. Trade fell to 4.18g over 18 crossings. Wanting 2g a crate and choosing by lot among every port that pays brought it back. Over 120 crossings:

| Rule | 18 crossings | 120 crossings |
| --- | ---: | ---: |
| Best three, any margin | 4.18 | 3.55 |
| Best three, reach of three ports | 5.21 | 4.63 |
| Any paying port, any margin | 8.13 | 7.50 |
| Best three, 2g a crate | 6.97 | 6.91 |
| **Any paying port, 2g a crate** | **10.42** | **9.26** |

## Straits

Roaming ships met head-on in the one-tile channel south of Rum Harbour on seed 38 and waited for good. Two merchants with no way round now pass each other. A merchant also lets the flagship by. A captain steering by hand comes alongside first and can still hail. The same goes where waiting ships have packed a river mouth, which once held the flagship for good on seed 13. A full quay is different: there you wait for a berth. In the played run the course went through the whole channel and reached the harbour.

![In the channel south of Rum Harbour](os-2-strait.webp)
![Out of it, with the quay ahead](os-2-arrival.webp)
