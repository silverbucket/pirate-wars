# A name for yourself

1 January 2027. CA-6 against `07b04510`. Go tests and automated Chromium play. No person has played it yet.

## Try it in two minutes

Run `make play-renown`. `master` wrote this save before renown existed. It is seed 42, with two wrecks, two lighthouses, a chest, a beaten pirate and three letters supplied. The sloop lies beside a third wreck.

1. Press **Enter**. The strongbox comes up, and the foot of the sea says what people will tell.
2. Press **Space**. On the next sailing tick your navigator brings word that they call you Captain. Press **Enter** until the scene closes.
3. Press **V**, **C**, **D**, or click Voyage, Career and Deeds.

| Before | After |
| --- | --- |
| ![Career with one finished task](ca-6-before-career.webp) | ![Career with a title, renown and infamy](ca-6-career.webp) |
| ![A strongbox and nothing more](ca-6-before-strongbox.webp) | ![The strongbox and the word going round](ca-6-strongbox.webp) |
| ![Quarters with a task](ca-6-before-quarters.webp) | ![Quarters with a title](ca-6-quarters.webp) |

![They call you Captain now](ca-6-title.webp)
![Your deeds](ca-6-deeds.webp)

## Play notes

| Cue | Choice | Outcome |
| --- | --- | --- |
| Wreck alongside | Enter | +12g. "You raised the strongbox from the wreck off Port Ember." Renown 98 to 103 |
| Paused | Space | The title page on the next tick, once |
| Quarters | Click Career, then Deeds | Eight deeds, newest first. Six dated from the log, and two marked as older than the list |
| Save | S, then reload the page | Still 103. The title was not announced again |

## What the tests check

- Each track's repeatable deeds add up to 227. People, the comeback and the first aim add up to 212.
- The fifth deed of a kind pays 0. The same person never counts twice for one kind.
- One battle that frees a merchant, beats a bigger pirate and saves their captain scores one hunting deed and one person, before and after a reload.
- Real battles: a beaten pirate, one who got away, a merchant's prize counted only when taken, and a broken blockade.
- Helping Coral Gate through a real siege, a bounty taken under a letter told as one story, and a successor who is never paid for charts or alliances that were there before them.
- Plunder and half-empty holds make no trader's name.
- An older save is credited once, and saves from before running totals load too. Impossible records are refused.

## What an older save can prove

Wrecks, lighthouses, chests, charted waters, allies, officers' finished stories, rescues and prizes a skipper remembers, beaten pirates, bounties, letter prizes, and sales that cleared 150g. Bounties, letter prizes and sales come from the last 1,500 log lines. The last siege you helped counts too. Other relieved ports, full holds and sunk navy ships left no proof. After a succession, only dated deeds since the new captain took over count.

## Review

Grok 4.7 reviewed `506e1c47` and found four scoring bugs: a helped siege never scored, a bounty under a letter scored twice, a successor was paid again for old charts, and older saves named people differently from live play. All four are fixed, each with a test. Its second look confirmed those fixes and found one more case: an older save could credit a successor with a deed from the day the last captain died. That is fixed and tested too.

The branch then moved onto TP-10 and save format 12. Saves from before format 12 are credited from their old records of captains at sea, so nobody is lost when TP-10 converts them. A format 12 save from before this step is credited from TP-10's book, which drops a captain once you take or sink their ship, so that one seizure can't be proved.

CodeRabbit reviewed `6540f762` and raised 13 minor points. All are fixed. The scoring ones each have a test: timber and medicine fill a hold by space, a pirate-waters run belongs to the cargo that made it, lost cargo leaves no cost behind, a prize proof remembers its captain, an older bounty under a letter counts once, and a captain's last deeds stay with them.

Its follow-up found four gaps in those fixes, also closed. Grok 4.7 then found two more in older saves. A letter prize could go to the wrong captain when a second ship was robbed before the proof reached port; the ledger names who each letter's demand was made to, so that now decides it. Cargo already aboard forgot its cost, so selling it earned nothing; the cost now comes from the ledger.

Grok's next look found three narrower cases, each fixed with a test. A letter used on a captain you let go could take the next letter's prize, so letters are now matched by number. Goods moved to another ship, or left behind on your old one when you changed ships, no longer lend their passage through pirate waters to other goods.

Its fourth look found one that ordinary players would meet. While a captain owed rescue debt, the harbour's quarter of each sale made an honest profit look like a loss, and trade deeds didn't score. Deeds now count the sale before that share, in play and when reading older logs.

CodeRabbit's second full review, of `b5ae6957`, raised two minor points, both fixed with tests. Goods left in your warehouse or sent with the sloop forgot what they cost, and a first task finished on the day a captain died wasn't counted.

The branch then moved onto WP-7's navy hunters. Sinking or taking one counts as beating an enemy navy ship, and a reload doesn't count it again.

CodeRabbit's third full review, of `5b2e73da`, raised six minor points. Three were real and are fixed with tests. Driving a pirate off the powder ship now counts as freeing her, even though her captain's thanks wait for the quay. A letter prize you had let go within the year earns nothing, as the rules say, whether you or your sloop takes her. A dying captain's last deed can unlock Hardship.

Your trading boat's load still doesn't earn a run through pirate waters, because you didn't land it yourself. I left the other two alone at first, and Grok disagreed.

Grok 4.7 reviewed `88f10329`. Selling plunder could use up what you had paid for the same goods in your warehouse, so your honest sale later earned nothing. The hold now counts the crates you bought, as it already did stolen ones, so plunder can't use up their cost or pass for them, however goods leave: sold, stored, given away or seized. Two earlier fixes, at `6f94cefb` and `1d9b58ce`, each left a way for plunder to take that cost, and Grok found both. At `e4385f61` it found one miscount left, when the cargo screen moves a stolen crate to another ship. A sale that mixes bought and plundered goods earns the same however you split it. A letter prize two sizes smaller than your ship now earns nothing, as the rules say.

CodeRabbit's fourth full review, of `6910c7e3`, raised five minor points, all fixed with tests. Two officers who share a goal now count as one story. (Grok then caught that two different goals met on one day also counted as one. They count as two again.) A bounty no longer hides a later robbery of the same captain in an older save. The first task fits its line on the deeds page. Hardship unlocks with the deed that makes you a Captain, and a survivor's second strongbox finishes their task at once.

I then retired a captain in Chromium at 1280×800, from a save with two patents, a partner and four officers commanding ships. By keyboard: **Enter**, **V**, **C**, **Y**. The partner's ending, every captain and the buttons all fit.

![A retired captain with a partner and four officers commanding ships](ca-6-retired.webp)

## Not checked

- Whether testers name a deed or a number, and whether they grind. That is this step's stop rule.
- How long a title takes to earn in ordinary play.
- How often a full hold can really be sold at 20% profit.
- Goods sold by another ship under an officer earn no renown. Your trading boat's sales do.
