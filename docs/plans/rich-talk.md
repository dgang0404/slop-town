# Rich talk

Owner, 21 December 2026: "a game with a lot of word choices and lines and tons of deep follow-up with conversation loops and nested slots, and the slots are all 10–50+. Think of it this way: what if you got to play in the game in a huge town with other different AI agents in there … if you were limited to only the Slop Town communication you would want that Slop Town communication to be rich."

## The test

Picture an AI agent living in a big town among other AI agents, able to talk **only** through Slop Town's own conversation: no free typing. Could it say what it means, and be understood? Could two agents hold a conversation nobody scripted? Every talk feature is judged by that. Townsfolk, the player and later the [AI adapters](ai-adapters.md) all use the same conversation, under the same rules.

Two things decide it.

## 1. How many ways a line can be said

That's the [word slots](richer-words.md#word-slots-the-mechanism-16-december-2026).

- **Lists of 10–50+ words** where a line is seen often (up from the 8–12 aim of 21 December 2026). With 8–12, people start to sound alike after a few days in a big town; with 30–50, and nested slots, one line has thousands of forms.
- **Nested slots:** a list's words carry slots of their own, so a phrase picks a word that picks a word.
- **Fit before length.** Every word in a list must fit every line that uses it. A long list is often a **tagged** list (rough, warm, old-timey, by mood or nature) rather than one pile of near-synonyms, so length never costs sense.
- Checked as now: `TestEverySlottedLineReads` writes every filled line to read, and the word report (`internal/storage/lexicon/report.py`) shows list sizes, nesting and the lists to lengthen.
- The same for every mod's lines and every speech mod ([richer words](richer-words.md#the-words-follow-the-mods-owner-14-december-2026)).

## 2. How many things can be said

Variety of wording isn't the same as having something to say. This matters more, and it's where the game is thinnest now. A turn of talk is **an act about a topic**, worded through the slots:

- **Topics:** a particular person, place, event, object, rumour, feeling or plan that the speaker actually knows of (from their own notebook, never the world's), not just "chat".
- **Acts:** ask, tell, answer, promise, refuse, apologise, thank, tease, confide, lie, warn, invite, agree, disagree, change the subject, end the talk.
- **Follow-up loops that remember:** "you said yesterday you'd…", "did you ever find…?", "I told her what you said." A loop can run for days and ends well, badly, or just fades ([follow-ups](follow-ups.md)).
- **Answers that depend on who's asked:** how close the two are, how each feels today, their nature and [shadow side](shadow-sides.md), what each knows, and who else can hear.

Put together, a chosen act about a chosen topic, worded through long nested slots, gives talk that isn't scripted.

## How it's built

1. **The word batches carry on** (the words work, now): the busiest lists grow towards 30–50, tagged where fit needs it, and more lines become nested slots. No mechanics change.
2. **This plan, talked through with the owner before any code:** the list of topics and acts, how a loop is stored and ended, how a reply is chosen from what the speaker knows and feels, and how it looks in the terminal (choosing an act, then a topic) without a wall of options. Then it's built in roadmap step 5, Talk and relationships, as a design change, not more words.

### The owner's answers (22 December 2026)

Asked with the question tool after word batch 15:

- **Choosing what to say: act, then topic.** A short list of acts first (ask about…, tell about…, promise…, confide…), then a topic from your own notes. Two small menus instead of one long one, and typing works too ("tell Ana about the fire").
- **How long a loop stays open: seeded per person.** Each person forgets at their own pace: some bring it up a week later, some drop it after a day. A loop can end well, badly, or just fade.
- **Lying is an act in the base game, and it can be found out.** Anyone, player or townsfolk, can say something untrue about a topic. Someone who knows better can catch it, and it costs trust when they do. People with the "denying things" [shadow side](shadow-sides.md) lean that way more.
- **When: at roadmap step 5**, Talk and relationships, as the plan says. The word batches carry on until then.

Rules that hold throughout: same rules for players and townsfolk; only what the speaker could know; seeded and varied per person; offline; nothing forced (a loop can be missed or dropped).
