# 03 · Economy and ships

## 1. What this is for

You have enough for a brig. Buy it today and you can barely crew it. Wait one more crossing and you can fill its hold. The buyer still wants cloth, but a sail you recognize is already heading there. Do you take the shoal passage while you still have a sloop?

That is the test for pillar 1 of the [foundation](00-foundation.md). Gold should buy a new decision on the very next voyage. Trade teaches where to find buyers, which captains to race or rob, and what an intact prize is worth. A pirate still needs a market. A merchant still needs to sail well (pillar 2). A particular rival can cost you a sale, then offer shelter when you lose your ship (3 and 4). Late in life, decide whether the money ashore is enough to quit or enough to risk one last expedition (5). Renown decides the ending.

Build the race for one buyer first. Prove the second hold is worth filling before adding exotic cargo. Treat combat first (P5), months (P1) and loss (P2) as working assumptions awaiting confirmation. All proposed figures below are starting values unless fixed in the foundation. Script results measure rules and failure modes. Nobody has judged the fun of this design yet.

## 2. What exists today

New careers sail chart 4, [the wide sea](evidence/wide-sea.md): 384×384, 30 ports, 30 nearest-route traders and 75 ordinary shuttles. It keeps chart 3’s density and rules. The rest of this document gives the numbers for chart 3.

ES-1 landed on chart 3. The 280×280 sea has 16 ports, 16 nearest-route traders and 40 ordinary shuttles. The chart first coloured home waters, trade lanes and pirate waters. It now shows each port’s flag and the reach of its warships. [Try the opening encounter](evidence/smaller-sea.md). For older careers, download [Pirate Wars Classic](https://github.com/silverbucket/pirate-wars/releases/tag/Classic).

ES-2 checks a course before combining a purchase with departure. An incoming trader gives way in a narrow channel. If the way stays blocked, retry or divert with your goods and orders. A demand names the buyer it would close. At a refused quay you can also wait and see the cost. [Try both crossings](evidence/diversions.md).

ES-3 gives the merchant [three nearby buyers](evidence/five-crates.md) and shows how a rival can change the sale. The post reserves its allowance on signing and adjusts payment for cargo. New bundled jobs are hidden until ES-7. [Forty matched starts](evidence/es-3-crossings.md) put five-crate trade ahead of mail at both horizons.

ES-4 now has a [two-buyer freight trial](evidence/brig-freight.md). Choose how much to buy on the quay, sell the first load and decide whether to take cash for the rest or sail on. On the matched crossing, the extra 20 spaces earned another 30g.

Original audit at `cdf1eaf`. The [roadmap](../ROADMAP.md) records earlier scripts. The [economy experiment](evidence/economy-prototype.md) changes the game only when its patch is applied.

| Keep | Change or remove |
| --- | --- |
| `internal/economy/market.go` · `BuyFromTown` and `SellToTown` walk stock one unit at a time. `pricing.go` rounds the percentage then floors gold. | `economy.cfg` sets 65–135%, 80% resale, 50g and 20 spaces. Change the bands and matching config defaults together. Replace fixed three-element arrays in markets, cargo, home and saves before adding a good. |
| `internal/town/industry.go` · `Industry`, `NightlyChange` move up to three units each way in 80-tile districts. `internal/npc/trade.go:tradeAt` unloads, forecasts up to three nights and loads one profitable good or sails empty. | Classic had 800², 30 towns and 150 NPCs. [OS-2](08-open-sea.md#os-2--traders-who-roam) replaces the two-ended routes. Count loaded traffic separately. |
| `internal/dock/courier.go:ReachablePorts` finds nearby berths. `internal/tavern/rumor.go:PickRumor` and `HelmNote` preserve a dated quote. | `company.go:tradeAdvice` reads both live markets for five crates. `courier.go:letterQuote` pays 8 + steps div 10, less a broker share. `updateCourier` pays and grants XP and standing every delivery. Short loops dominate. |
| `contract.go:signContract`, `settleContract` check three units and a deadline. `contraband.go:smuggle` pays current bids plus 6g once. | Both depend on mail. A contract pays three times base even if the purchase costs more. The [opening audit](evidence/first-session.md) saw 21g out for 18g back. |
| `upkeep.go:upkeepTick`, `galley.go:serveMeal`, `hull.go:checkHull`, `sea_repair.go:patchSize` already charge pay, carry spare portions, wear hull in shoals and reward a boatswain. | Replace one damage bill and hardcoded berths. `dock_ui.go:buyFineSails` adds 0.10 speed for 40g. `capstan.go:refitCapstan` trades six berths for two fewer watch hands at 8g. Remove both independent switches. |
| `demand.go:takePrize`, `internal/npc/demand.go:TransferPrize` take up to half the load once. `standing.go:changeStanding` can renew a two-day closure. `customs.go:chaseTick` takes at most 8g cash. | `TraderHands` derives strength from cargo. Decouple them. There is no captured flagship sale. `fleet.go:buySloop` buys a separate five-space ship for 12g. Hide new dispatch purchases during balance work. `home_port.go:homeKey` buys a five-unit warehouse for 4g. Keep storage separate from banking. |

## 3. The design

### Make the smaller sea pay

Use 280×280, 16 ports. Start from the experiment's 56 traders, one from each port placed halfway along its nearest route, 40 ordinary shuttles. Keep seeded names from the full list. Require centres at least 26 tiles apart by larger axis and three clear six-tile ocean rays. Check actual dockable water and two independent exits from the starting berth by removing each adjacent water tile in turn and testing reachability. Reject a start without two reachable markets of different industries. Try 20,000 candidate centres per chart, then up to eight deterministic regenerations, then a tested fallback chart. Save the resolved chart seed. Reserve distinct water cells. Debit starting freight from real export stock or leave the ship light.

Rank ports by shortest water distance from the starting berth, ties by ID. Count the starting port first. The first four are home waters, the next eight trade lanes and the last four pirate waters. Label each sea tile by nearest port over water with the same tie rule. **The owner has since ruled out coloured zones on the chart.** It shows each port’s flag and the water its warships guard, and names the zone in words. Pass the zones to 05 and 06. A zone changes patrol and buyer opportunities, never the bid by itself.

Two tempting shortcuts failed. Density alone let seed 2 earn 48g in 75 ticks. Two scheduled ships per port consumed the opportunities and jammed seeds 11 and 13. Moving out to 320² also weakened trade. Three rays can share one narrow channel. Guard both observed dead ends.

* **Blocked course, seed 38.** Static distance ignores occupied water. Before offering Buy and sail, run `plannedRoute` for the chosen hull and show another open berth or buyer if empty. Leave ordinary buying available. At sea, retry every 12 ticks, pause after six failures, show time, meals and the nearest open diversion. Retain goods, signed orders and the original mark until the captain chooses. Give departing traffic priority over inbound ships in a one-tile throat. If still trapped, fix placement or traffic before tuning prices.
* **Closed buyer, seed 3.** The old script spent 2,904 ticks refused while new demands could renew the ban. Before a demand show which planned sale would close. Offer a different buyer with a real course, or wait with a running bill and no automatic demands. If no reopening is scheduled, omit Wait. Arrange a reachable free port with 06 for the opening. Recheck its access before recommending it later. Never teleport a shipment.

### Evidence for a different opening

In the earlier 18-crossing run on seeds 0–19, mail earned 7.89g per month, trade 6.06, active piracy 5.26. I reran the sailing simulation with longer careers. The control uses the earlier **bond** rules with the revised bot policies below. The trial deepens each stock band by ten, moves 14 instead of nine per month and limits post office money. Geography and policies match across each pair. These changes were tested together.

**Median realized g per 240 ticks, seeds 0–39.** Each cell includes stopped attempts at their actual stopping time. Short means the boat failed to finish the leg reaching 72,000 ticks (25 years). Loss includes break-even. Counts can overlap.

| Policy | Control 18 | Trial 18 | Control 25 years | Trial 25 years | Trial short / loss | Trial beats mail |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Mail | 7.41 | 2.81 | 7.29 | 1.94 | 1 / 1 | — |
| Trade | 7.34 | 9.85 | 5.39 | 8.21 | 6 / 2 | 36/40 |
| Hunt | 4.35 | 10.05 | 2.62 | 5.85 | 6 / 6 | 32/40 |
| Mixed | 9.44 | 8.73 | 9.30 | 7.64 | 1 / 1 | 33/40 |

All start with 12 hands, four rations, 50g, reserve on and one supplied officer XP. Pay arrears and restock toward four. The scripts retain the two-month payday and generated freight at sea. Mark directly, sail by normal ticks, resume pauses, sell everything on docking. Mail takes the first offer. Mixed adds five of its best positive tip. Trade takes the best positive five-crate tip among the nearest three reachable ports, first on ties, otherwise sails empty to the first. This extends today's two tips and uses fresh destination stock. It overstates what old reports tell you.

The hunter sails toward the first offer, spares that flag and claims adjacent loads known to yield. Chase the nearest visible weaker untried shipment of at least four while holding under eight, up to 45 ticks each during the first 400 ticks per leg. It knows responses and acts instantly. No battles, contracts, smuggling, repairs, upgrades, bank or additional spending. Stop on a screen interruption, 40 failed starts spaced 12 ticks apart, 3,000 ticks on one leg or 1,500 legs. Net = cash − 50 − unpaid wages + 2 × (rations left − 4). Unsold goods count zero. No accrual for future pay. Divide each run by its own elapsed months. For 18 use the earlier stop if necessary.

**Verdict.** Mail lost its lead. Trade barely cleared the target. Piracy missed it. Pooling hunter gold over pooled time gives 9.55, hiding bad starts. Seed 2 spent 40,732 ticks refused. A third run changed only hunter routing. Choose the first open, plottable port of three at departure, falling back to the original if none. Medians rose to 11.02 at 18 and 7.85 long term. Mutiny stopped 25, 30 and 36. Seed 38 still stalled. Try this diversion before raising loot.

In the main trial 38 stopped every role at tick 469, trader down 17g including 15g unsold. Trade also hit retry limits on 6, 13, 22, 25 and 30. Hunters reached mutiny on 5, 25, 32, 36 and 37. Control short counts in table order were 1, 7, 11 and 1. Nonpositive counts were 1, 5, 13 and 1. No damaged arrivals in either group. Real pirates, old news and a larger payroll could erase the gain. These are fixed-sloop careers, with hundreds of instant port visits. Do not infer human session length from them.

Reproduce in a disposable export of `cdf1eaf`. Apply [economy.patch](evidence/patches/economy.patch) with `patch -p1`, then [03-long-careers.patch](evidence/patches/03-long-careers.patch) the same way. For control apply only the second patch's `zz_world_test.go` hunk group after the first patch. Use separate exports. Keep both cfg files beside each binary.

```sh
go test -c -o lab .
# Set SEA=bond in control, SEA=cap in trial, SEA=divert for the hunter check.
SEA=cap FIRST=0 END=40 LEGS=1500 ./lab -test.run '^TestLivelihood$' -test.v
```

`EARLY` gives seed, role, legs, ticks and net. `SEA` adds the variant before seed and diagnostics after net. `STOP` includes view, failed starts, morale and cash. The patch changes the signed reward inside the bot. It supplies no production UI or save support. The original sea patch broke 60 existing tests including nine panics. Do not merge either patch.

### What to put aboard

Use integer division for `(x div 36 + y div 36) mod 3`. District 0 exports powder and needs rum, 1 exports cloth and needs powder, 2 exports rum and needs cloth. These are industries. Danger comes separately from the water traversed. Begin exports at high stock, imports at low, others uniformly seeded in band. Each 240 ticks add up to turnover without exceeding high, then consume up to turnover from imports down to zero. Leave overstock in place. Other stocks change only by trade. Apply once before same-tick arrivals, with simultaneous NPCs ordered by stable ship ID.

| Good | Base | Low–high stock | Turnover | Why take it |
| --- | ---: | ---: | ---: | --- |
| Rum | 5 | 10–40 | 14 | Cheap return cargo after a bad sale. Keep one for a crew request or sell the last crate. |
| Cloth | 6 | 12–38 | 14 | Common fixed orders protect a price. Giving away one bolt can break the lot. |
| Powder | 8 | 8–35 | 14 | Highest early value per space. A full load draws attention and ties up payday money. In ordinary voyage battles the gunner can open a sealed crate for [36 rounds](evidence/career-ammo.md). |
| Timber, later | 4 | 10–130 | 36 | A low-value bulk run for the merchantman. A yard buying timber also accepts two units in lieu of 3g of hull work once per repair bill. |
| Spices, last | 24 | 2–14 | 3 | Six crates concentrate wealth on a fast sloop. One rival can ruin the bid. |

For timber, use the first two home ports by stable ID as sources and first two trade lane yards as sinks. Spices go from the first two pirate ports to the last two home ports. Require those counts in world generation. Other ports start at midpoint for added goods. Keep the basic industry everywhere. Give NPCs the same new opportunities. Cut spices first if powder already fills that role.

For each crate clamp stock to the band. Round `155 − 105 × (stock − low) / (high − low)` to nearest percent, halves up. Ask = max(1, floor(base × percent / 100)). Bid = floor(ask × 90 / 100). Pay the current quote, change stock, repeat. Track actual cost per lot through storage and sell oldest first. Mark stolen units separately at zero cost (the mark is built, the lot costs aren’t). Only purchased lots count for trade deeds. Emit a shortage relief event when a posted good crosses above low + 2 on delivery. Count contracted sales too. Stop on space, cash or inventory limits. Preview on copies. Require confirmation again if the displayed count or total changes. A sale can cross high stock. No profit from buying and selling back immediately.

At docking post fresh snapshots for the nearest three routes in the first slice. Further ports use your last visit or a named trader's departure report. Store port, good, stock, observed tick, source and any known incoming lot. Newer wins. A tavern retelling keeps the original date. Show actual age, projected lot proceeds at reported stock and a second figure if that ship arrives first. After six months hide the profit ranking and label the last bid stale. Unknown means no figure. Never refresh a marked bid just by opening the chart. [OS-3](08-open-sea.md#os-3--news-travels-by-ship) replaces the three fresh reports with carried news.

**One crossing.** A cloth port has 38. Five cost 15g. A buyer with 12 would pay 8 + 8 + 7 + 7 + 7 = 37g. A rival carrying eight gets there first, moving stock to 20. Your five now fetch 27g. With one month crossed, the 50g purse falls to 35, then 32 after wages, then rises to 59. Replace the ration for 2g. You made 7g. Outrunning that ship would have left 67g. If midnight falls between sales, recompute consumption first.

### Letters, orders and illicit sales

The post has a per-captain allowance shared across ports. Start at 2,400 points. Add seven per elapsed world tick to a maximum of 2,400. One gold costs 240 points. Gross is the smaller of whole available gold and `4 + steps div 11`. Reserve gross at signing. Deduct the named broker's share once. Decline to offer zero or negative net. Display the next funded tick. Keep one signed letter, no deadline. Forfeit reserved points on abandonment. Save the balance and update tick across loss and officer changes. Recovery counts too. The new quote replaces the 11g example in 05. A 37-step route offers 7g. No refills from menus or changing ports.

At handover deduct 1g per commercial crate, minimum payout 1g. Record the largest commercial load since signing, including the opening load, to prevent warehouse transfers dodging the fee. The trial used cargo on arrival and permitted zero quotes. Its bots never offloaded en route. A 44-step, fully funded navigator offer pays 8g empty or 3g with five crates. The allowance caps sustained gross at 7g/month. Twelve hands cost 5g/month. A letter helps restart a sloop. It cannot support a large watch. Keep the first delivery's teaching reward. Let 04 and 06 gate repeat XP and standing so empty shuttling cannot farm them.

Replace the attachment to mail with one exclusive choice per departure. Take a letter with speculative cargo, sign a supply order, or promise a tavern lot. Signing the latter two closes mail until completion or abandonment. Keep one active job across ports. Block a second signature on the same visit, including after abandonment. For orders require three demanded crates aboard. Lock payment at three times base plus 3g, due at signing tick + 240 × ceil(shortest steps / 24). Show replacement cost and open-market alternative. At first destination docking through the inclusive deadline, consume three and add them to stock. Late or short pays zero and leaves goods aboard. Warn before a gift or sale breaks the lot. Allow replacement. Never reset a due date by re-marking.

A tavern buyer takes three demanded units at live batch bids plus 6g once on that arrival. Lose the option on leaving, dropping below three after arrival or arriving under active pursuit. Allow legal sale instead. Move the units into stock as for a legal sale. Acceptance of payment reports the incident to 06 for witness and pursuit checks. Use the 8g customs ceiling in 06 on capture. The lab used 16g and the old notoriety rules. Collect available cash and keep the unpaid balance as a lien on future receipts before deposits. Never take a second fine for the same incident. Show the enforcing flag, fine and nearest safe buyer before confirming.

### What pirates know

Use the [world plan](06-world-people.md) for sight, protection, strength, pursuit and surrender. Start with its visible waterline bands. For the value test extend the selection rule with a public loading report. Record declared value as the sum of base × units at departure, excluding gold, stores and hands. At the quay show who can see it. A pirate observing departure or carrying a matching shipment report no more than 240 ticks old uses the higher of visible band and declared band (0 below 25g, 2 at 25g, 3 at 60g). Otherwise use waterline alone. Unknown contents stay unknown. A concealed lot contributes weight but no declared value. Clear reports on shipment change.

Five cloth in a sloop already reach band 2. Three spices in a brig look light but rate 3 to the pirate watching the quay. Keep the minimum two transferable units and protection checks. No extra spawn or combat buff. Start with a real pirate on a lane. Only add a second in pirate waters when a player can explain the first turn. Compare pursuit rates at equal hull, load count, lane and traffic with cheap versus rich declared cargo.

### The yard

**Playable ES-4 slice.** The [shipwright’s trial](evidence/brig-progression.md) offers the brig for 120g and hires the missing hands for 4g each. The sloop stays in your fleet. Sell her separately or crew her to guard letters. The exchange and trade credit below remain proposals.

Use the [combat plan](01-naval-combat.md) for turns, polar speeds, shoals, resistance, gun arcs and stations. For chart travel scale the existing sloop speed at each wind angle by the ratio of hull to sloop polar speed there, zero inside the hull's no-go angle. Use zero when both polar speeds are zero. Apply fitting factors to both representations. The route planner, rivals and pursuit use the same hull data.

| Hull | Price | Minimum / full hands | Guns total | Hold | Slots | Reason to keep it |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Sloop | Start | 8 / 20 | 6 | 20 | 1 | Tack into shallow shelter with a small payroll. |
| Brig | 120g | 16 / 45 | 12 | 40 | 2 | Carry two buyers' lots and still contest a lane. |
| Merchantman | 300g | 14 / 35 | 8 | 120 | 2 | [Carry six sloop loads](evidence/career-fleet.md#hull-trial-and-yard-values). Plan the escape before loading. |
| Frigate | 600g | 35 / 90 | 24 | 60 | 3 | Catch a rich convoy off the wind. Pay for the hands to work both sides. |

One fitting per slot, no duplicates. Prices include labour. Fitting racks, capstan, nets or false floor takes no calendar time. Sails, cannon or armour take one month each via 05’s lay-up clock, with no pay or food charge during yard work. Show expiring jobs before starting. Removal is immediate. Removal sells for floor(half). Show resulting ETA, available space and first broadside reload with today's hands. Disable a change that strands goods or exceeds berths. Add percentage adjustments within each stat, then clamp once as in 01. Show wasted excess. Each side still loads separately.

| Fitting | Gold | Effect and cost |
| --- | ---: | --- |
| Cargo racks | 24 | +25% base hold, −10% speed while above original capacity. |
| Fine sails | 40 | +10% speed at 60–100° inclusive, −5% at 135° and beyond. |
| Long cannon battery | 48 | +.05 hit chance for round shot beyond 4 ship lengths, −10% load rate for every shot. Same gun count. |
| Timber armour | 36 | Multiply incoming non-raking shot damage to hull by .85 after resistance. Rakes bypass it. −8% speed. |
| Reinforced capstan | 16 | +10% battle load rate, lose four cargo spaces for tackle. |
| False floor | 32 | Conceal up to three selected units from public reports, lose four spaces. Inspection alongside still finds them. |
| Boarding nets | 28 | +15% defensive boarding weight, −10% attacking weight. |
| Copper sheathing | 20 | Full sail in shallow water costs no hull on a voyage. |

Racks, false floor, timber armour and copper sheathing are sold today, each at one yard ([OS-6](evidence/os-6-specialities.md)). Nets and the reinforced capstan didn't change how fights end, so they wait until they do.

Compute extra capacity first, then subtract space costs. At purchase exchange one flagship for another atomically. Transfer cargo, people, stores and kits. Sell installed fittings separately. Normal trade credit is floor(half list × remaining hull fraction). Starting sloop has no credit. Offer a replacement bare sloop for 40g with no resale credit. Confirm a smaller crew before downsizing. Never dismiss officers automatically. Require minimum ready hands to depart from a yard, offering simultaneous hires at 4g each. Below minimum at sea, limp to shelter at half speed and warn that a challenge forces surrender under 06.

### Pay, food and repairs

For the career calendar split today’s two-month bill into monthly payments. Each month accrue ceil(ordinary hands / 2) half-gold units, wounded included. Charge whole gold and carry the odd half into the next month, even through hiring and dismissal. Keep current officer hiring terms and named shares. Reserve the next two monthly payments plus arrears by default. Recompute after hiring. A missed pay stays due. Each month feed ceil(aboard hands / 2) portions, six per 2g ration before cook skills. Carry leftovers. Replace the fixed eight-ration locker with four full-crew meals rounded up to whole rations, minimum eight. On downsizing offer to leave excess ashore for no refund. Food uses no trade space. Show meals remaining and the next shortfall. Twelve cost 5g/month on average, 24 cost 10, 60 cost 25 before bonuses.

Each yard repairs selected missing points per track. Per started ten points charge 2g hull, 1g sails or 2g guns, doubled for merchantman and frigate. Apply carpenter discount once per visit (1g, minimum total 1g) and cap timber credit at unpaid hull cost. Crew recover under 04. Kits cost 2g, maximum three, shared between current sea repairs and battle work. Never repair the same damage twice. A brig missing 21 hull and 12 sail points can spend 8g on both or 2g on canvas and try to outrun trouble.

### Take the cargo or bring her in

Keep a yielded toll distinct from surrender in battle. One toll gives half the cargo rounded down, largest stack first, limited by space. Offer the existing one-crate crew share. The vessel sails on. A surviving sole victor after strike or capture instead sees the remaining manifest and hull condition. No claim after escape, sinking of the prize or mutual loss. Settle once by encounter ID. Take selected goods that fit and release, or strip the same goods and send the hull for sale. Leave unclaimed freight with survivors. A release preserves the person for 06. Burning an evacuated ship under 02 destroys its remaining goods and pays nothing. A ransomed captain occupies one spare berth and pays 12g once at the next open port. A posted bounty pays 10g once on valid proof under 06.

For a sale detach the prize hull's minimum ready hands while retaining your own minimum. Show the weakened watch. Choose a reachable accepting yard or Pirate fence. Use the existing dispatch passage, one prize in transit, with an officer in command (D14). Pay 4g and supply rations for the estimated one-way trip rounded up to months. Use six portions per ration and round the total ration count up. Disable dispatch if short. Include the detachment on payroll, exclude it from flagship meals. First version resolves after that quoted time, with no second battle. Lock acceptance and price at dispatch. The sale still completes if that port turns hostile while she's on passage, because the yard has already agreed to buy her. Return the hands at the next docking after arrival. No simultaneous fleet missions. Keeping her instead of selling her is [08](08-open-sea.md#os-1c--living-with-two-ships)'s.

Use 40g as sloop valuation. Court proceeds = floor(list × .40 × remaining hull / 100), fence = floor(list × .25 × remaining hull / 100). No fitting credit. Courts require proof of lawful capture under 06. A commission covering only a demand does not legalize force. An intact frigate thus pays at most 240g before costs. A brig at 75 hull brings 36g in court or 22g at the fence. Sending 16 hands for a month costs two rations and 4g, leaving 28g or 14g before payroll. With only 12 hands you can take the goods and tell the story.

### Bank and career budget

Use the [career plan](05-career.md) strongbox. Deposit spendable gold at a friendly home-waters port and withdraw at any open home-waters port. One account, no interest, fees, remote pay or automatic sweep. Offer Bank all but 40g, respecting any larger reserve. The trip back from pirate waters puts the entire sale at stake. Settle liens before deposit. Under provisional P2 lose loose cash, hull, fittings and cargo. Keep banked gold and surviving people. Hold proceeds from a pending prize at the receiving yard for collection once after rescue. Apply 05’s ransom and rescue debt rules. Withhold one quarter of each sale or prize toward outstanding rescue debt, carrying fractional quarters forward, then settle any lien from the remainder. Show both deductions. Never carry capital into a new career.

**Why stop twice?** At full export stock, 80 timber cost 235g. One yard starting at ten pays 266g. Two such yards buying 40 each pay 324g total. That leaves 89g margin, or 59g after three months for 24 hands. Filling the last 20 spaces raises the purchase to 329g. One yard pays only 299g for all 100. Show where the next crate stops earning its space.

**Targets after running costs, before optional investment.** These are illustrations of saving power, independent of age gates. Only the fixed sloop has bot measurements.

| Years sailed | Net g/month | What the next voyage can buy |
| --- | ---: | --- |
| 0–1 | 8–12 | At 10, nine months turn 50 into 140. Brig plus four hires leaves 4g. Wait three more months and leave 34g, enough for 8g reserve, five cloth and food. |
| 1–5 | 12–18 | With 24 hands, a two-month circuit earning 52g margin less 20g upkeep nets 16/month. Three months buy long guns. Fifteen fund the 240g gap from an intact brig to a merchantman. |
| 5–15 | 18–28 | A merchantman at 20/month needs 23 months for the 450g frigate exchange. Add 12 months for 30 extra hands and 120g trading cash. Keep the merchantman if bulky routes pay better. |
| 15–retirement (25–35) | 12–30 | A 60-hand frigate needs 50g just to operate two months. Bank 950g, covering replacement frigate, 60 hires, 50g upkeep and 60g cargo. At 20/month that reserve took just under four years. |

A good late captain can still accumulate thousands. Give surplus a repeatable purpose. At a blockaded buyer fund a relief voyage yourself. Buy and deliver 20 units of its shortage good, donate instead of selling, and cover 100g for unloading and distribution. Add the units to stock. Require a posted relief request, credit only once per blockade under 06 and record the beneficiaries for retirement. No direct renown purchase. If players ignore relief and can replace every loss casually, revisit late capital needs before adding more hulls.

## 4. Sketches

Replace the merchant's tip and contract rows with one comparison. Selecting a row changes the existing chart mark preview. The cash line uses actual paydays on that route.

```text
MERCHANT                         50g aboard   5g food + pay on route
Cloth   [−] 5 [+]     Buy 15g    Space after 15/20
Buyer          Seen       Sale   After rival   After costs
Rum Harbour    now        37g       27g         +17g / +7g
Copper Key     3 mo ago   last bid 6g           stale
  Eight cloth on the Windlass → Rum Harbour
[Mark buyer]  [Buy five]  [Compare fixed order]  [Back]

COURSE BLOCKED                   No gold spent
No clear berth at Rum Harbour. Food for four months.
[Check again]  [Show Copper Key]  [Buy here anyway]

AT SEA    Course suspended       Pirate turning toward us
Five cloth · low in the water    Patrol shelter 6 tiles east
[Run for shelter]  [Hold course]  [Take helm]
```

Use the shipwright in place of the old upgrade rows and hide Fleet while testing. The prize decision replaces the ordinary claim row after combat. Put actual settlement on the existing receipt.

```text
SHIPWRIGHT                        Purse 140g     Bank 0g
Sloop → Brig     Hold 20 → 40    Guns 6 → 12    Slots 1 → 2
12 ready         Need 4 hires    Hull 120g + hands 16g
Left 4g          Pay reserve 8g     Short 4g with reserve on
[Exchange disabled]   [Review reserve]   [Keep sloop]

STRUCK     Brig 75 hull          Your brig 32 ready
Take 5 cloth · 5 spaces          Goods alone earn no cash yet
Fence 22g − passage 4g − food 4g = 14g before pay
16 hands away one month          16 stay · no spare gunners
[Cargo and release]   [Send to fence]   [Spare all]
```

## 5. How it connects

| Partner | Supply from 03 | Need back |
| --- | --- | --- |
| 01 Naval combat | Hull ID, fittings, speed/load/accuracy/boarding factors, beam armour, kits, ready count in `BattleSetup` | `BattleResult` outcome, H/S/G remaining, casualties, prize, kits used, elapsed ticks, encounter ID. Settle before advancing time. |
| 02 Battle drama | Named ship, estimated prize range, goods at stake, loss preview and itemized receipt | One confirmed claim choice, quantities and destination. Replay visuals never move gold. |
| 04 Crew | Payroll, arrears, portions, detached hands, shortages, hire quote, signed share and gift warning | Ready/aboard/total counts, officer IDs, skill adjustments, illness, morale and share reactions. |
| 05 Career | Port zones, purse, protected balance, outstanding claim, losses, donated lots, shortage relieved, net by source, refit months, monthly pay and stores, first affordable brig tick | Calendar, rescue port, survivors, restart package, retirement and legacy boundary. |
| 06 World and people | Stock events, port industry, public shipment ID/value/date, waterline, manifests, bounty settlement and proof ID | Flag, port access, lawful prize status, witnesses, patrol protection, market arrivals and relief postings. Apply the declared-value extension jointly. |
| 07 Technical | Versioned hull, stock, cargo basis, dated reports, post points, signed terms, liens, bank, dispatch and receipt IDs | Stable ordering, deterministic routes, replayable transactions, validation, save retention and bot runner. |

## 6. Build slices

Each row is one or two PRs. Keep the current voyage playable until the new chart works. Run `make` and `make test` (headless Linux uses `xvfb-run make test`). The script column adds checks. Record a human replay for changed presentation and controls. Stop means fix or cut before extending.

| ID and dependency | Goal, scope and likely files | Script acceptance | Human observation and stop rule |
| --- | --- | --- | --- |
| ES-1 · after first duel and 07 fixtures | Fit the smaller sea behind a new chart version. `internal/common`, `internal/town`, `internal/npc`, `training.go`, `voyage_save.go`. Preserve four graduate slots. | Generate 100 seeds within bounds. Check 16 connected ports, unique spawns, same-seed replay and old save retained with explanation. Replace coordinate-dependent fixtures. | See a loaded ship on an opening passage. Stop on a panic, silent save replacement or unavoidable jam. |
| ES-2 · ES-1 | Escape a dead end. Add course preflight and diversion to `course_route.go`, `dock_ui.go`, `standing.go`. | Recreate 38 blocked and 3 refused. No involuntary purchase or repeated attack. Reach an alternative or explain the wait and recover. | Captain can name a way out. Stop if the only answer is restarting. |
| ES-3 · ES-2 | Make five crates beat mail. Change config, `industry.go`, `courier.go`, `company.go`, `internal/tavern`, save validation. Hide bundled jobs. | Match the cloth example, batch equality and mail ceiling through reload. Run 40 matched seeds at 18 legs and 300 months. | Predict the rival's effect and choose freight twice. Stop if mail wins either median or trade falls below 8. |
| ES-4 · ES-3, 01 and 04 | Buy and crew a brig. Replace sail and capstan switches with racks and fine sails. `dock_ui.go`, `capstan.go`, `upkeep.go`, `galley.go`, `hull.go`. | Atomic swap, minimum 16, full 45, exact reserve, reload and a split sale exceeding 20 units. | Reach brig in 60–90 minutes with a reason to keep sailing. Stop if five crates always suffice. |
| ES-5 · ES-4 and 06 first pirate | Make cargo attract pursuit. `internal/npc`, `watch.go`, `demand.go`. Add gun and armour options. | Compare equal-load sightings with and without a report. No protected toll, duplicate demand or hidden valuation. Recheck raid and trade net. | Predict which ship turns and escape by sailing. Stop if either livelihood misses 8–12 or players cannot see why attacked. |
| ES-6 · ES-5 and 05 rescue | Protect savings and land one prize. `home_port.go`, `fleet.go`, `demand.go`, `voyage_save.go`. | Reload before sale, loss and collection. One receipt, conserved hands, correct fence discount and fee-free home withdrawal. | Weigh the crew left aboard. Stop if stripping every hull is automatic or loss blocks recovery. |
| ES-7 · ES-5 and 06 enforcement | Restore exclusive orders and add concealment. **Tavern lots are back early:** one buyer at each customs port pays 15g over the merchant, with shown odds of slipping past. **Stolen cargo is built early too:** robbed crates stay marked in every hold, and customs take them if they catch you selling them (`stolen.go`). `contract.go`, `contraband.go`, `customs.go`. | Deadline and next tick, abandonment, gift, empty purse, reload, no duplicate sale or payment. | Explain the lawful margin and cost of capture. Cut concealment if reports rarely matter. |
| ES-8 · ES-6 | Add merchantman and timber. Generalize goods arrays and save checks in `internal/economy`, `home_port.go`, `internal/npc`. | Compare simultaneous 40 and 100 space itineraries on identical markets. Verify timber debits and NPC competition. | Plan two buyers. Stop if the bigger hold seldom earns its cost back. |
| ES-9 · ES-8, 05 retirement, 06 wars | Add frigate, remaining fittings, relief and optionally spices. `dock_ui.go`, `internal/town`, `retirement.go`. | Run 25/30/35-year upgrade policies with losses. Compare money idle, time to recover, unique relief credits and hull choices. | Choose between retirement, relief and another expedition. Cut spices and extra fittings before expanding scope. |

## 7. Risks and what would prove us wrong

* The bots read perfect tips and never fight. Repeat with stale reports, one real pirate and no free XP. Track median, worst quarter, unfinished attempts and recovery time separately. If cautious trade fails, first improve intelligence and exits.
* Five-unit wins might make bigger holds cosmetic. Compare the same actor limited to 20 spaces. If removing 20 extra spaces costs under 10% of net over 24 months, test deeper buyers before adding a ship.
* Hundreds of arrivals may bury the career in clicks. Time five unaided openings. If three captains cannot explain the second sale or need repeated resupply clicks, simplify the comparison and reuse provisioning orders. If late players routinely leave two replacement budgets untouched, the spending plan failed.

## 8. Open questions for the owner

1. **Settled by the owner on 26 December 2026.** Under D14 you can take a brig from a sloop and shift your flag while alongside. The shipwright can bring her up to a full watch. See [08](08-open-sea.md).
2. Should relief be a recurring use for fortunes? I recommend one visible delivery per blockade with a remembered beneficiary. Cut it if late play should focus entirely on private ambition.

## 9. Requested changes to the foundation

None. Keep the 8–12g target for both livelihoods. The raider shortfall is a reason to test better route choices and real prizes. Check first-session minutes separately from sailing months before revising either target.
