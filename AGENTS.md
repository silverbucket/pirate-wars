# Pirate Wars development

Read [the roadmap](docs/ROADMAP.md) before planning gameplay changes. The design describes future play. Verify current behavior in the code.

Keep each slice playable. Prefer the existing sailing, trader and market systems when extending the world. Keep ordinary crew collective and named heroes independent of assignments.

Run `make` and `make test` for the CI checks. On headless Linux, use `xvfb-run make test` for the test step. For changes to controls or presentation, also play the affected sequence and record what you observed. Update the roadmap when evidence changes priorities.
