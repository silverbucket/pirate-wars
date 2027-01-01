# 06 · World and people

## 1. What this is for

You put the last of your gold into cloth. Ahead, a low sloop turns away from an empty packet and cuts across your bow. You can lighten ship, run for the shoals or lead it past the Dutch patrol. Last winter you sold out the patrol's captain. Will she still help?

Three decisions should survive a whole career.

* **What will I risk on this crossing?** A deep hold attracts trouble. A better lookout, a practiced crew and eventually a brig change which routes look profitable. That serves pillars 1 and 2 of the [foundation](00-foundation.md).
* **Who needs this ship to arrive?** Follow the packet. See who catches it. Get to market first, save the captain or take the cargo yourself. The shortage and the survivor should both matter next month. Pillars 3 and 4.
* **Whose word will I take?** The governor wants a prize. The skipper once fed my crew. In ten years one of them may be dead, and the other may still be telling the story. Pillars 4 and 5.

Ship the first decision after the first duel (P5, proposed). Give one pirate a reason to turn. If nobody reads that turn, stop there and fix it.

## 2. What exists today

**WP-1 is [playable](evidence/wp-1-crane.md).** Silas Crane cruises between two ports, chooses a visible loaded ship and can take cargo from the player. In [WP-2](evidence/wp-2-crossing.md), he signals a trader for eight ticks. You can intervene alongside him. Otherwise the captains settle the demand and carry their shares to separate markets. A witness close enough to identify both ships sees the outcome in the log. The guided encounter waits for CA-5.

[WP-3](evidence/wp-3-reed.md) carries demands by the flagship and company sloop. Surviving captains file them at actual berths. Flags shows the latest demand at the current port, and the log keeps the witness and courier.

[WP-4](evidence/wp-4-friends.md) applies infamy at first filing and a national penalty when the injured flag hears. Ships relay verdicts through neutral ports. Hostile harbours offer restitution or a free passage carrying an apology. Traders remember rescues, releases and seizures separately from their flag. A friend can feed you even when the harbour turns you away.

[WP-5](evidence/wp-5-letters.md) separates the bounty for a shipment from the letter permitting one demand. The league stays neutral. Licensed prizes and rescues count towards Harbour Protector. The patent now clears one flagship inspection per issuer each year.

**[CF-3 is playable](evidence/career-diplomacy.md).** The Port Office names the dispute, the next talks and the current defensive partner. [English proof of a powder seizure](evidence/career-diplomacy.md#powder-among-the-cloth), French relief cloth, Dutch rescues and Spanish prize proof can win an early settlement and patrol protection. A captain trusted by both sides can pledge safe passage to earn cover from both. [Three days to peace](evidence/career-diplomacy.md#three-days-to-peace) follows a delivery through the blockade or a signed account of an ammunition search into the next talks.

[The prisoner list](evidence/career-diplomacy.md#the-prisoner-list) gives a trusted captain a diplomatic voyage in the first six months of war. Carry survivors’ names to the rival government and broker peace early to earn immediate protection on the water.

[WP-6](evidence/wp-6-escort.md) sends one naval patrol against the pirate nearest its station. [OS-5](evidence/os-5-pirates.md) made it three pirates, each with a water and a way of working. Its station protects home and allied merchants, plus captains with +60 locally or with the current partner unless the station is hostile. A patrol can witness a demand, break off an escort and carry testimony back. Hostile entry fines still use the existing patrol chase. [WP-7](evidence/wp-7-hunters.md) sends a navy brig or frigate after a captain a nation has shut out, once its ports know of 40 infamy and hear where they are. [WP-8](evidence/wp-8-patrol.md) can send the free patrol to intercept cargo outside an opposing harbour. The first runner uses a real trader and shipment. [The runner can seek a safer berth](evidence/wp-8-patrol.md#watch-cordelia-choose-a-berth) using the visible patrol and carried prices. [Blockaded towns](evidence/career-occupation.md#play-the-crossing) can surrender or negotiate access in wide-sea careers. In the separate [Coral Gate siege trial](siege-campaign.md), a relief ship can arm the eastern guns and the garrison keeps its shot until the landing. Changes of calling and privateer orders are still planned.

[WP-9](evidence/wp-9-people.md) puts the first two named people to sea and ashore. **Governor Bell** sits at the busiest English port, posts bounties in person and reads each proven name aloud. **Red Bobbin** sails a French trader and asks for an escort. Give your word at a hail, stay within eight tiles for the last three days and they remember it. Demand their cargo instead and they remember that. Anyone you have a history with can ask for the same promise, including a former officer, who keeps one identity through capture and a new command. Not built yet: the yearly gift of one unit, painted pennants, the governor's audience at 300 renown, which waits for CA-6, and the other six faces.

The table records the starting point at `cdf1eaf`. Paths start at the repository root.

| Where | Keep | Change or remove |
| --- | --- | --- |
| `internal/common/character.go` → `Flags`, `internal/town/town.go` → `GetFlag` | Five names, colours and seeded order. Towns use 40-tile districts. | Separate hull from flag art. Guarantee all flags on the small chart. |
| `internal/npc/npc.go` → `Create`, `ResolveMovements`, `traderStep` and `internal/npc/trade.go` → `tradeAt` | Two ports, wind, occupied tiles, forecast, actual stock changes, empty return if margins fail. | All start as traders. Split intent from stepping. Keep the cargo aboard during diversion. |
| `sailing_tick.go` → `resolveSailingTick`, `internal/npc/engagement.go` → `next` | Wind, player, traffic in order. Legal steps scored for wind, turns, distance and fort cover. | Only one contested merchant gets special steering. Add pursuit between independent ships. |
| `standing.go` → `changeStanding`, `reopenPorts`, `courier.go` → `updateCourier` | Per-flag consequences and delivery credit. | Today −2 closes for two days, reopens at −1, letters give +1 up to +3. Replace timer and every `Reopens` check together. |
| `diplomacy.go` → `treaty`, `commission.go` → `rivalFlag`, `licensed`, `sloop_raid.go` → `spendCommission` | Staggered four days of war, two of truce. One demand shared with the sloop. | Pirate names English as rival without reciprocity. Make relations symmetric. Store the actual target. |
| `bounty.go` → `bountyOffer`, `checkBounty`, `collectBounty` | Largest eligible inbound rival shipment, 10g on return, earned claims survive truce. | Track shipment and proof independently of the ship's survival. Replace live distant bearings. |
| `demand.go` → `demandCargo`, `internal/npc/demand.go` → `AnswerDemand`, `TransferPrize`, `mercy.go` → `grantPassage` | Compare hands. Half a load can change hands once. A released captain can return a ration. | Replace immediate standing loss and notoriety with reports. Currently a demand costs 1 notoriety unless licensed, force adds 2. |
| `customs.go` → `raiseNotoriety`, `chaseTick`, `patrol.go` → `checkPatrol` | Seven-tile harbour warning, free berth, escape at nine tiles or 60 ticks, fine up to 8g. | Every third point can create customs near you. Hostile patrols share that single slot. Launch from informed ports instead. **Built early, on the owner’s decision:** customs no longer chase anyone at sea. A nation whose ports are closed to you sends one navy patrol per closure. Its captain takes your cargo and half your gold, or you fight a sloop with 16 trained hands for +20 infamy and −18 standing. The ship then sails home. Customs work at one port per nation and catch smugglers. |
| `former.go` → `partWays`, `formerTick`, `meetFormer`, `demandStrength` | One departing hero takes a merchant command after a day. A friendly reunion can give 10 morale. Betrayal can ensure refusal. | `AppointCaptain` replaces a name. Bind identity explicitly, keep the hero and stop broadcasting their position. |
| `voyage_save.go` → `snapshot`, `restore` | Trader stream, passages, wind, relations, cutter and validation. | Version the new records. Old assumptions include a live bounty target and timed closures. |

**Existing measurements.** The [economy experiment](evidence/economy-prototype.md) reports median merchant visibility rising from 11% to 57% of ticks across configurations. Many things changed together. In the [crew audit](evidence/crew-events-prototype.md) a courier had at least one maxed flag for 73% of sea ticks and never a negative one. The [roadmap](../ROADMAP.md#a-patrol-from-the-closed-harbour) records eight ticks from launch to fine on one route. The [opening trace](evidence/first-session.md) shows how easily acceleration hides a meeting. These are scripted observations. I made no new gameplay measurements. My bet is that a visible change of course and an advance warning matter more than extra traffic.

## 3. The design

All new numbers are **starting values**. Use the foundation's clock, hulls and ranges. Examples assume P1, one day becomes one career month. P4's eight principals are a proposed ceiling for the first cast.

### A sail turns

First add one pirate sloop to a busy lane outside harbour protection. Give it two real ports to cruise between and a Pirate port to sell at. Show load by waterline. Cargo units divided by usable hold give bands 0 (empty), 1 (under 25%), 2 (25–49%), 3 (50% or more). Exclude hands, supplies and gold. An ordinary target needs two transferable units. A deep waterline tells you nothing about the goods themselves.

Use Chebyshev distance in tiles and clear sight over water. A lookout sees a sail at 14, hull and calling pennant at 10, load at 8, identity and flag at 6, exact terms alongside. Use the same base sight for both sides. Skills may extend it. The owner fixed examining and following a ship at 8 tiles, or 10 with a spyglass, so a larger window shows more sea but gives no advantage. A marked target shows the last observation and its date after sight breaks. No tracking through land. At the first hostile turn toward us, stop accelerated travel before another step, suspend the course, draw the intercept and say why. Resuming takes an order. Other chases stay quiet unless selected.

`Cruise → Close → Hail → Fight or Release → Return → Cruise`. From any sailing state, `Flee` overrides pursuit. Pick the best eligible contact, ties by distance then permanent ship ID. Keep that target until invalid, out of sight for eight ticks, or 60 ticks in pursuit. Steer for its last seen tile plus two projected legal steps. Flee by maximizing separation with wind and turn costs, then resume the interrupted route after eight clear ticks. Ignore that pursuer or quarry for 60 ticks after separation. Ships can still defend themselves.

At adjacency the pirate names half the cargo, rounded down, capped by free space. Take from the largest stack first, ties in goods order. Show shortages this would cause. Give cargo, attempt escape or fight. Refusal lets the pirate press combat through `BattleSetup`. Escape uses the sailing chase until contact breaks or the pirate catches up again, then fight. No repeated toll. A pirate with loot sails home to unload. No toll inside a home harbour's seven-tile patrol circle. For the first test, sail past a loaded trading sloop with eight hands. The pirate can rob it before meeting you. Later, pirate brigs can threaten merchantmen.

**Guided opening only.** Use 05's first pirate, Silas Crane, a minor recurring part with ten hands and skill 1. Stage the approach on the first eligible leg in 05's window, by the third at latest. Reserve his cruise route before departure. Use an open crossing with steady wind and the player upwind. The tavern tip about a shipment worth at least 15g substitutes for the usual load test. For a single valuable crate, quote that crate explicitly instead of rounding to zero. Keep the ordinary chase, victory and witness rules. The robbed player can file for a posting at the next berth. That personal testimony needs no second witness. Save 05's one-use leniency on defeat and his memory of the haul. If still afloat, he turns from a player's brig because he can see its guns.

### Read behaviour before reading a name

Separate flag pattern on the stern, calling symbol at the mast and wake direction. Draw a small hook toward the selected ship's quarry. Reserve the danger outline for threats to us. Hail and examine spell out all three cues in words. Hide distant detail before overlapping hulls.

For decisions use visible strength `V = total guns + floor(full hands / 5)` from hull class. Halve, rounding down, for visibly crippled ships (hull or sails at 40 or less remaining). No peeking at skills or money. A ship below sailing minimum seeks refuge if able, otherwise strikes when challenged. All break off at 30 remaining hull or sails. Inside battle, 01 decides tactics and surrender.

| Calling and mark | Cruise and selection, highest first | Break or finish |
| --- | --- | --- |
| Trader · crate | Run the profitable load between scheduled ports. Never initiate. | Flee a hostile turn toward the nearest open friendly or neutral berth. Yield to superior hands if caught. Resume delivery. |
| Pirate · hook | Cross the lane. Choose highest load band ≥2 among traders, smugglers and player with V ≤ own. Skip a target within four of a navy ship protecting it. | Run from pursuing law or stronger quarry. Take one toll, return to fence. |
| Hunter · chain | Sail from a posting to the last reported lane. Seek the highest known infamy under warrant, including other pirates, up to 1.5× own V. | Break above that ratio. Return proof or seek a fresh lead. |
| Renown seeker · star | Visit ports naming recent victors. Offer a duel to the highest known eligible renown. | Salute a refusal. Leave a stronger pursuer alone. Return to announce the result. |
| Privateer · split quill | Carry a specific letter. Seek the deepest eligible enemy merchant or smuggler up to own V. | Flee superior opposition. After one demand go home for renewal. Divert on truce. |
| Smuggler · crescent | Carry the port's shortage good through a blockade. Prefer highest positive margin after detour, then shortest leg. | Steer outside navy sight where possible. Flee inspection, give up the restricted lot if caught. |
| Navy · anchor | Patrol a port or blockade station. Prioritize a witnessed attack on protected shipping, then hostile entrants, then restricted cargo at the line. | Shadow superior force outside contact. Break pursuit nine tiles from station. Escort a saved ship as far as that limit. |

Protection covers own flag, treaty partners and allied players, except the aggressor. A navy ship taking up pursuit can make a pirate turn away. Nobody joins an active duel. Any ship may run from an attacker. For a player target use the same tests regardless of background. Navy judges papers, cargo and conduct. A merchant can be a famous outlaw.

At a berth, review a captain's calling once per six months. A trader after two consecutive empty legs takes a profitable blockade job if available. A smuggler returns to trade after confiscation. A trader at war who lost cargo to a raid may instead take an available state letter (first priority). A privateer returns to trade at peace. A pirate with two consecutive paid hauls and a clean record can become a seeker. A seeker with two wins can take a posted hunt. Hunters without postings return to seeking fame. Navy keeps its post. Retain one ordinary trader on each guaranteed supply route, backfill before changing, and defer when no slot exists. Principals keep their authored goals. Show the old pennant struck out on the next hail.

### Five flags, two fronts

Keep flag order. On chart creation give each flag at least two accessible ports. For a missing berth assignment take the highest-ID suitable port of the most represented flag with more than two, ties in flag order. Protect the starting pair. Keep 03's neutral fence accessible outside a league port regardless of standing. It buys cargo only. Coordinate placement with 03. A flag says who protects shipping. Pirate is a league of free ports. Even a Pirate trader may sail peacefully.

| Flag and pattern | Interest | Service at ally standing |
| --- | --- | --- |
| Pirate · saltire | A market for captured goods | [Planned as WP-7b](#hunter-news-at-the-league). Receive the last reported hunter position and heading at every league berth |
| French · diamond | Provisioning relief ports | [Playable at Port Indigo](evidence/french-relief.md). Check the last stock report and known shipments, buy the missing cloth and decide whether to give it to the sailmakers. |
| English · cross | Intercepting rival freight | [Playable at Needle Rock](evidence/career-diplomacy.md#the-sailing-orders-at-needle-rock). The collector shares the departure and destination of a bounty ship. Wait at the posting with sails furled and the lookout pauses play on sighting it. |
| Dutch · bars | Keeping passages open | [Playable at Rum Harbour](evidence/dutch-watch.md). Choose which approach the free patrol will guard on its next trip out and back. |
| Spanish · disc | Bringing prizes before a court | [Playable at Old Lantern](evidence/career-diplomacy.md#the-warrant-from-rose-cay). Any Spanish port that knows you as an ally pays an earned Spanish bounty. Filing proof on arrival counts. |

#### Hunter news at the league

**Being built as WP-7b.** [WP-7](evidence/wp-7-hunters.md) puts hunters to sea and records who sighted them.

A captain with +60 league standing docks at a pirate port. Someone there tells them which ship is hunting them, where she was last seen, which way she was heading and when. “The brig Resolute was off Sable Cove nine days ago, Captain, heading north. That's the last we heard.” The captain can mark that spot on the chart, then choose another route or go looking for her.

- **Only what this port has heard.** Use the newest sighting that has reached this berth by ship. Another league port may have older or newer news.
- **Never her live position.** Always give the date, and never move the chart mark to follow her. An old sighting can be wrong by now, and the captain should be able to tell.
- **Say when there is no news.** If no sighting has arrived, say so. Don't guess, and don't pass off an ordinary naval patrol as a hunter.
- **What it needs from WP-7.** A read-only record of each sighting with the ship, position, heading, date and the ports that have heard it. This step doesn't create hunters or change their orders.

**D24 · Terms of war and peace.** A war lasts at least a year and can run for several years. A truce lasts at least six months. The [calendar](../../internal/game/diplomacy.go) holds first talks after twelve months and tries again every six months. A signed English–French truce changes defensive partners. Each front stays quiet for at least six months before a two-month mobilisation.

Alliances share protection and reports. They never expand a letter's target list. Post confirmed changes and dates in the Port Office. Distinguish a review date from a signed truce. Hide rival actions for the neutral league. Apply changes at tick start, end obsolete pursuits and stop travel if orders changed. Preserve agreed battle terms and earned proof.

**Blockade proposal.** The original WP-8 experiment assumed the third month of a short war. The timing for longer wars is open. One side blockades the opposing port that imported most last month (ties by ID). Alternate attacker by front cycle, first listed side first. Exclude the starting pair and the defender's last open port. Neutral commercial entry stays open even to an enemy merchant unless personally barred. Skip the blockade if no navy ship can be spared. Divert a real patrol. Draw a four-tile ring, active only while on station inside it. Demand the port's shortage good from inbound ships carrying it. Show the restricted good before departure. Surrender it, turn away or run the line. Inspect at adjacency only. Confiscate up to free capacity and carry it back to the attacker. Violence against an inspecting navy follows ordinary rules. Ordinary traders divert to the nearest unrestricted port accepting the load. Smugglers and players can slip past. Unloading still changes stock. No passive price modifier. Leaving station opens a gap.

### What a signature buys

Clamp standing per flag to −100…100, initially zero. Hostile at ≤−50 closes ordinary entry and sends patrols. Wary −49…−1 allows trade but denies state jobs. At ≥0 allow ordinary postings. At ≥20 offer a letter during war. At ≥60 grant the ally service and local protection. Use one access query for chart, course, dock, fort, dispatch and retirement. Recheck at arrival. A prize sale already accepted at dispatch is the one exception and completes, as [03](03-economy-ships.md) says. Preserve cargo and obligations on refusal. Permit departure if terms change in port.

| Deed | Standing when known | Infamy when filed |
| --- | --- | --- |
| Complete a delivery including mail | +4 destination, once per flag per month, cannot raise above +24 by this route | 0 |
| Save a ship by driving its attacker off, or deliver a requested blockade relief lot | +12 beneficiary once per distinct attack or requested lot | 0 |
| Sign a letter | +0 issuer, −10 target on public registration | 0 |
| Demand, even on refusal | −12 victim | +10, waived by letter |
| Initiate force | additional −18 victim | +20 |
| Take proof of a licensed prize home. That means cargo yielded to a demand made under your letter, against its named enemy. Anything taken by force after a refusal doesn't count. | +10 issuer once per prize | 0 additional |
| Sell a tavern lot at a watched quay | −8 local | +10 |
| Break an agreed release after surrender | additional −25 victim | +30 |

One encounter, one charge per row. Count deliberate breaches only. Committed shots landing late are exempt. For a hostile act after a strike, use unlawful seizure if offered in settlement. Never reopen fire. Defending against an attack, helping its victim and consenting to a duel are lawful. A release leaves the demand on record. Cap delivery increases with `max(old, min(24, old + 4))`. Only signed deliveries count. Credit mail once per directed route per year. Do not stack mail and freight. Relief requires three requested units delivered through an active line, once per port per blockade. Exclude attacks arranged by the player's company. At ≥60 with three distinct rescues, relief deliveries or proven prizes for that flag, award a patent called Harbour Protector. It grants one inspection-free passage through that flag's blockade per year for either company ship. Suspend privileges below +60. Keep the date and issuer for retirement. National offices never replace renown titles.

One voluntary letter of marque at a time, free at +20 during war. Only the four states issue one. Store issuer, enemy and serial. Warn before signing if it will close a route. It covers the first demand against a vessel flying that enemy flag, even on refusal. Force remains a crime. Attacking the issuer voids it. Truce suspends it, renewed war restores it. Surrender papers at any open port without refund. Spend atomically across both commands. A bounty is a separate offer with no immunity. Freeze terms on demand and settle a resulting battle before advancing its time cost. Cancel unwon postings at truce, unloading, release, destruction or another ship's claim. Bank earned proof until paid.

**Amnesty.** No automatic reopening. Any harbour's outer buoy accepts a petition even at −100. Offer 12g restitution or a free mission carrying a sealed apology from that buoy to another of its flag, delivered outside. No hold space required. Offer the petition by signal at seven tiles before interception. Grant safe approach past that flag's own patrol for the petition only. One petition at a time. On settlement raise hostile standing to −30 and deduct up to 15 of that flag's filed infamy. Revoke its papers. A fresh attack on that flag cancels the pending passage. Later reports still count. Personal betrayals remain. This is optional repair of one relationship. It never decides career survival.

### Who can tell on you?

1. Give the encounter an ID. Record each deed, actor, victim, flag, position, tick and authority at the time. Participants know immediately. A ship or staffed fort with clear identification sight within six at the deed can testify. Use 01's surviving witnesses for battle. A distant flash supplies no name. A surrendered crew released afloat is a witness. A captured crew can speak when landed. A fort files immediately. With nobody left to tell, there is no public charge.
2. Each witness carries the same sealed account to its next berth. A sunk carrier loses its copy. At a port, stamp first receipt and add the report to outgoing ships' mail. Each departure takes active reports at that port. Copies reference one shared record. A diversion delivers them wherever it actually docks. Allied navy ships also exchange mail alongside. Store one record with carrier IDs and a 16-bit receipt mask. Drop copies on full coverage or after six months. Keep filed totals and personal memories. Suppress duplicate receipts by ID even across reloads.
3. First filing anywhere adds infamy **once** to the actor's ledger under the injured flag. Public infamy is the sum, capped at 100 for dispatch. Each port uses only charges it has received. When the first port of the affected flag hears, apply the standing change once to that nation's score. Issue a stamped copy of the new score with an increasing serial. Send that decision by the same ships. Each post enforces its latest received serial. A newer decision includes all earlier filings. Keep sending the latest until superseded. Registration and awards start as official reports at the office. An amnesty grants a stamped clearance to present in person at other ports. A later decision takes precedence.
4. A named person learns on witnessing, docking where filed or receiving mail in office. Trigger each memory once. The player's log shows carriers seen, papers held and the latest terms learned by sight, hail or arrival. Mark stale estimates. Never announce a remote filing to the player. Approaching a harbour reveals its actual terms at seven tiles before patrol contact.

**Hunting.** At a port, total known charges after receipts. Each full quiet year without a new filing there removes 10, oldest charges first. Apply the same rule separately to the global ledger. **The owner has since ruled out customs chases:** skip the 20 tier, and send only the navy, for a nation’s worst enemies. At 40 send a professional brig to demand surrender. At 70 assign a frigate if available. [WP-7](evidence/wp-7-hunters.md) keeps one hunter at sea at a time. She gives up after 120 ticks of chase, because 60 is only 15 seconds of play. Still to build: a second search on the last known destination, which waits on its lane. If a hull is unavailable send the strongest affordable lower tier, with the same orders. Cap at two active hunters per quarry worldwide. Refit at port to change tier. Paying customs clears up to 10 points for a full fine, otherwise one per gold. Record a receipt. A hunter's capture passes to 05. Serving a national sentence clears that nation's filed cases by receipt. Other nations' claims, standing and personal memories survive.

**Replaced:** customs now catch a tavern sale on the quay, for 8g or a 16g bribe (`customs.go`). The earlier idea was that its dock witness requests immediate pursuit from that berth even below 20. Charge the same fine of up to 8g once on capture, with 03's lien. Test 16g later if smuggling pays too well. Mark those charges settled by incident ID so a second hunter cannot collect again.

Use the newest signed position or port sighting available there. Search to that point then patrol within eight tiles for 60 ticks. Return for news on failure. No fresh lead within one month means no launch. Allow one new dispatch per quarry per month, check free berths at least four tiles from the player, and log a visible departure. Hostile standing separately allows one navy intercept per visit within seven tiles. Rearm only after leaving sight for 60 ticks. Never stack two payment prompts.

**Seeking fame.** For targets with at least 100 renown, a seeker within 100 renown either way may offer a public contest. Use the last published score and require both ships above half hull and able to sail. Once per pair per year, at most one offer to the player in six months. Decline freely. Accept to fight until escape or first strike of colours under 01. Real damage and casualties remain possible. No cargo claim. Record winner, witnesses and rematch date for 05. Two computer captains can race for the same honour. Their next hail names the winner.

### Eight faces worth following

Proposed fictional bynames stay fixed across flags and job changes. Each governor sits at their flag's highest-volume port at creation (use scheduled arrivals, ties by ID). Give each sailor a home berth, a recognizable pennant repair and a route the tavern can name. Start at zero regard, clamp to −100…100. The table gives the particular things each remembers in addition to common rules.

| Person, start age and voice | Want and personal response | Where the choice comes back |
| --- | --- | --- |
| **Governor Bell**, English, 43. “A receipt. Even for the dead.” | Wants accounts closed before truce. +15 for bringing prize proof, −20 for abandoning a signed bounty. | At the English court, reads the old ship's name aloud. A friend gets the next inbound manifest. An enemy gets only the public posting. |
| **Governor Reed**, French, 34. “Which of them ate today?” | Wants the relief quay open. +20 for relief, −25 for taking a relief shipment even under licence. | Meets the next supply ship. Sends a friend provisions outside a closed port in exchange for the listed price. Refuses private sales after betrayal. |
| **Governor Flintglass**, Spanish, 51. “Bring me the captain alive.” | Wants testimony against the great rival. +20 for landing a captured raider, −20 for breaking surrender. | At court, a friend can ask where the witness last saw the rival. A foe finds the chair empty. |
| **Sounding Lead**, Dutch navy, 38. “Stay in my wake.” | Wants to bring every convoy home. +15 for driving off its attacker, −30 for selling its route. | White patch on anchor. At the next patrol a friend gets a shoal crossing marked. A foe still gets treaty protection, then inspection. |
| **Red Bobbin**, French trader, 24. “I promised them six bolts.” | Wants a cloth route through the line. +20 for escort to delivery, −25 for seizing cloth. | Stitched crate on the home shuttle. Shares the next departure with a friend. Refuses an enemy's demand even when outnumbered. |
| **Low Candle**, Pirate smuggler, 29. “One lamp means turn back.” | Wants a discreet landing. +15 for carrying a requested lot, −30 for identifying the boat to customs. | Burnt crescent. Returns each blockade with the last patrol sighting for a friend. Moves the rendezvous after betrayal. |
| **Six Knots**, English hunter, 31. “You can keep the boots.” | Wants to retire on one great capture. +15 for a true lead that ends in capture, −20 for warning the quarry. | Knotted chain at the posting port. Gives a wanted friend one hail to turn back before pursuit. Never tears up a warrant. |
| **The Gannet**, Spanish seeker, 22. “Who saw us?” | Wants first place in the retirement stories. +20 for honouring a rematch, −40 for breaking surrender in a prize fight. | Forked star. Publishes a friend's victory even when beaten. After betrayal seeks a lawful letter or hunt against you when eligible. |

**Give them something to remember.** A rescue gives +20 regard with the rescued person. Release with cargo gives +10 once per pair per year. Once a year a person may request one unit of a named good at hail. Transfer it for +5 once, no cash substitute. A favour is one explicit promise at a time per person, with a named shipment and a completion event. Show the table reward for success, otherwise +15.

For escort, hail to accept and stay within eight tiles for the final 24 sailing ticks before delivery. A deliberate demand against the charge breaks trust even on refusal. So does selling a promised route. Apply −40 once, replacing all lesser penalties with that person for the encounter. Resolve their answer using pre-demand regard. A third party sinking the charge ends the promise without blame. *Built in WP-9:* failing to turn up costs 10. No number was given here. Forgetting should sting less than a betrayal and still cost half of what the escort earns.

Keep the strongest unresolved injury, last kindness and latest meeting with date, ship and port. At ≥20 unlock the personal help above. At 300 renown request a governor's audience even without an introduction. Entry rules still apply. At ≤−20 refuse private work except restitution (deliver three requested units directly, +15 once per betrayal). Betrayal locks help until a new rescue or a completed restitution favour. Never sell office privileges for gifts.

A former officer keeps identity and history. Seed regard once from ten times signed trust, using −40 for a betrayed promise. Keep the reunion and ration hooks separate. Do not turn ordinary hands into relationship records. Cut marriage and family trees. A public pact already buys access and risks betrayal.

**Let the rival grow in view.** The Gannet starts in a sloop, takes ordinary contests and posts wins at the next port. At two and five proven wins seek a brig and frigate respectively, buying only when the purse covers 03's price and crew. Trade between contests to fund the next hull. At 300 player renown offer a named rematch after any prior duel, waiving only the score gap. A friendly rival can still want to beat you. A dead one leaves an unbeaten record, never a replacement boss.

Advance ages on 05's calendar, including lost years under proposed P2. At creation draw a retirement birthday from 55–62 and a death birthday 3–10 years later from seed and person ID. Retire at next berth, leaving office work to an anonymous clerk. Survivors of capture or losing a ship spend a year ashore before taking a vacant command. A confirmed death at sea ends appointments immediately. Death closes favours without penalty and leaves a dated log line when news arrives. A new career under proposed P3 inherits what [05](05-career.md) lists: sights, stories, one friend and one enemy. National standing starts again at zero.

On losing your ship to another captain preserve the seized hull ID, cargo and captor in 05's loss record. At the next port the captor commissions it if able to crew it, otherwise sells it to the next qualified vacant command. Keep it berthed until then. Update the tavern trail at observed transfers.

### Worked crossing

In this fixture Moon Key is English. You have English +24, French −30 and no filed crimes. Sign against France. Take Bell’s 10g bounty on a shipment of six cloth inbound to Moon Key. By the time you find the trader, French Rum Harbour has received the registration, bringing French standing to −40. The skipper is Red Bobbin. You promised her an escort at your last hail.

Demand cargo with more hands than hers. Bobbin yields. The letter is spent. Take three cloth. She remembers the broken escort at once (+20 to −20). Her ship and a nearby Dutch trader saw you. No infamy for the licensed demand. You can still enter Rum Harbour ahead of them. If the Dutch trader reaches Rum Harbour first the French post records −12, reaching −52. Bobbin's later account via Moon Key cannot charge twice. The warning at seven tiles names the reporting trader and lets you turn away. England still pays on proof (+10 to +34). Had you escorted her instead, her +20 would have put you at +40 regard. The bounty alone would never have licensed the demand.

### A cheap sea that keeps moving

Keep real tiles and stock everywhere for the 280×280 chart. Prototype budget of 56 traders plus up to 12 specialist ships, including named commands in those counts. Rebuild eight-tile spatial buckets once per tick. Step all sailing ships every tick. Reconsider goals within 16 tiles of the player every four ticks, elsewhere every 16, staggered by ID. Check adjacency, arrivals, fleeing and threats crossing sight every tick. Cache routes. Allow two new route searches per tick in FIFO order. Wait safely if blocked. Never let zoom or frame rate choose outcomes.

Resolve computer encounters identically near and far. Reserve adjacent pairs in tick then attacker ID order. Hold both ships for eight ticks of signalling before commitment, visible or distant. The player can hail the aggressor to divert it into a separate duel before lock. Resolve demands by hands first. On refusal or accepted contest use this integer approximation, only for unattended fights.

```
P = working guns * 3 + fit hands + 4 * captain skill + (6 if upwind else 0)
score = P + draw(seed, encounter ID, ship ID) mod 11
```

Skill is 1–5. Upwind means positive projection toward the wind source from the opponent. Use a stable seeded integer draw independent of travel RNG. Difference under 6 means separation. Otherwise higher score wins. Both lose 5 hull, loser loses another 10 and strikes. Clamp unattended hull loss at 1 remaining. On an aggressor victory, transfer the demanded cargo once or settle the warrant. A defending winner keeps its cargo. A contest awards only a recorded win. Send damaged ships under 40 home for repairs. No unattended deaths in this version. Queue one report. Never run a second tactical battle.

Target added work below 0.2 ms per sailing tick at p95 on the reference desktop. Measure in 64-tick bursts and report browser separately. Bucket work scales with ships plus local pairs, worst case 2,278 pairs among 68 NPCs. Profile a crowded harbour and a lost year before approximating movement.

Save stable ship, captain and shipment IDs, navigation, manifest, goal, target, station, last sighting, cooldowns, queued searches, pair locks and resolution tick. Save postings, papers, balances, receipts, report carriers, serials, birthdays, purse, memories and promises. Rebuild buckets. Reject duplicate appointments or transfers. Use one event ID for proof, prize, memory and log. Preserve the old save and explain incompatibility.

## 4. Sketches

Reuse Examine and the course strip. In motion, the hook and wake should tell the story before the text appears.

```text
 Wind ↗                   ≈≈▷  □ light packet
               shoal ...
         ⚓                 ⤷               ◁≈≈  hook
   Dutch patrol             ↙
                     ▲ YOU ▰▰▰
                     ║

 Pirate sloop turned for us · 8 tiles · heavy load
 Helm held for orders · Rum Harbour course suspended
 [Take helm]  [Plot past patrol]  [Resume course]
```

Replace the current Flags rows in place. Expand one flag at a time. The chart uses the same entry decision.

```text
 FLAGS      English +24    French −40    Dutch 0    Spanish 0    Pirate 0
 French  ◇  Wary          Rum Harbour reported open · 16 ticks ago
 War with England ends next month        Dutch treaty protection
 One demand left on English papers       Force adds 20 infamy
 Bounty 10g · Red Bobbin · before unloading or truce
 [Mark last sighting]   [Return papers]   [Other buyers]

 HAIL       Red Bobbin · French trader · six cloth
 “You said you'd see me in.”
 Escort promised at Moon Key             Regard +20
 Demand and take three    −40 regard     French −12 if reported
 Rum Harbour would close at −52          Dutch witness in sight
 [Keep escort]   [Demand]   [Leave]
```

Use the existing log for consequences. Mark information the captain actually has.

```text
 Witness sees demand ── carries report ──> Rum Harbour clerk
       └─ lost at sea                         ├─ local refusal
          copy lost                           └─ outbound mail → next port

 RUM HARBOUR · Entry denied · French −52
 Dutch trader reported your demand on Red Bobbin last month.
 [Pay 12g]  [Carry apology]  [Plot neutral fence]
```

## 5. How it connects

These are proposed field meanings for adjacent plans, independent of Go package boundaries. Keep the foundation's two battle values.

| Plan | Need from it | Give it |
| --- | --- | --- |
| 01 Naval combat | `BattleResult` outcome per side, damage, casualties, officer wounds, prize, time spent, notable moments, surviving witness IDs | `BattleSetup` with both hulls, fittings, damage, hands, officers and skills, opposing calling, skill, regard, wind, local map including fort side, seed and reason. Keep encounter ID and legal authority in voyage state. |
| 02 Battle drama | Approach acknowledged, selected action, result dismissed | Flag pattern, pennant, load band, target ID, closing bearing, last known tick, threat reason, cost preview, witness names and prior meeting |
| 03 Economy and ships | Port ID, region, reachable berths, market stock, imports, shortage good, batch quote, hull, manifest, free space, repair and hiring costs | Access by service, closed buyer alternative, blockade station, diversion destination, shipment ID and transferred quantities, bounty proof, fine incident ID |
| 04 Crew | Lookout range modifier, ready hands, officer ID, trust, promise breach, former appointment, watch order | Sighting with urgency, course suspension reason, reunion ID, rescued person, gift lot, dated favour result |
| 05 Career | Month, `passMonths`, alive status, first pirate conditions, published renown, contest award rules, retirement event | `Deed` kind, tick and target ID, captured ship and captor IDs, witnessed victory ID, opposed flag, lawful status, patent, named memory, rival record, loss captor and surviving witnesses. Only 05 scores renown. |
| 07 Technical | Stable IDs, independent draws, tick phases, save version, replay digest, benchmark harness | Saved fields above, ordered events and validation fixtures. Freeze voyage during battle, settle once, advance returned time once. |

## 6. Build slices

Each row is one or two PRs. Each adds a deterministic Go test for its check. Run `make` and `make test` (headless Linux uses `xvfb-run make test`). Save and restore just before the action in each fixture and compare subsequent state. Record a person's observations separately. Files listed include suggested additions.

| ID and dependency | Goal, scope and likely files | Script acceptance | A person should notice | Stop rule |
| --- | --- | --- | --- | --- |
| WP-1 · 01 voyage duel, 03 trading lane | One pirate hunts real loads. Add pennant, turn, escape and toll. Integrate the guided exception later in 05 CA-5. `internal/npc/npc.go`, `sailing_tick.go`, `demand.go` | Swap light and heavy sloops. Target swaps. At 64× stop before next step. Pay once. | Can predict the turn and choose a way out. | No second pirate until a player can escape under sail. The scripted escape works, and [OS-5](08-open-sea.md#os-5--pirates-plural) adds more at the owner's request. |
| WP-2 · WP-1 | Let the pirate rob a trader. Add pair lock, simple fight and delivery. `internal/npc/engagement.go`, `internal/npc/trade.go`, `voyage_save.go` | With six units and room, three reach each buyer. Reversing storage order preserves winner. | Following a trader explains the shortage. | Halt if stock duplicates or accelerated results diverge. |
| WP-3 · WP-2, 05 calendar | Carry a demand to one port and onward. Keep old penalties until conversion. `demand.go`, `mercy.go`, `captains_log.go`, `voyage_save.go` | Sink sole carrier, then repeat with two survivors. Zero versus one filing. | Can outrun the news and name the witness. | No extra rumour types until the refusal is explainable. |
| WP-4 · WP-3 | Replace score, closure and notoriety together. Add petition and common access query. `standing.go`, `dock_ui.go`, `chart_course.go`, `customs.go`, existing callers | Test −49/−50, 59/60, repeated mail, zero cash and all flags hostile. | Can recover a route without waiting. | Block expansion on any stranded seed or conflicting entry advice. |
| WP-5 · WP-4 | Make taking sides explicit. Fronts, letter, proof and title. `diplomacy.go`, `commission.go`, `bounty.go`, `sloop_raid.go` | Truce on next tick. One serial spent, won prize paid once after ship disappears. | Can distinguish a bounty from permission. | No privateer AI until costs can be predicted. |
| WP-6 · WP-5 | Turn patrol into navy. Add one defensive alliance swap and protection. `patrol.go`, `battle_fort.go`, `internal/npc/engagement.go` | Change partner at season boundary. Same pirate now breaks off. | Can deliberately sail for help. | Stop if an ally attacks its protected victim. |
| WP-7 · WP-4, 03 hull availability | Launch hunters from evidence. Customs already work in port only. `hunter.go`, `hunter_word.go`, `voyage_save.go` | Playable. 20 infamy sends nobody, as the owner ruled. Tested 39/40 and 69/70, a stale lead and one pursuit. | Can deceive a hunter by changing destination. | No higher tier until a sloop can lose the first one. |
| WP-7b · WP-7 | Let league allies hear about the hunter after them. See [hunter news at the league](#hunter-news-at-the-league). Reads WP-7's sightings. New file for the scene, `chart_mark.go` | Test 59/60 standing. Two berths with different news. No sighting. Move the hunter after the report and check the mark stays put. Reload changes nothing. | Can use an old sighting to choose a safer route. | Stop if players take the mark for her current position. |
| WP-8 · WP-6 | One blockade, smuggler and privateer on existing routes. `diplomacy.go`, `internal/npc/trade.go`, `chart_mark.go` | Lure guard away, deliver relief, end war. Verify actual stock and calling changes. | A gap creates a trade opportunity. | Cut blockade before adding special prices or fleets. |
| WP-9 · WP-5, 04 hero identity | Bell, Bobbin and a former officer. Promise, memory and recognition. `former.go`, `commission.go`, `mercy.go` | Replay worked crossing both ways. Transfer hero without cloning. | A familiar name changes a profitable decision. | Hold remaining cast until someone recalls the promise unaided. |
| WP-10 · WP-7 through WP-9, 05 ageing | Add the remaining governors, patrol captain, smuggler and hunter. Add retirement and succession. `former.go`, `career.go`, `people.go` | Skip a year across a death. Cancel promise once. Clerk still pays. | An old favour survives a change of job. | Keep only characters with distinct decisions. |
| WP-11 · WP-10, 01 contest, 05 renown | Seeker and Gannet rematch. `pursuit.go`, `battle.go`, `people.go`, `retirement.go` | Refuse twice across cooldown. Accept and strike. No prize, one result. | A voluntary rematch feels worth preparing for. | Cut rival upgrades if they require scripted wins. |

## 7. Risks and what would prove us wrong

* **Loaded ships never sail.** Replay the economy routes with and without predators. If light runs dominate or a sensible sloop misses the foundation income target, reduce pirate coverage before increasing prices.
* **News feels arbitrary.** Give five players the worked crossing without coaching. If fewer than four can explain the closure and name a remedy, show the reporting ship on approach. If that fails, simplify to one national decision after first delivery.
* **The cast is homework.** Ask which captain someone hopes to meet again and why. If the answer is only a flag or reward, spend the next slice on a second meeting.
* **Too much simulation.** Compare crowded and ordinary routes across seeds, including waits for berths. If the tick budget fails, reduce offscreen search frequency first. Cut calling changes, alternating partners and rival purchases before cutting real deliveries.

## 8. Open questions for the owner

1. Should a letter cover combat after refusal? Keep the narrow licence first. A lawful demand followed by a costly escalation is a real choice.
2. Can a principal die in an unseen fight? Keep unattended losses survivable. Let age and witnessed battles end stories.
3. Should the great rival always start in the same role? Keep the seeker and byname fixed. Vary the route and record.

## 9. Requested changes to the foundation

None. The national patent is a service privilege. Renown still determines how a career is remembered.
