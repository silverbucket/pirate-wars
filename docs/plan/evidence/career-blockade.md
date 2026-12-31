# CF-1C · Breaking the blockade

**Playable in the desktop trial, 29 December 2026.** See [the three routes](cf-1-coral-gate.md#cf-1c--three-ways-through-the-channel) for controls. Run `make play-blockade` for the English brig or `make play-siege` for the earlier open harbour.

The first playtest left the captain back on open water unsure how the fight had gone. Now the [crossing report](../../../internal/game/blockade_result.go) replaces the guns and helm until you press **Enter** or click the button. The ships and their damage remain in view. Back at the helm, click the message to plot another attempt, dock to sell your cargo or let time pass. The message checks stock after repairs and again when you leave port.

![Thorne turns the runner back. The captain can see the shortfall, time left and passage estimate.](cf-1c-guard.webp)

![Anne reaches the quay with the merchant still offshore. The sell order remains hers to give.](cf-1c-run.webp)

## What decided the siege?

The garrison counts powder in the market at dawn on 21 March. Both trials pause for the result. Press **Space** or click to resume. A more urgent interruption can take priority and the log still records the outcome.

![The garrison thanks Anne for protecting the ship that delivered the powder.](cf-1c-held.webp)

![The fort has no powder left and surrenders to the English.](cf-1c-fell.webp)

## Scripted crossings

The [replays](../../../internal/game/blockade_test.go) use the keyboard and pointer handlers, the battle simulation and the real port market. Each starts in the same southerly. Battle time passes twice as fast as real time by default.

| Orders | Result |
| --- | --- |
| Hold 090° and then wait offshore | Thorne crossed the bow. The merchant stayed outside. The English took Coral Gate. |
| Same orders with the brig's sails set to zero in the test | Her guns still worked. Anne sailed straight through and opened the dock. |
| Empty Anne's hold and furl | The brig pursued the merchant, who turned into the wind and waited 1.28 lengths away. |
| Draw Thorne west without firing | Anne escaped after 64 seconds. The merchant earned Anne +12 French standing at the crossing. After a reload, the port call unloaded six crates. The defence earned another +6. |
| Head north, turn in and keep the cargo | Anne reached the quay after 65 seconds with 90 hull. The merchant was still outside. The English took the port. |
| Repeat and sell all six | The French held the port. |
| Fire chain, break off north and return | The two days of rest left 18 days. At tick 68 Thorne still had 88% sail. The second approach reached port in time to sell. |

The desktop captures showed the brig across Anne's bow after a repulse and the merchant at the quay after an escort. The result cards left both standing awards readable. Tests checked the existing victory and lost-ship themes over the sea and the return to sailing music on dismissal. Listening feedback is still needed.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 240 go test ./internal/game -run 'TestBlockade|TestSiege|TestRelief|TestMerchantNeedsCover|TestDuel|Sound|Loops|TestPilot|TestPrize|TestFleet' -count=1
CAPTURE_ONLY=cf-1c CAPTURE_DIR="$PWD/captures" timeout 240 go test -tags capture -count=1 ./internal/game
make
make test
```

## From Coral Gate to ordinary careers

[WP-8’s first patrol](wp-8-patrol.md) now puts the navy on live trade routes. Run `make play-runner` to draw the Dutch brig away from Cordelia at Port Indigo. Run `make play-patrol` to carry your own powder through to Santa Luz. The ships carry matching names and symbols on the water and chart. Both trials slow down near the brig, pause for a helm order and hold the result on screen. In [the southern approach](wp-8-patrol.md#watch-cordelia-choose-a-berth), run `make play-flank` to watch Cordelia seek cover and change course as the brig turns. Coral Gate keeps its fixed channel, wind and fort for tactical combat.


### Career escort update, 31 December 2026

Both reviewers scored the voyage and settlement stages 9/10 in their final rounds. [The final replay](blockade-council.md#settlement-round-3) shows how the captain can engage the brig once the pirate’s demand ends. The build passed 105 focused tests and `make`. The full suite recorded 1,098 passes and 15 skips.

Choose **Engage the brig** on the voyage map or use **C** when the patrol is within three tiles and a loaded merchant is visible. Try `make play-crossing` for the south or `make play-runner` for the north. [The illustrated report](blockade-council.md#career-settlement-council) follows a delivery, a seizure and two boardings. The original Coral Gate and open harbour remain separate comparisons.

[Voyage escort](../../../internal/game/voyage_escort.go) supplies the actual patrol to battle settlement. The existing ammunition, prize, port and diplomacy systems own the resulting transactions. Only a matching port call can produce the merchant’s statement. For checks run `timeout 180 go test ./internal/game -count=1 -run '^Test(VoyageEscort|Escort|Blockade|MerchantWitness)'`. The desktop capture filter is `CAPTURE_ONLY=wp-8-career`. The [post-merge playtest](blockade-council.md#crown-reef-and-bitter-bay) covers the slower merchantman at Crown Reef and a brig at Bitter Bay. Both patrols were dispatched by the simulation.

Run `make play-crown-reef` to compare firing one broadside with holding fire. Try `make play-bitter-bay` to file the merchant’s statement in port. Use `CAPTURE_ONLY=wp-8-wind` for both routes. The next useful playtest is to approach Crown Reef without a suggested firing time and see whether the port gun arc gives enough warning. The trials leave the steering and gun orders to the captain.
