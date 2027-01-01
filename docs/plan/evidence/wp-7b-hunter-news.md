# Hunter news at the league

1 January 2027, WP-7b on top of WP-7's `df0befdd`. Scripted play in the real game window by keyboard and mouse. No human playtest yet.

## Try it in two minutes

Run `make play-hunter-news`. You lie off Santa Luz, a pirate port, with +60 league standing. The English have sent the brig Resolute after you.

1. Press **Enter** to dock. The quay opens on “Someone is hunting us”.
2. Press **F**. Crispin Gull, the harbour master, names the ship and says where she was, when, and which way she was heading.
3. Click **Mark where she was seen on my chart**, or press **Tab** then **Enter**.
4. Press **Escape** twice to leave, then **M**. Click the mark to plot a course there, or plan a route around it. **C** clears the chart.

The question for you: looking at the chart later, do you read the mark as where she *was*? If it reads as where she *is*, this step should stop and change.

## What I saw

| Situation | What happened |
| --- | --- |
| News 9 days old | The quay names the ship. The office shows the spot on a chart and offers to mark it. ![The warning](hunter-news/news.webp) |
| News 2 months old | He calls it old news and says she could be anywhere. Another league port may know more. ![Old news](hunter-news/old.webp) |
| No news | He says no ship has brought word, and that this doesn't mean the sea is clear. ![No news](hunter-news/none.webp) |
| +59 standing, and a hunter is out | He doesn't say a ship is already out, and names none. The office shows that the English want you, as WP-7 does at every port, and he says what +60 would earn. ![Below +60](hunter-news/below-60.webp) |

In the first run I marked the spot and put to sea. Two days later the Resolute came into sight 13 tiles away and gave chase. The mark stayed where she had been seen on 22 March.

![The hunter arrives](hunter-news/hunter-found.webp)
![The mark has not moved](hunter-news/chart-later.webp)

After WP-7 merged I replayed every case on `master`, and one more: she gave up and I saw her five tiles off, sailing home. The mark lifted and the port stopped warning me. When she gave up behind the island, out of sight, the mark stayed. I placed her by hand in both runs.

![Seeing her sail home](hunter-news/sailing-home.webp)

## Rules worth knowing

- Each port uses the newest sighting that ships have brought to it. An older report never replaces a newer mark on your chart.
- The mark lifts when you learn the hunt is over, or when you clear the chart. Coming close enough to read her name as she sails home counts as learning it. If she gives up out of sight, the port goes on repeating the old news with its date. Marking also writes the sighting in the captain's log.
- The mark is one optional field in the save. The format number is unchanged.

The sightings in these runs were staged: a trader was given the sighting and docked with it. WP-7's own test covers traders spotting her and carrying the news.
