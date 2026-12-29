# CF-3 · The powder papers

**Stop rule written before the trial.** At an English quay on the eve of talks, try returning proof of a French powder seizure, offering a compromise with both flags’ trust, and sailing past. Stop if the captain cannot see the dispute and the next decision, if all three produce the same protection, if talks always mean peace, or if reloading changes an order or pays proof twice. Check both fronts across forty years before proposing another operation.

**Playable, 29 December 2026.** This is the first [long-war trial](../11-changing-flags.md) on top of `e153214`. The calendar and the choices run in ordinary careers. The staged [Needle Rock save](cf-3-powder.sav) isolates the last tick before talks. No owner playtest yet.

## Try it in three minutes

From the repository root run `go run . -trial docs/plan/evidence/cf-3-powder.sav`. This opens a temporary career. Restart the command for each choice. Stay paused, press **Enter** to dock at Needle Rock and **F** for Flags. Ada Reed is alongside with six crates of French powder. England wants inspections. France needs relief at Port Indigo.

![The offers, the date of talks and the patrol partner](cf-3-offer.webp)

* **Intercept Reed.** Take the letter with **C** and the bounty with **B**. Press **Esc** twice. Hail with **H**, demand with **D** and take the cargo with **C**. Press **Esc**, **Enter**, **F**. Docking files the proof. I saw three crates aboard, 60g, English +34 and French +10. For the suspension test sign a second letter with **C**.
* **Mediate.** Click **Mediate** or press **P**. You need +20 on both sides and no outstanding letter or unearned bounty on this front. Both governments agree to protect you if you spare their traders until talks. Try breaking the pledge by demanding cargo. The governors refuse a second pledge in this war.
* **Wait.** Take the letter with **C** and leave Reed alone. The 10g bounty is optional. It grants no immunity by itself.

For each path, press **Esc** twice and **Space**. As soon as March begins, dock again with **Enter**, **F**. Open the log at sea with **G** for both governments’ decisions.

## What appeared in the game window

I used the repository’s desktop playthrough driver with a temporary Go overlay to open the trial. It sent keyboard commands and a mouse click to the running game. The screenshots are from the 1280 × 800 window. These are scripted observations.

* Returning proof won inspection rights. Time paused at sea with a warning that my new letter was suspended. At the quay, letter #2 was still mine. I saw English patrol protection within nine tiles and Reed’s report dated 1 March. The second signature had cost another 10 French standing.
* Clicking **Mediate** kept English +24 and French +20. Both navies offered protection. The pay packet took 7g on both paths. Mediation left 43g against the privateer’s 53g.
* With no proof or pledge the March talks failed. The next date was September 1691. Letter #1 still covered a demand and the English still guarded Dutch shipping. In both peace runs the new English partner was Spain.

![A second commission suspended by the signed truce](cf-3-suspended.webp)
![Both navies offer protection after mediation](cf-3-treaty.webp)
![Talks failed and the letter is still active](cf-3-wait.webp)

## Rules tried and checks

The targeted tests, `make` and `make test` passed on macOS. The full command reported 844 passing top-level tests and eight skips, including the separate browser restart test. I did not run the optional browser or balance suites.

* [D24](../00-foundation.md) fixes the minimum durations. This trial opens with England and France at war and Spain and the Dutch at peace. Talks start after 12 months and repeat every six. Without a case, the opening war lasts 36 months. Later disputes settle after 18, 24, 30 or 36 months without intervention. A seeded draw independent of wind and traffic gives 8, 11, 14 or 17 months of truce, including two months of public mobilisation at the end. Only a signed English–French peace changes defensive partners.
* English courts need licensed French powder proof. Spanish courts accept any licensed Dutch prize. A Dutch merchant rescue counts for passage. In the last six months before talks, press **D** on Flags at the named French port to give three crates of legally held cloth. The relief ships consume them directly. The trial uses Windward when French, otherwise the first French port on this chart. Each successful case earns the corresponding navy’s local help for the truce. Hostile stations and attacks on protected ships still override cover.
* On seed 42 the forty-year calendar check observed all four unattended war lengths and all four truce lengths, comparing an uninterrupted career with reloads every eleven months. The intervention test reached peace after exactly twelve months. On seed 6, the fourteen-year traffic check observed Dutch patrols protecting French shipping at tick 13,805 and English shipping at tick 38,290. The old ten-year sample missed the second partner on this calendar.
* Tests cover surrender before peace and collection after it, late filings, returning old proof exactly once, breaking a pledge, suspended sloop orders, spending the original letter after renewal, neutral ports, migration across all twelve months of the old cycle and damaged dates. To repeat, run `timeout 180 go test ./internal/game -count=1 -run 'Test(Campaign|FortyYears|Truce|Commission|Bounty|PrizeProof|SloopRaid|Naval|Navy|Siege|Plain|YearAshore)'`. Regenerate the trial with `CAMPAIGN_SAVE="$PWD/docs/plan/evidence/cf-3-powder.sav" timeout 90 go test ./internal/game -count=1 -run '^TestCampaignCrossing$'`.

## Integration and next voyage

* Query `gs.WarState(flag)` after the calendar step. It returns a copy with `Rival`, `Partner`, `AtWar`, `Since`, `Talks` and `Declaration`. Dates are career months. An empty rival means neutral. Use `AtWar` for operations. `Talks` is a review date and `Declaration` appears only in mobilisation. Neither authorises seizures. Commissions still use `licensed` and the stored enemy and serial.
* Save additions are `voyageSave.Diplomacy` and the one-based campaign stamp on `prizeReceipt`. Old careers keep their current war or truce and partner at load, with a fresh term starting that month. Old receipts still pay and carry no evidence into new talks. No chart or format bump.
* The working terms above are trial choices. Inspections and hearings are settlement text with a real patrol consequence. There is no new enforcement ship, inspection, stock or price rule, or transfer of government. The staged encounter isolates one trader and removes pirates. The naval tests exercise actual pirate encounters separately.
* **Next step for CF-4 / WP-8.** The blockade lane needs to supply a real station, a ship on it and a dated arrival or seizure from ordinary traffic. Then count distinct requested shipments through that line and actual powder inspections, replacing the cloth handover and the broad powder test. Keep the port and trade lanes responsible for ownership, unloading and markets. Compare a relief voyage, an interception and a late delivery before adding another treaty. Ask the owner which patrol they would sail toward after each settlement.
