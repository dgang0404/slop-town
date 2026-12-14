# Richer words: something worth reading

Status: the owner's request, recorded 14 December 2026. Not designed in detail or built.

## The owner's request

"We need to add to the db. I feel like we don't have that many words. There isn't any part in the game where you get to read something beautiful … we need more seeded noise in the descriptions of things."

## What there is now

- The word database (`internal/storage/lexicon/words.sqlite3`) has 155,467 words from WordNet, but only a few dozen roles draw on them (`choice`: food, furnishings, shops, jobs). WordNet gives words, not sentences, so it can't make anything beautiful by itself.
- There are 1,480 written patterns, and nearly all of them are the plain working lines of play: "You take the crate.", "Nothing comes to mind."
- Places get a fixture or two and a detail on a closer look. Weather, light, season, smells and the feel of a street are mostly missing. Books can be read, but say little.

So the town is accurate, but thin to read.

## The shape

The rule throughout is that hand-written fragments give the beauty and the seed gives the variety. Each fragment has a role and slots that are filled from WordNet roles and the town's own facts (its names, its trades, the season), so the same few hundred fragments give a different town every time.

1. **The day's light and weather.** Each day has seeded weather, and each part of the day its light. A street gets one line when you first step out or look: "Low sun along Teacup Lane, and the smell of the bakery's second batch." It's said once, not every turn, and changes with the hour, the weather and the season.
2. **Places with a feel.** Each business and home gets a seeded character from fragments: the tea room's steamed-up window, the library's ticking radiator, a house that smells of oranges. It's said on first entering, and more is found by looking closer (perception, as now).
3. **Things with a history.** Looking closely at an object gives a seeded detail: a maker's mark, wear on a handle, a name scratched on the base. It's kept with the object, so it's the same next time.
4. **Something to read.** Books, letters, plaques, a poem pinned up at the library, a song sung at the pub. They're composed from verse and prose fragments by the seed, with a book read a passage at a time. Short, and good enough to be worth stopping for. Townsfolk who write (hobbies, letters) write in their own voice.
5. **People in the moment.** How someone looks today (wind-blown, flour on a sleeve, a new scarf once clothes exist), from their day, not at random.
6. **Never the same line twice running.** A character doesn't hear the same descriptive line again within a seeded while. If nothing fresh fits, nothing is said.

## Limits

- **Large towns and screen readers.** Description must not swamp a busy street or slow a screen reader. One descriptive line at a time, at moments that matter: arriving, looking, stopping to read. Waits and crowds stay quiet, as now ([terminal](terminal.md)).
- **Offline.** All of it is in the bundled database. A future AI adapter may propose new fragments, validated and recorded like any other proposal, but the game never needs one.
- **Packs.** A pack adds or replaces fragments for its own world, such as hedge magic's moonlit lanes.
- **No real works.** Nothing quoted from real books, songs or poems.

## Questions for the owner

- **Who writes the fragments?** A first batch is in [richer words: a first batch](richer-words-first-batch.md) for the owner to read and cut. I can write a first batch of several hundred (light, weather, places, objects, a few verse forms) for the owner to read and cut. Or the owner can give a few examples of the tone wanted first.
- **How much verse?** Answered (14 December 2026): both, prose and poetry in good measure.
- **Where in the order?** Answered (14 December 2026): alongside the supply-chain and money work, a piece at a time, starting with the day's weather and light.

## Steps

1. Seeded weather and light, with a line on going out and on `look`.
2. A feel for each business and home.
3. Histories for objects on a closer look.
4. Things to read: plaques, poems and books in passages.
5. People in the moment.

Each step is played in a large town, with a printout read through, both for how it reads and for how much it adds to a busy turn.
