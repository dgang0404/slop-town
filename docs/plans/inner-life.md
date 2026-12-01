# Inner life: clashes, ways of talking, values, needs and goals

Status: planned 1 December 2026. The owner approved the direction and wants it built before the murder mystery's last steps. Nothing is built yet. Each step below gets its own tests, results here and a commit, as the stats did.

The idea is to give each person more reasons of their own: who they get on with, how they talk, what they care about, what they need from a day and what they hope for in life. Everything stays inside the rules that already hold:
- **The simulation decides.** These are rules in `internal/simulation`, worked out from the seed and the events, so replay stays exact.
- **Hidden.** The numbers stay hidden. Players see only what a character could notice: a face, a way of speaking, someone going out for a walk. Census and other developer tools show the numbers.
- **Same rules for everyone.** The player has traits, values and needs like anyone else.
- **Lists from packs.** The values, needs and life goals are lists, so a pack can add to them, change them or replace them, like the other lists ([content packs](../content-packs.md#lists)).
- **Nothing scripted.** No friendship, quarrel or goal is forced. People can miss each other, and goals can fail.
- **Mod boundaries.** Survival needs such as hunger, and anything else the [Phase 6 boundary](phase-6.md#base-game-food-and-community-realism-mods) leaves to mods, stay in mods.

## How it fits what we have

| Already built | What this plan adds |
| --- | --- |
| Five hidden traits, 1 to 10, with effects at 7 or more and 3 or less ([stats](stats.md)) | Clashes and kinship between people's traits; ways of talking that come from traits |
| Feelings (embarrassed, pleased, irritated, relief), mood and emotional endurance | One reaction rule that decides how people feel about anything they see happen |
| One-way affection and trust that fade | Affection that grows faster or slower with how well two people suit each other |
| Notebooks of firsthand facts | The feeling each memory carried, and a few memories that are kept |
| Fixed routines: everyone visits the bakery once a day | Needs that make people choose their own outings |
| One seeded request (the mirror) | Life goals, which make requests of their own |

## The steps

### 1. Clashes and kinship

Two people clash on a trait when one is at 7 or more and the other at 3 or less: a warm person and a prickly one, say. They share it when both are at the same end. When one person would warm to another, each clash slows it and each shared trait speeds it:
- two or more clashes: it takes two steps' worth to warm one step;
- two or more shared ends: an extra step, as for the Warm trait.

Trust is untouched: people can trust someone they don't take to. Family bonds keep their floor. The thresholds are placeholders to tune.

### 2. Ways of talking

Some conversation lines are open only to people of a certain nature, as “What's on your mind?” is to the thoughtful now and making up a rumor isn't to the prickly. A proposed first set:
- **Console** (Warm 7 or more): to someone whose face shows a bad feeling, which it eases a step.
- **Speak plainly** (Warm 3 or less): telling someone a true account they may not want to hear. A careful listener trusts it more.
- **Draw someone out** (Curious 7 or more): the listener tells two things they saw, not one.
- **Keep it short** (Outgoing 3 or less): ends a conversation without the listening cost to either.

Each line has its own effect, so a resident's nature shows in how they talk without being announced.

### 3. The reaction rule

Today each feeling has its own trigger. One rule would decide how a person reacts to something they saw or heard, from:
- what happened;
- their traits;
- their values (step 4);
- how they feel about the people involved.

First, the existing triggers move into it with no change in behaviour, which existing tests confirm. Then new reactions can be added, such as seeing a lie found out, being helped or hearing bad news. Faces show the feeling as now, and witnesses remember the face, not the feeling.

### 4. Values, and a town's culture

A list of things people care about: honesty, family, hard work, neighbourliness, tradition, privacy, craft and leisure to begin with. Each person holds each value from −3 to +3:
- **The town's culture.** A pack can set the town's culture: where its people lean on each value. The base game's town leans gently toward neighbourliness and hard work.
- **Households pass it on.** A household leans the way its town does, and children take their parents' values. The seed varies each person a little from that.
- **A few of their own.** Each grown-up holds up to two values well apart from their town's.
- **First effects.** An honest person minds a lie more and trusts the liar a step less again. Someone who values family warms to family faster. Someone who values privacy tells less to people they don't trust.

Values feed the reaction rule and, later, needs and goals.

### 5. Needs and focus

A list of needs, each with a weight for each person (none, 1, 2, 5 or 10) that comes from their traits and values: company, solitude, fresh air, work, a craft, learning, helping someone, family and taking it easy to begin with.
- **Filling and draining.** Meeting a need fills it, and it drains slowly on town time.
- **Focus.** Focus is how well someone's needs are met overall, weighted. It is separate from mood. It changes how well work goes, through the existing work outcomes.
- **Feelings.** A need left unmet for long lowers mood.
- **Choosing the day.** Townsfolk choose their outings by their most pressing need among what the town offers: the bakery for company, a walk down the street for fresh air, a visit to family or a neighbour. Today they visit the bakery once a day. Some outings can be cut short for work and some can't.
- **The player.** The player has needs too, and notices them as feelings, as with mood (“You feel restless.”), never as numbers.

### 6. Kept memories

A notebook entry keeps the feeling it carried and how strong it was. A person keeps their few strongest memories, about eight. When something stronger comes along, it pushes out the faintest. Talking about a kept memory brings its feeling back a little. Over a long time, kept memories nudge traits and values, alongside practice.

### 7. Life goals

Each grown-up has one life goal from a list, such as opening a shop of their own, marrying, mastering their trade, being trusted by the whole street or seeing a child grown. It colours their needs and the requests they make for help. A goal that comes true brings a strong good feeling and a kept memory. One that can't come true just stays unmet; nothing forces it.

### 8. Hardened by tragedy (mods with death only)

In a town made with the death theme, each death someone sees or hears of affects them a little less than the last.

### 9. History before day 1

Once the steps above give people enough reasons of their own, the seed can run the town forward a few years before the story begins. It would be a coarse run under the same rules, with marriages, moves, quarrels, favours and lies. Those events would be kept and marked as before the story. Relationships, values and kept memories would come from that history instead of being set directly, and the chronicle could tell the town's past. A history run without those reasons would only be a dull log, so this step comes last.

## Order with the murder mystery

1. Mystery step 6, accusing. It doesn't depend on this plan, and it makes the mystery playable from start to end.
2. Steps 1 to 5 of this plan.
3. Mystery steps 7 and 8: the example pack, and checking every seed can be solved. Needs change who is out in the evening, and the mystery's evidence depends on that, so the checking has to come after needs.
4. Steps 6 to 9 of this plan.

Two more ideas belong to the mystery plan: how convincing a lie is against how readily it is spotted, and making every seed solvable by drawing again from the seed. See [the murder mystery](murder-mystery.md#order).

## Questions for the owner

1. **The player's needs.** Proposed: the player has needs like everyone, noticed as feelings only. Or should the player be exempt?
2. **The first values.** Is honesty, family, hard work, neighbourliness, tradition, privacy, craft and leisure the right starting list?
3. **The bakery visit.** Proposed: needs replace the fixed daily bakery visit, with the bakery as the main place to meet people. Or keep the visit and add needs-driven outings on top?
4. **How much history.** For step 9: a few years, or a generation?
