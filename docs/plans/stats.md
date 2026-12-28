# Stats, personality and feelings

Status: recorded 30 November 2026 from the owner's decisions, with a proposal for how feelings tie in. Built so far: the outgoing level, trained endurance, the feelings embarrassed, pleased and irritated, one-way affection and trust, the five traits with effects at both ends, emotional endurance, mood, and the stats strength (with weights), intellect, charm, coordination and perception (see “Results”). Each new piece would get its own plan before any code.

## Owner decisions (30 November 2026)

1. **One set of stats for everything.** There are no separate combat stats. The stats a fight uses are the same ones the rest of the game uses, and every character needs them.
2. **Stats open actions.** Strength moves objects, because everything has weight; with enough strength, more actions become available. Intellect opens more conversation lines and other actions. Each stat should change what a character can do, not only how well they do it.
3. **Combat is involved but not a way to progress.** Fights can happen and use the same stats, but the game never offers repeated chances to fight as a way through it.
4. **Work needs a mix.** A worker needs strength, some intellect and good endurance. A librarian needs intellect, and some strength to move books and to walk to the library. A resident's job draws on, and trains, the stats it uses.
5. **Personality on a well-studied model, with our own names.** Personality uses the five-factor model (the “Big Five”) underneath, with names of Slop Town's own.
6. **Keep references generic.** The design documents don't name other games.
7. **The trait names.** Outgoing, Curious, Careful, Warm and Nerves are approved (30 November 2026). Later the same day the owner renamed two: the trait first called Steady (“steady and careful”) is just Careful, since endurance already covers steadiness, and the high end of Nerves is Focused rather than Easily rattled, so no end of any scale reads as a negative. Saves keep the field name `Steady`, and the seed draws under it, so existing saves open and every town generates the same people. The owner also asked that the code and documents call the first trait Outgoing throughout: the level first built as confidence is now `Outgoing` in the code (`maxOutgoing`, `seededOutgoing`, `workerOutgoing`, `outgoingVersion`, `chimeInLevel`), while saves keep the key `Confidence` and the seed keeps its `confidence/` streams.
8. **Both ends are good.** Every trait is worth having at either end. Prickly has as many upsides as Warm, and Calm as many as Focused; the low end is a different way to play, not a weaker one. A player can lean one way for a while and then change.
9. **Feelings level up.** Emotional capacities grow with use like every other level.
10. **Emotional endurance.** An overall emotional endurance decides how much a character can take in from other people, residents or players, before it wears on them. It is one number, and the difficulty level sets where the player starts.
11. **Order.** The owner has no preference for what comes first.
12. **A way to see yourself (owner request, 30 November 2026).** Every town generates an item that shows the player their own current hidden numbers. See “The mirror item”.

## A fair start (owner, 27 December 2026, by the question tool)

Nothing on the new-game screen should be free and better than the rest, or everyone would pick it; and nothing should make a player feel bad about who they are. It began with weak eyes and glasses ([workplaces](workplaces-and-economy.md#more-places-and-jobs-owner-14-december-2026-as-many-as-we-can-think-of)). The owner's answers, built the same day (`fair_start.go`, `strength.go`):

- **Skills balance.** Each skill picked as a strong point needs one picked as not a strong point. The rest are average.
- **The boxes fill themselves in, and everyone gets all their points** (owner, 28 December 2026: "this needs to auto check the boxes when you start selecting, so users don't have to figure out what they can click and they don't make a character weaker because they thought they needed to; users and townsfolk should get all their points"). Picking a skill ticks the others to match: one that isn't a strong point for each that is, and the rest about average. What the player ticked by hand stays, and any can be changed. Three strong points is the most, of seven. **And everyone grown up starts with the same total**, 35 over the seven, player and townsfolk alike (`internal/simulation/even_starts.go`): before, a townsperson's seven were drawn one by one, so some started well ahead of others. What their work needs is the last to give way.
- **A low skill is learned faster.** One someone starts low in grows faster with practice until it's about average. This is for everyone, townsfolk too; their starting skills still come from the seed. As built: below 5, a level takes half the practice, so 2 to 5 is five sessions, not nine; time with people grows two levels at a time until it's there. It's for the seven abilities on the new-game screen, not for hobbies, sports or fighting.
- **An easy start costs something on hard.** On easy and medium the player picks freely. On hard and up they can have one of plenty of money, a house, and being known by everyone.
- Personality stays as it is: both ends of every trait already have an upside.

## What the master design already says

- **Practice, not points.** “Character development is primarily practice-based.” Attributes and skills grow through relevant actions, not an experience-point pool, for residents and the player alike.
- **Attributes and skills are different.** Attributes are broad capabilities: strength, endurance, coordination, perception, intelligence, and magical capacity and control. Skills are practised applications such as climbing or lifting.
- **Everything has weight (§20.1).** “Every physical object has a simulated mass.” Mass affects lifting, carrying, pushing, pulling and moving things through doors. Carrying capacity comes from the character's strength, endurance, coordination, size, fatigue and current load, not from an inventory slot count.
- **Combat and magic are exceptional.** A complete and satisfying route to a good ending must be possible without fighting or using magic.

## The stats

| Stat | What it opens or improves | Grows by |
| --- | --- | --- |
| Strength | Lifting, carrying and moving heavier things; pushing a stuck door; holding your own in a scuffle | Hauling, kneading, moving furniture |
| Endurance | How long before tiring; long shifts and long walks | Walking until tired, then resting ([the walking level](#the-walking-level-owner-27-december-2026-built-the-same-day)) |
| Coordination | Careful handling, discreet moves, avoiding a blow | Fine work, practice |
| Perception | Noticing details, hearing farther, seeing who's hiding | Looking and listening closely |
| Intellect | More conversation lines, reading, working things out, learning skills faster | Reading, studying, puzzling things out |
| Charm | Being liked sooner, smoothing over a bad moment, persuading | Friendly conversation |
| Magical capacity | Only where a town has magic, such as a magical mod | Practice |

Every stat is hidden, like affection and trust, and shows only through what a character can do; developer tools can show the numbers. In a fight, the same stats decide the outcome: strength and coordination for blows, endurance for how long someone lasts, perception to see it coming. Talking someone down uses charm and intellect instead, and is always an option.

## Personality: the five factors under Slop Town names

The five-factor model is the personality model with the most research behind it. The simulation would use its five traits, each a level from 1 to 10, under these names (a proposal for the owner):

| Slop Town name | Five-factor trait | Low end | High end |
| --- | --- | --- | --- |
| Outgoing | Extraversion | Introverted | Outgoing |
| Curious | Openness | Set in their ways | Curious |
| Careful | Conscientiousness | Easygoing | Careful |
| Warm | Agreeableness | Prickly | Warm |
| Nerves | Neuroticism | Calm | Focused |

The outgoing level, as built, already is the Outgoing trait: the same 1 to 10 scale, introverted at 3 or less and outgoing at 7 or more. It would keep working as it does.

## Proposal: how feelings tie it together

A full emotional system in four layers, each moving at its own speed, all hidden and the same for residents and the player:

1. **Personality traits (slowest).** The five traits above. They barely move, but long experience can shift them a little; being drawn in often can make someone a touch more outgoing, as already planned.
2. **Mood (days).** A running balance of recent feelings: good, low or on edge. It colours what someone notices, how ready they are to talk, and whether they keep to their routine or take the afternoon off.
3. **Feelings (minutes to hours).** Short feelings with an intensity and a fade, like the embarrassed, pleased and irritated that exist now, joined later by others such as afraid, proud or sad.
4. **Relationships (weeks).** One-way affection and trust, as built, which grow from what people do and fade without renewal.

How the layers connect:
- **Traits set the feelings' strength.** High Nerves makes embarrassment and irritation start stronger and fade more slowly. A Warm character likes people sooner after being thanked. A Curious one learns faster from something new. A Careful one gains more from practice and keeps to routine.
- **Feelings shift stats for a while.** Irritation adds a little strength and takes some intellect; being pleased adds charm; tiredness takes strength and coordination. A drink in the grown-up mod would be one more such shift, with its small chance of going the other way.
- **Feelings feed mood, and mood feeds feelings.** Several good moments lift the mood; a low mood makes the next slight sting more.
- **Feelings move relationships.** As now: being heard out raises affection, a lie found out lowers trust.

This builds on what exists rather than replacing it. The first step would be the five traits, with Outgoing as the existing outgoing level (first called confidence), and Nerves changing how strongly the existing feelings start and how fast they fade.

## The mirror item

Recorded from the owner's request on 30 November 2026. Built with the first [quest](quests.md) (content version 63).

- **In every town.** Town generation always places one, somewhere in town. The seed picks what it is: a pocket mirror, a brass compass, an old pocket watch, a silver locket or a tin kaleidoscope ([quests](quests.md#the-keepsake-varies-30-november-2026)).
- **Earned.** Getting it takes a task: a quest from a resident, such as helping the person who has it. It is never just lying around to pick up.
- **Using it.** Using it takes one minute and shows the player their own current hidden numbers: strength, intellect and the other stats as they are added, the five traits, emotional endurance and strain, the current feelings and their intensity, and later mood. It shows only the player's own numbers, never anyone else's.
- **For debugging too.** Its listing is the same as the developer `profile` for the player, so it doubles as a check that the hidden numbers are what they should be.
- **An exception, on purpose.** AGENTS.md keeps hidden mechanics and character statistics in developer tools, and player views to what the character could observe. The mirror is the owner's deliberate exception: an earned, in-world way for the player to know themselves. Residents' numbers stay hidden.

## Both ends of every trait

Each end of a trait opens its own options, as introverted and outgoing already do at the table (quiet questions for one, drawing people in for the other):

| Trait | One end's strengths | The other end's strengths |
| --- | --- | --- |
| Outgoing | Introverted: quiet one-to-one words, overhearing more, keeping out of trouble | Outgoing: speaking to a group, drawing people in, being remembered |
| Curious | Set in their ways: regular routines, trusted by regulars, not easily fooled by a new story | Curious: learning faster, noticing what's new, finding hidden things |
| Careful | Easygoing: shrugging off a broken plan, improvising | Careful: more from practice, keeping promises and schedules |
| Warm | Prickly: hard to talk into things, quick to spot a lie, honest | Warm: liked sooner, easing a tense table |
| Nerves | Calm: unshaken in a crisis, a slight passes quickly | Focused: sensing trouble early, reading other people's feelings, quick to flee danger |

Traits shift slowly with what a character does, so a player who spends weeks being prickly drifts that way, and can drift back.

## The walking level (owner, 27 December 2026; built the same day)

"Should it go off the strength so people can walk farther, since people can increase their emotional endurance?" Before it, everyone tired after about 60 steps, however much they walk.

- **One hidden level, 1 to 10,** for every character, the player and townsfolk alike, like emotional endurance.
- **Where it starts:** a seeded level, with stronger people a bit higher. Strength only sets the start, so someone who lifts all day but never walks doesn't out-walk someone who walks for a living.
- **How far:** about 60 steps at a middling level, as now; about 40 at a low one and 100 at the top. First guesses, to tune in play.
- **Yours to pick:** the player's can be chosen on the new-game screen with the other stats, and shows in the mirror.
- **Growing:** walking until tired and then resting properly raises it slowly, the same "wear out, recover, get stronger" rule as emotional endurance. Hiking, sport and jobs on foot count. Nothing announces it.
- **Built** in `internal/simulation/walking_level.go`. It replaces the two trained bouts of `endurance.go`, whose only gain was a free first step after a rest; a save from before it keeps those.
- **Later:** how long someone lasts in a fight, as the table above says.

## Emotional endurance

Like physical endurance, emotional endurance is how much a character can take before it wears on them, except that what it measures is people: conversations, complaints heard, rumors, being talked over. Each of those spends a little of it, and rest, time alone or time with someone liked brings it back.

- **Running low.** Someone worn out takes in less: they miss more of what is said, answer shortly, and are slower to warm to anyone. It already has a small start: hearing complaints wears on the listener.
- **Growing.** It trains like physical endurance, by spending time with people and recovering.
- **Introverts and extroverts.** Outgoing characters recover by being with people, and introverted ones by time alone, so both can be strong in their own way.
- **Difficulty.** Easy could start with more of it and the hardest levels with less, alongside the other starting resources.

## Owner decisions on emotional endurance (30 November 2026)

1. **One number.** Emotional endurance is a single level, and it decides how much listening, conflict and crowds a character can take.
2. **Set by difficulty.** The difficulty level sets how much a player starts with, more on easy and less on the hardest levels.

## Results

### The five traits (30 November 2026)

New second-table towns use content version 58 (`traitsVersion`). The rules are in `internal/simulation/traits.go`.

- **Everyone has a personality.** When a second-table town is created, every character gets Curious, Careful, Warm and Nerves, each from 1 to 10, from the town's seed. The draw uses no random stream, so nothing else in the town changes. The player starts at 5 on each, as with the outgoing level. Outgoing is that existing level, which the workers don't have yet. Practice towns and older saves have no traits.
- **Nerves.** A focused character (Nerves 7 or more) carries embarrassment, irritation and the wear of hearing complaints for half as long again before each step fades. On town time, a step of irritation lasts nine hours instead of six. A calm character (3 or less) carries them for half as long, three hours. Being pleased is unaffected. The other strengths listed above for each end, such as a focused person sensing trouble early, come in later slices.
- **The rest.** Curious, Careful and Warm are in place with no effect yet. Their effects, and Outgoing for the workers, come in later slices.
- **Developer tools.** `profile` shows the personality, for example “Personality: outgoing 6, curious 8, careful 1, warm 8, nerves 8 (out of 10).”
- **Saves.** All four traits must be set together, from 1 to 10, and only on people. A town replayed under an older version may carry them, since they do nothing there.

Results:
- **Simulation.** In a seed-42 second-table town every character had all four traits from 1 to 10, the player at 5, and the same seed gave the same people while seed 7 gave different ones. A practice town had none, and the save restored. Irritation lasted three hours a step at Nerves 1 to 3, six hours at 5 and 6, and nine hours at 7 to 10, with embarrassment scaled the same way. A version 57 town ignored Nerves. Set side by side, a calm clerk's irritation was gone after 3 hours and a focused guest's after 9. Traits out of range, missing one, or on a spoon were rejected. [Simulation checks](../../internal/simulation/traits_test.go)
- **Existing tests.** Two cut-in tests expected six hours of irritation for whoever was talked over; they now expect that person's own step. No other behaviour changed.
- **Terminal.** `profile` showed the player at 5 on every trait, the guest with an outgoing level, and the worker without one. [Terminal test](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 116 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Emotional endurance (30 November 2026)

New second-table towns use content version 59 (`emotionalEnduranceVersion`). The rules are in `internal/simulation/emotional_endurance.go`.

- **One level.** Every character has an emotional endurance from 1 to 10, as the owner decided. The player's comes from the difficulty: easy 8, medium 6, hard 5, super hard 4, and 3 on the duper levels. Residents' comes from the seed, from 3 to 8.
- **Spending.** Being spoken to or introduced to costs a point (listening). Being talked over, cut in on, or hearing a complaint costs a point more (conflict). An exchange at a table of four or more costs everyone else sitting there a point (crowds). Four is a placeholder; a table of three isn't treated as a crowd.
- **Recovering.** A point eases every half hour on town time without new strain. Introverts (outgoing 3 or less) recover only when nobody is in sight; outgoing people (7 or more) recover twice as fast with company; everyone else recovers either way. A night's sleep clears it.
- **Worn out.** When the strain reaches the level, the character warms to nobody and is a step less ready to speak. The player sees “You've had enough of people for now.”, and later “You feel ready for company again.” The journal says “I'd had enough of people for now.”
- **Growing.** Being worn out and then recovering fully, or sleeping it off, raises the level by one, up to 10, as physical endurance trains.
- **Developer tools.** `profile` shows it, for example “Emotional endurance: 6 of 10, with 2 spent.”

While building it, a bug from version 45 surfaced: asked what they had seen, someone who had noticed a face change answered with a broken sentence (“I saw the guest expression the .”). They now say “I saw the guest's jaw tighten.”, “I saw your face redden.” or “I saw the guest smile.”

Results:
- **Simulation.** The player started at 8, 6, 5, 4 and 3 on the levels from easy to the duper levels, residents between 3 and 8, and a practice town had none. Being spoken to cost a point and a complaint two, being talked over cost a point, and at the level the player was worn out: the scene said so, they warmed to nobody, and their readiness was a step lower than when fresh. A point eased in 30 minutes for an introvert alone, a middle person in company, or an outgoing person alone, and in 15 for an outgoing person in company; an introvert in company didn't recover. In play, an introvert stayed strained beside the porter and recovered at home. Recovering fully from being worn out, or sleeping, raised the level by one. Strain over the level, strain without a timer, a level of 11, or being worn out with no strain were rejected. [Simulation checks](../../internal/simulation/emotional_endurance_test.go)
- **Existing tests.** One terminal test expected the irritated guest to talk over the player within 15 questions to the table. The table now tires under a run of questions, so it happens later; the test asks 40.
- **Terminal.** The narration announces being worn out and getting over it, the journal remembers it, and `profile` shows the level. [Terminal tests](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 108 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### The workers' outgoing level (30 November 2026)

New second-table towns use content version 60 (`workerOutgoingVersion`). The worker and the porter now have an outgoing level, seeded the same way as the table's guests (`workerOutgoing` in `internal/simulation/traits.go`), so every character has all five traits. It affects them as it does anyone: their readiness to speak, how they recover from people (introverts alone, outgoing people in company), and their growth along the scale. A save that changes a worker's starting level is rejected on restore.

Results:
- **Simulation.** In a seed-42 town both workers had a level from 1 to 10 matching the seed, the save restored, and a changed level was rejected. The worker's readiness with no feelings was their level, and leaning moved it; before version 60 a worker had no level and nothing moved. [Simulation checks](../../internal/simulation/traits_test.go) · [Growth](../../internal/simulation/growth_test.go)
- **Existing tests.** Three tests that expected the workers to have no level now expect one.
- **Terminal.** `profile` shows the worker with an outgoing level. [Terminal test](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 115 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### First effects of Warm, Careful and Curious (30 November 2026)

New second-table towns use content version 61 (`traitEffectsVersion`). The rules are in `internal/simulation/trait_effects.go`. Each end of each trait gets one effect, so neither end is the weaker one:

| Trait | High end (7 or more) | Low end (3 or less) |
| --- | --- | --- |
| Warm | Warm: liked sooner. Whoever warms to them warms an extra step. | Prickly: honest. They never make up a rumor. |
| Careful | Careful: more from practice. Recovering from being worn out by people raises emotional endurance two steps, not one. | Easygoing: shrugs off conflict. Being talked over, cut in on or complained to costs no extra strain. |
| Curious | Curious: notices more. They hear a conversation from one square farther away. | Set in their ways: not taken in by a new story. They never pass on a rumor they haven't checked. |

The same rules hold for the player, who starts at 5 on each, so none of these touch them yet. Together with Nerves, every trait now does something.

Results:
- **Simulation.** A warm guest (9) made the clerk like them 2 for one pleasing act, against 1 for a middling or prickly guest. A middling guest made up rumors at some table talks in 300, and a prickly one at none; a prickly player was offered no “Make up” lines. A porter at Curious 6 had a rumor to pass on, and at 3 none. A curious porter heard a conversation from a square beyond a middling one's reach. An easygoing clerk felt a complaint as one point, a middling one as two. A careful player rose from 4 to 6 on recovering from being worn out, a middling one to 5. Before version 61, warmth changed nothing. [Simulation checks](../../internal/simulation/trait_effects_test.go)
- **Existing tests.** Four tests followed seeded people who now have these effects: two complaint tests where the guest is warm, the porter's rumor test where the porter is set in their ways, and the seed-2 rumor test where a curious worker overhears more. Each checks an older rule, so each now runs at version 60.

The `go test ./...` suite (internal/simulation 120 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Mood (30 November 2026)

New second-table towns use content version 62 (`moodVersion`). The rules are in `internal/simulation/mood.go`. This is layer 2 of the four-layer proposal: a running balance of recent feelings, from -3 to +3.

- **What moves it.** Each turn it compares everyone's feelings with the turn before. Being pleased more lifts the mood a step. Being more embarrassed or irritated lowers it a step, and so does becoming worn out by people.
- **Drifting back.** With nothing new, it drifts a step back toward even every half day on town time (12 turns on the 24-turn day).
- **Good spirits (+2 or more).** A step readier to speak.
- **Low (-2 or less).** A step less ready to speak, and the next slight stings more: embarrassment and irritation last half again as long, on top of Nerves. A feeling that started while low can outlast the low mood, and a save allows for that.
- **The player.** “You're in good spirits.” or “You feel low.” shows in the scene, the narration says when it passes (“Your good spirits settle.”, “You don't feel so low any more.”), and the journal remembers it. `profile` shows the number, for example “Mood: +0 (from -3 to +3).”

Results:
- **Simulation.** Being pleased took the player's mood to +1 and then +2, when the scene said they were in good spirits. Half a day later it had drifted to +1. Irritation brought it to 0, and becoming worn out to -1. In good spirits the guest was a step readier, and low a step less ready, with irritation lasting nine hours a step instead of six. Before version 62 mood did nothing. A mood of 4, a mood without a drift timer, and a timer longer than half a day were rejected. [Simulation checks](../../internal/simulation/mood_test.go)
- **Existing tests.** One cut-in test checked that a timer one minute past the irritation step is rejected; it now checks one minute past the longest step, since a low mood lengthens it.
- **Terminal.** The narration and journal lines for mood, and the mood in `profile`. [Terminal tests](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 118 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Strength (30 November 2026)

New second-table towns use content version 64 (`strengthVersion`). The rules are in `internal/simulation/strength.go`. Strength is the first stat, and opens actions, as the owner decided:

- **A level for everyone.** Every character has a strength from 1 to 10. The player's comes from the difficulty: easy 6, medium 5, hard 4, and 3 from super hard up. The worker and the porter start strong, from 5 to 8, because their work needs it. The guest and the clerk get 2 to 7 from the seed.
- **Everything has weight.** Each item has a weight from 1 to 10, and anything not given one weighs 1: the spoon, a mint sprig, the mirror. Nobody can lift anything heavier than their strength (“The sack of flour is too heavy for you to lift.”), or carry more in all than their strength (“You can't carry the wooden spoon as well as everything you have.”). Taking, harvesting and being given something all check it, for residents too.
- **Something heavy.** New towns keep a sack of flour (weight 6) in the crate by the workplace door. A medium player can't lift it at first. An easy player can, and so can most workers and porters.
- **Growing.** Strength trains by practice, like endurance. Kneading at the prep bench, or lifting something within a level of your strength (weight 3 or more), is a session of practice, at most one an hour on town time. Four sessions raise strength a level, up to 10. Four is a placeholder to tune. Nothing announces it.
- **Seeing it.** `profile` shows it, for example “Strength: 5 of 10.”, and so does the mirror.
- **Next.** Carrying something heavy could tire you faster, and other heavy things (furniture, a stuck door) could open more actions. Intellect is the next stat.

Results:
- **Simulation.** The player started at 6, 5, 4 and 3 from easy to the hardest level. The workers had 5 to 8, the guest and clerk 2 to 7, and the flour sack weighed 6 in the crate. A plain practice town had none. At strength 5 the sack was too heavy, and at 6 it lifted, after which the spoon was too much to carry as well; with the sack put down, the spoon lifted. A worker at strength 1 already carrying something couldn't be given the spoon. Lifting the sack four times an hour apart raised strength from 6 to 7, and lifting it twice in a row counted once. The spoon was no practice, kneading was, and the save restored. The mirror listed strength first. Strength 11, a weight on a person, a strength on a spoon, carrying more than your strength, and a full count of practice were rejected. [Simulation checks](../../internal/simulation/strength_test.go)
- **Existing tests.** None changed.
- **Terminal.** `profile` showed the player's strength of 5 above their personality. [Terminal test](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 104 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Intellect (30 November 2026)

New second-table towns use content version 66 (`intellectVersion`). The rules are in `internal/simulation/intellect.go`. It is the second stat, and opens lines and actions, as the owner decided:

- **A level for everyone.** Every character has an intellect from 1 to 10. The player's comes from the difficulty, as strength's does: easy 6, medium 5, hard 4, and 3 from super hard up. The worker has some head for baking, 4 to 7; everyone else gets 2 to 8 from the seed.
- **Reading.** Written things have a reading level. New towns keep a recipe book (reading level 4, weight 2) in the crate. `read book` while holding it takes a turn. Below its level, “the words won't come together”.
- **A thoughtful question.** From intellect 6, “What's been on your mind lately?” joins the talk menu. The answer is how the other person has been feeling: embarrassed, irritated, worn out by people, pleased, in good spirits or low, or “Nothing much, really.” Their face already shows some of this, so the question puts into words what a perceptive person could guess.
- **Learning faster.** From intellect 7, someone picks up kneading in one session instead of two.
- **Growing.** Reading is study: a session of practice, at most one an hour on town time, and four raise intellect a level, up to 10. Strength and intellect now share one practice rule. Puzzling things out, such as checking a rumor with its witness, could count as study later.
- **Seeing it.** `profile` and the keepsake show it after strength.

Results:
- **Simulation.** The player started at 6, 5, 4 and 3 from easy to the hardest level, the worker at 4 to 7 and the others at 2 to 8, with the book in the crate; a plain practice town had none. At intellect 3 the book's words didn't come together and taught nothing. At 5, reading four times an hour apart raised intellect to 6, reading twice in a row counted once, a spoon couldn't be read, and the save restored. At intellect 5 the thoughtful question wasn't offered and couldn't be asked; at 6 it was, and the guest answered “Nothing much, really.”, then about being irritated, then about feeling low. At intellect 6 the first knead taught nothing lasting, and at 7 it did. The keepsake listed intellect after strength. Intellect 11, a reading level on a person or of 11, intellect on a spoon, and a full count of study were rejected. [Simulation checks](../../internal/simulation/intellect_test.go)
- **Existing tests.** The profile test now expects the intellect line between strength and personality.
- **Terminal.** `read NAME` reads what you carry, and `read letter` still opens your next envelope. `profile` shows intellect. [Terminal tests](../../cmd/sloptown/quests_test.go)

The `go test ./...` suite (internal/simulation 99 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Charm (30 November 2026)

New second-table towns use content version 67 (`charmVersion`). The rules are in `internal/simulation/charm.go`. The plan said charm means being liked sooner, smoothing over a bad moment, and persuading. Warm, a trait, already makes someone liked sooner by everyone they please, so charm is a skill with people, with moments of its own:

- **A level for everyone.** Every character has a charm from 1 to 10. The player's comes from the difficulty: easy 6, medium 5, hard 4, and 3 from super hard up. The porter, whose rounds are spent with people, gets 4 to 8; everyone else 2 to 8 from the seed.
- **Smoothing things over.** From charm 6, “I'm sorry if I upset you.” joins the talk menu for someone whose irritation shows in their face. They answer “No harm done.”, and their irritation eases a step.
- **A good first impression.** From charm 7, whoever you introduce yourself to likes you a step from the start. Introducing yourself again to someone who knows you does nothing more.
- **Growing.** Friendly conversation is practice: a greeting, offering help, asking what's on someone's mind, or apologising. Other lines aren't. It follows the same rule as strength and intellect: at most one session an hour on town time, four sessions a level.
- **Persuading** waits for something worth persuading people of, such as a quest's reward or a resident's plans.
- **Seeing it.** `profile` and the keepsake show it after intellect.

Results:
- **Simulation.** The player started at 6, 5, 4 and 3 from easy to the hardest level, the porter at 4 to 8 and the others at 2 to 8; a plain practice town had none. No apology was offered to a guest who wasn't irritated, nor at charm 5, where saying it was refused. At 6 it was offered, the guest said “No harm done.”, and their irritation fell from 2 to 1. At charm 6 two introductions left the guest's liking at nothing, and at 7 at one step. Asking for news didn't train charm, a greeting then an offer of help in the same hour counted once, four hours of greetings raised charm from 5 to 6, and the save restored. The keepsake listed charm after intellect. Charm 11, charm on a spoon, a full count of practice and a negative practice time were rejected. [Simulation checks](../../internal/simulation/charm_test.go)
- **Existing tests.** The profile test now expects the charm line after intellect.
- **Terminal.** `profile` shows charm. [Terminal test](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 101 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Coordination (30 November 2026)

New second-table towns use content version 68 (`coordinationVersion`). The rules are in `internal/simulation/coordination.go`. It is how deft someone's hands are:

- **A level for everyone.** Every character has a coordination from 1 to 10. The player's comes from the difficulty: easy 6, medium 5, hard 4, and 3 from super hard up. The worker, whose work is shaping dough, gets 4 to 8; everyone else 2 to 8 from the seed.
- **Discreet moves.** A discreet take is harder to spot for deft hands and easier for clumsy ones. Each level above or below the middle (5) moves the taker's stealth two points out of a hundred, from −8 at 1 to +10 at 10, alongside the seeded aptitude and the practice the take already had.
- **Careful handling.** From coordination 7, someone sets down a thing that would clatter, such as the wooden spoon, without a sound: “You set the wooden spoon down without a sound.” Nobody hears it.
- **Growing.** Fine work is practice: a discreet take, or harvesting a mint sprig. It follows the same rule as the other stats: at most one session an hour on town time, four sessions a level.
- **Avoiding a blow** waits for fights, which the owner wants involved but never a way to progress.
- **Seeing it.** `profile` and the keepsake show it after charm.

Results:
- **Simulation.** The player started at 6, 5, 4 and 3 from easy to the hardest level, the worker at 4 to 8 and the others at 2 to 8; a plain practice town had none. The stealth shift was −8 at 1, 0 at 5, +4 at 7 and +10 at 10, and nothing before version 68. At coordination 6 the dropped spoon clattered and was heard; at 7 it went down without a sound, the event was marked quiet, and no sound reached anyone. Four discreet takes an hour apart raised coordination from 5 to 6, two in the same hour counted once, and the save restored. The keepsake listed coordination after charm. Coordination 11, coordination on a spoon, a full count of practice and a negative practice time were rejected. [Simulation checks](../../internal/simulation/coordination_test.go)
- **Existing tests.** The profile test now expects the coordination line after charm.
- **Terminal.** `profile` shows coordination. [Terminal test](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 101 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Perception (30 November 2026)

New second-table towns use content version 69 (`perceptionVersion`). The rules are in `internal/simulation/perception_stat.go`. Before it, each character had a hidden, seeded perception aptitude from 0 to 20 that never changed. In new towns perception is a stat like the others, one number that grows, and it takes the aptitude's place:

- **A level for everyone.** Every character has a perception from 1 to 10. The player's comes from the difficulty: easy 6, medium 5, hard 4, and 3 from super hard up. Residents start from their old aptitude, halved, so they notice what they did before.
- **Noticing.** Witnesses of a discreet take score twice their perception where they used their aptitude.
- **Hearing farther.** From perception 7, sounds such as a clatter, a knock or footsteps carry a square farther, where an aptitude of 14 did before.
- **Seeing who's hiding.** From perception 8, someone crouching behind cover close by, two squares away with the cover between, is seen. The scene, witnesses and everything else that asks who can be seen use the same rule.
- **Growing.** Looking and listening closely is practice: listening, or examining something. It follows the same rule as the other stats: at most one session an hour on town time, four sessions a level.
- **Seeing it.** `profile` and the keepsake show it after coordination.

With perception, every stat in the table except magical capacity, which belongs to a magical mod, now exists.

Results:
- **Simulation.** The player started at 6, 5, 4 and 3 from easy to the hardest level, and each resident at half their aptitude, with noticing twice that. A plain practice town kept the aptitude. At perception 6 a sound one square beyond reach wasn't heard, and at 7 it was. With the crate between them, the player at perception 7 didn't see the porter crouching two squares away, and at 8 did, in their scene and their line of sight alike; three squares was too far, and nothing changed before version 69. Listening and examining four hours apart raised perception from 5 to 6, two in the same hour counted once, and the save restored. The keepsake listed perception after coordination. Perception 11, perception on a spoon, a full count of practice and a negative practice time were rejected. [Simulation checks](../../internal/simulation/perception_stat_test.go)
- **Existing tests.** The profile test now expects the perception line after coordination. No witness or listening test changed.
- **Terminal.** `profile` shows perception. [Terminal test](../../cmd/sloptown/traits_test.go)

The `go test ./...` suite (internal/simulation 108 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Stats in residents' jobs (30 November 2026)

New second-table towns use content version 70 (`jobsVersion`). The rules are in `internal/simulation/jobs.go`. They follow owner decision 4: a resident's job draws on, and trains, the stats it uses.

- **Where the work is.** The workers' round takes them between the prep area just inside the workplace door and the shopfront just outside it. A worker is on duty when they're standing at the station of the moment, during opening hours, not resting, worn out by walking, or hiding.
- **What it trains.**

| Worker | Prep area | Shopfront |
| --- | --- | --- |
| Worker | Working dough: strength and coordination | Serving: charm |
| Porter | Hauling: strength | Watching the door and street: perception |

- **Steady, not quick.** Work counts one session of practice a town day for each stat it uses, so a worker rises a level every four working days, up to 10. It shares each stat's session count with everything else that trains it.
- **Town time only.** The 24-turn day has no hours to count, so it has no practice from work.
- **The work always happens.** As the owner asked for the outgoing level, practice never decides whether a worker does their round. The round is identical with and without these rules.
- **Draws on.** Work now has outcomes that draw on these stats; see “Work outcomes”. The worker's intellect and the porter's charm have no job practice yet.

Results:
- **Simulation.** Over four town days on seed 42, after the first day the worker had one session each of strength, coordination and charm and the porter one each of strength and perception; after the fourth, each of those stats had risen a level, and their other stats hadn't moved. The save restored. Over ten hours, the workers walked exactly the same cells under version 70 as under 69, and 48 turns of a 24-turn day counted no practice. A worker standing at the station was on duty there, and sitting down or standing elsewhere wasn't. [Simulation checks](../../internal/simulation/jobs_test.go)
- **Existing tests.** None changed.

The `go test ./...` suite (internal/simulation 103 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Work outcomes (30 November 2026)

New second-table towns use content version 71 (`workOutcomesVersion`). The rules are in `internal/simulation/work_outcomes.go`. The workers' jobs now make something, and how it turns out draws on their stats:

- **The day's bread.** The first time each town day the worker is on duty at the prep bench, they bake the day's batch. Its quality comes from strength (kneading), coordination (shaping) and intellect (timing and the recipe), plus 3 if they've learned the knead. A total of 24 or more is excellent, 18 good, 12 plain, and below that dense. A starting worker's batch is plain to excellent, and improves as their job trains them.
- **Seeing it.** Anyone can ask the worker “How's the bread today?”: “Light and springy today, if I say so myself.”, “Good today. It came out well.”, “Plain, honest bread today.” or “A bit dense today, I'm afraid.”, and before the day's batch, “I haven't baked today's batch yet.” An excellent batch pleases the worker, which shows as a smile and lifts their mood.
- **A sack of flour.** When the crate holds no sack of flour, the porter brings a new one in during their stint at the prep area, once a town day, if they're strong enough to carry it (strength 6 or more). A weaker porter can't, and the crate stays without flour until they're stronger. A brought-in sack is named for its day (`flour-day-3`).
- **Town time only,** like job practice. The round itself is unchanged.

Results:
- **Simulation.** Batches came out dense, plain, good and excellent at the expected totals, and an excellent worker without the learned knead baked good. At the shopfront the worker didn't bake; at the prep bench an excellent worker baked an excellent batch on day 1, was pleased, and said so when asked, and didn't bake again that day even after their stats fell. The next day they hadn't baked yet. In play the worker answered the question, and the porter couldn't be asked it. Over four simulated days the worker baked on every day's rounds. With flour in the crate the porter didn't restock; with it taken out, a porter of strength 6 brought in one new sack, once that day, and a porter of strength 5 brought none. A batch with no day, a batch of 5, baking on a spoon and a misnamed sack were rejected. [Simulation checks](../../internal/simulation/work_outcomes_test.go) · [Jobs](../../internal/simulation/jobs_test.go)
- **Existing tests.** None changed.

The `go test ./...` suite (internal/simulation 129 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### The first tuning pass (30 November 2026)

New second-table towns use content version 72 (`tuningVersion`). With no players yet to watch, the pass measured the simulation over 300 seeds and one full town day, and set each placeholder from what it showed.

What the measurements showed:

| Measure | Result |
| --- | --- |
| Residents at 6 or more, by stat | 43–53% |
| Residents at 7 or more | 27–34% |
| Residents at 8 or more | 10–16%, and perception 27% |
| The first day's bread | 84% good, 13% excellent, 3% plain, none dense |
| Porters who can carry a sack of flour at the start | 69% |
| Each worker's time on duty at each station | about 5 hours a town day |
| Practice before this pass | 4 sessions a level, at most one an hour (or a day from work) |

What changed:

- **Higher levels take longer.** A level now takes as many sessions of practice as the level itself, at least 2: a stat at 5 needs five sessions to reach 6, and one at 9 needs nine to reach 10. Before, every level took four. A player practising every hour could take a stat from 5 to 10 in about 20 hours of town time, a single day, while a worker's job took 20 days to do the same. Rising from 5 to 10 now takes 35 sessions: at least 35 hours of steady practice for the player, and 35 working days for a worker, whose job is a little practice every day rather than a burst. Early levels still come quickly, so the thresholds at 6 and 7 stay within reach of a medium player in a day or two of play.
- **Older towns keep four sessions a level,** so their saves replay the same.

What stayed, and why:

- **The thresholds (6, 7 and 8).** About half of residents can already do the level-6 things, a third the level-7 things and one in ten the level-8 ones, so each is a real step up. Perception reaches 8 more often because it carries over the old aptitude, which went higher; sharp eyes stay uncommon enough to matter.
- **The bread cut-offs (24, 18, 12).** Good bread is the norm, excellent the exception a worker grows into, and dense bread only comes from a weak, clumsy, untrained worker. That matches a working workplace.
- **The flour sack's weight (6).** Two porters in three can carry it from the start, and the rest can grow into it, which gives strength a visible job without leaving most towns without flour.
- **The gaps.** One session an hour for the player and one a day for each stat from work still suit how long things take.
- **Emotional endurance, mood and feelings** weren't part of this pass; their numbers need watching play, not seed statistics.

Results:
- **Simulation.** From 5 to 10 took 35 sessions, a level took as many as the level, and level 1 took 2. A version 71 town kept four. A level 9 stat with eight sessions was valid and nine wasn't. Every stat test now practises as many sessions as its starting level needs, and the jobs test works out each worker's expected level and count from their starting levels. [Tuning check](../../internal/simulation/tuning_test.go) · [Jobs](../../internal/simulation/jobs_test.go)
- **Existing tests.** The five stat tests and the jobs test now use the new pace in place of a fixed four sessions.

The `go test ./...` suite (internal/simulation 108 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### A career's starting lean (13 December 2026)

Baking jobs already start a little higher, from the workplace catalog: a worker's intellect is 4 to 7, and the same catalog sets the worker's and the porter's other raised bands. That is why workers sat above everyone else. Other careers had the ordinary band, 2 to 8.

A new sized town now gives every other career a lean from the seed, on the stats that job draws on. The extra is none, one point, or two, and it stops at 8. The seed can add nothing, so the work does not always show. A worker does not get a second helping on top of the catalog. A child is left alone, and so is the player's difficulty in a practice town. The words never give the number.

The leans live in `internal/simulation/career_lean.go`. Street jobs, the constable, the sexton and the hands a big town hires are listed there. The workplace's own posts are absent on purpose.

## Checks with modifiers (owner, 18 December 2026)

**The owner's rule:** when someone tries something and it could go either way, it's a check, as in tabletop games: a d20, plus modifiers for who they are and how things stand, against a number to beat. It is never only a flip of a coin. The owner asked for it wherever it makes sense.

`check` in `internal/simulation/rolls.go` does it. A 20 always succeeds and a 1 always fails. A trait from 1 to 10 gives -2 to +2 (`modifier`). The number to beat is seeded for the person or the thing, so people differ. The same rules hold for player and townsfolk, and the player never sees the numbers.

**Consent comes first.** Whether someone could say yes at all is decided before any roll, and no roll gets past it.

| What | Who rolls | What tips it |
| --- | --- | --- |
| Saying yes to a casual date | The one asked | Liking, being drawn, trust, warmth, the asker's charm, mood, hoping for love, the asker's manner, the seven leanings |
| Seeing that someone could never fancy them, and not asking | The asker | Perception, how open the other person is |
| Finding the nerve to ask someone out, having gone to see them | The asker | Being drawn, outgoing, charm, mood, hoping for love |
| Agreeing to be a couple | The one asked | Being drawn, liking, trust, mood, charm, hoping for love, time spent together |
| Other offers between people | The one asked | Liking, trust, warmth, charm, mood, manner, leanings |
| Noticing a flirt | The one flirted with | Perception, the other's charm |
| Laughing at a joke | The listener | Taste in jokes, mood, the teller's charm, knowing them; grief or distrust against |
| Catching a lie | The listener | Perception and how well they know the liar, against the liar's charm and intellect |
| Small details, quiet sounds, looking round a room | The one looking | Perception, against how well it's hidden |
| Forgiving someone for a hidden purpose | The one it hurt | Warmth, liking, trust |
| Finding a bug | The one looking | Perception, curiosity, practice |

Landing a blow was already a d20 against the other's defence (`fight.go`), and taking something unseen already weighs stealth against each witness (`discreet_take.go`).

**Left as they are:** how often someone feels like doing something (starting a chat, going for a walk), which isn't an attempt; sports and cards, which have their own rules; and hiding behind something, which is still a fixed level of perception.

**For jobs (roadmap step 6):** doing a task well is still a flat roll (`work.go`). It should become a check as the job tasks are built.
