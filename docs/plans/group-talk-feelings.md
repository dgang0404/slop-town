# Group talk — confidence, feelings and relationships (design draft)

Status: draft, 29 November 2026. The owner answered most of the open questions the same day; see “Owner decisions” below. No code until the remaining questions are settled. This draft builds on the Phase 7 notes “Shyness and confidence in a group”, “Paying attention” and “Emotional weight through the day” ([phase-7.md](phase-7.md)), and on master design §9.2–9.3 (personality, emotion, inertia), §10 (directional relationships), §13.1 (personality levels) and §14.8 (intent and tone). [Master design](../design/Slop_Town_Master_Design_Revised_v7.docx)

## Owner decisions (29 November 2026)

1. **Confidence is its own trait,** separate from Courage and Charm. For example, a librarian can have plenty of charm and courage and still be very shy. Keeping the traits apart makes characters more varied. This settles master design question 9 for confidence. The other traits stay open.
2. **Feelings run on town time,** not turns. Some feelings stay, some fade quickly, and some take a long time to fade.
3. **Shy and confident players get different options, not more or fewer.** Being shy closes some options and opens others, and being confident does the same. This makes it fine to play shy. It replaces the earlier wording in phase 7 that levels “never take a choice away from the player”.
4. **A feeling announces itself on the turn it starts,** with a short line the character would notice, such as “Your face feels warm.” It also goes in the journal.
5. **Trust and affection are separate stats,** and each one is directional.
6. **The player's starting confidence comes from the difficulty.** A shy start makes the opening harder, for example introducing yourself. Every level, confidence included, then rises through use, as in a use-based experience system. Doing things that involve a trait slowly raises it (master design §13.1: “Levels grow by use and reflection, with diminishing returns”).

## What exists today

| Piece | In the code now | Where |
| --- | --- | --- |
| Confidence | A hidden level from 1 to 10, drawn from the seed, for the guest and the clerk only. It ranks who answers a question to the table (checkpoint 38), and it sets the chance of answering first for someone else (40) and of opening the table's talk (41). | `internal/simulation/table_ask.go`, `second_table.go` |
| Feelings | Relief after resting while tired, which lasts 3 turns. A heavy answer (“At noon” for the baker) leaves the baker occupied for 4 turns. Neither one affects speaking. | `emotion.go`, `resident.go` |
| Relationships | Introductions only. They are one-way: the listener records who introduced themselves. | `notebook.go`, `relationship_test.go` |
| Player | No confidence, and no feelings except relief. The player always chooses what to say. | — |

So the chances added in checkpoints 40 and 41 use personality alone. This draft describes how feelings and relationships join them.

## The idea in one paragraph

Each time a group moment comes up, everyone in that circle has a **readiness** to speak. Readiness starts from their confidence (personality, slow to change). It moves up or down with how they feel right now (emotion, with inertia). It also shifts with who else is in the circle (relationships, directional). The seeded rolls that already exist then use readiness instead of raw confidence. The player follows the same rules. The rolls never choose for the player. Instead, the player's readiness changes how the room receives what they say, and which group options they see. A shy moment and a confident moment offer different options, not better or worse ones.

## 1. The three layers

Master design §9.2 keeps these separate, and so does this draft.

- **Personality — confidence.** A level from 1 to 10. Residents draw it from the world seed. It changes slowly through experience (§13.1), never because of a single feeling.
- **Emotion — feelings.** These change from moment to moment. Each feeling has an intensity, triggers, decay, reinforcement and competition (§9.3). It lasts after the conversation ends, and some feelings last across days.
- **Relationship — how one person regards another.** It is directional: the clerk may trust the guest while the guest does not trust the clerk back. Group talk uses familiarity, which exists already, plus two separate stats, trust and affection (§10.1). They can move independently: someone can like a person they don't trust, or trust a person they don't especially like.

## 2. Readiness

    readiness = confidence + feeling shift + company shift     (kept between 1 and 10)

- **Feeling shift**, from −3 to +3: the sum of the person's current feelings, each scaled by intensity (table in §3).
- **Company shift**, from −2 to +3, taken from the people in the circle whom this person can see:
  - +1 if most of them are familiar to this person.
  - +1 more if someone there is trusted, and +1 more if someone there is liked (trust and affection are separate stats).
  - −1 for each stranger beyond the first.
  - −2 if someone there is feared or resented.

This is how “a shy person may speak readily among friends” works: a confidence 3 clerk among two trusted friends reaches 5. And “a confident person may go quiet after a difficult exchange”: a confidence 8 guest who is embarrassed and weighed down drops to 5.

The existing rolls keep their shape and use readiness in place of confidence:

| Moment | Rule today (confidence) | Rule with readiness |
| --- | --- | --- |
| Question to the whole table | The most confident person who knows answers. A shy sole knower defers. | The same ranking, by readiness. A sole knower at 3 or below defers. |
| Answering first for someone else | Roll out of 10 below confidence. Never at 3 or below. | Roll out of 10 below readiness. Never at 3 or below. |
| Two people start at once | Roll weighted by the two confidences. | Roll weighted by the two readinesses. The one who loses yields, or the words overlap (see §4). |
| Nobody knows the answer | The most confident person says so. | The person with the highest readiness says so. Below 3, everyone stays quiet and the asker hears silence. |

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
| Weighed down | −1 to readiness, and narrows attention | Heavy news (“At noon” for the baker). | Medium for everyday worries. Serious news lasts days. | This is the existing `Occupied` state, renamed. |
| Relieved | 0 to readiness | Resting while tired (exists today). | Quick | Eases nervous and embarrassed by one step when it starts. |

Feelings that last much longer, such as grief or deep resentment, belong to §9.3 too. They stay until something changes them, and come in later checkpoints.

**Inertia rules**
- A feeling stays at its intensity until its fade time passes, then drops one step. It does not snap to zero when the conversation ends, and it carries over sleep and into the next day if it has not faded.
- The same trigger while the feeling is active adds a step, up to 3 (reinforcement).
- Opposite feelings cancel step for step (competition). For example, pleased cancels embarrassed.
- Each person has a seeded recovery pace, a little faster or slower than the table, so that “NPCs differ in recovery patterns” (§9.3).
- Feelings never change confidence by themselves (§13.1).

**Town time needs a finer clock.** Today one turn is one twenty-fourth of a day, so roughly an hour, and a single exchange costs as much time as a meal. Before feelings can fade over “under an hour” or “a few hours”, the town clock needs minutes, or turns that take different lengths of time. A spoken line might take a minute and a walk across town much longer. This is its own checkpoint, and it comes first (see §8).

## 4. Two people starting at once, and interruptions

When two people in the same circle start on the same turn, the roll weighted by readiness picks who keeps the floor. The other person then:

- **Yields** if their readiness is below the winner's. They feel nothing new; yielding is ordinary.
- **Talks over** if they are irritated, or their readiness is 8 or more. The words overlap. Listeners record “spoke at once, I missed what they said” (this already exists). Both speakers lose the line.
- **Being talked over** triggers irritated for a confident person (6 or more) and embarrassed for a shy one (3 or less). Nobody else gets a feeling.

**An interruption by the player** is always allowed. Whether it lands uses the same roll, the player's readiness against the current speaker's:
- If it lands, the player's line is heard and the speaker yields.
- If it doesn't, the line is lost in the overlap and the player may feel embarrassed.

## 5. The player

The same three layers apply to the player, and they are never shown as numbers.

- **Starting confidence comes from the difficulty.** A low start makes the opening harder: introducing yourself, speaking to a table of strangers and interrupting land less often. Master design question 9 still covers how big the head start or deficit is for each difficulty.
- **Levels grow by use.** Each time the player does something that relies on a trait, they gain a little experience in it. For confidence, that means introducing themselves, speaking to a table, answering for someone or interrupting. Enough experience raises the level by one. Success counts more than failure, failure still counts a little, and each level takes more experience than the last (diminishing returns, §13.1). Unused levels can fade slowly. Residents follow the same rule, so a shy resident who keeps being drawn into talk can become less shy over a season. There is no announcement when a level rises.
- **Different options, not more or fewer.** Readiness changes which group options appear. A shy moment closes some options and opens others, and so does a confident one. Example set, to be refined:

  | Readiness | Options that close | Options that open |
  | --- | --- | --- |
  | Shy (3 or less) | Interrupting. Answering for someone else. Opening a question to a whole table of strangers. | Listening closely, which helps catch words in a nearby circle. A quiet word to one person you know. Waiting for a gap, so the next line is never talked over. |
  | Middle (4–6) | — | The ordinary set: ask by name, ask the table, share, listen. |
  | Confident (7 or more) | Waiting quietly for a gap, because a confident moment tends to fill silences. Listening unnoticed. | Interrupting, which can land. Answering for someone else. Starting a side conversation. Drawing a quiet person in by name. |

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
2. **Feelings on town time.** Weighed down and relieved move onto the new clock, and readiness is computed from confidence plus feelings at the second table.
3. **Embarrassed and pleased from group outcomes.** Speaking up and being ignored, or being thanked, plus fading, reinforcement and the line on the turn the feeling starts.
4. **Company shift from familiarity.** Strangers and people who have introduced themselves. Seeded tests run the same table with a shy and a confident member, among strangers and among familiar people.
5. **The player's confidence from the difficulty, and the different option sets.** Interruptions land or are ignored.
6. **Talking over the table** (option 2 from 29 November), built on checkpoint 5.
7. **Trust and affection as separate stats,** and their effect on the company shift.
8. **Use-based growth** of confidence for the player and residents, across days.

Worker confidence (option 3) fits in at checkpoint 4, once the baker and porter can know each other both ways.

## Open questions for the owner

Settled on 29 November 2026: the trait name, town time, the player's options, the line when a feeling starts, trust and affection, and the starting confidence (see “Owner decisions”). Still open:

1. **First set of feelings.** §3 lists the feelings group talk would use first: at ease, pleased, excited, embarrassed, nervous, irritated, weighed down and relieved. The master design lists many more (happy, angry, sad, suspicious and so on), and they can't all be built at once. Is this the right starting list? Is there a feeling you would add, for example flustered or proud, or one you would leave for later?
2. **The finer clock.** Is it all right to make the town clock finer (minutes, with actions taking different lengths of time) before feelings move onto town time? It changes how long everything takes, so it needs your approval.
3. **Checkpoint order.** Is the order in §8 right, or should the player's part come earlier?
