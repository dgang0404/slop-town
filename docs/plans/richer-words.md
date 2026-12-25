# Richer words: something worth reading

Status: the owner's request, recorded 14 December 2026. Step 1 and much since are built (below, up to 23 December 2026).

## The owner's request

"We need to add to the db. I feel like we don't have that many words. There isn't any part in the game where you get to read something beautiful … we need more seeded noise in the descriptions of things."

## What there is now

- The word database (`internal/storage/lexicon/words.sqlite3`) has 155,467 words from WordNet, but only a few dozen roles draw on them (`choice`: food, furnishings, shops, jobs). WordNet gives words, not sentences, so it can't make anything beautiful by itself.
- There are 1,480 written patterns, and nearly all of them are the plain working lines of play: "You take the crate.", "Nothing comes to mind."
- Places get a fixture or two and a detail on a closer look. Weather, light, season, smells and the feel of a street are mostly missing. Books can be read, but say little.

So the town is accurate, but thin to read.

## The shape

The rule throughout is that hand-written fragments give the beauty and the seed gives the variety. Each fragment has a role and slots that are filled from WordNet roles and the town's own facts (its names, its trades, the season), so the same few hundred fragments give a different town every time.

1. **The day's light and weather.** Each day has seeded weather, and each part of the day its light. A street gets one line when you first step out or look: "Low sun along Teacup Lane, and the smell of the workplace's second batch." It's said once, not every turn, and changes with the hour, the weather and the season.
2. **Places with a feel.** Each business and home gets a seeded character from fragments: the tea room's steamed-up window, the library's ticking radiator, a house that smells of oranges. It's said on first entering, and more is found by looking closer (perception, as now).
3. **Things with a history.** Looking closely at an object gives a seeded detail: a maker's mark, wear on a handle, a name scratched on the base. It's kept with the object, so it's the same next time.
4. **Something to read.** Books, letters, plaques, a poem pinned up at the library, a song sung at the pub. They're composed from verse and prose fragments by the seed, with a book read a passage at a time. Short, and good enough to be worth stopping for. Townsfolk who write (hobbies, letters) write in their own voice.
5. **People in the moment.** How someone looks today (wind-blown, flour on a sleeve, a new scarf once clothes exist), from their day, not at random.
6. **Never the same line twice running.** A character doesn't hear the same descriptive line again within a seeded while. If nothing fresh fits, nothing is said.

## Limits

- **Large towns and screen readers.** Description must not swamp a busy street or slow a screen reader. One descriptive line at a time, at moments that matter: arriving, looking, stopping to read. Waits and crowds stay quiet, as now ([terminal](terminal.md)).
- **Offline.** All of it is in the bundled database. A future AI adapter may propose new fragments, validated and recorded like any other proposal, but the game never needs one.
- **Packs.** A pack adds or replaces fragments for its own world, such as the magical mod's moonlit lanes.
- **No real works.** Nothing quoted from real books, songs or poems.

## Questions for the owner

- ~~**Who writes the fragments?**~~ Answered (owner, 16 December 2026): I write them, as many as I can, with `{}` slots throughout ("add tons more words"). The owner reads them in the marked printouts, which show each slot's value and where each sentence came from ([marked printouts](full-town-cleanup.md)), and comments then. A first batch is in [richer words: a first batch](richer-words-first-batch.md) for the owner to read and cut. I can write a first batch of several hundred (light, weather, places, objects, a few verse forms) for the owner to read and cut. Or the owner can give a few examples of the tone wanted first.
- **How much verse?** Answered (14 December 2026): both, prose and poetry in good measure.
- **Where in the order?** Answered (14 December 2026): alongside the supply-chain and money work, a piece at a time, starting with the day's weather and light.

## Steps

1. Seeded weather and light, with a line on going out and on `look`.
2. A feel for each business and home.
3. Histories for objects on a closer look.
4. Things to read: plaques, poems and books in passages.
5. People in the moment.

6. The sun's place in the sky (owner request, 14 December 2026), below.

### The sun (owner request, 14 December 2026)

The weather so far only colours the words. The sun gets a place in the sky that matters, the same for everyone:
- **Where it is.** The sun rises, climbs and sets by the time of day and the time of year: low and short in winter, high and long in summer. Each street and each house faces a seeded way, so the town knows which side of a street is in shade and which rooms get the sun, and when.
- **Shade for keeping out of sight.** The shady side of a street, a doorway out of the low sun, or dusk, makes someone harder to notice, for the player and the townsfolk alike. It helps with being discreet and hiding ([law and combat](law-and-combat.md)), told in words ("the shade of the east side"), never numbers. Bright noon on the sunny side does the opposite.
- **Good windows for house plants.** Homes get pot plants on their sills, from a seeded list. A plant in a sunny window thrives; one in a dark room or a north window grows slowly and needs moving. Townsfolk keep theirs by their nature, and can say which window gets the morning sun. It uses the planters' growth rules already in the game.
- **In the words.** Long shadows in the evening, sun through a window across the floor, a street half in shade: the light lines from step 1 follow the sun's place.
- **Weather counts.** Cloud, rain and fog take the shade away; the harsh weather pack can make the sun itself a danger ([mods](mods.md)).

Each step is played in a large town, with a printout read through, both for how it reads and for how much it adds to a busy turn.

## Results

### The day's weather and light (14 December 2026)

Step 1 is built (`internal/simulation/weather.go`).
- **Weather.** It's worked out from the seed, the season and the time, so nothing is saved. Spells of a seeded two to five hours run end to end from midnight. Each draws a kind from what the season makes likely:
  - spring: mostly clear, cloud and rain;
  - summer: mostly clear;
  - autumn: cloud, rain, wind and fog;
  - winter: snow among the rest.

  A clear spell before ten on an autumn or winter morning is frost. Over the first year of seed 42, all seven kinds came up, with 128 changes.
- **The line.** Out of doors, the seed picks one of 31 hand-written lines that fit the part of the day and the weather, for each street and spell, from the first batch ([first batch](richer-words-first-batch.md)), with the street's name in it. Once a day on each street, at a seeded part of the day, a line for the season follows; there are two for each season. The line is in the observation (`Sky`), so `look` gives it after "You are on …".
- **When it's told.** The terminal tells it on stepping out, and when the hour or the weather turns. During a long wait it holds back and tells only the line at the end: "It is evening now. Dusk on Honeysuckle Row. One by one the windows turn yellow." It never tells the same line twice running.
- **Not yet.** Weather changes nothing else: people don't stay in for rain or carry umbrellas because of it, and it isn't said indoors through a window.

`TestWeatherAndLight` plays a year of seed 42's weather. It checks:
- no snow out of winter, and no frost after ten or in the warm seasons;
- the weather changes;
- every part of the day has a line for every weather it can have;
- every line names its street and is filled in;
- there is none indoors.

Played live on seed 42 from 7:00 to night: wet pavements at seven, sun under the awnings by eight, then dusk and the television behind a curtain at night.

Checks (14 December 2026, with streamlining): the full suite passed (simulation 3142s), and the smoke hash was unchanged. Every printout was replayed. The 18 that changed differ only by the sky lines, in the terminal and the journal, and were read and recorded again: town-42-base-game, town-42-large-first-day, town-11-ordinary-day, town-3-the-master, town-15-calling, town-15-joining-the-law, town-28-overhearing, town-28-talking, town-28-the-funeral, town-42-a-fight, town-42-euchre, town-42-football, town-42-magic, town-42-shout-for-help, town-42-taken-away, town-42-the-constable, town-42-the-culprit-taken and town-42-turning-back-time. Still rough: the journal keeps the sky lines in the present tense ("The sun is high…") among past-tense entries.

## Slots for every kind of word (owner, 14 December 2026)

Reading the first batch: "the richer words are off to a good start, however I see an issue with the way it is being designed. We need a lot more {} used. I see you have it for nouns, but we need it for adjectives, adverbs and other words, or it will be the same plain old description every time. It will feel dull and not procedural. Doing it this way is pretty much hard-coding." And: "there could be several phrases that could have several words swapped in and out, using synonyms and antonyms. Conversation and text in general should work this way in Slop Town!"

So the fragments become templates with slots for every kind of word:
- **Before:** "The window boxes along {street} are green again, all at once."
- **After:** "The {window boxes} along {street} are {green} again, {all at once}."
- Each slot draws from a seeded list of words that fit: synonyms, near-synonyms, and antonyms where the sense flips ("{quiet}" or "{loud}", led by the moment).
- **Slots by kind:** noun, adjective, adverb, verb, and whole phrases, each tagged by what it suits: season, weather, era, mood, place.
- **Synonyms and antonyms from the catalog.** The catalog already holds WordNet's words. WordNet also groups words into synonym sets and records antonyms, so the lists can be built offline from it, then trimmed by hand so nothing odd slips in.
- **The same for conversation and all text,** not just descriptions: greetings, replies, the journal, the news. The phrase table moves from fixed sentences to templates with word slots, a piece at a time.
- **Steady, not random:** each pick comes from the seed and the moment, so a replay reads the same.

The first batch is to be rewritten this way before it goes in.

### As many slots as the game can take (owner, 15 December 2026)

The owner, after asking for feelings to be worded by where they come from ([narration engine](narration-engine.md#feelings-worded-by-where-they-come-from-owner-request-15-december-2026-first-piece-built)): "All big sentence words should work like this: as many {} as we can get this game [to take] without crashing and being incoherent."
- **Every longer sentence becomes a template,** with as many slots as it can hold while reading well: descriptions, feelings, people's talk, the journal, the recap, the news. A short working line ("You take the crate.") stays plain.
- **The two limits are the only limits:**
  - **Never crashing.** A slot with no fitting words falls back to the line's plain word. The catalog checks that every slot has a list, and a test fills every template in many seeded towns and fails on a gap, a leftover `{…}` or an empty pick.
  - **Never incoherent.** Slots in one sentence agree with each other and with the facts: one season, one mood, one time of day; a word's tags must suit the moment; and a pick never changes what happened, only how it's said. A sampled read of filled sentences, like the printout reading, catches anything that jars before it's kept.
- **Feelings first, then conversation.** The mood buckets are the first templates built this way. Conversation comes next (owner, 15 December 2026: "richer-words should also extend into conversation so it's not always the same; we can add {} templating to all the conversational text as well"): greetings, questions, replies, rumours, check-ins, complaints and table talk, so the same exchange reads differently by speaker, mood and moment while saying the same thing. Then the rest, a piece at a time.

### Conversation, first piece: everyday replies in every voice (16 December 2026)

- **The four replies that already came in voices** (knowing someone's greeting, having no news, turning down help, doing fine) now have three wordings in each voice, plain, curt, warm, chatty and brief, where each had one. That's 40 new lines (`reply_variants.go`, and the catalog).
- **How it's picked:** the voice is drawn as before, from the speaker's mood, nature and liking for the asker. Then which wording within it is seeded for the speaker, the voice and the moment (`variant.go`). Variants number the phrase, not the voice (`reply-no-news-2~warm`), so packs can add or replace them the way they do voices. A pack that leaves a voice out leaves out its variants too.
- **Next:** more of the conversation in the same way: replies to being told something, check-ins that aren't fine, questions, greetings to strangers, rumours and table talk. Then word slots inside the lines.

### Conversation, second piece: replies kept as said (16 December 2026)

- **Five more replies vary,** each with two or three more wordings: thanks for being told something, accepting an apology, not feeling like talking, a witness who didn't see what a rumour says, and "You too." at the end of a short talk. That's 13 new lines. Which one is seeded for the speaker and the moment (`saidBy`, `variant.go`).
- **Only replies kept as said.** A line the game works out again later must read the same each time, so it can't vary by the moment yet:
  - check-ins other than "fine": the journal words them again from the condition;
  - the player's own lines on the talk menu: a choice is checked against its words when it's taken;
  - a stranger's "Hello." and "I'd rather keep that to myself.": the game recognises them by their words.

  Each needs its words kept with the exchange first, then it can vary like the rest.
- **Tests** take any wording, through `saysAny` and `isAny`.
- **A wording must not change what a reply does.** Being thanked pleases, and the game knows a thank-you by its "Thank". Two new thanks lacked it, and one warm "fine" wording from the first piece had it, so asking after someone would have pleased them. All three are reworded, and `TestWordingsKeepWhatARepliesDoes` checks every wording against its first.

### Word slots, the mechanism (16 December 2026)

- **A slot is `{~list}`,** beside the `{name}` slots lines already had: "The pavements of {street} are {~wet}." Any catalog line can hold them (`word_slots.go`, filled in `phraseWith`).
- **A list is a catalog line** named `words-LIST`, its words split by `|`. Packs add to or replace a list as they do any line.
- **A list is named by its plain word,** so a missing or empty list just says that word: `{~soft}` reads "soft". Nothing crashes and no braces show.
- **Steady:** each pick is seeded on the line, the values in its other slots, and the day. So a replay reads the same, and the same line about the same thing reads the same all day. One list never gives the same word twice in a line.
- **Read back:** the game can tell which words a said line's slots held (`slotsSaid`), so a feeling still counts as that feeling whatever its words. The journal remembers the words the scene said, not new ones (`fillSlotsLike`).
- **Marked copies** show a slot's word in braces, like the other slots.
- **Tests:** `TestWordSlots` (filling, steadiness, no repeats, the missing-list fallback, reading back) and `TestEveryWordSlotHasItsList`.
- **Not yet:** tags on words (season, weather, era, mood, place) so a pick suits the moment. The first lists are written to suit any moment.

### Word slots, first lines: the moods (16 December 2026)

- **33 of the 50 mood lines have slots,** each drawing on its own list: 33 lists of two to five words, each named by its plain word. For example: "You're in a {~chatty} mood." gives chatty, talkative, sociable or gabby; "The loss sits with you, {~quiet} and {~heavy}."
- **Seeded for the person and the day,** so two people low in the same way that day needn't say it alike.
- **The journal keeps the scene's words.** "Things are going nicely." is remembered as "Things were going nicely."
- **Lines that share a frame have no word in common.** Both "You feel {~at_ease}." and "You feel {~content}." used to offer "settled", so the game couldn't tell which feeling it was. `TestEveryFilledMoodLineIsKnown` fills every line every way it can be filled and checks that each is known as itself. `TestMoodLinesKeepTheirWords` checks that a line's scene and journal forms hold the same slots, and that the journal keeps the words.
- **In play:** the magic printout's mood lines read "You're in a gabby mood." and "Things are going fine." The base game's player never moves far enough in mood to show it.
- **Next:** slots in the mood looks, the replies and the weather and light lines, then tags so a word suits the moment.

### Word slots: the mood looks (16 December 2026)

- **34 of the 47 looks have slots,** drawing on 32 new lists and five of the mood lines' lists. A look is seeded for the person and the day, through their name.
- **Looks aren't read back:** the narration tells a look once per person and feeling by its kind, so their lists can share words freely.
- **In the base game** a fresh replay reads, among others, "Hana Osei rubs at bleary eyes.", "Mateo Farah looks at peace.", "Mei Rossi is whistling something chipper." and "Marcus Kaur glances about, darting and wary."

### The full check after the replies, word slots, moods and looks (16 December 2026)

- **On 12db95f,** 913 tests ran in 9,864 seconds. Every package passed except one test in `cmd/sloptown`.
- **`TestTimeRunsOutOnSuperHard`** failed while short tests ran alongside the check. It passed three times in three alone. It's a timer test with fractions of a second to spare, and it fails under load (also seen on 656b974).
- **The replays:** the 18 printouts still differ, as expected until the clean-up's part 5. The smoke run gave the same hash twice (`60261db1…`), unchanged.

### Word slots: the sky and the seasons (16 December 2026)

- **34 of the 39 sky and season lines have slots,** from 41 new lists. The sentences and their pictures stay as written, and only the words inside them change:
  - **Before:** "The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips."
  - **After, two towns:** "…still rain-dark, and hold the sky in long pale strips." and "…still damp…"
  - The plan's own example, the window boxes, is now "The {~window_boxes} are {~green} again, {~all_at_once}.", and reads "The window boxes are green again, overnight."
- **A street keeps its words all day,** so the narration, which retells the sky only when it changes, doesn't retell it for a new word.
- **Not slotted:** the few lines whose words carry the picture ("the way a held hand makes a room quiet", "like answers").
- **Found while doing it:** some fragments belong only to some eras ("windscreens", "a television laughing"), and one names the workplace outright. They'll want tags when tags come (era, and the town's own workplaces).

## The words follow the mods (owner, 14 December 2026)

"The richer words plan needs to correlate with the mods. This will make everything feel more coherent, like one piece."
- **Mods add to the same word lists.** A slot's list is data, and every pack can add words tagged for it, like any other list ([mods work together](mods.md#mods-work-together-owner-rule-14-december-2026)):
  - the magical mod brings words for a shimmer in the air and a charm hung on a door;
  - harsh weather brings storm-battered shutters and puddles that never quite drain;
  - the foodie pack brings the smells from kitchens;
  - a setting brings its era's words (gas lamps, solar tiles).
- **Descriptions draw on everything that's on.** A street at dusk in a town with magic and harsh weather can say "the charms on the doors rattle in the wind", from one template, without either mod knowing of the other.
- **Shared tags, not mod names.** Words are tagged by what they suit (season, weather, era, mood, place, damage, magic), and mods use the same tags. So a word added by one mod turns up wherever another's moments call for it.
- **Packcheck checks it:** a pack's words fill real slots, use known tags, and read well with the base words.

### The sweep and the word lists, 17 December 2026

- The simulation and terminal now use the workplace instance and its name. The opening, work questions and chronicle use the town's own goods and tasks. The food fixtures still needed by older tests get their choices from the catalog. Recorded sessions are untouched.
- [Pack syntax](../content-packs.md#adding-words-to-slots) covers the roles, explicit forms, context tags and stacking. The storage catalog supplies the lists. The simulation keeps them with the save. Marked text names both the role and list.
- E2 uses the same Princeton WordNet 3.1 archive and SHA-256 as the catalog. Its [permission notice](https://wordnet.princeton.edu/license-and-commercial-use) fits decision 0004 and remains in LICENSE-WordNet and the attribution table. The checked selections in wordnet_sets.sql include the part of speech and eight-digit synset offsets, with opposites from the lexical ! pointers. Trimmed by sense, for example keeping the sound of a rustle and excluding the verb meaning to steal, and excluding the sense of wet about nursing. The seasonal air list selects opposite senses separately.

### Roadmap step 4, 18 December 2026

**Steps 2 to 5 built.** A home or business has a lasting first impression. There are details from the trade, including place-specific word pairs for all the street businesses, and subtler things to find through perception. Dim light hides visual descriptions. An object’s history follows its saved identity through a move or a change of hands. Doorways carry plaques, poems or a song sheet. A book keeps its text and each reader has a separate bookmark. A letter takes its voice from the writer. A closer look at a person draws on visible work, reading, mood or weather.

**Talk and tone.** Where the underlying question is available, someone can ask gently or bluntly about how a person is doing, news, helping, work or what is on their mind. Teasing depends on familiarity, disposition and grief. The listener’s temperament, mood, irritation, relationship and the speaker’s manner shape the response. A quiet manner helps with a gentle approach, an outgoing one with a direct approach. The reaction shows in a gesture and a feeling. The accepted event keeps the spoken words. The seven leanings and their effects are in [shadow sides](shadow-sides.md#words-push-18-december-2026).

**Words and tools.** The catalog now has 421 tagged rows across 110 role and list pairs. The WordNet selections keep 59 entries from 27 senses, with 11 links to opposites. Use clear or open air across seasons, with warm in summer and cool in autumn. The first audit found six pairs without live frames. All now have one, with a short test guarding that coverage. The exact fillings reach the marked copy even for an utterance made entirely of slots. Everyday picks stay steady within a day for the same person and state.

- The catalog was rebuilt and verified with `python3 rebuild.py` and `python3 rebuild.py --check`. The foreign-key check returned no errors. The example word pack, a distribution from the catalog and the two bundled packs passed `packcheck`. An unknown role and list pair, a bad era and a missing distribution key were rejected.
- The tracked source scan found the retired workplace name only in catalog rows and the existing recordings. No printouts were replayed, recorded or edited. The full check and README smoke run were left for their scheduled time.
- Early checks caught a test assuming a particular trade’s quality word, a supplied fact mistaken for a word list, a substring mistaken for a complete word, and a per-minute voice change. Two checks also saw edits in progress. Later feature checks used snapshots of the commits. The first combined short run caught visual details in dim rooms and an examination test expecting the hinge detail to be the last sentence. The visibility check now covers both the visible contents and the appended history.
- Final checks passed on the rebuilt catalog. Build, vet and unfiltered `go test -short` covered `internal/simulation`, `internal/simulation/catalog` (no test files), `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view`, `cmd/packcheck` and `cmd/sloptown`. Simulation took 610 seconds and the terminal took 284 seconds with overlapping checks. These timings are not a performance measurement. Feature checks used focused short tests between the broader runs.

### A second pass over step 4, 18 December 2026

Read over step 4's work and added to it, in the same shapes.

- **More words.** The tagged rows went from 421 to 1,203, across 281 role and list pairs. The new ones are in `internal/storage/lexicon/richer_words.sql`, all written for the game.
  - **Rooms** went from 9 lines to 27, with some only for homes or only for businesses. Homes had two keepsakes between them and now have 26. The food places had shared one pair and now have their own.
  - **Doors** have a sign with a motto for the trade, two for each kind of place.
  - **Books** went from two to eleven, each four pages read in order. There are three recipe books, three more songs, five more poems, and letters from the gruff and from people who are better on paper.
  - **The sky** has 17 more lines and 12 more for the seasons. People have more to notice about them, in sun and fog too.
  - **Talk:** each way of asking has three sentences instead of one. Gestures and the seven leanings have more wordings, some of them only for the warm, the prickly, the introverted or the outgoing.
- **A plaque comes up once in a town.** Half the doors used to claim the first tree planted in the street. Each plaque now belongs to one door, in an order drawn from the seed (`doorPlace`, `passages.go`).
- **Replies answer what was said** (`answerRemark`, `shadow_talk.go`). Someone taking the credit could be told “Take a breath. I'm listening.” Boasts, complaints, orders, fault-finding and letting someone down now each have their own replies, in the manner already drawn. Someone called out to their face owns it or denies it, by their warmth and whether they trust the other person.
- **“A” and “an” follow the word picked** (`agree`, `tagged_words.go`), so a list can hold an owl beside a wren. Marked copies show the same article.
- **Saves from before this** draw only on the lines they were saved with (`worded`, `descriptions.go`).
- **Read through:** every new line was filled and read once, with the doors and rooms of two large towns. Three read badly and were reworded.
- **Checks:** the catalog matches its SQL files, the four bundled packs pass `packcheck`, and build, vet and `go test -short` pass for `internal/simulation` (310 seconds), `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view`, `cmd/packcheck` and `cmd/sloptown` (257 seconds). No printouts were replayed, and the full check waits for its scheduled time.

### Choosing your words carefully (owner, 20 December 2026)

The owner, the same day: "for some conversations we can do a choose your words carefully command and flip through the slots so you can kind of edit your message and response by flipping through the {} slots." Asked by the question tool, the owner chose that the words picked change how the line lands, as a modifier, and that townsfolk pick their words the same way, by their nature; built before step 12, after [flipping a look's words](body-needs.md).

**The plan.**
1. **Each word has a feel.** The words in the talk lines' slots (`tone.sql` first) get a `feel` tag: warm, plain, playful or sharp. A word with no tag has none.
2. **How it lands.** When a delivery is read (`ToneReception`), each word chosen counts by the listener's nature: a warm word with someone warm, a plain one with someone careful, a playful one with someone outgoing count for it; a playful word with someone nervous or grieving, and a sharp one with anyone but the prickly, count against. Together they make a small modifier, at most two either way, beside the tone's own fit. Nothing about consent changes: words only change how it's taken.
3. **The player.** In talk, beside the tones, "Choose your words carefully…" gives the line with a row under it for each word that flips, as on the new-game screen: Left and Right at the terminal, Enter to flip on, the page's arrows. "Say it" says the line as it stands. Typing the line with other words from its lists does the same. It's at every level, and nothing tells the player the feels or the modifier, outside the Creep Sheet.
4. **Townsfolk.** A careful speaker picks, for each slot, the word that suits the listener as they know them; anyone else gets the seed's word, as now, which may or may not suit.
5. **Done when:** the tone lines' words have feels; a chosen line is accepted and kept as said; the modifier shows in the marked copy beside the delivery's roll; a test shows well-chosen words welcomed more often than ill-chosen ones over many tries, for a player and for townsfolk; the short tests pass.

**Built 20 December 2026.** `careful_words.go` (simulation), `careful_talk.go` (terminal), feels in `word_feels.sql`. Each way of asking with words to flip is offered again under "Choose your words carefully…"; choosing one shows "Say it" and a row for each word (Enter or Right for the next word, Left or a typed `3-` for the one before, and a ‹ button on the page), then "Something else to say…" to go back. The simulation checks the words against the line's lists and keeps them as said. The words' fit is added to the delivery's draw for welcomed against bristled, at most two either way, and noted in the marked copy. A careful townsperson who knows the listener picks the best-fitting word for each slot; anyone else says the day's words. A save without the feel lists has no feels, and nothing in it changes. **Checked** 20 December 2026: `go vet`, `rebuild.py --check`, and the short tests for simulation, cmd, view and the word catalog passed; `TestChoosingYourWordsCarefully`, `TestTheRightWordsLandBetter` and `TestChoosingWordsInTalk` (a played conversation in three measured towns: shaped, flipped on and back, accepted); a copy of the owner's save opened and played.

### Maximum slots and slot resolution (owner, 20 December 2026)

The owner: "in the new game is everything slotted that can be slotted, all the body parts and sizes, anything that would work for fill in the blank … we will call this maximum slotting", and then "it's like our game graphics, high resolution and low resolution … for choose your words carefully the user can choose the resolution, high, medium, low", and "character creation should be maximum slots". There's still a seeded option for everything.

**The plan, as agreed.**
1. **Every word in a look that could change is a slot.** The lines and their flips come from one table (`internal/storage/lexicon/looks.py` writes the look section of `closer.sql` and all of `look_flips.sql`), so a line and its words can't drift apart.
2. **More of the body.** Height, skin, voice, hands, arms and legs, and a second thing people notice, beside build, hair, face, eyes, the first thing noticed and how someone carries themselves. Skin is texture, weather and marks only, never its colour, and nothing hints at identity.
3. **Slot resolution**, high, medium or low, for choosing your words carefully in talk: every word, the main (first) one, or none. It's kept with the settings, set in Settings or on the new-game screen. Making a character always offers every word. Townsfolk aren't touched by it.
4. **Why you're in town** flips too: each reason's line has word slots (a relative, a place, what a letter was found in), and the same word goes in what the player knows and in what they say when they introduce themselves. "Who you are" is one word (newcomer, traveler, visitor, drifter), with nothing in it to slot.

**Results, 20 December 2026.**
- Slot resolution is built (`cmd/sloptown/resolution.go`); `TestSlotResolution` checks high, medium and low in talk.
- Looks: 11 parts, 103 lines, 145 word lists; a second thing people notice is another of the first's lines, never the same. A town saved before has no words for the new parts and tells the old six, as before. A village read through on seed 7 reads well after two fixes ("a outdoor glow", "leans close to look closer").
- Why you're in town: `ReasonSlots` and `FillReason` (`internal/simulation/reason_words.go`), kept in the player's `Self.ReasonWords`, and the filled lines in the save's Arrival as before. `TestTheWordsOfWhyYoureInTown` (simulation) and `TestFlippingWhyYoureInTown` (terminal) check a picked word is told both ways, and that one off the list is refused. A self with only reason words was first taken for an empty one and dropped; `Self.empty` now counts them.
- While testing, `TestEveryNewGamePick` wrote the setting into the owner's real settings file; the line was taken out, and the setting now sits on the new-game screen's "Next time" page beside where the game opens, outside the seeded choices that test runs through.
- **The fill-in-the-blank read, 20 December 2026.** The owner found "Slight" offered for height, a word for build. Every slot was then read in its own line with each of its words: nine fixes in `looks.py` (height's "Slight"; "a dimple in both"; a snub nose "pointed at the tip"; "a chip in one between the front teeth"; "a old limp"; "Quick on the feet, and takes the stairs slowly"; "Long-backed"; "Straight-backed and upright"; "Stands with weight on one leg"). A test can't judge meaning, so each new list is read this way, every word in its line, before it's merged.

### Several lines on a part (owner, 20 December 2026)

The owner: "some of these character creation could use multiple select to have multiple descriptors. it will not work to be described as tall and short at the same time but it would work to describe your face, maybe not everyone gets all the selections."

- Height, build, hair and eyes keep one line each. The face, skin, voice, hands, arms and legs, what people notice and how someone carries themselves take up to three (`lookMost`, `looks.go`).
- Each of those lines says what it's about (`look-features-PART` in `look_flips.sql`, written by `looks.py`), and two lines about the same thing never stand together: a broken nose and a dimple, never two noses. Soft hands and hard palms are both the hands; smooth skin and old pockmarks are both its surface; and how someone walks is one thing across arms and legs and how they carry themselves, so a limp never comes with long, easy strides.
- Townsfolk get one to three seeded lines on each such part, the same for life. In the new game they're tick boxes: ticking a line adds it, ticking it again takes it back, a line about the same thing as one already ticked takes its place, and each ticked line has its own words to flip. "Something else people notice" is gone from the new game, since what people notice takes three; a town saved before the features keeps one line a part and its second mark.
- Kept in the save one line to a line, and checked: never more than three, and only on those parts.
- Checks: `TestSeveralLinesOnAPart` (simulation), `TestPickingSeveralLooks` (terminal). A village on seed 7 was read through: three clashes the first tags let through (soft hands with hard palms, smooth skin with pockmarks, a limp with easy strides) were fixed by the tags above.
### A local (owner, 20 December 2026)

The owner: "I thought we could have lived in the town as an option, not just be from out of town."

- "Who you are" has a fifth choice, Local, which leans warm and charm a step, as each other background leans two of its own.
- A local has two reasons of their own, and nobody else has them: "born and raised here" ("You were born {a few streets from here}, and you've never {lived anywhere else}.") and "back home" ("You grew up here, went away for {years}, and came back {not long ago}."), with words to flip like every reason. A local's reason makes a local of a seeded background, and anyone else's makes one of the others; a reason that doesn't fit a picked background is refused on the form with a plain reason, and a background that doesn't fit the picked reason lets the reason go.
- People lean toward knowing a local, unless "who knows you" is picked: on easy and medium everyone, from hard up the people at work, where a newcomer is a stranger. A local never opens with "You've just arrived in town"; one known by nobody opens with "You know these streets, but nobody here really knows you."
- Seed 42's village now draws a local, so `TestThePreview` expects the local's opening there.
- Checks: `TestALocal` (simulation), `TestPickingALocal` (terminal).

### Lists of 10–50+ words, and the AI test (owner, 21 December 2026)

The aim for talk grows: lots of word choices and lines, deep follow-up with conversation loops, nested slots, and slot lists of 10–50+ words where lines are seen often (up from 8–12). The test: an AI agent living in a huge town among other AI agents, able to talk only through Slop Town's conversation, should be able to say what it means. Long lists stay coherent by being tagged (rough, warm, old-timey, by mood) rather than piling up near-synonyms. Having more things to say (topics, acts and follow-up loops) is its own plan: [rich talk](rich-talk.md).

## Slang and emojis (owner, 21 December 2026)

The owner: "I haven't seen very much slang; also emojis in conversation could help spice things up, but emojis on/off should be in the settings." Answered by the question tool the same day:

- **Era words, by tags on slot words** (owner, 21 December 2026, by the question tool): old-time terms in historical towns, futuristic ones in future towns, through era tags on the words in word lists ("the wireless", "the feed"), never copies of lines. Built with slang, which already goes by era. Tags for season, place and mood can follow the same way.
- **Slang, by era and person.** Each setting has its own slang: the twenties, the fifties, the present day, and made-up slang for the colony and the other future settings. Each townsperson uses more or less of it, by their seed, their age and their nature: some talk plain, some talk slangy, and the same person is slangier with friends than with strangers. The player's own lines stay their own. Slang is seeded word lists in the lexicon, filled into slots in what townsfolk say, so a pack can add its own; only free/open words. **Every slang word is slotted like the 18+ pack's expletives** (owner, 21 December 2026): each slot has a plain word and its slang counterparts, so whether someone picks the slang or the plain word, and with whom, carries meaning between people (closeness, formality, showing off, fitting in), read by [relationships](relationships.md).
- **Emojis, for feelings only.** An emoji marks how a line lands (a laugh, a sigh, a cross word), in any era, beside the words and never as part of them. **Always through word slots, never hard-coded** (owner, 21 December 2026: "emojis shouldn't be hard coded ever"): seeded lists by feeling in the lexicon, filled like any other slot, so packs can add their own. A switch in Settings turns them on or off; off, the slots are empty.
- **When:** right after [follow-ups and endings](follow-ups.md), before the rest of roadmap step 12's new places.
- **Built: the slang rule (23 December 2026).** A word in a tagged slot (`{phrase:…}`, `{adjective:…}` and the rest) can be marked `"register": "slang"`, beside the plain words in the same slot, and tagged by era or setting like any word, so the twenties, the fifties, the present day and each future town keep their own. When a line is said by someone, each slot that has slang fitting the town is filled with slang or with a plain word by the speaker's moment (`slangNow`, `slang.go`): their own seeded habit from 0 to 10 (`slangHabit`; a step more if outgoing, a step less if careful, two more for a child, since townsfolk have no ages beyond child and grown-up yet), eight in a hundred a step, twenty more with someone they're fond of, half with someone they don't know, a third near the boss. The player is never given slang, and a line with no speaker stays plain. `TestSlangByEraAndPerson`.
- **Built: the first slang words (23 December 2026).** 62 whole lines of slang in `slang.sql`, each beside the plain lines of its slot, so no sentence is broken by a swapped word: greeting someone known and greeting back, taking a handshake, a remark on a walk, a grumble, thanks for being told something. The twenties ("Hello, old sport! How's tricks?", "What a lot of applesauce."), the fifties ("Hello, chum! How's things?", "What a load of codswallop."), the present day ("Hiya, mate!", "That's a bit naff, isn't it?") and the future towns ("Clear skies, friend!", "That's glitched from top to bottom."), with a few lines only one town says: the colony's "Good orbit, friend?", the garden town's "Green days, friend!", and the town after the floods' "Dry feet to you!". More slots follow in the word batches. `TestSlangFitsTheTown`.
- **Built: emojis (23 December 2026).** Each spoken exchange carries an emoji for how it landed with the listener, picked where the turn compares everyone's feelings before and after (`markEmojis`, `emoji.go`): a joke that pleases gets a laugh, other pleasure a smile, a line that irritates a cross face, one that embarrasses a blush, one that lowers their spirits a sigh; a line that moves nobody has none. The emojis come only from the lexicon's lists (`emoji_laugh`, `emoji_smile`, `emoji_cross`, `emoji_blush`, `emoji_sigh`), never from the code, and sit on the exchange beside the words (`Exchange.Emoji`); in the player's own talk the emoji follows the reply's closing quote. Townsfolk's talk among themselves carries one too, for the overheard lines to show later. **The switch:** `emojis on` and `emojis off`, in Settings and as a command with its note, kept with the player's settings, on unless turned off; off, the terminal and the page leave every emoji out as they write (`emojis.go`). `TestEmojisForHowALineLands`, `TestEmojisCanBeLeftOut`.
- **Built: Era and Climate in the new-game menu (23 December 2026).** Two more lines in the menu, each starting with the seed's pick (Surprise me). **When** lists each era and its settings: some time in the past (any), the nineteen-twenties, the nineteen-fifties, the present day, some time in the future (any), a colony town, a green town of gardens and solar roofs, a town rebuilt after the floods; an era picks any setting in it, a setting is that time and place exactly (`era_climate.go`; `TownSetup.Era`, `TownSetup.Setting`, `setting_era.go`). **Climate** lists cold, temperate, hot, dry and wet; left to the seed, every new town now draws one (`pickClimate`, `scenery.go`), where before every town was temperate. The flags `-era` and `-climate` make the same picks. The climate shades each season's weather (`climateWeather`, `weather.go`): cold snows through more of the year, with more wind and fog and frost into spring; hot has more sun and no snow, fog or frost; dry has much more sun and only the odd shower; wet rains most, with more cloud and fog; temperate is the seasons' own, as before. It already picks the trees, bushes, flowers and birds tagged for it; gardens and gathering take it up when they're built. `TestEraAndClimateAsked`, `TestEraAndClimateInTheMenu`, `TestClimateShadesTheWeather`.
- **Built: era words, a first pass (23 December 2026).** 215 slot words already carried an era or setting (gas lamps in the past, glow strips in the colony, a television in the present). This pass fills the eras those lists left out (`era_words.sql`): light panels for the future's lamps, cart wheels and solar panels for what frost settles on, a wireless and a screen behind a curtain at night, coal smoke's companions (carbolic soap, car exhaust, hot tar and diesel, warm solar glass), bath water from the roof tanks, and what someone wears (a watch chain, a phone at a pocket's edge, a band glowing at a wrist). One new slot: the clear cold night's sounds, "a door, a dog, {phrase:street-sound}", a bicycle bell or a gate anywhere, a horse's hooves or a cart's wheels in the past, a car door or a far-off motorbike in the present, a delivery drone or a charging post's hum in the future. `TestEveryEraFillsEverySlot` checks that every tagged slot has a word in every setting and climate, and that no word strays out of its era. More era words come with the word batches.
- **Fixed with it:** the word lists that only Go code fills, "ask what's wrong"'s and the glance's, were never registered to load (`wrongIDs`), so in play they fell back to their one Go line each; they load now, and `TestAskingWhatsWrong` checks them.

## Rare finds in big lists (owner, 22 December 2026)

The owner: big lists (bugs, birds, names, plants) shouldn't all come up evenly. Some things should be rarer than others, so a player comes across one now and then and thinks "I've never seen this one before."

- **Three rarities:** common, uncommon and rare. A word list marks them with a `rarity` tag. A common word comes up about six times as often as a rare one, and an uncommon one three times as often (`internal/simulation/rarity.go`). A list with no rarity tags is picked from evenly, as before, so nothing else changes.
- **Plants first** (22 December 2026): the 452 trees, bushes and flowers are about half common, a third uncommon and a sixth rare within each climate, the familiar ones commonest. Every plant from another era is rare.
- **Bugs** already have their own rarity, 1 to 3 ([bug collecting](bug-collecting.md)).
- **The town's animals** (22 December 2026): 28 now, from 4 (the sparrow, squirrel, fox and pigeon, joined by the blackbird, robin, starling, magpie, crow, gull, mouse, rabbit, hedgehog, wren, thrush, jackdaw, duck, bat, frog, toad, swift, owl, badger, heron, woodpecker, kingfisher, hare and weasel). Each has its own round through the day (night animals at night), sounds to be heard by, what it does next, how it leaves and where it lives (`wildlife.sql`). A town has 4 to 9 of them, seeded, and a rare one (the owl, badger, heron, woodpecker, kingfisher, hare and weasel) lives in few towns (`wild-rarity`). The map draws the birds, the duck, the bat, the mouse, the weasel and the badger with pictures of their own.
- **Still to do:** the birdwatching pack's own birds, with the same rarities.
- **Names are the other way round** (owner, 22 December 2026): in town, the names that are usually common in real life are the rare ones, and less usual names are the common ones. So meeting someone with an everyday name is the find. **David is one of the rarest of all**, the owner's joke. Rarity is only how often a name comes up, never anything said about the person. Built 22 December 2026 (`names.sql`, `rarity.go`): about 80 everyday given names are rare, among them ones the list lacked and now has (Michael, Sarah, John, Emma and others), with about 50 familiar international names uncommon; David alone is a fourth step, very rare. Family names likewise: everyday ones such as Smith, Jones, Brown and Murphy rare, about 40 more uncommon. Nobody's name is left out (owner: these names stay in town, just fewer of them). A pack's own name list, or a save's from before, is drawn from evenly as always.

## A Midwest region (owner, 21 December 2026)

The owner, 21 December 2026: "can we have a midwest setting as well as this englishy one we already got?" By the question tool: everything, plus the look of towns, built with the slang step.

- **Region in the new-game menu:** English (today's words) or Midwest, with Surprise me; saved with the town like era and climate. Room for more regions later.
- **Who talks which way (owner, 23 December 2026, by the question tool).** The town owns its places' names, its streets and its money; how someone talks comes from where they grew up, the way slang comes per person (the owner: anyone can swear, by nature, but a dialect comes from one's background). The mix is a new-game choice, both kept: mostly the town's way with a seeded few who grew up in the other region, or an even seeded mix of both. The player picks where they grew up in the new-game menu (the town's region unless they choose the other), so the player can be the incomer, and their own lines follow it.
- **Other regions come from packs (owner, 23 December 2026).** The owner grew up with the Midwest's talk, so the base game writes that one; other regions and dialects are for packs made by people who know them, which others can choose if they like them. So the region tag stays open to a pack's own regions, as settings are, and a pack region brings its own words, place names, streets and money beside the base game's two.
- **Money (owner, 23 December 2026, by the question tool):** a Midwest town counts in dollars; English towns keep the made-up currencies the money plan gives them, and packs can still change either.
- **Built: the region, its places, streets and money (23 December 2026).** The new-game menu has **Region**: English (tea rooms, pavements and mum) or Midwest (diners, sidewalks, mom and "ope"), starting with the seed's pick, and the flag `-region` makes the same pick (`era_climate.go`, `region.go`, `TownSetup.Region`). A Midwest town calls its places by their Midwest names (`regions.sql`, `place_in_region`): a diner and its short-order cook, a grocery store, a bait and tackle shop, a drugstore, a tavern and its bartender, a supper club, a lumberyard, a general store, a coffee shop, and so on; where a setting names a place for its time, the setting's name wins. Its streets are Midwest streets (Main Street, Elm Street, County Road 9; side streets such as Walnut Street, Fairground Road, North Elm Street), and it counts in dollars. Every pack's lists start from the base game's English ones, so a Midwest town swaps those entries for its own and keeps whatever a pack added (`regional`). The word tag `region` is read like `era`, and left open to a pack's own regions. A town from before regions is English. `TestAMidwestTown`, `TestRegionKeepsAPacksOwn`, and the menu's test. Still to come: church suppers and county-fair days, which wait for town moments of their kind, and the farms' corn and soybeans, which wait for the farm step.
- **Built: the look of a Midwest town, in words (23 December 2026).** The evening skyline catches the grain elevator, the water tower or the silos past the edge of town as well as a weathervane or a gable (`{noun:skyline}`), and heavy cloud can be tornado weather: "The sky has gone a strange green. Tornado weather, people call it, and they keep an eye on the west." (`{phrase:heavy-cloud}`; in the present, somebody's radio gives out the weather twice). Words only, as the base game's weather is; the harsh weather pack can do more. A line's words are read back in either spelling, so the mood lines and the journal know a Midwest line (`slotMatcherSpelled`, `spelledTemplate`). `TestTheLookOfAMidwestTown`.
- **Built: "yeah, no" (23 December 2026).** The forms go into the answer lists where what they mean fits what the line says, each tagged `habit` `yeah-no` as well as Midwest (`midwest_words.sql`): "No, yeah, for sure. Let's go." to a walk, "Oh, you betcha.", "Yeah, yeah, for sure. Come on.", "No, yeah, absolutely. See you there.", "Yeah, no, totally. That's settled.", "Yeah, no, it was nothing." to praise, "Yeah, no, yeah. Not a word." to keeping a secret, "Yeah, no, I don't think so. Not today." turning down a job, "Oh, yeah, no. Another day, maybe?" putting off a lesson, "Yeah, no, I hear ya. I'd want their side." to a rumour, "No, yeah, totally. I miss our talks." to family, and "Yeah, no, I s'pose. Not too fast." to a run. Only someone who grew up in the Midwest says them, and only with the habit: seeded 0 to 10, two more if outgoing and two if anxious, said at `yeahNoHabit` (6) or more (`saysYeahNo`, `region.go`); never the player, whose words are their own. On easy, a line with a form in it carries a note of what it means, the table's "Means" column word for word, kept as the catalog list `yeah_no_means` (`yeahNoNote`): "Yeah, no, yeah. Not a word. // Sorry, but yes." `TestYeahNo`.
- **Built: the spelling (23 December 2026).** A Midwest speaker spells the American way and says a few everyday words their own way; narration takes the town's region, so a Midwest town's sky has color in it and its streets have sidewalks (`spelled`, `region.go`). The pairs are the catalog's list `midwest_spelling` in `talk_slots.sql`: -our to -or (color, neighbor, favorite, honor), -ise to -ize (recognize, realize, apologize), -re to -er (center, theater), grey to gray, travelled to traveled, jewelry, pajamas, cozy, toward, and everyday words (mom, sidewalk, fall, cookie, sweater, stroller, stove, railroad, gas, truck, TV, candy, chips, bathroom), with phrases first (car park to parking lot, an autumn to a fall, fizzy drink to soda). Capitals follow. It covers every line from the catalog; lines still written in Go code come with the word batches. No line gives a temperature yet, so Fahrenheit waits for one. `TestMidwestSpelling`.
- **Built: talk by where each person grew up (23 December 2026).** The region tag on a word goes by the speaker: someone says a region's words if they grew up there, wherever they live now, and narration takes the town's (`grewUp`, `region.go`). Two more new-game choices: **How people talk**, mostly the town's way with one in eight (`incomerOutOf`) seeded to have grown up in the other region, or an even seeded mix; and **Where you grew up** (the menu word `upbringing`), the town's region unless the player picks the other, so the player can be the incomer. Both start with the seed's pick, which for the player is the town's own region. A town from before the mix has everyone talking its way. The first Midwest words (`midwest_words.sql`): greetings ("Oh, hey there! How ya doin'?", "Ope, hi! Didn't see ya there."), answers ("You bet.", "Oh, you betcha."), walking remarks ("Ope, watch the curb there."), grumbles ("Oh, for Pete's sake.", "Well. That's different.", "Uff da. That's a mess.") and thanks for a confidence, plus Midwest slang for the fifties and the present; the British slang (mate, chum, smashing, cheers, naff) and two British walking remarks are tagged English. `TestTalkComesFromWhereYouGrewUp`; `TestEveryEraFillsEverySlot` now reads both regions and checks no word strays out of its region.
- **Talk and spelling:** region tags on slot words and whole lines where needed: mom/mum, soda/fizzy drink, "ope", "you bet", "oh for cute"; color/colour, neighbor/neighbour. Plain talk first (see the plain-lines rule): regional flavour, never words a reader can't follow.
- **Places:** place kinds get a Midwest name and, where it differs, a Midwest kind: a diner for a tea room, a grocery store for a greengrocer's, a bait shop for a fishmonger's, a feed store, a hardware store, a VFW-style hall becomes a community hall (no real organisation's name).
- **Money and units:** dollars and cents; Fahrenheit (this settles the open Fahrenheit/Celsius question for Midwest towns: Celsius stays for English ones, or a setting).
- **The look of towns:** grain elevators and silos at the edge, a main street with the diner, church suppers and county-fair days among the town's moments, corn and soybean farms for the farm step, tornado weather (a word-only kind of storm in the base game; the harsh weather pack can do more).
- **Its own word lists (owner, 21 December 2026):** the Midwest gets the same template work as the base game: its own lines are templates, its region words go into the lists (diner talk, "ope", "you bet"), and every list is read filled in every line it fills, in both regions.
- **Checks to add:** every line read in both regions, filled; no English-only word in a Midwest town and the other way about.
- **"Yeah, no" and "no, yeah"** (owner, 22 December 2026: "in the midwest ppl will say 'yeh no yeh' or 'yeh no'... it would be cool if we got it right"). Linguists call these discourse markers, not contradictions. The fullest study is of Australian English (Burridge and Florey, 2002); in the United States they're heard widely and are claimed by the Upper Midwest among other places, so they belong in Midwest towns without being only theirs. How they work, so the game gets them right:
  - **The last word carries the answer; the first one says "I heard you."** "Yeah, no, I can't make it Saturday" is a no, softened: the yeah acknowledges the asker, the no answers. "No, yeah, that's fine" is a yes: the no waves off the worry, the yeah agrees.
  - **"Yeah, no" agrees with something put negatively.** "That wasn't much of a game." "Yeah, no, it really wasn't." The yeah agrees with the speaker, and the no agrees with their no (Anne Curzan, University of Michigan).
  - **"No, yeah" reassures.** "You don't mind?" "No, yeah, it's fine." Also used to say "no, you're right" and turn to a new point.
  - **It brushes off praise.** "That pie was wonderful." "Yeah, no, it was just a box mix."
  - **Chains.** "Yeah, no, yeah": started one way and turned round, or "I hear you, but no, actually yes". The final word still decides, and a chain sounds warm and a little flustered.
  - **Many forms, each with its own meaning** (owner, 22 December 2026: "it has like 20, maybe more, ways of doing it and they mean different things"). Gathered from Midwest guides and talk, which are informal and don't always agree; the owner corrects any that are wrong. Tone (drawn out, quick, a sigh) changes them too, so the game picks a form from what the person means, never the other way round:

    | Said | Means | Said when |
    |---|---|---|
    | No, yeah | Yes | Agreeing, often after a worry or a question put negatively |
    | No, yeah, for sure | Definitely yes | Happy to, no trouble |
    | No, yeah, absolutely | A strong yes | Keen agreement |
    | No, yeah, totally | Yes, I agree completely | Agreeing with an opinion |
    | Yeah, no, for sure | Definitely yes (the "for sure" decides) | Agreeing warmly |
    | Yeah, no, totally | Yes, agreed | Agreeing with what was said |
    | Oh, yeah (drawn out) | Yes, very much | Something obvious or good |
    | You bet / you betcha | Yes, happy to | Being asked a favour, or thanked |
    | Yeah, yeah, for sure | Yes, eagerly | Quick agreement |
    | Yeah, no, yeah | Sorry, but yes | A yes the speaker isn't glad to give |
    | Yeah, no, I s'pose | A reluctant yes | Giving in |
    | Yeah, no | No, softened | Turning something down kindly |
    | Yeah, no, I don't think so | A polite but firm no | Declining an idea |
    | Oh, yeah, no | No, on second thought | Thinking it over, then declining |
    | Yeah... no (with a pause) | A dry no | An idea that's plainly bad |
    | Oh, no, no, no | No, I couldn't (but ask again) | Turning down an offer, food or payment, expecting a second offer |
    | No, yeah, no | Oh no, you're fine | Reassuring someone who apologised or worried |
    | Yeah, no, it's fine | It's fine (and maybe it isn't) | Brushing off a bother, politely |
    | Yeah, no, it really wasn't | Agreed, it wasn't | Agreeing with something put negatively |
    | No, no, yeah | No, you're right | Taking back a doubt, agreeing |
    | Yeah, no, I hear ya | I hear you, but I'm not saying yes | Acknowledging without agreeing |
    | Yeah, no, I know | I know (a little defensive) | Being reminded of something |
    | Yeah, yeah, yeah (drawn out) | I don't believe you, or don't care | Brushing someone off |
    | Ope, yeah, no | Startled, then no | Caught off guard by a request |
    | Yeah, no, it was nothing | Brushing off thanks or praise | Taking a compliment |

  - **The owner checked the table** (22 December 2026): "seems right to me".
  - **On easy, a note says what it means** (owner, 22 December 2026: "it will be funny"): in conversation on easy, a "yeah, no" form carries a // note after it with its meaning from the table, as easy's commands carry theirs ("Yeah, no, yeah. // Sorry, but yes."). Medium and hard leave it to the player. The note is the table's own "Means" column, so the two never drift apart.
  - **In the game:** these go in the Midwest's word lists for answers by what the answer means (the rows above: yes, a strong yes, a reluctant yes, a soft no, a firm no, an offer turned down to be made again, reassuring, agreeing with a negative, hearing without agreeing, brushing off thanks), chosen to fit what the line actually says, so a "yeah, no" never opens a plain yes. Seeded per person: some say it all the time, some never, and outgoing or anxious people more. The same pattern is ready for any other region that wants it.
