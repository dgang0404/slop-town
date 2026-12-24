# Richer words: a first batch to read

Written 14 December 2026, and rewritten on 15 December 2026 with far more slots (owner: the first version was "pretty much hard coded"). The words push (B2, roadmap step 4) rewrote this batch into the game ([richer words](richer-words.md)).

## How it works

- **A line is a frame with slots.** Words in braces are filled when the line is said. Most slots are filled by a seeded pick from a list, not from the town.
- **Each list is split by era and setting.** A Victorian town lights its streets with gas lamps, a present-day town with street lamps, and a colony with glow-strips. A list can also have a part for a season, the weather or a kind of place.
- **The town's own facts fill the rest:** `{street}`, `{place}`, `{goods}`, `{name}`, `{season}` and `{town}`.
- **What the seed keeps:** a town keeps its picks for things that ought to stay the same, such as a shop's smell or an object's maker's mark. Things that ought to change, such as the weather and the light, are picked again each time.
- **The marked printouts show where each word came from:** `{gas lamps ← lamps}` names the list a word was drawn from ([marked printouts](full-town-cleanup.md)).
- **How far it goes:** a frame with four slots of six choices each gives over a thousand different lines. The lists are short to write, and packs can add to them.

Mark anything that's too much, too little or not the town you want, and say what you'd like more of. The lists below are starting points, and each needs more entries.

## 1. Light and weather on the street

Said on stepping out, or on `look`, once for each change of hour or weather. `{hour-light}`, `{weather-thing}` and the rest come from the lists in section 7.

**Frames**
- The {lamps} on {street} are still {lit}, though the sky behind the {skyline} has gone the colour of {pale-thing}.
- {first-light} on {street}. {distant-sound} somewhere out of sight, and every window still dark but {few}.
- {mist} sits low on {street}, and the far end of it hasn't been {drawn} yet.
- {frost} on every {frosted-thing} along {street}, fine as {fine-thing}.
- The {ground} {wet-verb} from the night, and holds the sky in long {sky-colour} strips.
- {sun-kind} along {street}, low enough to come in under the {overhang}.
- A {wind-kind} wind comes down {street}, {wind-does}, and goes on somewhere else.
- Cloud as {flat-thing}. Everything on {street} looks drawn in {drawing-stuff}.
- {rain-kind} rain. {rain-gear} come out along {street} one by one, as if someone {signal}.
- The sun is high, and the shadows on {street} have gone small and close, like {small-creatures}.
- {hour-light}, {light-colour} along the upper windows of {street}, already gone from the {low-thing}.
- {dusk-word} on {street}. One by one the windows turn {window-colour}.
- The last of the light catches the {high-thing} at the end of {street} and lets it go.
- {night-word} on {street}: the {lamps}, the quiet, and {indoor-sound} behind a curtain somewhere.
- A {cold-kind} night. Every sound on {street} carries: {night-sound-1}, {night-sound-2}, {night-sound-3}.

**By season**, joined to any of the frames above now and then:
- {blossom-tree} blossom has come down on {street} like {scattered-thing}.
- {summer-birds} go {bird-motion} over the rooftops of {street} and are gone.
- {fallen-things} have gathered against the doorsteps of {street}, as if waiting to be {let-in}.
- Breath shows. People on {street} walk a little quicker and a little closer to the {walls}.
- The kind of cold that makes {warm-place}'s window look like the warmest place on {street}.

## 2. What the street smells and sounds like

Drawn from the businesses that are actually there, now and then on a walk.

- The smell of {goods} {drifts} out of {place}, and for a few steps {street} is all about it.
- Somewhere a {door-signal} {rings} twice: a door in, a door out.
- {music-source} in {place} is playing something with a lot of {instrument} in it.
- The sound of {working-sound}. Someone at {place} is starting their day.
- {street-birds} on the {ledge} of {place}, {bird-talk}.
- {delivery} {waits} outside {place}, its back open like a mouth.
- Two people outside {place} are {laughing-how} at something that happened {when-past}.
- The {clock-kind} gives the quarter hour and thinks better of saying more.
- {smell-1}, {smell-2} and {smell-3}. The smell of {town} in {season}.
- From an upstairs window on {street}, someone practising {practice-thing}, and getting {mistake} wrong every time.

## 3. The feel of a place, on going in

Each business and home gets one or two frames, picked by the seed and kept. The general frames suit any kind of place. Each kind of place brings its own lists: `{place-smell}`, `{place-sound}`, `{place-clutter}`, `{place-light}` and `{place-keeper-habit}`.

**Any place**
- {place} smells of {place-smell-1} and {place-smell-2}, and of {weather-on-coats}.
- {place-clutter} on every {surface}, and {place-centrepiece} like something in a museum.
- {place-sound} somewhere in {place}, keeping time for nobody.
- {place-light} lies across the floor in a slow {light-shape} that moves through the day.
- {place} is quiet in the way of {quiet-like}. {idle-thing} leans against {support}, going nowhere.
- The {place-air} of {place} meets you at the door like {greeting-like}.

**What each kind of place brings** (a few entries each; every list needs more):

| Kind | `{place-smell}` | `{place-clutter}` | `{place-sound}` |
|---|---|---|---|
| Tea room | toast, bergamot, warm butter, wet umbrellas | mismatched cups, cake stands, knitted cosies | a teaspoon on china, the urn coming to the boil |
| Bookshop | paper, dust, coffee, old glue | books stacked on the floor, the chairs and the stairs | a page turned a long way off, the shop cat landing |
| Library | floor wax, radiators, old paper | long tables, green-shaded lamps, a trolley of returns | a radiator ticking, a stamp coming down |
| Greengrocer's | earth, apples, onions, wet sacking | crates, nets of onions, prices chalked on slates | scales settling, a bag being twisted shut |
| Florist's | cut stems, green water, lilies | buckets of flowers, rolls of paper, ribbon | water poured, scissors through stems |
| Tailor's | wool, steam, chalk | bolts of cloth, a dressmaker's dummy, pins in a tin | a sewing machine's run and stop |
| Hardware shop | oil, rope, new rubber | drawers, tins, boxes nobody has opened since the last owner | a kettle in the back, a box of nails shaken |
| Sweet shop | sugar, aniseed, warm toffee | tall jars in rows, paper bags, a brass scoop | a jar lid unscrewed, the scales' bell |
| Cobbler's | leather, glue, polish | a row of shoes each with a ticket tied on | a small hammer, tap-tap-tap |
| Barber's | soap, bay rum, hot towels | a pole in the window, mirrors facing each other | the radio, scissors at work |
| Workplace | warm crust, flour, yeast | flour on every surface, cooling racks | an oven door, a tray set down |
| Police station | floor polish, stewed tea | a long counter, a bell, posters about {poster-subject} | a clock that's two minutes fast |
| A house | oranges, floor polish, last night's dinner | coats on every hook, photographs up the stairs | a clock ticking a little too loud |
| A flat | garlic, washing drying, a radiator warming up | everything within reach, a window onto {window-view} | a neighbour's {neighbour-sound} through the wall |

The era changes the entries too: a Victorian house smells of coal and carbolic, and a colony flat of recycled air and something in the hydroponics.

## 4. Things on a closer look

Kept with the object, so it's the same next time.

- Someone has {marked-how} the initials {initials} into the {object-part}, {long-ago}, {carefully}.
- The {handle-part} has been worn smooth by {worn-by}, and fits your hand less well.
- A maker's mark is stamped on the underside: {mark-creature} inside {mark-shape}.
- It has been mended {mend-count}, {mend-how}, with {mend-stuff}.
- There's a price pencilled inside in {old-money}, crossed out and written again.
- One {corner} is chipped, and the chip has been worn smooth by {years} of being forgiven.
- Tucked inside is a strip of paper: "{owner-name}'s. {owner-warning}"
- It's {weight-feel} than it looks, as if it has decided to {stay-verb}.
- There's a faint smell of {object-smell}, from wherever it used to live.
- The colour has {faded-how} on the side that faced {faced-what}.

## 5. People in the moment

From what they've been doing, never at random: `{work-mark}` comes from their job, `{weather-mark}` from the weather they were out in, and `{mood-sign}` from their mood and nature.

- {name} has {work-mark} up to the {body-part} and doesn't seem to know it.
- {name}'s {hair-or-hat} has been {weather-mark} and not yet put right.
- {name} is carrying {carried-thing}, folded over at the top the way you'd fold a secret.
- {name} has the look of someone who's been {busy-how} since {early-hour}.
- {name}'s {footwear} {weather-mark-feet}.
- {name} is {mood-sign}, quietly, {mood-sign-detail}.
- {name} has {small-object} behind one ear and has forgotten it's there.
- {name} looks like they {slept-how}, and have decided not to mention it.

## 6. Things to read

### Plaques and notices

- A small {plaque-metal} plaque on {place}: "On this site in {year}, {nothing-happened}, and the town is grateful."
- A plaque by the door of {place}: "{name} kept {shop-kind} here for {years-count} years and {never-once}."
- On the noticeboard: "Lost: {lost-pet}, answers to {answers-to}, {comes-home}. If seen, {if-seen}."
- On the noticeboard: "{club} {meets} {weekday}s. All {members} welcome. Especially {wanted}. Please, {wanted}."
- Chalked outside {place}: "Today's {dish} is {food}. Yesterday's was {better-or-worse}. Come anyway."
- On a bench: "For {name}, who sat here every {time-of-day} and knew everyone's business, {kindly}."

### Short verse

Each form is a frame. The town and the seed fill the place, the season, the images and the rhymes. The rhyme slots come in rhyming pairs from a list, so the verse always scans.

*Four lines, for a season*

> In {season} the {lamps} come on too soon,
> and {street} goes quiet, {door-by-door};
> {warm-place} holds a square of {rhyme-a1}
> long after {rhyme-a2} has gone before.

> The {frost-maker} has written on the {glass-thing}
> in a hand that no one taught;
> by {hour} the words will {rhyme-b1},
> and leave {left-thing}, warm with thought.

*Two lines, pinned up at the library*

> Every {way} is the end of somebody's long {journey}.

> The {homely-thing} knows the name of everyone who stays.

*For a funeral* (the mystery pack already has funerals)

> {name} has gone where the good {goods} goes:
> into the warm of the people who knew.

> Set a place, and leave it set.
> {name} was always {late-or-early}, and always came.

### A book, read a passage at a time

The seed picks a kind of book, then strings its passages together from frames like these, with the town's names and places.

**A story**
- "The {building} on {street} had kept its secrets for {long-time}, and saw no reason to stop now."
- "{hero} opened the {letter-thing} on the {step-place}, because {hero-pronoun} knew that whatever it said, {hero-pronoun} would want to be {outside-or-alone} when {hero-pronoun} read it."
- "By the {count-word} winter, {name} had stopped counting the days and started counting the people who knew their name."
- "Nobody in {town} could remember who had planted the {tree}, so everybody felt it was partly theirs."

**A book of the town's history**
- "In the old days, {street} was the road the {old-travellers} used, and the bend at the bottom is still the shape of {stubborn-thing}."
- "The first {shop-kind} on the street sold {everything-and}, according to a customer who wrote it down."
- "There was a {disaster} in {year}. The town remembers the {disaster-thing} less than who brought the {comfort-food}."

**A book of plants and birds** (with the [growing](growing.md) and birdwatching lists)
- "The {garden-bird} will follow anyone who is {garden-job}. It isn't friendship, but it isn't nothing."
- "{spreading-plant} will take any garden it's given, then the garden next to it, and it has never once said sorry."

### A letter, in someone's own voice

The letters townsfolk send carry a line in their nature's voice. Each voice is a list of frames.
- Warm: "I thought of you {when-thought}, for no reason, which is the best reason."
- Brief: "All well. {farm-news}. Come {weekday}."
- Chatty: "You'll never guess who I saw at {place}, and you'd never believe {what-unbelievable}, so I'll tell you when you come."
- Careful: "I hope this finds you well. I've been meaning to write for {how-long}, and now I have, and I find I've less to say than I thought, only that I'm glad you're there."

## 7. The lists (a start)

Each list has a part for each era. Only present day (P), Victorian (V) and colony (C) are shown here; the other eras get their own parts. Packs can add entries.

| List | Entries |
|---|---|
| `lamps` | P: street lamps, sodium lamps, the lamps · V: gas lamps, the lamplighter's lamps · C: glow-strips, the dome lights |
| `lit` | still on, still burning, still humming |
| `skyline` | roofs, chimneys, chimney pots · V: chimney stacks · C: the dome's ribs, the antenna masts |
| `pale-thing` | weak tea, thin milk, dishwater, old pewter, a pigeon's breast |
| `first-light` | First light, Grey light, The first thin light, Half-light |
| `distant-sound` | P: a milk float's hum, a bin lorry, a radio · V: a cart's wheels, a rag-and-bone cry · C: a recycler's whine, a hatch cycling |
| `few` | one, two, the worker's, one at the top |
| `mist` | Mist, Fog, A low haze, River mist · C: Vapour from the vents |
| `drawn` | drawn in yet, finished, decided on, painted |
| `frost` | Frost, Rime, A white frost |
| `frosted-thing` | P: windscreen, railing, bin lid · V: railing, cart, water butt · C: viewport, handrail |
| `fine-thing` | salt, sugar, ground glass, lace |
| `ground` | pavements, cobbles, flagstones · C: deck plates |
| `wet-verb` | are still wet, still shine, are still dark |
| `sky-colour` | grey, pale, silver, white |
| `sun-kind` | Low sun, Pale sun, Watery sun, Bright sun |
| `overhang` | shop awnings, eaves, archways, balconies |
| `wind-kind` | sharp, gusty, salty, idle, sly |
| `wind-does` | rattles a sign, lifts a hat, turns over a newspaper, tries a door |
| `flat-thing` | flat and white as a sheet of paper, grey as a slate, thick as a fleece |
| `drawing-stuff` | pencil, charcoal, chalk, soft lead |
| `rain-kind` | Light, Patient, Steady, Sideways, Thin |
| `rain-gear` | Umbrellas, Hoods, Newspapers held overhead · V: Oilskins, Shawls |
| `signal` | gave a signal, rang a bell, said so |
| `small-creatures` | cats, sleeping dogs, folded birds |
| `hour-light` | Afternoon light, Late light, Low afternoon sun |
| `light-colour` | gold, copper, honey, rose |
| `low-thing` | doorways, steps, gutters, pavements |
| `dusk-word` | Dusk, Dusk coming on, Twilight, Lighting-up time |
| `window-colour` | yellow, gold, orange, warm |
| `high-thing` | weathervane, church spire, chimney pot, clock face · C: comms mast |
| `night-word` | Night, Late, After dark |
| `indoor-sound` | P: a television laughing, a radio · V: a piano, someone singing · C: a feed playing |
| `cold-kind` | clear, cold, still, starry, frozen |
| `night-sound-*` | a door, a dog, a bicycle bell, a cough, a cat, a gate, a cart (V), a hatch (C) |
| `blossom-tree` | Someone's, The cherry's, The pear tree's, The hawthorn's |
| `scattered-thing` | confetti after a wedding nobody saw, torn paper, snow that changed its mind |
| `summer-birds` | Swifts, Swallows, House martins (by the region's birds) |
| `fallen-things` | The leaves, Conkers, Sycamore keys, Chestnut cases |
| `warm-place` | the workplace, the tea room, the pub, the chip shop (from the town's own places) |
| `practice-thing` | scales, the violin, the trumpet, the same hymn, a song from the radio |
| `mistake` | one note, the same bar, the high bit, the ending |
| `smell-1/2/3` | wet leaves, coal smoke, bread, hops, sea salt, cut grass, tar, horses (V), ozone (C) |
| `poster-subject` | bicycles, dogs, lost property, chimney fires (V), airlock drill (C) |
| `rhyme-a1/a2` | noon / noon, June / June, tune / tune (pairs that fit the line) |
| `rhyme-b1` | pass, go, fade, thaw |
| `lost-pet` | one grey cat, a tortoise, a parrot with opinions, a very small dog |
| `answers-to` | nothing, its own name only on Sundays, the sound of a tin opening |
| `club` | Choir practice, Chess club, The knitting circle, Bell-ringing |
| `wanted` | tenors, beginners, anyone under seventy, someone who can mend a piano |

The lists in sections 3 to 6 work the same way. Every slot named above gets a list before its frame goes into the game.

## What happens next

When the owner has read this:
1. The frames and lists go into the word database's `.sql` files, as new tables `frame` and `frame_list`, with the era and setting on each entry. `words.sqlite3` is built from them by `rebuild.py`.
2. The simulation fills them through the catalog's slot filling. The marked printouts already show `{value}`, and next they'll show the list as well (`{value ← list}`).
3. Each frame is checked in a printout and by a test that fills it for every era, so that no slot is ever left empty.
