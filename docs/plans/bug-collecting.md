# Bug collecting

Owner request, 14 December 2026: **in the base game.** Not designed in detail or built. A gentle hobby like the others ([hobbies and play](hobbies-and-play.md)), for the player and the townsfolk alike.

## What it would be

- **Seeded bugs.** Each town has its own creatures, drawn by the seed from a long list in the word database: beetles, butterflies, moths, bees, crickets, ladybirds, dragonflies, snails, spiders and the like, each with a few seeded details (colour, markings, size, how it moves) so no two towns' collections match. Real, ordinary creatures, with names a pack can add to.
- **Where and when.** What's about depends on the place (planters, gardens, the sports field, the edge of town, under stones), the season, the time of day and the weather ([richer words](richer-words.md), step 1, and the sun, step 6): moths at dusk, butterflies on warm still afternoons, nothing much in rain or frost. Some are common, some rare, and a rare one is a story.
- **Finding and catching.** Search or look closely somewhere likely; perception and patience help, and a hidden skill grows with practice. Catching takes a net or a jar, bought in a shop ([money](money.md)), and can fail; coordination helps. Everything is a numbered choice, reachable with Up, Down and Enter.
- **Keeping or letting go.** A catch can be kept in a jar for a while, drawn and noted, then let go; or, by the player's choice, kept in a collection at home. The words describe each one in a seeded line or two (the things to read, [richer words](richer-words.md)).
- **Showing it.** A good collection or a rare find can be shown to a friend, the school or the museum, and talked about. A town with a museum may hold a yearly show (hobbies and play's occasions).
- **Townsfolk too.** Children and curious townsfolk collect by their nature and the seed, swap finds, boast about a rare one and tell you where they saw it. Same rules as the player.
- **Sound.** Crickets and bees are part of the ambient sound ([sound](sound.md)).

## The owner's answers (14 December 2026)

1. **Keeping is the player's choice**: let go, keep for a while, or keep for good.
2. **After money.**

## Steps (proposed 14 December 2026)

Each step is played in a large town and a village, with a printout read through.

1. **Seeded bugs and looking for them.**
   - The word database gets a list of ordinary creatures. Each has a kind (beetle, moth, butterfly, bee, snail, spider, cricket, ladybird, dragonfly, woodlouse and so on), where it lives (planters and gardens, the sports field, walls and stones, the street), when it's about (day, dusk, night), its seasons and how rare it is.
   - Each town gets a seeded share of the list, each with a seeded detail (colour or marking) from a list.
   - `look for bugs`, wherever you are, takes a few minutes. What's about depends on the place, the season, the time of day and the weather: nothing much in rain, snow or frost.
   - Being curious and patient helps. A hidden skill grows with each search, like the other hobbies.
   - A find is described in a seeded line and noted in the journal. A first find of a kind is a discovery.
   - Townsfolk who are curious, children most of all, look for bugs on their outings by the same rules, and are seen doing it.
2. **Catching and keeping.**
   - A net and a jar come from a shop for money.
   - Catching can fail; deft hands help.
   - The catch can be let go, kept in the jar for a while, or kept for good in a collection at home, as the player chooses.
3. **Showing and telling.**
   - Showing a find to a friend, the school or the museum.
   - Townsfolk boast of a rare find, swap and tell you where they saw one.
   - A yearly show where there's a museum.
4. **Sound**: crickets and bees in the ambience, with the sound work.

## Step 1: seeded bugs and looking for them (14 December 2026)

`bugs.go`, with the word list in `bugs.sql` (43 ordinary creatures and 12 details).
- **The town's own.** A town the player sized, on town time, gets a seeded 26 to 34 of the creatures, each with a seeded detail ("a glossy field grasshopper"). It's saved with the town.
- **Looking.** Out of doors, `look for bugs` spends a minute looking where you stand: in the planter if one is in reach, in the grass on the sports field, or along the foot of the wall anywhere else on a street. It's in the menu out of doors.
  - **What's about.** It depends on the place, the season and the time of day: day, dusk (the evening) or night. In rain or snow, only the woodlice, snails, earwigs and centipedes are out.
  - **Nothing about.** When nothing is about there at all, you're told so: "Nothing seems to be about there at this time of year, or in this weather."
- **Finding.** Sharp eyes, a curious nature and a hidden skill help. The skill grows a step every seeded 4 to 8 looks, up to 10. Common creatures turn up three times as often as rare ones.
  - A find reads "You find a glossy field grasshopper in the grass."
  - The first of each kind adds "You've never found one before."
- **How people feel about bugs** (the owner, 14 December 2026: "some npc should love bugs some should care and other bugs creep them out"). Everyone, the player too, loves bugs, doesn't mind them, or is creeped out by them. It comes from the seed, leaned by their nature: curious people lean toward loving them, focused ones toward being creeped out, and children more often love them. It's worked out, never stored. Each end has its strength:
  - **Loving them**, they have the patience: their skill grows a step two looks sooner. A find adds "You could watch it for hours." A first find of a kind, or a rare one, pleases them.
  - **Creeped out**, they're quick to spot one, a head start of 10 in 100, if they look at all. A find adds "Your skin crawls, and you take a step back."
  - Not minding them, they look like anyone else.
- **Townsfolk.** Those who love bugs, on an outing to the sports field, look for them one minute in twelve, by the same rules. The creeped-out never go looking.
- `TestLookingForBugs` (seed 42, large town):
  - the share is the same for the same seed;
  - looking indoors is turned away;
  - over the summer's dry daytimes on the field, 4204 looks found the field grasshopper 596 times, the common blue 372 and the rare azure damselfly 201, each first find said once;
  - skill reached 10;
  - in the rain only the wet-weather creatures were about;
  - the player's feeling was in the words of every find;
  - of 155 townsfolk, 51 love bugs, 64 don't mind them and 40 are creeped out;
  - someone who loves bugs looked for them on the field, and someone creeped out never did;
  - the save restored.

  Passed.
- Played live on seed 42 (a large town, the first day of spring, in the rain): by the planter and on the field, nothing was about, and the game said so.

Not yet: a journal line for a find, and what onlookers see; catching and keeping (step 2).

Checks (14 December 2026), with bug collecting, several stories, the quotes taken out, the eleven new plays and the map's name tags together: the full suite passed (simulation 3741s). Three tests that expected a Shakespeare quote were changed to expect none, and pass. The smoke hash was unchanged. Eighteen printouts changed, read through and recorded again: the map numbers and "Who's who" lines, no quotes, "look for bugs" in the menu, new chapter names, and people and seeded moments moved by the new story events.
