# Coming ashore

1 January 2027. CA-7 on top of CA-6 (`734508a5`). Go tests and scripted play in the desktop game's own window. No person has played it yet.

## Try it in five minutes

Run `make play-ashore`. It is seed 42: a trader of 47 with 278 renown, a brig, 640g banked and a loyal first mate, lying at Santa Luz. The world really ran for 27 years. The deeds, the gold and the wreck were staged for the trial.

1. Press **V**, **C**, **Y**. Your first mate holds the boat and asks whether to wait.
2. Choose **One last voyage, to go back to the ship you lost**. She lies seven tiles east, downwind.
3. Press **M**, click the water just right of Santa Luz where the chart marks your wreck, press **N**, then **Space**.
4. Furl beside her with **3** and press **Enter**. Press **Space**. The voyage is done, and on the next tick they call you Trusted.
5. Steer back west to the pier, then **V**, **C**, **Y** again. Press **Up** and **Enter** to come ashore, and read your ending.

To see only an ending, choose **Come ashore for good** at step 2.

| Before | After |
| --- | --- |
| ![Career with a Retire button](ca-7-before-career.webp) | ![Career with Come ashore](ca-7-career.webp) |
| ![One key later: a ledger](ca-7-before-retired.webp) | ![The question, with three things left unfinished](ca-7-question.webp) |

![The last voyage is done and renown rises](ca-7-done.webp)
![The ending](ca-7-ending.webp)
![Accounts, with Read again](ca-7-accounts.webp)

## Play notes

| Cue | Choice | Outcome |
| --- | --- | --- |
| "You could come ashore for good at Santa Luz" | Y | The question. Title today: Captain of the Constance |
| Three things unfinished | Click the lost ship | Back aboard, with the voyage named on the career page |
| Wreck alongside | 3, Enter, then Space | 3 rum recovered. "Your last voyage is done." Renown 278 to 318 |
| Title page | Enter | They call you Trusted |
| Back at the pier | V, C, Y | The title is now the Name on Every Ledger. Only "Come ashore for good" and "Not yet" remain |
| The question | Enter once | "Not yet" is highlighted, so repeated Enter never ends a career |
| The question | Up, Enter | The ending: the blockade, the house, Asema at supper, the ship you went back to |
| The ending | Enter twice | Accounts. Read again (R) and Deeds (D) both open from there |

Steering home by hand took several tries in the script, because the wind blows from Santa Luz towards the wreck. Without a skilled navigator the chart won't plot the way back to a port for you. That rule is older than this step.

## What the tests check

- Every title, opening, way of life, house, companion and last line, for captains and successors: complete, with no unfilled names, and short enough for the page.
- An ending only claims what the career holds. Thirteen kinds of claim are each absent before their event and present after it.
- Each kind of last voyage can be named, finished and saved. It pays 40 once, and a lost target is reported.
- A pirate last voyage counts only if your own ship survives the battle. An officer who leaves for good can't be one any more.
- All four errands fit the question, and the career page knows when one was finished in port.
- The trial save plays from the question to the ending.
- Saves without a last voyage still load.

## Not checked

- Whether people finish reading. That is this step's stop rule: fewer than 3 of 5, and the text gets cut by half.
- Whether anyone reaches this point in ordinary play, and at what age.
- The endings of hunters, privateers, explorers and the wanted were read as text and tested, not played to.
