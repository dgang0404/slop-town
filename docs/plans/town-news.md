# Town news

Owner request, 14 December 2026: "there should be town news like a newspaper of some kind." In the base game. Worked out in detail below ("The design in detail"). Not built yet.

## What it would be

- **A paper that fits the town.** The seed picks its name and its form from the setting: a weekly sheet in a village, a daily paper in a town, a notice board or a town crier where the era has no presses. A pack can add its own forms and names.
- **Made in the town, by its people.** A reporter (a job like any other, at the newsagent's or the print shop) learns what happened the way anyone does ([narration engine](narration-engine.md)): seeing it, or being told, by someone who saw it, or by someone who was told. The paper only prints what its people actually heard, so it can be late, partial, or wrong.
  - The print shop prints it, and it goes to the newsagent's in the bundle of newspapers, the supply chain that already exists ([supply chains](supply-chains.md)). If the bundle doesn't come, there's no paper today, and people say so.
- **What's in it.** Only what's known in town and fit to print:
  - the weather;
  - arrests and court ([law and combat](law-and-combat.md));
  - deaths and funerals, where the town has death;
  - a late post or a missed delivery;
  - a cricket match or a kickabout;
  - shop prices and openings ([money](money.md));
  - a rare bug found ([bug collecting](bug-collecting.md));
  - the council's doings ([council and care](council-and-care.md));
  - notices of lost things and of things for sale;
  - letters to the editor.
  
  Each piece is written in seeded words from the word database ([richer words](richer-words.md)).
- **Reading it.** Buy it at the newsagent's for money, or read the copy at the café, the library or the pub. `read the paper` shows today's, a page at a time, with Up, Down and Enter. Old copies can be kept.
- **Talk.** Townsfolk read it too, by their nature, and talk about it: "Did you see in the paper…?" What they read becomes something they've been told, so news spreads the same way talk does. It also spreads mistakes.
- **The player and the townsfolk alike** can send a letter to the editor, put in a notice, or tell the reporter something. Anyone can take the reporter's job, the same as any job.

## The owner's answers (14 December 2026)

1. **A small daily paper, and a bigger Sunday paper.**
2. **Yes, it's informative** to townsfolk and players alike: it can tell of things the reader hasn't seen. Reading it is observing.
3. **Build it after the mystery mod is finished.**

## Questions for the owner (asked before the answers above)

1. ~~Daily or weekly?~~ Answered (14 December 2026): a small daily paper and a bigger Sunday paper.
2. ~~Should the paper ever print something the player hasn't seen yet?~~ Answered below: yes. It would be a way to learn of things happening across town, in big towns especially. It still holds to "only what the character observes", since reading it is observing.
3. ~~Where it goes in the order.~~ Answered (14 December 2026): after the mystery mod is finished.

## The owner's answers, continued (14 December 2026)

- **Things the player hasn't seen:** yes. It works like a normal paper: you can learn things from it. Reading it counts as observing.

## The look at a new town (owner, 19 December 2026)

The description shown before a game begins is thin: a few names, how those people identify, and some places. Rework it with the newspaper, when there is more about the town to draw on. It could read like a page of the town's paper: what the town is known for, what people are talking about, and who matters to whom. Say how someone identifies only where it belongs. Today "walking out with Kofi Shah, a trans man" doesn't make clear which of the two is meant.

## The design in detail (14 December 2026)

### What the code has now

- People already learn things by seeing, overhearing and being told: notebooks, accounts, hearsay with its source (`accounts.go`, `lies.go`).
- The bundle of newspapers is a supply chain to the newsagent's (`supply_chains.go`). Today it's only goods.
- Letters and the post exist (`write to NAME`, post rounds).

### The paper as data

| Table | Columns | What it holds |
| --- | --- | --- |
| `paper_form` | setting, size, kind, names | What the town's news is: a printed daily and Sunday paper, a weekly sheet in a village, a town crier or notice board where there's no press, the colony's bulletin screen. `names` is a list the seed picks from: the *Gazette*, the *Courier*, the *Echo*. |
| `paper_section` | id, order, sunday_only, heading_words | Sections: news, notices, the week ahead, letters, prices, sport, and on Sunday the longer pieces (a profile of a townsperson, the town's history, the season's gardens and bugs). |
| `news_kind` | kind, section, worth, words | What makes news, how much it's worth printing, and its headline and body patterns in seeded richer words. |

A pack adds news kinds for its own happenings: a weather pack's storm, a faith pack's festival.

### How news is gathered

- **The reporter** is a job at the paper's office (the print shop or newsagent's in smaller towns), with the reporter's own seeded nature. Anyone can take the job, player included. In a bigger town there are two or three reporters, plus an editor.
- **They learn things the way anyone does:**
  - their own sightings and what they overhear;
  - what people tell them, and people tell a reporter more readily if they're outgoing, if they want something known, or if it's a grievance;
  - the police station's desk, a little each day;
  - notices and letters handed in.
- **Each item they know** becomes a candidate with a worth:
  - news kind's base worth;
  - more if it's recent;
  - more if many people are talking;
  - less if it's only hearsay.
  
  Their nature shapes what they chase: a curious reporter digs, a kind one leaves the grieving alone.
- **They print what they believe.** Hearsay printed as fact can be wrong. A wrong story is printed, believed by some readers, and may be corrected in a later paper if someone complains.

### Making the paper

- **Each evening the editor picks** the best items for tomorrow's paper (a small daily of four to eight items) and the week's best for the bigger Sunday paper (with the longer pieces). Each item is written from its news kind's patterns, with the town's real names and places.
- **The mystery:**
  - the paper can report a death, a funeral, an arrest, a constable's questions;
  - never the culprit, unless someone has been taken;
  - it may print a rumour, which is just as likely to be wrong as any rumour;
  - it never solves the case, and it can mislead.
- **Printed overnight at the print shop,** then into the bundle for the newsagent's morning delivery by the supply chain. If the chain breaks, there's no paper that morning, people say so, and it's a story in tomorrow's.

### Reading it

- Buy it at the newsagent's, or read the copy at the café, library or pub.
- `read the paper` shows the front first: the paper's name, date and headlines as numbered lines. Choose one with Up/Down + Enter to read it.
- **Reading is observing.** What you read goes into your notebook as told by the paper, with the paper as the source, like any hearsay. It can tell you of things across town you didn't see. That's what it's for.
- **Old papers** can be kept, as things, and read again. A pile of them is a history of your time in town.

### What people do with it

- Townsfolk read it by habit and nature (some every day, some only on Sunday, some never), and take what they read as told by the paper.
- They talk about it: "Did you see in the paper that…?" So news spreads, errors with it.
- **Being in the paper matters:**
  - a kind word lifts someone's mood;
  - a wrong one stings, and they may write in;
  - a person praised gets a little standing in town ([reputation](inner-life.md)).
- **Letters to the editor:** anyone can write one (`write to the paper: …`). The editor prints it if it's worth it, which is seeded and by its subject.
- **Notices:** lost and found, things for sale, a birthday. Paid, and printed in the next paper.
- **Telling the reporter:** something you tell them may appear. It's attributed to "a resident", unless you agree to be named.

### Steps

1. **The paper as data, and the reporter's job:**
   - news candidates from what the reporter knows, by worth;
   - the editor's evening pick;
   - the paper written with the town's names.
   - Test: a paper only contains things its reporter knew; hearsay can be printed wrongly; nobody's name appears in a story they weren't in.
2. **Printing and delivery** through the bundle chain.
   - Test: a broken chain means no paper and a story about it next day.
3. **Reading,** front page and items by menu, into the notebook as told by the paper.
   - Test: reading the paper is the only way the player learns a thing they didn't see (in a test town); a watcher who didn't read it doesn't know.
4. **Townsfolk read and talk;** being in the paper; corrections.
   - Test: news from the paper spreads in talk with its source; a wrong story can be corrected.
5. **The Sunday paper's longer pieces,** letters and notices.

**Order (owner, 14 December 2026):** after the mystery mod is finished.
