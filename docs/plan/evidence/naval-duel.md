# The practice duel, measured

NC-2, 26 December 2026, on `feat/duel-broadsides`. Rules in `cmd/battle`, round shot in open water only.

**Every fight here was sailed by a script. No person's fights have been counted, so none of this shows the duel is fun.**

## Gate 2

[01, section 7](../01-naval-combat.md#7-risks-and-what-would-prove-us-wrong) says to stop before NC-3 unless a well-sailed sloop beats the poor brig in at least half the open-water starts and raking changes decisions.

**It failed on the plan's first numbers.** The same kind of planner won 0–10% against the green brig and 17–27% against the able one.

**It passes now.** The well-sailed sloop wins 82% against the green brig and 58% against the able one. With raking switched off it wins none. In one fight from each start, knowing about raking changed the course in 110 of 520 decisions and held back 19 broadsides that were ready.

## How it was run

A sloop and a brig start 4 L apart on parallel beam reaches in a fresh wind, both undamaged, morale 80. Each row is 240 fights: 60 seeds from each of four starts, odd seeds on the other tack. The tables show seeds 300–359, which nothing was tuned on. The last column shows the tuning seeds, 0–59.

"Cross her stern" is a planner that tries two courses over the next 20 seconds and weighs the harm each does against the harm it invites. It sees only what a player sees. It stands in for a good player and isn't in the game.

```
DUEL=fresh go test ./cmd/battle -run Comparison -v
DUEL=tuning go test ./cmd/battle -run Comparison -v
```

### Against the green captain

| Tactic | Won | Lost | Got clear | Ran out of time | Median | Tuning seeds, won |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Cross her stern, holding fire for it | 82% | 18% | 0% | 0% | 119 s | 89% |
| Cross her stern, fire as soon as a side bears | 76% | 22% | 0% | 1% | 134 s | 83% |
| Trick: sit a length behind her and turn to fire | 34% | 3% | 0% | 63% | 300 s | 34% |
| Trade broadsides abeam | 3% | 97% | 0% | 0% | 115 s | 3% |
| Plan just as well, but not know about raking | 3% | 96% | 0% | 1% | 165 s | 2% |
| Trick: jam against her windward side | 0% | 69% | 0% | 31% | 145 s | 0% |
| Spin and fire | 0% | 83% | 12% | 4% | 152 s | 0% |
| Hold course and shoot | 0% | 2% | 50% | 48% | 238 s | 0% |
| Sit still and shoot | 0% | 64% | 12% | 24% | 161 s | 0% |
| Sail away | 0% | 0% | 75% | 25% | 28 s | 0% |

### Against the able captain

| Tactic | Won | Lost | Got clear | Ran out of time | Median | Tuning seeds, won |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Cross her stern, holding fire for it | 58% | 42% | 0% | 0% | 119 s | 56% |
| Cross her stern, fire as soon as a side bears | 32% | 67% | 0% | 0% | 121 s | 30% |
| Trick: sit a length behind her and turn to fire | 17% | 83% | 0% | 0% | 114 s | 15% |
| Trade broadsides abeam | 16% | 84% | 0% | 0% | 110 s | 15% |
| Plan just as well, but not know about raking | 2% | 98% | 0% | 0% | 130 s | 2% |
| Trick: jam against her windward side | 0% | 100% | 0% | 0% | 108 s | 0% |
| Spin and fire | 0% | 93% | 0% | 7% | 154 s | 0% |
| Hold course and shoot | 0% | 0% | 100% | 0% | 130 s | 0% |
| Sit still and shoot | 0% | 79% | 0% | 21% | 160 s | 0% |
| Sail away | 0% | 0% | 50% | 50% | 300 s | 0% |

### Crossing her stern, by start

| Start | Green brig | Able brig |
| --- | ---: | ---: |
| Sloop upwind | 90% | 48% |
| Sloop downwind | 43% | 27% |
| In line, one ship ahead of the other | 98% | 78% |

| Raking switched off | Green brig | Able brig |
| --- | ---: | ---: |
| Cross her stern | 0% | 0% |
| Trade broadsides | 1% | 3% |

## What was changed to pass, and why

| Number | First | Now | Why |
| --- | --- | --- | --- |
| Stern rake | ×1.8, 5 resolve | ×2.5, 8 resolve | Two ordinary broadsides did more than one good crossing |
| Reload | 14 s for every hull | Sloop 12, brig and merchantman 20, frigate 24 | A side was always loaded, so holding one back earned nothing |
| Hit chance at 3 L and 4 L | .68, .56 | .50, .36 | Shooting from far off paid better than closing |
| Escape range | 9 L | 7.5 L | A won chase ran two more minutes (NC-1) |
| Hulls that touch | Both stop | They glance off | They locked together for up to 280 s |

## What the agents found

One agent swept about 3,050 simple scripts looking for a cheap trick. Two beat the able captain of the time.

- **Sit a length behind her and turn to fire** won 71%. She only feared guns that already bore on her. She now treats a ship close astern as a threat, and luffs up to make it overshoot. It wins 17%.
- **Jam against her windward side** won 44% by locking the hulls where only the sloop's guns bore. Hulls now glance off. It wins 0%.

A second agent tried seven other enemy captains. The one that keeps her distance was the best sport and is now the able captain. A third reviewed the code cold and found the brig firing from outside the red water, a surrender offered after the fight was decided, and a shot thrown away at the time limit. All three are fixed and tested.

The builds also disagreed. A Mac rounds `a*b + c` once and a browser twice, so about one hit in 20 lost a different amount of resolve. 240 varied fights now end the same on arm64, amd64 and WebAssembly.

## What the owner said

On first play the duel felt slow and unresponsive, a held right turn could flip
to the left, and E was awkward for firing while steering. The flip was a bug:
the ordered heading ran past half a circle ahead of the ship, so she took the
shorter way. Holding the helm now keeps the order just ahead of her. Space fires
whichever side bears, P pauses, and the fight runs at twice the rules' time. The
rules didn't change, so the numbers above still hold. Turning through the wind
is still slow, because the ship stops there.

The owner then won a fight in 4:49 and couldn't tell: the card said only "She
strikes!". It now says "You won!" or "You lost" first. The owner's rule is that
sailors' terms add flavour but are never the only sign of what happened.

## What this doesn't show

- **Whether anyone enjoys it**, or learns it without help. That needs people.
- **Starting downwind is hard.** Even the planner loses more than it wins there.
- **A runner is safe.** Against the able brig, a sloop that holds her course on a reach always gets clear. That is by design until chain shot arrives in NC-3.
- **The brig almost never rakes the sloop.** She avoids harm better than she seeks a crossing.
- **Following without a plan stalls.** Sitting behind the green brig runs out of time in 63% of fights.
- The tactics map covers one wind strength, one sloop and one brig.
- The green captain was made quicker to wake after seeds 300–359 had been seen once. That was for the feel of the start. The well-sailed sloop won 82% before and after.
