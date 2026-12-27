# Rich talk

Owner, 21 December 2026: "a game with a lot of word choices and lines and tons of deep follow-up with conversation loops and nested slots, and the slots are all 10–50+. Think of it this way: what if you got to play in the game in a huge town with other different AI agents in there … if you were limited to only the Slop Town communication you would want that Slop Town communication to be rich."

## The test

Picture an AI agent living in a big town among other AI agents, able to talk **only** through Slop Town's own conversation: no free typing. Could it say what it means, and be understood? Could two agents hold a conversation nobody scripted? Every talk feature is judged by that. Townsfolk, the player and later the [AI adapters](ai-adapters.md) all use the same conversation, under the same rules.

Two things decide it.

## 1. How many ways a line can be said

That's the [word slots](richer-words.md#word-slots-the-mechanism-16-december-2026).

- **Lists of 10–50+ words** where a line is seen often (up from the 8–12 aim of 21 December 2026). With 8–12, people start to sound alike after a few days in a big town; with 30–50, and nested slots, one line has thousands of forms.
- **Nested slots:** a list's words carry slots of their own, so a phrase picks a word that picks a word.
- **Fit before length.** Every word in a list must fit every line that uses it. A long list is often a **tagged** list (rough, warm, old-timey, by mood or nature) rather than one pile of near-synonyms, so length never costs sense.
- Checked as now: `TestEverySlottedLineReads` writes every filled line to read, and the word report (`internal/storage/lexicon/report.py`) shows list sizes, nesting and the lists to lengthen.
- The same for every mod's lines and every speech mod ([richer words](richer-words.md#the-words-follow-the-mods-owner-14-december-2026)).

## 2. How many things can be said

Variety of wording isn't the same as having something to say. This matters more, and it's where the game is thinnest now. A turn of talk is **an act about a topic**, worded through the slots:

- **Topics:** a particular person, place, event, object, rumour, feeling or plan that the speaker actually knows of (from their own notebook, never the world's), not just "chat".
- **Acts:** ask, tell, answer, promise, refuse, apologise, thank, tease, confide, lie, warn, invite, agree, disagree, change the subject, end the talk.
- **Follow-up loops that remember:** "you said yesterday you'd…", "did you ever find…?", "I told her what you said." A loop can run for days and ends well, badly, or just fades ([follow-ups](follow-ups.md)).
- **Answers that depend on who's asked:** how close the two are, how each feels today, their nature and [shadow side](shadow-sides.md), what each knows, and who else can hear.

Put together, a chosen act about a chosen topic, worded through long nested slots, gives talk that isn't scripted.

## How it's built

1. **The word batches carry on** (the words work, now): the busiest lists grow towards 30–50, tagged where fit needs it, and more lines become nested slots. No mechanics change.
2. **This plan, talked through with the owner before any code:** the list of topics and acts, how a loop is stored and ended, how a reply is chosen from what the speaker knows and feels, and how it looks in the terminal (choosing an act, then a topic) without a wall of options. Then it's built in roadmap step 5, Talk and relationships, as a design change, not more words.

### The owner's answers (22 December 2026)

Asked with the question tool after word batch 15:

- **Choosing what to say: act, then topic.** A short list of acts first (ask about…, tell about…, promise…, confide…), then a topic from your own notes. Two small menus instead of one long one, and typing works too ("tell Ana about the fire").
- **How long a loop stays open: seeded per person.** Each person forgets at their own pace: some bring it up a week later, some drop it after a day. A loop can end well, badly, or just fade.
- **Lying is an act in the base game, and it can be found out.** Anyone, player or townsfolk, can say something untrue about a topic. Someone who knows better can catch it, and it costs trust when they do. People with the "denying things" [shadow side](shadow-sides.md) lean that way more.
- **When: at roadmap step 5**, Talk and relationships, as the plan says. The word batches carry on until then.

### Your own words, now and then (owner, 22 December 2026, by the question tool)

**Only among several players** (owner, 27 December 2026: "no free text in single player"). The single-player game offers no typed words to people and takes none, letters included: a letter goes in the words the town offers (`cmd/sloptown/typed_off.go`). What follows is for multiplayer. Two guardrails were added the same day: **slurs are always refused**, even with the expletives pack (`typed_words.go`), and **the typing box says townsfolk only catch some of it**.

Asked whether a player, or an AI agent playing one, can really express themselves only by choosing lines: the answer was no, so typing your own words is added, held back so the lists stay the main way to talk.

- **Earned, not always there.** Now and then a player gets a **free line**: a chance to say something in their own words. When it comes depends on their mood and nature and what's happening around them, seeded like everything else, so it's never on a timer.
- **0 to 3 a town day**, by the same seed, and each free line holds at most **280 characters**.
- **Swearing in a free line** (owner, 24 December 2026): without the expletives pack, swear words in a typed line are refused before it's said; with the pack, it's judged like any rough line ([mods](mods.md#an-expletives-pack-18)). **Built, 27 December 2026** (`typed_words.go`): caught when it's spelt out, drawn out, spaced out, starred or typed with figures, in typed greetings too. A refused line doesn't use up a free line. `TestSwears`, `TestATypedSwearWord`.
- **Who reads it.** Other players and agent players see the exact words. Townsfolk run offline, with nothing inside that can read anything at all, so (proposed, to settle when it's built) they take what they can from it: the act (ask, tell, promise, confide, lie), a topic from what they know, and the tone. What they can't make out, they meet as words they didn't quite follow, by their nature: a polite nod, a puzzled look, a "Sorry?".
- **How townsfolk make sense of it** (owner, 22 December 2026, settling the proposal above): two things, and nothing that pretends to read.
  - **Markers.** The speaker tags a free line with what it is (ask, tell, promise, confide, lie, joke, warn, invite…) and, if they like, a tone (warm, cross, teasing…) and a topic from their own notes. A marker is a choice, like picking a line, so it's checked as any act is: a lie marked as a lie is a lie to the listener only if they can catch it.
  - **A word scan.** The line's words are matched against seeded key-word lists (names of people and places the listener knows, topics, feeling words, "please", "sorry", "promise"), so a listener seems to understand a little: they pick up a name or a place, a mood, a thanks or an apology. What the scan finds only adds to the marker, never overrides it; a line with no marker and nothing the scan knows is met as words they didn't quite follow, by their nature. The lists are lexicon word lists, so packs and regions add their own, and they're the same for every listener, never a hidden reading of the player.
- **Words can be overheard** (owner, 22 December 2026): a free line is said aloud, so townsfolk within earshot can hear it, keep it, and pass it on to someone else, players outside the speaker's party included, as any overheard talk spreads. It's the same hearing the base game already has for group talk and rumours: anyone listening nearby, player or townsfolk, hears what's said around them. Only behind closed doors is it safe from them.
- **Kept as an event,** as every accepted AI proposal is, so a town's record shows what was said.
- **On every server's rules.** Typed words are filtered by the server's settings (and never carried between 18+ and other servers, which are kept apart in any case), with a way to report a line.
- **When: with this part 2, at roadmap step 5**, beside choosing an act then a topic.

Rules that hold throughout: same rules for players and townsfolk; only what the speaker could know; seeded and varied per person; offline; nothing forced (a loop can be missed or dropped).

## Part 2: the design (draft, 22 December 2026, for the owner to go through)

Written after looking at what the game has now, so part 2 builds on it rather than beside it.

### What's there already

- Every line already carries a **topic, an intent and a tone** (`SpeechLine`), and what's said goes into the listener's notebook with who said it, so news spreads (rumours, hearsay, corrections).
- **Threads** (four lines deep) and **loops** (heart-to-heart, argument, gossip, banter, comfort and the rest) run several turns, and a thread asked about can be **come back to on a later day** ("did it happen?").
- **Kept memories** come back when someone's asked what's on their mind; **lies** can be found out and **confronted** (a made-up rumour, a culprit's alibi), costing or winning back trust.
- **Humour** steps 1 to 5: a seeded sense of humour, jokes and teasing that land or fall flat, funny moments retold, in-jokes, old public-domain jokes.

### What's wrong with it now (seen in play, 22 December 2026)

- **"Tell them about…" is a wall:** one line per notebook entry, 28 and more in a shop on the first morning, most of them "I saw X out and about". Nothing groups them, and nothing says what you're doing (telling, warning, promising).
- **"Ask them about…" has five general questions** and nothing about a particular person, place or happening.
- **Talk is wide but not deep** outside the loops: one line, one reply. A playtest line, "Can you give me a hand?", got "All right. Here's what we'll do." and the talk ended.
- **A bug:** "Small talk…" offered a line reading "gossip open", a word-list name shown where the line should be.

### The design

1. **Topics, from your own notebook.** What you can talk about is gathered from what you know, never the world's: **people** (each person you know of, with what you've seen or heard of them), **places**, **happenings** (a fight, a death, a sighting, a funny moment), **things** (a keepsake, a lost glove), **rumours**, **plans** (yours, or one you were told), and **your own feelings**. One topic stands for all your notes about it: "Kai Tanaka" holds that you saw them out and about, that their lips pressed thin, and that Samuel told you something about them. Topics about the person you're talking to, about people nearby, and fresh ones come first.
2. **Acts.** ask, tell, answer, promise, refuse, apologise, thank, joke, tease, confide, lie, warn, invite, agree, disagree, change the subject, end the talk. Not every act fits every topic: you warn about a person, place or happening; promise a plan or a favour; confide a feeling or a secret; lie about anything you could tell.
3. **The menu: act, then topic** (owner's answer). Talking to someone shows the acts that fit now, then the topics for that act, then the line, worded through nested slots. The ready-made lines (hello, a phone number, walk with me, the loops) stay, under the act they belong to. Typing works too: `tell Ana about the fire`, `ask Ana about Kai`, `warn Ana about the dog`, `promise Ana help tomorrow`.
4. **Answers that depend on who's asked.** The reply is a check with modifiers (owner's rule, never a coin flip) from: what the listener knows of the topic (their own notebook), how they feel about the speaker (warmth, trust), their nature and shadow side, today's mood, and **who can hear** (people nearby make them careful). They answer with what they know, say they don't know, refuse, change the subject, ask back, or lie if that's their lean. What they tell goes into the asker's notebook as hearsay, from them.
5. **Follow-ups that run for days.** Some acts open a loop between two people about a topic: a promise, a question that couldn't be answered, a plan, a confidence, a warning. Each person keeps it in mind for a seeded time (owner's answer: some for a week, some a day), and it comes up in a later talk ("You said you'd…", "Did you ever find…?", "I told her what you said"). It ends **well** (the promise kept, the answer found), **badly** (broken, or a lie found out) or **fades**. Each person keeps a few at most. The thread's come-back-later is folded into this.
6. **Lies, and catching them** (owner's answer: base game, catchable). A lie is telling something about a topic that the speaker's own notes say isn't so: a sighting that didn't happen, saying you weren't somewhere, saying you don't know. The listener may catch it at once (a check: what they know against what they're told), or later, when something they see or hear says otherwise; then the confronting that exists already takes over. Caught, it costs trust; the "denying things" shadow side leans toward lying.
7. **Humour in the acts** (owner, 22 December 2026: humour's leftover work goes in step 5): **joke** and **tease** become acts about a topic (a joke about the weather, a tease about the lost glove), landing by the listener's sense of humour as now; a funny moment is a topic to retell; an in-joke comes back as a follow-up between the two who shared it. Humour's own **step 6, the grown-up pack's changes** (drink making jokes easier and riskier, the maudlin drunk, the pack's own lines), is built in this step too, behind the pack's theme as the adult work is.
8. **Free lines** (above): earned, 0 to 3 a town day, 280 characters, read by markers and a word scan, overheard and passed on, kept as an event.
9. **The same for townsfolk.** They choose an act and a topic by their nature, needs and what's on their mind, through the same rules, so their talk among themselves makes the same notes, loops and lies.

### How it's built, in commits that can each be checked

1. Topics from the notebook, and the act-then-topic menu, replacing the flat "Tell them about…" and "Ask them about…"; typing `tell NAME about TOPIC` and `ask NAME about TOPIC`. Fix "gossip open".
2. Answers by check, from the listener's own knowledge, passing on what they know.
3. Follow-up loops with seeded memory, ending well, badly or fading; the thread's come-back folded in. The "give me a hand" ending looked at here.
4. Lies and catching them.
5. Joke and tease as acts on a topic, in-jokes as follow-ups; then humour step 6 behind the grown-up pack's theme.
6. Free lines, markers and the word scan.
7. Townsfolk choosing acts and topics by the same rules, checked over a few days in a full town.

**Done when:** an agent talking only through the game can ask a particular person about a particular person or happening and get an answer that depends on what that listener knows and how they feel; a promise comes back days later and ends well or badly; a lie can be caught at once and later; the talk menu never shows a flat wall of lines; townsfolk do all of it among themselves; the short tests pass.

### The owner's answers to the draft (22 December 2026, by the question tool)

- **Promises: only what the game can check.** Meet at a place and time, bring or give a thing, help with a task, keep a secret, pay back money. Kept or broken is settled by what happens, for the player and townsfolk alike.
- **Which note is told: pick, or let it choose.** After the topic come the notes about it, freshest and most telling first, with "whatever seems worth saying" at the top, which picks by the speaker's nature and what the listener would care about. Three short menus at most: act, topic, note.
- **Secrets can be passed on, at a cost.** Anyone can tell on a confidence. If the one who confided it finds out (overhears it, or it comes back round), trust drops hard and it's kept as a memory. The loyal rarely do it; gossips more.
- **All the acts, always, in the same order.** The first menu always lists every act in one fixed order, so each is always in the same place; one that can't be used just now says why when chosen (nothing to tell, nothing promised to ask after).

With these the design is settled and building starts, in the order above.

### Built: step 1, first part — topics in "Tell them about…" (22 December 2026)

- **Topics from the speaker's own notebook** (`talk_topics.go`): each note goes under who it's about, and a person with several notes gets a topic of their own, opening to "Whatever seems worth saying" (the most telling note, else the freshest) and then each note, freshest first. A topic with one note is that note.
- **Faces merely seen share one topic,** "Who you've seen about…", so the plain "I saw X out and about" lines no longer make a wall. Counted on the owner's save, talking to someone in the fishmonger's on the first morning: "Tell them about…" went from 44 lines to 15.
- **Submenus inside submenus** in the terminal and the page: a group is a path (`GroupStep`), numbered level by level, so every line keeps one number of its own and a one-level menu numbers as before (`talk_groups.go`). A menu label can differ from the words said (`DialogueChoice.Label`).
- **Fixed:** a conversation loop whose words a save doesn't have is no longer offered under its list's name ("gossip open" in Small talk on a save made before the gossip lists).
- Tests: `TestTellTopics`, `TestNestedTalkGroups`.
- **Next in step 1:** the act menu (every act, always, in one fixed order) and asking about a topic.

### The owner's answers on the act menu (22 December 2026, by the question tool)

- **Three more acts: Greet, Chat and Offer.** The fixed order is Greet, Ask, Tell, Answer, Chat, Offer, Promise, Refuse, Apologise, Thank, Joke, Tease, Confide, Lie, Warn, Invite, Agree, Disagree, Change the subject, End the talk. Hello goes under Greet, the talk loops (heart-to-heart, banter, gossip, flirting) under Chat, offering help under Offer.
- **An act joins the menu once it's built,** in its fixed place, so nothing shows that can't be done yet. A built act with nothing to say just now still shows, and says why when chosen.

### Built: step 1, second part — the act menu (22 December 2026)

- **Opening a talk lists the acts** (`opening_menu.go`), always in the owner's fixed order, the built ones only: Greet, Ask, Tell, Answer, Chat, Offer, Apologise, Joke, Confide, Invite, Disagree. Promise, Refuse, Thank, Tease, Lie, Warn, Agree, Change the subject and End the talk join in their places as each is built.
- **Every line goes under its act,** by what it is (a greeting, a question, telling, an answer, offering help, an invitation, confronting a lie); a topic opens inside Tell, and a tone inside its act ("Gently…", "Bluntly…").
- **An act with nothing just now says why** when chosen ("There's nothing you owe them an apology for."), and nothing is said and no time passes.
- **Every submenu folds,** even with one line, so the acts are always where they were.
- Played on the owner's save in the fishmonger's: 11 acts; Tell opens to the topics; Answer, Chat, Apologise and Disagree say why.
- Tests: `TestTheActMenu` (replacing the old long-list test), `TestTellThemAboutFoldsAndOpens` updated. `openingMenuSize` is gone, so it's off the constants list.
- **Next in step 1:** asking about a topic (`ask NAME about TOPIC`), then typing `tell NAME about TOPIC`; then step 2, answers by check.

Full check at `e7e8dece` (22 December 2026): `go test -short ./...` clean.

### Built: step 1, last part — asking about a topic, and typing it (22 December 2026)

- **Ask… › About someone…** lists "What do you know about NAME?" for each person in your own notebook, freshest first (`talk_topics.go`). The answer comes from the listener's notebook: the most telling thing they have on that person, else the freshest, else "I don't know much about NAME." Step 2 turns this into a check on what they know and how they feel about you.
- **Typing:** `ask NAME about SOMEONE` and `tell NAME about SOMEONE`, by full or first name, any case. The simulation matches the typed name to a line on offer (`byName`), so any front end can use it. Telling picks the most telling thing you know of them, and a face merely seen only when there's nothing more. A name you know nothing of says "You don't know anything about them to go on." and takes no time.
- Each line that tells of someone carries who it's about (`DialogueChoice.About`).
- Played on the owner's save: `ask Marisol about Samuel Shah` ("I don't know much about Samuel Shah."), `tell Marisol about kai` ("I saw Kai Tanaka's lips press thin."), `tell Marisol about samuel` ("I saw Samuel Shah's jaw tighten.").
- Test: `TestAskAndTellAbout`.
- **Step 1 is done.** Next: step 2, answers by check from the listener's knowledge.

### The owner's playtest notes and answers (22 December 2026)

What people tell each other about others is trivial ("I saw this person sit down"); it should be at least seeing someone at a hobby or catching a bug. Answers by the question tool:

- **Unasked, only news.** Offering news unasked, to the player or each other, needs it to be worth telling: hobbies, bugs caught, wildlife, games and shows, a feeling on a face, falls, fights, kindness, arrests, something taken on the sly. Asked directly about a time or a person, people still answer with the small things, so a mystery's clues still work.
- **The same rule for the player:** the small things leave the Tell menu, and still come out when someone is asked.
- **A busier town**, all three: townsfolk doing more in sight (hobbies, errands, chores, bug hunting, wildlife watching out in the street); more said aloud between townsfolk nearby, to overhear; and the "around you" lines saying what nearby people are busy with, not just where they stand. Built after "worth telling", before step 2.

### Built: worth telling (22 December 2026)

- **News offered unasked has to be worth telling** (`worth_telling.go`), for townsfolk telling each other (`residentReport`), an outgoing person's news on a greeting (`outgoingNews`), and the player's Tell menu alike: a hobby, a show or a game, a feeling on a face, how someone said they were unless fine, a fall, a fight, a kindness, an arrest, the dead, someone hiding, and what someone else told of such things. Sitting down, doors, coming and going, taking and putting, and faces merely seen aren't offered.
- **Asked, people still answer with the small things**: asking about a person, a time, or what someone saw goes on as before, so a mystery's clues still come out.
- **Hobbies can be told** now: seeing someone at a hobby counts as something seen (`isObservation`), and was never offered before.
- The "Who you've seen about…" topic is gone with the faces, and so is `sawThemThen`, which only that used.
- On the owner's save in the fishmonger's: Tell went from 15 lines to 8; no faces, no "they said they felt fine".
- Tests: `TestTellTopics` rewritten for the rule, `TestCrowdedMemoriesSitUnderTellThemAbout` given a hobby to tell. Fixed with it: `AskAboutIntent` is a plain constant (the constants check).
- Not yet: seeing someone catch a bug isn't noted by anyone, so it can't be told; that comes with the busier town, next.

### Plan: a busier town (owner's ask, 22 December 2026; before step 2)

Found first: townsfolk practise hobbies only at home in the evening; nobody but the player looks for bugs or watches wildlife; a visit to a place (`outings.go`) is walking in and standing about; and the "around you" lines say who is where ("You notice Lina Brown to the east, a familiar face"), never what they're doing. So there's little to see and less to tell. Three pieces, each its own commit, the simulation owning what happens and the words, the terminal and the page only showing them:

1. **What people are busy with, in the "around you" lines.** Each person in sight is said to be doing what they're doing this minute: serving at the counter, stocking shelves, sitting over a drink, eating, reading, at a hobby, looking for bugs, watching the birds, talking with someone, walking along. Worded from seeded word lists, said once when it starts and again only when it changes, so the lines don't repeat every turn. Only what can be seen: never where they're going or why.
2. **Things to do in sight.** After work and on days off, a free townsperson sometimes goes out to do something where it can be seen: a hobby that suits the open air (sketching, music, a ball game) in its place, looking for bugs where bugs live, watching wildlife, a walk; how often by their nature and the seed, and never at night. They use the player's own commands and checks (`look for bugs`, `look for wildlife`, the hobby's practice), so a catch is a roll like the player's. Anyone there notes it, and a bug caught is worth telling (`worth_telling.go`).
3. **More said aloud.** Two townsfolk who meet out and about talk more often, a short exchange of news worth telling, heard as overheard words by anyone within earshot; outgoing people more often, introverted ones more quietly. What's heard goes in the hearer's notebook like any overheard talk.

### Built: a busier town, piece 1 — what people are busy with (22 December 2026)

- **Everyone in sight carries what they're doing this minute** (`busy.go`, `VisibleDetail.Doing`): a long action they're at (resting, reading, eating, watering, a hobby, looking for bugs, watching for wildlife, gardening, a pet), else working in their own place, sitting, or looking round a place they're visiting. Reading, eating and washing show only indoors, since the clock can still count them when someone has walked out.
- **Words from seeded lists**, one for each thing, picked for each person each day (`busy.sql`); a town saved before the lists came gets plain words.
- **Said where it reads well:** `look` groups people by what they're doing ("Marisol Nightingale, Felipe Torres and Priya Moreau are taking a look round."); noticing someone adds it ("You notice Lina Brown to the east, a familiar face, taking a look round."); and someone who stays put and turns to something else is told once ("Kai Tanaka is now reading.").
- Played on the owner's save: in the fishmonger's, the customers are taking a look round and the worker is busy at work.
- Found doing it: in the big town townsfolk hardly ever have a long action, so until piece 2 most of what shows is work, sitting and looking round.

### Built: a busier town, piece 2, first part — bugs and wildlife seen and told (22 December 2026)

- **Found:** much of piece 2 was there already: bug lovers look for and catch bugs on the field and along the street (`bug_catches.go`, `bugs.go`), townsfolk stop to watch wildlife (`wildlife.go`), and hobby trips go out (`hobby_trip.go`). None of it showed or could be told: they're one-minute actions, which never set `BusyWith`, and a catch wasn't noted by anyone.
- **Seeing someone catch a bug is noted** (`SightBugCatch`), and it's news worth telling: "I saw Kai Tanaka catch a bug." Letting one go isn't noted.
- **The lines show it:** someone with a bug spotted or in hand is "looking for bugs", and someone watching an animal is "watching for wildlife" (`busy.go`).
- Test: `TestABugCatchSeenIsNews`.
- **Next in piece 2:** measure a day on the street, to see how often townsfolk are out doing these things, and tune it if it's still too quiet.

Full check at `e477f3ce` (22 December 2026): `go test -short ./...` clean, after one fix: `TestSeekersTalkWithWhomTheySought` failed every time (two townsfolk who had each come to see the other kept their own pace and talked 6 minutes apart); now one of them leads. Merged into `main`.

Full check at `0f1fc2f2` (22 December 2026): `go test -short ./...` clean. The short tests had caught that a save with a "caught a bug" note wouldn't load (the restore list of notebook actions); fixed, with a save-and-restore in `TestABugCatchSeenIsNews`. Merged into `main`.

### Built: a busier town, piece 2, second part — stops on the way (22 December 2026)

- **Measured first** (one day in a test town of 11): outdoors, townsfolk mostly walk from place to place (512 steps); looking for bugs and watching wildlife happened only on the sports field (3 bug looks, 8 animals seen, 16 followed). On the owner's save, eight hours on the street outside the player's door showed nobody stopping for anything.
- **Anyone out on an outing** (a walk, a shop, the table, seeing someone) may stop along the street on the way (`stroll.go`): a bug lover to look for bugs by a planter or a wall, anyone who notices wildlife to watch or listen for it, by the field's own rules and checks. Not someone heading home or on shift.
- **The same day measured again:** bug looks 3 → 11, animals seen 8 → 20, followed 16 → 36, stopping to listen 6 → 16.
- Test: `TestStopsOnTheWay`.

Full check at `fde0143a` (22 December 2026): `go test -short ./...` clean. Merged into `main`.

### Built: a busier town, piece 3 — more said aloud, and overheard (22 December 2026)

- **Found:** small talk (`small_talk.go`) only started in a minute when a townsperson had nothing else planned, so anyone walking never stopped for a word; and talk between two others wasn't told to anyone standing by (only a table's talk and check-ins were). Sixteen hours on the street in a test town: one chat within earshot, not told.
- **Out on their own time, they stop for a word:** someone walking on an outing of their own (not to work or home, not on shift) may start small talk with someone they know nearby, by the same chance and the same four to eight hours between the same two (`strolling` in `stroll.go`).
- **Talk nearby is heard:** two others talking within earshot reach the turn with their words and the answer, at most two exchanges a turn (`overheard_talk.go`): "Felipe Torres says to Malik Zielinski, “Lina Brown would pick holes in a blue sky.” Malik Zielinski answers, “People are complicated.”"
- **Measured:** the test town's day, chats within earshot 1 → 4, all told. On the owner's save, four afternoon hours on the street: 10 exchanges overheard (in the morning, people walking to work don't stop, as meant).
- Not yet: what's overheard isn't remembered (it isn't in the hearer's notebook), so it can't be passed on; that waits for step 2 or later.
- Test: `TestTalkOverheard`.
- Full check clean at `b9b906e6` (after adding `overheardMost` to `fixed-numbers.md`); merged.

### Built: step 2 — answers by check (23 December 2026)

- **Asked "What do you know about NAME?"**, someone who knows nothing says so. Someone who knows something tells it only if a check succeeds (a d20 with modifiers against a number seeded per person, 8 to 13; owner's rule, never a coin flip). The modifiers: how they like the asker and trust their word (distrust costs 3), outgoing or introverted, careful or easygoing, today's mood, hunger and sleep, up to 3 off for others within earshot, and 2 off for telling on someone they're fond of to someone they don't trust (`tellsAbout` in `talk_topics.go`).
- **Told**, it passes on as hearsay from them, as before. **Kept back**, it's in their own way, by nature: the careful refuse ("That's not mine to tell."), the introverted say they couldn't say, the curious ask why you want to know, the rest change the subject. Each has its own word list (`answer_refuse`, `answer_dodge`, `answer_ask_back`, `answer_change`), with plain words for older saves.
- **On the owner's save:** Felipe Torres, asked about Kai Tanaka, told: "I saw Kai Tanaka's lips press thin."; others asked who knew nothing said "I don't know much about Kai Tanaka."
- Test: `TestAskAndTellAbout`. With an ordinary nature, warm and trusting they mostly tell; distrustful they mostly keep it back, in words with no slot left unfilled.
- Next: step 3, follow-up loops; a question kept back is a loop to come back to.

### Built: step 3, first part — questions kept in mind (23 December 2026)

- **Asked about someone and not told** (they didn't know, or kept it back), the asker keeps the question in mind: a follow-up, with whom and about whom (`FollowUps` on the asker, at most three, `follow_ups.go`). Each person keeps one for their own seeded number of town days, 1 to 7 (owner's answer: some a week, some a day).
- **It ends well** when, on a later day, the asker asks again, worded as a question come back to ("Did you ever hear any more about Kai Tanaka?"; asked again adds 2 to the check), and is told; or when a townsperson who didn't know then has seen something since, is beside the asker, and comes back with it unasked ("You asked me about Kai Tanaka. I saw…"), once a day at most, readier if outgoing. What's told passes on as hearsay, as any answer does.
- **It ends badly** when, asked again on a later day, they keep it back a second time; it's dropped. **It fades** when either one's pace runs out.
- The same for everyone: the player's questions are kept like anyone's, and townsfolk will ask through the same path once they choose acts (step 7).
- Word lists `ask_again`, `follow_back`, `follow_thanks`, with plain words for older saves.
- Test: `TestFollowUps`.
- Still in step 3: promises, plans, confidences and warnings as follow-ups (each needs its act first), the thread's come-back folded in, and the "give me a hand" ending.

### Fixed: the "give me a hand" ending (step 3; playtest note, release-and-tools.md)

- "Can you give me a hand?" is a "leans on others" remark (`burden`). Three of its five replies already had words for it; the other two used general lines: whoever takes over said "All right. Here's what we'll do." and then nothing, and whoever hears it out said "I didn't know that." Both now answer the ask: "Give it here. I'll see to it.", "Leave it with me. I'll have it sorted by tonight.", "What do you need doing?", "Depends what it is. Go on." (`rescue-lean`, `hear-out-lean` in `richer_words.sql`). An older save keeps its general lines.
- Test: `TestRepliesAnswerTheRemark`.
- Later in step 3, with the promise act: a hand offered becomes a promise kept in mind, to come back to.

### Built: step 3 — the Promise act, first kind: meeting again (23 December 2026)

- **Promise… is now an act** in the menu, in its fixed place after Offer. Its first line: "I'll meet you back here at 9:45." (twenty minutes to an hour and a half on), out of doors or in a shop, to someone you know, with no promise already pending (`promises.go`). An empty Promise act says "There's nothing you could promise them just now."
- **They agree or not by a check** (d20 against a number seeded per person, 8 to 13): liking and trust of the one asking, outgoing or introverted, mood, hunger and sleep. On the owner's save, Felipe Torres's chance was 8 in 20.
- **Agreed, both have promised.** Townsfolk mean to come as to a hobby meeting (more often if careful) and wait about until it; the player keeps it by being there. At the time, each who came sees whether it was kept: "Felipe Torres is here, as promised." or "You waited, but Felipe Torres didn't come." Kept, each trusts and warms to the other; broken, the one who came trusts the other less.
- Word lists `promise_meet`, `promise_yes`, `promise_no`; older saves use plain words.
- Tests: `TestPromisesToMeet` (kept and broken, played through to the time), `TestTheActMenu` (Promise in its place).
- Still to come for promises: bringing or giving a thing, helping with a task, keeping a secret, paying back money; townsfolk promising to each other (step 7).

**Full checks, 23 December 2026:** clean at `0b913ab4` (step 2), `62c94aad` (questions kept in mind), `6dcfa507` (a hand asked for) and `6dd2e257` (promises to meet); each merged and installed after its own clean check.

**Order from here (owner, 23 December 2026):** step 4, lies and catching them, next; then step 3's leftovers: the other kinds of promise (bring a thing, help with a task, keep a secret, pay back money), plans, confidences and warnings as follow-ups, and the thread's come-back folded into follow-ups; then step 5.

### Built: step 4, first part — the Lie act, made-up sightings, caught at once or later (23 December 2026)

- **Lie… is now an act**, in its fixed place after Confide. **Lie… › About someone…** offers a made-up sighting for each person you've noted, six at most: "I saw Kai Tanaka fall asleep on a bench." (`lies_told.go`; claims from the `lie_claim` list, plain ones for older saves). About the listener it's "I saw you walk into a lamp post." The made-up rumor that names a witness (`lies.go`) now sits under Lie too, otherwise as it was. A prickly person never makes things up.
- **Caught at once** by the listener's check (d20 against a number seeded per person, 13 to 18): sharper if they notice things, +3 if they already distrust the liar, +3 if they saw that person themselves in the last hour, less against a charming liar. A lie about the listener is always caught. Caught: "That's not true, and you know it." and it costs trust as a made-up rumor does, and warmth.
- **Believed:** "Really? Fancy that." The listener keeps it in mind (at most five). **Found out later:** beside the one it was about, a check each day (+4: they can ask). Found out, it costs the same, and the next time they're beside the liar they say so: "You told me you saw Kai Tanaka fall asleep on a bench. That wasn't true."
- The player lies and is caught by the same rules as anyone. Townsfolk choosing to lie, and the "denying things" shadow side leaning toward it, come in step 7; then the player can be lied to and catch it the same way.
- Not yet: a believed lie isn't passed on as news; lying by saying "I don't know"; secrets told on at a cost (a confidence passed on).
- Test: `TestLiesToldAndCaught`; `TestTheActMenu` updated.

### Built: step 4 — confiding a secret (23 December 2026)

- **A secret is something true about the one who tells it:** that they're fond of someone (affection 8 or more, not a partner or family), or that they've fallen out with someone and it still rankles (`confidences.go`). It's offered under **Confide…** only to someone you know, with nobody else in earshot: "Between us, I'm fond of Kai Tanaka." The listener answers "I won't tell a soul." and keeps it (at most five).
- **Townsfolk confide too:** once a day at most, in someone they trust well, beside them with nobody else in earshot, readier if outgoing. Told to the player, it stops a wait as anything said to you does.
- The older kind, a date seen and told in confidence (`secrets.go`), is unchanged.
- Words: `secret_fond`, `secret_row`, `secret_kept`, with plain words for older saves.
- Test: `TestConfidingASecret`.
- Next: telling on a secret, and finding out who told.

### Built: step 4 — telling on a secret, and finding out who told (23 December 2026)

- **Tell… › A secret…** passes on a secret you hold to anyone but its owner: "Kai Tanaka told me, between us, that they're fond of Ana Shah." The one told keeps it, and remembers who told them (`Secret.By`, `confidences.go`).
- **The owner finds out who told** by catching it being retold within earshot (the same check as a date told in confidence, `hearsBreach`), or **when it comes back round**: someone who heard it second-hand, beside its owner, lets it slip: "Lina Brown told me you're fond of Ana Shah." Found out, it's a falling-out: trust drops hard (more for someone who values privacy), they cool, it's kept as a memory of a quarrel, and it's a row to make up through the "sorry" talk that exists (`loops.go`).
- **Townsfolk gossip as gossips do:** once a day at most, a chance of their outgoing level in 48; someone who values privacy never tells on a secret, nor lets one slip.
- Words: `secret_told_fond`, `secret_told_row`, `secret_heard`, `secret_slip_fond`, `secret_slip_row`, with plain words for older saves.
- Test: `TestTellingOnASecret`.

### Built: step 4 — lying by saying "I don't know" (23 December 2026)

- Asked "What do you know about Kai Tanaka?", someone who does know, fails the check to tell, and has their **denying side** showing that day (`shadow.go`) says "I don't know much about Kai Tanaka.": a lie (`answerAboutOrDeny` in `talk_topics.go`). Measured in the test town: about 7 asks in 100. This is the first lie that can be told to the player.
- It can't be caught at once: a plain "I don't know" gives nothing away. **Found out later** when the one who asked hears them tell what they know of that person after all, to them or within earshot (`catchDenial` in `lies_told.go`). Found out, it costs trust and warmth as a lie does, and a townsperson who was lied to says so to the liar's face next time beside them: "You said you knew nothing about Kai Tanaka. I heard you talking about them." (`lie_found_denied`).
- Test: `TestDenialFoundOut`.

### Built: step 4 — a lie believed passes on (23 December 2026)

- A townsperson who believed a made-up sighting may pass it on as news, once a day at most (a chance of their outgoing level in 48), to someone beside them they know: "Felipe Torres told me they saw Kai Tanaka fall asleep on a bench." (`passLieTurn` in `lies_told.go`, words `lie_pass`).
- The one told checks it as they would a lie told them (`seesThrough`): seen through, it costs the one who made it up; believed, they keep it, knowing who passed it on, and may pass it on in turn. Each who finds it out (beside the one it was about) holds it against the one who made it up, and says so next time beside them: "That story about Kai Tanaka going round? It started with you, and it isn't true." (`lie_found_passed`). A lie that travels can cost its maker with several people.
- Test: `TestALieBelievedPassesOn`.
- Step 4 is done for now, apart from townsfolk choosing to lie (step 7). Next, by the owner's order: step 3's leftovers.

### Built: step 3 leftovers — the promise to keep a secret (23 December 2026)

- Confided in, the listener's answer ("I won't tell a soul.") is a promise, settled by what happens (`confidences.go`). **Broken**: told on and found out, the betrayal costs a step more of trust when the teller had it first-hand and so had promised. **Kept**: after the owner's own seeded few days (3 to 7) with nothing come back to them, a townsperson whose secret it is, beside the one they told, trusts them more, once. Someone who heard it second-hand promised nothing and earns nothing.
- Fixed alongside: lists kept by a person (follow-ups, lies heard, secrets) are copied before they're changed, as everywhere else in the town.
- Test: `TestASecretKeptIsAPromiseKept`.

### Built: step 3 leftovers — a thing promised (23 December 2026)

- **Promise…** now offers a second line: "I'll bring you a little something by tomorrow evening." (`promise_bring`). It's offered freely, so there's nothing to agree to; the one promised answers in their own words ("I'll hold you to that.", `promise_bring_reply`). Only the one who promised keeps it (`Promise.Kind` "bring", `promises.go`).
- **Kept** by any gift from them to the one promised before the end of tomorrow's evening, flowers turned down included: trusted more, and warmed to. **Broken** when the time passes with nothing given: trusted less. Settled from the gift's own event, whichever way it's given (`keptBringing`, called for every event in `notebook.go`).
- Test: `TestAThingPromised`; `TestPromisesToMeet` updated for the second line.
- Still to come of promises: helping with a task, paying back money.

### Built: step 3 leftovers — paying back promised (23 December 2026)

- Owing someone, **Promise…** offers "I'll pay you back by tomorrow, I promise." (or "by tonight", "within three days", from the loan's own due day; `promise_repay`). Promised once per loan (`Debt.Promised`, `loans.go`).
- The loan settles it as before, a step further each way: paid in full in time, the lender warms to you as well as trusting you more; late, it costs two steps of trust, not one.
- Test: `TestPayingBackPromised`.
- Still to come of promises: helping with a task.

### Built: step 3 leftovers — a hand promised at someone's work (23 December 2026)

- To someone with a workplace not your own, **Promise…** offers "I'll come and give you a hand at work tomorrow." (`promise_help`). Kept by lending them a hand at their work (`lend_a_hand.go`) before the end of tomorrow's evening, settled from the work's own event: trusted more, and warmed to. Broken when the time passes without it: trusted less.
- With this, every promise the owner listed is built: meeting, bringing a thing, helping with a task, keeping a secret, paying back money.
- Test: `TestAThingPromised` covers bringing and helping, kept and broken.

### Built: step 3 leftovers — the thread's come-back folded into follow-ups (23 December 2026)

- Coming back to a thread ("So, did you get to fix that door at last?", `threads.go`) is now kept like any follow-up, at the person's own seeded pace, a day to a week (`followUpDays`), not a fixed week; `threadBackDays` is gone.
- Test: `TestComingBackToAThread` updated.

### Built: step 3 leftovers — plans as follow-ups: a missed meeting comes up (23 December 2026)

- Whoever came to a meeting promised and waited in vain keeps it in mind at their own pace (a follow-up of kind "missed", `follow_ups.go`). On a later day, beside the one who didn't come, a townsperson brings it up: "You never came, the other day. I waited." The other answers sorry if they're careful ("I know. I let you down. I'm sorry."), else with an excuse ("I got held up. These things happen."). The player who waited can ask under **Ask…**: "Why didn't you come, the other day?" Said, it's settled.
- Words: `missed_open`, `missed_sorry`, `missed_excuse`, `missed_ask`.
- Test: `TestAMissedMeetingComesUp`.

### Built: step 3 leftovers — warnings as follow-ups (23 December 2026)

- Under **Warn… › About someone…**, anyone can warn someone they know about a person they distrust, have fallen out with, or can't warm to: "Watch yourself around {name}." (`warn_about`, up to `warnedMost` people offered). The listener takes it, trusting that person a step less, unless they distrust the one warning ("I'd rather judge for myself.").
- Taken, it's kept in mind at the listener's own pace (`followUpDays`, `Warnings`, `warnings.go`). On a later day, beside the one who warned them, a townsperson says how it turned out by their own trust since: fallen two steps (`warnTurned`), "You were right about {name}." and they trust and warm to the one who warned them; risen two steps, "You were wrong about {name}." and they trust them less. Otherwise it fades.
- Townsfolk choosing to warn comes with step 7, as with lying.
- Test: `TestWarningsComeBack`; `TestTheActMenu` now has Warn… after Lie….
- With this, step 3's leftovers are all built: every promise, plans (a missed meeting), confidences (a secret kept, a secret told on), warnings, and the thread's come-back folded into follow-ups.

### Built: step 5 — teasing as an act, and in-jokes as follow-ups (23 December 2026)

- **Tease…** is built (`humour.go`). Anyone can tease someone they know about what they know of them: their work elsewhere ("Still at {place}? They'll be putting your name over the door.", `tease_work`), or the rain when it rains ("Did you swim here?", `tease_rain`). A teasing sense of humour's own general line moves here from Joke…. A tease lands by the listener's taste for teasing, as any joke lands by theirs, and falls flat as a sting.
- **In-jokes as follow-ups.** A joke or tease that lands is kept in mind by both, at each one's own pace (`followUpDays`, follow-up kind "injoke"). On a later day either may bring it back under Joke… ("I still laugh about the other day, you know.", `in_joke`). It lands by the listener's own favourite sort of humour, and brings the two a step closer, as a shared callback does. Brought back once, it's spent.
- Jokes about a topic: the weather already has its own jokes when it rains (`social-rain`); teasing carries the rest of a topic.
- The same for townsfolk: teases and in-jokes are among their social lines.
- Test: `TestTeasingAndInJokes`; `TestTheActMenu` now has Tease… after Joke….
- Next in step 5: humour step 6, behind the grown-up pack's theme.

### Built: step 5 — humour step 6, with the grown-up pack (23 December 2026)

- With close company switched on, a grown-up with a drink in them (loosened by ale) finds jokes funnier (`drinkLaugh`), unless the drink goes the other way that day, a seeded one day in `maudlinOutOf`, and they're maudlin and find nothing funny (`drunk_humour.go`).
- Judgement goes: a drinker reaches for a tease even if teasing isn't their humour, and teases even those they barely know. A drinker's tease lands better with another drinker and worse with the sober; one that stings a sober listener starts a falling-out between them, to be made up as any row is.
- The pack's own drunken joke, if it brings one (`drink-joke`, a pack line), is offered under Joke….
- The base town is unchanged; children are left out, as with all drink. The same for the player and the townsfolk.
- Test: `TestDrinkAndHumour`. Also recorded in `docs/plans/humour.md`, step 6.
- With this, step 5 is built. Next: step 6, free lines.

### Built: step 6 — free lines, the simulation's side (23 December 2026)

- **How many.** A player gets 0 to 3 free lines a town day (`freeMost`, `free_lines.go`): a seeded 0 or 1 for the day, and one more each for a strong mood, being outgoing (as they are now, drink included), and something that has stirred them (pleased, irritated or embarrassed). Townsfolk speak by their lists and take none. Each holds at most 280 characters (`freeLineLen`), printable text only.
- **How it's said.** A speak proposal whose line carries the marker: `Intent` "free", the act as its topic (ask, tell, thank, apologise, joke, greet, promise, confide, warn, invite, agree, disagree, or none) and an optional tone (warm, plain, low, cross, teasing); the words go in `Said`, kept as said in the event, so they're overheard as any talk is.
- **How townsfolk make sense of it**, by the marker and a scan of the words against word lists (`scan_thanks`, `scan_sorry`, `scan_warm`, `scan_cross`, and the names of people the listener knows):
  - cross words or tone: "There's no call for that." They cool and are irritated.
  - thanks: "You're welcome." Warmed.
  - sorry: "Thank you for saying so." Heard kindly, but it makes up no row; that takes Apologise….
  - asked about someone they know by name: they answer as if asked about them under Ask….
  - told about someone they know by name: "About Kai Tanaka? Is that so?"
  - a joke: lands or falls flat by their humour.
  - warm words or tone: "That's kind of you." Warmed.
  - anything else they can't make out: "Mm." from the introverted, "Sorry, what was that?" from the outgoing.
- Later, with the multiplayer server: other players see the exact words, filtered by the server's settings, with a way to report a line.
- Test: `TestFreeLines`.
- Next: the terminal's command for saying a free line.

### Built: step 6 — free lines in the terminal (23 December 2026)

- When the player has a free line left today, a person's menu offers **say something in your own words (2 left today)…**, then what it is: just say it, as a question, telling them something, thanking them, saying sorry, as a joke, a promise, in confidence, a warning, an invitation, agreeing, disagreeing. The game then asks for the words, at most 280 characters (`cmd/sloptown/free_lines.go`).
- Typed, it's `say to NAME: WORDS`, with an act and a tone before `to` if wanted: `say ask to NAME: …`, `say warm thank to NAME: …`. The help text says so, and on easy the menu entry carries its note.
- With none left: "You've no words of your own left in you today; choose a line instead."
- Tried on a copy of a save: "Thanks ever so much." met "You're welcome."; "You are a lovely man, Leopold." met "That's kind of you."; a question about someone the listener didn't know met "Sorry, what was that?"; the third line that day was refused.
- Test: `TestSayingAFreeLine`.
- With this, step 6 is built. Next: step 7, townsfolk choosing acts and topics by the same rules, warning and lying among them.

### Built: step 7 — townsfolk choosing acts by the same rules (23 December 2026)

- Townsfolk already told, asked, confided, told on secrets, passed on lies, came back to follow-ups, joked and teased (`residentSocial` picks from the same social lines as the player, teases and in-jokes included). Step 7 gives them the rest (`townsfolk_acts.go`), each a seeded chance a day per pair (their own measure in `townsfolkActOutOf`):
  - **Warning**: beside someone they're fond of, a townsperson may warn them about a person they distrust, have fallen out with, or can't warm to; the fonder, the likelier. Taken or shrugged off, and later right or wrong, as the player's warnings are.
  - **Lying**: one whose shadow side leans to denying things, and shows with this listener, may make up a sighting of someone; the more outgoing, the likelier. Caught or believed, passed on and found out, as the player's lies are. Never the prickly.
  - **Promising to pay back**: owing someone and beside them, before it's due, the careful likelier.
- Said to the player, each stops what they're doing and is told, as other talk addressed to them is.
- Test: `TestTownsfolkChooseActs`.
- **Found in the two-day run, and fixed** (23 December 2026): a day's chance that came up stayed true all day, so a townsperson warned a friend every minute they were together (8,735 warnings in two town days on a copy of a save). Each townsfolk act is now taken at most once a day per person (`ActedOn`), and a warning the listener already holds about someone costs that person no more trust, from townsfolk or player.
- **Paced as chat** (23 December 2026, from the full check): a townsperson's act is a chat, so it waits on the same gap as small talk with that person, counts as one (`SmallTalked`), and is never taken with someone at work, busy, seeking someone out or in the middle of a visit, whose own talk keeps its own rhythm. A townsperson who has had a word with someone since setting out to chat with them no longer goes over for another (`small_talk.go`).
- **The two-day run, again** (23 December 2026, after the fixes above): 49 warnings in two town days on a copy of a save (all taken; "Watch yourself around Dev Cohen."), 90 jokes and 4 teases among townsfolk; no made-up sightings or promises to pay back came up there, both seeded chances that need a denying lean or a debt.
- **Found in the same run: the game stopped with "invalid quest" about two town days in**, on current `main` too, so older than this work. A town whose own want list still names the wooden spoon, with a supply holder, made a morning request for it, and checking the request turned "wooden-spoon" into the generated utensil's want, which that list hasn't got. `wantFor` now looks the want up as named first (`quests.go`). The crashed save carries on past it. Test: `TestAWoodenSpoonRequestStaysValid`.
