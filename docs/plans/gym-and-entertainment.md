# A gym and a place for an evening out

Status: the owner's idea, recorded 13 December 2026. Films and plays are worked out in detail below ("Watching a film or a play, in detail"). Not built. It sits with the other new places ([clothes and furniture](clothes-and-furniture.md)), after the supply-chain steps the owner has ordered ([supply chains](supply-chains.md)).

## The owner's idea

- **A gym.**
- **A cinema or a theatre**, depending on the era the town was seeded in.

## What the town has now

- The businesses are a list packs can change (`businessKinds` in `internal/simulation/business.go`): a tea room, a bookshop, a greengrocer's, a library and so on.
- The era comes from the town's setting (`internal/simulation/setting.go`). The base game's world lines are all "Present day"; a pack replaces the list to set another world, as hedge magic does. So today the era is chosen by the pack, and the seed picks among that pack's lines.
- Stats grow with practice, a level taking as many sessions as the level ([stats](stats.md)). Strength grows by hauling and kneading; coordination by fine work.

## The shape

- **The gym.** A business like the others, with workers (a trainer, someone on the desk). Anyone can go in during opening hours and train: a session is practice for strength and coordination, by the stats' own rules, so a regular gets stronger slowly and nobody gets strong in a day. Training tires people and makes them hungry ([food and sleep](food-and-sleep.md)). Regulars come to know each other, so it's a place for friendships to start, or not. How keen someone is comes from their nature and the seed; staying away is fine, and the gym is no better than hauling sacks.
- **An evening out.** A cinema in a present-day town; a theatre, music hall or playhouse in an older one; a pack's own in another world (a holo-theatre, a travelling players' barn). Each has its showings, at seeded times and on seeded evenings. Going lifts mood a little, by a seeded amount that differs by person. Going with someone counts as time spent together ([trust earned](narration-engine.md)), and a show is something to talk about afterwards. The titles and what the show was like come from the word database, by the seed, and are never the names of real films or plays.
- **The era decides.** A business kind can say which eras it belongs to. A town only gets businesses that fit its setting's era. The base game, always present day, gets the cinema; a pack set in an older era lists its own kind of theatre. If a pack says nothing, its town gets the base game's places.
- **The same rules for everyone.** Townsfolk train and go out by the same rules, as their routines, hobbies and nature allow ([hobbies and play](hobbies-and-play.md)). The player sees only what their character sees: who's at the gym, who went to the show.
- **Chains.** Both can be a link in a supply chain: the gym's towels from the laundry; the cinema's reels, or the theatre's costumes from the tailor's.

## Questions for the owner

- **Era in the base game.** Answered (14 December 2026): the seed picks the era, present, historical or future, from the catalog's settings, each with its own places and names ([workplaces and the economy](workplaces-and-economy.md)).
- **Paying.** Answered: the owner decided the game needs money ([money](money.md)); tickets and gym sessions are paid for.
- ~~**Shows the player can watch.**~~ Answered (14 December 2026): more involved, its own thing, unfolding as you watch.

## Steps

1. Business kinds that name the eras they fit, and towns that only get what fits their setting.
2. The gym: training as practice for strength and coordination.
3. The cinema (present day) and an older-era theatre in the word list, with seeded showings and a lift to mood.

Each step works in small towns for tests and is played in a large town with a printout read through.

## The owner's answers (14 December 2026)

- **Watching a film or a play:** more involved than a line or two, its own thing, like the sports. You don't play it, but it unfolds as you watch.

## Watching a film or a play, in detail (14 December 2026)

"More involved than a line or two, its own thing, like the sports. You don't play it, but it unfolds as you watch."

### Where the stories come from

- **The narration engine's story shapes.** The plays the narration engine already knows (`plays.go`), and all of Shakespeare's as they come (themes and shapes only, never quoted lines), give each showing its shape:
  - a stranger arrives;
  - lovers kept apart;
  - a rise and fall;
  - mistaken identity;
  - a wrong put right.
  
  So a film and the town's own story are told by the same engine, and a film can echo what has been happening in town.
- **Seeded, never real titles:**
  - each showing has a seeded title, its characters' names and a setting, from word lists by genre and era;
  - the genres by era: a silent comedy or melodrama in the twenties, a western, a romance or a creature feature in the fifties, a thriller or a family film today, a holo-drama in the colony, a players' barn show after the floods, an open-air pageant in the garden town;
  - never a real film's or play's name.
- **The programme as data:**
  - `show_genre` (genre, eras, shapes it uses, mood it leaves);
  - `show_words` (genre, slot, word): the title parts, the stock characters, the places;
  - a pack adds genres.

### At the showing

- **Getting in:**
  - a ticket at the door or booth, paid for ([money](money.md));
  - the showings are on seeded evenings and matinées, by the place's hours and the week ([town calendar](town-calendar.md));
  - the programme changes each week, and the paper lists it ([town news](town-news.md)).
- **It unfolds as you watch:**
  - a showing is four to six scenes over its running time (a film about an hour and a half, a play longer with an interval);
  - each scene is one to three sentences told at its moment, between which the time passes as a wait would, so the town goes on outside;
  - you can watch, whisper to whoever you came with, eat what you brought, doze if tired, or leave.
- **Each scene is a beat of its shape:** the arrival, the first meeting, the trouble, the turn, the end. It's told in richer words, by genre.
- **People react, and you see it:**
  - those around you laugh, gasp, cry or fidget by their nature and mood;
  - a seeded scene moves someone more, because it's close to their own life (a lost love, a death);
  - so you learn something about the people you came with.
- **The interval** (in a play): people stretch, talk, buy something, and the talk is about the show so far.
- **Afterwards:**
  - the show is something everyone who went has seen: they can talk about it, agree or not, and it's remembered;
  - mood is lifted, or a sad film leaves someone thoughtful, by a seeded amount per person;
  - going together counts as time spent together, and a courtship can turn on a night out.
- **Let my character play** applies: "watch it through" tells the whole show in three lines, for a quick evening ([pastimes](pastimes.md)).
- **In the web view and the terminal:** no game window. It's the story's words, scene by scene, as anything else is.

### Opera (owner, 27 December 2026)

The owner asked for opera as entertainment. It's a kind of showing at the theatre or the music hall, by the same rules as a play:

- **Where and when:** in a town with a theatre or music hall, in the settings it fits, on some of the evenings its programme has.
- **Told as it's sung:** scene by scene from the same story shapes, with an interval. What's told is who sings, how it sounds and what's happening between them, never a real opera's words or title.
- **The singers are from the town:** people who sing as a job or a hobby. How each song goes is a check on their practice at it, so a night can be a triumph or a trial.
- **The house:** some love it, some are there for whoever they came with, and some nod off, by their nature. It's talked about afterwards as any show is.
- **Music:** none until the arts pack, whose public-domain sheet music can then play under it ([mods](mods.md)).

### The people of the place

- The cinema has an usher, someone in the booth or at the projector, and someone selling sweets.
- The theatre has players, a stage manager and a box office. The players are townsfolk with an acting hobby or job, so you may see someone you know on the stage. Their skill shows in how the play goes.
- An evening's takings and its crowd follow the town: a wet evening brings more, a town day fewer.

### Townsfolk go too

Townsfolk go to shows by nature, by having someone to go with, by what's on (genres they like, seeded), and by money. A showing has an audience the player can see, and people talk in town about what they saw.

### Steps

1. **Places by era:** the cinema, theatre, music hall or barn as street businesses with roles and settings (see [workplaces](workplaces-and-economy.md)).
2. **The programme:** genres, seeded titles and showings by week, from story shapes.
   - Test: every setting gets showings that fit its era, titles never repeat within a season, and no title matches a list of real ones kept in the test.
3. **Watching:** scenes over time, reactions, whispering, leaving.
   - Test: a showing takes its running time; each scene is told once; reactions differ by nature; the same seed gives the same show.
4. **Opera,** once plays can be watched: singers from the town, and how the night goes by their singing.
5. **Afterwards:** the talk, the memory, the mood, the time together.
   - Test: those who went can talk about it and those who didn't can't, except by hearsay.
6. **Townsfolk audiences, and the players on stage.**

### The gym, briefly (unchanged)

As above, in "The shape": training is practice for strength and coordination at a seeded pace, it tires people and makes them hungry, and the regulars come to know each other.
