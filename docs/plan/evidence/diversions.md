# The channel and the closed quay

26 December 2026. ES-2 against `09ff5af`. Automated Go and Chromium play.

## Try both in five minutes

Drop [the channel save](es-2-channel.sav) on the desktop title screen and continue. **Enter**, **M** opens the merchant at Needle Rock. Rum Harbour is blocked. **B** still buys a single unit. To keep your 50g, press **N** for options and **R** to retry. Once the navigator takes over, press **R** again to speed up. At Rum Harbour, **Enter** delivers the letter for 12g. All five cloth are still aboard.

![The merchant offers options while the channel is blocked](es-2-merchant.webp)
![The cost of retrying](es-2-traffic.webp)
![Arrival through the channel](es-2-berth.webp)

Continue [the Santa Luz save](es-2-hail.sav). Press **H** and read the warning before **D** demands cargo. **Esc**, **Enter** brings up the refusal. Click **Divert** to sail to Sable Cove with the letter still signed. Or choose **Wait** and watch the bill change as time passes. When Santa Luz reopens, resume with **Space** and dock with **Enter**.

![A demand would close Santa Luz](es-2-hail.webp)
![An open French buyer or two meals and six gold to wait](es-2-offer.webp)

## What happened

Both fixtures give the navigator one XP, sign a letter and supply five crates. Seed 38 uses actual opening traffic. Every other port was unreachable. The watch checked every 12 ticks, found a course on tick 60 and arrived on tick 367. A separate test holds traffic still and checks that the sixth failed retry pauses the game.

On seed 3 the ship sailed to Santa Luz by tick 46. We staged a trader alongside and set English standing to −1. A demand shut the port until tick 526. The diversion reached Sable Cove on tick 99. Waiting instead cost two meals and 6g as quoted. No second demand occurred. Go tests also cover loading both orders, losing access to a suggested port and checking a purchase before departure.

Chromium runs exercised the merchant, retry, delivery, hail, refusal and both buttons. The long wait through reopening was checked in Go. Human play and the economics of repeated diversions remain unchecked.
