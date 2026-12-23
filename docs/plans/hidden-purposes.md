# Hidden purposes

What a town is secretly about (roadmap A19, master design 13.2). The [murder mystery](murder-mystery.md) is one kind, and comes as a pack. The four here are base game. All four steps are built.

## The owner's answers (18 December 2026, by the question tool)

- **Four kinds:** an old secret, a missing person, a debt, and a big decision.
- **How many:** one in a village or a town, more as the population grows, by a seeded ratio, as [the town's stories](narration-engine.md#more-than-one-story-in-a-big-town-owner-request-14-december-2026) work. With the mystery pack on, the murder counts as one of them.
- **When:** now, in roadmap step 7, reusing the mystery's clues, secrets and trust.
- A curse, which the master design also names, is left for the hedge magic pack.

## Already settled by the master design

- The seed makes it. It is never announced, it can be missed, and a player who just wants to live in town can ignore it.
- At every difficulty there is at least one fair way to find it that needs no special trait: someone who knows a part and tells it once they trust you, or something ordinary looking turns up. Making the town checks this, as it does for the murder.
- The town doesn't bend to make sure it's found. The journal holds only what the player saw or was told.

## The design (approved by the owner, 18 December 2026)

Every purpose has the same parts, so a pack can add a kind by adding data: who it is about, what really happened, who knows which part, what things bear it out, and how it can end.

- **An old secret.** Something from the town's past involving two or three people, such as who really began a business or why two families stopped speaking. Each knows a part. It ends when it comes into the open, or stays buried.
- **A missing person.** Someone left before the story starts, by their own choice. Nobody is dead. What they left behind, and what people remember, shows why they went. It can end with knowing, or with a letter that reaches them.
- **A debt.** Someone owes money or a promise they can't keep, and it shows in how they treat the one they owe. It uses the loans already in [money](money.md). It can be paid, forgiven, owned up to or left.
- **A big decision.** Someone has to choose something the town will feel, such as closing a place or handing it on. What people say to them, townsfolk and player alike, can sway it. They decide at a seeded time, whether or not anyone found out.

Townsfolk can find out, pass it on, or act on it by the same rules as the player. Nothing waits for the player.

## Steps

1. The shared parts, how many a town has, and the check that each can be found. Then the old secret.
2. The missing person.
3. The debt.
4. The big decision.

**Done when:** over many seeds every kind turns up; each can be found at the lowest standing by a route the check has proved; each can be missed, and the town goes on; a townsperson can find one out; saves restore; the short tests pass.

## Results

### Step 1: the shared parts and the old secret

Code: `purposes.go` (shared parts), `purpose_stories.go` (the stories), `old_days.sql` (the words).

- **Five stories:** who really began a shop, a letter never handed on, who was thanked for what somebody else did, whose work won the prize, and a borrowed clock.
- **Who knows what:** the keeper did it, the other person was hurt by it, and a witness half saw. Something on a door on the street bears it out, for anyone who looks closely. Two parts are enough to see the whole.
- **Asking:** anyone who knows a person can ask them about the old days. A person who knows a part tells it to someone they trust when nobody is near to hear. Otherwise they change the subject, or ask to be asked again when it's quiet. People with no part in it tell something from their own past, from the town's history.
- **How it ends:** once the keeper has been asked by someone who knows something, they may own up to the other person, who forgives them or doesn't, by nature. It also comes out if enough of the town knows it. Otherwise it stays buried.
- **Townsfolk** tell people they trust, ask the keeper, and own up by the same rules.
- **The fairness check** draws again, up to 20 times, until the three are unrelated grown-ups where it matters, neither teller starts out distrusting the player, and the trace is on the street.

Not built: overhearing a secret being told. Tellers wait until nobody is near, so only someone hidden could hear it.

Checks, 18 December 2026: build and vet clean; the short tests pass for simulation, storage and the lexicon; the word database matches its SQL files. All five stories were found out by a player with no standing, in tests. The full check and the printouts were not run.

### Step 2: the missing person

- **Four stories:** a cousin who left with a company of players, after a quarrel, to study the stars, or to get away from a life others had arranged.
- **The same parts:** the keeper helped them go and promised to say nothing, the cousin left behind doesn't know why, and a witness saw them leave. The trace is on the door they left by. The missing person has a name but isn't in town.
- **How it ends:** once the person left behind knows, they write, and an answer comes a seeded three to ten days later. After that they're glad to talk about it.
- **Added for every kind:** anyone who has put the whole of it together can tell the person it hurt, player or townsperson.

### Step 3: the debt

- **Four stories:** the money was lost at cards, lost to a swindler, sent to a sister who was ill, or given to a family with no roof.
- **A real loan:** it is in the town's loans from the start, for more than the keeper has. The usual rules take it from there: it can be paid off bit by bit, and paying late costs trust.
- **How it shows:** on most days the keeper won't start a chat with the person they owe. That stops once somebody who knows something has asked them about it.
- **How it ends:** paid off; or the lender is told why, by the keeper or somebody else, and forgives it or leaves it owing; or it comes out.

### Step 4: the big decision

Code: `big_decision.go`.

- **Three stories:** closing a shop because its keeper is worn out, closing it because trade is poor, or handing it on to somebody without a place of their own.
- **When:** the evening of a seeded day, eight to 21 days in, whether or not anyone knows.
- **Having a say:** anyone who knows something about it, player or townsperson, can tell the keeper to keep the shop or make the change, and can think again later. What they say weighs more the more the keeper likes and trusts them, and nothing at all if they're distrusted.
- **What happens:** the shop really does close for good, change hands or stay as it was. The sign on the door says which, and the keeper will talk about it.
- **Limits:** only shops one person keeps alone are in it, and only a shop that sells no food can close.

Not built at first: a closed shop reopening under somebody new, and its keeper looking for other work. Both built with jobs, roadmap step 6's leftovers, 23 December 2026 ([workplaces](workplaces-and-economy.md#roadmap-step-6s-leftovers-23-december-2026)).

### Checks on the finished branch, 18 December 2026

Build and vet are clean, and the word database matches its SQL files. The short tests pass for simulation, storage, the lexicon and the terminal. The first run caught the debt taking money from the borrower's purse at the start; that was fixed, and simulation was run again in full. Storage and the terminal were run before that fix. The full check and the printouts were not run.
