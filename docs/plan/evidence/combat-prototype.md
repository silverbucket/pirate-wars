# A reason to take the helm

**Recommendation.** Keep the sailing map, five-tile escape, two shot types and abstract alternatives. Make the last pass the decision. Tear sails before a wounded trader runs, tack upwind during reload, then turn across its course inside three tiles. Give that manoeuvre a predictable hull advantage and a small cash upside. Prototype in this copy only. The runtime patch is 126 lines added, 36 removed across seven files.

**The supplied 33–42% is accurate for three scripts but seriously understates the original ceiling.** An aimed, rigging-only script won **60/60** before changes, median 9.75 s. The original straight-ahead script actually won zero. After changes, constant rigging timed out 60/60, spinning won 6/60, and tacking plus mixed fire won 54/60 in median 47.5 s with 4.2 mean hull lost. These are scripted outcomes. They measure neither fun nor how quickly a person can learn the manoeuvre.

## What a captain decides today — code observations

Original locations below refer to the untouched files or the saved originals in experiment/base. Line numbers for the prototype follow later.

* Choose a victim and a location. The hail predicts the answer. Hands must **exceed** 6 + floor(shipment/2), normally using fit hands, with a former captain exception. The demand costs one standing and normally one notoriety, with commission exceptions. A refusal persists for the leg. Dismissal costs nothing further (demand.go:25–64,103–165, former.go:160–166, cmd/npc/demand.go:19–50, cmd/npc/trade.go:16–17).
* Each escalation needs space for a prize and adds **two** notoriety. All three lead to the same concession. Claim once for half the current shipment rounded down, capped by space. Sharing costs a unit for up to eight morale. A bounty needs the claim. No weapon damages the cargo (demand.go:66–101, cmd/npc/demand.go:32–50).
* A third point of notoriety can launch customs. Embargoed ports can launch a patrol within seven tiles. Both chase for at most 60 ticks and collect up to 8g on contact. Neither starts combat (customs.go:12–92, patrol.go:26–64). A major fort fires within five tiles according to flag, standing and embargo. An ally cannot finish the fight (battle_fort.go:8–53, original battle.go:221–254).

Let D be the positive excess of enemy hands over ready hands, or zero. The cost medians below come from the original TestProbeBattle across refusing traders on seeds 0–29, including all qualifying ships on each map. See original output.

| Choice | Certainty, price and upside at refusal |
|---|---|
| Clash (J) | Instant guaranteed surrender if hull exceeds 16 + 2D less gunner savings (4–14). Median 18 hull, 5% drag and 2g to repair from pristine without a carpenter. Gunner gains XP. No lethal roll. clash.go:9–44, hull.go:11–21. |
| Board (B) | Instant guaranteed surrender. Wounds 4 + floor(D/2) less 1–3 with a master-at-arms, median four. Leave a fit hand, require leader health above 30 and no blocking fear. Leader loses 30 health. At ≤30 remaining, treat within one day or risk a scar or death. Specialist gains XP. Preserves hull. boarding.go:9–61. |
| Battle (F) | Takes voyage time, risks hull and sinking, can fail or withdraw without refund. Can also cost zero hull. Gunner XP only on victory. If separated, the opponent waits 24 ticks (6 s) for pickup before resuming. A helmsman can close. Original battle.go:93–119,187–286, pursuit.go:85–107. |

**Judgment.** Clash is the best routine shortcut for an intact ship near repairs. Board protects a weak hull at a serious opportunity cost. No strict dominant choice across all states. Even the old Battle can save hull with a good script. Its defect is that maintaining a firing arc and holding R solves the chase, and a guaranteed alternative buys the same goods in zero ticks.

**Inside the original fight.** Pause, trim, turn, hold F/R or withdraw instantly with T. After moving a tile since the last volley, turn within about 46° of either beam. Movement credit persists. No aim lead, powder budget or impact roll. F always subtracts 3 resolve, R subtracts 2 and slows for 16 ticks. Upwind only shortens reload from eight ticks to six. Both shots automatically connect after three ticks if combat continues. Ship and fort target fixed water, so vacate the marked tile and its four cardinal neighbours. The trader circles near 2.8 tiles, favours friendly forts and flees at 3/10. Leaving sight or exceeding five tiles ends contact immediately. The 120-tick cap allows only 30 s (original battle.go:13–23,121–263, battle_ui.go:14–30, input.go:129–153, steering.go:37–88, cmd/npc/engagement.go:19–56, pursuit.go:23–33, wreck.go:80–83). The wind vector points downwind (cmd/sailing/wind.go:7).

## Prototype — exact delta

| File | Added / removed | Behaviour |
|---|---:|---|
| battle.go:13–70,105–186,218–356 | 99 / 23 | Resolve 10→22, limit 120→360 ticks, flee at 3→2. Reload 8→24, gauge discount 2→6. Warning 6→18, ship period 13→24, fort 17→33. Same opening offsets 4 and 2. Warnings decrement on launch, leaving 17 further ticks to move. Shot travel 3, range 5 and surrender wait 24 unchanged. |
| steering.go:61–66 | 3 / 0 | Multiply own target hull speed by 0.5 during combat before ordinary acceleration, turning and wind. Rival pace also ×0.5 in battle.go. Other traffic and clock continue. |
| sailing_tick.go:52–59 | 5 / 2 | Check for hostile contact after movement and pursuit updates outside a battle. |
| battle_ui.go:14–32,88–137 | 15 / 7 | Show base shot values, gauge, proximity and escape cues. Omit T during an ambush. |
| demand.go:124, helm.go:305, hull.go:98–99 | 4 / 4 | Preview victory gold, update rigging advice and remove misleading shoal-only sinking explanation. |

* **Wind and range.** F subtracts 1, plus 1 within three Euclidean tiles, plus 1 with the gauge. Save pressure at launch. A zero field on old airborne shots falls back to 3/2. Existing escort bonus still applies on impact. Gauge requires raised sail, nonzero wind and a projection to the opponent of more than half a tile downwind. It denies a new enemy ship salvo and shortens reload to 4.5 s. Existing fire and forts still land.
* **Rigging.** R subtracts 1 and reduces rival pace to 0.10 from 0.23 before the common multiplier, for 64 ticks instead of 16. Ordinary/flee pace stays 0.63/0.95 before scaling. R buys up to 16 seconds to reposition. Alone it cannot finish 22 resolve within 90 seconds without help.
* **Reward.** I chose an experimental 8g on striking colours, including defensive wins, paid once before cargo pickup. It offsets one maximum fine. It creates gold, can stack with a bounty, and is paid even on release. Keep it separately tunable. The hull advantage is measured. The price still needs testing.
* **Hostile type.** An armed merchant (≥12 hands) under an active flag embargo initiates combat alongside, once per shipment, unless already answered or remembering this captain's mercy. A furled ship at a berth is exempt. Reuses the refused state, stops acceleration, takes the helm and pauses without charging a demand, standing or notoriety. Resume and fight or sail outside contact. An ordinary attack retains T. This is a crew-size threshold on real traders, with no extra fleet or pursuit AI. Customs and patrols retain their original roles.
* **Support files.** battle_test.go +119/−16, combat_probe_test.go +157, docs/ROADMAP.md +11. Experiment helpers total 96 lines of shell/Python, excluding generated overlays, original snapshots, data, patch, images and this report. Run `python3 experiment/diff.py` for source counts.

## Measurements

Seeds **0–59**, 60 per row per build, 1,200 main fights. Fresh game each time. The supplied setup teleports a full-sail captain beside the first eligible refuser, starts via hail/demand and removes the cutter. It does **not** guarantee open sea. Fort, shoal, other traffic, wind drift, upkeep and damage remain live. Same starting conditions per seed across policies. The bot makes one decision per tick, auto-resumes and tries to fire at every legal opening. Steering is capped at 15 held increments per tick (about 21°), without human tap delay. See zz_battle_test.go:14–34 and combat_probe_test.go:18–157.

**W/S/E/T** count concessions, player sinkings, separation (range or lost sight), and timeouts. A win means a concession. Pickup is measured separately. No voluntary withdrawals. Hull is mean points lost over all starts, including environmental damage and 100 for sinking. Seconds are median simulated time over all starts, 0.25 s per tick, excluding pauses and collection. Even samples use the midpoint of the two middle values.

| Bot | Before W/S/E/T | Win % | Hull | s | After W/S/E/T | Win % | Hull | s |
|---|---|---:|---:|---:|---|---:|---:|---:|
| Idle, furled | 0/0/0/60 | 0 | 76.2 | 30 | 0/60/0/0 | 0 | 100 | 77.25 |
| Straight F | 0/0/60/0 | 0 | 3.3 | 3 | 0/0/60/0 | 0 | 0 | 6 |
| Spin F | 29/0/31/0 | 48.3 | 6.6 | 8 | 6/0/44/10 | 10 | 42.7 | 62.62 |
| Orbit F | 19/0/41/0 | 31.7 | 5.7 | 7.12 | 16/0/42/2 | 26.7 | 13.1 | 57.38 |
| Gauge F | 22/0/38/0 | 36.7 | 6.2 | 7.25 | 23/0/37/0 | 38.3 | 15.2 | 53.38 |
| Chain R only | 60/0/0/0 | 100 | 12.0 | 9.75 | 0/0/0/60 | 0 | 25.5 | 90 |
| Blind mixed | 58/0/2/0 | 96.7 | 5.9 | 7.25 | 54/0/6/0 | 90 | 15.9 | 58 |
| Mixed | 53/0/7/0 | 88.3 | 7.3 | 7.25 | 53/0/7/0 | 88.3 | 16.9 | 56.50 |
| Evade mixed | 53/0/7/0 | 88.3 | 6.9 | 7.75 | 38/0/17/5 | 63.3 | 7.5 | 66.25 |
| Reach mixed | 58/0/2/0 | 96.7 | 5.2 | 7.25 | 54/0/6/0 | 90 | 4.2 | 47.50 |

Orbit picks the nearer beam, closing at 60° and 30° offsets beyond 2.3 and 3.5 tiles. Gauge aims 1.8 tiles windward of the rival while more than four reload ticks remain. Chain and Mixed use that same helm. These and Blind turn right at predicted obstructions. Blind skips the windward offset. Mixed policies use R on intact rigging beyond three tiles or at 3–5 resolve, F otherwise. Evade bears away onto a broad reach inside a danger marker. Reach closes directly on the windward station from over two tiles away, tacking about 50° off the wind to avoid irons during reload.

### What mattered

* **Skill gap.** Reach versus Spin went from +48.3 to **+80 percentage points**. Reach saved 38.5 hull versus spinning after changes. 59/60 Reach fights lasted 30–90 s, the exception a 13.5 s escape. The winner median was 47.75 s. A straight exit remains deliberately fast. Only the furled policy sank on these fresh starts.
* **Target selection.** On the same Gauge helm, mixed shot selection moved wins from 23 to 53 (+50 points) for 1.7 more mean damage. Neither single button matches it.
* **Wind mainly saves hull and time.** Reach and Blind tied at 54 victories. Reach fired 423/591 shots with gauge versus 251/672, took 11.7 less damage and finished 10.5 s sooner. It lost no hull in 42/60 starts. A simple windward offset alone underperformed Blind. In a separate run disabling all three gauge bonuses while retaining sailing physics, Reach fell to 52 wins, 14.6 damage and 74 s. Mixed fell to 39 wins, 30.6 damage and 75.88 s. This measures the combined bonus. Individual contributions remain unknown.
* **Collection check.** With customs left in, Reach won 54/60, averaged 4.3 damage, median 47.5 s, and claimed 53/60 using one normal surrender-window intercept and H/C. Seed 42 yielded without a successful claim in that window. Blind won and claimed 55/60 with 16.0 damage and median 57.75 s. Mean cash after the attempt was 50.13g and 49.47g respectively from 50g, before selling or repairing. Cash includes the fine when caught.
* **Fresh seeds.** After tuning, I ran seeds 60–119 once per selected policy. Reach won 57/60, lost 3.9 hull and took median 47.38 s. Blind won 50/60, lost 11.4 and took 58.38 s. Spin won 8/60, lost 42.1 and took 62.12 s. The remaining outcomes were three, ten and 46 separations respectively, plus six Spin timeouts. No sinkings. These two samples support a time and hull advantage more consistently than a win-rate advantage over competent wind-blind play.

### Reproduction

Run from this directory with the supplied Go dependencies and display. Separate binaries isolate the game's global view. The overlay swaps in saved originals at compile time without modifying source. The main scripts default to ten concurrent processes. Set POLICIES to a space-separated subset for smaller batches.

```sh
export GOPROXY=off
python3 experiment/overlay.py > experiment/base.json
go test -overlay=experiment/base.json -count=1 -run '^TestProbeBattle$' . -v
sh experiment/run.sh before -overlay=experiment/base.json
sh experiment/run.sh after
for variant in nogauge live holdout; do
  python3 experiment/$variant.py > experiment/$variant.json
done
POLICIES='mixed reach' sh experiment/run.sh nogauge -overlay=experiment/nogauge.json
COLLECT=1 POLICIES='reach blind' sh experiment/run.sh live -overlay=experiment/live.json
POLICIES='reach blind spin' sh experiment/run.sh holdout -overlay=experiment/holdout.json
for f in experiment/live/*.txt; do
  awk '$1=="CLAIM"{n+=($4=="true");g+=$5} END{print FILENAME,n,g/60}' "$f"
done
```

Raw before and after files record policy, seed, ending, hull lost, seconds, shots, R shots, gauge shots and close shots. The summary prints ending counts, then mean damage / median seconds / count in 30–90 s for all starts and wins, followed by shot totals. Auxiliary gauge disabled, customs and pickup and fresh seeds use that same schema. The original probe is useful on the baseline only. Its 130-step cutoff truncates longer fights, its printed summary drops the ending counts it collects, and its beam controller can turn six 11.25° marks a tick while subtracting only 0.098 radians per mark internally (zz_battle_test.go:48–79). Its R-then-F policy refreshes R as soon as the debuff expires. Different steering caps and triggers explain the different baseline numbers.

## Regression and scripted play

```sh
make
make test
GOFLAGS='-skip=^TestProbe' make test
go test -count=1 -run '^Test(ArmedTraderAmbush|Battle|UrgentCareAndScars|RepeatedEncountersDuringRecovery)' . -v
sh experiment/check.sh
python3 experiment/capture.py > experiment/capture.json
CAPTURE_DIR="$PWD/experiment" go test -overlay=experiment/capture.json -tags capture -count=1 -v .
```

**Result.** `make` passed. The first `make test` ran the full suite, including the six supplied probes, and reported four failing tests. After the fixes, `sh experiment/check.sh` ran the non-probe suite in groups. All 247 ordinary root tests passed, the opt-in measurement harness skipped as expected, and subpackage checks passed. The final run used these groups and focused replays. I did not repeat the entire coverage run with the long scratch probes. The final berth guard affects only entry to combat, outside the measured duels.

* **Original timing failures.** TestBattlePassesResumeAndClaim (original battle_test.go:41) expected airborne fire at tick 5. TestBattleMovementAndWithdrawal (:82) expected an opening at tick 4. Half sail no longer moves a tile by then. The old four-F surrender at tick 37 and 10→8 rigging assertion would also be impossible. Both fort tests still passed. See initial sequence.
* **Two additional regressions in the full run.** At seed 42, tick 938, the third merchant (13 hands) initiated combat at the berth after the second demand triggered an embargo. TestRepeatedEncountersDuringRecovery failed in the clash and board branches at repeated_encounter_test.go:94. TestUrgentCareAndScars failed at wounds_test.go:42 because that same boarding never wounded the leader. I exempted ships furled alongside a dock, retained these tests unchanged and checked that raising sail still exposes the player to attack. See first full run, intermediate run and corrected sequences.
* **Revised coverage.** The first test uses full sail and the mixed helm, preserves the tick-five save with both warnings and a flying shot, verifies payment and closes for the claim. The second fires R at tick six, checks an actual pace reduction and one resolve, then furls under fire and withdraws. Added tests for wind/range at launch and a hostile contact with save/load, unavailable T and actual escape. All six passed (output, battle_test.go:28–247).
* **Test order.** Splitting the final rerun across processes exposed an existing dependency on global ViewType. TestTapRunsButtonAction leaves Dock selected (action_bar_test.go:368–398). TestBootIsTheOceanGame expects the initial map (boot_test.go:20). I reproduced the same failure on the unmodified baseline with `go test -overlay=experiment/base.json -count=1 -run '^Test(TapRunsButtonAction|BootIsTheOceanGame)$' . -v`. Both pass in the normal order. The helper runs Boot in a fresh process. I left both tests unchanged.
* **Seed 8 scripted, no human input.** B, Space, 1 at Crown Reef. At tick six I saw two overlapping red markers, 99 hull, a ready F −2 / R −1 and the fort backing the trader (opening). R left torn sails, 21/22 resolve and 5.2 s reload at tick nine (shot). Customs occupied the sidebar, hiding the longer combat advice. A, 13 more ticks, then T returned to ordinary sailing. In the longer mixed-fire replay, surrender arrived on tick 193 with 71 hull and 50g after the fine and award. Space, then H enabled claim. In a second fixture an armed trader from an embargoing flag placed east of the starter interrupted travel set to 64×, paused and survived reload. Space and 1 escaped on tick 19 with one hull lost. This forced contact says nothing about natural encounter frequency.

## What failed, risks and human questions

* First pass kept the old flight threshold and let the rival always launch. With 14 warning ticks and 48 ticks of torn sails, Mixed won 36/60, losing 33.3 hull on average and 31.4 even in victories. Second pass combined gauge protection, later flight and stronger rigging control. Mixed won 51/60 with 20.6 mean damage. Extending warning to 18 and excluding furled ships from protection yielded the final results. Multiple variables moved together. I would keep these as tuning observations, not individual causal estimates.
* The strongest remaining exploit is knowing the periodic firing tick. Gauge protection checks sail setting and position, so a blocked ship with canvas up can deny fire. Holding R can now trap beginners in a losing 90-second loop. An instant T still cancels pending danger in a voluntary fight. A straight escape is cheap, and a merchant that attacked remains refused if re-hailed. Test these before deciding whether to change disengagement.
* Halving only the duelists' speed gives turning room but lets ordinary ships and customs move relatively faster. A 60 s battle consumes a day. The probe starts fresh and omits voyage approach, paid repairs, player fatigue, specialist stacking, adverse late-game starts and human reaction time. The 8g award may overpay a captain farming embargoed traders. Save fields round-trip here, but old ongoing battles retain old resolve and age rather than being rescaled.
* **Human gate.** Give an unaided player the seed 8 opening. Can they tell a pending enemy shot from a fort shot, recognise why the windward pass worked, time R before flight and get alongside afterward? Does a 4.5–6 s reload give room to plan or feel like waiting? In a normal voyage, is an embargo ambush legible and escapable before it feels arbitrary? Offer the same refusal with and without the 8g award, then ask when they would deliberately spend a minute sailing instead of paying 2g to repair a Clash. Resolve those questions before adding more weapons or enemies.
