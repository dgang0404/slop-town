# Money

Status: the owner decided on 13 December 2026 that the game needs money, built right after the supply chains' streamlining step. Not designed in detail or built. The [master design](../design/Slop_Town_Master_Design_Revised_v7.docx) already plans it, in "Economy, law, and social order" and "Social and Economic Simulation": a lightweight, emergent economy of the town's own, with money, wages, prices, debts, property and theft, where people and businesses hold money, and where trust, favours and reputation shape who trades with whom.

## Why now

Several things are waiting on it:
- shops hand goods out for nothing, and supply chains carry them between businesses for nothing ([supply chains](supply-chains.md));
- clothes, furniture, the gym and the cinema need a way to pay ([clothes and furniture](clothes-and-furniture.md), [gym and entertainment](gym-and-entertainment.md));
- poker stakes are a hidden "spare" amount until money step 3 ([hobbies and play](hobbies-and-play.md), step 10);
- the needs in the master design list money with food and sleep, and "one who needs money may take a second job".

## The shape

- **Who holds it.** Every person, every household and every business has money: an exact amount the simulation owns. A character speaks of it in words ("enough for the week", "not much left"), and counting it shows the exact amount. Others' money stays hidden: the player learns only what their character sees or is told.
- **Where it comes from.** Wages from work, paid at the end of a shift or a week, by the business that employs them; the business's money comes from what it sells. Nothing is made from nothing after a new town starts, except a starting purse from the seed.
- **What it's for.** Buying from shops: food, clothes, furniture, a ticket, a gym session. A business buys what its supply chain brings it, so a delivery is also a sale. Prices come from the word database and the seed, and can change with how short something is.
- **The currency fits the town.** The seed picks the currency's name from a list in the word database; a pack adds to it or brings its own (a hedge-magic town's coins, a science-fiction town's credits). No real currency.
- **Same rules for everyone.** Townsfolk earn, spend, run short and save by the same rules as the player. Running short is felt: someone skips the tea room, asks for a loan, or takes a second job, by their nature. Nobody goes without food or a bed.
- **Lending and debts.** Asking a friend for a loan, and owing them, by trust ([trust earned](narration-engine.md)). A debt that isn't paid back costs trust.
- **Theft.** Taking money or goods is the law's business ([law and combat](law-and-combat.md)); with no witness it can stay a mystery.
- **Gambling.** Poker stakes become money, always with a reserve that can't be bet in the base game, so nobody loses what they need; a pack can lower it, as the owner asked.
- **A whole town economy, built up in steps.** Wages, sales, supplies and household spending first; savings, rent and a bank only once the simpler parts work and the owner agrees.

## The owner's answers (13 December 2026)

- **A whole town economy.** Not a purse and a few prices: the town's money goes round. Every business pays wages, buys its supplies and sells its goods; every household earns and spends; shortages move prices. The master design's households, ownership, employment and trade relationships all belong in it, kept lightweight and emergent.
- **Exact amounts.** Counting your money shows the exact amount. In ordinary narration a character still speaks of it in words.
- **The currency.** A seeded pick from a list, like every other name in the town. Packs add to the list or replace it.

- **Where in the order.** Right after streamlining in the supply chains, since chains as data, clothes, the gym and the cinema all need prices.
- **Nobody goes hungry in the base game.** The town looks after everyone, like a good, generous society: a well-run shelter with a bed and meals for anyone without a home or money, and free meals for anyone who's short. Running out of money means fewer treats and outings, never hunger or sleeping in the street. Packs can make it harsher.

## Steps

1. Money held by people and businesses, a starting purse from the seed, and wages from work.
2. Buying from shops, with prices, and the delivery between businesses as a sale.
3. Poker stakes in money, with the reserve. The hand-over notes are in [hobbies and play](hobbies-and-play.md), step 10: replace `giveSpare`'s starting allowance, connect `canStake`, the table's `Purse` and `installPoker` to the same balances as the shops, check that a saved hand counts each stake once, and check that paying out the pot keeps the total.
4. Running short: what people do about it, loans and debts, and the shelter and free meals that mean nobody goes hungry or homeless.
5. Money for clothes, furniture, the gym and the cinema, as each is built.

Each step works in small towns for tests and is played in a large town with a printout read through.
