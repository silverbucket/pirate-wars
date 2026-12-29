# How much sail to carry in a duel

29 December 2026. **Playable in practice and ordinary voyage duels.** The owner found full and half sail hard to distinguish and asked when to furl. The [handling rules](../01-naval-combat.md) for ordinary sail and save data are unchanged. The Coral Gate blockade keeps its own orders and crossing report.

## Try it

1. Press **B** at the title. The sloop starts at 9.0 kn and the brig at 8.6 kn. Use **1** to chase or break away. The opponent's speed disappears behind land.
2. Click **Half sail** or press **2**. The target falls to 5.0 kn while the sloop still makes 9.0 kn. Press **Space** and watch the wake narrow. Shorten sail before a tight turn or to avoid overtaking a ship you want to board.
3. Press **3** to let a pursuer pass. You can turn while coasting. When **No steerage** appears, try **D**. The helm order changes but the bow holds steady. Press **2** to resume the turn.
4. Pause with **P** and steer with **A** or **D**. Compare the three speeds and the gold course dots before resuming. Steady speeds assume the ordered heading, current wind, sail crew, damage and water depth. They exclude the temporary speed loss in a turn.

![The current speed stays at 9.0 kn when half sail is ordered. The target is 5.0 kn.](duel-sail-half.webp)
![The sloop is too slow to answer the helm. The advice explains how to turn again.](duel-sail-stop.webp)

## What changes in a turn

In fresh wind with a full watch, I let an undamaged sloop settle for 20 battle seconds on a beam reach and then ordered a 90° turn downwind. At full sail she used 0.88 lengths ahead and 0.92 sideways in 7.25 seconds. At half sail she used 0.63 ahead and 0.70 sideways in 9.50 seconds. Shortening sail as the turn starts gives the hull less time to slow. Other wind angles, ships and crew can change the result.

Furling at full speed as the turn started carried the bow around 50.7° in 6.25 seconds before steering failed. The existing threshold is 0.02 lengths per second, or 0.72 kn. The display treats a tactical length as 0.01 nautical mile for all ships. It uses battle time even when playing at double speed. This scale is local to combat.

## Verification

I played the desktop build with scripted keys and a click. After 300 ticks the sloop showed 5.1 kn against the brig's 8.6 kn. After furling she coasted down to 0.2 kn. The bow stayed north with 022° ordered until I set half sail. She made 2.8 kn as the turn resumed. With the brig ahead the two guides stacked to starboard, leaving the approach clear. The layout test checks all six practice openings.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 PLAY_DIR="$PWD/dist/trim" \
  PLAY="B N N shot:ahead R N N N N click:632,702 shot:half Space wait:300 shot:slow 3 wait:45 shot:coast wait:200 D wait:25 shot:stop 2 wait:85 shot:turn" \
  timeout 120 go test -count=1 -tags play -run TestPlay ./internal/game
GOMAXPROCS=2 GOFLAGS=-p=2 timeout 100 go test -count=1 -v \
  -run 'TestDuel|TestTrim|TestStoppedShip|TestCutRigging|TestAmmo' ./internal/battle ./internal/game
```

The next play check is to match a slower ship for boarding without overshooting. Check whether the speed and wake give enough warning to shorten sail in time.

The focused checks, `make` and `make test` passed on macOS.

## Press sail after a hit

30 December 2026. **Playable follow-up.** The owner lost a brig after one hit in a sloop. The exact opponent, ammunition and helm orders are unknown. One way to see the problem is to start practice with **B**, then **L** for five rounds. The green brig can spend her entire magazine in one broadside and run. A single ball takes the sloop from 9.0 to 8.7 kn on a beam reach. Two take her to 8.5 kn against the brig's 8.6 kn. The brig already has the advantage downwind.

**C** sets full sail and puts all hands on the sails. The button above the ammunition shows the speed to expect on the ordered course. Follow the red dots ahead of the other ship. Press **C** again before turning across her stern. Allow three battle seconds for the gun crews to return. You can also shorten sail or give a different crew order, including **B** to board.

The crew take the existing three seconds to change stations. A sloop needs 12 fit hands for the full benefit. Both batteries fall silent immediately and keep their reload progress. Ordinary sailing, damage, ammunition, the escape clock and saves are unchanged.

### Which ship gets away?

The owner wanted faster ships to be able to decline a fight. The first 30% bonus let a sloop beat even a frigate on a broad reach. The [revised speeds](../01-naval-combat.md#get-the-weather-gauge) keep the sloop strongest close to the wind and let a brig open the gap on a broad reach. The frigate leads off the wind. An undamaged merchantman remains slowest at each of the four reference angles.

Fleeing captains can now press sail too. With ammunition left they wait for a gap over 4.5 lengths and no ready shot, then recall gunners at 3.5 lengths. With empty guns they can commit sooner. The practice trader sails an 18-hand brig, so she can set only a quarter of her extra canvas. The label over her now shows the hull.

![The practice trader sails a brig.](duel-sail-trader.webp)

**Paired chase.** In `TestDuelPressSailChase` the sloop follows the brig's last visible course dot every three battle seconds. Both runs took a hit and reached 3.76 lengths apart at 47.25 seconds with 95 hull. The warning advised cutting across the brig's next turn or letting her go. The brig escaped at 122.75 seconds with the sloop's guns manned and at 146 seconds with the sloop pressing sail. A direct chase still failed. Neither run fired a player shot.

**Desktop play.** In a separate scripted run I ordered 045° before starting, took a hit and clicked **Press sail**. The sloop made 9.4 kn against the turning brig's 8.7 kn at 2.1 lengths. I pressed **C** and turned to port twice. Space fired three rounds from starboard, leaving two.

![The damaged sloop closes on the brig with all fourteen hands at the sails.](duel-sail-pressed.webp)
![The starboard battery fires after the crew return.](duel-sail-fired.webp)

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 PLAY_DIR="$PWD/dist/trim" \
  PLAY="B V V shot:trader V V L D D Space wait:250 shot:hit click:105,518 wait:200 shot:pressed C A A wait:45 shot:returning wait:70 shot:back Space wait:18 shot:fired" \
  timeout 120 go test -count=1 -tags play -run TestPlay ./internal/game
GOMAXPROCS=2 GOFLAGS=-p=2 timeout 100 go test -count=1 -v \
  -run 'TestDuelPressSail|TestDuelChase|TestPressSail|TestHullEscapeCourses|TestFleeingWatch|TestStations|TestEscape' ./internal/battle ./internal/game
```

**Checks.** Nine straight chases from six lengths apart ran with each side in the lead in turn. All 18 let the faster hull escape, including a brig on a broad reach against a sloop pressing sail. The tests also check damaged hulls, torn sails, short watches and dead calm. In the existing 20 trader chases per tactic, chain first let four escape and round alone let fourteen escape. Six of 30 trader boarding trials still took the prize. The next play check is whether captains spot the opportunity to turn across a faster ship before she opens the gap.

The focused checks, `make`, `make test` and the scripted desktop playthrough passed on macOS.

**Integration check.** I replayed Coral Gate on the rebased desktop build with the blockade trial save. The opening showed the powder orders, both speeds, the retreat line and the quay. The sail guide and extra sail order stayed out of the channel. Holding course brought up Thorne's crossing report with six crates still needed, 18 days left and the return button unobstructed.
