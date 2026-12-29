# 10 · The beach village

**Status, 28 December 2026: BV-1 is playable.** You can run a ship ashore, meet the people and come back. Practise it from the title with **B**, then **T**. The flag, the fight and the rest are planned. The owner chose this after playing two browser sketches. You can still play [the second sketch](sketches/bannisters-beach.html): download the repository and open the file in a browser.

You take ships all your career. This asks what it was all for. Your worn-out first ship becomes a tavern on a hidden beach, people settle round her, and one day you have to defend them. When you're too old to sail, you retire there.

## Where it comes from

- **Joseph Bannister, 1686.** The navy caught him with his ship pulled up for cleaning in Samaná Bay. He put guns ashore and [held off two warships for two days](https://en.wikipedia.org/wiki/Joseph_Bannister), until they ran out of ammunition and left.
- **San Francisco, 1849.** Ships were hauled ashore and used as [stores, a hotel, a saloon and a jail](https://www.nps.gov/safr/learn/historyculture/buried-ships-of-san-francisco.htm).

We found no record of pirates building a town from ships. Joining the two is our invention.

## The owner's rule

D17 in the [foundation](00-foundation.md): **you can found one village per career. It has no income and no management screen. You choose the flag it flies.** Every other town still belongs to its nation.

## How it plays

All numbers are **starting values**. No measurement backs them unless it says so.

### 1. The tavern

Once you own a ship besides the one you sail, an officer asks what will become of the old one. Sell her, keep her, or give her to the beach. This works for honest traders as well as raiders.

- **Bring her in yourself.** Steer her onto the sand at half sail. Come in too fast and she cracks, and the tavern starts weaker. She stays exactly where she stops. The crew cuts a door in her side.
- **Say what it costs before she touches:** the ship, what she'd have sold for, and the hands who stay behind.
- **Meet the people.** Walk about on opening night. A few people live there, each with a name, something to say and one job. In the sketch, Mags keeps the tavern and mends it, Nan fires the guns ashore, Tobias deserted from one of the warships and counts their shots, and Pip lights a bonfire that draws their fire. Use an officer you already know wherever one fits.
- **Come back.** Something is different on each visit: a new hut, an argument, somebody's news.

**What BV-1 built:**

- The officer asks once a career, at the helm, after you move to another ship. You can also press **Enter** beside any quiet beach while you own a spare ship. Every one of 12 charts tested has one within 21 tiles of the start.
- Four hands stay behind for good. They become Mags, Nan, Tobias and Pip. Her cargo comes aboard your ship, and all of it must fit before you can start in.
- You see the price before you start in. You can turn away for nothing until she touches the sand.
- A cracked ship is no weaker, because nothing attacks yet. The first storm comes in through the hole and the people patch it.
- Something changes each time you come back after a month or more. There are 13 happenings. Two of them are quarrels you settle, and both answers leave somebody sore. If you leave without answering, they settle it themselves.
- Coming back earns nothing. That is deliberate, because the test is whether you want to.

### 2. The flag

You hoist a flag over the tavern. Say what each one gains and costs before you choose.

| Flag | You gain | It costs you |
| --- | --- | --- |
| A nation's | Better standing with it. Its navy helps you, and its traders call. | Its enemies become the village's. Robbing its ships counts as a betrayal. |
| Pirate | Wanted people are welcome, stolen goods sell with no questions, and pirates leave you alone. | Every navy wants you gone. Honest traders stay away. |
| None | No enemies at first. | No help, and in time somebody demands you choose. |

Changing it later is allowed, and the nation you drop remembers. [06](06-world-people.md) owns standing, so BV-2 has to agree the amounts there.

### 3. Holding the beach

Two warships come for the village. The flag decides whose: a navy's if you fly pirate colours, that nation's enemies or pirates if you don't.

1. **Prepare.** Carry up to four guns ashore and choose where they stand. Each takes a gun and two hands off your ship, so a safer village means a harder chase.
2. **Hold.** They shoot the nearest thing off their sides. Draw their fire, make them miss, and use up their ammunition. Staying out of it must lose.
3. **Strike.** A badly hurt ship, or one out of ammunition, runs for open sea. Sail into her side and board her. Keep shooting and she sinks, and you lose the prize.

| How it goes | What you get |
| --- | --- |
| Hold, and take a ship | The warship and everything in her hold |
| Hold, and take none | The village is safe. Dive for what sank ([#278](https://github.com/silverbucket/pirate-wars/issues/278)). |
| The tavern burns | You lose the village. Furl near the sand and your people climb aboard, for as long as you dare to wait. |

**It's never unfair.** Warnings come well ahead. If you're away, the warships wait offshore and burn nothing until you arrive. Nobody dies without a warning (D10).

### 4. The village

Hold the beach and strangers walk in the next morning. They build huts and name the place after how the fight went: *Last Barrel* if the tavern barely survived, *Falcon's End* if you took the *Falcon*. You can retire there. In your next career the village is where you left it, with your old captain behind the bar and a story about the ship. No gold, ships or strength carry over.

### 5. Defences

Later, you bring materials and the village builds with them: guns from captured warships, timber from wrecks, powder from your hold.

- **Guns on the headland** hit ships on their way in.
- **A chain across the harbour** stops big ships until they break it.
- **A watchtower** warns you sooner.

### 6. Every town defends itself

The owner's idea: any town with the means could build the same defences against pirates. A rich port buys its own guns, and a poor one asks you for them. If you fall out with that town later, you face the guns you gave it.

**Nobody attacks towns today, so a fort would have nothing to do.** Pirate raids on towns must come first. That is a project of its own, and it isn't scheduled.

## What the owner said

| Sketch | In their words |
| --- | --- |
| Crash Town, where stolen ships were rammed up a beach | "it wasnt bad, kinda weird and unrealistic" · "it didnt feel like a town" · "it was strange but not unfun" |
| Bannister's Beach, first version | "I destroyed both boats, it seemed fairly easy, but not sure how to capture one" |
| Winning by outlasting them | "you don't win anything they just leave, and you lose a ship?" |

So ships now come in gently, the people have names, beaten ships run instead of sinking, and winning can earn you a warship. The kept sketch has all of that and is harder. The owner hasn't said how it plays.

## What was measured

At `074cdcf`, by scripts and code reading. The scratch tests weren't kept.

- **A sloop or brig can already beat a frigate by sailing well.** Trading broadsides lost all 128 fights. Crossing her stern won 36 of 64 in a sloop and 49 of 64 in a brig. The village's guns must matter because they save the tavern in time, not because you can't win without them.
- **Not every beach will do.** Of 290 treasure beaches on 20 charts, 69 had a clear approach. Every chart had at least one.
- **The first sloop can become a spare in the first year,** by taking a pirate's ship and switching to it. She sells for 16g undamaged.
- **Being wanted costs little.** 12g reopens a nation's ports, so "every port is closed to me" can't be the reason to found the village.

In the kept sketch, a scripted captain with two guns ashore won 34 and 42 fights in two runs of 100. One who did nothing won none. Its ships and distances are its own, so that says nothing about the real duel.

## What it builds on

- `hideout.go` is already a saved place on a beach, with food. Extend it.
- **Don't make the village another town.** Prices, news and mail have one place for each port on the chart, and a report has room for 32 (`reports.go`).
- `retirement.go` needs an open port today. It must accept the village.
- `internal/battle` knows two moving ships. Add fixed guns and a building that can be hit, which leaves ordinary fights alone. A second warship is harder, so start with one.
- [CA-10](05-career.md) plans "one place that changed" between careers. The village is that place.

## Build slices

| Step | Needs | What you can play | Stop if |
| --- | --- | --- | --- |
| **BV-1** Tavern | – | Bring your old ship in, meet the people, come back later | The owner sells the old ship without a thought, or never goes back to visit |
| **BV-2** Flag | BV-1 | Choose a flag and see who changes toward you | One flag is always the right choice |
| **BV-3** Hold the beach | BV-1 | The fight, first as practice against one warship, then two, then on a voyage | Where the guns stand makes no difference, or doing nothing wins |
| **BV-4** Village | BV-3 | Huts, a name, and retiring there | – |
| **BV-5** Defences | BV-4 | Headland guns, a chain, a watchtower | They win the fight for you |

**BV-1 is the test of the whole idea.** The first sketch didn't feel like a town. If the owner has no wish to go back and see how everyone is, stop there and don't build the fight.

## What was cut, and why

- **More kinds of building, with trade and bonuses.** A lazy captain would stop at two and collect cheap hands and repairs for ever.
- **Paying the navy off with your runaways.** One payment bought peace for good.
- **Starting at 41, wanted by three nations.** Steady raiders get there at about 22 to 24, and 36g undoes it.
