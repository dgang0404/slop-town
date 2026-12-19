# Mentors and explaining how things work

Owner request, 14 December 2026: "we need tutorials so npcs or players can explain how a job or task, card game, or sport works. Easy mode, there is always a default senpai person that can help if you want that; in hard mode you need a good relationship to have a mentor. If you are someone else's mentor you get a charm boost and it can increase your int." In the base game. Worked out in detail below ("The design in detail"). See [the step 6 results](#roadmap-step-6-implementation-and-checks).

## What it would be

- **Asking how something works.** Anyone can ask someone who knows: how a job is done (kneading, carrying a delivery, a shift at the counter), how a card game is played (euchre, bridge, poker), or how a sport goes (football, cricket, darts and the rest as they come).
  - The one who knows explains it in a few plain, seeded sentences, in their own voice.
  - What they say comes from the rules the game really uses, so it's never wrong. Someone who only half knows gives a half explanation.
  - It's a choice in talk, reachable with Up, Down and Enter, never a pop-up. The player is never stopped to be taught.
- **The same for townsfolk.** A townsperson new to a job, a game or a sport asks someone they know, and the two can be seen at it. Those nearby may overhear and learn a little too. Townsfolk can ask the player, who can explain if their character knows.
- **A mentor.** Someone who explains more than once becomes a mentor: they look out for their pupil, offer a tip when the pupil starts something they taught, and are glad to see them do well.
  - **Easy and medium:** there's always a default mentor, a friendly old hand the seed picks from the town, ready to help if the player wants it. They never push.
  - **Hard and up:** nobody is handed a mentor. Someone teaches you only if they like or trust you enough, and a prickly expert won't bother with a stranger.
- **What mentoring gives the mentor.** Teaching is good for the teacher:
  - a step of **charm** now and then, from the practice of putting things kindly;
  - **intellect** practice, since explaining a thing makes you understand it better. It counts toward the next level the way study does (`IntellectPractice`).
  
  Both come at a seeded pace for each person, and never past the top of the scale.
- **What it gives the pupil.** Skill comes a little faster at the thing they were taught. Nobody learns past what their teacher knows, as with the martial-arts master's lessons ([law and combat](law-and-combat.md)).

## Builds on

- Lessons and drilling, `train with NAME` ([law and combat](law-and-combat.md)): the same bar by nature and the same "not past the teacher".
- Hobbies and games ([hobbies and play](hobbies-and-play.md)), jobs ([supply chains](supply-chains.md)), and liking and trust.

## The owner's answer (14 December 2026)

**After all of Shakespeare's plays** ([narration engine](narration-engine.md)).

**Onboarding (owner, 15 December 2026).** The master design's onboarding for new players (26.1) is done through mentors, not a separate tutorial. On easy, the seed makes the default mentor strong: skilled and patient enough to show a new player how the game works (moving about, talking, work, the menus) as well as jobs and games. It's still a townsperson with their own life, offered and never forced.

## The design in detail (14 December 2026)

### Starting point before step 6

- `train with NAME` (`master.go`, `join_law.go`): a lesson from someone who knows fighting, accepted by their nature, never teaching past what they know. Mentoring generalises this.
- Hidden skills for kneading, the card games, the sports and the hobbies, each kept its own way. The [materials](materials.md) plan gathers them into one skill table and one rule (`skills.go`). Mentoring uses that.
- `IntellectPractice` and `CharmPractice` count sessions toward the next level of intellect and charm.

### How-to as data

Explanations come from the catalog, written once per subject and step, so they always match the rules the game really uses.

| Table | Columns | What it holds |
| --- | --- | --- |
| `how_to` | subject, step, depth, words | A subject is a skill from the skill table (euchre, kneading, the counter at the grocer's, cricket). `step` orders the explanation. `depth` is basic, finer or expert. `words` is a sentence with slots for the teacher's voice and the town's names. |
| `how_to_voice` | nature, opener, closer | How different natures explain: a warm "Here, let me show you", a prickly "Watch. Once." |

A pack's new game or craft adds its own `how_to` rows with its skill, so mentors can teach it with no new code.

### Asking and explaining

- **Asking:** in talk, "How does euchre work?" (or the job, the sport, the craft) appears as a choice when the listener has the skill. It's reachable with Up/Down + Enter, never a pop-up.
- **The explanation is what the teacher knows:**
  - their skill level sets the deepest `depth` they can reach, so someone who only half knows gives a half explanation;
  - each telling covers the next steps the pupil hasn't heard, two or three sentences at a time, so a long subject takes several conversations;
  - what's been explained is remembered by the pupil, like anything told, and is never repeated unless they ask again.
- **Whether they will:** by nature and relationship (liking, trust), the same bar as `train with`. A busy worker on shift says "Not now, come by after work."
- **Showing, not only telling:**
  - at the place where it's done (the bench, the table, the field), the teacher can show it;
  - a shown session counts as practice for the pupil, at a better rate than practising alone;
  - for the teacher, it's a session of the charm and intellect practice below.
- **Overhearing:** people within earshot hear the explanation as speech (overhearing rules), and someone with that skill at a lower level learns a little.

### Mentors

- **Someone becomes your mentor** after they've explained or shown you something three times (a seeded two to four), if they still like you.
- **A mentor:**
  - offers a tip when you start something they taught ("Lead your best trump first");
  - is glad when you do well, and says so;
  - notices when you haven't practised in a while, by their nature.
  
  It's a relationship like the others, remembered by both, and it can fade.
- **Easy and medium, the default mentor:**
  - at a new game the seed picks a friendly, skilled old hand, warm and patient by nature, who lives near the player;
  - they say hello early on and say they're glad to help;
  - they explain anything they know, and point you to someone who knows what they don't ("Ask Mei at the fishmonger's about the counter");
  - they never push: they help only when asked;
  - `mentor` reminds you who they are.
- **Hard and above:**
  - nobody is handed a mentor;
  - someone teaches you only when their liking or trust passes their own seeded bar;
  - a prickly expert won't bother with a stranger, and a warm one might;
  - the player has to earn it.
- **Townsfolk too:**
  - a young person starting a job asks someone at their place;
  - a newcomer at cards asks a regular;
  - two people seen at it in town are a sight others notice.
  - Townsfolk can ask the player, and the player can teach what their character knows.

### What it gives

- **The pupil:** practice at a better rate, never past the teacher's level.
- **The mentor:**
  - a charm practice session for each kind explanation, and an intellect practice session for each new step explained (explaining makes you understand);
  - each is seeded per person, and the scale's top is never passed;
  - and a little warmth toward the pupil when the pupil does well.

### Steps

1. **The skill table** from [materials](materials.md) step 4, if it isn't in yet. Mentoring needs one rule for skills.
2. **How-to data and asking:** explanations for euchre, kneading and one sport, by depth, in the teacher's voice.
   - Test: a half-skilled teacher stops at their depth; nothing is repeated; the steps match the game's real rules (each `how_to` row names the rule it explains, and a test checks every rule in the game has a row).
3. **Showing and practice rates,** for pupil and mentor.
   - Test: shown practice grows skill faster than solo, never past the teacher; the mentor's charm and intellect practice counts.
4. **Mentors,** the default mentor on easy and medium, earned on hard.
   - Test: on easy, every seed has a default mentor who meets the player early; on hard, a stranger declines and a friend agrees.
5. **Townsfolk ask and teach each other.**
   - Test: over a week, new workers ask colleagues, and the pairs are seen.

**Order (owner, 14 December 2026):** after all of Shakespeare's plays.

## Roadmap step 6 implementation and checks

1. Skills share a lookup and capped practice rule. Existing games keep their own progress. Trade skills and new subjects can use data in `rules.Skills`.
2. Ask in ordinary conversation. The catalog has steps for the six kinds of work, euchre, bridge, poker, football, cricket, darts and the easy introduction. The next sentences depend on what the pupil heard and what the speaker knows. Each step names the rule, depth and wording. A pack can supply a subject, stats and ordered steps with `Rule`, `Depth` and `Line`.
3. Showing requires the right equipment, table or field. A demonstration advances practice up to the teacher’s level. Teachers practise charm and intellect. A less experienced listener in earshot can learn too.
4. On easy and medium a familiar local offers help in the new-town preview. `mentor` recalls the offer. Easy also includes controls. On harder levels teaching depends on the relationship. Repeated lessons can lead to mentoring and that tie can fade. A mentor close enough to see the work may give a tip or praise.
5. Residents can ask a more experienced person at a station or table. Colleagues can explain in a quiet spell between customers. A request to the player can be answered or declined.

Checks cover the skill cap, lesson depth and recall, teaching practice, easy and medium guides, the harder relationship threshold, fading, both directions of a request and a job explanation through the normal conversation menu followed by save and restore.

The unmodified easy village on seed 42 had a hire and no completed lesson in the week observed. In a separate integration test the keepers were given experience and a warm nature. Residents then found work and taught one another within the week without scripted meetings. This checks that teaching can happen. Its frequency across towns is unmeasured. The guide’s first offer is in the preview. Meeting them in town follows the usual routines. The explanations use authored, rule-labelled catalog rows. The tests check wording, sequence and depth, with no automatic proof that every sentence still matches a changed game rule.

Build, vet and the short tests passed. No open test blocker.
