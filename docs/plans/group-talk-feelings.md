# Group talk — the outgoing level, feelings and relationships (design draft)

Status: draft, 29 November 2026. The owner answered most of the open questions the same day; see “Owner decisions” below. No code until the remaining questions are settled. This draft builds on the Phase 7 notes “Introversion and the outgoing level in a group”, “Paying attention” and “Emotional weight through the day” ([phase-7.md](phase-7.md)), and on master design §9.2–9.3 (personality, emotion, inertia), §10 (directional relationships), §13.1 (personality levels) and §14.8 (intent and tone). [Master design](../design/Slop_Town_Master_Design_Revised_v7.docx)

## Owner decisions (29 November 2026)

1. **Confidence is its own trait,** separate from Courage and Charm. For example, a librarian can have plenty of charm and courage and still be very introverted. Keeping the traits apart makes characters more varied. This settles master design question 9 for the outgoing level. The other traits stay open.
2. **Feelings run on town time,** not turns. Some feelings stay, some fade quickly, and some take a long time to fade.
3. **Introverted and outgoing players get different options, not more or fewer.** Being introverted closes some options and opens others, and being outgoing does the same. This makes it fine to play introverted. It replaces the earlier wording in phase 7 that levels “never take a choice away from the player”.
4. **A feeling announces itself on the turn it starts,** with a short line the character would notice, such as “Your face feels warm.” It also goes in the journal.
5. **Trust and affection are separate stats,** and each one is directional.
6. **~~The player's starting the outgoing level comes from the difficulty.~~** Replaced on 29 November 2026 by decisions 7 and 8 below: difficulty sets resources and save rules instead. The rest of this decision stands. An introverted start makes the opening harder, for example introducing yourself. Every level, the outgoing level included, then rises through use, as in a use-based experience system. Doing things that involve a trait slowly raises it (master design §13.1: “Levels grow by use and reflection, with diminishing returns”).

### Later the same day

7. **Both ends have strengths.** The scale runs from introverted to outgoing. Introverted characters get their own actions, and outgoing ones get theirs. Being outgoing isn't the best way to play; it just leads to different outcomes. This sharpens decision 3. The level is still saved as `Confidence`. Since checkpoint 5 the cut-offs are `introvertedLevel` and `outgoingLevel`. On 29 November 2026 the owner asked for “shy” and “confident” to read “introverted” and “outgoing” throughout the docs.
8. **Difficulty sets resources and save rules, not personality.** The levels are in [difficulty.md](difficulty.md).
9. **The player starts in the middle of the scale,** neither introverted nor outgoing.
10. **Introverts get more to do with plants and animals and in quiet places,** such as the library ([town places](town-places.md#the-library-keeping-quiet)), as well as their own ways to talk. The first set of talking options in §5 (asking quietly and listening closely for introverts, asking the whole table and drawing someone in for outgoing people) is approved.
11. **Growth goes both ways along the scale, through what someone does.** When everyone at a table is introverted, nobody knows the answer, and an introverted person speaks up anyway, to say they don't know or to answer for others, that moves them a little toward outgoing. Time spent alone, such as gardening by yourself, moves someone a little toward introverted. This is the first concrete rule for checkpoint 8 (use-based growth).
12. **Letting off steam to someone you like eases it more, but it can wear on them.** An irritated person who vents to someone they feel affection for calms down faster than one who talks over someone. The listener may get irritated in turn, even if they like the one venting. Listening to someone complain makes them like you more, so players have a reason to lend an ear. Built on 29 November 2026; see “Complaining” below.
13. **The first lies are made-up rumors.** Someone can pass on an account that names a witness, such as “The porter told me they saw you sit down,” when nobody said it. The listener can check it with the named witness. A lie that is found out costs trust.
14. **Residents lie too,** under the same rules as the player.

## What exists today

| Piece | In the code now | Where |
| --- | --- | --- |
| The outgoing level | A hidden level from 1 to 10, drawn from the seed, for the guest and the clerk only. It ranks who answers a question to the table (checkpoint 38), and it sets the chance of answering first for someone else (40) and of opening the table's talk (41). | `internal/simulation/table_ask.go`, `second_table.go` |
| Feelings | Relief after resting while tired, which lasts 3 turns. A heavy answer (“At noon” for the worker) leaves the worker occupied for 4 turns. Neither one affects speaking. | `emotion.go`, `resident.go` |
| Relationships | Introductions only. They are one-way: the listener records who introduced themselves. | `notebook.go`, `relationship_test.go` |
| Player | No the outgoing level, and no feelings except relief. The player always chooses what to say. | — |

So the chances added in checkpoints 40 and 41 use personality alone. This draft describes how feelings and relationships join them.

## The idea in one paragraph

Each time a group moment comes up, everyone in that circle has a **readiness** to speak. Readiness starts from their outgoing level (personality, slow to change). It moves up or down with how they feel right now (emotion, with inertia). It also shifts with who else is in the circle (relationships, directional). The seeded rolls that already exist then use readiness instead of raw outgoing level. The player follows the same rules. The rolls never choose for the player. Instead, the player's readiness changes how the room receives what they say, and which group options they see. An introverted moment and an outgoing moment offer different options, not better or worse ones.

## 1. The three layers

Master design §9.2 keeps these separate, and so does this draft.

- **Personality — the outgoing level.** A level from 1 to 10. Residents draw it from the world seed. It changes slowly through experience (§13.1), never because of a single feeling.
- **Emotion — feelings.** These change from moment to moment. Each feeling has an intensity, triggers, decay, reinforcement and competition (§9.3). It lasts after the conversation ends, and some feelings last across days.
- **Relationship — how one person regards another.** It is directional: the clerk may trust the guest while the guest does not trust the clerk back. Group talk uses familiarity, which exists already, plus two separate stats, trust and affection (§10.1). They can move independently: someone can like a person they don't trust, or trust a person they don't especially like.

## 2. Readiness

    readiness = the outgoing level + feeling shift + company shift     (kept between 1 and 10)

- **Feeling shift**, from −3 to +3: the sum of the person's current feelings, each scaled by intensity (table in §3).
- **Company shift**, from −2 to +3, taken from the people in the circle whom this person can see:
  - +1 if most of them are familiar to this person.
  - +1 more if someone there is trusted, and +1 more if someone there is liked (trust and affection are separate stats).
  - −1 for each stranger beyond the first.
  - −2 if someone there is feared or resented.

This is how “an introverted person may speak readily among friends” works: an outgoing 3 clerk among two trusted friends reaches 5. And “an outgoing person may go quiet after a difficult exchange”: an outgoing 8 guest who is embarrassed and weighed down drops to 5.

The existing rolls keep their shape and use readiness in place of outgoing level:

| Moment | Rule today (the outgoing level) | Rule with readiness |
| --- | --- | --- |
| Question to the whole table | The most outgoing person who knows answers. An introverted sole knower defers. | The same ranking, by readiness. A sole knower at 3 or below defers. |
| Answering first for someone else | Roll out of 10 below the outgoing level. Never at 3 or below. | Roll out of 10 below readiness. Never at 3 or below. |
| Two people start at once | Roll weighted by the two outgoing levels. | Roll weighted by the two readinesses. The one who loses yields, or the words overlap (see §4). |
| Nobody knows the answer | The most outgoing person says so. | The person with the highest readiness says so. Below 3, everyone stays quiet and the asker hears silence. |

## 3. Feelings that matter in a group (first set)

A small subset of the §9.3 categories, chosen because group talk can trigger them. Intensity runs from 1 to 3. Each feeling has a **fade pace** in town time: how long it takes to drop one step. Some feelings never fade on their own and only change through what happens. Placeholder durations, to be tuned in playtests.

| Feeling | Shift per step | Typical trigger in a group | Fade pace | Notes |
| --- | --- | --- | --- | --- |
| At ease | +1 | A trusted or liked person joins. Several pleasant exchanges in a row. | Slow, about half a day | It builds slowly and is reinforced by more of the same. |
| Pleased | +1 | Your answer was thanked or taken up. | Quick, about an hour | — |
| Excited | +1 | Hearing news that matters to you. | Medium, a few hours | Cancels nervous step for step. |
| Embarrassed | −1 | Speaking up and being ignored. Being corrected in front of the table. | Quick, under an hour | It fades fastest (§9.3). Repeated triggers stack. |
| Nervous | −1 | Strangers at the table. Being asked by name in a large circle. | Medium, a few hours | Fades sooner once the strangers become familiar. |
| Irritated | −1 to yielding, +1 to interrupting | Being talked over. | Slow, most of a day | It lingers (§9.3). It makes overlaps more likely rather than less. |
| Weighed down | −1 to readiness, and narrows attention | Heavy news (“At noon” for the worker). | Medium for everyday worries. Serious news lasts days. | This is the existing `Occupied` state, renamed. |
| Relieved | 0 to readiness | Resting while tired (exists today). | Quick | Eases nervous and embarrassed by one step when it starts. |

Feelings that last much longer, such as grief or deep resentment, belong to §9.3 too. They stay until something changes them, and come in later checkpoints.

**Inertia rules**
- A feeling stays at its intensity until its fade time passes, then drops one step. It does not snap to zero when the conversation ends, and it carries over sleep and into the next day if it has not faded.
- The same trigger while the feeling is active adds a step, up to 3 (reinforcement).
- Opposite feelings cancel step for step (competition). For example, pleased cancels embarrassed.
- Each person has a seeded recovery pace, a little faster or slower than the table, so that “NPCs differ in recovery patterns” (§9.3).
- Feelings never change the outgoing level by themselves (§13.1).

**Town time needs a finer clock.** Today one turn is one twenty-fourth of a day, so roughly an hour, and a single exchange costs as much time as a meal. Before feelings can fade over “under an hour” or “a few hours”, the town clock needs minutes, or turns that take different lengths of time. A spoken line might take a minute and a walk across town much longer. This is its own checkpoint, and it comes first (see §8).

## 4. Two people starting at once, and interruptions

When two people in the same circle start on the same turn, the roll weighted by readiness picks who keeps the floor. The other person then:

- **Yields** if their readiness is below the winner's. They feel nothing new; yielding is ordinary.
- **Talks over** if they are irritated, or their readiness is 8 or more. The words overlap. Listeners record “spoke at once, I missed what they said” (this already exists). Both speakers lose the line.
- **Being talked over** triggers irritated for an outgoing person (6 or more) and embarrassed for an introverted one (3 or less). Nobody else gets a feeling.

**An interruption by the player** is always allowed. Whether it lands uses the same roll, the player's readiness against the current speaker's:
- If it lands, the player's line is heard and the speaker yields.
- If it doesn't, the line is lost in the overlap and the player may feel embarrassed.

## 5. The player

The same three layers apply to the player, and they are never shown as numbers.

- **Starting the outgoing level comes from the difficulty.** A low start makes the opening harder: introducing yourself, speaking to a table of strangers and interrupting land less often. Master design question 9 still covers how big the head start or deficit is for each difficulty.
- **Levels grow by use.** Each time the player does something that relies on a trait, they gain a little experience in it. For the outgoing level, that means introducing themselves, speaking to a table, answering for someone or interrupting. Enough experience raises the level by one. Success counts more than failure, failure still counts a little, and each level takes more experience than the last (diminishing returns, §13.1). Unused levels can fade slowly. Residents follow the same rule, so an introverted resident who keeps being drawn into talk can become less introverted over a season. There is no announcement when a level rises.
- **Different options, not more or fewer.** Readiness changes which group options appear. An introverted moment closes some options and opens others, and so does an outgoing one. Example set, to be refined:

  | Readiness | Options that close | Options that open |
  | --- | --- | --- |
  | Introverted (3 or less) | Interrupting. Answering for someone else. Opening a question to a whole table of strangers. | Listening closely, which helps catch words in a nearby circle. A quiet word to one person you know. Waiting for a gap, so the next line is never talked over. |
  | Middle (4–6) | — | The ordinary set: ask by name, ask the table, share, listen. |
  | Outgoing (7 or more) | Waiting quietly for a gap, because an outgoing moment tends to fill silences. Listening unnoticed. | Interrupting, which can land. Answering for someone else. Starting a side conversation. Drawing a quiet person in by name. |

  Every moment still offers a way to speak to someone and a way to step away. Readiness changes with feelings and company, so the same player sees different options among friends than among strangers.
- **How the room receives the player** shows only through what the character can observe. For example, “The guest glanced at the clerk before answering,” or “Nobody seemed to hear you.”
- **Feelings announce themselves.** On the turn a feeling starts, the player sees one short line the character would notice: “Your face feels warm.” (embarrassed), “Your shoulders loosen.” (at ease), “Something tightens in your chest.” (nervous), “You want to cut in.” (irritated). The journal keeps it in the past tense: “My face felt warm.” A feeling that fades is not announced. A feeling that gets stronger may be, with a different line.
- **Developer tools** show the numbers: levels and experience, every feeling with its intensity and time left, the company shift, and each roll.

## 6. Who sees what

- **Residents' feelings show as expression** (§9.2): posture, glances, a quiet voice, looking away. The player sees these only when they can see the person, and the notebook records the observation, not the feeling. A missed glance stays missed.
- **Relationships** show only through behavior. Nobody announces a friendship (§10.3).
- **Nothing gives automatic progress feedback.** The journal may say “I spoke up more easily than yesterday” only if the character could plausibly notice it. Even that is optional narration.

## 7. Saving and replay

- **New saved state:** feelings with their intensities and turns left, each actor's recovery pace (from the seed), and the trust or warmth dimension per direction.
- **Content versions:** each new rule gets its own version, as before, so older saves replay unchanged.
- **Rolls:** they stay keyed by the seed, the person and the turn, so the same history always gives the same result.

## 8. Suggested checkpoint order

1. **A finer town clock.** Minutes of town time, with each action taking its own length of time, so that feelings can fade over town time. Replays of older saves keep their one-hour turns.
2. **Feelings on town time.** Weighed down and relieved move onto the new clock, and readiness is computed from the outgoing level plus feelings at the second table.
3. **Embarrassed and pleased from group outcomes.** Speaking up and being ignored, or being thanked, plus fading, reinforcement and the line on the turn the feeling starts.
4. **Company shift from familiarity.** Strangers and people who have introduced themselves. Seeded tests run the same table with an introverted and an outgoing member, among strangers and among familiar people.
5. **The player's the outgoing level from the difficulty, and the different option sets.** Interruptions land or are ignored.
6. **Talking over the table** (option 2 from 29 November), built on checkpoint 5.
7. **Trust and affection as separate stats,** and their effect on the company shift. Built on 29 November 2026, with complaining as a way to earn affection.
8. **Use-based growth** of outgoing level for the player and residents, across days.

The workers' outgoing level (option 3) fits in at checkpoint 4, once the worker and porter can know each other both ways.

## Checkpoint 6 results

29 November 2026. Second-table towns now use content version 43 (`cutInVersion`). The tests compare against `latestTableVersion`, so the next version bump won't need them edited. This is option 2 from the 29 November choice, the player talking over the table, following §4. The rules are in `internal/simulation/cut_in.go`.

- **When.** On the turn after the player heard the table speak, from beside it or sitting at it, `talk to the table` adds “Cut in on the guest: …” with the four table questions. An introverted moment doesn't offer it, as §5 says. Introverts keep their quiet questions, which are never talked over. A version 42 town doesn't offer it.
- **The roll.** A seeded roll from the `cut-in` stream for the turn, weighted by the player's readiness against the speaker's. An irritated speaker counts one step more.
- **It lands.** The speaker stops to let the player speak, and the table answers the question as usual, silence included. The speaker was talked over: introverted (3 or less) makes them embarrassed, and 6 or more makes them irritated.
- **It doesn't.** The speaker talks over the player, nobody hears the words, and the player is embarrassed.
- **Irritated** is a new feeling from 1 to 3. A step lasts six hours on town time, most of a day (six turns on the 24-turn day). It doesn't move readiness; it makes the person harder to cut in on, as §3 says. Saves keep `Irritated` and its minutes, and validation rejects it in older towns or with an impossible level or time.
- **The journal.** “I cut in on the guest, “…” The clerk replied, …” or “I tried to cut in, “…” The guest talked over me.”
- **The terminal.** Table choices are worked out for the next turn, from the coordinator and from a reopened save alike, so a cut-in is offered on exactly the turn it can be used.

Results:
- **Both outcomes.** On seed 42 beside the table, the cut-in at 7:05 on the guest landed: the clerk answered, and the guest was irritated for six hours. The one at 7:35 on the clerk was talked over: “nobody hears it” and “Your face feels warm.” Each outcome matched the roll predicted beforehand. The journal recorded it, the notebooks validated, and the save restored after each. [Simulation checks](../../internal/simulation/cut_in_test.go)
- **Availability.** Not offered before the table spoke, nor a turn after, nor while embarrassed into an introverted moment, nor in a version 42 town.
- **Irritation.** Over 2,000 turns an irritated clerk was cut in on less often than a calm one. Impossible irritation in a save was rejected.
- **Terminal.** On seed 42 after `south`, `south`, `wait`, `wait` and a restart, the cut-in was choice 5 and the journal kept “I cut in on the guest, …”. [Terminal test](../../cmd/sloptown/second_table_test.go)

Not yet: residents cutting in on each other or on the player, “talks over” for an irritated or very outgoing person (§4), and waiting for a gap. Next is the first slice of checkpoint 8 that the owner described: growth along the scale from speaking up when introverted and from time spent alone.

The `go test ./...` suite (internal/simulation 1037 s, run with `-timeout 45m`) and the seed-42 smoke command passed for checkpoint 6. The smoke hash repeated unchanged.

## Checkpoint 8, first slice: growth along the scale

29 November 2026. Second-table towns now use content version 44 (`growthVersion`). Following owner decision 11, levels on the introverted–outgoing scale grow by use, in both directions. The rules are in `internal/simulation/growth.go`.

- **Experience.** Each person with a level keeps `Leaning`: experience toward outgoing (positive) or introverted (negative). When it reaches the cost of the next step, the level moves one step and the cost comes off. A step away from the middle costs 6 for each level beyond 5 it reaches, plus 6: 5 to 6 costs 12 and 6 to 7 costs 18, the same downward. A step back toward the middle costs 6. That is the diminishing return in §13.1. Experience toward an end stops adding up once the level is there. Nothing announces a change, as §5 says.
- **Toward outgoing: speaking up while introverted.** When someone answers a group while introverted in the moment (readiness 3 or less), they earn 3 for an answer that says something, and 2 for saying nothing comes to mind. Success counts more than failure, and failure still counts. This covers answering a question to the whole table and answering in front of the table when drawn in by name. A quiet word to one person doesn't count; it's the comfortable way to talk for an introvert.
- **Breaking a silence.** The owner described a moment where an introverted table that knows nothing needs someone to speak up. Until now that table was always silent. Now the readiest of them speaks up anyway with a chance of their readiness out of ten, from the seeded `break-silence` stream. If they do, the asker hears “Nothing comes to mind.” and isn't embarrassed.
- **Toward introverted: time alone.** Watering or harvesting with nobody else in view earns −2. Gardening is the first solitary activity in the game; the owner also named plants, animals and quiet places such as the library for introverts.
- **Saves.** `Grown` records how many steps someone has moved since the start. Validation checks that the level equals the starting level (seeded for the guest and the clerk, 5 for the player) plus `Grown`. It also checks the leftover experience is short of the next step, and that neither appears in an older town or for someone without a level.

Results:
- **Steps.** 11 points left the player at 5; 3 more made 6 with 2 left over. Going back down, 6 to 5 cost 6 and 5 to 4 cost 12. Large amounts stopped at 1 and 10. The workers, who have no level, didn't move. Impossible growth in a save was rejected. [Simulation checks](../../internal/simulation/growth_test.go)
- **Breaking a silence.** On seed 1 (guest 2, clerk 2) over 199 turns, the table stayed silent 172 times and someone broke the silence 27 times, first at 7:06. Asking then got “Nothing comes to mind.”, no embarrassment, and 2 points toward outgoing for whoever spoke. The terminal journal kept it across a restart. [Terminal test](../../cmd/sloptown/second_table_test.go)
- **Drawn in.** On seed 1 the introverted guest, drawn in by an outgoing player, earned 2. A quiet question to the same guest earned nothing.
- **Alone.** At the start of seed 42 the workers and the table are in view, so watering earned nothing. With everyone out of sight it earned −2, and six turns of gardening moved the player from 5 to 4.

Still to come in checkpoint 8: growth for other traits, unused levels fading slowly, and more actions that count, such as introducing yourself or interrupting.

The `go test ./...` suite (internal/simulation 1040 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this slice. The smoke hash repeated unchanged.

## Showing residents' feelings (§6)

29 November 2026. Second-table towns now use content version 45 (`expressionsVersion`). The rules are in `internal/simulation/expressions.go`.

- **In the view.** Anyone who can see a person sees their face while a feeling lasts, one expression at a time:

  | Feeling | What others see |
  | --- | --- |
  | Embarrassed, 1 | “The clerk's face is flushed.” |
  | Embarrassed, 2 or 3 | “The clerk is red in the face and looking down.” |
  | Irritated | “The guest's jaw is set.” |
  | Pleased | “The guest is smiling.” |
  | Weighed down | “The worker looks preoccupied.” |

  Embarrassment shows first, then irritation, then pleasure, then being weighed down. Relief keeps its relaxed shoulders on the turn it starts, as before. The terminal narrates a face when it changes. The player's own feelings stay in their own lines (“Your face feels warm.”), not as an expression.
- **What people remember.** When a feeling starts or grows, everyone who can see that person at that moment gets a perception event (`expression_seen`) and a notebook entry for what they saw, never the feeling itself. The journal says “I saw the guest's jaw tighten.”, “I saw the guest smile.” or “I saw the clerk's face redden.” Someone who wasn't looking misses the change. If they see the person later, they see the face as it is then, but don't remember it changing. The same rule applies to residents' notebooks. Saves reject an expression memory in an older town or of an unknown kind.

Results:
- **A set jaw.** On seed 42 the player's cut-in at 7:05 landed and irritated the guest. All four people could see the guest at that moment, and each remembered the jaw tightening once. The player's view showed “The guest's jaw is set.” on that turn and the next, with no second memory, and the journal kept “I saw the guest's jaw tighten.” The notebooks validated and the save restored. In the terminal, the same line followed the cut-in and showed in `look`, and the journal kept it across a restart. [Simulation checks](../../internal/simulation/expressions_test.go) · [Terminal test](../../cmd/sloptown/second_table_test.go)
- **A smile.** Drawing the guest in made them smile, and the journal kept “I saw the guest smile.”
- **A missed glance.** With the worker at the inside station, out of sight of the table, the guest's face reddened. The player remembered it and the worker didn't. When the worker could see the guest again, the flushed face showed, still with no memory of it reddening.
- **Faces.** Each feeling gave its line in the order above, and a version 44 town showed none.

Not yet: residents acting on what they saw in someone's face, more expressions for the feelings still to come (at ease, nervous, excited), and expressions for the workers' relief beyond the first turn.

The `go test ./...` suite (internal/simulation 1021 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Residents talking over the player (§4)

29 November 2026. Second-table towns now use content version 46 (`talkOverVersion`). The rules are in `internal/simulation/cut_in.go`.

- **Who.** When the player puts a question to the whole table, the person there most ready to talk over may do it. Only someone irritated, or at readiness 8 or more in the circle, counts. They count one step more if irritated. A calm seed-42 table has nobody who qualifies.
- **How often.** First, a seeded roll gives a one-in-three chance that they start speaking at the same moment. That is a placeholder, because without it an irritated guest talked over two questions in three for the six hours their irritation lasts. Then a seeded roll weighted by the two readinesses decides who keeps the floor, as for the player's cut-in.
- **What happens.** “The guest talks over you, and nobody hears your question.” Nobody answers. The player feels what §4 says for anyone talked over: embarrassed at 3 or less, irritated at 6 or more (“You want to cut in.”, journal “I wanted to cut in.”), and nothing in between. The journal says “I asked the table, “…” The guest talked over me.” An irritated player's set jaw is seen by the table, like anyone else's. Quiet questions, drawing someone in and cutting in aren't talked over.

Results:
- **Who qualifies.** At a calm seed-42 table nobody talked over the player in 299 turns. With the guest irritated it happened 60 times, about one question in five; with the clerk pleased to readiness 8, 54 times. A version 45 town never did it. [Simulation checks](../../internal/simulation/talk_over_test.go)
- **After a cut-in.** On seed 42, the player cut in on the guest at 7:05, which irritated them. Asking the table every minute after that, the guest talked over the question at 7:20, matching the roll predicted beforehand. The player, at 4, felt nothing. The journal recorded it, the notebooks validated and the save restored. The terminal journal kept it across a restart. [Terminal test](../../cmd/sloptown/second_table_test.go)
- **An outgoing player.** At readiness 6 the player was irritated by being talked over, saw “You want to cut in.”, and both people at the table remembered the player's jaw tightening.

**Not built: residents talking over each other.** Under the same rule, the clerk is at 8 with the guest alone, because they know each other. The clerk would talk over the guest at most check-ins, irritating the guest for six hours, and the guest would then talk over the clerk in turn. The table would bicker all day. On 29 November 2026 the owner chose irritated people only.

The `go test ./...` suite (internal/simulation 1019 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Residents talking over each other (§4)

29 November 2026. Second-table towns now use content version 47 (`tableTalkOverVersion`). Following the owner's choice, residents talk over each other only while irritated. A very outgoing person at 8 or more doesn't, unless irritated. The rules are in `internal/simulation/cut_in.go` and `second_table.go`.

- **At the table's talk.** When the guest or the clerk starts the table's talk during a check-in and the other one is irritated, there is the same one-in-three chance that the irritated one starts at the same moment. Then the same roll, weighted by readiness with one step more for irritation, decides who keeps the floor. If the irritated one wins, they ask the question instead, and the one who started yields. Bystanders hear whoever spoke, as before.
- **The one who yields** feels what §4 says: embarrassed at 3 or less, irritated at 6 or more, nothing in between.
- **Letting off steam.** Anyone irritated who talks over someone loses a step of irritation. That applies to residents at the table, a resident talking over the player, and the player cutting in. Without it, irritation passed back and forth would never fade.

Results:
- **Only when irritated.** The calm clerk at 8 never talked over the guest. Irritated, the guest sometimes did. A version 46 town didn't. [Simulation checks](../../internal/simulation/table_talk_over_test.go)
- **A day at the table.** On seed 42, with the guest irritated at 7:00, the irritation passed back and forth four times before closing: the guest talked over the clerk at 12:35, the clerk the guest at 13:35, then again at 16:07 and 17:07. Each time the interrupter calmed and the other was irritated in turn, and the irritation lasted until closing. Seed 7 was similar, with three. The notebooks validated and the save restored.
- **An introvert.** On seed 1, the guest talked over the introverted clerk at 7:05. The clerk was embarrassed rather than irritated, and the chain stopped there.
- **No one irritated enough.** On seeds 12 and 99 nobody talked over anyone, and the guest's irritation faded after six hours.

**For the owner:** at an outgoing table like seed 42's, one upset keeps the two bickering now and then for the rest of the day. It doesn't build up, but it doesn't settle either until closing. If that's too much, being talked over by someone you know well could cost less, or irritation could fade faster while someone is letting off steam.

The `go test ./...` suite (internal/simulation 1020 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Calmer tables (29 November 2026)

The owner approved both ideas above. Second-table towns now use content version 48 (`calmerTalkOverVersion`).
- **Someone you know.** Being talked over by someone familiar irritates only at readiness 8 or more, instead of 6. That uses the same familiarity as the company shift: an introduction, or the guest and the clerk, who came together. A player who has introduced themselves to the guest also irritates them less by cutting in.
- **Letting off steam** still takes a step of irritation off the interrupter. Now, if any is left, the time until it fades is halved.

Results:
- **Seed 42.** The guest talked over the clerk at 12:35, which irritated the clerk, who is at 8 with the guest. The clerk talked over the guest at 13:35, and the guest, at 7 with someone they know, wasn't irritated. From 13:35 neither was irritated, instead of the bickering going on until closing as in version 47. The notebooks validated and the save restored. A version 47 town still passes the irritation around as before. [Simulation checks](../../internal/simulation/table_talk_over_test.go)
- **Other seeds.** Seed 7 still passes it around until closing, because both people there are at 8 or more with each other: an outgoing pair. Seed 1 stopped at once, as before, and on seeds 12 and 99 nobody talked over anyone.
- **The rules.** With the clerk, the guest needed 8 to be irritated; with the player, a stranger, 6. Letting off steam from 2 left 1 with half its time.

The `go test ./...` suite (internal/simulation 1016 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Checkpoint 7, first slice: affection

29 November 2026. Second-table towns now use content version 49 (`affectionVersion`). The rules are in `internal/simulation/affection.go`.

- **A one-way, hidden stat.** Each person has a level of affection, from 1 to 10, for each other person they have warmed to. The clerk can like the guest while the guest feels nothing in particular for the clerk. Trust stays separate and comes later. The player has affection too, under the same rules.
- **Grows when someone pleases you.** A reply that thanks you makes you like the one who replied a step more. Being drawn into the talk by name makes you like the one who drew you in. These are the same moments that already please (checkpoint 3).
- **Liked company.** From affection 3 (`likedLevel`, a placeholder to tune), the person counts as liked. Having someone you like in the circle adds +1 to the company shift, as §2 says. The company shift still runs from −2 to +3.
- **Not yet.** Affection doesn't fade, and nothing lowers it. Nothing announces it: the player sees only how readily someone speaks. Those were the open questions from the venting idea. They can be settled when complaining is built. (A lie that uses someone's name now lowers their affection for the teller; see “The witness reacts”. Affection now fades; see “Affection and trust fading”.)
- **Developer view.** `sloptown profile -db PATH -actor ID` lists the inspected person's affection. Saves are checked: affection is only for actors, never for oneself, is 1 to 10, and appears only from version 49.

Results:
- **Drawing in.** On seed 42 the player, outgoing in the moment, drew in the guest twice, then the clerk once (the guest was now readier, so the clerk was the quietest), then the guest again. The guest then liked the player at 3. The player's affection for the guest stayed at nothing, because it is one-way. With the player at the table, the guest's company shift went from 0 (the clerk familiar, the player a stranger) to +1. A later turn didn't change the saved state of an earlier one, and the save restored. [Simulation checks](../../internal/simulation/affection_test.go)
- **Thanks.** A thanking reply warmed the speaker toward the one who replied, up to 10 and no more. A reply without thanks did nothing. A version 48 town gained no affection.
- **Resident days.** On seeds 1, 7, 12, 42 and 99, a day of the player waiting gave nobody any affection. The guest and the clerk don't thank or draw each other in. Complaining, the next step, is now the first way residents warm to each other (see “Complaining” below).

The `go test ./...` suite (internal/simulation 1008 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Checkpoint 7, second slice: trust

29 November 2026. Second-table towns now use content version 51 (`trustVersion`). The rules are in `internal/simulation/trust.go`.

- **A separate one-way stat.** Trust is how far one person believes another's word, from 1 to 10, as decision 5 asked. It moves independently of affection: someone can like a person they don't trust, or trust a person they don't especially like. The player has it too, under the same rules. It is hidden.
- **Grows when someone's word checks out.**
  - **A matching account.** Someone tells you about a sight or sound you saw or heard yourself, firsthand or passed on from the witness. Their account matches, so you trust them a step more.
  - **A checked lead.** You ask the witness about an account someone passed on to you (“Did the porter see me sit down, as the worker said?”), and the witness confirms it. You trust the one who passed it on a step more. To credit the right person, the question now keeps the account it asks about, from version 51 only, so older saves replay unchanged.
- **Trusted company.** From trust 3 (`trustedLevel`, a placeholder to tune), the person counts as trusted. Having someone trusted in the circle adds +1 to the company shift, as §2 says. With familiarity and affection, the shift now reaches its full range of −2 to +3.
- **Not yet.** Accounts in town are always true for now, so nothing lowers trust: an account that didn't check out can't happen yet. Trust doesn't fade, and nothing announces it. (Made-up rumors now lower it; see “Lies lowering trust”. Trust now fades; see “Affection and trust fading”.)
- **Developer view.** `sloptown profile` lists trust after affection. Saves are checked the same way as affection.

Results:
- **Matching accounts.** The player told the worker about the porter sitting down, which the worker had seen. The worker then trusted the player at 1. Telling the clerk, who hadn't seen it, did nothing. When the guest passed the player's account on to the worker, the worker trusted the guest at 1. Nobody's affection changed. A version 50 town gained no trust. [Simulation checks](../../internal/simulation/trust_test.go)
- **A checked lead.** The porter told the player they sat down, and the player told the guest. The guest asked the porter, who confirmed it. The guest then trusted the player at 1, and not the porter, who had only confirmed their own sighting. Without a confirmation, nothing changed.
- **Company.** With the player at the table, the guest's company shift was 0. It became +1 once the guest trusted the player at 3, +2 once the guest also liked the clerk, and +3, the most, once the player was familiar too.
- **Residents.** On seeds 1, 7 and 42, the worker and the porter passed no reports to each other in a day of a second-table town, so for now trust comes from what the player tells people and from following up leads. These checks run on notebooks set up by hand rather than a played route.

The `go test ./...` suite (internal/simulation 1001 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Affection and trust fading

30 November 2026, at the owner's request. Second-table towns now use content version 57 (`fadeVersion`). The rules are in `internal/simulation/fading.go`.

- **Drifting back.** Each one-way level of affection or trust has its own timer (`AffectionFade` and `TrustFade` on the person). When it runs out, the level moves a step toward nothing, and the timer starts again until the level is gone.
- **Renewal.** Any change to a level, up or down, starts its timer over. Someone who keeps pleasing you stays liked, and someone whose word keeps checking out stays trusted.
- **Rates.** A step of affection lasts half a day on town time (`affectionStep`, 12 hours, or 12 turns on the 24-turn day). Trust is slower to fade: a step lasts a day (`trustStep`, 24 hours, or 24 turns). Both are placeholders to tune.
- **Distrust.** Distrust fades back toward zero at the trust rate, so a lie is slowly forgiven if nothing else goes wrong. A two-step lie takes two days to forget entirely.
- **Saves.** Every level must have a running timer and every timer a level, no longer than its step. Version 56 towns have no timers, and nothing in them fades.

Results:
- **Affection.** A guest who liked the clerk at 2 was still at 2 one minute short of 12 hours, and at 1 on the minute. Being pleased again after 10 hours started the timer over, and the liking was gone a full half day after the last change. [Simulation checks](../../internal/simulation/fading_test.go)
- **Trust and distrust.** After 12 hours trust at 1 and distrust at −2 were unchanged. After a day they were at 0 and −1. The save restored, and a day later the distrust was gone.
- **A played town.** On seed 7 the player, distrusting the clerk at −2 from overhearing them at 10:34, was at −1 at 10:35 the next day.
- **Existing tests.** No test that runs a single day changed, since nothing fades within 12 hours of its last change.
- **Older towns and bad saves.** A version 56 town kept its levels for two days. A level without a timer, a timer without a level, and a timer longer than a day were rejected.

The `go test ./...` suite (internal/simulation 990 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## The witness reacts

30 November 2026, at the owner's request. Second-table towns now use content version 56 (`witnessReactsVersion`). The rules are in `internal/simulation/witness_reacts.go`.

- **Finding out by being asked.** Before, only a witness who overheard a rumor naming them thought less of the teller. Now a witness asked about a rumor they didn't see also knows their name was used, and trusts whoever told the asker less by the usual cost: two steps for a lie, one for passing one on.
- **Liking them less.** Either way, overheard or asked, the witness also likes the teller a step less. Affection never goes below nothing, so this only matters to someone who liked the teller. It is the first thing that lowers affection.
- **Once per telling.** A witness asked about a telling they overheard has reacted to it already. Asked by someone else about another telling, they react again: more people have heard their name used.
- **The player.** The player's own lies now cost them with the witness too, once the witness is asked. A rumor naming the player is never asked about, so the player reacts only by overhearing, as before.

Results:
- **Seed 1.** With the player by the table, the guest told the clerk the worker saw them sit down, and at 9:04 the porter asked the worker. The worker hadn't overheard it, but now trusted the guest at −2, as the porter did. A worker who started out liking the guest at 3 dropped to 2 and no longer counted them as liked. The save restored. A version 55 town left the worker's trust and affection alone. [Simulation checks](../../internal/simulation/witness_reacts_test.go)
- **Seed 2.** The porter asked the worker about two tellings of the guest's rumor, at 7:34 and 14:04, and the worker ended at −4 with the guest.
- **Seed 7.** A player who liked the clerk at 1 and overheard the clerk name them at 10:34 ended liking them not at all, and trusting them at −2.
- **Overheard first.** A witness asked about a telling already in their notebook didn't react a second time.

The `go test ./...` suite (internal/simulation 994 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Setting the record straight

30 November 2026, at the owner's request. Second-table towns now use content version 55 (`correctionVersion`). The rules are in `internal/simulation/correction.go`.

- **The correction.** Someone who overhears a rumor naming them as its witness, and saw no such thing, can tell whoever heard it: “The clerk told you I saw you sit down. I never saw that.” For a passed-on rumor it names both: “The porter told you the clerk said I saw the guest sit down. I never saw that.”
- **What the hearer makes of it.** They take it as the witness's answer, the same as if they had asked. The rumor is settled, it stops being a lead, and its teller is trusted less by the usual cost: two steps for a lie told firsthand, one for passing one on. They reply, “Oh. Thank you for telling me.” Like any thanks, it pleases the one who set the record straight and makes them like the hearer a little more.
- **What the witness knows.** Only what they overheard: who was told, by whom, and that they didn't see it. They don't know whether the hearer has settled it already. If so, the hearer says “I know. I'd heard.”, and nothing else changes. Each rumor is corrected once, and the witness remembers having done it (`Corrected` in their notebook).
- **The player.** Talking to someone who was told a rumor naming the player in the player's hearing offers “Set the record straight: …”. Since nobody asks the player, this is how such a rumor gets settled.
- **Residents.** The same rule applies to them. When residents talk, a correction comes after checking a rumor and before passing one on.

Results:
- **Seed 7.** With the player by the table, the clerk told the guest at 10:34 that the player had seen them sit down. Talking to the guest straight after offered “Set the record straight: “The clerk told you I saw you sit down. I never saw that.”” The guest thanked the player, dropped the lead, and trusted the clerk two steps less. The line was gone afterwards, the notebooks validated and the save restored. A version 54 town offered no such line. [Simulation checks](../../internal/simulation/correction_test.go)
- **Already settled.** With a denial already in the guest's notebook, the correction got “I know. I'd heard.”, and the guest's trust in the clerk didn't drop a second time.
- **A bad memory.** A saved correction pointing at someone who wasn't told the rumor is rejected.
- **Residents.** On seeds 1 to 30 no resident set the record straight. A worker who overhears a rumor naming the other worker hears it at the table, and residents talk only with their own pair, so the person told never meets the witness except by asking them first. For now corrections come from the player.

The `go test ./...` suite (internal/simulation 994 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Rumors naming the player

30 November 2026, at the owner's request. Second-table towns now use content version 54 (`playerWitnessVersion`). The change is in `residentRumor` in `internal/simulation/lies.go`.

- **The player as a witness.** A resident making up a rumor at the table can now name the player as the one who saw it: “The player told me they saw you sit down.” The player is one of the people they might name, along with the workers, as long as the player isn't seated at the table.
- **Nobody can ask.** Residents don't go up to the player to ask, so a worker who overhears a rumor naming the player can't check it. Instead they pass it on, by the rules in “Passing rumors on”. This is the first way a rumor a resident made up travels further.
- **The player overhearing.** A player who hears a rumor that names them knows they saw nothing, and trusts the teller two steps less, like any named witness. It isn't a lead for them.
- **Not yet.** The player can't set the record straight with someone who holds a rumor about them. This came next, in “Setting the record straight”.

Results:
- **Seed 2.** With the player waiting where they start, the clerk told the guest at 7:35 that the player had seen them sit down. The porter overheard. At 8:35 they told the worker, “The clerk told me the player saw the guest sit down.” The worker kept it as an open lead, and nobody asked the player. The notebooks validated and the save restored, and a version 53 town named the player in nobody's rumor. [Simulation checks](../../internal/simulation/player_witness_test.go)
- **Seed 7.** With the player standing by the table, the clerk named the player at 10:34. The player heard it and trusted the clerk at −2, and an hour later the porter passed it on to the worker.
- **How often.** On seeds 1 to 40, with the player waiting where they start, 20 seeds had a rumor naming the player, and on 9 of them a worker passed it on. Before this change, on seeds 1 to 60, no worker passed on a rumor a resident had made up.

The `go test ./...` suite (internal/simulation 1182 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Passing rumors on

29 November 2026, at the owner's request. Second-table towns now use content version 53 (`passRumorVersion`). The rules are at the end of `internal/simulation/lies.go`.

- **Passing one on.** Someone who heard a rumor and hasn't checked it may pass it on: “The player told me the porter saw me sit down.” They don't pass it to its witness, who gets asked instead, or back to whoever told them, or to someone they already told. Whoever hears it keeps it as an open lead like any other rumor.
- **Who's to blame.** The witness checks a passed-on rumor the same way: “The porter said the guest told them you saw the clerk sit down. Is that right?” If it's untrue, the one who passed it on is trusted a step less (`passCost`), half the cost of a lie told firsthand, since they only repeated it. If it's true, they're trusted a step more. A named witness who overhears it being passed on also trusts the passer a step less.
- **Your own story.** A rumor that names you as its source is no lead for you: you know what you said.
- **Residents.** When residents talk, at the table or at the workers' check-in, they pass on a rumor at one talk in 2 (`passChance`, a placeholder). A pending check comes first, and passing comes before making one up. They don't pass on one about someone they like.
- **The player.** Talking to anyone, the player can pick “Pass on: …” for each rumor they could pass on to that person.

Results:
- **Seed 99.** At 7:03 the player told the guest the porter had seen them sit down. The guest can't check that at the table, so at 7:34 they passed it on to the clerk: “The player told me the porter saw me sit down.” The clerk kept it as a lead, and the clerk's retelling names both: “The guest told me that the player said the porter saw the guest sit down.” The porter overheard it and, having seen nothing, trusted the guest at −1. The player, who heard it from the table, had no lead about their own story. The notebooks validated and the save restored. A version 52 town didn't pass it on. [Simulation checks](../../internal/simulation/pass_rumor_test.go)
- **Seeds 1, 7 and 42.** The same lie was passed on to the clerk at 7:34, 8:04 and 7:04. On seed 7 the porter overheard it, and on seed 1 the porter's later check of another rumor took them to −3 with the guest.
- **The player passing one on.** With a rumor from the guest that the worker saw the clerk sit down, the player could pass it to the porter or the clerk, but not to the worker or the guest. The porter checked it with the worker, who denied it, and then trusted the player at −1 and the guest not at all.
- **Friends.** A porter with a rumor about the guest passed it on at some talks out of 100 and not others. Once the porter liked the guest, they never did.
- **What doesn't happen yet.** Rumors that residents make up name the other worker, and the worker who overhears one always has that witness to ask. So, on seeds 1 to 60, no resident passed on a rumor they made up themselves. Passing happens when nobody nearby can check, as with the player's lies about someone away from the table.

The `go test ./...` suite (internal/simulation 1074 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Lies lowering trust (owner decisions 13 and 14)

29 November 2026. Second-table towns now use content version 52 (`lieVersion`). The rules are in `internal/simulation/lies.go`.

- **A rumor.** A rumor is said as “The porter told me they saw you sit down.” It is always about the listener and names a witness who isn't part of the talk. It may be made up, and the only way to find out is to ask the witness. Whoever hears it keeps it as an account awaiting its witness, so it shows in the journal's accounts and open leads like any other.
- **Checking.** Asked “The guest said you saw the clerk sit down. Is that right?”, the witness answers honestly from their own memory. If they saw it, the teller is trusted a step more, as with any account that checks out. If they didn't (“I don't remember seeing that.”), the rumor was a lie, and the teller is trusted two steps less (`lieCost`). Either way the lead is closed.
- **The named witness.** Someone who overhears a rumor that names them knows at once whether they saw it. If they didn't, they trust the teller two steps less on the spot.
- **Distrust.** Trust can now go below zero, down to −10. From −3 the person is distrusted, which takes 1 off the company shift, the first negative relationship in it. Fear and resentment are still to come.
- **The player.** Talking to anyone, the player can pick “Make up: “The clerk told me they saw you sit down.”” for each other person they could name. The player can ask a witness about a rumor they heard, using the same follow-up questions as other accounts. Both lines go in the journal. The made-up lines come last in a crowded talk menu, so they can be left out when it's full.
- **Residents.** At the table's talk, a resident who doesn't trust the listener makes up a rumor about them once in 12 talks, or twice in 12 if they distrust them (`rumorChance`, a placeholder to tune). They never lie to someone they trust. They name a resident away from the table, never the player. A complaint or a pending check comes first. Residents check a rumor when they next talk with its witness: the guest and the clerk at the table, the worker and the porter at their check-ins.
- **Not yet.** A rumor's only content is “saw you sit down”. A lie found out doesn't change how the witness feels about the teller, and trust still doesn't fade. (Residents now pass rumors on; see “Passing rumors on”. The witness now reacts, and trust fades; see the sections above.)

Results:
- **Seed 1.** With the player standing by the table, the guest told the clerk at 8:34 that the worker had seen them sit down. The porter overheard it from the doorway and asked the worker at 9:04. The worker denied it, so the porter trusted the guest at −2. The player had the rumor as an open lead: did the worker see the clerk sit down, as the guest said? The notebooks validated and the save restored, and a version 51 town made up nothing. [Simulation checks](../../internal/simulation/lies_test.go)
- **Seed 7.** The clerk named the porter three times in rumors to the guest, and the porter overheard each one. The porter had seen none of it, so they ended the day at −6, distrusting the clerk.
- **Other seeds.** Seed 42 had three rumors in the day and seed 12 and seed 99 none. That is about one to three a day where they happen.
- **The player lying.** On seed 42 the player told the guest the clerk had seen them sit down. The guest asked the clerk at the next table talk, and the clerk denied it. The guest then trusted the player at −2. The lie is in the player's journal.
- **The player checking.** For a rumor that the worker saw the clerk sit down, asking the worker gave −2 trust in the teller when the worker hadn't seen it. It gave +1 and “I saw the clerk sit down.” when the worker had. The lead closed either way, and the notebooks validated.
- **Distrust.** At −1 nothing changed. At −3 the company shift dropped by one. Over 1200 seeded ticks the guest would make up a rumor for the clerk 87 times, 185 while distrusting them, and never once trusting them.

The `go test ./...` suite (internal/simulation 992 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged. The first full run caught three trust tests that pinned the latest version to trust's; they now pin `latestTableVersion`. The made-up lines were also checked in the terminal game: talking to the guest on seed 42 listed one “Make up: …” line for each other person.

## Complaining (owner decision 12)

29 November 2026. Second-table towns now use content version 50 (`complainVersion`). The rules are in `internal/simulation/complaint.go`.

- **Residents complain.** When the guest or the clerk opens the table's talk while irritated, and isn't talked over, they complain to the other instead of asking about coming back after closing: “Someone talked right over me earlier. It's still bothering me.” The listener replies, “That sounds hard.” Everyone at the table remembers it as a complaint and retells it that way (“The guest complained to me about being talked over.”). Someone nearby hears “the guest complaining at the other table”.
- **Who it eases.** Complaining takes a step of irritation off, like letting off steam, and halves the time left on what remains. If the one complaining likes the listener (affection 3 or more), it takes off a second step.
- **Why listen.** A listener who hears it out is liked a step more by the one who complained. A resident who is complained to always hears it out.
- **The cost.** Each complaint has a seeded chance to wear on the listener and irritate them: (1 + complaining heard lately + 1 if already irritated) in 4. “Complaining heard lately” goes up by one with each complaint, to at most 3, and fades a step every six hours, like irritation. Liking the one who complains doesn't protect the listener. (These numbers are placeholders to tune.)
- **The player.** Right after hearing someone at the table complain, the player can `Hear the guest out: “That sounds hard. What happened?”`. This works for introverted and outgoing players alike. The complainer calms by a step, likes the player a step more and says “Thanks for listening.”, which pleases the player and warms them to the complainer. The same chance can wear on the player: “The complaining starts to wear on you.” An irritated player can complain to anyone at the table, by the same rules as a resident. Both show in the journal: “I complained to the guest, …” and “I heard the clerk out. …”.
- **Still open.** Walking away or cutting in on a complaint doesn't lower affection yet. (Affection now fades; see “Affection and trust fading”.)

Results:
- **Seed 42.** With the guest irritated at 7:00, the guest complained to the clerk at 7:05. It wore on the clerk, who complained back at 7:35. From 7:35 neither was irritated, and nobody talked over anyone all day. In version 48 the same day had two talk-overs and settled at 13:35. Each now likes the other at 1. The notebooks validated and the save restored, and a version 49 town didn't complain. [Simulation checks](../../internal/simulation/complaint_test.go)
- **Other seeds.** Seed 7, the outgoing pair that passed irritation around until closing in version 48, now settles at 7:05: the guest complains, it doesn't wear on the clerk, and that's the end of it. Seed 12 went like seed 7, and seed 99 like seed 42. On seed 1 the guest still talks over the introverted clerk at 7:05, before any complaint, as before.
- **Hearing out.** On seed 42 the player walked to the table and heard the guest complain. Hearing them out took the guest's irritation from 2 to 1. The guest's affection for the player went to 1, and so did the player's for the guest. The player was pleased rather than worn. The line was gone a turn later.
- **The player complaining.** Irritated at 2, the player complained to the guest and dropped to 1. With affection 3 for the guest, they dropped to 0. Either way the player liked the guest a step more, and the guest had heard one complaint.
- **Wearing on.** Over 400 seeded ticks, a fresh listener was worn 94 times (about one in four), 291 times after hearing two complaints, and all 400 once also irritated.

The `go test ./...` suite (internal/simulation 1006 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Open questions for the owner

Settled on 29 November 2026: the first set of feelings in §3, the trait name, town time, the player's options, the line when a feeling starts, trust and affection, and the starting the outgoing level (see “Owner decisions”). Still open:

1. ~~**The finer clock's numbers.**~~ Settled by building (the minute clock). The owner approved a finer clock on 29 November 2026. The design and its numbers are in [town-clock.md](town-clock.md).
2. ~~**Checkpoint order.**~~ Settled by building: the checkpoints are done. Is the order in §8 right, or should the player's part come earlier? (The owner said on 29 November 2026 to build what is needed first.)

## Checkpoint 2 results

29 November 2026. Weighed down and relieved now run on town time (see [town-clock.md](town-clock.md#step-5--feelings-on-town-time-29-november-2026)). Readiness from §2 is in, so far without the company shift. Second-table towns now use content version 39 (`readinessVersion`). `readiness` in `internal/simulation/readiness.go` is the outgoing level plus the feeling shift, kept between 1 and 10. The only feeling with a shift so far is weighed down, at −1; relief is 0, as in §3. Readiness replaces the outgoing level in all three second-table rolls: who answers a question to the table, who answers first for someone else, and who opens the table's talk. People without an outgoing level, such as the workers, are unchanged. Version 38 towns keep the outgoing level alone.

Results:
- **Relief.** In a seed-42 practice town on the minute clock, the player walked for an hour, about 60 steps, and sat down. “You feel relieved.” showed on the first minute. A little relief still lingered after 30 and 59 minutes, across a save, and had gone at 60. A save at `ClockRules` 7 kept three turns. In the terminal, the same walk and rest, then a restart, showed relief lingering a quarter hour after the rest and gone after two more hours of waiting. [Simulation checks](../../internal/simulation/feeling_time_test.go) · [Terminal test](../../cmd/sloptown/long_wait_test.go)
- **Weighed down.** Four hours of weight restored and faded on the 240th minute. A save holding more than four hours, or minutes of weight at `ClockRules` 7, was rejected.
- **Readiness.** An outgoing 4 clerk sometimes answered for the table. Weighed down, the same clerk was at readiness 3 and never did. Readiness stayed at 1 for an occupied outgoing 1 clerk. Against an equal clerk, a weighed-down guest opened the table's talk less often over 400 turns. A version 38 town ignored the weight.

The `go test ./...` suite (internal/simulation 1050 s, run with `-timeout 45m`) and the seed-42 smoke command passed for checkpoint 2, after four tests that pinned the second table to version 38 were moved to version 39. The smoke hash repeated unchanged.

Next in §8 is checkpoint 3: embarrassed and pleased from group outcomes.

## Checkpoint 3 results

29 November 2026. Second-table towns now use content version 40 (`groupFeelingsVersion`). The rules are in `internal/simulation/group_feelings.go`.

- **Triggers.** Being thanked for what you said pleases you. A reply that thanks the speaker counts, such as “Thanks for telling me.” or “Thank you. I’ll keep your number.” Asking a whole table something nobody there knows, when even the readiest person there is introverted (readiness 3 or less), gets silence: “Nobody at the table answers.” That is the “Below 3, everyone stays quiet” rule from §2, and silence embarrasses the asker. These are the first two outcomes from §3; being ignored when speaking up and being corrected in front of the table need mechanics that don't exist yet.
- **Intensity, fading, reinforcement and competition.** Each feeling runs from 1 to 3. On town time a step of embarrassment lasts half an hour and a step of being pleased an hour; on the 24-turn day each lasts a turn. The same trigger again adds a step and restarts the step's time. Thanks take away a step of embarrassment instead of adding pleasure, and the other way round. Saves keep `Embarrassed`, `Pleased` and the minutes left in each step. Validation rejects a level above 3, a step longer than its length, both at once, or either one in an older town.
- **The line when a feeling starts.** “Your face feels warm.” and “You feel a small glow of pleasure.” Stronger: “Your face burns.” and “The glow of pleasure grows.” Cancelled: “The warmth leaves your face.” and “Your glow of pleasure fades.” Fading on its own isn't announced. The event records the change (`Felt`), so the journal says “My face felt warm.” after the exchange, and a silent table reads “Nobody answered.”
- **Readiness.** The feeling shift is now pleased minus embarrassed, minus one if weighed down, kept between −3 and +3.
- **Same rules for everyone.** The workers thank each other for reports, so they can be pleased too. Their feelings don't show yet; showing residents' feelings as expressions (§6) is a later step. Each person's seeded recovery pace (§3) is also still to come.

Results:
- **Pleased.** On seed 42 on the 24-turn day, telling the clerk that the porter sat down earned “Thanks for telling me.”, the glow of pleasure and the journal line. The save restored, and the next turn said nothing more. On town time a second thanks grew it to 2, and each step lasted exactly 60 minutes. A version 39 town felt nothing. [Simulation checks](../../internal/simulation/group_feelings_test.go)
- **Embarrassed.** On seed 1 (guest 2, clerk 2) asking the table about sounds got silence and “Your face feels warm.” Asking again made it burn. The save restored, and a step faded after 30 minutes. On seed 42, where the clerk is outgoing, the same question got an ordinary “don't know” and no feeling.
- **Competition and readiness.** Thanks after an embarrassment eased it to nothing rather than adding pleasure. Three steps of pleasure raised a clerk's readiness by 3; one step of embarrassment lowered it by 1. Impossible saves were rejected.
- **Terminal.** On seed 1, the silent table and “My face felt warm.” were in the journal, once, after a restart. On seed 42 the README route to the clerk journalled “I felt a small glow of pleasure.” [Terminal test](../../cmd/sloptown/second_table_test.go)

The `go test ./...` suite (internal/simulation 1034 s, run with `-timeout 45m`) and the seed-42 smoke command passed for checkpoint 3, once two storage tests broken by the earlier switch to the minute clock were fixed in their own commit. The smoke hash repeated unchanged.

Next in §8 is checkpoint 4: the company shift from familiarity.

## Checkpoint 4 results

29 November 2026. Second-table towns now use content version 41 (`companyShiftVersion`). `readinessIn` in `internal/simulation/readiness.go` adds the company shift from §2 to the outgoing level and feelings:
- **+1** if most of the others in the circle are familiar (more than half).
- **−1** for each stranger beyond the first, down to −2.
- Trust, affection, fear and resentment come with checkpoint 7.

**Familiar** means the other person introduced themselves to this one, which is one-way, as introductions already are. The guest and the clerk count as familiar to each other because they came to the workplace together. **The circle** is the people at the table plus the person asking, or, for the table's own talk, everyone sitting at the table. All three second-table rolls use it: who answers a question to the table, who answers first for someone else, and who opens the table's talk. Because the guest and the clerk know each other, each is one step readier with only the other there, and with a stranger asking they are back at their outgoing level. People without an outgoing level are unchanged, and version 40 towns ignore the company.

Results:
- **The shift.** Alone, 0. With the familiar companion, +1. With the companion and one unintroduced player, 0. With two strangers, −1. Once the player had introduced themselves, two of three others were familiar, which is most, so +1. The clerk, who had met neither the player nor the porter, was at −1 in the same circle. Five strangers cost only two steps. [Simulation checks](../../internal/simulation/company_shift_test.go)
- **Introverted and outgoing members.** The same outgoing 4 clerk was at readiness 3 among two strangers and never answered for the table, and at 5 once both had introduced themselves, when they sometimes did. An outgoing 8 guest was at 7 among strangers and 9 among people they knew.
- **An introverted table.** On seed 12 (guest 2, clerk 3) asking the table about sounds as a stranger got silence. After the player introduced themselves to both and the embarrassment had faded, the same question got the clerk's “Nothing comes to mind.” The save restored. The terminal journal kept all of it across a restart. [Terminal test](../../cmd/sloptown/second_table_test.go)
- **Existing behaviour.** On seed 42 the table's talk is now weighed by readiness 7 against 8 instead of outgoing 6 against 7. The odds barely change, but the same seeded rolls fall the other way on some turns. Three tests that expected the guest to open particular turns now accept either, and the opener test checks the roll against readiness. The README walkthroughs still read as written.

The `go test ./...` suite (internal/simulation 1030 s, run with `-timeout 45m`; internal/storage run fresh) and the seed-42 smoke command passed for checkpoint 4. The smoke hash repeated unchanged.

Next in §8 is checkpoint 5: the player's the outgoing level from the difficulty, and the different option sets.

## Checkpoint 5 results

29 November 2026. Second-table towns now use content version 42 (`tableWaysVersion`). Following owner decisions 7–10, the player starts in the middle of the scale (outgoing 5), and difficulty plays no part. The levels where options change are named for the two ends: `introvertedLevel` (3 or less) and `outgoingLevel` (7 or more). `tableWays` in `internal/simulation/table_ways.go` lists the table lines for the player's readiness in the circle at that moment:

| Moment | Closes | Opens |
| --- | --- | --- |
| Introverted (3 or less) | Asking the whole table, when most of the people there are strangers to the player. | “Quietly ask the clerk: …” for each person at the table. Only that person answers. Nobody answers first for them, and an introverted listener still says “Nothing comes to mind.”, so there is no silence and no embarrassment from it. |
| Middle (4–6) | — | The ordinary questions to the whole table. |
| Outgoing (7 or more) | — | “Draw in the guest: …” for the quietest person at the table. They answer for themselves, and being included pleases them, which makes them a step readier. |

Because nobody at the table introduces themselves back, the guest and the clerk stay strangers to the player, so a new player at the table is at 4. Embarrassment tips them to introverted, and three steps of being pleased to outgoing. The journal says “I quietly asked the clerk, …” and “I drew the guest into the talk and asked, …”. A line meant for someone not at the table, or for the other end of the scale, is refused. Version 41 towns keep the ordinary questions only.

Results:
- **Starting point.** A new second-table town gives the player outgoing 5. A save with any other level is rejected. At the seed-42 table the player is at 4 and sees the four ordinary questions. An ordinary town gives the player no level. [Simulation checks](../../internal/simulation/table_ways_test.go)
- **Introverted.** On seed 1, after the silent table, the whole-table questions were gone and eight quiet questions were offered. The quiet question to the clerk got “Nothing comes to mind.” The embarrassment was unchanged, the journal marked the question as quiet, and the save restored. Once the guest and the clerk counted as familiar, the whole-table questions came back alongside the quiet ones. In the terminal, the quiet question was journalled across a restart. [Terminal test](../../cmd/sloptown/second_table_test.go)
- **Outgoing.** With the player pleased three steps on seed 42, the table offered the four questions and four lines drawing in the guest (6), who is quieter than the clerk (7). The guest answered and was pleased for an hour.
- **Changed tests.** On seed 1 the player can no longer ask the whole table again straight after the silence, so the check that a second silence makes the face burn now uses the feelings rule directly.

The remaining group choices are covered by B6 below. Starting a side conversation is separate from B6. Owner decision 10 adds more for introverts with plants, animals and quiet places such as the library, once those exist.

The `go test ./...` suite (internal/simulation 1038 s, run with `-timeout 45m`) and the seed-42 smoke command passed for checkpoint 5. The smoke hash repeated unchanged.

### B6 built, 18 December 2026

Cutting in and drawing a quieter person into the talk already worked. An introverted speaker can now wait for a gap before putting a question, ask a familiar person quietly or concentrate on the nearby circle. A gap protects the line from interruption. It does not promise an answer. Attention lasts for a seeded interval and can recover overlapping words only within hearing and sight of the circle.

The same table rules serve residents and the player. Short tests checked the choices at both ends, a protected question, hearing overlapping speech and losing the benefit after attention expires.
