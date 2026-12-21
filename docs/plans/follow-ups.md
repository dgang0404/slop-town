# Follow-ups and endings

The owner, 20 December 2026: "working in the game is boring … like real life, it should be fun. Everyone is working at their job, workplace; no one goes out really to other spots … I feel like wildlife needs work. I saw a fox and it just said I saw a fox, no follow up or resolution. I feel like in conversation there could be more follow up and resolution as well with some dialogue. Workplaces need more collaboration."

One problem in four places: things begin and stop. A moment should lead somewhere, and often come back later with an ending. Money, supply chains and materials (roadmap steps 13, 15 and 18) will add errands and reasons to move about, but they don't give a sighting an ending or make a shift fun, so this is a step of its own.

**When:** right after the council, before the rest of roadmap step 12's new places (owner, 20 December 2026). **Order,** as the owner ticked it:

1. **Work together.** Shifts have moments shared between workers, seeded by the place and the people: a rush where two cover for each other, someone asking for a hand, a mistake someone else catches (or doesn't), a running joke between two who get on, a slow hour that turns into a chat, someone from another trade dropping in with a delivery, a favour or a question. Townsfolk have these with each other as the player does, and each is something that happened: told, remembered, and changing how they get on.
2. **Townsfolk going out.** Beside work and home: errands at other shops, lunch or a break somewhere else, visiting a friend at their work, stopping to talk on the street, by each person's nature and routine. Missed encounters stay possible; nobody is sent to meet the player.
3. **Wildlife follow-ups.** A sighting goes somewhere: what the animal does next (watches, slinks off, carries something, calls), coming back at its own times, a den, nest or trail that can be found, and townsfolk who saw it too and mention it later. Words-only, by the seed and the season.
4. **Conversation follow-ups.** Replies that lead on to a next line, and things said that come back: a promise kept or forgotten, a worry shared that gets an ending the player may hear about, a question answered days later.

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
