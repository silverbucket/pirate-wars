# Sea events: can crew, trust, standing and cargo interrupt a voyage?

**Short answer: it can interrupt the voyage, but it can't yet make the choice hard.** The state is rich enough to pick the right scene, fill in the names and bring a choice back later. That part works. The choices rarely hurt, because ordinary sailing never puts any of that state under pressure. Fix the pressure before writing 40 more events.

Labels: **[measured]** has a command and n. **[observed]** is from code or a screenshot. **[opinion]** is mine. Bots pressed the keys. No human has played this, so nothing here is evidence of fun.

## 1. Findings

### No state is under strain [measured]

Share of sea ticks spent in each condition, events off, 30 seeds × 20 crossings, about 110,600 ticks per bot (`TestSeaStateAudit`):

| Condition | Courier with 50g | Courier starting with 8g |
|---|---|---|
| Morale below 40 / 40–74 / 95 or more | 0% / 0% / 62% | 0% / 15% / 45% |
| Wages owed | 0% | 4% |
| Purse below next pay | 0% | 9% |
| One meal left or less | 0% | 0% |
| Any flag below neutral / any flag at +3 | 0% / 73% | 0% / 73% |
| Officer trust below 0 / +3 or more | 0% / 66% | 12% / 52% |
| Favour done, promise, fear or supper | 0% | 0% |
| Wounded, sick, or hull below 75 | 0% | 0% |

Three mechanisms refill whatever an event takes [observed]:
- On-time pay gives +1 trust (`upkeep.go:85`, capped at +3) and at least +5 morale (`profile.go:43`).
- Each delivery gives +1 standing (`courier.go:34`, capped at +3).
- Letters pay more than wages and food cost.

These bots only deliver letters. A pirate, or a player who hires, trades and boards ships, would strain more of this state. I did not measure that.

### Which state can drive events, and where the writing is now [observed]

| State | Can it drive events? | Where the player finds it today |
|---|---|---|
| Officer background and goal (`ambition.go`) | **Best source.** Known from the first tick, six distinct people | Company (K) → Bonds (Z) |
| Letter, port flag and rival flag (`courier.go`, `commission.go:11`) | **Strong.** Always present, has a deadline and a place | Dock screen |
| Rum in the hold | **Strong** if the player trades | Merchant screen |
| Trust (`trust.go`) | Good as a consequence, weak as a trigger because pay refills it | Bonds, as a sum |
| Arrears, food, morale (`upkeep.go`) | Good, but almost never strained | Side panel, stores |
| Promise (`pledge.go`) | Good. It already returns on payday | Mutiny hearing only, then a Bonds line |
| Supper and "after the watch" (`supper.go`, `after_watch.go`) | Finished scenes with real choices | Dock, buy a good, Recruit (H), Crew requests (C), Give (F), then K, Z, Space |
| Homecoming (`homecoming.go`) | Finished scenes with real choices | Same chain, plus the ambition, then K, Z, 4 |
| Former captain (`former.go`) | Strong but rare. Only after a companion is dismissed | A 2.5 s banner, then a hail |
| Wounds, fear (`wounds.go`) | Strong. Only after boarding | Banner, then K, X |
| Wrecks (`wreck.go`) | Good link to the diver | A 2.5 s banner |
| Captain's log | An output. Stores one line, no story text | G |

`mutiny.go` is the only place where crew state already stops the ship and asks a question. I copied its pattern. The cheapest next win is to **make supper, after-the-watch and homecoming come to the player as sea events**. That writing already exists.

## 2. What I built

| File | Lines | Purpose |
|---|---|---|
| `sea_event.go` | 548 new | Types, scheduler, delayed outcomes, screen, save checks |
| `sea_event_data.go` | 258 new | Every event, as data |
| `voyage_save.go` | +9 | Saves event randomness, pending outcomes and history |
| `main.go` | +5 | State, seeded source, one call at the end of `processTick` |
| `input.go` +4, `steering.go` +3, `dock_ui.go` +2, `overlay.go` +2, `action_bar.go` +1 −1, `cmd/world/world.go` +1 | | Wiring |
| `sea_event_test.go` | 210 new | Text fits, replay, save/load, stray keys |
| `zz_sea_probe_test.go` | 376 new | Bots and audit |
| `capture_tool_test.go` | +71 −2 | Event shot list, offscreen capture |

Changes to existing game files come to 27 lines added and 1 removed.

How it behaves:
- From 25 ticks after leaving port, it rolls 1 in 12 every 10 ticks. That allows one event per crossing, or a second after a full day at sea.
- It stays quiet in the guided voyage, in fights, chases, beside ships and near the destination.
- The least-seen eligible event is picked first. General events wait 6 days before repeating. Officer events fire once per officer.
- One price record is drawn, checked for affordability and applied. The screen cannot promise something the code does not do.
- Outcomes return on arrival, on payday or some hours later at sea. The roll is made at the moment of choice and saved.
- An event can sour a port to −1 but never close it.
- Keys 1–3 also set the sails, so a card ignores input for its first half second.

There are five main events, one follow-up (`thief`) and an officer event with six versions. That makes 12 scenes. Full text is in section 6.

## 3. Results

Raw output is in `results/`. Everything is reproducible by seed.

```
go test -run TestSeaProbeShort    -v .   # 40 seeds x 6 crossings, 3 bots, 4 policies
go test -run TestSeaProbeLong     -v .   # 20 seeds x 40 crossings
go test -run TestSeaProbeStrained -v .   # 40 seeds, starts at 45 morale, 8g, 1 ration
go test -run TestSeaStateAudit    -v .   # state audit
```

### Rate and spread [measured], choosing at random

| Bot | Crossings | Events per crossing | Spread | Repeats within a run |
|---|---|---|---|---|
| Letters, 6 crossings | 240 | 0.48 | seal 33, adrift 30, passenger 30, officer 23 | 15 of 116 |
| Letters + 3 rum, 6 | 240 | 0.58 | adrift 30, officer 27, passenger 27, cask 26, seal 24, thief 5 | 17 of 139 |
| Starts with 8g, 6 | 240 | 0.52 | adrift 31, passenger 28, seal 28, officer 27, purse 11 | 15 of 125 |
| Letters, 40 crossings | 800 | 0.37 | seal 95, passenger 94, adrift 93, officer 17 | **230 of 299** |
| Letters + 3 rum, 40 | 800 | 0.48 | seal 91, cask 90, adrift 89, passenger 88, officer 18, thief 8 | **292 of 384** |

- The same event never came up twice running.
- Outcome cards add more stops: 70 on top of 116 events for the letters bot, so about 0.78 stops per crossing.
- **Crossing length decides everything.** Events stopped 1 of 54 crossings under 60 ticks and 45 of 53 over 300 ticks. In 7 of 40 seeds the player saw no event in six crossings, because the letter bounces between two close ports.

The brief's median crossing of 154 ticks is right but hides this. The mean is 200, and 23% of crossings last under 15 seconds.

### Affordability [measured]

Every choice was affordable every time it was shown, except "Hand round drink money" (5 of 11, 8g bot). That is a **failure of my pricing**. Costs of 3–8g and one ration never bind on a ship with 50g or more and full stores.

### Effect on gold and morale [measured]

Letters bot, 6 crossings, paired against the same 40 seeds with events off:

| Policy | Gold, mean (range) | Morale, mean | Trust | Standing, all flags |
|---|---|---|---|---|
| Random | +2.7 (−11 to +24) | −1.4 | +0.03 | −0.20 |
| Always accept (1) | **+10.9** (−4 to +37) | +1.1 | +0.28 | **−0.62** |
| Always middle (2) | −4.1 (−9 to 0) | +1.2 | +0.28 | −0.15 |
| Always refuse (3) | 0.0 | **−9.0** | −0.42 | 0.00 |

**Accepting is close to dominant.** Its only price is standing, and the next letter gives that back. By 40 crossings morale was already 95 or more at 73% of cards and pay trust was already at its cap at 77%, so many rewards and penalties did nothing.

### The same cards on a ship in trouble [measured]

Start at 45 morale, 8g, one ration. 40 voyages of 6 crossings:

| Policy | Finished | Mutiny hearing | End morale |
|---|---|---|---|
| Events off | 39 | 7 | 45 |
| Always accept | 40 | 3 | 53 |
| Random | 37 | 6 | 47 |
| Always middle | 36 | 9 | 45 |
| Always refuse | 36 | 11 | 40 |

Here the choice can decide the voyage. The gap between accept and refuse is 3 against 11 hearings (Fisher exact p ≈ 0.04, uncorrected). Refuse against events off is not distinguishable (p ≈ 0.42). Treat this as a lead. It does suggest that pressure, more than text, is what is missing.

### Replay, saves and existing tests [measured]

- **Wind and traffic replay unchanged.** For 6 seeds over 1,200 ticks, player track, wind, all traders and all markets matched with events on and off, when the bot chose options that cost no time. Options that heave the ship to do change the player's track, so nearby traffic can differ after them.
- **Save/load works.** A locked hold, saved and reloaded, produced the same thief on the same tick with the same random stream. Damaged event data is rejected. A save with the event fields blank still loads.
- **Existing tests:** all pass with events off (`go test -skip 'Probe|TestCount' ./...`). I left the suite defaulting to off so that it stays green. The game itself has them on.
- **With events on, 20 tests fail** (`SEA_EVENTS=on go test -skip 'Probe|TestCount|TestSeaState' .`). A trace showed an event card opened in all 20. They sail a real crossing, never answer the card, and time stops:
  - *Save/load:* TestResumePassage, TestFirstConnectedSeasSave
  - *Course and helm:* TestCrewPassage, TestWaypointRoundTripUnlocksNavigation, TestNavigatorAdaptsToWindAfterReload, TestCaptainPlotsWithQuartermaster, TestFineCourseReplay
  - *Voyage stories:* TestBudgetVoyageAcrossPayday, TestCaptainCareerAcrossReload, TestSmugglingRequiresImportedLotAndPaysOnce, TestExpeditionBudgetsAndReturn, TestHomecoming, TestStrongboxLeadsToCoastalSurvey, TestTreasureClueAndSinglePayment, TestPrizeSaleBeforeAndAfterEscape
  - *Long sailing:* TestPatrolChaseAcrossReload, TestFlagClosesPortsAndReopensWithoutLosingDispatch, TestStormEscort, TestWatchTrialAcrossReload, TestConfidenceAfterNeglect
- One real bug turned up and is fixed: leaving a dock crashed in tests that build a voyage without a clock.

## 4. Screenshots

In `shots/first-pass/`, from natural events in the running game:
- `01-passenger.png` (seed 2, tick 50), `02-passenger-taken.png`, `03-back-at-sea.png`, and `04-passenger-returns.png`, the same choice coming back in port.
- `05-officer.png`, "The chart is wrong" (seed 17, tick 50).

They predate two small layout fixes: the gold and ration counts no longer appear twice, and scene text uses the full width. I saw the corrected layout render in a later capture, then **deleted those images before a re-run and could not retake them** because the display had gone to sleep. To get the current screens, including the thief and the log:

```
CAPTURE_SET=events CAPTURE_DIR=$PWD/shots go test -v -tags capture .
```

## 5. What did not work

1. **Prices are too small and "yes" is too good.** See section 3.
2. **Heaving to is not a cost.** Six hours is 15 seconds at 1x and under 1g in wages. It costs the player patience and the captain nothing.
3. **"Somebody counted" almost never fires.** It never fired for a 50g courier. The best-founded event needs a poverty the game does not produce.
4. **Six families wear out.** In 40 crossings, three of every four cards were repeats.
5. **At-sea outcomes can miss the crossing.** If the ship arrives first, the outcome waits for the next one and may feel unconnected.
6. **Trust is stored as pay trust** (`PayTrust`), so Bonds shows event trust as "Pay +1". It needs its own field.
7. **The log keeps only a title and label.** The outcome text is lost once the card closes.
8. **No hands-on play.** I drove the game with scripts and looked at captures.

## 6. Event texts

`{officer}`, `{port}`, `{flag}`, `{rival}` and numbers are filled from the voyage. The player sees the "Now" price and the stake, never the odds.

**Warm wax** (`seal`)

{officer} has the letter for {port} over the galley lamp. The wax has gone soft at one corner.
“It’ll lift clean. Someone on that quay would pay to read it first.”

1. *Read it, then sell the news.* Now: nothing. It names a price and a day. You both have it by heart before the wax sets. Shown stake: “At {port}, +10g. If the seal looks wrong, −1 {flag} standing instead.” Later (60%): A factor in the tavern pays for two sentences and forgets your face. [+10g] Later (40%): The harbourmaster tilts the letter to the window. He pays you for the delivery, then writes something down. [−1 {flag} standing]
2. *Copy it for the {rival} agent.* Now: nothing. {officer} copies it out on the back of an old sail plan. The wax goes on again, a little thicker. Shown stake: “At {port}, +1 {rival} standing. If it’s traced, −1 {flag} standing too.” Later (60%): A man buying onions takes the sail plan with his change. {rival} captains will hear your name. [+1 {rival} standing] Later (40%): The onion seller is arrested before you’ve tied up. He got the page away first. He also gave your name. [−1 {flag} standing, +1 {rival} standing]
3. *Press the wax down yourself.* Now: −3 morale. The watch had stopped work to listen. They go back to it with nothing to whisper about.

**No oars** (`adrift`)

A jolly boat, two men, no oars. One of them wears a {flag} coat with the buttons cut off.
“Deserters. Or honest men who met some. They won’t say which.”

1. *Take them aboard.* Now: −1 ration, Hove to for 2h. They eat standing up, backs to the mast, and ask twice where you’re bound. Shown stake: “At {port}, a new hand and +4 morale. If they’re known there, −1 {flag} standing.” Later (55%): One shakes your hand and goes. The other asks if there’s a hammock going spare. [+1 hand, +4 morale] Later (45%): A {flag} officer on the quay knows both their faces. Now he knows yours. [−1 {flag} standing]
2. *Throw them a line, a ration and two oars.* Now: −1 ration, +2 morale. They row like men who have done it for a living. Neither of them looks back.
3. *Hold your course.* Now: −5 morale. One of them stands up in the boat. Your helmsman watches the compass very closely. Shown stake: “You may hear how it ended.” Later (50%): Two men are drinking in the tavern window. One has no buttons on his coat. He lifts his mug, and it isn’t thanks. [nothing] Later (50%): A fisherman has towed in an empty jolly boat. Your watch walks past it without a word. [−5 morale]

**Down to the pint** (`cask`)

{rum} of rum in the hold, and the watch knows it to the pint. They’ve started singing about it.
“They want to know whose thirst it’s for.”

1. *Broach a cask tonight.* Now: −1 rum, +8 morale. The song gets a new verse. You’re in it, and it’s nearly kind.
2. *Sell them a cask at cost.* Now: +5g, −1 rum, −3 morale. They pay in small coin, counted slowly, so that everyone can watch you take it.
3. *Lock the hold.* Now: nothing. The singing stops. You hadn’t noticed how loud it was. Shown stake: “A lock only keeps out honest men.” Later (60%): opens `thief`.

**An empty cask** (`thief`)

The lock on the hold is whole. One of the casks behind it is dry.
“I know who. So does every man below. They’re waiting to see if you ask.”

1. *Ask for the name.* Now: −8 morale, +1 trust. {officer} gives it. The man loses a month’s grog, and nobody will sit by {officer} at supper.
2. *Dock the whole watch.* Now: +4g, −6 morale. Everyone pays for one man’s evening. They seem to think it was worth it.
3. *Blame the rats.* Now: −1 trust. {officer} opens the log and writes down rats.

**Somebody counted** (`purse`)

Payday is day {day}. You owe {due}g and carry {gold}g. The hands went quiet when you came on deck.
“They know. The purse sounds different when you walk.”

1. *Give them your word.* Now: +6 morale. You say it loudly enough for the masthead. Someone repeats it, to be sure of the wording. Shown stake: “Paid in full on day {day}, +1 trust. Short by a coin, −8 morale and −2 trust.” Later (if paid): You count it out on the capstan, coin by coin. {officer} stops watching your hands halfway through. [+1 trust] Later (if short): Nobody shouts. {officer} had told them you were good for it, and now stands with them. [−8 morale, −2 trust]
2. *Tip the purse out on the capstan.* Now: −6 morale, +1 trust. It doesn’t take long to count. {officer} picks up a coin that rolled and puts it back.
3. *Hand round drink money.* Now: −3g, +3 morale. It buys an evening. The wages are still owed, and there’s less to pay them with.

**Fourteen in hand** (`passenger`)

A skiff slides out of the lee. The woman in it has {rival} papers, and wants landing at {port} after dark.
“Fourteen gold. Don’t write my name down.”

1. *Take the money.* Now: +14g. She sits on the hatch with her hood up and asks the hands nothing, which they notice. Shown stake: “If she’s seen at {port}, −1 {flag} standing and an 8g fine. If not, +1 {rival}.” Later (50%): She’s over the side before the lines are fast. By supper two {rival} captains have nodded to you. [+1 {rival} standing] Later (50%): The watch is already on the quay. She doesn’t look back at you. The sergeant does. [−8g, −1 {flag} standing]
2. *Carry her, and log her name.* Now: nothing. She watches you write it. “You could have just said no,” she says. Shown stake: “At {port}, +1 {flag} standing and −1 {rival} standing.” Later (100%): You hand over the log. The harbourmaster reads one line, thanks you, and sends for two men. [+1 {flag} standing, −1 {rival} standing]
3. *Send the skiff away.* Now: −3 morale. The hands watch fourteen gold row back into the dark.

**The officer asks** (six variants, one per background). Choices 2 and 3 are shared:

2. *Promise a day ashore instead.* Now: nothing. “{officer} nods. It’s the nod people give a promise, not a day ashore.” Later: −5g, +1 trust. {officer} comes back from the day ashore with mud to the knee and a better opinion of you.
3. *Not on my time.* −1 trust. “Aye, Captain.” {officer} has never called you that before.

- **Two short, one long** (`lantern`). A lantern on the point. Two short, one long. {officer} has stopped coiling rope. “I know that hand. They pay for quiet space in a hold. One hour, no questions.” *Answer the lantern*: +9g, +1 notoriety, Hove to for 1h. Four men, six crates, no names. {officer} counts the coins by feel. “At {port}, +1 trust. If the crates are opened, a 6g fine as well.” Later (65%): The crates leave on somebody else’s cart. {officer} buys the first round. [+1 trust] Later (35%): It was tea, but it was marked tea. {officer} starts to explain and you both decide against it. [−6g, +1 trust]
- **The chart is wrong** (`sounding`). {officer} finds four fathoms where the chart says nine. “Give me six hours, and nobody else learns this with their keel.” *Heave to and sound it*: −1 ration, Hove to for 6h. Forty casts of the lead. {officer} calls every one, and by the end the whole watch is calling them too. “At {port}, +1 trust, and +1 {flag} standing if the shoal is news.” Later (70%): The pilots copy it out twice. One of them had a brother on a ship that found it first. [+1 trust, +1 {flag} standing] Later (30%): The pilots have a newer chart. The shoal is on it, in red. {officer} asks to buy a copy. [+1 trust]
- **The Friday boat** (`mailboat`). The island mail boat crosses your bow with sacks piled to the gunwale. “There’ll be one from the inn. There’s always one from the inn.” *Heave to for the mail*: Hove to for 4h. Three sacks in, there it is. {officer} looks at the handwriting and puts it away unopened. “+1 trust. The letter could say anything.” Later (55%): {officer} reads it aloud at supper, doing all the voices. The roof held. [+5 morale, +1 trust] Later (45%): {officer} asks for the night watch, alone. The roof didn’t hold. [−5 morale, +1 trust]
- **A hand through the seam** (`topsail`). {officer} puts a whole hand through a seam in the topsail and waves at you from the other side. “Mine to mend today, or mine to watch go.” *Strike the sail and mend it*: Hove to for 6h. You drift. {officer} sews without looking down and tells the boys what each stitch is for. “+1 trust once it’s drawing again.” Later (100%): The topsail fills without a sound. {officer} listens to it for a while anyway. [+2 morale, +1 trust]
- **Something in the weed** (`timber`). Ribs of timber in the weed, furred green. {officer} is already unlacing a boot. “That’s a ship. Let me go down once. Only the once.” *Let them dive*: Hove to for 4h. You count under your breath with everyone else. The count gets longer than you’d like. “+1 trust, and whatever is down there.” Later (50%): {officer} comes up blue, grinning, with a purse gone hard as a stone. [+8g, +1 trust] Later (50%): {officer} comes up with a name board, reads it, and lets it go. It wasn’t the one. [+1 trust]
- **The boy’s first night** (`wheel`). The youngest hand has the wheel. {officer} is standing well back, with both fists closed. “He’s ready. He’ll be less ready with you behind him.” *Go below and leave them to it*: nothing. You lie awake and feel every spoke of it through the hull. “+1 trust. If he misjudges it, −6 hull.” Later (60%): The boy hands over the watch at dawn and is sick over the side. {officer} calls it perfect. [+5 morale, +1 trust] Later (40%): He found the shoal. He came and told you before the noise had stopped. [+1 trust, −6 hull]

## 7. How many events for a 60–90 minute run?

This rests on one assumption: about 60 seconds per port visit. A crossing averages 200 ticks, or 50 seconds at 1x.

- That gives about 33–49 crossings. At 0.5 events per crossing, **16–25 event cards**, plus 10–16 outcome cards.
- With heavy use of 8x time, crossings could reach about 55–80 and events 27–40. If so, lower the rate instead of writing to fill it.
- State gates hide about half the pool from any one style of play. A courier met 4 of my 6 families.
- **No repeats needs roughly 40–50 written events. Allowing one repeat each needs about 25.** [opinion, from the arithmetic above]
- This prototype has 12 scenes. At about 100–140 words each, 25 is a realistic target for one person. Converting supper, after-the-watch and homecoming would supply some of it.

## 8. Recommendation [opinion]

1. **Create pressure first.** Let morale drift down at sea or cut the payday bonus, and make standing slower to regain than to lose. Then rerun the audit. A useful target is for each of gold, food, morale and standing to be strained in 15–25% of sea time.
2. **Price against the ship.** Use a share of the purse, or something that can't be bought back such as a hand, a scar, a closed port or the officer leaving.
3. **Bring the hidden scenes on deck** before writing new ones.
4. **Then write to about 25**, with a third of them follow-ups. "Down to the pint" into "An empty cask" is the pattern to copy.
5. Skip crossings under 60 ticks, and consider dropping the outcome card when nothing changed.

Merge decision: the engine is small and safe to keep. I would not ship these prices.

## 9. Only human players can answer

- Does being stopped feel like a story, or like a pop-up in the way of sailing?
- Is one stop every two crossings right, and is it different at 8x?
- Do players read the text on the second showing, or just press 1?
- Does anyone hesitate? Time to choose, and disagreement between players, are the best tests of a hard choice.
- When the outcome arrives, do they remember what they did?
- Do they want the odds shown, or is "if she's seen" enough?
- After an hour, can they name their officer and say something the officer did?
- Does refusing feel like a principled choice or a mistake?
