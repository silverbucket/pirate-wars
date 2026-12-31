# CF-3 · The powder papers

**Playable on 31 December 2026.** In [A letter in peacetime](peacetime-letter.md), Pym remembers the powder you brought him. Keep his seal for the next war or return it and ask for work from another flag. Run `go run . -trial docs/plan/evidence/cf-3-paper.sav`, dock and visit the Port Office. The illustrated report covers both choices, a second voyage on the eve of war and the checks after reload.

**Next voyage.** Follow the captain from Needle Rock to the next employer. Check what happens if the destination changes hands or its government calls a truce before arrival. Can the captain tell who will honour the offer and where to go next? Use the settlement lane’s existing decisions and leave port ownership with that lane.

**Handoff for the pirate league.** [WP-7](../06-world-people.md) owns hunter ships and their pursuit orders. For captains with +60 league standing we need a read-only record of a reported hunter sighting, including the ship, position and date of observation, and which ports have heard about it. Use the last report available at the berth. A naval patrol or a hunter’s live position would give the captain false intelligence. This service waits for that source.

Ask [the Dutch watch at Rum Harbour](dutch-watch.md) to cover your departure, then sail beside the patrol. Try [the sailmakers of Port Indigo](french-relief.md) to hear the French account of a search. See [why Pym wants the powder](#why-pym-wants-the-powder) for the revised visit and before-and-after screenshots. Try [the sailing orders at Needle Rock](#the-sailing-orders-at-needle-rock) to hunt a French ship as England’s ally. Start with [the May visit](#after-the-governors-sign) to see what the truce changed. Play [Cordelia’s statement](#cordelias-statement) to decide whose account of a blockade crossing goes to the governors. Try the [Cape Finch pursuit](#the-cape-finch-pursuit) to see a Spanish patrol come to your aid. In [Three days to peace](#three-days-to-peace) you can earn that protection yourself. See [the dialogue changes](#what-the-collector-means) and [the patrol range experiment](#how-far-the-watch-can-help).

**Stop rule written before the trial.** At an English quay on the eve of talks, try returning proof of a French powder seizure, offering a compromise with both flags’ trust, and sailing past. Stop if the captain cannot see the dispute and the next decision, if all three produce the same protection, if talks always mean peace, or if reloading changes an order or pays proof twice. Check both fronts across forty years before proposing another operation.

**Playable, 29 December 2026.** This is the first [long-war trial](../06-world-people.md). The calendar and the choices run in ordinary careers. The staged [Needle Rock save](cf-3-powder.sav) isolates the last tick before talks. The owner tried the original visit and found the war page too terse to act on. They also found town actions split across unrelated menus. After seeing the new waterfront they asked to reserve shortcuts for navigation and routine actions.

## Try it in three minutes

From the repository root run `go run . -trial docs/plan/evidence/cf-3-powder.sav`. This opens a temporary career. Restart the command for each choice. Stay paused and press **Enter** to dock at Needle Rock. Your crew tells you why Ada Reed’s cargo matters. Peace talks begin tomorrow.

![Hailey points out the Port Office and explains why Pym wants Reed stopped](cf-3-pym-standard-town.webp)

Click **Port Office** or press **F**. Sir Horatio Pym suspects the French relief ships carry gunpowder. He wants a reason to search them. Reed is alongside with six crates of powder. You can help Pym, promise both sides safe passage or leave without signing. Click your reply or select it with **Tab** and confirm with **Enter**. Open the **Port ledger** with **L** for the numbers. **Esc** returns from the ledger to the conversation.

![Pym explains his suspicions and waits for your reply](cf-3-pym-standard-offer.webp)

* **Intercept Reed.** Choose **I’ll sign the letter of marque** and then **I’ll take the 10 gold bounty on Ada Reed’s cargo**. Choose **I’ll cast off and hail Ada Reed**. Choose **Demand cargo** and then **Take cargo**. Click each order or select it with the arrow keys and press **Enter**. Press **Esc**, **Enter**, **F**. Docking files the proof. I saw three crates aboard, 60g, English +34 and French +10. For the suspension test choose the same signing reply again.
* **Mediate.** Choose **I’ll offer safe passage to help end the fighting**. You need +20 on both sides and no outstanding letter or unearned bounty on this front. Both governments agree to protect you if you spare their traders until talks. Try breaking the pledge by demanding cargo. The governors refuse a second pledge in this war.
* **Wait.** Sign the letter and leave Reed alone. The 10g bounty is optional. It grants no immunity by itself.

![The captain can leave the office and hail Reed directly.](cf-3-pym-standard-signed.webp)

From the Port Office, press **Esc** twice and **Space**. As soon as March begins, dock again with **Enter**, **F**. Open the log at sea with **G** for both governments’ decisions.

## Finding your way around town

Point at a sign to hear about a place, then click to visit. The arrow keys or **Tab** select a stop and **Enter** performs the described action. **Post House** (**L** in town) shows the offer, estimate and costs. **O** compares other routes when available. **J** signs for the displayed letter. **F** opens the Port Office. Returning to the quay after a decision gives you your next orders. **Esc** sets sail from the full waterfront.

Crew, log, ships when owned, options and quit share the upper right. Shops retain their own Back action and the existing keyboard shortcuts. The guided first visit still reveals places gradually. **E** opens the full town and **N** sails the planned route on the short quay. No new save fields or changes to prices, standing or deadlines were needed for the redesign. The staged save has an updated opening log entry.

## What appeared in the game window

I used the repository’s desktop playthrough driver with a temporary Go overlay to open the trial. It sent keyboard commands and a mouse click to the running game. The screenshots are from the 1280 × 800 window. I also played at 1702 × 800 to check the wider aspect ratio. These are scripted observations.

* At Needle Rock I clicked the Post House, compared Sable Cove with Santa Luz and accepted the second letter. The chart confirmation named Santa Luz. Visiting the Post House alone incurred no obligation. In a separate guided start, I saw Hailey, the Constance and the Post House. **E** revealed the other destinations. I checked the market, tavern and shipyard without the former row of extra navigation buttons.
* I pressed **P**, **C** and **B** in the Port Office and again in the ledger. Pym waited for a reply. I signed the letter with **Tab**, **Tab**, **Enter** and clicked the bounty. Hailey told me the ship was already alongside, to stay paused and how to demand and take cargo. On return the bounty receipt appeared above the harbour and the crew explained when the evidence would reach the delegates.
* In the guided start, **1** and **2** left Hailey’s request open. Choosing **Buy the rum** with **Tab** and **Enter** left 48g. In staged scenes I accepted supper with Hailey and used **Shift+Tab** and **Enter** to give Tobias the ground for his boat. He told me he had already cut the keel. The reply buttons showed words and consequences without individual key labels.
* Returning proof won inspection rights. Time paused at sea with a warning that my new letter was suspended. At the quay, letter #2 was still mine. I saw English patrol protection within nine tiles and Reed’s report dated 1 March. The second signature had cost another 10 French standing.
* Clicking the Port Office and choosing safe passage kept English +24 and French +20. Both navies offered protection. The pay packet took 7g on both paths. Mediation left 43g against the privateer’s 53g.
* With no proof or pledge the March talks failed. The next date was September 1691. Letter #1 still covered a demand and the English still guarded Dutch shipping. In both peace runs the new English partner was Spain.

![A second commission suspended by the signed truce](cf-3-suspended.webp)
![Both navies offer protection after mediation](cf-3-treaty.webp)
![Talks failed and the letter is still active](cf-3-wait.webp)

## Coral Gate integration, 30 December 2026

I replayed both outcomes of the [Coral Gate trial](cf-1-coral-gate.md) on the new waterfront. The **Collector** sign opened the English offer by mouse. **W** opened the French offer after I saved the fort. Pressing numbers left the conversation open. After naming the captain, the crew told me to dock elsewhere for 12g. On a second visit from the same save, I bought four cloth and gave one to the pilots. The crew told me to take the remaining three to the tavern at Heron Bay. The market keeps these instructions after the collector leaves.

![The crew explains where to sell the remaining cloth](cf-3-pilots.webp)

## Rules tried and checks

The revised town and campaign passed targeted tests, `make` and `make test` on macOS. The full run reported 884 passing top-level tests and eight skips, including the separate browser restart test. I did not run the optional browser or balance suites. The waterfront checks exercise eight different paintings at seven window sizes, click every service, verify the guided visit, check the siege priority and play the conversation by keyboard and pointer. Repeat them with `GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 go test ./internal/game -count=1 -run 'Test(Town|Audience|Campaign|Pilot|Blockade|DockNavigation|FirstVoyage|SiegeTrial|OptionsReturnToCaller|ShipmateWaits|TheyAnswer|Beach|AfterWatch|Homecoming|SharedSupper)'`.

* [D24](../06-world-people.md) fixes the minimum durations. This trial opens with England and France at war and Spain and the Dutch at peace. Talks start after 12 months and repeat every six. Without a case, the opening war lasts 36 months. Later disputes settle after 18, 24, 30 or 36 months without intervention. A seeded draw independent of wind and traffic gives 8, 11, 14 or 17 months of truce, including two months of public mobilisation at the end. Only a signed English–French peace changes defensive partners.
* English courts need licensed French powder proof. Spanish courts accept any licensed Dutch prize. A Dutch merchant rescue counts for passage. In the last six months before talks, visit the Port Office at the named French port and choose **Give the sailmakers three crates of cloth**. You must own the cloth legally. The relief ships consume them directly. The trial uses Windward when French, otherwise the first French port on this chart. Each successful case earns the corresponding navy’s local help for the truce. Hostile stations and attacks on protected ships still override cover.
* On seed 42 the forty-year calendar check observed all four unattended war lengths and all four truce lengths, comparing an uninterrupted career with reloads every eleven months. The intervention test reached peace after exactly twelve months. On seed 6, the fourteen-year traffic check observed Dutch patrols protecting French shipping at tick 13,805 and English shipping at tick 38,290. The old ten-year sample missed the second partner on this calendar.
* Tests cover surrender before peace and collection after it, late filings, returning old proof exactly once, breaking a pledge, suspended sloop orders, spending the original letter after renewal, neutral ports, migration across all twelve months of the old cycle and damaged dates. To repeat, run `timeout 180 go test ./internal/game -count=1 -run 'Test(Campaign|FortyYears|Truce|Commission|Bounty|PrizeProof|SloopRaid|Naval|Navy|Siege|Plain|YearAshore)'`. Regenerate the trial with `CAMPAIGN_SAVE="$PWD/docs/plan/evidence/cf-3-powder.sav" timeout 90 go test ./internal/game -count=1 -run '^TestCampaignCrossing$'`.

## The prisoner list

**Playable, 30 December 2026.** Can a captain earn a hearing before either governor is willing to discuss peace? A collector now offers a voyage in the first six months of war. The crew of a captured ship survived. Their families think they drowned. Deliver the names, then decide whether to use that trust or to take a privateer’s commission.

Run `go run . -trial docs/plan/evidence/cf-3-envoy.sav` with the [Palmwater save](cf-3-envoy.sav). Dock with **Enter**, visit the Port Office and offer to take the list. Pym shows you the receiving collector, the direction and the date. Choose **Set sail for Bell Shoal**, then **Space** to start time. **R** speeds up the crossing. Dock when you arrive. Hand over the names at the Port Office.

![Pym shows who is waiting at Bell Shoal](cf-3-envoy-orders.webp)

I played the trial in the desktop window with the playthrough driver. I clicked the offer and used **Tab** and **Enter** to take the marked route. The driver advanced sailing ticks on that course. I left on 1 March 1690 and reached Bell Shoal on 12 April with three rations left. The crew directed me to Anatole de Brissac. He told me about a girl waiting for her father. After the handover I had French +20 and English +30. I could offer safe passage or sign a French commission. I offered safe passage. The collector and crew both explained which patrols to seek out.

![The family hears the news and the collector offers a choice](cf-3-envoy-thanks.webp)

Restart the trial and take the list again. Leave the office and the quay with **Esc** twice. Hail Ada Reed with **H**. The warning appears before you choose **Demand cargo**. When I returned, Pym refused to put my name forward. His offer of a privateer’s commission remained.

![Pym explains why the captain has lost his trust](cf-3-envoy-broken.webp)

* The trial uses a trained navigator, a single trader and no pirates. In a separate test, the English station let Crane close in after delivery alone. After the captain pledged safe passage, the same station chased him off and escorted the captain before the truce.
* The working terms are +10 local standing to get the offer and up to 10 standing with each side for delivery. Only the first delivery counts per war. Mediation still requires +20 with both nations and the local office. A pledge after delivery brings protection forward. It leaves the first possible peace date at twelve months. Hostile stations and recent attacks on their charges still take precedence.
* The optional fields `front.Roll` and `front.Envoy` save the destination while carrying the list and the right to an early hearing after delivery. Both clear at the first talks. The story is authored. The voyage uses a reachable port, the normal crew, chart, supplies and sailing clock. The sailors are not individually simulated.
* On macOS, `make` and `make test` passed with 904 passing top-level tests and eight skips. Run `GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 go test ./internal/game -count=1 -run 'Test(Envoy|Audience|Town|Campaign|FortyYears|Truce|Commission|Bounty|Pilot|Naval|Navy)'`. The tests cover the crossing, a real patrol, broken promises, late and returned lists, retained mail, manual navigation, both wars, invalid saves and reloads. Add `ENVOY_SAVE="$PWD/docs/plan/evidence/cf-3-envoy.sav"` before that command to regenerate the trial.
* For an unprompted playtest, ask what happened to the prisoners, who can help in a pirate chase now and when the war can end. The next operation that counts actual blockade crossings still needs the ordinary-career patrol and shipment records described below.

## Powder among the cloth

[See the council votes and compare the screenshots.](powder-council.md)

**Playable, 30 December 2026.** Ada Reed has six crates of cloth and two of ammunition. Pym suspects the French are hiding gunpowder on relief ships. The governors meet tomorrow. Reed will surrender up to four crates. Will you include the powder and give Pym grounds to search French ships?

Run `go run . -trial docs/plan/evidence/cf-3-mixed.sav` with the [mixed shipment](cf-3-mixed.sav). Stay paused. Dock with **Enter**, click the Port Office and sign the English letter. Leave with **Esc** twice. Hail Reed with **H**. Choose **Demand cargo**, then **Take cargo** to pick the crates yourself. You can click either order or select it with the arrow keys and press **Enter**.

* Click the right arrow beside **Cloth**. Reed will keep seven crates. The crew warns that leaving the powder behind costs you Pym’s promise of naval protection. Confirm to take the cloth alone.
* Restart the trial. This time take one crate of **Ammunition**. That is all Pym needs. You can take three crates of cloth as well. The order changes to show the deadline. You can also use **Up** or **Down** to select cargo and **Right** or **Left** to change the amount. **Enter** confirms.
* Continue, dock again, then visit the Port Office. Any lawful prize raises English standing from +24 to +34, even if you return late. Only the powder convinces Pym. Leave town and press **Space** to let March begin. With powder, England wins inspections and its patrols will protect you during the truce. With cloth alone, the war continues for at least six more months.
* Try the crew’s offer on a fresh run. After Reed yields, **Share** gives the crew one crate of cloth and keeps three for you. This settles the entire claim. Reed keeps both crates of ammunition.

![The crew explains why sharing cloth will leave Pym without proof](cf-3-mixed-share.webp)

![The crew warns what leaving the powder behind costs the captain](cf-3-mixed-cloth.webp)

![The filing deadline appears when the captain switches to ammunition](cf-3-mixed-powder.webp)

![The crew reports that Reed still has the powder](cf-3-mixed-return.webp)

I played the desktop trial with the playthrough driver. On my first run Pym called it powder but the cargo row said ammunition. I changed the orders to use both names. I replayed with the keyboard, then used the mouse to put the cloth back, take ammunition and confirm. Pym explained the difference between standing and protection. One crate of ammunition was enough to change the warning to a deadline before I committed. On returning with powder I saw Pym promise protection. On the cloth run the crew told me why he still needed evidence. There is no extra confirmation or dialogue shortcut.

Before the fix, the same voyage gave England credit for cloth when powder was listed first and missed powder when cloth was listed first. The letter now records the war at surrender. The confirmed fleet order determines what counts. A sloop or crew share takes only the first lot. Taking a whole ship includes what stays aboard. Unstamped receipts in older saves still pay standing without creating evidence for a later war. No save format change.

Run `GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 go test ./internal/game -count=1 -run '^TestCampaignMixedToll$'`. Add `MIXED_POWDER_SAVE="$PWD/docs/plan/evidence/cf-3-mixed.sav"` before the command to regenerate the trial. The test reloads the selection, the receipt and the voyage before talks. It also checks a consort and a crew share. Separate temporary checks covered sloop raids, taking the hull and an unstamped receipt. On macOS, the targeted game tests, `make` and `make test` passed with 965 top-level passes and eight skips in the full suite. I did not test the browser build. The trial stages a single merchant. It does not simulate a blockade inspection.

## The warrant from Rose Cay

**Playable, 30 December 2026.** Spain’s ally service works in ordinary careers. Rose Cay has offered 10 gold for taking Elske Vos’s cargo. You catch her off Old Lantern, another Spanish port. Is a Spanish letter worth losing 10 standing with the Dutch if it saves you the voyage back?

Run `go run . -trial docs/plan/evidence/cf-3-court.sav` from the repository root. This [staged encounter](cf-3-court.sav) starts paused with the bounty already accepted, the merchant alongside, a trained navigator and +50 Spanish standing. Press **Enter** to dock. The harbourmaster pays one gold for news, bringing your purse to 51.

![Your captain spots Elske Vos and points out the Port Office](cf-3-court-after-quay.webp)

**Take the letter.** Open the Port Office and choose **I’ll take a letter to demand cargo from the Dutch**. Doña Inés can hear the case here. Filing proof earns the last ten points you need to call on her as an ally.

![Doña Inés explains what her seal will buy](cf-3-court-after-offer.webp)

Leave town with **Esc** twice. Stay paused. Hail Vos with **H**, choose **Demand cargo**, then **Take cargo**. Three crates of cloth come aboard. The message above the ships tells you where to file.

![The prize is aboard and any Spanish port can now pay](cf-3-court-after-claim.webp)

Close the encounter with **Esc** and dock with **Enter**. In the desktop playthrough I saw the same ship, date and cargo in both builds. Old Lantern filed proof in both. The new court also paid the bounty on that visit.

| Before, +60 and 51 gold | After, +60 and 61 gold |
| --- | --- |
| ![The old court filed proof and left the bounty unpaid](cf-3-court-before-paid.webp) | ![The new court paid the ally and named the captured cargo](cf-3-court-after-paid.webp) |

**Sail without a letter.** Restart the trial. Dock once for the news payment, leave with **Esc** and make the same demand without signing. You avoid the signing cost, though a reported demand risks infamy and lost standing. Take the cloth and dock again. You still have +50 with Spain and 51 gold. The bounty remains yours. Visit the Port Office and choose **Set sail for Rose Cay**. Press **Space** to start the crossing. A crew without a trained hand to plot the course can mark the port instead.

![The collector explains why the captain must sail and offers the crossing](cf-3-court-unlicensed-route.webp)

My navigator brought us alongside Rose Cay on 16 August, fifteen days after leaving Old Lantern. I pressed **Enter** to dock. Rose Cay paid 10 gold for the bounty and another gold for news, bringing the purse to 62.

| The watch calls landfall | The original office pays at +50 |
| --- | --- |
| ![The watch has stopped alongside Rose Cay](cf-3-court-landfall.webp) | ![The original office pays ten gold for Elske Vos](cf-3-court-home.webp) |

The original office pays an earned warrant at any standing that allows entry. Another Spanish office must know you as an ally at +60. A partner’s friendship or a temporary promise of naval protection cannot replace that standing. A truce preserves earned rewards. Both routes use the existing rescue debt deduction and save format.

Run `GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 go test ./internal/game -count=1 -run '^TestSpanishCourt'`. Set `COURT_SAVE="$PWD/docs/plan/evidence/cf-3-court.sav"` before the command to regenerate the trial. Tests cover a reload before payment and another after it, +59 and the return voyage, a chart mark through reload, debt after peace, local reports and both flags on the warrant.

After the live patrol, merchant and siege changes landed, 72 targeted tests passed on macOS. `make` and `make test` passed with 997 top-level passes and 12 skips. I replayed both routes with the desktop playthrough driver using the saved trial. All seven new screenshots matched the captures above byte for byte, including both payments and the 16 August landfall. I did not test the browser build.

## Three days to peace

**Playable in wide-sea careers, 30 December 2026.** The Dutch brig off Santa Luz wants the ammunition in your hold. The Spanish harbour needs three crates before 1 May. Getting them ashore can win safe passage for relief ships. If the brig seizes your cargo, its admiral still needs your signature to defend the search.

Run `go run . -trial docs/plan/evidence/cf-4-talks.sav`. Restart the [trial](cf-4-talks.sav) for each crossing. This is the [WP-8 patrol](wp-8-patrol.md) staged a year later on 28 April 1691, three days before the first talks in a year-long war. You start paused with 50 gold and six crates. Press **Space** and watch the brig turn. Resume once more without steering to reach the search.

![The brig turns and the crew calls out the deadline at Santa Luz](cf-4-warning.webp)

### Run the blockade

Tap **A** once at the search. Check that the ring turns green and press **Space**. I slipped past the brig at full sail and lost one hull point on the shoals. Press **Enter** to dock. The crew points you to the market. Open **Market**, select **Ammunition** and sell one crate at a time with **V**. On the third sale my purse reached 80 gold and Spanish standing rose to +12. The town also wants supplies for a warehouse. Its order has a separate tally.

| The crew names the buyer and deadline | The merchant confirms the truce on the third sale |
| --- | --- |
| ![The market sign is selected at Santa Luz](cf-4-quay.webp) | ![The third sale wins Spanish support](cf-4-sale.webp) |

Return to town with **Esc**. Visit the **Port Office** to hear how the governors will use the delivery. From the office, press **Esc** twice to leave town. Furl with **3** and press **Space** if paused. Stay alongside until 1 May. Dock again and visit the office to check your protection.

### Give up the ammunition

At the search, press **3** and **Space**. The Dutch take all six crates. The guns are empty. You have a receipt and can still refuse to endorse the search. Set half sail with **2**, resume with **Space**, then dock with **Enter** as soon as Santa Luz comes alongside. Open the **Port Office**.

| The brig takes the cargo | Doña Inés offers to send your testimony |
| --- | --- |
| ![The Dutch turn for home and leave a receipt](cf-4-receipt.webp) | ![The captain can sign or leave without committing](cf-4-offer.webp) |

Choose **I’ll sign. The Dutch had a right to search us.** Signing lets the Dutch cite your search, even though you filed at a Spanish office. It earns no payment or standing. Leave the office and town, furl and let time run to 1 May. Revisit the same collector.

| After the delivery | After signing the receipt |
| --- | --- |
| ![The collector explains the Spanish watch’s 14-tile range](cf-4-spanish.webp) | ![The Dutch win search rights and the Spanish decline to protect the captain](cf-4-dutch.webp) |

### Miss the deadline

* **Keep the receipt unsigned.** Leave the conversation with **Esc**. Furl outside town and wait for 1 May. The receipt expires at the talks. In this trial the two sides keep fighting and agree to meet again in November.
* **Sell the last crate too late.** Run the blockade and sell just two crates. Leave town, furl and wait for 1 May. Dock and sell a third crate. The merchant paid another 10 gold, bringing the purse to 74 after wages. Spanish standing stayed at zero. Leave the market and open the captain’s log with **G** to see why.

| Two crates at the deadline | A sale after talks |
| --- | --- |
| ![The two governors postpone talks until November](cf-4-missed.webp) | ![Santa Luz pays for the cargo after the deadline](cf-4-late.webp) |

| The Dutch lack a witness | The log explains the short delivery |
| --- | --- |
| ![After declining to sign, the captain still has empty guns and the war continues](cf-4-expiry.webp) | ![The log records two crates before talks, wages and the late sale](cf-4-log.webp) |

### What the collector means

**Dialogue pass, 30 December 2026.** The captain has already lost the ammunition. The choice at the desk is whether to give the admiral a witness. Doña Inés explains what he wants to tell the governors. The gold text says when they meet and whether you can come back. Each reply explains its own consequences. A captain with no letter to return now sees what the two governors think of them and why neither will accept their offer of mediation.

| Earlier visit | Same captain and cargo after the rewrite |
| --- | --- |
| ![The old advice says to sign for Dutch protection](cf-4-before-offer.webp) | ![The collector explains why the admiral needs a signature and what the captain can still refuse](cf-4-offer.webp) |
| ![The crew announces that Santa Luz has been relieved but the merchant asks for two more ammunition](cf-4-before-sale.webp) | ![The crew confirms all three crates reached the harbour and the merchant explains the separate warehouse order](cf-4-sale.webp) |

Signing gives the Dutch permission to cite the captain’s testimony. It does not bring back the six crates. After the talks, the Spanish collector can tell the captain to head for a Dutch port even while refusing local help at Santa Luz.

| The collector sends the receipt | The governors agree to a truce |
| --- | --- |
| ![The captain’s signature will support the admiral’s argument for more searches](cf-4-signed.webp) | ![The Spanish watch declines to send help, and the collector explains where the Dutch will respond](cf-4-dutch.webp) |

I also replayed the [Needle Rock trial](cf-3-powder.sav) and the [prisoner list trial](cf-3-envoy.sav). Dock and visit the Port Office in each. At Needle Rock, listen for why Pym needs ammunition, then take his letter and check how to prove what you found. At Palmwater, offer to carry the list and check where to take it and what would break your promise.

| Pym needs proof before the governors meet | The collector names the families’ port |
| --- | --- |
| ![Pym names Ada Reed and explains why the French cargo matters](cf-4-powder.webp) | ![The Port Office names Bell Shoal and explains what would cancel the mission](cf-4-envoy.webp) |
| ![After signing, the captain learns how to hail Ada and bring back ammunition](cf-4-letter.webp) | ![After accepting the list the captain can see the receiving collector and the bearing to Bell Shoal](cf-4-names.webp) |

### The Cape Finch pursuit

**Playable, 30 December 2026.** The owner preferred the 14-tile patrol in the comparison. A navy whose protection you earn at peace now sends help farther out to sea for the duration of the truce. Ordinary allies, merchants and blockade patrols keep their nine-tile limits. An envoy’s early protection uses the ordinary range until the governors sign.

Run `go run . -trial docs/plan/evidence/cf-4-cape-finch.sav`. This [staged pursuit](cf-4-cape-finch.sav) starts after the delivery to Santa Luz. Your hold has three crates of ammunition and nine barrels of rum. Silas Crane is closing from the northwest. Press **Space** and hold your course. Watch the blue anchor appear by the bearing to Cape Finch, then turn green as the Spanish navy drives Crane away. The captain keeps all twelve units of cargo.

| A patrol sets out from Cape Finch | The Spanish navy takes up the escort |
| --- | --- |
| ![The patrol’s blue anchor sits above the bearing to Cape Finch](cf-4-launch.webp) | ![Crane turns away and a green anchor marks the escort](cf-4-rescue.webp) |

The [pursuit tests](../../../internal/game/navy_test.go) cover the first launch, the interception after reloading, both ends of the pursuit crossing the watch boundary, ordinary allies and a patrol returning after peace ends. Run `timeout 120 go test ./internal/game -run '^TestNavyTreaty' -count=1`. The captain can save while the ship is still beyond nine tiles, even if the treaty has expired. There are no new save fields.

### How far the watch can help

The [naval watch](../../../internal/game/navy.go) can launch only when **both ships** are within range of its port. The watch counts diagonal steps as one tile, while the bearing shows straight-line distance. It needs a free berth and a clear view. One patrol serves at a time. It must come within four tiles of either ship to drive off the pirate. It turns back if the escorted ship leaves the station. The rewritten Port Office advice separates the range at which help can set out from the distance at which it can intervene.

I tried a wider watch in a temporary test of the launch decision. After the third sale and the truce, I cleared the active patrol, placed the captain on every sea tile nine tiles from Santa Luz and placed a pirate three tiles farther out on the same bearing, rounding toward the port. I kept pairs on open water with a clear line between them. The current watch could launch from Santa Luz on none of those 34 approaches. Letting it look out to 14 tiles, the distance at which a sail first comes into view, allowed 32 launches. With the captain six tiles out and the pirate nine tiles out, both settings allowed all 21 launches.

**Correction after playing the pursuit.** All 34 approaches in that nine-tile sample are in sheltered waters. The [pirate breaks off](../../../internal/game/pirate.go) there before the navy needs to act. The launch counts describe the isolated watch decision. They cannot tell us whether the captain would be rescued.

I replayed 15 pursuits outside sheltered waters after securing Spanish protection. I staged Silas Crane three, four or five tiles behind a laden sloop, nine tiles from port. The five starting positions were northwest, north and northeast of Cape Finch and southwest and south of Greenhook. I kept full sail and the initial heading in both builds. A temporary build changed the station limit from nine to 14 for the comparison, keeping the four-tile interception distance. Both builds drove Crane off in all 15 pursuits. The wider watch intervened earlier in 14 of them.

The owner compared the two ranges northwest of Cape Finch with Crane five tiles astern. The ordinary patrol launched on tick 21 and intervened on tick 25. The wider patrol launched on tick 1 and intervened on tick 9. Try both without steering first. Then try changing course. Does the earlier launch give you a patrol to steer toward, or does it end the danger before you need to make a decision?

The comparison builds changed the shared station limit. The permanent change applies to the protected captain during the truce. I replayed all 15 pursuits with that rule and checked the Cape Finch approach and both treaty outcomes in the desktop window. The earlier launch initially put the patrol label behind the port bearing, so the two labels now keep clear of one another. The owner preferred 14 tiles.

### Torn sails and headwinds

I ran a temporary simulation on the merged build of [#314](https://github.com/silverbucket/pirate-wars/pull/314). I reloaded each of the 15 starts for each combination of sail condition and wind. The comparison build changed only the earned treaty range. The sloop carried the same 12 units and held full sail on the initial heading. Damaging the sails to 60% and 20% reduced the sloop’s speed by 30% and 60%. A fresh wind held steady down the course, 45° off the bow or directly against us.

**Crane reached hailing distance in 31 of 135 pursuits with the wider watch, down from 49.** Each cell counts how often Crane got close enough to demand cargo in 15 starts. A hail still gives the captain a choice.

| Sail condition | Following wind, 9 tiles | Following wind, 14 tiles | Close-hauled, 9 tiles | Close-hauled, 14 tiles | Dead ahead, either range |
| --- | ---: | ---: | ---: | ---: | ---: |
| 100% | 3 | 3 | 0 | 0 | 0 |
| 60% | 11 | 9 | 5 | 0 | 0 |
| 20% | 15 | 14 | 15 | 5 | 0 |

All 59 earlier rescues still worked. Of the 45 extra escorts, 18 prevented a hail. In the other 27 Crane would have broken off on his own while sailing into the wind. The biggest change came on the close-hauled approach with badly torn sails. With a following wind, a slow sloop still risks being caught. Keep the 14-tile watch and the four-tile intervention distance. This tests the same sloop under damage, without steering, across two harbours. It does not measure survival in battle or across the whole chart.

### Verification and handoff

I played all four routes on macOS with the desktop playthrough driver using the keyboard and a click on the signing reply. The collector named different ports where the captain could seek help after signing the receipt and after selling the third crate. Leaving the receipt unsigned and missing the delivery deadline both kept the war going. After integrating the latest market changes, I replayed both settlements and the Cape Finch rescue. All 119 targeted tests, `make` and `make test` passed. The full suite reported 1,063 top-level passes and 13 skips. I did not play the browser build.

The [eight tests](../../../internal/game/blockade_talks_test.go) follow the real helm, port, sale and treaty ticks. Run `GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 go test ./internal/game -count=1 -run '^TestBlockadeTalks'`. Set `TALKS_SAVE="$PWD/docs/plan/evidence/cf-4-talks.sav"` before that command to rebuild the trial. The trial changes the calendar and patrol month. It does not simulate the intervening year.

* The [patrol](../../../internal/game/line.go) supplies the completed inspection and the relief award. Under a fort ultimatum, the stores must still qualify at the count. Buying the delivery back first loses the case. Merely approaching, losing cargo to grappling hooks or witnessing another ship’s loss supplies no signed evidence.
* [Diplomacy](../../../internal/game/blockade_talks.go) keeps an optional unsigned receipt and the latest accepted account per front, with the station, tick, cargo and quantity. Old saves start with neither. The same side can earn protection once per war. Proving both cases still earns joint protection. Ordinary letters, relief cloth and rescue missions remain available outside this trial.
* The [calendar](../../../internal/game/diplomacy.go) expires unsigned receipts at the review, keeps the accepted case through the truce and clears it when war resumes. No new price, ownership or port access rule was added. The treaty’s gameplay effect is patrol protection.

## Cordelia’s statement

**Playable, 30 December 2026.** Run `go run . -trial docs/plan/evidence/cf-4-witness.sav`. The [trial](cf-4-witness.sav) starts alongside Spanish Port Indigo on 27 April 1691. You gave up three crates of ammunition to a Dutch brig. While the sailors searched your hold, Cordelia slipped past with thirteen crates for the port. She wants the next merchant to have safe passage. The Dutch admiral wants you to defend his right to search ships.

**First visit.** Press **Enter** to dock and visit the highlighted **Port Office**. Before reading on, decide which account to send. Which navy would you sail toward if pirates chased you after the talks?

**Stop rule.** Stop if a sighting, an empty berth, a different shipment or confiscation earns testimony, if the captain cannot decline to send it, or if the clerk fails to explain who will help and when. A signed search receipt must still have its own consequence.

### Decide what goes to the governors

![The captain points out Cordelia’s account at the Port Office](cf-4-witness-after-town.webp)

| Before, only the search mattered | Now both captains can give evidence |
| --- | --- |
| ![The admiral seeks permission to search other ships](cf-4-witness-before-office.webp) | ![The collector reads Cordelia’s words and explains what both navies offer](cf-4-witness-after-office.webp) |

* **Send Cordelia’s statement.** The Spanish will ask for safe passage for supply ships. Their patrols can help you during the truce.
* **Sign the search receipt.** You swear that the Dutch had a right to search your ship. Their patrols can help you instead. You can send both accounts in either order to earn protection from both navies.
* **Leave without filing.** You can discuss other business and return before 1 May. If you leave both papers on the desk, neither navy owes you protection. In this trial, the war continues.

After sending the statement, leave the office and town, furl and resume. Another merchant, Zimoslav, unloads two more crates while the channel is open. Resume again. On 1 May dock and visit the collector.

| After sending the statement | After the truce |
| --- | --- |
| ![The collector tells the captain when Spanish protection begins](cf-4-witness-sent.webp) | ![The collector remembers Cordelia and names the ports where the watch can help](cf-4-witness-treaty.webp) |

On a second run I signed the search receipt first. The collector confirmed the Dutch promise while Cordelia’s statement was still on the desk. I sent it too. At the May hearing, the collector explained that I could now run for a port on either side.

| The Dutch agree to help | Both navies agree to help |
| --- | --- |
| ![The captain can still send Cordelia’s statement after signing the Dutch receipt](cf-4-witness-joint-first.webp) | ![The collector explains how to seek help from either navy](cf-4-witness-joint-outcome.webp) |

### Evidence and integration

The blockade work owns the [approach and unloading](wp-8-patrol.md#get-cordelia-into-port-indigo), including the brig, controls and delivery report. Diplomacy receives the completed port call, records the offer in the captain’s log and lets the captain decide at the Port Office. The log opens with **G**. The statement changes neither the helm message nor the timing of the pause.

![The captain’s log records Cordelia’s offer, the filing deadline and the earlier search receipt](cf-4-witness-log.webp)

**Delivery report.** Press **G** in the rebuilt trial. At 1280 × 800 the log now fits both the three crates surrendered and the thirteen delivered. The [crossing replay](blockade-council.md#the-search-and-the-statement) shows how the captain earned the two offers.

The [merchant tests](../../../internal/game/merchant_witness_test.go) follow the real cargo exchange, Port Office and calendar. Run `timeout 180 go test ./internal/game -run '^TestMerchantWitness' -count=1`. Set `WITNESS_SAVE="$PWD/docs/plan/evidence/cf-4-witness.sav"` and run only `^TestMerchantWitnessCrossing$` to rebuild the trial. It starts from the [existing blockade save](wp-8-runner.sav), stages the date, patrol month and diplomatic calendar, then plays through the seizure, unloading and return to the harbour before saving. No intervening year is simulated.

The [port call](../../../internal/game/line.go) must match the runner, destination and completed shipment. The [statement](../../../internal/game/merchant_witness.go) requires actual unloading of the restricted good and a nearby player who drew off the guard or gave up cargo to clear the way. Ordinary deliveries and active fort ultimatums keep their own rules. A pending prisoner list takes precedence. The latest qualifying statement per front stays available until the talks. The optional `Witness` account and `Master` name keep the signed account readable after the merchant sails away. Old saves have neither. No change to prices, standing, port control or save version.

I replayed the original delivery on the macOS desktop and verified that the helm still showed the blockade report. In the new trial I opened the log, docked, clicked the statement and returned to the collector after the truce. The automated checks also cover refusing, signing only, filing both ways and reloading before and after the talks. A temporary save check restored a statement for 125 crates. A merchant can fit extra cargo racks or carry an older load after a refit, so the record keeps the quantity that landed. `make`, 123 targeted tests and `make test` passed. After rebasing onto the freight changes in [#312](https://github.com/silverbucket/pirate-wars/pull/312), the full suite recorded 1,075 top-level passes and 15 skips. All ten desktop captures matched the earlier run. Human feedback on both crossings is still open. I did not play the browser build.

## Finding a friendly patrol

**First version.** The owner tried this visit and could not tell what they were being asked to decide. [The revised visit](#after-the-governors-sign) shows the outcome first.

**Stop rule.** After the talks at Port Indigo, can the captain tell whether this harbour will help, name a port that will and find it on the chart? Stop if the collector offers a closed port, sends you to the wrong navy, changes your mark without an order or promises an escort across open water. Check both accounts separately and together, then reload with a mark.

**Playable, 30 December 2026.** Run `go run . -trial docs/plan/evidence/cf-3-patrols.sav`. The [short trial](cf-3-patrols.sav) starts alongside Port Indigo on 1 May. The governors have accepted both your receipt and Cordelia’s statement. Press **Enter** to dock and **F** to visit Doña Inés. If a pirate followed you out of port, where would you turn?

![Doña Inés explains why the Spanish watch at Port Indigo can help and offers two harbours under different flags](cf-3-guide-both.webp)

**Try the order.** In the current build, ask **Where can I find help?** Mark Gull Point, then change your mind and mark Saint Orla. Each reply tells you which mark it will replace. Leave the office and town with **Esc** twice. Open the chart with **M** and find the gold ring. Your ship stays put. Both admirals still owe you protection.

| After choosing Gull Point | After changing the mark to Saint Orla |
| --- | --- |
| ![The captain’s chart now points to Gull Point. The second order warns that it will replace that mark.](cf-3-guide-keys.webp) | ![The chart shows Saint Orla north-east of Port Indigo, with its Dutch flag and a gold ring.](cf-3-guide-chart.webp) |

### What one signature changes

To play the decision yourself, restart [Cordelia’s trial](#cordelias-statement). Sign the Dutch receipt alone. Leave town and wait for the truce as above. At the May visit, Doña Inés has to tell you that her own watch will leave you to fend for yourself.

| Before | Now |
| --- | --- |
| ![The collector suggests a Dutch port but leaves the captain to find one.](cf-3-guide-before-dutch.webp) | ![The collector identifies Saint Orla under Dutch colours and warns that Port Indigo will refuse help.](cf-3-guide-dutch.webp) |

I clicked the reply and saw Saint Orla confirmed. On a separate voyage I sent only Cordelia’s statement. This time the Spanish watch could help right here. The collector offered Gull Point for the onward voyage.

| The Dutch receipt alone | Cordelia’s statement alone |
| --- | --- |
| ![The reply confirms Saint Orla and explains how to recognise the mark at sea.](cf-3-guide-marked.webp) | ![The local watch will answer. Gull Point is another Spanish harbour 30 tiles south-west.](cf-3-guide-spanish.webp) |

**What the flags mean.** The collector offers one other harbour for each navy whose protection you earned. The [Port Office](../../../internal/game/treaty_ports.go) chooses the shortest sailing passage from the distances measured on arrival. It skips hostile ports, quays your flagship cannot use and ports facing an active ultimatum. The distance shown is the direct bearing you’ll see on the chart. Islands can make the voyage longer.

A mark records a place. A truce can end or a navy can withdraw protection after witnessing an attack. The office checks the current watch on each visit. The [patrol rules](#how-far-the-watch-can-help) still require a free patrol and a clear view of both ships within 14 tiles of the port. Nothing reserves a ship or orders the crew to sail.

**Replay and handoff.** I played the Spanish, Dutch and joint outcomes on the macOS desktop at 1280 × 800. I used the mouse for Saint Orla and **Tab**, **Enter** for Gull Point. I then changed the mark and checked it on the chart. The first pass told a novice crew to plot a course before they had the skill. The confirmation now points to the gold ring. No new dialogue shortcuts, save fields, chart controls or changes to combat, blockade orders or prices.

Run `timeout 190 go test ./internal/game -run '^TestTreatyPort' -count=1` for the [focused checks](../../../internal/game/treaty_ports_test.go). They also cover English and French mediation, a closed port, a recent attack, a change in freight rankings and a reload with an existing mark. To reproduce the trial, set `PATROL_SAVE="$PWD/docs/plan/evidence/cf-3-patrols.sav"` for that command. It plays forward from the April trial through the second merchant’s arrival and the May talks.

`make`, 126 targeted checks and `make test` passed. The full suite recorded 1,078 top-level passes and 15 skips. The final desktop replay of the short trial matched all three captures of the joint offer, the first mark and the chart after switching. The browser build and an unaided player trial are still untested.

## After the governors sign

**Owner playtest, 30 December 2026.** The May visit failed its first test. The captain saw “Your decision” and two destinations and could not tell what the collector wanted. Both navies had already promised help. The only possible change was to a chart mark.

**Stop rule.** On arrival, can the captain tell what they earned and leave without choosing a port? Stop if the visit looks like another assignment, if leaving alters the existing mark or if asking about other harbours orders the ship to sail.

**Try it now.** Run `go run . -trial docs/plan/evidence/cf-3-patrols.sav`. Press **Enter** to dock at Port Indigo and **F** to see Doña Inés. She tells you that the governors lifted the blockade after reading Cordelia’s statement. Spanish and Dutch patrols can now help you near their ports. You can go straight **Back to town** and keep everything you earned.

| The owner’s first visit | The same visit after the change |
| --- | --- |
| ![The old visit asked for a decision and presented two harbours immediately.](cf-3-guide-both.webp) | ![Doña Inés confirms the blockade has ended. The harbour shows the reward and the main action returns to town.](cf-3-truce-welcome.webp) |

**Where can I find help?** Ask this only if you want directions. Doña Inés explains how close the pirate has to come before a patrol can help. You can mark Gull Point or Saint Orla. Changing the mark leaves both promises intact. To see the penalty for demanding cargo during the truce, open the **Port ledger**.

| Asking about the patrols | Changing the mark to Saint Orla |
| --- | --- |
| ![The collector explains the range of the watch and offers to mark a harbour.](cf-3-truce-ask.webp) | ![The collector confirms that the chart is ready and tells you to look for a gold ring at sea.](cf-3-truce-switch.webp) |

**Who is speaking?** The owner asked to see the official’s flag on the portrait. The same badge appears on the waterfront, in the Port Office and on the chart. The collector’s title spells out the nation. The flag follows the current government.

| Spanish collector, Dutch protection only | Dutch collector, both navies pledged |
| --- | --- |
| ![Doña Inés wears the yellow and black Spanish badge. The Dutch alone accepted the captain’s evidence.](cf-3-truce-dutch.webp) | ![Cornelis at Old Lantern displays the Dutch white cross on green.](cf-3-truce-holland.webp) |

**Desktop replay.** At 1280 × 800 I left without picking a harbour, returned, asked for directions, marked Gull Point with **Tab** and **Enter**, then clicked Saint Orla and checked the chart. I replayed both single-navy outcomes from [the April trial](cf-4-witness.sav). Opening and closing the ledger returned to the same chart confirmation. I also staged visits to English, French, Dutch and pirate ports to check the other portraits.

The [Port Office tests](../../../internal/game/treaty_ports_test.go) cover leaving with the original mark, asking for directions without moving, switching harbours, reloading and losing patrol support. Run `timeout 190 go test ./internal/game -run '^Test(TreatyPort|BlockadeTalksOfficeAdvice)' -count=1`. No new dialogue shortcuts or save fields. Active commissions, bounties and local peace terms keep their existing replies.

`make`, 126 targeted checks and `make test` passed on the version with portrait flags. The full suite recorded 1,078 top-level passes and 15 skips. The browser build and an unaided replay of the revised visit are still untested.

## Recognising the flags

**Owner playtest, 30 December 2026.** The framed stripes on Doña Inés’s portrait looked like a status bar. Stop if the flag still needs its label to be recognisable as a flag, covers the official’s face or loses its national emblem at town size.

Run `go run . -trial docs/plan/evidence/cf-3-patrols.sav` and press **Enter**. Look for the flag beside **Spanish port**. Press **F** to see it again on Doña Inés’s portrait. Ask **Where can I find help?** to compare the Spanish stripes and Dutch cross.

| Before | Now |
| --- | --- |
| ![A brass frame surrounds a rectangle of yellow and black stripes.](cf-3-truce-welcome.webp) | ![The striped flag flies from a brass pole in the lower corner of Doña Inés’s portrait.](cf-3-flag-welcome.webp) |

| At the waterfront | When asking for directions |
| --- | --- |
| ![The smaller flag beside Spanish port has the same forked tail.](cf-3-flag-town.webp) | ![The flags beside Gull Point and Saint Orla match the nations named in the directions.](cf-3-flag-ask.webp) |

I checked all five officials on the macOS desktop at 1280 × 800. The first fold tilted the [pirate skull](cf-3-flag-pirate.webp) too far. The final cloth curves more at the edges so the emblem stays legible. I marked Gull Point with the keyboard, switched to Saint Orla with the mouse and saw the gold ring at Saint Orla on the chart.

The [new flags](../../../internal/game/office_flag.go) reuse the chart colours and emblems. Each flag is drawn once and reused at three sizes. The small flags on the chart and in the ledger keep their existing shape. No controls, treaty rules or save fields changed.

I also checked the portrait and both harbour choices at 1440 × 850. `make`, 126 targeted checks and `make test` passed. The full suite recorded 1,078 top-level passes and 15 skips. The browser build remains untested.

## The sailing orders at Needle Rock

**Stop rule.** At +60 English standing, take a bounty at Needle Rock. Can you name the captain, the departure port and the harbour to watch? Can you tell whether you have permission to demand cargo? Revise the scene if a captain needs to guess, if it reveals the trader’s unseen position, or if the route changes on reload. At +59 the same job must still pay without giving away the sailing orders.

**Playable, 31 December 2026.** Sir Horatio Pym wants to catch Ada Reed before her crew can land a shipment at Needle Rock. He’ll pay 10 gold for taking cargo. An English letter of marque gives you permission to demand it once. Seizing ammunition under that letter also gives Pym evidence for the peace talks. You can take the bounty without signing, but a reported demand then costs you infamy.

### A ship already alongside

Run `go run . -trial docs/plan/evidence/cf-3-orders.sav` for the [short visit](cf-3-orders.sav). Stay paused. Press **Enter** to dock, visit the **Port Office** and take the bounty on Ada Reed. Before you sign, see if you can explain why you might still want the letter.

| Before, on master at `6b5ce42c` | After accepting the same bounty |
| --- | --- |
| ![Pym offers a reward and lists the rules. The captain has no way to act on Reed’s position.](cf-3-orders-before.webp) | ![Pym tells you Reed is alongside. A French flag and ship trace her voyage from Silver Sound to Needle Rock.](cf-3-orders-accepted.webp) |

**First playthrough.** The first version showed the passage but left only two prominent replies after signing. Both gave something up. The new first reply casts off and opens the ordinary hail. It spends neither the letter nor the captain’s chance to walk away.

| After signing | At sea |
| --- | --- |
| ![The captain can hail Reed, return the letter or abandon the bounty.](cf-3-orders-signed.webp) | ![The captain’s log records Reed’s departure on 21 January and the port she intended to reach.](cf-3-orders-log.webp) |

### Lying in wait

Run `go run . -trial docs/plan/evidence/cf-3-offshore.sav` for [the approach](cf-3-offshore.sav). On 25 February, dock at Needle Rock and visit Pym. Sign the letter, accept the bounty and choose to wait for Reed. Press **Space** once at sea. Leave the sails furled.

**Second playthrough.** At first the lookout only slowed time. Reed sailed past and unloaded. Now time pauses when an allied captain waiting at the posting first sees the ship. On the desktop the lookout called Reed three tiles to the north-west on 29 February. No one in the office knew her live bearing.

| Pym shares the intended voyage | The lookout spots the ship |
| --- | --- |
| ![The French merchant sailed from Silver Sound for Needle Rock. The captain can wait at the harbour.](cf-3-orders-offshore.webp) | ![Time pauses when Ada Reed appears north-west of the ship.](cf-3-orders-sighted.webp) |

Press **X** to examine the French ship, choose **Intercept** and press **Space** to resume. The navigator drew alongside on 30 February. Press **H** to hail Reed. The trial uses the career calendar, which gives every month 30 days.

| Identify the ship | Close the gap |
| --- | --- |
| ![The spyglass identifies Reed as a French merchant bound for Needle Rock.](cf-3-orders-examined.webp) | ![The navigator has brought you alongside. You can hail Reed or let her pass.](cf-3-orders-met.webp) |

Demand cargo, take the ammunition and dismiss the hail. Dock again and visit Pym. He paid 10 gold and filed the proof. English standing rose from +60 to +70. The governors will sign on 1 March.

| The choice belongs to the captain | Back in the office |
| --- | --- |
| ![Reed offers three crates. The English letter covers the demand.](cf-3-orders-catch.webp) | ![The bounty pays and Pym explains what England has won at the talks.](cf-3-orders-reward.webp) |

**What the trial establishes.** Both saves stage one trader and remove pirates. The service works in ordinary careers. An English office uses its local standing with you. The captain’s own report on departure supplies the date. On older passages with no such report the office names both ports and leaves the date unknown. The log retains the historical passage. The office retires the orders when you abandon the bounty, the ship unloads, peace cancels an unearned bounty or you take the cargo. An earned reward still pays after peace. The lookout needs a clear view within normal sighting range. The pause applies to any allied captain waiting with sails furled alongside the posting, even after reloading. No save fields, prices, routes or port ownership changed.

**Verification.** The [automated trials](../../../internal/game/bounty_orders_test.go) cover the +59 local and +60 national split, a paid ordinary bounty, an older save, reload, abandonment, peace, the offshore sighting and the named hail through payment. The desktop playthroughs used a local build based on `6b5ce42c` at 1280 × 800. I also checked the signed orders at 1440 × 850. The build, 135 targeted tests and `make test` passed. The full suite recorded 1,096 top-level passes and 15 skips. Browser play and owner feedback on this visit remain open.

**Next playable step.** Try the offshore save without the instructions. Can the player identify when they should wait, when to intercept and what the letter buys? The next independent service is a French relief briefing. Use the merchant lane’s dated stock reports and known incoming shipments for one destination. Leave price setting, deliveries and blockade control with their owners.

## Why Pym wants the powder

**Owner feedback and stop rule.** The captain saw the signed orders and asked what peace talks Pym meant and whether an earlier conversation was missing. Open the office halfway through the job. Revise the visit if the captain cannot say who is negotiating, why Pym wants this particular cargo or what to do next. A date for negotiations must never promise that the war will end.

**Playable, 31 December 2026.** The office replaces Pym’s opening speech as soon as you accept the job. The old follow-up assumed you knew what the governors were arguing about. Each visit now names England and France, says when their governors will discuss a truce and explains why Pym wants gunpowder. France wants the searches to stop. Pym wants evidence that the ships carry ammunition.

| Before this round | After this round |
| --- | --- |
| ![The earlier opening at Needle Rock.](cf-3-pym-before.webp) | ![Pym points out Reed’s ship and asks for a crate to show the governor.](cf-3-pym-offer.webp) |
| ![The previous orders assumed the captain understood the talks.](cf-3-orders-signed.webp) | ![Pym explains what he can prove with the powder. The captain can hail Reed immediately.](cf-3-pym-signed.webp) |

**Play the visit.** Run `go run . -trial docs/plan/evidence/cf-3-orders.sav`. Stay paused, press **Enter** to dock and **F** to visit Pym. Take the bounty first. Pym offers 10 gold for a share of Reed’s cargo. His letter lets you demand cargo from one French ship without gaining infamy. A refusal uses the letter. Hailing alone leaves it intact.

| On the quay | After taking the bounty |
| --- | --- |
| ![The crew points out the Port Office.](cf-3-pym-town.webp) | ![Pym explains why he wants powder. The captain can sign, hail or withdraw.](cf-3-pym-accepted.webp) |

Sign the letter, choose **I’ll cast off and hail Ada Reed**, then **Demand cargo** and **Take cargo**. Press **Esc**, **Enter** and **F** to return to Pym. Reed surrendered three crates. Docking paid 10 gold and raised English standing by 10. Pym said the governors would sign on 1 March and England would keep searching French ships. Without a settlement, the governors can leave the meeting still at war.

| At sea | Back in the office |
| --- | --- |
| ![Reed offers a share. The order names three crates of ammunition and explains the cost.](cf-3-pym-hail.webp) | ![The bounty is paid and Pym explains what changed.](cf-3-pym-paid.webp) |

**Check the other approaches.** In [the +24 trial](cf-3-powder.sav), sign first, then accept the bounty. I could hail Reed directly and collect the same payment. Only allies get advance sailing orders. In [the offshore trial](cf-3-offshore.sav), Reed is still at sea. Pym gives her destination and asks for powder if you find any.

| Alongside at +24 | Offshore at +60 |
| --- | --- |
| ![A friendly captain can hail Reed without seeing the route.](cf-3-pym-standard-signed.webp) | ![Pym shares Reed’s route and offers to let the captain wait outside the harbour.](cf-3-pym-offshore.webp) |

**Verification.** I checked the opening and signed orders at 1280 × 800 and 1440 × 850. After rebasing onto `292d4b7d`, I replayed both visits and the offshore interception on macOS. The lookout paused play with Reed three tiles to the north-west. All three trips ended with the 10 gold payment and Pym’s account of the truce. The build, 149 targeted tests and `make test` passed with 1,114 top-level passes and 16 skips in the full suite. Tests cover returning after reload, the ordinary hail, the ally route, a ship carrying cloth and the space available for dates. The separate `make test-web` run confirmed that a voyage survived a Chrome reload and restart. The office playthroughs used the desktop game. An unaided player trial remains open. No save fields or treaty rules changed.

**Next playable check.** Reopen Pym’s office with both papers in hand. Can a captain explain what earns the gold, what uses the letter and why Pym needs the powder before the governors meet? Then try the French side at Port Indigo and check whether the request for cloth makes sense without hearing Pym’s version first.

## Integration and next voyage

* The waterfront and Port Office use the existing dock actions. The paintings have hand-placed signs and the crew commentary follows the current offer or order. The player selects a destination directly. There is no walking simulation. Merchant, hiring, provisions and shipyard transactions still use their existing panels. The next town playtest should start at Needle Rock with no key sequence provided. Ask the captain to explain what Pym wants, act on the offer of their choice, then find food, compare two deliveries and put to sea. Watch where they look for the next order after each visit.

* Query `gs.WarState(flag)` after the calendar step. It returns a copy with `Rival`, `Partner`, `AtWar`, `Since`, `Talks` and `Declaration`. Dates are career months. An empty rival means neutral. Use `AtWar` for operations. `Talks` is a review date and `Declaration` appears only in mobilisation. Neither authorises seizures. Commissions still use `licensed` and the stored enemy and serial.
* Save additions are `voyageSave.Diplomacy` and the one-based campaign stamp on `prizeReceipt`. Old careers keep their current war or truce and partner at load, with a fresh term starting that month. Old receipts still pay and carry no evidence into new talks. No chart or format bump.
* The working terms above are trial choices. Inspections and hearings are settlement text with a real patrol consequence. There is no new enforcement ship, inspection, stock or price rule, or transfer of government. The staged encounter isolates one trader and removes pirates. The naval tests exercise actual pirate encounters separately.
* **Next playtest.** Try the [Santa Luz crossing](#three-days-to-peace) without reading the route first. Ask which patrol the captain would sail toward after each settlement. Then try Port Indigo. Can you tell which account the governors will hear, what each navy offers and whether you can walk away? In the [May visit](#after-the-governors-sign), ask what the collector still needs and which navy she serves. Then ask how to find a friendly harbour. Watch for confusion between marking a harbour and summoning a patrol. The next change should address the first decision a captain finds unclear.
