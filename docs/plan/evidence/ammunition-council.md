# Voyage ammunition · Design council

**Both reviewers approved the same build at 9/10 in round 3.** The council reviewed `ced4eb6` on 30 December 2026. The [integration replay](#integration-replay) shows the encounter screens after the later update from master.

| Reviewer | Round 1 · 187350d | Round 2 · 3e19699 | Round 3 · ced4eb6 |
| --- | --- | --- | --- |
| GPT-6.3 Astra | 8/10 | 9/10 | **9/10** |
| Claude Opus 5.6 | 7/10 | 8/10 | **9/10** |

[Jump to the third round](#round-3--what-can-we-fire). Select any screenshot to inspect it at full size. The first nine pairs below compare the submitted build with the revision made after the first vote.

## Round 1 · What the captain knows

Both reviewers found that a captain could commit to a fight without seeing that the guns were empty. Advice to board could be impossible with eight hands or no fit leader. Opus also found that Quick Voyage and both replacement sloops skipped the starting crate. Astra asked for the hold space to be explained at the helm.

Both liked the shared stock, the cost of a miss, the ability to escape and the way rounds stay with a captured hull. They considered 36 rounds a useful trial size. A full crate gives a sound sloop twelve broadsides, a merchantman nine, a brig six and a frigate three.

## Round 2 · Decisions before and after the fight

**Astra approved the revision.** The fleet could still predict a reload after the last volley and describe the gunner’s occupied space as empty. **Opus asked for another pass.** A merchant’s cargo and the captain’s own rounds could read as one quantity. The warning also needed to distinguish broken guns from empty guns. Both reviewers found the voyage accounting, captures and old saves sound.

The right column shows the revised build at `c163c27`. Both versions ran through the same desktop scenes. The revised fleet screen also includes the crew and prize-captain controls from the updated base branch.

### Leave Santa Luz

Quick Voyage used to skip outfitting the guns. The sloop now leaves with 36 rounds. The helm explains why one space is already occupied.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![Quick Voyage starts with an empty hold](ammunition-council/helm-before.webp)](ammunition-council/helm-before.webp) | [![The helm shows the rounds and the open crate](ammunition-council/helm-after.webp)](ammunition-council/helm-after.webp) |

### Risk the last two rounds

Silas Crane wants three barrels of rum. A sloop normally fires three guns. The first change showed two rounds left. Round 3 makes the size of the broadside explicit.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![The pirate names his price](ammunition-council/toll-before.webp)](ammunition-council/toll-before.webp) | [![The fight order warns of a last volley with two rounds](ammunition-council/toll-after.webp)](ammunition-council/toll-after.webp) |

### Face a pirate with eight hands

The same demand looks different once the guns are empty. This crew falls short of the ten hands needed to board. The order now says so while payment and flight are still available.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![The fight order gives no warning](ammunition-council/empty-before.webp)](ammunition-council/empty-before.webp) | [![The crew reports empty guns and too few hands to board](ammunition-council/empty-after.webp)](ammunition-council/empty-after.webp) |

### Resist a patrol

The French patrol offers a choice. The fight option now shows the state of the guns and whether boarding is possible alongside the diplomatic cost of resistance.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![A patrol asks the captain to yield](ammunition-council/patrol-before.webp)](ammunition-council/patrol-before.webp) | [![The fight option includes the crew’s warning](ammunition-council/patrol-after.webp)](ammunition-council/patrol-after.webp) |

### Hear a merchant refuse

An empty sloop with eight hands used to get advice to board. The warning now reflects the crew aboard and leaves the time at risk visible.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![The merchant refuses and the crew suggests boarding](ammunition-council/refusal-before.webp)](ammunition-council/refusal-before.webp) | [![The crew warns that boarding is impossible](ammunition-council/refusal-after.webp)](ammunition-council/refusal-after.webp) |

### Sell the last crate

At Santa Luz the officer now checks the crew before advising a sale. Here the last crate is sealed. Sell it and this crew will have to run.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![The merchant offers a sale and the officer suggests boarding or running](ammunition-council/sale-before.webp)](ammunition-council/sale-before.webp) | [![The officer warns that selling leaves flight as the only option](ammunition-council/sale-after.webp)](ammunition-council/sale-after.webp) |

### Count the cost of escape

The sloop fired to starboard and sailed clear in 34 seconds. The result accounts for all 36 rounds. Three left the guns and 33 remain. It also reports that the brig fired none and that the gunner broke a seal.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![The old result gives the player’s balance](ammunition-council/finish-before.webp)](ammunition-council/finish-before.webp) | [![The new result reports both ships’ fire and the opened crate](ammunition-council/finish-after.webp)](ammunition-council/finish-after.webp) |

### Take command of Lady Grace

The captured brig keeps 23 loose rounds and ten sealed crates, for 383 rounds in all. The sloop retains its two. The revised fleet screen puts each total beside that ship’s guns as command changes.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![The new flagship and sloop after changing command](ammunition-council/command-before.webp)](ammunition-council/command-before.webp) | [![Both totals appear with the guns on the updated fleet screen](ammunition-council/command-after.webp)](ammunition-council/command-after.webp) |

### Recover from a wreck

The worn sloop and the new sloop both come with 36 rounds. The captain can choose between debt and savings without unknowingly taking an unarmed ship.

| Before · Round 1 | After · Round 2 |
| --- | --- |
| [![Two replacement sloops with no ammunition provision](ammunition-council/rescue-before.webp)](ammunition-council/rescue-before.webp) | [![Both replacement offers include a fighting crate](ammunition-council/rescue-after.webp)](ammunition-council/rescue-after.webp) |

## Round 3 · What can we fire?

**Astra** found the choice between paying three barrels of rum and risking the last two shots clear. **Opus** confirmed that the crew now distinguishes broken guns, short volleys and the merchant’s cargo. Both reviewers accepted the accounting for captures and old saves. They reviewed the code, screenshots and recorded play results independently. I ran the tests and desktop replays.

On build `814fde2`, I replayed the same merchant refusal with healthy guns and then with all the guns wrecked. Both runs started with 36 rounds. The two Round 2 screenshots were byte-for-byte identical. The new version separates the merchant’s ten crates, the five-crate prize and the rounds we can fire.

| Round 2 · Both gun conditions | Round 3 · All guns working |
| --- | --- |
| [![The refusal combines the merchant’s cargo with our rounds](ammunition-council/armed-r2.webp)](ammunition-council/armed-r2.webp) | [![The captain refuses. We have 36 rounds.](ammunition-council/armed-r3.webp)](ammunition-council/armed-r3.webp) |

| Round 3 · Only two rounds left | Round 3 · Guns wrecked |
| --- | --- |
| [![We have two rounds for three guns](ammunition-council/partial-r3.webp)](ammunition-council/partial-r3.webp) | [![The gunner reports that none of our guns work. The crew can board or run.](ammunition-council/wreckguns-r3.webp)](ammunition-council/wreckguns-r3.webp) |

### Answer Silas Crane

The sloop carries six guns, three on each side. The crew now explains the shortage beside the order to fight, before the captain risks the rum.

| Before · Round 2 | After · Round 3 |
| --- | --- |
| [![The fight order mentions two rounds](ammunition-council/toll-after.webp)](ammunition-council/toll-after.webp) | [![The crew has two rounds for three guns and defence costs no infamy](ammunition-council/toll-r3.webp)](ammunition-council/toll-r3.webp) |

### Answer the French patrol

The patrol demands 25 gold. Our gunner’s crate stays aboard. We can see how many rounds we have, what we can do with them and what resistance will cost.

| Before · Round 2 | After · Round 3 |
| --- | --- |
| [![The patrol labels the hold empty and the fight option says 36 rounds](ammunition-council/patrol-r2.webp)](ammunition-council/patrol-r2.webp) | [![The crew identifies the rounds as ours and describes the option to sink or take the patrol ship](ammunition-council/patrol-r3.webp)](ammunition-council/patrol-r3.webp) |

### Compare commands

After taking Lady Grace, look at the preview for returning to Unicorn. The crew warns that two rounds will leave one gun silent on the first broadside. The brig still has enough ammunition for the reload estimate to matter.

| Before · Round 2 | After · Round 3 |
| --- | --- |
| [![Unicorn promises a reload in 37 seconds](ammunition-council/command-after.webp)](ammunition-council/command-after.webp) | [![The preview warns that Unicorn has only two rounds for three guns](career-ammo-voyage-command.webp)](career-ammo-voyage-command.webp) |

### Account for the last space

Press **F** on the fleet screen. The roster now explains Unicorn’s one occupied space. On Lady Grace the ten sealed crates and 23 open rounds are separate.

| Before · Round 2 | After · Round 3 |
| --- | --- |
| [![The sloop says empty alongside one occupied space](ammunition-council/roster-r2.webp)](ammunition-council/roster-r2.webp) | [![The roster identifies the gunner’s open crate aboard both ships](ammunition-council/roster-r3.webp)](ammunition-council/roster-r3.webp) |

### Call the boarders

From the title, press **B**, **V**, **V**, **Space**, then **B**. In the runaway trader opening the red warning says we are in her line of fire. We know her angle, but we cannot inspect her ammunition.

[![The red line-of-fire warning beside the boarding order](ammunition-council/boardtrader-r3.webp)](ammunition-council/boardtrader-r3.webp)

## Integration replay

After the vote, master at `66876a6d` brought new crew comparisons, an option to demand the ship and revised encounter controls. I replayed both merchant refusals and the pirate toll in the desktop game with staged ships, crew and cargo. I clicked **Battle** or **Fight** in each scene. The starting supply matched the crew’s report in all four cases.

| Before giving the order | After entering battle |
| --- | --- |
| [![The merchant refuses the cargo demand. The brig has 18 hands against our 12.](ammunition-council/encounter-merchant.webp)](ammunition-council/encounter-merchant.webp) | [![Our sloop enters battle with 36 rounds.](ammunition-council/encounter-cargo-battle.webp)](ammunition-council/encounter-cargo-battle.webp) |
| [![The merchant refuses to surrender the brig. Our two rounds will not fill a broadside.](ammunition-council/encounter-hull.webp)](ammunition-council/encounter-hull.webp) | [![The amber counter shows two of three guns can fire.](ammunition-council/encounter-ship-battle.webp)](ammunition-council/encounter-ship-battle.webp) |
| [![Silas Crane demands three barrels of rum. Our crew reports two rounds.](ammunition-council/encounter-toll.webp)](ammunition-council/encounter-toll.webp) | [![The same two rounds remain available against the pirate.](ammunition-council/encounter-pirate-battle.webp)](ammunition-council/encounter-pirate-battle.webp) |
| [![With eight hands and empty guns the crew warns that we cannot board.](ammunition-council/encounter-empty.webp)](ammunition-council/encounter-empty.webp) | [![Both batteries are empty and the escape distance is visible.](ammunition-council/encounter-empty-battle.webp)](ammunition-council/encounter-empty-battle.webp) |

The focused encounter and ammunition tests, `make`, `make test` and `make test-web` passed on macOS. Tick 13 survived the browser reload and restart. The scores above apply to the build reviewed in round 3.

## Follow-up after approval

Neither reviewer found a release blocker. I checked the following limitations against the reviewed code.

- **Wrecked guns.** The encounter warning is accurate. Some advice during a battle still suggests firing when rounds remain but the guns are wrecked. Muster and hiring screens estimate reload time from crew, and the market officer can quote remaining rounds without mentioning damage.
- **Short volleys.** With only two rounds and too few hands to board, the crew warns about the short volley. The boarding warning appears once the guns are empty.
- **Open crates.** The transfer page and crowded roster rows count the reserved space without always naming the crate. When only the open crate remains, the disabled bulk transfer buttons can describe that hold as empty.
- **Coral Gate.** Fleet labels show actual stock even during the staged siege, when battles do not consume it.

The next balance trial should compare a sloop and a frigate across several passages on the same resupply budget. The current evidence measures a few fights and cannot establish how often a captain will need to buy another crate.

## How to check the results

The desktop runner used temporary saves, keyboard input and pointer clicks. A local test overlay set up encounters, cargo, crew, the wreck and the captured prize. Each pair used the same staged conditions. For the damaged ship I set gun condition to zero before hailing the merchant. For the escape, the overlay exchanged the opening crate for a sealed one before the first shot. The standard **B**, **O** opening starts with the seal already broken, so its result omits the message about opening a crate.

The focused game and battle tests, `make` and `make test` passed on macOS for rounds 2 and 3. On the third build, `make test-web` also passed. Tick 12 survived a browser reload and restart. See [the play instructions and accounting checks](career-ammo.md) for a replay from the title, practice shots and a comparison of raking and trading broadsides.

The size of the fighting reserve and the cost of resupplying are still trial decisions. Rival ships keep commercial freight sealed and replenish their fighting reserve at port without drawing down the market. The staged Coral Gate relief run retains its own powder rules.
