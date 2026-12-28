# Supply chains

Status: agreed with the owner and partly built (13 to 15 December 2026): chains, money, bread and letters are done; the answers are under "Questions for the owner".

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

**The parts change hands every shift** (owner, 27 December 2026): built; the rule is in [how a shift plays](workplaces-and-economy.md#how-a-shift-plays-owner-15-december-2026).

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
| Bread | mill (flour) | carter | workplace |
| Books | the post (parcels) | postmaster's round | bookshop or library |
| Letters | writer | postmaster's round | the post box at home |
| Mint and herbs | planters and gardens | whoever picks | the café or the table |
| Vegetables and fruit | farms at the edge of town | carter | greengrocer's |
| Clothes | tailor's and cobbler's | carrier | clothes shop ([clothes and furniture](clothes-and-furniture.md)) |
| Furniture | carpenter's | carrier | furniture shop, then people's homes |

Not everything needs a chain. A pack decides which goods have one. A town can also be given its chains from outside, by an integration, like its people and places.

## Chains beyond goods

The owner asked, 13 December 2026, where else the three links could go. Most of the town's work, and much of its life, already has three parts. Each one below can break, be smoothed out, and give rise to tasks, by the same rules as the eggs.

**Jobs.** Every job becomes a link in some chain, so work has a reason and a next person who depends on it:
- the tailor: cloth arrives, the tailor sews, the clothes are fetched;
- the blacksmith: iron and coal arrive, the smith works, a tool is mended for a carpenter or a locksmith;
- the café: eggs and bread from their chains, the cook, the waiter;
- the optician, the vet and the confectioner work the same way.

A worker whose link upstream breaks has a slow day and says so. A worker who helps the next link along earns that person's trust.

**The law** ([law and combat](law-and-combat.md)): something is seen, the constable is told, then the constable takes action. A witness who keeps quiet breaks the first link, a constable off duty breaks the second, and a crowded cell breaks the third. Anyone can be the go-between for a report.

**News and talk**: something happens, someone tells it, and it reaches whoever hears. That is how accounts already pass on ([narration engine](narration-engine.md)). The newsagent's paper could be a second chain for the same news: what happened, the newsagent who writes it up, and the paper bought or read aloud.

**Care**: someone falls ill, someone notices, and the doctor or the pharmacy helps. Townsfolk who check in on each other (the worker and the porter) are the middle link today.

**Learning**: the library's books, a teacher (the schoolteacher or the martial-arts master), and a learner. Practice and lessons already exist ([hobbies and play](hobbies-and-play.md)).

**Hobbies and games**: a game needs someone to organise it, players who turn up, and a place to play. A football game falls through when nobody organises it, and it runs better once a regular takes it on.

**Funerals and the bereaved**: a death, the sexton and the graveyard, and the mourners and callers. This answers the open question of who calls on the bereaved: the chain says who's next.

**Quests from any chain.** A break anywhere is a place where a person might ask for help. That gives the base game a supply of small, believable tasks, all optional, without writing each one by hand. Mods add their own chains as data, and their own breaks: a mystery mod's missing crate, a magic mod's charm shop running short of moonwater.

## What the player sees

The player sees only what their character observes:
- the keeper at the coop in the morning;
- the carter's barrow going down the street;
- a shelf that's full or empty;
- what people say.

The developer tools can show every chain, its links and its breaks, for balancing ([balance tool](big-town.md), step 4).

## Steps

**Step 6, the chains beyond goods, is roadmap step 12's** (owner, 24 December 2026, moved from step 21).

**The gaps, and the owner's answers (24 December 2026, by the question tool; all of it in roadmap step 12).** This plan's step 6 is its own numbering, not the roadmap's step 6 (jobs), which is done.
- **The new places join the chains:** the fire station (rope and buckets from the chandler's and the smithy), the builder's yard (timber from the carpenter's and nails from the smithy, then from the wood and the quarry once the edge of town is built), the undertaker's (coffins from the carpenter's, flowers from the florist's) and the council's free kitchen (food from the greengrocer's, the butcher's and the egg coop). Each breaks and is helped like the rest.
- **The chains beyond goods, in this order:** jobs, care, funerals, games and hobbies, learning. The law's chain waits for the law (roadmap step 17).
- **The round is real:** a carrier's or postie's day is walked through the streets with the post bag or the goods, and the day's real deliveries are the stops in the round mini-game ([workplaces](workplaces-and-economy.md)). A missed round can be helped with. Townsfolk carriers walk theirs too.
- **Townsfolk as the player:** those free and willing by nature take on chain requests they hear of, and a supplier short of a carrier asks someone they trust, player or townsperson.
- **Built, 25 December 2026: the new places' deliveries** (recorded in [workplaces](workplaces-and-economy.md)), and **jobs as a chain** (`job_chain.go`). Already there: a worker says when their delivery didn't come or they had none to send (`shortageWords`), and help with a delivery that didn't come earns the trust of the one helped (`trust_earned.go`). New: a day whose delivery never came is a slow one, with the staff falling to chatting as in a slow hour; and whoever takes deliveries in counts the times a carrier brought one, trusting them a step more every seeded three to six. The same for the player. Test: [TestJobsAsAChain](../../internal/simulation/job_chain_test.go).
- **Built, 25 December 2026: care as a chain** (`care_chain.go`). Already there: hurts, hunger and exhaustion (the base ailments) take someone to the hospital, a passer-by helps someone who's down get there, the nurse treats them and friends visit (`care.go`). New, the middle link: someone unwell within reach of a friend or family is checked on, once a day, and told to get seen to: likelier then to go, and warmer to the one who cared. Not yet for the player, who decides for themselves: a friend saying so to them needs an event of its own. Test: [TestCheckedOnByAFriend](../../internal/simulation/care_chain_test.go).
- **Built, 25 December 2026: funerals as a chain** (`funeral_chain.go`). Already there: the callers of the day after the death, the condolence book at the undertaker's, the funeral and the graveside (`grief.go`, `undertaker.go`, `graveside.go`). New, who's next: for a seeded five to eight days after that first day, one more caller a day looks in on the bereaved, someone fond of the dead or the family, or warm, who hasn't called yet, picked by the seed; the one whose day it is may not go, by their nature, and that day nobody calls. Test: [TestWhosNextToCall](../../internal/simulation/funeral_chain_test.go).
- **Built, 25 December 2026: games as a chain** (`game_chain.go`). Already there: a kickabout needs someone to get it up, players who say yes, and a place, so it falls through when nobody tries (`football.go`). New, the regular: whoever has seen a seeded three to five games through that they got up tries twice as often, and those they ask get a second chance of saying yes; when the regular's away or busy there are fewer games. The same for the player. Test: [TestTheRegularGetsGamesUp](../../internal/simulation/game_chain_test.go). Not yet: the other games (cards, dominoes, bingo, cricket) take on a regular the same way.
- **Built, 25 December 2026: learning as a chain** (`learning_chain.go`). Already there: lessons asked at work or at a table, mentors, and reading that raises intellect (`teaching.go`, `pupils.go`, `mentors.go`, `reading.go`). New, the books: when the teacher's link breaks (nobody in reach knows more, or the teacher has taught all they know), the subject is kept to read up on, and the next sitting at the library or a bookshop goes over its next step as if it had been explained. Reading at home has no books on it. The same for the player. Test: [TestBooksWhenNoTeacher](../../internal/simulation/learning_chain_test.go). That finishes the chains beyond goods; the law's chain waits for roadmap step 17.
- **Built, 25 December 2026: the round walked for real, first part: an address at home** (`post_round.go`, `mail.go`). Letters end in "the post box at home" (the table above), but everyone's address was a box at the post office, and only the player and a few workers had one: the gap in [the clean-up](full-town-cleanup.md), "Townsfolk can't get letters". Now everyone's address is their home's: a number and a street ("12 Kettle Street"), the flat over a shop ("Over the chandler's, Kettle Street"), or the house of whoever they stay with. The old boxes are kept only for anyone with no home. A shared address is no longer checked against where someone lives now, since people move. Test: [TestEveryoneHasAnAddressAtHome](../../internal/simulation/home_address_test.go). Next: the postie walks the round to those doors.
- **Built, 25 December 2026: the round walked for real, second part: the postie walks it** (`post_walk.go`). Whoever takes a round sets out with the day's letters and walks them door to door. Each letter is in its box at its own minute of the round, a seeded spread over a seeded sixty to a hundred and twenty minutes, from the seed and its address, so a saved letter checks the same later. The postie walks to each door in the order they're due, and back to work when the bag's empty. Test: [TestThePostieWalksTheRound](../../internal/simulation/post_walk_test.go). Gap found: the round's taker is picked by shift alone, so on the first morning a postie still asleep at home can have the round, and its letters land anyway; picking by who's awake would make the arrival depend on more than the seed. Next: the player's round game on the day's real letters, and helping with a missed round.
- **Built, 25 December 2026: the round walked for real, third part: the round game on the day's real letters** (`post_walk.go`, `job_games.go`). At the post office, the round game's stops are the letters of the round being walked, or else today's next round the player takes, up to five, the most the game has room for. Each stop is named by its address under the map ("1 · 4 Elm Street") and sits in the same place on the map every round. With nothing in the bag the game keeps its usual stops. The letters still land at their own minutes, so a saved letter checks the same. Test: [TestTheRoundGameOnRealLetters](../../internal/simulation/post_walk_test.go). Next: helping with a missed round.
- **Built, 25 December 2026: the round walked for real, last part: a missed round taken on** (`missed_round.go`). A round that didn't go used to leave its letters for the next. Now someone at the post office on shift can take it out late, while letters are waiting and the next round isn't due within the hour or two a round takes: the player by starting the round game there, a townsperson at work there once a day for each missed round, by the seed and how warm they are (8 to 14 to one). It sets out then and is walked like any round. Saved: who took which round and the minute it went, so every letter's arrival still follows from the save. Test: [TestAMissedRoundTakenOn](../../internal/simulation/missed_round_test.go). Not yet: someone outside the post office offering; that is the next item, townsfolk taking chain requests.
- **Built, 25 December 2026: townsfolk taking chain requests** (`trusted_carrier.go`). Already there: those free and willing by nature hear of a held-up delivery from the keeper waiting for it and fetch it (`chain_helpers.go`). New, the supplier's side: when the day's carrier is late or off and the delivery is set aside, the supplier's keeper at work asks the free person in the shop or by its door they trust most (trust 3 or more), each once a day; they say yes by the seed and how warm they are, then fetch it and carry it like any helper. The player is never told unasked: asking a keeper who trusts them "Is there anything I can help you with?" brings "Our carrier can't take the sack of flour to the café today. Would you? It's waiting here.", and the waiting shop's request is theirs, done by handing it over. Test: [TestASupplierAsksSomeoneTheyTrust](../../internal/simulation/trusted_carrier_test.go). That finishes the chain gaps of item 6a but cents and pence.
- Also in the step: rations by difficulty (from hard some people go a day short, the owner's 15 December answer), and the egg chain's own streamlining (a shorter route, a second coop, a bigger crate).

1. **The egg chain, plain.** Coops with keepers on side streets, a carter's round, and eggs handed out at a shop and the street stand. Larders fill from what people take home, not by magic. The old coop on the main street becomes the stand. No breaks yet; the balance tool checks nobody goes hungry over a week in a large town.
2. **Breaks.** Seeded breaks on each link; what people notice and say about them; going without when a break bites.
3. **Help and tasks.** Lending a hand on a link, and the tasks a break gives rise to, by the quest rules.
4. **Streamlining.** Extra hands, better ways, and their effects.
4a. **Money** (owner, 13 December 2026), right after streamlining: [money](money.md).
5. **Chains as data.** The three links defined in packs; bread and letters as the next two chains; chains given from outside.
5a. **Farming** (owner, 13 December 2026; worked out in [growing](growing.md), 15 December 2026). The vegetables and fruit come from somewhere: farms at the edge of town, worked by farmhands, with a seeded season and harvest. Carters take the crop to the greengrocer's, and the town's baskets of fruit come from there. Farms break and are streamlined like any other source: a poor harvest, a late cart, an extra hand at harvest time.
6. **Chains beyond goods.** Jobs first, since every worker already has a place and hours; then the law, care and games, one at a time, each played in a large town.

Each step keeps the small towns working for tests, and is played in a large town with a printout read through.

## Questions for the owner

- **Where it goes in the order.** Answered by building it: chains, money, bread and letters are done (13 and 14 December 2026).
- **The coop on the main street.** Answered (14 December 2026): it stays, a make-believe source of food eggs. In a vegan-only town it lays plant-food eggs ([mods](mods.md)).
- **How hard a break bites.** Should a break leave some people hungry for a day, or only make them grumble, with food still found somewhere? This could follow the difficulty, as homes do. **The owner's answer (15 December 2026):** it follows the difficulty. On easy and medium people only grumble and food is still found; from hard up some people go a day short.
- **Money.** Answered: the game has money ([money](money.md)).
- **Animals.** The coop's animals are part of its description now. Should keepers tend animals of their own, or does that come later? **The owner's answer (15 December 2026):** yes, in the base game. Keepers tend the make-believe egg animals, and three people's hands are on the eggs along the chain, from the animals to the table.

## Results

### Jobs, the first chain (13 December 2026)

The owner chose jobs as the first chain. In a big town, one with businesses that have helpers (more than 24 people), businesses now supply each other (`supply_chains.go`):
- **Source.** For each business, the seed picks one supplier in town from the kinds that could supply it: 48 links between kinds, such as the brewery's ale for the pub, the smithy's nails for the carpenter, the bindery's books for the library, and the sweet shop's sweets for the newsagent. The town's own workplace sends what its bench turns out (a basket of bread, or of cake) to the café, the tea room, the pub and the school. A business with no supplier in town gets none yet.
- **Carry.** Each day the seed picks one of the supplier's helpers, or one of the workplace's hands, who is on shift while both places are open. From a seeded time, once they're at work, a delivery sets off in their hands. They walk it there, up to someone who works at the business, and hand it over, then go back to work.
- **Hand out.** Once someone who works there has taken it, it goes into the day's work and out of the world.
- **Seen, not announced.** Anyone who sees a carrier sees what they carry: “To the north: Hassan Bianchi carrying a basket of bread.” The words are catalog phrases (`visible-label-carrying`, `visible-state-carrying`).
- **Nothing breaks yet.** A delivery not handed over by the time either place closes, or the carrier's shift ends, is taken back out of the world. Breaks are step 2.
- **Saved.** The chain is worked out from the seed and the businesses each day; only the deliveries under way are saved, with the carrier's load (`Deliveries`, `Carrying`).

In seed 42's large town of 159, seven businesses have a supplier. On the first day, five deliveries set off and all five were handed over: the workplace's bread to the school and the café, books from the bookshop to the library, sweets to the newsagent, and nails and key blanks from the smithy. Two didn't set off because their carriers weren't at work in time.

Villages and towns of 24 or fewer have no chains, so their printouts are unchanged. [The base game](../printouts/town-42-base-game.md), played in the large town, was recorded again: the player now sees three carriers pass during the waits.

`TestBusinessesSupplyEachOther` checks:
- that a village has no chains;
- that a large town has several, each carried by someone who works at its source;
- that deliveries set off during a working day, stay in their carrier's hands until handed over, and are handed over before their time runs out;
- that the save restores.

`TestHelpersAndHandsWorkShifts` now counts a helper or hand who is out with a delivery, or walking back from one, as at work. The full `go test -p 1 ./...` run also found eight storage tests that typed `actions` and expected every command in full, which the folded lists merged from the menu work no longer give; they now type `actions all`. With those, the full suite passes.

Still to come, from the steps above: breaks, then help and tasks, then streamlining, then chains as pack data. The links are a Go list for now (`supplyLinks`); moving them to the catalog is step 5.

### Breaks (13 December 2026)

Every chain now has bad days (`supply_chains.go`).
- **How often.** Each chain has its own chance of a bad day, a seeded 5 to 20 in a hundred, so some links are steadier than others. On a bad day the seed picks what goes wrong:
  - **The source runs short.** Nothing is sent. Asked what's up, the supplier's people say "We ran short today. There was no box of nails to send the carpenter's workshop."
  - **The carrier is held up.** They set off a seeded one to two and a half hours late, and may not get there before the day's time for it is over.
  - **The carrier drops it.** A few minutes out, in the street, the delivery slips from their hands, and they go back to work. It lies where it fell, seen by anyone passing, until the day's time for it is over; then it's gone.

  A carrier who isn't at work on the day also means nothing comes.
- **Felt at the other end.** A seeded half hour to an hour after a delivery would have come on a good day, the business notices. Asked "What have you seen around here?", its people say "The crate of wooden toys from the carpenter's workshop hasn't come yet today." This comes before their other news, which asking again still gives. Once the day's time for it is over, they say it "never came today". They don't know why; only someone who saw it dropped does.
- **Mended by anyone.** A dropped delivery is an ordinary thing in the street. Whoever picks it up and gives it to someone who works at the business has it taken in, by the same rule as the carrier. Played live on seed 1: the player found the toyshop's dropped crate outside the carpenter's workshop, carried it into the toyshop and gave it to Kofi Kowalski, who stopped saying it hadn't come. There are no thanks or trust for it yet; that's step 3.
- **Tomorrow is another day.** Breaks last a day, and yesterday's shortages are forgotten.
- **Saved.** Dropped deliveries stay in the list under way until their time is over, and the day's shortages are saved (`Shortages`).

`TestSupplyChainsBreak` finds large towns whose first day has each kind of break (seeds 1, 2 and 6) and plays the day:
- the short source sends nothing and knows why;
- the held-up carrier sets off late;
- the dropped delivery lies in the street off its carrier's hands;
- each business that went without knows only that it never came;
- the save restores;
- a dropped delivery brought in by someone else is taken in.

Seed 42's first two days have no breaks, so the base game printout is unchanged.

### Help and tasks (13 December 2026)

A break now gives rise to a task, by the quest rules (`supply_chains.go`, `quests.go`).
- **Set aside.** When a delivery's carrier is held up, or not at work, the goods are got ready all the same at the time they'd go on a good day. They're left on the square of someone working at the supplier, and its people, asked what's up, say "The box of buttons for the tailor's is waiting to go." The carrier picks them up when they come. Anyone may take them before that. If nobody is working there to set them aside, nothing waits.
- **Asked for.** At the minute the business notices its delivery is overdue, its keeper makes a request, if they have none out already. Asked "Is there anything I can help you with?", they say "The box of buttons from the cobbler's hasn't come. If you could fetch it, I'd be ever so grateful." The request is an ordinary errand:
  - it's heard, not announced;
  - it appears in `tasks` in the character's own words: "Fetch the box of buttons from the cobbler's for Mateo Lindqvist.";
  - it's done by giving the goods to the keeper, who is pleased and warms to whoever brought them.
- **Missable.** The keeper doesn't know why it hasn't come, so they can ask for something that can't be had: a supplier that ran short has nothing to set aside. The request is dropped once the delivery comes some other way, once the day's time for it is over, or at the end of the day.
- **Any delivery.** A dropped delivery, picked up in the street, can be given to the keeper in the same way.

`TestHelpWithAHeldUpDelivery` plays a held-up day on seed 2 (the cobbler's buttons for the tailor's). The buttons are set aside and said to be waiting. The keeper asks, and the task is listed. The player takes the buttons over and gives them; the keeper is pleased and takes them in, the task is done, and the save restores. The same day was played live on seed 2 in the terminal, and read the same way through. `TestSupplyChainsBreak` now times a held-up carrier from when they pick the goods up.

Not yet: townsfolk taking on these requests themselves (they don't look for work yet), and the supplier asking someone to carry for a missing carrier. Both wait for the same change to the quest rules.

### Streamlining (14 December 2026)

A link now gets steadier and quicker by the same rules for anyone, worked out from what has already happened, so nothing new is saved (`supply_chains.go`).
- **Help counts.** Each earlier day someone fetched a business's delivery for its keeper (a request done) takes 3 in a hundred off that link's chance of a bad day, down to 2 in a hundred at least. On seed 42, ten helps took the museum's link from 51 bad days in 400 to 5.
- **A better way.** After a seeded two to four helps, the people on the link find a better way, and the delivery sets off a seeded 15 to 45 minutes sooner, never before it could. On the first day of it, the keeper, asked what's up, says "The {goods} from {place} come sooner now. {helper} lent a hand, and it got everyone thinking." They don't tell the helper, who knows, and they say it only on that day.
- **Another pair of hands.** A link that went wrong on a seeded two or three of the last seven days takes on another carrier from the supplier's people. When the usual carrier is held up or off work, the other takes the delivery at the usual time. On seed 42 the first such day is day 88, at the carpenter's.

`TestSupplyChainsStreamline` checks all three. The rest of streamlining in the plan, a shorter route, a second coop or a bigger crate, waits for the egg chain itself.

Next, by the owner's order: money ([money](money.md)), then chains as data, bread and letters, then farming.


### Townsfolk lend a hand (14 December 2026)

Part of townsfolk doing as much as the player ([end goal](end-goal.md)). A townsperson off work who is in a shop, or passes within three squares of its door, while its keeper's request for a held-up delivery is open hears of it. Once a day the seed decides whether they offer, by how warm they are (1 in 20 for the most prickly, up to 1 in 2 for the warmest). One who offers walks to where the delivery waits at the supplier, over the streets if need be, picks it up, carries it like any carrier, and hands it to the keeper first. It counts as the keeper's errand done, with their thanks and warmth, and toward the link growing steadier. `chain_helpers.go`.

`TestTownsfolkLendAHand` (seed 42, large town, the player at home): on day 6 a townsperson fetched the basket of bread for the keeper who asked, and the save restored. Passed. Found on the way: only a shop's own staff are inside it at midday, so hearing by the door matters; a helper waiting on a side street couldn't "go into" the main street, so they now walk there; and a helper gave the goods to the nearest worker rather than the keeper, so the keeper comes first.

### Step 5, first part: chains as data (14 December 2026)

The links between kinds of business are now a pack list, `supply_links`, like the currencies ([content packs](../content-packs.md)). Each link has an ID, the customer, the supplier (or `workplace`, the town's own workplace or its like) and the goods. A pack adds to the base game's links (48, then 53 with the bread chain below), changes them or replaces them. The finished list goes in the save with the town's other lists, so a game replays the same even if the pack changes. A town given its content from outside brings its own. The base list is the same as before, in the same order, so the seed picks the same suppliers.

`TestSupplyLinksAsData` (seed 42, large town): the base list passes the pack checks. A pack that replaces the list with one link, the first chain turned round, gives the town that chain and no other, and the save restores. A link with no goods, a business supplying itself, braces in the goods, or goods named for the workplace is turned away. Passed.

Checks: the full suite passed (simulation 3529s), every printout replayed the same, and the smoke hash was unchanged.

### Step 5, second part: the bread chain (14 December 2026)

The town's own workplace, the workplace or its like, is now supplied like any business. Five new links in the data, as the seed picks among those in town: a sack of flour from the chandler's, a tray of eggs from the greengrocer's, a jar of barm (the brewer's yeast) from the brewery, a box of baking tins from the smithy, or a crate of mixing bowls from the pottery. Only in a large town, where the workplace has hands.
- **Taken in by the hands.** The carrier goes into the workplace and hands the delivery to one of its hands. The hand by the door keeps track of it and asks for help when it's late, by the same rules as any keeper. The player, working there or not, doesn't take it in.
- **Knock-on.** If the workplace's delivery doesn't come, the next day it has nothing to send on. Every place it supplies with bread goes without, and its hands, asked what's up, say "We ran short today."
- Saved: the last day the workplace went without, and nothing else.

### Step 5, third part: the letters chain (14 December 2026)

In a large town with a post office, a letter goes in three links: posted, taken on the round, and in its box (`post_round.go`). Elsewhere it still takes three hours.
- **Two rounds a day.** The morning round goes a seeded half hour to two hours after the post office opens. The afternoon round goes a seeded hour and a half to three hours before it closes. A letter goes with the first round at least half an hour after it was posted.
- **Who takes it.** The seed picks someone from the post office who is at work and on shift at the round's time. Each round has its own chance of a bad day, a seeded 5 to 15 in a hundred.
- **A round that doesn't go.** Its letters wait for the next one. Asked what's up, the post office's people say "The morning post didn't go out today. The letters will go with the next."
- Everything is worked out from the seed, so nothing new is saved, and a saved letter checks the same later.

Not yet: the round walked in the street, with the post bag carried, and helping with a missed round.

`TestBreadChain` and `TestPostRound` pass. Checks for the bread and letters chains together: the full suite passed (simulation 3770s), and the smoke hash was unchanged. The base-game printout changed, as it should: a blacksmith from the smithy carries a box of baking tins to the workplace on both days. Read through and recorded again; every other printout replayed the same.

### The goods yard (26 December 2026)

Every big town has a goods yard on its street, with a dispatcher and carters (`goods_yard.go`, `goods_yard.sql`). It's added apart from the street's draw, like the allotments, so no town loses another place to it. It's a freight yard in the Midwest, a cargo bay in a colony, a barge landing after the floods and a cargo bike shed in a garden town.
- **A held-up round.** When a delivery is set aside because its carrier is late or off, the dispatcher sees it at once and sends a free carter for it. The carter fetches it and takes it to the shop.
- **A shop that would go short.** When a supplier has nothing to send, the dispatcher looks for another place in town with the same goods, or else another that could supply the shop. A carter takes it round, and the shop pays the place it came from.
- **When the yard can't.** With no carter free, nothing to spare, or the yard shut, things go as before: neighbours lend a hand, or the shop goes without.
- **Carriage.** A shop pays the yard a seeded 15 to 35 in a hundred of what each delivery its carters bring is worth.
- **What a player finds out.** The board by the yard's door shows what's late and who has gone for it, and the yard's people say the same, asked what's up. Asked if they can be helped, the dispatcher gives a late round to someone they trust or who works there. With the player on shift, a late round is kept for them a seeded 15 to 30 minutes.

`goods_yard_test.go` checks the yard in six towns, plays towns until it has done both jobs, and checks the round the dispatcher gives away.

## The owner's answers (14 December 2026)

- **When a food chain breaks,** the base game has the council's food rations: they aren't tasty, and mood goes down. By difficulty (owner, 15 December 2026, under "How hard a break bites"): on easy and medium nobody goes hungry; from hard up some people go a day short ([built 27 December 2026](council-and-care.md#still-to-build-24-december-2026)). In mods and other packs, people can go hungry.
- **Animals:** not the shopkeepers' job. Every townsperson and player can have pets and a small garden, as hobbies ([hobbies and play](hobbies-and-play.md)).
- **The three-hands rule everywhere:** shopkeepers get their stock through the same three-part chain as the eggs. It needs to be used all over the place, for every kind of goods.
