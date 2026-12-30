# CF-6 · The last three crates

**Playable in two opt-in trials.** [Council votes, screenshots and outcomes](merchant-hunt-report.md). The new crossing builds on [the merchant prize](career-shipments.md) and [the open harbour encounter](cf-1-coral-gate.md). The original open harbour and channel saves are unchanged.

## Try it

From the repository root, start the first crossing.

```sh
GOMAXPROCS=2 GOFLAGS=-p=2 go run . -trial docs/plan/evidence/hunt.sav
```

1. The brig starts alongside Lark on 29 March. Click **Examine**, then **Next** to bring her under the glass. Read the cargo, dated offers and estimated passage. **Exit** returns to the helm. Prices come from your last sighting of the destination. An unvisited market can have no quote.
2. **Hail** Lark before resuming. You can dismiss the hail freely. **Demand cargo** and **Demand ship** both cost standing when reported. Either threat costs Lark’s endorsement. For a toll, click **Demand cargo**, then **Take cargo**. Move crates between **Leave** and **Take**. Try three food, then swap one for silver. The flagship feeds the crew. Other holds can carry goods using [Crew & cargo](career-shipments.md).
3. Confirm, leave the receipt and resume with sails furled. Crane catches her on 30 March. **Draw Crane off** starts the cover duel. Hit him and keep him close, tear his sails with chain or defeat him. Cover keeps the cargo afloat. The French only credit a clean escort once Lark actually delivers. Resume instead to risk losing the powder.
4. Replay and take two powder crates and silver. Crane cannot claim half of the single crate left. **Set course** for Coral Gate. Dock, open **Merchant**, select ammunition and sell both crates. Watch for the flag at dawn on 12 April. The stolen crates count toward defence and earn money. They earn no commendation. Silver remains physical cargo.
5. Replay with [the spare ration](hunt-spare.sav). Crane starts closer, Lark carries four powder crates and one ration is already aboard the brig. Try the silver again.

## What changes in ordinary play

With a spyglass, examining a laden trader shows the manifest and a passage estimate in current wind. The route follows the port’s cost field. Traffic, crew action and changes of wind can delay arrival. Known sales use the last observed market and account for falling prices as a batch sells. A private parcel shows its bid at the destination.

The specific chase, dated fort dispatch and honour rules belong to the staged siege. The merchant, pirate and captain each draw from real cargo. Their claims survive a reload. One toll leaves Crane free to chase the remaining powder. A demand before or after defending Lark voids her endorsement until the end of that voyage. On 1 April the wartime market draws 21 crates of powder from the opening stock of 24. That leaves three before any deliveries. At dawn on 12 April the garrison assesses the actual market before new arrivals.

## Repeat the proof

```sh
export GOMAXPROCS=2 GOFLAGS=-p=2
timeout 180 go test ./internal/npc ./internal/game -run 'TestHunt|TestShipment|TestRobbery|TestSiege|TestRelief' -count=1
CAPTURE_ONLY=hunt- CAPTURE_DIR="$PWD/captures" timeout 240 go test -tags capture -count=1 ./internal/game
```

Set `HUNT_SAVE="$PWD/docs/plan/evidence/hunt"` on the test command to regenerate both saves. Desktop capture needs a display.

## Next decision

Have a captain try both voyages without coaching. Ask what Lark will land, what the crew will eat and why the flag changed. If the answer is always to take silver, vary the report or sailing distance before adding buyers. Keep extra commodities, automatic staffing and changes to general navigation out of this crossing.
