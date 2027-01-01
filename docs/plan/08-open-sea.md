# 08 · The open sea

## 1. What this is for

The owner played the build of 26 December 2026 and reported three things:

- *"I haven't been able to get into a battle. I just hail ships and demand cargo."*
- *"Towns, trading, letters, boat travel, always seems to be paired between two ports. This leaves little reason to explore and run into new characters."*
- *"One pirate seems pretty low."*

All three are true in the code. This document fixes them. It serves pillars 1 and 3 of the [foundation](00-foundation.md): always want the next thing, and a sea full of people with plans. It comes before the brig, because a bigger ship needs somewhere worth sailing to.

## 2. What exists today

Measured on 26 December 2026 at `5edd65a`. Scripts, not people.

| What | Measured | Cause |
| --- | --- | --- |
| Letters go in circles | Following the harbourmaster's letters from the first quay reaches **2 ports of 16 on 12 seeds, 3 on 6 and 4 on 2** (seeds 1–20). | `updateCourier` always offers the nearest port. The nearest port to that one is usually where you came from. |
| Trade tips cover a corner | Going only to the three buyers shown at each port can never reach more than 4 ports on seed 14 and 6 on seed 5. | `postBuyers` lists the nearest three, with perfect live prices. |
| Traders shuttle | Every trader sails between the same two ports for the whole career. | `Agenda.tradeRoute` holds two towns and flips between them. |
| Most traders just give in | Of 28,385 loaded traders sampled, **26% refuse 12 ready hands, 9% refuse 13 and none refuse 14**. | `AnswerDemand` compares hands. Traders carry 7 to 13. |
| One pirate | Beat Silas Crane once and the sea has no pirates for the rest of the career. | `settlePirate` removes him. Nobody follows. |

**OS-2 is [playable](evidence/os-2-roaming.md).**

## 3. The design

All numbers are **starting values**.

### OS-1a · Captains who stand their ground

**Playable now.** Hail with **H**, then choose [Demand ship](evidence/brig-progression.md). The threat itself counts as force. The cargo demand still uses the original crew comparison. The following nerve rules remain proposals.

A trader refuses when `their hands × nerve ≥ your ready hands`. Nerve comes from the captain, who is already green, steady or able for life.

| Captain | Nerve | Refuses |
| --- | ---: | --- |
| Green | 1 | an equal or smaller crew, as today |
| Steady | 1.3 | until you have about a third more hands |
| Able | 1.75 | until you have three quarters more |

| Your ready hands | 8 | 10 | 12 | 14 | 16 | 18 | 20 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Refuse today | 95% | 62% | 26% | 0 | 0 | 0 | 0 |
| Refuse with nerve | 98% | 86% | 63% | 49% | 24% | 15% | 9% |

Hiring still pays: it turns fights into tolls. It no longer removes fights from the game.

What bends the answer, in this order. Show each reason in the hail before the demand, never as a surprise:

1. **History.** A captain with a grudge refuses at any odds (exists for former officers). One you robbed before has seen it done and yields one step sooner. One you rescued is ashamed to fight you but still counts hands.
2. **Your name.** At infamy 40 or above, treat an able captain as steady and a steady one as green. Fear is what infamy buys, and hunters are what it costs.
3. **Your ship.** Compare visible strength from [06](06-world-people.md). If yours is at least twice theirs, one step down. If your hull or sails are at 40 or below, one step up. This is where a brig starts to matter.

The steps add up and stop at green and able. The hail reads: `Able captain · Will refuse · 9 hands to your 14`. Say *why* in the second line when a step applied: `They've heard of you.`

**Demand the ship herself.** A captain who would hand over cargo will not hand over their ship. Beside *Demand cargo*, offer *Demand the ship*. Every captain refuses unless you have three times their hands and twice their visible strength. So a battle is always two keys away, at the price of the crime. It costs what force already costs, and it opens OS-1b if you win. A captain who yields the ship leaves in the boat unharmed and remembers it as a seizure.

### OS-1b · Taking a ship

**The owner's rule (D14): you can take any beaten ship, even one bigger than yours. Taking ships and building a fleet is the fun. Make it playable first and balance it later.** This replaces the first draft, which asked for both ships' full crews and an officer in command, and never let a sloop take a brig.

**Playable now.** Beating a trader adds a fourth choice, *Take the brig herself*. Beating a pirate offers the ship with the loot. Both ships then lie side by side on the water and boats carry hands between them. The page works like this:

- **One hand can sail any ship, slowly.** Speed rises from half with an empty deck to full at the hull's minimum. Damage costs at most a quarter of her speed, because her hands patch what they can.
- **She can sail straight to the nearest port.** The page names the port, the days and the yard's price before you cast off. The yard mends her when she arrives and you pay it when you collect her.
- **Or she sails in your wake.** The slowest ship sets the pace.
- **Choose your flagship** on **Y**. Use **N** or **Tab** to select a ship alongside, then **C** or **Make flagship**. Pay any repair bill with **R** or settle it as you switch. Both crews must fit. Your crew comes with you, each hold and its fittings stay with its hull and the old flagship stays in the fleet. [Try the switch at Red Bluff](evidence/career-fleet.md).
- **No officer is needed.** An officer in command could make her faster or safer later. They should be a reason to want one, not a lock.

**What it costs today:** pay and food for every hand, fewer hands on your own guns, and the yard's bill.

**Left for later:** extra standing and infamy for seizing a ship, ships of her flag that recognise her, and hands from her crew who join you.

### OS-1c · Living with a fleet

There is no limit on ships. Each is a real `ship.Ship` with her own hold, guns, damage and hands. The 12g trading sloop keeps its own page and orders.

| Order | What she does | State |
| --- | --- | --- |
| Sail with me | Follows. Her hold is open to you when alongside. | playable |
| Nearest port | Sails there, is mended and waits at the quay. | playable |
| Sell her | At any port, round 65% of list price times hull fraction. Add special fitting resale and deduct unpaid repairs, then withhold any rescue debt share. A sound sloop valued at 80g brings 52g before deductions. | playable |
| Any port | Mark an open port on the chart. While alongside, press **Y** then **T** to send her there. She waits with her cargo. | [playable](evidence/career-fleet.md) |
| Trade | At a quay, appoint an officer with **O**. Press **J** to hear what one lawful lot might fetch at the marked port and **J** again to send her. She sells on arrival, keeps a tenth and waits. Choose **Q** instead of the second **J** to bring her back after the sale. | [One sale](evidence/prize-sale.md) and [choosing between loads](evidence/fleet-payday.md) are playable. Press **V** to compare and **L** after dispatch to bring back the other lot. [One return](evidence/prize-return.md) is playable. |
| Find work | Dock with a captain on the berthed ship. With both holds empty, ask about the direct run. With stores aboard, ask about freight for the mail port. Press **Y**, **J** to hear an offer. **J** buys the cargo and sends her to sell and wait. **Q** buys it and orders her home after the sale. Where offered, **I** buys the load for your flagship. You can [review the watch](evidence/fleet-controls.md) with **B** and see the revised fee when you return. If a ship is short of hands, your navigator names her and [**3** fills the watch](evidence/fleet-readiness.md), even if you carry only the mail or have already sent the other ship to sell. Then [sail with the letter](evidence/flagship-departure.md) using **E** or ask about another load with **J**. You can still press **E** to decline it and sail. | [A second cargo](evidence/fleet-next-job.md) and [trade beside the mail run](evidence/tern-trade.md) are playable. After either order, press **E** if offered to take a letter to the same buyer and sail. When [two ships compete for one buyer](evidence/shared-buyer.md), see what each ship would earn if it sold first and use **E** before buying to carry just the letter and your own cargo. |
| Fill the escort watch | With a full flagship watch, visit the shipwright with **V**. If one ship tied up here can supply all the missing hands, tap her to move them for free or tap the escort to hire instead. | [Two captures and three paydays](evidence/fleet-season-two.md) are playable. |
| Meet her | On **Y**, see both routes to the same quay. Press **U** to sail there. At the dock, **E** also takes a matching letter if one is available. Her own orders stay in force. | [playable](evidence/fleet-rendezvous.md) |

Battles stay one against one, so your other ships stand off when you fight. **Nothing attacks a ship on her own passage yet.** When pirates can take her, tell the player at the next port with news, and never kill an officer unseen (D10).

### OS-2 · Traders who roam

After unloading, a captain chooses the next port instead of turning round.

- Look at every port within their **reach**. Most look at the six nearest by water. One in four is a long-hauler who looks at all of them.
- Find the best single load for each, counting ships that already left this quay for the same buyer. A crate must clear at least 2g or it isn't worth the space, and fewer than two units isn't a load.
- Choose **by lot** among the ports that pay. The lot comes from the ship and voyage number, so it never disturbs other random draws.
- With nothing worth carrying, sail empty to any port in reach. That's how a ship ends up somewhere new.
- Turn straight back only when there's nowhere else to go.

An earlier version rated ports by profit per day and chose among the best three. It flattened every market: freight fell from 9.4g to 4.2g a month. Captains who settle for any paying port leave a living for you.

**Straits.** Roaming ships meet head-on in channels one tile wide, which fixed routes hardly ever did. Two merchants with no way round now pass each other. A merchant also lets the flagship by, unless you're hunting them.

Same 56 ships, no new traffic. Old saves need nothing: each trader finishes the passage they're on and then starts to roam.

### OS-3 · News travels by ship

**The owner's idea:** traders who come to town report the prices of their last towns, and reports go stale.

Each port keeps one report for every other port: stock of each good, the day it was seen, and who brought it. Prices follow from stock, so there's nothing else to store.

- A captain who docks tells the port what they saw in their last port, plus the four freshest reports they picked up there. On leaving they take the port's freshest news with them.
- Newer always wins. Retelling never makes news younger.
- Traders choose from **their port's board**, not from the truth. So they can be wrong, and you can beat them.
- A sunk ship's news goes down with her.
- You carry news too, of every port you've left yourself. If yours beats the board by a month or more, or the board had none, the harbourmaster pays 1g a port, 2g at most a visit.
- Every board starts with harbour talk of its three nearest ports, two to four days old. A new captain is never without a tip. An older career gets the same when it loads.
- The barkeep only talks about ships that left from there, at the board's prices.
- Captains want 3g a crate, up from OS-2's 2g, because hearsay is often a gold or two out.

**Always say which way the price goes.** From your side, with the same two words on every screen: **Buy** is what you pay them, **Sell** is what they pay you. *Cost*, *Origin* and *Bid* are gone.

**One page for every port.** `D` at the merchant lists them with the best five crates for each, and shows one port in full below.

```text
Port            Tiles   Last seen      Best five crates                          Gain
BITTER BAY        184   5 months ago   Cloth · Buy here 15g · Sell there about 29g  +14g
Rum Harbour        46   2 months ago   Rum · Buy here 19g · Sell there about 30g    +11g
Santa Luz         187   7 months ago   Too old to trust
Cape Finch        236   No word        Nobody has brought news

BITTER BAY · Told by Agent Bentley, 5 months ago
          Buy there      Sell there     You have
Rum       Had none       About 6g       –
Cloth     7–9g           6–7g           5 · Sell all for about 29g
```

| Age | What you see |
| --- | --- |
| Under 2 months | The price: `14g` |
| 2 to 6 months | A range: `11–15g`, or `About 14g`. The range is how far that port's own trade could have moved it. |
| Over 6 months | `Was 14g`. *Too old to trust*, and never ranked by profit. |
| Never heard | `No word`. A reason to go. |

The first draft called news old after two months. A crossing takes that long, so nearly everything was old. [Measured](evidence/os-3-news.md), a reported price is about 1g out for five months and slips further after six.

One range, never a percentage of confidence. Quotes are for the first crate, so the load's total is shown beside them.

### OS-4 · Letters that lead somewhere

The harbourmaster offers two letters and never one back to the port you just left.

| Letter | To | Pays |
| --- | --- | --- |
| Short | The nearest other port | 03's rate |
| Long | A port you've never docked at, else the one you've been away from longest. Nearest first within that group, but beyond the short one. | 03's rate, plus 2g the first time you ever dock there |

A port with old or no news of a place asks for news: the letter to it pays the 1g from OS-3 when you come back with a report. The Quartermaster finds a third letter, to another port, and keeps a share. **O** looks through them. The 2g comes on top of the per-crate deduction, so it's paid in full whatever else you carry. The post's allowance in 03 still caps what letters can earn in a month, so the long letter buys discovery and never beats freight.

### OS-5 · Pirates, plural

Three pirates, each with a name, a water of their own and one way of doing business you can learn. [The wide sea](evidence/wide-sea.md) has five: another in pirate waters and another in the trade lanes.

| Pirate | Waters | Way of working | How to deal with them |
| --- | --- | --- | --- |
| Silas Crane | The busiest lane | Half your cargo, politely | Pay, run or fight, as now |
| Second | Pirate waters | Asks nothing. Boards on contact. | See the pennant early, run upwind or fight |
| Third | The second-busiest lane | Picks on a damaged ship or fewer than ten ready hands, takes a third, runs if you look strong | Show a sound ship and full crew |

- The second sails with 15 hands and a steady captain (skill 2), because a party only crosses when it outmatches your crew. The other two keep Crane's ten hands and skill 1, and never board. A new captain's 12 hands who sit still are hooked in about 4 fights in 10. A ship that runs before them gets away.
- Home waters are safe, and so is anything within 7 tiles of a home port. Never two after you at once: when one turns for you, the others leave you alone until it ends.
- They don't rob each other. They do compete for traders.
- **Successors.** When you beat one, their waters stay quiet for 6 months. Then a new captain with a new name and one of the three ways takes over, and the taverns say so. Any tavern also names one pirate, their two ports and their way, for free. Beating a pirate stays worth it and never empties the sea.
- The naval patrol from WP-6 goes for the pirate nearest its station.
- Crane keeps his ruling in [the README](README.md#rulings-on-clashes): he can grow into the pirate lord. If he dies first, his successor takes that part along with his waters. The other two pirates’ successors don’t.

### OS-6 · A reason to visit each port

Every port outside home waters has one thing no nearby port has. You learn what it is by docking there or from news (OS-3), and the chart remembers it.

| Kind | Ports | What's there |
| --- | ---: | --- |
| **Yard with a speciality** | 4 | One fitting from 03 that no other yard fits |
| **Old hand** | 4 | Someone who teaches an officer for a fee, better than time at sea |
| **Ear to the ground** | 4 | Knows where the pirates are, how strong, and what they carry |

The yards sell cargo racks, a false floor, timber armour or copper sheathing. A ship carries one of them at a time, on top of fine sails and the geared capstan. Another yard takes the old one for half its price. [The evidence](evidence/os-6-specialities.md) has what each does, and why 03's boarding nets lost their place. The old hand gives each officer one lesson, worth 1 XP, for 15g.

One kind each, spread so that no port matches its nearest neighbour. Home ports have none. They have your bank, your friends and the first quay. No new trade good is needed for this. Spices stay in ES-9.

### OS-7 · Bigger ships, yours and theirs

Buying the brig is **ES-4** and its prices, fittings and pay are in [03](03-economy-ships.md). This is what must be true around it, so that a brig has someone to meet.

**The road to one.** At about 90g the shipwright starts showing what's missing. At the yard you see hold 20 → 40, guns 6 → 12, slots 1 → 2, hands needed 16, monthly bill before and after, and the purse left over. Three ways to pay:

1. *Trade in the sloop.* 120g less the credit for her hull.
2. *Keep both.* Full price. The sloop stays in your fleet (OS-1c).
3. *Take one.* Beat a brig, from any ship, and send a few hands across (OS-1b). This works today.

**Who sails what.** Every hull is a `ship.Ship` already. Give the traffic a mix:

| Water | Traders | Pirates and navy |
| --- | --- | --- |
| Home | Sloops | Patrol sloop |
| Trade lanes | Two in three sloops, one in three brigs | Pirate sloops, patrol brig |
| Pirate waters | Half brigs. Merchantmen once ES-8 lands. | One pirate brig, at the earliest a year into the career |

- A trader's hands follow the hull: 6 + a half of the load for a sloop, 16 + a quarter for a brig, 14 + an eighth for a merchantman. A brig's captain with 20 hands and nerve 1.75 refuses 35. That keeps battles alive for a crew of 24.
- Loads grow with the hull but still leave the port its reserve. A brig may split two goods between two ports.
- The hull is drawn in its own shape and named at 10 tiles, so you know what you're chasing before you commit.
- A pirate who beats a brig keeps her. One you beat after that is a better prize.
- The home waters stay sloops so a new captain is never outgunned at the first quay.

**After the brig.** Merchantman (ES-8) and frigate (ES-9) follow 03. Their job is a different life rather than a bigger number: deep holds you have to defend, or guns you have to feed.

**A treasure galleon** is an idea the owner hasn't settled: one rare, slow, heavily armed ship that crosses the chart once a year with news of her running ahead of her. You would hunt her, never sail her. A good use for OS-3's news and a reason to want a frigate. Not scheduled.

### OS-8 · Plunder from the ships you sink

Sinking a ship used to leave nothing ([issue 278](https://github.com/silverbucket/pirate-wars/issues/278)). **Playable now**, for traders and pirates:

| Where she sank | What's left | How you get it | How long |
| --- | --- | --- | --- |
| In or beside shallows or shore | A wreck with a quarter of her cargo | Furl beside her and press Enter, like your own wreck | 3 months |
| Deep water | An eighth of her cargo in floating crates | Sail over them | Half a month |

Both round up. A trader carries 5 to 15 crates, so a wreck holds 2 to 4 and deep water gives up 1 or 2. A toll takes half and boarding takes everything plus the ship, so sinking her always pays worst. A merchant's cargo is stolen. A pirate's isn't. About one trader in five is over or beside shallows at any time (seeds 1–8).

![A sunken brig in the shallows](evidence/os-8-wreck.webp)

**Left for later:** passing ships taking it first, and diving that takes time.

## 4. How it connects

| Document | What changes |
| --- | --- |
| [01](01-naval-combat.md) | Nothing in the rules of the duel. Demand the ship gives a second reason to fight. |
| [02](02-battle-drama.md) | The prize page gets *Take the ship* now, no longer a later layer. |
| [03](03-economy-ships.md) | Its two-ended routes and three always-fresh reports are replaced by OS-2 and OS-3. ES-6 sells a prize through OS-1c. |
| [04](04-crew.md) | Officers may command prizes later. Nothing needs one. |
| [05](05-career.md) | A captain's first own prize is worth a line in the career. Renown for it is 05's to price. |
| [06](06-world-people.md) | WP-1's stop rule, *no second pirate until a player can escape under sail*, has a scripted answer: the run from Crane works. The owner asked for more on 26 December. Pirates keep price news to themselves. Traders carry enough of it. |
| [07](07-technical.md) | New save fields are optional. Older careers load and start roaming. |

## 5. Build slices

| Step | Needs | Scope | Script acceptance | Stop rule |
| --- | --- | --- | --- | --- |
| **OS-1a** | – | Nerve, its reasons in the hail, demand the ship | The table above within 5 points on seeds 1–12. The answer shown always matches the answer given. | If raiding earns under 5g a month over 40 seeds, lower nerve before touching prices |
| **OS-1b** | – | Take any beaten ship, with any crew you can spare | A sloop takes a brig and meets her in port. Hands and goods add up across a reload. | If the fleet is worth more than its pay from the first month, raise pay or the yard's price before adding locks |
| **OS-1c** | OS-1b, ES-4 for shifting the flag | Orders, sale, loss of a ship out of sight | Every order survives a reload. One sale, one receipt. | If a fleet always out-earns one well-sailed ship, cut Trade first |
| **OS-2** | – | Roaming traders | Over a year at least half the traders call at four or more ports. No more ships stuck than before. Tick time within budget. Freight still earns 8g a month over ES-3's 40 seeds. | If freight falls under 8g, raise the margin a captain wants before touching prices |
| **OS-3** | OS-2 | Boards, reports, Buy and Sell on every screen | News only moves on ships. Never younger than its sighting. A reload changes nothing. | If the median port knows fewer than six others after a year, let ships carry more |
| **OS-4** | OS-3 | Two letters, never straight back | Following long letters docks at ten or more ports in 20 legs on most of 20 seeds. Letters still earn less than freight. | If the long letter is never worth it, raise the first-visit bonus only |
| **OS-5** | WP-6 | Three pirates, successors | At most one chasing you. A loaded newcomer who stays in home waters meets none. A successor comes after six months and not before. | If more than one voyage in three meets a pirate outside home waters, widen the quiet time |
| **OS-6** | OS-3, OS-5 | A speciality in 12 ports | Each kind in four ports, none like its nearest neighbour, on 100 seeds. | Cut a kind that no captain would sail for |
| **OS-7** | ES-4, OS-2, OS-5 | Hulls in the traffic | The mix holds after a year. No brig in home waters. A sloop can outrun a brig close to the wind. | If a sloop captain can't trade the lanes in peace, move brigs further out |
| **OS-8** | OS-1b | Wrecks and floating crates from ships you sink | Both survive a reload and are gone after their date. Always worth less than a toll. | If sinking traders is a better living than robbing them, drop it |

## 6. Risks and what would prove us wrong

* **Freight stops paying.** Traders who roam even out prices everywhere. Rerun ES-3's 40 seeds after OS-2 and after OS-3.
* **Too many robberies.** Three pirates could starve the markets. Count traders robbed per month before and after OS-5.
* **The board is homework.** If the best tip isn't obvious in five seconds, show three rows and put the rest behind a key.
* **Nobody goes anywhere anyway.** If the owner still sails between two ports after OS-4 and OS-6, the reasons are too weak. Make them bigger, not more numerous.
