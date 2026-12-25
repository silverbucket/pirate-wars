# Pirate Wars | Give Hailey the first decision

**Recommendation.** Put the pearl diver’s toast and the wreck on the quay beside the letter. Let the captain decide whether to spend 6g remembering Hailey’s dead before recovering the strongbox. Bring the names home. Then show what the same wind, ship and 50g could have bought with a different choice.

That small change ties the captain's own goal, one sailor's history, a visible stretch of sea and a reason to replay together. The strongest evidence is a pair of playable routes below. A denser ocean, more posts and a new narrative engine can wait.

## Evidence and scope

**Important qualifications to the brief.** Four commands describes a trained courier's routine. My fresh guided path took **14 presses through payment**, including the optional quantity confirmation and acceleration. The reported **119 seconds** is the median of each seed's longest empty interval across up to **six** legs. The gap counter even carries across dock visits. **11%** measures in-viewport ticks pooled per seed. Neither describes the probability of meeting a ship on the opening leg. The reported **21%** counts affordable five-unit *good × origin × destination* cases after 1,500 ticks, with several goods possible per pair. **24g** is a base-price × 0.8 proxy, whereas the hail quote simulates an actual local sale. The title probe forces Packet runner and 1 officer XP. Seed 42's survivor wants two wrecks. See zz_probe_test.go:18–20,26–78,96–126,129–148, zz_battle_test.go:83–101, demand.go:169–189 and career.go:12–25. I used the brief's aggregates as context, without rerunning the sweep (supplied command `go test -run TestProbe . -v`, seeds 0–29, combat 0–59 per policy).

**Observed.** I read the design targets (docs/VISION.md:7–23, docs/GAME_DESIGN.md:5–21) and roadmap, traced the implementation and inspected all 18 individual 1280×800 PNGs in ../shots. Numbers such as **08** refer to their filename prefixes. These are staged states. **03** resets after the creator, **06–08** open pages directly, **09** resets and gives the officer XP, **12** resets, **13** waits 577 ticks at a fresh berth, **15** replaces the yielding trader with a different battle voyage, and **18** resets again (capture_tool_test.go:137–166). No arrival shot. No human sessions or live audiovisual evaluation. Feel, emotions, proposed timing and priorities below are design judgments to test.

**Measured here.** Seed 42, one deterministic trace per route, keys dispatched at tick zero, no injected XP, normal configuration, `advanceTravel(60)` until the first course ends, then Enter. Times are simulated update counts divided by 60, excluding reading and input. The audit and existing guide test passed. Reproduction code and command are at the end.

| First objective | Course ticks | Update calls / simulated seconds | After Enter |
|---|---:|---:|---|
| Letter, toast, N then R | 358 | 84 / 1.40 | 55g, 3 rations, 2 officer XP, 1 delivery, diver goal open |
| Letter, toast, then tavern wreck at 1× | 52 | 780 / 13.0 | 56g, 4 rations, 2 officer XP, diver goal done, letter outstanding, Moon Key Light clue |
| Tavern wreck at 1×, no toast or letter | 54 | 810 / 13.5 | 62g, 4 rations, 0 officer XP, diver goal open |

All three ended at full hull. No alongside ship at the sampled update boundaries. A 64× batch can skip intermediate positions. This is neither a visibility survey nor evidence of enjoyment. The letter leg represents 89.5 seconds at 1×, or 35.8 game hours against **04**'s 17h estimate (sailing.cfg:2, economy.cfg:2, course.go:13, travel.go:63–85). Delay at anchor, input timing and wind matter. Show the estimate as uncertain. A player can spend longer reading the 2.5-second departure notice than crossing the sea at 64× (notice.go:15–30).

## 1. The first twenty minutes today

Illustrative wall-clock windows for a curious reader. The branches overlap. Only the guide fixes the seed and offers a sequence. The default world seed is random (main.go:674–681). One game day is one real minute at uninterrupted 1×. Reading menus stops time. Sitting furled on the map does **not** (main.go:201–244, upkeep.go:58–105).

| Window | What happens and what the captain can decide | Likely feeling |
|---|---|---|
| 0–0:30 | **01** fills the screen with a listing ship and red canvas. Enter highlights Create. F guides, Space goes straight to sea, B starts Crown Reef, R loads, F1 explains controls. Only F resets to guided 42. B starts paused at half sail on seed 8 with demand and battle already committed (splash.go:14–46, guide.go:14–24, battle.go:68–91). | Adventure, then “Which is the real game?” The most prominent door bypasses teaching. |
| 0:30–2 | **02** offers a name, portrait, age, sex, reroll, background, eight scores and outfit. Enter accepts. A survivor seeks two boxes. Standard, Long passage and Prize crew change resources, Hardship needs a title. Eight hands leave no injury buffer, sixteen improve demands at a cost (creator.go:109–198,204–253, departure.go:54–102, career.go:12–25). | Ownership, then guessing at opportunity cost. The first consequential build choice is here. Seven Seamanship plus four Knowledge misses self-plotting by one (profile.go:16–31, navigation.go:5–25). |
| 1–3 | **03** drops to a small bracketed ship off Moon Key. Enter visits, W sets sail. Bright shore, white water and the north-up wheel orient well. Read 50g, empty hold, four meals, 6g due day 3, 75 morale, full hull. K shows Hailey steering with zero XP and twelve ready hands (**12**). | Freedom, then hesitation. “At anchor” looks safe enough to read everything. That can cost a meal. |
| 2–5 | **04** frames a 45-tile, 11g Rum Harbour letter above five stops. J accepts and marks it, with no hold space. **05** offers Barbara for 11g or another hand for 4g despite adequate staffing. **07** explains reserves and meals. **06** offers three cloth for 18g against a 21g purchase. The letter pays separately either way. The cargo alone loses 3g and closes the tavern alternative (dock_ui.go:225–251, courier.go:112–147, contract.go:32–94). | Relief at one clear offer. The first irreversible cash spend may be a mistake. The combined 29g headline could disguise a worse deal than mail alone. |
| 3–6 | **08** says there are no fresh leads, directly above a 12g wreck 26 tiles east, a spyglass and a smuggling tip. The guide instead points to rum at Merchant, then Recruit → Crew requests → Hailey. Give one rum for her lost crew. This earns 1 XP each and +2 trust, opens her ambition and enables port plotting (guide.go:103–160, recruit.go:110–145,166–176, profile.go:37–39, trust.go:7–22). | The first personal surprise is moving if the player hears the toast. Framed as navigator training, it can feel like buying permission to leave. |
| 5–8 | Esc twice, N hands over, R runs. Without training, N on a marked port can fail. Use manual sail, chart waypoints, or a qualified captain via M,T,N. **09** shows the named watch making 3.2 tiles/h, **10** shows 0.3 in irons, **11** freezes the chart at 5.4% explored. Turning or trimming takes over. N resumes (course.go:67–86,133–174, chart_course.go:57–121, guide.go:39–75). | A gratifying delegation, then either waiting or missing the passage. “Tack” and “Hailey at helm” compete. Correcting her silently changes who is responsible until the notice is read. |
| 6–10 | Route ends, sails furl, Enter actually docks. Payment, officer XP, delivery count and destination standing increase. A receipt and another offer appear. Esc finishes guidance. V offers saving, watch settings and career (course.go:253–275, courier.go:20–55,149–178, guide_test.go:67–76, voyage_menu.go:11–57). | Competence, then a lull. The purse rose 5g after rum. Nothing here requires learning to steer or seeing a rival. |
| 8–15 | Repeat a letter, hunt, investigate a wreck, or read Company. Passage normally ignores merchants. Hunt can stop the ship with time running. X selects, I intercepts and pauses alongside, H hails. **13** shows a different possibility after waiting 144.25 simulated seconds. Crowther has 11 hands against 12 and will yield. D costs French standing and raises notoriety. **14** offers take five cloth, share one for +8 morale, or release for a possible later ration (watch.go:51–61,99–115,162–199, delegated_pursuit.go:17–25, demand.go:39–101, mercy.go:9–34). | Finally, a legible pirate decision. The best part is being able to spare someone after doing harm. Many captains could miss it entirely. |
| 10–18 | Only a refusal opens battle, clash or boarding, subject to eligibility. Walking away is possible. **15–17** demonstrate the separate battle start. Dodge overlapping shore and ship fire, keep the rival within five tiles, turn abeam and hold F or R. Hull falls from 100 to 86, gold from 50 to 42, rival resolve stays 10. **18** is general help, unavailable on battle keys (input.go:945–970, battle_ui.go:14–31, battle.go:93–114,187–265). | Excitement, then potentially “Was that the fort, the cutter or my shot?” The pictures show no successful broadside damage. |
| 15–20 | Depending on time at sea, payday or shortages can dominate. Otherwise one can keep trading, pursue the background title, save, or retire at an open berth via V,C,Y. Only after an ending do S/N offer same/new seed and creation (upkeep.go:58–105, career.go:62–90, retirement.go:17–78). | A player with a self-chosen project may be hooked. A diligent courier may assume the next run is the same job. |

**Firsts by path.** Start mode is the first agency. In Create, background and loadout have stakes. In Guided, the first strategic fork is *where to sail and whether to spend on Hailey*, but the directions present one correct answer. The first credible danger is the running clock or full sail across shoals (−1 hull per moved shallow cell, 2 is safe, hull.go:30–42). A squall can also catch a ship under full sail (squall.go:50–80). No attack is required on the guide. B puts danger first. The earliest unexpected find is the tavern wreck or the diver’s request. The first guided capability reward is plotting after the toast. The first cash reward is the letter, or the strongbox if diverted. The first *memorable* payoff could be Hailey recognizing the wreck, currently mostly a log event (wreck.go:162–177, ambition.go:69–77).

## 2. What must be learned, and what can wait

### Counts

**Measured navigation.** I define the first voyage as departure from the starting berth through first docking elsewhere. Counting even earlier gives a reproducible lower bound. I dispatched 22 independent seed-42 keyboard sequences without advancing the clock. Union of visited view IDs, splitting Dock and Company by page and Voyage by Watch, counting a role dropdown as a state, ignoring focus, profile overlays, creator editing modes, notices and content changes:

| Reachable before moving | Count | Evidence |
|---|---:|---|
| Title, creator, sea, chart, examine, help, quit confirmation, log, voyage, watch orders, career | 11 | input.go:277–324, voyage_menu.go:11–30, retirement.go:17–25 |
| Quay, merchant, tavern, shipwright, recruit, requests, stores, flags, fleet, interview, home, part ways | 12 | dock_ui.go:18–33,181–222, input.go:331–490, recruit.go:178–208 |
| Roster, captain, crew, assignments, ship, gear, fleet, memorial, bonds, supper, trial, record, handoff, role picker | 14 | company_menu.go:10–62,110–133, company.go:424–479, role_picker.go:34–46 |
| **Pre-departure lower bound** | **37** | Alternative paths include hiring, giving a favor, and inspecting a dismissal. Access to a screen says nothing about being able to afford its actions. |

There are 15 dispatched top-level views (input.go:277–324), including crisis and terminal states. The unused HeatMap constant is excluded (cmd/world/world.go:16–36). Do not add those 15 to 37. An underway encounter can also reach Hail, battle replaces the sea controls, and a completed ambition can open Homecoming or enable a later Talk (battle_ui.go:14–31, homecoming.go:54–62, after_watch.go:49–64).

**Measured default-key inventory.** Enumerating each of the 15 primary KeyMaps once, including disabled entries, aliases and repeated commands across contexts, gave **177 map/key entries, 43 distinct shortcut names**. Add Tab and Shift+Tab focus navigation for **45 player commands by key name**. Count Ctrl+Q and ? as one chord each, numpad equivalents once. Exclude typed text, unbound slash, pointer controls and debug F3. Subpage switches, guide Z and combat reuse these names and add meanings. Thus 177 is a bounded implementation count, not every possible action. See input.go:184–202,254–275,584–661,680–1089, splash.go:14–24, creator.go:109–116, company.go:424–479 and audit below.

| Context | Entries including aliases | Why it matters |
|---|---:|---|
| Title / creator | 8 / 19 | Before learning what a good build does |
| Sea / chart / examine | 27 / 9 / 14 | Sea has 25 actions. Chart adds cursor keys outside its map (chart_course.go:57–121). |
| Dock / hail / Company | 11 / 13 / 39 | Merchant and other shops also intercept keys. Many Company actions are conditional. |
| Voyage / log / help / quit | 7 / 5 / 6 / 3 | General help compresses this into 16 rows across three headings (help.go:16–43, **18**). |
| Career / mutiny / loss | 6 / 5 / 5 | Includes later outcomes to bound the entire vocabulary. |

**Actual opening burden.** The audited letter path was `F Enter J M 1 B H C F Esc Esc N R Enter`. **14 presses, 11 distinct keys, 9 screen visits, 6 distinct screens** (title → sea → quay → merchant → recruit → requests → quay → sea → quay). Quantity defaults to one and R is optional, leaving 12 presses on that route (dock_ui.go:35–42). The guide can be dismissed with Z and only draws on eligible sea/dock screens (guide.go:22–24, input.go:259–264). In **03** alone I count 12 bottom buttons, three sail presets, two wheel turns and six side commands, including unavailable actions. The trouble is contextual recall. F guides, gives a favor, cycles time, opens Flags and fires. M means chart, merchant or motion preference. S lowers sail, visits shipwright, saves, shares a prize or opens Ship. The help page omits R to run a course and the entire toast sequence.

**Posts.** Exactly **11** choices = helm + navigator or quartermaster + eight specialties (first mate, surgeon, carpenter, lookout, cook, boatswain, master gunner, master-at-arms). Two first-officer duties are alternatives. Helm can overlap, and moving the sole officer into a specialty needs a replacement. Captain and collective hands are outside that count (role_picker.go:12–17, company.go:17–24, specialist.go:8–19, company_menu.go:266–298). **12** already has a good default watch. No staffing choice is necessary.

**Systems.** My grouping by player goal yields **20 reachable decision families**, a design inventory, not a Go enum. A family counts when the player can inspect or initiate it before landing elsewhere. Completion can require later progress.

| Group | Distinct families | Entry points |
|---|---|---|
| Passage (4) | Manual wind/sail control, chart and route planning, delegated watch and time, wreck and landmark exploration | input.go:690–904, watch_menu.go:3–28, wreck.go:97–177 |
| Business (5) | Mail, spot trading, timed contracts, contraband, faction work including commissions and bounties | courier.go:112–147, dock_ui.go:271–310,437–470, contract.go:64–94, input.go:348–369 |
| Company (5) | Hiring, assignments and training, favors and relationships, meals/wages/morale, injury care | recruit.go:53–104,166–208, company.go:424–479, supper.go:103–149, upkeep.go:164–188 |
| Property (3) | Repairs and outfitting, home warehouse, sloop management | dock_ui.go:509–566, home_port.go:35–69, fleet.go:62–86 |
| Contacts (3) | Tracking and pursuit, coercion and prize division, armed resolution including boarding | input.go:945–970,1041–1089, pursuit.go:39–61, boarding.go:17–48 |

The first 17 have interfaces at the start. The last three need a suitable contact, cargo and sometimes refusal. **13–14** show that contact can even occur without departure. Save, log, help and career are excluded from the grouping.

### Edit the opening in this order

1. **Cut** the required tour of Merchant → Recruit → Requests. Put the actual request and an explicit “Buy rum and give it · 6g” on the quay. Recheck price, reserve, stock, space and recipient at confirmation. Use held rum first and disclose any contract shortfall. Retain the existing manual path. Never debit on highlight.
2. **Merge** first-run and guided entry into one highlighted choice. Keep Create, Quick, Battle and Load accessible. Offer a single illustrated background goal and outfit tradeoff before the eight-score editor. Replace **08**'s “no fresh leads” with “No market rumor” when other leads exist. Put the cargo-only margin beside the purchase cost.
3. **Hide until useful** behind a stable More control. Keep the bottom slots fixed so a passing ship cannot move a button under the pointer (input.go:36–42). Initially highlight only interact, sail/stop, steering, chart, pause and the next relevant order. Keep shortcuts, Help, save and full controls available. Show one travel accelerator appropriate to the current order. Show contact tools on sight, treatment on injury, roster changes on recruitment, fleet on interest at the yard, memorial after loss. Keep wages and food warnings visible throughout.
4. **Keep** the portraits, live affordability checks, helm ownership, speed and point of sail, chart pause, explicit confirmation and retreat. Let F1 open the current situation first, including battle, with the whole manual one click away. Show “Hailey is steering • turn to take over” instead of a manual tack instruction while delegated.

## 3. Game feel and sound, in build order

**Observed.** The sea already conveys weight. A/D taps turn 11.25°, arrows about 2.81°, held input continues after eight updates. A repeated same-direction tap within a tick can be swallowed. The render interpolates the traveled interval, banks the hull and leaves a wake. The wheel and speed bar do useful work even without scenery (steering.go:13–56,110–124,158–168, sailing_tick.go:146–160, cmd/world/render.go:395–461, cmd/world/wake.go:19–38, helm.go:115–182, **09–10**). The bow marker is small against surf. The clipped wreck label against the right rail in **09** deserves an inset clamp.

The combat display already has dotted arcs, target brackets, trails, impact foam, readiness, range, reload and a timer (cmd/world/exchange.go:38–122, battle_ui.go:68–127). **15** stacks red circles over a warm hull. The big fort circle is not the five-tile escape boundary. **16** shows foam, falling hull and a turn instruction. **17** gives the loudest text position to an 8g customs fine just when the guns are ready. The single notice replaces its predecessor. Resolve and damage mostly live away from the point of impact. A failed volley request simply returns. At >5 tiles combat can end before a pending shot resolves (battle.go:155–215,231–265).

**Audio baseline.** No playback path found in Go (`rg -n 'audio|\.wav|\.ogg' -g '*.go'`). Proposed scope below is one small set of short effects and UI changes. Estimates assume usable licensed or self-recorded clips. No score, voice acting, physics changes or camera shake needed.

| Rank and rough effort | Moment and visible response | Sound and implementation trigger |
|---|---|---|
| 1 · 1 day plus shared audio setup | First turn and sail catching. Brief bow tick at the accepted bearing, visible canvas change, wake brightens with actual speed. Hold the helm owner's name by the wheel. Show “2 safe” on shallow approach. | One soft tiller click per gesture, canvas snap on first headway after raising sail. Throttle repeats. Trigger on accepted change and movement, never every update or rejected tap. |
| 2 · 1 day | Arrival, salvage and getting paid. Keep “Enter to dock/salvage” until resolved or out of range. Show purse before/after, officer portrait and next lead. On **14**, stamp “4 cloth aboard • 1 shared • morale +8” beside the hold. | One mooring bell on entering docking range under orders, wood knock on cargo transfer, coin clink only when gold actually arrives. Use course.go:253–275, demand.go:82–101, wreck.go:162–177, courier.go:20–45,149–172. The 21g local quote is not payment. |
| 3 · 1–2 days | First valid firing window. Highlight the firing side and show the unmet condition near the ship. On accepted F/R, short muzzle puff and flash at that side. At release, change to reload and label rigging fire. | A low report on volley acceptance, small tackle click on becoming ready once per reload. Hold F/R must never machine-gun sounds. Shot takes three ticks (0.75s), reload eight or six (2 or 1.5s). See input.go:138–151, battle.go:13–23,174–185. |
| 4 · 1–2 days | Hit, miss, escape. Resolve −3 or −2 plus actual modifiers over the rival, torn-sail symbol for 16 ticks, broken plank and actual hull loss over self. Foam alone for misses. Hatch danger zones, dash fort range. Keep “4.2 / 5 • closing/opening” readable during warnings. Show who fired and why a fight ended. | Distinct wood crack on damage and water slap on miss. One incoming whistle per danger burst. Use actual resolution after range checks, not the animation timer. Give customs its own ledger line. On surrender pin “Close and hail” until resolved (battle.go:187–285). |
| 5 · later, half day | Harbour approach, quiet open water. Keep navigable water and the player silhouette clear. | Fade a low surf bed with speed and harbour distance. Skip if it masks a warning or becomes tiring. |

Budget another half to one day for a shared mixer, mute, saved volume and a small event queue. Emit on simulation transitions, coalesce fast-forward bursts, freeze loops on pause, avoid replay on load. Keep danger, direction and results readable muted and without hue. Reduced motion currently suppresses volley travel and splash (battle_ui.go:41–58). Substitute static impact icons and text. Verify muted/reduced, held fire, simultaneous fort and ship hits, and accelerated arrival before adding ambience. Test the five-tile boundary with a visible warning before retuning it. The supplied battle sweep teleports beside refusers and removes the cutter (zz_battle_test.go:14–44), unlike Crown Reef.

## 4. When does a crew become a story?

**Assessment.** The simulation remembers people better than the interface introduces them. The guide calls a memorial toast “Train your navigator.” The diver actually says “I lost my crew in a wreck. May I have some rum for a toast?” (recruit.go:110–116). A player can buy the right bottle, gain the right XP, collect the right box and still miss the connection. Asking for that person's name a minute later is a better test than checking whether the player found Bonds.

**What already works, observed in code**

- A favor unlocks one of six ambitions. The diver must actually be first officer when the wreck is salvaged. A mentor must serve as first mate over 20 tiles. The signing broker can get credit despite changing jobs. Fulfilling adds 1 XP and contributes 1 trust. Stable people survive reassignment (ambition.go:9–88, courier.go:34–40, trust.go:7–23, company.go:25–44).
- A single supper consumes one unopened ration after the favor. The table for two needs +2 trust and no blocking fear or betrayal. Friends improve meal healing by 5, or 10 after ambition. A feast instead gives up to 8 morale. Fear or a broken promise can switch off personal care. A later private conversation has additional conditions (supper.go:41–66,103–149, after_watch.go:49–64).
- After ambition, Homecoming asks what to do with the names. The starting officer can use any eligible open port. Recruits have a home. The personal answer gives XP, the public answer standing. The player must seek this through Bonds, which pages memories five at a time (homecoming.go:19–93, bonds.go:5–14,48–125,148–180).
- At morale ≤20 the crew can demand a settlement once per crisis. Pay bonus and arrears to reach 40, use a trusted officer's once-only guarantee for +20, or refuse and risk desertion at zero. The next payday resolves the promise even after departure. A former companion can take a real merchant command after a day. Positive unbetrayed trust earns +10 morale on first hail. Negative trust or betrayal removes demand strength. There is one former-captain slot and substantial release gating (mutiny.go:9–72, pledge.go:39–96, upkeep.go:79–101, former.go:20–41,66–114,144–179).

**Design rule.** Put a face and one sentence at the decision that changes a relationship. Show one concrete consequence on the next relevant action. Keep Bonds as the history. Keep ordinary hands collective. Use the hero's ID for every callback, including after promotion. No random interruption every few minutes.

### Five proposed encounters

These are proposed scenes. Most outcomes call existing rules. New timing or presentation is identified explicitly. Use current values, suppress impossible options, let the player inspect the chart or defer, and never split an existing one-time reward into two grants.

1. **The names in the box.** At Moon Key with the starting diver, an unclaimed wreck, an available favor and enough free gold, Hailey points east. “If that’s their ship, I’d like to drink to them before we go.” **Buy the toast, then salvage.** Spend 6g, gain the favor, keep Hailey as first officer. The box brings 12g, leaving 56g, trust +3 total and 2 officer XP. At the quay she asks where the names belong. **Keep the money and salvage now.** Finish with 62g, zero officer XP and no diver credit on this box. “We got the money. I still don’t know who was aboard.” A later favor needs another wreck to complete the goal. New work is the link between the request, course and result. Use recruit.go:166–176 and wreck.go:162–177. Make the lost opportunity explicit before salvage.
2. **The last bolt.** At sea before an on-time cloth delivery, hold exactly three contracted cloth. A sailor with an unmet cloth favor shows a torn hammock. “I can spend another night on the boards. Can the cargo spare one?” **Give it now.** Hand over one, gain +2 trust and 1 XP each, leave two. Without replacement the pictured 18g contract fails, the 11g letter pays, and both remaining cloth stay aboard. **Keep the seal.** Deliver all three for 18g plus 11g. “I’ll ask again when we’ve sold it.” The favor remains open. New work is bringing the request to sea, warning about the lot and offering a detour to replace it. Resolve at docking normally (contract.go:77–94, courier.go:25–45, recruit.go:166–176).
3. **One lantern left burning.** After a paid favor, morale 35, two unopened rations, +2 trust, no wounds and a full starting watch. A sailor sets two bowls on deck. “Shall I call the others?” **Call everyone.** Spend one ration, morale 35→43, clear the low-morale speed penalty, consume this sailor’s supper. “Even the last watch sang.” **Stay with the sailor.** Spend one, morale stays 35, obtain reciprocal recovery at meals and keep open a later talk. “When you were hurt, I remembered that night.” Both leave only one normal meal. Declining preserves both rations. New work is the invitation at dusk and a later treatment callback, using actual healing only (supper.go:41–79,103–149, **07**).
4. **My old shipmate’s colours.** A positively trusted, unbetrayed former companion is the current bounty target, will yield, flies a flag at −1 and carries a valuable lot. No commission. The reunion already gave its first-hail morale. “You taught me to bring a cargo home.” **Wave them through before demanding.** Abandon the 10g bounty, earn no cargo, keep port access and notoriety unchanged. “We’ll see you on the quay.” **Demand and claim.** Gain the displayed goods, secure the bounty for collection, +1 notoriety and −1 standing to −2. Those ports close for two days. “I’ll have to explain the missing crates.” New work is a combined abandon-and-dismiss action and reunion text. Do not award the separate release ration on a pre-demand wave. If the rare bounty overlap is absent, use the same fork without the bounty (former.go:144–179, bounty.go:10–18,69–85, demand.go:39–64,82–101, standing.go:10,38–61).
5. **Put my name beside yours.** At 12 morale with 12 hands, no arrears, 10g and a first officer at +3 trust who has never vouched, payday is tomorrow. “They’ll take my word. Will you have the money?” **Pay the bonus.** Spend 6g, morale 40, keep the guarantee, leave 4g against 6g still due. Earn 2g before payday or fall behind. **Let the officer vouch.** Morale 32, keep 10g, consume the guarantee. Pay on time and the officer remembers respect (+2 payday morale while first officer). Spend below the obligation and default, and they remember betrayal (−2 instead, friendship care lost). **Refuse.** Keep 10g and the guarantee, stay at 12 with no new hearing until recovery, risk loss at zero. New work is a projected balance and the officer returning with the result even if now commanding elsewhere (mutiny.go:26–72, pledge.go:39–96, supper.go:41–47, **07**).

Ship 1 first. It requires no lucky intersection, introduces a person before a statistic, and gives a reason to replay the very same bay. Then try 2 and 3. Save 4 and 5 for later careers.

## 5. Proposed first twenty minutes

**Target pacing, not a timer.** Let experienced players skip immediately. Use the ordinary simulation, pause for decisions and allow the following beats to happen early. The player can finish a satisfying short story in a few minutes. The rest of the session tests whether curiosity carries them further.

| Time | What the player sees and does | Implementation and intended feeling |
|---|---|---|
| 0–1 | **First voyage • Moon Key** is highlighted. “Storm survived a wreck. Hailey lost her crew in one.” Enter begins seed 42. Offer a clear exit from tips. | Reorder splash.go:14–46 and reuse guide.go:16–24. Keep custom and Quick starts. Establish a person and a question immediately. |
| 1–2 | At the berth, pause until the first order. Show ship, bow, wind, four meals, 6g due day 3. Enter opens a quay with two plotted prospects. “Rum Harbour • 11g on arrival” and “Wreck east • 12g in the box.” | Use courierRows and localWreck. Show one selected course at a time and a preview of the other. Label mail as untimed. Picking a wreck changes the route, leaving accepted mail alive. No invented expiry. |
| 2–3 | Hailey asks for her toast. “6g • Hailey can plot ports and look for her crew” or “Keep 6g • follow the wreck bearings yourself or let Hailey steer them.” Show the purse afterward. | Combine the purchase and favor with explicit consent. Both can use the wreck waypoints without XP. For no-toast mail offer manual/waypoint sailing or captain plotting when eligible. Never suggest a disabled N. See course.go:133–174, wreck.go:97–150. |
| 3–5 | On a clear patch, offer one voluntary turn at half sail. See the bow move and wake bend. “You have the helm • N hands it back.” Keep 1× for the demonstration, offer 8× and leave R accessible. | Use 2, A/D, N and actual progress. No forced maneuver near land. Expose safe shallows and time cost. On a wind stall let the player observe a correction or intervene. Avoid spending an entire passage reading a disappearing tip. |
| 5–7 | On the wreck branch, furl and Enter. Show 12g, Hailey’s response, survivor progress 1/2 and the light bearing. On the mail branch, dock for 11g and a standing gain. Show the purse change and a nearby available lead instead of ending with save instructions. | Pin the next relevant action. Wreck-first can continue to the letter via a visible “Resume Rum Harbour” action that reselects the destination after waypoints. Mail-first can return to the original rumor. Reuse survey and salvage. The first surprise changes the plan. |
| 7–10 | Offer a single real contact on the chosen leg. “A loaded trader is crossing. Keep course / intercept.” Freeze on sight. Show flag, ready hands and destination where known. Intercept closes and pauses, H opens negotiation. | Reuse watchPause, Examine and intercept (watch.go:66–94, pursuit.go:39–61, delegated_pursuit.go:17–25). **Traffic needs deliberate placement or seed selection.** Preflight the two routes at different departure times. If necessary start one existing inbound merchant near the approaches, as battle.go:68–85 moves an existing trader. Preserve its cargo, destination and movement, never auto-demand. If already gone, use the lighthouse or return lead immediately. No waiting for a spawn. |
| 10–13 | Predict what the flag will cost. Pass, demand, take, share or release. On refusal, withdraw or fight. Pause the first fight before time runs. Teach one firing pass and the five-tile limit. | Use **13–14**'s comparison and existing consequences. Never script surrender or imply that passing earns a ration. If the player avoids a fight, show the other captain proceeding and let the helm resume. |
| 13–16 | At an eligible berth, Hailey asks “Where should we put their names?” Personal log gives 1 XP, carving them on the quay gives +1 local standing if below cap. Otherwise show a relevant unfinished request. Offer supper only when food and trust make sense. | Surface existing homecoming from the arrival receipt via the named hero, using adjacency after exiting dock (homecoming.go:19–93). Keep this choice separate from the generic next job. The emotional climax is a name on a quay. |
| 16–18 | Invite a second self-directed leg. Show the second wreck needed for the survivor title when known, an actual cash opportunity, or the consequences of damaged standing. Let the player stock up, repair or keep the profit. | Reuse career.go:12–25,62–90 and the real shops. Show costs before action, actual changes afterward. Keep routine pay automatic. No forced mutiny or patrol. |
| 18–20 | At an open port show one short account, e.g. “Hailey found the names. You put them on the quay. The letter is still in your coat.” Offer Continue, Save, or explicitly retire and replay. After retirement, Same bay or New sea. | Use actual log, relationship, cargo and standing state only. Link to retirement.go:27–78 and warn about the one save slot (voyage_menu.go:44–56). Same seed means the same starting conditions, not the same outcome. Suggest the untried choice. Never silently retire or overwrite. |

**Solo-dev cut line.** First prototype just the quay fork, linked toast, persistent result and Homecoming invitation with existing menus. Test it before engineering merchant placement. If the wreck still fails to produce a remembered person, rewrite the reveal. If people remember Hailey but never meet anyone at sea, work on the contact. The design document's full market race needs a genuine competitor and price response. The fixed 18g contract cannot stand in for a moving spot price.

## 6. One-page observation protocol | Five new captains

**Setup.** Five people who have never played, individually, about 30 minutes each. Include players unfamiliar with sailing games and regular strategy players. Use the same build, fresh isolated save state, seed 42, 1280×800, normal input devices. Note keyboard/pointer use and motion or sound preferences. Record screen and voice only with consent. Run all five on one version. Use a new five for a revision if possible. A split of two versus three is too weak to rank versions.

**Opening script.** “We’re testing the game. You can stop whenever you like. Start as you would at home. Try to come back with something worth the trip and keep your people going. Say what you expect when you make a decision.” Start at title. No mention of guide, letter, wreck, officer or hotkeys. Do not correct the chosen mode. Start wall time now. Let normal menus and mistakes count.

**Tasks and observation**

- **0–5 min.** Watch silently. Record first click, first stated goal, first spend, first movement, wrong-mode actions, menu loops and longest hesitation. Before a commitment ask once, “What do you think will change?” Record their prediction verbatim.
- **5–12 min.** If still needed, ask “Can you change the ship’s direction, then have someone else steer?” Ask who is in control. At a hazard or contact, “What might you lose here?” Mark whether they recognized the option to pass. Count missing exposure separately from misunderstanding. Let them collect a reward and find its cost without prompting.
- **12–20 min.** “Do whatever interests you, or stop.” Record voluntary detours, a second goal, return to a specific person, stopping point and save or replay attempts. At 90 seconds stuck ask “What are you looking for?” After another 30 seconds offer one directional hint if needed. Timestamp it and score that task as assisted. No freezing the opening clock to coach.
- **At 20 min.** Before debrief, offer equal time to stop, continue, or start again for up to five minutes. Make a disposable fresh instance available so a replay does not risk their voyage. Record actual choice and first different action. Intent and a second delivery on the same run do not count as replay.
- **Debrief.** “Tell me what happened as if I hadn’t seen it. Who mattered? What did that person change? Where did your money go? When did you feel in danger? What would you do differently? What almost made you stop?” If no combat occurred, optionally show paused Crown Reef afterward for one minute. Record comprehension separately.

**Pass gates set in advance.** Each row passes only at the stated threshold. Missing exposure fails the delivery of that beat. For diagnosis also report correct responses among those exposed.

| Signal | Threshold out of five |
|---|---|
| Starts moving with an intelligible goal, unaided | ≥4 by minute 4 |
| Can take and return the helm and identify who steers | ≥4 by minute 10 |
| Predicts a real cost and collects a reward, distinguishes goods from gold | ≥4 by minute 12 |
| Encounters and explains a consequential hazard or contact, including a safe way out | ≥3 by minute 15 |
| Recalls a sailor unprompted by name or unique description **and** a consequence | ≥3 at debrief |
| Voluntarily starts a fresh run and changes a decision | ≥3 by minute 25 |

Use one row per player with timestamps, path, assists, exact quotes, first wrong expectation and replay behavior. Report raw counts and the two most frequent failure points. Fix the earliest failed gate first. If all operational gates pass and replay fails, inspect the unused alternative and ending before adding tutorials. Five sessions identify friction, not a population retention rate.

## Reproduction appendix

The temporary test below ran in this evaluation copy alongside the supplied probes. To reproduce, save the block as `zz_ux_test.go` beside `zz_probe_test.go` and run the following from the copy. The audit logs observations. Only the existing guided test asserts its expected economics. The second Audit path intentionally tries captain plotting before earning XP. It fails on the seed-42 starter and is excluded from the course table.

```sh
GOPROXY=off go test -count=1 -run '^(TestUX(Audit|Paths|Views)|TestGuidedFirstDelivery)$' . -v
```

<details>
<summary>Seed 42 input traces, key inventory and visited-state counter</summary>

```go
package main

import (
	"fmt"
	"pirate-wars/cmd/world"
	"sort"
	"strings"
	"testing"
)

func TestUXAudit(t *testing.T) {
	g := fresh(42)
	all := map[string]bool{}
	total := 0
	for _, km := range []KeyMap{titleKeyMap(), creatorKeyMap(), sailingKeyMap(), miniMapKeyMap(), examineKeyMap(), dockKeyMap(), hailKeyMap(), crewKeyMap(), voyageKeyMap(), logKeyMap(), helpKeyMap(), quitConfirmKeyMap(), careerKeyMap(), mutinyKeyMap(), lossKeyMap()} {
		n := 0
		for _, it := range km {
			for _, key := range it.key {
				all[key] = true
				n++
			}
		}
		total += n
		t.Log(len(km), n, len(all), total)
	}
	var keys []string
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	t.Log(keys)
	for _, path := range [][]string{{"F", "Enter", "J", "M", "1", "B", "H", "C", "F", "Escape", "Escape", "N", "R"}, {"F", "Enter", "J", "Escape", "M", "T", "N"}} {
		ViewType = world.ViewTypeTitle
		for _, k := range path {
			g.handleKeyPress(k)
			h, d := g.firstVoyageHint()
			t.Log(k, ViewType, h, d, g.hold.Gold, g.company.Officer.XP)
		}
		for i := 0; i < 1200 && g.course.Active; i++ {
			g.processTick()
		}
		t.Log("arrival", g.clock.CurrentTick(), g.damage, g.activeNotice(), g.paused)
		g.handleKeyPress("Enter")
		t.Log("paid", g.hold.Gold, g.company.Officer.XP, g.company.Deliveries)
	}
}
func TestUXPaths(t *testing.T) {
	for _, path := range [][]string{{"F", "Enter", "J", "M", "1", "B", "H", "C", "F", "Escape", "Escape", "N", "R"}, {"F", "Enter", "J", "M", "1", "B", "H", "C", "F", "T", "W", "Escape", "Escape", "N"}, {"F", "Enter", "T", "W", "Escape", "Escape", "N"}} {
		g := fresh(42)
		ViewType = world.ViewTypeTitle
		for _, k := range path {
			g.handleKeyPress(k)
		}
		t.Log(path, g.company.Captain, g.company.Profile.Attributes, g.company.captainCanPlot(), g.company.Officer.Name, g.company.Officer.trust(g.company.Command.ID), g.course.Active, len(g.course.Points), len(g.course.Route))
		frames, contacts, near := 0, 0, 0
		for ; frames < 60000 && g.course.Active && !g.paused; frames++ {
			g.advanceTravel(60)
			if len(g.nearbyShips()) > 0 {
				contacts++
			}
			if g.nearbyWreck() != nil {
				near++
			}
		}
		t.Log("frames", frames, "alongside frames", contacts, "wreck frames", near, "arrival", g.clock.CurrentTick(), g.damage, g.stores.Food, g.activeNotice(), g.paused)
		g.handleKeyPress("Enter")
		t.Log("paid", g.hold.Gold, g.company.Officer.XP, g.company.Deliveries, g.company.Officer.AmbitionDone, g.activeNotice())
	}
}

func TestUXViews(t *testing.T) {
	g := fresh(42)
	seen := map[string]bool{}
	for _, seq := range []string{"Enter Escape Space", "F1 Escape", "ctrl+q Escape", "Space M", "Space X", "Space G", "Space V W", "Space V C", "Space Enter H Space", "Space Enter H R L", "Space Enter H C", "Space Enter F", "Space Enter T", "Space Enter U", "Space Enter S L", "Space Enter S O", "Space Enter M B H C F Escape Escape K Z Space", "Space K 5", "Space K Space", "Space Enter H R Escape Escape K A 3", "Space Enter H R Escape Escape K A J", "Space K C H U A S I W Y"} {
		g = fresh(42)
		ViewType = world.ViewTypeTitle
		seen["title"] = true
		for _, k := range strings.Fields(seq) {
			g.handleKeyPress(k)
			id := fmt.Sprint(ViewType)
			switch ViewType {
			case world.ViewTypeTitle:
				id = "title"
			case world.ViewTypeDock:
				id = fmt.Sprint("dock-", g.dockPage)
			case world.ViewTypeCrew:
				id = fmt.Sprint("company-", g.companyPage)
			case world.ViewTypeVoyage:
				if g.watchOpen {
					id = "watch"
				}
			}
			seen[id] = true
		}
	}
	t.Log(len(seen), seen)
}
```

</details>

## Ranked summary

1. **Give the opening to Hailey.** The untouched wreck yields 62g in the purse. Buy her toast first and the same discovery leaves 56g, completes her ambition and opens a choice about memorializing the crew. The six gold buys a consequence the player can retell. Put that choice beside the 11g letter.
2. **Make the sea legible at both speeds.** The guide took 14 presses through payment, but the accelerated crossing took just 84 simulated updates. Keep the helm owner visible, offer one safe turn and pause for a real, optional contact. Default passage can silently pass merchants.
3. **Reduce the opening menu work.** Across 22 input paths, 37 states were accessible before moving. Present the request at the point of purchase, keep the reserve and price checks, surface advanced controls on demand and distinguish cargo margin from mail pay.
4. **Give actions distinct feedback.** Start with sail catch, a persistent arrival action and a receipt. Separate cannon release, hit, miss, escape, cargo and cash visually and by sound. Keep every outcome readable muted.
5. **Test replay behavior.** Give five first-time captains a genuine chance to stop. Look for three who voluntarily restart and change their decision. Track whether they remember a person and a consequence before investing in more content.
