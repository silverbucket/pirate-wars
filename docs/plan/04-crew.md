# 04 · Crew

Working design under the [foundation](00-foundation.md). Every number is a **starting value** unless marked otherwise. Claims carry one of four labels where it matters: **read** (found in the code at `cdf1eaf`), **measured** (a script ran the game), **model** (arithmetic run outside the game) or **belief**.

The short version:

- **Hands are your muscle.** They sail, load, board and carry prizes home. Good ones take years to make and one bad afternoon to lose.
- **Officers are your people.** Up to five named posts replace today's eleven. Each officer has five levels, one choice per level, one want and one temper.
- **You learn from everything you do**, including losing.
- **Scenes come to you on deck.** They cost things gold can't buy back.
- **Name the order on the button.** Let the captain click **Appoint Hailey** beside her ship or **Hire 2 · 8g** beside the offer. Keep every choice reachable by keyboard. Reserve dedicated shortcuts for frequent actions. Show a shortcut only when the player points at or focuses that order.

## 1. What this is for

You have eighteen hands who can put a broadside into a brig in thirteen seconds. You know because you waited through the years when it took them twenty-two. Now you can afford that brig. She needs more people than you have. Half of the new ones will never have seen a gun run out. Do you sail her green, or spend a season making a crew?

Your gunner has been with you since the first ship. They're better than you deserve and they want a ship of their own. You could help. You'd lose them, and one day a sail would come over the horizon with somebody you trust under it. Or you could make a promise you don't mean to keep, and meet them anyway.

The crew must create these feelings and decisions:

| Feeling | Decision behind it | Pillar |
| --- | --- | --- |
| These are mine and they're getting good | Whom to post, which skill to take, when to risk them | 1. The next thing |
| A bigger ship is a bigger promise | Buy the hull now, or train and hire first | 1. The next thing |
| My people made that manoeuvre possible | Which edge to build. Crew widen your options at the helm and never replace steering | 2. Seamanship wins |
| They'd remember that | Keep a promise at a real cost, or break it | 4. People remember |
| We got old together | Whom to train as a successor, when to let someone go ashore | 5. Every career ends |

Crew is also where trade and raiding meet. Gold becomes hands, hands become victories, victories become better hands.

## 2. What exists today

**30 December 2026 · [Crew and menu review](evidence/menu/README.md) is playable.** Hire and train at the pier, assign a post there, and buy a requested item from a companion’s page. The crew’s speaker faces you at a warning or a hearing. Watch, repair and provisioning orders show the available choices together.

**30 December 2026 · [Crew and ship command](evidence/career-crew.md) is playable.** Choose the opening battle order in Muster. Recruit shows how many deckhands you can hire, what they cost and which jobs they can fill. Your ships shows each hull’s capacity and lets you appoint an officer to command a captured ship. The helm shows days of food. The merchant and galley count the hands aboard every prize, including those sent to port.

All **read** in the code at `cdf1eaf` unless marked. CR-2 has since replaced the rows marked *done*. The code now lives in `posts.go`, `crew_screen.go`, `crew_sheet.go`, `ashore.go` and `crew_migrate.go`.

| Code | What it does | Verdict |
| --- | --- | --- |
| `company.go` · `shipCompany`, `officer` | One first officer (Navigator or Quartermaster) plus any number of companions. Hands are a count, with wounded and sick counts. | Keep the people, IDs, portraits and collective hands. Drop the first officer as a separate kind. *Done.* |
| `company.go` · `duties`, `specialist.go` · `specialistDuties`, `role_picker.go` · `roleHelp` | Eleven roles: helmsman, two first officer duties, eight specialists. Most change one number. | Merge to five posts. *Done.* |
| `company_menu.go` · `companyPage` | Sixteen page constants, ten entries along the company bar. | Two screens. *Done:* the crew, and one person. |
| `character.go`, `profile.go` · `attributePairs` | Eight attributes, a point every 3 XP, four pair bonuses. Two personality traits are shown and change nothing. | Remove attributes from play. *Done.* Make the first trait, called temper here, matter. |
| `profile.go` · `captainXP` | Captain XP is deliveries plus favours. Battles, trade and discovery give none. | Replace with section 3.5. |
| `watch.go`, `capstan.go` · `fullWatch`, `watchPenalty` | Eight ready hands for full speed, −8% per hand short, eighteen berths. More hands also strengthen demands and reduce boarding wounds. No hand has any experience. | Replace fixed limits with 03's hulls and 01's stations. |
| `upkeep.go`, `galley.go`, `sickbay.go` | Nightly food, pay of 1g per two hands every second day, morale 0–100, recovery after meals. | Keep. Change what refills morale. |
| `trust.go`, `pledge.go` · `payPromise` | Trust runs from pay (−5 to +3), a favour, an ambition and care. Kept and broken promises follow the officer. | Keep promises. Replace the small sum with regard on 06's −100 to 100 scale. *Done in TP-10.* The pay numbers below are still to come. |
| `ambition.go`, `recruit.go` · `helpHero` | Give one crate, then finish one of six goals. | Keep the six goals. Replace the fetch step with a scene. |
| `supper.go`, `after_watch.go`, `homecoming.go` | Three finished stories, reached through several menus. | Keep the text. Bring them on deck. |
| `helm_trial.go`, `confidence.go` | A steering contest between two officers. Fear of boarding after a scar. | Remove both as systems. *Done.* Their stories become scenes in CR-5. |
| `wounds.go`, `succession.go`, `memorial.go` | Health, a one-day treatment deadline, scars, death on a second untreated wound, a successor, a memorial. | Keep. With P1 the deadline is one career month. |
| `former.go` | A dismissed companion takes over a real merchant ship and remembers you. One at a time. | Keep and widen. This is the best thing here. |
| `training.go` · `promoteHand` | Sailing 80 points of distance lets a hand become an officer. | Keep promotion. Earn it through a scene. |
| `mutiny.go` · `answerCrew` | At morale 20 the crew stop the ship and make demands. At zero you [fight them for her](09-mutiny-fight.md). | Keep. It already does what the new scenes should do. |
| `patches/crew-events.patch` | Event engine with saved consequences and twelve scenes. | Keep the engine, reprice the scenes. |

**Measured for this document.** The [event patch](evidence/crew-events-prototype.md) applies cleanly to `cdf1eaf`, and its four engine tests pass. They cover text fit, unchanged wind and traffic, save and reload, and stray keys. I didn't rerun its bots.

**Measured by the prototype.** The bots found the real problem: ordinary letter runs spent 0% of sea time below 40 morale, with wages owed or with hull damage. Saying yes to everything earned gold at almost no cost. Turning events on broke 20 existing tests, because those tests sail without answering the card.

## 3. The design

### 3.1 The smallest version

Build this first. It should already deliver the feeling:

1. Hands with experience, filling 01's stations.
2. Five posts and one crew screen.
3. Levels 1–3 for Navigator, Gunner, Bosun and First mate.
4. Morale that wears down, and shore leave that costs money and time.
5. The event engine, the three existing stories on deck, and four new scenes.

Later layers: the Quartermaster's skills, captain lines, levels 4–5, wounds and leaving, returning rivals, ageing.

**Cut plainly:** eight attributes, health bars on the main screen, helm trials, confidence tiles, personal equipment, favour errands, watch training points, a second ship under orders, and any screen where you assign individual sailors.

### 3.2 Hands

**Numbers.** The foundation's hull table already fits a simple rule: minimum to sail, plus one per gun, plus a deck party. 01 owns the stations. This is what they need.

![Hands needed at sails, guns and deck on each hull](sketches/04-hands-by-hull.svg)

| Hull | Sails | Guns | Deck at full | Full | Officer posts |
| --- | ---: | ---: | ---: | ---: | ---: |
| Sloop | 8 | 6 | 6 | 20 | 3 |
| Merchantman | 14 | 8 | 13 | 35 | 4 |
| Brig | 16 | 12 | 17 | 45 | 4 |
| Frigate | 35 | 24 | 31 | 90 | 5 |

A new captain has 12 hands at 25 experience. Four of them can work six guns.

What more hands buy:

| Where | Rule |
| --- | --- |
| Sailing | Full speed and turn at the sail minimum. Below it, use 01's `a = sail hands / minimum` on the chart too. |
| Gunnery | 01's `g = gun hands / total guns`. Four of six takes half as long again. |
| Boarding | Everyone on deck attacks. |
| Repairs | Up to four hands work at once. They come off another job. |
| Staying power | Losses come out of the largest group, so spare deck hands protect your rate of fire. |
| Prizes | 03 asks for the captured hull's full sail minimum while your own ship keeps hers. A brig takes 16, so no sloop can send one home. A brig with 32 ready can. |
| Demands | Ready hands still decide whether a trader yields. 06 owns the test. |

Hands never buy gun damage or hull strength.

**Experience.** One number from 0 to 100 for the whole crew.

- Sailing: +1 a month at sea, up to 40. Sailing alone never makes a fighting crew.
- Fighting: +4 for a victory, +3 for a defeat or an escape after shots were exchanged.
- Hiring dilutes it: `(hands × experience + recruits × 10) / total`. Round only for display.
- Losses leave the average alone. You feel them when you replace people.

| Experience | Name shown | Loading and boarding factor | Accuracy |
| --- | --- | --- | --- |
| 0–24 | Green | .92 to .95 | −.01 |
| 25–54 | Able | .955 to .995 | 0 |
| 55–79 | Seasoned | .997 to 1.03 | 0 |
| 80–100 | Veteran | 1.03 to 1.06 | +.01 |

The factor is `0.92 + 0.0014 × experience`. The names never change it.

**Where they come from.**

- *Port.* Each port has 4–12 hands looking for work, refilled over two months. They cost 4g each and arrive at 10 experience. At infamy 40 the pool halves.
- *A beaten crew.* After a victory, up to a fifth of the fit survivors will join if your morale is above 40 and you didn't fire after they struck. They arrive at 30 experience for free, and they eat and draw pay.
- *Scenes.* Rarely, one or two.

**Wages and food.** 03 owns the rates. It and 05 split today's two-month bill into months: 12 hands cost 3g pay and 2g food. This document owns what happens when you don't pay.

**Losses.** 01 wounds hands. After the battle one in four of the wounded dies, using seeded rounding. The rest recover at 2 a month or a quarter of the sick list, whichever is larger. Being without them for two months is the main cost of a careless win.

### 3.3 Morale

Morale needs to be under pressure, or no scene can use it. The old game refilled it on every payday. The new rule is simple: **life at sea wears people down and pay only slows it**.

| Event | Morale |
| --- | ---: |
| Each month | −4 |
| Paid in full, each month | +2 |
| Missed payday, or a month with too little food | −8 each |
| Victory / defeat | +8 / −8 |
| Each death in a battle | −2, at most −10 |
| Sharing a prize | +8 |
| Shore leave | +15 |

**Shore leave** costs 1g per two hands and 56 ticks, about a week of the career. It's available once every three months, in any port that lets you in. It's the short version of 05's three-month lay-up, which raises morale to 70 and gives +5 experience, up to 40.

| Morale | State | Effect |
| --- | --- | --- |
| 80–100 | Keen | Beaten sailors join you at twice the rate |
| 40–79 | Steady | None |
| 20–39 | Sullen | 10% slower on the chart. Your First mate warns you. Hands leave in port, one in ten a month |
| Under 20 | Hearing | Work stops. Today's mutiny meeting opens |

At zero, today's voyage ends. That's wrong for a career. Instead the hands force you into the nearest port and all but your sail minimum leave. They seize the ship only if an officer aboard is at −50 regard or below **and** has already warned you. That is the row "Crew turns you out" in 05's loss table. The officer goes with them.

01 starts battle resolve from morale, so a sullen crew also breaks sooner.

**Model.** I ran 300 seeded careers of 30 years for each of three livelihoods, with 12–16 hands, using these rates and today's two-month payday (the same +2 a month on average, with 4% of paydays missed). A bot that never gave leave spent 68% (trader), 48% (mixed) and 15% (raider) of its months below 40. One that gave leave whenever morale fell below 40 kept that to 1–3%, at about 12g, 8g and 3g a year. That says neglect hurts and care is affordable. It doesn't say the choice is interesting. If players just press the button every fourth month, raise the time cost before the price.

### 3.4 Officers

**Five posts.** Each owns a moment you can see.

| Post | Takes over from | Base effect at any level | You notice it when |
| --- | --- | --- | --- |
| **Navigator** | Helmsman, Navigator, Lookout | Steers plotted routes and avoids land. Sees 2 tiles farther | You choose a course or spot a sail first |
| **Gunner** | Master gunner | +.02 loading | A side comes ready before theirs |
| **Bosun** | Boatswain, Carpenter | Mends 10 hull or sails with a kit each month at sea | You limp home and arrive whole |
| **First mate** | First mate, Master-at-arms | Leads boarders. Hands gain one extra experience from each battle. Takes over if you fall | You step onto another deck |
| **Quartermaster** | Quartermaster, Cook, Surgeon | Orders food for the passage. Pays from the purse. Treats wounds safely | Money, bread and blood stop being your problem |

Quartermaster absorbs the surgeon because both jobs are about keeping people going, and because a post that only matters after a bad fight leaves its officer with nothing to do. See question 1.

An empty post costs you its benefit and nothing else. Without a Navigator, today's green-hands rule still holds a heading. A sloop has three places for five jobs, so somebody useful is always ashore. That's deliberate.

**People first, posts second.** `AGENTS.md` keeps heroes independent of assignments. One rule does all of it:

> When officers gain a level, they learn a skill from the post they hold **that day**. Skills work only while they hold that post. They never forget one.

So your old navigator can become a mate at level 3, serve at base strength, and learn a mate's skill at level 4. There's no retraining screen. Posts can change at sea outside battle.

**Hiring.** Ports offer one officer at a time. Price is 12g × level. Level 1 only at first, level 2 from 100 renown and level 3 from 300. An officer picks their first skill when you first give them a post. Recruit ages change from today's 18–80 to 18–45, as 05 asks, so there's a career ahead of them.

**Levels.** Officers earn 1 XP a month at sea in a post, 1 more in a month when the post did real work, 4 for a victory and 3 for another battle. A finished ambition gives 20.

| Level | Total XP | Model, median month: raider / mixed / trader |
| ---: | ---: | --- |
| 2 | 12 | 5 / 6 / 7 |
| 3 | 40 | 15 / 19 / 23 |
| 4 | 100 | 37 / 48 / 56 |
| 5 | 200 | 74 / 95 / 112 |

The second skill lands within the first ten minutes of sailing. Level 5 takes six to nine career years, so losing one hurts.

**The skill tree.** At each level choose left or right. Numbers add to 01's factors, which stay inside its caps (load, speed and boarding ±15%, accuracy ±.05). The strongest possible stack here lands exactly on those caps (1.06 + .02 + .04 + .03 = 1.15 for loading), so fittings help captains who haven't trained everyone. Everything else changes a rule you can see. Build levels 1–3 first.

**Navigator**

| Level | Left | Right |
| --- | --- | --- |
| 1 | **Wind reader.** +.03 speed within 75° of the wind | **Sharp eyes.** See ships 3 tiles farther |
| 2 | **Clean tack.** Lose half as much way in a turn | **Reads the pennant.** Know calling and load as soon as a sail is in sight |
| 3 | **Shoal pilot.** At half sail, shallows treat you as one hull smaller | **Weather nose.** Squall warning at 24 tiles instead of 12, half the damage |
| 4 | **Weather side.** When you start the fight, begin up to 2 L nearer to windward | **Long legs.** Plotted passages 5% faster |
| 5 | **Hold her there.** Once a battle, no-go angle 6° narrower for 20 s | **Knows their road.** A ship in sight shows where it's bound |

**Gunner**

| Level | Left | Right |
| --- | --- | --- |
| 1 | **Quick hands.** +.04 loading | **Steady aim.** +.03 accuracy |
| 2 | **Swab and switch.** Changing the load keeps half your progress | **Level deck.** Penalty for firing after a turn falls from .15 to .08 |
| 3 | **Long chain.** Chain reaches 5 L, at .20 | **Deep grape.** Grape reaches 3 L, at .45 |
| 4 | **Down the length.** Stern rake ×2.0 instead of ×1.8 | **Short crews.** A gun needs three quarters of a hand |
| 5 | **Now.** Once a battle, finish loading one side at once | **Double shot.** Once a battle at 2 L or less, hull damage ×1.5, then that side takes twice as long to load |

**Bosun**

| Level | Left | Right |
| --- | --- | --- |
| 1 | **Good seams.** Monthly mending 15 instead of 10 | **Tight shrouds.** Sails count as 10 points better for speed |
| 2 | **Damage party.** Battle repairs need 9 work instead of 12 | **Quay friends.** Port repairs 15% cheaper |
| 3 | **Fast aloft.** Hands change station in 2 s instead of 3 | **Stout keel.** Half the shoal damage and time aground |
| 4 | **Short watch.** Sails need 15% fewer hands, rounded up | **Spare canvas.** A battle kit restores 20 sails instead of 15 |
| 5 | **Not tonight.** Once a year, hull damage that would sink you stops at 5 | **Jury rig.** Sails never count as less than 35 |

**First mate**

| Level | Left | Right |
| --- | --- | --- |
| 1 | **Cutlass drill.** +.04 boarding | **Patient teacher.** Sailing teaches hands up to 55 instead of 40 |
| 2 | **Hold the rail.** Hands off the deck party defend at .5 instead of .35 | **Cut clean.** Cutting free costs 5 resolve instead of 10 |
| 3 | **First over.** One extra enemy wounded in the first exchange | **New blood.** Recruits join at 20 experience instead of 10 |
| 4 | **Long hooks.** Grapple at 1.5 L instead of 1.15 | **Prize hand.** Prize crews are a quarter smaller |
| 5 | **They know that face.** Enemies at 25 resolve or less strike when grappled | **Old guard.** Hiring can't dilute experience below 50 |

**Quartermaster**

| Level | Left | Right |
| --- | --- | --- |
| 1 | **Long stew.** Food goes 15% further | **Clean linen.** Two more hands recover each month |
| 2 | **Keen scales.** Buy and sell 3% better | **Knows a landlord.** Shore leave at half price |
| 3 | **Quiet shelves.** A tenth of the hold escapes inspection | **Bone saw.** One in eight wounded hands dies instead of one in four |
| 4 | **Fair shares.** Sharing a prize gives +12 morale instead of +8 | **Word on the quay.** Two officers to choose from in each port |
| 5 | **The other ledger.** Once a year, a late payday costs no morale or regard | **Steady under the lamp.** Officers' wounds never leave a scar if treated |

### 3.5 The captain

You have ten levels. Level *n* needs `10 × n × (n − 1)` XP in total. Everything you do counts once:

| Deed | XP |
| --- | ---: |
| Win a battle / lose, strike or escape after shots | 6 / 4 |
| First visit to a port or first survey of a place | 4 |
| Letter or order delivered, once per destination a year | 2 |
| A port visit where your trades made at least 10g profit | 2 |
| Ride out a squall | 1 |
| Finish an officer's ambition / keep a dated promise | 5 / 3 |
| Answer a scene, whichever way | 1 |

Losing teaches. Refusing a scene teaches. Shuttling the same letter doesn't. **Model:** level 2 arrives at month 5–6, level 5 around year 4–5 and level 10 around year 19–21, for traders and raiders alike.

At each level take the next step in any line. You'll finish with nine of twelve.

| Line | 1 | 2 | 3 |
| --- | --- | --- | --- |
| **Seamanship** | +.03 speed close-hauled when you hold the wheel | Projected tracks show 9 seconds instead of 6 | No-go angle 3° narrower when you hold the wheel |
| **Gunnery** | +.03 loading | See an estimate of the enemy's loads | +.01 accuracy |
| **Command** | All morale losses 15% smaller | See a recruit's temper and ambition before you pay | +.05 boarding when you lead the party yourself |
| **Dealing** | Hiring costs 20% less | Tavern reports cover one more port | Buy and sell 3% better |

Renown (05) is what others say about you. Levels are what you can do. Neither buys the other. A new career starts at level 1.

### 3.6 Temper, ambition and regard

**Regard** is how an officer feels about you, from −100 to 100. It's the same record 06 keeps for everyone else, so nothing is converted when they leave. New officers start at 0. The screen shows a word and the last reason: "Warm. You paid for the lens."

| Your act | Regard, everyone aboard |
| --- | ---: |
| Missed monthly payday | −5 |
| Dated promise kept / broken (the person you promised) | +10 / −30 |
| Ambition finished (that person) | +25 |
| Treated their serious wound | +10 |
| Firing after a surrender | −5 |
| Passed over for a post they held | −5 |

On-time pay gives nothing. It's what they're owed.

**Temper** is today's first trait. It doubles the row that matters to them and adds one of its own.

| Temper | Cares about |
| --- | --- |
| Loyal | Promises count double, both ways |
| Greedy | Missed pay counts double. +4 when you share a prize |
| Merciful | −15 instead of −5 for cruelty. +6 when you release a crew |
| Proud | +4 for a victory, −4 for striking or running |
| Ambitious | +6 on reaching a level. Asks for a ship at level 3 instead of 4 |
| Generous | +4 for shore leave, −8 for docking pay |

At +40 an officer tells you things. They warn you about a quarrel, a debt or a bad port. At −25 they warn you once in a scene. If you're still at −25 or below in port two months later, they go.

**Ambition** has three beats, each a scene. The six existing goals carry over.

1. *The ask*, after three months aboard. They tell you what they want.
2. *The deed*. Something you do in the world, at a cost: sail out of your way, sell for less, give up a prize.
3. *The settling*. Today's homecoming scene. Then they stay, ask for a ship, or keep the promise they made themselves.

One ambition can be open per officer. Nothing expires while they're aboard, but they age.

### 3.7 Wounds, death, leaving and coming back

![How an officer can serve, leave and return](sketches/04-officer-life.svg)

**Wounds.** Keep today's health rules under the hood and show three words: *fit*, *hurt*, *in danger*. Leading a boarding party costs 30 health, as in 01. For each 10 crew points lost, every officer aboard has a 3% chance to lose 40 health. 01 rolls this as the shot lands, so 02 can show it. At 30 or below they're in danger and have one month.

| Treated by | First time | Already scarred |
| --- | --- | --- |
| A port surgeon, 5g | Saved | Saved |
| Your Quartermaster | Saved | Saved, 1 in 5 left with another scar |
| Anyone else, one ration | Saved, 1 in 3 scarred | 1 in 3 dies |
| Nobody in time | Scar | Death |

The screen always says which row you're in. A scar takes 10 health for good. After two scars they start talking about shore. Nobody dies without a last scene, and the memorial records who they were and what they were trying to finish.

**Losing the ship.** If you strike, every officer lives. If you take to the boats, 02 asks whether somebody may stay behind to hold the deck. An officer offers only at +40 regard, or +20 if Loyal. Nobody else is lost at random. A loss halves the experience of your next crew, as 05 says.

**Leaving.** Officers leave only in port and only after a warning. Reasons: broken regard, their own ship, retirement between 58 and 62, or you ask them to go.

**Coming back.** They reappear 3–12 months later as a named captain. Levels 1–3 get a sloop, 4–5 a brig. Their level becomes 01's captain skill.

| Regard on leaving | Return |
| --- | --- |
| +20 or more | Friend. Shares a real sighting once a year. Will rejoin if you ask and have room |
| −19 to +19 | Stranger with a memory. Honest business |
| −20 or less | Rival. Takes a hunter's or pirate's calling. Knows the shot you use most and loads against it |

At most two former officers sail at once, and one rival. Others wait ashore with news. This keeps 06's cast readable.

### 3.8 Scenes on deck

**Keep from the patch:** scenes as data, one price record that is shown, checked and applied, rolls made at the moment of choice and saved, least-seen first, the half-second input lock, and the rule that no scene sinks a ship.

**Change:**

- **When.** At least two months of sea time between general scenes, aiming for one every four or five. Skip crossings under 60 ticks. Never within two tiles of danger, in a chase or in a battle.
- **Order.** Consequences first, then a crew hearing, then officer stories, then general scenes.
- **Triggers.** Add *after battle*, *on arrival*, *birthday* and *months later*. Any officer can speak, not only the first.
- **Repeats.** Officer stories play once per officer. General ones wait five years. With nothing left, stay quiet. Silence is better than a repeat.
- **Results.** If nothing visible changed, write one log line and don't open a second card.
- **Time.** 240 ticks are now a month, so "six hours" means nothing. Delays are in ticks. The calendar and traffic move, the player doesn't sit and wait.

**Fixing weak prices.** The old scenes cost 3–8g and one ration. Letters gave it straight back. New rules for every scene:

1. **Gold scales.** Price = the larger of a floor and a share of the purse, capped. *Small* is 4g or 5% up to 15g. *Large* is 10g or 15% up to 60g. The player sees the final number.
2. **Every choice gives up something, and each gives up something different.** Gold, morale, regard, standing, hands, experience, hull, time or a promise.
3. **At least one choice costs something gold can't restore**: a person, a hand, regard, a closed door.
4. **Saying no costs you with the person who asked**, and is sometimes right.
5. **State what's at stake, never the odds.**
6. A script rejects any scene in which one choice is at least as good as another on every line of its expected result. The three finished stories below are gifts and skip this check.

A career has about 60–80 scene slots. With officer stories, 25 written scenes should be enough for a first career. That's a **belief**.

**The three finished stories.** Text stays. Only the way in changes.

| Story | Now appears | Choices |
| --- | --- | --- |
| Supper | At sea in the evening, regard +20, three months aboard, one ration. Once per officer | Talk alone (regard +10, become friends) or invite the watch (morale +8). A third choice keeps the ration, regard −3 |
| After the watch | At sea, ambition finished, regard +60, both 18 or older, no partner. Never repeated after an answer | Partners, close friends, or not now. No penalty for any answer |
| Homecoming | On arrival at their home port, or any open port if they have none | For themselves (+20 XP) or for the town (+5 standing). Regard +5 either way |

### 3.9 Twelve new scenes

`{officer}`, `{second}`, `{former}`, `{port}` and `{flag}` come from the voyage. Percentages are for the builder. Players see only the stake in italics.

**A hull for sale** · ambition. *Level 4, or 3 if Ambitious. Ambition finished.*
{officer} has counted the same money three nights running. "There's a hull for sale at {port}. I'm short, and I'm not asking. I'm telling you why I don't sleep."

1. *Make up the difference.* Large gold. *You lose {officer} at {port}. You'll know that ship when you see it.* They leave at +20 regard more. Within two years, if they're still afloat, they hail you and pay it back.
2. *Give me one more year.* A dated promise. *They'll hold you to the day.* In twelve months the scene returns. Pay then, or break it (−30, and they go that week).
3. *Your place is here.* Regard −20. *They won't ask twice.* 40%, at the next port: the hammock is empty and two hands went too.

**The clean copy** · ambition. *A pilot has finished the survey.*
The chart is done. Every shoal is in black. Every cove you've ever hidden in is in red. "The harbourmaster at {port} will pay for one copy. The one with the red."

1. *Sell them the red ink.* +25g, +5 {flag} standing, regard −15. *Somebody else uses those coves.* A smuggler you know is taken there within the year. If it was Low Candle, 06 records the betrayal.
2. *Print it for every quay, black only.* Small gold, regard +10. *Everyone gets the short way.* Traders and hunters both use the shoal passages from then on.
3. *It stays in my cabin.* Regard −10. *Only you will ever know.* One hidden cove appears on your chart. {officer} never asks to see it again.

**The room upstairs** · ambition. *An innkeeper's child. Their home port is short of food.*
A letter has reached {officer} two months late. "They're feeding the whole street out of our kitchen. It's written as if that's good news."

1. *Turn for {port} with what we have.* Three rations now, and a promise to dock there within two months. *The crew eats less on the way.* Morale −4. Kept: regard +15, and that port always has hands for you.
2. *Send money with the next packet.* Large gold. Regard +3. *It'll get there. Probably.* 30%: it doesn't, and nobody blames you out loud.
3. *We can't feed a street.* Regard −12. The cook burns the stew that night. Nobody complains, which is how you know.

**Four pairs of boots** · battle. *After a battle with deaths.*
Somebody has lined up the boots by the mainmast. The number is worked out from the dead. "Custom says we sell them for the families. Custom says the captain bids first."

1. *Bid high.* Large gold, morale +10. You own boots that don't fit. You wear them on Sundays.
2. *Let the hands buy them.* Morale −4. The bidding is quick and quiet. A boy gets a pair he'll have to grow into.
3. *I'll take the news home myself.* A promise to reach {port} within four months. *They'll be counting.* Kept: morale +15 and three hands join free. Broken: morale −15.

**The one who hit us** · battle. *After a boarding victory, one post empty or a place free.*
The prisoner has powder to the elbows. "Third gun, starboard side. That was me. I could do it for you."

1. *Then do it for me.* A level 2 Gunner joins. Morale −10. *Somebody aboard lost a friend to that gun.* If a gunner already serves, their regard falls by 10.
2. *Put them ashore with the rest.* The beaten captain hears of it: +10 regard with them. The hands had other plans for that gunner. Morale −4.
3. *Someone will pay for you.* +15g at the next port, −8 {flag} standing. "Thought you might," they say.

**How we tell it** · battle. *After running from a fight.*
It was a near thing and you ran. By the second bell it's a trap you laid. By the fourth you nearly had them. "Do you want it told straight?"

1. *It's a good story.* Morale +6. *Someone else was there.* 50%, in port: the other crew tells theirs, and it's shorter. Morale −8 and the laugh follows you.
2. *Tell it straight, then drill.* Morale −8, experience +4. The guns go in and out until dark.
3. *Say the Gunner lost their nerve.* Morale +6, Gunner's regard −20. They hear it from the cook. If no Gunner serves, this choice isn't offered.

**Arm's length** · ageing. *An officer turns 55.*
{officer} holds the chart at arm's length, then a little farther. "Poor light." It's noon.

1. *Say it out loud.* Small gold at the next port, regard −8. *They'll know you noticed.* The spectacles are ugly. They work.
2. *Say nothing and stand nearby.* You lose a month of training: experience −3. *You can't always stand nearby.* 35%, later: they misread a mark. Hull −12, and they know why.
3. *Have {second} read it aloud.* {second} gains 15 XP. {officer}'s regard −12. By the end of the week {second} is standing where {officer} used to.

**A bell on the door** · ageing. *Between 58 and 62.*
"I've found a house. There's a bell on the door. I keep thinking I'm meant to answer it."

1. *Go, and take this with you.* Large gold. They leave at the next port. Every later visit there: a chair, a drink and one true thing they've heard.
2. *One more year.* Regard −8 and a dated promise to let them go. 15% that the year breaks their health: they're *in danger*, with the usual month and treatments from 3.7. The choice says so before you pick it. Once treated, they leave at the next port. Otherwise they go with a level's worth of teaching left behind: every other officer gains 10 XP.
3. *Shake hands.* They leave at the next port. Regard −15, morale −6. The hands had expected you to say more.

**A grey hair** · ageing. *You turn 45, between 05's decade scenes.*
There was a bet on when you'd notice it yourself. {officer} has won it. "They're asking what happens to the ship. Not today. Just, eventually."

1. *Name {officer}.* Regard +15. Every other officer −6. They become your named heir. *The others heard.* A year later the chalk line scene can open.
2. *Whoever's still standing.* Morale +4. Every officer −3. *They'll settle it themselves.* 30%: two of them start, politely.
3. *Pay the bet and change the subject.* Small gold. It comes back at 48, with fewer jokes.

**The chalk line** · rivalry. *Two officers aboard, one passed over or a named heir.*
There's a chalk line across the gun deck. {officer} keeps to one side and {second} to the other. "We've agreed on everything except who's right."

1. *{officer} is right.* +8 with {officer}, −15 with {second}.
2. *{second} is right.* The same, the other way.
3. *Hand them both a brush.* Both −5, morale +4. *It'll wash off. It might come back.* 40%: one winter night it's settled by hand, and one of them is hurt for a month.

**The light we made up** · rivalry. *A former officer is within reach, at dusk.*
A lantern astern. Long, short, short, long. You invented that signal, and six people ever knew it. "That's {former}. They'll know we've seen it."

1. *Answer.* Heave to and meet them. *They've had time to think about what to say.* Opens a hail with their real ship. A rival names what you owe: pay it (large gold, regard +25) or fight.
2. *Put out our lights.* You lose 60 ticks running dark. Regard −5. It's the wrong answer, and you both know the signal for that too.
3. *Answer, and load both sides.* You start the battle to windward with full loads. {former}'s regard −40. Merciful and Loyal officers −15. *Word gets about.* 06 records a false signal.

**Hands on the wheel** · how a sailor becomes an officer. *After a squall or battle. Experience 50. A free place.*
When the sea came over, somebody grabbed the wheel and swore at it until it obeyed. Nobody had asked them to. Now everyone is pretending not to look at you.

1. *Ask their name.* One hand becomes a level 1 officer with 8 XP. −6 regard with whoever has served longest without a post change. The hands walk differently for a week.
2. *Reward the whole watch.* Large gold, morale +8. They drink to the wheel.
3. *Make them teach it.* Experience +5. The chance is gone. At the next port they've signed with someone who asked their name: −1 hand.

### 3.10 Worked example: buying the brig too soon

It's the fourth year. You have a sloop, 18 hands at 62 experience, a First mate and a Gunner with Quick hands. All six guns are worked and four people are on deck. Round reloads in 13.1 seconds on either side: `14 / (0.92 + 0.0014 × 62 + .06)`.

You have 170g. The brig costs 120g. Three ways to spend the rest:

| | Hands | Experience | At the guns | Reload one side |
| --- | ---: | ---: | --- | ---: |
| Sail her with who you have | 18 | 62 | 2 of 12 | 79 s |
| Hire 10, 40g | 28 | 43 | 12 of 12 | 13.5 s |
| Wait, save, and fill her with 27 | 45 | 31 | 12 of 12, 17 on deck | 13.7 s |

Option one is faster to buy and helpless after the first broadside. Option two leaves 10g, and pay for 28 comes to 7g a month before food. You must sail loaded, now. Option three is the strongest ship, and almost everyone aboard is new.

Six months later a pirate brig takes 8 hands and 2 of them die. Hiring two replacements moves experience from 43 to 41, plus 4 for the win and 1 for your First mate. That is how a crew becomes yours.

Edge cases:

- *More hands than berths after changing ships.* You must choose how many to pay off before buying. They leave with their experience, at no morale cost.
- *More officers than posts.* The hull purchase shows who has no place. They wait ashore in that port for a year.
- *One hand left.* Existing rules always leave one. 01 strikes at zero ready.
- *Captain dies with no fit First mate.* 05 decides. Today it ends the voyage.
- *Two scenes due at once.* The older consequence first, the next one no sooner than 20 ticks later.
- *An officer in a pending scene dies or leaves.* Drop it. If it was a promise, keep it: the dead are still owed, and the memorial says so.

## 4. Sketches

**The crew screen (K).** One page replaces Roster, Crew, Assignments, Gear, Memorial and Service record. It never needs scrolling on a sloop.

```text
┌ YOUR CREW ──────────────────────────── Sloop · month 41 · you're 23 ┐
│  HANDS  18 of 20   2 hurt, back in a month        Seasoned  62      │
│  Sails ████████ 8/8   Guns ██████ 6/6   Deck ██ 2                   │
│  Morale ███████░░░ 66  Steady  · last: "You shared the cloth" +8    │
│  Pay 5g in 12 days  · you have 61g     [Shore leave 9g · in port]   │
│─────────────────────────────────────────────────────────────────────│
│ [face]              [face]              [face]                      │
│ Navigator · 3       Gunner · 2 ★ PICK   First mate · 2              │
│ Warm                Uneasy              Loyal                       │
│ wants a chart of    wants a ship        teaching the boy            │
│ the outer reef                                                      │
│─────────────────────────────────────────────────────────────────────│
│ No Bosun. Nobody mends at sea.   No Quartermaster. Wounds are risky.│
└ ←→ choose   Enter open   P change post   C you   M remembered   Esc ┘
```

**A new level.** Two cards. The officer speaks, so it doesn't feel like a form.

```text
┌ GUNNER · LEVEL 2 ───────────────────────────────────────────────────┐
│ [face]  "I've had time to think about how we do this."              │
│ ┌ 1 · Swab and switch ────────┐ ┌ 2 · Level deck ─────────────────┐ │
│ │ Change the load without     │ │ Fire soon after a turn and      │ │
│ │ starting again. Keep half.  │ │ still hit something.            │ │
│ │ Round, then chain: 16s → 8s │ │ Aim after a turn −15 → −8       │ │
│ └─────────────────────────────┘ └─────────────────────────────────┘ │
│ Works only as Gunner. You can't change this later.   Esc: decide    │
└─────────────────────────────────────────────────────────────────────┘
```

**A scene.** The sea stays visible. The ship slows, the chart dims, the card rises from the rail.

```text
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
~~~~~~~~~~~~~~~~~  your ship, sails slack  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~
┌──────────────────────────────────────────────────────────────────────┐
│ [face]   ARM'S LENGTH                                  Off Moon Key  │
│          Tamsin holds the chart at arm's length, then a little       │
│          farther. "Poor light." It's noon.                           │
│                                                                      │
│  1  Say it out loud              6g in port, Tamsin's regard falls   │
│                                  They'll know you noticed.           │
│  2  Say nothing, stand nearby    Hands lose a little training        │
│                                  You can't always stand nearby.      │
│  3  Have Corin read it aloud     Corin learns, Tamsin's regard falls │
└──────────────────────────────────────────────────────────────────────┘
```

**A choice that comes back.**

```text
 A hull for sale ── "one more year" ──► promise saved: officer, day, price
        │                                         │
        │ help                          12 months │
        ▼                              ┌──────────┴──────────┐
 leaves at +20 regard                 pay                  break it
        │                              │                     │
 3–12 months                    leaves as friend      leaves at −30
        ▼                              ▼                     ▼
 a brig hails you by name       repays within 2 yrs   The light we made up
```

## 5. How it connects

**What 01 needs from here.** Names follow 01's `Ship` record. Same shape for both ships.

| Field | Range | From |
| --- | --- | --- |
| `ordinaryAboard`, `ready`, `wounded`, `sick` | 0–90 | Counts. Officers never fill a station |
| `sharedXP` | 0–100 | Experience in 3.2. Already inside the factors, so don't apply it twice |
| `modifiers.load`, `.boarding`, `.speed` | .85–1.15 | Experience, officers, captain and 03's fittings, combined once here |
| `modifiers.accuracy` | −.05–.05 | The same |
| `morale` | 0–100 | 3.3 |
| `firstMateID` | person ID | Leads boarders and succeeds you |
| `officers[]` | ID, one role, level, `skillIDs`, health | Includes the captain with their own skills |
| `afraidToBoard` | always false | The confidence system is cut. 01 can drop the field |
| `kits` | 0–3 | Stores |

Skills that change a rule, such as `clean_tack` or `long_chain`, travel as IDs. This file defines them and 01 applies them. 01 also saves which once-a-battle skills are spent.

Baseline check: a hired crew at 57 experience with no officers has every factor at 1 and an empty skill list. 01 must play well at that baseline before any skill exists.

**What 01 gives back.** `newWounded`, crew points lost, `officerWounds`, `service`, `gunsFired`, any shot fired after surrender, and the outcome. If 01 leaves `dead` at zero, this document works it out before 02 reads the roll. This document then settles deaths, experience, morale, officer wounds and XP, exactly once per battle ID.

| Document | I need | I give |
| --- | --- | --- |
| 02 Drama | The shared scene screen. The result pages before any scene of mine | Officers with post, regard and temper. `WouldStay`. The number of dead. 02's boatswain and surgeon lines go to the Bosun and Quartermaster |
| 03 Economy | Hull minimums, monthly pay and food, prize sale terms, income that carries a full crew | Trade modifiers (3% and 3%), hiring and leave costs, posts per hull. *Quay friends* replaces the 1g carpenter discount |
| 05 Career | Calendar, birthdays, loss table, the captain's gifts and marks | Your level, heir, officer deaths, who retired and where. First mate covers a bad knee, Navigator dim eyes, Gunner stiff hands, Quartermaster old fever. Stiff hands switch off your Gunnery line |
| 06 World | One regard ledger for all people. A way to give a former officer a ship and a calling. Scene deeds added to standing | `FormerOfficer`: person ID, level, skills, temper, ambition, regard, last wrong, last kindness, favourite shot |
| 07 Technical | Save version bump, deterministic streams, a test helper that answers cards | Data tables for skills and scenes, with validators |

06 currently seeds a former officer from "ten times signed trust". With one shared scale that step disappears. Use ×10 once, when moving old data across.

## 6. Build slices

Each is one or two pull requests, and playable. The numbers are thresholds to test against, not targets to defend.

**CR-1 · Hands that get better.**
*Goal:* hiring and losing hands changes how the ship behaves. *Scope:* experience, dilution, hull minimums, sail penalty, muster panel. Sloop only until 03 has a brig. *Files:* `company.go`, `boarding.go`, `recruit.go`, `upkeep.go`, `voyage_save.go`, new `hands.go`. *Checks:* dilution, factor and station tables match 3.2. Hiring then paying off never raises experience. Save and reload keep the exact value. Old saves are refused politely. *Notice:* you hesitate before replacing people. *Stop:* if four of five testers can't say what experience changed after three fights, show it in the battle strip before adding anything else. *Needs:* nothing for the panel, 01's stations for the effect. *Status:* the panel is playable in `hands.go`. The effect in battle waits for NC-4.

What building the panel settled:

- **Old voyages load at 25 experience**, instead of being refused. The foundation allows one break before 1.0, and this didn't need it.
- **Today's clash and boarding count as victories**, like the battle at the helm.
- **Breaking off from the same ship twice in a row teaches nothing.** Otherwise it could be farmed.
- **Nobody can be paid off yet,** so that part of the check has nothing to test.
- **Where people stand is no choice.** With 12 hands, guns first won 83% of 360 scripted duels between sloops, the same as sails first. Fourteen hands won 91%. So the panel shows how well the ship is crewed and what to do next, with nothing to assign.
- **Fourteen hands are a complete sloop.** Winning 180 scripted duels a row barely changed with more: 173 at 14, 177 at 20. So the panel shows spare hands when you have them and never shows their places as empty. Their real use is taking ships, in 08.
- **The panel takes its places and reload time from the battle rules.** Battles ignore the capstan, so a fitted ship still shows eight places at the sails.
- **Being short of sail hands costs more than before.** One hand short is 13% slower instead of 8%. One hand alone sails at an eighth of full speed.

**CR-2 · Five posts, one screen.**
*Goal:* fewer menus, same powers. *Scope:* map old roles to new posts, delete eight pages, remove attributes, trials and confidence from play. *Files:* `company.go`, `company_menu.go`, `specialist.go`, `role_picker.go`, `roster.go`, `helm_watch.go`, `profile.go`, `creator.go`. *Checks:* every old post maps to exactly one new one. Posts never exceed the hull. The company bar is gone. Every sheet opens from the crew screen and closes back to it. Keyboard and pointer both reach everything at the smallest window. *Notice:* you can say who does what after ten seconds. *Stop:* if delegated sailing gets worse than today, restore the old helm rule before going on. *Needs:* nothing. Do this early, because it removes code others would build on. *Status:* playable.

What building CR-2 settled:

- **Sailing by delegation didn't get worse**, so the stop rule wasn't used. [The numbers](evidence/delegated-sailing.md).
- **A fourth officer needs somewhere to go.** A sloop holds three. You can leave an officer ashore at a port and bring them back for free. CA-8 has to decide how people ashore age.
- **The crew screen opens in port too.** The owner asked for it. Favors, waiting ashore and parting ways moved onto the officer’s page, so the separate requests page is gone.
- **Old voyages load.** The foundation allows one break before 1.0, and this step didn't need it. Extra officers from an old save stay aboard without a post.
- **All officers cost 12g.** The hiring discount came from an attribute.
- **Nobody has played it yet.** The ten-second test passed with one fresh agent, which is not a person.

**CR-3 · Skills, levels 1–3.**
*Goal:* a first pick that changes how you fight. *Scope:* officer XP, the pick card, 24 skills for four posts. *Files:* new `skills.go` and `skills_data.go`, `company.go`, 01's battle files. *Checks:* each skill has a test showing play differs with and without it. Stacked factors stay inside caps for every combination. Same seed and picks give the same battle. *Notice:* after a pick you try something new in the next fight. *Stop:* run one helm script in equal ships, with and without the best build. If skills add more than 20 points to its win rate, halve them. *Needs:* CR-2, a finished duel from 01.

**CR-4 · Crew under pressure.**
*Goal:* morale you have to think about. *Scope:* 3.3, shore leave, changed hearing and zero-morale result. *Files:* `upkeep.go`, `mutiny.go`, `dock_ui.go`, `hull.go` · `checkLoss`. *Checks:* bots that ignore the crew spend 10–75% of months below 40. Bots that care stay under 10% and spend less than a fifth of net income on it. Zero morale never ends a career by itself. *Notice:* you put in somewhere because the crew needed it. *Stop:* if testers call it a chore, remove monthly wear and let only events move morale. *Needs:* 03's income.

**CR-5 · Scenes on deck.**
*Goal:* the ship has a life. *Scope:* port the engine, new triggers and price rules, supper, after the watch, homecoming, plus *Four pairs of boots*, *How we tell it*, *Hands on the wheel* and *The chalk line*. Remove their old menu paths. *Files:* `sea_event.go`, `sea_event_data.go`, `supper.go`, `after_watch.go`, `homecoming.go`, `voyage_save.go`, `input.go`. *Checks:* the patch's four tests. No scene has a dominated choice. Prices shown equal prices applied. A shared helper answers cards, and the 20 known failing tests pass with scenes **on**. Median gap between general scenes is at least two months. *Notice:* you can retell one scene the next day. *Stop:* if testers pick in under three seconds by the third scene, stop writing and fix prices. *Needs:* CR-4.

**CR-6 · A captain who learns.**
*Goal:* level from everything. *Scope:* deed table, four lines, one pick card. *Files:* `profile.go`, `career.go`, new `captain_level.go`. *Checks:* each deed pays once, across reload. A bot shuttling one letter earns no XP after the first delivery each year. Trader and raider reach level 5 within a year of each other. *Notice:* a lost battle still moves the bar. *Stop:* if one line is taken first by four of five testers, rebalance before levels 4–5. *Needs:* CR-3's card.

**CR-7 · Hurt, gone and back again.**
*Goal:* people can be lost, and return. *Scope:* wound table, warnings, leaving, friend, stranger and rival returns, *The light we made up*, *A hull for sale*, *The one who hit us*. *Files:* `wounds.go`, `succession.go`, `memorial.go`, `former.go`, `pledge.go`, 06's people files. *Checks:* no officer leaves without a warning on record or dies without a last scene. Regard is identical before and after leaving. Never more than one rival. IDs stay unique across death, departure and return. *Notice:* you say a former officer's name out loud. *Stop:* if testers reload after an officer's death more often than they sail on, make death rarer before adding more ways to die. *Needs:* CR-5, 06's named captains.

**CR-8 · Quartermaster, ambitions, ageing.**
*Goal:* the long arc. *Scope:* Quartermaster levels 1–3, three-beat ambitions, the remaining five scenes, retirement. *Checks:* every ambition can be finished from any starting port. Birthdays fire once. An heir survives reload. *Notice:* you plan for someone's replacement. *Stop:* if fewer than half of long-session testers finish one ambition, shorten the deed before writing more. *Needs:* CR-7, 05's calendar.

**CR-9 · Levels 4–5 and 25 scenes.**
Only after people have reached level 3 and wanted more. *Checks:* as CR-3 and CR-5. *Stop:* write no scene that nobody asked to see again.

**Order:** CR-2, CR-1, CR-3, CR-4, CR-5, CR-6, CR-7, CR-8, CR-9.

## 7. Risks and what would prove us wrong

| Risk | How we'd know | What to do |
| --- | --- | --- |
| Skills decide battles instead of sailing | A novice with a level 5 crew beats a good sailor with a new one in equal ships | Halve the numbers, keep the rule changes |
| Crew is another page of numbers | Testers can't name an officer after an hour | Cut skills, spend the time on scenes |
| Scenes interrupt the sailing people came for | "Not now" is said aloud, or scenes are skipped | Halve the rate, move more to arrival |
| Fifty skills are too much for one developer | CR-3 takes more than twice its estimate | Ship three posts and levels 1–3 for good |
| Morale is a tax | Shore leave is pressed without looking | Remove monthly wear |
| Big hulls are never worth their wages | Testers go back to the sloop | 03 changes income. Don't make hands cheaper by hiding costs |
| Officers die too often, or never | More than two battle deaths in a normal career, or none in ten | Change the 3% first |
| The model is wrong | Real players fight or trade at other rates | Rerun with recorded play. The model assumed a fight every 3 (raider), 6 (mixed) or 12 (trader) months, a new place every 7 and leave at 40 morale |

The strongest sign of failure would be this: people talk about their ship and their gold, and never about anybody aboard.

## 8. Open questions for the owner

1. **Do you want a separate Surgeon?** *Recommendation: no.* Five posts are easier to fill and to learn. If you miss the surgeon as a character, it's the first post to add back.
2. **Can officers die for good?** *Recommendation: yes, rarely, and always with time to save them.* I'd guess one or two in a career. Nobody has measured it.
3. **Keep romance with an officer?** *Recommendation: yes.* It's already written, it's gentle, and it gives the ending someone to come home to. One "no" closes it for good.
4. **Can your own crew take your ship?** *Recommendation: yes, but only led by an officer who has already warned you.*
5. **How often should a scene stop you?** *Recommendation: about one every five minutes of sailing*, less if testers push back.

## 9. Requested changes to the foundation

1. **Add officer posts to the hull table:** sloop 3, merchantman 4, brig 4, frigate 5. It gives bigger ships a second reason to matter, and 03 needs the number.
2. **Add the captain's level:** 1–10, one choice per level, separate from renown. The foundation mentions only officers.
3. **Say that a new captain starts with 12 hands.** Today's code, 01 and 03 all rely on it.
4. **Split "wages" clearly:** 03 owns the rate, 04 owns what paying or missing it does.
5. **Say that officers use the same regard scale and record as everyone else,** owned by 06. That prevents a second trust number from growing back.
6. **Note a tension, no change yet.** Pay and food for a full brig come to about 19g a month, and for a full frigate about 38g. 03's income table so far uses 24 hands on a merchantman and part crews above that. It should also show that a *full* fighting crew can pay its way, or say plainly that full crews are for raiders. If it can't, lower the rate, not the hands.
