package beach

// Words between | are separate pages. The speech is flavour. News and notes say
// what happened, or will happen, in plain words.

type beat struct {
	id   string
	from int                 // the first visit it can happen on
	when func(*Village) bool // what it follows from, if anything
	news func(*Village) string
	says func(*Village) map[Who]string
	ask  *ask
}

type ask struct {
	of        []Who
	choices   []Choice
	alone     string // what they do if you never answer
	aloneNews string
	aloneSays map[Who]string
}

// Choice is one answer. Note is what it does, which the player reads first.
type Choice struct {
	ID, Label, Note string
	news            string
	says            map[Who]string
	sore            Who // whoever holds it against you
	lasts           int // for how many more visits
	why             string
}

func (b *beat) choice(id string) *Choice {
	if b.ask == nil {
		return nil
	}
	for i := range b.ask.choices {
		if b.ask.choices[i].ID == id {
			return &b.ask.choices[i]
		}
	}
	return nil
}

func beatByID(id string) *beat {
	for i := range beats {
		if beats[i].id == id {
			return &beats[i]
		}
	}
	return nil
}

var opening = map[Who]string{
	Mags:   "Mind the floor, it slopes. She’s a ship. I’ve put the good rum at the low end, since that’s where it was going.|Eleven years I cooked in that hull and never once stood still in it. I’ll keep the place. You keep coming back.",
	Nan:    "Six years I’ve aimed at strangers for you. First time I’ve had something behind me.|I’ll watch the water. If it’s a friend, I’ll wave. If it isn’t, I’ll wave something else.",
	Tobias: "I ran from the navy in March. I still wake up when her bell would ring.|Give me a hammer and I sleep better. There’ll be a hut here when you’re back. It might even be straight.",
	Pip:    "Best spot on the beach! At home I could only see roofs.|I want a fire they can see from the moon. There’s driftwood along the water. Bring me three good bits, and light it yourself. She was your ship.",
}

const crackedOpening = "You cracked her coming in. I can see the sea through the back wall. I’ll stuff it with sailcloth until somebody does better."

var party = map[Who]string{
	Mags:   "First one’s free, Captain. After that you’re a customer.",
	Nan:    "I’ve blown up nine ships and never sat by a fire I liked. Move up.",
	Tobias: "Half a day on this beach and nobody’s shouted at me. I keep waiting for it.",
	Pip:    "Look back when you’re out there. You’ll see it for miles. I’ll keep it going till you can’t.",
}

var sore = map[Who]string{
	Mags:   "You’ll get your drink. You won’t get a smile with it.",
	Nan:    "I saw you coming. I didn’t wave.",
	Tobias: "I’ve nothing to say to you, Captain. I’d like to get on.",
	Pip:    "I’m not talking to you. This doesn’t count.",
	Ines:   "I baked for everyone else.",
}

func only(m map[Who]string) func(*Village) map[Who]string {
	return func(*Village) map[Who]string { return m }
}

func plain(s string) func(*Village) string { return func(*Village) string { return s } }

func either(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

// Filled in at start-up, since what somebody says can depend on earlier beats.
var beats []beat

func init() {
	beats = []beat{
		{
			id: "hut", from: 1, news: plain("Tobias has built the first hut. Nan lives in it."),
			says: only(map[Who]string{
				Nan: "That’s my hut. Six years in a hammock, and now I’ve a door. I’ve opened and shut it all week.",
				Pip: "I get the next one. Tobias said “We’ll see”, and that’s a promise.",
			}),
		},
		{
			id: "ground", from: 1, news: plain("Mags and Tobias both want the only flat ground on the beach."),
			says: only(map[Who]string{
				Mags:   "That’s the only soil on this beach, and I want beans in it. He wants to build a boat there. You can’t eat a boat.",
				Tobias: "I need flat ground to build a boat. With a boat we could fish. And if the navy ever finds me here, I could go.",
				Nan:    "They’ve been at it for a week. I’ve started timing them.",
			}),
			ask: &ask{
				of: []Who{Mags, Tobias},
				choices: []Choice{
					{ID: "mags", Label: "Give the ground to Mags", Note: "She plants beans. Tobias gets no boat and stays angry with you for a while.",
						news: "Gave the flat ground to Mags for her beans", sore: Tobias, lasts: 1, why: "Angry that you gave the ground to Mags",
						says: map[Who]string{Mags: "Beans! You’ll get the first bowl. He’ll get the second, if he asks nicely.", Tobias: "Beans. Right. I’ll be down the far end, if anybody wants a boat they can’t have."}},
					{ID: "tobias", Label: "Give the ground to Tobias", Note: "He starts a boat. Mags gets no garden and stays angry with you for a while.",
						news: "Gave the flat ground to Tobias for his boat", sore: Mags, lasts: 1, why: "Angry that you gave the ground to Tobias",
						says: map[Who]string{Tobias: "I’ve had the keel cut since Tuesday. I didn’t like to say.", Mags: "A boat. Lovely. We’ll have it with salt."}},
				},
				alone: "mags", aloneNews: "Nobody settled the argument over the ground, so Mags planted beans there one night while Tobias slept.",
				aloneSays: map[Who]string{
					Mags:   "You sailed off and never said who gets the ground. So I planted it in the dark. He sleeps like a dead man.",
					Tobias: "I woke up and there were beans. I still can’t prove anything.",
				},
			},
		},
		{
			id: "goat", from: 2, news: plain("A goat walked out of the jungle. Pip has named it Admiral, and Mags wants to cook it."),
			says: func(v *Village) map[Who]string {
				return map[Who]string{
					Pip:    "He’s called Admiral! He’s very sorry about everything. Look, that’s his sorry face.",
					Mags:   either(v.did("ground", "mags"), "That animal has eaten half my beans and a tablecloth. I’ve a pot it would fit in.", "That animal has eaten a tablecloth, my ledger and most of a hat. I’ve a pot it would fit in."),
					Tobias: either(v.did("ground", "tobias"), "It ate the sail off my boat. The boat hasn’t got a mast yet. It went looking for the sail.", "It stands on my chest at dawn. Every dawn."),
					Nan:    "I outrank an admiral on this beach. I’ve told it so.",
				}
			},
			ask: &ask{
				of: []Who{Mags, Pip},
				choices: []Choice{
					{ID: "keep", Label: "The goat stays", Note: "Pip keeps Admiral. Mags is angry with you for a while.",
						news: "Let Pip keep the goat", sore: Mags, lasts: 1, why: "Angry that you let the goat stay",
						says: map[Who]string{Pip: "Did you hear that, Admiral? You’re crew!", Mags: "Fine. It eats what you eat. I’ll serve it in your bowl."}},
					{ID: "eat", Label: "Cook the goat", Note: "Everyone eats well tonight. Pip is angry with you for a long while.",
						news: "Had the goat cooked", sore: Pip, lasts: 3, why: "Angry about what you did to Admiral",
						says: map[Who]string{Mags: "I’ll do it kindly, and I’ll do it with onions.", Pip: "He was sorry. I told you he was sorry."}},
				},
				alone: "keep", aloneNews: "Nobody dared tell Pip, so the goat stayed.",
				aloneSays: map[Who]string{
					Mags: "I sharpened the knife, and then Pip looked at me. So we have a goat.",
					Pip:  "Mags gave him a bowl with his name on it! She says she didn’t.",
				},
			},
		},
		{
			id: "stranger", from: 2, news: plain("A woman called Ines walked out of the jungle and asked for work."),
			says: only(map[Who]string{
				Ines:   "Nine days I’ve walked, from the other side. I can bake, shoot and keep my mouth shut. I won’t tell you who I’m walking away from.",
				Nan:    "Soldier’s boots, and no soldier. I don’t like a story with a hole in it.",
				Mags:   "She made bread this morning. Out of what, I couldn’t tell you. I had three helpings.",
				Tobias: "She asked me what I ran from, and I told her. Then she passed me the bread. That was all.",
			}),
			ask: &ask{
				of: []Who{Ines, Nan},
				choices: []Choice{
					{ID: "stay", Label: "Let Ines stay", Note: "She moves in and bakes for everyone. Nan is angry with you for a while.",
						news: "Let Ines stay on the beach", sore: Nan, lasts: 1, why: "Angry that you let a stranger stay",
						says: map[Who]string{Ines: "Then I’ll need flour, a door that shuts, and nobody asking.", Nan: "Your beach, Captain. I’ll sleep with my boots on."}},
					{ID: "go", Label: "Send Ines away", Note: "She leaves tonight for good. Tobias is angry with you for a while.",
						news: "Sent Ines away", sore: Tobias, lasts: 2, why: "Angry that you sent Ines away",
						says: map[Who]string{Tobias: "She ran, same as me. You let me stay.", Nan: "It’s safer. It isn’t kinder. I know the difference, Captain."}},
				},
				alone: "stay", aloneNews: "Nobody could agree about Ines, so she stayed.",
				aloneSays: map[Who]string{
					Ines: "You left without a yes or a no. I took it for a yes.",
					Nan:  "She’s still here. She baked me a loaf with an N on it. I’m not saying it worked.",
				},
			},
		},
		{
			id: "storm", from: 2,
			news: func(v *Village) string {
				return either(v.Cracks > 0, "A storm came in where the {ship} cracked on landing, and took out part of her side. They’ve boarded it up.", "A storm came through. The {ship} was put down gently, so she never let in a drop.")
			},
			says: func(v *Village) map[Who]string {
				return map[Who]string{
					Mags:   either(v.Cracks > 0, "You remember hitting this beach like a cannonball? So does the sea. It came in by the same hole.", "Two days it blew, and not a cup moved. You put her down like an egg, Captain."),
					Nan:    "My hut went to sea without me. Tobias built another. This one leans the other way.",
					Tobias: either(v.Cracks > 0, "That’s nine planks and a door in her side. If anybody asks, it’s a window.", "I sat it out in the {ship} with everyone else. Nobody slept. Nobody minded."),
					Pip:    "A tree fell over! I heard it! I was under a table!",
				}
			},
		},
		{
			id: "sign", from: 2, news: plain("Tobias painted a sign for the tavern. He spelled the {ship} wrong."),
			says: only(map[Who]string{
				Tobias: "It’s spelled how it sounds.",
				Mags:   "He asked me how to spell it. After. He asked me after.",
				Pip:    "Everyone calls her the {sign} now. It’s on the sign!",
			}),
		},
		{
			id: "bell", from: 3, news: plain("The ship’s bell has gone missing, and somebody has been digging in the sand."),
			says: only(map[Who]string{
				Mags:   "Somebody had the bell off its hook in the night. I’ve asked everyone. It didn’t take long.",
				Tobias: "I buried it. Don’t tell Mags. Every time it rang, I was back aboard that navy ship.",
				Nan:    "There’s fresh-dug sand by the trees. I notice things. It’s my job.",
				Pip:    "I know who did it. I’m not allowed to say. It wasn’t Admiral.",
			}),
			ask: &ask{
				of: []Who{Tobias, Mags},
				choices: []Choice{
					{ID: "hang", Label: "Hang the bell up again", Note: "Mags gets her bell back. Tobias is angry with you for a while.",
						news: "Dug up the ship’s bell and hung it back on the tavern", sore: Tobias, lasts: 1, why: "Angry that you hung the bell again",
						says: map[Who]string{Mags: "There she is. I’ll ring it for supper. Only for supper.", Tobias: "Supper. I can manage supper. Probably."}},
					{ID: "leave", Label: "Leave the bell buried", Note: "Tobias sleeps. Mags is angry with you for a while.",
						news: "Left the ship’s bell buried for Tobias’s sake", sore: Mags, lasts: 1, why: "Angry that you know where the bell is",
						says: map[Who]string{Tobias: "Thank you. I’ll bang a pan for supper. A pan’s all right.", Mags: "You know where it is. I can see it on your face. Keep it, then."}},
				},
				alone: "leave", aloneNews: "Nobody ever found the ship’s bell. Tobias knows where it is.",
				aloneSays: map[Who]string{
					Tobias: "I’ve slept nine nights in a row. Funny, that.",
					Mags:   "I’ve given up on the bell. I bang a pan now. I’ve got rather good.",
				},
			},
		},
		{
			id: "swing", from: 2, news: plain("Pip hung a swing from a palm."),
			says: only(map[Who]string{
				Pip:  "Nan uses it. She goes when she thinks nobody’s looking.",
				Nan:  "I was testing the rope.",
				Mags: "You should see her go. She’s fifty-one.",
			}),
		},
		{
			id: "whale", from: 3, news: plain("A dead whale washed up. They burned its oil for a month."),
			says: only(map[Who]string{
				Mags:   "A month of free lamps, Captain. And a month when nobody could taste anything.",
				Pip:    "I stood inside it! Right inside! I had to sleep outside after.",
				Tobias: "I’ve kept the ribs. I don’t know what for yet. Something with ribs.",
			}),
		},
		{
			id: "still", from: 3, news: plain("Nan built a still behind the huts. It blew up. Nobody was hurt."),
			says: only(map[Who]string{
				Nan:  "I’ve lost my eyebrows, and I’d do it again.",
				Mags: "It was good, though. What there was of it.",
				Pip:  "Best thing I’ve ever seen. Is she making another one?",
			}),
		},
		{
			id: "beans", from: 2, when: func(v *Village) bool { return v.since("ground", "mags") >= 1 }, news: plain("Mags’s beans came up. There is nothing else for supper."),
			says: only(map[Who]string{
				Mags:   "I’ve got beans on both sides of the path. Have some. Take some. Please take some.",
				Tobias: "Beans on Monday. Beans on Tuesday. I’d have had a boat by now.",
				Nan:    "I can still aim. But I’m no longer quiet.",
			}),
		},
		{
			id: "launch", from: 3, when: func(v *Village) bool { return v.since("ground", "tobias") >= 2 }, news: plain("Tobias finished his boat. He could leave now, but he’s still here."),
			says: only(map[Who]string{
				Tobias: "She floats. I could go any night I like. I keep going fishing instead.",
				Mags:   "Fish! I take back most of what I said about that boat.",
				Nan:    "He rows out, he sits there, and he rows back. I count him in.",
			}),
		},
		{
			id: "wedding", from: 4, when: func(v *Village) bool { return v.since("stranger", "stay") >= 2 && v.Sore(Tobias) == "" }, news: plain("Tobias and Ines want to get married, and a captain can do it."),
			says: only(map[Who]string{
				Tobias: "You’re a captain. It counts aboard a ship, and that’s a ship. I’ve checked. Will you do it?",
				Ines:   "I said yes before he’d finished asking. He had a speech. I’ll hear it later.",
				Mags:   "I’ve baked something. I don’t bake. Say something kind about it.",
				Nan:    "I said she’d a hole in her story. Turns out he fits in it.",
				Pip:    "I’m in charge of throwing things!",
			}),
			ask: &ask{
				of:      []Who{Tobias, Ines},
				choices: []Choice{{ID: "marry", Label: "Marry them", Note: "Tobias and Ines are husband and wife, and they share one hut.", news: "Married Tobias and Ines", says: map[Who]string{Tobias: "I’d a speech ready. It’s gone. It was a good one.", Ines: "Now somebody knows where I am. I find I don’t mind."}}},
				alone:   "marry", aloneNews: "You sailed before the wedding, so Nan married Tobias and Ines herself.",
				aloneSays: map[Who]string{
					Nan:    "You’d gone, so I did it. I used a cutlass and a bucket. It was very moving.",
					Ines:   "Nan married us. She said “Fire” at the end. I think it still counts.",
					Tobias: "I got to do my speech. Nan told me to hurry up.",
				},
			},
		},
		{
			id: "baby", from: 6, when: func(v *Village) bool { return v.since("wedding", "marry") >= 2 }, news: plain("Tobias and Ines have a daughter. They named her {girl}, after your ship."),
			says: only(map[Who]string{
				Ines:   "She’s called {girl}. She was born aboard. Mags caught her, and Nan fainted.",
				Tobias: "I built a cradle. It rocks a bit too well. She likes it.",
				Nan:    "I didn’t faint. I sat down suddenly.",
				Mags:   "She’s got your ship’s name and she’s twice as loud.",
				Pip:    "I’m not the youngest any more! I’m going to teach her everything.",
			}),
		},
	}
}

// chat is for when nobody has news.
var chat = map[Who]func(*Village) []string{
	Mags: func(v *Village) []string {
		out := []string{
			"I still brace myself when a wave comes in. Eleven years, and my knees don’t believe it’s over.",
			"A man walked in and asked for a room. I said it’s a hold. He slept very well.",
			"I found a cannonball in the bread oven. I bake round it.",
		}
		if v.did("ground", "mags") {
			out = append(out, "There’s bean soup, bean stew, or beans.")
		}
		return out
	},
	Nan: func(v *Village) []string {
		return []string{
			"Four sails this month, and none of them for us. I like a dull month.",
			"I shout “Fire” in my sleep, they tell me. Nobody ever fires. We’ve got soft.",
			"I’ve a bad knee, a good chair and a view. I never planned for this.",
		}
	},
	Tobias: func(v *Village) []string {
		return []string{
			"I dreamed about the navy again. In this one they’d run out of biscuits. That’s better than it was.",
			"I’m fixing the thing I fixed last time. It’s how I know it’s mine.",
			"If you ever see the Falcon, you haven’t seen me.",
		}
	},
	Pip: func(v *Village) []string {
		out := []string{
			"I counted all the stars on this side. You’ll have to do the other side.",
			"I found a crab with one big claw. I’ve called him Mags. Don’t tell her.",
			"I burned a boot by accident. It wasn’t mine. Is it yours?",
		}
		if v.did("goat", "keep") {
			out = append(out, "Admiral can count to two. He does it with his foot. He won’t do three.")
		}
		return out
	},
	Ines: func(v *Village) []string {
		return []string{
			"Nobody’s asked. I notice that. Thank you.",
			"The oven’s a ship’s stove, the flour’s got sand in it, and they fight over the crust.",
			"I look at the trees less than I did.",
		}
	},
}
