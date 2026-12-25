# A trading sea worth testing

**Recommendation, experimental.** Try a 280 × 280 sea, 16 well-separated ports and 56 merchants. Give every port one nearby scheduled ship, open its export market full and its import market scarce, and increase nightly turnover. Keep a safe, low-paying letter. Make freight and a clean dispatch compete for the same reward. Test this as a new chart, separate from existing careers.

**Measured.** The courier beat both standalone alternatives on 20/20 stock seeds. On this chart the active pirate won 9, the trader 8 and the courier 3. The result is an opening choice, **not sustained parity**. Letters plus opportunistic freight still gave the highest median. On longer runs the safe job beats either risky job at the median. No measured policy took hull damage on a completed crossing. These are scripts, with economic risk and almost no physical danger. They cannot establish fun.

## What the probes actually show

I reproduced the brief's baseline using the supplied tests (baseline.log, seeds 0–29). The 24g prize is a proxy, using 80% of base price on half of every starting cargo, including refusals. It is **not** realized pirate income. The 1g nearest-port figure is an oracle at tick 1500 across all origins, choosing quantity and good with both markets frozen. It is not a sailing result. The 21% denominator is affordable five-unit good/directed-route combinations. See zz_probe_test.go:26,96,129.

| Supplied probe, n=30 | Stock | Prototype (bond) |
|---|---:|---:|
| Deliveries, six requested per seed |180/180|180/180|
| Courier median g/day |12.5|6.6|
| Median ticks per crossing at 0.25 s/tick |154|117|
| Median merchant visible / alongside |11% / 0.3%|57% / 6.1%|
| Median longest empty interval at 1× |119 s|33 s|
| Nearest straight-line distance |69|42|
| Profitable affordable five-unit combinations |21%|34%|
| Best 50g trade to nearest / anywhere |1 / 19g|2 / 39g|
| Opening merchants yielding / proxy resale |62% / 24g|89% / 20g|
| Median first adjacent contact waiting at berth |226 s|55 s|
| Fleet courier title at 1× |159 s|117 s|

The wide map is not the only cause. A ship at the next harbour actively consumes the player's margin. Stronger exports without changing NPC incentives can still leave the first buyer with nothing. A region with nine crates of turnover a night is aggressive. This is a calibration point for three goods, not a forecast for a larger market.

## Matched livelihood experiment

Each cell below uses **20 fresh voyages**, seeds 0–19, six crossings requested per voyage. Each role starts from the same seed within a configuration. Different chart sizes reroll geography, including departure. Units are realized net gold per 240-tick day. Variance is sample variance across seed rates in (g/day)². Failure means net ≤0 for the whole attempt. Short counts unfinished itineraries independently, with overlap possible. Include all attempts, no survivor filtering. Last two columns are medians of each seed's fraction of sea ticks with a merchant in the settled camera and its single longest empty run in seconds at 1×, continuing across instant dock visits.

| Chart and policy | Median | Mean | Variance | Failed | Short | Seen | Gap |
|---|---:|---:|---:|---:|---:|---:|---:|
| Stock courier |10.33|16.13|159.81|0%|0|13.68%|122.12|
| Stock trader |−3.13|−2.60|3.64|90%|0|14.54%|118.50|
| Stock pirate, intercept |−0.53|0.84|23.19|60%|0|13.75%|132.88|
| Stock pirate, passing only |−1.74|−1.78|12.29|95%|0|11.39%|131.50|
| Stock letter + freight |11.90|17.11|152.67|0%|0|13.68%|122.12|
| Bond courier |7.63|8.46|21.50|0%|0|54.83%|31.25|
| Bond trader |8.16|9.82|65.06|10%|0|44.51%|47.00|
| Bond pirate, intercept |9.23|13.94|205.78|15%|1|54.89%|47.38|
| Bond pirate, passing only |6.12|8.24|55.92|15%|0|57.26%|33.88|
| Bond letter + freight |10.78|12.81|75.74|5%|0|54.83%|31.25|

**Interpretation.** Even before tuning, adding cargo beat mail on 14 seeds and tied on six. After tuning, including mixed runs in the ranking gives 8 pirate wins, 7 mixed, 3 trade, 2 mail. No universal winner. Trade loaded on 102/120 departures, up from 41. Interception yielded 254 claims versus 49. Ten of 20 active pirates had at least one refused docking tick. Seed 3 spent 2,904 ticks alongside a closed destination and failed after five crossings. Continuing to rob passing ships can restart the embargo. The unprofitable or flat legs were 24/120 mail, 38/120 trade and 52/119 active pirate. Payroll timing makes legs lumpy.

**Longer check.** Same rules for 18 crossings, no upgrades. Repeating seeds 0–19 gave medians 7.89 mail, 6.06 trade, 5.26 active piracy, 11.00 mixed. On unused seeds 20–39 the corresponding figures were 6.57, 4.31, 5.77 and 8.51, with 1, 5, 4 and 1 nonpositive runs and 1, 2, 3 and 1 incomplete. Seed 38 failed to plot the first leg in all roles. That trader had already bought 22g of cargo and stopped after 61 ticks. Counting unsold goods at zero drives the holdout trader mean to 0.04g/day. Pooled change divided by pooled elapsed days gives 4.71. Preserve the blocked departure as a failure. Check alternative destinations, inventory liquidation and longer retry windows before interpreting tail risk. The decline on the original seeds suggests opening cargo, accumulating embargoes and repeat-route saturation deserve separate tests.

### Policies and accounting

- zz_world_test.go:15 uses newVoyage via fresh, standard 50g/12 hands/four food, one supplied officer XP to enable navigation, reserve payroll, pay arrears and replenish toward four at each departure. Net = ending purse − 50 − arrears + 2 × (remaining rations − 4). No credit for unsold cargo, standing or XP. Payroll as billed. No pro-rating the next payday. No repairs, upgrades, commissions, contracts, smuggling, salvage, combat or discretionary spending. The supplied courier instead stocks toward eight, counts cash and uses the upper middle observation for even samples. The matched experiment uses ordinary median.
- Mail takes the first navigator route. Trade parses only the **displayed** five-unit tip strings for the two offers and takes the largest positive tip (first wins ties), otherwise sails empty to the first. It buys five and sells everything at arrival with normal per-unit repricing. No distant stock reads by the policy or knowledge of arrivals. The game itself computes tips from both markets (company.go:297,550–565). The bot marks the named port directly to simulate chart selection and bypasses menu navigation. Mixed takes mail and only the first route's positive tip.
- Raid claims every divisible adjacent shipment that would surrender. Hunt also intercepts the nearest visible untried target carrying ≥4 with fewer hands, once per ship per crossing, for at most 45 ticks per chase in the first 400 ticks, while carrying <8. Both still claim adjacent targets while waiting. They check the actual shipment response and hand count, then use hail, demand and claim. Hunt sets the intercept order directly and flies the regular pursuit simulation (helm.go:273, demand.go:39–62, delegated_pursuit.go:17–62). This is faster and more attentive than human input.
- All use real processTick, dock restrictions, ship collisions, wind and markets. Resume pauses, retry unsuccessful course starts every 12 ticks and stop after six consecutive unsuccessful retries, a non-map interruption or 3,000 ticks per leg. No manual escape. Look through window.GetViewportRegion (cmd/window/window.go:70), including partial cells, excluding cutters and effects. Visibility includes hunting and waiting, and is not unique encounters or time noticed at high speed.

## Sweep and exact edits

Median g/day, 20 seeds × five policies per row. Seen and gap are the mail policy only. Changes accumulate down the table except where indicated. Each named variant is generated by variant.py from stock/*.orig. The prototype left in place is **bond**. The new fitting ladder below is a proposal only.

| Variant | Change | Mail | Trade | Hunt | Mixed | Seen | Gap s |
|---|---|---:|---:|---:|---:|---:|---:|
| base |800² / 30 / 150|10.33|−3.13|−0.53|11.90|14%|122|
| dense |280² / 16 / 80|22.50|−1.96|4.77|26.59|38%|42|
| district |26 spacing, 36 regions, 6 nightly, new stocks, prices and letters|6.28|7.80|8.53|12.41|39%|57|
| lanes |two local ships per port|6.12|1.94|10.17|8.37|57%|35|
| open |two open approaches|8.28|2.11|10.27|9.53|66%|21|
| coast |one local per port, 56 total|8.36|1.47|10.51|12.92|50%|33|
| packet |three approaches, 9 nightly, 12 max freight|7.63|8.16|14.28|14.25|55%|31|
| reach |packet at 320²|7.18|4.96|9.69|13.81|45%|39|
| bond |packet at 280², 16g fine and freight charge|7.63|8.16|9.23|10.78|55%|31|
| levy |bond with 20g fine and 10 nightly|7.63|8.16|7.96|11.02|55%|31|

- **World.** cmd/common/common.go:11–14, cmd/town/town.go:182–243. Use the first 16 of a seeded permutation of all 30 names. Square dimensions divisible by surveySize 4 (survey.go:15–25). Same noise scale 60, water thresholds and connected seas (cmd/world/world.go:47,183). Require Chebyshev distance ≥26 between town centres and three of eight straight six-step ocean rays from a centre. These can be adjacent directions. They guarantee neither wide channels nor separate paths. The rejection loop lacks an attempt cap. Add a bounded fallback and fuzz more seeds before release.
- **Traffic.** cmd/npc/npc.go:178–252, cmd/world/world.go:166. Preserve initial random route draws. For each of the first 16 ships use a distinct origin and nearest separate port by Chebyshev distance, first in list wins ties. Trace the ordinary unoccupied traderStep from adjacent water toward that port and reserve a unique ocean cell starting at zero-based step distance/2. Two-ship variants use thirds. Fall back to a random deep spawn. The other 40 are ordinary random-route traders. Still two-ended shuttles. Initial loads are rolled at sea, not deducted from the origin, a one-time supply injection. On repeat, NPCs dump the entire load, skip reloading that good, forecast up to three nights and maximize positive marginal profit subject to stock slack 2. Empty return legs count as visible (cmd/npc/trade.go:11–55). No spawning tied to the player.
- **Markets.** cmd/town/town.go:151–155 and industry.go:8–39. Keep the repeating (x/36 + y/36) mod 3 districts using integer division. Powder consumes rum, cloth consumes powder, rum consumes cloth. Start product at maximum, demand at minimum, third good random. Make and consume up to nine per midnight, respecting production cap, existing surplus and zero floor. economy.cfg sets 50–155% bands, 90% bid, 5–12 NPC freight. Missing config still falls back to stock cmd/economy/config.go:35. No change to sailing.cfg, per-unit price algorithm, flagship hold, wind, map camera or starting wallet.
- **Mail and enforcement.** courier.go:20–24,38,108–117,142–203 and customs.go:12–17. Gross 4 + floor(water steps/11), less signing share if applicable. Deduct 1g per cargo unit still aboard at delivery down to 1g. A timed contract exempts the hold, even if expired. The job keeps its signed gross after share. The displayed dock, crew and helm payment follows current freight (company.go:546, company_menu.go:213, helm.go:373–378). Customs and patrol cap 16g. Zero cash still evades collection. Version 3 and four graduate slots (voyage_save.go:22, training.go:15).

**What failed.** Density alone allows seed 2 to cycle six letters for 48g in 75 ticks, before one meal. Local lanes raised contact but competed away the same five-unit opportunities, and ports jammed (seeds 11 and 13 in lanes). Extra ships also create false traffic when sailing empty. Packet's freight cap makes only a 12-crate opening ship strong enough to refuse a standard crew, so the starting fight decision is rarer. With 16 hands the player can bully all normal starting loads. Do not ship that side effect without trying independent escort strength. A bigger fine alone will not make sailing dangerous. Levy did little for trade. The 320² reach alternative did worse for trader income. These are multi-variable tests, not individual causal estimates.

## Gold ledger from code

Stock unless specified. The code references use prototype line numbers. Sources include conversion of inventory, so do not add sale receipts to cargo profit a second time.

| Credit | Amount and trigger | Evidence |
|---|---|---|
| Opening endowment |50g standard, 46 long passage, 34 prize crew, 0 hardship. These are alternative starts.|economy.cfg:2–4, departure.go:68–79|
| Letter |8 + floor(shortest navigable steps/10), nearest for navigator or second for quartermaster. Deduct 1–4g generated share at quote for second. No deadline. +1 delivery XP and destination standing.|stock/courier.go.orig:29–36,98–106, company.go:137, training.go:73|
| Timed cargo |Three demanded units removed for 3× base, rum 15, powder 24, cloth 18, plus letter. Due within ceil(steps/24) days. Miss it and keep goods, still collect letter.|contract.go:10–21,64–90|
| Merchant |Sell to a town at its current bid per unit. Purchase is the inverse cash flow at ask. Reprice every unit, including batch actions.|cmd/economy/market.go:89–117, pricing.go:5–46, dock_ui.go:134–167|
| Smuggling |Three imported demand goods on a letter, no contract settlement or active cutter, once that visit. Normal three bids **plus 6g**, +3 notoriety.|dock_ui.go:637–647, contraband.go:9–12,59–74|
| Prize and bounty |Demand, clash, boarding and battle pay no immediate gold. Claim floor(load/2) capped by space, optionally give crew one unit for up to 8 morale. Sell normally. Named bounty adds 10g on return to issuer after claim.|cmd/npc/demand.go:19–42, demand.go:66–101, bounty.go:10,121|
| Sloop |Trade or successful commissioned raid sells up to five at real destination bids, less separately paid expenses. Patrol pays 2 per distinct merchant within 12, max five or 10g. Survey gives XP only. No passive daily stipend.|fleet.go:15–18,373–417, sloop_raid.go:29–60, sloop_patrol.go:8–12,60–69|
| Exploration |12 per recovered wreck, 18 per buried chest, then optional ridge trail +16 for 12h and two meals plus intervening midnight. Each once where generated. Up to 46 per complete chain. Spring gives a kit and morale, hideout gives food.|wreck.go:28,162–172, treasure.go:23–44,117–125, expedition.go:17–24,52–55,162–168|

Stock bases rum/powder/cloth 5/8/6. Stock ranges 10–30/8–25/12–28. Ask interpolates high to low across clamped stock, rounds the percentage then floors to whole gold. Bid floors again. Stock 65–135% asks 3–6 / 5–10 / 3–8 and 80% bids 2–4 / 4–8 / 2–6. Bond asks 2–7 / 4–12 / 3–9 and bids 1–6 / 3–10 / 2–8. These are endpoints, not promises for a whole lot.

| Debit | Amount and trigger | Evidence |
|---|---|---|
| Food and pay |2g per ration by hand or standing order, capacity eight. Six portions, +0/2/3 with cook. Nightly ceil(aboard hands/2) portions. Every second midnight pay ceil(all hands/2) including wounded and dispatched, plus arrears. Standard ongoing cost averages 5g/day. Reserve holds back next pay. Mutiny bonus costs one payroll plus arrears without canceling next payday.|upkeep.go:6–32,75–94,144–161, galley.go:5–41, provisions.go:15–20,107, mutiny.go:43–51|
| Hiring |4 per ordinary hand up to 18. Specialist 12 less captain and first officer bargaining bonuses, each max(0, pair sum−10) divided by two rounded down. +5 for sponsored XP. Promotions convert a hand for free.|recruit.go:9–12,53–100, profile.go:28–41, interview.go:5, training.go:93–105|
| Repairs |ceil(damage/10), carpenter subtracts one if cost >1. Kits 2 each, three slots, patch 10/15/20 with boatswain.|hull.go:15–21,53, sea_repair.go:6–8,28–55|
| Equipment |Fine sails once 40 for base speed 0.55→0.65. Capstan 8 per fitting, full watch 8→6, berths 18→12, no removal refund.|dock_ui.go:580–591, capstan.go:6–23,39–56|
| Shore and fleet |4 to establish or move a five-unit home warehouse. One 12g sloop. Dispatch or recall 3 minus assigned hands (0–2), so 1–3 per leg. Buyback 6 after missed pay, −2 trust.|home_port.go:11–29,49–62, fleet.go:15–18,76–82,183,222,508, sloop_loyalty.go:5,75|
| Enforcement |Up to 8 per catch, limited by cash. Unlicensed demand +1 notoriety, cutter attempt every third point. Flag −1, −2 closes ports two days with possible patrol. Reoffending resets expiry. Standing itself has no gold fee.|customs.go:12–17,30–37,83–85, patrol.go:26–60, standing.go:10,39–70, demand.go:39–59|

**500g today.** A standard crew can spend 40 + 8 + 12 + 4 = 64 on the permanent sail, capstan, second ship and home. Add 6 for three kits and 8 to top four rations up to eight. **422g left** before hires or cargo, over 84 days of ordinary operations if replenishing as needed. Even three sponsored hires before discounts leave 371. Hiring six extra hands costs 24 but conflicts with the fitted capstan. The 20-slot flagship cannot even spend 201g on a single stock-market load at the highest possible ask. Dispatch also needs a trusted separate helmsman (fleet.go:89–105). Gold cannot buy that trust or another flagship.

## Proposed spending ladder and risk

**Design opinion, unimplemented.** Price against median net per completed leg on the 18-leg repeats, about 4g for mail, 4g for trade, 7g for active piracy and 6g mixed. Use **4–7g per leg**, rounding voyages up. Keep the initial 50g liquid as a planning budget for stock, wages and a fine. These are replenishment times from earned surplus, not enforced unlocks. A captain can spend starting money immediately. Keep the crew collective and let any qualified hero serve independently.

| Step | Increment | Legs | Decision |
|---|---:|---:|---|
| First fitting |16g|3–4|Geared capstan at current tradeoff or shallow-water lead line warning a turn earlier. One utility slot.|
| Specialist fitting |32g|5–8|Choose +0.05 hull speed, a protected four-unit cargo locker against loss, or a reinforced rail reducing boarding wounds by one. Require a visible loss mechanic before selling protection.|
| Trading sloop |48g|7–12|Current five-unit companion ship with current trust, helm, dispatch and payroll constraints. Compare to a flagship refit.|
| Replace starter |72g net of trade-in|11–18|Packet cutter (12 hold, 0.62 speed, 10 berths), coaster (28, 0.50, 14) or privateer (16, 0.55, 18 with better gun coverage). No free hands. Capstan cannot add berths.|
| Second fitting slot |56g|8–14|Fit a second distinct specialization. Charge its fitting separately.|
| Career ship |120g net|18–30|Two-slot brig, 26 hold, 0.57, 18 berths, needs 12 ready for full speed. Faster cutter and bigger coaster retain niches.|
| Optional home investment |80g|12–20|Expand five-unit warehouse to 15 and post dated nearby bids on return. No remote live-price omniscience.|

A 500g career purse could cover the sequence plus a second 32g fitting (456g total) with 44g left. Don't require every step. Test the 16/32/48 choices first. Adding hold alone is weak when five units can erase the margin. Test split loads and two-stop itineraries before building a brig. Patrol income of up to 10 minus 1–3 per dispatch may trivialize this ladder in the denser chart. Measure parallel fleet income separately.

**Next tuning experiments, in order.** Fix routing first. Preview an alternative open berth or destination after a failed plot and show the cost of waiting out an embargo. Test a trader choosing by expected gain per hour instead of largest five-unit gain. Offer a third buyer via a dated tavern report. Do not raise all bids until that test. Make the freight exemption cover only three delivered contract units and display the net mixed reward before buying. Otherwise signing, expiring or transferring goods to the sloop can dodge the fee. Try a 12g fine plus confiscation of one identifiable stolen lot, with a readable warning and a visible safe port. A 16g penalty against a 6g smuggling premium is particularly harsh. Add a higher-paid timed dispatch with partial late pay before threatening ordinary mail. Keep the safe job as a recovery option. Explore escorted rich ships and warning range before increasing cannon damage. These proposals need new measurements.

## Compatibility, tests and replay

**Measured on macOS, Go 1.26.4.** Stock make and make test passed (baseline-build.log, baseline.log). Final make passed. Final make test failed (build.log, prototype.log). The root package stopped at boarding_test.go:100 after eight failures when the fixture dereferenced a missing merchant. The town package failed TestRegionalIndustry, whose expected ±3 and 80-tile boundaries changed (cmd/town/industry_test.go:9–32). Other packages passed or had no tests. All six supplied diagnostic TestProbe functions ran separately on bond and passed as scripts. TestProbePrizes still samples to 790 on the smaller chart. InOcean excludes out-of-bounds cells, but use actual crossing visibility for tuning.

Isolated root tests, excluding the supplied probes and new lab tests, gave **185 passes, 60 failures including nine panics**. The full list, first error and source line for each are in results/bond-tests.txt. Individual failing traces sit in results/bond/Test*.txt. The main causes below group by dependency. A stopped scenario can mask a second defect.

- World coordinates, route length and time changed. Old chart taps, guide names, waypoint, provisions, wind, watch, storm, expedition, wreck, homecoming and recruitment sequences no longer reach the scripted event. For example home_port_test.go:23–26 teleports to (192,157), hires, then indexes an absent companion. Fleet tests use the same berth (fleet_test.go:36,350). The nine panics were BoardingKeepsAWatchOnDuty, IndependentTradingVoyage, SloopSurvey, FollowFlagship, HomePort, MemorialAcrossReload, SloopLoyalty, PatrolPayment and SloopRaid (Test prefix omitted).
- Local ships, flags, cargo and starting positions changed. Battle, demand, clash, pursuit, bounty, patrol, faction, injury, succession, mercy and traffic fixtures expect particular captains at particular ticks. Merchant identities derive from spawn coordinates (cmd/entities/avatar.go:142–144). Setup should check the desired scenario explicitly before testing the mechanic.
- Market midnight, company offers, letter budgets, smuggling and timed cargo fixtures assume old regional stocks, prices, route steps or pay. The signing-share alternatives can now tie. Separate contract semantics from golden-seed journeys.
- Changing TotalTowns from 30 to 16 originally exposed 18 potential graduate IDs instead of four, exhausting the test crew. Preserved four slots in training.go:15. Shortened the freight warning after a measured 465px line exceeded 406px. TestTrainingRatesAndPromotionLimit and TestPlayerChoiceLayouts now pass.
- Stock seed 42 opens at Moon Key (347,175) bound for Rum Harbour, 37 steps, 11g. Bond starts at Silver Sound (27,171) bound for Greenhook, 53 steps, 8g. TestSeededVoyagesStayInStep, TestVoyageConnectedByWater and TestSavedSailingOrders pass within the new version. The old checked-in TestFirstConnectedSeasSave and a freshly written stock seed 42 save are rejected with “different chart version”. The new save round-trips. Before bumping the version, the loader rejected the changed economy settings. It also validates market IDs and counts, trader routes, signed reward, survey and discoveries (voyage_save.go:193–210,255–283,373–400,427–465). Do not bypass validation. Retain a versioned old generator and settings for old careers or clearly separate new slots. Version 3 here only separates stock from lab. Do not interchange saves across sweep variants.
- Scripted key replay in results/replay.log, no human or visual assessment. With 1 XP on bond seed 42, Enter J M 2 B Escape bought five rum for 21g, leaving 29. The displayed letter fell to 3g. Escape N sailed to Greenhook at tick 108. Enter paid 3, M 2 V sold for 22. Final purse 54, a 4g gain versus the original tip of 7g trading profit alone. The changing bid mattered.

## Reproducing in this scratch copy

Run from astra-world. **variant.py rewrites the listed lab source files from stock originals**. Keep separate work elsewhere. bench.sh compiles one binary per variant with adjacent cfg files, then runs four disjoint groups of five seeds. Raw results/*.csv columns are SEA, variant, seed, role, completed legs, ticks, net g, visible ticks, max empty ticks, claims, loads, refused docking ticks, nonpositive completed legs, damaged arrivals. stats.py reports the per-seed statistics and rankings. No network or git needed with dependencies installed.

```sh
python3 variant.py base
make && make test
SAVE_PROBE=write go test -count=1 -run '^TestSeaSave$' -v .
for v in base dense district lanes open coast packet reach levy bond
do
  python3 variant.py "$v" && sh bench.sh "$v" || exit 1
  python3 stats.py "results/$v.csv"
done
sh repeat.sh bond
sh validate.sh bond
SAVE_PROBE=read results/bond/sea.test -test.run '^TestSeaSave$' -test.v
REPLAY=1 go test -count=1 -run '^(TestFreightReplay|TestTrainingRatesAndPromotionLimit|TestPlayerChoiceLayouts)$' -v .
python3 isolate.py bond > results/bond-tests.txt
go test -count=1 -run TestProbe . -v
make && make test
```

## Human playtest questions

1. On 42, can a captain predict the freight deduction, distinguish gross from profit, and explain the smaller sale? Can they find both five-unit tips without being taught where to look?
2. Repeat with manual and accelerated sailing. How many **distinct, useful** ships do they notice? Does a busy lane create choices or repeated interruptions? Can they beat the named merchant to market?
3. On 3, do they stop robbing a flag before it closes the destination? Is the next safe harbour legible and worth the detour? On 38, can they recover a blocked plot without assuming the game is broken?
4. After three, eight and eighteen passages, ask which fitting they are saving for and what they would give up. Does a lean crew, sponsored sailor or sloop ever beat the faster ship? Can a losing trader recover without compulsory courier grinding?
