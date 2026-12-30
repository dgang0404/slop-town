# The terminal

The terminal is the record the player scrolls back through. These display changes belong in `cmd/sloptown`. The owner recorded the first two notes on 11 December 2026.

## Collapsing repeated lines

A walk through a crowd prints a line for each person noticed: “You notice Zara Bianchi to the south, a familiar face (the curator at the museum).”, then the next. Lines like these should fold into one node the player can open, such as a count of the people noticed, with the full list inside.

## Choosing with the arrow keys

“What can I do here?” and the conversation menus list numbered options, and today the player types a number or copies a command. The player should also be able to move through the options with the arrow keys and press Enter. Typing should still work as it does now.

## Steps

1. Fold the people noticed on a walk. On the way to the café in the large town, ten introductions separate setting off from arriving. Keep the full list available. Show an interruption where it happened.
2. Make the action and conversation menus easy to choose with Up, Down and Enter where the difficulty allows it. Typing still works. There is already a key reader. Test it from the first town preview: that screen wraps the input, and the key reader expects a terminal file.
3. Group the action list by what the player wants to do. In the village, each kind of egg has its own walk and examine lines between the people and places. Let the player open a group and choose the same commands.
4. Shorten repeated conversation prompts. In the café the reply takes one line, then the menu tells the player again how to type, cancel and find all the choices. Keep the reply and the current choices together. Give the longer instructions on entering the conversation and when asked.

## Step 1 — the people noticed on a walk

The tidy layout groups consecutive notices from one walk. In a terminal it numbers the list; type `sights 1` to open the first list again, including after another walk. Reading it spends no game time. A script prints the details indented under the count, so every name, direction and familiar face is still in the transcript. A single sighting stands on its own. A smile, a voice or arriving ends the group.

On the way to the café the printout used to read:

```
  • You notice Wei Bianchi to the south, a familiar face (the waiter at the café).
  • You notice Soraya Reyes to the south, a familiar face (the carpenter at the carpenter's workshop).
```

The same stretch now starts:

```
On the way you notice 10 people.
  • Wei Bianchi to the south, a familiar face (the waiter at the café).
  • Soraya Reyes to the south, a familiar face (the carpenter at the carpenter's workshop).
```

In a terminal the heading adds “Type ‘sights 1’ for the full list.” The player can read straight from departure to arrival or open the original ten sentences.

The narrator passes only person notices it was about to print. The terminal keeps the words for the current session. No new observation is needed from the simulation. The command handler in `play.go` adds one check before it interprets a game command. The last insert in `internal/storage/lexicon/action_wording.sql` adds the three `pattern` rows for the count, the command hint and a missing list.

### Checks

Replayed all 16 scripts. Only `town-42-large-first-day.md` changed. Read the new run from the preview through the book. The café walk has one list of ten; on the way home a smile separates lists of four and six. Wei is still beside the player on arrival. All 16 transcript blocks match the replayed output byte for byte.

In a pseudo-terminal the café walk printed the numbered hint. Typing `sights 1` after arriving opened the list from Wei Bianchi through Clara Morales. The tests also cover reopening an older list, a single sighting, an interruption, an invalid number and redirected output. Comparing the SQLite dumps with the branch base found just the three added pattern rows.

`go test ./cmd/sloptown/` passed. In the full suite every other package passed, and the simulation reached its 45-minute limit during the 300-seed mystery check. Its first 850 tests completed. Ran the interrupted test and all 125 following it together; all passed in 14 minutes 27 seconds.

## Step 2 — Up, Down and Enter (13 December 2026)

In a real terminal this was already in place: the key reader in `keyboard.go` lets Up and Down step through the choices for the prompt, the conversation's numbered lines or every command offered here, with Enter to send and Esc to go back to typing. Typing still works. This step brings the same choices to the terminal box on the page:
- The page asks `GET /menu`, and the game's loop answers between keystrokes with the choices its own Up and Down would offer now (`menuItems` in `menu.go`, the `Menu` request in `internal/view/terminal.go`).
- In the box, Up and Down step through them, Enter sends the command of the one shown, Esc puts back what was typed, and typing ends the browsing.
- Where the game offers no choices, as on the hardest levels where every command is typed in full, Up and Down step through the commands sent before, as they did.

### Checks

- `TestTheTerminalMenuForThePage` (view) checks that `/menu` carries the loop's choices, and that a finished game answers "The game has ended."
- In headless Chrome on the large town, seed 42, Down once showed "go home", and twice "practise painting", at 1300 and at 420 pixels wide.
- The terminal's own arrow keys weren't changed, and weren't tried again in a pseudo-terminal.

## Step 3 — the action list in groups (13 December 2026)

`actions` and "What can I do here?" now give a line for each group (`action_groups.go`): Going, People, Things, Your time and Other.
- Under People and Things, everything that takes the same commands shares a line, such as "walk to, examine: the hamburger egg, the meatball egg, …".
- `actions all` lists every command in full, in the game's own order, with their notes, as `actions` did before.
- `actions people`, `actions things`, `actions going`, `actions your time` and `actions other` open one group.
- The Up and Down menu still offers every command.

In the village on seed 42 the list went from 41 lines to 11.

Who counts as a person comes from what the scene already gives the terminal: the town's people by name, the people the character knew before the story, and faces with a familiar look or an expression. A stranger seen at a distance, with no look yet, can land among Things. A `Person` mark on each seen thing in the simulation's scene would settle it. It isn't added here, because this work keeps out of `internal/simulation`.

### Checks

`TestGroupedActionsAndShortFollowUps` checks:
- the grouped list is short, with the people and the eggs where they belong;
- `actions things` holds the egg commands and not the porter's;
- `actions all` holds both.

The tests that read the full list (action discovery, the clarification, dialogue and journal tests) now type `actions all`.

## Step 4 — shorter conversation prompts (13 December 2026)

A conversation's first menu keeps "What do you say?", the choices, "Type “talk to …” for everything you could say." and "Enter a number, or type cancel or another command to move on." The menus that follow a reply show only the numbered choices, straight under the reply. `?` or `help` while a menu is open shows the question and how to answer again, and the conversation stays open (`told` on the menu, `fullPrompt` in `targets.go`).

In the base game, the porter's three follow-ups used to repeat five lines of instructions each:

```
You ask if there's anything you can help with. The porter replies, “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.
```

Now they read:

```
You ask if there's anything you can help with. The porter replies, “Not right now, thanks.”
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
```

### Checks

`TestGroupedActionsAndShortFollowUps` checks that the how-to is given on entering the conversation and on `?`, and not after a reply.

Ten printouts were recorded again from their scripts: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-a-fight, town-42-base-game, town-42-large-first-day, town-42-magic, town-42-shout-for-help and town-42-the-constable. In each, the only lines that changed are the prompt lines and the action list. Every printout then replayed exactly. The smoke hash is unchanged.

## When the game ends (13 December 2026)

From the owner's test:
- When the game ends by `quit` on the page, or answers "The game has ended." (HTTP 410) after a `quit` typed in the terminal, the page says so plainly, turns its controls off and stops asking the game for anything.
- When the game stops because its terminal was closed, the page says it isn't answering and looks again after 1, 2, 4, 8 and 15 seconds. After six failures it says "The game has stopped: its terminal was probably closed. Start the game again, then press Reconnect." and waits for the button.

Checked in headless Chrome at both widths: after `quit` on the page, no requests at all in the next ten seconds.

**Leaving says it's saved** (owner, 26 December 2026: "quiting in the game needs to be better … when u quit it needs to say somthing about how your save is saved"):
- **Save and quit** stands at the top right of the page, on every level. It says the game is already saved, right up to now, and offers Quit or Keep playing.
- After it, or after `quit` typed on the page or in the terminal, the whole page says "Your game is saved", that it can be closed, and how to go on next time. The terminal says the same as it closes. The game now waits a moment for an open page to hear that it's over.
- A town started without a save file (a developer's visit) says instead that it isn't kept.
- "quit game" leaves from anywhere, the job arcade included, where a bare `quit` doesn't (`quit.go`, `TestLeavingSaysItsSaved`, `TestAnOpenPageHearsTheEnd`).


## Menus in levels, for two keys and a screen reader (13 December 2026)

The owner's request: the whole game should be playable with two keys to flip through choices and Enter, by a player who may be using a screen reader. In a big town the full list of what can be done runs off the screen, so the menus now come in levels.

- **The terminal.** Up and Down at the prompt start with look, then the kinds: Go…, People…, Things…, Your time…, Other… and Journal and more…. Enter opens a kind. People and things each open to what can be done with them (walk to, examine, talk to…). Every level below the top ends with "back", and Esc also goes up a level; at the top, Esc goes back to typing. Enter on a command sends it. A kind with one choice is that choice. Conversations keep their numbered list as before. `actionTree` in `action_groups.go` builds the tree from the same grouping as `actions`; `editLine` in `keyboard.go` keeps the levels above the open one.
- **The page's terminal box.** `/menu` now carries the tree. Up, Down, Enter and Esc work as in the terminal. A hidden live region tells a screen reader where the player is, such as "People…, 3 of 7". The transcript is already a log region, so replies are read as they arrive.
- **The Actions panel.** A "Do something…" drop-down offers the same kinds. Picking one adds a drop-down for that level ("Who?", "Which thing?", "Where to?"), and picking a command sends it. The Walk to, Go into, Go home and Talk controls stay as they were.

### Checks

- `TestBrowseSubMenus` (cmd/sloptown) checks that a kind opens, that "back" and Esc go up a level, and that only Up, Down and Enter are needed.
- In headless Chrome on the large town, seed 42, at 1300 and 420 pixels wide:
  - Down, Down, Enter opened Go… to "go north, 1 of 5".
  - Esc went back to "Go…, 2 of 7".
  - Your time… then "wait" sent the turn.
  - "Do something…" opened Things… to the workplace phone, the painted door and the eggs.
  - The page fits the window at both widths.
- `go vet`, `go test ./internal/view/ ./cmd/sloptown/` and every printout replay passed; scripts type their commands, so no transcript changed.
- Not tried with a real screen reader. The terminal redraws the browsed choice on one line, and some screen readers may not announce that. The page's live region is the surer route until it's tried.

## Long lists fold (13 December 2026)

A large town's laying coop holds many kinds of egg, and a busy street has many people in sight. "What can I do here?" was already grouped by what you want to do, but the egg line still named every kind, and the arrow-key menu and the page's drop-downs still offered each kind and each person as its own entry.

More than a handful folds. Five is a handful: five names can be heard in one breath, and the seed-42 village has fewer egg kinds than that and only the clerk, the guest and the porter at the door, so that list is unchanged. Six or more of the same sort become one entry:

- The eggs in one place become "the eggs in the laying coop…". `actions eggs` opens it to one line a kind ("walk to, examine: the bacon egg"). In the arrow-key menu and the "Do something…" drop-downs, that entry opens to the kinds, and each kind opens to walk to and examine. The drop-down asks "Which egg?".
- Six or more people become "the people here…". `actions people` opens it to one line a person. The menu and the drop-downs open that entry to the names, and the drop-down asks "Who?".
- A typed command is unchanged: "examine the bacon egg" still works, and `actions all` still lists every command.

Read aloud, the large town on seed 42 at the workplace door is: Going, three people by name, the door, the basket and the coop and the carrot and one house door, the planter, the phone, then "the eggs in the laying coop…", then your time, then the police station. That is one phrase for the eggs instead of ten kinds. Opening the eggs is ten short lines, one kind each. The three people at the door stay named, because three is not a long list.

### Checks

`TestLongActionListsFold` plays the large town and checks the egg entry, that opening it names the bacon egg, and that typing "examine the bacon egg" still works. `TestFoldAfterAHandful` checks that six people fold and five stay listed, in the text list and in the menu tree. `TestGroupedActionsAndShortFollowUps` still passes, so the seed-42 village list is unchanged.

`go test -p 1 ./cmd/sloptown ./internal/view` passed, with `GOTMPDIR` under the home directory. The view package had nothing new to fail: the page reads the same menu tree.

Every printout with a `go run` command was replayed. Seventeen matched. [town-11-ordinary-day.md](../printouts/town-11-ordinary-day.md) asks what can be done on Teacup Lane, which has seven kinds of egg, so that list now has "the eggs in the laying coop…" and was recorded again from the same script. [town-42-base-game.md](../printouts/town-42-base-game.md) matched as it stands; it is still the village script. [town-42-large-first-day.md](../printouts/town-42-large-first-day.md) does not ask for the action list, so it matched too. The list read above is that same large town, seed 42, at the workplace door.

## Choosing a font (owner request, 14 December 2026)

The player should be able to choose from a few free fonts.

**C6 built (19 December 2026).** The page carries Atkinson Hyperlegible, OpenDyslexic, IBM Plex Mono and EB Garamond, each with its licence (`internal/view/assets/fonts/SOURCE.md`), and three text sizes with wider lines. They're chosen in Settings, or by typing `font garamond` or `text large`. The choice is kept in the player's own settings on their machine, not with the town. Maps printed in the page's terminal keep letters of one width, so their squares line up. In a plain terminal, `font` lists the free fonts that suit it and how to set one.

- **In the graphical view and the released game's window** (`cmd/slopview`, and whatever the store release opens), the game draws its own text, so it can carry its own fonts: a short list under the SIL Open Font License, shipped with the game and chosen from a menu reachable with Up, Down and Enter. For example: one designed for low vision (Atkinson Hyperlegible), one for dyslexia (OpenDyslexic), a clear monospace (such as IBM Plex Mono or JetBrains Mono) and a book face for the things to read (such as EB Garamond). Each font's licence goes with it. The choice is saved with the player's settings, not the town.
- **In a plain terminal** the font belongs to the terminal program, not the game: no program can change it from inside. The game offers the same list there as instructions: which free fonts suit it and how to set one in the common terminals. A screen reader is unaffected either way.
- **Size and spacing** go with the font: larger text and wider lines in the window, and the same advice for the terminal.

## Name tags on the map, and looking closer (owner request, 14 December 2026)

"Players and NPCs need tags somehow on the map, so the player can easily see who is who. It should look nice and neat and easy to use." Then: "hovering the mouse over a doorway, the player or an NPC on the map would be nice if that triggered a closer look in the terminal: a nice descriptive look, something beautiful to read". On accessibility: "as long as the terminal is good and the game can be played with two buttons, we are good."

**Step 1, name tags (built 14 December 2026).**
- Everyone the character can see gets a number on the map, 1 to 9, nearest first. The simulation tags them, as the character sees them (`map_tags.go`, `Observation.People`). Anyone past the ninth keeps the plain `a`.
- The terminal prints a line under the map, for example "Who's who: 1 the clerk · 2 the guest, sitting · 3 the porter". The map key explains the numbers.
- A screen reader reads the line as plain words.

Checks (14 December 2026), with bug collecting, several stories, the quotes taken out, the eleven new plays and the map's name tags together: the full suite passed (simulation 3741s). Three tests that expected a Shakespeare quote were changed to expect none, and pass. The smoke hash was unchanged. Eighteen printouts changed, read through and recorded again: the map numbers and "Who's who" lines, no quotes, "look for bugs" in the menu, new chapter names, and people and seeded moments moved by the new story events.

**Numbers in commands (built 14 December 2026).**
- A map number works for a name after a word that takes a person: `examine 2`, `talk to 1`, `walk to 3`, `give bread to 2`, `attack 1`.
- `wait 2`, `nap 2`, `call 999` and the numbered menu lines keep their numbers.
- The number is read from what the character sees at that moment, so it costs nothing.
- `TestCommandsByMapTag` checks both kinds.

**Step 2, examining closer (C2 built on terminal, 19 December 2026).** `examine 2`, or `examine the door`, spends a turn and gives a richer description of that one person or doorway, from what the character can see: how they stand, what they're wearing and doing, and how the doorway looks in this light ([richer words](richer-words.md)). On two keys, it's a "Look closer" menu listing the same numbers and doors. A plain `look` stays free.

The simulation samples posture at the turn of the examination. A nearby person’s clothing detail is seeded for the day, alongside the existing lines for what they’re doing. Clothing here is description only. A doorway changes with the light and whether it is open. Fine details need good light and reach. People sharing a square share its tag, so a typed examination asks which one. Look closer gives each their own choice.

**Step 3, the mouse (optional).** Many terminals can report the mouse. With it on, resting the pointer over a number or a door on the map prints that closer look. It's only a shortcut to step 2, so nothing depends on a mouse, and the two-key menu and the typed command stay the way in for screen-reader players. It's off where the terminal can't report the mouse, and it never moves the cursor or scrolls away what's been printed.

**Hover looks, click examines (owner, 14 December 2026).** "Looking just tells you what is there. Maybe hover is just the look command that costs no time, but you can click to do a closer examine that does cost time, just like looking around a real map. At least on easy mode you can take all the time to read the nice closer descriptions."
- **Hover is a look, and costs no time.** Resting the pointer on a number or a door shows a short line of what's plainly there, such as "2: the porter, by the open painted door". No turn passes, the clock doesn't move, and nobody reacts, so an accidental sweep of the mouse costs nothing.
  - The look only comes when the pointer rests on one thing for about half a second. Sweeping across the map prints nothing.
  - It's one line, replaced as the pointer moves, not added to the scrollback, and the same thing isn't shown twice in a row.
- **Click is an examine, and costs a turn,** as looking closely at something does. It prints the full, rich description into the scrollback to keep ([richer words](richer-words.md)). The same examine is `examine 2` or `examine the door` typed, or "Look closer" in the Up/Down + Enter menu, so blind players and two-key players have it too.
- **Reading takes as long as you like.** The turn is spent on the examining, not the reading. On easy, and wherever the clock waits for you, you can read the description at leisure. Where the clock runs on its own (the timed hard levels), reading has the cost it would have in life.
- **Easy to turn off:** a setting, `mouse off`, for anyone who'd rather not.

**C5 built (19 December 2026).** On the page the mouse is on from the start: resting on a square for half a second shows one line under the map, and a click examines. Where several things share a square, the click asks which, at no cost. In a terminal it starts off, and `mouse on` or Settings turns it on. A terminal that reports the mouse gives up its scroll wheel and selecting text, and the scrollback is the player's record. There the look replaces the prompt's line and leaves nothing in the scrollback. It works on Linux and macOS terminals; on Windows the game says the terminal can't report the mouse, and the page's still works. Code: `cmd/sloptown/mouse.go` and `internal/view/look.go`.

**Playing on the map (owner, 20 December 2026).** The page can be played without typing, and the terminal tells what happens. This replaces "click examines" on the page: one click on the map still costs nothing by accident.
- W, A, S and D walk, like the arrow keys, anywhere but in a text box. Held down, they keep walking until let go, or until something is in the way or somebody stops the player. The key for what's nearby moved from A to E.
- A click on anyone or anything opens a pop-up with what can be done with it: the entry the terminal's menu has for it (`MenuItem.Of`), so the two can't differ. A click on the player opens looking after yourself. Where several things share a square, it asks which. A shop's door and the player's own offer going in.
- What's chosen is sent as the terminal's command. A conversation carries on in the pop-up, and so does one with somebody who comes up while the player is on the map. There the heading has the focus, not an answer, so a key meant for walking says nothing.
- In a terminal with `mouse on`, a click still examines.

**Attacking asks first (owner, 20 December 2026).** Chosen from any menu, in the terminal or on the page, attacking asks "Are you sure you want to attack NAME?", with no in front. It isn't asked again while the two are already fighting, nor when the whole command is typed.

## Commands added 14 December 2026

- **`town map`** lists the streets and the numbered places you've been into. **`travel to 3`** fast travels to place 3 ([travel](travel.md)).
- **`autoplay on` / `autoplay off`:** your character plays every card game for you, by their own skill, with no game window. "Let my character play." is also the last numbered line of every card game ([pastimes](pastimes.md)).
- **`animations off` / `animations on`:** stops the game window drawing itself in a line at a time. `SLOPTOWN_ANIMATIONS=off` does the same from the start.
- **The game window:** a framed board after each turn of a card game played by hand. It opens and closes with one line each ("The poker table opens.", "The game window closes."), so a screen reader hears it (`game_window.go`).

## The action button (owner request, 18 December 2026)

**C8 in progress on terminal, 19 December 2026.** Act opens from the first arrow choice, `act`, `act 2` or the shared page’s Act button. Press A outside typing fields on the page. The simulation groups the available actions by visible target in reach order. A single nearby target opens directly with the others still available. Both the gift and its recipient offer the handover. Held items also get their read and use actions where available. The page keeps replies and follow-up choices together and gives access to the rest of the menu under All commands. The shared page still starts after the preview.

**The button.**
- **An Act button with the walking buttons,** with its own key. The key is chosen when it's built, so it doesn't clash with typing or the walking keys.
- **First, who or what.** It lists the people, things and doors your character can reach, nearest first, then those they can only see. People keep their map numbers. With only one thing in reach, it goes straight to that thing's actions.
- **Then everything you can do with it,** as buttons: talk to, examine, pick up, give, open, read, work at, and whatever else the moment allows. Something out of reach offers what can be done from here, such as walking to it. Packs' actions appear without extra work.
- **Talk carries on in the same place,** with the lines to choose as buttons.
- **Opening and closing it costs no time.** Only the action chosen takes a turn.
- **Nothing hidden shows.** The list is what the character could notice and try, from the same action list as the terminal. The page adds no rules of its own.

**In the terminal,** the same menu opens from one choice at the top of the Up/Down + Enter menu, and by typing `act` or `act 2` for the person numbered 2.

**The whole game, either way.**
- **The terminal alone** can do everything the page can.
- **The page's buttons alone** can do everything the terminal can, with no command typed: starting a game, saving and loading, the card games, settings, and yourself and what you're carrying, as well as the people and things around you. Only your own words, such as a letter, need typing, in a box that opens for them.
- Buttons work by mouse, touch, keyboard and screen reader.

**With the mouse (C5).** A click on the map stays an examine, as the owner decided on 14 December 2026. The examine can end with the Act button already set to that person or thing.

**Done when:**
- a test checks that every command the terminal's menu offers can also be reached from the page's buttons, in several towns and situations, with a pack on too;
- one whole day, including work, shopping, a meal, a conversation and a card game, is played with the page's buttons alone, and again in the terminal alone;
- both are checked at phone width and with a screen reader.

## Step 9 progress

- C1 built. The terminal and shared page offer Town map and Look closer through the same menu. Town map keeps reading separate from choosing a known destination where fast travel is allowed. Look closer puts numbered people first, then other examinable targets including doors. Opening either menu takes no turn.
- Checked the build, vet and short tests for cmd/sloptown. Used Up/Down and Enter in 120- and 40-column terminals and Chrome at 1300 and 375 pixels. The map left the time alone. Examining a chair and a house door took one minute each. Checked the page’s live announcement text. A real screen reader is still untested.
- C2 built. Fixed a shared map number always examining the first person. Build, vet and short tests passed for simulation, storage/lexicon and cmd/sloptown. Rebuilt and checked the catalog. Played seed 42 at both terminal and page widths above. Examined a door at dawn and a person in the morning. Both took one minute. No printouts recorded.
- C8 partly built. Act and conversations work from the shared list. The page now follows the terminal’s handling of personal names. Build, vet and short tests passed for simulation, cmd/sloptown and view. Compared the menu commands in three towns at home and outside, including example-lists. Played Act with both terminal and page widths above. Walked over to Caspian and exchanged greetings on the page. Card window tests passed.
- C8 saved games built for easy and medium visits with `-db`. Saved games creates the next unused numbered copy and switches between copies and the original. On the page choose Act, then All commands. Build, vet and short tests passed for cmd/sloptown. Tried both widths in the terminal and on the page. A copy at 5:00 and the original at 5:01 each kept their time. The page still needs a terminal to start the visit.
- C8 also has My day (shift, tasks, mentor, places, hobbies, money and carried items when present), Wait longer, and Settings (difficulty, map key, narration, autoplay and animations). Checked build, vet and short tests for cmd/sloptown. Changed autoplay both ways, checked the shift and waited from 5:00 to 6:00 in both widths in both interfaces.
- C8 built. With `-view` the page is up before the town is made, and its buttons draw a town, choose a job and begin. What could only be typed is now in the menu: letters in the player's own words, a wait of any number of minutes, sleep and naps by the hour, a named saved copy, shouting, lessons, the law, accusations, a pack's activities and the cards in hand. Only the player's own words are typed, in a labelled box on the page. Two faults found by playing are fixed. The sports field was offered indoors and then refused, and now the walk starts by going out. Work done before a shift said the shift was over for the day. "Work until something happens" is offered only during a shift. Menu labels wider than the terminal are cleared from every row.
- C7 built: what was left for the page in [tile view](tile-view.md). A line under "Around you" says whether the character is standing or sitting and what they carry. The graveyard's ground, gate and graves are drawn from what the simulation says they are, not from their names.
- C6 built: fonts. See "C6 built" above. All four fonts loaded at 1300 and 375 pixels wide with nothing running off the side, and the choice was still there in the next game. Fixed on the way: a game begun from the page's menu left its transcript stuck at the top.
- C5 built: the mouse. See "C5 built" above. Played in an 80-column terminal and on the page: a look left the clock alone, a click took one minute, and `mouse off` stopped both. Two faults fixed on the way. A key the game doesn't know, such as Shift with an arrow, used to end the game. A turn taken on the page now gives back the free action and starts a new countdown.
- C4 built: the drawn town map. See [travel](travel.md), "C4 built". Checked the drawing at 40 and 76 columns and the page at 1300 and 375 pixels, with a trip chosen from the page's list.
- G1 step 1 built: the new-game menu, before the preview. See [release and tools](release-and-tools.md), G1. Played by arrow keys at 40 columns and by page buttons at 1300 and 375 pixels. Fixed on the way: the pack list left out packs whose folder is a link.
- Days played for C8: work, talk and sleep on the page at 1300 pixels and at 120 columns; a purchase, a meal, talk, a hand of poker and sleep on the page at 375 pixels; a purchase, a meal and talk, and a hand of poker in another town, at 40 columns. A real screen reader is still untested.
- C3 built: one free action a turn on hard and above, with the countdown left running. See [difficulty](difficulty.md), "The owner's answers".
- The adult packs' stage, regulars and rooms upstairs are built. See [mods](mods.md), 19 December 2026.
- Step 9 is finished (19 December 2026): the constants and the tests on full towns are in the [full-town clean-up](full-town-cleanup.md), steps 5 and 7, and the playtest build is in [release and tools](release-and-tools.md), G5.

## Settings, Back and tips (owner, 20 December 2026)

- **Settings keep their place.** Changing one, such as the narration or the text size, used to go back to the start of the menu each time. It should stay on the same list, on the page and in the terminal's own menu.
- **Back is easy to reach** on long lists.
- **Tips:** more of them, and one switch to hide them all, for players who know the game.

**Built 20 December 2026.**
- A choice in Settings is marked to stay (`tips.go`, `staying`). The page, its pop-up and the terminal's own menu open the same list again after it, scrolled to the same place.
- Back stays at the top of the panel while the list scrolls. In the pop-up it was already at the top.
- Settings, waiting and saved games have tips now. "Hide the tips" in Settings, or `tips off`, hides them all: the words beside choices, the notes after commands, and the notes on the page's buttons. It's kept with the player's settings, like the font.
- Checked: build, vet and short tests for cmd/sloptown and internal/view, and the real page in Chrome, changing the narration, text size, colours and tips one after another.

**Settings in groups (owner, 24 December 2026: "the setting page needs some sub menus, it has gotten kind of big").** Settings opens to four lists, each with its note, and a list with nothing in it isn't shown:
- *The game*: difficulty and saving, the map key, and the Creep Sheet where the level allows it.
- *How turns are told*: narration, emojis, private evenings, and the slotted words in {}.
- *The look of the page*: fonts, text size, colours, your figure, animations.
- *At the top* (owner, 28 December 2026): a Settings button at the top of the page while playing, and a Settings fold first on the new-game screen (`cmd/sloptown/start_settings.go`) with the colours, text size, font, emojis, where the game opens and slot resolution. Kawaii is softer and dimmer than it was.
- *Playing*: playing cards yourself or not, the mouse, the clock, the tips, and slot resolution, which now has a note of its own, as the easy level asks of every command.

Each setting still stays on its list once changed. `TestSettingsComeInGroups` checks the groups, their notes and where each setting is. Checked: build, vet and the short tests for cmd/sloptown. Not yet seen on the real page.

## Clock and temperature (owner, 20 December 2026)

The clock was built on 20 December 2026 (`clock.go`); temperature waits for a number to show. "we need to be able to switch between military time and regular time, same with Fahrenheit and Celsius when we do weather and temp and climate."

- **The clock.** Settings, `clock 12` and `clock 24` (or `regular time` and `military time`). It starts on the 24-hour clock. A setting for 24-hour (19:05) or 12-hour (7:05 pm), in the terminal, on the page and under Settings, kept for next time like the colours. It covers every time the player reads: the clock, what people say ("At 19:05, I…"), shifts and opening hours, the recap and the journal, and the Creep Sheet.
- **It's only how a time is shown.** The town keeps its own minutes, so no save, rule or roll changes, and two people looking at one town can each have their own. Printouts and transcripts stay on the 24-hour clock, and so do exported journals and books for now.
- **Typing** takes either, whatever the setting: `wait until 19:00` and `wait until 7pm`. Both are, and so are `7:30 pm`, `midnight` and Wait until a time in the menu. On the 12-hour clock, `wait until 7:30` asks whether it's morning or evening and never guesses.
- **Checked:** 20 December 2026, on `54371c9f`: `go vet` and the short tests for simulation, view, cmd and storage all passed.
- **Temperature.** The weather is told in words only, with no degrees anywhere. When weather, temperature and climate give a number, it follows a setting of its own, Fahrenheit or Celsius, by the same rules: one unit kept inside the simulation, turned into the other only as it's shown.

## Era and climate in the new-game menu (owner, 21 December 2026, by the question tool)

Today the seed picks the era (present, historical or future, and a setting within it), and climate isn't built. The new-game menu gains two choices, **Era** and **Climate**, each with Surprise me so the seed can still pick. Climate is built with it (cold, temperate, hot, dry, wet; a seeded pick fitting the town's reason nobody leaves and its region) and feeds the weather's words, gardens and growing, birds and wildlife, and gathering. Planned for the slang and era-words step, right after follow-ups ([roadmap](roadmap.md)).

### Whose game it is, in the list of saved games (owner, 26 December 2026)

The owner: "when loading a save the character's name needs to be there." The list of games now names each one's character: "Go on with Town 3: Bob Mandowny, last played 26 December, 10:17". The name is read from the save without opening the game (`storage.PlayerName`, read-only), and a save it can't read is listed as before. Checked on the owner's four saves, which all gave names. Test: `TestLaunch` looks for the character's name in the list.

### A new name at the council (owner, 26 December 2026)

The owner: "user can change their name at the town's council, but it costs money, just a little." At the town hall while it's open, `change my name to NAME` has the clerk write the new name in the book for a small fee: 1.50 to 4.00 in pence or cents, or two to four in whole money, by the seed, and nothing in a town without money. The fee goes to the council's takings, with its tax, like any sale. The name is kept as typed, capitals and all. It must be letters, with spaces, hyphens or apostrophes between, up to 40 of them. It can't be the name you have already, nor anyone else's in town, and you need the fee in hand. In the hall's menu it's "change my name to…", typed the rest of the way, with its // note. The rule is the same for townsfolk, though none choose to yet (`rename.go`). Tests: `TestANewNameAtTheCouncil`, which checks the fee, the money kept whole, the refusals and the save, and `TestANewNameKeepsItsCapitals`.

## Play panel cleanup

The page uses Play and Terminal. The six everyday groups are People, Go somewhere (including Work), Look around, Free time (including waiting and planning), Look after yourself and My things. Nearby choices and current events can also appear. Settings stays in the header. Use the existing command tree for the terminal. Map selections now open in the Play column or inline on the phone. Gift buttons focus Cancel before a second press can transfer a belonging.

Built the local executable. JavaScript syntax, vet and short tests for internal/view passed. Tested the panel functions with sample menu entries in isolated browsers at 1440 and 390 pixels. Both showed six groups, a nonmodal panel in the page and Cancel with zero gift submissions. Still check a live town with a real gift, conversation and screen reader. Sound, combat and wider command consistency remain separate work.
