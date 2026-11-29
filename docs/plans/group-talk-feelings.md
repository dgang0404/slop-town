# Group talk — confidence, feelings and relationships (design draft)

Status: draft for the owner, 29 November 2026. No code until the open questions at the end are settled. This draft builds on the Phase 7 notes “Shyness and confidence in a group”, “Paying attention” and “Emotional weight through the day” ([phase-7.md](phase-7.md)), and on master design §9.2–9.3 (personality, emotion, inertia), §10 (directional relationships), §13.1 (personality levels) and §14.8 (intent and tone). [Master design](../design/Slop_Town_Master_Design_Revised_v7.docx)

## What exists today

| Piece | In the code now | Where |
| --- | --- | --- |
| Confidence | A hidden level from 1 to 10, drawn from the seed, for the guest and the clerk only. It ranks who answers a question to the table (checkpoint 38), and it sets the chance of answering first for someone else (40) and of opening the table's talk (41). | `internal/simulation/table_ask.go`, `second_table.go` |
| Feelings | Relief after resting while tired, which lasts 3 turns. A heavy answer (“At noon” for the baker) leaves the baker occupied for 4 turns. Neither one affects speaking. | `emotion.go`, `resident.go` |
| Relationships | Introductions only. They are one-way: the listener records who introduced themselves. | `notebook.go`, `relationship_test.go` |
| Player | No confidence, and no feelings except relief. The player always chooses what to say. | — |

So the chances added in checkpoints 40 and 41 use personality alone. This draft describes how feelings and relationships join them.

## The idea in one paragraph

Each time a group moment comes up, everyone in that circle has a **readiness** to speak. Readiness starts from their confidence (personality, slow to change). It moves up or down with how they feel right now (emotion, with inertia). It also shifts with who else is in the circle (relationships, directional). The seeded rolls that already exist then use readiness instead of raw confidence. The player follows the same rules, with one difference: the player is never prevented from choosing a line. Instead, their readiness changes how the room receives what they say, and which extra group options appear.

## 1. The three layers

Master design §9.2 keeps these separate, and so does this draft.

- **Personality — confidence.** A level from 1 to 10. Residents draw it from the world seed. It changes slowly through experience (§13.1), never because of a single feeling.
- **Emotion — feelings.** These change from moment to moment. Each feeling has an intensity, triggers, decay, reinforcement and competition (§9.3). It lasts after the conversation ends, and some feelings last across days.
- **Relationship — how one person regards another.** It is directional: the clerk may trust the guest while the guest does not trust the clerk back. Group talk first needs familiarity, which exists already, and one warmth dimension (trust or affection, §10.1).

## 2. Readiness

    readiness = confidence + feeling shift + company shift     (kept between 1 and 10)

- **Feeling shift**, from −3 to +3: the sum of the person's current feelings, each scaled by intensity (table in §3).
- **Company shift**, from −2 to +2, taken from the people in the circle whom this person can see:
  - +1 if most of them are familiar to this person.
  - +1 more if someone there is trusted or liked.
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

A small subset of the §9.3 categories, chosen because group talk can trigger them. Intensity runs from 1 to 3. Decay is the number of town turns before the feeling drops one step. Placeholder numbers, to be tuned in playtests.

| Feeling | Shift per step | Typical trigger in a group | Decay (turns per step) | Inertia notes |
| --- | --- | --- | --- | --- |
| At ease | +1 | A trusted person joins. Several pleasant exchanges in a row. | 6 | It builds slowly and is reinforced by more of the same. |
| Pleased | +1 | Your answer was thanked or taken up. | 3 | It fades quickly. |
| Excited | +1 | Hearing news that matters to you. | 4 | It competes with nervous: the two cancel step for step. |
| Embarrassed | −1 | Speaking up and being ignored. Being corrected in front of the table. | 2 | It fades fastest (§9.3: “embarrassment fades fast”). Repeated triggers stack. |
| Nervous | −1 | Strangers at the table. Being asked by name in a large circle. | 4 | — |
| Irritated | −1 to yielding, +1 to interrupting | Being talked over. | 6 | It lingers (§9.3: “anger lingers”). It makes overlaps more likely rather than less. |
| Weighed down | −1 to readiness, and narrows attention | Heavy news (“At noon” for the baker). | 4 now | This is the existing `Occupied` state, renamed. It lasts across days only for serious news. |
| Relieved | 0 to readiness | Resting while tired (exists today). | 3 now | It eases nervous and embarrassed by one step when it starts. |

**Inertia rules**
- A feeling stays at its intensity until its decay time passes, then drops one step. It does not snap to zero when the conversation ends.
- The same trigger while the feeling is active adds a step, up to 3 (reinforcement).
- Opposite feelings cancel step for step (competition). For example, pleased cancels embarrassed.
- Each person has a seeded recovery pace (−1, 0 or +1 turn on every decay) so that “NPCs differ in recovery patterns” (§9.3).
- Feelings never change confidence by themselves (§13.1).
- Over many days, repeated experience can move confidence by one level. That would be a later checkpoint with diminishing returns.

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

- **Confidence.** The player starts with a level, like every resident. Difficulty decides whether there is a head start; that's master design question 9. It grows slowly through use and reflection (§13.1).
- **What the player always keeps.** Every line, question and action stays available whatever the player's readiness. A shy player can still interrupt.
- **What readiness changes for the player:**
  - Whether an interruption or a word to the whole table lands, or gets ignored.
  - Whether extra group options appear. With readiness 7 or more, “Answer for them” can appear when someone else is asked. With readiness 3 or less, “Say nothing and listen” is offered alongside the questions, and costs one turn.
  - How the room receives the player, which shows only through what the character can observe. For example, “The guest glanced at the clerk before answering,” or “Nobody seemed to hear you.”
- **The player's feelings** follow the same triggers and inertia as everyone else's. They appear in the journal and in narration as experience, never as a meter. For example, “My face felt warm,” “I felt more at ease with them by then,” or “I was still thinking about noon.”
- **Developer tools** show the numbers: confidence, every feeling with its intensity and turns left, the company shift, and each roll.

## 6. Who sees what

- **Residents' feelings show as expression** (§9.2): posture, glances, a quiet voice, looking away. The player sees these only when they can see the person, and the notebook records the observation, not the feeling. A missed glance stays missed.
- **Relationships** show only through behavior. Nobody announces a friendship (§10.3).
- **Nothing gives automatic progress feedback.** The journal may say “I spoke up more easily than yesterday” only if the character could plausibly notice it. Even that is optional narration.

## 7. Saving and replay

- **New saved state:** feelings with their intensities and turns left, each actor's recovery pace (from the seed), and the trust or warmth dimension per direction.
- **Content versions:** each new rule gets its own version, as before, so older saves replay unchanged.
- **Rolls:** they stay keyed by the seed, the person and the turn, so the same history always gives the same result.

## 8. Suggested checkpoint order (after the open questions are answered)

1. **Readiness from confidence and the existing feelings.** Weighed down and relieved feed readiness at the second table. Rules only; no new feelings yet.
2. **Embarrassed and pleased from group outcomes.** Speaking up and being ignored, or being thanked, plus decay and reinforcement.
3. **Company shift from familiarity.** Strangers and people who have introduced themselves. Seeded tests run the same table with a shy and a confident member, among strangers and among familiar people.
4. **The player's confidence and feelings.** Interruptions land or are ignored. The extra group options appear. Journal and narration wording.
5. **Talking over the table** (option 2 from 29 November), built on checkpoint 4.
6. **Trust or warmth as a relationship dimension**, and its effect on the company shift.
7. **Slow change of confidence** from repeated experience, across days.

Worker confidence (option 3) fits in at checkpoint 3, once the baker and porter can know each other both ways.

## Open questions for the owner

1. **Trait name.** Keep a separate “Confidence” level, or fold it into Courage or Charm (master design question 9)?
2. **First set of feelings.** Is the table in §3 the right first set? Should something be added, such as shy or flustered, or removed?
3. **How long feelings last.** Should decay be counted in town turns (as now) or in town time (minutes and hours)? Which feelings should last overnight?
4. **Player options.** Is it right that a shy or confident player gets extra options (“Say nothing and listen”, “Answer for them”) but never loses any?
5. **How the player notices their own feelings.** Only in the journal and narration, or also as a short line on the turn it happens (for example, “Your face feels warm.”)?
6. **Which relationship comes first.** After familiarity, should the first new dimension be trust or affection?
7. **The player's starting confidence.** Should it be seeded like a resident's, fixed at a middle value, or set by difficulty?
8. **Checkpoint order.** Is the order in §8 the right one, or should the player come earlier?
