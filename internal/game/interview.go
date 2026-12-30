package game

const sponsorshipCost = 5

var recruitStories = [...]struct{ request, memory string }{
	teachWatch: {"I know this harbour. I need a pilot to teach me the outer channel.", "A pilot took me through the channel in thick fog."},
	earnShare:  {"I can run a cargo. I’d like to learn to keep honest books.", "The clerk taught me to balance a ledger before we sailed."},
	chartLight: {"I know the reef. Will you pay the chartmaker to teach me to draw it?", "My first chart still has the chartmaker’s corrections in red."},
	supplyInn:  {"I can outrun a tide. I want a lesson in bargaining for the inn.", "I learned to bargain on the quay before I stepped aboard."},
	supplyLoft: {"I can mend a sail. I’d like one last lesson from the master cutter.", "The master showed me how to cut a storm sail."},
	findWreck:  {"I know where to dive. Can we hire a diver to teach me the currents?", "An old diver showed me where the current turns over the wreck."},
}
