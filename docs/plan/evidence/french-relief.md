# The sailmakers of Port Indigo

[Career diplomacy](career-diplomacy.md) · [Changing flags](../11-changing-flags.md)

**Playable on 31 December 2026.** An English patrol stopped a French supply ship to look for powder. A gale tore her sail while she waited. Her crew sewed their shirts into the canvas to get home. Anatole de Brissac wants the old sail on the governors’ table when they discuss a truce. He needs a captain to pay for a new one.

**The question for the council.** Can a captain who has never met Pym work out what happened, why buying cloth is a separate choice from giving it away, and how the gift changes the war? Stop if a captain can spend gold by accident, mistake a shipment for stock, or lose sight of the next order.

## Try the two visits

Run `go run . -trial docs/plan/evidence/cf-3-sails.sav` for [Port Indigo](cf-3-sails.sav). Stay paused. Press **Enter** to dock and **F** for the Port Office. You have one bale of cloth. Try filling the order and leaving with your purchase. Visit again and give the crew all three bales. **What else can I do?** opens the ordinary negotiations. No letter or peace pledge is required.

Run `go run . -trial docs/plan/evidence/cf-3-relief.sav` for [Greenhook](cf-3-relief.sav). Visit the Port Office. Look at the date on the report before you decide where to buy. Marking Port Indigo replaces the current chart mark and leaves the ship where she is. Steer south-west and deliver to the Port Office before 1 March. The two trials are separate careers.

## Round 1

| Before at Port Indigo | The same visit after the change |
| --- | --- |
| ![A disabled order suggests buying three crates despite the cloth already aboard.](sailmakers/sails-before.webp) | ![The patched sail and three cloth icons show what the crew needs. Two bales cost 17 gold.](sailmakers/local.webp) |

| After buying | After donating |
| --- | --- |
| ![The order fills and the merchant’s stock falls from 14 to 12. The captain can keep the cloth.](sailmakers/loaded.webp) | ![The crew hoists fresh canvas. The torn sail will go to the governor.](sailmakers/given.webp) |

| Before at Greenhook | What an ally learns now |
| --- | --- |
| ![The old collector repeated the same instruction at another port.](sailmakers/relief-before.webp) | ![The report says Port Indigo had no cloth on 26 November. Two bales were sent there for sale.](sailmakers/remote.webp) |

| A mark on the chart | The cargo is aboard |
| --- | --- |
| ![Buying is still optional after marking Port Indigo.](sailmakers/marked.webp) | ![The captain spent 10 gold in Greenhook. The crew still needs to sail to Port Indigo.](sailmakers/ready.webp) |

![The crew points out the Port Office from the quay.](sailmakers/town.webp)

**What I saw.** At Port Indigo the merchant charged 17 gold for the two missing bales. The donation appeared below the old purchase target. I could return to town without giving anything away. Giving the crew the cloth brought up the repaired sail and the agreed date for a truce. At Greenhook the same purchase cost 10 gold. Both trials use one staged trader and no pirates. The distant stock comes from a dated market report. Incoming loads are the ones the merchant knows left this quay. A ship can still turn away or lose its cargo.

**Scope.** The illustrated visit opens in the last six months before talks at a French office that knows you as an ally (+60). Pending testimony, active orders and local negotiations take precedence. Other captains can still give the same three lawful bales at the relief port. No new save fields, market rules or diplomatic rewards were added.

## Round 2

**Why the sail matters.** The crew can’t give up their only sail. De Brissac wants to put the shirt patches in front of the governors as evidence of what the search cost these sailors. He now explains that before the captain spends any gold. The terms below his request say where to go and how far the French watch can help during the truce.

| Port Indigo needs a replacement | The captain still owns the cloth |
| --- | --- |
| ![The collector asks for help and explains why he needs the old sail.](sailmakers/r2-local.webp) | ![The patched sail stays up until the captain chooses to donate the cloth.](sailmakers/r2-loaded.webp) |

| The crew sets sail | A return visit |
| --- | --- |
| ![The crew hoists new canvas. The truce begins on 1 March.](sailmakers/r2-given.webp) | ![The collector remembers who paid for the sail.](sailmakers/r2-revisit.webp) |

| News from Greenhook | Ready to leave |
| --- | --- |
| ![Rose Vale left Greenhook with two bales to sell. Behind the report is the waterfront at Port Indigo.](sailmakers/r2-remote.webp) | ![All three bales are aboard. Port Indigo is marked 111 tiles to the south-west.](sailmakers/r2-ready.webp) |

| What if the cloth was stolen? | What if I want other work? |
| --- | --- |
| ![The office refuses stolen cloth and quotes a price for three replacements.](sailmakers/r2-stolen.webp) | ![The collector offers a choice of safe passage or privateering.](sailmakers/r2-other.webp) |

**What I checked.** I played the purchase and gift at 1280 × 800 and 1440 × 850. I could open the ledger and come back to the offer. At Greenhook, clicking twice on **What else can I do?** left me looking at the other offers. It did not open the ledger or sign an agreement. I also tried three stolen bales and saw the reason the sailmakers would refuse it.

One reviewer expected a second request for cloth on return. I could not reproduce that. The office already checks for completed relief before it can ask again. The return visit above shows the result in play. The automated check saves and restores the voyage before returning to the office.

## After the vote

All three reviewers could explain the choice without meeting Pym. Astra and Opus wanted the reason for the search in the first conversation. Opus also asked where patrols would help. Grok wanted the refusal of stolen goods to sound like a decision made by the people at the office.

| At Port Indigo | At Greenhook |
| --- | --- |
| ![The crew patched their only sail while the English searched for gunpowder.](sailmakers/final-local.webp) | ![The captain learns how far French patrols can drive off pirates before buying the cloth.](sailmakers/final-remote.webp) |

| Give the cloth here | Sail to the port that needs it |
| --- | --- |
| ![The collector wants to show the governors how much the search cost. Giving away the cloth is still optional.](sailmakers/final-loaded.webp) | ![The chart shows Port Indigo to the south-west.](sailmakers/final-ready.webp) |

![Greenhook explains why the captain needs fresh cloth even with three stolen bales aboard.](sailmakers/final-stolen.webp)

I replayed the final wording in the web build at 1280 × 800 and repeated the Port Indigo visit at 1440 × 850. The desktop replay had covered both sizes before the wording changes. The last desktop run could not find a monitor. I also checked the dialogue with longer port names, including Port Marigold. The instructions stayed above the illustration in all four conversations.

**Verification.** On master at `93da3737` with this change, `make` and 152 targeted tests passed. `make test` reported 1,122 passes and 17 skips. I ran `make test-web` separately and saw the same save at tick 13 after a reload and a browser restart.

## Council votes

| Reviewer | Round 1 | Round 2 |
| --- | --- | --- |
| Astra | 8/10 | 9/10 |
| Opus | 8/10 | 9/10 |
| Grok | 7/10 | 9/10 |

In the first round, Astra wanted the patrol benefit and the reason stolen cloth cannot count. Opus wanted to know why the governor needs the old sail and why a ship at Port Indigo appeared against Greenhook’s waterfront. Grok wanted the name of the merchant, a clearer way to ask about other work and a check that the collector remembers the gift. The first visit and the return need to make sense independently.
