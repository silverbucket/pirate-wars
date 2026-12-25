# Delegated sailing before and after CR-2

Made on 25 December 2026. *Before* is commit `08a4d1d`. *After* is the CR-2 branch built on it. A script sailed both. No person did.

**Question.** CR-2 merged the helmsman, lookout and navigator into one Navigator. Its stop rule says to restore the old helm rule if delegated sailing gets worse.

**Method.** Fifty seeds. On each, the ship took the first letter offered, gave the officer a port route and sailed until arrival. Each seed is compared with itself. A ratio under 1 means the new version arrived sooner.

| Officer | Compared with | Median time ratio | Mean | Range | Slower on |
| --- | --- | ---: | ---: | ---: | ---: |
| 1 XP | The same officer before | 0.914 | 0.846 | 0.436–0.986 | 0 of 50 |
| 1 XP | Before, with a second officer as helmsman | 1.000 | 0.925 | up to 1.121 | 16 of 50 |
| 5 XP | The same officer before | 0.920 | – | – | 1 of 50 |
| 5 XP | Before, with a second officer as helmsman | 1.000 | – | up to 1.093 | 16 of 50 |

Every ship arrived. None took hull damage in either version.

**Reading.** One Navigator now does about as well as two officers used to. The worst case is 12% slower than the old two-officer crew. The stop rule wasn't triggered.

**Not covered.** Pursuit, squalls, sailing with too few hands, and any hull but the sloop. The script wasn't kept in the repository.
