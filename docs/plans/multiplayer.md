# Multiplayer, and the server

Status: planning only, nothing built. Written 20 December 2026 from the owner's notes and answers. Multiplayer itself is step 27 of the [roadmap](roadmap.md); the owner agreed that day not to bring it forward. How the clock, waits and time limits work on a server is already answered in [the big town](big-town.md) ("The server"), and difficulty in parts is in [difficulty](difficulty.md). This plan adds autopilot and where the server runs.

## Autopilot (owner, 20 December 2026)

When a player is away while others play, their character goes on living "just like how all the other NPCs are currently working": by their own nature, as a townsperson would do right now. The plans already said that an away player never holds the town up. This says what their character does meanwhile.

- **The same rules, not a copy of them.** Townsfolk choose what to do by their nature, needs, work and ties. Autopilot hands the player's character to those rules, so whatever townsfolk learn to do, autopilot can do.
- **Settings the player can choose,** kept few:
  - go to work;
  - see friends;
  - spend money;
  - play it safe.
- **Nothing big without the player** (agreed by the owner, 20 December 2026). Autopilot never:
  - marries, gets engaged, breaks up or goes into close company;
  - takes or quits a job, or moves home;
  - starts a fight, or commits a crime;
  - agrees to anything a pack marks as needing the player's own yes.

  Asked for one of these, the character puts it off, in words that fit their nature, and the player hears about it when they're back.
- **While you were away.** Coming back gives a short account of what the character did, who they met and what's waiting for an answer. Only what the character knows.
- **Taking over** happens at the next tick, wherever the character is. Nothing is undone.
- **Others aren't told** it's autopilot by the narration. Whether other players see a mark is a question for the step.

**What it needs first:** the rules assume one player in about 160 places (`playerID()` in `internal/simulation`). Those have to ask "is this a player?" before two people can play, and autopilot needs the same change.

## The EliteDesk (owner, 20 December 2026)

This computer's memory is faulty (see `AGENTS.md`). The owner has an EliteDesk with one unused project on it, and asked whether the game and its tests could move there. There are three separate jobs, in this order:

1. **Run the tests there.** The code is copied over, the tests run there and the result comes back. Small.
2. **Play a solo game there from this computer.** The game runs there and its page opens here, through a private connection between the two. The page answers only the machine it runs on, and stays that way: no open port on the network. The save moves by copying it, with the original kept. Small.
3. **Real multiplayer.** Step 27, as planned (26 until 21 December 2026).

**Before any of it:**
- Test the EliteDesk's memory, even though the machine is new. A second faulty machine would be worse than one that's known.
- Check its memory size, cores and system. The short tests use several gigabytes when two packages run at once.
- Keep to a user account and folder of its own, so the other project isn't touched.

**Done when:** the short tests pass there twice in a row, and the owner's own save opens there and plays from this computer.

## How joining and moving between towns works (owner, 21 December 2026)

- **Make a character, then pick a server.** A player only creates their character; then they choose which server to join. Each server runs its own town.
- **Servers differ.** Each server sets its own town: its mods and packs, era, climate, size and the rest of the new-game choices. Some servers are 18+ (they run adult packs, behind the age warning) and some aren't.
- **Playing as somebody else in the same town** (owner, 27 December 2026): built in single player, for as long as they're both alive (carry_on.go): `play as NAME`, or "Play as somebody else" in the menu, which asks first. The one left lives on as any townsperson does, and can be gone back to. In multiplayer it works the same: the one left is on autopilot, by the rules above. A character another player has made is theirs, and nobody else can play them.
- **Moving to another town.** A player can leave their town and go to a different one, on another server. The way between is **safe transport**: the character travels, and arrives in the other town like any newcomer, the same for townsfolk and players where townsfolk travel too.
- **Taking a character to another town, or into the Underslop** (owner, 22 December 2026): a player can take their character from one town and load them into another town, or into the Underslop. Besides that, players who only want the Underslop start in **the barracks** (below), with a new character. In multiplayer the character moves across, as above. **In single player the old town is destroyed** when the character moves to another town, so one character is never living in two towns at once and a town can't be kept as a spare copy.
- **Between servers with different Underslops** (owner's question, 22 December 2026; proposed): every server has its own Underslop, made from its own seed and kept for as long as its game goes on. The maps never travel; **the character does**: who they are, their stats and skills, what they carry. A character can arrive by the menu (safe transport, above) or from the Underslop, coming up the deep road into the other server's Underslop and town, as the payloads between servers do after the release.
- **18+ stays closed** (owner, 22 December 2026, by the question tool): a character from an 18+ server never goes to a server that isn't 18+; they stay in the 18+ world, their own server and the barracks. **No payloads go from an 18+ server to one that isn't**, either. It's a closed loop, so nothing from the adult packs reaches a town without them. (The store-at-home rule proposed earlier for carried things was dropped the same day.)
- **The barracks** (owner, 22 December 2026, by the question tool): the starting place for players who only want to work in the Underslop. A **safe zone and lobby, in first person**, where no monster comes, where they meet, form parties and set off. There can be **many barracks**, opened as more players come so none gets too full, so they grow with the number of players on the servers.
  - **Its shop and the money** (owner, 27 December 2026): missions are paid there, it sells only basic things at high prices, and there's no trading board anywhere ([the barracks, the town and the money](mods.md#the-barracks-the-town-and-the-money)).
- **When the way is shut.** If the other server has a problem, or the town is 18+ and the player isn't allowed in (a child's account, or no age check), the game says the transport there isn't safe right now, in the game's own words, and the character stays where they are. The age gate is the real reason; the story is only how it's told.
- **The tunnels are separate.** Safe transport isn't the deep road: the deep road pack's tunnels are an 18+ pack's escorts and repairs through the slop. Its wireframe maze looks the same in every era and climate, so it can join any two towns.

## No Creep Sheet (owner, 27 December 2026)

There's no Creep Sheet in multiplayer, on any difficulty: nobody reads what goes on inside other players or their friends. It stays in single player, on easy and medium. `creepAllowed` (`cmd/sloptown/creep_sheet.go`) is the one place that allows it, so a server turns it off there, and its command, menu entry and page go with it. Not built: it comes with multiplayer.

## Friends (owner, 22 December 2026)

- **Friend requests and invitations** between players: a request to be friends, and an invitation (to a town, a party, a plan) once you are.
- **Earned first.** A request can only be sent after a few interactions together in the game (talks, plans kept, time spent), so friendships are built in play, by the same rules as townsfolk's bonds ([relationships](relationships.md)), never handed out. How many, and which count, is settled when it's built.
- Typed words between players come as free lines, now and then, 0 to 3 a town day ([rich talk](rich-talk.md), "Your own words, now and then").
- **Typed words are for multiplayer only** (owner, 27 December 2026). They're switched off in single player (`typedWords` in `cmd/sloptown/typed_off.go`); a server switches them on. Slurs are always refused, swear words unless the server has the expletives pack, and the typing box says townsfolk only catch some of it.
- **Only between real Slop Town friends** (owner, 27 December 2026). Two steps, in this order:
  1. **Friends in the game first:** friends or closer, each for the other, a couple, or family (`bonded` in `internal/simulation/free_lines.go`, built). Knowing someone's face isn't friendship, and neither is having their address or number.
  2. **Then a server friend request,** which either may send once they're friends in the game. Accepted, they're real Slop Town friends, and typed words open between the two of them. Not built: it comes with multiplayer.
- **Nobody ever has to accept one** (owner, 27 December 2026). Without it the two are friends in the game all the same: they talk in the game's own lines, go into the Underslop together, and get every bonus their closeness gives. A player can keep to the game's own lines for good and lose nothing by it, and the game doesn't press them.
- **Nobody knows who's a townsperson and who's a player** (owner, 27 December 2026). The game never says, so a server friend request is a guess: it can go to anyone who's a friend in the game, townsfolk too. If it's accepted, you know they're a real person. Sent to a townsperson, nothing happens: they never reply, and that's all. Not built: it comes with multiplayer.
  - **What follows from it** (proposed, to check when it's built): a player who says no, or leaves it, looks exactly the same as a townsperson who never replies, and the sender isn't told which. The offer to send a request comes up for everyone by the same rule. No list, name, map mark, pause or message may give a player away: a player who's thinking or away is seen doing something ordinary, as townsfolk are, and one who leaves is carried on by the game.
- **No free lines for players under 18** (owner, 23 December 2026). In multiplayer, a player under 18 never gets free lines: they talk only through the game's own lines (acts, topics and tones), and nobody's typed words reach them as typed words either; a free line said near them reaches them only as the townsfolk would retell it. The same age check that guards the grown-up packs decides it.

## Later: payloads between servers (owner, 21 December 2026)

After the store release, once there are enough players and several servers: the deep road pack's tunnels ([mods](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026)) could link one server's town to another's. Towns send and receive payloads and get different things from each other.

- **How it could work:** the sending server records a payload leaving (what, who escorts it, which town it's for). The escort's trip is played where they are. On arrival the receiving server checks it as a proposal, like anything from outside, and records it as an event. Neither server trusts the other's world state, only the exchange.
- **Why towns send them: eras and materials** (owner, 27 December 2026). Each town has the [materials](materials.md) of its own era and place: there's no plastic in the twenties, and salvaged alloy comes only after the floods or in a colony. So towns send payloads to get things from other eras, made of materials they can't make themselves. "This is what will make it cool, having different servers and sending payloads."
  - What arrives keeps its material wherever it goes, so a plastic cup in a twenties town is a rare thing, looked at and talked about (proposed).
- **A tax on payloads** (owner, 27 December 2026). A payload sent through the Underslop is taxed, and that tax pays the players for their missions ([the barracks and the money](mods.md#the-barracks-the-town-and-the-money)). So the more the towns trade, the more work and pay there is down there.
  - To settle with the owner when it's designed: how big the tax is, whether the sending town, the receiving town or both pay it, and whether some of it goes to the towns' own budgets.
- **What it needs first:** multiplayer itself (step 27), the deep road pack (step 25), and a way for servers to find each other that the owner agrees (no paid services without asking).
- **Load into any town** (owner, 21 December 2026): with several servers, a player could choose to play in any of their towns, not only one.
- **Monuments in the tunnels and looking inside payloads** (owner, 21 December 2026): the tunnels between servers' towns could have monuments, and the player or townsfolk on an escort can look inside the payload to see what's in it (see [mods](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026), "Looking inside a payload"). What a monument marks or shows is to settle with the owner when this is designed.
- Not designed in detail; it waits until there are players to make it worthwhile.
