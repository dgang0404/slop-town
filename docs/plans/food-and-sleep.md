# Food, sleep and night

The owner's decisions of 9 December 2026. Food, hunger and sleep are part of the base game. This replaces the line in [inner-life](inner-life.md) that left hunger to mods. The master design already lists food and sleep among everyone's needs (§9.4), and says growth comes from real effort, with fatigue and recovery (§13, §20.1).

The same rules apply to the player and to every townsperson. Nothing here is shown as a number. The player learns how they slept, or that they're hungry, from how it feels and what it does.

## Decisions

- **Food is easy in the foundation.** The base game's food is the Wholesome Whimsy supply from [Phase 6](phase-6.md#base-game-food-and-community-realism-mods). Healthy livestock lay food eggs: a cow's egg holds a hamburger, a chicken's holds chicken nuggets, a pig's holds bacon. Food is easy to get and replenishes well.
  - Different foods doing different things is for a foodie mod pack, not the foundation.
- **The eggs are a bit silly, and people know it.** Townsfolk and the player can talk about how odd it is that a hen lays nuggets. Replies range from shrugging it off to a wink at the fourth wall, varying with each person's nature.
- **Eating together is better.** A meal shared with someone, player or townsperson, gives a bonus that eating alone doesn't.
- **Everyone eats once a day.** Going a day without food brings on an ailment.
  - A day is counted from waking, not from midnight, so a night-shift worker isn't always behind.
  - The base game has no death, so nobody starves; that belongs to a mod.
- **Food fuels hard work.** Eating well the day before and the day after hard labour, such as moving heavy things or kneading all morning, lets that work count fully toward strength. Hungry labour tires you sooner and trains nothing. Eating more on an idle day does nothing for strength.
- **Night is a real time of day.** People go home and sleep. Nobody sits at a table at two in the morning without a reason.
- **Sleep quality, 1 to 5, hidden.** It comes from the day's actual events, not from "good" or "bad" deeds. The player only feels the result: "You slept badly." or "You wake up rested."
  - **Worse sleep:** going to bed hungry, overworked or upset (a quarrel, a death seen, being caught in a lie), going to bed very late, or a poor bed.
  - **Better sleep:** being fed, a satisfying day's work, time with people you like, a calm evening.
  - **Guilt varies by person.** Someone who lied or did harm may sleep badly or not at all, by their nature: a careful, anxious person lies awake, while a callous one sleeps fine.
  - A 1 is only possible after a bad day, and a 5 only after a good one.
  - A 5 gives a boost; a 1 brings on an ailment.
- **Sleep makes the day's practice count.** Levels don't come from sleeping. A good night locks in the day's practice, and a 5 adds a little more. A bad night loses some of it. With no practice that day, sleep raises nothing.
- **Sleep length.**
  - Missing a whole day's sleep brings on an ailment.
  - Sleeping more than 10 hours brings on grogginess.
  - A short rest, or nap, of 1 to 4 hours is its own action. It counts partly toward a day's sleep.
- **Ailments** clear when their cause is put right:
  - **Hungry:** tires sooner, weaker for the day.
  - **Exhausted:** slower, and misses parts of what's said.
  - **Groggy:** dull for the morning.
  - **Irritable:** a lower mood.
- **Waits.**
  - Someone coming up to you, at any point in a wait, ends it, and what they do next is resolved.
  - Something happening can interrupt a wait too.
  - People walking past are caught by a perception roll. When the player notices someone, it's told, and the player can choose to keep waiting.
  - Townsfolk will sometimes seek the player out, to chat, ask a favour or bring news, so someone does come up to them.
- **The dead.** A body found is first laid out: carried off the street to the family's home, washed and dressed, where people can pay their respects. The funeral follows a day or two later. This connects to the windows-of-time idea ("a trail that goes cold after the funeral").

## Steps

Each step is its own content version, built and printed in order.

1. **Eating.** An `eat` command for food someone carries, open to the player and townsfolk alike. Eaten food is gone from the world but stays on record. Others who see it are told. The stand's food can be eaten.
2. **Food eggs.** Hamburger, nugget and bacon eggs from the catalog, laid each morning in a laying coop on the street, with a few in the player's pantry. The animals are part of the coop's description for now; animals of their own come later.
3. **Townsfolk eat.** Breakfast at home and a midday meal, alone or together, with the bonus for eating together.
4. **Talking about the eggs.** A topic with replies by nature, some breaking the fourth wall a little.
5. **Hunger.** Once a day, and the hungry ailment.
6. **Night.** Everyone goes home to sleep, and waking varies.
7. **Sleep quality.** Worked out from the day, with guilt by nature, a boost on a 5 and an ailment on a 1.
8. **Practice made to count.** Sleep makes the day's practice count, and food fuels hard work.
9. **Sleep length.** Naps of 1 to 4 hours, grogginess after more than 10, exhaustion after a day awake.
10. **Waits.** Ended by someone coming up, and passers-by caught by perception with the choice to keep waiting.
11. **Seeking someone out.** Townsfolk come to the player and to each other.
12. **The dead.** Laying-out, then a funeral.

## Step 1 — eating (version 244, 9 December 2026)

Anyone can `eat` food they carry, the player and townsfolk by the same rule (`eating.go`).
- **Eaten food** is gone from the world but stays on record, like a wilted sprig, and the eater notes when they last ate. Nothing uses that yet; hunger comes at step 5.
- **The food stand's food** (a carrot, an apple and so on, from the catalog) is marked as food in new towns. Nothing else is food yet; the food eggs come at step 2.
- **Others see it.** Whoever can see the eater sees what's eaten and remembers it: “The clerk eats the apple.” on the screen, “I saw the clerk eat the apple.” in their journal. What someone carries is otherwise hidden from view, but eating is something you watch them do.
- **What the player sees:** “You eat the apple.”, and the journal says “I ate the apple.” “eat the salesperson” answers “You can't eat the salesperson.”, and food not in hand answers “You aren't carrying that.” “eat the apple // eat it” appears in the actions list when you carry food, and help mentions “eat NAME”.

`TestAnyoneCanEatFoodTheyCarry` has the player eat the stand's food and the clerk eat an apple at the table while the player watches. It checks the food is gone, the meal is noted, the player remembers seeing it, and the clerk can't be eaten. `TestOlderTownsDontEat` keeps food out of older towns.

## Step 2 — food eggs (version 245, 9 December 2026)

The base game's food is laid (`food_eggs.go`).
- **The laying coop** stands on the street beside the food stand, open to anyone: “two hens, a cow and a pig dozing in the straw behind it”. By six each morning it fills again to hold enough for everyone in town and two to spare. Which egg each animal lays is seeded per town and per day.
- **The eggs.** A hen lays a nugget egg, a cow a hamburger egg, a pig a bacon egg. Names and contents are catalog phrases. Every egg is food and feeds the same; foods that do different things belong in a foodie pack.
- **Eating an egg** cracks it open: “You crack open the bacon egg and eat the rashers of bacon inside.”, remembered as “I cracked open the bacon egg and ate the rashers of bacon inside.” Examining one finds it “smooth and warm, smelling faintly of rashers of bacon”.
- **Home.** The player's home starts with three eggs, in a house's pantry or a smaller home's one cupboard, box or trunk.
- **Identical things counted.** From this version, identical things in one place are told once: “In the laying coop: five bacon eggs, two nugget eggs, and two hamburger eggs.” The same goes for the journal (“I saw five bacon eggs in the laying coop.”) and for examining the coop. Asking for “the nugget egg” among identical ones takes any of them without a choice. Eating, dropping, giving, putting, using or reading one means the one in hand. A choice lists each place once.

`TestTheCoopLaysEachMorning` checks a full coop and a stocked home on the first day, then no refill later that day or before six the next morning, and a refill to full after that. `TestEatingAnEggCracksItOpen` checks the wording and that unknown or older-town eggs are refused. `TestCountWords` checks plurals and number words.

