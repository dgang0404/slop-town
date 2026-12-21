# Follow-ups and endings

The owner, 20 December 2026: "working in the game is boring … like real life, it should be fun. Everyone is working at their job, workplace; no one goes out really to other spots … I feel like wildlife needs work. I saw a fox and it just said I saw a fox, no follow up or resolution. I feel like in conversation there could be more follow up and resolution as well with some dialogue. Workplaces need more collaboration."

One problem in four places: things begin and stop. A moment should lead somewhere, and often come back later with an ending. Money, supply chains and materials (roadmap steps 13, 15 and 18) will add errands and reasons to move about, but they don't give a sighting an ending or make a shift fun, so this is a step of its own.

**When:** right after the council, before the rest of roadmap step 12's new places (owner, 20 December 2026). **Order,** as the owner ticked it:

1. **Work together.** Shifts have moments shared between workers, seeded by the place and the people: a rush where two cover for each other, someone asking for a hand, a mistake someone else catches (or doesn't), a running joke between two who get on, a slow hour that turns into a chat, someone from another trade dropping in with a delivery, a favour or a question. Townsfolk have these with each other as the player does, and each is something that happened: told, remembered, and changing how they get on.
2. **Townsfolk going out.** Beside work and home: errands at other shops, lunch or a break somewhere else, visiting a friend at their work, stopping to talk on the street, by each person's nature and routine. Missed encounters stay possible; nobody is sent to meet the player.
3. **Wildlife follow-ups**, and a follow-up for every discovery (owner, 21 December 2026: "there should be a little follow up once you discover something, even if all the player gets is some words"; like a song that changes something small every few seconds to keep the listener hooked). **Wildlife follow-ups.** A sighting goes somewhere: what the animal does next (watches, slinks off, carries something, calls), coming back at its own times, a den, nest or trail that can be found, and townsfolk who saw it too and mention it later. Words-only, by the seed and the season.
4. **Conversation follow-ups, deep as well as wide** (owner, 21 December 2026: "the conversations are wide but not deep"). Today each talk between two is one event, one line and one reply (`Exchange{Words, Reply}`), from about 3,600 lines and 283 word lists; 152 lines have word slots, but no word list holds slots of its own, so nothing nests. Two things, keeping talk coherent and leaving room to follow up later:
   - **Threads three or so lines deep.** A reply can lead on to a next line and a last word ("Did you hear about the mill?" / "No, what happened?" / "Flooded again." / "Not again."), each line chosen from what was just said, the two people's natures and how they get on. Townsfolk talk this way with each other as with the player, and the player picks their own next line.
   - **Nested slots.** A word list's entries may hold slots of their own, to a fixed depth, so that people who play a lot don't come to see the templates. The same slot keeps its word within one thread, so a conversation stays coherent.
   **Conversation follow-ups.** Replies that lead on to a next line, and things said that come back: a promise kept or forgotten, a worry shared that gets an ending the player may hear about, a question answered days later.

Each part is its own commit, with the same rules for the player and townsfolk, no forced plots, and every line varied by seed and nature.

## Part 1: work together (built 21 December 2026)

- `shift_moments.go`. Wherever two or more are on shift at the same place (by `workShiftOf`, so staff, hands and contracted workers alike), now and then, seeded by the place and the minute, something passes between two of them. In seed 42's large town that's about a hundred moments over ten hours of a working day, across all its places.
  - **A hand.** One asks another for a hand ("with the far shelves", "with a ladder that needs holding"). The other gives it, or can't just now, on a d20 check with their warmth, how they feel about the asker, a favour they owe (+4) and distrust (−3). A hand given leaves a favour owed; the next hand the other way returns it. A favour owed and not given, refused or left to lapse, cools the one who's owed.
  - **A slip.** A small slip ("a label stuck on upside down"), caught on a check with the catcher's eye and carefulness; caught, the one who slipped warms to them. Missed, nobody tells it, but the player who slipped knows.
  - **A running joke.** Only between two who both like each other (6 or more). Each pair has its own seeded subject ("the drawer that sticks"), and it grows: a joke, then brought up again, then they only have to mention it. Both are pleased.
  - **A rush**, at a shop that's open: worked side by side, and both are pleased.
- The player is the same as anyone. Asked for a hand, they're told so ("Type pitch in to help."); a wait stops for it. `pitch in` helps; after 15 minutes the coworker manages alone, and a favour owed then cools them. `ask NAME for a hand` asks a coworker on shift. Others at the place hear each moment told; nobody else does.
- Kept with the town: favours owed, running jokes and their count, and an ask waiting on an answer, all checked when a town loads.
- Not built yet from this part's list: a slow hour that turns into a chat, someone from another trade dropping in with a delivery. They need townsfolk going out (part 2) first.
- Checks: `TestWorkingTogether`, `TestShiftMomentsComeUp` (townsfolk moments come up in a morning; the player, on their next working day, pitches in and asks in turn; it all saves).

## Part 2: townsfolk going out, first piece (built 21 December 2026)

- **Where a working day went, before.** Seed 42's large town, about 128 adults, hour by hour: at most 13 were ever in a shop or other place that wasn't their own work, 50 to 86 sat at home through the day, and nobody left work at midday. Evenings already filled the street with walks.
- **Lunch out** (`lunch_out.go`). When a worker's lunch is due, they go out on a d20 check against 10, with how outgoing they are and +2 if they value their leisure. They pick the nearest open place, other than their own work, with a table to eat a packed lunch at, or food they can afford; a café or a pub first. There they eat what they brought, or buy something and eat it, by the same actions as the player, so whoever's in sees it; then they sit at the table with whoever's there until it's time to head back, 30 to 50 minutes after setting off. One away from a place at a time, so it's never left empty. Back at work, the day goes on as before.
- **Errands.** Anyone on an outing to a shop now and then buys something there, once a day: the cheapest ware they can spare a third of their money for, by the buy action, on a d20 check against 9 with their outgoing nature for and their carefulness against.
- Found on the way: only 1 of the town's 17 shops had food for sale, so most lunches out are packed lunches eaten at a café or pub table.
- Kept with the town and checked when one loads: the day of a lunch out, where, and when they head back; the day of an errand.
- Check: `TestLunchOut` (some go out for lunch and are back at work fed; someone buys something on an outing; it saves).
- **A visit as well as lunch.** A worker going out for lunch goes first where someone they like is working, so lunch is also a visit to a friend at their work.
- Already in the game before this part, and left as they are: seeking a friend looks for them at work during their shift (`seek.go`), and small talk stops two who know each other on the street or in a shop (`small_talk.go`).
- **Speed.** Shift moments are looked for every 10 minutes at each place, with ten times the chance, not every minute; unanswered asks are found without sorting the cast; and a lunch out checks the cheap things first. The cast of a large town makes per-minute passes over everyone costly.

## Part 3: wildlife follow-ups, first piece (built 21 December 2026)

- `wildlife_watch.go`. A sighting starts a short watch, the same for the player and the townsfolk who stop to look:
  - **What it does next.** Looking again within 10 minutes follows the same animal: "The fox lifts its head and looks straight at you." Keeping track is a d20 check against 8 with their eye and carefulness; missed, "You look away for a moment, and the fox is gone."
  - **An ending, and where.** Looked at once more, it goes: "The squirrel scampers along the fence and into the big plane tree, and is gone." Whoever saw it go knows its haunt on that street from then on (24 at most, the oldest forgotten first). The next sighting there is +3 easier and told as "It's by the big plane tree again, where it lives." Each animal's haunt on a street is a seeded pick, so it's the same place for everyone.
  - **Seen by others.** Anyone on the same street sees someone stop to watch: "Lina Rossi stops to watch a fox." and "… watches the fox go."
  - Townsfolk who stop for wildlife follow their watch to its end on their own turns.
- All the words are seeded lists for each kind in `wildlife.sql` (what it does next, how it goes, where it lives); none are in the Go code.
- Kept with the town and checked when one loads: a watch under way, and the haunts someone knows.
- Checks: `TestWildlifeFollowsOn`, `TestAKnownHaunt`.

### Looking and listening (owner, 21 December 2026, by the question tool)

- **One `look for wildlife`, and narrower looks.** `look for wildlife` finds anything wild that's about, from the base game or a pack. Narrower commands focus on one group and do better at it: `look for bugs` in the base game, and packs add their own (`look for birds`, `look for frogs`). Each group keeps its own follow-ups (bugs: the net and the jar). Some things are a low chance by looking, such as fish.
- **Listening as well as looking.** Birds and some bugs make sounds; others don't. Hearing something (a rustle, a call, a chirp) is a follow-up in itself; another command investigates it and gives access to whatever it was, with its usual follow-up. Listening serves hunting too, in the hunting and fishing pack (a rustle in the undergrowth).
- **Listening, built 21 December 2026.** `listen` out of doors may catch an animal that's about on the street (at its hours, seen or out of sight), by a d20 check with the listener's ear and carefulness against the animal's caution, without saying what it is: "You hear a short, hoarse bark, somewhere close by." `look for wildlife` or `investigate` within 10 minutes goes after the sound and always finds what made it ("You follow the sound. It's a fox." and what it's doing), and the watch goes on from there. Each kind's sounds are a word list in `wildlife.sql`; a kind with none is silent, and a pack decides for its own. Check: `TestHeardBeforeSeen`.
- **Bugs join `look for wildlife`, built 21 December 2026.** Where no animal is about, a look for anything wild may turn up a bug, by the same check as `look for bugs` less 4 (`wildBugLess`), with its usual follow-up (catch it or leave it, its fact the first time). Indoors it stays an animal look only. `TestABugWhileLookingForWildlife`.
- **Word of an animal goes round, built 21 December 2026.** Someone who followed an animal home keeps it as news for two town days (`wildNewsDays`). Talking with someone who doesn't know that place, they may say "I saw a fox go into the old drain, on Mill Lane", and the other answers from a seeded list and now knows where it lives too, so can look there with the known-haunt help. Player and townsfolk alike; it comes after what's on their mind in a resident conversation. `TestWordOfAnAnimalGoesRound`.
- **Townsfolk listen too, built 21 December 2026.** A townsperson who stops for wildlife sometimes listens first, by their own seeded habit (one stop in 2 to 5, more often the careful than the curious), and a sound they heard brings them back to go after it while it's fresh, the same as the player's `listen` and `investigate`. `TestTownsfolkListenForWildlife`.
- Part 3 is done. Next: part 4, conversation follow-ups.

## Part 4: conversation follow-ups, first pieces (built 21 December 2026)

- **Nested slots.** A word list's words may hold `{~list}` slots of their own, filled in turn to three lists deep (`slotDepth`); deeper, a slot says its list's name. The journal reads nested lines back. A thread can share a keep, so a list says the same word all through it. `TestNestedWordSlots`; `TestEveryWordSlotHasItsList` now checks nested slots have their lists.
- **Threads four lines deep** (`threads.go`, words in `threads.sql`). Three kinds to start: news ("Did you hear about the bridge getting a new clock?"), plans, and remembering. The reply is warm or cool by a d20 check with the listener's warmth, +3 if they're fond of the speaker (`threadTarget` 10). The line that leads on asks more or lets it go, and the last word is warm only if they were warm and it led on.
  - **The player** opens one from the talk menu; after the reply, the talk menu opens again with the two ways to lead on first (ask more, or let it go), open for ten minutes (`threadFresh`).
  - **Townsfolk** talk one through in one go, asking more by a check with curiosity and outgoingness.
  - `TestConversationThreads`.
- **Townsfolk open threads with the player too, built 21 December 2026.** Someone who knows the player may open one in passing. The player answers in their own words: a reply (warm or cool, the warm first in the talk menu), then the townsperson leads on, asking more by their curiosity and outgoingness only if the reply was warm, then the player's last word. `TestATownspersonOpensAThread`; `TestAThreadInPlay` covers the player's own opener through the coordinator.
- **Threads in older saves:** a save keeps the words it was made with, so threads show in towns made from 21 December 2026 on; an older save opens without them.
- **Two more kinds, built 21 December 2026:** work and food, five in all. Weather is left to the weather's own lines, so a thread never talks of rain on a dry day.
- **Still to come in this part:** and things said that come back later: a promise kept or forgotten, a worry that gets an ending, a question answered days later.

## Notes on easy, and "One moment…" (owner, 21 December 2026)

- The owner saw commands on easy without their `//` note. Checked against every command the menu prints: `arrest`, `join the law`, `train with`, `practise forms`, `refuse`, `turn back time`, `bingo` and `dominoes` (and their parts) had no note, and today's `ask the … for a hand` would have shown the note for asking someone's number. All now have their own; a note can have a `*` for a name in the middle ("ask the * for a hand"), so it's told apart from other commands that start the same way. `listen` now says it may hear an animal, and the new `investigate` has its note.
- A command that takes a second to play out showed nothing until "Time is passing…" after a second and a half. The page now says "One moment…" straight away, and "Time is passing…" after that for a long wait. The "What's near me" box already said "One moment…" at every step, and the other pop-ups (travel, a closer look) are drawn without waiting for the game, so no other loading message is needed.
