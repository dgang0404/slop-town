# Getting ready for players: the new-game menu, speed, modding, release

The gaps found when the roadmap was written (14 December 2026, [roadmap](roadmap.md) G1 to G7), worked out in detail. G1 step 1 and the playtest build (G5) are built.

## G1. One new-game menu

**Why:** a new game's choices keep growing: size, setting, flavour, difficulty, season length, job or applying, vegan-only, packs and bundles. Most are command-line flags a player never sees.

**What it is (`cmd/sloptown`, new-game screen):**
- **Shown before a new town is made.** At the top it asks “How's one like it's slop?” (owner, 20 December 2026: “using one 2 times is too many times”; it was “How does one like one's slop?” from 19 December). It's a list of choices, one per line, played with Up/Down + Enter and read by a screen reader.
- **Each choice shows its current pick,** and Enter opens its options:
  - every choice has "Let the seed choose" first, and that's the default;
  - a choice the seed made is shown as "seed's choice";
  - the player can see the seed's pick without fixing it.
- **The choices** (owner, 15 December 2026). Each one can be left to the seed:
  - **The town:**
    1. the seed: a number, or "a new one";
    2. size: village, town, large, city, or a number of people;
    3. era and its flavour: present day, historical (medieval to the 1950s), future (a colony, after the floods, a garden town), then a flavour within it, such as a harbour or a mining town;
    4. its shape: flat, hillside, river and bridges, cliff harbour, or layered city (large towns and cities only, [big town](big-town.md));
    5. why nobody leaves;
    6. climate and region: which crops, birds and bugs live there ([growing](growing.md));
    7. how long a season lasts, and the season it starts in;
    8. food: everything, or a vegan-only town;
    9. how many stories run at once ([several stories](narration-engine.md)).
  - **You:**
    10. name, pronouns and identity;
    11. age and background: a drifter, someone who grew up here, a returning local;
    12. known or new: just arrived, or people already know you;
    13. your nature, in seeded ranges, never shown as numbers;
    14. work: a job, two part-time jobs, school and some work, none ("I'll apply"), or the seed's pick ([how a shift plays](workplaces-and-economy.md));
    15. home: alone, with family, or flatmates sharing;
    16. starting money, which follows difficulty unless picked.
  - **How it plays:**
    17. difficulty, which also sets fast travel, timed prompts, the default mentor and how often things go wrong;
    18. packs and bundles, ticked or not (the arts pack ticked by default).
  - **Later, only once the web view has people drawn** (owner, 14 December 2026, and "I don't want to get distracted with art"): your look, from a seeded set of four sprites fitting the era, or "let the seed choose". Not before the art exists. Any art must be openly licensed ([decision 0004](../decisions/0004-free-and-open-content.md)).
- **Not in the new-game menu: settings, changed at any time while playing** (owner, 15 December 2026). They're kept with the save and can be changed again whenever the player likes:
  - games: play them yourself, let your character play, or ask each time (`autoplay on` / `off` already works this way);
  - narration: plain or story;
  - the map: shown or hidden, and in a layered town which level;
  - sound, animations, and the game window for mini-games.
- **Always on, never a setting:** the whole game is playable by flipping through the actions with one direction key and pressing Enter, which works with a screen reader. Everything else, such as typing commands, the mouse and the map, is extra and must never be needed ([two-button play](terminal.md)).
- **All, some or none** (owner, 15 December 2026: "we can let the player pick if they want all the parameters to be random, or only some, or pick every parameter themselves"):
  - two lines at the top: **"Surprise me"** sets every choice back to the seed's and starts, and **"Choose everything"** steps through each choice in turn;
  - any mix in between is just leaving some choices on "Let the seed choose";
  - the seed fills in what's left **to fit what was picked**. Pick the Victorian era and the seed draws Victorian places, names, jobs and words; pick a village and it won't be layered ([town shapes](big-town.md)). A pick that can't go with another isn't offered, and the menu says why in one line;
  - **the same seed and the same picks always make the same town,** so a player can share their seed and picks, and a friend gets the same town.
- **The preview** (the existing new-game preview, `preview.go`) shows what the seed made before the player commits: a few lines of the town's story, some of its people, the player's own life.
- **"Start"** makes the town. The flags stay, for scripts, tests and servers, and set the same choices.
- **A server** shows the same menu to its owner once, and players joining get the server's town.

**Steps:**
1. ~~The menu with the choices that exist now.~~ Built on 19 December 2026 in `cmd/sloptown/new_game.go`: the seed, size, places of business, food, difficulty, who you are, why you're in town, and packs; the job is chosen on the preview, which has "Change the choices" to go back. New flags `-background` and `-reason` match the two new choices. The seed always gives a large town, medium difficulty and all kinds of food, as no flags do; "Surprise me" also draws a new seed. The reason is told before the game and when the player introduces themselves. It doesn't change who knows them, which the difficulty decides. An adult pack says only that it's for adults, and ticking one asks the player's age once. Name, identity, nature, home and money joined it later the same day (below). Picking the era, shape, climate, season and stories waits for those features.
2. Each new choice joins it as its feature is built.

**The start screen (owner, 19 December 2026: boxes to tick, sliders, and the page as the usual way in).** Built the same day.
- **One form, drawn twice.** `cmd/sloptown/start_form.go` makes it from the menu's own choices, so a new choice there shows up in both. Every box, slider and button sends a command that can also be typed.
  - The page (`internal/view/web/start.js`): every choice on one screen, with boxes, sliders for the number of people and of places of business, and buttons along the bottom. "Type instead" opens the terminal under it.
  - The terminal (`cmd/sloptown/form_keys.go`): `[x]` boxes and a slider drawn in place. Down and Enter reach all of it, except a number of one's own, which is typed. Esc goes to the one-line prompt, which suits a screen reader better.
- **The job** is ticked on the look at the town, before beginning.
- **The seed** is a number to type, with a button for a new one. It has a thousand million values, so a slider couldn't pick one.
- **Starting the game.** A download opened with nothing typed, or `sloptown play` from the source, opens the page with the terminal beside it and lists the saved games. "Opens in" on the first screen chooses the terminal alone instead, and is remembered; `-terminal` does it once. A new game started this way gets a new seed, where the command line's is still 42.
- **No time limit on the start screen.** On the timed levels the limits begin with the game, so ticking one doesn't rush the rest of the choices.
- **Checked:** played from the launcher to the first turn in a terminal of 80 and 50 columns, and on the page in Chrome at 1300 and 375 pixels, with the keyboard on a slider; the short tests for `cmd/sloptown` and `internal/view` pass. No real screen reader was tried. A Windows console that doesn't take drawing codes keeps the older one-line menu in its terminal.

**Test:** every choice reached by Up/Down + Enter; each pick gives the same town as the matching flags.

### Deleting saves (owner, 27 December 2026)

"We need a safe way to delete saves in the game and ui." Built (cmd/sloptown/delete_saves.go), the same on the page and in the terminal:
- **A whole game,** on any level: under Your games, "Delete a game…", or `delete 2`. It asks first, naming the town, whose it is and how many copies go with it, and only a yes does it. The game and its copies are set aside in `saves/deleted`, and "Bring back" undoes it until another game is deleted.
- **A saved copy,** while playing on easy and medium: Saved games, then "Delete a saved copy…", or `delete copy NAME`. It asks first, and a copy goes for good. The one being played can't be deleted.

### The owner's first playthrough (19 December 2026)

Fixed:

- **Your own front door.** It was "the door of number 17", among neighbours' doors with names on them. Whoever lives behind a door now sees it as "the door of your home at number 17".
- **The laying coop** read out several hundred eggs one by one on a walk. The count missed lines in bold.
- **Examine** could say only "You find the picture." It now says to go closer, that it's too dark, or that there's nothing out of the ordinary.
- **A walk from the page** printed its command again at every step. It is told once.
- **"Act", "Actions" and "Do something…"** sounded like one thing. They are now "What's near me", "Go, talk, do" and "Everything else…", with a tip on each when the mouse rests on it.
- A few lines called someone "they" whose own pronouns were he or she.

Fixed after a second look at the page (19 December 2026):

- **One conversation, not two.** The page ran its own, so it could be talking to one person while the terminal talked to another. The panel is now drawn from the terminal's own menu (`/menu`), read again after every turn and whenever the terminal prints something.
- **Ending a conversation.** The panel is headed "Talking with NAME", with an "End the conversation" button. Typing `bye` ends it, and the prompt says so. Walking or waiting on the page ends it in the terminal too.
- **Talking to a table, and listening,** have places of their own in both menus. They were several lists deep.
- **Go home** is above the map. The "Town map", "Town" and "Terminal" headings are gone; a screen reader still hears them.
- **The numbers in the talk menu** run 1, 2, 3 with no gaps. Lines folded inside "Tell them about…" and the like take the numbers after the list, so each still has one number of its own.
- A test checks that every action the game allows is in the menu, and another that the page's menu is the terminal's.

Fixed after the owner couldn't find work, a table or a card game (19 December 2026):

- **One short menu for someone new,** the same in the terminal and on the page (`main_menu.go`): What's near me, Talk to, Listen, Go somewhere, Work, Games and sport, How to play, and the rest under "Everything else…" on the page. Each has a few words under it on what it does, on every level. The notes on single commands are still for easy only (owner, 30 November 2026).
- **Work** has "Go to work", or "Go outside" first from home, the day's hours and the tasks in reach. "Questions" and "sorting" are offered only for work that has them; they did nothing when serving.
- **How to play** answers five plain questions: what to do first, getting around, talking to people or a group, work, and finding a game. It takes no time. Work, Talk to, Go and Games each carry their own.
- **What's near me** lists who and what is in reach. People, things and doors further off are one entry each, and eggs in one place are one entry.
- **Long waits.** The page gave up on any answer after 30 seconds. A wait until evening in the owner's town of 420 took up to 111 seconds with two games running at once. The page now waits for it, and says "Time is passing…".
- Tests: every entry has an explanation, work and the how-to answers are always in the menu, and following the menu from home ends at work.

A livelier town (owner, 19 December 2026):

- The owner asked whether a 25-hour week would free people up. Tried in two large towns, it didn't: the time went to being at home (63% to 67%), and half the open shops had no keeper in. Work hours stay as they are.
- **Whoever is free now goes out a second time every afternoon, and visits last one to two and a half hours** (`days_off.go`, `outings.go`). Both were for free days only; other visits lasted 10 to 30 minutes. Work still comes first. It is the same on every level.
- Measured from 8:00 to 22:00 over two days, in a city and three large towns, before and after:

| Average of the four | Before | After |
|---|---|---|
| At home | 63% | 60% |
| Out on the street or visiting | 14% | 18% |
| Sitting down in town | 0.9% | 2.4% |
| Places with three or more visitors, at any moment | 0.2 | 0.6 |
| Conversations, all four towns | 9,678 | 10,480 |
| People introduced, all four towns | 1,017 | 1,522 |
| Moves in games and sports, all four towns | 4,714 | 9,022 |
| Hobby practice, all four towns | 1,907 | 1,710 |
| Football moves, all four towns | 182 | 140 |

- All four towns moved the same way in every row. Hobby practice and football fell in all four. Shops had their keepers as before. 900 minutes in a large town took about 16 seconds against 15: more people out and talking, and no one slow spot.
- The tests found three faults in it, now fixed: the baker baked when she called at her workplace on a day off (`jobs.go`); people spent their free afternoon at their own workplace (`outings.go`); and talk at a table wasn't remembered, so the same two could chat again minutes later (`small_talk.go`, `second_table.go`).
- **Rest first** (owner, 19 December 2026; `days_off.go`, `outings.go`). The second outing took no account of endurance, physical or emotional: of 195 in two large towns, 12 set off with tired legs and 10 worn out by people. Now someone with tired legs, or short of sleep, sits at home for a seeded 15 to 45 minutes first; still short of sleep, they stay in. Someone worn out by people stays in or takes a walk, unless they're outgoing, since company helps them recover. The player decides for themselves.
  - Measured again: of 194, none set off with tired legs. Nine were still worn out: outgoing people, or out for a walk. The share of the day people spend worn out didn't fall (7.8%, against 7.3%).
  - The same four towns stayed as lively: 60% at home, 18% out, 2.4% sitting down in town, 0.6 places with three or more visitors, 10,644 conversations, 1,532 introductions, 8,432 moves in games and sports, 1,668 of hobby practice and 155 of football.
- **Found, not from this:** `TestTownsfolkTalkAtTheTeaRoomTable`, a long test the short run skips, fails on `main` too: in seed 1's large town nobody sits at a tea room's table by one o'clock. For the next full check.

A shorter look around (owner, 19 December 2026):

- Looking around a busy street told eight lines of eggs and up to three for each person. The menus already folded these ([long lists fold](terminal.md#long-lists-fold-13-december-2026)); the description didn't.
- **One rule for the page and the terminal** (`ShortText`, `internal/view/scene_text.go`). Six or more kinds of egg are one sentence: "The laying coop is full of eggs: hamburger, steak, meatloaf and five other kinds." Three or more people are told by where they are: "Felipe Delacroix and Pablo Blackwood are to the north."
- **Who they are and a contented face wait for a closer look.** Trouble keeps its own line: someone upset, low, grieving, asleep or dead. One or two people are told in full.
- **Examining someone now says who they are to you and how they look** (`knownAndLooks`, `narration.go`). It didn't before. Examining the coop counts its eggs, as it did.
- The page now reads its description from the same turn as the terminal (`map_view.go`), so the two can't differ.
- Stepping out among three or more people follows the same rule.
- **A walk gives one summary at its end** (`walk`, `walk_notices.go`): "On the way you notice 14 people, Alma Novak, Leah Abebe, and Noah Rossi among them." Two or three are just named, and one is told as before. At most two troubled faces are told; `sights 1` lists everyone with their faces. A list was there before, but anyone's expression cut it short, so one walk gave several small lists and loose lines. It's the same for a walk taken on the page. A long wait past more than eight people names the first three too.

**Playing the owner's town through (19 December 2026).** Copies of the 420-person town, with the five 18+ packs, played through two mornings and evenings in a real terminal. Three faults each stopped the game and left a save that wouldn't open again:
- **Lunch during a poker hand** (`lunch`, `work_breaks.go`). Someone at the table bought their lunch and the table's count of their money wasn't told.
- **A good show in front of someone blushing** (`stage_show.go`). They were left both pleased and embarrassed, which no one can be. Care after agreed play and a close evening had the same fault. `gladden` (`group_feelings.go`) now eases the blush first.
- **An evening that ended awkwardly** (`endClose`, `close_company.go`) always did it: the embarrassment had no time to fade by.

A long wait on a busy street is now one summary as well (`flushHeld`, `walk_notices.go`). "Passes close by", "comes back into view", who they are and calm faces are left to the list, and two troubled faces are told. In a real terminal the bold text had kept "comes back into view" out of the list. The wait from early morning to noon went from over 190 such lines to none.

Found, and not changed:
- "wait until 19:00" isn't understood, only the parts of the day.
- ~~The player's attraction is drawn by the seed and can't be chosen.~~ The new-game menu offers it since 19 December 2026 (below).
- On the performer's day off the show waits for a guest to take the stage.

**A shorter talk menu and look (owner, 19 December 2026).**
- **The start of a talk** (`OpeningChoices`, `opening_menu.go`). Everyone in the owner's town opened with 18 to 22 lines. Hello, how they are, what they've seen and offering help stay on the list, with anything particular to that person: a loss, an account to check, an answer owed. The rest folds under "Ask them about…", "Tell them about…", "Small talk…" and "Between the two of you…". Nothing is taken away, and eight lines or fewer aren't folded. After something is said the menu is still the three lines that fit best.
- **A look** (`FewNamed`, `scene_text.go`). More than five people in one place are three names and how many others, on the page, in "Who's who" and at the end of a wait too. `actions people` lists everyone, and the terminal says so the first time. How you feel shares a line in the terminal, and so do people's faces (`tidied`, `pretty.go`).

**Deliveries, sitting down and hobbies (owner, 19 December 2026).** On a walk or a long wait, two or more people seen carrying something, sitting down or at a hobby are told in one line for each kind, when it ends (`doings.go`): "You see Felipe Jensen with a box of ledgers, Ravi Achterberg with a bolt of cloth, Dev Adeyemi with a parcel of books, and seven others carrying something." One person alone keeps their own line. More than five names are three and how many others, and `sights N` lists them all. Someone carrying a delivery now counts as a person when faces are gathered.

**Indoors, ball games and the weather (owner, 19 December 2026).** A long wait where more than three people come and go is gathered like one on a busy street, people walking past included. With fewer, each person's face is told once, two troubled ones at most. On a walk or a long wait, a game of cricket or football that the player isn't in is one sentence (`watched_game.go`): "A game of cricket ends with Mira Morales ahead, five to nought.", or who is playing if it hasn't ended. Someone in the game, or asked to join, still has it ball by ball. On a walk the weather is told again only when it or the time of day changes, not for each street. On the page, the Back and Close buttons of "What's near me" and Credits are at the top and stay there while the list scrolls. Two evenings on copies of a city of 420 (the cabaret and the pub) and the page in a headless browser were checked.

**Looking after yourself, and fonts that fit (owner, 19 December 2026).** The toilet was in the menus only where it could be used, so a player who needed one elsewhere saw nothing of it. "Look after yourself" is now always on the page and in the terminal's menu: the toilet (by the town's word, saying when it's needed and where to find one), food within reach, rest, sleep and naps, and how to do each. Every other action was compared with the menus: whatever is allowed is listed, and `TestTheMenuHoldsEveryAction` keeps it so. Typed only until now, the last `sights` list is under "Look around". On the page, a conversation's title no longer turns into a column of letters in a wide font: the button beside it moves underneath. Five fonts at three sizes and three window widths were checked in a headless browser for text that spills out or is squeezed.

**Colours, and what stops the player (owner, 19 December 2026).** The terminal and the page's terminal box colour people's names, speech, the headings that say where things are, what can be typed, and what stops the player (`paint.go`; the page turns the same codes into its own colours). They go on as the text is written out, so nothing that reads the words sees them, and no colour says anything the words don't. `colours off` (also under Settings, and `NO_COLOR` for a terminal) gives plain text and is kept for next time; `colours` says what each one means. What stops the player and leaves the next move to them (`interruption.go`) is now told last, on a line of its own with a label: "Someone wants a word:", "Watch out:", "You're needed:" or "On the stage:". What they only notice in passing has none. A sound that goes on through a walk or a wait, such as music from a pub, is told once.

**The Creep Sheet (owner, 19 December 2026).** `creep sheet` writes everything the town keeps about everyone in it to a page beside the save and opens it: where they are, home, work, family, nature, shadow sides in plain words, abilities, feelings, what they care about, who they like, trust, love and have fallen out with, what they keep in mind, and their notebook. The page has a box to search by name, place or anything else. `creep sheet here` prints the people in sight, and `creep sheet NAME` one person, with long lists cut short. It takes no time in town, and the character learns nothing from it. Easy and medium have it (also under Settings); from hard up it says no. For developers, `sloptown creep -db PATH` reads any save. The whole town is already in memory in play, so no large query is needed. A mystery's culprit isn't named, and a child has no love life listed. The facts come from `whole_person.go` in the simulation; the words on the page are the terminal's. When there is multiplayer, each server chooses whether to allow it.

**No looks on the Creep Sheet (owner, 27 December 2026).** It's for feelings and what goes on inside people, to help with debugging and for players who are stuck. How someone looks is for `look`, and what a look can't show, such as a body under clothes, isn't on the sheet either ([mods](mods.md), "Seeing someone undressed"). A new heading on the sheet has to be added to the list in `whole_person_test.go`, so that nobody adds one without thinking of this. Age and birthday are on it.

**What changed on the Creep Sheet (owner, 20 December 2026).** "yes add the what changed part after groups." Each reading is compared with the last one of the same person and marked in brackets: "mood +2 (was +0)", "Likes: Ada 2 (was 1)", "(new)" for a page in their notebook, "(no longer)" for what has stopped being true. It says which day and time it compares with. Opening the sheet twice in the same minute still compares with the earlier time. On the page, each name says how many things changed, and searching for "changed" leaves only those people. In the terminal a long line keeps its first five and whatever changed in the rest. The last reading is kept in a file beside the save (`town-1-creep-sheet-last.json`), not in the save; another town's, or one from later than now, is ignored (`creep_changes.go`). The sheet also named side streets by their ID, and now says their name.

**Choosing who you are (owner, 19 December 2026).** The new-game menu offers everything the seed draws about the player, and each can be left to it. Under four headings that fold away, on the page and in the terminal: name, pronouns, identity and who they're drawn to; their nature and which shadow sides are strong; what they're good at; and their hobbies, hope, home, starting money and who already knows them. A nature is picked in words ("prickly", "in between", "warm") and the seed draws the level within them, so no number is shown and nobody starts with more than the seed could give a townsperson. The look at the town now says who the player is drawn to, which nothing did before, and on medium says they know the people they work with, not "most faces". What was asked for is kept with the town (`self.go`), so the same seed and picks make the same town; with no picks a town is what it was. A home, money or acquaintance that's picked stands whatever the difficulty. A name someone in town has is asked for again. The flag is `-you "attraction women"`, once for each pick. Age and living with family or flatmates wait for those features.

**Slotted words in braces while playing (owner, 20 December 2026).** "slots on", or Show slotted words in {} under Settings in the terminal and on the page, puts {} round every word the game filled into a line, and "slots off" stops. It's off unless it's turned on, and kept for next time like the colours. It's at every level: it shows wording, not how anyone stands.
- A slot filled from a line with slots of its own keeps both pairs, as in {to the {south}}. A word with none belongs to its line, or comes from the code.
- The braces go on as text is written (`cmd/sloptown/slots.go`), from what the simulation says it filled (`trace.go`), so no save, rule or choice has any. The page's "Around you" has them too; its map and buttons don't. With -marked or -echo it isn't there, since a printout must stay plain.

**Toilets, tables and chairs that can be seen (owner, 20 December 2026).** The player saw no toilet anywhere, going to it seemed to do nothing, and cards were hard to start (`room_comforts.go`).
- **The toilet stands somewhere.** Every home and workplace with a free square has one, in the corner farthest from the door. It's on the map, it can be clicked or examined, and going to it is a walk over to it. Townsfolk walk to it too, a square a minute. A van has no room for one, and works as before.
- **Why nothing seemed to happen:** the story narration left out the line that says they went. It's told now.
- **The word** (privy, loo, WC and so on) is still one seeded pick for each town, by era.
- **Tables.** Cards need a thing called a table, and cafés, pubs and tea rooms had none: only the words "at the table". They have one now, and so do restaurants, cookhouses and houses. Townsfolk go over to it before they sit.
- **Sitting down says on what:** the armchair, a chair at the table, the edge of the bed, the kerb.
- **Games begun before this** get their toilets and tables when they're opened, in the plain words, since a save keeps its own copy of the wording.
- **A fault this showed up:** when someone was killed, the record of the nights they’d slept stayed, and a save with a dead person who has slept is refused. A victim killed after their first night would have stopped the game from loading. It’s cleared at the death now.
- Chairs as things of their own, and moving furniture, stay with [clothes and furniture](clothes-and-furniture.md) (step 15).

**What a glance tells (owner, 20 December 2026).** Seeing or hearing someone known said who they were married to and how that person identifies. Now a glance or a listen says a familiar face and their job. A closer look adds who they're with, by name. Nobody's identity is told by the narration, the town's description or another person's words. The Creep Sheet still has it.
- **What someone looks like.** A closer look from beside someone says their build and something about their face, seeded for each grown person and the same every time. It doesn't use or hint at identity. Hair and more clothes come with step 15. Games begun before this keep their own wording, so they don't have it.
- **Still to build: strangers without names.** On hard the owner wants a look to give just “a person” until a closer look or an introduction. Today everyone is shown by name, and commands, menus and clicks on the map use that name, so this is a step of its own.
- **Decided: people tell you themselves** that they're trans, once they trust you, and nobody ever notices or guesses ([relationships](relationships.md)).

**Work, after the owner's shift at the fishmonger's (20 December 2026).**
- A customer who's "just looking" isn't told as served: they're left to look round.
- The sorting game says which tray is which, how far along it is, and whether the last ticket went where it should.
- **The trade's own choices (the owner said yes, 20 December 2026).** `work choices` now brings up two to four small moments from the work itself: “The iron's gone from bright orange to dull red. Work 1: put it back in the fire. Work 2: strike while you've got it out.” What's said points to the better one, the seed picks which come up and which answer is offered first, and each says how it turned out. There are 168, in `moments.sql`, where a new one is a row.
  - Sorting into two trays is left only where the work really is sorting: the post, the papers and the library's returns.
  - More wrong than right never ends “clean, not a bone left”, and getting them right never ends badly.
  - Serving opens to fit the place at the school, the surgery, the vet's, the optician's, the museum, the pub and wherever there are tables.
  - Carrying the post, the papers and the school dinners have their own good and bad endings.
  - Being sent to a shop's station names it: the slab, where it used to say the workplace's blackboard.
  - Games begun before this keep the old questions, since a save keeps its own wording.
  - Still open: six tasks nobody does (watching the door or the room, and serving at the cookhouse), and the line most shops share, “quickly, with a smile”.
- `sloptown jobs` lists every job with what its task says when it goes well and badly, and plays each little game, so nobody has to take each job to read it. `-place fishmonger` shows one place, and `-games` plays every job's game. Serving is talk, so it has nothing to play there. It also shows six tasks that no role does yet.
- **The owner finds a shift a bit boring**, "like working a job in real life". They liked that where they stand decides the work: by a customer they serve, by the counter they fillet. The games themselves need another look.

Still open:

- **Card games are hard to start.** Measured over a day in two large towns and a city: three free people were beside one shop's table for a few minutes a day in most places, so euchre and bridge are seldom offered. Poker, which needs one, was offered for hours. For the hobbies work (step 11).
- **Long waits are slow** in a full town. For the speed step.
- **Conversation.** The owner picked odd lines on purpose, and it mostly held together. Some answers don't fit what was said: "Can you give me a hand?" got "All right. Here's what we'll do." and then the talk ended.
- **The town's description:** see [town news](town-news.md#the-look-at-a-new-town-owner-19-december-2026).

**Nature, shadow sides and abilities explained** (owner, 20 December 2026: "the shadow sides are not explained in a tool tip, neither is the moods … don't moods change, so is someone gravitating toward a mood, how does that work? This should be explained in the character creation screen"). Each nature choice, the shadow sides, and the headings "Your nature" and "What you're good at" carry a sentence or two on what they do in play, in plain words with no numbers (`cmd/sloptown/explain.go`). The heading says that a nature is a lean, not today's feeling: the mood moves all the time and drifts back toward even on its own, at a pace the nature sets (calm people get over low spirits sooner, warm ones keep good spirits longer). On the page it's under each heading; at the terminal, under the choice when it's open or under the cursor; typed, after the question. Checked with `TestNatureIsExplained`.

## G2. Speed at full size

**Why:**
- The largest towns have 250 to 420 people, and up to 150,000 later.
- On timed hard levels, lag costs the player time.
- Towns are meant to run for years.

**What it is:**
- **A turn-time budget:**
  - measured on the largest town over a played day, as the slowest turn and the average;
  - written in [test speed](test-speed.md);
  - a test fails when a turn passes the budget by a margin.
- **Profile first, then fix** what the profile shows. The last profile found most time in building scenes for people who didn't need them.
- **Over years:**
  - the save size is measured at each year's end in the long-run test ([town calendar](town-calendar.md));
  - old events are folded into summaries once the save passes a size.
- **Later, for the city:** people far from any player act in summary (a day at a time) rather than minute by minute. That's [big town](big-town.md)'s plan, and the budget tells us when it's needed.

**Steps:**
1. Measure and set the budget.
2. Profile and fix the worst.
3. The budget test.
4. Event folding, before the long-run test.

## G3. A modder's guide

**Why:** the end goal is a game others mod ([end goal](end-goal.md)).

**What it is (`docs/modding.md`, new):** a step-by-step guide that builds one small example pack from nothing. The pack ships with the game as a working example (`packs/example`). The guide goes:
1. a pack's folder and manifest, its name and version;
2. adding words: phrases, richer-word lists, a setting's names;
3. adding a place: a street business, its roles, its wares, which settings have it;
4. adding a supply chain link;
5. adding a material, a kind of thing and a recipe, after [materials](materials.md);
6. adding a skill and a how-to, after [mentors](mentors.md);
7. sources, licences and credits;
8. checking it with `packcheck`, and what each error means;
9. bundling it with others, and how packs meet through the shared systems ([mods](mods.md), "Mods work together").

Each step has the exact files, written plainly, and what the player will see.

**Kept true:** a test builds the example pack and plays a short game with it, so the guide can't go stale.

## G4. Licence checks in packcheck

**Why:** [decision 0004](../decisions/0004-free-and-open-content.md) says every pack lists its sources and licences, and NC, ND or unlicensed material is refused. Nothing checks this yet.

**What it is:**
- **The manifest gains `sources`:** for each file or table, its source, its licence (from a fixed list: CC0, public domain, CC BY 4.0, CC BY-SA 4.0, MIT, BSD, Apache 2.0, GPL-3.0, the WordNet licence, OFL), and the credit to show.
- **packcheck refuses a pack** whose material has no source, a licence not on the list, or an NC or ND licence. It names the file and says what to do.
- **The game gathers every pack's credits** into one list, `credits` in the game and a file in every copy, with the base game's own (WordNet, the art in the web view, the music).
- **The base game passes its own check,** so the rule holds for us too.

**Steps:**
1. Sources in the manifest, and the check.
2. The base game's sources listed.
3. The credits list in the game.

## G5. Building for release

**Why:** a free, open-source release in a store ([end goal](end-goal.md)).

**What it is:**
- **Builds for Linux, Windows and macOS,** each a single download with the word catalog, the art, the music and the example pack inside. Nothing is fetched at first run.
- **A check on a clean machine** (a fresh container or virtual machine for each system):
  - the game starts with no network;
  - a new game plays a day;
  - a save reloads;
  - the screen reader text is present.
- **A version number and release notes** from the plans' results.
- **The licence and credits** in every copy.
- The store page and its text are the owner's to write and choose.

**Steps:**
1. Reproducible builds.
2. The clean-machine check.
3. Packaging per system.

**The playtest build (19 December 2026, roadmap step 9).** `scripts/playtest-build.sh VERSION` makes one download each for Linux, Windows, and Macs with an Apple or an Intel chip, about 11 MB apiece, in `dist/`. Each is made from the last commit, not the working files.
- **In each:** the game with its words and art inside; the example, magic and murder mystery packs; an empty `mods` folder; how to play and how to report a fault (`PLAYTEST.txt`); every licence, and where the source is. `packcheck -release` refuses an adult pack, so none can get in.
- **Started on its own** (a double-click, with nothing typed), it offers the player's games or a new one, saves in a `saves` folder beside itself, and finds its packs there whatever folder it's started from (`cmd/sloptown/release.go`). Run from the source, the command line is as it was.
- **The check:** `scripts/check-playtest.sh FILE` unpacks a download in an empty folder with an empty home and the network off, plays into the second day, reopens the save, and checks the text is plain and whole. The Linux download passed.
- **Not tried yet:** Windows and Mac. Both build, but neither has been started. The Wine on this computer (7.0) is too old to run the Windows one. The Mac copies aren't signed, so a Mac warns before opening one; `PLAYTEST.txt` says what to do. Trying them waits until roadmap steps 27 and 28 (owner, 19 December 2026; renumbered 21 December).
- **Saving in a large town: done, 19 December 2026.** Six hours of waiting in seed 42's large town went from 73 seconds with a save to 7; without a save it takes about 5. Going out, home and sleeping eight hours takes 8 with a save and 7 without. The story, the town and its people, things and places came out the same as before.
  - The town is kept in memory between turns, and used only while the save holds, byte for byte, what it was made from. Otherwise, and every 60 turns anyway, the save is read and checked in full (`internal/storage/kept_state.go`). Only the rows that changed are written again.
  - The turns of one long command (a wait, a sleep, a walk) are written together, about once a second and always before the player is asked for anything (`internal/storage/hold_turns.go`). A computer that stops in the middle of a long wait loses about the last second of it.
  - Found on the way: opening the menu beside a home's door could bring the person inside out to it, in a game without a save, because planning a knock already moved them. Now only a real knock does (`internal/simulation/visit.go`), and `TestLookingChangesNothing` checks that looking changes nothing.
  - Checked: the short tests for the simulation, storage and terminal pass. The full check and the printouts weren't run.
- **Still to come, in roadmap step 28:** signing, release notes, music once there is some, and the check on real Windows and Mac machines.

## G6. Other languages

**Why:** the words are already in the catalog, which is the hard part.

**What it is:**
- **The rule now:** no new English written in Go. Every word the player sees comes from the catalog. The [full-town clean-up](full-town-cleanup.md) is removing the hard-coded wording that remains.
- **Later, a language pack** is the same phrases and word lists in another language, with its own grammar helpers (plurals, articles, gender) where it needs them. The simulation doesn't change.
- **A test lists any player-facing English left in Go,** and the list should shrink to nothing.

**Steps:**
1. The test that lists it.
2. The clean-up empties the list.
3. Later, one language pack as the example.

## G7. Error reports the player can send

**Why:** players will find bugs. A short report saves guessing.

**What it is:**
- **When the game hits an error,** it says so plainly and writes a short report next to the save. The report holds:
  - the game's version;
  - the seed and settings;
  - the packs;
  - the last twenty commands;
  - the error.
- **Nothing personal is in it:** no names, paths or machine details beyond the system type.
- **The player chooses** whether to attach it to an issue. The game never sends anything itself; it runs offline.
- **The report replays:** `sloptown replay REPORT` plays the same commands on the same seed, so the bug can be seen.

**Steps:**
1. The report on error.
2. Replay from a report.
