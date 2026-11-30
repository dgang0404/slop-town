# Talk of the Town: a comparison

Status: a review, 30 November 2026, at the owner's request. Nothing here is built or decided. Each idea would need the owner's approval and its own plan before any code.

[Talk of the Town](https://github.com/james-owen-ryan/talktown) is an open-source research simulation in Python by James Owen Ryan (MIT licence, first published in 2016). It generates a small American town over about 140 years of simulated history, with families, businesses, homes, routines and relationships. It is known for characters who observe each other, tell each other what they know, misremember and lie, without a language model. This review reads its public source and compares it with Slop Town as it is today.

## What the public repository contains

The review read both branches of the repository: `master` (last commit 23 September 2024) and `story-sifting` (8 March 2021). It also searched the history of all 22 commits.

**The knowledge system isn't there.** Talk of the Town is best known for characters' beliefs about each other, backed by evidence that can be observed, told, overheard, made up, misremembered or forgotten. None of that code is in the public repository, and the history shows it was never committed there. Only traces remain:
- `person.all_belief_facets`, described as “Used to make batch calls to Facet.decay_strength()”.
- A comment in `face.py` about “a sister class in Belief.Facet”.
- A per-person memory ability in `mind.py`.

The knowledge mechanics are described in Ryan's papers instead, for example “Toward Characters Who Observe, Tell, Misremember, and Lie” (Ryan, Summerville, Mateas and Wardrip-Fruin, 2015). The section on them below summarizes those published ideas. It isn't checked against code, because there is none to check.

What the repository does have, in about 12,000 lines of Python 2:

| File | What it does |
| --- | --- |
| `simulation.py` | The main loop. Two timesteps a day (day and night). Each timestep is only simulated with some probability, and the next simulated one makes up for the skipped ones. |
| `person.py` | People: family, home, job, money, personality, face, routine, relationships, and a **salience** score for every other person. |
| `relationship.py` | One-way relationships with **charge** (liking or disliking) and **spark** (romantic attraction). They grow on each meeting and become a friendship or enmity past a threshold. Each also records when and where the two first and last met. |
| `routine.py` | Where each person goes on each timestep, and why: work, school, home, an errand or a visit. Unemployed people leave home with a chance based on personality. Visitors pick neighbours, friends or family. |
| `residence.py` | Houses and apartments. Whether a home's door is locked depends on who left it last and how anxious they are. |
| `whereabouts.py` | The true location and occasion of every person on every timestep, kept as a history. |
| `life_event.py` | Typed events: births, marriages, divorces, moves, hirings, lay-offs, deaths and more, each with an event number for ordering. |
| `drama.py`, `sifting_heuristic.py`, `interest_rater.py` | **Story sifting.** After the town is generated, scans for dramatic patterns and scores how interesting each character is. The patterns include unrequited love, love triangles, one-sided friendships, rivalries and misanthropes. |
| `face.py`, `artifact.py` | Inherited facial features and distinctive marks; artifacts such as gravestones with inscriptions. |

## How Slop Town already compares

Slop Town is a small, deterministic, replayable game. Talk of the Town is a large, generative research system. Many of their aims overlap, and Slop Town already does several things the public Talk of the Town code doesn't.

| Area | Talk of the Town (public code) | Slop Town today |
| --- | --- | --- |
| Subjective knowledge | Only described in papers. | Each person keeps a private notebook of what they saw, heard and were told (`notebook.go`). |
| Perception | Being in the same place counts as meeting. | Line of sight, sound reach around corners, fragments and murmurs, missed words, cover and dim light. |
| Passing information on | Papers only. | Reports, relays, accounts with tellings, checking with witnesses, rumors made up and passed on, corrections (`report.go`, `lies.go`, `correction.go`). |
| Lies and trust | Papers only. | Made-up rumors found out by asking the witness; trust and distrust; the witness reacts (`trust.go`, `witness_reacts.go`). |
| Liking | Continuous charge from personality compatibility, which grows with every meeting. | One-way affection in steps from specific acts: thanks, drawing in, hearing out. It fades without renewal. |
| Fading | Charge drifts toward zero between meetings. Spark's growth slows with each meeting. | Affection and trust fade a step at a time on timers (`fading.go`). |
| Feelings in the moment | Grief only. | Embarrassed, pleased and irritated, with readiness to speak (`group_feelings.go`, `readiness.go`). |
| Time and randomness | Python's global random generator. Worldgen skips most timesteps. | Every draw is seeded and recorded. Turns are replayable and checked by hash; saves are in SQLite. |
| Player | Not a game. A separate project built a game on it. | Same rules for the player and residents; the terminal shows only what the character could know. |
| Homes | Houses and apartments for every resident, with visits and locked doors. | The player's apartment on medium, on a floor plan of its own (`home.go`). |
| History before play | About 140 years generated by simulation. | Easy and medium start with a fixed list of who knows whom (`known_before.go`). |
| Developer tools | Story sifting finds drama. | `profile` and `notebook` show one person's hidden state. |

## Ideas worth considering

These are ordered by how well they fit what Slop Town already has and how small a first step could be.

### 1. Salience: who matters to whom

Every Talk of the Town person keeps a number for each other person, saying how much that person matters to them. It rises with each interaction and with relationship changes: acquaintance +0.5, neighbour +1.25, coworker +1.5, friend +2, enemy +2, close family +2, love interest +3, partner +5. Holding a senior job also makes someone more salient to everyone. In the papers, salience decides what a character notices about someone, how long they remember it, and whom they bring up in conversation.

Slop Town doesn't have this yet. Residents choose what to say by fixed priorities and seeded chances. A one-way salience score could steer those choices without new state elsewhere. It could come from affection, trust, distrust, being known before, how often two people talk, and being named in a rumor. A worker would then pass on news about someone who matters to the listener first, and notice and remember what salient people do.

### 2. Memories that weaken and change

From the papers: each belief has a strength that decays over time. Weak memories can be forgotten, or can **mutate**, as a detail drifts to a similar one (brown hair remembered as black, say). A character can also **confabulate**, filling a gap with a plausible guess they believe is true. Ryan's characters are honestly wrong as well as deliberately dishonest.

Slop Town's notebooks never fade. Everything wrong in town today is a deliberate lie. Honest mistakes would make checking with a witness more interesting, since even an honest witness might misremember. For example, a sighting retold after a long time could lose its time of day, or name the wrong person when two looked alike. This touches the core rules, so it would need owner decisions. Which details can change, and is a mistaken account a lie for trust?

### 3. Story sifting as a developer tool

`drama.py` scans the finished town for patterns. Unrequited love: A is drawn to B, but not B to A. A one-sided friendship: A counts B a friend, while B dislikes A. A rivalry is mutual dislike, and a misanthrope dislikes many people. `interest_rater.py` then scores how interesting each character is.

Slop Town has the raw material already: one-way affection, trust and distrust, rumors and who told them. A developer command such as `drama` could list one-sided liking, mutual distrust, people who have lied about each other, and the rumors still going round. That fits AGENTS.md's rule that world-wide diagnostics belong in developer tools. It also gives a quick way to check that seeded towns produce something worth playing.

### 4. Compatibility as a baseline

Talk of the Town works out each pair's compatibility once, from how similar their openness, extroversion and agreeableness are. Every meeting then moves liking by that amount, plus a little for the owner's extroversion and the other's agreeableness, so some pairs warm up and others sour just by spending time together. Dislike has its own threshold and becomes enmity.

Slop Town's affection only grows from specific pleasing acts and can't go below nothing. A small, seeded compatibility per pair could add a step of affection now and then for compatible people who keep meeting. It could also open the way to dislike, the open question of whether walking away from a complaint should cost affection. Slop Town has only confidence as a personality level today, so this would start small.

**Don't copy:** Talk of the Town's attraction and memory numbers differ by sex (“Men have slightly worse memory”). Ages and job levels also scale how much people can like each other. Those are modelling choices for a historical town, not rules Slop Town should take on.

### 5. Relationship history

Each Talk of the Town relationship records when and where the two first met, when and where they last met, and how many times they've talked. Slop Town's journal remembers introductions and the last sighting. Keeping the same three facts per one-way relationship would serve the people book, and residents could say “I haven't seen the porter in days”. It would also give salience and fading something to use: fading could start only after a while without meeting.

### 6. Visits and locked doors

In Talk of the Town people on a day off sometimes visit a neighbour's, friend's or relative's home. Whether a home's door is locked comes from one roll per timestep against an owner's anxiety (neuroticism): by day the last owner to leave, at night the most anxious owner. An empty, unowned home is always locked.

This lines up with the homes now being built. A resident could visit the player's apartment if they're friendly. On super hard the player lives in someone's basement, so that owner's comings and goings would matter. A home's door could be locked or unlocked by habit. Talk of the Town's own code notes the missing piece: visitors should phone first or be invited. Slop Town already has phones.

### 7. A history generated by simulation

Talk of the Town makes its town by simulating its past: about 140 years at two timesteps a day. Only some timesteps are fully simulated, and the next simulated one scales its effects to cover the ones skipped (`missing_days_to_account_for`). The result is a town where every relationship and memory has a cause.

Slop Town's history in town on easy and medium is a fixed list of who knows whom. A later version could run a short, seeded, fast past at town creation, before the player arrives, so the residents start with real memories of one another. Their notebooks, affection and trust would then come from that past, like the town in Talk of the Town. It would cost generation time and would need the same replay guarantees as play, so it is the largest idea here.

## What Slop Town should keep doing differently

- **Determinism.** Talk of the Town draws from Python's shared random generator, so a town can't be replayed or checked by hash. Slop Town's seeded draws, events and replay checks should stay as they are.
- **Perception first.** Talk of the Town treats everyone at the same place as interacting. Slop Town's sight and sound rules give missed encounters, overhearing and murmurs, which the master design asks for.
- **Same rules for the player.** Talk of the Town has no player in its core loop. Every idea above should apply to residents and the player alike.
- **No code reuse.** The code is Python 2 and built around the global random generator, so nothing would be copied, only ideas. The MIT licence would allow reuse with attribution in this GPL-3.0 project if that ever changed.

## Questions for the owner

1. Which of these ideas, if any, should get a plan of its own? The suggested order is salience, then the developer `drama` command, then visits to homes.
2. Should memories be allowed to fade and change (idea 2)? If so, should an honest mistake that's found out cost trust, as a lie does, or less, or nothing?
3. Should liking be able to go below nothing into dislike, through compatibility or through walking away (idea 4)?
