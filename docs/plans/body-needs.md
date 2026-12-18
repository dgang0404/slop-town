# Food, toilet and tiredness in everything people do

Owner, 18 December 2026: plan how the toilet works at work, so the same thing carries over to the arcade, the rest of the town and the hobby packs (birdwatching, hunting and fishing, reptiles and amphibians, and any other). "If a person hasn't eaten in a while it should affect your work", and the toilet the same. It has to be "easy to build modularly so we can layer things on top of each other".

So it is one shared rule. An activity says what it's like; the rule does the rest. No job, game or pack writes its own hunger or toilet code.

## What is there already

| Need | What brings it on | What it does now |
| --- | --- | --- |
| Hunger (`hunger.go`) | Waking without having eaten since the last waking, or a whole day awake with no meal | A point less strength, tires sooner, hard work trains nothing |
| Days without food (`famished.go`) | The third day | A hungry line with every action; talk narrows to asking for food |
| The toilet (`toilet.go`) | Waking, meals and drinks | Put off too long, a point less charm and strength |
| Tiredness (`sleep_length.go`, `sleep_quality.go`, `endurance.go`) | Short or bad nights, walking | Groggy, exhausted, irritable; the exhausted can't work |

**What's missing:**
- Doing a task (`work.go`), the batch a maker turns out (`work_outcomes.go`), sports, cards, darts and practising a hobby read people's plain stats, so hunger and the toilet don't touch them.
- Nothing is felt the same day for a missed meal.
- The player isn't stopped by a need during a long action.
- Townsfolk at work go to the toilet without leaving their post or taking any time off it.
- There are no meal breaks.

## The rule

1. **One answer to "how are they now?"** One function in `internal/simulation` takes a person and gives a modifier for any check ([checks with modifiers](stats.md#checks-with-modifiers-owner-18-december-2026)): nothing when they're well, worse for each need left unmet. Every check on doing something well adds it once. Games with their own rules turn it into their own terms in one place each.
   - A peckish person loses a little, a hungry one more, and someone days without food the most. Putting off the toilet and being groggy or exhausted count too. The sizes are seeded by person and need: some people work well on an empty stomach.
   - Strength and charm are already a point lower for some of these (`strengthNow`, `charmNow`). A check uses either those or this modifier for the same need, never both.
   - It tips a result and never decides it. Feeling well is worth nothing extra.
2. **Peckish, the same day.** A seeded 5 to 8 hours after waking or the last meal, someone is peckish until they eat: a small modifier, and "You could do with something to eat." Hunger after a day stays as it is. Nobody starves in the base game. (The owner left how soon to whatever layers most easily, 18 December 2026; this is one more stage in the same rule.)
3. **An activity says what it's like, as data:**
   - whether it can be left for a few minutes at any time, only between turns or rounds, or not without losing something;
   - whether someone else can take over;
   - whether it's far from a toilet and food, so people go and eat before setting out, and take food;
   - how tiring it is.

   An activity that says nothing gets safe answers: it can be left at any time, nobody takes over, and it's near home.
4. **Taking a break.** A need that comes on during an activity is met at its next good moment: they go, it takes its real minutes, and they come back and carry on where they left off. Never a jump in time. Townsfolk choose when by nature: some go at once and some put it off. The player's long action stops with a plain line and the choice to go, eat or carry on.
5. **The same for the player and townsfolk,** and nobody sees a number. Others see only what shows: someone gone from the counter, or fidgeting.

## At work

- **The toilet:** staff use the one at work. They leave the post for it, someone else on shift covers if they can, and otherwise customers wait. One person at a time.
- **Meals:** a shift long enough has a meal break at a seeded time, staggered so the place isn't left empty. People eat what they brought, what the place sells, or something from nearby.
- **The boss minds only if it's overdone** (owner, 18 December 2026). Ordinary breaks never count against anyone. Long or frequent ones, beyond a seeded allowance, can be noticed, depending on the boss's nature, and lower standing a little. Going when the need is real is never overdone, so nobody is marked down for their body.
- **The work itself:** the modifier joins the check for doing a task well.

## Everywhere else

| Activity | When it can be left | Anything special |
| --- | --- | --- |
| Cards and board games | Between hands or turns | The table waits a few minutes, as for anyone |
| The arcade | Between games; leaving in the middle risks the game | "Are you on this one?": the machine is kept for a short break only |
| Sports | At breaks in play | A substitute if there is one |
| Bug collecting, birdwatching, reptiles and amphibians | Any time, but the creature may be gone | Out of town: go and eat first, take food |
| Hunting and fishing | Any time; a bite or a trail may be lost | Out longest; the catch can be a meal |
| Practising, reading, study | Any time | |

Out of town with no toilet near, people manage, in one gentle line at most. It's never described.

## What a pack does

A pack adds an activity as data with the answers in point 3, and gets hunger, the toilet, tiredness, breaks and the player's choices with it. A pack can also add a need of its own, such as the health pack's illnesses or harsh weather's cold, by giving it stages, a modifier and what puts it right. The job, game or hobby doesn't have to know.

## Order

1. **With jobs (roadmap step 6), before the work tasks:** the shared rule, peckish, the activity data and breaks; then work uses them.
2. **Also in step 6, once work has it:** what the base game already has: hobbies, cards, sports, darts and bug collecting.
3. **The arcade and later pastimes** declare theirs when they're built.
4. **The town's new places and the council** (steps 11 and 12) use the same data: rations and the free kitchen are more ways to eat.
5. **The hobby packs** (step 24) declare theirs. [The modder's guide](release-and-tools.md) explains how.

**Done when:** one function gives the modifier and every check on doing something well uses it; a hungry worker does worse than the same worker fed, over many seeded shifts; a break takes real minutes and the activity carries on after it; a counter left alone makes customers wait; an overdone break can be noticed and an ordinary one can't; a test activity added only as data gets all of this; the player and a townsperson get the same results; saves restore in the middle of a break; the short tests pass.

Nothing here is built yet, apart from the table at the top.
