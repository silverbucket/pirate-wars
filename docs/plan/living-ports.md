# The last ship into Windward

**CF-7 is playable, 30 December 2026.** [Dock in deep water or send a smaller ship across the shoals](evidence/career-ports.md). D21 calls for distinct local economies and wartime changes in demand, prices and what traders can deliver. The eight goods, shared hold and fleet provisioning are playable. The proposed port mix and the race below are still design work.

## A race you can change sides in

Windward grows sugar and makes rum. The French keep a garrison there. At a nearby farm you hear this from a returning skipper.

> Windward bought up the last of the flour for the fort. I left two months ago. The Gull passed me carrying provisions.

You have ten barrels to sell after feeding your crew. The Gull has fifteen. Then you spot an English patrol off the headland.

* **Beat the Gull.** Run the line with three requested barrels for relief credit. Sell as much of the rest as the price warrants. Each barrel landed changes the offer for the next.
* **Save the Gull.** Draw the patrol away. She feeds the port and spoils your price. The captain remembers who helped her. Take your barrels on to the timber coast.
* **Take the Gull.** You have two crews to feed if you keep her. Do you sell the food, take the ship, or strip just enough supplies to stay out another month? A witness could carry your name to Windward.
* **Follow the Gull.** If she diverts, her next port may soon have cheap provisions. Buy there and go back when the coast clears.

Come back in peacetime. The price may be ordinary again, but the skipper you saved offers you first refusal on a sealed wine shipment. If nobody witnessed the robbery, the harbourmaster knows only that the Gull never arrived.

## Two designs

**Astra** would put eight kinds of port on the chart twice each. Farms, cane ports, exchanges, shipyards, dye estates, forest settlements, naval bases and free ports each sell two goods and regularly buy two. Every commodity gets four sources and four buyers. Harbour size determines how much you can sell. A busy yard sends a repaired ship back to sea. A struggling one posts an order.

**Opus** would give players five trades to learn and put garrisons on top of them. Ports can be Struggling, Steady or Thriving. A bad season cuts output, a good one raises it. Prices can recover quickly while people remember what you did for the rest of your career. Opus would also try twelve months of war, six of truce and up to four under blockade.

## What I'd try

Start with the five trades. Borrow Astra's test for a useful map. Every good needs several independent sources and buyers, including a second buyer you can realistically reach when a rival beats you. These counts describe the original 16-port chart used by Coral Gate. Recheck the distribution and alternate buyers on the [30-port sea](evidence/wide-sea.md) before applying it to new careers.

| Livelihood | Ports | Regular exports | Regular buyers here want |
| --- | ---: | --- | --- |
| Farm coast | 3 | Provisions | Rum, cloth, medicine |
| Sugar island | 4 | Sugar, rum | Provisions, cloth, timber |
| Timber coast | 3 | Timber | Provisions, rum, medicine |
| Dye coast | 2 | Indigo, medicine | Provisions, cloth, timber |
| Merchant city | 4 | Cloth, ammunition from overseas | Sugar, indigo, medicine |

**Four forts.** Try one garrison for each warring nation, spread across non-city ports. They regularly buy ammunition and provisions. Count any existing food demand once before adding the garrison's actual purchases. This gives ammunition four peacetime buyers. Industry, flag and the people you meet are separate. Keep an English sugar island without a fort in play as a possible alternative to the one under siege.

**Home waters.** Try a farm, sugar island, timber coast and city. A farm start gives two nearby food buyers. The sugar island wants timber, the city wants sugar and the farm wants rum or cloth. Check actual sailing distances, a second accessible source of provisions and two worthwhile opening destinations on each chart. Separate the two dye ports by geography and flag so a single patrol cannot cut off both. Keep the captain's beach village out of this economy.

**One line at the quay.** Show the livelihood and one current opportunity. A distant report carries a date and a source. A local receipt can say “The Gull unloaded 15 barrels this morning.” Show the goods the port has in stock and a bid for everything the captain carries. Keep exceptional cargo tied to its own buyer.

**Prosperity through work.** Try a single order when a buyer runs short. A well-supplied port can send out a valuable shipment on an existing trader. Keep basic exports flowing through bad times. Halving exports could drive away the ships that would bring relief. Leave population, production chains and a separate prosperity display out of the first trial.

**One market, several cargoes.** Compare these proposed ports with the playable [regional industries](../../internal/town/industry.go) and [second trade](../../internal/town/freight.go). Let [traders](../../internal/npc/trade.go) compare proceeds with expected voyage costs, including food. Keep choosing among several paying destinations. [Earlier trials](evidence/os-2-roaming.md) found that chasing the top three offers flattened the market.

## Two numbers that deserve a trial

**Time to react.** In the [price news trial](evidence/os-3-news.md), only 8% of reports were from this month or last. The original [blockade trial](06-world-people.md) allowed one month. Under [D24](00-foundation.md), try advance public orders and up to four months of deployment. A captain can anticipate where the navy intends to sail. Only a sighting confirms that the patrol reached its station. Actual bids still travel by ship. Keep neutral commercial access and the existing exceptions for protected ports. No ship on station means no inspection.

When the patrol leaves, ordinary trade resumes. Peace never refills a warehouse. A late captain can still profit, but only a delivery through the active line earns blockade relief credit. The [diplomacy trial](evidence/career-diplomacy.md) follows a longer war through negotiations and a truce.

**The cost of eating.** A barrel feeds twelve hands for one monthly issue. A trained cook can stretch that to sixteen. The [galley](../../internal/game/galley.go) counts partial servings and feeds hands on the prizes as well as the flagship. The separate trading sloop pays for food on her own passage. Compare the [crew trial](evidence/career-crew.md) with the cost of sending for provisions from offshore.

**Owner's choice, [D25](00-foundation.md).** Start at 6g. Under the [current price bands](../../economy.cfg), that can yield a 3g purchase and an 8g sale at opposite extremes. Requote every barrel. Keep an eye on the captain's remaining cash after provisioning and on whether a port short of food attracts a ship even when no other freight pays.

## The returning captain · CF-7

**Playable with eight goods.** Distillers sell rum and need cloth. Powder mills sell ammunition and need rum. Weavers sell cloth and need ammunition. Each town has a second export and import drawn from provisions, timber, sugar, medicine and indigo. Old Lantern sells rum and indigo and needs cloth and provisions. The second trade turns over at the existing rate for each product, up to 36 timber, three indigo or 14 of the others a month. Each of the eight goods can be traded directly or ordered across the shallows.

**What pays for construction.** The regional staple and export still fund the two kinds of work. Each project names the cargo it counts. A sale of provisions to Old Lantern can meet a shortage there, but the distillers need cloth to open the warehouse. This keeps the original town books legible across saves and prevents the second trade from automatically doubling the chances to build.

**War and peace.** Outside home waters a weavers’ port under a flag at war draws up to 21 ammunition each month. During a truce or under a neutral flag it draws up to 14. The market settles after any surrender and before that day’s treaty talks. A truce changes the next draw. Only actual stock moves. Quay sightings travel with prices and can go stale.

**Monthly deliveries.** The current traders often bring less than the full monthly need. Give a port credit when ships leave at least five more units of its staple than it held after the previous market day. This includes several small lots and excludes anything bought back. Count the month once. The existing market then uses what it can. An empty shelf after consumption says nothing about how many people went short.

### What a town builds

**Playable.** Both shallow and deep harbours can have a warehouse, cargo quay and boatyard together. The chart determines whether the town can also build a deepwater quay and a shipyard. Trade pays for one new building at each six-month review. The town checks the following projects in order. Repairing an existing facility leaves the construction budget available.

| Project | What funds it | What changes |
| --- | --- | --- |
| Warehouse | Ships leave at least five imported staples in three months of each of two consecutive seasons. | The port stores eight extra local exports. Production still adds at most 14 a month. |
| Cargo quay | Ships take at least five local exports in three months of each of two consecutive seasons. | Traders can load five additional exports from stock within their hold and price limits. Offshore boats skip handling by hand. |
| Boatyard | Maintain the supply streak after the warehouse opens. | Buy a sloop or brig as a new ship in the fleet. |
| Deepwater quay | Maintain the export streak after the cargo quay opens. The port needs a navigable deep berth. | A merchantman or frigate can dock here. The crane stands beside the channel. |
| Shipyard | Meet both monthly targets in at least three months each this season, with a working boatyard and deepwater quay. | Buy a merchantman or frigate. |

Count exports by the net reduction in local product since the last market day. A sale back to town cancels the corresponding purchase. Replenishment and consumption take place after both counts. Visit **Harbour works (I)** from the dock, merchant or shipwright. Choose a place on the waterfront to hear what the harbourmaster needs. A shipment offered there or at the merchant can be traded in one action with **F**. The receipt appears immediately. Ships can still reverse that month’s progress by buying back the staple or selling the export before market day.

A month with fewer than five staples available before consumption counts as short. Four short months make a poor season. Two consecutive poor seasons idle the warehouse and boatyard. Two seasons without a qualifying export month idle the quays. The shipyard needs both kinds of trade. One good season in the relevant trade reopens each affected service. Existing stock, ordinary trade, basic repairs and the buildings survive. Industry and progress stay with the town through a surrender.

See the [voyage and measurements](evidence/career-ports.md). Separate construction materials, funding by a named captain and dedicated repair rates remain open.

## Shallow harbours and deep berths

**These rules apply in every career.** A deep harbour has a berth that connects to the largest continuous stretch of open and deep sea. Use the same eight directions a ship can sail. A single blue patch behind a sandbar cannot receive a frigate. Depth comes from the chart and survives shortages, construction and a change of flag. Each nation with a deep harbour starts with one working deepwater quay. Trade can open more. Like later quays, the first can fall idle and reopen.

* A sloop can enter the shallows. A brig takes in sail to cross at half sail. A merchantman or frigate stops in clear water even with copper sheathing. Course orders to a shallow port end at an anchorage. A deep channel without a working deepwater quay also requires a smaller boat.
* A captain offshore can send an empty sloop or brig from the fleet. Choose cargo ashore to buy or cargo on your ship to sell. Press **L** to combine different goods in the same row. The shipment must fit the boat and the flagship by weight and bulk. Assign hands alongside, check the full-speed watch and the berths, then review the price. **P** prepares an order for the next full month of fleet provisions. **Enter** sends the boat. The flagship waits at anchor while traffic and threats continue. The boat trades against the market she finds and brings unsold or purchased cargo back. Without an active cargo quay, loading or unloading each five items or part thereof takes a quarter day.
* Without a suitable boat, the captain can mark a reachable open deepwater quay or move cargo off a loaded consort. Use **Y** to give orders to your ships. A merchantman or frigate sent to a yard on her own also needs a deep channel and an open quay.

## Next experiment · the contested delivery

Keep the current powder order at Port Ember. Let a real merchant sail there with the final shipment. No new blockade mechanics are needed yet.

1. Race her, let her arrive first, then replay with a robbery like [Six cloth for Windward](evidence/wp-2-crossing.md). Check that the missing crates change the bid and that a skipper can explain why.
2. Let the war end. Return six months later. Check who brought supplies, whether trade recovered unaided and what people can reasonably know about you.
3. Across 40 matched starts, look for a useful shortage in at least 30, ordinary trade still earning at least 8g a month at the median and recovery within a year in at least 36. Compare with the same ports without the order.
4. Give five players the dated report. Can at least three explain the price change and pick a second buyer without help? Did anyone decide to intercept or protect the merchant?

If the order never changes a player's course, work on the warning, voyage time and rival traffic before expanding the catalogue.
