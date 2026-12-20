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

**Gaps before step 6**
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
4. **The town's new places and the council** (step 12) use the same data: rations and the free kitchen are more ways to eat.
5. **The hobby packs** (step 20) declare theirs. [The modder's guide](release-and-tools.md) will explain how.

**Done when:** one function gives the modifier and every check on doing something well uses it; a hungry worker does worse than the same worker fed, over many seeded shifts; a break takes real minutes and the activity carries on after it; a counter left alone makes customers wait; an overdone break can be noticed and an ordinary one can't; a test activity added only as data gets all of this; the player and a townsperson get the same results; saves restore in the middle of a break; the short tests pass.

## Step 6 implementation and checks

`Town.BodyModifier` is applied to raw abilities. It counts one stage each for food and sleep, plus putting off the toilet and any extra needs. Existing lifting and charm rules still use their adjusted abilities separately. Appetite starts five to eight hours after waking or eating. Delaying a meal has a same-day effect.

The catalog in `jobs.sql` describes work, practice, study, table and field games, darts and looking for bugs. Players can stop a long action to meet a need and repeat the command to resume it. The remaining minutes, breaks and the player’s last choice are saved. Table and field play can wait. Staff on a break stop serving. A suitable colleague can cover, otherwise a shopper waits. Lunch uses actual food, including something packed from home, and a shop staggers departures. Genuine needs are exempt from the keeper’s allowance.

A pack adds entries to `rules.Activities`. An entry with a label and positive duration is playable as `activity NAME`. For example, a rehearsal could use the following data.

```json
{
  "rules": {
    "Activities": {
      "rehearsal": {"Label":"the rehearsal","Minutes":45,"Leave":"turn","Interval":5,"FarFood":true,"FarToilet":true,"Exertion":15}
    },
    "Needs": {
      "cold": {"Relief":"rest","Stages":[{"After":60,"Low":1,"High":2},{"After":120,"Low":2,"High":3}]}
    }
  }
}
```

Without settings an activity can be left at any time, with facilities nearby and no cover. `Cover` allows a replacement where the activity has one. `Exertion` is active minutes per fatigue step. Extra stages measure minutes since waking or relief. The range at the latest stage gives the seeded penalty. Use an existing relief action such as rest, eating or going to the toilet. New kinds of consequences for abandoning a game or losing a catch belong to the activity that introduces them.

The checks compare fed and hungry work on the same rolls for the player and a resident, verify the order of need stages, save a break in progress, resume a data-only rehearsal, and test cover, rest, noticing excessive breaks and the effect on games. The arcade and future packs remain outside this step.

Build, vet and the short tests passed, including the station round after a break and the counter being unavailable until someone returns. No open test blocker. Field games wait during a break when there is no replacement. The existing matches have no reserve bench. Work cover uses available staff on shift.

## Knowing your own character, mirrors and washing (owner, 20 December 2026)

All four parts are built, but for what each says is still to come. "is there showering or bathing … if there is a mirror it would be cool to get a description of yourself maybe an option or 2, we can add more with the haircut and clothes mod … is there a command that tells me a little about my character without giving away all the stats"

1. **`about me`: built 20 December 2026** (`about_self.go`, words in `about_self.sql`). Also `who am i`, and About me under Me in the menus. It's at every level and uses no time. It tells name, why they came, identity, pronouns and who they're drawn to; how they look; home, partner and job; nature in words; what they enjoy and hope for. No number is told, nor shadow sides, abilities or what others think: those stay with the [quest's keepsake](quests.md) and the Creep Sheet.
2. **Looks** (owner, the same day: "in the new game to decide how the user wants their character's face and appearance to be described in the terminal and what other NPCs will see. All other NPCs should have the same kind of descriptions, capabilities and mirror self-awareness that are pulled from a seed. The user can still choose from a seeded look or pick part of their look but have some of it be by seed").
   - **Built 20 December 2026** (`looks.go`, words in `closer.sql`). Everyone has a look by the same rule: build, hair, face, eyes, something people notice, and how they carry themselves. Each is a seeded pick, the same for life, and never says or hints how someone identifies. Children have hair and eyes of their own lists. Older saves have looks too.
   - **The new game** has the heading "How you look": leave it to the seed, have a whole look picked and picked again, or choose any part and leave the rest to the seed. `-you "hair …"` does the same from the command line.
   - **One look, seen everywhere:** `about me` and anyone who looks closely tell the same parts. The mirror will too.
   - **Still to build:** townsfolk mentioning how they or others look, the player included, by how well they know them and their nature. A pack can add words to the lists already; the new-game menu doesn't offer a pack's words yet.
   - **Flipping a look's words: built 20 December 2026** (owner, the same day: "it would be cool if we could flip through the slots sometimes so the {} isn't always a seed. It can be flipped through with the directional pad and select the slot the user wants … we need the slots in the character descriptions"; asked by the question tool, the owner chose slots in every line, and to build it before step 12). Most look lines have words that can be another: "The hair is {auburn}, and cut short." The lines stay plain in `closer.sql`, since slot words can't hold braces; `look_flips.sql` has each line again as a flip pattern (`look-flips-PART`, split by `|`) with a `{~look_…}` list where a word can change. In the new game the ticked line shows the player's words, with a row under it for each word that flips: Left and Right at the terminal (Enter flips on, so Down and Enter still reach everything), and arrows either side of the word on the page. Typing a line with other words from its lists works the same (`-you "hair the hair is red, and cut short"`). "Pick a look for me" flips the words too. Townsfolk's lines are flipped by the seed, the same for life, so a town has many more looks than there are lines. A pack can add to the lists or patterns as to any word list. With `slots on`, a townsperson's flipped words show in `{}`.
     **Checked** 20 December 2026: `go vet` and the short tests for simulation, cmd, view and the word catalog passed, and `rebuild.py --check` matched; the page drew the arrows round the ticked line's word in a fresh game, in a headless browser; a copy of the owner's save opened and played, with its townsfolk's looks unchanged, since a save keeps its own words.
   - **Checked:** 20 December 2026, on `713ada11`, `about me` and looks together: `go vet` and the short tests for simulation, view, cmd and storage all passed.
3. **An ordinary mirror: built 20 December 2026** (`washing.go`, words in `washing.sql`). One hangs over the washstand. `look at myself` or `look in the mirror` tells the player their own look and how they seem (tired, low, bright, grubby from work), with no numbers; anyone carrying the keepsake gets that for `look in the mirror`. `tidy my hair` is the other thing to do at it. Once a day someone may feel a little better or worse for what they see: a check by their mood and nerves. Townsfolk look in theirs when they wash, some often and some hardly ever, by the same check. Looking rained on isn't told yet.
4. **Washing: built 20 December 2026.** A washstand, basin, sink or jug and bowl stands by every toilet with room beside it, at home, at work and in places to sit down to eat. Older saves get them when they're opened. `have a bath` (or `take a shower`) is at home only, takes each person their own 9 to 20 minutes, and lifts them a little once a day, if they weren't cheerful already. Going without costs nothing and nobody remarks on it.
   - **Washing up before eating** (owner, the same day: "we should add in washing up before eating, not just going to the toilet and taking a shower"). `wash` takes a minute, after the walk over. Hands want it after the toilet and after messy trades. Sitting down with food to hand mentions it if there's somewhere to wash, and never insists.
   - **Townsfolk** wash after the toilet, after messy work once their shift is over, and before breakfast, supper and lunch at work. Half bathe in the morning and half in the evening, never if it would make them late. Each time is a check by how careful they are, easier for a child with a parent there.
   - **Checked:** 20 December 2026, on `839e6068`: `go vet` and the short tests for simulation, view, cmd and storage all passed. Long waits in the owner's town take as long as before.
   - **Still to build:** hands getting dirty outside work, such as digging; townsfolk talking about any of it.

