# 09 · The mutiny fight

**Status, 28 December 2026: MU-3 is playable.** At zero morale the crew no longer takes your ship while you watch. They rise, and you fight them for the wheel on your own deck. Practise it from the title with **B**, then **M**.

The owner asked for a fight that plays like a video game, with loyal companions beside you. It was tried first as a browser sketch over 17 rounds of review. The owner then lost every fight, because the ringleader was too hard to bring down and the others too easy. The game has the rebalanced version. The owner hasn't played it inside the game yet.

![Pike throws the wheel over](evidence/mu-3-helm.webp)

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

- `internal/mutiny` holds the rules. It knows nothing of the screen, and the same seed and orders give the same fight.
- `internal/game/brawl.go` carries your orders in and the result out. `brawl_ui.go`, `brawl_words.go` and `brawl_events.go` show it.

## Still open

- **MU-2:** pay from the meeting at sea.
- **MU-4:** the stolen ship sails on under whoever took her, and you can hunt her down.
- A mutiny without a named ringleader costs as much to lose as one with. A smaller loss, such as being forced into port, was considered.
