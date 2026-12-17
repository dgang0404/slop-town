# Inner life: clashes, ways of talking, values, needs and goals

Status: planned 1 December 2026. The owner approved the direction and answered the questions the same day (see “Owner decisions”). It comes before the murder mystery's last steps. All ten steps are built (see Results). Each step below gets its own tests, results here and a commit, as the stats did.

The idea is to give each person more reasons of their own: who they get on with, how they talk, what they care about, what they need from a day and what they hope for in life. Everything stays inside the rules that already hold:
- **The simulation decides.** These are rules in `internal/simulation`, worked out from the seed and the events, so replay stays exact.
- **Hidden.** The numbers stay hidden. Players see only what a character could notice: a face, a way of speaking, someone going out for a walk. Census and other developer tools show the numbers.
- **Same rules for everyone.** The player has traits, values and needs like anyone else.
- **Lists from packs.** The values, needs and life goals are lists, so a pack can add to them, change them or replace them, like the other lists ([content packs](../content-packs.md#lists)).
- **Nothing scripted.** No friendship, quarrel or goal is forced. People can miss each other, and goals can fail.
- **Mod boundaries.** Anything the [Phase 6 boundary](phase-6.md#base-game-food-and-community-realism-mods) leaves to mods stays in mods. Hunger was here too until the owner moved food, hunger and sleep into the base game on 9 December 2026 ([food and sleep](food-and-sleep.md)).

## How it fits what we have

| Already built | What this plan adds |
| --- | --- |
| Five hidden traits, 1 to 10, with effects at 7 or more and 3 or less ([stats](stats.md)) | Clashes and kinship between people's traits; ways of talking that come from traits |
| Feelings (embarrassed, pleased, irritated, relief), mood and emotional endurance | One reaction rule that decides how people feel about anything they see happen |
| One-way affection and trust that fade | Affection that grows faster or slower with how well two people suit each other |
| Notebooks of firsthand facts | The feeling each memory carried, and a few memories that are kept |
| Fixed routines: everyone visits the workplace once a day | Needs that make people choose their own outings |
| One seeded request (the mirror) | Life goals, which make requests of their own |

## The steps

### 1. ~~Clashes and kinship~~ (built 1 December 2026)

Two people clash on a trait when one is at 7 or more and the other at 3 or less: a warm person and a prickly one, say. They share it when both are at the same end. When one person would warm to another, clashes and shared ends are weighed against each other:
- clashes outnumbering shared ends by two or more (at odds): it takes two warm moments to warm one step;
- shared ends outnumbering clashes by two or more (kindred spirits): an extra step, as for the Warm trait.

Trust is untouched: people can trust someone they don't take to. Family bonds keep their floor. The thresholds are placeholders to tune.

### 2. ~~Ways of talking~~ (built 1 December 2026)

Some conversation lines are open only to people of a certain nature, as “What's on your mind?” is to the thoughtful now and making up a rumor isn't to the prickly. The first set:
- **Console** (Warm 7 or more): to someone whose face shows a bad feeling, which it eases a step.
- **Speak plainly** (Warm 3 or less): a prickly person's own accounts come out blunt. A careful listener trusts them for it.
- **Draw someone out** (Curious 7 or more): the listener tells two things they saw, not one.
- **Keep it short** (Outgoing 3 or less): ends a conversation without the listening cost to either.

Each line has its own effect, so a resident's nature shows in how they talk without being announced.

### 3. ~~The reaction rule~~ (built 1 December 2026)

Today each feeling has its own trigger. One rule would decide how a person reacts to something they saw or heard, from:
- what happened;
- their traits;
- their values (step 4);
- how they feel about the people involved.

First, the existing triggers move into it with no change in behaviour, which existing tests confirm. Then new reactions can be added, such as seeing a lie found out, being helped or hearing bad news. Faces show the feeling as now, and witnesses remember the face, not the feeling.

### 4. ~~Values, and a town's culture~~ (built 1 December 2026)

A list of things people care about: honesty, family, hard work, neighbourliness, tradition, privacy, craft and leisure to begin with. Each person holds each value from −3 to +3:
- **The town's culture.** A pack can set the town's culture: where its people lean on each value. The base game's town leans gently toward neighbourliness and hard work.
- **Households pass it on.** A household leans the way its town does, and children take their parents' values. The seed varies each person a little from that.
- **A few of their own.** Each grown-up holds up to two values well apart from their town's.
- **First effects.** An honest person minds a lie more and trusts the liar a step less again. Someone who values family warms to family faster. Someone who values privacy tells less to people they don't trust.

Values feed the reaction rule and, later, needs and goals.

### 5. ~~Needs and focus~~ (built 1 December 2026)

A list of needs, each with a weight for each person (none, 1, 2, 5 or 10) that comes from their traits and values: company, solitude, fresh air, work, a craft, learning, helping someone, family and taking it easy to begin with.
- **Filling and draining.** Meeting a need fills it, and it drains slowly on town time.
- **Focus.** Focus is how well someone's needs are met overall, weighted. It is separate from mood. It changes how well work goes, through the existing work outcomes.
- **Feelings.** A need left unmet for long lowers mood.
- **Choosing the day.** Townsfolk choose their outings by their most pressing need among what the town offers: the workplace for company, a walk down the street for fresh air, a visit to family or a neighbour. Today they visit the workplace once a day. Some outings can be cut short for work and some can't.
- **The player.** The player has needs too, and notices them as feelings, as with mood (“You feel restless.”), never as numbers.

### 6. ~~Kept memories~~ (built 1 December 2026)

A notebook entry keeps the feeling it carried and how strong it was. A person keeps their few strongest memories, about eight. When something stronger comes along, it pushes out the faintest. Talking about a kept memory brings its feeling back a little. Over a long time, kept memories nudge traits and values, alongside practice.

### 7. ~~Life goals and desires~~ (built 1 December 2026)

Each grown-up has one life goal from a list, such as opening a shop of their own, marrying, mastering their trade, being trusted by the whole street or seeing a child grown. It colours their needs and the requests they make for help. A goal that comes true brings a strong good feeling and a kept memory. One that can't come true just stays unmet; nothing forces it.

**The player too** (owner decision, 1 December 2026). The player has desires and a life goal from the seed, like anyone. They are felt, not shown: a pull toward something, told as a feeling (“You find yourself thinking about the empty shop on the corner.”). There is no checklist, marker or walkthrough. They guide the narrator, which shapes the telling of the player's days around them, taking story shapes from Shakespeare's plays, already the narrator's source, as patterns to follow. Because the goal, the town and the people all come from the seed, the way there is different every time, and the player can ignore the pull entirely.

### 8. ~~Hardened by tragedy (mods with death only)~~ (built 1 December 2026)

In a town made with the death theme, each death someone sees or hears of affects them a little less than the last.

### 9. ~~History before day 1~~ (built 1 December 2026)

Once the steps above give people enough reasons of their own, the seed can run the town forward before the story begins, for a number of years the seed also decides (owner decision, 1 December 2026). It would be a coarse run under the same rules, with marriages, moves, quarrels, favours and lies. Those events would be kept and marked as before the story. Relationships, values and kept memories would come from that history instead of being set directly, and the chronicle could tell the town's past. A history run without those reasons would only be a dull log, so this step comes last.

### 10. ~~A look at the town before you start~~ (built 1 December 2026)

The new-game screen would show a short preview of what the seed made: a few lines of the town's story and history, some of its people, and the player's own situation, all in the narrator's words and without hidden numbers. **Regenerate** draws a new seed and shows a new preview. From hard up there is no regenerating: the first town is the one you get (owner request, 1 December 2026). This belongs to the terminal, which asks the simulation for the preview, and it comes after the history (step 9), which gives the preview most of what it tells.

## Order with the murder mystery

1. Mystery step 6, accusing. It doesn't depend on this plan, and it makes the mystery playable from start to end.
2. Steps 1 to 5 of this plan.
3. Mystery steps 7 to 9: the example pack, lies told well and spotted, and checking every seed can be solved. Needs change who is out in the evening, and the mystery's evidence depends on that, so the checking has to come after needs.
4. Steps 6 to 10 of this plan.

The owner asked for steps 6 to 10 next, so they were built before the mystery's last steps, which come next. Those steps should be checked against the history (step 9), which changes who likes and trusts whom from day 1.

Two more ideas belong to the mystery plan: how convincing a lie is against how readily it is spotted, and making every seed solvable by drawing again from the seed. See [the murder mystery](murder-mystery.md#order).

## Results

### Step 1: clashes and kinship (1 December 2026)

- **The rule** (`kinship.go`). All five traits count: outgoing, curious, careful, warm and nerves. Kindred spirits warm an extra step at each warm moment, on top of the extra step a warm person gets. People at odds keep the first warm moment as a half step, and the second makes the step. The fit is mutual, but each person warms in their own moments, so affection stays one-way.
- **How common.** Over twenty seeded towns, about one pair of townsfolk in six is kindred and one in six at odds; the rest warm as before. The player starts in the middle of every trait, so they suit everyone alike until their nature grows to one end.
- **Untouched.** Trust, family bonds, fading and towns from before it.
- **Saved.** A half step is kept in the save (`HalfWarm`). A half step toward something that isn't a person, toward oneself, or in an older town is rejected.
- **Developer tool.** `profile` lists who someone is kindred with and at odds with.
- **Version 83.** Towns the player sizes are made at content version 83. The base game and the smoke hash are untouched.

Tests:
- **Simulation.** Two strangers sharing four ends warmed two steps at once, and the developer list named them. At odds, the first warm moment left a half step that survived a save, and the second made one step; trust didn't move. With a middling nature they warmed one step. A practice workplace from before warmed as before and rejected a half step. Three kinds of broken half step were rejected. [Simulation checks](../../internal/simulation/kinship_test.go)

The `go test ./...` suite (internal/simulation 134 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 2: ways of talking (1 December 2026)

- **Console** (`ways.go`). Someone warm (7 or more) can say “Don't be hard on yourself. It happens to everyone.” to someone whose embarrassment or irritation shows on their face. It eases embarrassment a step, or irritation if there's no embarrassment. The one consoled answers “Thank you. That helps.” and warms to them. It counts as a friendly line for charm practice. At the workplace table, a warm resident consoles the other this way when the other's feeling shows, after any complaint and before rumors.
- **Speak plainly.** A prickly person (Warm 3 or less) tells what they saw bluntly: “To be plain with you, I saw the porter sit down.” Prickly people never make anything up, so a careful listener (Careful 7 or more) trusts them a step each time they share an account of their own. The workers' own reports to each other read the same way.
- **Draw someone out.** Someone curious (7 or more) can ask “What else have you noticed?” The listener tells the next thing they saw after the one they'd tell first, or says “Nothing else comes to mind.”
- **Keep it short.** An introvert (outgoing 3 or less) can say “I won't keep you. Take care.” The answer is “You too.”, and it costs the listener none of their emotional endurance.
- **The player.** The player's nature starts in the middle, so these open to them only as it moves to an end. Today only outgoing grows by practice, so keeping it short is the one the player can reach in play. The others wait for nature to change over time (step 6, kept memories).
- **Version 84.** Towns the player sizes are made at content version 84. Older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Consoling: not offered with middling warmth or with nothing showing. A warm player consoled an embarrassed guest, which eased it a step and made the guest warm to them, and the town restored. At the table, a warm clerk consoled an embarrassed guest.
  - Drawing out: not offered with middling curiosity. The guest watched the player sit down twice, and asked first and then drawn out, told two different sightings.
  - Speaking plainly: a prickly player's account carried the plain words, a middling one's didn't, and only a careful listener trusted it.
  - Keeping it short: offered only to an introvert. It didn't wear on the guest, though an ordinary greeting did.
  - None of these appeared in a town from before them.

  [Simulation checks](../../internal/simulation/ways_test.go)

The `go test ./...` suite (internal/simulation 137 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 3: the reaction rule (1 December 2026)

- **One rule** (`react.go`). For each event, the rule says who feels what and how much. The feeling then goes through the same steps, fades and faces as before, and mood follows feelings as before.
- **Moved in unchanged.** Being embarrassed when nobody answers a question to the table or a cut-in, being pleased when thanked, and being pleased when drawn into the talk. The whole existing suite passed after the move with no test changed, so behaviour is the same. Being talked over and hearing complaints keep their own rules, which weigh everyone at the table. They can move in later.
- **New reactions**, from version 85:
  - **Being helped.** Someone given what they asked for is pleased, and their mood lifts with it.
  - **A lie found out.** Someone who asks a witness about a rumor and learns it was made up is irritated, unless they are easygoing. That includes the murder mystery's culprit's alibi.
  - **Bad news.** When a death in town is found, everyone alive feels it, even those asleep, who wake to it. Mood drops a step for most people, two steps for anyone who liked the person, and to the bottom for anyone who lived with them. Someone calm (Nerves 3 or less) who didn't like them takes it in their stride. A low mood makes people a step less ready to speak and makes slights sting longer, by the existing mood rules.
- **Version 85.** Towns the player sizes are made at content version 85. Older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Being helped: a gift that was asked for pleased its recipient, a plain gift didn't, and an older town didn't react.
  - A lie found out: the asker was irritated, but not when the witness confirmed it or when the asker was easygoing.
  - Bad news: in a mystery town where the victim lived with others, everyone who lived with them was low the morning after. Each person's reaction matched the rule for them, and the town restored.

  [Simulation checks](../../internal/simulation/react_test.go)

The `go test ./...` suite (internal/simulation 135 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 4: values, and a town's culture (1 December 2026)

- **The list** (`values.go`). `values` is a content list, so packs can add to it or change it. Each entry has a `lean` from −3 to +3, where the town's people lean on it. The base list is honesty, family, hard work, neighbourliness, tradition, privacy, craft and leisure, leaning +1 on hard work and neighbourliness. A pack sets a town's culture by changing leans.
- **Who holds what.** In a town the player sizes:
  - each household leans the way the town does, give or take a step from the seed;
  - children hold their household's values;
  - each grown-up varies from their household by a step at most, and holds up to two values of their own, three steps from the town's lean;
  - the workplace's four, who live outside the street's homes, start from the town's lean, and otherwise hold values like any grown-up;
  - the player starts with no leanings, as they start in the middle of every trait.
- **First effects**, for a value held at +2 or more:
  - **Honesty.** A lie found out costs the liar a step more of this person's trust. That holds whether they find it out by asking, by overhearing their name used, or by being set straight.
  - **Family.** They warm to their partner, and anyone they live with, a step faster.
  - **Privacy.** Asked what they've seen or heard, or about last night, they answer only people they know, and never anyone they distrust: “I'd rather keep that to myself.” Townsfolk all know each other. The player can be known by introducing themselves, or from the start on easy. This can make a mystery witness harder to reach, so the mystery's tuning (step 9) must allow for it.
  - Other values are kept for later rules: needs and life goals.
- **Developer tool.** `profile` shows someone's values: “Values: honesty -3, family -1, hard work +1, neighbourliness -2, craft +2 (from -3 to +3).”
- **Version 86.** Towns the player sizes are made at content version 86. Older towns, the base game and the smoke hash are untouched.
- **One test changed.** The check that a sized town leaves the four residents as they are in the practice workplace now leaves out their values, which they now hold like everyone.

Tests:
- **Simulation.**
  - Across ten towns, the player had no leanings and everyone else held values, children of one household held the same ones, and the town's lean showed: hard work above honesty, neighbourliness above tradition. The first town restored.
  - A pack that leaned the town to honesty +3 made at least seven in ten grown-ups lean honest. A lean of 4, braces and an empty name were rejected.
  - Honesty made a lie cost a step more. Valuing family warmed a partner one step more than not. A private person told a stranger nothing, told someone they knew, and told nobody they distrusted.
  - An unknown value, a zero, a +4, an empty set and values in an older town were rejected.

  [Simulation checks](../../internal/simulation/values_test.go)

The `go test ./...` suite (internal/simulation 136 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 5: needs and focus (1 December 2026)

- **The needs** (`needs.go`). This step starts with six, each weighted for each person at 0, 1, 2, 5 or 10:
  - **Company**, met by being with someone from beyond one's own family: in the same room, or within three squares on the street. Outgoing people weigh it 10, introverts 1, everyone else 5.
  - **Time to themselves**, alone at home. Introverts weigh it 10, outgoing people 0, everyone else 2.
  - **Fresh air**, out on the street. The curious weigh it 5, everyone else 2.
  - **Family**, met by being with their partner or anyone they live with, for those who have family. Valuing family weighs it 10, disliking it 1, otherwise 5.
  - **Taking it easy**, sitting down. Valuing leisure weighs it 10, otherwise 2.
  - **Work**, at their workplace, for those with a job, the workplace's workers included. Valuing hard work weighs it 10, otherwise 5.

  The plan's craft, learning and helping needs wait for something in town that meets them. Needs are kept in the simulation for now, not in a pack list, because each one comes with the rule for what meets it.
- **Met, and growing again.** Each minute, what someone is doing meets those needs, kept at most every half hour. A need presses by its weight times how long since it was last met.
- **Focus.** Focus weighs how well someone's needs are met. A need met within half a day counts fully, and one met within a day counts by half. At 80% or more someone is focused, and at 40% or less distracted. The worker's focus tips the day's batch a grade up or down.
- **Mood.** At 21:00, anyone with a strong need (weight 5 or more) unmet for a day drops a step in mood.
- **The player** notices their most pressing strong need after eight hours unmet, as a line about themselves: “You'd like some company.”, “You'd like some time to yourself.”, “You feel cooped up.”, “You miss your family.”, “You could do with a sit-down.” or “You feel at a loose end.” The player's nature starts in the middle, so company (5) is their only strong need until it changes.
- **Choosing the day.** At the time they mean to set off, townsfolk without a job choose by whatever presses most:
  - the workplace or a shop that's open, for company;
  - a walk to the far end of the street, for fresh air;
  - their partner's home, if they live apart, knocking to be let in, for family and company;
  - staying in, for time to themselves, or for family if someone else is home.

  Ties go to the workplace, where the town gathers, and then the seed breaks them. Workers go to work as before. In a test village, the outgoing went to the workplace, while introverts walked or visited a partner. Nobody is bound to the workplace any more, so some days a person isn't seen there at all.
- **Version 87.** Towns the player sizes are made at content version 87. Older towns, the base game and the smoke hash are untouched.
- **Two tests changed.** The checks that every townsperson visits the workplace each day, in a village and in a town with businesses, now check that everyone who chose the workplace or a shop went in, and everyone who went out came home.

Tests:
- **Simulation.**
  - Weights followed nature, family and jobs for every townsperson. The player needed company most, and had no family or work need.
  - Living alone at home met time to themselves but not fresh air. At the far end of the street beside the player, a townsperson met fresh air and company, and the town restored.
  - Focused with everything met, distracted with nothing met for days. A player without company for a day dropped a step in mood at 21:00 and saw “You'd like some company.”
  - Someone outgoing chose the workplace or a shop. An introvert short only of fresh air chose a walk.
  - An unknown need or feeling, an outing without its day, a negative time and needs in an older town were rejected.

  [Simulation checks](../../internal/simulation/needs_test.go)

The `go test ./...` suite (internal/simulation 142 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 6: kept memories (1 December 2026)

- **The feeling in the notebook** (`memories.go`). When someone reacts to something (the reaction rule, step 3), their notebook entry for that event keeps the feeling and its strength, from 1 to 10.
- **Strength.** A feeling's strength is its steps, plus a step if it's about family or someone they like. A death at home is felt at full strength.
- **Kept memories.** A feeling of strength 2 or more is kept as a memory. A memory holds what happened (a death, a lie found out, being helped, being drawn in), who it was about, the feeling and its strength. Each person keeps eight at most. Something stronger pushes out the faintest, the oldest of the faintest first; something only as strong is let go.
- **Talking brings it back.** Asked “What's been on your mind lately?”, someone with nothing pressing (no embarrassment, irritation, weariness or pleasure showing) tells their strongest memory in their own words, such as “I keep thinking about Alder Teacombe. I can't believe they're gone.” Its feeling comes back a step. Telling it isn't kept as a new memory.
- **Memories shape people.** A memory kept for a week nudges who they are, once:
  - grief raises Nerves a step;
  - being helped or drawn in raises Warm a step;
  - a lie found out raises how much they value honesty a step, if the town's list has honesty.
- **Faint news is let go.** In a seed-42 mystery village the victim lived alone and nobody had come to like them yet, so the news was a one-step feeling for everyone and nobody kept it; moods dropped as before. The threshold of 2 is a placeholder to tune with the mystery's last steps.
- **Developer tool.** `profile` lists someone's kept memories, with strength and whether they have settled.
- **Version 88.** Towns the player sizes are made at content version 88. Older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - A faint feeling marked its notebook entry but wasn't kept.
  - Eight memories filled the list. One as strong as the faintest was let go. A stronger one pushed out the oldest faintest.
  - The town's notebooks and entities stayed valid.
  - When a death was found, everyone's reaction was about the dead, and the family at home felt it at full strength.
  - Asked what was on their mind, someone told their strongest memory, a death, and their mood dropped a step without a new memory being kept. With irritation showing, they spoke of that instead.
  - After a week, three memories raised Nerves, Warm and honesty once each and no more. They showed as settled in the developer list, and the town restored.
  - An unknown kind or feeling, a strength out of range, a memory about nobody or of no event, nine memories and memories in an older town were rejected.

  [Simulation checks](../../internal/simulation/memories_test.go)

The `go test ./...` suite (internal/simulation 147 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 7: life goals and desires (1 December 2026)

- **The goals** (`goals.go`). Each grown-up, and the player, hopes for one thing in life. The seed draws it from the town's goals they haven't already reached, so nobody with a partner hopes to find one. Children don't have one yet. The base game's goals, each with the rule that makes it come true:
  - finding someone to love: they have a partner;
  - being well liked: three people like them;
  - being trusted by the whole street: every townsperson trusts them;
  - becoming learned: their intellect reaches 9.
- **A list from packs.** `goals` is a content list. A pack can add goals of its own, such as opening a shop. A goal the game has no rule for never comes true, and nothing forces any goal.
- **Needs.** While it's unmet, a goal raises the need it leans on to strong, or to 10 if it was already strong: company for love, liking and trust, and time alone for learning.
- **Talk.** Asked “What's been on your mind lately?”, someone with nothing pressing and no memory to tell speaks of their hope: “I'd like to be someone the whole street can trust.” So the player can learn what people want only by asking.
- **The player's pull.** On about one morning in three, the player's journal opens the day with a feeling under the Shakespeare line: “You find yourself wondering who, in this town, you might come to love.” There is no checklist, marker or hint of how to get there.
- **The narrator's story shape.** Each goal names the Shakespeare lines that suit its story. While the player's goal is unmet, the day's line comes from those on about half the days: love's course for love, the good deed's little candle for trust. When the goal comes true, the telling goes back to the whole list. Days already told keep their lines, because each day's shaping depends on whether the goal had come true by then.
- **Coming true.** It is an event, which the chronicle tells (“Bramble Oakhollow's hope comes true: becoming learned.”). It brings pleasure of three steps and a kept memory of strength 3 (step 6), told later as “I keep thinking about it: I've learned so much.”
- **Left for later.** Goals don't yet shape the requests people make; requests are still drawn from the town's wants.
- **Seed-42 village.** In a three-day run, the player and the worker hoped for love, and three townsfolk for learning, trust and being liked. Day 3 opened with “The course of true love never did run smooth.” and the pull toward love.
- **Developer tool.** `profile` shows someone's life goal, and whether it has come true.
- **Version 89.** Towns the player sizes are made at content version 89. Older towns, the base game and the smoke hash are untouched.
- **Two tests changed.** The check that the workplace's four residents are unchanged in a bigger town now leaves goals aside, as it does values. The need-weights check clears goals first.

Tests:
- **Simulation.**
  - Over ten towns, every grown-up and the player had a goal they hadn't reached, no child had one, every base goal turned up, and the town restored.
  - Hoping for love raised the player's need for company to 10; hoping to learn raised time alone to strong. A townsperson with nothing on their mind told their hope.
  - Intellect at 9 made “becoming learned” come true once, as an event. The event brought pleasure and a kept goal memory, which they then told, and the town restored.
  - Over thirty days, the player felt the pull on some mornings but not most. Nobody else's journal did. At least a third of the days' lines suited the goal. Once it came true, later days matched a town with no goal and earlier days kept their lines.
  - A pack's own goal was accepted and never came true. An unknown need, braces or a missing hope in a pack were rejected, as were an unknown goal, a meeting time without a goal, a negative time and a goal in an older town.

  [Simulation checks](../../internal/simulation/goals_test.go)

The `go test ./...` suite (internal/simulation 149 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 8: hardened by tragedy (1 December 2026)

- **The rule** (`hardened.go`). Only in a town a pack made with the death theme. Each death someone hears of hardens them a step, three at most, and a later death lowers their mood that many steps less than it would have (step 3's bad news). Someone who liked the dead person drops two steps at the first death, one at the second and none after. A death at home still takes them close to the bottom.
- **Everyone counts it.** Someone calm who didn't care for the person, and felt nothing, is still hardened by hearing of it. Their reaction is still made, at no steps, so it counts. A memory of it is kept only if it was felt (step 6).
- **A mystery has one death,** so in the mystery mod today hardening only shows if a pack adds more. The base game has no death, so nobody there is ever hardened, and a save that says otherwise is rejected.
- **Developer tool.** `profile` shows how many deaths have hardened someone.
- **Version 90.** Towns the player sizes are made at content version 90. Older towns, the base game and the smoke hash are untouched.
- **One test changed.** The bad-news check reckons the expected drop again after the death has been heard, so it now takes the hardening off, counts a calm person's reaction at no steps, and checks everyone was hardened once.

Tests:
- **Simulation.**
  - In a mystery town, someone who liked a person dropped 2, 1, 0 and 0 steps over four deaths, hardened three times, and the town restored. Hardening past three was rejected.
  - In a town without death, two deaths each lowered mood a step and hardened nobody, and hardening there was rejected.

  [Simulation checks](../../internal/simulation/hardened_test.go)

The `go test ./...` suite (internal/simulation 154 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 9: history before day 1 (1 December 2026)

- **The run** (`history.go`). Before the story, the seed runs a town the player sized forward a season at a time, for two to six years, also from the seed. A season is the story's seven days. Each season, about a third as many pairs as there are grown-up townsfolk meet, under the rules people live by in the story:
  - People at odds (step 1) quarrel. Each cools to the other a step and keeps the quarrel as a memory at strength 2.
  - Otherwise one helps the other. The other warms to them by the usual rule, with kinship, warmth and valuing family, and trusts them a step more.
  - About one meeting in four, someone who isn't prickly makes up a story instead and is found out. That costs them the listener's trust by the listener's values, as a lie does in the story (step 4).
- **How the town came to be.** Every household moves into its home in a season the seed picks, all by the last year before the story. Couples start walking out once both are in town, and married couples marry later. People meet only once both have moved in. Homes, couples and children are still set directly: the history tells how they came about rather than deciding them.
- **What comes from it.** Affection and trust beyond the family's starting bonds, a few distrusts, kept memories, and through those memories a nudge to who people are (step 6). Every memory from before the story has already settled. A falling-out leaves someone a step pricklier, which is new with this step. Being helped and a wedding make them warmer, and a lie found out makes them value honesty more. Life goals are drawn after the history, so nobody hopes for what the past already gave them.
- **Telling old memories.** A memory from before the story has a time but no event: its time is the season before day 1, counted back. Told when someone's asked what's on their mind (“I keep thinking of the day I married Wren Briarwell.”, “I keep thinking about the falling-out I had with Bramble Oakhollow.”), its feeling comes back like any other.
- **The chronicle** opens with “Before the story”, a line for each thing that happened, oldest first: “Two years before the story, in autumn: Wren Wickerby tells Wren Briarwell a story that isn't true, and is found out.” The player's journal doesn't show the past: the player is new in town.
- **Who's in it.** The townsfolk only. The player is new, and the workplace's four keep their own routines, which the checks of their sameness confirm.
- **A fix on the way.** Trust that rose from distrust back to nothing left a zero in the save, which the save then rejected. The past's favours after a lie found it. Trust back at nothing is now removed, as affection already was.
- **Fixed after the printouts (version 94).** Reading played towns ([printouts](../printouts/README.md)) showed couples' pasts that didn't fit their families: parents who started walking out after their children, and a married couple who courted after moving in together. From content version 94, the past fits the family:
  - a married couple who share a home court, then marry, before they move in together;
  - parents were married before the years the town recalls, so no courting or wedding is told for them;
  - a household is named after a grown-up member, not a child.

  Towns made at versions 91 to 93 keep their past. A test checks twenty towns, including couples who share a home and couples with children. [Simulation checks](../../internal/simulation/history_test.go)
- **Seed-42 village.** Eighteen things over four years: six households moving in, a couple starting to walk out, eight favours and three lies found out. No pair at odds happened to meet, so there were no quarrels.
- **Version 91.** Towns the player sizes are made at content version 91. Older towns, the base game and the smoke hash are untouched.
- **Four tests changed.** The family bonds check now treats the starting bonds as floors, since past favours may raise them. The chronicle checks, in the simulation and the terminal, expect the past first. The kept-memory check clears what someone keeps from the past before it starts.

Tests:
- **Simulation.**
  - Over ten towns, every town had a past and every kind of past event turned up. The years varied with the seed, and nobody married who isn't married. The player and the four were never in it, the same seed made the same past, and the town restored.
  - Townsfolk had warmed to people outside their family and kept settled memories from before the story. Someone married told the wedding when asked, and its pleasure came back.
  - Seasons before the story were named back from a spring start, and the chronicle's past had a line for each event.
  - An unknown kind, a season too long ago or after the start, events out of order, the player in the past, an empty history and a past memory in an older town were rejected.

  [Simulation checks](../../internal/simulation/history_test.go)

The `go test ./...` suite (internal/simulation 150 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 10: a look at the town before you start (1 December 2026)

- **The preview** (`preview.go`). The simulation describes what a seed made, in the narrator's words, with no hidden numbers:
  - the town's size, its street and its businesses;
  - three things from before the story (step 9), told in order: the most telling it has, weddings and quarrels before lies, courting, favours and moves;
  - three of its grown-up townsfolk, as the town knows them: their work, who they're married to or walking out with, and where they live;
  - the player's situation: new in town and known to nobody, with the pull of their life goal (step 7) as a feeling.

  A town the player didn't size has no preview.
- **The new-game screen** (`cmd/sloptown/preview.go`). Playing a new town the player sized (`-play -town …`, with no save yet at `-db`) first shows the preview with its seed.
  - Typing `regenerate` draws the next town and shows it. The next seed comes from the current one, so a run of regenerations is the same from the same start.
  - Any other command begins the game in the town shown last and is played as the first turn. Scripted games with no regenerate in them play as before, after the preview.
  - A save that already exists opens straight away.
- **From hard up there is no regenerating** (owner request, 1 December 2026). Kinda levels count. The preview says the town is the one you get, and the game begins; anything typed is played.
- **Seed-42 village.** The preview tells of the village of 10 on Honeysuckle Row with a bookshop and a greengrocer's. It gives a couple starting to walk out, a lie found out and a favour from the year before the story, then three townsfolk and the player's pull toward love. Regenerating once gave a village of 12 on Willowbank Street, with a wedding and a quarrel in its past.
- **No new content version.** The preview reads what the town already has, so the simulation's rules, older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.** The seed-42 village's preview had the town line, three lines from its past, three people and the player's pull. It held no hidden words, and the same seed gave the same preview. The next seed was fixed and different, and a town the player didn't size had none. [Simulation checks](../../internal/simulation/preview_test.go)
- **Terminal.**
  - `regenerate` showed a second town, and the game began on that town's street.
  - A save that exists opened without a preview, and a first command other than regenerate began the game and was played.
  - On kinda hard there was one preview and no offer to regenerate.
  - A workplace without a town had no preview.

  [Terminal checks](../../cmd/sloptown/preview_test.go)

The `go test ./...` suite (internal/simulation 151 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Story pull: couples forming (13 December 2026)

Finding someone to love still meant having a partner, and a partner was only ever set when the town was made. Two unattached adults can now grow close in play, the same way for the player and the townsfolk. It is a story pull, not a plot: nobody is paired off, and a missed chance is a missed chance.

- **Drawn to.** A hidden, one-way feeling, like liking and trust. It grows when two unattached grown-ups keep meeting: at a regular spot, on a friend-seeking trip, or on a hobby trip. Family does not count. Children do not. Someone already walking out or married does not. Nothing is said. Walking out is a choice once both are drawn enough; liking makes a yes more likely, but is not required. **Owner:** whether a yes should wait on liking as well. The placeholder is a crush from meetings, because on seed 7 the people someone grew close to were never the people they already liked.
- **Pace.** Each person has a seeded readiness. A careful person grows slower and more surely, and rarely toward someone who does not like them back. An easygoing person grows faster and sometimes misjudges. Someone hoping to find love grows more readily. Later steps take longer.
- **Walking out.** It is a choice. The player types `walk out with NAME`, in reach, in their own words if they add them. Townsfolk ask only when they are together and free, by need and nature, and the other person can say no. Both have to be drawn enough. A yes sets them as a couple who date and live apart, as couples at town-making do. A no is the end of that ask; they can still grow close later.
- **Drifting.** A couple who started walking out in play, and are not married, can drift apart if they stop meeting for a seeded while and the feeling has gone. Seeded couples and marriages are left as they are. **Owner:** whether marriages, moving in, or seeded couples splitting belong in play at all. This step does not do those.
- **What is seen.** Someone close enough sees two people walking out together. There are no numbers, meters or hints. A good reader of the town only notices the pair, not why.
- **Owner:** how drawn two people must be before either will ask, and how quickly a crush cools, are placeholders to tune. So is how long a new couple can go without meeting before they drift. Growing close currently starts from meetings, not from a liking bar.

Trust, fading and friendly-talk warmth are left alone. Regulars, seeking, and small talk each get one call into this rule. Daily cooling and townsfolk asking live in the outings loop, not in those files.

**Owner's answers, 15 December 2026:** a yes needs liking too, unless the attraction is strong enough alone; when someone asks depends on outgoing, charm and nature; a crush cools at a seeded pace. Flirting, dates, weddings, moving in and breaking up are planned in [relationships](relationships.md).

### Checks

A careful person grows close more slowly than an easygoing one, and neither grows nothing. The feeling is one-way. Asking someone who is not drawn is a no, not a pairing. Two people who say yes start walking out, live apart, and that save restores. Someone close enough sees them; the couple do not note themselves. The line has no numbers. A couple who started walking out in play, and have stopped meeting, can drift. A couple the seed made does not.

Measured on seed 7 (`TownTown`) over three weeks: six people hoped to find someone to love. Two of them, Nora Lopez and Mei Cohen, started walking out together on day 17. The other four were still hoping. Clerk and chef already liked someone they live or work with and grew no crush toward anyone free. A hopeful can arrive; most do not.

Vet passed. `go test -p 1 -timeout=45m` with `GOMAXPROCS=2 GOGC=350` for each package. The simulation package took about 40 minutes. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed every printout that has a `go run` command, from its original script. All eighteen matched. The talk-menu ask only appears once someone is drawn enough, so everyday talk is not renumbered.

The new `pattern` rows are `walk-out-ask`, `walk-out-yes`, `walk-out-no`, `walk-out-did`, `walk-out-seen`, `walk-out-journal`, `observed-walk-out`, `fail-walk-out` and `walk-out-command-note`, plus the `walk out` command hint. They were inserted into `words.sqlite3` in place. `world.go` stores the hidden closeness maps and the day a couple started walking out in play, and checks them on load. A player may be someone's partner. `outings.go` cools the feeling each day and lets townsfolk ask after football. Trust, fading and chat warmth were not changed.

## Owner decisions (1 December 2026)

1. **The player's needs and desires.** The player has needs, desires and a life goal like everyone, felt as feelings and pulls, never shown as numbers or a checklist. They guide the narrator (step 7).
2. **The first values.** Honesty, family, hard work, neighbourliness, tradition, privacy, craft and leisure are approved.
3. **The workplace visit.** The owner left it to the plan: “what needs done needs done”. Needs replace the fixed daily visit. The workplace meets several needs at once (company, taking it easy, bread), so most people still go most days, but because they want to, not by rule.
4. **How much history.** The seed decides it, like everything else.
5. **A preview with regenerate**, except from hard up (step 10).
