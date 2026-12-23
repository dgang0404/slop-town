# Mods: directions from the owner

Status: recorded 30 November 2026 from the owner's description. The content loader is built (see “How a mod reaches the game”); the example mods aren't yet. Each mod would get its own plan before any code. It builds on the existing boundary between the base game and community mods ([Phase 6](phase-6.md#base-game-food-and-community-realism-mods)) and on the [content pack manifests](../content-packs.md).

## The base game and mods

The base game is the whimsical, wholesome version, Wholesome Whimsy. Mods change what the town is made of and which stories it can tell, using the same rules for the player and residents. The owner wants the project to ship a few mods as examples, and wants them to be good mods in their own right, not just demonstrations.

Mods should be able to manipulate the base game's procedural lists. The first such list is the reasons a player on super hard is down on their luck and staying in someone's basement. A mod adds its own reasons to those by default, and can change or replace the base ones as an option, so its town has a story that fits it.

## Example mods

### A grown-up mod

A town where drugs are part of how it's built. It is not the base game's whimsical, wholesome version.

- **Drinking.** Drinking brings social benefits and good, funny lines, but a character can develop alcoholism. The owner added detail on 30 November 2026:
  - **Changes to levels.** A drink changes a character's levels, such as charm, intellect, strength and how outgoing they are.
  - **A roll against.** Each change has a small, seeded chance to go the other way: a drink usually loosens someone up, but now and then it makes them withdrawn instead.
  - **Lines with results.** A drink also opens different funny lines, and different lines lead to different results.
  - **The narrator too.** The mod brings its own narration as well as its rules, so the terminal tells its moments in its own voice.
- **Other drugs.** A character could become addicted to cocaine or to party drugs such as MDMA.
- **Sex.** Intimacy between consenting adult characters, built on the relationship system that already exists: one-way affection and trust, and how they grow and fade (owner decision, 30 November 2026).
- **Hard luck.** Its basement reasons can draw on these themes.
- **Same rules.** Residents and the player are affected the same way.
- **The owner's answers (15 December 2026):**
  - **Intimacy has a setting** (owner, 15 December 2026), changeable in play like the other in-game settings:
    - **Fade to black,** the default: it happens and matters (feelings, the relationship, talk), but the words cut away.
    - **Explicit (XXX):** switched on in the pack's settings; fully described adults-only text.
    
    Either way it's between consenting adult characters only, and the pack is a separate download with the age warning ([adult packs](#adult-packs-are-a-separate-download-owner-decision-14-december-2026)).
  - **Polyamory and ethical non-monogamy are part of the pack** (owner, 18 December 2026). The base game keeps casual dating and exclusive couples. Consent rules hold for everyone involved.
  - **How it works** (owner, 18 December 2026: both an open agreement and a household). Two grown-ups already seeing each other can agree, out loud, that each may see others, and whether they tell each other. A no leaves things as they were. Silence is not a yes. A date inside that agreement is not cheating. A date kept secret, or with someone the agreement ruled out, is cheating, and comes out the ways the base game already finds affairs out. A household of three or more is a further step: everyone who would live there says yes, and dating someone outside the household is cheating unless the household agreed otherwise. Nobody joins by a roll. Jealousy still happens. It can lead to talking, slowing down, changing the agreement, or ending it. A leaning colours how someone asks or sulks, and never overrides a no. Who wants this is seeded, the same for the player and townsfolk. Someone who only wants exclusivity is not pressed. Only grown-ups, never relatives.
  - **Intimacy goes deep, with choices as it happens** (owner, 15 December 2026). Since this is a mod anyway, dating and intimacy go deep: the pack adds to the base game's dates and relationships ([relationships](relationships.md)), and intimacy itself is played, not skipped.
    - **A scene of choices,** like a conversation: the pace, what you say, what you'd like, checking in with your partner, slowing down or stopping. In the explicit setting the choices and the text are explicit. In fade to black there are fewer, gentler choices ("stay the night", "take it slow"), and the scene cuts away.
    - **It goes different ways.** Your partner answers by their nature, mood, attraction, how much they like and trust you, and how the night has gone, with seeded rolls. It can be tender, passionate, awkward, funny, or fall flat. Either of you can stop at any time, and stopping is always respected.
    - **Your choices fit your character,** as swearing does in the expletives pack: a shy character gets fewer bold lines and a bold one fewer timid ones.
    - **Afterwards** it matters: closer, embarrassed, regretful or wanting more, on both sides. It changes the relationship and what each remembers and tells, and it's never shown as a score.
    - **Townsfolk** have intimate lives of their own by the same rules, always off screen. Only scenes the player is in are shown.
    - **Shadow sides** (owner, 16 December 2026): the intimate scenes read each person's shadow sides from the base game ([relationships](relationships.md#shadow-sides-in-love-and-intimacy-owner-16-december-2026)), so a Controller, a Criticizer or a Drama Queen is the same person in bed as out of it. They colour the scene, never consent.
    - **Hard limits, in every setting:** adult characters only, never a child or anyone the game marks as young; consent throughout, with a no always ending it; nothing non-consensual. The words come from the pack's own catalog, never the base game's.
  - **The base game has mild drink.** The base pub or inn serves drinks that loosen people up a little (a touch more outgoing, a merry line), never drunk and never addicted. This pack adds drunkenness, hangovers and addiction.
  - **Built, 18 December 2026.** A pint or bottle of ale loosens the drinker for a seeded 45 to 90 minutes: one step more outgoing, and the line "You feel a little lighter." A second drink renews the while and adds no further step. Tea and coffee do nothing of the kind. Nobody gets drunk, and nobody becomes addicted. The same for the player and the townsfolk. Played in the town on seed 8: at noon the player went into the pub, bought a pint of ale and drank it, and the merry line followed. The save kept the loosening. A wait at the pub did not catch a townsperson buying a drink; the tests loosen a townsperson by the same rule. Build, vet and the short tests passed for simulation and the lexicon.
  - **Built, 18 December 2026: a private evening.** The rules sit in the base game behind the `close-company` theme, with plain words only. The pack lives in the adult repository. Two grown-ups who are drawn to each other, and already partners, dating, or both willing, can ask to stay when they are alone. A no ends it, and is not asked again that day. A stop ends it at once, with no roll. A child, a relative, anyone too far gone to choose, and anyone with someone else within earshot is left out. The telling cuts away unless the player types `scenes full`. Afterwards both feel it, and nothing is shown as a score. Townsfolk follow the same rules, off screen. Played in a village on seed 7: the age question came first, `scenes` said evenings cut away, and talk with Nora Abebe and Pablo Reyes offered no private evening while they were not alone and not yet tied. A full evening was not reached in that sitting; the tests play one for the player and for townsfolk. The full-scene lines are not written yet. Build, vet and the short tests passed for simulation, content, packcheck and the terminal. `packcheck` accepted the pack, and `-release` refused it.
  - **Built, 18 December 2026: open agreements and households.** Two grown-ups already seeing each other can agree, out loud, that each may see others. Who wants this is seeded. Someone who wants exclusivity is not pressed, and says no. A no leaves things as they were. A date inside the agreement is not kept secret. A date kept secret, or with someone the agreement ruled out, is still cheating, and jealousy can still follow. A household of three or more grown-ups can form only after everyone who lives there has agreed; nobody joins by a roll. Dating someone outside the household is cheating unless the household agreed otherwise. The same for the player and the townsfolk. A new village on seed 7 started with the pack. The tests cover agreement, refusal, a ruled-out date, a household of three, and townsfolk asking. Build, vet and the short tests passed for simulation, content, packcheck and the terminal.
  - **Built, 18 December 2026: heavy drink, hangovers and doses.** With the pack, enough ale in one day, a seeded 3 to 5, leaves a grown-up heavy. Now and then a drink goes the other way. Someone heavy cannot choose, so a private evening is not offered. The next morning brings a hangover until evening. The pack adds two doses as activities, and a habit that grows until the same activity puts it right. Work, games and talk feel the shared body check. A child is left out. The same for the player and the townsfolk. Rest does not start any of this. Played in the town on seed 8: at noon the player bought and drank three pints, the pub's stock that day, and the save counted them. The seeded limit for that player was higher, so the heavy line did not come; the tests reach it. `activity powder` started a dose. A town stacked with the expletives pack, hedge magic and the murder mystery started, and the powder activity worked there too; that stack had no pub. `packcheck` accepted the pack, and `-release` refused it. Build, vet and the short tests passed for simulation, content, packcheck, storage and the terminal.
- **Sub-packs of the grown-up pack** (owner, 15 December 2026). The adult content splits into smaller packs that sit on top of it, so a player ticks only what they want. Each needs the grown-up pack (packcheck refuses one without it), is marked adult, and comes in the same separate download behind the age warning.
  - **Kink.** BDSM and other kinks as kinds of intimacy, played as the same scene of choices. Two characters agree beforehand what they're up for and what's off limits. In the scene they check in, a safeword stops it at once, and there's care afterwards. Whether a character is drawn to it, and to which kinds, is seeded and fits their nature, never assumed. Other sexual interests can come as sub-packs of their own in the same way.
  - **Built, 18 December 2026: agreed play.** The rules sit in the base game behind the `agreed-play` theme, with plain words only. The pack lives in the adult repository, needs the grown-up pack, and is linked into `mods/`. Two grown-ups who share a seeded liking can agree what they are up for. A no leaves things as they were, and is not asked again that day. A kind one of them ruled out is not agreed. In a private evening a safeword ends it at once, with no roll. Care follows, including after a stop. A child, a relative, and anyone too far gone to choose is left out. The same for the player and the townsfolk, off screen. A village on seed 7 started with the grown-up pack and this one. An agreement was not reached in that sitting; the tests agree, refuse, stop on a safeword, and leave a child out. `packcheck` accepted the pack when the grown-up pack was there, refused it when that pack was missing, and `-release` refused it. Build, vet and the short tests passed for simulation, content, packcheck and the terminal.
  - **Burlesque and cabaret.** Shows on a stage: performers with acts, an audience, regulars, nights that go well or badly. A townsperson can take it up as a job or a pastime, and so can the player. It follows the intimacy setting: suggestive with fade to black, explicit with XXX.
  - **Built, 18 December 2026: a stage show.** The rules sit in the base game behind the `stage-show` theme, with plain words only. The pack lives in the adult repository, needs the grown-up pack, and is linked into `mods/`. A grown-up can perform with `activity show`. Who wants to is seeded. The night goes well or badly by a check, and the line follows. The telling cuts away unless the player types `scenes full`. Being on the stage is not consent to a private evening. A child is left out. The same for the player and the townsfolk. Played in a village on seed 7: in the evening the player started the show, and the line said it went well. A dedicated stage, regulars, and a show as a job were added on 19 December (below). `packcheck` accepted the pack, and `-release` refused it. Build, vet and the short tests passed for simulation, content, packcheck and the terminal.
  - **Clubs and inns.** Grown-up places to go, fitting the setting: a cabaret club, a members' club, an inn with rooms upstairs. They're places like any others, with keepers, staff, hours, regulars and a table, and townsfolk choose them for an evening by their nature and needs.
  - **Built, 18 December 2026: night places.** The rules sit in the base game behind the `night-places` theme. The pack lives in the adult repository, needs the grown-up pack, and is linked into `mods/`. It can add a cabaret, a club and an inn, each with a keeper and hours. A grown-up whose nature wants an evening out may choose one. Someone in the middle of a game is left at the table. Being there is not consent to a private evening. A child is left out. The same for the player and the townsfolk. Played in a large town on seed 5: at noon the player went into the inn, and four people were there. Rooms upstairs and regulars were added on 19 December (below). A long wait on that seed had stopped with a poker stake error when a player was sent away from the table; leaving a game alone fixed that sitting. `packcheck` accepted the pack, and `-release` refused it. Build, vet and the short tests passed for simulation, content, packcheck and the terminal.
  - **Built, 19 December 2026: the stage, regulars and rooms upstairs.** The show now has a place. One of the town's night places (a cabaret, music hall, club, inn or pub) has a stage, and one of its helpers is the performer. They give the show once an evening, from six. Someone else whose nature wants it can give it instead, and so can the player, at the stage. Whoever is on the floor sees it, and a good one pleases them. A grown-up who goes out of an evening mostly keeps to one place, and a couple go together. An inn has three rooms upstairs. `activity room` takes one until the morning, for a seeded price paid to the inn. Only the people who work there and the night's guests may go up. `go up` walks there and `sleep` uses the room's bed. Whoever has a room can ask someone up. That ask has its own answer: a no is a no for the night, and a yes agrees only to going up.
    - **Played.** Town, seeds 2 and 5, with the burlesque pack: watched the host's show on each, once badly and once well, and gave the player's own show on each. Large town, seed 5, with all five packs: took a room at the inn for 13, was refused a second one, went up, slept and woke there. Two whole days of long waits on that seed ended with no poker stake error. Four towns left to themselves for eight days gave a show on 27 of 32 evenings, and nobody took a room. A test sets a couple down at an inn with a room already taken and watches one ask and the two go up.
    - **The rest reached by play.** A scripted player courting one person in villages for up to 28 days reached a private evening on day 11 (seed 26), day 13 (seed 15) and day 18 (seed 18), agreed play on day 9 (seed 26), and an open agreement on day 11 (seed 15). Seeds 6, 7, 14, 25, 31 and 34 reached none of them in that time. Courtship is slow there, and its pace was left alone.
    - **Faults found and fixed.** A pack activity by a townsperson had no effect: no dose, no show. The player's no to agreed play and their stop were filed under the first day, so either could be asked again that night. A no to an open agreement could be asked again at once. Grandparents, aunts, uncles and cousins were not counted as relatives. Evenings could be asked for over breakfast, and over and over. The player wasn't told how one ended.
    - **The expletives pack** now has 165 words, with lists for the historical, present and future eras. A sample of each was read through. Words that made broken sentences are gone.
    - **Checks, 19 December 2026.** Build, vet (also for Windows and macOS) and the short tests of every package passed, and the word catalog matched its SQL. `packcheck` accepted all five packs. The full check and the printouts were not run, and no real screen reader was tried.
    - **Still open:** the full-scene lines (`close-full-ask`, `close-full-back`, `show-full`) need the owner's words. The brawler's pack waits for step 17, and the hard-life pack for steps 11 and 14.
  - **Follow-ups for intimacy, and conversation loops** (owner, 21 December 2026: "all of the 18+ intimacy stuff needs follow up too … might have to go more than 3 lines deep, maybe we can set up conversational loops"). Every intimate moment in the grown-up pack and its sub-packs gets follow-ups, or it won't make sense:
    - **Loops, not fixed threads.** The base game's threads ([follow-ups](follow-ups.md), part 4) go four lines and end. An intimate evening's talk is a loop instead: each turn is a line and an answer, and after it the talk goes round again (go on, check in, slow down, change the subject) until one of them ends it or a no stops it. Each turn is chosen from what was just said, the two people's natures, moods and shadow sides, and how the evening is going, so it can run as long as it feels right and never repeats a line in one loop. The words keep a thread's keep, so it holds together.
    - **Afterwards, the same night:** care and talk before sleep, warm or awkward by how it went.
    - **The next morning:** waking together or apart, what each says, embarrassed, glad, regretful or wanting more, by the same rolls as the rest.
    - **Later days:** the two bring it up between themselves, alone, as threads come back ("About the other night…"), and it changes how they greet each other, sit together and talk in company. It's private: a townsperson tells others only by their own nature and the pack's gossip rules, never the game on its own.
    - **Agreements kept or broken:** an open agreement, an agreed limit, a "we'll see" comes back on later days, kept, renegotiated or broken, with what follows.
    - **Built as:** the loop is a base-game mechanism (rules in `internal/simulation`, plain words only, behind the pack's themes as now); every word is the pack's own, in the adult repository, by the intimacy setting (fade to black by default, explicit only when switched on). The hard limits below hold in every turn of every loop.
  - **The original rules of consent hold in every sub-pack:** adult characters only, never a child or anyone the game marks as young; consent throughout, agreed beforehand where the activity calls for it; a no or a safeword always ends it; nothing non-consensual, ever. A performer isn't fair game because they're on stage, and a punter at a club isn't consenting to anything by being there. Townsfolk follow the same rules as the player, off screen.

As the Phase 6 boundary already says for realistic death and intimacy, this content belongs only in an optional mod, never in the base game.

### A murder mystery mod

The first example mod (owner decision, 30 November 2026): a classic whodunit. Someone in town is found dead, and the player works out who did it, where and with what, from what residents saw, heard and passed on. It plays to what Slop Town already does: notebooks, witnesses, rumors, lies found out by checking with witnesses, and trust. Its suspects, rooms and weapons are its own. Character death is mod-only content, as the Phase 6 boundary says, which is another reason this is a mod.

### A magical mod

A town with magic in it. A player on super hard needs a magical reason to be staying in someone's basement, and the mod supplies those reasons in place of the base game's.

*Started 2 December 2026 as [hedge magic](../../content/hedge-magic/README.md), a pack of words and lists only: magical basement reasons in place of the base ones, its own street names, names added to the base lists, an apothecary and a charm shop, two keepsakes, a hope to learn the old charms, lines from The Tempest and A Midsummer Night's Dream, and A Midsummer Night's Dream as a story shape. Magic that does something needs rules, and a plan of its own first.*

### A hunting and fishing pack

The owner asked for a hunting and fishing pack on 14 December 2026, then settled on fishing and trapping. It's a pack, not the base game. Not designed in detail or built.
- **Places.** Woods, a river, a lake or the shore at the edge of town, drawn by the seed like the rest of the town, and fitting its era.
- **Skills.** Fishing and trapping are skills that grow with practice, like the hobbies' games ([hobbies and play](hobbies-and-play.md)). Patience, perception and coordination help; how keen someone is comes from their nature.
- **A supply chain.** The catch goes through three links like any other good ([supply chains](supply-chains.md)): the angler or trapper, a carrier, then the fishmonger, the butcher's or the inn's kitchen. Food from it joins [food and sleep](food-and-sleep.md), and is bought and sold with [money](money.md).
- **Seasons and luck.** What's about comes from the season, the weather and the seed. A day can come home with nothing.
- **Tackle and kit.** Rods, nets, bait and the like, bought from a shop the pack brings, and worn out with use.
- **The law.** Licences, seasons and places that are off limits, kept by the town's law ([law and combat](law-and-combat.md)); poaching is a crime with or without a witness.
- **Same rules for everyone.** Townsfolk fish and trap by their nature and the seed, and tell of the one that got away.

Owner's answers (14 December 2026): **fishing and trapping only**, no hunting with weapons; and it comes **after the other packs** in the order below.

**Changed later the same day (owner, 14 December 2026):** hunting is back in the pack. "The fishing should have tons of salt and freshwater fish that could be seeded from. There could probably be like 20 ungulates from the seed you can hunt. This can be in the mini game window." So it's again a hunting and fishing pack, still not the base game.

- **Fish, lots of them, from open lists:**
  - a large list of real freshwater and saltwater species, with their scientific names, the waters they live in (river, lake, pond, estuary, shore, open sea), size range, seasons and a short fact;
  - drawn from open sources: Wikidata (CC0) and GBIF (CC0 and CC BY), never from sources marked NC ([decision 0004](../decisions/0004-free-and-open-content.md)), with each entry's source recorded, as for the bug pack ([bug collecting](bug-collecting.md));
  - each town's waters get a seeded few dozen that fit its climate and setting;
  - **every town has both a saltwater and a freshwater place to fish** (owner, 15 December 2026), so the whole list can be used:
    - the freshwater one is a river, a lake, a pond or a canal;
    - the saltwater one is the sea off a quay or beach, an estuary, a tidal inlet or, inland, a salt lake or salt marsh;
    - which ones, and where, is the seed's pick, fitting the town's shape ([town shapes](big-town.md)) and [why nobody leaves](procedural-towns.md).
- **About twenty ungulates to hunt, from the seed:**
  - from a longer list of real hoofed animals (deer of several kinds, elk, moose, wild boar, wild goats and sheep, chamois, ibex and others), each with its scientific name, habitat, size, seasons and habits, from the same open sources;
  - the seed picks around twenty that fit the town's land and climate (woods, hills, moor, mountains), some common, some rare;
  - the colony and other future settings have their own made-up beasts from the pack's own lists.
- **In the game window,** like the card games ([pastimes](pastimes.md)), each a simple game that's easy to follow by ear:
  - **Fishing:** cast, wait and listen for a bite, strike on the cue, then reel in and give line by turns as the fish pulls. The window shows the water, the line's tension and what's landed.
  - **Stalking:** move toward the animal with the wind in your face, stop when it lifts its head, and choose when to take the shot. The window shows the ground, the wind and how wary the animal is.
  - Every cue is also a line of words, so both work with a screen reader and two keys.
  - **"Let my character play"** works here as everywhere: a roll on the character's skill, patience, perception and coordination, and no window.
- **Same rules as before:** seasons and licences kept by the law, a day that can come home empty, the catch going through a supply chain to the fishmonger, the game dealer or the inn, and townsfolk who fish and hunt by their nature. The base game's coop eggs stay the base game's meat ([food](food-and-sleep.md)); this pack adds game and fish only when it's on.

### A harsh weather pack

Owner request, 14 December 2026. The base game's weather is for looking at: it colours the day's words and nothing more ([richer words](richer-words.md)). A harsh weather pack makes it matter. Not designed in detail or built.
- **Harder weather.** Storms, blizzards, heatwaves, floods and droughts join the seeded weather, with longer spells and seasons that bite, fitting the town's era and setting.
- **It reaches people.** Cold and wet tire people sooner and can make them ill; heat makes them thirsty and slow. Warm clothes, shelter and a fire help ([clothes and furniture](clothes-and-furniture.md)). Told as states, never numbers.
- **It reaches the town.** Snow and floods hold up deliveries and close streets, so supply chains break more often ([supply chains](supply-chains.md)); crops fail in a drought ([farming](supply-chains.md)); the hospital fills ([the hospital](council-and-care.md)).
- **People prepare.** Townsfolk read the sky, lay in stores and check on each other by their nature and the seed, the same as the player can.
- **Same rules for everyone**, and nobody is spared by being the player.
- **Danger, by difficulty** (owner, 15 December 2026), as with house fire: people get ill or hurt on any difficulty, and on hard and above someone caught out in the cold, the heat or a flood can die, with grief and a funeral.

### An arts pack

Owner request, 14 December 2026. Not designed in detail or built. **On by default** (owner, 14 December 2026): a new game starts with it ticked, and the player unticks it to play without. The other packs start unticked.
- **Old works, free to share.** Writing, poems and sheet music old enough to be in the public domain, so the town can hold good writing for real. Townsfolk own, read, quote and lend them; the library and bookshop stock them; a passage can be read in the game ([richer words](richer-words.md), step 4). Every work is checked as public domain where the game is released, with its source recorded, before it goes in.
- **Music you can hear.** Public-domain sheet music as MIDI files, played by an instrument, a gramophone or a record player in the town. The terminal plays them through a small built-in synthesizer, or the computer's own player if it has one; with no sound, the game says what's playing. To be tried before it's promised: no new paid dependency, and it must still run offline.
- **Playing it yourself** (owner idea, 14 December 2026). Anyone can learn an instrument, as the music hobby already lets them practise. With the pack, a piece played is heard as its MIDI, changed by how well the player plays it: the music skill and the stats that fit (coordination for the fingers, perception for the ear) and the seed. A beginner's version has wrong notes, dropped notes, an unsteady beat and stops and starts; a good player's is clean and in time, and a fine one adds feeling (louder and softer, a little give in the beat). How it went is also told in words, for a screen reader or no sound. Townsfolk play the same way: a neighbour practising through the wall gets better over the weeks, and a performance at the pub sounds as good as the player is ([hobbies and play](hobbies-and-play.md)).
- **The player's own things: an 18+ add-on** (owner, 22 December 2026: the arts pack "is 18+ cuz u can upload an asset"; split so the rest stays for everyone). Adding your own pictures and sound files is its own small pack, **"Your own art"**, adults only: a separate download behind the age warning ([adult packs](#adult-packs-are-a-separate-download-owner-decision-14-december-2026)), needing the arts pack, and in no shipped bundle but *Grown-ups only*. With it, the player adds pictures and sound files (.png, .jpg, .wav) to a pack folder, and they appear in the town as paintings, photographs, records, tapes or CDs, fitting the era. Each needs a few words written by the player, so a screen reader can say what the picture shows. The game never sends them anywhere, and on a server they go only where 18+ payloads may ([multiplayer](multiplayer.md)). The arts pack itself, the old works, the music and playing it, stays for everyone and ticked by default.
- **Same rules.** Townsfolk hang pictures, play records and have favourite pieces by their nature and the seed.

### A faith and spirit pack

Owner request, 14 December 2026: a religion, spiritual and "woo-woo" pack. Not designed in detail or built.
- **One faith or several, by the town's size.** A small town has one; a big town can have several side by side, each with its own place of worship, gatherings and calendar of days, and townsfolk who belong, drift, doubt or belong to none.
- **Free to use.** The faiths are made for the game from seeded parts (names, beliefs, rites, sayings, holy days, buildings fitting the era), so nothing belongs to anyone and no real faith is mocked or misrepresented. Old public-domain texts of wisdom and verse can be read in them, checked like the arts pack's works.
- **The woo-woo.** Fortune tellers, cards read for luck, star signs, lucky charms, ghost stories, a medium in the back room: believed by some townsfolk, scoffed at by others, by their nature and the seed. It never changes the simulation's rules (the casino's luck stays the seeded item).
- **People.** Belief is part of a person: it shapes what they do on a holy day, who they get on with and what comforts them in hard times, and it can change. Same rules for the player, who can join, visit, ask or stay away.
- **Kind by default.** Faiths get on and help the town (the shelter, the hospital); harder edges belong in other packs.

The owner's answer (14 December 2026): **real faiths**. So:
- **Real faiths, told respectfully.** The town's faiths are drawn by the seed from real ones that fit its era and setting, one in a small town and several in a big one. They're shown as their own people would recognise them: places of worship, gatherings, holy days, kindness and ordinary doubt. Nothing mocks a faith, and no faith is shown as right or wrong.
- **Their texts, from the public domain.** Passages are taken only from translations old enough to be free to share (for example, old English translations of scripture and sacred verse), each checked and its source recorded, like the arts pack's works.
- **Kept light on doctrine.** People's beliefs show in what they do and say, not in the game explaining a religion. A pack can be corrected by people of that faith, and each faith's words live in its own list so they can be.
- **Invented faiths as well, possibly.** The game could also make up a faith from seeded parts (names, beliefs, rites, sayings and holy days), as it makes up streets and people. It can do this, but it's harder to make one read as real, so it's an option for later, alongside the real ones.

### A health pack

Owner request, 14 December 2026: illnesses, physical and mental, with treatment, in a pack, not the base game. Not designed in detail or built.
- **Illnesses as states.** Short ones (a cold, a stomach bug) and long ones (a heart condition, cancer), and mental ones (insomnia, low mood, anxiety), drawn by the seed and by how someone lives: sleep, food, worry and age. Told as states and in how people seem, never as numbers. A pack, so the base game keeps only its light ailments (hungry, tired).
- **Getting help.** The doctor's surgery, the pharmacy and the hospital ([the hospital](council-and-care.md)) treat them: a visit, a diagnosis that can take more than one, medicine from the pharmacy by a supply chain, rest, a stay in hospital, or talking to someone for the mind. Treatment takes seeded time and mostly helps; some illnesses come back or can't be cured, only eased.
- **People around them.** Friends and family notice, visit, worry and help; townsfolk talk about who's poorly. An illness changes what someone can do for a while: work, hobbies, sleep.
- **Treated with care.** Written plainly and kindly, without making illness a joke or a puzzle to win. Serious illness and death only where the town allows death (the mystery pack's rule).
- **Same rules for everyone.** The player can fall ill and get treatment as townsfolk do.
- **Death in the health pack** (owner, 15 December 2026). The base game keeps death out. With this pack, people can die of illness or old age, mostly the old, and now and then someone young. The town grieves by the weighed rules in [relationships](relationships.md), and the funeral and calling on the bereaved follow as they do for the mystery's deaths.

### A schooling pack

Owner request, 14 December 2026: "NPCs and the player should have school learning, from high school all the way to a doctorate (PhD). For 18+ you've got to be in college for a while. This could be a way players can learn facts. This will be a mod/pack." Not designed in detail or built.
- **The ladder:** school for the young (the base game's school already teaches the children: [town calendar](town-calendar.md)), then a high school or its era's equivalent, then for grown-ups a college or university, by era and setting (a technical college, a mechanics' institute, a night school, the colony's training deck): a certificate, a diploma, a bachelor's degree, a master's, a doctorate. A seeded list of subjects fitting the era, with seeded course names.
- **It takes time:** terms and years on the town calendar, with lectures, classes, study, coursework and exams. A degree is years of play, so it's a long goal, and it can be part-time beside a job. Exams are passed by study and skill, never by a fixed number, and can be failed and retaken.
- **Learning facts:** classes and books teach real, openly licensed facts the player reads and can be asked about (a short question a teacher sets, answered from the menu), from public-domain textbooks and open sources ([free and open content](../decisions/0004-free-and-open-content.md)). Facts learned show in the journal, and can be talked about with others who studied the same.
- **What it does:** study raises a skill or intelligence a little at a time ([stats](stats.md)); a qualification opens jobs that ask for it (a doctor, a teacher, a lawyer, an engineer) ([workplaces](workplaces-and-economy.md)), and teaching jobs at the college; a doctorate can mean a title people use ("Dr."). Fees or grants, by the town's money rules ([money](money.md)): in the socialist base town, free.
- **People:** classmates become friends or rivals, tutors become [mentors](mentors.md), a study group meets in the library; social energy and mood rise and fall with term time and exams like any work.
- **Same rules for everyone:** townsfolk go to college by their nature, the seed and their age; some finish, some leave, some go back later. The player can enrol at any age past school, as anyone can.
- **Works with other packs** through shared systems (skills, the calendar, books), never directly: the arts pack's books on the reading list, the health pack's medicine degree for its doctors.

### A birdwatching pack

Owner request, 14 December 2026: "We should have a bird watching mod/pack! We could find free birds and learn about different birds. The birds you get are based on the town's region or climate." Not designed in detail or built.
- **The town's own birds:** a seeded handful drawn from a long list in the word database, picked by the town's region and climate (a coast, a valley, a cold north, a warm south, an island, the colony's own fauna in a far-future setting) and by season. Real, ordinary birds, each with its common and scientific name and a few seeded details (plumage, call, where it perches, when it's about), as [bug collecting](bug-collecting.md) does for creatures.
- **Watching, not catching:** you spot birds with patience and perception, better with field glasses, at dawn and in quiet places. Each sighting goes in a bird list in your notebook, with where and when. Some birds are common, some rare, some only pass through in spring or autumn.
- **Learning about them:** a field guide and the bird list teach real, openly licensed facts (what they eat, where they nest, how they sound), from public-domain and open sources ([free and open content](../decisions/0004-free-and-open-content.md)). Calls are made by the [sound](sound.md) synthesizer, so you can learn a bird by ear.
- **People:** townsfolk birdwatch too, by their nature; a keen birder can be a [mentor](mentors.md); sightings are talked about and can be doubted ("a hoopoe, here?").
- **Works with other packs** through shared systems: the harsh weather pack's storms blow in strays, the arts pack's sketchbook holds bird drawings, the hunting and fishing pack shares the region's wildlife list.

### A reptiles and amphibians pack

Owner request, 17 December 2026: "we could add reptiles and amphibians as well … I'm thinking it will work kinda like fishing and kinda like bug collecting and kinda like bird watching." A pack, not the base game; one seeded townsperson gives the task that starts it (the owner's answers, the same day). Not designed in detail or built.
- **The town's own creatures:** frogs, toads, newts, salamanders, lizards, snakes, tortoises and turtles, a seeded handful drawn from a long list in the word database by the town's region and climate, as the birdwatching pack's birds are. Real species with their common and scientific names and facts from open sources ([free and open content](../decisions/0004-free-and-open-content.md)), each with a few seeded details (markings, size, where it's found, when it's about). Where it lives follows the town: by the river, in ponds and gardens, under stones and logs, on warm walls; with the season, the time of day and the weather (out after rain, basking in sun, nothing in frost).
- **How it plays, from three hobbies:** searching likely places as in [bug collecting](bug-collecting.md); watching and recording sightings, with patience and perception, as in birdwatching; and some finds caught and let go, by the player's choice, with a waiting-and-skill side like fishing in the hunting and fishing pack. Every choice is numbered, reachable with Up, Down and Enter.
- **Starting it:** a seeded townsperson whose job or hobby fits the town (a naturalist, a teacher, a pet shop's keeper, a keen collector, the town's mentor), picked from a list, gives an easy task to anyone who knows to ask or happens to talk about it, using the base game's job and quest rules. Doing it earns the item that starts the recording (a field notebook, a jar, a survey card, whatever fits the setting, from a list). Townsfolk get started the same way.
- **People:** townsfolk go looking by their nature, swap sightings, doubt a rare one, and a keen one can be a [mentor](mentors.md).
- **Works with other packs** through shared systems: the birdwatching and hunting and fishing packs share the region's wildlife list, the river and ponds the fishing does, and the arts pack's sketchbook holds drawings.

### A political pack

Owner request, 14 December 2026. The base game's town is socialist, run by a council of its own people ([the council](council-and-care.md)). A political pack adds the other forms of government, each a seeded pick for a town or chosen at a new game, with their own ways of choosing who rules and what townsfolk can do about it. Not built.

**The owner's answers (15 December 2026):** "I like to explore governments, so as many as possible."
- **Forms of government are data, not new systems.** Each form sets the same few ingredients:
  - who holds power: one, a few, or everyone;
  - how they're chosen: inheritance, election, appointment, wealth, or lot;
  - how long they hold it;
  - what they can decide (the council's `council_matter` list, each tied to a rule the simulation has);
  - how they answer pushback: listen, bargain, ignore, or crack down, by the rulers' own natures.
  
  So adding a form is mostly a row of data. Only a few need a rule of their own: succession when a ruler dies, elections, and an uprising.
- **The forms,** each by era:
  - mayor and council;
  - monarchy;
  - lord of the manor;
  - company town;
  - commune or co-op;
  - rule by the temple (with the faith pack);
  - guilds or merchants;
  - a colony's governor or military rule;
  - rule by experts (future towns);
  - lots drawn among the townsfolk;
  - no rulers at all.
  
  More can be added as data.
- **What people can do, all of it** (the player and townsfolk alike):
  - vote, stand and campaign: winning by how the town feels about you;
  - protest and petition: signatures, marches, refusing to work;
  - corruption: bribes, favours and quiet deals, as discoverable as any secret, with the law acting or not by its nature;
  - overthrow: in the harsher forms a town can rise up, through law and combat.
- **Uses:** the council's tables and decisions, talk and news ([town news](town-news.md)), trust and standing, the law ([law and combat](law-and-combat.md)), money.
- **With other packs:** faith (rule by the temple), brawler (an uprising turns rough), harsh weather and house fire (how the rulers handle a disaster is remembered).
- **Waits for:** the council ([council and care](council-and-care.md)), money, the newspaper.

### A house fire pack

Owner's answers, 15 December 2026. Not built. Most of the fire and building work is this pack's, not the base game's: the fire station and builder's yard in step 12 are only the places and their everyday work, and the pack is worked out in roadmap step 13 with materials, clothes and furniture (owner, 20 December 2026).
- **How fires start,** all rare and seeded:
  - accidents: a candle, a stove, a chip pan, wiring by era, a dropped cigarette, likelier for the careless by nature;
  - weather: lightning or a hot dry spell, more often with the harsh weather pack;
  - arson: set on purpose (a grudge, covering a crime), a crime the law investigates as it does the mystery;
  - magic gone wrong, with hedge magic on.
- **Danger, by difficulty:** smoke and burns hurt people, who need care ([council and care](council-and-care.md)). On hard and above, someone trapped can die, with grief and a funeral through the systems the mystery already uses.
- **Who deals with it:**
  - the fire station (roadmap A6) gets real work: the alarm, the crew turning out, from a bucket brigade to a fire engine by era;
  - neighbours and the player raise the alarm, form a bucket chain, rescue a pet, or go in for someone, by nature and nerve;
  - the council finds the household somewhere to stay and helps them rebuild.
- **What's lost:** rooms and belongings burn by their material ([materials](materials.md)). A keepsake can be lost for good, and people grieve it. Rebuilding is work for neighbours and the building pack. Without that pack, the council repairs the home over seeded days.
- **Uses:** materials and condition, the law, care, grief, memories, talk and news.
- **With other packs:** building (the rebuild), harsh weather (dry spells and lightning), hedge magic (misfires, and charms that help), political (how the rulers respond).
- **Waits for:** materials (A8), the fire station (A6), care.

### A building and construction pack

Owner's answers, 15 December 2026. Not built. Most of the fire and building work is this pack's, not the base game's: the fire station and builder's yard in step 12 are only the places and their everyday work, and the pack is worked out in roadmap step 13 with materials, clothes and furniture (owner, 20 December 2026).
- **Damaging doors, walls and things** (owner, 22 December 2026): townsfolk and players can damage and break doors, walls and other things, and mend them, by the materials' strength and wear ([materials](materials.md)). It lives in this pack; the brawler's pack depends on it for the breakage its fights cause.
- **What can be built:** all of it.
  - repairs to anything damaged by fire, weather or wear: walls, roofs, windows, shopfronts, roads;
  - changes to homes: an extension, a shed, a new room, a porch, a garden wall;
  - new houses and shops on free plots, so the town grows as people arrive (lives that move on, roadmap A11);
  - town works: a bridge, a well, a hall, a market roof, raised by many hands over many days.
- **Who builds:**
  - the builder's yard (roadmap A6): builders, a carpenter and a mason, by era;
  - anyone can lend a hand, by skill and nature, getting better with practice and taught by mentors;
  - raising days: neighbours gather for a big job, with food, talk and tired backs, a social event like any other.
- **Materials and money:** timber, stone, brick, glass and nails come through the supply chains as materials, and cost money. A broken chain stalls the job. The council pays for repairs after a disaster.
- **The map changes within plots:** new buildings go on seeded free plots and the map updates. Streets stay as they are, so the town keeps its shape.
- **Everything takes real ticks** ([no time jumps](law-and-combat.md)): a wall goes up course by course.
- **Uses:** materials and crafting recipes (A8), supply chains, money, jobs and tasks, skills and mentors.
- **With other packs:** house fire and harsh weather (damage to put right), hedge magic (charms that help building), political (town works decided by the rulers).
- **Waits for:** materials and recipes (A8), the builder's yard (A6), money.

### A brawler's pack (18+)

Owner's answers, 15 December 2026. **Adults only,** so it comes as a separate download with the age warning ([adult packs](#adult-packs-are-a-separate-download-owner-decision-14-december-2026)). It goes well with the expletives pack. Not built.
- **It needs the building and construction pack** (owner, 22 December 2026): fights break things, and breaking doors, walls and other things is the building pack's (below), so the brawler's pack depends on it, beside any other packs it needs.
- **Followed and overheard** (owner, 22 December 2026): someone can follow you around and eavesdrop on what you say, typed words included, unless you do something about it: shake them off, talk behind a closed door, confront them, or call for help. Townsfolk can do it too, by the same rules, and can be caught at it.
- **Melee only, unless the magical mod is on** (owner, 22 December 2026, by the question tool): the brawler's pack is street fights, gangs and criminals, with **no first person**. Without the [magical mod](#a-magical-mod) its fights are melee only. With the magical mod on, it fights by the **same system as Slop Waves** (the ring, the shield as mana, the kind powers). The brawler's pack and Slop Waves can be in the same town together, with other packs; how they share it is talked through in step 13.
- **Already agreed** ([law and combat](law-and-combat.md)): the player starts strong at fighting, the law is weaker, fights against the law can be won, and getting away is possible.
- **A rowdier town:** it raises the bad-day dial (the base game's 2% average), so fights happen more often among townsfolk too.
- **Fight clubs and boxing:** a boxing ring or back-room bouts, with bets, reputations and rivalries.
- **Gangs and grudges:** groups who stick together, feuds that last, and payback.
- **Criminals among the townsfolk** (owner, 22 December 2026): some townsfolk are criminals, a seeded few, as many as fits the town's size. Who they are comes from their nature and their past ([shadow sides](shadow-sides.md), grudges, debts, a hard life), never a label shown to the player; they're found out by what they do. The kinds of crime, agreed by the owner the same day:
  - pickpockets and thieves, a check of their deft hands against the other's perception;
  - burglars, who go into homes and shops when nobody's in;
  - fences, who buy what's stolen and sell it on quietly;
  - protection rackets run by the gangs above;
  - smugglers, with the deep road and the waves packs: goods, and slop material, brought up from the Underslop outside the law.
  - **Talked about in slang** (owner, 22 December 2026): crime talk gets good slots for slang, filled by era and person as the [slang step](richer-words.md) does: the words for a theft, stolen goods, the law, a fence, a lookout or a job, so a twenties crook and a present-day one don't sound the same, and plain townsfolk talk of it in plain words.
  - **Same rules for everyone:** the player can turn to crime by the same means, and townsfolk can be the victims, the witnesses, the ones who tell the law, or the ones who look the other way. The law finds criminals the way the murder mystery finds a culprit: by clues, what people saw and what they say. In the brawler's pack the law is weaker, so some get away with it for a long time.
- **Uses:** combat and the law, trust and grudges, money and bets, memories and talk.
- **With other packs:** expletives, political (an uprising), hard life.
- **The kind powers in turn-based fights** (owner, 22 December 2026): the brawler's fights have their own versions of the maze's kind powers (below), so the two feel like one game. Fast gives an extra move or goes first in the round; flying puts you out of reach of a melee blow for a turn and lets you cross what's in the way; teleport swaps squares with a short hop; more health and more shield as in the maze; and slop shots heal slop-type allies, so healing comes easily to a slop party.
- **No battle screen: the town is always in turns** (owner, 22 December 2026): a brawler fight doesn't cut away to a separate battle screen. It looks just like the rest of Slop Town, the same view, map and terminal, because the town already moves a turn at a time; a fight is simply what those turns are spent on.
- **Switching kinds in turns** (owner, 22 December 2026): the brawler's fights follow the maze's rule that the cooldown depends on mana, counted in turns. At full mana a switch costs 2 turns before you can switch again, from 75% up to just under full 1 turn, and below 75% no turns. Switching to slop counts the mana you had, as in the maze.
- **Sneaking past slops in the waves** (owner, 22 December 2026): in the waves pack you can sneak past slops in town by the same rule as in the maze: their perception against your deft hands, sharper the closer and more in sight you are, with cover helping. It runs on the town's own sneaking and noticing, so townsfolk can slip past a wave too. **It shows on the map** (owner, 22 December 2026): each viewer's map draws only what they've noticed, as in the maze. A sneaker you haven't noticed isn't drawn on your map at all; one you're suspicious of is drawn see-through; once noticed or hit, they're drawn plainly. Your own figure is drawn faded while you're sneaking unseen, and the same eye as the maze's (shut, half open, open) sits by the map to show how noticed you are.
- **Flanking** (owner, 22 December 2026), in the turn-based fights and the first-person maze alike: someone attacked from the side or behind, or by two at once, is easier to hit (a modifier on the roll against their AC). Fighters can position to flank, and to keep from being flanked.
- **Waits for:** fighting as a choice in the moment (roadmap A14), and roadmap step 17. Plan only for now; not built.

### A hard-life pack

Owner's answer, 15 December 2026: one pack turns on all the harsher rules the base game leaves out, so the base stays gentle and a player who wants higher stakes switches on one thing:
- people can starve ([food and sleep](food-and-sleep.md));
- people can lose their job ([standing at work](workplaces-and-economy.md));
- stakes can go below the reserve ([money](money.md), [casino](casino.md));
- pets can die of neglect ([pets](pets.md)).

New "a pack can change this" rules join it as they're written. Not built. It waits for pets (roadmap step 11) and the casino (roadmap step 14). Plan only for now.

### An expletives pack (18+)

Owner's answers, 15 December 2026. Swearing, as its own **adults-only** pack: a separate download with the age warning ([adult packs](#adult-packs-are-a-separate-download-owner-decision-14-december-2026)). It works with or without the grown-up pack, and goes well with the brawler's pack.

**Built, 18 December 2026.** The rules are in the base game behind the `rough-talk` theme, with mild words only. The pack itself lives in the adult repository and is linked into `mods/`. Each grown-up has a seeded habit. Mood, a hurt, and a drink that has loosened someone change how often a rough line comes up. A child never uses it, and nobody uses it while a child is within reach. The boss nearby holds it back. Some people keep to one oath; others vary. The talk menu offers a rough line as often as that person's habit and mood would reach for it. A listener joins in, finds it funny, or takes it coldly, by a check. A cold reply thinks less of the speaker and trusts them less. The words sit on the named rough lists, tagged by era, so ordinary lines stay as they are. The base game keeps the mild words on those lists.

Played in a village on seed 42 with the pack: the age question came first, the talk menu offered a rough line, and pack words filled it. A listener found some lines funny and took others coldly. The save kept the town's era. `packcheck` accepted the pack, and `-release` refused it. Hedge magic and the murder mystery loaded in the same town. A pack that changes the business list still skips the setting, so era-tagged words do not fit in that stack. Waits on the street and at the museum did not catch a townsperson using a rough line; the tests cover townsfolk by the same rules.
- **By nature, seeded:** each person has a seeded habit, from never to all the time. Some swear inventively, others only ever use the one word.
- **By mood and moment:** more when irritated, hurt, drunk, in a fight, or after stubbing a toe; less around children or the boss.
- **Others react:** some townsfolk disapprove and think less of a swearer, some find it funny, some join in. It moves feelings and trust like any other talk.
- **The player's options follow their character.** Playing by hand, the talk menu offers rough wording as often as the character's nature and mood would reach for it. A mild character gets few swearing options or none, and a foul-mouthed one gets plenty. Playing by roll, the character swears by their own nature. The same holds for townsfolk.
- **The words:** seeded lists by era and setting in the pack's own word tables, from Victorian oaths to present-day swearing and made-up slang for future towns. None of them are in the base game.
- **Uses:** the talk menu and its lines, feelings and trust, nature, mood and drink, the word catalog.

### A hair and nails pack (owner, 20 December 2026)

The owner, 20 December 2026: "the hair will be hair and nail mod." Hair and nails are a pack: the [barber's or hair salon](town-places.md#a-barber-shop-or-hair-salon) (cuts, styling, colour, talk in the chair, a fresh cut noticed) and nail care, with townsfolk going by the same rules as the player. It builds on the base game's looks ([flipping a look's words](body-needs.md)): a cut or a colour changes the hair line everyone sees, and it grows out again in time. Nothing is built yet; its place in the order is still to agree. Until then the base game's looks stay as the seed and the new game set them.

### Beyond the walls: two monster packs (owner, 21 December 2026)

The owner's reason nobody leaves, and the base game's reasons all still hold: an island, a wall, a seaside with the rest walled, however a town is closed in ([why nobody leaves](procedural-towns.md#why-nobody-leaves-owner-request-14-december-2026)). These packs add what's outside: monsters and horrors. There are still gates. And the towns are linked by something underground that fits the era: a subway, catacombs, old tunnels. Roadmap step 25; not built yet.

- **The packs' names** (owner, 22 December 2026, by the question tool): the waves pack is **Slop Waves**, and the deep road's pack is **The Underslop**. Below, "waves" means Slop Waves and "the deep road" the Underslop pack. Inside it, **the deep road** and **the Underslop** both stay as names in the world: two names for parts of the same thing, or for the same thing in different tellings and histories, which keeps it mysterious, and is part of why towns differ (their eras, some with magic, some with ghosts). The brawler's pack keeps its name.
- **Waves, in town, with no first-person maze** (owner, 21 December 2026). Monsters come into town in waves. The town fends them off in the [brawler's pack](#a-brawlers-pack-18)'s fights and patches the barriers, the player and townsfolk alike, by the same rules.
  - **The brawler's pack and the magic mod are what Slop Waves depends on** (owner, 22 December 2026, by the question tool): the two together give Slop Waves its way of fighting, so the new-game menu won't offer Slop Waves without both. The groundwork for that (packs naming the packs they need, and the shared fight numbers) is laid in [roadmap step 13](roadmap.md); Slop Waves itself is still built in step 25, after the maze it needs for slop zones.
  - **It needs three packs, and the maze for slop zones** (owner, 21 December 2026, later; the maze 22 December 2026): the brawler's pack for the fights, the [magical mod](#a-magical-mod) for magic, and the [building and construction pack](#a-building-and-construction-pack) with its materials, to rebuild what the monsters wrecked in town: walls, barriers, houses and shops, mended with the shared materials and repairs (step 13).
- **The Underslop** (owner's name, 22 December 2026, by the question tool): the slop world under the towns that connects them, with its tunnels, slop cities and nests. The deep road is the way through it, and the jobs done there. A slop zone in town is where the Underslop has broken through.
- **The deep road, in the first-person maze.** All in the procedural maze, which is the arcade game ("The long corridors", from step 24): escorting goods from town to town underground, and repairing breaches in the tunnels. The maze is a shooter (owner, 21 December 2026):
  - **Two kinds of job, not just escorts** (owner, 21 December 2026): escorting a payload of goods to another town, and going down to fix a breach, a broken wall or a caved-in stretch where monsters get in, with the building pack's materials. So the deep road needs the building and construction pack too. A third job, clearing slop nests in the slop cities, came on 22 December 2026 ([below](#beyond-the-walls-two-monster-packs-owner-21-december-2026), "Maze, caves and slop cities").
  - **No guns: magic** (owner, 21 December 2026). The shooting is spells, so the deep road needs the [magical mod](#a-magical-mod) as well as the brawler's pack. It runs on the same rules as the magic shooter in the arcade ([below](#the-magic-shooter-owner-21-december-2026)): five kinds of magic, ten health and ten shield, potions.
  - **In the tunnels your own stats count** (the arcade's don't): strength sets how many potions you can carry (5 to 10), and intellect sets how much your spells do, for everyone, player and townsfolk alike. You start with one mana potion and two health potions, and find more in the maze.
  - Monsters and horrors take a few spells to wear down. Each kind has its own health: some more, some less, and a kind of magic of their own, with its weakness and strength.
  - Some shoot back. Some have a high armour value and don't shoot, but come to get you.
  - **Attacks still roll in first person** (owner, 21 December 2026, by the question tool): aim decides whether a spell or a blow reaches its target; once it does, a d20 plus coordination against the target's armour decides a clean hit or a glance, the same check as town fights ([law and combat](law-and-combat.md)). Damage comes from intellect for spells and strength for melee. It works the other way too: a creature's shot or swing that reaches you rolls against your defence (coordination and perception), and jumping and ducking still dodge before any roll. In the arcade everyone has the same coordination, strength and intellect, so the dice still count but nobody's stats do. Rolls are seeded on the fixed step, so every player in a shared game sees the same result at any frame rate.
  - **Critical hits, clean hits and glances, so stats make it feel like an RPG** (owner, 22 December 2026, aim by the question tool):
    - **Two checks, two numbers.** The attack is a d20 plus **coordination**; the defence (AC) is drawn from **coordination and perception** together, as in town fights, which stay as built. So they're never the same number: perception is the difference.
    - **Where the shot lands counts.** The game detects where a spell or blow meets the target: dead centre or a weak spot adds to the roll, just clipping the edge takes away. Good aim and good stats both count.
    - **Three results:** beat the AC by a wide margin (or roll a 20) for a **critical**, extra damage; beat it for a **clean hit**; scrape it for a **glance**, reduced damage. Below the AC is a miss. The margins are set with the brawler's numbers in step 13.
    - **Stats show.** Damage still comes from intellect for spells and strength for melee, so a strong, well-built character's glance can still finish off a weak slop, and a weak character's clean hit barely marks a strong one. The same holds both ways, for slops against the player and townsfolk.
  - **Strength carries potions, and potions matter** (owner, 22 December 2026): strength sets how many potions you can carry (5 to 10, as above) and how much weight: **each potion has a weight**, so heavier potions take more of what you can carry. There are **many kinds of potion**, and the [building and construction pack](#a-building-and-construction-pack) can make them from **slop materials**: health and mana as now, and others that **boost a stat** for a while, **clear cooldowns**, and more worked out when the packs are built. So strength counts in first person beyond melee: a strong character goes in with more, and heavier, potions.
  - Reaching someone, or being reached, starts a fight in the brawler's pack, and how it starts depends on what happened in the maze. **Four ways in:**
    1. **Caught out:** a monster reaches you and strikes before you've taken any of its health. You start the fight at a big disadvantage.
    2. **Met halfway:** you've worn it down some, or it reached you while you were firing. A small disadvantage or an even start.
    3. **The upper hand:** you've worn it well down, or caught it unaware. A small advantage.
    4. **A perfect entry:** you've worn its health down and close in cleanly, unseen. A huge advantage.
  - What a monster has left in the maze carries into the fight, and the fight's outcome carries back.
  - **Which fights go to the battle screen** (owner, 22 December 2026, by the question tool): only the big ones (a nest, a slop city's streets, an ambush, a pack). A single stray slop is fought out in first person. Before a battle-screen fight there is **always a first-person skirmish first**: it decides the advantage, from a big one for you, a slight one or an even start, to a slight or big one for the slops (the four ways in above, and their mirror for the slops).
  - **The battle screen** (owner, 22 December 2026): a top-down, turn-based fight that looks like Slop Town's own map, the brawler pack's fight. Its map is **built from where you are**, seeded from the room, hall or cavern where the skirmish happened (its pillars, bunkers, floors and size), grown big enough to fight in, so cover and the approach carry over. Every player and slop keeps the kind they had in the skirmish.
  - **A good approach can end it fast** (owner, 22 December 2026): with a big advantage and a kind strong against the slops already picked, you go first and can wipe them out in the first round, nearly always (about 98 times in 100). The attacks are ready at the first prompt, so nobody wades through commands to reach them; what you'd pick is one key or one word away.
  - **Attacks ready in every fight** (owner, 22 December 2026): not only with the advantage. Whoever goes first, and at any disadvantage, a fighter's attack commands are ready in the terminal and in the middle panel's buttons from the moment their turn comes, in the brawler pack in town as on the deep road's battle screen.
  - **Back to first person:** slops killed on the battle screen stay dead when you return to the tunnels, and the wounds, mana and kinds everyone ends with carry back.
  - **What the tunnels give the town** (owner, 21 December 2026): resources found only down there, unique to the deep road, that the town can build better and greater things with.
    - **Gear for the tunnels:** the town's builders and makers turn them into armour and weapons (melee weapons, and foci for the magical mod's spells) for the townsfolk and the player who go down. Better gear from better finds.
    - **Better everyday things:** a house, clothes, furniture or anything else made with a tunnel material is better than the ordinary kind (stronger, warmer, longer lasting, as its material says), so it costs more, and the raw material is dear too. Prices follow from the materials' own data, not fixed numbers.
    - **Supply and demand:** the materials come only as escorts and repair parties bring them back, so what a town can make depends on what its people dare to fetch; trade between towns (and, after the release, between servers) can bring materials a town lacks.
    - **Settled in the builder step first:** the materials, recipes, armour, weapons and prices are worked out in the building and construction pack's step and the shared materials (step 13, [materials](materials.md)), so by the time the tunnels pack is built there are no gaps.
  - **Jump, duck, cover and height** (owner, 21 December 2026): jumping and ducking to dodge, bunkers and pillars for cover, inclines and perches, as in the arcade's maze ([pastimes](pastimes.md)).
  - **Not just tight corridors** (owner, 21 December 2026): the tunnels open into bigger rooms, pillared halls, platforms and chambers, so there's room to fight, take cover behind pillars and circle round, as in the arcade's maze ([pastimes](pastimes.md)).
  - **Room to fight everywhere, even in the maze** (owner, 22 December 2026): a traditional narrow dungeon crawl doesn't work here. Nobody can walk through anyone else, and flanking counts, so in a narrow hallway every fight would be head-on, with no skill to it. So the maze parts are still a maze to find your way through, but:
    - **the hallways are wide,** with bunkers, pillars, crates and low walls to hide behind, so a fight can be flanked and dodged;
    - **bigger rooms come often,** even between the maze's turns;
    - **different floors** (raised walkways, sunken pits, balconies and ramps) break up every space;
    - **there's height for flyers,** so gas types, players and slops alike, can fly over cover and round the room.
  - **Maze, caves and slop cities** (owner, 22 December 2026): the deep road isn't one long maze. At times it's a maze; at others an underground cave, with big caverns opening onto smaller side rooms, on **several storeys** joined by slopes, shafts and stairs. The tunnels lead down to **slop cities**, underground cities crawling with slops. All of it is one seeded, procedural map, more an arena of linked rooms and levels to fight through than a crawl through one dungeon, with some dungeon crawling along the way.
    - **The cities have eras.** Each slop city was built in an era of its own, seeded, so one is old stone streets and another a sunken modern block. The era shows in the city's shapes (its streets, buildings, arches and stairs) while everything keeps the same untextured wireframe look as the rest of the tunnels.
    - **Cargo goes through the cities.** Some townsfolk must escort cargo through a slop city to reach the town on the far side, so a run can cross one or more cities as well as tunnels.
    - **Slop nests.** A city has slop nests, where slops breed and pour out from. Destroying a nest makes that part of the city safer, so later cargo passes through with fewer slops. A nest can come back in time if nobody keeps it down.
    - **Three jobs down there:** sealing breaches (fixing broken walls and cave-ins where slops get in), escorting cargo (through tunnels and cities), and exterminating nests. They feed each other: a cleared nest makes escorts safer, a sealed breach keeps slops out of the tunnels nearer town.
- **Side by side.** Both packs use the brawler's pack for fights; only the deep road uses the maze. One way of playing leads into the other, in the game's own way: creeping up on something in the maze, or seeing a wave coming, can win the first blow before the fight.
- **Spells in the fights too** (owner, 21 December 2026, by the question tool): with the magical mod on, the brawler's fights offer spells beside melee, with the same five kinds, the same ring and the same shield as mana, so the maze and the fight feel like one game.
- **Melee in the maze** (owner, 21 December 2026): a close-range strike that costs no mana, so nobody is helpless when their shield runs dry, and good against armoured monsters that rush you. In the deep road, a melee hit from behind, unseen, can be the perfect entry into the brawler's fight. The same holds in the arcade's magic shooter, where it's simply an attack.
- **Sneaking in the maze** (owner, 22 December 2026, by the question tool): a sneak button, held, in the deep road's tunnels and in the arcade's magic shooter alike.
  - **Slower and lower.** While sneaking you move more slowly and keep low. How slowly you move counts: standing still is best, creeping is good, and moving fast while sneaking barely helps.
  - **A check, never a coin flip.** At each fixed step, every slop that could see or hear you rolls its perception against your sneak, seeded on the step as every roll in the maze is, so all players see the same. Your sneak is your **deft hands** (coordination), the same skill that makes you harder to spot in town ([discreet takes](../../internal/simulation/coordination.go)), plus how slowly you're moving. Cover, darkness and distance help you; a spell, a landing from a jump, or heavy armour gives you away. In the arcade everyone's stats are equal, as always, so there it's down to how you move.
  - **An eye on the screen** shows how noticed you are: shut while you're unseen, half open when a slop is suspicious and stops to look, and wide open once you're spotted. It's drawn in the same wireframe look as everything else.
  - **Unseen means invisible** (owner, 22 December 2026), above all in the arcade's teams (1 to 5 a side, slop creatures on or off): each player or townsperson sees a sneaker by their own roll. To anyone whose roll hasn't noticed you, you aren't drawn at all, on their screen or their map. To someone growing suspicious, you're drawn **see-through**, so you're easier to pick out. Once you're hit, or they've spotted you, you show plainly. Every viewer's picture is their own, so one player can see you while a teammate beside them can't.
  - **Closer and in plain sight, sharper eyes** (owner, 22 December 2026): the looker's perception gets a bigger modifier the closer you are and the more of you is in their line of sight. Far off and half behind cover is hard to notice; right in front of them is hard to miss.
  - **What it's for:** getting round a fight, or into one on your terms. Reaching a slop unseen is how you land the perfect entry into the brawler's fight (above), and a melee hit from behind, unseen, is the cleanest. Townsfolk bots in a party sneak by the same rule, by their own stats and nature.
- **At no health** (owner, 21 December 2026): the pack decides by difficulty. On easy and medium someone is knocked out and comes round back in town (or the last safe room) worse for wear, and a payload they carried is dropped where they fell for someone to recover; on hard and above a townsperson, or the player, can die, as the base game's law and combat rules allow.
  - **The hospital can save you** (owner, 21 December 2026): on hard and above, someone at no health isn't dead at once. If the town has the hospital (roadmap step 12) and its workers get to them, the hospital workers' roll for medicine and the patient's own survival roll decide: both good, and they live, weak, to recover in the ward. Player and townsfolk alike.
- **Townsfolk in the party** (owner, 21 December 2026): townsfolk can join a party in the maze and help, played by the game as bots: they move, aim, pick their kind of magic by the ring against what they face, drink potions when low and fall back when hurt, each by their own nature and stats in the tunnels. If it proves too hard to make them play well, they wait at the safe rooms and help there instead.
- **A wave takes the town building by building** (owner, 22 December 2026): a wave can be the whole town or a part, or several parts at once.
  - **Some buildings hold and some fall.** Some stay safe, doors shut and people inside; into others the slops get, and the townsfolk run out when there are too many of them.
  - **Calling for help is how a town fights together.** Getting away, calling for help (a phone, a bell, a whistle, a shout) and others choosing to join in, get someone to safety or protect someone come from the base game ([law and combat](law-and-combat.md#getting-away-and-calling-for-help-in-a-fight-owner-22-december-2026)).
  - **The slops want the buildings.** Weaker slops escort stronger ones into a building they've taken, where they try to build a **lair**. Left there too long, the lair becomes a **nest**. A nest left long enough, with slops hatching, makes the streets round it a **slop zone**, where the slops fight with an advantage. Clearing it is a job for the town; how long each stage takes is seeded.
  - **A slop zone is fought in first person** (owner, 22 December 2026): to clear a slop zone you go into it, and the game switches to the first-person maze's way of playing for just that part of town, the streets and buildings that are the zone, drawn as they are. There's no battle screen: the whole fight is first person, as in the Underslop. Once the zone is cleared you're back on the usual top-down map, wherever the fight ended. The buildings in it need a lot of repairs (the building pack's materials), but the zone yields **slop materials**, otherwise found only in the Underslop. So the waves pack needs the first-person maze as well, for its slop zones.
  - **What a slop zone destroys** (owner, 22 December 2026): when part of town becomes a slop zone, every item in its buildings is destroyed unless it was **fortified with slop material**. So is whatever grew or stood there: a farm's crops, a garden, an orchard have to be replanted, and the buildings repaired. Fortified items survive, but come out slopped and **need washing well**.
    - **Unwashed, it makes people sick** (owner, 22 December 2026, corrected the same day). **Every** fortified item that comes out of a slop zone needs washing; there's no telling some apart. Only **using** an unwashed one can make you sick: cooking or eating with kitchenware, wearing clothes, and so on. Whether it does is a check, and it can be bad enough to need the hospital, for the player and townsfolk alike. Carrying one, or being near one, does nothing, so an unwashed item taken out of the zone is only a danger to whoever later uses it, wherever that is.
    - **Nothing starts fortified.** Fortifying is done in play, when an item is crafted with slop material, and the slop material comes from clearing a slop zone or in a payload carried up the deep road. A fortified item, a store of slop material or a crafter who knows how is worth having before the next wave.
- **A wave changes the town afterwards** (owner, 21 December 2026): the same way a fire does in the house fire pack, only it's a monster wave and smaller. Damaged places shut for repairs, work changes while they're mended, people talk about it, who held the gate, who was hurt, and the calendar remembers it.
- **Slop creatures or slops** (owner, 21 December 2026): the monsters and horrors are called **slop creatures**. They emerged from the slop, out in the slop outside town, and the tunnels between towns run through the slop.
- **Blocking with the strong kind** (owner, 21 December 2026): shoot a slop creature's stream with the kind that's strong against theirs (the ring: ice > water > fire > gas > electric > ice) and you block their attack. The same works for townsfolk in the party and against the players in the arcad.
- **The monsters** (owner, 21 December 2026): **from open sources** (free and open, as everything in the game): public-domain folklore and myth, CC0 or CC BY art and words. **Five of each kind of magic, 25 in all,** graded 1 to 5: a 1 is the weakest and most common, a 5 the strongest and rarest, so five are really weak, five really strong, the rest between, and how often each turns up matches its grade.
  - **Monsters work by the townsfolk's rules** (owner, 22 December 2026, numbers and potions by the question tool): the same shield as mana, health, ring, cooldowns and powers as townsfolk and the player, with no special rules of their own, and **they can switch kinds** by the same switching rule and cooldown. **Shield and health double each grade:** grade 1 has 3 shield and 3 health, grade 2 has 6, grade 3 has 12, grade 4 has 24 and grade 5 has 48. **Only the five grade-5 monsters carry potions,** a few each, and drink them when low, as townsfolk in a party do; weaker monsters carry none. That way meeting a grade 5 **feels like a boss fight** (owner, 22 December 2026): 48 shield and health, kind switching and potions to drink, against weaker ones that go down fast. The numbers can be tuned when the brawler's numbers are set in step 13, keeping the doubling.
  - **25 ways of moving** (owner, 21 December 2026): every one of the 25 slop creatures moves its own way, and each needs a different way of playing: small bat-like ones that flit and swarm, snaky ones that weave along the floor and round pillars, big ones that lumber and charge, ones that teleport, and the rest worked out when the pack is built. Movement is data in the pack (a pattern per creature), runs on the fixed step so every player sees the same, and uses the maze's heights (perches, inclines, bunkers). Townsfolk bots in a party read the pattern too.
- **Full screen, one look** (owner, 21 December 2026): the first-person view takes up the whole window, so the player can go full screen, in the arcade and in the tunnels alike. The tunnels use the arcade's same simple drawing, so the two look the same. The terminal stays a switch away: the player can flip between the maze and the terminal at any time.
- **How it's drawn** (owner, 21 December 2026, worked out with another agent; a look only, every rule above stands):
  - **Coloured hidden-line wireframe** over real 3D geometry: walls, pillars, monsters and everything else block what's behind them, and only the edges the player can see are drawn. No textures, no complex lighting, no shadows.
  - **A frame-rate setting** (owner, 21 December 2026): players choose their frame rate, so a fast monitor can draw fast. Drawing runs apart from the game's fixed-step rules and the multiplayer sync: movement, combat, hits and collisions, and every seeded outcome step at the same fixed rate whatever the frame rate, so players with different settings play together fairly and the same seed always plays out the same.
  - **Light to run:** drawn on the CPU, so it runs on low-end computers; the renderer is written in Go, kept small, and fits the mod system (the arcade, the deep road and the arcade magic shooter share it).
  - **The monsters:** the 25 above (five of each kind of magic, graded 1 to 5) are made by people, not generated: models from Quaternius's *Ultimate Monsters* and *LowPoly Animated Monsters* packs, which are openly licensed (CC0; the licence is checked and kept with them when they come in, as for any content), simplified into hidden-line wireframe models where needed. Where and when they turn up is still the maze's procedure.
  - **Spells and blows:** simple geometric effects for the five kinds of magic's blasts (ice, water, fire, gas, electric) and for melee.
  - **Each kind of magic its own look** (owner, 21 December 2026): every kind has its own animated wireframe and its own colour, with different sizes, shapes and movement in the animation, so each reads at a glance. Every crossing of streams (the synergies) has its own effect with its own wireframe too. Slop creatures' attacks use the same looks as the player's, by their kind.
  - **The places:** minimal and procedural: catacombs, abandoned subways, forgotten tunnels and the like. **The same in every era and climate** (owner, 21 December 2026): it's all untextured wireframe, so the tunnels don't need to fit any town's era or climate, and the maze that links towns looks the same whichever towns it joins. The slop cities have eras of their own (22 December 2026), shown only in their shapes, never in textures.
- **Safe rooms in the tunnels, none in the arcade** (owner, 21 December 2026): the deep road's maze has a few safe rooms, where no monster comes. There the party can talk together, the run is saved, and you can travel back to town. Travelling back still takes its time, minute by minute through actions, and only spares you playing the walk. The arcade's magic shooter has no safe rooms: a run is played straight through.
- **How big the Underslop can be: areas joined at safe rooms** (owner's idea, 22 December 2026; the how is proposed, to settle when the pack is built):
  - **Many maps, joined at safe rooms.** The Underslop is a chain, or a web, of **areas**, each its own seeded map. A safe room sits on the seam between two areas: no monster crosses it, so it's the natural place to load the next area and drop the last one. Only the area you're in (and the one beyond the safe room ahead) needs to be held and drawn at a time, so the whole can be as big as we like, with no limit from the computer. Each area stays small enough for the CPU drawing to run on low-end computers.
  - **Made when first reached.** An area is made from the seed and its place in the Underslop the first time anyone reaches it, so the same seed always gives the same Underslop. The save keeps only what changed there: breaches mended, nests cleared, things taken.
  - **Different vibes for different areas.** Each area has a seeded **feel**: its look, light, sounds and words, and its shape (maze, caverns, storeys, a slop city). Proposed feels by kind: frozen caverns for ice, flooded tunnels for water, hot vents and cinders for fire, foggy sumps for gas, old crackling workings for electric, and the slop cities for slop. Some areas are mixed ground, where two kinds meet.
  - **Kinds more likely in certain areas.** Each area tilts which slops turn up toward its own kind, by weight, the way rarity already weights finds: mostly that kind, some of the others, the odd surprise. Mixed ground weights two kinds together, which is where the music's fading between pieces earns its keep. Grades keep their own rarity on top, so a grade 5 is still rare anywhere.
  - **Kept for the whole game, new next game** (owner, 22 December 2026): once made, an area is saved with the game and stays the same for as long as that game goes on, so maps can be learned, shortcuts remembered and cleared nests stay cleared. A new game gets a new seed, and with it a whole new Underslop.
  - **Big** (owner, 22 December 2026): the Underslop is meant to be large, with long ways to travel. Getting round faster is what the E powers are for: **gas's flying, fire's speed, electric's teleport**, the same powers and cooldowns as in a fight, so the kind you're in changes how you travel as well as how you fight.
  - **No fall damage: you bounce** (owner, 22 December 2026): falling never hurts. Land from high enough and you bounce like a trampoline, higher the further you fell, each bounce lower than the last until you settle. Short drops just land. The bounce height is a share of the fall, set when the pack is built. The same rule holds for townsfolk and slops, so storeys, shafts and drops are ways down, never traps.
  - **Coming in from a town, or starting down there** (owner, 22 December 2026): a character can be brought from a town into the Underslop, and players who only want the Underslop start in **the barracks**, a first-person safe zone and lobby, as many as players need, with a new character; an 18+ character never leaves the 18+ world, and no payloads go from an 18+ server to one that isn't ([multiplayer](multiplayer.md), "Taking a character to another town, or into the Underslop"; in single player, moving a character to another town destroys the old one).
  - **Between towns.** The deep road runs through these areas from one town to the next, so a long journey passes through several feels on the way; the lore can tell of each ("the frozen stretch", "the drowned road") as the townsfolk's talk already does.
- **All of it procedural** (owner, 21 December 2026): in the arcade and in the tunnels, the maps, the monsters met, and the items and potions found all come from the seeded procedural maze, different every time, never hand-placed.
- **18+** (owner, 21 December 2026): both packs need the brawler's pack, which is adult only, so waves and the deep road are adult packs too, a separate download behind the age warning. The arcade's magic shooter needs only the magical mod and stays for everyone: anyone can play it, and that's settled.
  - **Why the tunnels are 18+** (owner, 21 December 2026): people can die down there, and a payload can be opened and looked inside, where there could be adult goods. The arcade has neither.
- **Looking inside a payload** (owner, 21 December 2026): the player or a townsperson escorting one can look inside to see what it carries, read as words like anything else in the game. What's in it comes from the towns' real goods; adult goods appear only with the adult packs that make them.
- **Not for everyone.** The deep road and waves both need the first-person maze, the magical mod, the brawler's pack and the building pack (waves needs the maze for its slop zones, owner, 22 December 2026). Neither can be played without them, and the new-game menu's tooltip for each says what it needs.
- **After the release: payloads between servers** (owner, 21 December 2026, "if this would be possible that'd be dope"). With multiplayer and several servers, each running its own town, the deep road could carry payloads from one server's town to another's: towns send and receive goods, and get different things from each other (what one town makes, another lacks). Possible in principle: the servers would agree a small exchange (what was sent, by whom, what arrived), checked by the receiving town's simulation like any other proposal, and the trip is played on whichever server the escort is on. Planned in [multiplayer](multiplayer.md) as a later idea, after the store release.
- Built with the shared systems (step 13: damage and condition, repairs, materials, chains), so barriers and breaches mend like anything else.

### The magic shooter (owner, 21 December 2026)

With the [magical mod](#a-magical-mod), the arcade's first-person maze ("The long corridors", [pastimes](pastimes.md)) gains a shooting game played with spells, not guns. It runs on the same logic as the deep road ([above](#beyond-the-walls-two-monster-packs-owner-21-december-2026)), but with no brawler's fight: everything happens in the maze. Without the magical mod the base game's maze stays a walk with no shooting.

- **Five kinds of magic:** fire, electric, ice, water and gas (a poison cloud; the owner's "gas, idk what kind", so the name is still open). Using a kind makes you that kind, so you take on its weakness and strength.
- **Each kind is strong against one and weak against one,** in a ring (owner, 21 December 2026, the first three links theirs): **ice freezes water, water drowns fire, fire blows up gas** (poison or not, it burns), **gas smothers electric's spark, electric shatters ice.** The last two complete the ring; the owner confirmed the whole ring the same day, liking that it isn't the usual one. A spell of the kind you're weak to does more to your health, and one you're strong against does less.
- **A kind against itself is ineffective** (owner, 22 December 2026; gas included, by the question tool): fire against fire, ice against ice, water against water, gas against gas and electric against electric do little, in the maze and the brawler's fights alike. How little is one of the numbers the brawler settles. Slop against slop heals, as below.
- **Crossing streams** (owner, 21 December 2026): when two players (or a player and a townsperson) hit the same monster at once with different kinds, the two together do more than either alone. The pairs that meet in the ring have their own effects: fire and gas explode, ice and water freeze it solid for a moment, water and electric shock it through the wet, and so on round the ring; the strongest come from the pairs the owner calls opposite. Exactly which pairs count as opposite is still to settle when the step is built.
- **A sixth kind: slop magic** (owner, 21 December 2026), in the brawler's fights and the first-person maze alike. It sits outside the ring, with **no weakness and no strength**, and it **does not use mana** at all, so it's always there to cast. Being outside the ring, it neither blocks nor is blocked by the strong kind. Using it makes you **slop type**, like any kind, and **slop heals slop** (owner, 21 December 2026): a slop shot that hits someone who's slop type, a player or a slop creature, heals them instead of hurting them. So slop-type creatures can't be hurt with slop, and a party can heal a slop-type friend with it.
  - **Switching to and from slop** (owner, 21 December 2026): slop has **its own button**, apart from the one that cycles the five kinds. Switching from slop back to another kind leaves your mana **only half full**; switching between the five kinds leaves your mana where it was.
  - **No shield while slop type** (owner, 21 December 2026): the shield is mana, and slop doesn't use it, so while you're slop type you have no shield and every hit goes straight to health. Free casting at a price.
  - **Melee still hurts slop creatures** (owner, 21 December 2026): a melee blow isn't slop magic, so it hurts a slop-type creature even when the one striking is slop type. Only slop shots heal slop. It has its own animated wireframe and colour like the others. Still to settle when the step is built: how strong it is beside the five (it costs nothing, so it should be the plainest), whether it crosses streams with them, and whether any slop creatures use it.
- **Switching kinds is quick,** a number key or Q (the keys below), with a cooldown before you can switch again that **depends on your mana** (owner, 22 December 2026, by the question tool): holding a full shield makes a switch dear, and running low frees you to switch.

  | Your mana | Cooldown after a switch |
  |---|---|
  | Full | 20 seconds |
  | 75% up to just under full | 10 seconds |
  | 40% up to just under 75% | 5 seconds |
  | Below 40% | none |

  Switching to slop (Z) takes the cooldown for the mana you had; switching out of slop leaves your mana half full, as before, so it takes the 5-second step. The cooldown left is shown as a number on screen.
- **Melee** too, close up, at no mana (above). **Ten health and ten shield.** The shield is your mana: casting spends it and hits take it first. It slowly comes back while you aren't being hit. Health doesn't come back on its own.
- **Each kind's power** (owner, 22 December 2026, pairing chosen by the question tool): being a kind's type gives a power while you stay that type, as slop heals slop. **Gas lets you fly** (you float over gaps and low monsters); **fire makes you really fast**; **electric lets you teleport** a short way, a zap from place to place; **water gives you more health**; **ice gives you more shield** (more mana). Slop keeps its heal. Slop creatures of a kind have its power too. How far, how fast and for how long are settled when the step is built, each balanced against the kind's weakness in the ring.
- **Defending** (owner, 22 December 2026): hold defend to raise your armour (AC), so creatures' rolls against you need more to hit, and your mana (the shield) comes back faster while you defend. You can't cast or strike while defending. Slop creatures defend too, by the same rule.
  - **Defending as slop** (owner, 22 December 2026): slop type has no mana and so no shield, so it has **far less health** than the other kinds. Defending as slop gives you back a little health instead, and lets out a **slop blast all around you**, a full circle, which is an attack as well: it hurts whoever in it isn't slop type, and heals whoever is. How much health and how far the blast reaches are settled when the step is built.
  - **Slop heals slop, any time** (owner, 22 December 2026, by the question tool): switching to slop is how anyone gets health back. Slop-type players can defend, or **shoot each other** (a little faster), to heal back up, in a fight or after it, and slop creatures heal each other the same way. That is the trade: little health and no shield, but a way back to full.
- **Cooldowns on powers and on low mana** (owner, 22 December 2026): **E** (gas's flying, fire's speed, electric's teleport) has a **4-second cooldown**, and so does **slop's defend**, its heal and its blast. The blast reaches **15 feet all round** and hits everyone and everything in it, as above: it hurts whoever isn't slop type and heals whoever is. Running low lifts the cooldown, by the same thinking as switching kinds: **gas, fire and electric** use E with no cooldown at **30% mana or below**, and **slop** defends with none at **10% health or below** (slop has no mana).
  - **Water and ice have no E power:** their gift is always on (more health for water, more shield for ice). Instead, **their attacks do more damage when mana runs low**: water's at **30% mana or below**, ice's at **40% or below**.
  - **One set of numbers for both** (owner, 22 December 2026): how hard each attack hits, the AC that attack rolls are made against, the cooldowns' lengths and every other number are settled once, in the turn-based brawler's fights, and the first-person maze uses the same ones.
- **No walking through others** (owner, 22 December 2026): in the maze, players, townsfolk and creatures take up space and can't move through one another. You can be blocked in, and **flanked**. There's no pushing past people (owner, 22 December 2026). The way round someone is a kind's power: electric's teleport zaps past them, and gas flies over them, the big ones as well as the low ones, wherever there's headroom. The tunnels give plenty of headroom in places (high halls, caverns, the slop cities) and none in others (low passages, crawlways), so whether gas can get over depends on where you are. **Two people of the same kind can swap places**, teammates or not, so a party can rotate its front line by matching kinds. hit from the side or behind, or by two at once, is easier to hit. That's how the melee fighters get you, and how a party can trap a creature.
- **The keys in the maze** (owner, 22 December 2026, by the question tool), every one changeable in Settings:

  | What | Key |
  |---|---|
  | Move and aim | WASD and the mouse |
  | Cast a spell / melee | left click / right click |
  | Defend | hold the middle mouse button, or V |
  | Jump / duck | Space / Ctrl or C |
  | Sneak | hold Shift, or Caps Lock to keep sneaking |
  | Pick one of the five kinds | 1 to 5 |
  | Step through the five kinds | Q |
  | Slop | Z |
  | Your kind's power (fly, dash, teleport) | E |
  | Health potion / mana potion | R / F |
  | Open and close the talk window | T |

  The mouse wheel doesn't switch kinds: it would get muddled with defending on the middle button. With the talk window open, 1 to 9 say its lines instead of picking kinds; that's all the window takes away. Q still steps through the kinds, Z still switches to slop, and every other key keeps working.
- **The talk window** (owner, 22 December 2026, by the question tool): in the deep road's tunnels, T opens a small terminal window on the first-person screen, with the town's own conversation, the same lines and rules as in town, numbered so the number keys say them. It's for talking with the party mid-fight, which can help in a fight, and for good talk in the safe rooms, which need it anyway. **The fight never stops while it's open:** time keeps going, so talking mid-fight is a risk you choose, the same for every player. Players can hide it. **Not in the arcade:** the arcade's magic shooter has no talk window.
- **Music and sound in first person** (owner, 22 December 2026), in the deep road, slop zones and the arcade's magic shooter:
  - **Six classical pieces as MIDI, one for each kind of the ring and slop,** playing while you're that kind. Openly licensed MIDI or made by us from public-domain scores, as the [sound plan](sound.md) requires. Chosen by the owner (22 December 2026, the last three by the question tool): **ice**, Vivaldi's "Winter" from *The Four Seasons*; **water**, Johann Strauss II's "On the Beautiful Blue Danube"; **fire**, Chopin's *Fantaisie-Impromptu* (Op. 66); **gas**, Saint-Saëns' *Danse macabre*; **electric**, Rimsky-Korsakov's "Flight of the Bumblebee"; **slop**, Mussorgsky's *Night on Bald Mountain*. All six composers died long ago, so the works are public domain everywhere (Chopin in for Falla, whose 1915 piece wasn't clear in every country).
  - **Played by a free MIDI player from free scores** (owner, 22 December 2026): each piece's MIDI is made from a public-domain score (the Mutopia Project's openly licensed engravings, or IMSLP's public-domain ones, each file's licence checked), never a recording or someone else's MIDI file. The game plays it through a free, openly licensed MIDI player: a small software synthesizer that reads a free General MIDI sound bank, so it sounds the same on every computer and runs offline. Which player and sound bank is chosen when the step is built, with the owner, as a new dependency.
  - **The music follows what's coming for you, by weight** (owner, 22 December 2026): at harder moments slops of two or more kinds come at once, so the music has to flow between the pieces and pick the right one for the moment. Each slop near enough to be after you adds **weight to its kind**, by grade on the same doubling as its shield and health: a grade 1 counts 3, a grade 2 6, then 12, 24, and a grade 5 48. So a boss, or one just below it, outweighs a crowd of small ones: one grade 5 beats fifteen grade 1s. The kind with the most weight leads, and its piece plays.
    - **Flowing, not cutting:** when the lead changes, the old piece fades as the new one comes in, at the end of a musical phrase where it can, and the second-heaviest kind can sound underneath, quieter, by its share of the weight.
    - **No flicking back and forth:** a new kind has to stay ahead for a few seconds before the music turns to it, so two kinds of nearly equal weight don't make the music jump.
    - With nothing after you, the piece for your own kind plays, as above.
  - **25 sounds of slops coming for you,** one for each of the 25 slop creatures, so you can tell what's near before you see it, and sneaking players can listen for it.
  - **25 dying sounds,** a ding of its own for each creature when it dies.
  - **25 hit sounds,** each creature's own when it's struck.
  - All made by the game's own synthesizer from seeded numbers, as the base game's sounds are ([sound](sound.md)), so nothing has to be licensed.
  - **The player makes no sound when hit.** Damage shows as marks at the edges of the screen, on the side it came from: **blue for shield damage, red for health damage**. They differ in shape as well as colour, for players who are colour-blind: shield damage as a cracked, faceted edge like breaking glass, health damage as jagged streaks. Both fade as the moment passes.
- **Potions and other items,** found in the maze: some restore health or mana at once, some over time.
- **In the arcade, everyone is equal:** the same stats for every player, so the character's own strength and intellect don't carry over. In the deep road's tunnels they do (above).
- **Not without the mod:** the new-game menu's tooltip says the magic shooter and the deep road need the magical mod.
- **Five against five, with the deep road installed** (owner, 21 December 2026): a player who has the 18+ deep road pack gets extra arcade options: teams of up to five against five, friendly fire on or off, and slop creatures on or off. Without that pack the arcade stays as it is, for everyone. (With slop creatures on it uses the deep road's monsters, which is why it comes with that pack.)

### Careers, skills and adventures (dropped)

Dropped by the owner, 15 December 2026: jobs, skills, mentors and quests are now in the base game ([how a shift plays](workplaces-and-economy.md), [mentors](mentors.md), [quests](quests.md)), so this pack's idea is covered there.

## Order

Procedural towns and their residents come first, before every mod (owner decision, 1 December 2026): the base game is done first. See [procedural towns](procedural-towns.md).

1. ~~The content loader, which every mod needs.~~ Built 30 November 2026.
2. The murder mystery mod. Planned in [its own plan](murder-mystery.md). Step 1, death for mod towns, is built. The victim is one of the town's residents, so it builds on [procedural towns](procedural-towns.md).
3. The grown-up mod: sex and drugs. Its sub-packs (kink, burlesque and cabaret, clubs and inns) come after it, since each needs it.
4. Hedge magic, the second example, and a check that mods stack (owner request, 2 December 2026: “top priority”). *Built (see “Stacking” below).*

**The order from here** (owner, 15 December 2026). Each pack comes once the base-game work it waits for is done: (16 December 2026: each pack now has its place in the [roadmap's numbered order](roadmap.md#the-order-from-here-owner-16-december-2026), right after what it waits for.)
1. **Foodie**, with its vegan side and the non-vegan slaughter chain: after growing and recipes as data ([growing](growing.md)).
2. **Harsh weather, house fire and building,** together, since each gives the others work: after materials, and the fire station and builder's yard.
3. **Arts** (on by default).
4. **Health.**
5. **Schooling.**
6. **Birdwatching.**
6a. **Reptiles and amphibians** (owner, 17 December 2026), right after birdwatching, sharing its region and climate lists.
7. **Political:** after the council.
8. **Hunting and fishing.**
9. **The Card Room:** after the casino ([card room](card-room.md)).
10. **The first-person fight maze:** after the base arcade's maze.
11. **Faith and spirit,** last (owner, 15 December 2026).

**Alongside, when ready:** the adults-only packs (grown-up, brawler's and expletives) and hard life. Each is ready once what it changes exists, such as fighting as a choice for the brawler's pack.

**Dropped:** careers, skills and adventures (covered by the base game).

## How a mod reaches the game

Built on 30 November 2026: a pack can carry a `lists.json` that changes the base game's basement reasons, keepsakes and quest wants, and `-mod PACK_DIRECTORY` starts a new save with it. The format and rules are in the [content pack guide](../content-packs.md#lists). The loader does what this plan asked:
- It reads a pack's lists as untrusted data (`internal/content`).
- It checks every entry, and the save records the lists themselves and which packs and versions made them, so replay stays exact without the pack files (`internal/simulation/content.go`).
- A mod's entries add to the base list by default. A mod can choose, for each list, to change or replace the base entries instead (owner decision, 30 November 2026).

More lists, such as names, items and the narrator's lines a mod needs, join as the example mods need them.

Making and stacking mods (owner request, 1 December 2026: mods must stack, load easily as a game starts, and be neat enough that anyone can make one):
- `newmod ID` starts a pack in `mods/` from a template.
- `mods` lists the packs the game can find.
- `-mod` takes a pack's ID as well as its directory, and loads the packs it depends on without being asked.
- `packcheck` takes an ID too.

The guide is in [Making a mod](../content-packs.md#making-a-mod).
- **Loader.** A pack named by ID was found in `mods/` before `content/`. A pack and the pack it depends on stacked: the dependency loaded first, and the pack changed an entry the dependency had added. Naming a pack twice, a pack that doesn't exist and a missing dependency were reported. A directory still worked. The list showed every pack, sorted, with what each changes. A new pack from the template loaded as it was, and the template never overwrote a pack or took a bad ID. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** `newmod my-town` started a pack. Given a dependency on the example pack, `mods` listed it with what it needs and changes, and `-mod my-town` made a game with both packs, in order. A second `newmod my-town` was refused. [Terminal test](../../cmd/sloptown/mods_test.go)

Results:
- **Simulation.** A pack added a basement reason and a keepsake and changed a quest want, without touching the base lists; a second pack replaced the keepsakes. No packs gave the base lists, and a town made through them matched one made without. Adding an existing ID, changing a missing one, an unknown mode, an empty edit, a bad ID, a control character, a line break, a placeholder other than `{host}`, text too long or empty, an ID repeated within a pack, and the same pack twice were all rejected. A super hard town made with a pack that replaced every list told the pack's story, asked for the pack's want and gave the pack's keepsake, with its own words when used; it recorded the pack and restored. A tampered keepsake, or a home reason missing from the saved list, was rejected. A want the town couldn't supply left the town without a quest. [Simulation checks](../../internal/simulation/content_test.go)
- **Loader.** The example pack and the metadata-only smoke pack composed. Packs came after their dependencies and otherwise in ID order; a missing dependency, a cycle and a pack chosen twice were rejected. Unknown lists or fields, trailing data, a non-object, a bad entry, an oversize file and a linked file were rejected. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** A save made with `-mod` named its pack in `difficulty`, and still did on a visit without `-mod`; a plain save named none, and a pack that wouldn't load stopped the start with the reason. [Terminal test](../../cmd/sloptown/mods_test.go)
- **Existing tests.** The quest and home tests now use the exported entry types and the town's own lists. `packcheck`'s tests are unchanged, and its output line is the same.

The `go test ./...` suite (internal/simulation 122 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Adult packs are a separate download (owner decision, 14 December 2026)

Every 18+ pack (the grown-up pack, and any other marked adult) never ships with the game. It's downloaded separately, from its own page with an age warning, where the store or host allows that (an age-gated store page or a release page with a clear warning). The player puts the files in the game's mods folder, and only then does the pack show up to be ticked. That's the same way anyone adds their own mod or someone else's, so it needs nothing special beyond:
- **A mark in the pack.** A pack says it's for adults in its own file; the game shows that on the list, asks once to confirm before ticking it, and never ticks it by default or puts it in a shipped bundle.
- **Nothing adult in the base download**: not the pack, its words or its art. packcheck refuses to bundle an adult pack into the release.
- **Saves say so.** A save made with an adult pack names it, so a town isn't opened without it by surprise.

**Gatekept as far as we can, the way stores do it** (owner, 15 December 2026):
- **Its own store item.** Each adult pack, or one adult download holding them all, is a separate item on the store: its own page or downloadable add-on, never part of the base game's page or download.
- **The store's own adult gates.** Its page is marked with the store's mature-content descriptors and sits behind the store's age check, so the store hides it from anyone who hasn't confirmed their age or who filters adult content out. The same goes for every other place it's offered: an age-confirmation page and nothing adult shown before it.
- **Easy once you're 18+ on the store** (owner, 22 December 2026): for a player whose Steam account has passed Steam's age check, getting the adult packs is as easy as any add-on there: one click on the add-on's page, and Steam installs it into the game's mods folder by itself, with no copying files by hand. It's installed **once per device**; after that the pack is simply on the list to tick (still asked to confirm once, as above). Copying files into the mods folder stays the way for anyone getting a pack from elsewhere.
- **No adult words or pictures anywhere else:** not on the base game's page, its screenshots or its trailer, and not in the base game's files, menus or help. The base game never mentions what an adult pack contains.
- **In the game, a second check:** the first time an adult pack is ticked, the game asks the player to confirm they're 18 or over. A save with one names it, and opening that save asks again on a new machine.
- **Multiplayer:** a server with an adult pack says so before anyone joins, and joining asks for the same confirmation ([difficulty in parts](difficulty.md)).

**Where the adult files are kept** (owner, 18 December 2026). The adult pack files live in their own local git repository beside the game, at `../slop-town-adult` from the game folder, with no remote until the owner chooses one. Nothing adult goes in the base game's files or its download. The game's `mods/` folder is ignored by git, so the packs are linked there to play and to check. The base repository only gets the plain machinery: the adult mark, the age check, a way for a pack to bring its own lines, and mild drink.

**Built, 18 December 2026: what every adult pack needs.** A pack may set `"adult": true` in its manifest; absent means no. The game asks once to confirm the player is 18 or over, and asks again when a save that names an adult pack is opened on a new machine. The question names no pack and describes nothing the pack contains. The save keeps which packs were marked adult. `packcheck -release` refuses an adult pack, and a pack that needs another is refused when that other pack is missing. A pack can bring lines of its own in `lists.json`, checked like a voice line; an id the game already tells is refused. Played in a village on seed 42: the question came first, a yes began the town, `difficulty` named the pack, and opening the save on the same machine did not ask again. Build, vet and the short tests passed for content, packcheck, simulation and the terminal.

## Bundles (owner request, 14 December 2026)

With many packs, some stack better than others. Named bundles say which go together, so a player can pick one and a modder can make their own. Not designed in detail or built.
- **A bundle is a small file:** a name, a line about what kind of town it makes, and its packs in order. It holds no content of its own. `-mod` takes a bundle's ID like a pack's, and `mods` lists bundles with their packs.
- **Packs say how they get on.** Beside "depends on", a pack can say what it **goes well with** and what it **doesn't work with** (two governments, two harsh climates). Bundles are built from these.
- **packcheck checks a bundle:** every pack is there and loads, the order respects dependencies, nothing it holds clashes, and a town made from it on a few seeds validates and saves. A bundle that passes can be shared.
- **Bundles that ship with the game,** each checked on every release (names agreed by the owner, 16 December 2026):
  - *The base game*: the arts pack only, ticked by default; untick it for the bare base game.
  - *A whodunit*: the murder mystery.
  - *Hedge and hearth*: hedge magic with the mystery (already shown to stack).
  - *A hard winter*: harsh weather with fishing and trapping.
  - *Old town*: arts, and faith and spirit.
  - *Grown-ups only*: the grown-up pack, with "Your own art" (the arts pack's 18+ add-on), never in another shipped bundle.
  
  **Proposed (15 December 2026); the owner kept these names (16 December 2026), and any can be renamed after playing:**
  - *Storm and rebuild*: harsh weather, house fire and hedge magic. Disasters, and the town putting itself right.
  - **Building stays its own pack** (owner, 15 December 2026), not folded into a bundle. Other packs can name it as a dependency instead, so turning one on loads building too, the way `-mod` already loads a pack's dependencies. Which packs need it, and which only go well with it, is decided with each pack. House fire, for one, still works without it, because the council repairs.
  - *Kitchen garden*: foodie, birdwatching and arts. Growing, cooking and quiet hobbies.
  - *Civic life*: political, faith and spirit, schooling and health. A town that argues, believes, learns and gets ill.
  - *The wild edge*: hunting and fishing, harsh weather, birdwatching, and reptiles and amphibians (added 17 December 2026).
  - *Card night*: the Card Room and the murder mystery.
  - *After dark (18+)*: grown-up, brawler's, expletives and hard life. It isn't shipped with the game: it comes only inside the separate adult download, behind the same gates.
- **Making your own.** `newbundle ID` starts one from a template, and the [content pack guide](../content-packs.md) gets a section on bundles, so other people can make and share theirs.

## A mod's lines are templates (owner, 21 December 2026)

The owner, 21 December 2026: the word and conversation work "is the main part of slop town, we make this good everything else will be good"; every new mod's own lines get the same work. So each mod in this list, when it's built, writes its lines as templates with word slots and reads every list filled in every line (see [content packs](../content-packs.md), "A pack's own lines get word slots"). A mod's plan names its lines and lists before it's built; its done-note says they were read.

Several mods may change only speech. How their lines merge, and which wins, is settled with the owner at roadmap step 13 (owner, 21 December 2026). With several ticked, each person talks in one of them, drawn by the seed (not by nature), and the player can pick their own character's; every speech mod is vetted first.

## Mods work together (owner rule, 14 December 2026)

"All the mods need to be synergistic." A mod should make others richer when they're on together, not just sit beside them. The owner's examples:
- **Magic** helps you gain crafting abilities, helps rebuild after harsh weather, and helps with house building and crafting.
- **Harsh weather** damages things in town: houses, shopfronts, roads and stock. That gives the **house building and construction** mod work to do, and it **disrupts the supply chains**.
- **A house fire** mod damages a home the same way, and building, magic and neighbours' help all play into putting it right.
- **The foodie** mod brings many three-part supply chains ([growing](growing.md): real produce from the base game, recipes from public-domain cookbooks, the Wikibooks Cookbook and our own). One dish could need seven of them (flour, eggs, butter, herbs, fish, salt and so on), each able to break and be mended, so a storm upstream can empty a café's menu.
  - **A vegan option (owner, 14 December 2026):** "this mod could be popular, because it will use the supply chains a lot." Every dish can have a vegan version, with its own chains: oat milk, beans and tofu, nut butters, aquafaba for eggs. Some townsfolk and players are vegan, seeded like any other trait, never assumed. Others are curious, or don't care. A vegan's dishes wait on their own chains, so a broken oat-milk delivery empties a vegan café's menu but not the butcher's. **Vegan-only towns (owner, 14 December 2026):** in single player the player can choose a vegan-only town at the start of a new game, and in multiplayer a server can be set up that way. Then **the whole town has only vegan food**: every shop, menu, recipe, supply chain and meal at home, for everyone in it, townsfolk included. In any other town there's always a vegan option, whatever else is on. In the base game, meat comes from the food eggs, the hamburger, bacon and nugget eggs the coop's animals lay each morning ([food and sleep](food-and-sleep.md)). Nobody is slaughtered. **The coop stays wholesome (owner, 14 December 2026):**
  - **Make-believe on purpose.** "It doesn't really have to make full sense." The animals feel better after laying an egg.
  - **Townsfolk and players can remark on the silliness:** a seeded line now and then from someone puzzling over where a hamburger egg comes from, or someone who's stopped asking.
  - **In a vegan-only town** the coop's animals lay plant-food eggs and vegan eggs instead.
  - **In any other town** the coop lays hamburger eggs and the rest, as now.
  - **Slaughter and a butcher's supply chain are a mod,** for players who want that chain in their town. The base game has none.
  
  The butcher's and fishmonger's stay in the base game, selling egg meat. The non-vegan foodie pack changes them to the slaughter chain (owner, 14 December 2026). It stays part of that pack, not a pack of its own: farm animals are raised, and a slaughterhouse and butcher's chain replace the food eggs, told plainly, not gorily (owner, 15 December 2026).
- **Hunting and fishing with the foodie pack (owner, 17 December 2026):** "the hunting and fishing mod should work with the foodie mod like you get new recipes and new supply chains." With both on, the catch is a food like any other: the fish and game the hunting and fishing pack lists are ingredients the foodie pack's recipes can call for, so new dishes become cookable (a fish pie, a venison stew, from the same public-domain and own recipes), and the angler, hunter and trapper are the first link of new three-part supply chains to the fishmonger, the game dealer, the inn's and the restaurant's kitchens. Neither pack names the other: the hunting and fishing pack adds foods and suppliers to the shared lists, and a foodie recipe that needs a food nobody in town can supply simply isn't offered. A vegan-only town keeps its plant-food eggs, and its anglers let the catch go.

How that works without mods knowing about each other:
- **Mods talk through the base game's shared systems, never to each other directly.** The shared systems are:
  - materials and the condition of things ([materials](materials.md));
  - crafting and mending;
  - supply chains as data ([supply chains](supply-chains.md));
  - skills and stats;
  - places and buildings;
  - money;
  - the council ([council and care](council-and-care.md));
  - the town's story;
  - food, the toilet, tiredness and breaks, which an activity joins by describing itself as data ([body needs](body-needs.md)).
  
  A mod adds to these lists and rules. Another mod picks up what it added because it reads the same lists.
- **So the base game needs those systems first**, general enough for mods to plug into:
  - **Damage and condition** for buildings and things: worn, damaged, broken, burnt. Anything can cause it (weather, fire, a fight), and anything can fix it (mending, building, magic).
  - **Crafting recipes as data**, so magic can add a way to make things and a foodie pack can add dishes.
  - **Chains with more than one input**, so a dish waits on all its supplies.
  - **Skills as data**, so a mod can add one, and another mod can speed it up or teach it.
- **Agreed by the owner (14 December 2026):** the four shared systems above go in the base game. They belong with [materials](materials.md), which already plans condition, mending and crafting. Supply chains with several inputs follow on from chains as data ([supply chains](supply-chains.md)).
- **Each mod says what it gives and what it uses:** for example, "causes damage", "mends", "adds chains", "adds recipes". Packcheck and the bundles list ([bundles](#bundles-owner-request-14-december-2026)) can then show which mods feed each other, and a bundle can be built around them.
- **Every pair still works apart.** Harsh weather without the building mod still damages things, and they're mended the ordinary way. Magic without harsh weather still helps with crafting.



## Servers, each with its own mods (owner, 14 December 2026)

"For multiplayer there could be a vegan server. There could probably be a bunch of different private and public servers, so people can have all the different mods."
- **A server has its own packs and settings,** set by whoever runs it: the bundle it loads, its difficulty, and choices like vegan-only food. Players see what a server runs before they join.
- **Public and private.** Anyone can run a server, public or private, invite-only for friends. Communities gather around the mixes they like: a vegan server, a harsh-weather server, a magic-and-mystery server.
- **The same packs as single player.** A server's packs are the ones a single-player game uses, so a player can try a mix alone before finding a server for it. Packcheck and bundles ([bundles](#bundles-owner-request-14-december-2026)) tell a server's owner the mix fits together.

## Stacking (2 December 2026)

The owner asked for a stacking check first: the base game, the mystery alone, the magic alone, and both together on seed 42, with a test that each mod adds only its own things, then printouts of the stacked town.

- **The test.** `TestModsStack` makes twelve seeds four ways from the real pack files in `content/`. With the mystery and its weapons taken away, the town is made of the same things (layout, people and names, homes, families, businesses, street, past, hopes, keepsake and things) whether the mystery joined the base game or the magic town. Naming the packs in either order gives the identical town. The magic town has no mystery and no death, and its street and businesses come from its own lists. The mystery's values list leans its people toward honesty, which shifts their trust a little; the test leaves such inner numbers out, as they are the pack's own doing. [Stacking checks](../../internal/content/stacking_test.go)
- **Printouts.** Seed 42 with hedge magic alone, and with both mods: the first day is the same apart from the mystery's two things. The magic town's book is told after A Midsummer Night's Dream, and the stacked town's after Hamlet. [Printouts](../printouts/README.md)
- **Found while playing.** Meeting six people filled the six places in a day's story and pushed out the errand. From content version 103 (`stackVersion`, [stacking.go](../../internal/simulation/stacking.go)), a day's meetings share one place. [Recap checks](../../internal/simulation/foundation_test.go)

The `go test ./...` suite (internal/simulation 380 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Questions for the owner

1. ~~Should a mod's list replace the base list or add to it?~~ Settled on 30 November 2026: a mod adds to the base by default, and can change the base as an option.
2. ~~Should drinking tie into feelings and relationships?~~ Settled on 30 November 2026: drinking changes levels such as charm, intellect, strength and how outgoing someone is, with a small roll to go the opposite way, and opens funny lines whose results differ. The mod carries its own narration.
3. ~~Which example mod first?~~ Settled on 30 November 2026: a murder mystery mod first, then the grown-up mod. See “Order”.
4. ~~Charm, intellect and strength aren't levels yet. Add them first?~~ Settled: all the levels belong in the game in time; see [stats](stats.md).
5. ~~How do polyamory and ethical non-monogamy work in the grown-up pack?~~ Settled on 18 December 2026: both an open agreement, pair by pair, and a household of three or more. See “A grown-up mod”.
6. ~~Where are the adult files kept?~~ Settled on 18 December 2026: their own local git repository beside the game, with no remote until the owner chooses one. See “Where the adult files are kept”.

The `go test ./...` suite (internal/simulation 133 s), the phase 0 check script and the seed-42 smoke command passed for this change. The smoke hash repeated unchanged.

## Every pack's lore in the base game (owner, 22 December 2026)

Whatever packs are on, the base game's townsfolk know of the worlds every pack brings, as lore, rumour, history and wishes, never as fact they've seen. The Underslop and the deep road are talked of already (`threads.go`). The same holds for all the others: ghosts in a town with no ghosts and ghouls pack, magic in a town with no magic, and the everyday packs too: someone wishing they could do something about their nails ("I wish I could make my nails look cute"), or that there were a builder's yard to fix the roof. It's also how the eras and differences between towns are explained: different histories, different tellings. With the pack on, the lore turns out to have something in it; without it, it stays talk. Each pack's lore is a thread kind or word lists of its own, opened by those with a reason by nature and their past, as the Underslop's is. **When:** much later, around roadmap step 18 (owner, 22 December 2026), not straight after the word batches.

