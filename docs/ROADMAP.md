# Playable milestones

These are planning labels. Each row describes a playtest to pass before expanding that system. Start with the [vision](VISION.md) and [first voyage](GAME_DESIGN.md).

| Stage | Deliver | Playtest |
| --- | --- | --- |
| 0.1 Foundations | Assess state ownership, then ship seeded voyages, clock controls, event log, save/resume and price fixes in small PRs | Repeat a route after reload. Confirm the same wind, traders and prices. See a helm response immediately and stop accelerated travel safely. |
| 0.2 Life at sea | Captain, ordinary crew, first officer identity, morale, food, pay, repairs and loss | Budget a profitable round trip. Explain a failed voyage from visible warnings. |
| 0.3 Piracy | Pursuit, demands, surrender, abstract boarding, casualties, prizes and notoriety | Make a living by interception. Escape a stronger vessel by reading the wind. |
| 0.4 The company | Hire heroes, assign roles, earn perks, survive injuries and mourn losses | Replay a seed with different recruits and change plans because of them. |
| 0.5 Living markets | Regional production, consumption, merchant decisions, contraband and contracts | Compare prices after a trader arrives and after it is diverted. |
| 0.6 Allegiances | Reputation, patrols, commissions, bounties, wars and truces | Return to a friendly harbour and find a rival port closed for a known reason. |
| 0.7 Uncharted waters | Partial charts, storms, wrecks, landmarks, treasure and expeditions | Fund a voyage through discoveries alone. |
| 0.8 Rivals | Relationships, ambitions, mutiny, independent captains and delayed events | Meet a former companion whose choices reflect shared history. |
| 0.9 Careers | Backgrounds, ambitions, retirement, summaries, seeds and alternate starts | Finish a career and choose a different strategy for the next. |
| 1.0 Release | Balance, onboarding, audio, accessibility, performance, save compatibility and packaging | Start from a clean install, learn unaided, resume and finish a career. |

## Next decisions

1. Trace generation, randomness, time, identity, UI coupling and persistence in the existing code. Document boundaries and a test sequence before moving packages.
2. Establish a repeatable opening voyage. Record time to first choice, missed inputs, idle stretches and confusing prices. Use the same seed when comparing changes.
3. Prioritize the biggest observed obstacle. Make one visible improvement at a time alongside the simulation work.

## After each playtest

Record the build, seed, controls, window size, intended decision, observed result and next adjustment. Separate measured outcomes from impressions. Check the game in motion for visual changes. Include a quiet crossing and a busy harbour. Can the player identify heading, danger and the next action without opening help?

Update the next slice with the evidence. Remove a mechanic if it consistently adds clicks without changing decisions. Keep detailed plans close to implementation.
