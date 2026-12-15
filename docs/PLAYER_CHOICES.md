# Player choices to test

These 36 findings extend the [first ten playtests](ROADMAP.md#next-playtests).
The quoted prompts capture the original problems before the clarity pass.
Use the last column to check the revised screens against live voyage data.
The [replay notes](ROADMAP.md#replaying-the-revised-choices) distinguish
scripted checks from questions that need a new player.

Start with **3 — major** where a player can lose something, commit to the wrong choice or get stuck. **2 — moderate** means the player can proceed but has to guess at the benefit or check another screen. Each link points to the relevant game code.

## First voyage

| # | Severity | Original prompt | What the player needs before choosing |
|---|---|---|---|
| 1 | 3 | [Attributes](../creator.go) says “Each pair earns +1 per 2 ranks above 10.” Which pair? | Show the [paired attributes](../profile.go) together. At Seamanship 6 and Knowledge 5, preview “One more point in either skill lets you plot routes as captain.” Explain that [plotting](../navigation.go) also unlocks at 1 XP. |
| 2 | 2 | [“Resist hardship”](../profile.go) sounds like a survival stat or a difficulty setting. | Preview the actual [morale loss](../upkeep.go) for a missed meal or payday. A point that does not cross a threshold should show how many more are needed. |
| 3 | 2 | [“Hiring discount”](../profile.go) appears to apply to every hire. | Show the specialist fee before and after the change. [Deckhands](../recruit.go) still cost 4g each. |
| 4 | 2 | [“Standard”](../departure.go) offers “Four hands to spare.” Spare for what? | “You start with 12 hands. You can lose four from the watch and still sail at full speed.” Show the same [eight-hand threshold](../capstan.go) for Long passage. |
| 5 | 3 | [“Hardship”](../departure.go) says “Find a wreck before payday.” Is that a loss condition? | Label it as advice. “You have no gold. Ask at the tavern about a wreck to help pay your crew.” Show the date and amount due. Missing payroll has consequences even if you found a wreck. Any source of gold will do. |
| 6 | 3 | [“Sponsor”](../interview.go) offers 1 XP for 5g extra. Does that hire the sailor too? | “Hire and train for 16g” on an 11g hire. “Make them navigator at sea and they can [plot a route to port](../navigation.go) right away.” Both options hire the person. |

## Crew and succession

| # | Severity | Original prompt | What the player needs before choosing |
|---|---|---|---|
| 7 | 3 | [“First mate”](../specialist.go) and [“First officer”](../company.go) sound interchangeable. “Successor above 30 health” leaves the player to work out who qualifies. | “If you die, the first mate takes command.” Show the [actual successor](../succession.go) or why nobody qualifies. The first mate needs more than 30 health and no untreated serious wound. The first officer does not inherit the ship by title. |
| 8 | 3 | [“Replace”](../company_menu.go) names only the post being filled. | Show both changes together. “Penny takes over as cook from Muff. You’ll have no surgeon.” The displaced sailor does not inherit Penny’s previous job. |
| 9 | 2 | [“Save 4 morale”](../specialist.go) leaves the trigger unstated. | “The crew loses 4 fewer morale points each time it misses a meal or payday.” Keep this separate from the surgeon’s recovery rate. |
| 10 | 2 | [Cook](../galley.go) offers “+2 morale · +2 portions per ration”. How many more nights will that buy? | Preview the number of meals with each cook using the current crew and food. Extra portions apply to newly opened rations. Morale rises when a meal is served. |
| 11 | 2 | [“Profile · +2”](../company_menu.go) could mean a stat bonus, new messages or XP. | “Spend 2 attribute points.” Opening the profile lets you choose where to invest them. |
| 12 | 3 | [“Start with a favor at Recruit”](../ambition.go) survives the move to Crew requests. It sounds like a suggestion. | “Complete this sailor’s request first. In port, open Recruit → Crew requests.” Show the next goal alongside it. Actions taken before the request do not complete the ambition. |

## Sailing and orders

| # | Severity | Original prompt | What the player needs before choosing |
|---|---|---|---|
| 13 | 3 | [“Waypoints only”](../navigation.go) describes a limitation even when the captain could take over planning. | When the captain qualifies, offer “Press T to plot a route yourself. Your helmsman will steer.” Otherwise explain how to place the next waypoint. |
| 14 | 2 | [“Follow wind” and “Fewest tiles”](../passage_preview.go) leave the tradeoff to arithmetic. | Compare the actual estimates. For example, “The longer route gets you there 3 hours earlier in this wind.” Show a tie or unavailable estimate honestly. |
| 15 | 2 | [“4 shallow tiles”](../passage_preview.go) does not say whether the ship will take damage. | Explain the [sailing rule](../hull.go). “Each shallow tile costs 1 hull at full sail. Half sail is safe.” Avoid presenting the count as guaranteed damage. |
| 16 | 3 | [Watch orders](../watch_menu.go) offers “Pause” beside a default of “Furl sails”. Both sound like stopping. | “Pause freezes time until Space. Furl sails stops the ship while time passes.” The [two actions](../watch.go) have different consequences for deadlines. |
| 17 | 2 | [“Notify” and “Log”](../watch.go) sound like two ways to display the same message. | Explain where to find it later. For a single ordinary sighting, Notify shows a banner, Log saves a record, and Pause saves a record and freezes time. Pay already has its own entry. |
| 18 | 2 | [“Full sail +10%” or “Half sail +40%”](../helm_practice.go) invites a comparison of percentages with different baselines. | Preview the resulting speeds under the same wind at each sail setting. Keep the sailor’s name and the permanent nature of the choice visible. |

## Trade and money

| # | Severity | Original prompt | What the player needs before choosing |
|---|---|---|---|
| 19 | 3 | [“Bring the letter”](../contraband.go) sounds as though the cargo can be bought after arrival. | “Arrive with the letter and all 3 goods already aboard. Visit the tavern before leaving.” The [buyer is enabled on arrival](../dock_ui.go). |
| 20 | 3 | [“Give 1”](../recruit.go), [“Store”](../home_port.go) and [sloop dispatch](../fleet.go) can silently end a tavern deal. | Warn only when the transfer takes the qualifying cargo below three. “Giving away this rum ends the tavern offer. Buying it back won’t restore the offer.” [The eligibility check](../contraband.go) only turns the offer off. |
| 21 | 2 | [“Legal 12g · +… notoriety · Customs fine…”](../contraband.go) puts the penalty next to the legal sale. | Separate the outcomes. “Sell legally for 12g” and “Smuggle for 18g”. Put notoriety and the possible fine under the second option. The extra reward is 6g. |
| 22 | 2 | [“Mark home”](../home_port.go) looks like an additional map pin. | If a delivery is marked, say “Point the chart at home instead of Copper Key. You’ll keep the letter.” Explain how to [restore its mark](../courier.go) at the quay. |
| 23 | 2 | [“Store a sloop load ashore”](../home_port.go) implies the player needs a sloop. | “Rent a warehouse for up to five goods. You can move items directly from your hold.” Show the one-warehouse limit even when the player cannot afford it. |
| 24 | 3 | [“Wages reserved · U then R to release”](../dock_ui.go) instructs players to remove protection without showing the resulting shortage. | Preview the [next payroll](../provisions.go) after this purchase. “You can buy this by releasing the wage reserve, but you’ll be 3g short on day 3.” |

## Ship and fleet

| # | Severity | Original prompt | What the player needs before choosing |
|---|---|---|---|
| 25 | 2 | [Fine Sails](../dock_ui.go) adds a decimal to “hull speed”. No baseline appears beside the price. | Compare estimated travel time for the marked trip with and without the upgrade, or show both base speeds in the same units. |
| 26 | 3 | [“Hold kits”](../sea_repair.go) can still appear alongside a boatswain’s promised repair at midnight. | “Automatic repairs are off. Your boatswain will keep the kits.” Show the next threshold on the button. The rule cycles between 90%, 75% and off. |
| 27 | 3 | [“Buy a sloop”](../fleet_ui.go) accepts money before the player knows if anyone can command it. | Check [crew eligibility](../fleet.go) before purchase. “You can buy the ship now, but your first officer can’t command it. Assign a companion with at least 3 trust to the helm.” Identify any remaining blocker for that person. |
| 28 | 3 | [“Lose command after 2 missed paydays”](../fleet_ui.go) sounds like the player loses the whole voyage. | Name the ship and person. “After two missed paydays, Barbara will claim the sloop. To get it back, clear the debt and pay 6g. Barbara loses 2 trust.” Use the [three-payday threshold](../sloop_loyalty.go) at trust 4 or higher. |
| 29 | 2 | [The selected mission button becomes “Trade”](../fleet_ui.go). The player has to infer which mission Dispatch will send. | Keep the selected mission visible. Label the final action “Dispatch patrol for 3g” or “Send cargo for 3g” using the actual cost. Give Trade its own stable control. |
| 30 | 2 | [“Hands”](../fleet_ui.go) beside “1 of ours · 1 hired” does not explain what pressing it changes. | Preview the next allocation, per-leg cost and ready hands left on the flagship. Make clear that the player is still planning and Dispatch commits the order. |

## Relationships, crises and exploration

| # | Severity | Original prompt | What the player needs before choosing |
|---|---|---|---|
| 31 | 3 | [“One invitation”](../supper.go) leaves the scope unclear. Can we feast tonight and talk tomorrow? | “You can share supper with this sailor once. A feast lifts crew morale now. A private supper starts a friendship.” Both spend a ration and use that sailor’s invitation. |
| 32 | 3 | [“For myself · +1 XP” and “Choose one ending”](../homecoming.go) blur whose story ends and who receives XP. | “Finish Penny’s story. Penny gains 1 XP, or your standing with the English rises by 1. Your voyage continues.” Use the actual sailor and flag. |
| 33 | 3 | [“Scar and fear if missed”](../wounds.go) hides a permanent cost under a vague warning. | Show the new maximum health and the recovery path. A scar lowers maximum health by 10. Under this captain the sailor must [steer a course for 20 tiles](../confidence.go) to overcome fear. Use the separate death warning for a mortal wound. |
| 34 | 3 | [“Pay the crew”](../mutiny.go) during a crisis sounds like paying next payday early. | “Pay a bonus and clear overdue wages now. Regular wages are still due on day 3.” Show the next [scheduled amount](../upkeep.go) without counting the cleared debt twice. |
| 35 | 3 | [“Vouch”](../mutiny.go) says “Once” and “+20 morale”. Can another officer help if morale drops tomorrow? | “This officer can vouch for you only once. The crew won’t negotiate again until morale reaches 40.” Preview the resulting morale and the promised payroll date. |
| 36 | 2 | [“Hideout · 2 rations · 4-day refill”](../expedition.go) sounds like an immediate reward on a repeating timer. | “Return here to collect up to two rations. The four-day wait begins when you [empty the hideout](../hideout.go).” Show how many rations the ship can take now. |

## How to check the first fixes

Give a new player the following situations with the guide off. Before they act, ask them to predict what will happen. Afterward, check that the game lets them verify the result without opening the log.

1. Put a first officer and a healthy first mate aboard. Ask who inherits the ship. Move the first mate to cook and ask again.
2. Arrive with a letter and exactly three requested goods. Offer one to a companion. Ask whether the tavern buyer will still trade. Repeat with four goods.
3. Put a boatswain and a kit aboard a damaged ship. Select Hold kits. Ask what will happen at midnight, then advance the clock.
4. Compare a private supper with a feast. Ask whether both are available on different nights with the same sailor.
5. Open the fleet order with a commander at trust 3, then 4. Ask which ship is at risk, when it could be lost and how to recover it.
