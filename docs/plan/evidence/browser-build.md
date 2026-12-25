# Browser build, 25 December 2026

Measured for TP-1 on top of `08a4d1d`. Apple M4 Pro, Go 1.26.4, headless Chrome with its graphics chip on, 1280×800, at sea under full sail. Frame times come from 240 frames each. No person has judged how it feels.

| Question | Result |
| --- | --- |
| Do saves last? | A voyage saved in Chrome was byte-for-byte the same after a page reload, and after closing and reopening Chrome. `make test-web` repeats this. |
| What if storage is blocked? | The game opens, warns on the title screen, and says so when a save fails. The [first patch](patches/browser-save.patch) would have crashed: reading `localStorage` throws, and Go can't recover from that. |
| Is it quiet? | 1,000 ticks log nothing. The browser console stayed empty in a short session. |
| How big? | 20.2 MB zipped |

## Frame rate

| Processor | Before | After |
| --- | --- | --- |
| Full speed | 39 a second | 57–60 |
| Slowed 4 times by Chrome | 9 | 27–31 |
| Slowed 6 times | 6 | 20 |

Before, about 60% of each frame went on working out the outlines of keycaps, buttons and panels again. They're now drawn once and reused (`ui.go`, `roundedMask`). Slowed 4 times, one frame in twenty still takes over 80 ms.

**This doesn't settle TP-1's stop rule.** Chrome's slowdown is a stand-in. Someone has to play on an ordinary laptop.

## Not checked

- Safari and Firefox. A Firefox run without a graphics chip opened the game but managed only 10 frames a second, and I didn't get a save out of it.
- The Windows build on a real PC.
- Any web host. The build has only been served to the machine it was made on.
