# CF-5 · The last broadside

29 December 2026. **Playable in practice.** Each ship carries a single supply for round, chain and grape. [Voyage integration](#handoff-to-hold) awaits the cargo work.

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

## Handoff to Hold

- In `GameState.battleSetup`, pass each ship's **actual individual rounds**, including the remainder of an open crate, as `battle.Ship.Ammo = battle.Magazine{Limited: true, Rounds: n}`. Zero with the limit set means empty. The zero-value magazine preserves unlimited fire for existing setups. No voyage, save format, cargo, crew cost or blockade changes are part of this trial.
- During the fight use `Fight.View(side).You.Ammo`. Both sides load independently against one ship's stock. Only a legal release spends rounds. The opponent's magazine is private. Red arcs estimate danger from observed firing times as before. An empty able captain with a strong party closes to board. A trader or an outmatched captain tries to escape.
- After `Fight.Done()`, debit each ship's `Result.Ships[side].RoundsUsed` once inside the existing fighting and encounter checks in `GameState.settleBattle`, beside `KitsUsed` and before prize or loss handling. Do not debit from fire or impact events, from a preview, or on save. An unfinished fight restarts with its original stock. Existing voyage settlement tests exercise that guard for kits. An actual cargo debit still needs a Hold integration test.
- **Next playable step.** Once Hold supports partial lots on both ships, take one crate into two voyage battles. Compare restarting during flight, reloading after settlement and taking a prize. Verify the same exact remainder on both ships each time, including the space occupied by an open crate.
