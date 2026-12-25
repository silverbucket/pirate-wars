# Trusted saves, 26 December 2026

Checks for TP-3 and CA-3. Scripts and agents did all of this. No person has played it.

## What was tried

| Attack | Result |
| --- | --- |
| Kill the real game at sea with `kill -9`, then Continue | Same captain, back at the last save |
| Close the real window with its red button | Saved, then closed |
| Reload Chrome mid-voyage without saving, then restart it | Same voyage, by `make test-web` |
| Empty, cut, zeroed and flipped files, one at a time | The next file opens, says so, and leaves the damaged one alone |
| 20,000 random corruptions | None passed as a whole file |
| Random keys, four sets of 8 voyages | 132 saves loaded back unchanged |
| Changed prices, hold size and tunables | Careers still load and keep what they own |

## What a hostile reviewer broke

A fresh agent got the code and one goal: lose a career without the player being told. It found nine faults. All are fixed, and all but the browser's crash message have a test in `careers_test.go`, `scene_test.go` or `expedition_test.go`.

1. A second window, left open and idle, saved its old day as the newest career when it closed.
2. **Last harbour** on the loss screen threw away later progress on one key press.
3. If `current` existed but couldn't be read, that career could never save again.
4. After the clock moved back, **Save to a file** copied an old day and Continue chose the wrong captain.
5. Escape from the captain creator showed a title without Continue.
6. A shore party due on the very tick morale ran out made a save the game rejected.
7. A failed harbour save was forgotten, and one bad file among several dropped ones went unreported.
8. The next change of save format would have hidden every career.
9. A desktop with nowhere to save, and the browser's crash message, didn't say so.

## Not checked

- Safari, Firefox, a real Windows PC, and dropping a file on the window by hand.
- A real power cut. Files are flushed to disk before they're renamed.
- A browser that clears storage by itself, as Safari may after seven days.
