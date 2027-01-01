# 05 · Career

One life at sea, from the first sloop to the day you come ashore. This document owns age, renown, loss, retirement, legacy and the first session. It follows [the foundation](00-foundation.md).

Labels used below: **[measured]** by a script, **[code]** read at commit `cdf1eaf`, **[belief]** design judgment. Every number in section 3 is a **starting value** unless the foundation sets it. Nobody has played any of this.

## 1. What this is for

The player should be able to tell their captain's life as a story, with a beginning they chose, a disaster they came back from and an ending they picked.

| The player should feel | The decision behind it | Pillar |
| --- | --- | --- |
| I want that ship | Spend now, or save for the brig? | 1 |
| I'm not the captain I was | Lead the boarding, or trust an officer with it? | 5, 4 |
| That cost me, and I'm still here | Strike my colours now, or risk everyone? | 2, 5 |
| They'll remember this | Which kind of famous do I want to be? | 3, 4 |
| One more voyage | Come ashore safe, or chase the last big thing? | 5 |

Age matters because it gives a career a shape. It is not a countdown. If a player ever checks their age and hurries, the design has failed (D2, D3).

## 2. What exists today

All **[code]** unless marked.

| Area | Where | Today | Verdict |
| --- | --- | --- | --- |
| Clock | `internal/economy/calendar.go` `DateAt`, `clock.go` `Clock` | 240 ticks per month, shown as `March 1690`. Log entries and deadlines add the day. A test rejects clock times in any game text. | **Done** (CA-1) |
| World step | `main.go` `processTick`, `months.go` `passMonths` | Reading a screen is free. Time ashore runs ordinary world ticks without feeding or paying the absent crew. | [Year checked](evidence/year-ashore.md) |
| Strongbox | `strongbox.go`, `home_port.go` | Friendly home-waters ports bank spare gold above 40g or a larger wage reserve. Any open port in home waters can return it. | [Playable](evidence/strongbox.md) (CA-4) |
| Age | `birthday.go` `age`, `birthdayTick`, `character.go` `generatedCharacter` | Captains start at 20 and officers at 18 to 45. Everyone turns a year older each 1 March. The captain’s birthday is one line in the log. | **Done** (CA-1). Each decade birthday is a scene, with a gift and then a mark. The sea ends at 65 after a year’s warning. Decades in [CA-8](evidence/ca-8-growing-old.md). |
| Faces | `portrait.go` `captainPortrait`, `castPortraits` | Eight sheets show 40 captains at five ages, switching at 28, 36, 44 and 52. Officers have one portrait each and keep it. A mate who takes command keeps that single portrait. `cast.go` deals a contrasting cast and a past for each face. [The cast](../CAST.md) describes the people. | **Done** (CA-1) |
| Goals | `renown.go`, `career.go` `goalFor` | Renown, four titles and a list of deeds. The five old tasks are the founding captain's first deed | Done in CA-6 |
| Loss | `loss.go`, `rescue_berth.go`, `wreckage.go`, `debt.go` | A living captain can take a worn sloop or buy a replacement after time ashore. The latest wreck can be salvaged. | [Playable](evidence/rescue.md) (CA-4) |
| Wounds | `boarding.go` `board`, `wounds.go` `woundTick` | One day to treat a grave wound. An untreated second one kills. | Keep the idea |
| Succession | `succession.go` `loseCaptain`, `successor` | A fit first mate takes over the same company | Keep |
| Retirement | `come_ashore.go`, `endings.go`, `last_voyage.go`, `retirement.go` | Any open port, any time. The game asks first, offers one last voyage, then tells your ending. The ledger follows. | [Playable](evidence/ca-7-ashore.md) (CA-7) |
| Memorial, homecoming | `memorial.go`, `homecoming.go` | Remembers the dead. Hailey asks where to put the names. | Keep. Move both to where the player is standing. |
| Saves | `careers.go` `autosave`, `openCareer`, `voyage_save.go` `snapshot` | CA-3 landed. Every captain saves by themselves. Continue and last harbour work. | Keep |
| Opening | `quay.go` `quayScreen`, `meetOnArrival`, `hiddenAtSea`, `shipmate.go` | One highlighted title choice and three pasts. The first quay has four rows and at most six later. Each visit adds one page at most. More shows them all. Hailey’s choice plays from the quay to the wreck. | **Done** (CA-2). The brig can be seen but not bought until CA-5. |

Three findings shaped the design.

- **The first captain was 63 [measured]. Fixed by CA-1.** On the guided seed, Storm is 63 and Hailey is 56. Across 500 seeds the mean starting age is 49, and 245 captains start over 50. A career clock cannot work until this changes.
- **Skipping time is cheap [measured].** Running 2,880 ticks, one career year, took 0.18 to 0.37 seconds on five seeds, on one desktop, with logging off. The world can really live through a year in prison.
- **The opening is heavy [measured, [first-session evidence](evidence/first-session.md)].** A new captain can reach 37 screens, 43 shortcuts and 11 crew posts before moving. The guided letter takes 14 key presses. CA-2 replaced this opening.

**Remove:** the background titles as goals, the Hardship unlock tied to them, the "Voyage lost" screen as an ending; CA-2 removed the guide's Merchant → Recruit → Requests tour.

## 3. The design

### 3.1 The career calendar

One clock, relabelled. Do not add a second.

- 240 ticks = 1 month (P1). A month has 30 days, so **8 ticks = 1 day**. A year is 360 days.
- Everyone's first career starts in March 1690 on the captain's 20th birthday. `age = 20 + floor(months / 12)`.
- Show `March 1690 · Age 20`. Show day numbers only in the log and passage estimates.

This works better than expected. The median courier crossing took 154 ticks in the current game and 117 in the smaller test sea [measured, [economy evidence](evidence/economy-prototype.md)]. Those become 19 and 15 days, which is a believable passage.

| System today | Where | What breaks if a day is a month | Recommended fix | Owner |
| --- | --- | --- | --- | --- |
| Clock text | `helm.go`, `hud.go`, `menu_art.go`, `captains_log.go`, `expedition.go` `returnTime` | "Day 340 · 14:30" means nothing | One `careerDate(tick)` helper. Delete `TimeOfDay` from the HUD. | 05 |
| Speed | `helm.go`, `ship_pages.go` | `tiles/h` is wrong by 30 times | Tiles per day: tiles per tick × 8. A new sloop reads about 4 in a fair wind. | 05 |
| Passage estimate | `passage_estimate.go`, `passage_preview.go` | "17h" | Days, rounded up. "About 3 weeks" from 18 days. | 05 |
| Wages | `upkeep.go` `upkeepTick`, `payday` | Paid every second day, so every two months | Pay monthly at half the amount. Same cost, fewer surprises. 12 hands = 3g. | 03 |
| Meals | `galley.go` `serveMeal` | One supper a month | Call it "a month's stores". Same cost. Merge with wages into one monthly line: "Company · 5g". | 03, 04 |
| Hunger and illness | `upkeep.go`, `sickbay.go` | Two missed meals become two starving months | Warn at half a month left. First missed month costs morale, second brings illness, as now. | 04 |
| Healing | `sickbay.go` `recoverHands`, `recoverLeaders` | One to three hands a month | Keep. It now reads as believable. Add shore leave (3.3). | 04 |
| Grave wound | `wounds.go` | One day to treat becomes one month | Keep. Warn when a week is left (60 ticks). | 05 |
| Markets | `AdvanceMarkets` | Restock monthly | Keep, "monthly shipments" | 03 |
| Contracts | `contract.go` `contractTerm` | Hours become weeks | Keep the ticks. Print a due date. | 03 |
| War and truce | `diplomacy.go` `treaty` | Four months of war, two of truce | Keep the rhythm for now and call it a campaign, not a war. [06](06-world-people.md) designs around it. | 06 |
| Closed ports | `standing.go` | Two days become two months | 06 replaces the timer with a petition | 06 |
| Squalls | `squall.go` | One storm crosses the map for four months | Keep speed in tiles per tick. Never print its age. On a 280-tile map that is about 400 ticks. Hull damage stays every 10 ticks. | 03 |
| Trails, hideout | `expedition.go`, `hideout.go` | 4 to 12 hours, refill after 4 days | 5 to 15 days, refill after 4 months. No tick changes. | 05 |
| Rumour age, returning captains | `rumor.go`, `former.go` | "2d old", back in a day | "Two months old", back in a month | 06 |
| Save checks | `voyage_save.go` `restore`, `memorial.go` | Validation assumes two-day paydays and day-one deaths | Update with each rule. Raise the save version once. | 07 |

**Battles stop the calendar.** Afterwards spend `BattleResult.time spent`, starting at 16 ticks (two days), as normal world ticks with the ship lying to. Resolve the prize first. No new encounter may start during those ticks.

**Skipping months.** One function, `passMonths(n, reason)`, runs real world ticks without the player's ship in it: no sailing, no meals, no wages unless the reason says so. Never jump the clock, or markets, birthdays and other captains go wrong. Run 240 ticks per frame behind a short scene. Stop early only if the reason itself ends.

### 3.2 Ageing

Rules for fairness:

1. Nothing the player does with their hands gets worse. No slower turning, no shakier aim, no random illness.
2. The captain dies only after a printed warning and a chance to avoid it.
3. Every loss can be covered by a good officer. Ageing should make the crew matter more (D1).
4. There are three or four ageing scenes in a whole career. Other birthdays are one line in the log.

**Each decade gives a gift.** From 40 it also leaves a mark. The player picks one of two each time, offered from what they actually did.

| Birthday | Gift, choose one | Mark, choose one |
| --- | --- | --- |
| 30 | **Weather eye:** wind shifts are signalled earlier. **Known face:** new acquaintances start at +10 regard. | None. This is your prime. |
| 40 | **Teacher:** officers learn 25% faster. **Steady voice:** each month's morale loss is one third smaller. | One mark |
| 50 | **Old friend:** once a year, one person with +40 regard answers a letter. **Long memory:** chart notes show a port's usual shortage. | A second mark |
| 60 | A send-off scene. Friends ask you to stop. | A third mark |

| Mark | What changes | Who covers it |
| --- | --- | --- |
| Bad knee | You cannot lead a boarding yourself | Any officer who can lead a deck |
| Dim eyes | You identify a sail two tiles later | A lookout |
| Stiff hands | Your own gunnery skills stop counting | A gunner |
| Old fever | Your wounds take twice as long to heal | A surgeon |

A captain without the right officer still sails. They just can't do that one thing. Do not add hidden attribute decay.

**What CA-8 changed from these tables.** In the built game the Navigator covers dim eyes and the Quartermaster covers an old fever, because nobody else aboard holds those jobs. *Stiff hands* is left out: a captain has no gunnery skill until CR-6, so the mark would change nothing. CR-6 can add it. *Teacher* also speeds up the hands by 25%, because an officer's experience stops counting at 3 and the gift would soon be worthless. The page for each choice says what it does today and who aboard makes up for it. At sixty the scene has a second page where friends ask you to stop: come ashore at the port beside you, or have the nearest open one marked on your chart.

The limit needs a whole year's warning, so a career saved past 64, or a mate who takes over at that age, gets a year from the day they're told.

The last limit is the 65th birthday. From 64 the career page says so. At 65 the captain comes ashore at the next port, with a full ending. Few careers should get there.

**Faces.** Use the existing five portraits, but move the switches to 28, 36, 44 and 52, so a normal career sees four of them. Officers' portraits are cast from their generated age (`castPortraits`), so store the chosen face, or it will change when their age does. Start captains at 20 and officers at 18 to 45. Officers also age, using the same calendar, and never die of it.

### 3.3 Time ashore

Section 9 explains why this is needed. A career cannot be 25 years of watching the sea. Some choices should cost months instead of minutes.

| Choice in a friendly port | Time | What you get |
| --- | --- | --- |
| Fit out a new hull | 1 month | The ship you bought |
| Heal ashore | 1 month | All wounds treated and healed |
| Lay up for the season | 3 months | Hull whole, hands healed, morale to 70, shared crew experience up. Costs one month's wages. |
| Refit | By fitting | From 03 |

Always show the price in life: *"Three months. You will be 34."* The world keeps moving, so a shortage or a rival may be gone when you return. Never require a lay-up. Offer it when hull, hands or morale is low.

### 3.4 Renown

Renown measures deeds people talk about. It never goes down. It has five ways up plus people. **A repeated kind of deed pays 100%, 75%, 50%, 25%, then nothing.** Grinding stops itself, and changing your life always pays.

`renown = floor((base × percent + 50) / 100)`

| Track | 10 | 20 | 25 | 35 |
| --- | --- | --- | --- | --- |
| **Trade** | Sell a hold at least three-quarters full at 20% profit | First to relieve a posted shortage | Bring a loaded ship through pirate waters | Clear 150g on one voyage |
| **Piracy** | Take a prize | Take one without firing | Take a bigger hull than yours | Take an escorted ship |
| **Privateering** | Bring in a prize under letter | Finish a commission | Beat an enemy navy ship | Beat a named enemy captain |
| **Exploration** | Recover a wreck | Survey a lighthouse coast | Find a landmark or lost ship | Chart half of one of the three waters |
| **Hunting** | Beat a pirate | Free a captured ship | Beat a pirate in a bigger hull | Bring in a pirate from 06's named cast |

People, for every captain: win a duel or agreed contest against a named captain (25), finish an officer's story (12), become a nation's ally (25), save someone in trouble (10). Coming back from a lost ship pays 20 once, on the next deed in any track. Finishing what your past set you to do first, such as three letters or two wrecks, pays 10 once.

**Great deeds** pay once each and never repeat. Each track has three, worth 60, 90 and 150. They open at 100, 300 and 450 renown.

| Track | 60 | 90 | 150 |
| --- | --- | --- | --- |
| Trade | Break a famine | Fill a merchantman and get her home | Beat the great rival merchant to the season's cargo |
| Piracy | Rob a ship inside a guarded harbour | Take a treasure ship | Make a nation sue for your peace |
| Privateering | Break a blockade | Capture a frigate | Defeat the enemy's best captain |
| Exploration | Find the lost expedition | Thread the great reef | Finish the sea's chart |
| Hunting | Free a harbour from its raider | Take a pirate lord's lieutenant | Bring down the pirate lord |

Edge cases:

- One event scores one track deed, the best that fits, plus at most one people deed.
- A deed counts when finished: cargo sold, prize claimed, ship brought in. Not when started.
- Beating a hull two classes smaller, or a ship you released within a year, scores nothing.
- Smuggling uses the trade column and earns infamy.
- Each named person counts once per kind of deed. Renown stops at 1,000. Attacks you arranged do not count as rescues.
- If two deeds land together, score the larger first.

**Can several lives reach Legend?** By arithmetic, yes. A track's repeatable deeds total 227. Its great deeds add 300. People, the comeback, the first aim and the last voyage add up to 252. One pure life therefore tops out at 779, and Legend needs 600, about 77% of it. Two half-lives also work. Whether the tracks take equal effort is unknown, and is this section's main tuning job.

**Titles** open doors. They never lock hulls or sell power.

| Title | Opens |
| --- | --- |
| Unknown, 0 | Everything needed to buy a brig |
| Captain, 100 | The first great deeds, renown seekers notice you, a named officer may ask to join |
| Feared, 300 | Second great deeds, governors receive you, rival captains plan around you, weaker crews may strike sooner ([01](01-naval-combat.md) decides) |
| Legend, 600 | The best endings, songs about your real deeds, old enemies come for one last meeting |

The third great deed opens at 450, so a pure life can use it to reach 600.

**Built in CA-6.** The third title reads Trusted for a trader, Renowned for an explorer and Feared for everyone else. These deeds wait for the steps that bring their events, and the game never offers them as something to try: a named enemy captain, a pirate from 06's cast, a duel or contest, and every great deed except breaking a blockade and finishing the chart. What the titles open beyond the first great deed also waits for those steps. So far, strangers greet a known captain by their best deed. A successor starts with a quarter of the old captain's renown, at most 150.

**Infamy** belongs to [06](06-world-people.md). It records crimes and draws hunters. Robbing a ship can raise both. Renown changes how people greet you. Infamy changes who is waiting. Show them as two separate lines and never combine them. A Legend with no crimes and a Legend wanted in every port get different endings.

### 3.5 Losing a ship

P2 stands: the ship, its cargo and the gold aboard go. Captain, surviving officers, renown and banked gold stay. The time depends on what happened.

| What happened | Who decides next | Time lost | Also |
| --- | --- | --- | --- |
| Struck to a trader or privateer | They ransom you | 4 months | Ransom = 20% of banked gold, at most 60g. Under 25g banked, no ransom and 2 extra months. |
| Struck to a pirate | They strip you and put you ashore | 6 months | You know their name. They remember yours. |
| Sunk | Picked up by a passing ship | 8 months | The wreck stays on the map with up to a quarter of the cargo |
| Wrecked on rocks | You walk ashore | 6 months | The same wreck rule |
| Taken by a hostile nation | A court | 12 months, or 3 if you pay 25% of banked gold (at least 40g) | That nation's infamy case closes, if 06 agrees |
| Crew turns you out | They leave you in port | 3 months | Lowest-loyalty officers may go with them ([04](04-crew.md)) |

Striking costs less than sinking, so surrender has a point. The exception is a nation with a warrant for you. Then running, or going down fighting, is a real question.

**Banking.** Any friendly port in home waters holds your strongbox. Money is safe there and can be drawn at any other home-waters port. One button: "Bank all but 40g". No interest and no fee. Loot from pirate waters has to come home first.

**Getting back.** After the loss scene, the player always has at least one of these in the port where they wake:

1. **Buy a hull** with banked gold.
2. **Take the harbour's worn sloop.** Hull at 60%, 8 hands, one month's stores and 20g. It costs a 60g debt. A quarter of each sale or prize goes to the debt until it is paid. No interest, no due date, no collectors.
3. **Later layer:** a friend's offer, such as a former officer lending a prize, or a season as someone's mate.

Losing the worn sloop too simply offers another one. Debt never goes above 120g. Nobody can fall below that floor, so there is no dead end. Hands lost with a ship are lost. The new hands start with half the shared experience.

**Example.** At 29 you carry 30 units of cloth in a brig, with 60g aboard and 180g banked. A pirate rakes you twice and your hands are down to nine. You strike. The brig, cloth and 60g are gone. Six months pass. You wake in Rum Harbour, three months short of 30, with Hailey, 180g, and the name of the captain who has your ship. A brig is 120g. The brig you lost is still out there, sailing under someone else's flag.

### 3.6 Death

Death is rare, warned and chosen. A captain dies in only two ways:

- **On deck.** After a grave wound in battle, the player chooses: hand the deck to the mate, strike, or stay. The button says *"Stay. A second grave wound will kill you."* It is true every time.
- **Untreated.** An already scarred captain leaves a grave wound for a month. This is today's rule, with a warning one week before.

Outside those, any defeat becomes a loss from 3.5.

**Succession.** When a captain dies, write their ending first. Then, if a mate aboard is fit, offer *"Hailey takes command."* She keeps the ship, crew, cargo, bank and debts. Her renown starts at a quarter of the old captain's, at most 150. Great deeds already done stay done. Her own age continues, so an old mate is a short career. The player can decline and start a new captain instead. If the ship was lost in the same battle, the successor goes through 3.5 first. Succession happens only on death. Otherwise retiring would be a free way to stay young.

### 3.7 Saving

- **One career, saved for you.** Autosave on docking, leaving, each new month at sea, before and after a battle, after any choice that cannot be undone, and on quitting. A save was 44 KB and took 0.5 ms in the [build evidence](evidence/build-and-saves.md) [measured].
- **Two files.** `current` is the latest moment. `harbour` is the last departure. "Continue" always loads `current`. "Return to last harbour" sits in the menu, with the date you would go back to.
- **Quitting mid-battle** returns you to the start of that battle, same seed.
- **Reloading is allowed.** A solo player may do what they like, and early builds will have bugs. The loss screen leads with "Carry on" and does not offer a reload. **Iron log**, an option at creation, has no `harbour` save to go back to. The game still keeps its hidden backup of `current` in case the file is damaged.
- Keep an old-version save under its own name and say so plainly ([07](07-technical.md)).
- When a career ends, write the ending to the chronicle first, then archive the save.

### 3.8 Retirement

You can come ashore in any open port at any age, with no battle or pursuit (the existing `retirementReason` check). Before 30 the button says "Give up the sea".

**Why would anyone stop?** Three forces, none of them a timer:

- **Deeds run dry.** Easy renown is spent. What's left is dangerous.
- **The marks add up.** At 50 you need two good officers just to be who you were.
- **Someone makes an offer.** From 40, roughly every three years, a person or nation you have earned makes one: a harbourmaster's post, a share in a yard, a cottage beside an old rival. It stands for two years, then goes. Taking it changes the ending. Refusing it costs nothing else.

**The last voyage.** Before retiring, the player may name one unfinished thing: a great deed, a person, a lost ship. It has no deadline. Finishing it adds a paragraph to the ending and 40 renown. All normal risks apply.

The retirement page shows the ending's title, what you'd leave unfinished, and two buttons. No hidden score.

**How an ending is graded.** Renown picks the opening. Life picks the rest.

| Part | Decided by |
| --- | --- |
| Title and first lines | Renown tier: 0–99, 100–299, 300–599, 600+ |
| What you were | The track with most renown. Two tracks within 20% count as both. |
| How you're spoken of | Infamy, high or low |
| Who's at the table | The officer and outsider with highest regard. One enemy, if any. |
| Your house | Banked gold: under 100, 100–499, 500–1,499, 1,500+ |
| Last line | Your last voyage, your offer, or your greatest loss |

**Built in CA-7.** The question comes first. It shows the title you'd be remembered by and what you'd leave unfinished, and turning back is the default. You can name one last voyage at a time: an officer's unfinished story, your own lost ship, a pirate you have sighted, or a nation's patent. It pays 40 renown once in a career. If its target is lost, the game says so and you can name another. The house is graded on purse and bank together, less wages and debts, so a captain who never banked isn't called poor. **Offers, built in CA-8,** come when you dock, from a nation at +60 standing, a captain at +40 regard or a rival at −20. Each is for that port alone. Coming ashore there while it stands takes it, and the offer replaces the friend or enemy in the ending, so a finished last voyage still gets the last line. Endings by death wait for CA-9, and the chronicle for CA-10.

First build: 4 openings × 2 reputations, 5 track lines, 4 house lines, 6 people lines. About 25 short pieces. Every line must point to something that happened.

Seven complete examples:

> **The Letter Carrier** · Unknown, 24, trader
> You sold the sloop to a girl with a good eye for weather, and told her about the shallows off Moon Key. Four years is not a long time at sea. You were paid for every letter you carried. Hailey writes sometimes. You keep meaning to go.

> **Captain of the *Constance*** · Captain, 38, trader, comfortable
> Three harbours knew your topsails, and two of them owed you money. You bought the house with the blue door, close enough to hear the yard bell. When cloth runs short, they still send someone to ask you who has it.

> **The One Who Struck** · Captain, 33, retired after a loss
> You lost the brig off the reef and brought every hand home. People argue about whether you should have fought on. Eleven of them drink with you every spring. They don't join in the argument.

> **A Quiet Street in a Friendly Port** · Feared, 45, pirate, high infamy, poor
> The Dutch would still hang you. The league gave you a room above the chandler's, and you never sit with your back to the door. You once took a treasure ship without firing a shot. The money lasted two winters. The story is still good.

> **The Harbour's Shield** · Feared, 49, hunter, low infamy, ally's offer taken
> They gave you a desk and a view of the bay you cleared. Young captains come in for their papers and look at your knee, then at the chart, then at you. You tell them to get upwind. It is most of what you know.

> **The Last Chart** · Legend, 47, trader and hunter, wealthy
> You found cloth for a starving town, and a rope for the man who starved it. Both are painted in the inn at Rum Harbour, badly. The names from Hailey's wreck are cut in the quay beside your mooring. On clear mornings a brig salutes as she goes out. You know her captain. You taught her to wait for the wind.

> **Name Known in Every Port** · Legend, 52, pirate, high infamy, killed on deck
> You had been told a second wound would kill you. You stayed for one more pass. The mate brought the ship home with your colours still up. Four nations toasted your death. One captain, who had chased you for eleven years, took off their hat.

### 3.9 The next captain

Two years later, same seed, same ports, a new 20-year-old with a sloop and 50g. P3 holds: no gold, ship, skill or renown carries over.

Before starting, choose who they are to the last captain: **family**, **former hand** or **no relation**. The first two let people react, for better and worse. No relation means a clean slate.

The new world carries at most five visible things:

1. **The old captain.** Retired at home and worth visiting, or a name on the quay. They give one true lead.
2. **Their last ship**, if it survived, sailing under the highest-regard officer.
3. **One friend and one enemy.** If you claim the connection, they start at +15 and −15 regard.
4. **One place that changed:** a carved quay, a cleared harbour, a wreck with your old cargo in it.
5. **A nation's memory:** one remark from a harbourmaster about your old captain. Standing itself starts at zero.

Store a small chronicle file, separate from the save: seed, names, dates, title, tracks, ending, those five items, and the five best deeds. A new map can still show the chronicle, without its world effects.

### 3.10 A worked career

Designed by hand, not played. Same numbers as the picture below.

| Age | What happened | Renown |
| --- | --- | --- |
| 20 | Hailey's wreck 10, first full hold 10 | 20 |
| 21 | Relieves a shortage 20. Beats the first pirate, 10 for the pirate and 25 for a named duel. Second hold 8, Hailey's story 12, second wreck 8. **Buys the brig.** | 103, **Captain** |
| 23–25 | Pirate waters 25, a 150g voyage 35, English ally 25, second shortage 15 | 203 |
| 26–27 | Breaks a famine 60, pirate waters again 19, another named duel 19, second pirate 8 | 309, **Feared** |
| 29 | Strikes to a pirate. Loses the brig and six months. | 309 |
| 30–33 | Back at sea 20. Turns hunter: bigger pirate 25, frees a ship 20, named pirate 35 and duel 13 | 422 |
| 35–38 | Takes the pirate lord's lieutenant 90, big voyage 26, Dutch ally 19 | 557 |
| 40–41 | Bad knee. Second named pirate 26 and duel 6. Frees another ship 15. | 604, **Legend** |
| 43–47 | An officer's story 9, half a chart 35, then an offer from the English | 648, comes ashore |

![Renown against age for the worked career, with the loss at 29 and Legend at 41](sketches/05-career-arc.svg)

### 3.11 The first 90 minutes

The promise: *you see a brig in minute four, and you sail her before you stop playing.*

Every new player's first career uses one fixed, tested chart. Hailey, Moon Key and the wreck exist today on seed 42, where the wreck took 52 to 54 ticks to reach [measured]. The new map will move them, so rebuild the bay by its properties: a wreck about 6 days from home, a first port under 3 weeks, and open water between.

| Minutes | Beat | What the player does | What they should feel |
| --- | --- | --- | --- |
| 0–3 | **Begin a career** | One highlighted title choice. Pick a face, a name and one of three pasts. No attribute sheet. | This one's mine |
| 3–8 | **The quay** | Four things: a letter worth 11g, Hailey, a brig at her mooring, and "Set sail". You can walk aboard the *Constance*. 120g. You have 50g. | I want that |
| 8–14 | **The wreck** | Hailey thinks it's her old ship. Spend 6g to drink to her crew first, or just take the box. Both open it for 12g. Only one gets the names. | That mattered, or did I miss something? |
| 14–20 | **Paid** | Dock at Rum Harbour. 11g. If you have the names, Hailey asks where they should go. | Small, real progress |
| 20–32 | **Cargo** | Buy cloth or rum cheap, sell it dear. A loaded trader passes. You can rob it, hail it or let it go. | I could be either |
| 32–44 | **The first pirate** | Your hold is worth something now. A sloop turns to cut you off. Pay, run or fight. | They want what I have |
| 44–50 | **After** | Repair. Tend the hurt. Hailey learns her first skill. The pirate has a name and a price on it. | We came through that |
| 50–70 | **Your own way** | Three leads on the board: a shortage, a bounty, a fat merchant. Each pays about a third of what's missing. | How do I want to do this? |
| 70–82 | **Buying the brig** | Pay. A month to fit out. Name her. Sail her out past the sloop. | Finally |
| 82–90 | **Captain** | The first pirate sees you coming and turns away. The chart shows pirate waters. At 100 renown the title Captain lands here, or on the next voyage. Autosave. | What's over there? |

![Schematic of the opening bay in the order a new captain meets it](sketches/05-opening-bay.svg)

**Hailey's choice, exactly.** On the quay, before the wreck: *"There's a wreck a week east. I think I know her. If it's them, I'd like to drink to them before we go."*

- **Buy the rum (6g).** Purse 44g, then 56g after the box. She finds the names. Regard rises, her story moves on. The button shows "50g → 44g".
- **"We need the gold."** Purse 62g after the box. *"We got the money. I still don't know who was aboard."* Her story can continue later at a different wreck.

Before opening the box without the toast, warn once. Never call one answer right. The favour reward in `recruit.go`, `salvage` in `wreck.go` and the scenes in `homecoming.go` already carry most of this.

**The first pirate, exactly.** Real rules with chosen conditions. A sloop with 10 hands and the lowest captain skill, met in open water, in steady wind, with the player upwind. Trigger it on the first leg after minute 25 with cargo worth 15g or more. The latest is the third such leg. The game pauses at the first hostile turn.

- **Pay:** half the cargo. They leave. The name goes on the bounty board.
- **Run:** a normal chase. Escaping is a win and Hailey says so.
- **Fight:** the first duel. If you win, the prize and bounty are about 28g.
- **Lose:** this one captain only robs you. They take the cargo and up to 10g and leave the ship. Say why: *"Not worth the powder."* This protection is used once.

**The money.** Illustrative path for a newcomer, wages and stores included. It uses today's 11g letter. [03](03-economy-ships.md) tests a formula nearer 8g, so rerun this table once 03 settles.

| Months | In | Out | Purse |
| --- | --- | --- | --- |
| Start | | | 50 |
| 1 | Box 12, letter 11 | Rum 6, company 5 | 62 |
| 2–4 | Two cargo runs 22, letter 9 | Company 15 | 78 |
| 5 | Prize and bounty 28 | Repairs 8, company 5 | 93 |
| 6–9 | Shortage 24, cargo 22 | Two hands 8, company 20 | 111 |
| 10–14 | Second bounty 30, cargo or prizes 40 | Company 28 | 153 |
| 15 | | Brig 120, two hands 8 | 25, and 16 hands |

That is about 7g a month after hiring, slightly under the foundation's 8–12g. Fifteen months is 15 minutes of calendar at normal speed. The other hour is fights, ports and decisions. If the player is still short at minute 70, the board always offers one lead worth at least a third of the gap. No gifts, no loans.

**Cutting the interface.** Hide systems until something makes them matter. Keep one stable "More" button that lists everything, for returning players.

| When | Dock rows | Sea controls | New |
| --- | --- | --- | --- |
| First quay | 4: Letter, Hailey, Brig, Set sail | Steer, sail, chart, crew, hand over helm, pause, use | – |
| After first pay | 5: + Market | + Speed up | Prices |
| First sail sighted | 5 | + Hail | Contact |
| First damage or wound | 6: + Shipyard, which now holds the brig | Same | Repairs, healing |
| Short of hands, or 90g | 6: Crew replaces the letter row when none is open | Same | Hiring |
| First bounty | 6: Board gathers letters, bounties and rumours | Same | Leads |
| Brig bought | Full list | Full list | Posts, fittings, strongbox |

Limits for the first hour: **no more than 6 dock rows, 8 sea buttons and 1 new system per port visit.** The sailing bar keeps its slots, so buttons never move under the pointer. Wages and stores are charged from month one, as one line. Crew stays on the sailing bar from the start, because its empty slot left players unsure how to manage their crew at sea. Its screen shows posts and morale. Elsewhere, do not mention crew posts, flags, contraband, sloop dispatch, morale numbers or attributes before the brig.

## 4. Sketches

The first quay:

```text
┌──────────────────────────────────────────────────────────┐
│ MOON KEY                         March 1690 · Age 20     │
│                                                          │
│  ▸ A letter for Rum Harbour              +11g  [Take it] │
│  ▸ Hailey wants a word               "It's that wreck."  │
│  ▸ The brig Constance            120g · you have 50g     │
│     ▓▓▓▓▓▓▓▓░░░░░░░░░░░░          [Go aboard]            │
│  ▸ Set sail                                              │
│                                                          │
│  50g      Hold 0/20      Stores: 4 months        [More]  │
└──────────────────────────────────────────────────────────┘
```

Turning forty:

```text
┌──────────────────────────────────────────────────────────┐
│  [face 2] → [face 3]          FORTY                      │
│  Hailey found a bottle. The cook found a cake, of sorts. │
│                                                          │
│  Twenty years have taught you    And taken something     │
│   ( ) To teach                    ( ) The knee, from the │
│       Officers learn faster           boarding in '05    │
│   ( ) To keep calm                ( ) Your eyes, from    │
│       Hard months hurt less           years of glare     │
│                                                          │
│  The knee: an officer must lead boardings.               │
│  You have one who can: Ana Bell.            [That's me]  │
└──────────────────────────────────────────────────────────┘
```

After striking:

```text
┌──────────────────────────────────────────────────────────┐
│  YOU STRUCK YOUR COLOURS          June 1699 → Dec 1699   │
│  They kept the Constance. They let you keep your boots.  │
│                                                          │
│  Lost   the brig · 30 cloth · 60g aboard · 6 months      │
│  Kept   Hailey · Ana Bell · 180g ashore · your name      │
│                                                          │
│  In the yard at Rum Harbour:                             │
│   ▸ A brig, the Patience                          120g   │
│   ▸ A worn sloop            nothing now, 60g as you earn │
│                                                          │
│  Silas Crane still has your ship.          [Carry on]    │
└──────────────────────────────────────────────────────────┘
```

Coming ashore:

```text
┌──────────────────────────────────────────────────────────┐
│  COME ASHORE?                    47 · Legend · 648       │
│  You would be remembered as THE LAST CHART               │
│                                                          │
│  Offer: Harbourmaster, Moon Key   stands until June 1718 │
│                                                          │
│  Still unfinished                                        │
│   · The pirate lord                                      │
│   · Ana Bell wants a ship of her own                     │
│                                                          │
│   [One last voyage]    [Come ashore]    [Not yet]        │
└──────────────────────────────────────────────────────────┘
```

What can happen to a captain:

```text
        ┌────────────── carry on, up to 12 months older ◄──┐
        ▼                                                  │
   AT SEA ──ship lost──► strike / sunk / court ──► ashore: buy or borrow a hull
     │  │
     │  └─grave wound─► step back │ strike │ stay ─second─► dead ─► ending
     │                                                           ├─► mate takes command
     └─open port─► last voyage? ─► come ashore ─► ending ─► chronicle ─► next captain
```

## 5. How it connects

| Document | This document needs | This document gives |
| --- | --- | --- |
| [01 Combat](01-naval-combat.md) | In `BattleResult`: outcome, whether we struck or sank, captor's person ID and calling, captain wound (none, light, grave), officer wounds, both hull classes, guns fired yes/no, time spent. A pause to choose after a grave wound. | In `BattleSetup`: captain's marks and gifts, renown tier. First pirate's fixed setup. |
| [02 Drama](02-battle-drama.md) | Defeat scene ends on the captor, then hands over | Cause of loss, months about to pass, last words |
| [03 Economy](03-economy-ships.md) | Net gold per voyage, shortage relieved, hull prices, fitting months, monthly wage and stores cost, water type of each port | `Banked`, `Debt`, 25% repayment, first-session income target |
| [04 Crew](04-crew.md) | Who leads boardings, scouts, guns and heals. Which officers stay after a loss. Story finished event. | Captain and officer ages, months passed, halved hand experience after loss, Hailey's opening |
| [06 World](06-world-people.md) | Standing, regard, infamy, letters and postings, who witnessed a deed, named captains and what becomes of a taken ship | `Deed` events, `passMonths`, renown and title, five legacy items, the first pirate's role |
| [07 Technical](07-technical.md) | Fixed first chart, autosave in browser and desktop, save version | Fields below |

```go
type Career struct {
    BornMonth   int            // -240: aged 20 at month 0
    Deeds       []Deed         // Kind, Tick, TargetID, Renown
    Gifts, Marks []int
    Banked, Debt int
    Losses      []Loss         // Cause, Tick, Ship, CaptorID
    Offer       RetirementOffer
    LastVoyage  int            // deed kind or person; 0 is none
}
```

Compute age, renown and title from these. Do not store them twice.

Settled with 06 when the plan was merged (see [rulings](README.md#rulings-on-clashes)). The original points were:

- Its eight named people include no pirate lord and no great merchant rival. The 150-point trade and hunting deeds each need one. Add them late, or let The Gannet fill a role.
- The first pirate is a small named part, not one of the eight. "Silas Crane" is a working name.
- 06 allows the next career one anecdote and resets every advantage. This document asks for slightly more: one friend, one enemy and a small national memory. If that is too much, keep all five items as sights and stories with no numbers.

## 6. Build slices

Combat comes first (P5). CA-1 and CA-2 can be built beside it. Run `make` and `make test` for all.

| ID and goal | Scope and likely files | A script checks | A person should notice | Stop rule | Needs |
| --- | --- | --- | --- | --- | --- |
| **CA-1 The captain ages** | Date helper, all labels in 3.1, start at 20, birthdays, face switches. `internal/economy/clock.go`, `character.go`, `portrait.go`, `helm.go`, `hud.go`, `captains_log.go`, `passage_*.go`, `expedition.go` | Month 12 is age 21. No `HH:MM` or `/h` on screen. Same seed gives the same world as before. Officers' faces stay put across birthdays. | Dates make sense without thinking | If testers think months are too fast to believe, stop and revisit P1 | – |
| **CA-2 A quieter first quay** | Four-row quay, reveal rules, one title choice, short creator, Hailey's choice. `splash.go`, `guide.go`, `creator.go`, `dock_ui.go`, `action_bar.go`, `wreck.go`, `homecoming.go` | Row and button limits hold on a scripted path. Both choices give 56g and 62g. Every hidden page is reachable from More. Keyboard only works. | Knowing what to do without a tour | Fewer than 3 of 5 can say why Hailey cares: rewrite the scene before adding more | – |
| **CA-3 Never lose a career to a crash** | Autosave, `harbour`, Continue. `voyage_save.go`, `voyage_menu.go`, `splash.go` | Kill the process at each save point and reload the same state. A failed write keeps the old file. | Nothing at all | Any lost career: stop other work | 07 |
| **CA-4 Losing the ship** | Loss table, `passMonths`, strongbox, worn sloop, debt. New `loss.go`. `hull.go`, `main.go`, `home_port.go` | Every cause ends in a port with a working ship on offer, from 0g, after three losses in a row, over 200 seeds. A skipped year equals a stepped year. No meals charged. | "I want my ship back" | 2 of 5 reload or quit after a loss: shorten it and return more | CA-1, CA-3, first 01 result |
| **CA-5 The brig at last** | First pirate, purse bar, three leads, buying and naming scene, first retreat. `guide.go`, `dock_ui.go`, `voyage_menu.go` | Three bot styles can afford the brig between months 8 and 24. The pirate always meets its trigger limits. The soft loss happens once. | Pride in the new ship | Fewer than 3 of 5 want the brig before minute 20: fix the wish before the income | CA-2, CA-4, 01, brig in 03 |
| **CA-6 A name for yourself** | `Deed` list, renown, titles, career page. New `renown.go`. Replaces `career.go` goals. | Tables add up. Fifth repeat pays 0. One event never scores twice after reload. | They name a deed, not a number | Testers grind or ask "what gives points?": show fewer numbers | CA-1, events from 03 and 06 |
| **CA-7 Coming ashore** | Retirement page, 25 text pieces, last voyage. `retirement.go`, new `endings.go` | Every combination yields a complete ending with no unfilled names. Every claim matches a stored event. | They read it aloud or screenshot it | Fewer than 3 of 5 finish reading: cut the length by half | CA-6 |
| **CA-8 Growing old** | Decade scenes, gifts, marks, offers, season lay-up, limit at 65 | Each mark is cancelled by its officer. No mark blocks sailing or trade. Four scenes at most. | Reliance on an officer they like | Testers call marks punishment: keep gifts and faces, drop marks | CA-1, CA-7, 04 roles |
| **CA-9 Death and the mate** | Grave wound choice, succession ending first. `succession.go`, `wounds.go` | No death without a logged warning and choice | "I knew, and I stayed" | Any tester says the death was unfair | CA-4, CA-7 |
| **CA-10 The sea remembers** | Chronicle file, five carried items, relation choice. New `chronicle.go` | No gold, ship or renown carries over. A damaged chronicle never blocks a new career. | They look for their old captain | Under 2 of 5 notice anything: keep the old ship, cut the rest | CA-7, 06 people |

Split CA-1 (labels, then ages), CA-4 (`passMonths` and bank, then loss) and CA-5 (pirate, then purchase) into two pull requests each. Build great deeds one at a time inside other documents' slices. A track without its great deeds is fine for months.

**If time runs short, cut in this order:** retirement offers, relation choice, gifts, great deeds worth 90, Iron log. Keep ages, the loss table, the brig scene and written endings.

### Playtest protocol

Five people who have never played. One at a time, same build, same first chart, own machine or 1280×800. At least two who rarely play strategy games. Ask before recording. One observer, silent. These are warnings from a small group, not statistics. After a major change, use five new people.

**Part A · The first session, 90 minutes.** After CA-5. Say only: *"Play as you would at home. Stop whenever you like. Think aloud if that's comfortable."* At 90 seconds stuck, ask what they're looking for. After 30 more, give one hint and mark that step assisted. At the end ask: *What happened? Who do you remember? What do you want next?* Do not name Hailey or the brig first.

| Signal | Pass |
| --- | --- |
| Under way with a goal they can say, unaided, by minute 10 | 4 of 5 |
| Mentions wanting the brig, unprompted, by minute 20 | 3 of 5 |
| Names Hailey, or describes her, with a consequence of their choice | 3 of 5 |
| Before answering the pirate, can say two of their options and a cost | 4 of 5 |
| Buys the brig between minutes 50 and 90 | 3 of 5 |
| Never opens a screen and says some version of "what is all this?" | 4 of 5 |
| Chooses to continue when told they may stop, or asks to keep the save | 3 of 5 |

**Part B · A later life, 60 minutes, another day.** After CA-8. Same people. Give them a prepared career: age 39, 540 renown, a brig, 200g banked, two officers, and a one-page summary of their life. Start one strong pirate on their route. If they win or avoid it, show the loss scene separately at the end and record it as staged.

| Signal | Pass |
| --- | --- |
| After losing the ship, carries on rather than reloading or quitting (staged loss: would carry on, and can say what they'd do next) | 4 of 5 |
| Can say what was lost and what was kept | 4 of 5 |
| Describes turning forty as fair, in their own words | 4 of 5 |
| Gives a reason both for and against retiring | 3 of 5 |
| Reads the ending to the end and points to something that was theirs | 4 of 5 |
| Would start another captain, and says what they'd do differently | 3 of 5 |

Fix the earliest failed row first. If the brig arrives late but people want it, adjust income. If it arrives on time and nobody cares, adjust the quay. Record minutes on the calendar and total minutes, since the career length in section 9 depends on that ratio.

## 7. Risks and what would prove us wrong

- **Nobody ever retires, because careers take too long.** The biggest risk. If most testers would stop around age 30, move the whole shape earlier: decades at 28, 34 and 40, and a sooner Legend. Don't speed up the sea.
- **A month feels false.** One duel, one crossing and suddenly it's May. If players laugh at the date, use one day as a week and slow ageing with more shore time.
- **Loss makes people quit.** Months lost may feel like nothing, or like everything. Watch whether they talk about revenge or about reloading.
- **Banking makes loss harmless.** If everyone always banks, only cargo is at risk. Then hold back the strongbox to one home port.
- **Diminishing renown feels stingy.** If a happy trader asks why their fifth full hold was worth nothing, add bigger trade deeds. Don't remove the limit.
- **Marks read as punishment.** Then ageing should be gifts, faces and offers only.
- **Hidden rows frustrate returning players.** Watch how often More is opened. Three or more times in ten minutes means the rules reveal too slowly.
- **The fixed opening wears thin.** Second careers skip it and use a new chart.

## 8. Open questions for the owner

1. **How long should one full career be?** I recommend 6 to 9 hours, with a good ending possible after about 4.
2. **Should your captain be able to die?** I recommend yes, but only by the two warned choices in 3.6.
3. **Should reloading be allowed?** I recommend yes, with an optional Iron log.
4. **When a captain dies, may the mate keep the ship and carry on?** I recommend yes, on death only.
5. **Should every new player's first career use the same opening with Hailey?** I recommend yes, and never forcing it again.

## 9. Requested changes to the foundation

1. **Say how long a career takes to play.** Twenty-five years is 300 months, so 5 hours of moving calendar at normal speed. If the calendar runs for a quarter of play, as the first-session budget assumes, that is about 20 hours. I propose adding: *"A full career should take 6 to 9 hours. About a third of its months pass ashore."* The estimate behind it: 200 months at sea, mostly at double speed or faster, is roughly 2 hours of calendar.
2. **Qualify the income line.** At 8–12g a month, a captain earns the missing 70g in six to nine months, which is under ten minutes of calendar. The 60–90 minute target only works if most of the session is off the clock and newcomers earn less. Suggest: *"8–12g a month after wages and stores for a captain who knows the routes, about 6–8g for a newcomer."*
3. **Add "30 days = 1 month, so 8 ticks = 1 day"** to Time. Passages and speeds need it.
4. **Reword P2** from "about a year" to *"up to a year, depending on how you lost it, and always with a way back to sea."* A flat year makes striking and sinking the same choice.
5. **Let the word "Feared" vary.** It suits a pirate and reads oddly for a trader or chartmaker. Keep the 300 threshold and allow *Trusted* or *Renowned* in display text.
