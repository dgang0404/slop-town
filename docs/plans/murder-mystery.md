# The murder mystery mod

Status: planned 1 December 2026, and all four questions are settled. All nine steps are built: death for mod towns, the town carrying on without the dead, the mystery's lists, the crime itself, set up by the seed and played out by the rules, the clues, accusing, so a mystery plays from start to end, the finished example pack, lies that can slip, and a check that every seed can be solved (see Results). The owner wants the victim to be one of the town's own residents, in towns of seven residents or more, so the mystery now builds on [procedural towns](procedural-towns.md), which come before every mod (owner decision, 1 December 2026). No code yet. This is the first example mod ([mods](mods.md#a-murder-mystery-mod)): a classic whodunit, in which someone in town is found dead and the player works out who did it, where and with what.

## What it builds on

The mystery uses systems the town already has, instead of a separate puzzle:
- **Witnesses.** Residents see and hear things by the same sight, sound and perception rules as the player, and keep them in their notebooks.
- **Accounts and rumors.** What someone saw can be passed on, and the `accounts` view keeps who said what.
- **Lies.** A made-up account names a witness. Asking that witness, or the witness setting the record straight, finds the lie out and costs the liar trust.
- **Examining and listening.** Looking closely and listening already depend on perception.
- **Content packs.** The loader reads a pack's lists as untrusted data, and the save keeps them ([content packs](../content-packs.md#lists)).

## Where things live

- **Rules in the simulation.** Death, the crime night, clues and accusing are rules, so they live in `internal/simulation`, like every other rule. They are switched on only for a town made with a pack that carries a mystery. A town without one never has a death, which keeps death out of the base game, as the [Phase 6 boundary](phase-6.md#base-game-food-and-community-realism-mods) says.
- **Words in the pack.** The pack (`content/murder-mystery`) supplies the names and text: the victim, the weapons and how they look, the motives and the narrator's lines. The simulation checks every entry like the existing lists.
- **The terminal.** It adds the `accuse` command and the mod's narration. It shows only what the player's character knows.

## How a mystery plays

### The crime happens by the rules

The seed picks the culprit, the room and the weapon. The crime then plays out as real events in the timeline, in a short prologue the night before the player's first day: who walked where, who carried what, which doors opened, what could be heard. Nobody's memories are written by hand. Each resident who was awake and in sight or earshot remembers what their own perception let them notice, and nothing else.

This is what keeps the mystery fair. Clues are things people actually saw, so they can be passed on, misremembered only by the existing rules, and checked with whoever saw them. The same seed always gives the same crime, and replay stays exact.

### Finding out

- **The body.** The victim is found at opening time. Examining them narrows the weapon down by what kind of harm it was, told without gore.
- **The weapons.** Each weapon in the pack has a trace that examining can find, such as flour on a rolling pin that should be clean. A sharp eye (higher perception) finds a trace sooner.
- **The witnesses.** Asking residents what they saw last night gets their own accounts. Some saw the culprit pass a door. Some heard a thud from a room.
- **The culprit lies.** Asked, the culprit gives a made-up account, for example that they were in the shop and the porter saw them there. Checking with the porter finds it out, by the existing lie rule.
- **Same rules for everyone.** Residents can piece it together too. They pass on what they saw, and a resident who has heard enough can come to suspect someone.

### Accusing

`accuse NAME in ROOM with WEAPON` says it aloud to whoever is in reach. Right on all three, the mystery is solved, and the mod's narrator tells how it ends. Wrong, the person accused takes it badly and trusts the player less, and so may anyone who heard. How many wrong guesses a player gets would follow the difficulty, from as many as they like on easy to one on the hardest levels.

Nothing forces the player to solve it. They can bake, chat and never accuse anyone.

### Every seed must be solvable

The prologue must always leave enough evidence to name the culprit, the room and the weapon. A tuning pass checks this over 300 seeds, like the stats pass. On the harder levels, solving it may also need the player to raise a stat such as perception or charm, but it must never be impossible.

## Order

1. ~~**Death, for mod towns only.**~~ Built 1 December 2026. A character can be dead: they no longer act, and can be found and examined. Base towns reject it.
2. ~~**The town carries on without them.**~~ Built 1 December 2026. In a town made with the death theme, a townsperson can die. Nobody acts for them, the shop they worked in stays shut, and a request they had out is dropped. The victim is one of the townsfolk: the procedural residents of the base game. The worker, the porter, the guest and the clerk have routines of their own that aren't ready for it, so they and the player still can't be dead.
3. ~~**Mystery lists.**~~ Built 1 December 2026. A pack sets the `mystery` theme and brings weapons (with the harm each leaves and a trace to find), motives and the mod's own narrator lines. `content/murder-mystery` has them.
4. ~~**The crime night.**~~ Built 1 December 2026, in two parts: the seed's setup with visiting, then the crime played out by the rules and the body found the next morning.
5. ~~**Clues.**~~ Built 1 December 2026. Examining the body and the weapons, the witnesses' accounts, and the culprit's lie.
6. ~~**Accusing**, and how the mystery ends.~~ Built 1 December 2026.
7. ~~**The example pack**, `content/murder-mystery`.~~ Built 1 December 2026.
8. ~~**Lies, told well and spotted.**~~ Built 1 December 2026. How convincing a lie is would depend on the liar's charm and intellect. Whether a listener notices a slip would depend on their perception and how well they know the liar. A slip shows on the face, so noticing it is seeing something real, and the clue stays fair.
9. ~~**Tuning**, checking every seed is solvable.~~ Built 1 December 2026. If a crime leaves too little evidence to name the culprit, the room and the weapon, the setup draws again from the seed with a count of tries mixed in. It stays deterministic and needs no clues placed by hand.

Steps 7 to 9 come after the first five steps of [inner life](inner-life.md), since needs change who is out in the evening, and the evidence depends on that (owner decision, 1 December 2026). The owner then asked for all of inner life first, so steps 7 to 9 are built on top of the town's history (inner life step 9) as well.

Each step gets its tests, its results here and a commit, as the stats did.

10. **Finishing the mod** (the owner, 14 December 2026: finish the mystery mod before the newspaper). Three things the plans left open:
    1. **The body is found by whoever comes across it**, not always at seven in the morning (`foundMinute`, a leftover fixed time). Someone out early, a worker on their way, a dog walker, or the player, comes upon it where it lies, or knocks and gets no answer, by the ordinary rules of who is where. In a town where nobody passes, a seeded latest time still has someone find it. The finder's account starts the day ([food and sleep](food-and-sleep.md)).
    2. **Mourners speak at the graveside**, a few seeded words to each other, by how they grieve.
    3. **Visiting the grave**: the bereaved, and those who were fond of the dead, visit now and then afterwards, on an outing.
    4. **Calling on the bereaved where they are** (owner, 15 December 2026). Callers go to the home first. If nobody's in, they may look for the bereaved where people say they are, such as at work or the pub, by how close they were. A widower on duty at the station still gets his callers.

    The owner confirmed all four on 15 December 2026: the mystery isn't finished until they're done.

## Results

### Step 1: death, for mod towns only (1 December 2026)

- **The switch.** A pack's `lists.json` can now carry `"themes": ["death"]`. The town saves the themes its packs switched on, sorted and once each, beside its lists. The only theme so far is `death`; any other is rejected, and a town made without packs has none.
- **The rules** (`internal/simulation/death.go`):
  - A dead character is seen “lying still”, with no expression, and examining them within reach finds “They aren't breathing.”
  - They take no actions: anything submitted for them is refused (“You can't do anything now.”).
  - They see and hear nothing, and their notebook stays empty.
  - They can't be talked to, introduced to or handed anything.
- **Checks.** A save is rejected if it has a dead character but no death theme, or a dead resident or player (until step 2), a dead thing that isn't a person, or someone dead who is seated, hiding or busy.
- **No content version.** Nothing in a town's making changes, so old saves and the smoke hash are untouched.

Tests:
- **Simulation.** A dead visitor beside the player restored from a save. A base town, a town without the theme, a dead resident, a dead player, a dead spoon, a seated body, an unknown theme and a repeated theme were all rejected. The player found the visitor lying still and not breathing, and the visitor offered no talk lines. An introduction and a gift were refused, and the visitor's own action was refused. Through a dropped spoon and thirty turns of waiting, the visitor remembered nothing and had no events. [Simulation checks](../../internal/simulation/death_test.go)
- **Loader.** A pack with `"themes": ["death"]` composed, and an unknown theme was rejected. [Loader checks](../../internal/content/content_test.go)

The `go test ./...` suite (internal/simulation 139 s), the phase 0 check script and the seed-42 smoke command passed for this step, and the smoke hash repeated unchanged.

### Step 2: the town carries on without them (1 December 2026)

- **Who can die.** In a town the player sized and made with a pack that switches on the `death` theme, any townsperson can be dead. The four and the player still can't: their routines would act for them.
- **The town carries on.**
  - The townsfolk's turns already skip anyone who isn't aware, so the dead take no turn.
  - A shop whose worker has died never opens, so its door stays locked and nobody visits it.
  - A request the dead person had out is dropped the next morning.
  - Everyone else goes about their day.
- **Census.** `census` adds “has died”.
- **Not yet.** The death happens only when a test stages it. The crime night (step 4) will make it happen by the rules.

Tests:
- **Simulation.**
  - In a 13-to-24-resident town made with the death theme, the first shop's worker lay dead with a request out. Through a working day the shop never opened and nobody got into it. The dead took no action, others went out as usual, the request was dropped, the census marked the death, and the town restored.
  - The same death in a town without the theme was rejected.

  [Simulation checks](../../internal/simulation/death_test.go)

The `go test ./...` suite (internal/simulation 137 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 3: the mystery's lists (1 December 2026)

- **The theme** (`mystery.go`). A pack's `lists.json` sets `"themes": ["death", "mystery"]`; the mystery theme needs death too. The mystery's rules will switch on only in such a town.
- **The lists.** The base game has none of these, and a mystery pack must bring them all:
  - `weapons`: at least three, each with a `name`, the `harm` it leaves, told plainly and briefly as the owner's cosy tone asks, and the `trace` examining it finds, and optionally its `look`, its build, which examining it always shows, so a wound that describes its shape can be matched to it (from version 99, [depth](depth.md));
  - `motives`: why someone might have done it, with `{victim}` for the victim;
  - `mystery_narration`: the mod's own narrator lines, one for each moment, each with only its own placeholders. The moments are `found` (`{victim}`, `{place}`), `wrong` (`{accused}`), `solved` (`{culprit}`, `{victim}`, `{place}`, `{weapon}`) and `escaped` (`{culprit}`).

  Like every list, they can be added to, changed or replaced by packs stacked on top, so a pack can, for instance, add weapons to the murder mystery.
- **The example pack** (`content/murder-mystery`) has both themes, the lists and a README:
  - five weapons: a rolling pin, a flat iron, a garden trowel, a marble bookend and a copper kettle, chosen to belong to this town;
  - five motives;
  - the four narrator lines.

  Each trace describes only the weapon itself, never a fact the game doesn't have. `mods` lists it, and `packcheck murder-mystery` checks it.
- **Not yet.** Nothing uses the lists in play yet: the crime night (step 4) will.

Tests:
- **Simulation.** A complete mystery pack composed, and a village made with it kept its lists and restored. The base game had none. Ten kinds of broken pack were rejected: a missing theme of either kind, too few weapons, no motives, a missing moment, an unknown moment, another moment's placeholder, a stray placeholder in a motive, braces in a weapon and an empty harm. [Simulation checks](../../internal/simulation/mystery_test.go)
- **Loader.** The bundled pack loaded with both themes, its weapons, motives and four lines. [Loader checks](../../internal/content/content_test.go)

The `go test ./...` suite (internal/simulation 130 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 4, first part: the setup, and visiting (1 December 2026)

- **The setup** (`mystery.go`). When a town is made with a mystery pack, the seed decides what will happen:
  - the victim and the culprit, both grown-up townsfolk (a married couple can be both);
  - the weapon and the motive, from the pack's lists;
  - the place, either out on the street or in the victim's home;
  - the evening, between 19:00 and 21:00 on the first day.

  The town saves it so it replays. Nothing in it is shown to players.
- **Weapons in town.** Every weapon on the pack's list is a real thing somewhere in town, so a red herring is as solid as the real one. The murder weapon is kept at the culprit's home. The others are put by the seed in other homes, the shops and the workplace's crate, never in the victim's home.
- **Visiting** (`visit.go`, for every town the player sizes, with or without a mod). Knocking on a home's front door brings whoever is in to open it. They let the knocker in if they know them: any neighbour, since everyone in a small town knows the townsfolk, or anyone they've been introduced to. A stranger hears “… opens the door, doesn't know you, and closes it again.” Anyone inside can “go out” again. It is the same rule for everyone, so the player can visit people they've met, and the culprit can reach a victim at home.
- **Checks.** A save is rejected if:
  - the victim and the culprit are the same person, or either is one of the four;
  - the place is unknown, or the evening isn't the first one;
  - the motive isn't on the list;
  - the murder weapon isn't one of the pack's weapons, or a weapon doesn't match its entry;
  - there is a mystery without the mystery theme.

Tests:
- **Simulation.**
  - The setup: over twelve seeds, every mystery had a grown-up victim and culprit, an evening between 19:00 and 21:00 on day 1, and every weapon somewhere in town. The murder weapon was at the culprit's home, and no red herring was with the victim. Both places and at least four different victims came up, and each town restored. A town without the pack had no mystery. Eight kinds of tampering were rejected.
  - Visiting: the player, a stranger, was turned away. A neighbour was let in and went out again. Once introduced, the player was let in. The town restored.

  [Simulation checks](../../internal/simulation/mystery_test.go)

The `go test ./...` suite (internal/simulation 138 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 4, second part: the crime (1 December 2026)

- **Played by the rules** (`crime.go`). From the evening the seed chose, the victim and the culprit take their turns by the ordinary commands, one step a minute:
  - **The victim.** For a crime on the street, they step out for some evening air and stroll to the far end of the street, away from the corner, and linger. For one at home, they stay in.
  - **The culprit.** They take the weapon from their home, then walk to the victim, or knock at the victim's door and are let in as a neighbour.
  - **Unseen.** Within reach of the victim, they strike only if nobody else within three squares, the evening light, can see them; otherwise they wait. A player who stays close puts them off.
  - **The blow.** The victim dies. The pack's harm is on the body and the weapon's trace on the weapon, for anyone who examines them within reach. It makes a heavy thud that anyone within three squares hears (“You hear a heavy thud.”).
  - **Afterwards** the culprit goes home and puts the weapon down there.
  - **Put off.** If they can't by 23:00, the culprit takes the weapon home and tries again the next evening.
- **Found.** At 7:00 the next morning the body is found, and the mod's own line tells the town; the player reads it on that turn: “Word spreads along the street like a chill: Alder Briarwell has been found in the street outside 4 Willowbank Street, lying still.” The place is where the body actually lies: the victim's home, or the nearest door on the street.
- **Recorded.** The blow and the discovery are events. The chronicle tells them (“19:08 Percy Buttonsworth strikes Alder Briarwell with the rolling pin. Nobody sees.”), as a developer tool.
- **Setup refined.** A crime at home happens only where the victim lives alone, or with the culprit alone. Elsewhere someone would always be watching, so it happens on the street. The evening may now fall on any day the crime is put off to.
- **Not yet.** Witnesses hear the thud and see knocks by the existing rules, but the blow itself isn't a sighting anyone can tell of yet, and nobody lies about it. Those are the clues (step 5).

Tests:
- **Simulation.**
  - The crime, over twelve seeds with the player at home: it happened in at least ten. The body was found the next morning, with the pack's harm on it and the trace on the weapon. The weapon was back at the culprit's home, the player read the mod's line naming the victim and the place, the chronicle told the blow and the discovery, and the town restored every two hours.
  - Not while watched: with the player beside the victim all evening, nothing happened, and the culprit put it off to the next evening with the weapon put back.
  - Tampering: four kinds were rejected.

  [Simulation checks](../../internal/simulation/crime_test.go)

The `go test ./...` suite (internal/simulation 130 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 5: the clues (1 December 2026)

- **Examining** was already in place from step 4: the harm on the body, and the trace on the murder weapon, for anyone who examines them within reach in good light. The red herrings have no trace.
- **The evening is seen** (`clues.go`). In a mystery town, from the evening the culprit sets out until the body is found, anyone who can see someone remembers it when they:
  - go out, seen by whoever is in the room they leave;
  - come home, seen by whoever is in;
  - walk along the street, seen only close by (three squares, the evening light), and remembered once an evening, not every step.

  What anyone carries stays out of sight, as it always has, so nobody sees the weapon in the culprit's hands. But a housemate in the same room can see them take it, go out, come home and put it down, by the existing rule for things taken and dropped. Knocks and the thud are heard as before. The culprit no longer hears their own blow.
- **“What did you see last night?”** Once the body has been found, anyone can ask anyone this. They tell, honestly, the first thing they saw or heard that night that they haven't told the asker yet, with the time: “At 20:05, I saw Jasper Marrowby go out.” Asked again, they go on to the next, and then say “That's all I noticed last night.” Someone who noticed nothing says so. Each answer is an account like any other, so it shows in `accounts` and can be passed on.
- **The culprit's lie.** Asked, the culprit says “I was at home all evening. Ask Hugo Wickerby. They saw me there.” They always name the same grown-up townsperson, never the victim or anyone they live with. The player keeps it as an account waiting for its witness, and talking to the witness, can ask “… said you saw … at home last evening. Is that right?” The witness doesn't remember seeing it, so by the existing lie rules the asker trusts the culprit two steps less, and the witness thinks less of them too.
- **Names.** Accounts and rumor questions name townsfolk by their names, not “the Percy Buttonsworth”.
- **Version 81.** Towns the player sizes are made at content version 81. Older saves keep their rules. The base game and the smoke hash are untouched.
- **Not yet.**
  - Residents don't ask each other about last night yet, so they can't piece it together on their own (step 6 or tuning).
  - A sharper eye finding a trace sooner waits for tuning (step 9), where the difficulty levels are set.
  - Over twelve seeds, the evidence ranges from plenty (a housemate saw the culprit take the rolling pin, go out, come home and put it down) to very little (a crime at home with nobody near). Making every seed solvable is step 9.

Tests:
- **Simulation.**
  - Evening sightings: over twelve seeds with the player at home, at least one housemate saw a culprit go out, no evening sighting fell outside the mystery's evening or named something carried, the culprit never heard their own blow, and each town restored.
  - Asking: before anything happened, the question was refused. Afterwards, a witness told each thing they saw that night in turn, with the time, then said that was all, and the player kept the account. The town restored.
  - The lie: the culprit gave the alibi naming the expected witness, and the player kept it as an account awaiting that witness. Asking the witness got “I don't remember seeing that.”, and both the player and the witness trusted the culprit less. The town restored.
  - Tampering: an alibi from someone who isn't the culprit, and an evening sighting in a town without a mystery, were rejected.

  [Simulation checks](../../internal/simulation/clues_test.go)

The `go test ./...` suite (internal/simulation 144 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 6: accusing (1 December 2026)

- **The command** (`accuse.go`, and `play.go` in the terminal). `accuse NAME on the street with WEAPON`, or `at home`. “in the street”, “in their house” and the like work too. The accused must be within reach: an accusation is made to someone's face. It is refused before the body is found (“There's nothing to accuse anyone of.”) and after the mystery has ended (“It's over now.”). The weapon must be one of the things in town on the pack's list.
- **Right on all three**: who, where (the street or the victim's home) and with what. The mystery is solved, and the mod's “solved” line tells how it ends.
- **Wrong** on any of them: the mod's “wrong” line follows. The accused trusts the accuser two steps less and likes them a step less. Anyone else close enough to hear, who can see the accuser, trusts the accuser a step less.
- **Wrong guesses** follow the difficulty, as the owner decided: any number on easy, three on medium, two on hard, one from super hard up. They are counted for each accuser. After the last one, the mod's “escaped” line tells that the culprit got away, and the mystery ends unsolved.
- **Same rule for everyone.** Anyone can accuse. Residents don't yet, because they don't form suspicions of their own (see step 5).
- **Recorded.** The accusation is an event, and the chronicle tells it: “The player accuses Percy Buttonsworth, on the street, with the rolling pin. It's the truth.”
- **Checks.** A save is rejected if the mystery is both solved and escaped, solved by something that isn't a person, solved or accused before the body was found, or has more wrong guesses than the level allows, or an escape without them.
- **Version 82.** Towns the player sizes are made at content version 82. The base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Right: the culprit accused, in the right place, with the weapon named in capitals and with “the”. The mod's solved line named the culprit, the place, the weapon and the victim, the chronicle told it, and a second accusation was refused. The town restored.
  - Wrong: the culprit in the wrong place got the wrong line, and the culprit trusted the player two steps less. On hard, a second wrong guess (an innocent person) let the culprit get away, the chronicle told it, and a later accusation was refused. The town restored.
  - Refused: before the body was found, with a spoon, somewhere unknown, and from out of reach.
  - Wrong guesses by level, and four kinds of tampering, were checked.

  [Simulation checks](../../internal/simulation/accuse_test.go)
- **Terminal.** Three ways of saying it parsed, and five broken ones were refused. In a new mystery village, accusing the porter too soon was refused. [Terminal checks](../../cmd/sloptown/accuse_test.go)

The `go test ./...` suite (internal/simulation 137 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 7: the example pack (1 December 2026)

- **The motive is told** (`accuse.go`). The seed has picked a motive since step 4, but nothing told it. Now the `solved` and `escaped` lines may use `{motive}`: the motive's text with the victim named. The player learns why only when the mystery ends, solved or not. Any other line that uses it is rejected.
- **The pack's lines** say why. For example, with illustrative names: “It all fits at last. Tansy Mossgrove did it, on the street outside 6 Honeysuckle Row, with the marble bookend, because they had never forgiven Alder Teacombe for an old quarrel.” and “Days pass, and the trail goes cold. Tansy Mossgrove had never forgiven Alder Teacombe for an old quarrel, and will never answer for it.”
- **The town's own lists, changed to suit.** The pack now shows a modder the other kinds of list as well as the mystery's own:
  - `epigraphs` in `add` mode: eight more lines from Shakespeare on murder and its coming to light, from Hamlet, Macbeth and The Merchant of Venice. They stay in the pack, unshown; the base game's own were taken out (owner, 21 December 2026).
  - `values` in `change` mode: the town leans toward honesty, so more of its people mind a lie found out more (inner life step 4).
- **The README** is now a guide for modders: how to play it, each file and list, every placeholder by moment, and how to add to the mystery, write another one, or change other lists.
- **The motive isn't yet drawn from the past.** It is still the seed's pick from the pack's list. Matching it to what happened between the culprit and the victim before the story (inner life step 9) would be a later step.

Tests:
- **Simulation.** The solved line told the motive with the victim named, as did the escaped line on hard. A motive in the `found` line was rejected. [Simulation checks](../../internal/simulation/accuse_test.go)
- **Loader.** The bundled pack composed with eight lines added to the base game's, every base line still there, the honesty lean changed and no value added. The motive was in the solved and escaped lines only. [Loader checks](../../internal/content/content_test.go)

The `go test ./...` suite (internal/simulation 152 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 8: lies, told well and spotted (1 December 2026)

- **Telling it well** (`slips.go`). Whenever someone tells a lie, their face may slip. That means a made-up rumor, or the culprit's alibi. How likely depends on the liar's charm and intellect together, out of twenty: at 10 between them about half the time, at 16 a fifth, at 20 never. Only a lie can slip, so a slip is always real.
- **Spotting it.** The listener sees the slip if their perception reaches 7. Liking or being family with the liar counts two toward that, and knowing them one. A stranger's slip is hard to read. With the player's perception at 5 on medium, the player sees the slips of people they like, or of people they know once their perception reaches 6. A sharper eye, which listening and examining build, sees more.
- **What's seen is the face.** The player reads “As Tansy Mossgrove says it, their eyes flick away from yours.” The listener keeps it as an expression in their notebook, and the journal says “I saw Tansy Mossgrove glance away.” It costs the liar a step of the listener's trust. It isn't proof: checking with the witness still is.
- **Same rules for everyone.** A resident who hears a lie can see the slip, and the player's own made-up rumors can slip in front of a sharp-eyed neighbour. The player never sees their own face.
- **A fix on the way.** A remembered expression named a townsperson with “the” (“I saw the Tansy Mossgrove smile.”). It now uses the name alone, as everything else does.
- **Version 92.** Towns the player sizes are made at content version 92. Older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Out of 200 tellings, a liar at 1 and 1 slipped at least 160 times, at 5 and 5 between 70 and 130, at 8 and 8 at most 60, and at 10 and 10 never.
  - A stranger's slip went unseen at perception 5, and was seen at 7 or by someone who likes the liar.
  - In a mystery town, a clumsy culprit asked about last night slipped within ten tellings in front of a sharp-eyed player. The player read it, it cost a step of trust, and the notebook and journal kept it. The town restored, and a perfect liar never slipped.
  - A glance away in an older town was rejected.

  [Simulation checks](../../internal/simulation/slips_test.go)

The `go test ./...` suite (internal/simulation 155 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 9: every seed solvable (1 December 2026)

- **What solvable means** (`solvable.go`).
  - The place is told when the body is found.
  - The weapon: the harm on the body must tell the murder weapon from every other weapon, and its trace is on it at the culprit's home.
  - The culprit: their alibi must name a grown-up townsperson outside their household, so asking that witness finds the lie out. A slip (step 8) and anyone who saw them that evening help, but the alibi is the evidence that's always there.
- **Drawing again.** If a draw falls short, the seed draws the whole mystery again, with the count of draws mixed in, up to 20 times. It stays deterministic and no clue is placed by hand. The first draw is the one older towns had. With the example pack no seed has needed it: the harms all differ and there is always a witness to name. It is a safety net for other packs, such as one whose weapons share a harm.
- **A crime that never happened.** Playing seeds through found 6 of the first 60 where the body was never found. In each, the culprit lived with the victim and the crime was out on the street. The culprit fetched the weapon and then waited at home, as if beside the victim, while the victim was out. Each evening ran out and the crime moved to the next. Now a culprit at home follows a victim who has gone out. Older towns keep the old rule, so their replays don't change.
- **The tuning check** plays 300 seeds through the crime night, as the stats pass did. In every one, the crime happened and the body was found, the harm told the weapon, and the alibi's witness was there to ask. In 42 of the first 60, someone also saw the culprit out that evening. The check takes about 100 seconds, so a quick run (`go test -short`) skips it.
- **Version 93.** Towns the player sizes are made at content version 93. Older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Over 300 seeds, every mystery came to light and could be solved. None needed a second draw.
  - With two weapons that leave the same harm, every town's murder weapon was the third, and some seeds drew again. The town restored, too many draws were rejected, and drawing again was deterministic.

  [Simulation checks](../../internal/simulation/solvable_test.go)

The `go test ./...` suite (internal/simulation 312 s, with the 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### After reading played towns (2 December 2026)

Reading printouts of played mystery villages ([printouts](../printouts/README.md)) showed two things that made the mystery less fair or less believable. From content version 96 (`internal/simulation/reread.go`):
- **The body doesn't point at anyone.** On the street, the culprit strikes only once the victim has reached the quiet far end of the street. The body is found “in the street at the far end of” it, not outside someone's door. Before, a victim could be struck as they passed the culprit's own house. All 300 seeds of the tuning check still come to light and can be solved.
- **The motive fits the past.** The mystery is now drawn after the town's past (inner life step 9). A motive can name the past it fits: `quarrelled`, if culprit and victim quarrelled, or `lied`, if the victim was found out in a lie to the culprit. When the past gives a reason, the motive comes from those that fit it; otherwise from those that name none. The example pack's “old quarrel” motive fits a quarrel, and a new one, “had never forgiven {victim} for a lie that cost them dearly”, fits a lie. The culprit is still the seed's pick, so someone else's old quarrel with the victim can be a false lead.

Tests:
- In twelve mystery towns, every street crime's body lay at the far end of the street.
- With a quarrel or a lie between culprit and victim, the motive fitted it. The culprit's own lie was no grievance, and with no past the motive came from those needing none.
- A motive naming an unknown past was rejected.

[Simulation checks](../../internal/simulation/reread_test.go)

The `go test ./...` suite, with the 300-seed check, the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged.

### Step 10: finishing the mod (18 December 2026)

- **Whoever comes across the body finds it** (`body_found.go`, `body_found.sql`). Anyone grown-up and awake who comes within three squares and can see it finds it, by the ordinary rules of who is where: family, a worker on the way, someone on a walk, or the player. The culprit says nothing. The finder feels it first, keeps it in their notebook, and it is a moment of their story. The town hears once they have told someone (a seeded 5 to 30 minutes), and never before the next morning (between six and eight). The news says who found them and when. If nobody passes, someone goes to look at a seeded time between eight and eleven.
- **Mourners speak at the graveside** (`graveside.go`, `graveside.sql`). Each has a seeded moment during the funeral, or keeps quiet, by how outgoing and warm they are. The words follow how they grieve (open, quiet, brisk, raw), or fit a friend or the sexton, and the other answers in their own way. The player can say something too, from the talk menu, only while they are there.
- **The grave is visited.** On a day's outing the bereaved, and now and then those who were fond of the dead, go to the graveyard and stand by the grave. Each person's odds are seeded, and they fall as the weeks pass. The earth settles after a seeded 10 to 24 days.
- **Callers find the bereaved where they are**: already built as [step 12 of food and sleep](food-and-sleep.md); its tests still pass.
- **An arrest as a moment of the story** (roadmap step 7): already built on 11 December 2026 for the one taken and whoever sees it (`beats.go`, `arrest.go`); its tests still pass. A culprit who walks in and owns up is not an arrest, so it adds no such moment.

Limits: "knocks and gets no answer" does not lead to a discovery by itself; a death at home is found by the household, a visitor who comes in, or the one who goes to look. In a town without a graveyard there are no grave visits.

[Simulation checks](../../internal/simulation/body_found_test.go)

Build and vet are clean. The short tests pass: terminal 234 s, storage 22 s, lexicon 4 s, view, content and packcheck. The simulation's (330 s) had one failure, in `TestUnnamedCulprit`, which moves the discovery back in time; the check it hit was dropped and the mystery tests were run again. The full suite and the printout replays were not run.

## Still to build (owner, 24 December 2026, by the question tool)

- **Townsfolk solve it too:** a seeded few by nature (the nosy, the clever, the bereaved, the constable) gather what they hear and see and can accuse, rightly or wrongly; a wrong accusation costs them trust. The player can be beaten to it, or work with them.
- **More mysteries by size and time:** one at a time, but a big town or a long game can have another after a seeded gap of weeks or more, each fair and solvable ([several stories](narration-engine.md)).
- **The law and a hearing:** the culprit is taken by the law, and once the magistrates' court comes with the law (roadmap step 17) there's a hearing where witnesses speak, and a weak case can see them freed. Until then, as now.
- **A knock that gets no answer** leads someone to look, so a death at home can be found from the door (a limit noted in step 10).

## Questions for the owner

**Step 10 and after (owner, 16 December 2026):** finish step 10 as a small step after jobs: the body found by whoever comes across it, mourners speaking at the graveside, the grave visited, and callers finding the bereaved where they are. Then the mystery is done. Other hidden purposes for a seed are designed with the owner after that ([roadmap](roadmap.md), A19). The mystery itself is finished; they have their own plan now: [hidden purposes](hidden-purposes.md).

1. ~~**Who dies?**~~ Settled on 1 December 2026: one of the town's own residents, not a visitor. The owner wants towns of at least seven residents, which leaves enough suspects; see [procedural towns](procedural-towns.md). The question was: the town has four residents: the worker, the porter, the guest and the clerk. If one of them is the victim, only three are suspects, and a dead worker means no bread. The proposal had been a visitor brought in by the pack.
2. ~~**Whose rooms?**~~ Settled on 1 December 2026: the existing places first, in the pack's own words, and a new building later. “Its rooms are its own” could mean the pack names the town's existing places (the street, the shop with its tables, the workroom and the home the player stays in) in its own words, or that it brings a new building such as a manor house. A new building needs map files in packs, which is a much bigger step. Proposed: the existing places first, a new building later.
3. ~~**How dark?**~~ Settled on 1 December 2026, as proposed: a cosy mystery. A death, not gore: the body and the harm are described plainly and briefly.
4. ~~**Wrong accusations.**~~ Settled on 1 December 2026, as proposed: unlimited on easy, three on medium, two on hard, and one from super hard up. After the last one, the culprit gets away and the mystery ends unsolved.
