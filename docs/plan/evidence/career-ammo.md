# CF-5 · The last broadside

30 December 2026. **Playable in ordinary voyage battles and in practice.** One crate supplies 36 discharges across both batteries and all shot types. The gunner keeps the open crate aboard until the last round goes. It occupies one hold space, even with one round left. Only sealed crates can be sold, transferred or delivered.

[Follow the design council votes and compare the screens across three rounds.](ammunition-council.md)

## Try a voyage battle

1. From the title press **B**, then **O**. You take command of a sloop alongside a merchant brig with an open crate aboard your sloop. Like a new captain, you have 36 rounds.
2. Press **Space** and click **Starboard guns**. Three rounds leave the ship together. The counter shows 33 while they are still in flight.
3. After about two thirds of a second, tap **A** three times and press **C** to put all hands on sail. In the desktop replay the ships lost touch after 34 seconds of battle time. The result showed 98 hull and 33 rounds left. Press **Enter** to return to sea.
4. Visit the merchant and select **Ammunition**. The officer tells you how many rounds you can still fire after selling. Selling the last sealed crate with empty guns gives a warning. A gunner with two rounds can still fire two guns, board or run.

![Three rounds spent on the way out of the bay](career-ammo-voyage-finish.webp)

Replay the escape from the repository root with temporary saves.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 PLAY_DIR="$PWD/dist/ammo-voyage" \
  PLAY="B O shot:open Space click:940,714 wait:40 shot:fired A A A C wait:1080 shot:finish Enter wait:25 shot:after" \
  timeout 90 go test -count=1 -tags play -run TestPlay ./internal/game
```

## What came home

- **At the quay.** I staged a return to Santa Luz with 33 rounds in the open crate and bought one more crate for 6g with **B**. The hold showed 2/20. Hailey said selling it would leave 33 rounds for 11 full broadsides. **V** sold the sealed crate for 5g and left the open one aboard.
- **Taking command.** I staged the result of boarding the brig in the voyage opening. **4** took the ship. The sloop had two rounds. Lady Grace had 23 in her open crate and ten sealed crates in her shipment, giving 383 rounds once seized. **C** exchanged commands. Both ships kept their rounds and their occupied spaces. The port and capture pictures use staged starting conditions. The escape above ran from the title with ordinary controls.
- **Two encounters.** The [voyage checks](../../../internal/game/battle_ammo_test.go) applied seven and five discharges to two ships carrying one crate each. After a reload and the two days of repairs, the same opponents entered the next fight with 29 and 31. The second scripted result left two and 23. Capturing the brig, swapping commands twice and firing the last two freed exactly one space on the sloop. Separate tests replayed the actual escape with both 36 and zero rounds, restarted a save with shot in flight, struck with shot in flight, opened a crate from the older Hold save and transferred a sealed crate into the last space on a prize.
- **Patrol check.** With one crate per sloop, a new captain won four and lost 36 of the existing 40 simulated patrol fights. The empty captain tried to escape instead. These runs do not establish the right crate size for a frigate or the right price for a long voyage.

![Hailey quotes the broadsides left after selling](career-ammo-voyage-merchant.webp)
![The sloop has two rounds and Lady Grace carries the captured shipment](career-ammo-voyage-prize.webp)
![Taking command keeps each magazine aboard its own ship](career-ammo-voyage-command.webp)

## Voyage handoff

- **Battle.** [Setup and settlement](../../../internal/game/battle.go) use the existing encounter check. [The gunner](../../../internal/game/battle_ammo.go) spends the open rounds first and removes newly opened crates with the existing stolen-first cargo rule. Only a finished battle debits the voyage. Loading a fight restarts its first moment. A duplicate result or a result from the previous encounter has no effect.
- **Hold and saves.** The optional `ship.Ship.OpenRounds` travels with the vessel. The hold derives `OpenCrate` from it. `Used`, `Fits`, `Pack` and fleet transfers reserve its space. The manifest still counts sealed crates. No goods IDs, cargo migration, trade prices or crew costs changed. Older saves have zero open rounds and retain all sealed powder. Captains without any powder can board or escape until they resupply.
- **Opponents.** Newly outfitted rivals have a single 36-round fighting crate. They leave commercial freight and plunder sealed. Merchants and pirates replenish on port calls without reducing town stock. Older rivals with no open crate sail unarmed until then. Patrols leave after their fight. The staged Coral Gate siege keeps its previous gunnery while the ultimatum is pending so the relief run and blockade still use powder for deliveries.
- **Verification.** On macOS, run `GOMAXPROCS=2 GOFLAGS=-p=2 timeout 150 go test -count=1 -run 'TestAmmo|TestOldBattleSavesOpen|TestBattleSettlesOnce|TestPilotRescue|TestPatrolsUsuallyWin' ./internal/game ./internal/battle`, then `make` and `make test` with the same Go limits. These passed, as did `GOMAXPROCS=1 GOFLAGS=-p=2 timeout 240 make test-web`. The browser smoke test retained tick 12 across reload and restart. The specific ammunition checks ran in the desktop suite.
- **Next playable step.** Compare an armed sloop and frigate over several passages with the same resupply budget. Check whether crews buy a reserve or sell every sealed crate. Hold can price partial resale if desired. The siege lane needs to decide when the gunner may open powder pledged to the fort before bringing the same rules to Coral Gate.

## Practice trial · 29 December 2026

**Scene and stop rule.** Start abreast of the practice brig. With five rounds, fire three guns and decide where to spend the last two. Compare an early shot with a close stern rake. Revise if either battery can spend those rounds again, changing shot costs ammunition, a miss is free, the opponent ignores empty stores, or a captain cannot see the last volley coming and still board or sail clear. Keep the voyage frozen and replay from the original setup.

## Try it in under two minutes

1. Run `go run .` and press **B** at the title. Both ships start with 36 rounds. Click **Ammo** or press **L** once for five rounds each. A second press leaves you empty against five. A third restores 36. **N** changes the opening and **V** the rival. **R** restarts with the selected supply.
2. With five, press **Space** to start. Click the starboard guns. The first shot at four lengths has a 36% chance per gun. The amber count falls to two. The two solid balls and one outline show what the next side can fire. Hold course until starboard reloads and press **Space** to spend the last two.
3. Restart and try saving the last two. Before starting, tap **D** twice to order 045°. Press **Space** twice to start and fire. About eight and a half real seconds later at normal speed, tap **D** four more times to order 135°. As you cross the green water behind the brig, look for **STERN RAKE** on the port guns and press **Space**. Round shot can rake within three lengths.
4. When empty, press **B** to call the boarders. Match course and speed in the gold water, or break away beyond 7.5 lengths for six seconds. **Y** twice strikes your colours. The result shows how many rounds each ship fired.

**Owner feedback.** The owner found a brig hard to catch after one hit and wanted faster ships to be able to escape. See the [chase comparison](duel-sail.md#which-ship-gets-away).

## What happened on screen

I ran the desktop game with scripted keyboard and pointer input. I clicked [Ammo for five rounds](career-ammo-five.webp), started with Space and clicked the starboard guns. Three balls left together. The count dropped to two while the first volley was still in the air. On the original heading the last two missed. I struck while they were in flight. [The result counted all five](career-ammo-spent.webp). On restart I chose zero and called the boarders. [Gold boarding arcs appeared](career-ammo-board.webp) with both gun panels red and no shot buttons.

On the second course the port guns turned green at 2.8 lengths. One of the last two rounds hit. The brig's displayed hull fell from 97 to 89. The amber count turned red and the advice changed to boarding or breaking away.

![The port guns can rake with only two rounds left](career-ammo-rake.webp)
![One round hit and the crew can still board](career-ammo-hit.webp)

To reproduce the crossing from the repository root, use the [desktop runner](../../../internal/game/playthrough_tool_test.go). It uses temporary saves.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 PLAY_DIR="$PWD/dist/ammo" \
  PLAY="B L D D Space Space wait:505 D D D D wait:240 shot:rake Space wait:45 shot:hit" \
  timeout 180 go test -count=1 -tags play -run TestPlay ./internal/game
```

For the reload check, try **5** for chain or **6** for grape. Press once to queue the next load or twice to change it now. The reload bars restart without spending a round.

## Scripted checks

The focused checks, `make` and `make test` passed on macOS. The first suite run caught a moved boarding-practice button. Ammo now sits below the original controls, and the original boarding tap works again.

Run `timeout 120 go test -count=1 -v -run 'TestAmmo|TestBattleSettlesOnce|TestOldBattleSavesOpen' ./internal/battle ./internal/game`. The [rules checks](../../../internal/battle/ammo_test.go) cover short loads, wrong arcs, both batteries, all three shots, damage, interrupted reloads, misses, simultaneous releases, striking with shot in flight, restart, replay, boarding, escape and stalemate. The [practice checks](../../../internal/game/duel_ammo_test.go) exercise keys and taps, prevent a refill under way and compare the voyage before and after the fight.

`TestAmmoTrial` ran both tactics against the green brig with 36 rounds apiece. The four existing open-water starts used seeds 1 through 4 in order. The observation window was five minutes of battle time. Each pair below gives **sloop / brig rounds fired**.

| Orders | Upwind | Downwind | Ahead | Astern | Sloop wins | Net brig hull lost per sloop round |
| --- | --- | --- | --- | --- | --- | --- |
| Cross her stern | 15 / 11 | 15 / 30 | 15 / 18 | 15 / 0 | 3 of 4 | 4.06 |
| Trade broadsides | 26 / 33 | 21 / 29 | 12 / 24 | 27 / 28 | 0 of 4 | 2.36 |

Crossing spent 60 rounds for 243.3 hull points across four fights. Trading broadsides spent 86 for 202.7. Neither side emptied a crate in this small sample. The five-round opening exposes the last decision quickly. These runs do not establish crate size, a price, or how often a captain wants to resupply.
