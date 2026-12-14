# Where this is going

The owner's purpose for Slop Town, recorded 10 December 2026.

## The goal

1. **Finish Slop Town.** That means:
   - a rich set of mods that all work together;
   - a straightforward, well-documented way to make packs and mods;
   - multiplayer that works well;
   - play that is fun.
2. **Release it free and open source.** Slop Town stays under GPL-3.0 and goes out as a free game on a major PC game store.
3. **Let others take it further.** Because it's open, anyone can bring Slop Town, with its bundled mods, into another game that allows modding, or into a self-hosted online-game server.
   - **An overlay on the host game.** Slop Town would lie over the host game's conversations, and its actions if the integration is deep enough. NPCs would gain everything a Slop Town NPC can do, and the host game's own actions would still be there.
   - **Its own packs per town.** Slop Town would load into whatever town the player is in, with a different set of packs for each town.
   - **Players' own packs.** Players could make their own packs, inside jokes with their friends included.

The owner won't build those integrations. Making Slop Town easy to bring into other games is the aim, and building them is up to whoever wants to.

## What this means for the design

- **The simulation is what goes on inside people's heads.**
  - What a character knows, feels, wants and decides is the part worth carrying into another game.
  - Screens, the terminal and its layout are only ways of showing it.
  - Rules stay in `internal/simulation`, which knows nothing about how it is shown.
- **Townsfolk can do and achieve as much as the player** (owner, 14 December 2026), wherever possible. Same rules was already the rule; this goes further: anything the player can do or reach (buy, earn, learn a skill, win a game, finish an errand, take a council seat, solve a mystery, reach a life goal), a townsperson can too, by their own nature and the seed, without the player. Where a townsperson can't yet, that's a gap to close, not a design choice. An audit lists every player action and achievement and whether townsfolk do it, and the gaps are closed one at a time, starting with what changes the town most.
  - **A first look (14 December 2026), to be confirmed in play.** Townsfolk already read and study, sit down to cards and poker, start football and cricket, perform when skilled, work toward life goals, buy in shops, call or fetch the law, post and answer letters, and fight. Likely gaps:
    - **Solving a mystery.** Anyone can accuse, but no townsperson seems to piece the clues together and do it.
    - **Joining the law.** Anyone can ask at the station, but townsfolk don't seem to.
    - **Helping with errands and held-up deliveries.** Errands are done by the player; a kind or bored townsperson could take one on.
    - **The master's lessons, and drilling** with an officer.
    - **Each new feature** (shops, the council, the hospital, sports) ships with townsfolk doing it from the start.
- **Time is in ticks.** The simulation counts time in ticks, a minute of town time each. An integration translates ticks into however time works in the host game.
- **People and places can come from outside.**
  - Today every town is made from a seed.
  - New features should also work when the people, buildings and town are given instead, the way a host game would supply them. Slop Town then adds the inner life.
- **The grid gives people somewhere to be.**
  - Slop Town's grid of squares is its own, a tabletop-style map.
  - An integration needn't carry it over. Rules should reason about places where they can: this street, this shop, within earshot. Exact squares should matter as little as possible.
- **Running beside another program.** A likely shape for an integration is a Slop Town program running beside the host game, with a thin mod talking to it locally. That is the same shape as a multiplayer server, so work on one helps the other.
- **Speed.** A host game has less time to spare than the terminal.
  - Level of detail ([big town, step 3](big-town.md)) keeps big towns cheap.
  - An importer may cut features to keep up. Slop Town itself keeps them all.
