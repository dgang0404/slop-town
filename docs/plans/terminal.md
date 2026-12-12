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
