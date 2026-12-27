# The cast

Forty captains and 150 officers. This page is the brief for painting them. `cast_data.go` holds the tags and pasts the game uses, in the same order as the sheets in `assets/menu`.

![All forty captains at age 20](screenshots/cast.jpg)

![Five captains at 20, 28, 36, 44 and 52](screenshots/cast-ages.jpg)

## Rules for the art

- **Paint the moment you first meet them.** They react to you. Most look straight at you. Almost nobody smirks or gazes into the distance.
- **Keep the mix.** About a third are tough, a quarter damaged, a sixth unhinged, a sixth ordinary and under a tenth charming. Spread every type across sexes and origins.
- **Go all the way.** Burns, scars and madness should startle. Injuries are old and healed.
- **One main feature each.** Nobody shares theirs. It must show at 60 pixels.
- **Give each person their own clothes and colours.** Use hats, scarves and earrings sparingly.
- **A captain keeps their clothes, damage, signature things and backdrop at every age.** Only wear, weight, skin, hair and mood change. Paint the captain on a transparent background and lay all five ages over one backdrop.
- **Paint one person per image.** Painting a whole sheet at once is how everyone ended up alike.
- **Cut them out again.** After changing a sheet, run `scripts/cut-portraits/run.sh` so people stand properly on the quay.

## In the game

- Each career deals the captains in a new order and picks officers who contrast with the ones dealt just before them.
- Everybody has three possible pasts. The career’s seed picks one, so a familiar face can have a new story. A past must suit any background.
- A new career tries several seeds and prefers one that repeats few recently met faces. A seed you choose yourself always gives the same cast.

## Captains

Each is painted at 20, 28, 36, 44 and 52.

| Slot | Name | Type | Person | Backdrop |
| --- | --- | --- | --- | --- |
| F01 | The Pocked | Damaged | Irish. Face deeply pitted by smallpox, thin lips, pale lashes, dull brown hair hacked off with a knife. Faded blue sailcloth smock, bone needle on a cord. Listens hard and does not believe you. | brick red plaster, flaking |
| F02 | The Brawler | Tough | Norwegian. Heavy jaw, thick neck, nose flattened twice, front tooth gone, white-blonde hair shaved at the sides. Bare arms, leather bracer. Teeth bared, coming through the frame at you. | smoky orange, scorched and streaked |
| F03 | The Cook’s Boy | Ordinary | English. Passes for a boy: snub nose, big freckled ears, cropped straw hair, a scab on the chin. Too-large red waistcoat. Eyes on you, working out what you noticed. | mustard distemper with greasy thumb marks |
| F04 | The Rope | Damaged | English. Old rope burn like a collar round the whole neck, head held stiffly to one side, close-cropped hair, very still wide-set eyes. White shirt torn open at the throat to show it. | storm grey canvas, coarse weave |
| F05 | The Knife-Eater | Unhinged | Chinese. Round face, both corners of the mouth scarred upward into a second grin. Real mouth is not smiling. Black hair in one tight topknot, short blade held flat between the teeth. | cold sea green, brushed in circles |
| F06 | The Heiress | Charming | Free woman of colour from Martinique. Truly beautiful and entirely merciless. Powdered wig on crooked, a stolen diamond choker, a split and healed eyebrow. Bored stare straight at you, as at a slow servant. | wine purple damask, water stained |
| F07 | The Tar | Tough | Swedish. Broad flat cheekbones, a huge scarred brow, tar up to the jaw like a tide line, hair in thick tarred cords. Marlinspike behind one ear. Stares down at you from above. | near-black pitch, thick ridges |
| F08 | The Twitch | Unhinged | Scottish. Bony, raw-eyed, bitten lips bleeding a little, ginger hair in patches where she pulls it out. One eye wide and one half shut. Clutches her own collar and whispers. | bile green, dripping |
| F09 | The Hook-Nose | Ordinary | Portuguese. Enormous beaked nose broken sideways, one heavy continuous brow, small amused eyes, black hair in a net. Striped blue and white shirt. Weighing you up like fish. | flat harbour blue, salt bloomed |
| F10 | The One-Eye | Damaged | Kalinago. Empty healed socket left bare on purpose, no patch, three raised scars running through it. Straight black fringe, shell plug in one ear. Turns the bad side to you deliberately. | red-brown earth, cracked |
| F11 | The Bull | Tough | German. Massive shoulders, bull neck, tiny hard mouth, cropped mousy hair, a thick raised crescent bite scar across the forehead. Ox-leather harness. Blows air through the nose. | ochre, rough trowelled |
| F12 | The Drowned | Unhinged | Welsh. Skin greyish and waterlogged, hair always wet, pale bulging eyes that never blink, blue lips slightly open. Weed in the hair. Looks straight through you. | deep drowned teal, running wet |
| F13 | The Gambler | Charming | Creole from Saint-Domingue. Sly narrow face, gold front tooth, one ear notched by a pistol ball, wide black felt hat with a card in the band. The rare allowed smirk. | baize green, worn bald in patches |
| F14 | The Smith | Tough | Akan. Forearms and one cheek spattered with old round forge burns, missing eyebrow, shaved head, iron ring through the nose. Leather apron. Arms folded, entirely unimpressed. | furnace orange over soot |
| F15 | The Rat | Ordinary | English. Pinched, chinless, prominent teeth, darting black eyes, lank greasy hair under a filthy knitted cap. Hunched low in the frame, caught in the act of pocketing something. | sooty grey boards |
| F16 | The Widow | Damaged | Spanish. Half the scalp gone bald and shining from an old scalding, the other half long black hair, black lace at the throat. Dry red-rimmed eyes, level, past crying. | bone white, hairline cracks |
| F17 | The Laugher | Unhinged | Cornish. Wide face, several teeth filed to points, a crude inked anchor on the chin, hair cut in a hard square. Caught mid-shriek of laughter at entirely the wrong moment, eyes streaming. | raw red, violent strokes |
| F18 | The Small | Ordinary | Danish, plainly a grown woman but small. Round plain face, colourless lashes, heavy fringe, a neat darned grey collar. Completely calm, with somebody else’s blood-brown old stain on the shoulder. | chalk white, one long scrape |
| F19 | The Vane | Tough | Maroon from Jamaica. Long lean skull, cheek slashed twice and healed in ridges, white paint across the eyes, hair wrapped in a plain indigo cloth. Chin down, ready. | indigo, combed in lines |
| F20 | The Swab | Damaged | Dutch. Harelip roughly healed, one drooping eyelid, thick neck boils, pale hair in two mean little plaits. Orange kerchief knotted at the throat. Daring you to mention any of it. | bruise purple, blotted |
| M01 | The Burn | Damaged | English. Whole left side of face and scalp an old burn, thick ridged scar, no eyebrow, eyelid dragged down, ear a stub, hair gone on that side. Tarred canvas jerkin, bosun’s whistle. Flat patient stare. | cracked ash-grey limewash with soot |
| M02 | The Blank | Unhinged | French. Plain, pale, acne, jug ears, shaved head, spotless white collar on black. Sits bolt upright, head and shoulders filling two thirds of the frame. Looks at you with no interest at all. | off-white, perfectly smooth but for one stain |
| M03 | The Zealot | Unhinged | Spanish. Starved, blistered with sunburn, patchy beard, matted hair with bits of rope in it. Eyes stretched impossibly wide, white all round. Ecstatic grin with five teeth. Much too close. | bleached turquoise, sun-crazed |
| M04 | The Peacock | Charming | Moroccan. Handsome and knows it. Oiled curled moustache, spectacular stolen crimson coat, badly stitched scar through the upper lip that spoils it. The rare allowed smirk. | wine purple, rubbed velvet |
| M05 | The Anvil | Tough | Breton. Vast square head, no visible neck, brow like a shelf, tattooed bands on the throat, a chunk missing from one nostril. Glares up from below his own brow. | dirty ochre, hammered dents |
| M06 | The Corpse | Damaged | Portuguese. Skin yellow with old fever, sunken temples, cracked black lips, gums receding, hair coming out in wisps. Burial shroud worn as a neck cloth. Very alive furious eyes. | sickly yellow-green mildew |
| M07 | The Butcher | Tough | German. Meaty pink face, bristling white-blond brows, one ear sliced clean off, bloodless old cleaver scar in the skull. Leather butcher’s cap. Chewing, unhurried, eyes on you. | meat red, scraped |
| M08 | The Ink | Tough | Javanese. Whole face and shaved scalp covered in crude blue-black sailor’s tattoos, chart lines, stars and knots, leaving only the eyes. Eyes calm, exact, straight at you. | night blue, sanded thin |
| M09 | The Runt | Ordinary | Flemish. Tiny head, huge ears, no chin, sunburnt peeling nose, buck teeth, fierce orange stubble. Enormous captain’s hat resting on the ears. Deadly serious about it. | burnt orange, slapdash |
| M10 | The Preacher | Unhinged | Scottish. Long horse face, sunken cheeks, tiny burning eyes set too close, white scar of a cross cut into the forehead. Black coat to the chin. Mouth open, pointing at you. | lamp black, scoured |
| M11 | The Split | Damaged | Wolof. Skull visibly dented on one side by an old blow, a thick scar from crown to jaw, one eye clouded white, short hair. Coral bead at the throat. Watches you with the good eye. | umber, split like old timber |
| M12 | The Urchin | Charming | London-born Bengali. Skinny, black eye turning yellow, chipped tooth, wild crest of hair, stolen naval epaulette pinned to a bare shoulder. Delighted grin because he has your purse. | warm saffron, scratched with tally marks |
| M13 | The Mute | Damaged | Dutch. Mouth sunken over no tongue, deep vertical scars through both lips, heavy lids, long nose, flat fair hair cut like a bowl. Slate on a string round the neck. Waits for you to finish. | slate grey, chalk smeared |
| M14 | The Reaver | Tough | Danish. Huge, weather-flayed red skin, frost-bitten black nose tip, white eyelashes, ice-pale eyes, beard in two hard plaits. Sealskin over bare chest. Breathing at you. | ice white, gouged |
| M15 | The Clerk | Ordinary | Chinese. Neat, soft, damp face, tiny mouth, ink-stained fingers at the chin, thinning hair already, a pistol hanging where a pen should be. Thoroughly disappointed in you. | ledger green, ruled faintly |
| M16 | The Bear | Tough | Basque. Mountain of a man leaning on the frame, claw scars raking from hairline to chest, thick beard tied with twine, broken knuckles under the jaw. Slow heavy eyes. | bark brown, clawed |
| M17 | The Weasel | Ordinary | French. Long greasy hair, pencil moustache growing on one side only, oily pores, one gold hoop, eyes sliding to your purse. Leaning in to share a secret nobody asked for. | plum, greasy sheen |
| M18 | The Powder | Unhinged | English. Raw pink sunburnt face with one cheek and temple peppered blue-black by burnt-in powder grains, most of his skin bare and clearly visible. No eyebrows or lashes, ginger hair singed to a few smoking tufts, ears plugged with tallow. Fuse cord round his neck, dark blue smock. Eyes far too wide, shouting WHAT? at you because he cannot hear. | blast orange with a black bloom |
| M19 | The Gaoler | Tough | Ottoman. Shaved scalp, monumental drooping moustache, cauliflower ears, throat ringed by a heavy iron key chain, one dead white eye. Head tilted, choosing which cell. | iron black, rust runs |
| M20 | The Stitched | Damaged | Taíno and Spanish. Face reassembled: thick crossed stitch scars across nose, cheek and brow, the halves not quite level. Straight black hair tied back, red cloth knotted round the head. Dry, amused. | washed-out blue, patched canvas |

## Officers

Slots 1 to 25 are on the deck sheets, 26 to 50 on the coast sheets and 51 to 75 on the inn sheets.

| Slot | Age | Type | Person | Backdrop |
| --- | --- | --- | --- | --- |
| F01 | 43 | Tough | Malay. blue-black powder grains burnt into cheek and brow, iron-streaked hair scraped back, bellowing. sleeveless rust-red vest, coil of slow match round the neck. | bottle green |
| F02 | 45 | Damaged | English. bloated, sweating, burst veins, swollen nose, eyes pointing slightly apart, wet hair. a stained salmon-pink gown, one sleeve torn off. Trying to look sober. | mustard |
| F03 | 45 | Charming | Jamaican. white forelock, two teeth missing, bitten ear, cruel belly laugh, one eye open on you. bright green bodice, bare forearms, fistful of coins. | cobalt |
| F04 | 24 | Tough | Scots. Raw-boned, broken cheekbone set flat, red cropped hair, sleeveless green jerkin, knuckles wrapped in rag held under the chin. | rust red, scraped |
| F05 | 31 | Damaged | Tamil. One arm ends at the elbow in an iron hook resting on the shoulder, hollow face, plum sash, steady stare. | dove grey, smudged |
| F06 | 38 | Unhinged | English. Wild grey-streaked hair full of gull feathers, sun-split lips, one eye huge, yellow oilskin cape. Talking to something on her shoulder that is not there. | sea teal, spattered |
| F07 | 29 | Ordinary | Dutch. Moon face, no eyebrows, small mouth, flat brown plait, checked blue apron. Chewing a pipe stem and thinking about lunch. | straw yellow, plain |
| F08 | 48 | Tough | Portuguese. Heavy black brows, iron jaw, grey moustache hairs, oxblood headscarf tight to the skull. Pistol butt across the chest. | soot black, brushed |
| F09 | 22 | Damaged | Irish. Lightning-shaped burn branching over the whole face and neck, singed lashes, black hair with one white streak. Grey wool jersey. | storm orange, streaked |
| F10 | 35 | Charming | Angolan. Superb cheekbones, a scar through one brow, violet silk coat over bare collarbones, big brass earrings. Amused, about to raise the price. | violet, polished |
| F11 | 41 | Damaged | Danish. Nose lost to frostbite, a leather nose tied on with string, white-blonde plait round the head, blue felt jacket. | ice white, cracked |
| F12 | 27 | Unhinged | French. Shaved head with razor nicks, eyebrows drawn on in soot, one higher than the other, blood-red kerchief, delighted unblinking eyes. | blood red, smeared |
| F13 | 50 | Tough | Welsh. Face like a dropped saddle, deep creases, flattened ear, thick white crop, navy-blue knitted jersey. Arms crossed, seen it all. | slate blue, washed |
| F14 | 33 | Ordinary | Chinese. Square weathered face, sunburnt nose, wispy chin hairs, wide flat straw hat, brown tunic. Squinting hard at bad arithmetic. | moss green, flecked |
| F15 | 19 | Tough | Norwegian. Snub, wind-burnt, split lip, cropped tow hair, a boar tooth on a cord over a red vest. Fists up in frame. | dull gold, scuffed |
| F16 | 44 | Damaged | English. Huge port-wine birthmark over half the face, drooping lid, lank grey hair, mustard shawl. Stares until you look away. | dusty purple, rubbed |
| F17 | 30 | Unhinged | Spanish. Gaunt, plague-pitted temples, lips sewn once and since cut free, thread scars, tangled brown hair, sack-cloth shirt painted with eyes. | poison green, dripping |
| F18 | 37 | Tough | Akan. Broad nose, ritual cheek scars in neat rows, short greying hair, indigo wrapped cloth, leather cartridge belt. Level, waiting for the excuse. | fired clay orange |
| F19 | 26 | Ordinary | English. Long sheep-like face, chapped nose, heavy lids, wet brown hair, patched pink coat far too fine for her. Sneezing or about to. | fog grey, damp |
| F20 | 40 | Damaged | Haitian maroon. Collar bone and jaw badly set, face pulled to the left, one gold tooth, green headcloth, white shirt. Grim good humour. | tobacco brown, stained |
| F21 | 34 | Tough | Basque. Whaler’s shoulders, flensing scars up both forearms, wind-cracked face, black hair hacked at the jaw, striped red shirt. | whale-blue green, oily |
| F22 | 47 | Unhinged | Venetian. Rotten carnival mask pushed up on the forehead, white lead paint cracking over sores, black teeth, tattered gold ruff. Simpering horribly. | dirty gilt, flaking |
| F23 | 21 | Ordinary | Malay. Round acne-scarred face, crooked teeth, stubby plait, oversized orange oilskin. Trying to look hard and not managing it. | pale blue, scratched |
| F24 | 36 | Damaged | German. Sabre cuts laid across both cheeks and mouth, one lid slit, iron-blonde crop, black breastplate worn at the edges. | dried-blood red |
| F25 | 42 | Tough | Mi’kmaq. Strong long face, deep weather lines, two grey-black plaits, bone toggle, sea-green blanket coat. Unhurried and unconvinced. | birch white, peeling |
| F26 | 28 | Charming | Andalusian. Broken nose that suits her, black curls under a battered tricorn, chewing an orange, juice on the chin. Wicked and pleased. | orange peel, pitted |
| F27 | 49 | Damaged | Scots. Bald from fever, no teeth, cheeks fallen in, cataract in both eyes, a tarred rope for a scarf, purple shawl. Turned toward your voice. | black, thumbed |
| F28 | 32 | Unhinged | Brazilian. Head thrown sideways, tongue tattooed black and stuck out at you, pupils tiny, shaved lines in cropped hair, lime-green vest. | hot purple, slashed |
| F29 | 39 | Ordinary | English. Jowly, warty, sensible, brown felt hat with a pipe through the brim, faded yellow coat. Has priced everything you are wearing. | plain walnut |
| F30 | 25 | Tough | Kongo. Close-cropped hair, a deep vertical scar dividing the chin, one torn earlobe, dark red naval coat with the badges cut off. | gunmetal grey, filed |
| F31 | 46 | Damaged | Dutch. Goitre like a second chin, bulging eyes, patchy ginger-grey hair, brass ear trumpet, blue checked shirt. Shouting because she cannot hear. | verdigris green |
| F32 | 23 | Unhinged | Polish. Bone-thin, ghost-pale, red-rimmed eyes squinting in the light, cobweb hair, coarse black hood pushed back. Smells you, visibly. | bleached white, glaring |
| F33 | 35 | Tough | Turkish. Heavy hooked face, single thick brow, dagger scar by the mouth, ochre turban, blue quilted coat. Sharpening something out of frame. | ember orange, sooted |
| F34 | 44 | Ordinary | French. Double chin, mole with three hairs, flour on a red nose, white cook’s cap gone grey, ladle over the shoulder like a musket. | pea green, splashed |
| F35 | 29 | Damaged | Filipina. Fishhook scars dragging one cheek up, missing eye covered by a sewn-on coin, wet black hair, rust-coloured shirt. | ink blue, rippled |
| F36 | 20 | Tough | Bajan. Shaved temples, tight short plaits, chipped front teeth, powder-burned knuckles at the mouth, patched turquoise waistcoat. | cane yellow, dry |
| F37 | 50 | Unhinged | English. Toothless, face folded in like a walnut, white hair standing on end, one eye squeezed shut, soldier’s red coat inside out. Cackling at your expense. | poppy red, blistered |
| F38 | 33 | Damaged | Japanese. Long face, nose slit and healed flat, top of one ear gone, hair in a severe short tail, faded green jacket. Perfect posture. | ash grey, ink washed |
| F39 | 41 | Charming | Irish. Big freckled face, gap teeth, one black eye, copper hair, fiddle scroll at the shoulder, bottle-green coat. Has already started the story. | peat brown, warm |
| F40 | 27 | Ordinary | Greek. Heavy nose, sleepy eyes, thick neck, sponge-diver’s sun stripes round the eyes, cropped black hair, bare shoulder, net strap. | clear shallow green |
| F41 | 38 | Tough | Russian. Potato face, pale tiny eyes, huge fur hat, frost scars on the cheeks, iron ladle-sized fists, mauve army coat. | cold violet, frosted |
| F42 | 24 | Unhinged | Breton. Face painted as a skull in cracking white clay, teeth stained red with betel, hair in tight knots. Very gentle expression. | midnight black, chalked |
| F43 | 45 | Damaged | English. Jaw wired with silver, cheeks sunk, brown spots, thin hair under a lace cap, black mourning coat. Drinks through a reed. | old parchment yellow |
| F44 | 31 | Tough | Kalinago. Broad face, red roucou paint in a mask over the eyes, straight cropped fringe, bow string across a bare shoulder. | leaf green, layered |
| F45 | 36 | Ordinary | Swedish. Rectangular face, thin mouth, fish-pale eyes, sunburnt parting, tight buns over the ears, grey bodice. Counting under her breath. | brick red, scrubbed |
| F46 | 48 | Damaged | Spanish. Scalped once, a puckered crown under a slipping yellow kerchief, face deep brown and cross-hatched, two fingers left on the hand at her chin. | terracotta, broken |
| F47 | 22 | Charming | English. Pretty as a plate, thick black lashes, and a mouth full of brown broken teeth in a huge open grin. Pink ribbon, powder horn. | cream white, chipped |
| F48 | 34 | Tough | Ethiopian. Long stern oval face, high forehead, a blade scar down the bridge of the nose, white cotton wrap, brass spear-butt. | deep ultramarine, plain |
| F49 | 43 | Unhinged | Scots. Seaweed-coloured teeth, barnacle-like warts along the jaw, one hand cupping a live crab to her cheek, hair matted into one slab, tan smock. | wet grey, dribbled |
| F50 | 28 | Damaged | Chinese. Half the face stained dark with burned oil scar, hair grown long over it and pushed aside to let you see. Crimson jacket. | mulberry, singed |
| F51 | 40 | Ordinary | Portuguese. Leather-brown, squashed features, great hairy upper lip, black headscarf, gold cross, armful of onions. Has no time for this. | onion-skin orange |
| F52 | 19 | Tough | Carib and Scots. Freckled brown skin, hard green eyes, shaved eyebrow, wild rust-brown hair tied with fishing line, sleeveless black vest. | bright sea green, thrashed |
| F53 | 47 | Damaged | Irish. Leprous-looking old frost scars, no lashes, ears nibbled away, blue lips, thick white wool hood, coal-black eyes. | salt white, encrusted |
| F54 | 30 | Unhinged | Italian. Eyes crossed inward, fever flush, ink on the lips, a paper crown of old charts on tangled black curls, blue robe. | fever yellow, scribbled |
| F55 | 37 | Tough | English. Boxer’s face, both ears cauliflowered, nose spread flat, cropped brown hair, ship’s rope as a belt over one shoulder, white vest. | saddle brown, worn |
| F56 | 26 | Ordinary | Bengali. Oval face, heavy tired eyelids, burnt-cork smudges, big ears, mustard shawl over the hair, candle grease on the fingers. | dim black-brown |
| F57 | 42 | Charming | Jamaican. Magnificent double chin, eyepatch embroidered with an eye that winks, coral-pink coat, tiny pipe. Has heard about you. | jade, polished |
| F58 | 21 | Damaged | French. Whip scar across the face from brow to chin, swollen lid, chopped black hair, stolen white cavalry jacket. Tears of rage, no sound. | carmine, lashed |
| F59 | 33 | Tough | Estonian. Slab cheeks, broken front teeth, ash hair under a dented iron pot helmet, mouldy green coat. Drooling slightly, does not care. | pewter, dented |
| F60 | 49 | Unhinged | Portuguese. Nun’s black veil in rags, gold teeth, eyes rolled half up, rosary of musket balls wrapped on a scarred fist. | midnight blue, starred |
| F61 | 25 | Ordinary | English. Beaky, sunburnt, scabby lips, spectacles tied on with twine, brown hair in a bird’s nest, waxed yellow hat. | weed green, sketched |
| F62 | 44 | Damaged | Kongo. One side of the jaw gone, face caved and healed smooth, proud eyes, tall orange headwrap, blue beads. Chin up despite it. | sunset orange, ragged |
| F63 | 32 | Tough | Mexican. Obsidian-black hair in a hard bun, smallpox scars, thick lips cut by a scar, bandolier over a cream wool poncho. | aubergine, bruised |
| F64 | 39 | Unhinged | Dutch. Eats a candle, wax on the chin, mole-dark eyes set far apart, thin yellow hair, rat peeping from the grey collar. | rat brown, gnawed |
| F65 | 23 | Charming | Taíno. Strong jaw, gap teeth, shell necklace, shaved side, orange flower behind a torn ear, cutlass on the shoulder. Laughing at your boots. | sun yellow, warm |
| F66 | 46 | Damaged | Flemish. Skin silver-grey from quack medicine, blue gums, bald brows, tight white coif, rust gown. Perfectly ordinary expression. | pond green, mottled |
| F67 | 29 | Tough | Algerian. Lean hawk face, kohl-dark deep eyes, forehead tattoo of three dots, iron-grey cloth over mouth pulled down, white scar on the lips. | pitch black, clean |
| F68 | 35 | Ordinary | Icelandic. Wide flat pink face, white brows, chapped cheeks, thick fisherman’s jersey in red and white, frozen fringe. Patient as furniture. | snow white, soft |
| F69 | 41 | Unhinged | Finnish. Soot-black handprint across the face, one eye bloodshot red, hair in a tower of cord and keys, black coat. Holds a finger up: listen. | coal and orange embers |
| F70 | 27 | Damaged | English. Tooth-marks of a shark across cheek and shoulder in a neat arc, one ear missing, sun-white hair in a plait, teal shirt. | deep blue, swirled |
| F71 | 50 | Tough | Corsican. Black shawl, moustache, brows like caterpillars, face carved from old wood, shotgun-wide stare, stiletto pinning her hair. | dark vermilion |
| F72 | 20 | Ordinary | Danish. Buck teeth, crossed arms, sunburned ears, brown plaits like rope ends, patched purple jersey. Bored of you already. | flat teal |
| F73 | 36 | Damaged | Sinhalese. Snakebite-withered cheek, one side paralysed and slack, other side sharp and laughing, green shawl, silver nose stud. | smoke grey |
| F74 | 45 | Tough | American colonist. Lantern jaw, brown leather skin, corncob pipe, moth-eaten raccoon hat, buckskin fringe. Does not believe a word. | dry-grass yellow |
| F75 | 30 | Unhinged | Welsh. Face smeared with blackberry-dark wine, laughing and weeping at once, wedding veil in rags, brown hair, brass spyglass held the wrong way. | wine-stain violet |
| M01 | 38 | Tough | Dutch. vast, bald, neck wider than his head, nose broken three ways, cauliflower ears, glaring down at you, overfilling the frame. tight blue and white striped shirt with the sleeves ripped off. | ochre |
| M02 | 42 | Tough | Akan. lean, close-cropped, old blade scar from temple to jaw, half his face dark. Head lowered, listening. dark red shirt, bone whistle on a cord. | night blue |
| M03 | 45 | Ordinary | Bengali. Receding hair, sunken cheeks, furious eyes behind thick round spectacles, chin sunk in a high maroon collar, quill behind the ear. Realistic, not a cartoon. You have the division wrong. | sickly green ledger paper |
| M04 | 29 | Tough | Irish. Flat boxer’s nose, orange stubble, knuckle dents in the forehead, sleeveless sky-blue shirt, rope burns round both wrists. | brick red, pounded |
| M05 | 36 | Damaged | Portuguese. Both ears cut off, scarred holes, thick black curls shaved round them, tarnished silver breastplate, resigned heavy eyes. | burnt sienna, rubbed |
| M06 | 47 | Unhinged | English. Beard full of small shells he has threaded in, sun-bleached eyes, missing teeth, naval coat worn on bare skin, polishing a stone. | lagoon teal, swirling |
| M07 | 33 | Ordinary | Dutch. Pale pudding face, watery eyes, permanent dewdrop on the nose, thin sandy hair, thick green knitted scarf. Would rather not. | dishwater grey |
| M08 | 50 | Tough | Welsh. Coal-tattooed miner’s skin, blue scars, one shoulder higher, iron-grey crop, red neckerchief, jaw like a shovel. | coal black, glinting |
| M09 | 24 | Charming | Cuban. Lovely long-lashed eyes, broken front teeth, straw hat with a bullet hole, sugar-pink shirt. Grins at the person behind you. | cane-field gold |
| M10 | 41 | Damaged | Icelandic. Fingers and nose tip black and gone from frost, ragged white beard, one white eye, red-and-black striped jersey. | frost white, feathered |
| M11 | 27 | Unhinged | French. Rouged cheeks over stubble, beauty spots hiding sores, wig full of holes and one moth, violet silk rags. Regal contempt. | faded violet, moth-eaten |
| M12 | 44 | Tough | Mohawk. Shaved sides, single grey-streaked strip of hair, torn eyebrow, silver armband, deep blue trade shirt, tomahawk scar on the collarbone. Dry, unblinking. | bark brown |
| M13 | 19 | Ordinary | English. All neck and Adam’s apple, erupting acne, first moustache of nine hairs, knitted red cap, borrowed pistol far too big. | orange, blotchy |
| M14 | 39 | Damaged | Danish. Tree-bark skin disease crusting neck and jaw, sad dark eyes, bald, sea-blue jacket buttoned to the ears. | lichen green |
| M15 | 31 | Tough | Akan. Broad scarred chest, broken-and-set collarbone, short beard, gold ring in one ear, seaman’s yellow vest, a cutlass flat on his shoulder. | surf teal, thrown |
| M16 | 48 | Unhinged | Spanish. Whip-thin penitent, crown of rope thorns, tonsured scalp bleeding old scabs, burning sunken eyes, black robe cut to the chest. | martyr red, dragged |
| M17 | 35 | Ordinary | Norwegian. Long horse jaw, big square teeth, cheerful emptiness, cowlick, brown leather cap, fish scales on the cheek. | herring blue, scaled |
| M18 | 42 | Damaged | Scots. Musket ball still lodged under the skin of the forehead, squint, grizzled red beard, moss-green bonnet, plaid scrap. | granite grey |
| M19 | 26 | Tough | Marathi. Curled black moustache, sword nick through the chin, crimson turban, brass-studded leather. Sizing up your reach. | deep aubergine |
| M20 | 50 | Charming | English. Rum-red face, enormous white side-whiskers, wooden teeth in his hand not his mouth, blue-striped apron. Gums out, delighted. | cask brown, rings |
| M21 | 37 | Unhinged | German. Alchemist’s stained yellow teeth and fingers, singed fringe, one lens of smoked glass, mercury tremor, acid-eaten leather coat. | sulphur yellow, crusted |
| M22 | 22 | Damaged | Kongo. Cheek and lips scarred in a perfect grid by a hot grate, short hair, white sleeveless shirt, coral necklace, quiet direct look. | ember orange, barred |
| M23 | 40 | Tough | Russian. Broken-toothed giant, shaved head with a topknot, drooping blond moustache, sheepskin inside out, purple nose. | flour white, thumped |
| M24 | 32 | Ordinary | Chinese. Pitted moon face, faint permanent frown, neat queue, slate-blue jacket, abacus against the chest. Has found the error; it is you. | celadon, crackled |
| M25 | 45 | Damaged | French. Guillotine-straight scar round half the neck from a bungled axe, head tilted to rest on one shoulder, white shirt, black velvet band. | velvet black |
| M26 | 28 | Tough | Bajan. Sugar-boiler’s splash burns down the neck, high cheekbones, cropped hair, open indigo coat, cane knife by the ear. | molasses red-brown |
| M27 | 49 | Unhinged | Portuguese. Whale-oil hair, huge pores, barnacled hat grown to his head, whispering behind his hand, one pupil blown wide. | abyss blue |
| M28 | 34 | Ordinary | Flemish. Bulbous nose, double chin, tiny spectacles, lace cuff stained with gravy, rose-coloured coat splitting at the shoulder. Interrupted at lunch. | dusky plum |
| M29 | 21 | Damaged | Malay. One eye sewn shut with sailmaker’s thread, split nose, tattooed chin, wiry, orange headcloth, black shirt with one sleeve. | wet teal, scored |
| M30 | 43 | Tough | Ottoman. Janissary’s huge moustache waxed into hooks, broken cheekbones, shaved head with one long lock, blue sash, cannon scars. | brass yellow |
| M31 | 30 | Charming | Creole. Smooth clever face with a duelling scar through one dimple, silver hair already, white coat with someone else’s initials. Raises one eyebrow. | pearl white |
| M32 | 46 | Damaged | English. Leather harness holding the neck up, bent spine, nose pushed to one side, gravel in the skin, mustard shirt. Looks up at you sideways. | mud brown, gritty |
| M33 | 25 | Unhinged | Lithuanian. Wolfish long teeth, eyebrows meeting, yellow eyes, matted grey pelt over the head, blood-dark gums. Sniffing. | wolf grey |
| M34 | 38 | Tough | Basque. Harpooner’s bull shoulders, rope-scarred neck, blunt grey stubble, blood-red beret, one tooth on a cord. Bored by danger. | rust orange, salted |
| M35 | 50 | Ordinary | English. Turtle neck, no upper lip, moist blinking eyes, old lace nightcap, faded navy coat done up wrong. Has forgotten why he came in. | washed blue |
| M36 | 27 | Tough | Maroon. Bush-hat of woven leaves, cheek-guard scar, short locks, gun oil on the jaw, faded red shirt with no collar. Utterly still. | deep fern green |
| M37 | 41 | Damaged | Dutch. Bright yellow jaundice, swollen spider-veined nose, belly voice, patchy beard, red bandana, green coat, wheezing grin of three teeth. | jaundice yellow |
| M38 | 33 | Unhinged | Venetian. Plague doctor’s beak hanging broken round the neck, face scrubbed raw pink, eyebrows gone, black gloves at the mouth. | tar black, greasy |
| M39 | 29 | Ordinary | Tamil. Handsome nose, terrible squint, ears full of cotton, shaving cut, mango-coloured vest, bosun’s rope on the shoulder. Mishearing you. | laterite red |
| M40 | 44 | Damaged | English. Syphilitic collapsed nose, silver plate across the gap, painted brows, purple-black lips, mouldering lace. Horribly courteous. | bruised purple |
| M41 | 36 | Tough | Finnish. Granite slab of a face, white scar splitting the mouth, one ear frozen off, pale hair to the shoulders, dark green cape. | iron grey |
| M42 | 23 | Charming | Irish. Enormous gap in the teeth, broken wrist in a dirty sling, black curls, split lip, stolen green livery coat. Grinning through a beating. | sea-glass green |
| M43 | 47 | Unhinged | Moroccan. Sunstruck prophet, cracked lips, white beard to the chest, eyes rolled to the sun, patched robe of flags. | desert orange, blown |
| M44 | 31 | Damaged | Polish. Cavalry sabre took the top of the skull; dented silver plate riveted over it, blond whiskers, burgundy frogged coat. | verdigris, etched |
| M45 | 39 | Tough | Mexican. Sun-black mule driver, crushed cheek, thick brush moustache, wide low hat pulled to the brows, blue blanket over one shoulder. | adobe brown |
| M46 | 20 | Ordinary | English. Fat baby face, white eyelashes, cold sores, bowl-cut ginger hair, choirboy ruff gone grey, dead rat held up by the tail, proud. | candle white, dripped |
| M47 | 48 | Damaged | Akan. White hair, both cheeks pierced through by an old spear, deep dimpled scars, one shoulder sunk, elegant striped cloth. | kola-nut red |
| M48 | 34 | Unhinged | Dutch. Sleepwalker: eyes open and rolled white, drool, nightshirt, wet brown hair stuck flat, a cutlass held perfectly correctly. | moonlit blue |
| M49 | 42 | Tough | Corsican. Stiletto scar through the eyebrow and eyelid, blue jaw, crushed knuckles, black hair greased flat, oyster-white waistcoat. | grape purple |
| M50 | 26 | Damaged | English. Tar-and-feathering scars, skin peeled in patches, tufts of hair, goose feather still stuck above one ear, brown sacking shirt. | tarry orange |
| M51 | 37 | Ordinary | Greek. One long eyebrow, blue chin, olive-oil shine, belly in a red waistcoat, two cats’ scratches on the nose, garlic round the neck. | oil yellow |
| M52 | 50 | Tough | Norwegian. Skipper’s face split by wind cracks, chin beard with no moustache, clay pipe through a missing tooth, orange oilskin. | north sea green |
| M53 | 24 | Unhinged | Scots. Woad-blue half of the face, shaved half of the head, teeth bared round a bone, ginger lashes, bare shoulders, wolf brooch. | heather red |
| M54 | 40 | Charming | Barbary corsair, Dutch-born. Weathered good looks, one brown and one blue eye, white turban, big hoop earring, burnt cheek. Pours the drink first. | palm green |
| M55 | 32 | Damaged | Welsh. Mauled by dogs: half an upper lip, torn cheek, ear in ribbons, close dark hair, yellow scarf, very gentle eyes. | kennel grey |
| M56 | 46 | Tough | Wolof. Very dark, very lean, grey temples, long broken nose, a coil of chain worn as a necklace, white tunic. Judges in silence. | blue-black, smooth |
| M57 | 28 | Ordinary | German. Face like dough, piggy blue eyes, straw hair, scar from a goose bite, lederhosen brace, enormous sausage in the fist. | bread brown |
| M58 | 35 | Unhinged | English. Hair chalk-white from fright, face young, mouth stuck open, fingernails chewed bloody, black mourning band, brown jersey. | shock white, clawed |
| M59 | 49 | Damaged | Filipino. One-armed old spearman, deep-carved cheeks, milky eye, missing teeth, straw rain-hood, faded magenta sash. | rain blue |
| M60 | 22 | Tough | English, from Carolina. Alligator tooth in the hat band, mosquito-bitten face, chewed cigar, scar like a zip under the jaw, green shirt. | swamp yellow |
| M61 | 43 | Ordinary | Scots. Tight purse of a mouth, veined cheeks, ginger side-whiskers, threadbare black hat, seven waistcoats at once, all different. | marmalade orange |
| M62 | 38 | Unhinged | Greek. Sponge diver bent by the deep, bloodshot whole eyes, blue veins at the temple, laughing without sound, sea-urchin spines in one cheek. | drowned teal |
| M63 | 30 | Tough | Chickasaw. Broad cheekbones, slit earlobes hung with lead shot, shaved head with a crest, black war paint across the mouth, buff coat. | clay red |
| M64 | 45 | Charming | Italian opera singer gone to seed. Huge chest, dyed black curls, melting face powder, a missing ear, emperor’s costume cloak. Mid-note. | theatre purple |
| M65 | 27 | Damaged | English. Mantrap teeth scars across the face like a hinge, crooked jaw, poacher’s cap, rabbit skin at the collar, orange waistcoat. | hedge green |
| M66 | 41 | Tough | Swedish. Drill-sergeant’s jaw, powder-burnt eye socket, clipped yellow moustache, faded blue-and-yellow coat, gorget dented by a ball. | parade white |
| M67 | 34 | Ordinary | Portuguese. Enormous sad eyes, unibrow, blue shadow to the cheekbones, black cap, black shirt, fresh-caught octopus on the shoulder. | ink black, blotted |
| M68 | 50 | Unhinged | French. Old gunner, ears stuffed with tallow, face peppered blue, both eyebrows gone, kissing a cannonball, blue and white rags, red cap. | flash yellow |
| M69 | 21 | Charming | Akan and Danish. Freckled light-brown face, wide broken-toothed grin, singed curls, blue kerchief at the neck, mischief and a lit match. | sky blue, dabbed |
| M70 | 39 | Damaged | Spanish. Garrotte bruise turned to scar, bulging eye, voice-box caved in, thin beard, cinnamon velvet, small crucifix. Rasping politely. | cinnamon brown |
| M71 | 36 | Tough | Turkish. Oil-wrestler’s neck, cauliflower ears, one brow gone, enormous black beard, leopard-spotted cloth over one shoulder. | hot copper |
| M72 | 25 | Unhinged | English. Mossy teeth, frog-wide mouth, green-stained fingers in it, one lazy eye, river-weed hat, soaked grey smock. | pond green, slimed |
| M73 | 44 | Ordinary | Chinese. Long solemn face, wisps of beard, burn-scarred fingers, patched saffron robe, tiny teacup. Wishes you would sit down. | mist grey |
| M74 | 33 | Damaged | Jamaican. Ankle-iron scars echoed on wrists and neck, burnt-off brow, cloudy lens in a wire frame, tall grey hat, wine shirt. Wry. | dark mulberry |
| M75 | 48 | Tough | Portuguese. Fisherman grey as his nets, crushed hand, seven-times-broken nose, one gold canine, chequered red shirt. | harbour teal |

## Customs collectors

One for each flag, in this order on `customs.jpg`. They work at their nation’s customs house and catch you smuggling. Pirate ports have no customs, so Crispin Gull comes aboard when a Pirate patrol catches you. Every one is pompous: chin up, looking down their nose at you, and serious about it.

| Flag | Name | Person | Backdrop |
| --- | --- | --- | --- |
| Pirate | Crispin Gull | Harbour master by his own appointment. Moulting magistrate’s wig, stolen judge’s robe over a bare chest, medals cut from tin plates, gold tooth. | dirty sea green |
| French | Anatole de Brissac | Long neck, cracking white powder, rouge, heart-shaped patch, pinch of snuff. Silver-grey silk. | dusty rose |
| English | Sir Horatio Pym | Enormous slipping wig, triple chin, broken veins, lace handkerchief against the smell of you. Scarlet with too much braid. | pale lemon |
| Dutch | Cornelis van Dolder | Huge and square, purple cheeks, white pointed beard, plate of a ruff, brass coin scale. Black velvet. | delft blue |
| Spanish | Doña Inés de Villalobos | Gaunt, iron-grey hair under a tall comb and black lace, gold chain of office, quill held like a dagger. | deep ochre orange |

## Navy captains

One for each nation, on `navy.jpg` in the order of the flags. The first cell is unused. They come aboard when a patrol catches you. Every one is dangerous and quiet about it, so they don’t look like the collectors.

| Flag | Name | Person | Backdrop |
| --- | --- | --- | --- |
| French | Hélène Marchais | 45. White streak in dark hair, powder burn along the jaw, steel gorget over a dark blue coat. | steel grey |
| English | Josiah Thorne | 50. Weathered, grey stubble, sabre scar through one clouded eye. Dark red coat. | oak brown |
| Dutch | Elias Vreede | 38. Of Surinamese descent. Shaved head, rope scar across the cheek, black coat, orange sash. | storm green |
| Spanish | Rodrigo de Ayala | 60. White beard, half an ear gone, black breastplate, small crucifix. | dull crimson |
