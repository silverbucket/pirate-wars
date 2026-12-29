<div align="center">

<img src="docs/readme/title.webp" alt="The Pirate Wars title screen: a galleon with black and crimson sails crashes through green surf at sunset" width="100%">

# Pirate Wars

**You are a young, ambitious adventurer with a small sloop, twelve hands and 50 gold.<br>The rest is up to you and the wind.**

[![Build status](https://github.com/silverbucket/pirate-wars/actions/workflows/compliance.yml/badge.svg?branch=master)](https://github.com/silverbucket/pirate-wars/actions/workflows/compliance.yml)

[Set sail](#set-sail) · [Your first fight](#your-first-fight) · [Captain's manual](docs/MANUAL.md) · [What's next](#on-the-horizon) · [Influences](#influences)

</div>

Pirate Wars is an open-world game about one captain's career. Run rum between islands, carry letters, rob merchants or protect them. Hire officers, take sides in other people's wars and make a few enemies of your own. You grow older as you sail. When you've had enough, find an open port and retire.

It runs on your desktop or in your browser. It's a hobby project and still being built, so expect rough edges and the odd sea change.

## Out-sail them, then out-shoot them

<img src="docs/readme/stern-rake.webp" alt="A sloop slips behind a much bigger brig and fires a broadside up her stern" width="100%">

This brig has twice your guns. Sit still and trade broadsides and you'll probably lose. Get into the green water behind her and your shot runs the length of her decks for two and a half times the damage.

- **Use the wind.** She's faster running downwind. You can sail closer into it.
- **Pick your shot.** Round holes her hull, chain tears her sails and grape hits her crew.
- **Move your crew.** Hands mending the hull aren't loading the guns.
- **Board her.** Come alongside, match her speed and send your crew over the rail.
- **Or slip away.** Lead her over the shallows, or hide behind an island until she loses you.

## A sea with a long memory

<table>
<tr>
<td width="50%"><img src="docs/readme/sailing.webp" alt="A sloop running down a palm-lined coast, with a compass and ship's instruments beside the view"><br><b>Sail by the wind.</b> Your heading, your canvas and the weather decide your speed. Point her straight at the wind and you'll barely move.</td>
<td width="50%"><img src="docs/readme/port.webp" alt="The quay at Silver Sound, with a letter to deliver and doors to the tavern, merchant and shipwright"><br><b>Make a living.</b> Deliver letters, trade cargo and hunt for wrecks across thirty ports. Merchants roam from port to port, racing you to the same buyers. Far ports have fittings, teachers and gossip you won't find at home.</td>
</tr>
<tr>
<td><img src="docs/readme/crew.webp" alt="The crew screen, with the captain at the top and the navigator, bosun and first mate below"><br><b>Know your crew.</b> Officers have favours to ask, ambitions and scars. They can die. So can you, and then a healthy first mate takes command. Without one, the voyage ends.</td>
<td><img src="docs/readme/chart.webp" alt="The world chart, half explored, with a national flag at every port and a dotted edge around the water its warships guard"><br><b>Fill in the chart.</b> Home waters are safe. Farther out, it helps to know whose flag you’re under. Plot a course and let your navigator take the wheel.</td>
</tr>
</table>

**News travels by ship.** Rob a merchant and the story spreads through the captains who saw it. One harbour may shut you out while the next hasn't heard a thing. Prices travel the same way, so a good one may be months old when you hear it.

**Mercy pays.** Rescue a trader from a pirate and they'll remember it. A friend may send food years later. A captain you robbed won't.

**Silas Crane is out there.** So are two others, each with their own waters and their own way of asking. When one turns your way you can run, pay or fight. Beat them, and sooner or later somebody takes their place.

**Pay your people.** Send an officer off in your second ship, miss enough paydays, and it becomes *their* ship.

**Beat her and she's yours.** Take any ship you beat, even one bigger than your own. Row a few hands across, send her to the nearest port for repairs and build a fleet.

**Sinking isn't the end.** Lose your ship and you can start again with a worn sloop and a debt to match. Your old wreck stays on the chart, with some of your cargo still in it.

## Set sail

You'll need [Go](https://go.dev/dl/) 1.25 or newer, Git and Make.

```sh
git clone https://github.com/silverbucket/pirate-wars.git
cd pirate-wars
```

| To play | Run |
| --- | --- |
| On your desktop | `make`, then `./pirate-wars` |
| In your browser | `make play-web`, then open <http://localhost:8017> |

The window fills your desktop, and a bigger one shows more sea. On the desktop, press **Alt+Enter** or **F11** for full screen.

**Don't want to build it?** [Pirate Wars Classic](https://github.com/silverbucket/pirate-wars/releases/tag/Classic) has ready-made downloads for Apple silicon Macs, Windows and the browser. It's an older version with a bigger sea and no longer gets updates. Your computer may warn that the publisher is unknown.

The game saves itself in port, each month at sea and when you quit. Browser saves stay in that browser, so save a captain to a file if you'd hate to lose them.

## Your first fight

Press **B** on the title screen, then **Space** to begin. Nothing is at stake and nothing is saved.

| Key | Order |
| --- | --- |
| **A** / **D** | Turn. You can also click the water to steer for it. |
| **1** / **2** / **3** | Full sail, half sail, furl |
| **Space** | Fire whichever side is facing her |
| **4** / **5** / **6** | Queue round for hull and guns, chain for sails or grape for crew. Choose again to restart loading now. |
| **B** | Send gunners to board. Match course and speed alongside in gold for two seconds. Press again to cancel. |
| **P** | Pause, compare shot ranges and give orders. |

Stay out of the red water beside her. Fire round shot from the green water behind her for extra damage. To take her intact, weaken her crew with grape and wait for her guns to fire before you move alongside. Ramming pushes you apart.

When the hooks catch, **Enter** lets you lead the fight across both decks and **Space** lets the crew fight. Beat the captain or take the flag. If they board you, hold your colours for a minute or beat their captain. On a voyage the wounded come home with you.

To [practise boarding](docs/MANUAL.md#boarding-practice), press **B**, then **G** at the title. Try **2** for a trader weakened by grape. Press **Enter** to fight, **J** to strike, **K** to block and **F** to call your crew. Clear the flag guards and press **E** to send a hand to the ropes.

When you're ready, press **Esc** for the title screen, then **Enter** to begin a career. Your first starts on a quiet quay and shows you the ropes a few at a time. The [captain's manual](docs/MANUAL.md) covers the rest.

## On the horizon

Something special in every far port. After that come bigger ships, louder battles and a legend to retire on. The [career plan](docs/plan/README.md) shows what's playable now and what's still a drawing on the back of a chart.

## For shipwrights

Pirate Wars is written in Go with [Ebitengine](https://ebitengine.org/). The game is in [`internal/game`](internal/game), with sailing, trade, battle and the world in packages beside it. Run `make` and `make test` before you open a pull request. On Linux without a display, use `xvfb-run make test`.

Planning a gameplay change? Read [the plan](docs/plan/README.md) and its [lane rules](docs/plan/lanes.md) first, because several parts are being built at once. The [vision](docs/VISION.md) says what the game is trying to be.

<details>
<summary><b>Packages, logs and settings</b></summary>

| Command | What it does |
| --- | --- |
| `make package` | Builds for the macOS or Linux machine you're on |
| `make package-windows` | Builds a Windows ZIP from any machine. Nobody has tried it on a real PC yet. |
| `make package-web` | Builds `dist/pirate-wars-web.zip`, with `index.html` at its root for a web host |
| `make test-web` | Plays and reloads a voyage in Chrome. Needs Node and Chrome. |

Archives land in `dist/`, each with a `PLAY.txt` for the player. The macOS app is signed for local testing only. Sharing it widely still needs Developer ID signing and notarization.

Keep `sailing.cfg` and `economy.cfg` next to the executable. The game looks there first, then in the working directory. The macOS app keeps them in `Contents/Resources`.

Each launch writes `pirate-wars/pirate-wars.log` in your user cache directory, or to standard error if there isn't one. Normal play logs nothing. Add `-log=debug` for detail, or `-seed 42` to sail the same sea twice.

</details>

## Influences

Pirate Wars owes a round of rum to:

- **Sid Meier's Pirates!** for the freedom of a whole pirate life, from first command to retirement
- **Mount & Blade** for a world of captains with their own business, who remember how you treated them
- **Battle Brothers** for a crew you get attached to, and then worry about
- **Dwarf Fortress** for a simulated world where actions have consequences

<div align="center">
<br>
<img src="assets/icon.svg" width="56" alt="">
<br>
<i>Gold, glory and a fair wind.</i>
</div>
