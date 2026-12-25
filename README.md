# <img src="assets/icon.svg" width="40" align="top" alt=""> pirate-wars
A pirate-themed game, written in Go, using [Ebitengine](https://ebitengine.org/).

**_NOTE_**: This is a hobby project, a work in progress.


![Pirate Wars! Title Screen](https://storage.5apps.com/silverbucket/public/shares/250421-2239-pirate-wars.png)
![Game Play Screenshot](https://storage.5apps.com/silverbucket/public/shares/250421-2238-Screenshot%202025-04-22%20at%2000.38.36.jpg)


## Running the game

Build with `make` and launch `./pirate-wars`. Keep `sailing.cfg` and
`economy.cfg` next to the executable. The game checks there first,
then the working directory for development builds. Each launch writes
`pirate-wars/pirate-wars.log` under the user cache directory. If the
cache is unavailable, the game sends logs to standard error.

### Native packages

Run `make package` on macOS or Linux to build for the current machine.
Extract the archive in `dist/` and read `PLAY.txt`. The macOS ZIP
contains an ad hoc signed app for local testing. Public distribution
still needs Developer ID signing and notarization. The app reads
its configuration from `Contents/Resources`. The Linux tarball keeps
both configuration files beside the executable.

## Overview

For a guided first delivery, press **F** at the title or tap **Guided voyage**.
The guide uses seed 42. It starts at Moon Key and follows your progress
through buying supplies for a favor, plotting a route and collecting pay
at Rum Harbour. Press **Z** or tap **End guide** to dismiss the hints.
You can save and resume the crossing, then keep sailing after delivery.

Press **Enter** to create your captain, **Space** for a quick voyage,
**B** for [Battle at Crown Reef](#naval-battles), **R** to load a save or **F1** for controls. The clock stays stopped until
you choose a voyage.

Look for the harbour name above your ship. Press **Enter** to visit the port or **W** to set sail. If the chart has no clear harbour exit, you start underway in open water. You sail by wind, trade between towns, and
examine or hail the ships you meet.

NPC traders sail their own routes between towns. Towns are generated across the
map and can be docked at to trade goods, drink in the tavern, and refit.

In the tavern, press **P** to mark a lead. Compare the ship’s distance
from its destination in the report with yours beside the port name.
Both are straight-line distances. At the helm, Cost is the
first unit’s price where you heard the report. Bid is what the destination
paid then. The estimate after delivery assumes only that shipment
changes the stock. Check the report’s age before buying.

## Merchant demands

Hail a trader to compare crews. A smaller crew yields, while an equal or
larger crew refuses. Demanding costs one notoriety either way. You can claim
up to half the load, rounded down, once per shipment. The trader delivers
the rest to its destination. Press **C** to keep the prize. If at least
two goods fit and morale is below 100, **S** gives one to the crew
for up to 8 morale and keeps the rest. Both choices settle the claim.
Check the captain’s log for the result.

After a surrender, **G** releases the whole shipment. The demand
still counts against you and you give up any bounty on that shipment.
Hail the same captain after delivery and they’ll offer one ration
for safe passage. Press **G** to accept and leave the new cargo alone,
or make another demand and lose the offer. If your food locker is
full, you can wait. A change of captain on either ship ends the offer.

After a refusal, **Escape** lets the trader go. **J** orders a clash to
force surrender. Check the projected hull damage and prize first. A clash
costs two more notoriety and is unavailable if it would sink your ship
or there is no room for a prize. Press **C** separately to claim cargo.

The captain leads by default. In **K → A**, select a companion and press
**J** to appoint a master gunner. They prevent 4–14 points of hull damage
based on XP, Courage and Luck. Each clash they lead earns 1 XP.

### Sails on the horizon

A board at the edge of the view marks a ship up to 14 tiles away when clear
water lies between you. It shows a sail first, then her trade and her load as
she closes. By the time you can read her flag she is usually in view. At most
three show. They never slow the
voyage. The lookout speaks up only for a **Hunt** order, a bounty or a
captain you once sent home.

### Naval battles

Press **B** at the title to start a playable voyage at Crown Reef. The
merchant has just refused your demand and its home fort is watching.
Press **Space** when ready. In a regular voyage, hail a trader with **H**,
demand cargo with **D** and choose **F** after a refusal. Starting a battle
adds two notoriety. Customs can still give chase.

* Steer with **A/D** or the arrows and adjust sail with **W/S**. Keep the
  rival within five tiles. Sail clear of the red circles before they close.
* Hold **F** for a broadside or **R** to slow the rival at the cost of less
  resolve damage. The dotted arcs turn gold when you have an opening.
  You must move to a new tile between volleys. The weather gauge shortens
  recovery, so watch the wind as you turn.
* Ports with three or more tiles have forts. Within five tiles a fort
  backs its own flag or opposes an embargoed captain. Positive standing
  earns support against foreign traders and neutrality against local ones.
  Green circles show friendly support. You must finish the fight yourself.
* **Space** pauses, **V** opens the voyage menu and **T** breaks off.
  At default speed the merchant must yield within 30 seconds. When its
  colors come down, the captain comes aboard. Take the prize, share it
  with the crew or send them home. If they sink you, the last pages say
  who did it and what it cost. **Enter** turns a page.

### Boarding and recovery

After a refusal, **B** orders boarding instead of a clash. You keep your
hull intact but take the displayed number of injuries and gain two more
notoriety. You must have room for a prize and leave at least one hand on
duty. **C** claims the cargo after surrender. **Escape** lets you leave.

In **K → A**, select a companion and press **V** to assign a master-at-arms.
They prevent one to three injuries based on Leadership, Charisma and XP
and earn 1 XP for each boarding they lead.

Boarding costs its leader 30 health. The preview names the leader and
shows their remaining health. At 30 or below, change leaders or wait.
A midnight meal restores 10 health to each injured person aboard, or
20–30 with a surgeon. Check **P** on Captain or Roster for the rate.
Moving someone to a different post preserves their injury.

If boarding will leave the leader at 30 health or less, watch for the
scar warning. You have 24 game hours. Press **K**, then **X** to see
the most urgent wound. Press **X** on that profile to restore 30 health
for one ration. A surgeon without a serious wound saves the ration.
You can also treat a specific person from their profile. Ordinary recovery
pauses until treatment or the deadline. Missing it leaves a permanent
scar and costs 10 maximum health, down to a floor of 40.

A scarred captain or companion can die if another serious wound goes untreated.
Check the warning before boarding. The company gives a final reminder six
hours before the deadline. The companion cannot take command or become
first officer while dying. If they die, their posts fall vacant and their
spyglass returns to storage. You cannot hire them again. Open **K → Y**
for the memorial and use **← / →** to browse the people you lost.

### Succession

A first mate above 30 health takes command if the captain dies. Without
one the voyage ends. To choose a successor, press **K → A**, select a
companion with **← / →** and press **F**. You can still change the watch
during the treatment window. **K → X** shows who would take command
on the wounded captain’s profile.

The new captain keeps their own skills, XP and portrait. Their former
posts fall vacant. The first officer keeps handling navigation or trade.
The ship, cargo, contracts, chart and company history carry over. New
deliveries and favors earn XP for the current captain.

Sick and wounded hands still need food and pay. Only ready hands count toward
demands and encounters. Training and promotion require two ready hands.
Open **K → U** to see how long recovery will take. One hand returns after
each midnight meal. A surgeon (**K → A**, select a companion, **D**) restores two,
or three with at least 1 XP or a combined Courage and Luck of 12 or more.
Check **G** for surrender and recovery reports.

## Trading sloop

At a shipwright press **L** for Fleet. Before spending 12 gold on a
sloop, check who can command it. The helmsman must be a companion with
at least 3 trust, no serious wound, no specialist post and no spyglass.
Your first officer cannot take the sloop. The captain you send will leave
your flagship, so plan who will take the helm in their place.

Pick a port with ← / → and goods with ↑ / ↓. Press **Space** to preview
sending zero, one or two ready hands from your ship. Each leg costs 1 gold for supplies plus 1 per
hired hand, from 3 gold for a hired watch to 1 for two of your own.
Your hands keep their pay and berths. While away they eat on the
sloop and cannot help sail your flagship. The preview shows the speed
penalty and how many meals remain for everyone aboard the flagship,
including sick and wounded hands. Keep one ready hand aboard.

Choose **1** for Trade or **X** for Survey. The Dispatch button shows
the selected mission and cost. Press **D** to send the ship.
Trade carries up to five goods. Survey leaves the cargo aboard your
ship and charts the water along the sloop’s route. Finish a survey
with at least one new chart square to earn 1 XP for the officer.
An early recall keeps the discoveries and ends the survey without XP.

For extra cargo space, press **F** for Follow and **D** to dispatch.
The sloop carries up to five goods in your wake. Sail to any open
port and let it catch up. Time stops in menus, so wait at the helm
with sails furled. When the sloop comes alongside, open the shipwright
and press **L**, **R**. The officer and goods return without a sale
or another fee. If you have to leave before the sloop arrives, recall
it to that port to end Follow and arrange a later pickup.

For a storm watch, press **E** for Escort and **D** to dispatch.
The sloop follows without cargo. Within four tiles it doubles the
squall warning distance and reduces full-sail storm damage from
three hull points per hour to one. **2** for half sail prevents
storm damage entirely. Check cover in Fleet (**K**, **W**). Slow
down if the escort falls behind. Recalling it ends the watch.

Choose **P** for Patrol, select a port and dispatch with **D**. The
sloop leaves your goods aboard and logs distinct merchants within
12 tiles as it sails. The destination pays 2 gold per ship, up to 10.
Three or more sightings earn the officer 1 XP. A quiet route can cost
more than it pays. Recall before arrival forfeits the payment and XP.

For a licensed raid, take a letter of marque in Flags, then choose
**A** in Fleet and dispatch with **D**. The officer makes one demand
on a rival shipment within eight tiles. The sloop skips protected
ships, former companions, your bounty and your pursuit target.
Crews with fewer than 11 hands yield. Each company hand assigned
to the sloop raises that threshold by one. A refusal still spends the
letter and costs one standing with the rival. There is no escalation.

The sloop sells up to five prize goods at its destination. Recall
before delivery to keep them instead. Truces suspend demands.
If the flagship spends or loses the letter first, the sloop continues
to port without raiding. An unused letter stays with the company.

Watch the gold ring on the chart. The sloop shares the water with
your ship and merchants. It waits for passing traffic,
then seeks another route if the channel stays blocked. Fleet shows
when it is waiting. A moored sloop leaves the berth free.
At sea, press **K** then **W** to check progress, sale proceeds
and where to meet your officer. Give orders at the shipwright.

To bring the sloop to your current port, open Fleet and press **C**.
Recall costs the same as dispatch. Before delivery this cancels the sale
and returns the goods. After delivery you keep the payment and the
sloop comes back empty. Leave port so time can pass. At the meeting
port press **R** in Fleet to collect the officer, hands and unsold cargo.
Make room in your hold first. The officer returns without a post.

Watch payroll while your officer is away, even when waiting in port.
After two consecutive missed paydays they claim the sloop and sail
back to the departure port. At +4 trust or higher they wait for a
third miss. Check the deadline in Fleet (**K**, **W**). Pay the debt
in Supplies (**U**, **O**) before then to keep command.

After a claim, settle wages and meet the officer at the departure
shipwright. In Fleet press **B** to buy the sloop back for 6 gold.
The officer returns with 2 less trust, along with your hands and any
unsold goods. Completed sales stay in your purse.

## Home port

At the shipwright press **O** and **B** to establish a home port for
4 gold. Its warehouse holds five goods. Store rum, powder or cloth
with **1**, **2** or **3**. Load them back aboard with **4**, **5**
or **6**. Each press moves one unit. If your hold is full when your
sloop returns, store goods ashore before collecting the officer.

At sea, **K**, **W** shows your home port and how much is stored.
At another shipwright, press **O**, **P** to mark home on the chart.
You can move home for 4 gold with **O**, **B** once the warehouse
is empty. Goods stay in the town where you left them.

## Beach hideout

After digging up a silver chest, press **Enter** to choose a trail.
Choose **3** to establish your company’s only hideout. The party
takes one meal and needs eight hours ashore. Stay furled until they
return. The forecast includes any midnight meal aboard.

Take the helm, furl sails with **3** and press **Enter** alongside
to collect up to two rations. Leave any excess ashore. Four days
after you empty the cache, it holds two rations again. The chart
legend shows the supply count. Within 55 tiles, tap the green ring
or press **H** on the chart to plot an approach, then **N** to sail.

## Replay an opening

Press **F3** to see your voyage seed. Run `go run . -seed 42` from the repository root, replacing 42 with that number. The same build and settings recreate the chart, starting fleet, cargo and wind. Your actions and their timing determine what happens next. Launch without the flag for a fresh voyage.

## Sailing

Tap `A` or `D` for an 11.25° turn to port or starboard. Hold either key or
hold the left mouse button on a helm control to keep turning. Tap `←` or `→` for a
2.8° correction. Release to keep that course. The ship carries speed
through a tack or wind shift. Watch the gold arrow and streaks on the sea
as the wind changes. Use `X` to see where a merchant is headed or why it
is waiting.

Your speed is `hull x sail x point of sail x wind`, a spread of roughly 45x
between the best and worst combinations. The cyan needle shows your heading and the gold arrow points downwind. Steer into the green sector for a following wind. Pointing into the red sector puts you in irons and slows you to a crawl. Ship speed is shown in tiles per voyage hour. Speeding up time advances the clock and the entire fleet together.

**Furled sail is a dead stop, not a slow crawl.** `S` at furled takes all the
canvas off her and the ship stops; the panel names that as the cause, and `W`
sets sail again. It is distinct from being *becalmed*, which is wind strength 0
and is not something you can trim your way out of.

### Shallows and repairs

Use **2** for half sail in pale coastal water. At full sail, each shallow
tile costs one point of hull. Every ten points lost cuts speed by 5%.
Visit the shipwright with **S** at the dock and press **R** to repair.
Each ten points of damage or part thereof costs one gold. A carpenter saves one gold per repair, with a minimum bill of one gold.

For repairs at sea, buy up to three kits at the shipwright with **K**
for 2 gold each. At sea open **K**, **A**, select a companion and press
**T** to assign a boatswain. At midnight they use one kit if hull is
at or below 90%. Open **K**, **S** from the helm and press **O** to cycle
between 90%, 75% and Hold kits. The order and unused kits survive a reload.

A kit restores 10 hull, plus 5 for 1 XP and 5 for at least 12 combined
Seamanship and Knowledge. **G** shows the repair and remaining kits.

At zero hull the ship sinks. At zero morale the crew walks out. On the loss
screen, **G** opens the log, **R** loads your last save and **N** starts
a new voyage. Losing a voyage leaves your save untouched.

The wheel shows your next heading on either side. Tap a heading to turn or use the commands along the bottom. The lit sail button shows how much canvas is up. At full sail in shoals, tap **Half** to protect the hull.

Open the chart with **M** at sea. Tap a port dot or a name in Nearby ports to mark a bearing. Marking another port keeps your courier job. Tap the destination again to restore the letter marker. Bearings point straight across the chart, so steer around land.

### Handing over the helm

The first officer steers by default. Press **K**, **A**, then **← / →** to
compare heroes. Press **E** to put the selected hero at the helm. Press
**E** again to leave green hands on watch. Set sail and press **N** to
have them hold your heading and sail setting. They stop before a waypoint
turn, land, traffic or shoals at full sail. The notice and captain’s log
(**G**) explain the stop. At shoals, **2** then **N** resumes safely at
half sail. Taking the helm at full sail (**1**) costs one hull per
shallow tile. Assign a helmsman for port routes and pursuit.

A dedicated helmsman adds 10% speed while steering. A first officer or
specialist who also steers gives up those ten percentage points. Every
helmsman adds 2% per sailing skill bonus point and 2% per XP up to 5 XP.
The helm bonus applies only when you delegate.

Open **M** and tap water to plot up to 32 waypoints. For precise placement,
move the cursor with the arrow keys (one tile) or WASD (ten tiles), then
press **Space** to add a point. **N** sends the crew along the straight legs.
They turn, use half sail in shoals and furl at the last point. If land or
traffic blocks a leg, they stop and ask for a new course.

Earn 1 XP by delivering a letter or doing a hero’s favor. With that hero assigned as navigator,
tap a port or cycle nearby ports with **P**, then press **N**. Choosing
a port replaces your waypoints. The navigator weighs wind and shoals,
reroutes around blocking ships and stops in docking range. **Enter** docks.
When the crew plots, replacing the navigator with an unqualified officer or a quartermaster cancels a port course.
The mark stays on the chart. Assign a qualified navigator and press **N** to resume.

Press **T** on the chart to plot port routes yourself. You need 1 captain
XP or at least 12 combined Seamanship and Knowledge. With both, you also
revise wind-aware routes when the wind shifts. The watch still steers,
and the first officer can serve as quartermaster. Press **T** again to
return plotting to the crew. An active port passage stays with you until
a qualified navigator can take over. Saving keeps your choice.

On the chart press **V** to estimate your waypoint course or compare two
passages to a marked port. Tap a card or press **1** for the wind-aware
route or **2** for the fewest water tiles. Press **N** to sail the selected
route. **V** dismisses the comparison without committing. A shortest route
keeps its distance priority even if the wind shifts. Both routes use half
sail in shallows and respect traffic orders. Wind-aware routes account for
time spent turning. On a port passage the crew checks three tiles ahead,
looks for a way around traffic and can switch to a free berth. If the
channel closes, the crew waits up to 24 ticks and resumes when clear.
A blocked waypoint still needs your decision.

The chart estimates hours, meals and pay at the current wind and crew speed.
It includes overdue wages. Check the time until the next wind shift and
leave room for delays. Red amounts show projected shortfalls.

Use **B** to change standing orders for delegated sailing. **Passage** allows
nearby traffic. **Avoid** keeps a tile of clearance when planning and stops
if the route is blocked. If a moving trader comes alongside while the route
is still clear, the default watch reports it once in a notice and the log
and keeps sailing. By default **Hunt** stops for a merchant within five
tiles. A lookout extends this to seven tiles and calls out the bearing.
Press **X** to inspect visible ships or **N** to continue past the sighting.

Steer or adjust sail to take over. **N** hands back the remaining course.
**R** toggles 64× time while the crew steers. The world still advances
tick by tick. A warning about stores or pay returns time to normal.
Saving keeps the course and orders. Loading pauses at normal speed.

### Watch orders

At sea press **V**, then **W**. Tap a row or press **1–5** to choose how
the crew reports merchant sightings outside Hunt, Hunt contacts, passing
ports, course adjustments after wind shifts and successful paydays.
Each row describes what happens now. Its button names the next setting.

- **Default** keeps the behavior shown under the event.
- **Pause** freezes the voyage and records the event. **Space** resumes the course.
- **Notify** shows a banner without slowing the ship.
- **Log** adds the event to the captain’s log without a banner.
- **Ignore** silences that report.

When several merchants appear together, Default Hunt and Notify show the count.
Press **G** for individual reports. The crew remembers ships in range across saves. Arrivals, blocked courses,
supply warnings and financial records still apply. Use **Esc** twice to
return to sea. Save the voyage to keep your preferences.

### Following a merchant

Read the mark on the sail relative to the bow. Dutch ships carry a white
X, Spanish ships two dark bars, French ships a diamond, English ships an
upright cross and pirates a skull. Press **X** and use **← / →** to select
a merchant and check its flag. Choose who steers.

- **T** tracks the ship’s bearing and distance while you steer.
- **S** orders the crew to shadow the merchant, aiming to stay 2–3 tiles away.
- **I** orders the crew to intercept. The game pauses alongside so you can
  press **H** to hail or **Space** to resume. The crew waits for your decision.

The crew follows at normal speed. Steer or trim sail to take the helm
and keep tracking. Press **T** at sea to break off pursuit. Press **N**
to resume your plotted course. If paused, press **Space** to start the clock.

### Keybindings

| Key | Command |
|-----|---------|
| `A` / `D` | Tack to port / starboard, hold to turn |
| `←` / `→` | Fine steering |
| `W` / `S` | Set more / less sail |
| `1` / `2` / `3` | Jump to full / half / furled sail |
| `Enter` / `O` | Dock at an adjacent town |
| `D` / `C` | While hailing, demand cargo and claim a surrendered share. Escape lets the trader pass. |
| `H` | Hail an adjacent ship, including diagonals. Use ← / → to switch ships. |
| `T` | Select a trader with ← / → and press T to track. Press T at sea to break off. |
| `X` | Examine ships and towns in sight |
| `S` / `I` | In the spyglass, shadow the selected trader or intercept and pause alongside. |
| `U` | Open Supplies at port. B buys a ration for 2 gold. O settles overdue pay. |
| `K` | Manage crew at sea. ← / → selects a hero, N or Q assigns a duty, C opens captain stats. |
| `H` | In town, open Recruit. R hires the local hero, B hires a deckhand and C opens Crew requests. |
| `J` | Take a courier letter or restore its mark from the dock menu |
| `T` | Visit the tavern from the dock menu |
| `P` | Mark the current tavern lead on your chart |
| `V` | Estimate a course on the chart. Voyage menu at sea. S replaces the single save. R loads it paused. Space resumes. |
| `G` | Captain's log at sea or in port. Use ← and → for older and newer pages. |
| `M` | Open the chart at sea or visit the merchant in port |
| `Space` | Pause or resume sailing |
| `8` | Toggle 8× travel in clear water. Steering restores normal speed. |
| `F` | Cycle travel time through 1×, 2×, 4× and 8× |
| `N` | Set or resume a course at sea or from the chart |
| `B` | Cycle Passage, Avoid and Hunt at sea or on the chart |
| `R` | Toggle 64× time on a crewed course |
| `C` | Clear the course and marked lead on the chart. Keep standing orders. |
| `?` / `F1` | Help screen. Press `M` there to reduce motion across voyages. Ship movement and storm warnings remain visible. |
| `Esc` | Back out of any screen |
| `F3` | Debug overlay |
| `Ctrl+Q` | Quit (asks first) |

From the sailing map, press **V**, then **S** to save. On the next launch,
press **R** at the title or **V**, then **R** at sea to load. The voyage opens paused at normal speed.
Quitting does not autosave. The single file lives at `pirate-wars/voyage.sav`
under your operating system’s user configuration directory. Keep the same
sailing and economy settings. If loading fails, the current voyage and file
stay intact. Copy the file before saving another voyage.

Version 2 saves start with [connected seas (#114)](https://github.com/silverbucket/pirate-wars/pull/114).
Version 1 uses a different chart. Open those saves with the original build.
For a settings mismatch, restore the named `sailing.cfg` or `economy.cfg`
from the original game folder and retry.

At the dock, use **↑ / ↓** and **Enter** or tap a destination. Jump between
shops with the shortcuts along the bottom. In the market, tap a cargo row to
inspect it, choose a batch with **1 / 2 / 3**, then buy with **B** or sell
with **V**. **Esc** returns to the dock, then to sea.

In captain creation, edit the suggested captain or press **R** for another roll.
Press **C** for a custom captain, type a name and confirm with **Enter**.
Use **Tab** or **Shift+Tab** to move between actions and **Enter** to choose, or click a button.
Use **N** to rename, **← / →** to browse faces, **X** to switch sex,
**↑ / ↓** to change age and
**B** to cycle backgrounds. Choose a background before redistributing its
40 points with **A**. Press **Enter** to accept, then again to set sail.

In crew menus, the captain’s quarters and most shops, **↑ / ↓** moves
between actions and **Enter** selects the highlighted one. Click an action
directly. Focus or hover over it to see its shortcut. On the Shipwright page **B** buys
fine sails. In the market **↑ / ↓** still selects goods.

Each town has a different hero. Press **H** in port to compare skills and
hire the local hero for up to 12 gold. **R** hires immediately. Press
**Space** to meet them first, then **1** to hire at the usual rate or
**2** to hire and train them for 5 gold extra. A trained sailor starts
with 1 XP and can plot routes as soon as you make them navigator.
They remember the lesson in Bonds. **Esc** walks away.

A deckhand costs 4 gold, up to 18 hands.
Hands count together when demanding cargo. Heroes stay aboard when you
change first officers. From Recruit, press **C** for Crew requests and **← / →** to choose a sailor.
Press **F** to give them the item they asked for. You and the sailor each earn 1 XP,
and their trust in you rises by 2. Each sailor asks for help once.
At a companion’s home port, **L** asks whether to part ways permanently.
Choose **Keep aboard** or press **Esc** to cancel. **Y** confirms departure.

At the helm, press **K**, select a hero and open Bonds with **Z**.
Follow their ambition, then press **4** to preview their homecoming.
Return to their recruiting port, or any open port for the starting
officer and promoted hands. Choose **1** for another point of hero XP
or **2** for one point of local standing. **Esc** leaves the choice open.
The hero remembers your decision even if you change their duties.

Eight ready hands sail at full speed. Each missing hand costs 8% speed.
At the shipwright (**S**), press **W** to fit a geared capstan for 8 gold.
It lowers the full watch to six and leaves 12 berths. Fit it with at most
12 hands aboard. **Y** removes it without a refund and restores 18 berths.
Wages and meals still depend on all deckhands, sick or fit.

### Ship’s company

Press **K** at the helm to open the company. Use the footer to jump between
Captain (**C**), Roster (**H**), Crew (**U**), Assignments (**A**), Ship
(**S**), Gear (**I**), Fleet (**W**), Memorial (**Y**) and Journal (**G**). **K** returns to the helm. The clock stops
while you review the watch.

On the **Roster**, select your portrait for your record or Deckhands for the
watch. Click a sailor or use **← / →** to see all eight attributes, health,
trust, current duties and specialist strengths. Your captain’s record also
shows all eight attributes.

Choose **Change role** or press **Space**. Click a role or use **↑ / ↓** to
preview its duties, current holder and effects with the selected sailor.
Their stats stay visible while you compare. Use the action button or **Enter**
to confirm, or **Escape** to cancel. **Assignments (A)** still shows the
whole watch together.

The first officer takes one of two duties, navigator or quartermaster. Each
other named sailor can hold one specialist post. Either can also steer.
To move your first officer to a specialist post, select the role and
choose **Reassign…**. Pick a replacement with **← / →**, then choose **N** or **Q** to confirm
both changes. **Escape** cancels. If the officer is your only named sailor,
first hire a companion in port or promote a trained deckhand in Crew (**U**).

Choosing an occupied post replaces its holder. Press the specialty key again
to leave the post. Promoting a specialist to first officer frees their post.

| Post | Key | Effect |
| --- | --- | --- |
| Helmsman | E | Follow routes and turn automatically. Steering alone adds 10% speed |
| Navigator | N | Improve close-hauled speed and plot port routes at 1 XP |
| Quartermaster | Q | Order provisions and broker an alternate letter for a share |
| First mate | F | Mentor deckhands and gain 3 extra morale on payday |
| Surgeon | D | Lose 4 less morale per missed meal or payday and restore 2–3 hands per meal |
| Carpenter | R | Save 1 gold on repairs costing at least 2 gold |
| Lookout | L | Spot merchants up to 7 tiles away on Hunt orders |
| Cook | B | Gain 1–3 morale per meal and stretch supplies with skill |
| Boatswain | T | Use a repair kit at midnight to restore up to 10–20 hull |
| Master gunner | J | Prevent 4–14 hull damage in a clash |
| Master-at-arms | V | Prevent 1–3 boarding injuries |

**Service record (5)** shows the selected sailor’s traits, trust, ambition
and skill totals. Strongest and weakest compare the attribute pairs for
boatswain, master gunner, master-at-arms and cook. A total of 12 unlocks a
skill bonus. The result shown includes experience and applies when the sailor
holds that post.

Alongside a town, open the service record to compare two reachable
destinations and estimates for five units of cargo. Your navigator sails faster close hauled and takes local
letters. A quartermaster can broker the second route for a share already deducted
from the displayed reward. On delivery, only the quartermaster who brokered
the letter gets credit toward the share ambition. Each officer has a different bonus and share.
You can switch duties or promote a hero while carrying a letter. The destination
and net pay stay the same. The captain and the first officer serving at delivery
each earn 1 XP. Losing a qualified navigator stops a navigator-plotted port course.
Return to the helm with **K**, then open the chart with **M** to replot.
Courses plotted by the captain continue.

Press **K**, then **C** for your captain’s record. Each delivery increases
close-hauled speed by 1% up to 10%. Each favor adds 1 morale when you
pay wages, up to 5 extra morale.

From the roster or captain’s record, **P** opens the selected character’s
profile. Every 3 XP grants a level and an attribute point. Use **↑ / ↓**
and **Enter** or tap Improve to spend it. Each attribute caps at 10.
The captain and active first officer each contribute one bonus per two
combined ranks above 10 in a pair.

- Leadership and Charisma restore extra morale on payday.
- Seamanship and Knowledge increase close-hauled speed. A navigator with
  1 XP and at least 12 combined ranks in those two attributes also checks
  the next 12 steps after each wind shift. They change course if they find
  a quicker passage in the current wind. Later shifts can change the outcome.
  They always respect your hand-plotted waypoints.
- Cunning and Commerce reduce hero hiring costs.
- Courage and Luck reduce morale lost to hunger and missed pay.

You start with four daily rations and 75 morale, including when loading a
voyage from before supplies were introduced. At midnight all hands share one
meal. Crew pay comes out of your purse every second midnight, starting on
day 3. Keep 6 gold plus any overdue wages in reserve. Each missed meal or
payday costs up to 20 morale. Paying restores 5 plus bonuses. Below 40 morale your
ship sails 25% slower. Check the captain’s log for the cause of each change.

A missed meal pauses recovery. From the second missed meal in a row,
up to two hands fall ill each hungry night. The last ready hand stays
on watch. A full meal stops the streak and restores sick hands before
the wounded. Check **K → U** for the risk and meals needed to recover.

### Helm specializations

Every tile you steer manually trains your captain. When sailing a course,
shadowing or intercepting, the hero steering earns the practice instead.
Green hands holding a heading earn collective training only.

After 60 tiles at the helm, open **K**, select a hero with **← / →** or
the captain with **C**, and press **P**. Choose **1** for 10% more speed
under full sail or **2** for 40% more speed under half sail. You can leave
the choice open. Once selected, the bonus is permanent and applies only
when that person steers. Route estimates use the assigned helmsman.

### Training and promotion

At sea, **K** then **U** shows watch training. Each tile sailed earns the
deckhands one point, two with a first mate, or three with a first mate
who has at least 1 XP. At 80 points a sailor passes the watch trial. The
log records the event and your voyage continues.

Press **M** on the Crew page to promote the candidate, or leave the offer
open. Promotion turns one deckhand into a named hero with 1 XP. You need
at least two hands to train and promote. **P** shows the new hero’s profile
and mentor. **A** opens assignments. Training starts over after promotion.
You can promote up to four deckhands per voyage.

### Galley and endurance

A new cook gives 1 morale per meal. With 1 XP or at least 12 combined
Commerce and Knowledge, the cook gives 2 morale and makes an extra meal
from every three rations. With both, the cook gives 3 morale and makes an
extra meal from every two rations. The galley keeps saved portions through
crew changes and reloads. A complete extra meal is served before opening
another ration.

The helm shows meals left. **K**, **U** shows how many of those meals
come from the cook’s savings. Chart estimates and the quartermaster’s
Passage + 2 order count how many whole rations you need with the current
cook. Fixed orders still count rations.

### Quartermaster orders and wage reserves

Open **Supplies (U)** in port. Both orders start off and persist across saves.

- **R** protects the next payday and all overdue wages from purchases.
  The dock shows the gold you can spend. Press **R** again to release it.
  **O** pays overdue wages even while the reserve is active.
- **Q** cycles through Passage + 2, four, six or eight rations, then Off.
  Assign a quartermaster at sea with **K**, **Q**, **K** first. Passage + 2
  uses the marked port, current wind and two spare meals. If the route
  cannot be estimated, choose a fixed target.
- **L** cycles the spending cap per departure through 16, 4 and 8 gold.

The quartermaster buys missing rations when you leave port. They always
leave funds for overdue wages and the next payday and allow for extra
paydays in the passage estimate. The order pauses if you change the first
officer’s duty. Check the departure notice for shortages and **G** for
the purchase. Wind shifts, detours and changing your route after departure
can change what you need.

The quay estimates the letter’s net pay at the current wind. It deducts
wages due through arrival (including arrears) and the cost of replacing
rations used. A second figure includes buying a missing favor item to
train your navigator. Sailing manually skips that purchase. Weather,
detours and changes to your watch can move the actual cost.

Press **J** to accept a letter and mark its destination. The price is fixed and the letter takes no cargo
space. Dock at the named port to collect payment. You can carry one letter at a
time. Clearing the mark or following a tavern lead keeps the letter aboard.

All menus pause the voyage. In open water, **F** accelerates the entire
simulation. Steering, adjusting sail, opening a screen or pausing restores
normal speed. Travel also returns to 1× when a ship comes alongside, a port
comes within docking range or land is within two cells straight ahead.

A marked lead stays in the side panel after you leave port. Its bearing and distance point straight to the destination, which may take you across land. Use the chart to plan around the coast. Marking another report replaces the first.

Every binding is also named on the action bar at the bottom of the window, and
every bar button is clickable.

## Features
* Sail by wind: heading, sail trim, point of sail and wind strength all feed speed
* Compass showing heading against wind, and a full instrument readout
* Explore an 800x800 generated world
* Dock at towns to trade goods, hear tavern rumours, and refit at the shipwright
* World minimap with towns and the on-screen area outlined
* NPC boats with basic pathfinding AI, running trade routes
* Examine and hail NPC ships

### Towns
* Towns don't spawn towns in small land-locked areas, however larger inaccessible areas can form with the terrain generation.

## Development

See the [vision](docs/VISION.md), [game design](docs/GAME_DESIGN.md) and [playable milestones](docs/ROADMAP.md) for planned work.

## Historical ideas

#### Visuals
* ~~Use Tilemaps~~
* Rounded edges
* Animate tranistions
* Nice borders for panels
* Examine data popup over ship (rather than in side-panel)

#### Towns
* ~~Enter towns~~
* Make towns look better
* ~~Buy/sell goods~~
* Found your own town? (Pirate hideaway?)

#### Travel
* ~~Use wind and rotating ship to sail, speed etc.~~
* Engage with NPCs
* Improved NPC AI
* Hire/Dig channels pathways?
* ~~Harbour forts~~
* ~~Don't allow overlap of ships (collision detection)~~
* ~~Wind direction determines ease of travel~~ (consume more food when going against wind)

### Ships 
* ~~Fire from boat~~
* Upgrade
* Repair
* Buy/capture 
* Name your ship(s)
* Maintain a fleet
* Appoint Captains?

### Misc
* Persistence between runs
