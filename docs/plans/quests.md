# Quests

Status: the first quest is built (30 November 2026, content version 63, `questVersion`). The rules are in `internal/simulation/quests.go`. It builds the owner's [mirror item](stats.md#the-mirror-item), and gives the mods a starting point for tasks, quests and adventures ([mods](mods.md#careers-skills-and-adventures-dropped)).

## What a quest is

A resident asks for help with something and gives something back. Quests follow the project's rules:

- **The same rules for everyone.** Any character can ask someone if they can help, any character who was told can bring the thing, and anyone who carries the reward can use it. Residents don't go looking for work yet, so in practice the player is the one who does.
- **Nothing forced.** Nothing announces a quest. The player finds one by asking, “Is there anything I can help you with?”, and can miss it entirely.
- **Remembered, not tracked.** A request is something the character heard. The `tasks` command lists the ones they heard and haven't done, in their own words. It takes no game time, like `places`.

## The mirror quest

Every new second-table town has one:

- **Who.** The seed picks the resident who keeps the keepsake: the worker, the porter, the guest or the clerk. It is in their pocket, out of sight.
- **What it is.** The seed also picks the keepsake itself (owner request, 30 November 2026: everything is procedural, with a seed). It can be a pocket mirror, a brass compass, an old pocket watch, a silver locket or a tin kaleidoscope, and each shows its owner themselves in its own way: the compass needle swings round to point at you, the watch's hands show you instead of the time. Each has a stable ID that a save records, so a mod can add its own. Towns made on version 63 or 64 keep the pocket mirror.
- **What they want.** The seed picks one thing from a short list. Every entry is something a new town can supply: the wooden spoon in the crate, or a mint sprig harvested from the planter. Each entry has a stable ID, which is what a save records, so a mod's list can add to or replace it later, as with the basement reasons.
- **Asking.** Asked “Is there anything I can help you with?”, the resident says “If you could bring me a wooden spoon, I'd give you my old pocket mirror. I hardly use it.” Anyone else says “Not right now, thanks.”
- **Giving.** `give ITEM to NAME` hands something you carry to someone within reach. A new action, usable for anything. If they asked you for it, they smile and hand you the mirror; they're pleased, and like you a little more. Given without being asked first, it's only a gift, and they keep the mirror.
- **Afterwards.** Asked again, they thank you once more, or say someone else already brought it.
- **Using it.** `use compass`, `use watch` and so on (or `look in mirror`) takes one minute and shows your own hidden numbers, the same as the developer `profile`: the five traits, emotional endurance and how much is spent, feelings and mood. Strength, intellect, charm, coordination and perception are listed first, and other stats will join them as they are added.

## The workers' jobs

The owner asked on 30 November 2026 that an outgoing or introverted worker or porter can still do their job. They can: personality changes how someone talks and recovers from people, never their work routine. A test runs the workers through three hours of a working day at outgoing 1, at 10, and worn out by people, and they walk the same routine each time.

## Next

- More quests, from more residents, with wants that need more than one step.
- Residents who take on requests themselves.
- Quests from mods, through the content loader.

## Results

- **Simulation.** Over 24 seeds every town had one mirror quest, held out of sight, with at least three different residents keeping it and both wants drawn. Older and plain practice towns had none. For each want, asking the clerk got “Not right now, thanks.”, and asking the guest got the request, which then appeared in the player's tasks. Giving the thing handed over the mirror, pleased the guest and raised their liking for the player, and cleared the task. Asking again got thanks. Using the mirror took one turn and listed the player's own traits, endurance, feelings and mood. The finished quest saved and restored. Giving the thing without being asked was only a gift, giving it twice failed, a spoon couldn't be used, and nobody could use a mirror in someone else's pocket. The clerk did the quest by the same rules as the player, and the guest then told the player someone had already brought it. Saves with an unknown want, a lost reward, a quest done by someone never told, a giver who isn't a person, someone told twice, or a mirror on a door were rejected. The workers' routine was identical at outgoing 1, at 10, and worn out. [Simulation checks](../../internal/simulation/quests_test.go)
- **Existing tests.** The new line is fourth in the talk menu, so four terminal tests that chose a line by number now choose the next number. Quests do nothing before version 63, so tests that move a new town to an older version keep them.
- **Terminal.** `give ITEM to NAME` parses next to `give my number to NAME`, and `use` and `look in` use something carried. `tasks` lists the requests heard. [Terminal tests](../../cmd/sloptown/quests_test.go)

The `go test ./...` suite (internal/simulation 102 s) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### The keepsake varies (30 November 2026)

New second-table towns use content version 65 (`keepsakeVersion`). The seed picks the quest's keepsake from five kinds, each with its own words when used. Its entity is `keepsake` in new towns; version 63 and 64 towns keep their `mirror`.

Results:
- **Simulation.** Over 24 seeds at least four of the five kinds appeared. Each kind, used, gave its own line followed by the player's numbers. An unknown kind was rejected, and an item with no kind recorded read as the pocket mirror. [Simulation checks](../../internal/simulation/quests_test.go)
- **Existing tests.** The quest tests now find the keepsake by its new ID, and fix it as the pocket mirror where they check exact words.

The `go test ./...` suite and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.
