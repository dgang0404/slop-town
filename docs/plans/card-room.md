# The Card Room: ten card games as a pack

Owner request, 15 December 2026: a card and casino pack with the top ten games, not every card game there is. Saved as a plan for when the [casino](casino.md) is built. Not started.

## Where it fits

- **Built already, in the base game:** euchre, bridge, Texas hold'em and chess ([hobbies and play](hobbies-and-play.md), steps 5, 6 and 10). They share the game window (`game_board.go`), "let my character play" (`autoplay.go`), townsfolk gathering at a table (`cards_gather.go`) and one hidden cards skill.
- **Planned for the base game:** the casino's roulette, slot machines and blackjack ([casino](casino.md)), after [money](money.md).
- **This pack adds ten more games.** Euchre, bridge and hold'em each have their own deck and shuffle today, so the first step is a shared card core in the base game. That's foundation work that the pack, and any later card pack, builds on.

## The ten games (owner, 15 December 2026)

| # | Game | Why it earns a place |
|---|---|---|
| 1 | Hearts | Four-player tricks; reuses the trick code from euchre and bridge |
| 2 | Spades | Partners and bidding; reuses bridge's bidding ideas |
| 3 | Whist | The old classic; suits the historical towns |
| 4 | Cribbage | The pub game for two, with a pegging board |
| 5 | Gin Rummy | Two players, making sets and runs |
| 6 | Crazy Eights | Easy family game; town children can play |
| 7 | Go Fish | For families; remembering who asked for what uses the memory system |
| 8 | Cheat | Bluffing; ties into the lying and lie-spotting the town already has |
| 9 | Klondike solitaire | Something to play alone at home on a quiet evening |
| 10 | Baccarat | A casino table game beside blackjack and roulette, with the same house edge |

Runners-up, if the owner swaps any: five-card draw and seven-card stud (cheap, since they reuse hold'em), Canasta, President, Pinochle and Scopa.

## When

After the casino's steps (which wait on money and the game window). The research below needs no code, so it can run any time an agent is free (roadmap stream E).

## The research prompt

Paste this into a fresh agent on its own branch.

```
Slop Town — the Card Room pack: research and plan (no code)

Goal: plan an optional pack, "The Card Room", that adds ten traditional card games, and the shared card core they need. Research and documentation only: don't change code or gameplay.

Read first: AGENTS.md; docs/plans/card-room.md (this plan); docs/plans/roadmap.md; docs/plans/hobbies-and-play.md (steps 5, 6 and 10); docs/plans/pastimes.md (autoplay by roll, the game window, talking while you play, a fight at the table); docs/plans/casino.md; docs/plans/money.md; docs/plans/mentors.md; docs/plans/mods.md ("mods work together"); docs/plans/big-town.md (level of detail); docs/decisions/0004-free-and-open-content.md.

What exists (check it, cite files and functions):
- Built: euchre (internal/simulation/euchre.go), bridge (bridge.go, bridge_play.go), Texas hold'em (holdem.go), chess (chess.go). They share game_board.go (the game window), autoplay.go (let my character play), cards_gather.go (townsfolk gathering at a table) and one hidden cards skill.
- Each card game has its own deck and shuffle. A shared card core (deck, seeded shuffle, deal, hands, hidden and public cards, tricks, legal moves, scoring hooks) is the first win, and euchre, bridge and hold'em should move onto it without changing a single printout.
- Check whether the casino (roulette, slots, blackjack: docs/plans/casino.md) has been built by now, and plan Baccarat to fit beside it.

The ten games: Hearts, Spades, Whist, Cribbage, Gin Rummy, Crazy Eights, Go Fish, Cheat, Klondike solitaire, Baccarat. For each: players, deck, rules (from public-domain or openly licensed sources), how townsfolk decide (by seeded nature, skill and memory of cards they saw, never cards they couldn't see), how it reads in the terminal with Up/Down + Enter and a screen reader, what it reuses from the core, effort, and tests.

Fit the town, don't build beside it:
- The same rules for the player and townsfolk. Hidden skill is never shown as a number. Every tendency (bluffing, risk, memory, how fast they learn) is a seeded range per person.
- Townsfolk get better by playing, including games the player never sees. Card nights, favourite games, rivalries, teaching a game and gossip about a big win all go through the existing feelings, memories, notebooks and talk, not a separate system.
- Play by hand or by roll, and change it at any time while playing. The game window. Talking at the table. A fight at the table spoils the game.
- Stakes use money with the reserve nobody can bet; the casino edge is 52% with the seeded lucky item.
- Games far from the player cost less to run (a result by roll), but any game the player plays or watches follows the real rules.
- The pack adds games as data and registered rules; it talks to the base game only through shared systems.

Open-source research: look at existing card-game engines and Go hand evaluators for ideas. Record the licence of each. Only MIT, BSD, Apache-2.0, CC0, CC BY or CC BY-SA, per decision 0004. Prefer writing our own Go; add no dependencies without the owner's say.

Docs rules: never name other video games in any doc, and don't hint at them. Audience interest may be estimated, but by kind of game, without titles. Traditional card games may be named.

Tests: the normal go test suite runs a few seeded games per game. Large statistical runs (thousands of games, skilled versus unskilled) go in a separate developer command, not go test.

Deliverables: fill in docs/plans/card-room.md (findings, the core's design, the ten games, NPC play, steps with acceptance checks, research appendix, questions for the owner), and update its item in docs/plans/roadmap.md. Commit on your own branch; never push. Mark clearly what exists, what's proposed, and what needs the owner's decision.
```
