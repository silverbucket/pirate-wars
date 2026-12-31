# Working in parallel

Several threads build this plan at once. Each owns one lane and works down it. The [build order](README.md#the-build-order) lists what each step needs. A lane may run ahead of that list as long as those needs are merged.

## The lanes

| Lane | Steps, in order | Owns |
| --- | --- | --- |
| **1 Builds, saves and ships** | TP-1 → TP-3 with CA-3 → TP-5 → TP-6 → TP-7 → TP-10 | Save format, browser build, `internal/ship` |
| **2 The duel** | TP-4 → NC-1 → NC-2 → NC-3 → NC-4 → NC-5 → NC-6 → NC-7 → NC-8 | `internal/battle` and the practice duel's screen |
| **3 Battle drama** | BD-1 → BD-2 → BD-3 → BD-4 → BD-7 → BD-5 → BD-6 → BD-8 → BD-9 | Scene screen, battle effects, sound |
| **4 Crew** | CR-2 → CR-1 → CR-4 → CR-3 → CR-5 → CR-6 → CR-7 → CR-8 → CR-9 | Officers, hands and crew screens |
| **5 Career** | CA-1 → CA-2 → TP-8 → CA-4 → CA-5 → CA-6 → CA-7 → CA-8 → CA-9 → CA-10 | Calendar, ageing, title and first quay |
| **6 Economy and sea** | TP-2 → ES-1 → ES-2 → ES-3 → TP-9 → ES-4 → ES-5 → ES-6 → ES-7 → ES-8 → ES-9 | Test fixtures, chart, markets, prices |
| **8 The open sea** | OS-2 → OS-3 → OS-4 → OS-5 → OS-6 → OS-1a → OS-1b → OS-7 → OS-1c | Trader routes, price news, letters, `pirate*.go`, prizes |
| **7 Nations and people** | WP-1 → WP-2 → WP-3 → WP-4 → WP-5 → WP-6 → WP-7 → WP-7b → WP-8 → WP-9 → WP-10 → WP-11 | Callings, standing, regard, news |
| **9 The beach village** | BV-1 → BV-2 → BV-3 → BV-4 → BV-5 | `hideout.go`, new village files |

**Lanes 1 to 6 and 9 can start now.** Lane 7 starts once NC-7, TP-7, ES-3 and CA-4 are merged.

## Where lanes wait for each other

| Step | Waits for these from other lanes |
| --- | --- |
| BD-3 | NC-2 |
| BD-5 | NC-5 |
| CA-2 | CR-2 |
| ES-1 | TP-3 |
| ES-3 | CA-1 |
| CR-1 | NC-4 for its effect in battle. The muster panel can land first. |
| CR-4 | ES-3 |
| CR-3 | NC-6 |
| NC-7 | TP-6 |
| TP-8 | TP-5, TP-6 |
| CA-4 | NC-7, CA-3 |
| ES-4 | OS-2, OS-3 (both change the market screens) |
| WP-7 | OS-5 (both change pirates) |
| OS-7, OS-1c | ES-4 |

Later waits are in the build order. **When your next step is blocked, stop and say which step you're waiting for.** Don't build a private copy of another lane's work.

## Rules

1. **Start from `origin/master`.** If it has no `docs/plan/` yet, start from `origin/docs/game-design-review`.
2. **One step per pull request,** aimed at `master`. Use two if the step's document says so. The owner merges.
3. **While a pull request waits,** you may build the lane's next step on top of it. Open that second pull request after the first is merged and you've rebased.
4. **Check before you start.** Fetch, look at open pull requests, and confirm your step's needs are really in `master`.
5. **Stay in your lane's files.** Put new work in new files. In shared files such as `input.go`, `overlay.go`, `action_bar.go`, `splash.go`, `travel.go` and `voyage_save.go`, make the smallest change that works and don't tidy around it.
6. **Lane 2 leaves `internal/game/battle.go` alone until NC-7.** Lane 3 uses today's battle for BD-1.
7. **Lane 1 owns the save format.** Other lanes may add fields. Tell the owner in the pull request.
8. **ES-1 and TP-5 touch many files.** Keep each pull request short-lived and mention it at the top, so other lanes know to rebase.
9. **Need a number or rule another document owns?** Propose it in your pull request. Don't change it.
10. **Update your row in the build order.** If neighbouring rows conflict when merging, keep both changes.

## Using several agents

A lane may use several agents when that gives a better result: to compare designs, build separate files at once, or review with fresh eyes. One agent stays responsible for the lane. Give each helper its own files, and check their claims by running the code.

## Designing a player action

Before adding a menu, describe what the captain sees, what they can do about it and how the world responds. Try the action in the existing scene first. Carry that description into any handoff. When comparing designs, give reviewers the same situation and ask which choice they would make and why.

## Before each pull request

- For player-facing work, [play the captain](00-foundation.md#play-the-captain). Start one action before the change and play through its result. What drew your eye? Whose problem was it? Could you predict the cost, give the order and see its effect without hunting through menus? Try the same task again and cut any step that only repeats information.
- Record the cue, choice and outcome in the existing play notes. If the player needs the author's explanation to understand the scene, revise it before calling it playable.
- `make` and `make test` pass.
- The step's own script checks pass and are real Go tests.
- You ran the game, went through the changed sequence by keyboard and mouse, and included screenshots.
- You say what you didn't check. Bots and agents can't tell us whether it's fun.

## After each merge

The thread that owns a PR reports directly to the owner in that conversation as soon as the merge is confirmed, before moving on. Send one update per merged PR, including merges by the owner or automation.

- **Just merged** — Link the PR and describe what changed in plain language. For gameplay, say what the player can now do.
- **My remaining work, in order** — Number every remaining responsibility assigned to this thread, starting with the next task. Mark anything already underway or blocked, and name the dependency. If the list is empty, say “I have no remaining assignments.”

Use the thread's current assignments and the build order to decide the sequence. Keep other lanes' work and unassigned ideas out of the list. In T3, watch each owned PR through merge. On resuming, check for any missed merge before continuing. Passing checks or closing without merging does not count. Watching gives no permission to merge.
