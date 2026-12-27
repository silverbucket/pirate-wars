# Pirates, plural

26 December 2026, OS-5 on top of OS-4. Scripted play and Go simulation. No human playtest yet.

## Try it in five minutes

Dock and press **T**. The tavern names a pirate, the two ports they hunt between and how they work. Other taverns talk about the others. Load a quarter of your hold or more, leave home waters and look for the hook pennant.

## What the rules promise

| Promise | Checked by |
| --- | --- |
| Three pirates, three names, three separate pairs of ports, none in home waters | `TestThreePirateStretches`, 40 charts |
| At most one after you. When they let go, none of them turns for you for 60 ticks | `TestOnePirateAfterYou` |
| One boards without a word. One wants a third, and only from a weak ship | `TestPirateWays` |
| A successor comes after six months to the same two ports, and not a tick before, across a reload | `TestPirateSuccession` |
| They take turns in the same order after a reload | `TestPiratesActInTheSameOrderAfterReload` |
| A third means a third from a merchant too | `TestWeakHunterTakesAThirdOfATrader` |
| Older careers keep Crane where he was and meet the other two | `TestOlderCareersMeetThree` |

## How often you meet one

A captain sails straight between random ports of one water with 12 rum aboard, on 20 charts, and never steers away.

| Water | Voyages | A pirate turned for them |
| --- | ---: | ---: |
| Home waters | 182 | none |
| Trade lanes | 211 | 15 (7%) |
| Pirate waters | 161 | 27 (17%) |

The stop rule is one voyage in three. With safety only within 7 tiles of a home port, 6 of 180 home voyages still met one, so all home waters are now safe.

Traders meet them nearly twice as often. Over 12 charts for a year each, 100 encounters became 180, and 60 robberies became 98. That's about one robbery every six weeks across 56 traders.

## What it does to trade

[40 matched starts](os-5-crossings.csv), measured as in [ES-3](es-3-crossings.md). The captain pays when asked, and fights when boarded with the same skill as the enemy captains.

| Freight, gold per month | 18 crossings | 300 months |
| --- | ---: | ---: |
| One pirate, OS-4 | 10.95 | 10.99 |
| **Three pirates** | 10.09 | 11.74 |

Freight stays above 8g. 31 of 40 captains finished 300 months. Four lost the ship to a boarding pirate and five ended in mutiny. A captain who runs from the hook should do better.

## Played

![The tavern names a pirate, one closes in, and the weak pay a third](os-5-pirates.webp)
