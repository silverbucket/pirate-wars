# The navy comes for you

1 January 2027, WP-7 on top of `07b04510`. I played the browser build in Chrome with real keyboard and mouse input, driven by a script, and ran simulations in Go. No person has played it yet, so this says nothing about whether a chase is fun.

## Try it in five minutes

Run `make play-hunter`, or drop [the staged career](wp-7-hunter.sav) on the title screen, pick it from the list and choose **Continue**. The English want you, and one of their brigs is 11 tiles downwind of your sloop.

1. **Get away.** Press **Space**, then **1** for full sail. The *Resolute* sees you within a day and the game stops to say so. Resume and steer **N**, as the helm card says. After about 12 days she loses sight of you. Change course and she searches the wrong water.
2. **Get caught.** Load it again, press **Space** and leave the sails furled. Surrender, and the English court takes your ship and a year of your life, then closes its cases.
3. **Fight.** Load it again, get caught the same way and choose **Fight**. She has 12 guns and 30 hands against your 6 and 12.

## Before and after

The same career in both builds.

| Before | After |
| --- | --- |
| ![The port office says nothing about being wanted](wp-7-office-before.webp) | ![The port office says the English navy wants you and how to mislead them](wp-7-office-after.webp) |
| ![An outlaw sails on undisturbed](wp-7-sea-before.webp) | ![The Resolute gives chase](wp-7-chase.webp) |

![She closes from upwind](wp-7-close.webp)
![She loses sight of you](wp-7-lost.webp)
![Caught, with the terms and the odds](wp-7-caught.webp)
![The fight](wp-7-fight.webp)
![The court's terms](wp-7-court.webp)

## What I played

- **Away, by mouse only.** Resume, full sail and every turn were clicks. She lost sight of me on tick 100, searched until tick 217 and went home.
- **Away, by keyboard.** The same start against a brig and against a frigate. Both lost me by tick 85.
- **Caught.** With her directly upwind, 11 tiles off, I followed the card and she still caught me after 78 ticks.
- **Surrender.** By mouse, through the court, a year in prison, a worn sloop and back to a port. English infamy went from 45 to 0. Standing stayed at −60, so their ports were still shut.
- **Fight.** I sailed about 30 seconds of it and didn't finish it by hand. Tests settle a draw, a capture, a sinking and a loss against both hulls.

Playing found four faults that the tests had missed, all fixed:

- **Bad advice.** The card said to sail close to the wind even when that meant sailing at her. It got me caught in 29 ticks. It now says to reach past her first when she's upwind.
- **Cut off.** The last words of that advice didn't fit the card.
- **No name.** Her label vanished when she was close but just outside the view.
- **Off the page.** The wanted notice ran off the port ledger. It now has one line there, and the port office says the rest.

A code review then found two ways to write a save that wouldn't load: sinking a ship whose crew had seen you, and a frigate crossing shoals on her way home. Both are fixed, and each has a test that failed before the fix.

Two more reviews found three more: a frigate left on a shoal after a fight, a prize sailing onto a hunter, and sightings of a ship you'd since lost. They're fixed and tested the same way.

## Can a sloop lose her?

This was the stop rule for the 70 tier. Each row is 60 starts in open water on seed 42, 11 tiles apart, with random bearing and wind. All turns go through the helm.

| How you sail | Lost the brig |
| --- | ---: |
| Follow the helm card | 42 of 60 |
| Run straight away from her | 26 of 60 |
| Hold your course | 21 of 60 |

So the frigate was added. She's as fast as the brig, needs deep water and carries 60 hands. This table wasn't run for her.

## How often she finds you

Each row is six simulated careers of three years at 90 infamy, with the captain steering to evade. This was an earlier build, before the course you announce could mislead her.

| Voyages | Sent | Chases | Caught |
| --- | ---: | ---: | ---: |
| Between nearby ports | 30 | 13 | 5 |
| Across the whole sea | 30 | 7 | 2 |

That's a chase about every 17 months for a captain who stays local: 13 chases in 216 months.

## Where it differs from the design

- **Chase length.** She gives up after 120 ticks, or 15 days. The design's 60 is 15 seconds of play, too short to outsail anyone.
- **One hunter at a time.** The design's second search on your last known destination isn't built.
- **A month's rest.** No nation sends another for a month after a hunt ends.
- **Asking for news.** She asks ships and ports she passes, and follows newer reports. Harbours note the course you set as you leave, so a change at sea misleads her.
- **Customs.** The owner ruled out customs chases, so nothing happens at 20 infamy. The 10-point credit for paying a fine isn't built either.

## Not checked

Windows, touch controls, the wide-sea charts by hand, or a career that earns its infamy naturally from start to finish.
