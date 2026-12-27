# 02 · Battle drama

This document covers how a battle looks, sounds and reads, from the first sail to the news in port. [The foundation](00-foundation.md) wins any conflict. [01](01-naval-combat.md) decides who wins the fight. This document decides what it feels like.

All new numbers are **starting values**. Labels: **[code]** I read it at `cdf1eaf`. **[tried]** I ran it in a scratch copy. **[belief]** is my judgement. Nobody has played any of this. I checked the numbers I quote against the 25 December drafts of 01, 05 and 06. If they change, theirs win. 04 and 07 did not exist yet, so everything I ask of them is a request.

## 1. What this is for

Four feelings, in order of importance:

1. **Dread with time to act.** You see trouble early enough to turn away. If you stay, it was your decision.
2. **"I did that."** The game notices the good thing you did, such as crossing their stern, and says so once.
3. **The cost has a name.** You hear who died before you decide what to do with the captain who killed them.
4. **"I know who did this."** Losing leaves you with a name, a place and a reason to sail again.

The decisions it must carry:

| Moment | Decision |
| --- | --- |
| Sighting | Look closer, change course, or carry on |
| Chase | Run, turn and fight, or lead them somewhere worse for them |
| Silence | Fire now at long range, or hold for a better shot |
| Losing | Strike, one more pass, or the boats |
| Winning | What happens to the captain, then to the ship |

It serves pillar 4 (people remember) most directly, because the fate of a captain is the strongest memory the game can make. It serves pillar 2 by praising seamanship and never luck, and pillar 5 by making a loss a chapter. It answers D7.

**The rule that protects it:** ceremony is earned. A frightened trader gives up in seconds. The full scene belongs to a handful of fights in a career. If every battle is epic, none is.

## 2. What exists today

| Where [code] | What it does | Verdict |
| --- | --- | --- |
| `watch.go` `checkWatch`, `company.go`/`spyglass.go` `huntRange` | Reports merchants at 5 tiles, or 5–9 when hunting | **Change.** The map view shows about 8 tiles each side, so the lookout reports ships you can already see. |
| `chart_mark.go` `drawBearing` | A board at the screen edge pointing to an off-screen port | **Keep and reuse** for a distant sail |
| `pursuit.go` `drawPursuit` | Bearing, range, "Closing" or "Widening" | **Keep.** Add who is gaining and how long is left. |
| `battle.go` `startBattle` | Closes the hail, slows time, clears the notice, starts | **Change.** No build-up at all. |
| `internal/world/exchange.go` `Exchange.draw`, `volleyTrail` | Arcs, shot trails, splashes, impact marks, drawn from the sailing clock so pausing freezes them | **Keep** the clock rule. Add smoke, splinters and damage you can see on the ship. |
| `internal/world/ship.go` `shipPainter` | Draws every hull, sail, yard and pennant from code | **Keep.** This is the best asset here. Torn sails, a missing mast and lowered colours are small geometry changes with no new art. |
| `battle.go` `winBattle` | Opens the three-page victory scene, then returns to a paused sea | **Built in BD-1.** BD-5 adds the captain's fates and weights. |
| `hull.go` `checkLoss`, `lossScreen` | Battle losses open the defeat scene. Shoals, squalls, wounds and mutiny keep the "Voyage lost" panel. | **Built in BD-1.** BD-6 replaces the ending with recovery. |
| `notice.go` `setNotice` | One banner, always 2.5 seconds, the newest replaces the last | **Do not use** for battle lines. Customs fines can overwrite them. |
| `mutiny.go`, plus `sea_event.go` in the [crew events patch](evidence/patches/crew-events.patch) | Stops time and asks a question | **Build on this** for scenes |
| `memorial.go` `memorialEntry` | Remembers fallen officers | **Keep.** It assumes everyone died of an untreated boarding wound, so it needs a cause. |
| `settings.go` | Reduced motion only | **Extend** with sound settings |
| `sighting.go` | Boards at the edge of the view for up to three ships, the ladder, and the lookout's voice | **Built in BD-2.** The view covers 8 tiles across but only 5 or 6 up and down, so the 6-tile rungs show on a board only for a ship due south. Everywhere else she is already on screen. The voice covers Hunt orders, bounties and captains you released. Customs keep their own warning. Ships that turn towards you wait for 06's pirates. |
| `scene.go`, `scene_data.go` | The scene screen. A scene is a kind, a script that builds pages, and saved facts. | **Add** scenes here. Lane 4 adds a kind to `sceneScript`. |
| Audio | None. Removed in `c4767e8`. | **Rebuild differently.** See "Sound". |

**A bug fixed in BD-1.** If you were sunk by gunfire, the log said "Sunk in battle with The Cutthroat" and the loss screen said "The ship broke up in the shoals. Use half sail in shallows." `lossScreen` blamed the shoals for every hull loss. The one thing a defeat must tell you is who did it.

**Why the old sound was called beeping [code].** `git show c4767e8` has the removed file. It looped a 10 second clip of two synthesised sine bells at 659 and 493 Hz, with strikes at the same moments every time, whenever you were within 7 tiles of a port. A pure tone on a fixed timer is an alarm.

**What I tried.** I drew two scenes and a sail marker with existing paintings, portraits, fonts and buttons. No new art was needed (see section 4). Adding Ebitengine's `audio` and `audio/vorbis` packages built for macOS, Linux, Windows and the browser with no source changes. It added 0.7 MB to a 40.7 MB browser build. I did not play sound through a device or in a browser.

## 3. The design

### How much ceremony? Battle weight

Work out a weight at the first hostile turn or demand, and again when the duel opens. It can rise but never fall. The player never sees the number.

Use 06's visible strength `V = guns + floor(full hands / 5)`. That gives sloop 10, merchantman 15, brig 21, frigate 42. Let `r = their V / your V`.

| Test | Weight |
| --- | ---: |
| r below 0.5 / 0.5 to 0.9 / above 0.9 | 0 / 1 / 2 |
| A named person, or the captain who last beat you | +2 |
| Regard is −25 or lower, or 25 or higher | +1 |
| First fight against this hull or this calling | +1 |
| Your hull is at 40 or less | +1 |

| Level | Weight | Before the first gun | After the last gun |
| --- | --- | --- | --- |
| **Yield** | they give up when challenged | nothing | one card, about 6 seconds in all |
| **Skirmish** | 0–1 | sail marker, orders panel | one card with captain and prize together |
| **Battle** | 2–3 | plus chase drums, silence | three short pages |
| **Duel** | 4+ | plus the captain's portrait and one line | the full scene, up to 90 seconds |

Two overrides. A fight someone dies in always gets the page of names. A fight you lose always gets the full defeat scene.

### The weak trader: six seconds

Most encounters are this one, so it must be the fastest thing in the game. 01 and 06 decide whether they will yield.

1. You challenge in hailing range (one key). Your colours go up: 0.5 s, one snap of cloth.
2. Their sails drop and their flag comes down: 1.5 s. No drums, no portrait, no page of names.
3. One card with three choices: take the share, take it and share with the crew, let them go. Two key presses in total.

> *They heave to before you finish the sentence. Somebody over there has done this before.*

If it takes longer than six seconds plus reading, cut something.

### Beat 1: a sail

The map is seen from above, so the horizon is the edge of the screen. A ship 14 tiles away or closer, outside the view and with clear water between, gets a small board at the edge: a white sail, a bearing, a distance. It slides along the edge as you both move.

Detail arrives in steps. 06 owns the recognition distances. I use its draft: calling and hull at 10 tiles, load at 8, flag and identity at 6. My 14 is earlier and says only "a sail".

| Tiles | What you learn | Sample line |
| ---: | --- | --- |
| 14 | A sail and a bearing | "Sail. East, and not in a hurry." |
| 10 | Hull and calling | "Two masts. Brig. There's a hook on her pennant." |
| 8 | How she sits in the water | "She's riding high. Whatever she's after, she hasn't got it yet." |
| 6 | Flag | "Pirate colours. She's stopped pretending." |
| 6 | Captain, 1.5 seconds later | "That's Crowther. I know the patch in that topsail. I sewed it." |

**When to say nothing.** Density matters here. The [economy prototype](evidence/economy-prototype.md) put 56 merchants on a 280×280 map. A square reaching 14 tiles each way covers about 1% of that, so expect roughly one sail in range for half of all sailing time **[arithmetic, assumes even spread]**. So:

- A sail is silent and never stops travel by default. The marker is enough.
- The lookout speaks only when a ship turns towards you with intent, is a named person, is hostile to you, or matches a Hunt order.
- One spoken sighting per ship per crossing, and none within 10 seconds of the last. At most three markers, nearest first.
- When a hostile ship turns towards you, 06 stops accelerated travel and draws the intercept. This beat supplies the line, the sound and one automatic pause.

At level Yield or Skirmish the ladder still fills in the marker, without a voice.

### Beat 2: the chase

The numbers say today's approach is over before you can think. Full sail in a fresh wind moves 0.55 tiles a tick, or 2.2 tiles a second [code: `sailing.cfg`]. Two ships meeting head-on would cover 14 tiles in about 3 seconds.

**So a hostile approach runs at half speed.** When a Battle or Duel opponent is closing within 8 tiles, voyage time runs at 0.5×. Everyone slows down equally, so the chase is fair and the career calendar is unaffected. Head-on, 8 tiles now takes roughly 4 seconds at worst. A stern chase takes 20 to 40. F returns to normal speed, and that choice sticks for this chase.

**Show who is winning the chase.** Compare range now with range 20 ticks ago:

- `Gaining · they reach you in about 25 s`, or `Holding`, or `Opening`.
- Only show seconds while the trend has held for 20 ticks. Round to 5.
- Draw both predicted tracks as dots, as 06 asks. Reduced motion shows the same dots without movement.

**Camera.** On the voyage map, lean the view towards the pursuer by a third of the distance, at most 3 tiles across and 2 down, over 0.6 seconds. You see what is coming without losing your own ship.

**Sound.** One quiet drum pattern, only at Battle or Duel, only while closing. It stops within 2 seconds of losing them.

**Dull chases.** If range has changed by less than half a tile in 80 ticks, the officer on watch says so once, and the 0.5× rate ends. "Nothing in it, Captain. She'll have us or she won't, and not before dinner." Ending a stalemate belongs to 01 and 06.

**Getting away is a result.** One line, one log entry, drums out: "She's hauled her wind. She'll tell it as though she let us go."

### Beat 3: clear for action

01 opens the duel with paused orders. This beat dresses that panel. It adds no second screen.

- The view eases in over 0.8 s to 64 pixels per tactical length (L, a quarter of a tile in 01). The view is then about 16 × 11 L. Beyond 6 L apart, ease out to 40, which fits 01's 9 L escape distance in any direction. Keep the midpoint of the ships centred and both at least 1.5 L inside the edge.
- This needs a real zoom in `internal/world/render.go`, which currently draws every tile at a fixed 64 pixels [code]. Share the work with 01's NC-1.
- Left: the opponent. Hull, flag, calling. Portrait and one line at Duel level only.
- Right: wind and your orders, from 01.
- Bottom: one line from an officer who has something to do with it. Pick by role: gunner, boatswain, surgeon, first mate. If there are no officers, the hands speak collectively.
- Sound: one boatswain's pipe, then running feet, then gun ports. Three seconds, once. It plays under the panel and never delays Enter.

Sample officer lines:

- Gunner: "Round in both sides. I've told them nobody fires on their own account. I've told Pell twice."
- Surgeon: "Table's clear. I'd like it to stay that way, but I've put sand down."
- Boatswain: "She turns like a barn. If we're behind her, stay behind her."
- No officers: "Somebody has thrown the breakfast over the side, plates and all."

Sample opening lines from an opponent, at Duel level: "You have my cousin's ship and my cousin's coat." / "I was told you were taller." / "Strike now and I'll say it was fog."

### Beat 4: the silence

This is the beat to get right. It starts when orders are given and ends when anyone fires.

- The drums stop. No notices, tips, trade messages or customs lines may appear.
- What is left is water along the hull, one timber creak, and the ordinary map. Sounds are single clips at uneven gaps of 5 to 11 seconds, picked from at least four.
- The interface shrinks to range, wind, and which sides are loaded.
- One quiet line at most, and only in a Duel, after 6 seconds: "Nobody is talking. Even the cook."

**It is never a forced wait.** You can fire on the first step 01 allows. The silence lasts as long as both captains hold their nerve. With 01's draft speeds of 0.2 to 0.3 L/s, closing from 6 L to 2 L should take around 10 to 20 seconds without help from me [arithmetic].

**The first broadside ends it.** Once per battle, the first volley by either side gets a bigger moment: a brighter flash at the ports, a full bank of smoke, the loudest cannon clip, a 4 pixel shove of the camera away from the guns lasting 0.25 s, then the battle drums. Every later volley is a size smaller.

### Beat 5: the fight, and its turning points

**Damage must be visible on the ship before it is visible on a bar.**

| Event from 01 | On the map | Sound | Text |
| --- | --- | --- | --- |
| Volley fired | Flash at each firing port for 0.1 s, smoke that drifts downwind for 3 s | Cannon, near or far | none |
| Round hits | Splinters, a dark scar on that side of the hull | Wood crack | none |
| Chain hits | Holes in the sails, a yard hanging | Canvas tear | none |
| Grape hits | Scatter across the deck, no gore | Hard rattle | none |
| Miss | A splash where it landed | Water slap | none |
| Sails at 25 or less | A mast drawn broken, trailing over the side | Long crack | yes |
| A side reloaded | That arc brightens | Tackle click | none |

Smoke drifts with the real wind, so it helps you read the wind too. It must never hide a ship, an arc or a warning. Cap its opacity at 45% and keep it under the interface.

**Turning points.** The game speaks when the fight changes. Lines sit in a fixed strip above the battle panel with the speaker's portrait. They never pause the game.

- One line at a time, at most one every 6 seconds and six per battle.
- If several are due, use the highest in the list below and drop the rest. Never queue old news.
- Each kind of line fires once per battle, except an officer being hit.

| Order | Moment | Sample lines |
| ---: | --- | --- |
| 1 | One of your officers is hit | "Hailey's down. She says she isn't." |
| 2 | They rake you | "That came in the windows and went out the front." |
| 3 | You rake them | "Straight down her length. I saw daylight through her." |
| 4 | A mast goes | "There goes her topmast. And her temper." |
| 5 | A side falls silent | "Her port guns have stopped. Nobody's shouting over there. That's worse." |
| 6 | Resolve drops past half | "They're looking at their boats." |
| 7 | They waste a broadside | "She's fired at nothing. That side's empty for a quarter of a minute." |
| 8 | Someone runs aground | "She's touched. Oh, that's a shame." |

Any time quoted must be 01's nominal reload for that hull, in words. No line may state a fact the rules do not support. No line may praise a random hit.

### Beat 6: they strike

01 says when. No new shots after that, but shots already in the air still land first. The world clock is already stopped.

1. **0 to 0.4 s.** After the last shot lands, everything goes quiet. Smoke keeps drifting.
2. **0.4 to 2.9 s.** Their flag comes down the staff. Their sails go slack.
3. **2.9 s.** One cheer from your side. It is a crowd, a little ragged, and it plays once. At 25% crew or less, there is no cheer. "Somebody starts a cheer. Nobody has the breath to finish it."
4. The scene opens. Enter skips straight here at any time.

You never have to chase a beaten ship to collect your win. The current 24-tick race to come alongside goes.

### The victory scene

The order matters: **the dead, then the captain, then the prize.** You decide what to do with them while you can still see the list. [belief]

**Page 1. The count.** Cabin or deck painting, dimmed. No numbers in the title.

> **The roll**
>
> {officer} reads it by the wheel, because the light is better there.
>
> *Tobias Pell. Anne Marrow. Little Jorge, who was the tall one. Edmund Firth.*
>
> *Seven more are below. The surgeon thinks five.*

Ordinary crew stay collective, as [AGENTS.md](../../AGENTS.md) requires. The names are made when the scene is made, printed here and in the log, then forgotten. They have no portrait, statistics or place in any crew list. Show at most eight, then "and eleven others". Two in every roll may carry one short remark. An officer who dies gets their own page, portrait and memorial entry.

When nobody died: "**The roll.** Every name answers. {officer} reads it again, to hear it."

**Page 2. The captain.** Portrait, one physical detail, one line, one choice. This is the page in the mock-up in section 4.

| Choice | On screen | What it sends to other documents |
| --- | --- | --- |
| **Let them go** | "Give {captain} the sword back, and a boat" · *They will remember it* | `Released`: regard up, a friendly witness |
| **Ransom** | "Keep the sword. Ransom the captain" · *Paid in port. Takes a berth* | `Ransomed`: gold on delivery, mild dislike |
| **Kill** | "Hang {captain} from the yard" · *Everyone will hear* | `Killed`: infamy, crew unease, a family or nation that knows |
| **Offer a place** (later) | "Ask {captain} what they'd want to sail with you" | `Recruited`: only if 04 and 06 say they would accept |

Values belong to 03 to 06. Hide Ransom until 03 sets a price; no draft has one yet. The card shows known costs as numbers and says when a consequence is uncertain. Do not call any choice good or evil.

Sample captains:

> {captain} climbs the side without help and holds out a sword, hilt first. There is a thumb missing from the glove.
> "You had the wind and you waited. Nobody told me you could wait."

> {captain} has put on a clean shirt for this.
> "Twenty-two hands. I'd like them kept together, if it's all one to you."

> *(They beat you last time.)* {captain} laughs, once, and stops because it hurts.
> "One each, then."

And the results:

> **Released.** The boat pulls away in good order. After a while somebody over there starts counting the stroke out loud. It's {captain}.

> **Ransomed.** {captain} asks which hammock, and whether it's the one by the pump. It's the one by the pump.

> **Hanged.** It takes longer than you'd think. The hands go back to work without being told to, and nobody sings until Thursday.

**Page 3. The prize.** 03 supplies what is aboard and what each choice is worth. Show hull state, cargo, and hands needed against hands you have left.

1. *Take the cargo and let her go.*
2. *Take the ship.* Needs hands for both ships and an officer to command her. [08](08-open-sea.md#os-1b--taking-a-ship) has the rules. Disabled with a reason if you can't: "Needs 8 to sail her and 8 to sail yours. You have 14."
3. *Burn her.* Only offered in a Battle or Duel, and only after everyone is off.

> She's a better ship than yours. Everyone aboard has noticed, and everyone is being polite about it.

At Skirmish level, pages 2 and 3 become one card with "Take the cargo, release the crew" already selected.

**Page 4 is the sea.** The view returns, repairs start, one line goes in the log, and time restarts at 1× when you give an order. No statistics screen.

**The news gets there first.** 06 decides who has heard and when. When you next dock at a port that knows, put one line on the quay page. Match it to what you did:

- Released: "The boatman won't take your money. His brother was in {captain}'s boat."
- Ransomed: "There's a clerk waiting on the quay with a purse and a form. He'd like you to sign for the captain."
- Hanged: "The quay goes quiet from the far end. It reaches you about when you've tied up."
- Nobody could have told them: "The harbourmaster asks what happened to your rail. You find you can say whatever you like."

One line per port per battle, and only for the most recent.

### The defeat scene

**Page 1. The line breaks.** Losing must include a choice. 01 already warns at 20 resolve and forces a strike at zero. I ask that the warning stop the fight once, at 20 resolve or 15 hull, whichever comes first. The panel has no timer. It says what you stand to lose.

> **{enemy} has your stern, and knows it**
>
> Eleven on their feet. One side still loaded. The boats are whole, which is more than you can say for the ship.

1. *Strike.* "Lose the ship and cargo. Most of you live. {captain} decides where you wake."
2. *One more pass.* "Fight on. You won't be asked again."
3. *Take to the boats.* "Lose the ship and most of a year. No prison, no ransom." This is 05's "Sunk" row, chosen on purpose.

If resolve reaches zero after that, the crew decides for you: "The colours come down. You didn't give the order. You don't ask who did."

If the hull goes first there is no striking, only the boats. A grave wound to the captain uses 05's own card on this same screen.

**Page 2. Somebody stays.** Only when you take to the boats, only if 04 says an officer aboard would do this for you, and never more than once per lost ship.

> {officer} has tied the wheel and is loading a pistol with a good deal of care.
>
> "Somebody has to look busy up here or they'll fire on the boats. Go on. I've a much better view."

1. *Let {officer} hold the deck.* "More hands get clear. You may not see {officer} again."
2. *Order {officer} into the boat.* "They'll fire on the boats."

The player chooses this. The game never takes an officer without asking on this page. Starting values for 04 and 05: 60% of hands get clear if the officer stays, 35% if not. The officer's fate is rolled at that moment and saved, but shown only as "nobody saw". Later they are dead, a prisoner to be found, or sailing for somebody else.

**Page 3. The water.** The painting cuts to black for 2 seconds. One long wash of surf. Then the ship's name and her dates, if she has a name: "*Second Thought*. Fourteen months." Enter skips.

**Page 4. Waking.** The place follows 05's loss table, which also sets the time lost.

| 05's row | Where you wake | Painting we have | Opening |
| --- | --- | --- | --- |
| Sunk, or took to the boats | **Another deck** | `scene-ship.jpg`, bottom right | "A trader, salt cod by the smell. 'We nearly didn't stop,' says the mate. 'You were waving like a rich man.'" |
| Struck to a pirate, or wrecked | **A beach** | `scene-island.jpg`, bottom right | "Sand in your mouth. Somebody is going through your coat, and stops when you cough. 'This one's a captain.' A pause. 'Was.'" |
| Struck to a trader or privateer | **Their hammocks** | `scene-ship.jpg`, bottom left | "You're given a bowl, a hammock and a look. The hammock is the one by the pump." |
| Taken by a hostile nation | **A cell** | `scene-island.jpg`, bottom left (night fort) | "The last person in here scratched up a calendar. They gave up in March." |

**Knowing who did it.** The waking page must state four facts from saved data: the captain, their ship or hull, the place, and why they were after you.

> The *Second Thought* is on the bottom off Crown Reef. {captain} put her there, over a hold of cloth. {officer} held the deck while the boats got clear.

If the winner was nobody in particular, ask 06 to keep them as a person from now on. The captain who beat you should turn up again, richer, and probably in your coat. Keep one such captain at a time. A new defeat replaces the old one unless they are already one of the major people.

**Page 5. The first thing you do.** Two questions, each a one-line answer, then 05's recovery begins. Never end this scene on "Voyage lost" or "Load save".

1. *Ask who else came ashore.* Lists surviving officers by name and hands by count. If someone stayed: "Nobody saw {officer} after the mainmast went. Two people say so, and they don't look at each other."
2. *Ask where {captain} was bound.* Marks the last known heading. "South. Laughing, the boy says. He might have made that up."

If the captain dies, 05 owns the ending. This document supplies pages 1 to 3 only.

### Writing rules

Read section 6 of the [crew events report](evidence/crew-events-prototype.md) first. Its voice is right: dry, physical, unsentimental.

- One specific object per scene. A glove, a bowl, a coat.
- Say what people do. Never say what they feel, or what you feel.
- The joke comes from the crew's restraint. Never joke about the dead.
- No more than 45 words per page before the choices. No exclamation marks. Voice lines are 14 words or fewer.
- British spelling. "Colours", as `homecoming.go` already has it. The log currently says "struck colors".
- Avoid he and she unless the person's record says which. Trader names are generated without one, so repeat the name or use "they".
- Pick variants with a hash of voyage seed, battle number and slot. Never draw from the wind or trader random streams, or replays change.
- Skip any variant used in the last two battles. Three per slot is enough to start, and always leaves one to pick.

### Skipping, saving and edge cases

- **Enter** finishes the current animation, then turns the page. **Hold Enter** for 0.6 s jumps to the next choice. Nothing skips a choice. No scene has a time limit.
- Choice keys are ignored for the first half second, because 1 to 3 also set sails.
- Settings has **Battle scenes: Full / Short**. Short uses the Skirmish card for everything except officer deaths, defeats and major people.
- Saving mid-scene stores the page and the answers already given. Each answer applies once. Quitting during the fight itself restarts the battle, as 05 says.
- The enemy sinks: skip the captain's page unless 01 reports them alive. "There are nine people in the water. You have room for nine, if nobody minds sharing."
- Both strike or sink together: 01 says mutual loss gives no prize. Show the defeat scene, and let the waking page say what became of them.
- They escape, or you do: no scene. One line, one log entry.
- You attack someone who has already struck: no cheer. The roll is read by nobody. "{officer} has gone below."

### Sound

> **Owner's decision, 26 December 2026.** The game has music, not only drums, and a quiet bed of sea or harbour under it. Songs loop without a seam and are long and varied enough not to grate. Gulls go with the sea, but rarely. Each kind of shot has its own report. The tavern has recordings of a real pub under its song. These layer over the music, or play alone where there is none. [What is built](evidence/sound.md) replaces the principle of silence, rules 1 and 2 of "No more beeping", the "Drums only" line, the Ogg format and the 4 MB budget below. The rest still stands, above all the silence before the first gun.

**Principles.** Sound marks a change. Silence is the default. Every sound has something on screen that says the same thing.

**Engine.** Use Ebitengine's `audio` package, which mixes players for us. Do not go back to using `oto` directly. One context at 48,000 Hz, created on first use and never when muted. Short effects are decoded to memory at start. Drums stream from Ogg Vorbis. If the device fails, log it once and carry on silently. Browsers hold sound until the first key or click, so the title screen's first press must start it. Test that by hand.

**Flow.** The drama layer writes cues to a list. After `Update`, the sound layer reads the list and empties it. The simulation never imports audio, waits for it, or asks if it finished.

```
01 moments ─────┐
voyage tick ────┼─► []Cue ─┬─► effects (map)
scene pages ────┘          ├─► turning-point strip
                           ├─► sound, if enabled
                           └─► captions, if enabled
```

**Mixing.** Three volumes: Master, Effects, Music, each 0 to 10, defaulting to 8, 8 and 5. Limit to 12 voices. When full, drop the oldest quiet one. The same cue cannot restart within 80 ms. A broadside plays one clip built for its size, never one clip per gun. Keep three takes of each common effect and never repeat one twice running. Drop music to 40% under a turning-point line. Peaks no higher than −6 dB per file, music about 12 dB under a cannon.

**States.** Pausing lets effects ring out, blocks new ones and drops music to 40%. Accelerated travel plays only warnings. Losing window focus silences everything. Loading a save never replays old cues. **Mute** is the S key on Help, as before, and it is one press on the title screen too.

**No more beeping.** Every new sound must pass this list:

1. No continuous ambience. No wind, sea or harbour bed.
2. Nothing repeats on a fixed timer except drums inside a battle.
3. No pure tones. Bells and pipes are recordings, played once per event.
4. Any looping drum track is at least 45 seconds, ends when the fight does, and is followed by at least 60 seconds without music.
5. A person listens to ten minutes of ordinary play through laptop speakers before it merges. If they name a sound as annoying, it goes.

**Music.** Drums only. Two tracks: a sparse chase pattern of about 45 seconds and a fuller battle one of about 70, each with a short ending.

**Where to get it.** Best first: record it yourself (canvas, planks, chain, a slammed trunk). Then CC0 recordings. Then CC BY, with credit. Freesound offers CC0, CC BY and CC BY-NC, and [its FAQ](https://freesound.org/help/faq) explains each. Avoid CC BY-NC and the retired Sampling+ licence. Avoid commercial bundles such as Sonniss for now. Secondary sources say games may use them but raw files may not be redistributed, and this repository holds its raw files. Read the current licence before relying on either. Keep `assets/audio/CREDITS.md` with file, author, link, licence and date for every clip, and copy it in `scripts/package.sh` as the font licence is today.

### Accessibility and reduced motion

- **Captions**, off by default: `[cannon, close, port side]`, `[their colours come down]`. They use the turning-point strip.
- **Flashing.** WCAG asks for [no more than three flashes in any second](https://www.w3.org/WAI/WCAG22/Understanding/three-flashes-or-below-threshold.html). Allow two port flashes a second across both ships, never full screen, no saturated red.
- **Reduced motion** removes the camera shove, lean, eased zoom, smoke drift and rocking. The view cuts instead. A volley shows a still puff and a line to its target. Flags change state at once. Today it hides the player's shot trail completely (`battleMotion`), which loses information. Show the still version.
- **Colour** never carries meaning alone. Hatch danger areas, dash ranges, and give each flag its pattern.
- **Reading time.** A line that disappears stays for 2.5 seconds, or 1 second plus 1 for every 15 characters, whichever is longer. Pages wait for a key.
- Everything works from the keyboard, the mouse, and muted.

### Worked example

You have a sloop, 14 hands, 20 cloth in the hold, and one officer, Hailey. Last year a pirate called Crowther took a ship from you.

| Clock | What happens |
| ---: | --- |
| 0:00 | A small sail on the right edge. `A sail · ENE · 13 tiles`. No sound. You carry on. |
| 0:03 | Ten tiles. "Two masts. Brig. There's a hook on her pennant." |
| 0:04 | She turns towards you. Time drops to 1×, one pause, her track drawn across yours. Weight: r is 21/10, so 2. First brig, +1. That's a Battle. |
| 0:10 | You turn for the reef. Within 8 tiles time halves and the drum starts. `Gaining · about 15 s`. |
| 0:16 | Six tiles. Pirate colours, then a name. "That's Crowther. That's our old bell, too." +2 for the captain who beat you. It's a Duel. |
| 0:25 | Alongside. Crowther wants half the cloth. You refuse. Paused orders, view closes in. "You again. I'd have dressed." |
| 0:40 | Silence. You both hold for 14 seconds. She fires first, from 5 L. Splashes. "She's fired at nothing. That side's empty for a quarter of a minute." |
| 1:05 | You cross her stern at 2 L. "Straight down her length. I saw daylight through her." |
| 3:10 | Her flag comes down. A ragged cheer. |
| 3:15 | The roll. Four names. You read them. |
| 3:35 | Crowther holds out a sword. You give it back. |
| 3:50 | You take the powder and let her go. A brig needs 16 hands. You have 9 on their feet, and you spend a month thinking about it. |

Months later a boatman in Rum Harbour won't take your money.

## 4. Sketches

![Tension, sound and control through a duel](sketches/02-tension.svg)

**Mock-ups [tried].** Drawn in a scratch copy with today's assets and drawing code. Text and layout are placeholders.

A distant sail at the edge of the view:

![A sail marker at the edge of the sailing view](sketches/02-sail-mock.png)

The captain comes aboard:

![Victory scene with a portrait, three lines and three choices](sketches/02-victory-mock.png)

Waking on a beach. This was drawn before 05's loss table: a sinking now wakes you on another ship's deck, and the time shown would be months:

![Defeat scene on a beach with two questions](sketches/02-defeat-mock.png)

**The silence.** Note what is missing.

```
┌──────────────────────────────────────────────────────┬────────┐
│                                                      │  wind  │
│                        ▲ her                         │   ↘    │
│                       ╱                              │        │
│            · · · range you can hit at · · ·          │        │
│                                                      │        │
│               ◄ you                                  │        │
│                                                      │        │
│   4.6 L          PORT ■ round     STARBOARD ■ round  │        │
└──────────────────────────────────────────────────────┴────────┘
```

**A turning point.** The strip is always in this place and never covers a ship.

```
│  ╭──────╮                                                      │
│  │ face │  "Straight down her length. I saw daylight."         │
│  ╰──────╯                                                      │
├────────────────────────────────────────────────────────────────┤
│  battle panel (01): four tracks, resolve, sides, orders        │
```

**Page order.**

```
            they strike                       you are breaking
                 │                                  │
        colours come down                ┌──────────┼───────────┐
                 │                    Strike   One more pass  Boats
             The roll                    │          │           │
                 │                       │   (win, or crew   Somebody
            The captain                  │    strikes, or     stays?
       ┌─────────┼────────┐              │    she sinks)        │
    release   ransom    kill             └────┐               ┌─┘
       └─────────┼────────┘                 The water ────────┘
             The prize                         │
                 │                          Waking
          back to the sea                      │
                 │                      Who? and Where?
       news in the next port                   │
                                       05 takes over: recovery
```

## 5. How it connects

**One stream drives everything.** 01's draft already produces a list of `Moment`s in step order, with kind, actor, battery, shot, range, hits, geometry and changes. Use it live, as each one happens. Do not invent a second battle event type. The drama layer turns moments, voyage changes and scene pages into its own small cue:

```go
type Cue struct {
    Tick    int     // battle step or voyage tick, for ordering only
    Kind    CueKind // CannonNear, WoodHit, Splash, MastCrack, ColoursDown, Cheer...
    Side    GunSide // port, starboard or none
    At      Point
    Urgent  bool    // plays even at accelerated speed
    Caption string
}
```

Derive the rest from moments: a rake from `geometry`, a wasted volley from a release followed by no hits, a silent side from guns at zero, a broken mast from the 25-sail threshold. Cues are output only. A battle with every cue ignored must end the same way.

| With | I need | I give |
| --- | --- | --- |
| **01** | `Moment`s live and in order. Range, loaded sides, predicted tracks. One stop at the last stand. In `BattleResult`: `endCause`, `dead`, `newWounded`, `officerWounds`, `prize`, witnesses, and whether the enemy captain lives | Camera, effects, turning-point text. `LastStandChoice{Strike, FightOn, Boats}`. Boats needs an `abandoned` end cause |
| **03** | `PrizeOffer`: cargo, hull, hull state, hands to sail, each option's value, a reason if disabled. Ransom price. Ship name if ships have them | `PrizeChoice` |
| **04** | Officers aboard with role, loyalty and whether they `WouldStay`. How many wounded die (01 has no deaths in its first slices, so until then every name answers). Event engine | `SacrificeChoice`, fallen names as text, morale moments |
| **05** | Loss row, months about to pass, who survived, last words | `DefeatStory`: who, where, why, who stayed. Then control passes |
| **06** | Recognition distances, calling, regard, portrait, a pronoun or none, what a port has heard. A lasting record for whoever beat you | `CaptainFate{Released, Ransomed, Killed, Recruited}`, witnesses |
| **07** | One scene screen, a place to emit cues, `interrupt(reason)`, saved scene state, audio in the browser | Sound layer behind an interface that can be empty in tests |

**Saved state.** `Scene{Kind, Page, Battle result, Answers, Text picks}`. Also last three text picks per slot, and the captain who last beat you, by ID.

**One screen, not five.** All pages use one new view that takes data: painting, small heading, heading, face, lines, choices. 04's events should use the same one. It replaces the battle paths through the hail and loss screens.

### Asset list

| Asset | Source | Needed by |
| --- | --- | --- |
| Paintings for deck, cabin, hammocks, helm, beach, night fort | Exists in `assets/menu` | BD-1 |
| Portraits for captains | Exists. 06 assigns them. | BD-5 |
| Flash, smoke, splinters, scars, torn sails, broken mast, lowered flag | Drawn in code, in `exchange.go` and `ship.go` | BD-3 |
| Sail marker | Drawn in code | BD-2 |
| 9 cannon clips: near, far and first, three takes each | CC0 | BD-4 |
| 3 each: wood hit, splash, canvas tear, creak, water | CC0 or home recording | BD-4 |
| 1 each: grape rattle, mast crack, tackle, pipe, feet and ports, flag, surf | CC0 or home recording | BD-4 |
| 2 crowd cheers | Record friends, or CC0 | BD-5 |
| 2 drum tracks with endings | Commission, record or CC0 | BD-8 |
| About 90 short lines of text | Written by hand | BD-1 to BD-9 |
| Painting: a deck after a battle, without a skull flag | New. The first art worth paying for | after BD-6 |
| Painting: inside of a cell | New, optional | after BD-6 |

The existing sunset deck, cabin and beach paintings show a skull flag, which is odd for an honest trader. Crop or darken until there is a replacement. Budget: all audio under 4 MB.

## 6. Build slices

The order follows P5: the duel comes first. BD-1 and BD-2 work with today's battle, so they can land while 01 is being built. File names are likely, not fixed.

| ID | Goal and scope | Files | Script checks | A person should notice | Stop rule | Needs |
| --- | --- | --- | --- | --- | --- | --- |
| **BD-1** | **Say who did it.** One data-driven scene screen. Today's battle win and battle loss use it. Fix the shoals message. | new `scene.go`, `scene_data.go`; `hull.go`, `battle.go`, `overlay.go`, `input.go`, `action_bar.go` | Sunk by fire names the rival. Sunk on a shoal still says shoals. Every text fits at 1280×800 with the longest names. Save and reload on each page. | After losing, they can say who sank them | Stop if the screen needs special cases for a second scene | none |
| **BD-2** | **A sail.** Edge marker, ladder, speaking rules | new `sighting.go`; `chart_mark.go`, `watch.go` | No marker for a ship in view or behind land. One spoken line per ship per crossing. Peaceful ships never change travel speed. Replays match with markers on or off. | They point at the marker and ask what it is | Remove the voice if players sail past it three times without looking | 06 pennants improve it |
| **BD-3** | **See the damage.** Cue list, flash, smoke, scars, torn sails, lowered flag, battle camera, reduced motion | new `cue.go`; `internal/world/exchange.go`, `ship.go`, `render.go` | Same result with cues dropped. At most two flashes in any second. Smoke opacity cap. Both ships in frame at every step of 100 duels. | They can tell who is losing with the bars covered | Stop adding effects when that is true | 01's first duel slice |
| **BD-4** | **Hear the guns.** Sound layer, effects, volumes, mute, captions, credits | new `sound.go`, `assets/audio/`; `settings.go`, `help.go`, `scripts/package.sh` | Muted start opens no device. No cue starts within 80 ms of itself. Nothing plays at 8× except warnings. Every clip has a credits line, starts and ends at zero, and peaks under the limit. | They flinch at the first broadside. Nobody says "beeping" | Ship silent rather than ship a sound a listener dislikes | BD-3 |
| **BD-5** | **They strike.** Colours, roll, captain with three fates, prize, weak-trader card, weights | `scene_data.go`, `demand.go`, `mercy.go`, `battle.go` | Each answer applies once across save and reload. Yield takes 2 key presses and 6 s or less. The weight table gives the listed levels. Names never enter crew data. | They hesitate on the captain's page | If testers skip the roll twice running, shorten it to one line | BD-1, 01 results, 03 values |
| **BD-6** | **You lose.** Last stand, somebody stays, water, waking, two questions, handover | `scene_data.go`, `succession.go`, `memorial.go` | All routes reach 05's recovery. None ends at Load save. No officer dies without a choice on that page. The four facts are always present. | They say the captain's name, and what they'll do about it | If players quit here, stop and fix 05's recovery before adding text | BD-1, 01 last stand, 05 recovery |
| **BD-7** | **The long breath.** Half-speed approach, trend, camera lean, orders panel, silence, turning-point lines | `travel.go`, `pursuit.go`, `battle_ui.go`, new `turning.go` | No notice between orders and first gun. One line per 6 s, six at most. Half speed starts and ends by rule. | They go quiet before the first gun | If half speed feels like lag, remove it and use one pause | BD-3, BD-4 |
| **BD-8** | **Drums.** Two tracks and their endings | `sound.go`, assets | Never plays outside a Battle or Duel. Silent during the silence and scenes. | They miss it when it is off | If nobody misses it, delete it | BD-7 |
| **BD-9** | **The news got here first.** Quay lines, rematch lines, whoever stayed behind | `scene_data.go`, `dock_ui.go` | A port never knows what no witness could tell it. One line per port. | They retell it to someone else | Stop at three variants per outcome until players see repeats | BD-5, BD-6, 06 news |

**First complete duel** means BD-1, 3, 4, 5 and 6. BD-2 and BD-7 make it better. BD-8 and BD-9 can wait.

**Cut for good, unless the owner asks:** voice acting, animated characters, slow motion, a replay camera, boarding cutscenes, gore, weather music, a separate score for each nation.

**Checking it with people.** After BD-6, sit with three players through one win and one loss each. Say nothing. The next day, ask them who they fought and what happened to that captain. If two of three can answer, it works.

## 7. Risks and what would prove us wrong

| Risk | How we'd know | What to do |
| --- | --- | --- |
| **The scenes wear out.** The tenth duel reads like the second. This is the biggest risk. | Players hold Enter before the first line is up | Lower the weights before writing more text. Rarity costs nothing. |
| The fight underneath is dull | People like the scenes and avoid the battles | Stop this document's work. Fix 01. |
| The silence reads as a hang | Players press keys at random or ask if it froze | Keep the wake, range and wind moving. Add one creak earlier. |
| Half speed feels like lag | They mention stutter | Use a single pause instead |
| Reading names feels manipulative, or silly | Laughter, or "who?" | Drop the remarks first, then show only the count |
| Killing is the obvious best choice, or never chosen | One fate above 80% across players | 03 and 06 change the values. The text stays neutral. |
| Sound annoys again | Anyone reaches for mute in the first ten minutes | Remove the last sound added |
| A defeat scene makes players reload an older save | They reload even after recovery exists | The loss costs too much, or recovery starts too slowly. That is 05's to tune. |
| Painted scenes and pixel sea feel like two games | They say so unprompted | Dim the paintings, keep scenes short. Do not redraw the sea. |

Scripts can prove the text fits, the save resumes and the lines are true. They cannot prove any of it lands.

## 8. Open questions for the owner

1. **Can you execute a beaten captain?** Recommend yes: off-screen, plainly written, with lasting consequences. Without it, mercy means less.
2. **Should the dead be named?** Recommend yes, in that one scene and the log only. The crew stays collective everywhere else.
3. **Is choosing to leave an officer behind too harsh?** Recommend keeping it, always as the player's choice and with a chance they come back.
4. **Is there a budget for one or two paintings and two drum tracks?** Recommend waiting until BD-6 has been played. Everything before that works with what we have, plus free sounds.

## 9. Requested changes to the foundation

1. **Say that notable moments are readable during the fight, in order, as well as in `BattleResult`.** Sound, damage and turning points need them live. 01's draft already works this way. Reading them must never affect the result.
2. **Separate "captured" from "struck" in `BattleResult`.** Struck is how the fight ended. Captured is what the winner did next, and that is chosen in this document's scene. 01's draft already keeps most of these apart. Suggested endings: struck, boarded, sunk, abandoned, escaped. The fate of the ship and captain should be a separate value sent afterwards.
3. **Say that a losing player gets one choice before resolve strikes the colours.** The foundation says resolve "decides when a captain strikes". For the player, that should follow a chance to decide.
4. **State that naming the dead does not break "keep ordinary hands collective".** Otherwise a later reader will remove one or build the other into a crew list.
