# Ship capacity and crew assignments

**Playable · 30 December 2026 · built on `01b1cce`.** The owner flagged that “8 of 8” looked like a ship limit. Eight fit hands can sail a sloop at full speed. It has twenty berths. After testing the revised crew split and officer portraits, the owner requested direct command appointments. You can now appoint and recall officers on captured ships.

**Stop rule.** Revise if muster and the fight assign different hands, splitting a crew saves wages or food, a save loses a portion or order, or a full frigate with enough money, room and stock cannot provision for four months in one purchase. Check the first five-crate purchase against reserved wages and compare long passages before recommending a price or a larger crew scale.

## Try it in three minutes

From the repository root, open [the trial save](career-crew.sav) with temporary saves.

```sh
go run . -trial docs/plan/evidence/career-crew.sav
```

You start off Santa Luz with 50g, five rations and twenty hands. Twelve are on your sloop. Eight are aboard a captured brig carrying twelve cloth and two rum. Wages are reserved.

1. Open **Crew** and choose **Muster**. The sloop has 12 of 20 berths filled and 8 free. Eight fit people can sail her at full speed. Switch between **Sails first** and **Guns first**. With sails first the sloop reloads in 19 seconds. Guns first takes 13 seconds but leaves only six hands on the sails. These are the starting stations in the next voyage duel. You can change the order during a fight.
2. Choose **Sails first**, then **Back** and **Back to sea**. Open **Your ships** with **Y**. Choose **Battle** to put 14 on the sloop and 6 on the brig, then **Prize speed** to put 4 on the sloop and 16 on the brig. The brig goes from 69% to full speed. Your sloop drops to half speed and reloads in 38 seconds. Both splits feed twenty people for 90 days and owe 10g on 1 May.
3. Choose **Battle**, then **Send 1 over** twice to restore the opening split. Choose **Done**, then dock at Santa Luz. In port, open **Recruit** and click **Hire 2 · 8g**. The sloop now has 14 aboard and 6 free berths. The brig keeps its 8. All six guns now have hands without borrowing from the sails. The fleet has 60 days of food in reserve. The next payroll is 11g.
4. Open **Pay & orders**. Choose **Review 3 · 9g**. The merchant selects three barrels of provisions. Click **Buy 3 · 9g**. You have 33g left, including 11g reserved for wages. Return to **Pay & orders** to see 120 days of food. Mark another port before visiting to review an order for that crossing plus one extra monthly issue instead. The Quartermaster's standing order still buys for the route plus two months on departure.

In **Recruit**, each offer shows how many deckhands you will hire and the total price. Choose **Hire 1 · 4g** for one person or take the larger offer to fill the next shortage. Starting with twelve fit hands, the first group adds two people for 8g, the next adds four for 16g and the last adds two for 8g. At twenty aboard the sloop is full. A geared capstan lowers that limit to twelve. Officers have separate posts.

Question for the owner — would you keep the guns staffed while the prize limps home, send her ahead at full speed or move one hand at a time to split the difference?

## Who commands each ship?

1. Start the trial again. Press **Y** to open [Your ships](career-crew-offer.webp). Storm Oiltown commands the sloop. Hailey Xensor is the navigator. The captured brig Unicorn has eight deckhands and no captain.
2. Click **Appoint Hailey** beside Unicorn. [Hailey now commands the brig](career-crew-captain.webp). Her 10% steering bonus raises the displayed speed from 75% to 82%. The sloop still has 12 of 20 berths filled and the brig has 8 of 45. Food still lasts 90 days and pay is still 10g on 1 May.
3. Click [All ships](career-crew-roster.webp) to see both captains, how many people are fit to sail and how many berths each crew fills. Choose **Back**, then **Manage crew**. [The navigator post is vacant](career-crew-posts.webp) and Hailey's card says she captains Unicorn. Select that card to return to the brig. Click **Recall Hailey**. She returns as navigator if the post is still free.
4. With Hailey back aboard, choose **Make flagship**. On [the new flagship](career-crew-swapped.webp), Storm and Hailey now sail aboard Unicorn. If you had left Hailey in command, she would have taken the old sloop with her crew.
5. Choose **Manage crew** to see [Unicorn's officers](career-crew-command.webp). Select Hailey, choose **Change post**, then **Gunner**. Choose **Back to ships**. Hailey should appear as gunner beside Unicorn.

**Balance crew** previews a split across all nearby ships. Applying the split moves deckhands and leaves each captain with their ship. **Battle** and **Prize speed** move deckhands immediately between just the two ships on screen.

When several officers are aboard, **Next** previews another candidate and shows the post you would lose. **Next ship** changes the ship you are looking at. Appointments and recalls require the ships to be alongside or together in port. Selling or abandoning a ship brings her captain home. Ordinary hands can still sail her without a named officer.

For the trading sloop [appointment](career-crew-appointed.webp) and [departure](career-crew-dispatched.webp) checks, I staged two additional officers, a trusted navigator and five rum, then used the shipwright to buy and dispatch the sloop. Hailey stayed on the flagship until departure. Giving her Unicorn instead cancels the pending trading appointment. Once dispatched, she is unavailable to command Unicorn until she returns.

## What I saw in the game

I ran the desktop renderer with game input and inspected the frames. The keyboard and pointer checks use the game's key and tap handlers. This is scripted evidence.

* On the ordinary twelve-hand opening, [Crew](career-crew-board.webp) showed the flagship’s 20 berths with 12 filled. [Muster](career-crew-sails.webp) showed 8 on sails, 4 on guns, 0 spare and a shortage of 2 on guns. [Guns first](career-crew-guns.webp) left two blue places empty and showed 75% battle speed. Outside battle the ship could still sail at full speed.
* [Recruit](career-crew-hire.webp) quoted 15 seconds for one hire and 13 for two. [Pay & orders](career-crew-stores.webp) showed the first shortage on 1 July. [Reviewing the order](career-crew-review.webp) selected one barrel at 3g in the merchant screen. [Buying the barrel](career-crew-stocked.webp) moved the shortage to 1 August. Days count complete 30-day issues left in stores. March was already issued, so four more issues cover April through July.
* On the trial save, [keeping fourteen](career-crew-prize.webp) left the brig holding up the sloop. [Sending sixteen](career-crew-speed.webp) put the slow ship under my command. I counted the filled and empty spaces against the 20 sloop berths and 45 brig berths. Each figure matches its battle job on the flagship. A transfer updates both ships immediately, even while the boat is rowing. The held cargo, food and payday stayed put. The [full frigate](career-crew-frigate.webp) is a staged size check. Her ninety hands fit in two ranks.
* At rest, the crew and ship buttons showed just the orders and their figures. [Pointing at Appoint Hailey](career-crew-hover.webp) revealed only her shortcut. [Focusing Sails first](career-crew-focus.webp) did the same for that order. [Change post](career-crew-post.webp) showed Hailey’s jobs and what she could do in each one, without numbered prefixes.
* Seven people now get thirteen complete months from eight rations, with five individual servings left. Previously the preview rounded seven eaters up to eight and showed twelve months.
* On the [four-ship trial](career-shipments.md), the crew balance preview proposed moving eleven hands to nearby ships, left the ship at Moon Key alone and preserved the silver bars aboard Marigold. In the two-ship trial I confirmed that balancing keeps Hailey aboard Unicorn and that **Recall Hailey** still restores her post.
* The trading sloop forecast matched the actual stores after dispatch. Five hands had two months of food when the experienced cook went surveying. They had three when the cook stayed and one extra barrel went to trade. Paying 18g in arrears immediately removed that amount from the marked passage estimate.
* I also captured `career-crew-guns` and `career-crew-captain` independently. The first showed six people working the guns and the second showed Hailey commanding Unicorn, as in the full replay.

## Measurements

The trial keeps the existing [foundation](../00-foundation.md) headcounts. The earlier shipment census found no ordinary refusals at twenty ready hands. Doubling player crews alone would remove too many duels. Revisit the scale together with NPC crews, demands, boarding, repairs and recovery. The 8g upgrade and the relative sail and gun staffing of the larger proposal are playable at today's scale.

The following checks used an empty galley and hold, 40 barrels in the market at Santa Luz, 500g, no cook and four monthly draws including two paydays. The purchase rounds up once and saves every unused serving. Wages round up once across the company every two months. The watch figures count ordinary hands only.

| Ship | Hands on payroll | Full sails / sails and guns | Rations bought | Food and wages paid | Servings left |
| --- | ---: | ---: | ---: | ---: | ---: |
| Sloop | 1 | 8 / 14 | 1 | 5g | 8 |
| Sloop | 8 | 8 / 14 | 3 | 17g | 4 |
| Sloop | 12 | 8 / 14 | 4 | 24g | 0 |
| Sloop | 20 | 8 / 14 | 7 | 43g | 4 |
| Brig | 24 | 16 / 28 | 8 | 51g | 0 |
| Brig | 45 | 16 / 28 | 15 | 106g | 0 |
| Merchantman | 35 | 14 / 22 | 12 | 81g | 4 |
| Frigate | 90 | 35 / 59 | 30 | 258g | 0 |

**Early trade.** On seed 42, give the opening market 38 cloth. From the usual 50g, two hires cost 8g, another barrel costs 3g and five cloth cost 15g. That leaves 24g, including 7g reserved. The 22-hand trial also checks the merchant’s prediction of four months after buying three barrels. The same three barrels would appear to last six months if we ignored the eight hands aboard Unicorn and counted only the fourteen on the sloop, with the five rations already issued.

**Price sensitivity.** At Santa Luz the opening twelve use one 3g barrel a month once the galley runs out. Average pay is 3g per month. At a port charging the 6g base price that total rises from 6g to 9g. The long-passage checks include repricing each barrel as stock falls.

## Reproduce

On macOS, the 113 targeted tests, desktop captures, `make` and `make test` passed. The full run reported 957 passing top-level tests, including the trial import and the existing Coral Gate save. Eight tests skipped, including the optional packaged browser test. No packaging or storage path changed.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 timeout 200 go test -count=1 -v ./internal/game -run 'Test(SendPrize|Fleet|Shipment|Shipwright|Prize|CareerCrew|ShipsButtons|Muster|Crew|Sloop|IndependentTrading|Quay|TakeABigger|YardOffer|Retir|OldPosts|Merchant|BudgetVoyage|Provision|Galley|FreightOpening|Siege|RecruitInterview|Forecast|Cargo|Departure)'
GOMAXPROCS=2 GOFLAGS=-p=2 CAPTURE_ONLY=career-crew CAPTURE_DIR=/tmp/crew-shots timeout 180 go test -tags capture -count=1 ./internal/game
GOMAXPROCS=2 GOFLAGS=-p=2 timeout 180 make
GOMAXPROCS=2 GOFLAGS=-p=2 timeout 1800 make test
```

To generate a fresh trial at an absolute path, set `CREW_TRIAL_SAVE` when running `TestCareerCrewTrial`. Run the test without that variable to import the checked-in career. [The tests](../../../internal/game/career_crew_test.go) cover both watch orders on each hull, a capstan, the regular and marked purchases, real battle setup, wounded and sick hands, prize dispatch, a reload and reunion. [Captain tests](../../../internal/game/prize_command_test.go) cover two independent commands, a round trip through a save file, invalid saves, a change of flagship, sale, dispatch, reunion and competing posts. The long-passage table advances upkeep at month boundaries. It does not simulate weather or piracy.

## Integration and next playable step

* **Provisions** use the [shared stock API](../../../internal/game/ration_stock.go) from [Hold](career-hold.md). The cook opens issued rations first, then barrels in the flagship hold. A barrel feeds twelve people for a month. A trained Quartermaster stretches it to sixteen. The trip order fills in the quantity at the merchant without charging the captain. The quote accounts for cargo space, market supply, changing prices and wages. A player can change the quantity before buying.
* **Crew** uses one food account for the flagship and all prizes, including ships bound for port or berthed. The older trading sloop already pays for provisions per leg. It remains on payroll and buys its own food. Named officers never fill ordinary berths. Old careers retain gold, people, rations, arrears and the saved count of paired servings. Optional `OddPortion` saves one extra serving. Optional `GunsFirst` defaults to sails first. Existing prize owners will see shorter endurance because their prizes now eat.
* **Command** stores each officer once, keyed to a captured ship by its saved ID. [Prize command](../../../internal/game/prize_command.go) uses the existing 10–20% helm bonus at the officer's current experience. Officers can take a nearby prize without building trading trust first. Urgent wounds need treatment. The officer keeps a place in the company for the return and gives up their flagship duties while away. Under [D14](../00-foundation.md), an ordinary crew can always bring a prize home. Keep the optional `PrizeCaptains` roster in [company.go](../../../internal/game/company.go), snapshot and validation in [voyage_save.go](../../../internal/game/voyage_save.go), and speed, transfer and return hooks in [prize.go](../../../internal/game/prize.go). Keep [ship portraits](../../../internal/game/ship_officers.go) paired with the return path through [Crew](../../../internal/game/crew_screen.go).
* **Fleet** keeps marked dispatch, cargo previews, repairs and sale terms alongside the crew controls in [Your ships](../../../internal/game/prize_ui.go). The [yard replay](career-crew-yard.webp) shows the bill and the new controls. The marked passage test appoints an officer at the yard, pays for repairs, sends the brig to the marked port, reloads the voyage, sails to the destination and checks that recall requires a reunion.
* **Battle** receives the company's opening choice in `battle.Ship.GunsFirst`. Practice and old setups default to sails first.
* **Next** compare sending the brig ahead with a share of the food against the current common account. Today the galley cannot open cargo stowed on another ship. Separate supply accounts, finite ammunition, pirate targeting of prizes and a doubled NPC roster remain outside this trial.
