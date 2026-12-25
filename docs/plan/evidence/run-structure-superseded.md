# Bring the crew home

**Director’s recommendation** — One run is a company’s last voyage before an amnesty expires. Get two of three harbours to vouch for the crew, then sail home to sign. A captain may die en route. The people who take over still have a reason to finish. Aim for 20–30 minutes, with an earlier exit for a crew that cuts its losses.

**Why start another?** On the same chart, the merchant you robbed could have delivered the goods you needed. Try beating her to market, or let her through and take the wreck instead. Show that missed opportunity by name when the run ends. On a new chart, change which two harbours make a sensible pair. Spend the replay budget on those choices before adding another officer post.

## Measured in this copy

**The safe route gets safer.** In 22 of 30 worlds a bot delivered 24 letters while visiting just **two ports including its start**. A larger world, more things to buy or a higher cash target would all leave this strategy intact.

| Policy, seeds 0–29 each | Result |
|---|---|
| Naval officer, navigator given 1 XP, default letter, restock to eight when able, resume interrupted course, no repairs | 720/720 paid deliveries. All 30 crews finished with full hull, 195–344g (median 249.5g from 50g), median morale 100, minimum 81. Distinct ports across 25 dockings were 2/3/4/5 on 22/4/3/1 seeds. |
| Same courier at the third delivery | 30/30 unlocked Hardship. Range 106–1,750 ticks, or 26.5–437.5 seconds of simulation at 1×. Median 616.5 ticks, about 154 seconds. |
| Fresh generated company, let time pass at the berth on the map, refuse every demand, never resupply | All 30 lost at zero morale. Four after nine elapsed days, 26 after ten. Leaving the dock menu open would stop time. |

Reproduce from this directory with the saved research fixture below. Probe lines 9–19 and 20–67 use the supplied helper in `zz_probe_test.go:23`. Raw output lines 2–181. Mail columns are seed, attempted legs, credited deliveries, tick, gold, damage, morale and unlock. Ports includes the starting quay. The courier bypasses creation, sets the Naval allocation and grants route planning (`character.go:54–59`, `navigation.go:19–25`). It uses direct purchase functions, forces the sea view on departure and clears pauses. This tests sustainability under a specific policy, neither first-time usability nor human enjoyment. No measurement here proves indefinite survival. All time conversions exclude menus, thinking and acceleration (`economy.cfg:2–3`, `sailing.cfg:2`).

```sh
cp evidence/zz_run_test.go.txt zz_run_test.go
GOPROXY=off go test -run '^TestRunEvidence$' -v .
rm zz_run_test.go
```

**Corrections and qualifications to the shared numbers.** The reported 159 seconds is reproducible using the supplied upper middle observation (159.25s). The two middle times here are 149 and 159.25 seconds. The original probe also uses “Packet runner”, which takes the default title branch, and provisions to six (`zz_probe_test.go:20`, `zz_battle_test.go:83–101`). More importantly, “21% of port pairs” has the wrong denominator. The code averages per-seed fractions of affordable **origin × destination × good** five-unit offers after 1,500 ticks. Multiple goods can count for the same pair. The 24g prize estimate is 80% of configured price times quantity, not observed resale receipts (`zz_probe_test.go:95–126,129–137`). I would not price a mandatory buyout from either figure.

**Cross-check.** `GOPROXY=off make` and `GOPROXY=off make test` passed. The full suite included the supplied probes. Selected results confirm the 30-seed short courier baseline (0–29, six crossings each, +12.5g/day upper median, 154 ticks per leg upper median). The four counted commands omit food purchases and automatic unpausing (`zz_probe_test.go:26–77`). For combat, 33–42% covers the three steering policies only. Passive fire and furled idle each won zero. None sank across five policies × 60 seeds (0–59 per policy). The setup moves the player alongside a refusing ship and clears customs (`zz_battle_test.go:14–75`). I did not test a modified battle radius. The supplied experiment counts surrender as a win and does not print its termination-reason map.

## Observed in code

The vision follows a captain, calls for changing livelihoods, memorable people and witnesses, and defers fleet administration. The proposed first voyage puts a merchant, a shortage and a wreck on the same route. Alternate starts should leave base stats alone (`docs/VISION.md:3–13,21–23`, `docs/GAME_DESIGN.md:5–17,70–74`, `docs/ROADMAP.md:3–19`). The implementation already has a durable **company** and optional captain titles.

### What counts as success today

| Background | Title | Actual test |
|---|---|---|
| Naval officer or unmatched background | Fleet courier | Three credited letters, repeat destinations count |
| Merchant | Merchant prince | Positive sale quantity at three distinct port IDs, no profit test |
| Smuggler | Ghost of the quay | Two lots of three units from smuggling history |
| Explorer | Master chartmaker | Two visited lighthouse sites |
| Shipwreck survivor | Salvage master | Two recovered wrecks |

See `character.go:20,37–59`, `career.go:5–60`, `contraband.go:9–12,59–74`. The threshold logs a title, unlocks Hardship and offers continued sailing. No title requires piracy. The notice says V while the career action binds C (`career.go:62–93`, `retirement.go:17–24`).

**Retirement is available before achieving anything.** Open Career and confirm beside an open port, out of battle with no cutter chasing. No cash, debt, service or title check. The three states are sailing, retired and lost. The screen shows seed, ambition, purse less arrears and starting stake, officer trust, former and away companions, and potentially a partner ending. A loss can be reviewed there too (`retirement.go:9–49,63–151`). A title and a retirement are independent events. There is no separate victory check or age deadline in that loop.

### Where pressure comes from

- **The clock charges for sailing and waiting.** Only unpaused map ticks run the simulation. Markets and treaties update daily, then sailing, hull, squall, fleet, upkeep, wounds and loss checks share the tick (`main.go:201–245`). Standard starts with 12 hands, four rations, 75 morale and 50g. Without specialists, one 2g ration a day and 6g every other day from day 3 average 5g/day at replacement cost (`company.go:139`, `main.go:176–183`, `economy.cfg:2–3`, `galley.go:3–5,40–61`, `upkeep.go:5–33,57–99`).
- **Mail pays for the next crossing and improves access.** The navigator selects the nearest route by sailing distance. A letter pays 8g plus one per ten steps before a possible broker share, gives the first officer XP and raises destination standing. Arrival generates fresh offers. A late three-unit contract loses its bonus while the letter still pays. Smuggling instead adds 6g over legal resale and three notoriety (`cmd/dock/courier.go:13–24`, `courier.go:19–77,100–106`, `contract.go:10–29,43–46,77–94`, `contraband.go:9–12,33–56,59–74`).
- **Neglect compounds.** Missed meals and pay cost 20 morale less resilience and surgeon relief. Repeated hunger brings sickness. Below 40 morale speed drops 25%. At 20 or below, a hearing can precede even the zero-morale loss check. Pay a bonus plus arrears to reach 40, use a trusted officer’s once-only guarantee for +20 and a payday promise, or refuse. Another hearing needs recovery to 40. Unresolved zero means desertion (`profile.go:43–57`, `upkeep.go:58–102`, `ship_pages.go:10–19`, `mutiny.go:9–72`, `main.go:239–241`, `hull.go:70–78`).
- **Speed can cost the ship.** Full sail into shallow cells costs one hull per move. A four-day moving squall can hit even a stationary ship at full sail for three per hour, one with escort. Half sail protects against both. Each ten damage adds 5% drag. Port repair costs 1g per started ten, with a carpenter discount. Zero hull ends the voyage. Refusal opens a guarded instant clash, boarding or a battle whose volleys really can sink you. The loss screen always blames shoals for hull loss, even after gunfire (`hull.go:11–55,70–100`, `squall.go:15–26,51–82`, `clash.go:21–38`, `boarding.go:25–48`, `battle.go:93–109,231–263`).
- **Piracy creates local consequences.** A demand costs one target standing even on refusal and normally one notoriety. A valid commission can cover that notoriety. A prize can be shared for morale. Releasing a trader can earn food on a later meeting with that captain (`demand.go:39–100`, `mercy.go:9–53`). At −2 the flag closes for two days, then returns to −1. One patrol per closure can launch near its ports. Each third point of notoriety can trigger customs. Catch costs at most 8g, pursuit ends on escape or after 60 ticks (`standing.go:10,38–65`, `patrol.go:11,24–63`, `customs.go:12–17,30–60,66–91`).
- **The war calendar repeats.** Staggered four-day wars and two-day truces suspend commissions and cancel unearned bounties. The board picks the largest eligible inbound rival. Claim its prize before unloading or truce, then return to the issuer for 10g. An earned bounty survives truce. This is already a small race with a return leg (`diplomacy.go:5–65`, `bounty.go:10–35,49–65,88–102,116–126`, `demand.go:97–100`).

### Who dies, and what survives

Boarding takes 30 health from the captain or master-at-arms. Ending at 30 or below starts a one-day treatment window, with a six-hour warning. A ration or available unwounded surgeon restores up to 30. An untreated first wound costs ten maximum health and can cause boarding fear. An already scarred leader can die if the next serious wound expires (`boarding.go:15–55`, `wounds.go:5–75,104–131`). Dead companions lose their post and can leave the helm vacant. The memorial keeps name, age, service, post and time (`memorial.go:8–49,57–82`).

**First officer and first mate are different jobs.** Only a companion assigned first mate with health above 30 and no pending treatment succeeds. Otherwise the captain’s untreated mortal wound ends the voyage. With a successor, memorialize the old captain, shift command, clear incompatible navigation and continue with the same company. Prior service is accounted for. Because generated companion backgrounds differ from the five creator labels, succession generally switches the ambition test to Fleet courier and can immediately unlock Hardship from old deliveries (`specialist.go:51–66`, `succession.go:8–13,24–91`, `company.go:131–139`, `career.go:12–24,57–59`).

**Between runs** the same or new seed opens creation from the ended career. The loss screen also offers reload or a direct new voyage. The last save survives, including its own crew, memorial, chart, history and finances. A fresh voyage regenerates them. Settings and the Hardship flag survive replacement and loading an earlier save. The flag uses a separate config file with session-only fallback on write failure. Standard, Long passage and Prize crew are initially available. Hardship starts with six hands, one ration, no gold and 60% hull (`retirement.go:51–61,135–150`, `hull.go:80–89,113–115`, `voyage_save.go:82–106`, `main.go:159–198,674–681`, `departure.go:9–101`).

**Diagnosis.** A cautious captain can still lose to a passage longer than the stores, missed wages or bad handling. Hunger, drag and lost specialists can turn one mistake into another. I found no steadily rising external threat to a solvent courier. The calendar resets, the courier improves standing, and the most serious wounds begin with an elective boarding. The run needs a reason to leave a safe pair of ports and a reason to turn back.

## Comparables — mechanisms, objections and what to borrow

These are individual published play accounts or player comments, not estimates of community sentiment. Store and developer pages establish advertised rules only. I flag secondhand feedback separately. The last column is my judgment. I used Warband for the Mount & Blade comparison and treated the two Sunless games separately.

| Game | What applies pressure or changes the next run | Reported friction | My takeaway |
|---|---|---|---|
| Sid Meier’s Pirates! (2004) | [A campaign account](https://presentperfectgaming.com/pirates/) describes crew pressure to divide plunder, giving up the fleet, then choosing whether to sail again as health and age bring retirement closer. | [The same player](https://presentperfectgaming.com/pirates/) felt the repetition after the first division and saw little payoff in accumulating more. | Make the first division an ending worth seeing. |
| FTL | [PC Gamer](https://www.pcgamer.com/ftl-faster-than-light-review/) describes a pursuing rebel force that limits exploration within each randomized sector. A useful stop spends escape room. | [The reviewer](https://www.pcgamer.com/ftl-faster-than-light-review/) found ship unlocks painfully slow. | Show how much room a detour costs. Offer different starts immediately. |
| Sunless Sea | [Gold-Plated Games](https://goldplatedgames.com/2017/09/05/review-sunless-sea/) describes lights consuming fuel, dark sailing increasing terror and the longer coastal alternative eating provisions. | [That player](https://goldplatedgames.com/2017/09/05/review-sunless-sea/) found slow sailing and scarce resources tedious, especially with recovery unclear. | Put the cost on a choice of heading. Accelerate the stretch after the decision. |
| Sunless Skies | [RPGamer](https://rpgamer.com/review/sunless-skies-review/) describes multi-stage ambitions sending captains through familiar regions in different orders to retirement, with a lineage reward. | [The review](https://rpgamer.com/review/sunless-skies-review/) flags slow, repetitive travel. | A new captain should change the order of ports worth visiting. |
| Battle Brothers | [RPGamer](https://rpgamer.com/review/battle-brothers-review/) describes veterans bleeding out or suffering lasting injury before a selectable or random late crisis. | [The console reviewer](https://rpgamer.com/review/battle-brothers-review/) found tracking moving targets with a controller especially frustrating. | Make a loss change who can finish the job. Offer interception orders before making a moving ship essential. |
| Mount & Blade: Warband | [Highland Arrow](https://www.highlandarrow.com/review/pc/mount-and-blade-warband.html) describes lords reacting even to treatment of their friends, across careers such as trader and vassal. | [The reviewer](https://www.highlandarrow.com/review/pc/mount-and-blade-warband.html) describes a tedious early climb to fielding a larger army. | Let one harbour react to one named trader early. Skip the social graph. |
| Windward (2015) | [Legacy of Games](https://legacyofgames.com/2024/09/02/windward/) describes random equipment bonuses and pirate control or invasions interrupting trade in new zones. | [That player](https://legacyofgames.com/2024/09/02/windward/) found later jobs too similar and fighting respawning pirates a grind for a trader. | Let a legal captain resolve the climax by sailing and paying the crew. |
| Sails of Salt | [The demo](https://barnacle-bytes.itch.io/sails-of-salt) puts crew and loot at risk until the Caldera. [The developer](https://itch.io/t/7553326/sails-of-salt-free-demo-of-a-pirate-roguelite-sandbox) describes a persistent bay and a fresh sea on the next voyage. | **Indirect evidence only.** [The developer’s feedback recap](https://steampeaks.com/news/685268529568553665) lists making permadeath optional, explaining price changes and quieting music that could sound like a warning. [Later demo notes](https://steampeaks.com/news/719046160957835562) describe reloading after sinking. I could not verify the original player complaints or their frequency. | Make home a destination the player must reach. Avoid a second economy for building it. |
| Pirate Twist | [The store description](https://store.steampowered.com/app/4785950/Pirate_Twist/) ties aiming to turning into broadside position, with limited slots and branching maps. [A player](https://steamcommunity.com/id/sosich24/recommended/4785950/) reports retaining levels and resources but losing ship upgrades. | [That positive review](https://steamcommunity.com/id/sosich24/recommended/4785950/) notes slow early progress and many mechanics introduced together. This is a caveat, not a negative verdict. | Borrow consequential positioning. Leave permanent power out. |
| TinyWind | [The store page](https://store.steampowered.com/app/4827130/TinyWind/) advertises short runs with changing island approaches, wind constraints and treasure carried forward. | [Players in the web-game thread](https://news.ycombinator.com/item?id=48543475) report both punishing enemy aim and easy play after camping a healing island. One struggled to read yard position. Applicability to the current Steam build is unverified. | Test the first safe harbour for a dominant loop. Make the reason for lost speed visible. |

## Three competing games — design proposals

Durations below are targets for people including planning. All keep seeded play, saves and the existing physical losses. A surviving first mate can continue. No account XP or higher base attributes.

### A. The Last Pardon · 20–30 minutes · recommended

A crew needs two port endorsements and a homecoming before the amnesty ship sails. Each port accepts work through several livelihoods. Offers expire in sequence. A late return loses the pardon even with a rich, healthy crew. Early retirement concedes. Clean, violent and exploratory finishes open alternative contract terms and charts.

**Reuse** sailing, the nearest-port search, trader cargo, contracts, wrecks, standing, wages, succession and retirement. **Build** a small validated group of ports, an offer attached to a real vessel, saved endorsements, deadlines and a result page. **Cut** the need for a boss, enemy fleet AI, permanent wealth and a campaign map. **Risk** the fastest itinerary becomes compulsory. The time window must accommodate wind and the slowest standard start.

### B. The Free Company · 90–150 minutes across saves

Run a shipping company through three six-day treaty cycles. At each peace settle a rising crew dividend of 12/24/36g in addition to wages. Shortfalls carry into the next settlement. Two consecutive missed settlements dissolve the company. Win by clearing the final balance and completing two different heroes’ homecomings by the third settlement. Otherwise the crew votes you out. Finishing with a successor opens a start with a prior promise and a different pair of recruits.

**Reuse** the existing war cadence, arrears, named ambitions, public versus private legacy choices, former officers, second ship and memorial (`homecoming.go:20–90`, `retirement.go:108–134`). **Build** a settlement ledger, guaranteed recruit goals, a visible vote forecast and substitutes if a hero dies. **Cut** the single captain’s title as an end condition, timed extraction and bespoke final battle. **Risk** long exposure to the same mail loop, plus more content to make the second hour different. At one simulated minute per day, even 18 days cannot fill this target without substantial decisions in port.

### C. Seven prizes · 10–15 minutes

Play one escalating privateer hunt. After each encounter bank the voyage at an open port or pursue the next named ship. Win by returning with at least four distinct confirmed prizes. Seven is a perfect haul. Fewer than four is a voluntary partial cash-out. Every resolved target, including an escape, consumes one of seven chances. Targets 1–2 sail alone, 3–5 near guns, 6–7 under escort. Lose on physical loss or when remaining targets cannot bring the haul to four. Winning without boarding opens a rigging-focused target list, with no stat bonus.

**Reuse** bounty IDs, demands, pursuit, battle, fort fire, surrender and prize transfers (`bounty.go:17–34`, `battle.go:218–264`, `demand.go:82–100`). **Build** a reliable target chain, hostile escorts, fair disengagement, a prize tally and a return prompt. **Cut** the need to balance careers in commerce, exploration, diplomacy and long-term relationships. **Risk** this makes the narrowest system the whole game. Battle currently breaks at range five (`battle.go:13–17,190–193`), and a trader has no independent way to win.

**Why A wins.** It changes what the current ship, traders and crew are for with the fewest new actors. B best serves attachment and succession. C best serves repeated gunnery. A alone lets a courier become a pirate halfway through a short run and still bring the same people home.

**The strongest objection to A.** A deadline can teach players to ignore the very wrecks and companions the game wants them to remember. A clever player may solve three markers once, then feel punished for experimenting. If testers routinely decline affordable detours because the date feels unsafe, first replace the hard cutoff with a declining share at home in a paper prototype. If they still prefer to keep the company and tell stories about its crew, take B seriously. Do not build both modes in parallel.

## The Last Pardon — playable specification

All names, rates, gates and outcomes below are **proposals for testing**. A pardon clears the company’s record in the epilogue. It does not carry a ship or a stat bonus into the next world.

### The deal at the starting quay

Pick home H and three other ports A, B and C. Give each a name, flag, closing date and a named inbound merchant carrying a good the port wants. Show all three on the chart from departure. An office requires an open harbour. A port signs once, by **any one** of these methods before its office closes.

| What the harbour wants | Action that earns its signature | What can go wrong |
|---|---|---|
| Supply the quay | Deliver three units of its marked good in one sale. Buying, carrying a prize or completing the marked smuggling lot all qualify. Pay the usual sale once. | If the marked trader unloads first, the shortage eases. Deliver five instead. The tavern’s three-unit deal stays at three but incurs customs. |
| Settle a private claim | Take a prize from that named inbound ship before unloading, then present its log at the issuing port. The prize event supplies the proof even if the crew shared or sold the cargo. | A demand can close a port under the target’s flag. Choose a different flag from the issuer. The home flag might still be the victim. |
| Identify the lost | Recover that port’s marked strongbox and bring its list of names ashore. The recovery gold stays spendable. | The detour may use up the weather window. A charted wreck must have a reachable approach. |

The log and names are event flags, never inventory items. An ordinary letter pays expenses but earns no signature. Buying from the issuer and immediately reselling there cannot qualify. Credit only goods brought in on this visit, tracked at docking. Extend the existing single-letter buyer rule explicitly for marked offers (`contraband.go:33–56`). Register proof at the transaction, never by parsing translated log text. Each port can sign once across all methods, including after save/load or succession.

**One ship should matter twice.** Mark an actual trader from the simulation. If the captain wins surrender and grants passage, waive that port’s extra two units when this trader unloads. It can vouch for the crew. Keep the normal standing cost. If it is robbed, the claim remains good but there is no witness discount. If it simply arrives first, show the market change and the remaining choices. These are new consequences built on `mercy.go:14–33` and `bounty.go:88–101`. Do not spawn a pursuer to force combat.

### Clock and pacing

Use elapsed ticks from departure. Beginning D1 is tick 0. One day is 240 ticks, one hour ten ticks at current settings. Only unpaused map time counts. All offices close at the **start** of the named day. Scale by configured ticks per day in code.

| Act and target wall time | Pressure and decision |
|---|---|
| I · Outbound, minutes 0–5 | D1–4. Put the first contested sale and a wreck on competing courses. Show which captain is inbound, route time, meals and next pay. Get one endorsement, or consciously skip the nearest office. D3 is the first payday. |
| II · Change course, minutes 5–15 | A closes D6 (tick 1,200), B closes D9 (1,920). Every missed office removes a route. Reprice each marked deal on actual unloading. Announce the first closing and the next payday together. Decide whether to intercept, divert for a local wreck, or buy the extra units. A second signature immediately lights the route home. |
| III · The passage home, minutes 15–25 | C closes D11 (2,400). H signs until D13 (2,880). Sign as soon as eligible, or risk a third endorsement for a different crew epilogue. Show the home flag, embargo expiry, patrol, payroll and return margin before any final demand. Let a legal crew race the wind all the way home. |

The acts follow decisions. A fast crew never waits for an act to unlock. Twelve days allow at most 12 minutes underway at 1×, much less with accelerated courses (`course.go:13`). The session target depends on people spending time on choices. If runs feel complete in 12 minutes, keep them short.

**Win** by confirming at H before tick 2,880 with at least two signatures, no arrears and the existing retirement safety checks satisfied. Count a crew with a successor as the same company. Paid wages are enough. No extra gold threshold. Allow manual settlement at home. Three signatures earns an additional account of who came to see you off.

**Lose** to current physical causes, expiry, or when signatures in hand plus open unsigned offices total less than two. Check physical loss and resolve a pending crew hearing first. A signature is safe after its office closes. At the exact cutoff the office is shut. If accelerated travel reaches a berth on the last valid tick, interrupt before advancing again. Voluntary early retirement records “Walked away” and leaves the save. Keep old sandbox saves on old rules.

**Warnings.** At 24 and 6 hours before a relevant deadline pause accelerated sailing once. Recalculate the projected home margin on course changes, wind shifts, illness, damage and embargo. Use the later of predicted arrival and reopening, subtract that from departure of the amnesty ship, then show a six-hour planning reserve separately. Keep an unavailable estimate explicit. Existing estimates hold wind and crew steady and already price meals, pay and shoals (`passage_estimate.go:9–46`, `course_route.go:240–260`). An ETA is a forecast. A pursuit can still delay signing.

**A decision with numbers.** At D11 noon, with two signatures, 36 hours remain. Home is 18 hours away. The crew has 18 hours spare, 12 after reserve. A wreck adding 14 hours leaves four hours of margin, below reserve. A second demand reducing the home flag to −2 shuts H for 48 hours and could lose the pardon even if the prize is valuable. Warn *before* the demand, including any known way to restore standing. Turning back now can be the best play of the run.

**Fairness comes before a random seed selector.** The measured three-letter times vary more than sixteenfold. Start with a few curated seeds and port IDs. Search reachable sailing paths, never straight-line distance. Require two distinct nonviolent two-signature loops per start, including access to affordable goods or wrecks after the marked traders arrive. Simulate each loop through docking and payroll with the actual seed and slowest starting outfit. Require one full day of slack at each chosen office and two days at H. Guarantee an early trader with a plausible race, and a safe route that never requires contraband, combat or a truce-sensitive bounty. If a chart fails, change port assignments or use a vetted chart and display its actual seed. Do not secretly move the deadline. These checks have **not** been run for the proposed rules.

### Three captains on one chart

Use the existing 40-point allocations, departure costs and collective wages (`character.go:37–52`, `departure.go:68–80`, `recruit.go:9–13`, `upkeep.go:21–33`). Offer all three immediately. Give everyone the same access to a plotting navigator for the prototype. Keep names, relationships and earned experience with the people when changing their posts.

| Start | Opening position | First interesting decision |
|---|---|---|
| Mara Vale, Merchant, Standard | 50g, 12 hands, four rations, 6g payroll | Spend the purse on five units to insure against late arrival, or carry three and reserve cash for a recruit. Aim for A then B. |
| Jo Reed, Shipwreck survivor, Long passage | 46g, eight hands, six rations, 4g payroll | Start with the approaches to the marked wrecks highlighted. Skip A and plan B then C on food reserves. One injury loses full crew speed. |
| Inés Flint, Naval officer turned raider, Prize crew | 34g, 16 hands, four rations, 8g payroll | Intercept A’s merchant. Share a prize to steady morale or spare the ship and take the cheaper supply route. Check the victim’s flag before attempting C. |

All information is accessible to every captain. The three presets initially select different chart overlays and routes. Any can change plan, hire, trade, salvage or fight. Keep the existing personal title as an optional commendation. Succession changes the person eligible for that commendation only. Store home, deadlines, trader IDs, release evidence and signatures on the company voyage.

### What the next run gains

- **Earn any title** and retain the existing Hardship challenge. Validate that a reachable free strongbox can fund food before advertising it for a timed voyage.
- **Return with a released trader’s endorsement** to unlock Safe Conduct. Start with a named neutral contact and a pledge forbidding demands against that flag. Breaking it voids that contact’s endorsement. No free money.
- **Return with two wreck endorsements** to unlock an alternate chart with scattered wrecks, known bearings and hidden approach paths. Use existing chart art and revalidate the routes.
- **Return with all three** to unlock a reverse itinerary on the same seed. Swap the first and last closing dates on validated charts. Keep identical gear and weather.

Show conditions from run one. Persist only the unlocked choices, settings and a compact best ending per seed if desired. Never import gold, hull, XP, crew, reputation or attribute increases. For the first release test just Hardship and Safe Conduct.

### End screen — example copy, fictional outcome

> **Pardoned at Moon Key · D12, 18:00 · Six hours to spare**  
> Inés Flint died on D8. Ana Bell took command and brought 16 hands home.  
> Rum Harbour signed for three cloth. Port Indigo signed for the recovered names.  
> You let the *Petrel* go. Her testimony saved two cloth at Rum Harbour.  
> Purse 31g · Unpaid wages 0g · Hull 64% · Two of three signatures  
> **Unlocked Safe Conduct** · Try keeping the *Petrel* friendly from departure.  
> **Same chart, different captain** · **New chart** · Log and memorial · Load save

Generate rows from stored events. Only claim a saving when the waiver was used. On a prize-and-wreck finish show the unused opportunity instead, such as “Releasing the *Petrel* would have kept Rum Harbour’s order at three cloth.” For a loss lead with the actual cause and the last avoidable turn, for example “Missed by four hours. The final diversion took fourteen.” Only show a measured delay if recorded. Otherwise show the last forecast and actual arrival separately. Keep seed, captain chain, one named witness and next-run choice above the ledger. Same chart should reopen creation with a different preset highlighted and the same deadlines.

## Scope verdict for a solo developer

These are changes to the proposed short run. Preserve old saves and avoid deleting working simulation code while testing the idea.

| Decision | Systems | Reason |
|---|---|---|
| **Core** | Wind, manual helm, delegated course, passage comparison, orders, pause, acceleration, storms, shoals and repair (`course.go:12–55,133–155`, `passage_estimate.go:15–46`, `squall.go:51–82`) | The last leg must reward a player who can read the sea. Keep quiet sailing skippable. |
| **Core** | Moving traders, live prices, legal sale, letter income, smuggling, one marked wreck per harbour, demand, share, release, boarding and optional live combat (`courier.go:19–55`, `wreck.go:152–177`, `demand.go:39–100`, `mercy.go:14–33`, `battle.go:93–109`) | Three ways to solve one problem with the same world objects. The merchant must be a person who can arrive without you. |
| **Core** | Collective supplies, pay, morale, guarantee, named officer and companions, wounds, assigned successor, memorial, local standing and patrols, save/replay | Each changes a departure or return decision. Show next in command by name beside the danger, since a starting officer alone will not save the company (`succession.go:24–58`). |
| **Freeze** | More officer jobs, relationship branches, independent former-captain stories, romance, extra treasure chains, further ship fittings, new regions and more complex diplomacy | Keep existing effects available where relevant. Add no variants until people can name the officer who changed their route. The existing specialist list and homecoming choices already supply material (`specialist.go:8–49`, `homecoming.go:20–27`, `retirement.go:108–134`). |
| **Freeze** | Expansion of the second ship, escort, survey, raid and loyalty simulation (`fleet.go:14–52`, `sloop_loyalty.go:5–32`) | Preserve for old saves. A second economy and another payroll failure compete with a single crew’s last voyage. |
| **Remove from the short run** | Sloop purchase and dispatch, a separate random bounty board beside the three named claims, full stat allocation before first departure | One ship, one place to see urgent work, three understandable starts. Use the bounty machinery underneath and retain creation detail for replay. |
| **Remove from the result and objective logic** | Automatic switching of the company’s goal on succession, early retirement presented on equal terms with success, generic shoals death text and the conflicting V/C prompt | These obscure what happened and what the player could change. Keep retreat, personal titles, the log and reloading. |

### First build and decision to continue

1. **Prove the return trip first.** Handpick one chart, two supply orders, a third wreck port, one named inbound trader, one closing date and a home button guarded by the retirement checks. Show signatures and projected hours home. Save/load the deadline, original voyage IDs and resolutions. Support retreat and an explicit missed-ship result. No new art, fleet work, tech tree or additional events.
2. **Test the rules before adding content.** Repeat the 30 seeds with each preset after validation. Require the stationary and two-port mail policies to earn zero pardons. Require a documented nonviolent route for every offered start. Check arrival one tick before, on and after the deadline, closure while accelerated, reload on a boundary, a dead captain with and without a fit mate, and the same trader released versus robbed. Verify no duplicate signatures and no invisible reset of time, proof or pay.
3. **Ask six new players to play once, then offer a replay without prompting a strategy.** Proposed gates, not observations — at least five can state the goal and deadline after leaving port, four can identify the choice that cost or saved the return trip, three voluntarily start again and two of those change their opening route or treatment of the merchant. Record actual wall time and the first moment each person decides to turn home. If everyone repeats one itinerary, change the competing offers before adding unlocks. If the voyage ends without a memorable person, make one existing officer ask for the detour and remember the answer.

The first milestone worth funding is a player saying, “Last time I took her cargo. This time I need her to get there.”
