# Shadow sides

Planned with the owner, 16 December 2026. Steps 1 to 6 built in roadmap step 4. Love and work read them more deeply in steps 5 and 6. From the [master design](../design/Slop_Town_Master_Design_Revised_v7.docx), section 40.

## What it's for (owner, 16 December 2026)

Shadow sides should make the town feel real, and make work and love interesting, so a player doesn't learn the seed's patterns quickly and get bored. There's some predictability, as with real people, but it should feel random, because it's abstract and layered. Players never see stats, so a shadow side only counts if it shows in what people say and do. Nothing is added that a player can't feel.

## What a shadow side is

Everyone has seven graded leanings, from none to strong, picked by the seed. They're the master design's seven patterns. **The names are for developers only.** Players never see them, and no townsperson is ever labelled with one, because they're tendencies, not diagnoses.

| Pattern | The lean | Shows at work | Shows in love |
| --- | --- | --- | --- |
| The Narcissist | wants to be admired; takes criticism badly | claims a good batch was theirs; sulks when a coworker is praised | falls fast for whoever admires them; cools when ignored |
| The Victim | sees themself as hard done by; looks to be rescued | blames the flour, the bench, the porter for a bad batch; asks for help more | leans on a partner; tells hard-luck stories that wear the partner down |
| The Controller | manages people and plans to feel safe | tells coworkers how to do their job; minds changes to the routine | wants to know where a partner went; picks the partner's outings |
| The Criticizer | finds fault; struggles to praise | complains about others' work; rarely says "well done" | hard to please; a partner's mood drops after time together |
| The Splitter | people are all good or all bad | a coworker is wonderful until one slip, then hopeless | idealises a new love, then turns on them after one quarrel |
| The Drama Queen | feelings flare big and spread | a small mistake becomes a scene; tells everyone | quarrels loud, makes up loud; a row is news by evening |
| The Gaslighter | denies or bends what happened | "I never said I'd cover your shift" | "That quarrel never happened"; a partner's account and theirs differ |

## How it stays hard to predict

A shadow side is never a fixed behaviour. Five things keep it from being learnable:

1. **It wakes and sleeps with how someone is doing.** A lean shows mostly when its trigger is present: a bad mood, an unmet need, low focus, a slight, being criticised, jealousy, tiredness. Someone can be easy company for weeks, then a bad day brings out the Controller. The game already tracks all of these triggers.
2. **Every showing is a seeded roll,** so the same lean in the same mood sometimes shows and sometimes doesn't.
3. **Mixes, not types.** Each person has all seven at different strengths, on top of their five traits, their values and their mood. A warm Criticizer is gentler about it than a prickly one; a careful Controller is worse at work than in love.
4. **Some leans show only with some people.** The Controller is hardest on a partner and easiest on a shopkeeper. The Narcissist shows most in front of an audience. Who someone is with changes who they are.
5. **People change slowly.** A lean can soften when someone is called out kindly by a person they trust, or harden after a loss or a humiliation. That's slow, like the five traits' drift, so a person a player knows in spring can be different by autumn.

## How it's felt (never numbers)

Only through what already reaches the player:
- **What people say:** word choices lean by pattern (the Criticizer's "It'll do", the Victim's "Of course it rained on me"). These words come from the words push's slots, by pattern and mood, in the catalog so packs add their own.
- **Which choices they make:** complaints, telling others, asking for help, picking outings, accepting or refusing.
- **How feelings move:** how big a flare is, how long it lasts, how much a quarrel moves trust, how fast someone forgives.
- **What others say about them:** townsfolk notice by their own perception, form beliefs and talk, in gossip and to someone's face in a quarrel ("She's lovely until you cross her", "You always have to be the centre of attention!"). A player can learn someone's shadow side from gossip before seeing it.
- **What the player sees in the journal:** two accounts that don't match, when a Gaslighter is involved.

## How people react to each other

Shadow sides meet the existing clashes and kinship ([inner life](inner-life.md), step 1). A Criticizer and a Narcissist clash badly; a Victim and a Controller can settle into a pairing that looks fine from outside. Townsfolk change how they treat someone after seeing their shadow side: they set limits, keep their distance, confront them, or put up with it. Those reactions are the town's response, not the game's.

## The player

The player has shadow sides too, by the same rules (the rule for players and townsfolk). Playing by hand, the talk menu sometimes offers a choice in the character's shadow side's voice, alongside the others, more often when the trigger is present. Playing by roll, the character leans that way on their own. Players aren't forced: they can always pick another choice.

## Hard limits

- **Consent always wins.** A shadow side can colour how someone flirts, sulks or asks; it never changes whether a no is heard. In the grown-up pack's scenes, a shadow side shapes the person, never the consent ([mods](mods.md)).
- **Never a diagnosis.** No clinical words in the game. The pattern names stay in the developer tools.
- **No cruelty for its own sake.** Shadow sides cause friction, hurt feelings and drama, the stuff of a real town. Violence stays with the law and combat rules.

## Packs

How common each lean is comes from data, so a pack can change it: a drama-heavy town, a hard-life town where people are harder on each other, or a gentle town where shadow sides are mild. Packs add words for each pattern to the catalog.

## Building it (in the words push, roadmap step 4)

Each piece has its own commit. The roadmap’s later decision puts the owner’s marked read at step 26 (step 25 until 21 December 2026).

1. **The seven leans,** seeded for everyone: most people have one or two noticeable, the rest low; a few are hard work and a few easy company (owner, 16 December 2026). The rates are data. The developer tools show each person's mix and why a lean showed ("criticizer · Ana → Ben: 6 in 10, mood low, yes").
2. **The triggers:** each lean's strength on a given moment comes from its base, the person's state and who they're with.
3. **The Criticizer and the Drama Queen in talk and feelings,** first, as they show easily: complaints, praise held back, flares that grow and get told around.
4. **The Narcissist, the Victim and the Controller at work,** through work outcomes, help asked and given, and the routine. Jobs (step 6) deepens this.
5. **The Splitter and the Gaslighter,** through trust swings and memories told differently.
6. **Drift and repair:** softening and hardening over time.
7. **Love life** (with relationships, roadmap step 5): all seven in courtship, dates, quarrels, making up and breaking up.

**Done when:** each of the seven shows in what people say and do, at work and in love; the owner has read the marked copies and agrees it feels real and not predictable; the developer tools show why each showing happened; the short tests pass.

## Questions for the owner

Asked 16 December 2026. The owner's answers:
- **How common:** most people have one or two noticeable shadow sides. Everyone has some friction; a few are hard work, a few easy company. Felt often, not overwhelming. Packs can make it milder or stronger.
- **The player:** sometimes the talk menu includes a line in the player's shadow side's voice, more often on a bad day. The player can always pick another.
- **Called out:** yes, townsfolk name each other's shadow sides in quarrels and in gossip ("You always have to be the centre of attention!", "She's lovely until you cross her"). That's how a player learns someone's shadow side without stats. Ordinary words only, never the pattern names.
- **When:** in the words push (roadmap step 4), which gives them their own words and comes after step 3's developer tools.


## Words push, 18 December 2026

The simulation draws a mix from the seed and the person’s ID, including later arrivals. The catalog supplies the distributions. [Pack authors can replace them](../content-packs.md#adjusting-the-seven-leanings). The save carries the rates and each person’s changes. `Town.ShadowProfile` gives the current mix and `Town.ShadowAt` weighs an encounter. Those readings and `Town.ToneReception` are available to step 5. They grant no permissions.

- Someone finding fault can withhold praise. A small setback can become a scene. How much the other person minds depends in part on their own need for admiration. Listeners can pick up an impression, challenge the speaker or talk to a third person. They have to have noticed, and privacy still matters.
- A maker can claim a good result or ask for help over a bad one. A person bent on managing things may welcome the request. Directions come up around work and close company. Job arrangements and lasting effects on a shift belong to step 6.
- Someone can put a familiar person on a pedestal or turn against them. A disputed question needs matching first-hand entries. Both versions can be read in the exchanges, and the first record stays intact.
- Embarrassment or loss can harden one leaning. A gentle reply from someone trusted can soften one. The changes are occasional and a step at a time.
- `profile` shows the mix. `why -event N` reads the speaker’s and listener’s reasons and draws from the event, including after a save. Marked sessions get a note. Ordinary dialogue has no scores or labels.

Checks included a choice through submission and restore, varied rolls under the same trigger, criticism, flares, work outcomes, conflicting accounts and repair. The turn test caught a menu that rolled for the previous minute. Live and saved menus now look at the same pending turn that resolves the action. The test for disputed accounts uses the ordinary notebook recorder so that the person asking and the person answering cannot be interchanged.

**Step 7 built with B8 on 18 December.** Intimate scenes belong to the separately distributed pack. The owner’s judgement on variety and tone waits for the marked read.

**A day in a saved village.** On seed 42, `sloptown run -days 1 -town village` finished 1,440 turns and recorded 3,505 events. Of 11 conversations, five used a chosen delivery and one showed a flare. At event 1669 a tired speaker said “Oh! I can’t take one more thing today.” The reply was “Don’t take it out on me.” The saved explanation gave tiredness, a chance of 3 in 50 and a roll of 0. The output of `why` was identical during play and after the day ended. The saved player’s `profile` showed all seven levels. The day-one notebook read succeeded. This is one observed example, too small a sample to judge long-term frequency.

**Replies, later the same day.** A reply now answers the remark it follows, and someone called out to their face owns it or denies it ([richer words](richer-words.md#a-second-pass-over-step-4-18-december-2026)).

### Shadow sides in relationships

Each of the seven can change the pull of an encounter, the reception of a flirt or date, how an outing goes, the pressure to quarrel or leave, and the chance of making peace. The attraction and friction checks use different qualities of the other person. Someone who likes to take charge might be drawn to a quieter person yet clash with their careful planning. The same trait can make leaving less likely. The simulation uses the leanings showing at that moment and how the listener takes the delivery. A quarrel can use the speaker’s own words for that leaning. The event carries the reading for the developer explanation.

`TestSevenLove` checks every leaning at each stage and checks that even a strong showing cannot cancel a refusal. The player’s reply remains their own. The owner’s marked read is still pending.
