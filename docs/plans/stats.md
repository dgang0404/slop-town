# Stats, personality and feelings

Status: recorded 30 November 2026 from the owner's decisions, with a proposal for how feelings tie in. Nothing here is built beyond what already exists: confidence (how outgoing someone is), trained endurance, the feelings embarrassed, pleased and irritated, and one-way affection and trust. Each new piece would get its own plan before any code.

## Owner decisions (30 November 2026)

1. **One set of stats for everything.** There are no separate combat stats. The stats a fight uses are the same ones the rest of the game uses, and every character needs them.
2. **Stats open actions.** Strength moves objects, because everything has weight; with enough strength, more actions become available. Intellect opens more conversation lines and other actions. Each stat should change what a character can do, not only how well they do it.
3. **Combat is involved but not a way to progress.** Fights can happen and use the same stats, but the game never offers repeated chances to fight as a way through it.
4. **Work needs a mix.** A baker needs strength, some intellect and good endurance. A librarian needs intellect, and some strength to move books and to walk to the library. A resident's job draws on, and trains, the stats it uses.
5. **Personality on a well-studied model, with our own names.** Personality uses the five-factor model (the “Big Five”) underneath, with names of Slop Town's own.
6. **Keep references generic.** The design documents don't name other games.

## What the master design already says

- **Practice, not points.** “Character development is primarily practice-based.” Attributes and skills grow through relevant actions, not an experience-point pool, for residents and the player alike.
- **Attributes and skills are different.** Attributes are broad capabilities: strength, endurance, coordination, perception, intelligence, and magical capacity and control. Skills are practised applications such as climbing or lifting.
- **Everything has weight (§20.1).** “Every physical object has a simulated mass.” Mass affects lifting, carrying, pushing, pulling and moving things through doors. Carrying capacity comes from the character's strength, endurance, coordination, size, fatigue and current load, not from an inventory slot count.
- **Combat and magic are exceptional.** A complete and satisfying route to a good ending must be possible without fighting or using magic.

## The stats

| Stat | What it opens or improves | Grows by |
| --- | --- | --- |
| Strength | Lifting, carrying and moving heavier things; pushing a stuck door; holding your own in a scuffle | Hauling, kneading, moving furniture |
| Endurance | How long before tiring; long shifts and long walks | Walking, working (already built) |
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
| Steady | Conscientiousness | Easygoing | Steady and careful |
| Warm | Agreeableness | Prickly | Warm |
| Nerves | Neuroticism | Calm | Easily rattled |

Confidence, as built, already is the Outgoing trait: the same 1 to 10 scale, introverted at 3 or less and outgoing at 7 or more. It would keep working as it does.

## Proposal: how feelings tie it together

A full emotional system in four layers, each moving at its own speed, all hidden and the same for residents and the player:

1. **Personality traits (slowest).** The five traits above. They barely move, but long experience can shift them a little; being drawn in often can make someone a touch more outgoing, as already planned.
2. **Mood (days).** A running balance of recent feelings: good, low or on edge. It colours what someone notices, how ready they are to talk, and whether they keep to their routine or take the afternoon off.
3. **Feelings (minutes to hours).** Short feelings with an intensity and a fade, like the embarrassed, pleased and irritated that exist now, joined later by others such as afraid, proud or sad.
4. **Relationships (weeks).** One-way affection and trust, as built, which grow from what people do and fade without renewal.

How the layers connect:
- **Traits set the feelings' strength.** High Nerves makes embarrassment and irritation start stronger and fade more slowly. A Warm character likes people sooner after being thanked. A Curious one learns faster from something new. A Steady one gains more from practice and keeps to routine.
- **Feelings shift stats for a while.** Irritation adds a little strength and takes some intellect; being pleased adds charm; tiredness takes strength and coordination. A drink in the grown-up mod would be one more such shift, with its small chance of going the other way.
- **Feelings feed mood, and mood feeds feelings.** Several good moments lift the mood; a low mood makes the next slight sting more.
- **Feelings move relationships.** As now: being heard out raises affection, a lie found out lowers trust.

This builds on what exists rather than replacing it. The first step would be the five traits, with Outgoing as today's confidence, and Nerves changing how strongly the existing feelings start and how fast they fade.

## Questions for the owner

1. Are the trait names right: Outgoing, Curious, Steady, Warm and Nerves?
2. Which stat should come first after endurance: strength, with object weights, or intellect, with more conversation lines?
3. Should the four-layer feelings proposal go ahead, starting with the five traits and Nerves?
