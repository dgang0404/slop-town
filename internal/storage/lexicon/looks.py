# SPDX-License-Identifier: GPL-3.0-or-later
# Writes the look lines in closer.sql and their flips in look_flips.sql from
# one table, so a line and its slotted words never drift apart. Run it here,
# as python3 looks.py closer.sql look_flips.sql, then python3 rebuild.py.
# Generates closer.sql's look section and look_flips.sql from one table.
import re, sys
L = {}   # list name -> words
def li(name, words): L[name] = words
P = {}   # part -> [(template)]
def part(name, *templates): P[name] = list(templates)
# What each line of a part that can take several lines is about, in order
# (owner, 20 December 2026: "it will not work to be described as tall and
# short at the same time but it would work to describe your face"). Two lines
# about the same thing never stand together, and how someone walks is one
# thing across arms and legs and how they carry themselves.
F = {}
def features(name, *tags): F[name] = list(tags)

li('tall','Tall|Very tall|Lanky|Long-legged'); li('little','a little|a lot|out of habit')
li('middling','middling|ordinary|average|no particular')
li('short','Short|Quite short|Not tall'); li('solidly','very solidly|very straight|squarely|with feet apart')
li('head_measure','head|hand|little'); li('bit','A little|A good deal|A head')
li('over','a crowd|most hedges|the shop counters'); li('small','Small|Short|Not tall'); li('slip','slip|squeeze|duck')
li('about','About|Nearly|Just under')
part('height',
 '{~look_tall}, and stoops {~look_little} in doorways.', 'Of {~look_middling} height.', '{~look_short}, and stands {~look_solidly}.',
 'A {~look_head_measure} taller than most.', '{~look_bit} shorter than most.', 'Tall enough to see over {~look_over}.',
 '{~look_small}, and quick to {~look_slip} past people.', '{~look_about} the height of a doorway, and no more.')

li('broad_word','Broad|Wide|Square'); li('broad','shoulders|chest|back')
li('slight','Slight|Thin|Narrow|Wiry'); li('room','very little|hardly any|little')
li('round','Round|Plump|Soft|Solid'); li('comfortable','comfortable|cheerful-looking|easy')
li('lean','Lean|Bony|Rangy'); li('spare','spare|hard|wiry|tough')
li('heavy','Heavy-set|Big|Barrel-chested|Thickset'); li('hurry','without hurry|slowly and surely|with care')
li('quick','quick|nimble|neat|light')
li('square','Stocky|Sturdy|Square|Compact'); li('planted','planted|rooted|nailed down')
li('strong','Strong-looking|Solid|Hard-muscled'); li('for_living','carries things|digs|lifts things|works outdoors')
li('soft','Soft|Round'); li('gentle','gentle|kind|sleepy')
li('straight','Straight|Stiff'); li('neat','neat|tidy|trim')
part('build',
 '{~look_broad_word} across the {~look_broad}.', '{~look_slight}, and takes up {~look_room} room.',
 '{~look_round} and {~look_comfortable}, and light on both feet.', '{~look_lean} and {~look_spare}.',
 '{~look_heavy}, and moves {~look_hurry}.', 'Small-boned and {~look_quick}.', '{~look_square}, and stands as if {~look_planted}.',
 '{~look_strong}, like someone who {~look_for_living} for a living.', '{~look_soft}-edged and {~look_gentle}-looking.',
 '{~look_straight}-backed and {~look_neat}.')

li('hair_colour','dark|brown|fair|red|black|sandy|chestnut|auburn|mousy|grey|white|blond|copper')
li('cut','short|very short|close|in a straight line')
li('hair_long','long|shoulder-length|long and dark|long and fair|long and red|long and grey'); li('tied','tied back|pinned up|in a tail|loose')
li('curls','curly|wavy|wiry|frizzy|springy'); li('does','does as it likes|won’t lie flat|stands up in the wind')
li('going','grey|white|thin'); li('grey_at','sides|temples|front|crown')
li('bright_hair','red|copper|golden|silver|glossy black'); li('catches','catches the light|shines in the sun|is the first thing you notice')
li('straight_hair','very straight|poker-straight|fine')
li('thick','thick|heavy|thin')
li('braids','small neat braids|long braids|a single plait|twists|a knot on top')
li('close','close|very close|right down')
li('smooth','smooth|close|clean')
li('pale_hair','white|silver|pale fair|ash-blond'); li('fine_as','thread|silk|cobweb')
li('needs','a comb|a cut|a brush')
part('hair',
 'The hair is {~look_hair_colour}, and cut {~look_cut}.', 'The hair is {~look_hair_long}, and {~look_tied}.',
 'The hair is {~look_curls}, and {~look_does}.', 'The hair is going {~look_going} at the {~look_grey_at}.',
 'The hair is {~look_bright_hair}, and {~look_catches}.', 'The hair is {~look_hair_colour} and {~look_straight_hair}.',
 'The hair is {~look_thick} and {~look_hair_colour}.', 'The hair is in {~look_braids}.', 'The hair is cropped {~look_close} to the head.',
 'The head is shaved {~look_smooth}.', 'The hair is {~look_pale_hair} and fine as {~look_fine_as}.', 'The hair is {~look_hair_colour}, and needs {~look_needs}.')

li('brows','thick|dark|heavy|bushy|fair'); li('meet','nearly meet|arch high|frown easily')
li('broken','at some time|more than once|and set a little crooked'); li('ears','a little|a lot|at the top')
li('face_long','long and narrow|long and thin|narrow|heart-shaped|oval')
li('cheeks','round|full|rosy|freckled'); li('dimple','one|each')
li('chin','square|pointed|small|strong|dimpled'); li('cheekbones','high and sharp|high|wide|broad')
li('nose','long|short|snub|hooked|wide|small'); li('nose_tip','a little red|freckled|a little pink')
li('face_open','broad and open|wide and friendly|round and open|square and frank')
li('up_down','up|down'); li('corner','one corner|both corners')
part('face',
 'The eyebrows are {~look_brows} and {~look_meet}.', 'The nose has been broken {~look_broken}.', 'The ears stick out {~look_ears}.',
 'The face is {~look_face_long}.', 'The cheeks are {~look_cheeks}, with a dimple in {~look_dimple}.', 'The chin is {~look_chin}.',
 'The cheekbones are {~look_cheekbones}.', 'The nose is {~look_nose}, and {~look_nose_tip} at the tip.', 'The face is {~look_face_open}.',
 'The mouth turns {~look_up_down} at {~look_corner}.')

li('eye_colour','dark|brown|green|grey|blue|hazel|black|pale|amber|pale blue|grey-green')
li('lower','a little lower|a little higher|lower'); li('weather_eyes','grey|grey-blue|slate-grey'); li('lines_at','corners|edges')
part('eyes',
 'The eyes are {~look_eye_colour} and deep-set.', 'The eyes are {~look_eye_colour}, with lines at the {~look_lines_at}.',
 'One eyelid sits {~look_lower} than the other.', 'The eyes are {~look_eye_colour}.', 'The eyes are {~look_eye_colour} and steady.',
 'The eyes are {~look_weather_eyes}, like weather.', 'The eyes are {~look_eye_colour}, and quick to move.', 'The eyes are {~look_eye_colour}, and wide apart.',
 'The eyes are {~look_eye_colour} and bright.', 'The eyes are {~look_eye_colour}, with one a shade lighter.')

li('weathered','weathered|lined|roughened|wind-burnt'); li('outdoors','being outdoors|years of wind|the sun|work outside')
li('sun_does','freckles|burns quickly|peels'); li('smooth_skin','smooth|soft|fine'); li('clear','clear|even|unmarked')
li('lines','laughter lines|fine lines|deep creases'); li('lines_round','eyes|mouth')
li('flush','flush|go pink|redden'); li('rough','rough|dry|chapped'); li('rough_on','hands and face|knuckles|elbows')
li('pocks','pockmarks|marks|scars'); li('pocks_on','cheeks|forehead|chin'); li('glow','healthy|warm|ruddy|rosy')
part('skin',
 'The skin is {~look_weathered} from {~look_outdoors}.', 'The skin {~look_sun_does} in the sun.', 'The skin is {~look_smooth_skin} and {~look_clear}.',
 'There are {~look_lines} round the {~look_lines_round}.', 'The cheeks {~look_flush} easily.', 'The skin is {~look_rough} on the {~look_rough_on}.',
 'There are a few old {~look_pocks} on the {~look_pocks_on}.', 'The skin has a {~look_glow} glow.')

li('hand_size','large|small|long|broad|square'); li('hand_kind','knotted|neat|careful|rough|soft')
li('fingers','long|short|thick|thin'); li('still','never still|always busy|stained from work')
li('nails','bitten short|kept very neat|broken from work|long and clean')
li('ring','ring|plain band|thin silver ring'); li('ring_on','finger|thumb')
li('knuckles','big|bony|red'); li('knuckles2','scarred|cracked|knobbly')
li('palms','hard|calloused|rough'); li('from_work','work|rope|tools|the garden')
li('shakes','shakes|trembles|twitches'); li('temp','warm|cold|cool|dry')
part('hands',
 'The hands are {~look_hand_size} and {~look_hand_kind}.', 'The fingers are {~look_fingers} and {~look_still}.', 'The nails are {~look_nails}.',
 'There’s a {~look_ring} on one {~look_ring_on} that never comes off.', 'The knuckles are {~look_knuckles} and {~look_knuckles2}.',
 'The palms are {~look_palms} from {~look_from_work}.', 'One hand {~look_shakes} a little.', 'The hands are always {~look_temp}.')

li('limbs','arm and leg|leg|arm|body|neck')
li('arms','strong|thick|hard|wiry'); li('arms_from','work|lifting|years of rowing|digging')
li('legs','short|long|thin'); li('legs2','sturdy|quick|bowed a little')
li('limp','slight|small|careful'); li('freckled','freckled|scratched|scarred'); li('elbow','elbow|wrist|shoulder')
li('long_legged','Long-legged|Long in the leg'); li('stairs','two at a time|at a run|slowly')
li('joints','knees|ankles'); li('click','click|creak|ache')
li('wiry','Wiry|Thin|Strong'); li('reach','long|short')
part('limbs',
 'Long in the {~look_limbs}.', 'The arms are {~look_arms} from {~look_arms_from}.', 'The legs are {~look_legs} and {~look_legs2}.',
 'Walks with a {~look_limp} limp.', 'The arms are {~look_freckled} to the {~look_elbow}.', '{~look_long_legged}, and takes the stairs {~look_stairs}.',
 'The {~look_joints} {~look_click} on the stairs.', '{~look_wiry} arms, with a {~look_reach} reach.')

li('voice','lower|softer|louder|slower|quicker|warmer')
li('speaks','quickly|softly|slowly|loudly'); li('runs','runs words together|trails off at the ends|laughs between sentences|stops to think')
li('voice_soft','soft|quiet|husky'); li('hear_in','in a crowd|across a room|in the wind')
li('carries','across a street|through walls|to the back of a room')
li('accent','somewhere far off|up north|down south|over the sea|a village nobody’s heard of')
li('laughs','loudly|quietly|suddenly'); li('often','often|rarely|at odd moments')
li('voice_warm','warm|bright|gravelly'); li('rough_voice','rough|hoarse|sing-song')
li('before','speaking|answering|saying anything important')
part('voice',
 'The voice is {~look_voice} than you’d expect.', 'Speaks {~look_speaks}, and {~look_runs}.', 'The voice is {~look_voice_soft}, and hard to hear {~look_hear_in}.',
 'The voice carries {~look_carries}.', 'Has an accent from {~look_accent}.', 'Laughs {~look_laughs} and {~look_often}.',
 'The voice is {~look_voice_warm} and a little {~look_rough_voice}.', 'Clears the throat before {~look_before}.')

li('freckles','nose|cheeks|shoulders|backs of the hands|forehead')
li('scar_size','small|thin|pale|old'); li('scar_at','chin|lip|cheek|forehead|jaw|knuckles')
li('mole_at','high on one cheek|above the lip|on the neck|by one eye|on the chin')
li('gap','gap|small gap|wide gap')
li('burn_at','back of one hand|forearm|wrist|palm of one hand'); li('ink_on','two fingers|one thumb|the side of one hand')
li('thin_scar','eyebrow|earlobe'); li('finger','little finger|ring finger|thumb'); li('crooked','crooked|bent|stiff')
li('birthmark_at','neck|wrist|shoulder|cheek|temple'); li('birthmark_shape','leaf|coin|bird|cloud|thumbprint|kite')
li('tattoo','an anchor|a swallow|a rose|a star|a small fish'); li('tattoo_at','arm|wrist|shoulder|hand')
li('pierced','once|twice|all the way up')
part('mark',
 'There are freckles across the {~look_freckles}.', 'There’s a {~look_scar_size} scar on the {~look_scar_at}.', 'There’s a mole {~look_mole_at}.',
 'There’s a {~look_gap} between the front teeth.', 'There’s an old burn on the {~look_burn_at}.', 'There’s ink on {~look_ink_on}, and it never quite goes.',
 'There’s a thin white scar through one {~look_thin_scar}.', 'The {~look_finger} of one hand is {~look_crooked}.',
 'There’s a birthmark on the {~look_birthmark_at}, the shape of a {~look_birthmark_shape}.', 'There’s a tattoo of {~look_tattoo} on one {~look_tattoo_at}.',
 'One ear is pierced {~look_pierced}.')

li('strides','long, easy|short, quick|slow, heavy|light, springing|careful')
li('still_how','stands still|sits still|stops moving')
li('lean_dir','in|forward'); li('lean_in','listen|hear better|talk')
li('hands_held','behind the back|clasped in front|in the pockets|at the hips')
li('stands_with','folded arms|hands in pockets|arms loose|one hand on a hip|the weight on one leg')
li('softly','softly|quietly|lightly'); li('talks_with','both hands|one hand|the eyebrows|the whole face')
li('thinking','ground|sky|ceiling|far wall'); li('when','thinking|listening|unsure')
li('head','high|a little forward|to one side|low')
li('hums','Hums|Whistles|Taps one foot|Talks under the breath|Jingles something in a pocket')
part('carriage',
 'Walks with {~look_strides} strides.', 'Never quite {~look_still_how}.', 'Leans {~look_lean_dir} to {~look_lean_in}.', 'Holds both hands {~look_hands_held}.',
 'Stands with {~look_stands_with}.', 'Walks {~look_softly}, and turns up beside people.', 'Talks with {~look_talks_with}.',
 'Looks at the {~look_thinking} when {~look_when}.', 'Carries the head {~look_head}.', '{~look_hums}, and doesn’t seem to know it.')

# The children's lines stay as they were, with their flips.
child = {
 'hair-child': ['The hair is sticking up at the back.','The hair is in two plaits, one coming undone.','The hair is cut in a fringe, not quite level.','The hair is curly, with a leaf in it.','The hair is dark, and falls in both eyes.','The hair is fair, and was combed this morning.'],
 'eyes-child': ['The eyes are brown and very round.','The eyes are blue, and miss nothing.','The eyes are green, and full of plans.','The eyes are dark, and slide away from yours.','The eyes are grey and serious.'],
}
child_flips = {
 'hair': ['The hair is {~look_curls}, with a leaf in it.','The hair is {~look_hair_colour}, and falls in both eyes.','The hair is {~look_hair_colour}, and was combed this morning.'],
 'eyes': ['The eyes are {~look_eye_colour} and very round.','The eyes are {~look_eye_colour}, and miss nothing.','The eyes are {~look_eye_colour}, and full of plans.','The eyes are {~look_eye_colour} and serious.'],
}

slot = re.compile(r'\{~look_([a-z0-9_]+)\}')
def first(t):  # the line as the catalog has it: each slot's first word
    return slot.sub(lambda m: L[m.group(1)].split('|')[0], t)
def q(s): return s.replace("'", "''")
used = set()
for ts in list(P.values()) + list(child_flips.values()):
    for t in ts:
        for n in slot.findall(t):
            if n not in L: sys.exit('no list '+n)
            used.add(n)
for n in L:
    if n not in used: sys.exit('unused list '+n)

features('face','brows','nose','ears','shape','cheeks','chin','cheekbones','nose','shape','mouth')
features('skin','surface','sun','surface','lines','flush','surface','surface','glow')
features('voice','sound','speech','sound','sound','accent','laugh','sound','habit')
features('hands','hands','fingers','nails','ring','knuckles','hands','shake','warmth')
features('limbs','legs','arms','legs','stride','arms','legs','joints','arms')
features('mark','freckles','scar','mole','teeth','burn','ink','scar','finger','birthmark','tattoo','ear')
features('carriage','stride','still','lean','hands','hands','stride','talk','gaze','head','habit')
for p, tags in F.items():
    if len(tags) != len(P[p]): sys.exit('features for '+p+' don\'t match its lines')

order = ['height','build','hair','face','eyes','skin','voice','hands','limbs','mark','carriage']
out = ["-- What a person looks like, whoever they are: seeded, and the same for life",
"-- (internal/simulation/looks.go). The player can pick from the untagged ones.",
"-- Never a word that says or hints how someone identifies. Generated with",
"-- look_flips.sql: each line here is its flip pattern with the first word of",
"-- each list (owner, 20 December 2026: maximum slots in making a character).",
"INSERT INTO pattern VALUES"]
pats = [f" ('closer-{p}','{{phrase:closer-{p}}}')" for p in order] + [" ('closer-hair-child','{phrase:closer-hair-child}')", " ('closer-eyes-child','{phrase:closer-eyes-child}')"]
out.append(",\n".join(pats)+";")
out.append("INSERT INTO slot_word VALUES")
rows = []
for p in order:
    for t in P[p]:
        rows.append(f" ('phrase','closer-{p}','{q(first(t))}','{{}}')")
for c, ls in child.items():
    for l in ls:
        rows.append(f" ('phrase','closer-{c}','{q(l)}','{{}}')")
out.append(",\n".join(rows)+";")
section = "\n".join(out)+"\n"

closer = open(sys.argv[1]).read()
i = closer.index("-- What a person looks like")
open(sys.argv[1],'w').write(closer[:i]+section)

fl = ["-- The words in a look's line that can be flipped for another (owner, 20",
"-- December 2026, \"maximum slots\" in making a character): in the new game the",
"-- player flips them with Left and Right or the page's arrows; for everyone",
"-- else the seed flips them, the same for life (internal/simulation/looks.go).",
"-- Each look-flips-PART holds the lines of closer.sql, split by |, each with a",
"-- {~list} slot for every word that can change, and each words-look_LIST holds",
"-- that word, first, and the others it can be. Never a word that says or hints",
"-- how someone identifies, and no colour of skin. Each look-features-PART says",
"-- what each of a part's lines is about, in the same order: someone can have",
"-- up to three of that part's lines, never two about the same thing.",
"INSERT INTO pattern VALUES"]
rows = []
for p in order:
    ts = P[p] + child_flips.get(p, [])
    rows.append(f" ('look-flips-{p}','{q('|'.join(ts))}')")
for p in order:
    if p in F:
        rows.append(f" ('look-features-{p}','{'|'.join(F[p])}')")
for n in L:
    rows.append(f" ('words-look_{n}','{q(L[n])}')")
fl.append(",\n".join(rows)+";")
open(sys.argv[2],'w').write("\n".join(fl)+"\n")
print(len(P), "parts", sum(len(v) for v in P.values()), "lines", len(L), "lists")
