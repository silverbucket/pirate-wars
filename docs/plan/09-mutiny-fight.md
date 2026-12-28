# 09 · The mutiny fight

**Status, 28 December 2026: MU-1, the warnings, and MU-3, the fight, are playable.** At zero morale the crew no longer takes your ship while you watch. They rise, and you fight them for the wheel on your own deck. Practise it from the title with **B**, then **M**.

The owner asked for a fight that plays like a video game, with loyal companions beside you. It was tried first as a browser sketch over 17 rounds of review. The owner then lost every fight, because the ringleader was too hard to bring down and the others too easy. The game has the rebalanced version. The owner hasn't played it inside the game yet.

![Pike throws the wheel over](evidence/mu-3-helm.webp)

## Warnings

Before MU-1, the only sign ahead of payday was an orange wage figure. Now the crew stops the ship until you answer.

| When | What you're told |
| --- | --- |
| Leaving port without the wages or food due at the next turn of the month | What is short, by how much, by which date, what it will cost, and how to fix it, including gold you have banked |
| Half a month before that date at sea, if it still isn't covered | The same |
| A missed payday or a hungry month | What it cost, how far you are from a mutiny, and what fixes it |
| Morale at 20 or below | Work stops and the meeting opens: pay, let an officer vouch, or refuse |

- Each shortage is mentioned once, unless you fix it and it comes back. A covered bill is never mentioned.
- Two causes on one day make one warning.
- Neither 64× speed, the rest after a battle nor loading a save skips a warning.
- You can mark the nearest open port, go straight back in if you're alongside, or sail on.
- Winning the fight clears the warning about the month that set it off.

At 1× half a month is 30 seconds. Warning earlier would stop captains who mean to earn the wages on this trip. Careful mail and trade captains never needed a warning in about 1,150 simulated months.

[A warning before payday](evidence/mu-1-ahead.webp) and [one after a missed payday](evidence/mu-1-missed.webp). *Stop if* you can still reach zero without having answered a warning.

## Who fights

Only fit hands count. *N* is their number.

- **Against you:** a third of *N*, rounded up, plus one if you owe wages.
- **With you:** a quarter of *N*, plus one for each loyal officer, plus one if the crew is Seasoned. Loyal officers fight beside you by name.
- **Waiting:** everyone else. Either side can win them over.

The **ringleader** is the resentful or betrayed officer who trusts you least. If there isn't one, one of the hands leads. The meeting at 20 morale already tells you who would stand where, so you know before you refuse.

At most 16 hands fit on deck. The rest stay below, and the first page says so.

## The fight

Move, strike and block. Everyone else fights for themselves.

- **Win** by putting the ringleader down. The rest give up.
- **Lose** if you fall, or if they hold the wheel until the bar fills.

Run for the weapons, win over the waiting hands, or go straight for the ringleader. Each pays off later, and the game says so when it does.

You and the ringleader each have a guard, shown as dots. Each strike on a guard puts out one dot, and at none it breaks. The deck shows the shape of each blow before it lands. Block as its edge turns gold and the ringleader is wide open. The first few blows come slowly until you have blocked one in time.

Midway, two mutineers drag one of your friends to the hatch. Save them or press on. Then the ringleader takes the wheel, and you race to reach it. One last blow decides it.

You can't buy peace once it starts. Settle at the meeting.

## What it costs

| Result | What happens |
| --- | --- |
| You win | You keep the ship, gold and cargo. Morale returns to 40. A quarter of the hands who went down are wounded. You still owe the wages. The ringleader leaves the ship, and an officer may come back as another ship's captain. |
| You lose | You lose the ship, cargo and gold aboard, and three months, as before. A ringleader who was your officer leaves you too. |

Nobody dies. If you win, it costs 40 health for each loyal officer who went down, and for you if you finish badly hurt. A captain who starts hurt has less strength in the fight.

Nothing about the fight is saved. Quit during one and it starts again when you load, so quitting can't undo a mutiny.

## What was measured

Scripted fights with 12 hands: 60 for each kind of player. Scripts can't say whether it's fun. The struggling player blocks late, misses most swings and strikes at a raised guard.

| Crew | Struggling wins | Practised wins |
| --- | ---: | ---: |
| Wages owed, no friend | 93% | 100% |
| Wages owed, a loyal officer | 83% | 100% |
| Well treated | 73% | 100% |

Holding a button down never wins. A player who strikes but never blocks still wins about half the fights with no friend aboard, and one in five otherwise. That is worth watching when the owner plays.

## Where it lives

- `internal/game/crew_warning.go` holds the warnings.
- `internal/mutiny` holds the rules. It knows nothing of the screen, and the same seed and orders give the same fight.
- `internal/game/brawl.go` carries your orders in and the result out. `brawl_ui.go`, `brawl_words.go` and `brawl_events.go` show it.

## Still open

- **MU-2:** pay overdue wages at sea, and collect wages on payday even if hunger has just emptied morale.
- A resentful officer could threaten you by name below 40 morale.
- **MU-4:** the stolen ship sails on under whoever took her, and you can hunt her down.
- A mutiny without a named ringleader costs as much to lose as one with. A smaller loss, such as being forced into port, was considered.

## What real mutinies suggest

- On the *Bounty* 18 joined, 22 stayed loyal and two stood aside, [not counting Bligh and Christian](https://www.rmg.co.uk/stories/maritime-history/mutiny-on-bounty). [Bligh was bound in his cabin](https://www.gutenberg.org/files/20337/20337-h/20337-h.htm) before anyone could resist. So who moves first matters more than numbers.
- On the *Squirrel* seven captives beat eight pirates because [one grabbed the captain's arm while another struck](https://www.americanancestors.org/sites/default/files/2021-11/Fall%202015.pdf#page=31). So friends create openings.
- The *Hermione* was taken in 1797 and [recovered in 1799](https://www.rmg.co.uk/collections/objects/rmgc-object-12011). So a stolen ship can be won back.
