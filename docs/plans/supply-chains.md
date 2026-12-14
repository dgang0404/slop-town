# Supply chains

Status: a design for the owner to agree, written 13 December 2026. Nothing is built yet.

## What the owner wants

The owner's idea, 13 December 2026:
- The food eggs reach people through a **supply chain of three parts**. There are always three, and what they are is procedural, drawn by the seed.
- A chain can be **interrupted**, and it can be **streamlined**. That should make the town feel alive and different each game.
- In the end the same three-part chain should reach **other goods, tasks, quests and other parts of Slop Town**, perhaps through the workers that businesses already have.

## Why

Today one laying coop on the main street fills itself each morning with enough eggs for the whole town ([food and sleep](food-and-sleep.md), step 2). In a large town of 159 that is 171 eggs in ten kinds, appearing from nowhere at six o'clock. It works, but nobody does anything to bring it about, nothing can go wrong with it, and there's nothing to notice, talk about or help with.

A chain gives people:
- work worth doing;
- things to see and talk about ("the grocer's out of eggs again");
- small troubles that become optional tasks, found by asking, never announced ([quests](quests.md)).

## The shape

Every chain has three links:

1. **Source**: where the thing comes from. For eggs, that's a coop with its keeper.
2. **Carry**: getting it from the source to where people get it. For eggs, a carter or porter takes the crates round.
3. **Hand out**: where people get it. For eggs, that's a shop that stocks them, or a stand on the street, and then larders at home.

Every good has three links, but each town's links are its own, drawn by the seed from the pack's lists:
- **Where.** Each source has a place: a coop behind a house, a small farm at the end of a side street, or a hen-house in a yard. Each hand-out has a place too: the grocer's, the corner shop, or the street stand.
- **Who.** Each link is a job held by townsfolk, usually helpers and hands at existing businesses (`staff.go`), so a big town has several people on each link. The same person can't hold two links of one chain.
- **When.** The source is ready by a seeded hour, within a range. The carry runs in a seeded window after that. The hand-out opens with its shop's hours.
- **How much.** Each source yields a seeded amount within a range, and the town's sources together cover the town, with a seeded margin over or under. A lean town is possible; a starving one isn't, unless a mod makes it so.

The chain lives in the simulation (`internal/simulation`), as places, jobs and things that move. It reasons about places (this coop, this shop, the street between them) rather than squares, so an integration can give its own farms and shops.

## Interrupted

Any link can break for a time. Each kind of break is a seeded chance, with seeded lengths:
- **The source.** The keeper is ill, grieving or off for the day; the animals lay less in a cold snap; or a coop is left open and something gets at it.
- **The carry.** The carter is late or off, a crate is dropped, or a crate goes missing. A theft is the law's business ([law and combat](law-and-combat.md)); with no witness it stays a mystery.
- **The hand-out.** The shop is shut for the day or runs out early.

A break is felt down the line. Shelves run short, larders fill less, and some people go without breakfast; hunger already has its rules ([food and sleep](food-and-sleep.md), step 6). People notice and say so in their own words: the shopkeeper who's waiting, the keeper whose hens are off laying. What they say passes on like any other account. Nothing announces it; the player finds out by being there, by asking or by hearing it from someone.

A break mends itself in time: the keeper comes back and the carter turns up the next day. So doing nothing is always allowed.

## Streamlined

A link can also get better, by anyone, with the same rules for the player and townsfolk:
- **Lending a hand.** Anyone can offer to carry a crate or help at the coop. Today's "Could I lend a hand with the work?" leads into it.
- **Another pair of hands.** A link that keeps breaking can take on another worker, as businesses already take on helpers.
- **A better way.** A shorter route, a second coop or a bigger crate. Each one is seeded, has a cost or a wait, and is discovered by people who work the link, or by the player who helps there often.

A streamlined link is steadier and quicker. That is felt the same way: fuller shelves, people going without less often, and a good word for whoever helped ([trust earned](narration-engine.md) already counts help given).

## Tasks and quests from chains

A break is where optional tasks come from. These are tasks a person asks for only when it's true for them:
- the grocer, short of eggs, asks someone they trust to fetch a crate from the coop on Kettle Street;
- the keeper, who is unwell, asks a neighbour to see to the hens;
- the carter asks for an extra pair of hands on a long round.

Each one uses the quest rules: asked, remembered in the character's own words, never tracked by the game, and missable. Townsfolk can take them on too, once they look for work.

## Other chains

The same three links can carry other things, each defined in a pack as data: source, carry, hand-out, with the places and jobs to draw from. A few examples:

| Good | Source | Carry | Hand out |
|---|---|---|---|
| Food eggs | coop and keeper | carter | grocer's or stand |
| Bread | mill (flour) | carter | bakery |
| Books | the post (parcels) | postmaster's round | bookshop or library |
| Letters | writer | postmaster's round | the post box at home |
| Mint and herbs | planters and gardens | whoever picks | the café or the table |

Not everything needs a chain. A pack decides which goods have one. A town can also be given its chains from outside, by an integration, like its people and places.

## What the player sees

The player sees only what their character observes:
- the keeper at the coop in the morning;
- the carter's barrow going down the street;
- a shelf that's full or empty;
- what people say.

The developer tools can show every chain, its links and its breaks, for balancing ([balance tool](big-town.md), step 4).

## Steps

1. **The egg chain, plain.** Coops with keepers on side streets, a carter's round, and eggs handed out at a shop and the street stand. Larders fill from what people take home, not by magic. The old coop on the main street becomes the stand. No breaks yet; the balance tool checks nobody goes hungry over a week in a large town.
2. **Breaks.** Seeded breaks on each link; what people notice and say about them; going without when a break bites.
3. **Help and tasks.** Lending a hand on a link, and the tasks a break gives rise to, by the quest rules.
4. **Streamlining.** Extra hands, better ways, and their effects.
5. **Chains as data.** The three links defined in packs; bread and letters as the next two chains; chains given from outside.

Each step keeps the small towns working for tests, and is played in a large town with a printout read through.

## Questions for the owner

- **Where it goes in the order.** The plan order is law and combat, then the old-save clean-up, then food and sleep. Should this come with food and sleep, or before the law work?
- **The coop on the main street.** Should it go, become the stand at the end of the chain, or stay as a free source alongside the chain?
- **How hard a break bites.** Should a break leave some people hungry for a day, or only make them grumble, with food still found somewhere? This could follow the difficulty, as homes do.
- **Money.** Shops handing things out raises the question of paying. Is food free in the base game, or does it wait for the economy?
- **Animals.** The coop's animals are part of its description now. Should keepers tend animals of their own, or does that come later?

## Results

None yet.
