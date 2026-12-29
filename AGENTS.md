# Pirate Wars development

Read [the career plan](docs/plan/README.md) before planning gameplay changes. Start with [its foundation](docs/plan/00-foundation.md), which holds the owner's decisions and shared numbers. Several threads build it at once, so follow [the lane rules](docs/plan/lanes.md). [The roadmap](docs/ROADMAP.md) records what was built before the plan. The design describes future play. Verify current behavior in the code.

The root holds only `main.go`. The game is in `internal/game` and its shared packages sit beside it in `internal/`. Never add Go files to the root. Art and sound are embedded from `assets/assets.go`.

Keep each slice playable. Prefer the existing sailing, trader and market systems when extending the world. Keep ordinary crew collective and named heroes independent of assignments.

**Make the player feel like the captain.** Apply [this design rule](docs/plan/00-foundation.md#play-the-captain) to every player-facing change, including existing menus you touch. Show the situation through the people, ships and places involved. Let the player act there. Explain the stakes in natural sentences, put the relevant figures beside the order and show what changed. Cut needless clicks and cryptic fragments. Include this direction in design and implementation handoffs.

Before changing music or sound, read [how they are made](docs/MUSIC.md).

**After every merge**, the thread responsible for the PR must [report back to the owner](docs/plan/lanes.md#after-each-merge) in that thread. Link the merged PR, explain what just shipped and list the thread's remaining responsibilities in order, next task first. Keep the PR watch active through merge so this also happens when someone else merges it.

Run `make` and `make test` for the CI checks. On headless Linux, use `xvfb-run make test` for the test step. Pull requests only compile the macOS build. If you change how it is packaged or finds its files, also run `gh workflow run macos.yml --ref <branch>`. For changes to controls or presentation, also play the affected sequence and record what you observed. Update the career plan when evidence changes priorities, and update a step's status in the pull request that builds it.
