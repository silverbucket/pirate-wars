# Growing old

1 January 2027. CA-8 on top of CA-7 (`2f7427fb`). Go tests and scripted play in the desktop game's own window, by keyboard and by mouse. No person has played it yet.

## Try it in under ten minutes

**Turning forty.** Run `make play-forty`. It is seed 42: a captain two days short of 40, with a worn brig, two officers and a close friend among the merchants, lying at Santa Luz.

1. Press **Space** and wait two days. Choose what the years gave you, then what they took. Each choice names who aboard makes up for it.
2. Press **Enter** to dock. Your friend offers you half a shipyard. Choose **Not yet**.
3. Press **S**. The last row is three months ashore. Press **D** and read what changed.
4. Press **Escape**, then **K**, **C**, **Y** for your years.

**The last year.** Run `make play-last-year`. The same captain is two days short of 65.

1. Press **V**, **C** and read the last line. Press **Escape** twice, then **Space**, and wait two days.
2. Press **Enter** to dock. This is where you stop.

Both records are staged. The sea around them really ran for 20 and 45 years.

| Before | After |
| --- | --- |
| ![The fortieth birthday: nothing but a log line](ca-8-before-sea.webp) | ![Forty: a gift](ca-8-gift.webp) |
| | ![Forty: a mark, and who covers it](ca-8-mark.webp) |
| ![Docking at 40](ca-8-before-dock.webp) | ![Docking at 40: an offer](ca-8-offer.webp) |
| ![Shipyard without a lay-up](ca-8-before-yard.webp) | ![Shipyard with three months ashore](ca-8-yard.webp) |
| ![Your record](ca-8-before-record.webp) | ![Your record, with Your years](ca-8-record.webp) |

![The season is over](ca-8-season.webp)
![Your years, with a friend to write to](ca-8-years.webp)
![A weather eye at the helm](ca-8-wind.webp)
![Sixty: you could stop](ca-8-sendoff.webp)
![An ending with the offer taken](ca-8-offer-ending.webp)
![The career page at 64](ca-8-last-year.webp)
![Sixty-five, at the next port](ca-8-stop.webp)

## What the tests check

- Four scenes in a life from 20 to 65, and every page of them reloads.
- Each mark has an effect without its officer and none with them. An officer too hurt to work is no cover.
- 200 ticks of sailing and a purchase come out the same with every mark as with none.
- Each gift does what its note says. The forecast wind is the wind that comes.
- Offers come only from someone earned, stand two years, and come again after three. Only stopping at the offer's own port changes the ending.
- Nobody is stopped without a year's warning, including a career loaded at 70. After it, docking, a lay-up, a rescue and a patrol outside all lead to the same end, and Escape doesn't get past it.
- A lay-up mends, heals, drills and ages, and can't be saved half way.

Checked once by script, not kept as a test: 66 of the 68 older saves in the repository load and save again. The other two are refused for their chart version, as they were before.

## Not checked

- Whether people call the marks punishment. That is this step's stop rule.
- Whether anyone plays to 40, and whether the gifts feel worth having for ten years.
- The harbourmaster's and the rival's offers were tested and read as text, not played.
- A lay-up costs a month's wages, as the plan says, and can be as cheap as the hull repair it includes. The price meant to matter is three months of life.
