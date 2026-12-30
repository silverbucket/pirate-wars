# Pirate Wars · At the helm

Menu review · 30 December 2026

**Both reviewers cleared 9/10 in round 6.** Opus scored the build 9.1/10 and Astra 9.3/10. The five revisions after the initial review are illustrated with 138 in-game captures. [Twelve more screenshots](#mixed-cargo-after-the-council-review) show how the final menus work with the new cargo and brig rules.

| Delegate | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 | Round 6 |
| --- | --- | --- | --- | --- | --- | --- |
| Claude Opus 5.6 | 5.5/10 | 7.5/10 | 8.5/10 | 8.8/10 | 8.9/10 | 9.1/10 |
| GPT-6.3 Astra | 5.5/10 | 8.5/10 | 8.8/10 | 9.2/10 | 9.2/10 | 9.3/10 |

The original captures started on master at `95612b8`. The two reviewers scored the same gameplay build, `0a55cea`. For the quickest comparison, start with [town flags and waterfronts](#know-whose-port-youre-entering), [the mutiny and companions](#the-hearing-and-the-people-aboard) or [a hail at sea](#a-hail-is-a-conversation).

## What to look for

- Can I see where I am, who needs me and which ship I command?
- Can I go straight to a place, give a routine order and see what changed?
- Do the words tell me what I stand to gain or lose before I choose?
- Can I talk to someone without learning a keyboard layout?

## Round 1 · The starting game

The build and test suite passed. These are game captures at 1280 × 800 from the repository’s capture runner, including staged situations. Open any frame at full size to read the orders.

| Starting a voyage | Coming ashore |
| --- | --- |
| ![New captain](round-1/32-creator.jpg) | ![Harbour](round-1/03-dock-menu.jpg) |
| ![At the helm](round-1/01-harbour-start.jpg) | ![Market](round-1/04-merchant.jpg) |
| ![Tavern](round-1/05-tavern.jpg) | ![Shipwright](round-1/06-shipwright.jpg) |
| ![Hiring pier](round-1/26-recruit.jpg) | ![Interview](round-1/choices-interview.jpg) |
| ![Crew](round-1/crew-start.jpg) | ![Officer](round-1/crew-person.jpg) |
| ![Pay and orders](round-1/27-stores.jpg) | ![Muster](round-1/crew-muster.jpg) |
| ![Captain’s quarters](round-1/25-voyage-quarters.jpg) | ![Watch orders](round-1/choices-watch.jpg) |
| ![Mutiny](round-1/choices-mutiny.jpg) | ![Choosing another captain](round-1/quay-1-sale.jpg) |

| Reviewer | Round 1 |
| --- | --- |
| Claude Opus 5.6 | 5.5/10 |
| GPT-6.3 Astra | 5.5/10 |

**Opus** wanted to hear Ironia before spending 12g. The interview repeated the pier and gave no route to a post. The shipyard lacked a ship and the crew confrontation looked like another shop. Opus recommended using the painted sloop sale as a model, removing stray key presses and showing choices together.

**Astra** would spend 17g to let Ironia plot routes right away. That choice was hidden behind Meet. Astra also found that the harbour’s largest portrait always went to the first officer, and that switching the watch from Default to Ignore took four presses. Both reviewers wanted the destination keys and fast trading kept.

**Scripted run in the game window, seed 42.** On arrival at Santa Luz I opened Hiring Pier, chose Meet and hired with a lesson. Gold fell from 50 to 33. The pier offered no post. I opened Crew to find Ironia. In the tavern, pressing I while the barkeep spoke accepted a different guest’s spyglass. I could trigger a smuggling deal the same way. These are scripted observations, not an outside playtest.

| After paying for a lesson | Hailing a merchant |
| --- | --- |
| ![No way to assign a post here](round-1/signed.jpg) | ![Ship alongside](round-1/hail.jpg) |

## Round 2 · The first revision

Keep town travel and repeat orders fast. Put the captain and the subject of each decision in view. Put the choice, cost and outcome in the same place.

### Additional starting screens

The captain’s portrait sits under the warning, beside somebody else’s grievance. The separation between speaker and speech makes it easy to reverse the two roles. Follow the portraits and words through both the warning and the hearing. Look for the same problem when meeting officials or speaking to a companion.

| Before | Before |
| --- | --- |
| ![An officer warns you](round-1/crew-warning-pay.jpg) | ![Warning of a mutiny](round-1/crew-warning-mutiny.jpg) |
| ![Several problems together](round-1/crew-warning-worst.jpg) | ![Choosing a post](round-1/posts.jpg) |
| ![Port official](round-1/office.jpg) | ![Port ledger](round-1/ledger.jpg) |

### The first revised build

**The warning and the decision.** A watch officer or an unnamed sailor faces you across the deck. Their name, role and quotation share one panel. Your face is beside your orders. At a hearing, the demand, the officer who can vouch for you and the consequences of refusing each have their own place.

| Before | Round 2 |
| --- | --- |
| ![Pay warning](round-1/crew-warning-pay.jpg) | ![Barbara reports to you](round-2/crew-warning-pay.jpg) |
| ![Impending mutiny](round-1/crew-warning-mutiny.jpg) | ![A sailor delivers the warning](round-2/crew-warning-mutiny.jpg) |
| ![Food and wages](round-1/crew-warning-worst.jpg) | ![You can mark a port to get help](round-2/crew-warning-worst.jpg) |
| ![Hearing](round-1/choices-mutiny.jpg) | ![The demand and your three responses](round-2/choices-mutiny.jpg) |

**Hiring and keeping a crew.** The pier now includes the interview. Choose a price and then a post. When you select an occupied post the proposal says where the other officer goes. On a companion’s page you can buy their requested item and give it to them without going to the market.

| The first visit | What happens next |
| --- | --- |
| ![Two prices on the pier](round-2/pier.jpg) | ![Ironia asks for her orders](round-2/signed.jpg) |
| ![Compare duties before assigning](round-2/posts.jpg) | ![Ironia is now quartermaster](round-2/company.jpg) |
| ![One barrel for 7g](round-2/friend.jpg) | ![Trust and experience after the toast](round-2/favor.jpg) |
| ![Supper with a companion](round-2/choices-supper.jpg) | ![The deckhands](round-2/crew-muster.jpg) |

**At the Port Office.** The official sits beside their own words. Your portrait marks your decision. The ledger leads with your standing, then shows the terms of this war. In a free harbour it explains where to seek a commission.

| Before | Round 2 |
| --- | --- |
| ![Neutral harbour](round-1/office.jpg) | ![Meeting Crispin Gull](round-2/office.jpg) |
| ![Neutral ledger](round-1/ledger.jpg) | ![Free port and four national flags](round-2/ledger.jpg) |
| ![War briefing](round-1/war.jpg) | ![Why a commission is unavailable](round-2/war.jpg) |
| ![War ledger](round-1/treaties.jpg) | ![Standing and terms](round-2/treaties.jpg) |

The base advanced to `5668733` during this round. The new peace mission is included below, using the project’s staged envoy voyage. Open the ledger, return to the conversation and choose to carry the names. The collector at the destination and the sailing order appear together.

[See the ledger during negotiations](round-2/envoy-ledger.jpg)

| Weigh the offers | Accept the list |
| --- | --- |
| ![Three offers](round-2/envoy.jpg) | ![Set sail for Bell Shoal](round-2/roll.jpg) |

**The rest of the voyage.** Town signs and repeated market trades retain their keys. Choose the guest before accepting their offer. A watch order now takes one click in its row. The same layout shows every available response.

| Before | Round 2 |
| --- | --- |
| ![Title](round-1/12-splash.jpg) | ![Title with a clear starting action](round-2/12-splash.jpg) |
| ![Options](round-1/12c-options.jpg) | ![Settings without letter keys](round-2/12c-options.jpg) |
| ![Create a captain](round-1/32-creator.jpg) | ![Your portrait changes as you choose](round-2/32-creator.jpg) |
| ![Quay](round-1/03-dock-menu.jpg) | ![Your captain on the quay](round-2/arrival.jpg) |
| ![Market](round-1/04-merchant.jpg) | ![Cargo and capacity](round-2/market.jpg) |
| ![Tavern](round-1/05-tavern.jpg) | ![Choose a guest](round-2/05-tavern.jpg) |
| ![Yard](round-1/06-shipwright.jpg) | ![Ship and fitting costs](round-2/yard.jpg) |
| ![Stores](round-1/27-stores.jpg) | ![Food targets and budget](round-2/pay.jpg) |
| ![Watch](round-1/choices-watch.jpg) | ![Choose any response directly](round-2/watch.jpg) |
| ![Hail](round-1/hail.jpg) | ![An order alongside](round-2/hail.jpg) |
| ![Voyage](round-1/25-voyage-quarters.jpg) | ![Captain’s quarters](round-2/25-voyage-quarters.jpg) |

### Coverage and play notes

The inventory follows the game’s view registry. The check included code paths, captures and selected scripted play. It did not walk every possible saved career.

| Area | Decision |
| --- | --- |
| Title, options, creator, careers, career record, help and quit | Give the title keyboard focus and the creator a live portrait. Keep the saved captain list, key reference and quit safeguard. |
| Helm, chart, examine, diversion, log and voyage | Keep direct navigation, chart targets and log paging. Change watch orders. |
| Waterfront, Post House, market, buyers, tavern, teachers, pirate leads, pier, yard, home, stores, fleet and prizes | Keep the town signs and painted ship sale. Shorten hiring, supply and guest interactions. Show ship, cargo and purse beside the order. |
| Crew, officers, assignments, captain, muster, memorial, relationships and parting | Distinguish your own record from other people. Show duties, gifts, consequences and deliberate replies. |
| Port Office, ledger, petition, hail, pirate toll, customs and other encounters | Keep common ship orders. Separate the other speaker from you. Remove the instant letter keys from settlements. [Inspect customs](round-2/customs-1-caught.jpg). |
| Warning, hearing, battle, deck fight, beach, defeat and rescue | Separate the warning from the orders. Keep movement and combat inputs. Disarm sail numbers on defeat and story choices. |

**Scripted play in the game window.** At seed 42, clicks on the lesson, post picker and Quartermaster took Ironia from the pier to the roster. The keyboard route reached the same result. Gold changed from 50 to 33. Buying one rum for her from her page left 26g, raised her XP from 1 to 2 and unlocked supper. From the tavern I turned to the fisher and accepted the spyglass. I also visited the yard, changed to the watch view and hailed a merchant. The warning captures use staged crew conditions.

### Round 2 verdict

Both experts inspected all 31 revised frames. The build, test suite and Go vet passed.

| Reviewer | Round 1 | Round 2 |
| --- | --- | --- |
| Claude Opus 5.6 | 5.5 | 7.5 |
| GPT-6.3 Astra | 5.5 | 8.5 |

**Opus** found the warning clear but pointed out that at the hearing the only face on the right could belong to the officer defending you. The pirate demand had no pirate. The wartime ledger still assumed you knew who would receive proof. The bosun showed the current repair threshold and a button for the next one, which looked like contradictory orders. Companions needed more room to speak.

**Astra** found that 1 or 2 could permanently spend a helm skill. A merchant expected to refuse appeared to offer cargo. The reviewers agreed about direct repair choices and a visible speaker at the hearing. They recommended keeping tests for accidental spending and trimming repetitive setup or checks that only inspect strings.

## Round 3 · Who is speaking and what is at stake?

Focus on who’s speaking, what a choice will cost and what will happen next. Compare the hearing with the warning, the demand with the refusal and the offer with the peace pledge.

### The hearing and the people aboard

An ordinary sailor speaks unless a named officer leads the mutiny. A loyal officer who might defend you appears beside that order only. Supper and private conversations use the same arrangement. The cost of the meal comes before the invitation.

| Earlier build | Round 3 |
| --- | --- |
| ![Hearing in round two](round-2/choices-mutiny.jpg) | ![The watch speaks and Hailey may defend you](round-3/hearing.jpg) |
| ![The watch reports trouble](round-2/crew-warning-mutiny.jpg) | ![A different outcome when the bosun leads the mutiny](round-3/ringleader.jpg) |
| ![Supper with a small portrait](round-2/choices-supper.jpg) | ![Hailey invites you to supper](round-3/supper.jpg) |
| ![Original conversation after the watch](round-1/talk.jpg) | ![The companion asks you directly](round-3/talk.jpg) |
| ![Hiring offer](round-2/pier.jpg) | ![Learn on a delivery or take a lesson now](round-3/pier.jpg) |
| ![Duties on an officer page](round-2/friend.jpg) | ![Ironia explains her job](round-3/friend.jpg) |
| ![Cycling repairs](round-1/bosun.jpg) | ![Two thresholds and off](round-3/bosun.jpg) |
| ![Helm skill before](round-1/skill.jpg) | ![Both skills are still available after pressing 1 and 2](round-3/skill.jpg) |

[See the homecoming conversation](round-3/home.jpg). The crew, toll, lesson and helm examples use staged game states. I used the game’s play runner with temporary setup commands to put an officer in a conversation, make a skill available and stage the same pirate toll in both builds. These are rendered by the game. The faces come from the game’s existing art.

### Demands at sea

| Earlier build | Round 3 |
| --- | --- |
| ![A pirate’s toll](round-1/toll.jpg) | ![Crane’s ship, his terms and your options](round-3/toll.jpg) |
| ![A contradictory demand](round-2/hail.jpg) | ![Refusal predicted and cost shown](round-3/hail.jpg) |
| ![Envoy ledger](round-2/envoy-ledger.jpg) | ![Terms explain which nation gains or loses standing](round-3/envoy-ledger.jpg) |

I hailed a ship with 15 hands to my 12. The demand failed as forecast. In the envoy save I tried two different departures. Carrying the list warned me that a demand would break my pledge. Signing a letter instead showed that the demand would use it. Ada Reed gave in and offered three cloth.

| Without a letter | With a letter |
| --- | --- |
| ![Esmeralda refuses](round-3/refused.jpg) | ![What a licensed demand costs](round-3/licensed.jpg) |
| ![A demand breaks the agreement](round-3/pledge.jpg) | ![Ada yields three cloth](round-3/yield.jpg) |

### Other port visits

| At the Shipyard | At the Tavern |
| --- | --- |
| ![Strongbox and warehouse](round-3/strongbox.jpg) | ![A teacher’s price and the officer who will learn](round-3/lesson.jpg) |

[See the petition at a hostile buoy](round-3/petition.jpg). You can inspect the cost of restitution and the route for a sealed apology before agreeing to either.

### Round 3 verdict

| Reviewer | Round 1 | Round 2 | Round 3 |
| --- | --- | --- | --- |
| Claude Opus 5.6 | 5.5 | 7.5 | 8.5 |
| GPT-6.3 Astra | 5.5 | 8.5 | 8.8 |

Both reviewers could tell when Hailey was defending you and when she was leading the revolt. They also agreed that the homecoming answers sounded like rewards you had already earned.

**Opus** reproduced a demand and a battle with two stray keys after hailing. The merchant deserved the same visual presence as the pirate at the toll. **Astra** verified that steering right with D after a hail could destroy the prisoner list and end peace talks. Astra suggested guarding demands that break a pledge. Opus recommended removing all five hail reply shortcuts. Even an ordinary demand can cost standing, so the next round will keep H to hail and the arrows to switch ships, with a click or a focused choice for each order.

The build, full test suite and Go vet passed on the third round. A test caught a buried food warning during the revision. The price of supper and any shortage next month now come first.

## Round 4 · Deliberate orders

### A hail is a conversation

I used the same envoy save as round 3. I carried the names, hailed Ada Reed and pressed D, S, C, G, F and Enter with nothing selected. The demand was still available. The list and the pledge were intact. I then pressed Down and Enter to make the demand. Ada offered three cloth. Taking them would leave me with stolen goods. The revised envoy test checks the pledge on both sides of that decision.

| Round 3 | Round 4 |
| --- | --- |
| ![A pledge at risk](round-3/pledge.jpg) | ![Only a deliberate demand can void the prisoner list](round-4/pledge.jpg) |
| ![The ledger before](round-3/envoy-ledger.jpg) | ![What to seize and why the governor wants proof](round-4/envoy-ledger.jpg) |
| ![A merchant with a larger crew](round-3/hail.jpg) | ![A placeholder sloop beside Esmeralda’s manifest](round-4/hail.jpg) |
| ![Refusal and dismissal](round-3/refused.jpg) | ![Pressing F leaves the choice of battle or withdrawal open](round-4/refused.jpg) |

[See the offer after I broke my pledge](round-4/broken.jpg). In the separate encounter with Esmeralda, I chose Battle after the refusal and [the ships took their positions](round-4/battle.jpg). Left and right still switch ships. A click gives the selected order immediately. Esc withdraws.

I restarted the envoy voyage and clicked the offer of a letter. Pressing the old keys spent nothing. I chose Demand, tried the former cargo, share and release keys, then selected Take cargo. Three cloth went aboard and the proof was ready to file.

| One licensed demand | The prize |
| --- | --- |
| ![The collector explains the letter](round-4/signed-letter.jpg) | ![Ada Reed alongside with the cost of the demand](round-4/licensed.jpg) |
| ![Ada yields and waits for your order](round-4/yield.jpg) | ![The cargo aboard and proof to return](round-4/claimed.jpg) |

### Answering a friend

Hailey has brought back the names of the lost. You can ask her to put them in her diver’s log or carve them into the quay. The reward sits below each answer. The choice stays in her story in the past tense once you make it. These three conversations use the same staged opportunities as round 3.

| Round 3 | Round 4 |
| --- | --- |
| ![Rewards first](round-3/home.jpg) | ![Tell Hailey what to do with the names](round-4/home.jpg) |
| ![Two kinds of supper](round-3/supper.jpg) | ![Stay to talk or invite the watch](round-4/supper.jpg) |
| ![Partners or friends](round-3/talk.jpg) | ![Answer the question after the watch](round-4/talk.jpg) |

### Round 4 verdict

| Reviewer | Round 1 | Round 2 | Round 3 | Round 4 |
| --- | --- | --- | --- | --- |
| Claude Opus 5.6 | 5.5 | 7.5 | 8.5 | 8.8 |
| GPT-6.3 Astra | 5.5 | 8.5 | 8.8 | 9.2 |

**Opus** reproduced the protection against stray keys, including a second Enter after refusal. The next problem appeared when battle began. Esmeralda sailed a merchantman, but the portrait at the hail was our own sloop. A captain needs to know the other ship’s class and guns before choosing a fight.

**Astra** found the hail controls safe, hiring direct and the mutiny roles clear. The collector asked for powder but awarded proof for cloth too. Any licensed prize earns standing. Only powder helps England at the talks. Both reviewers pointed out the grammar in the proof notice and three obsolete test inputs.

The build, 964 top-level tests and Go vet passed. I replayed the same demand by clicking the button in the window. Ada offered the same three cloth.

## Round 5 · Colours on shore and at sea

### Know whose port you’re entering

Driftwood was Dutch, but a skull and crossbones flew over the quay. A painting was chosen from the chart seed and port number alone. Four of the original eight paintings had skulls. Those now appear only in pirate ports. The other four remain in use alongside four new paintings generated for this game with ImageGen. Each arrival shows the ruling nation, its chart badge and your current standing together, including after a change of government.

| Earlier arrival | Same town and chart after the change |
| --- | --- |
| ![Driftwood with a pirate flag](round-5/dutch-before.jpg) | ![Dutch canal and clock tower](round-5/dutch.jpg) |
| ![Copper Key with a pirate flag](round-5/english-before.jpg) | ![English naval dockyard](round-5/english.jpg) |
| ![Blackwater with a skull on the gate](round-5/spanish-before.jpg) | ![Spanish arcades and market](round-5/spanish.jpg) |
| ![Needle Rock with a pirate ship](round-5/french-before.jpg) | ![French customs house and inn](round-5/french.jpg) |
| ![Rose Cay before](round-5/pirate-before.jpg) | ![Rose Cay under the pirate flag](round-5/pirate.jpg) |

The signs point to individual parts of each painting. On the canal, the market sits by the striped stalls and the Shipyard by the moored brig. I clicked those signs, the Port Office at the clock tower and the Hiring Pier beside the bridge. Each visit opened the indicated place. Escape returned to the same quay.

| Trading and repairs | People and business |
| --- | --- |
| ![Driftwood market](round-5/open-market.jpg) | ![Dutch collector](round-5/open-office.jpg) |
| ![Driftwood Shipyard](round-5/open-yard.jpg) | ![Driftwood Hiring Pier](round-5/open-pier.jpg) |

I visited the ports with the game’s scripted play runner on chart 42, placing the ship beside each one. The other seven settings are below. At Bell Shoal I staged a change of ruler to show how the flag and scene follow control of the port. The layout test cycles every flag and waterfront selection at seven window sizes. It caught an overlap between the Market and Hiring Pier at Tern Haven, which I corrected before capturing this pass.

| Trading ports | Pirate ports |
| --- | --- |
| ![Bell Shoal under Dutch rule](round-5/fort.jpg) | ![Bell Shoal under staged pirate occupation](round-5/fortress.jpg) |
| ![Tern Haven at sunset](round-5/sunset.jpg) | ![Heron Bay below a volcano](round-5/volcano.jpg) |
| ![Pearl Reach lighthouse](round-5/lighthouse.jpg) | ![Santa Luz beachfront](round-5/beach.jpg) |
| ![Crown Reef by the falls](round-5/waterfall.jpg) | |

### Size up the other ship before a fight

The hail now draws the merchant’s hull with the game’s ship renderer and national colours. Both nameplates show the number of guns the hull carries. The ship and battle tables agree on six for a sloop, eight for a merchantman and twelve for a brig. The larger figures suggested in review were minimum crew sizes.

| Round 4 | Round 5 |
| --- | --- |
| ![A generic sloop](round-4/hail.jpg) | ![Esmeralda commands an eight-gun merchantman](round-5/hail.jpg) |
| ![Deciding whether to fight](round-4/refused.jpg) | ![Check the guns and cost before ordering battle](round-5/refused.jpg) |
| ![An English order](round-4/envoy-ledger.jpg) | ![Why England wants the powder and which risks remain](round-5/ledger.jpg) |
| ![Ada Reed alongside](round-4/licensed.jpg) | ![Her six-gun sloop carries cloth. Taking it earns standing but cannot help at talks](round-5/licensed.jpg) |
| ![A voice without a name](round-4/claimed.jpg) | ![Ada remembers the seizure and you know where to take proof](round-5/claimed.jpg) |

### Round 5 verdict

| Reviewer | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 |
| --- | --- | --- | --- | --- | --- |
| Claude Opus 5.6 | 5.5 | 7.5 | 8.5 | 8.8 | 8.9 |
| GPT-6.3 Astra | 5.5 | 8.5 | 8.8 | 9.2 | 9.2 |

**Opus** found the flags obvious on arrival and the landmarks convincing. Inside the tavern, though, some national ports still showed the skull flag in the smugglers’ cave. Opus found 73 cases in 297 national ports on twelve charts. I confirmed one at Port Indigo. Driftwood’s shipyard also opened on a jungle waterfall.

**Astra** would withdraw from Esmeralda. She had more hands and more guns. The crew comparison disappeared once she refused. Astra also noticed that ammunition in a secondary cargo slot does not earn credit at the talks, which the order failed to explain.

The build, 964 top-level tests and Go vet passed in round 5. Both reviewers found the mutiny roles and port flags clear.

## Round 6 · Inside town and back at sea

### Follow the street inside

I entered [Port Indigo](round-6/indigo.jpg) on chart 42 and went straight to the tavern with T. The skull flag is gone. Teachers and pirate leads use the same room. The town layout test now checks the tavern under every ruling flag too. Driftwood’s Shipyard looks onto a sunny stone port.

| Before | After |
| --- | --- |
| ![A pirate flag in the Dutch tavern](round-6/inn-before.jpg) | ![Port Indigo’s taproom](round-6/inn.jpg) |
| ![Driftwood’s jungle yard](round-6/yard-before.jpg) | ![The slipway at a stone quay](round-6/yard.jpg) |

| A pirate stronghold | Through its tavern door |
| --- | --- |
| ![The sign moved away from the cannon towards the landing](round-6/fortress.jpg) | ![The smugglers’ cave can still appear in a pirate port](round-6/cave.jpg) |

### Understand a prize before spending a letter

The helm looks out over open water. The French ship and your own guns are visible when you [hail Esmeralda](round-6/hail.jpg) and [when she refuses](round-6/refused.jpg). Her 15 hands still outnumber your 12.

| The governor’s terms | Alongside |
| --- | --- |
| ![An ammunition ship is the target](round-6/ledger.jpg) | ![The collector explains the main cargo](round-6/letter.jpg) |
| ![Cloth leads the manifest. No credit at talks](round-6/cloth.jpg) | ![Ammunition leads. This prize helps at the talks](round-6/powder.jpg) |

I used the envoy voyage again. [Ordinary cloth earns English standing](round-6/licensed.jpg). For the two mixed shipments I staged different primary goods on Ada Reed’s ship and damage to my guns. In this round the first cargo type determined eligibility. [The rule changed before merge](#mixed-cargo-after-the-council-review). With half gun condition the display gives my sloop four working guns across both sides, using the same rounding as combat.

### Round 6 verdict

**Opus gave 9.1/10.** The tavern now matches the ruling flag. The harbour signs point to plausible destinations, and both ships’ strength remains visible after a refusal. **Astra gave 9.3/10.** The ammunition shipment was worth saving the letter for. Both reviewers could distinguish the crew’s spokesperson, a loyal defender and the captain at a glance. Neither found a blocker.

Both reviewers caught one last wording issue. After their review I corrected the prediction for a second eligible prize. I replayed the same hail with the governor’s proof already filed. [The repeat prize still earns standing](round-6/secondproof.jpg), and the screen no longer promises a second benefit at the talks. No reward or saved state changed.

Opus also flagged the length of three simultaneous battle warnings. I staged a payday, a shore party and a peace pledge together. The final words touched the Battle button. I moved the pledge beside the other risks of fighting and replayed the same encounter.

| All three warnings | After the final spacing fix |
| --- | --- |
| ![The pledge touches the Battle button](round-6/warnings.jpg) | ![The pledge fits above the other warnings](round-6/clear.jpg) |

The two reviewers used code and captures for the final round. The shipyard still uses a generic flagship illustration. The merchant on the hail screen uses the pixel art from combat alongside the painted captain.

The round 6 build, default test suite and Go vet passed. The run recorded 964 top-level passes and eight skips for conditional or opt-in checks. The screenshots and keyboard and pointer runs document selected situations. The reviewers evaluated the interface. Human playtesting is still needed to judge pacing and enjoyment.

## Mixed cargo after the council review

Two changes landed on master after round 6. These twelve captures come from scripted play in the packaged Chrome build after integrating both changes. The council scores above apply to the build the reviewers saw.

[The new evidence rule](https://github.com/silverbucket/pirate-wars/pull/300) lets you choose which crates to seize. In the [mixed shipment trial](../cf-3-mixed.sav), Ada Reed carries six crates of cloth and two of ammunition. You can demand four. Even one crate of ammunition will convince Pym if you return in time.

| Before spending the letter | At sea |
| --- | --- |
| ![Pym explains the deadline and the reward](after-review/orders.jpg) | ![The ledger explains why England wants ammunition](after-review/ledger.jpg) |
| ![Reed will give up cargo but fight for her ship](after-review/hail.jpg) | ![Sharing the cloth leaves the powder behind](after-review/yield.jpg) |

I picked ammunition with the arrow keys and confirmed with Enter. On a second trip I clicked **Demand cargo**, then **Share**. Both choices raised my English standing from +24 to +34 when I docked. Only the first earned Pym’s promise of protection during the truce.

| Take one crate of ammunition | Share cloth with the crew |
| --- | --- |
| ![The order shows when to dock](after-review/take.jpg) | ![Reed keeps the powder and I keep three cloth](after-review/share.jpg) |
| ![Pym promises English naval protection](after-review/office.jpg) | ![Pym still needs proof](after-review/standing.jpg) |

### Demanding a ship or buying one

[The new brig encounters](https://github.com/silverbucket/pirate-wars/pull/301) put the two ships alongside each other. In the [challenge](../brig-challenge.sav), Anne March had 17 hands to my 12. Her brig had six working guns at 50% condition. Pressing V, D, F and an unfocused Enter left the decision open. I chose **Demand ship** with the arrow keys and Enter. After her refusal, F still left me free to withdraw. Choosing **Battle** started the fight.

| Compare the crews and the consequences | Decide whether to fight |
| --- | --- |
| ![Cargo and the whole ship are separate demands](after-review/comparison.jpg) | ![Both ships remain visible after Anne refuses](after-review/refusal.jpg) |

I also used the town shortcut V in [Tern Haven](../brig-earned.sav). The shipwright quoted 168g for the brig and twelve hires. I confirmed and had 41g left, with 12g due on payday. The letter to Cape Finch now paid 18g with both watches filled.

| Check the cost | See both crews after paying |
| --- | --- |
| ![Shipwright quotes the price of keeping both ships](after-review/offer.jpg) | ![The brig and escort are ready to carry the mail](after-review/bought.jpg) |
