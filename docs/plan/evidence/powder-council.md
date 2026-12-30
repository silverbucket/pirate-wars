# The powder among the cloth

**Consensus reached in round 2 · 30 December 2026**
[Play the encounter](career-diplomacy.md#powder-among-the-cloth) · [Trial save](cf-3-mixed.sav) · [Round 1](#round-1) · [Round 2](#round-2)

Ada Reed offers four crates. The English collector wants proof that French ships carry gunpowder. His letter covers one demand. Can you tell which order will earn his navy’s protection before you give it?

| Council member | Round 1 | Round 2 |
| --- | --- | --- |
| GPT-6.3 Astra | 8/10 | 9/10 |
| Claude Opus 5.6 | 8/10 | 9/10 |

Each designer votes independently. Both must reach 9/10 in the same round. The designers reviewed game captures, implementation and play notes. I ran the desktop playthroughs. The screenshots use the original 1280 × 800 game frames. I replayed the earlier builds from their commits to capture matching scenes.

## Before the fix

The same captain takes one ammunition crate and docks on time. On the original build (`5668733`), Pym fails to recognise the powder because the merchant’s first cargo is cloth. English standing reaches +34, yet he asks for the very evidence delivered.

| One ammunition crate selected | Pym asks for proof again |
| --- | --- |
| ![The original cargo board](powder-council/base-powder.webp) | ![The original return to port](powder-council/base-talks.webp) |

## Round 1

**Astra · 8/10.** The cargo choice and its outcome agree. Pym makes the deadline sound like a condition of the standing reward, and sharing cloth silently forfeits the evidence. A captain can take ammunition and cloth together.

**Opus · 8/10.** The two ships, counts and arrows make the exchange easy to read. The board tells the player what to do without explaining the cost of leaving the powder. The crew’s offer needs a warning. The cloth receipt should say what the spent letter means for peace.

Both reviewers found the four regression paths worth keeping. Neither proposed another confirmation screen.

### What the captain saw

The first fix (`2db87db`) counts the cargo you take. The council identified the remaining gaps in the orders and the shortcut.

| Pym’s signed orders | The crew’s offer |
| --- | --- |
| ![Standing and timing sound linked](powder-council/r1-orders.webp) | ![The share offers morale without a warning](powder-council/r1-share.webp) |

![After sharing, the banner only mentioned standing](powder-council/r1-crew.webp)

| Choosing cloth | Choosing ammunition |
| --- | --- |
| ![Cloth selected before revision](powder-council/r1-cloth.webp) | ![Ammunition selected before revision](powder-council/r1-powder.webp) |

The old receipt explained that Reed kept the powder but left the fate of the letter unclear.

![The original cloth receipt](powder-council/r1-return.webp)

## Round 2

**Astra · 9/10.** The commission, crew offer and return to port now tell the same story. A crate of ammunition plus three crates of cloth is an easy choice in this trial. Giving the crew a share offers a real alternative for a captain who needs morale.

**Opus · 9/10.** The dated order and the crew’s report make the consequences clear without an extra confirmation. The board still looks like a ledger. The release order could say explicitly that Reed keeps the evidence. When a bounty is active, the banner names the gold reward and omits the standing reminder.

Both reviewers found no material blockers and would keep the four regression paths. I left the cargo allowance and the single banner unchanged. The crew’s offer shows morale before and after the order. The standing reward is explained when signing. Each decision below starts from the same paused Needle Rock trial.

The revised build (`35299cd`) passed the targeted game tests, `make` and `make test` on macOS. The full suite recorded 965 top-level passes and eight skips. I played through the selection with the mouse and keyboard, checked the share with and without a bounty, and took both goods in one trip. In one scripted run I expected cloth but saw ammunition on the receipt. I repeated the sequence and checked the highlighted row and the order before confirming. The cloth receipt matched the selected crate. I could not reproduce a mismatch between a confirmed order and the receipt.

### The terms at the Port Office

Pym ties the deadline to naval protection. The instructions below him explain that any lawful prize earns +10 standing, even later.

![Pym explains his offer](powder-council/r2-orders.webp)

### The shortcut that spends the claim

On this ship, sharing with the crew takes cloth alone. The offer warns that Pym gets no proof. After sharing, Reed still has both ammunition crates. The warning also survives the separate 10 gold bounty.

| Before choosing Share | After choosing Share |
| --- | --- |
| ![Reed offers a choice](cf-3-mixed-share.webp) | ![The spent letter and what Reed kept](powder-council/r2-crew.webp) |

![The warning and bounty appear together](powder-council/r2-claimed.webp)

### Which crates come aboard?

The ammunition row names the proof. The warning below the cargo changes to a dated order when one ammunition crate is selected. The words carry the distinction even without colour.

| Cloth only | One crate of ammunition |
| --- | --- |
| ![No promise of naval protection](cf-3-mixed-cloth.webp) | ![File at an English port before the talks](cf-3-mixed-powder.webp) |

The crew can fill the remaining three places with cloth.

![A full four-crate order with the evidence included](powder-council/r2-combo.webp)

A cloth-only prize and a mixed prize earn the same standing. Only the mixed prize below brings Pym evidence.

| One cloth crate | One ammunition crate and three cloth crates |
| --- | --- |
| ![The crew explains the lost opportunity](cf-3-mixed-return.webp) | ![The crew names both goods and the deadline](powder-council/r2-full.webp) |

### Back at Needle Rock

![Pym promises English naval protection](powder-council/r2-talks.webp)

The automated test carries these decisions through reload and the first talks. The cloth route leaves the war running for at least six more months. Timely powder wins English cover during the truce. The trial isolates one trader. Browser play, long-term balance and independent human playtesting remain outside this review.
