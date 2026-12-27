package game

// Every painting, in sheet order. docs/CAST.md describes the people. A past
// must suit any background, since each career deals one of the three.
var captainCast = [portraitCount]sitter{
	{hurtLook, redHue, [3]string{"Buried nine of a crew of ten and sailed home alone.", "Carried the pox into a garrison on purpose.", "Sold as a cook. Bought the ship she cooked on."}},                         // The Pocked
	{hurtLook, greyHue, [3]string{"Dragged his brother out of a fireship. Got the wrong man.", "Held a powder keg shut with his face. Two crews lived.", "Set the fire himself. Has never said why."}},            // The Burn
	{toughLook, orangeHue, [3]string{"Won her first ship in a fist fight the owner never agreed to.", "Broke out of a whaler by breaking the whaler.", "Banned from every port on the chart but one."}},           // The Brawler
	{madLook, whiteHue, [3]string{"Three captains hired him. All three drowned in calm water.", "Left a seminary in the night. They pay him to stay away.", "Kept a hangman’s accounts and liked the quiet."}},    // The Blank
	{plainLook, yellowHue, [3]string{"Shipped as a boy at nine. Nobody has asked since.", "Took a dead brother’s name, papers and berth.", "Hid in a flour cask for eleven days and came out hired."}},            // The Cook's Boy
	{madLook, tealHue, [3]string{"Ate his boots on a sandbar. Calls it his best year.", "Saw a light under the sea and wants a ship to go back.", "Bet his own life at dice, lost, and is owed a rematch."}},      // The Zealot
	{hurtLook, greyHue, [3]string{"Hanged at noon. The rope broke and so did the hangman.", "Cut down by strangers who wanted a pilot.", "Went over the side tangled in the anchor line and climbed back up."}},   // The Rope
	{charmLook, purpleHue, [3]string{"The coat belonged to a governor. So did the wife.", "Talked his way off the gallows, then went back for his hat.", "Stitched his own lip in a mirror. Blames the mirror."}}, // The Peacock
	{madLook, tealHue, [3]string{"Did the knife trick for coins until somebody pushed.", "Lost a bet about swallowing a sword. Won the next one.", "Bit through a boarding knife and kept both halves."}},         // The Knife-Eater
	{toughLook, yellowHue, [3]string{"Stopped a runaway gun with his chest. The gun was sorry.", "Rang the ship’s bell with his head for a wager.", "Was the anchor once, for most of a gale."}},                  // The Anvil
	{charmLook, purpleHue, [3]string{"Robbed her own wedding and left by the kitchen.", "Ransomed twice. Kept the money the second time.", "Was the pirate’s hostage for a week, then the other way round."}},     // The Heiress
	{hurtLook, greenHue, [3]string{"Sewn into his hammock for burial and objected.", "Survived the ship that killed the plague doctor.", "Drank the bilge on a dare and is still winning."}},                      // The Corpse
	{toughLook, blackHue, [3]string{"Held a leak shut with her back from dusk to dawn.", "Tarred a customs man. He started it.", "Fell in the pitch kettle as a child and climbed out furious."}},                 // The Tar
	{toughLook, redHue, [3]string{"Joined as a butcher. The ship already had a surgeon.", "Won the ear back in court, but not the same ear.", "Fed a starving crew for a month. Nobody asked with what."}},        // The Butcher
	{madLook, greenHue, [3]string{"Counts the waves. The number is getting smaller.", "Spent a winter on a rock with a crew that was not there.", "Heard the wreck coming a week before. Told everybody."}},       // The Twitch
	{toughLook, blueHue, [3]string{"His face is the only copy of the chart.", "Each star is a ship. Ask which ones are still afloat.", "Fell asleep among artists and woke up famous."}},                          // The Ink
	{plainLook, blueHue, [3]string{"Sold bad fish to a governor. The governor remembers.", "Smelled the fire first and saved the whole fleet.", "Broke her nose on the bell the day she was made mate."}},         // The Hook-Nose
	{plainLook, orangeHue, [3]string{"The hat came with the ship. So did the debts.", "Elected as a joke. Hanged the joke’s author.", "Won a duel because nobody could hit him."}},                                // The Runt
	{hurtLook, brownHue, [3]string{"Traded an eye for a pilot’s secrets. Fair price.", "Fought a gull for a fish. The gull has the eye.", "Looked down a barrel once to see if it was loaded."}},                  // The One-Eye
	{madLook, blackHue, [3]string{"Baptised a whole crew at once by sinking them.", "Preached a storm calm, then preached it back.", "Cut the cross himself so the sea would know him."}},                         // The Preacher
	{toughLook, yellowHue, [3]string{"Pulled a plough, then a cannon, then a whole sloop.", "Headbutted a mutiny to a standstill.", "Carried the captain ashore, then went back for the ship."}},                  // The Bull
	{hurtLook, brownHue, [3]string{"A mast fell on him. They replaced the mast.", "Forgot one whole year. Collects people who remember it.", "Stood between two captains who agreed on nothing."}},                // The Split
	{madLook, tealHue, [3]string{"Four minutes under. Says it was crowded down there.", "Sole survivor three times. Nobody will share a boat.", "Was buried at sea by mistake and swam after the ship."}},         // The Drowned
	{charmLook, yellowHue, [3]string{"Sold the navy its own rope twice in one morning.", "Lifted the epaulette off an admiral in mid-salute.", "Ran away to sea, then ran away with the sea’s money."}},           // The Urchin
	{charmLook, greenHue, [3]string{"Won the hat, the ship and the lawsuit in one night.", "Lost everything on a queen. Married to the queen since.", "Marked a deck so well that she cheated herself."}},         // The Gambler
	{hurtLook, greyHue, [3]string{"Told a secret once. Once.", "Took a vow for money, and it was good money.", "Lost his tongue to frost and his patience to people."}},                                           // The Mute
	{toughLook, orangeHue, [3]string{"Forged her own chains, badly, on purpose.", "Made the key first, then let them lock her up.", "Shod a cannon like a horse to win an argument."}},                            // The Smith
	{toughLook, whiteHue, [3]string{"Rowed home from Greenland because the wind was slow.", "Sleeps on deck in January and complains of the heat.", "Bit a shark. It is fairer to say they bit each other."}},     // The Reaver
	{plainLook, greyHue, [3]string{"Lived under a bakery for two years. The baker never knew.", "Stole a ring from a hand that was still using it.", "Knew every way off a prison hulk and sold them singly."}},   // The Rat
	{plainLook, greenHue, [3]string{"Audited a pirate and was promoted to replace him.", "Knows what everyone aboard is worth, to the ounce.", "Shot a man for rounding up."}},                                    // The Clerk
	{hurtLook, whiteHue, [3]string{"Three husbands, one kettle, no questions.", "Went back into the burning galley for the cat. Got the cat.", "Wears black for a ship. The husband is fine."}},                   // The Widow
	{toughLook, brownHue, [3]string{"It was a jaguar. He is wearing some of it.", "Sat on a mutiny until it apologised.", "Lifted a longboat off a boy and forgot to put it down."}},                              // The Bear
	{madLook, redHue, [3]string{"Laughed at a firing squad until it went home.", "Laughs when frightened. Has never been told it helps.", "Found the joke in a shipwreck and will tell you."}},                    // The Laugher
	{plainLook, purpleHue, [3]string{"Betrayed both sides and was thanked by each.", "Sold a map to a man, then sold the man.", "Escaped a galley by recommending somebody else for it."}},                        // The Weasel
	{plainLook, whiteHue, [3]string{"Sweet voice. Four captains followed it onto the rocks.", "Kept the ship’s cat, the ship’s log and the ship.", "Was left ashore as too delicate. Bought the shore."}},         // The Small
	{madLook, orangeHue, [3]string{"Asked what the red barrels did. Knows now.", "Deaf in both ears. Thinks everybody is whispering.", "Blew up the right ship at the wrong time."}},                              // The Powder
	{toughLook, blueHue, [3]string{"Came down from the hills for salt and stayed for cannon.", "Walked through a garrison at noon carrying a chicken.", "Led forty people out in the dark. Counted forty."}},      // The Vane
	{toughLook, blackHue, [3]string{"Let every prisoner go and followed them to sea.", "Still has the keys. Still has some of the prisoners.", "Was the prisoner. Kept the chain as wages."}},                     // The Gaoler
	{hurtLook, purpleHue, [3]string{"Talks little. The last man who laughed talks less.", "Sold to a surgeon for study. Studied him instead.", "Bit the bullet, then fired it back."}},                            // The Swab
	{hurtLook, blueHue, [3]string{"The surgeon was drunk. The sailmaker finished it.", "Went through a windlass and came out taller.", "Was two men’s idea of one good sailor."}},                                 // The Stitched
}

var officerCast = [officerFaces]sitter{
	{toughLook, greenHue, [3]string{"A gun burst beside her. Finished the broadside with the next one.", "Deaf in one ear. Assumes you are too.", "Taught the navy to shoot, then took better pay."}},
	{hurtLook, yellowHue, [3]string{"Best head for figures in the islands until noon.", "Slept through a battle and woke up in command.", "Lost a ship on a clear day. Has not slept properly since."}},
	{charmLook, blueHue, [3]string{"Owns the tavern, the debt, and possibly you.", "Bit the man back. He came off worse.", "Won a sloop from someone who was holding all the cards."}},
	{toughLook, redHue, [3]string{"Fought every sailor on the quay. Hired by the last one.", "The cheekbone was a cannon’s fault.", "Collects debts. Keeps the teeth as receipts."}},
	{hurtLook, greyHue, [3]string{"The hook was a gift from the crew that took the hand.", "Reached into the wrong gun port.", "Ties a better knot than anyone with ten fingers."}},
	{madLook, tealHue, [3]string{"The bird died years ago. Nobody will tell her.", "Predicts the weather, and is right, and will not say how.", "Lived in a crow’s nest from choice."}},
	{plainLook, yellowHue, [3]string{"Has been in nine battles and noticed four.", "Left a farm because it kept moving. It was the drink.", "Never lost a pot, a post or an argument."}},
	{toughLook, blackHue, [3]string{"Shot three captains. All three had it in writing.", "Raised six brothers. Buried the lazy one.", "Held a fort with a goat and a drum."}},
	{hurtLook, orangeHue, [3]string{"Lightning hit the mast. The mast was holding her.", "Struck twice. Refuses to discuss the third.", "Hears thunder a day early."}},
	{charmLook, purpleHue, [3]string{"The coat was payment for silence. So was the ship.", "Danced for a king and left with his spoons.", "Has been engaged in every port. Sells the rings."}},
	{hurtLook, whiteHue, [3]string{"Walked home over the ice. Most of her arrived.", "Lent the nose to a man once. Never again.", "Wintered with bears and preferred the company."}},
	{madLook, redHue, [3]string{"Burned the convent. Kept one candlestick.", "Shaves by feel, in storms, with a cutlass.", "Says the sea told her to join. It was specific."}},
	{toughLook, blueHue, [3]string{"Went down with four ships. Came up with four purses.", "Has buried better captains than you.", "Mended nets, then men, then ships."}},
	{plainLook, greenHue, [3]string{"Sailed a junk alone for a month and charged for it.", "Counted the tide wrong once. Once.", "Knows eleven ways to cheat a scale."}},
	{toughLook, yellowHue, [3]string{"Bit a bosun. Was made bosun.", "Ran from home. Home ran faster and lost.", "Has never been told no by the same man twice."}},
	{hurtLook, purpleHue, [3]string{"Born marked. Told she would drown. Still waiting.", "Hired as a curse. Kept on for the cooking.", "Won every staring match but one. That was a portrait."}},
	{madLook, greenHue, [3]string{"Sewed them shut herself to win a bet about silence.", "Reads fortunes. They are all the same fortune.", "Woke in the morgue and finished her watch."}},
	{toughLook, orangeHue, [3]string{"Commanded a hundred men on land. Says water is easier.", "Took the slaver, then the slaver’s flag, then his name.", "Speaks six languages and swears in a seventh."}},
	{plainLook, greyHue, [3]string{"The coat came off a dead man. So did the cold.", "Has been sick on every sea there is.", "Slept on watch and missed being murdered."}},
	{hurtLook, brownHue, [3]string{"Fell from the topmast and landed on the owner.", "Set the jaw herself, in the dark, with a spoon.", "Talks sideways, shoots straight."}},
	{toughLook, tealHue, [3]string{"Went inside a whale after a good knife.", "Rowed three days towing her own ship.", "Harpooned a customs boat. Said it surfaced."}},
	{madLook, yellowHue, [3]string{"Was painted by a master once. He never recovered.", "Poisoned a duke. Aimed at the duchess.", "Believes it is still carnival."}},
	{plainLook, blueHue, [3]string{"Told the crew she had killed a man. Hides from him.", "Stowed away on the wrong ship. Stayed out of pride.", "Can climb anything. Coming down is the trouble."}},
	{hurtLook, redHue, [3]string{"Taught fencing. The pupils are not available.", "Took every cut facing forward.", "Insulted a regiment, one at a time."}},
	{toughLook, whiteHue, [3]string{"Piloted three navies onto the same rock.", "Paddled past a blockade twice, once for the hat.", "Knew the coast before it had the wrong names."}},
	{toughLook, yellowHue, [3]string{"Held the anchor cable alone when the capstan broke.", "Quit prize fighting when nobody would fight him.", "Was a baker. Does not discuss the baker’s."}},
	{toughLook, blueHue, [3]string{"Heard a mutiny through a deck. No mutiny by morning.", "Spied on a harbour for two kings. Neither knew.", "His last captain whispered something. He wants a word."}},
	{plainLook, greenHue, [3]string{"Found eleven coins missing and sank a company over it.", "Navigates by sums. Has never been lost, only insulted.", "Cheated of a share in ’81. Keeps the page in his coat."}},
	{toughLook, redHue, [3]string{"Fought the press gang. Now runs one.", "Was chained to a mast. Has the mast.", "Lost his temper in Cork. It is still there."}},
	{hurtLook, orangeHue, [3]string{"One ear for theft, one for theft of the ear.", "Heard too much for one governor.", "Reads lips. Yours have been busy."}},
	{madLook, tealHue, [3]string{"Admiral of a fleet only he can see. It is winning.", "Talks to the stone. The stone has good advice.", "Marooned twice on the same island. Went back for the stone."}},
	{plainLook, greyHue, [3]string{"Has survived everything by being below at the time.", "Was hired by mistake and is too polite to say.", "Knows every leak by name."}},
	{toughLook, blackHue, [3]string{"Dug out of three cave-ins. Went to sea for the air.", "Carried a pony up a shaft and a gun up a mast.", "Can smell gold, damp and lies."}},
	{charmLook, yellowHue, [3]string{"Left four weddings by four windows.", "The hat saved his life. The husband missed twice.", "Sang his way past a blockade and back for his hat."}},
	{hurtLook, whiteHue, [3]string{"Went out for a seal. Came back in spring.", "Lost the fingers one winter at a time.", "Set his watch by the whales, until it froze."}},
	{madLook, purpleHue, [3]string{"Third in line to a throne. Is waiting on two.", "Escaped the asylum as its director.", "Fights duels over grammar."}},
	{toughLook, brownHue, [3]string{"Took a sloop with a canoe and good timing.", "Guided a general for a week in a circle.", "Has outlived every treaty he signed."}},
	{plainLook, orangeHue, [3]string{"Says he is a gunner. Has seen a gun.", "Ran from a tannery. You can still tell.", "Won one fight. Tells it as four."}},
	{hurtLook, greenHue, [3]string{"Was shown at fairs. Kept the fairground’s takings.", "Nobody shares his food. He eats very well.", "A shot hit the neck once and gave up."}},
	{toughLook, tealHue, [3]string{"Took the ship that took him. Kept its bell.", "Swam to shore with the captain under one arm.", "Teaches swordplay. Briefly."}},
	{madLook, redHue, [3]string{"Confessed to everything, including things to come.", "Walked to the coast on his knees to join.", "Was thrown out of the Inquisition for enthusiasm."}},
	{plainLook, blueHue, [3]string{"Dropped an anchor without a rope. Twice.", "Kicked by a horse, then hired for his looks.", "Has never once asked where we are going."}},
	{hurtLook, greyHue, [3]string{"The ball aches before rain. The crew pays to know.", "Shot by his brother, for practice.", "Won a battle by standing in front of it."}},
	{toughLook, purpleHue, [3]string{"Took a fort by climbing it with lizards, he says.", "Boarded an Englishman from a fishing boat.", "Has eleven swords and a name for ten."}},
	{charmLook, brownHue, [3]string{"The teeth were a bishop’s. The bishop is well.", "Has lost a leg, a wife and a parrot. Misses the parrot.", "Tells one story. It has improved."}},
	{madLook, yellowHue, [3]string{"Turned gold into lead. Nobody was pleased.", "Drinks from the wrong bottles on purpose.", "Has died twice in the interest of science."}},
	{hurtLook, orangeHue, [3]string{"Went through the fire for the ship’s papers. Freed ninety.", "The grate was locked. The door was not.", "Cooked on, spat on, paid last. Left with the cash box."}},
	{toughLook, whiteHue, [3]string{"Rode a horse onto a ship. Took the ship.", "Drank a harbour dry and slept in the harbour.", "Wrestled the ice and got a draw."}},
	{plainLook, greenHue, [3]string{"Bought a crew from a debtor. They were a bargain.", "Sold fireworks to the besieged and the besiegers.", "Cannot be cheated. Can be annoyed."}},
	{hurtLook, blackHue, [3]string{"The axeman sneezed. The law said once was enough.", "Looks at the world sideways and is usually right.", "Kept the axe. It is for bread."}},
	{charmLook, orangeHue, [3]string{"Stole the oranges, the cart and the magistrate’s horse.", "Jailed for singing. Released for singing.", "Broke the nose on a bishop."}},
	{hurtLook, blackHue, [3]string{"Steers blind by the sound of the shore.", "Saw something once and decided that was enough.", "Knows you by your boots, and what you paid."}},
	{madLook, purpleHue, [3]string{"Drank the compass spirit. Points north ever since.", "Swallowed a pearl and will not say when.", "Bets on anything. Is currently a stake."}},
	{plainLook, brownHue, [3]string{"Ran a pawnshop until the owners came back.", "Buys low, sells lower, makes it up on candles.", "Knows who really sank the packet boat."}},
	{toughLook, greyHue, [3]string{"Cut the badges off with the officer still in it.", "Took a flogging for a friend. Took the whip after.", "Outswam a longboat with a chain on one foot."}},
	{hurtLook, tealHue, [3]string{"Heard the order to retreat as something else.", "The trumpet has stopped two musket balls.", "Shouts secrets. Is not trusted with any."}},
	{madLook, whiteHue, [3]string{"Works nights. All of them.", "Hunted wolves until they moved away.", "Was exhibited in a tent. Burned the tent."}},
	{toughLook, orangeHue, [3]string{"Guarded a sultan’s gate, then left it open.", "Killed a man with a melon. It was a hard year.", "Sharpens at night so you can hear it."}},
	{plainLook, greenHue, [3]string{"Nobody has asked about the stew twice.", "Threw hot fat at a boarding party. Kept the recipe.", "Cooked for an admiral. He is survived by his wife."}},
	{hurtLook, blueHue, [3]string{"The coin is to pay the ferryman. He keeps refusing.", "Hooked by a drunk, landed by a sober crew.", "Won the coin off the man who took the eye."}},
	{toughLook, yellowHue, [3]string{"Powder monkey at eight, gun captain at sixteen.", "Fired a cannon indoors. Won the argument.", "Set the plantation bell ringing and did not stop."}},
	{madLook, redHue, [3]string{"Outlived four husbands and their mothers.", "Has been hanged for a witch, on and off.", "Knows how you die. Finds it very funny."}},
	{hurtLook, greyHue, [3]string{"Left a lord’s service through his gate, with it shut.", "Apologised once. It took a finger.", "Copied the ship’s chart from one look."}},
	{charmLook, brownHue, [3]string{"Owes money in every port and sings about it.", "Talked a hangman into a drink, then another.", "Lied so well that she had to go there after."}},
	{plainLook, tealHue, [3]string{"Holds her breath to end conversations.", "Found a statue down there. They still talk.", "Dived for a ring and came up with the hand."}},
	{toughLook, purpleHue, [3]string{"Walked out of exile the long way round.", "Wrestles for bread. Has never gone hungry.", "Carried a cannon home as a souvenir."}},
	{madLook, blackHue, [3]string{"Paints it fresh each morning so death knows a friend.", "Digs graves in advance. They always fill.", "Was the only one dancing when the ship went down."}},
	{hurtLook, yellowHue, [3]string{"Wired it with his own watch chain. He was late.", "Insulted the wrong duchess, correctly.", "Still wins eating contests. Do not ask how."}},
	{toughLook, greenHue, [3]string{"Burned the fort, then came back for the nails.", "Can put an arrow through a ring at sea.", "Traded with pirates until there were none left."}},
	{plainLook, redHue, [3]string{"Counts everything. You were eleven short.", "Left a lighthouse because of the noise.", "Has the only honest logbook afloat. Sells copies."}},
	{hurtLook, orangeHue, [3]string{"Kept the scalp. Wears it Sundays.", "The other fingers are in three different countries.", "Was left for dead and took it personally."}},
	{charmLook, whiteHue, [3]string{"Lost the teeth on a ship’s biscuit. Beat the baker.", "Keeps smiling until you pay.", "Was a bishop’s niece in three counties."}},
	{toughLook, blueHue, [3]string{"Crossed a desert to see the sea. Was not impressed.", "Guarded a queen’s treasure, then guarded it elsewhere.", "Never raises her voice. Raises other things."}},
	{madLook, greyHue, [3]string{"The crab is first officer. You are acting captain.", "Married the sea. The sea is behind on money.", "Eats only what the tide leaves."}},
	{hurtLook, purpleHue, [3]string{"Threw the lamp. It was a small room.", "Held the wheel while the wheel was on fire.", "Lets people guess. Charges for each guess."}},
	{toughLook, redHue, [3]string{"Set fire to the sugar and walked down by its light.", "Works two watches so nobody works none.", "Bought six tickets with one fist."}},
	{madLook, blueHue, [3]string{"Saw the bottom. Says it saw him.", "Has a map of the currents nobody else believes.", "Sleeps in a barrel, for the acoustics."}},
	{plainLook, purpleHue, [3]string{"Quit the church over a pie.", "Weighs the same as two gunners. Eats as three.", "Knows which barrels are really salt beef."}},
	{hurtLook, tealHue, [3]string{"Sewed it himself with a mirror and a bad mood.", "Dived for a chain and came up with the eye gone.", "Aims better since. Tells everyone."}},
	{toughLook, yellowHue, [3]string{"Stormed five walls. One of them was his own.", "Loaded guns until the guns gave up.", "Was given a horse for bravery. Ate it for sense."}},
	{charmLook, whiteHue, [3]string{"Passed as a count for a year. The count was grateful.", "Defends pirates in court. Loses, but beautifully.", "Has a wife in the navy."}},
	{hurtLook, brownHue, [3]string{"Fell down a hold in 1670-something. Still annoyed.", "Dragged under the keel. Counted the nails.", "Built his own neck out of a saddle."}},
	{madLook, greyHue, [3]string{"Raised by a dog. A good dog, he says.", "Howls. The crew has started joining in.", "Bitten once. Bit it back."}},
	{toughLook, orangeHue, [3]string{"Stood on the whale to finish the job.", "Threw a harpoon through a mainsail, a mast and an argument.", "Never learned to swim. Sees no reason."}},
	{plainLook, blueHue, [3]string{"Has signed on nine times. Thinks it is the first.", "Was a judge. Sentenced himself by accident.", "Remembers every song and no names."}},
	{toughLook, greenHue, [3]string{"Moved a village overnight and left the soldiers a kettle.", "Shot out the governor’s candles. All of them.", "Can stand still for a day. Has a record."}},
	{hurtLook, yellowHue, [3]string{"Doctors gave him a week. He has buried the doctors.", "Pickled like a herring and just as long lasting.", "Drank with death. Death paid."}},
	{madLook, blackHue, [3]string{"Cured one patient. Has been looking for how ever since.", "Kept the mask and sold the medicine.", "Washes his hands forty times a day. Has reasons."}},
	{plainLook, redHue, [3]string{"Was a gunner. Pardon? A gunner.", "Won a boat race in the wrong direction.", "Fixes everything twice, once by accident."}},
	{hurtLook, purpleHue, [3]string{"The nose went first, then the inheritance.", "A gentleman until the money, the nose and the horse.", "Knows every surgeon and owes them all."}},
	{toughLook, greyHue, [3]string{"Whistled once. The mast came down.", "Skied to the war and won it on Tuesday.", "Has a knife for each day, and one for feast days."}},
	{charmLook, tealHue, [3]string{"Fell off the roof into the right window.", "Beaten by six men. You should see the seventh.", "Was the footman, then the heir, then the thief."}},
	{madLook, orangeHue, [3]string{"Predicted this. All of this. Ask him.", "Crossed the sands with a boat on his back.", "Each patch is a ship that did not listen."}},
	{hurtLook, greenHue, [3]string{"The plate rings when hit. In B flat.", "Charged a battery. Reached it.", "Forgets faces. Remembers insults."}},
	{toughLook, brownHue, [3]string{"Walked the silver across a continent and off the map.", "His mule was hanged as an accomplice.", "Buried himself for two days to win an ambush."}},
	{plainLook, whiteHue, [3]string{"Sang for a king until his voice broke, and the window.", "Rat catcher. Payment by the tail.", "Prays loudly. Steals quietly."}},
	{hurtLook, redHue, [3]string{"One spear, both cheeks. He was yawning.", "Advised a king. The next king did not listen.", "Can whistle two notes at once since."}},
	{madLook, blueHue, [3]string{"Best swordsman aboard. Must not be woken.", "Has not been properly awake since the wreck.", "Steers in his sleep, better than you."}},
	{toughLook, purpleHue, [3]string{"Settles matters. Yours is under review.", "Never swears, shouts or misses.", "Left the island with one cousin. Kept the cousin."}},
	{hurtLook, orangeHue, [3]string{"Collected taxes. Once.", "Feathered in three towns. Holds the record.", "The goose came too. The goose is doing well."}},
	{plainLook, orangeHue, [3]string{"Sold onions to both fleets during the battle.", "Walked aboard to complain and never left.", "Can haggle a dead man up."}},
	{toughLook, tealHue, [3]string{"Born on deck in a gale. Unimpressed by gales.", "Stole her first boat at ten, and her first crew at twelve.", "Knifed her own shadow. It has behaved since."}},
	{hurtLook, whiteHue, [3]string{"Sat eight days on a drifting hatch, singing.", "Was offered the last boat. Gave it to a dog.", "Cannot feel cold, heat or embarrassment."}},
	{madLook, yellowHue, [3]string{"Queen of an island. The island has not been told.", "Draws charts of places that turn up later.", "Ate the treasure map to keep it safe."}},
	{toughLook, brownHue, [3]string{"Forty fights. Remembers six.", "Knocked out a horse. The horse started it.", "Threw a match once and has been paying it back."}},
	{plainLook, blackHue, [3]string{"Has kept the night watch for six years by choice.", "Reads other people’s letters to help them sleep.", "Escaped by walking out with the laundry."}},
	{charmLook, tealHue, [3]string{"Has three eyepatches. This one is for company.", "Bought her freedom, then bought the seller.", "Runs the only honest crooked game in the islands."}},
	{hurtLook, redHue, [3]string{"He used the whip once. She used it twice.", "Set forty horses loose in a cathedral.", "Has a list. Your name is spelled wrong on it."}},
	{toughLook, greyHue, [3]string{"The pot is a helmet. The helmet is also dinner.", "Was the whole garrison, for a winter.", "Loaded guns for six sides in one war."}},
	{madLook, blueHue, [3]string{"Left the order. Took the bell.", "Blesses the shot, then apologises to it.", "Heard a voice. It wanted grapeshot."}},
	{plainLook, greenHue, [3]string{"Joined to draw birds. Has drawn four and shot one.", "Named a fish after the captain. It is an ugly fish.", "Sees fine. Looks at the wrong things."}},
	{hurtLook, orangeHue, [3]string{"A cannonball took the jaw. She sank the cannon.", "Commands with one hand sign. You will learn it.", "Was given up twice. Buried both surgeons."}},
	{toughLook, purpleHue, [3]string{"Robbed the silver road until the road gave up.", "Stole a cannon from inside a church, during it.", "Her brother is the law. They write."}},
	{madLook, brownHue, [3]string{"The rat gets half. It is in the articles.", "Ate through a siege and out the other side.", "Was a tulip merchant. Lost it over a tulip."}},
	{charmLook, yellowHue, [3]string{"Sold the same beach to four nations.", "Guided them inland. Came back alone and richer.", "Swims out to ships and leaves with the bell."}},
	{hurtLook, greenHue, [3]string{"Took the cure. The disease was better.", "Glows a little. Useful below decks.", "Sold tonic for years. Finally tried it."}},
	{toughLook, blackHue, [3]string{"Held the pass alone. Let one through for the news.", "Rode to the coast and kept going.", "One dot for each time she forgave someone."}},
	{plainLook, whiteHue, [3]string{"Has said nine words this year. Four were ‘no’.", "Waited out a storm by not mentioning it.", "Fishes through battles."}},
	{madLook, orangeHue, [3]string{"Every key opens something. Has not found what.", "Knocked on a coffin once. Got an answer.", "Sells winds in knotted string. They work."}},
	{hurtLook, blueHue, [3]string{"The shark is the one with the bad memory.", "Fell in twice the same morning.", "Kept a tooth. It kept an ear."}},
	{toughLook, redHue, [3]string{"There was a feud. She is what is left of it.", "Forgives nothing. Keeps it alphabetical.", "Fed the soldiers well. Then the ground."}},
	{plainLook, tealHue, [3]string{"Won the berth in a raffle. Second prize was nothing.", "Has fallen off every part of this ship.", "Whistles. It has caused two storms."}},
	{hurtLook, greyHue, [3]string{"The snake died. Everyone agrees that was odd.", "Half of her is always bluffing.", "Plays cards on the good side, collects on the bad."}},
	{toughLook, yellowHue, [3]string{"Rowed down a river and forgot to stop at the end.", "Buried the gold. Then buried the map.", "Shot the hat. Then shot the rest."}},
	{madLook, purpleHue, [3]string{"The groom is out there somewhere. He should run.", "Looks through the wrong end. Prefers people small.", "Christened a ship by headbutting it."}},
	{plainLook, yellowHue, [3]string{"Sold a leaking boat and was a passenger.", "Has eighteen cousins in every port.", "Swears by saints nobody else has heard of."}},
	{toughLook, tealHue, [3]string{"Sailed a haystack to Iceland for a bet.", "Refuses charts. The coast knows where he is.", "Three wrecks, dry socks every time."}},
	{madLook, redHue, [3]string{"Declared war on England. England was not told.", "Ate the bet, then the man’s hat.", "Fights naked. The coat is a courtesy."}},
	{charmLook, greenHue, [3]string{"Changed sides, name and faith in one afternoon.", "Ransomed his own father, at a discount.", "Has a palace. Cannot go home to it."}},
	{hurtLook, greyHue, [3]string{"The dogs were guarding the wrong man.", "Went back for the smallest dog. Still has it.", "Escaped over the moor with nine hounds after."}},
	{toughLook, blackHue, [3]string{"The chain was his. Now it is a reminder.", "Bargained a fleet out of a harbour with one word.", "Sank his own ship to stop her being sold."}},
	{plainLook, brownHue, [3]string{"Followed a cheese aboard.", "Deserted from four armies, each for lunch.", "Strong enough to row alone. In circles."}},
	{madLook, whiteHue, [3]string{"Opened the wrong hatch. Will not say which.", "Went in a young man, came out in the morning.", "Screams at noon. You could set a clock."}},
	{hurtLook, blueHue, [3]string{"A crocodile has the arm. He has the crocodile.", "Sailed the galleon route eleven times. Paid for two.", "Throws left now. Threw right then. Never missed."}},
	{toughLook, yellowHue, [3]string{"Wrestled for the hat. The alligator lost it fairly.", "Poled a raft of stolen rum through a town parade.", "Shaves with the knife you are thinking of."}},
	{plainLook, orangeHue, [3]string{"Wears everything he owns, for safety.", "Lent money to a hanged man. Collected.", "Has never bought a round."}},
	{madLook, tealHue, [3]string{"Came up too fast. Part of him has not arrived.", "Heard bells down there, and voted.", "Holds conversations with his own bubbles."}},
	{toughLook, redHue, [3]string{"Took eleven prisoners with an empty gun.", "Ran from the mountains to the sea in nine days.", "Read the treaty aloud, then ate it."}},
	{charmLook, purpleHue, [3]string{"Sang so well that they forgot to shoot.", "Booed in Naples. Bombarded Naples.", "Every wound was somebody’s jealous husband."}},
	{hurtLook, greenHue, [3]string{"Put his face where a rabbit should be.", "Transported for one pheasant. Took the ship.", "Sets traps in the hold. Mind your feet."}},
	{toughLook, whiteHue, [3]string{"Marched to Poland, twice, by accident.", "Drills the hens. They are coming on.", "Has shouted himself taller."}},
	{plainLook, blackHue, [3]string{"Has been in mourning since birth.", "Predicts disaster daily. Has a good average.", "Told a joke once. The mast fell."}},
	{madLook, yellowHue, [3]string{"Names each ball. Weeps when they leave.", "Married a cannon. She is a sixteen-pounder.", "Has fired on every flag, including his."}},
	{charmLook, blueHue, [3]string{"Lit the fort’s magazine to see the pigeons go.", "Has two fathers. Owes both money.", "Stole a flag from every fort on the coast."}},
	{hurtLook, brownHue, [3]string{"Garrotted on a Friday. They stop at sundown.", "Whispers everything. It is worse.", "Denounced himself to get a night indoors."}},
	{toughLook, orangeHue, [3]string{"Threw an anchor at a boarding party.", "Undefeated, except by stairs.", "Lifts the gun so that others can sweep."}},
	{madLook, greenHue, [3]string{"Lived under a bridge and charged for it.", "Swallowed the key to the powder room.", "Eats flies in front of guests, for effect."}},
	{plainLook, greyHue, [3]string{"Left the monastery over a point of doctrine and a boat.", "Fell from a mountain. Recommends it once.", "Makes tea during broadsides. Has not spilled."}},
	{hurtLook, purpleHue, [3]string{"Walked out of three prisons. Paid at one.", "Picked every lock but the first.", "The hat has a false top. So has he."}},
	{toughLook, tealHue, [3]string{"Rammed a warship with a sardine boat.", "Fed the town for a winter and never said how.", "Has outrowed the tide, the law and a priest."}},
}
