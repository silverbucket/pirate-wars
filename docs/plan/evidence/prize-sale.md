# Gladwin’s first sale

At Red Bluff, Unicorn carries stolen cloth. We can put our rum aboard her and send Gladwin to sell it at Needle Rock while we keep the sloop. Will we trust the last price that reached Red Bluff, or sail there ourselves?

**Stop rule.** Try one load and one crossing from [the season trial](fleet-season.sav). Stop if the quote reveals a distant price, the captain sells anything else, a diversion lets another port buy the rum, or a reload pays twice. Compare with carrying the same rum to the quay before considering a repeat order.

![Before the order, Gladwin could only carry the rum to Needle Rock and wait for us.](fleet-season/alone.webp)

## Round 1 · The rum or the rendezvous?

Run `make play-fleet-season`. Each launch opens a temporary copy of 3 March 1690. The game starts paused, with Needle Rock marked. These keys are also buttons on the ships.

1. Press **Y**. The shipwright has finished repairing Unicorn. Pay the 8g bill with **R** and send your eight barrels of rum over with **H**. Your sloop is empty. The brig carries twenty units, including twelve bales of stolen cloth.

![Gladwin offers to sell cargo and warns that we will lose our navigator.](prize-sale/load.webp)

2. Press **O** to put Gladwin in command. He leaves the navigator’s post on your sloop. In this wind he can cut Unicorn’s estimate from 73 days to 65. **Trade** appears next to his portrait.

![Gladwin names the rum and its buyer.](prize-sale/captain.webp)

3. Press **J** once. Gladwin has only the news that reached Red Bluff. Four days ago Needle Rock would have paid 45g for all eight barrels. He keeps a tenth of the actual price, rounded down to whole gold. At that bid he would keep 4g and send back 41g. The price can fall as well as rise.

![The officer quotes one load, the age of the bid, his share and our return.](prize-sale/offer.webp)

4. **Escape** closes the offer and the fleet view. **T** sends the ship with all the cargo and no sale. Try **T** on a separate run. For the sale, press **J** again instead.

![Carry only leaves the cargo aboard until we meet the ship.](prize-sale/carry.webp)

![Gladwin takes the order and hoists sail. We can still recall him while alongside.](prize-sale/sent.webp)

5. Press **Enter**, **Space**, **8**. Leave your sails furled off Red Bluff. The crossing takes about 13 seconds at eight times normal speed. If you open **Y** to check his progress, close it with **Enter** and press **8** again. Pursuit and danger can interrupt fast travel.

![Unicorn has left. We can take our sloop elsewhere.](prize-sale/waiting.webp)

6. Watch the speed return to normal on 24 April. Press **G** to see the receipt, **G** again to close the log and **Y** to check the brig. The buyer paid 48g. Gladwin kept 4g. Our purse rose from 42g to 86g. The twelve bales are still aboard at Needle Rock.

![The sale reaches the flagship outside Red Bluff.](prize-sale/arrival.webp)

![The log records one order, one payment and the earlier repair bill.](prize-sale/receipt.webp)

![Unicorn waits at the quay with twelve spaces of cargo occupied.](prize-sale/moored.webp)

### What did the 4g buy?

I replayed the [manual meeting with four hands aboard Unicorn](fleet-season.md#did-the-forecast-hold). Gladwin stayed on the sloop to plot the crossing. We arrived after 239 ticks, waited another 205 ticks for the brig and sold the same rum ourselves for 48g. With Gladwin on Unicorn we received 44g after 410 ticks without leaving Red Bluff. He took the navigator’s post with him. We still have to meet him to take the cloth or bring him home.

This compares the rum receipts alone. Both crews still eat and draw pay. The manual run also made a return trade. The independent run has one sale and ends at the buyer. A repeat order needs a separate trial through payday.

**Useful feedback.** Before pressing **J** again, note which cargo you expect to leave the ship and what you think will reach the purse. After the sale, note whether the 4g felt worth giving up your navigator and what you did with the free sloop. Include the port, date, crew split and a screenshot of the log if the figures differ.

### Rules and checks

The officer proposes the lawful lot with the highest total reported bid among goods the port has priced within six months. Move goods between ships before confirming if you want a different lot. Food, ammunition, sealed consignments and stolen units stay aboard. Rescue debt applies to the remainder after commission. The optional `Sale` on a prize saves only the good and quantity. The existing passage owns the destination. Earlier saves have no sale pending.

Recalling the officer, taking back the load, changing flagship, replacing the passage or being turned away cancels the sale. A blockade at landfall or a full purse leaves the goods aboard. The hired trading sloop and offshore boat keep their own orders. Pirates still do not attack a prize sailing independently.

The [trial](../../../internal/game/prize_sale_test.go) uses the buttons, saves during the crossing, resumes, checks the receipt and reloads again. Separate checks replace orders and turn the buyer hostile. A temporary replay also tried stale news, mixed ownership, missing officers, bad quantities, rescue debt, a full purse and a price collapse after dispatch.

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 180 go test -count=1 -v ./internal/game -run '^Test(PrizeSale|PrizeCaptain|ShipsButtons|SendPrize|Shipwright)'
mkdir -p "$PWD/dist/prize-sale/replay"
FLEET_SEASON_FRAMES="$PWD/dist/prize-sale/replay" timeout 240 go test -count=1 -v ./internal/game -run '^TestFleetSeason$/^four$'
CAPTURE_DIR="$PWD/dist/prize-sale/screens" CAPTURE_ONLY=prize-sale timeout 240 go test -tags capture -count=1 -v ./internal/game
```

**Verification.** `make`, `make test`, the focused fleet tests, the four-hand comparison and all nine desktop captures passed on macOS. The full suite skips the separately invoked web reload test. The opening save predates this order.
