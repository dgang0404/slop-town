# AI adapters

Roadmap item G8. Written 16 December 2026, when the owner decided to plan it now and build it **before** the store release ([master design check](master-design-coverage.md), gap 1). Not started.

The game is whole without an AI, and stays that way. An AI, local or in the cloud, is an optional extra that can word things more freely and read unusual commands. It never decides anything: it proposes, and the simulation checks.

From the [master design](../design/Slop_Town_Master_Design_Revised_v7.docx): 3.2 to 3.4, 11.5, 14.6, 25 and 38. From [AGENTS.md](../../AGENTS.md): AI adapters submit proposals for the simulation to check, and accepted proposals are recorded as events.

## The rules

- **The simulation decides.** An AI can't make someone fall in love, move a thing or make something happen. It can only word what the simulation has decided, or propose an action, which goes through the same checks as a typed command.
- **The same packet as the catalog.** The AI gets the same scene packet the word catalog gets (master design 38.4): the place, the time, who is there, what each person knows, what the player has seen, and what the line is for. It never gets more than the player's character could know, or more than the speaking person knows.
- **Every claim backed.** Each fact in an AI line must come from the packet, or from what that person believes, including their lies (38.5). Anything else is rejected, and the catalog's line is used instead.
- **Recorded and replayed.** Every accepted AI line is saved as an event with its seed, tick, prompt and model. A replay uses the saved line instead of asking the model again, so a seed and its log replay exactly (3.3). Rejected lines are logged for debugging and never replayed.
- **Never needed.** With no AI, the game plays the same, worded by the catalog. With an AI that is slow, stalls or fails, the catalog's line is shown and play goes on. On timed hard mode the countdown never waits for a model.
- **Player text is data.** What the player types goes into a prompt as content to interpret, never as instructions (25).

## What the AI may look up (master design 11.5)

The full history is never sent. For a person's line, the adapter fetches from that person's notebook, in this order, until the budget is used:

1. Who they are: their nature, voice and job.
2. How they feel now.
3. Their tie to the player.
4. Recent conversations.
5. Past experiences that bear on this moment.
6. Important long-term memories.
7. Town events they know of that bear on this moment.

Recent and relevant beats old and unrelated. This is the "RAG" in the design: looking up the relevant bits, never handing over everything. The notebook stays the record; the AI keeps no memory of its own between calls.

## Privacy (master design 25)

- Before cloud use is first turned on, the game says plainly what is sent (names, notebook excerpts, what the player typed) and to whom. Cloud use can be turned off at any time.
- Keys are stored outside saves, and never go into shared seeds, saves or presets.
- The AI log is local. The game offers to wipe or redact it before a save is shared.

## The steps

1. **The proposal gate.** A structured proposal format, the checks against world state and knowledge, and the event that records an accepted one. Tested with a fake model that returns fixed lines, some good and some that break the rules.
2. **Wording through the gate.** The scene packet goes to the adapter; the line comes back, is checked fact by fact, and is shown or replaced with the catalog's line. The marked copies show `⟨ai⟩` for an AI line.
3. **Look-up.** The notebook retrieval above, with a budget per call.
4. **A local model.** An adapter for a model on the player's own machine (the design names Ollama and llama.cpp, with a very small model as the first test), run in a separate process so the simulation stays offline and light.
5. **Cloud models.** Adapters for cloud providers with the player's own key, behind the notice above.
6. **Reading unusual commands.** When the parser doesn't understand, the AI may propose what the player meant, as an action for the simulation to check (14.7).
7. **Choosing a model per job.** Different models for wording and for reading commands, chosen in the menu.

## Questions for the owner

- Which local model setup to support first. Adding any dependency is asked first (AGENTS.md).
- Whether the AI words only talk, or also descriptions and the narrator.
- Which cloud providers, if any, at the release. The player pays with their own key; the game itself stays free.

## Results

None yet.
