# Law and combat

The owner's direction of 10 December 2026, with their answers to the questions asked before building. It comes after [the big town](big-town.md) (the owner, 10 December 2026), since more than one officer comes when called and a town needs people enough for that, and ahead of sleep quality. It narrows the master design's combat section (12.6), its rule that combat and magic are rare and optional (section 28), and its rewind (section 37).

## What the owner asked for

- **The mystery needs no witness.** It doesn't have to be solved one way. Outcomes can differ, as long as every one of them is coherent. So nobody needs to be placed to see a fall at the far end of the street (the open item from version 253).
- **A town has a law of its own.** A guard, police or similar, which fits the town's history, culture, period and pack. The base game's present-day town has a constable. Packs can bring their own, such as a warden for hedge magic or something else for science fiction.
- **Combat is an option, even in the base game.** There's no quest to level up fighting, and no grinding. In the base game the law always wins easily.
- **Calling for help is part of the fight.** As soon as a fight starts, people do what ordinary people do: phone the law or raise the alarm.
- **Same rules for everyone.** The player and the townsfolk can fight, call for help and be taken away.

## The owner's answers

- **The law:** a constable who lives in town. They have a home and a routine like anyone, and are fetched or phoned when trouble starts.
- **Taken away:** time in the cells, longer for worse harm, then back into the story. Any experience earned while in the cell is kept.
- **Turning back time in the cell:**
  - The constable keeps a magical keepsake, a different one each time. It offers to turn time back to just before the bad deed.
  - If the player accepts, nobody remembers the deed, and anything learned since is lost, as if going back to an earlier save. The deed is still written in a note, which counts how many times time has been turned back.
  - The player can refuse, keep what they did and serve their time.
- **Getting good at fighting:**
  - A martial-arts master can be anyone the seed makes. They are an optional teacher to discover, bounded by their own time, willingness and relationship with the player, as in master design section 28.
  - Separately, a capable player can join the law as a job.
  - Either route makes the player stronger.
  - In the base game the player never beats the law. When the law is called, more than one officer comes, and the law is always stronger than the player. Getting the better of the law is for a mod.
  - A trained player can get away with a dubious act against townsfolk only by being both discreet and strong in a fight, so that the law never gets involved. Even then, they still want to avoid the law.
  - A player who joins the law and trains with the master can become the town's strongest enforcer of the law.
- **How a blow is settled:**
  - An attack roll from 1 to 20, against a defence drawn from coordination and perception.
  - Damage comes from strength.
  - Wounds are told as states (bruised, hurt, down), never as numbers, and they last after the fight. The numbers stay in the developer tools.

## Steps

Each step is its own content version, built and printed in order.

1. **The constable.**
   - Who: a seeded townsperson whose career is the town's law, drawn from a list a pack can replace. The base game's present-day list has the police constable.
   - Where: they live on the street like anyone and keep a routine, walking the street and keeping a lock-up.
   - Calling for help: anyone can phone them from a street phone, or raise the alarm by shouting.
2. **Rolls and wounds.**
   - An `attack` action open to anyone, settled by the rolls above.
   - Wound states that persist and heal with time.
   - Those nearby react by nature: they flee, call for help or step in.
   - Fights out of the player's sight use the same rules.
3. **The law comes.**
   - Called, the constable comes, ends the fight and takes the one who started it to the lock-up. In the base game they always win.
   - The time served follows the harm done.
   - The town remembers what happened, and it shapes how people feel about the offender.
4. **Turning back time in the cell.**
   - The keepsake, its offer and the note, built on a full-state restore of the town to just before the deed.
   - Refusing means serving the time.
   - This also starts the master design's rewind work (section 37).
5. **The mystery's outcomes with the law.**
   - Named rightly, the culprit is taken away.
   - Not named, the culprit may get away or give themselves up. Each outcome is coherent and none needs a witness.
6. **Getting good at fighting.**
   - The martial-arts master, an optional teacher.
   - Joining the law as a job for a capable player. Either route makes the player stronger.
   - Joining the law and training with the master makes the strongest enforcer in town.
   - Getting away with something means being discreet and strong enough that the law never hears of it. The law itself can't be beaten in the base game.

## Results

### Step 1, first part: the constable (version 262, 10 December 2026)

**What's built** (`internal/simulation/law.go`):
- **The law.** Every sized town has a station on its street. What the law is called comes from the catalog's new `law_office` table: the place, the job, the number that rings it, and its hours. The base game's one row is the police station, with police constables on 999, open 8:00 to 18:00. A pack's `laws` list replaces the catalog's. The hedge-magic pack brings a warden's lodge with its wardens on 777.
- **The officers.** The law picks its officers before the shops pick their keepers, so every town has one. There are two in a town, plus one for every hundred people. A small village has no more than one officer in four grown-ups, and always keeps one grown-up for a shop. Only a town with a single grown-up would have no law.
- **The station** is a business like any other, last on the list: it has a door and an address, you can go in during its hours, and its officers have careers ("the police constable at the police station"). Townsfolk don't call there for company, and the mystery never hides a weapon there.
- **The routine.** The constable who keeps the station minds its desk and phone all day. Any other officers work a seeded morning or afternoon shift, walking the streets from door to door: a new door every twenty minutes, on any street. An officer on the beat doesn't stop a wait by passing by, unless they're family or someone the player likes. A busy street already works that way.
- **Calling.** Everyone knows the station's number. `call 999` or `call the police station` from any phone rings the station's desk phone. If an officer is within reach of it, they answer: "Police station, Julia Achterberg speaking. What's the trouble?" With nothing to report yet, the player says it's nothing. Outside its hours it rings and rings.

**Why 8:00 to 18:00.** The station's hours first ran to 21:00, and the crime test failed: the mystery's crime happens between 19:00 and 21:00 with nobody near, and officers on patrol were always near. A village station keeping day hours leaves the evening to the mystery. How the law and the mystery meet is step 5.

**Tests.** `TestTheLaw` checks a village, a town and a large town: the law and its station, the officers and their careers, that the town validates, and that the number is known. In a large town over ten hours, the officers walk at least forty different squares of street, and the keeper at the desk answers 999 from the street phone. `TestModsStack` checks that the hedge-magic town's law is its wardens. Tests that counted every business now leave out the station. The whole suite passes, the 300-seed mystery check included, and the smoke hash holds.

**Printouts.** [The constable](../printouts/town-42-the-constable.md) was played live in a town on seed 42. The [base game](../printouts/town-42-base-game.md) was played again. In its village, Julia Achterberg, who kept the bookshop, is now the constable. Imani Kowalski keeps the bookshop instead, and Caspian Osei the greengrocer's in place of Luis Moreau, so the script talks with Caspian. The other printouts change too, every town now having a station; they'll be played again when old saves are dropped.

**Still to do:** the day's story leaves out a morning spent out and about.

### Step 1, second part: raising the alarm (version 263, 10 December 2026)

**What's built** (`internal/simulation/alarm.go`):
- **The shout.** Anyone can shout for help: the player types `shout for help`, `shout` or `raise the alarm`. Everyone within eight squares hears it, as they'd hear a knock, but a shout doesn't carry through a shut door or onto another floor. Those who hear it remember it and pass it on ("I heard someone shout for help.").
- **The officer comes.** An officer who hears the shout, on duty or not, drops what they're doing for up to half an hour and comes to where it came from.
  - If they're inside, they go out first.
  - If the shout came from a shop, they go in.
  - If it came from a home, they knock at its door and leave it at that.
  - Reaching whoever shouted, they ask "What's the trouble?" That stops a wait, like being spoken to.
- **Nothing to tell, for now.** There's nothing to fight yet, so whoever shouted has nothing to report, and the officer tells them not to shout for help for nothing. Step 3 gives them a fight to end.
- **The journal** writes the shout and the station calls in the player's words: "I shouted for help.", "I rang the police station. Julia Achterberg answered, and I told them it was nothing." It writes the officer's visit as a question asked of the player.

**Tests.** `TestShoutForHelp` puts the player beside an officer on the street at 9:20 and has them shout. The officer hears it, comes within half an hour and asks what the trouble is, and is then off the callout. The town validates and restores. The base-game and constable printouts replay unchanged. The full suite passed, and the seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Printout.** [Shouting for help](../printouts/town-42-shout-for-help.md), played live in the constable's town.

**Still to do:** townsfolk other than officers don't react to a shout yet: fleeing, calling for help or stepping in by their nature comes with fights, in step 2.

## Questions for later

- ~~What the law is called in each pack, and how many officers a village and a town have.~~ Answered (owner, 16 December 2026): each pack names its own law. The number of officers is seeded by population: a village 1 or 2, with help from a nearby station; a town 2 to 4; a large town 4 to 8; a city a station for each district. More than one comes when called (the owner, 10 December).
- ~~Whether a death in a fight can happen in the base game.~~ Answered (owner, 16 December 2026): in the base game nobody dies in a fight. Wounds stop at "down" and heal, as built. Death in a fight is for a pack (the brawler's pack, [mods](mods.md)).

### Step 2: rolls and wounds (version 264, 10 December 2026)

**What's built** (`internal/simulation/fight.go`):
- **The attack.** Anyone can attack anyone within reach: the player types `attack NAME`, `hit NAME` or `fight NAME`. The townsfolk use the same action and rules, whether the player sees it or not.
- **The roll.** The attacker rolls 1 to 20 and adds half their coordination. The defence is 8, plus a quarter of the other's coordination and perception together. A 20 always lands and hits twice as hard; a 1 always misses.
- **Wounds.**
  - A blow that lands does 1 wound, plus a quarter of the attacker's strength (less when hungry).
  - Wounds add up, to 8 at most. They're told as states, never numbers: bruised from 1, hurt from 3, down from 6.
  - Someone down can't get up, talk or be talked to. The player can only wait, rest, listen or shout. Nobody can attack someone who's down.
  - A wound heals a step every two hours. Nobody dies of it.
- **What people think.**
  - The one hit trusts the attacker two steps less, likes them two steps less, and is irritated.
  - Anyone who sees a blow land remembers it ("I saw X hit Y."), trusts the attacker a step less and likes them a step less.
  - The sighting is told on like any other, and whoever hears it likes the attacker less, unless they distrust the teller.
  - A missed swing isn't remembered, but it still sets people reacting.
- **Reactions by nature.** The one hit and everyone who saw it react, with a seeded nudge so no two people are alike:
  - **The one hit** hits back if they're as strong as the attacker or prickly.
  - **Someone who saw it** steps in if they care for the one hit and are as strong as the attacker, or if they're very strong and warm.
  - **The outgoing** shout for help.
  - **The rest** get away home.
  - **An officer who sees it** comes over, as to a shout.
  - Hitting back or stepping in goes on only while the attacker keeps striking. Once the attacker stops, the other stops too, a minute later at most.
  - The workplace's own staff keep their routine and don't react yet.
- **Heard.** A fight sounds like a scuffle, five squares off. A scuffle or a shout for help nearby stops a wait, as being hit does.
- **The officer's visit.** If there was a fight near where they were called, the one who called tells them about it. The officer says, "Leave it with me." Nothing more comes of it until step 3.
- **The journal** keeps blows in the player's words: "I hit X.", "I swung at X and missed.", "X hit me.", "X swung at me and missed."

**Tests.**
- `TestFight` has the player attack a townsperson until one of them goes down. Blows land, the townsperson hits back, and they then trust the player less. Someone down can't be struck again. A player who is down can't move, but can wait. Wounds heal a step after two hours. The town validates and restores.
- `TestFightSeen` checks that someone who sees a blow land remembers it and likes the attacker less, that the one hit reacts, and that the report reads "X hit Y".
- The base-game, constable and shout printouts replay unchanged.
- The full suite passed, and the seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Printout.** [A fight](../printouts/town-42-a-fight.md), played live in the constable's town.

**Still to do:** a way for the player to see their own wounds, and reactions from the workplace's own staff. Step 3 makes the officer end the fight and take away whoever started it.

### Step 3: the law comes (version 265, 10 December 2026)

**What's built** (`internal/simulation/arrest.go`):
- **Fetched.** An officer can learn of a fight three ways: seeing it, hearing a shout for help near it, or answering the station phone about it ("You tell them about the fight. “We're on our way.”"). Then every officer who's about is sent after whoever started it, so more than one comes.
- **Taken away.** The officers go after them for up to three hours, wherever they've gone.
  - Into a shop, they follow.
  - Home, they knock at the door and take them from the step.
  - Reaching them, an officer walks them to the cell at the back of the station.
  - It isn't a fight, and the law always wins. An officer is also hard to land a blow on: six more to their defence.
- **Time served** follows the harm done: an hour, and an hour more for every wound they dealt in that fight, up to twelve.
  - In the cell they can wait, rest, listen, talk and shout, and nothing else: "The cell door is locked."
  - When the time is up the cell is unlocked, and they're out on the street in front of the station.
  - Townsfolk are held and let out by the same rules.
- **Remembered.**
  - The town keeps a record of every offence: who, against whom, which officer, and the harm done.
  - Whoever sees someone taken away remembers it ("I saw X take Y away."), tells it on, and trusts them a step less. So does anyone who hears it from someone they trust.
- **The journal** keeps it: "X took me away to the cell.", "An officer let me out of the cell.", "I rang the police station and told X about the fight."

**Tests.**
- `TestTheLawComes`: the player attacks a townsperson beside an officer. At least two officers go after the player, and one takes them to the cell. The town records the offence. The cell door is locked. The player is let out onto the street when their time is up. The town validates and restores.
- `TestTakenAwaySeen`: a townsperson who starts a fight is taken by the same rules, for three hours after two wounds. A witness remembers it and trusts them less, and no officer is still after them.
- The base-game, constable and shout printouts replay unchanged. [A fight](../printouts/town-42-a-fight.md) now plays out differently, since the law comes, and will be recorded again at the old-save clean-up.
- The full suite passed, and the seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Printout.** [Taken away](../printouts/town-42-taken-away.md), played live in the constable's town.

**Still to do:** an officer's face shows their mood even while making an arrest. The workplace's own staff don't react to fights yet.

### Step 4: turning back time in the cell (version 266, 10 December 2026)

**What's built** (`internal/simulation/rewind.go`):
- **The deed.** At the player's first blow in a fight, the town keeps a copy of itself and its clock as they were the moment before. If nobody comes for the player, the copy is let go half an hour later.
- **The offer.** Taken to the cell, the player finds the station's keepsake on the shelf by the bars. It's a different one each time: a brass hourglass, a cracked pocket watch, a snow globe of the town, and so on. It offers to take them back to just before they struck. The player types `turn back time` (or `accept`), or `refuse`.
- **Turning back time.**
  - The town and its clock go back to the copy, and everything since is undone: nobody remembers, nobody is hurt, and whatever the player learned since is lost.
  - Two things carry over: the player's own experience (their stats, and practice toward them), and a folded note in their pocket. `read the folded note` gives "Time turned back once. I attacked Lina Rossi." It counts every turning back and lists each deed.
- **Refusing** lets the copy go. The player serves their time, and is let out when it's up.
- **Only the player** is offered it. Townsfolk serve their time.
- **The history.**
  - The saved timeline keeps the undone events, so it can still be replayed from any point before the deed.
  - The turning back records the last event it kept. Everything that tells the story skips what it undid: the journal, the story, the day's look-back, the beats and the chronicle, in memory and in a save. They all go through `KeptHistory`.
  - Nothing is lost from the record, and nothing undone is told.

**Tests.**
- `TestTurnBackTime` turns time back twice and checks:
  - The keepsake is different each time.
  - The player's wounds, the cell and the town's record are all undone, and the townsperson is no longer hurt.
  - A point of charm earned in the cell is kept.
  - The note counts two, and reading it says "twice".
  - The history the story tells loses everything after the deed.
  - The town validates and restores.
- `TestTurnBackTime` then has the player refuse a third offer. The copy goes, and turning back no longer works.
- `TestTurnBackTimeSaved` plays a saved game to a turning back, reopens it, and checks the note and the journal. It also checks the save replays from a checkpoint before the deed to the same head.
- The base-game, constable and shout printouts replay unchanged. [Taken away](../printouts/town-42-taken-away.md) now also shows the keepsake's offer.
- The full suite passed, and the seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Printout.** [Turning back time](../printouts/town-42-turning-back-time.md), played live in the constable's town.

**Still to do:** the keepsake is only words on the shelf, and can't be examined. Packs can't bring their own keepsakes yet. The master design's wider rewind (section 37) builds on this.

### Step 5: the mystery's outcomes with the law (version 267, 11 December 2026)

**What's built** (`internal/simulation/mystery_law.go`). The mystery now ends in one of four ways, and none needs a witness:
- **Named rightly.** The pack's "solved" line tells it, as before. Then word goes to the station, and every officer on duty comes for the culprit, wherever they are, with no time limit. They're taken to the cell and held for good. Anyone who sees it remembers it, and everyone else is told "Word goes round: Caspian Osei has been taken away to the police station for Lina Rossi's death."
- **Never named: owning up.** Three days after the body is found, from nine in the morning, the culprit's nature decides. A careful score plus a warm score (each 1 to 10), plus a seeded nudge of 0 to 4, that reaches 12 means they can't live with it. That's about half of culprits. They walk to the station and own up, and are held for good. A pack may bring its own `owned-up` line (`{culprit}`, `{victim}`, `{motive}`, `{law}`). The murder mystery pack does: "Days pass. Then Caspian Osei walks into the police station and owns up: …". Without one, the base game's line is used.
- **Never named: getting away.** The easygoing and the prickly get away with it, and the pack's "escaped" line tells it.
- **A wrong last guess** still lets the culprit get away at once, as before.
- **Afterwards.** After any of these, nobody can accuse anyone. A culprit in the cell stays there, and the mystery no longer moves them.

**Fixes found while playing.**
- **Arrest witnesses.** Those beside an arrest now see it. Before, they were counted after the offender was already in the cell and the officer at the station door. So an arrest in a shop went unseen by the people standing next to it.
- **The journal's accusation.** The journal tells an accusation in the player's own voice: "I told Caspian Osei, “It was you, …”". Before, it repeated the terminal's "You tell …".

**Tests.**
- `TestNamedCulpritTaken` names the culprit, then waits. The culprit is taken to the cell for good, the news is told, and the town validates.
- `TestUnnamedCulprit` runs twice, with a careful, warm culprit and an easygoing, prickly one, three days after the body is found:
  - The first owns up. They walk to the cell, and the town's record has them.
  - The second gets away, and the escaped line is told.
  - Either way, a later accusation is refused, and the town validates and restores.
- The pack loader accepts the optional line and still requires the four others.
- The base-game, constable, shout and turning-back-time printouts replay unchanged. [Taken away](../printouts/town-42-taken-away.md) replays as it did at version 266.
- The full suite passed except `TestNamedCulpritTaken`. That test expected the news, but its player stands beside the culprit, so now sees the arrest instead. It was corrected to check both what a witness sees and what everyone else hears, and passes when run alone. The seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Printout.** [The culprit taken away](../printouts/town-42-the-culprit-taken.md), played live in the village with the murder mystery pack. The player happens to see the deed from the street on the first evening.

**Still to do.** The older mystery printouts no longer replay, since the village has had a police station since version 262. They're recorded again at the clean-up. A player who sees the deed can't yet report it to the law. Seeing it counts for nothing until they accuse. If the culprit is the town's only officer, nobody comes for them once named.

### Step 6, first part: the master (version 268, 11 December 2026)

Step 6 is built in two parts, as step 1 was: the master first, then joining the law.

**What's built** (`internal/simulation/master.go`):
- **Fighting** is a new hidden stat from 1 to 10, the same for everyone.
  - Most people start at 1 or 2. The player starts at 2 on easy and 1 otherwise. Officers have 5 or 6 from their training.
  - In a fight, a third of it adds to the attack and to the defence, and a quarter adds to the damage. At 1 or 2 it adds nothing, so fights go as before until someone has trained.
  - It grows only by lessons. Fighting, or practising alone (`practise forms`), raises nothing (master design, section 28). The developer tool shows it, and says who the master is.
- **The master** is one of the street's townsfolk, picked by the seed: anyone but an officer or a child, at 9 or 10. A practice workplace without townsfolk has none.
  - Nothing points them out. Most mornings, between 7:30 and 9:00, they step out and practise their forms in the street for half an hour. Anyone about sees it, and the journal remembers it.
  - Seeing the forms isn't news, so it isn't offered in conversation.
- **Lessons:** `train with NAME`. Anyone can ask anyone; someone without the skill laughs it off. The master teaches only if all of these hold:
  - They know the asker, and don't distrust them or know them as an offender.
  - They like and trust the asker enough together for their nature. A warm master (7 and up) needs nothing more, a middling one a step, a prickly one (3 and under) two.
  - They aren't at work, at their forms or otherwise busy.
  - They haven't taught this pupil today.
  - The pupil hasn't caught up with them. Nobody learns past what their teacher knows.
- **A lesson** keeps both of them busy for half an hour. It counts a session of practice toward fighting, and one toward strength. As with every stat, a level takes as many sessions as the level itself, and nothing announces it.
- **Turning back time** keeps fighting and its practice, as it keeps the other stats.
- The journal tells a lesson, and practising alone, in the player's own voice. The words of each refusal can be replaced by a pack.

**Tests.**
- `TestMaster`, in the town of 16:
  - The town has a master who isn't an officer. Officers, townsfolk and the player have their starting levels.
  - Beside the master in the morning, the player sees the forms. The master keeps at them for half an hour, and the sighting is in the player's notebook.
  - Practising alone raises nothing.
  - Someone without the skill laughs it off. A middling master refuses a stranger, and then someone they distrust.
  - Then they teach. Teacher and pupil stay together for the lesson.
  - The master refuses a second lesson that day. A second lesson on another day raises fighting to 2. A pupil at the master's own level is told there's nothing more to show.
  - The town validates and restores.
- `TestTeacherNature` checks the bar by nature, `TestFightingEdge` checks what each level adds, and `TestLessonJournal` checks the journal's line.
- Two older tests now allow for the master. `TestTownsfolkVisitTheTown` allows one more trip home, for the master's forms. `TestTownsfolk` sets aside fighting, as it already sets aside values and goals, when comparing the sized town's four with an older plain workplace's.
- The full suite passed, and the seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. All six printouts above replay exactly.

**Printouts.**
- [The master](../printouts/town-3-the-master.md), played live in seed 3's town, where the master is warm.
- The base-game, constable, shout, turning-back-time and culprit-taken printouts were recorded again from their own commands. Each now shows its town's master at the forms, and nothing else changed: in the village it's Kenji Moreau, and in the town of 16 Imani Kowalski.

**Found while playing.** At first, the master's forms and a teacher's lessons lasted a minute: townsfolk have no long actions of their own. Now someone at their forms, or teaching, keeps at it until it's done. The sighting was also first offered in conversation as broken news ("I saw Kenji Moreau practising_forms the ."). It no longer is.

**Still to do.** Seed 42's masters are both prickly, so a lesson there needs a friendship first. Liking still grows only in a few ways, so that can take a long time.

### Step 6, second part: joining the law (version 269, 11 December 2026)

**What's built** (`internal/simulation/join_law.go`):
- **Joining.** At the station, in its hours, beside an officer, anyone not already of the law can type `join the police` (any words after `join` will do).
  - The officer takes them on if their strength and coordination are both 6 or more, and they've never been taken away themselves.
  - Otherwise they're told why not: "Not with your record." or "You're not fit enough for it yet."
  - A recruit is remembered by the town (`Sworn`), and keeps the station's hours as their shift.
- **The law's defence.** A recruit is as hard to land a blow on as any officer, at any hour.
- **Hearing of trouble.** On shift, a recruit hears of a fight whenever the officers are fetched to one: by a shout near it, a call to the station, or an officer seeing it.
  - They're told where, and who started it: "Word comes from the police station: … has started a fight in the street outside …. You're to take them in." It stops a wait.
  - A recruit who sees a fight, or hears a shout near one, fetches the law themselves.
- **Arresting.** On shift, `arrest NAME`, face to face, takes in whoever started a fight, within the three hours the officers keep after them.
  - It goes as an officer's arrest does: the cell, the time to serve, the record, and those who see it.
  - Anyone else is refused: someone not of the law, a recruit off shift, or anyone with nothing to take them in for.
- **Drill.** On shift, at the station, `train with NAME` with an officer is a drill rather than a lesson.
  - It happens once a shift, takes half an hour, and practises strength as well.
  - It takes a recruit's fighting no further than the officer's own, 5 or 6. Past that: "Drill's taught you all it can. Past that, you'd want a proper teacher." Only the master's lessons go further, so a recruit who also trains with the master becomes the strongest enforcer in town.
- The journal tells joining, drill, word of a fight and an arrest in the player's own voice. Every line can be replaced by a pack.

**Tests.**
- `TestJoinLaw`, in the town of 16:
  - Asking in the street is refused. Asking at the station while unfit, then with a record, is refused. Then the player is taken on, and is refused a second time.
  - A drill counts as practice and sets the drill day, not the lesson day. A second drill that day is refused, and so is one at the officer's own level.
  - An arrest with no cause is refused. Two townsfolk fight beside the player. Word of it comes once, and the player takes in whoever started it: they're in the cell, and the record names the player as the officer.
  - The town validates and restores. Off shift, arrests are refused.
- The older law, fight and master tests pass unchanged.
- The full suite passed, and the seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Printouts.**
- New: [joining the law](../printouts/town-15-joining-the-law.md), played live in seed 15's town, whose player is just fit enough.
- The master, base-game, constable, shout, turning-back-time and culprit-taken printouts replay exactly, unchanged.

**Found while playing.** Two refusals were first worded around the station instead of the job ("You're not of the police station."). They now name the job: "You're not a police constable."

**Still to do.**
- In one player's game, only the player ever starts a fight. So word of a fight, and arrests by a recruit, can't come up in play yet; only tests reach them.
- A recruit isn't sent after a named culprit in the mystery. Only the station's own officers are.
- A recruit can't patrol, and isn't paid.

### The old-save clean-up, first part: the code (11 December 2026)

Law and combat is done, so old saves are dropped (owner's decision of 10 December 2026, in [AGENTS.md](../../AGENTS.md)). The clean-up is built in two parts: the code first, then the printouts recorded again.

**What new games are made at.** The terminal still starts new games at five versions:

| Game | Version |
|---|---|
| The plain fixture (`sloptown -seed 42`, the smoke run) | 1 |
| `-resident` | 5 |
| A practice workplace (`-practice`, `-generated`, `-workroom`) | 32 |
| `-second-table` | 72 |
| A sized town (`-town`) | 269 |

Versions 73 to 268 came only from old saves, and from two test-only ways of making a town as it was once made.

**What's done** (`internal/simulation`):
- Every check against a version from 73 to 269 asked one thing: is this a sized town? Each is now that one check, `sized()` (town.go). The other 191 version constants from 73 to 269 are gone. `townVersion` (73) still marks where sized towns begin, and `latestContentVersion` is 269. Versions up to 72 still tell the practice games apart, so their checks stay.
- A save from version 73 to 268 no longer loads: "unsupported workplace snapshot or content version". Saves of the plain fixture and the practice games, at 72 and below, load as before.
- The two test-only ways of making an old town are gone, and so are the steps of making a town that only they used.
- The pronoun helpers that took a version (`subjectFrom` and the rest) are the plain ones now.
- Comments that named a version say "in a sized town" or "in a practice town" instead. The long list of versions in world.go keeps the entries up to 72, and one line for the rest.

**Checked to change nothing.** The build before the clean-up and the build after were each run on every printout script, and on 90 more games: ten seeds, each a village, a town, a town on hard, a second-table workplace, a practice workplace, a generated one, a resident one, a workroom, and a town without the minute clock. The terminal output was the same in every game, and so was the save, request IDs aside. The seed-42 smoke run still prints SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Tests.**
- The checks that an older town kept its older behaviour are gone, over 70 of them. Six tests were nothing but such checks, or only ran in an old-way town, and are gone: `TestTheCulpritConfides`, `TestTheCulpritFears`, `TestOlderTownsDontEat`, `TestOlderFearRulesStayUnchanged`, `TestOlderTownsSayThe` and `TestOlderTownsKeepTheirPleasureRules`. The fear-ways tests still cover fear, confiding and getting rid of the weapon in a current town.
- Tests that gave a practice workplace a feature's version, to try that feature, give it the current version instead.
- New: `TestSavesFromBeforeTheCleanUpDontLoad`. A current town loads, and the same town saved at 73, at 200 or at 268 doesn't.
- The full suite passed.

**Still to do.**
- 614 `sized()` checks remain. Each tells a sized town from a practice workplace, which new games are still made as, so none can go without changing those games. Dropping the practice games would be the owner's decision.

### The old-save clean-up, second part: the printouts (11 December 2026)

Fifteen printouts no longer matched their scripts. Most had stopped matching when every town gained a police station at version 262, which gave some people new jobs. The owner chose to play eight again and retire the rest (11 December 2026).

**Played again, live, with the same aims:** a fight, taken away, the ordinary day, calling, overhearing, talking, hedge magic and the large town's first day. Each summary says what changed. In short:
- In the fight, the constable who saw it now takes the player to the cell.
- In four of the mystery and grief printouts, the person the story turns on is now the constable, at work all day.
- In the ordinary day and the large town, jobs have moved to other people.

**Retired, with their scripts:** the three games of version 98, the base-game day with the mystery mod, hedge magic with the mystery, and the asking and watching ways. The eight above and the law printouts cover what they showed. Links to them in the printouts README and the depth plan are now plain text.

**Fixed while playing** (`internal/simulation`):
- **A sighting of someone's morning forms had no words.** The worker said "I saw Imani Kowalski practising_forms the ." It is now told "I saw Imani Kowalski practise his forms.", and asked about as "You saw Imani Kowalski practise his forms?" (report.go). `TestMaster` checks both.
- **"a apprentice at the workplace".** A hand's role now takes "a" or "an" (observation.go, using `indefinite` from first_sight.go, as joining the law now does too). `TestHelpersAndHandsWorkShifts` checks it.

**Found, for the owner.**
- **Callers only go to the bereaved's home.** In the calling printout, Ivan Walsh grieves by keeping busy and is at the station all day, so nobody calls on him. A bereaved person who goes to work is never called on. Should callers find them at work, or should a bereaved worker stay home the day after? **The owner's answer (15 December 2026):** by their nature. Some stay home and some go to work, drawn by seed and nature, and callers go wherever they are.
- **Seeing an arrest isn't a moment of the story.** In overhearing, the day's story ends with naming Leila Kowalski, not with seeing Ana Kim take her away. **The owner's answer (15 December 2026):** yes, seeing an arrest is a story moment of its own, told and remembered by whoever sees it. And time doesn't jump for it: "the game time should not change, the tick should still happen … players and NPCs need to go through all the ticks via actions. A big event is just a series of big actions all coming together."

**Checked.** Every printout replays exactly on the finished build: the eight played again and the seven law and base-game printouts. The base-game printout was read again.

## Fighting as a choice in the moment (owner, 14 December 2026)

"They should be able to; it's just that the enforcement is too OP in the base game. It will not end up like a crime-sandbox game. That can be a mod where the player starts out with really high combat and the law enforcement isn't that high. I think players will think it's funny that it's an option: when losing at poker, or getting a bad day at work, deciding to hit your boss's face. Depending on the mods you have, the text could be funny. The player will have the option to turn back time anyway."

- **An option in the moments that call for it,** for the player and the townsfolk alike:
  - losing a big hand at poker;
  - a dressing-down at work;
  - being called out in a lie;
  - a quarrel that turns.
  
  Next to the usual choices sits a seeded line such as "Punch your boss on the nose". It's never the first choice, and it doesn't come every time.
- **Funny, by the words.** What happens is told with comic timing, and the words follow the packs that are on ([richer words](richer-words.md), the words follow the mods). In the base game the law still comes, still wins, and the cell's keepsake still offers to turn back time.
- **Townsfolk choose it too,** rarely, by nature, mood and drink. So fights happen in town without the player, by the same rules, and the law deals with them. Today only the player ever starts one.
- **How rarely, and who** (owner, 15 December 2026: "NPCs in the base game should be able to do combat; it should be only about a 2% chance, like having a bad day … maybe an impulse state will help us control how much variance happens in the town"). Agreed by the owner on 15 December 2026, as proposed:
  - **No new trait.** How likely someone is to lash out today comes from numbers they already have.
    - **Temper**, from their nature: high nerves, low warmth and low carefulness make someone quicker to flare.
    - **Today's state:** irritated, low, worn out, hungry, grieving raw, or drunk in a pack that has drink.
  - **A bad day:** each person, each day, gets a seeded chance of a bad day, about 2% on average across the town. A calm, warm person may be under 1%, and a prickly, nervy one nearer 4%.
  - **Only in a moment that calls for it.** On a bad day, someone on edge may take the fight option in one of the moments above. A bad day alone sends nobody out looking for a fight.
  - **The town's dial:** the 2% average is pack data, not a fixed number. The brawler's pack raises it and a gentler pack lowers it, which controls how much happens in town.
  - The player has the same chance for their character only when playing by roll. Playing by hand, the player chooses.
- **A brawler's pack, not the base game:** the player starts with high fighting skill and the law is weaker. Fights can be won against the law, and getting away is possible. It's a mod, so the base game stays wholesome.

## Getting away and calling for help in a fight (owner, 22 December 2026)

For the base game and the brawler's pack alike, the player and townsfolk by the same rules:

- **Get away.** A fight always offers a way out: try to get away. Whether it works is a check (deft hands and how hurt you are, against the other's), never a coin flip. Townsfolk take it by nature, as some already head home from a fight.
- **Call for help, many ways.** Shouting is built (`alarm.go`) and the station can be phoned. Add the ways a town has to hand: **phoning** from a street or home phone, **ringing a bell** (the town's alarm bell, a shop bell, a church bell where there is one), **blowing a whistle** (officers carry one; anyone can buy one). Each carries its own distance: a whistle further than a shout, a bell across the whole street, a phone straight to the station. Anyone can call for help: the one in trouble, or someone who sees it.
- **Others choose what to do.** Whoever is told, by hearing it or by a phone call, chooses by nature and how they feel about those involved: **join the fight**, **get someone to safety** (help the hurt or the weak away and indoors), **protect someone** (stand by them, between them and the trouble), go for the law, or keep out of it. Nobody is made to come. The mystery's pieces can be built on: who heard what and passes it on, the officer who answers a shout, the reactions by nature in `fight.go`.
- **The same in the waves pack,** where a whole town, or parts of it, are in the encounter at once (mods.md, waves).

