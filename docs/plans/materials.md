# Materials

Owner request, 14 December 2026: different materials that do different things, **in the base game**. Worked out in detail in "The design in detail" below. Step 1 is built. This is also the shared base that mods work together through ([mods](mods.md), "Mods work together"): damage and condition, crafting recipes and skills, all as data.

## What there is now

Materials are only words: "wooden" or "painted" in a description, drawn from the word list. Things have a weight, which limits what someone can carry (strength.go), but nothing knows what anything is made of.

## The idea

Each thing in town is made of something: a seeded pick from what fits it in the catalog (a cup of china or tin, a door of oak or painted pine, a scarf of wool or silk). The material is a fact the simulation knows, and it does things:
- **Weight.** Iron and stone are heavy, paper and cloth light, so what someone can carry follows from what things are made of.
- **Breaking and wear.** Glass and china can break when dropped; cloth and leather wear with use (clothes already wear out in [clothes and furniture](clothes-and-furniture.md)); iron rusts if left out in the rain; paper spoils when wet ([weather](richer-words.md)). Broken things can be mended by the trade that fits: the carpenter, the smithy, the tailor, the cobbler, so mending is work and money ([money](money.md), [supply chains](supply-chains.md)).
- **Sound.** Metal clatters, wood knocks, glass rings, cloth makes no sound when it falls: what's heard follows what's dropped ([sound](sound.md)). A heavy oak door keeps voices in better than a thin one.
- **Warmth and comfort.** Wool keeps someone warm, cotton cool; a stone house holds the cold. Light now; the harsh weather pack makes it matter.
- **Worth and charm.** Silver, silk and fine wood cost more and add a point of charm in clothes and furniture; tin and plain wood less.
- **Words.** The material colours every description, by the seed: the brass handle worn bright, the pine table scrubbed pale ([richer words](richer-words.md)).
- **Same rules for everyone.** Townsfolk drop, break, mend and choose things by the same rules, and talk about the cup that broke.

## The owner's answers (14 December 2026)

1. **Crafting and mending are both in the base game.** Anyone can make things from materials as well as mend them: a stool from wood at the carpenter's bench, a scarf from wool, a pot from clay. A hidden skill for each craft grows with practice, as the hobbies do; the stats that fit help (coordination, strength, intellect for the plans); a beginner's work is rough and a skilled one's fine, and that shows in its words, its worth and its charm. Materials come from the shops and the supply chains (and farming, later). Things made can be kept, given or sold. Townsfolk craft by their nature and the seed, and the trades make things for a living.
2. **Materials come before clothes and furniture**, since both are made of them.

## The owner's answers on wear and breaking (27 December 2026, by the question tool)

1. **How often:** now and then. A dropped china cup breaks about one time in three; tools and clothes take weeks of use to wear out. It's noticed, never a chore.
2. **Broken things:** "gone for good unless fortified with slop materials, but they are always mendable if the town can't get slop materials". So:
   - in a town with slop material (the packs that bring it are on), a broken thing is gone for good, unless it was made with slop material in it, and then it can be mended;
   - in a town that can't get slop material, anything broken can be mended, at the right trade for money or by yourself at the right bench;
   - a thing that's only worn or damaged, not broken yet, can be mended in either town, so looking after things pays (our reading, to check with the owner).
3. **Whose fault:** people mind by their nature. Some laugh and some are upset; saying sorry, paying or getting it mended puts it right. The same for the player and townsfolk.

## The design in detail (14 December 2026)

### What the code has now

- Things have a hidden `Weight` from 1 to 10 (`strength.go`). It limits carrying, but it's set by hand per thing.
- Wares (`shop_ware`) and room fixtures (`room_fixture`) are names and word patterns. Nothing records what a thing is made of, whether it's whole, or how it was made.
- Kneading and the hobbies have hidden skills that grow with practice. Nothing else is made by anyone.

### Materials as data

| Table | Columns | What it holds |
| --- | --- | --- |
| `material` | id, name, family, density, hardness, brittle, warmth, worth, sound, rots, rusts, burns, wets | One row per material. `family` is wood, metal, stone, glass and china, cloth, leather, paper, clay, plant, or a pack's own. The numbers are small seeded-range bases (1 to 5), not exact physics. |
| `material_word` | material, kind, word | Its words: adjectives ("oaken", "brass"), what age and wear look like ("worn bright", "scrubbed pale", "chipped"), and how it sounds when it falls ("clatters", "knocks", "rings", "makes no sound"). These feed [richer words](richer-words.md). |
| `thing_kind` | id, name, size, made_of, craft | A kind of thing: a cup, a stool, a scarf, a door. `size` is 1 to 5. `made_of` lists the materials it can be, each with a weight for the seed's pick. `craft` names the trade that makes and mends it. |
| `material_setting` | material, setting | Where a material exists: no plastic in the twenties, salvaged alloy after the floods, printed resin in the colony. |
| `recipe` | id, makes, craft, skill_least, minutes, inputs | Crafting: what a thing needs (materials and amounts, or other things), at which bench, how long, and the skill below which it comes out rough. |

A pack adds rows to all of these: a new material, a new kind of thing, a new recipe. This is how mods meet: a harsh-weather pack makes `warmth` matter, a house-fire pack makes `burns` matter, and neither knows the other exists.

### In the simulation

- **Every thing knows what it's made of:**
  - `SpatialEntity` gains `Material`, `Condition` (whole, worn, damaged, broken) and `Make` (rough, plain, fine, by the skill it was made with);
  - at a new game every ware and fixture gets a seeded material from its kind's list, fitting the setting.
- **Weight follows** from size and density. The hand-set weights become the fallback for anything with no kind, until all are moved over.
- **Damage and condition** (`condition.go`, new): one shared rule, the base mods use.
  - A thing takes **harm** of a kind: a knock, a drop, wet, fire, wear from use, time.
  - Its material says how it takes each kind: brittle things break when dropped, hard things shrug off knocks, cloth wears, paper spoils when wet, iron left out rusts, wood rots slowly in the wet.
  - Condition moves step by step, seeded per thing, so not every dropped cup breaks.
  - Base game harms: dropping, use, rain on things left out ([weather](town-calendar.md)), and time.
  - Packs add their own kinds of harm (fire, frost, a brawl) by data, through the same rule.
- **Sound** (with [sound](sound.md) and the words): a dropped thing is heard by its material, within earshot by the rules we have, and a heavy oak door keeps voices in better than a thin one, so overhearing follows the door's material.
- **Warmth and comfort:** clothes and furniture carry warmth. The base game only has it in the words ("a wool scarf against the wind"); the harsh weather pack makes it matter.
- **Worth:** prices in shops start from the material's worth and the make, in seeded ranges ([money](money.md)). Silver and silk cost more, tin and pine less.
- **Charm:** fine things worn or kept at home add to how people see someone ([clothes and furniture](clothes-and-furniture.md)).

### Mending

- A damaged or broken thing can be taken to the trade that fits (its kind's `craft`): the carpenter, smithy, tailor, cobbler, potter or watchmaker.
- Mending is a job for them: it takes time, costs money, and the thing comes back whole.
- How well, and how fast, follows their hidden skill.
- Anyone can try to mend something themselves at the right bench, by the same rules as crafting. A failure can make it worse.

#### Base game or pack: who wears, mends and breaks (24 December 2026)

The newest owner answers (24 December 2026, [building pack](mods.md#a-building-and-construction-pack)) settle what the older lines left open:
- **Base game:** things and buildings wear and take damage from weather, fire and use, by their materials, through the shared damage-and-condition system (step 13). Anyone can mend a thing at the right bench. Building repairs are the builder's yard crew's work ([workplaces](workplaces-and-economy.md)).
- **The building pack:** breaking doors, walls and buildings on purpose, new builds and changes to homes, anyone (not only the crew) mending a building, unasked or not, and taking buildings down.
- So harsh weather without the building pack still wears things, and they're mended the ordinary way; the brawler's pack breaks doors and walls only with the building pack on.

### Crafting

**The owner's answers (27 December 2026, by the question tool):**
- **Two steps** from raw to finished: raw stuff becomes a material (a log becomes planks; ore and coal an iron bar), and the material becomes the thing. Planks, bars and cloth can be bought in the shops, so the first step can be skipped.
- **Leather is a plant leather** in the base game: from mushrooms, bark or cork, grown and gathered round town, like the make-believe food eggs. The hunting pack adds the real thing.
- **A roll, plus one or two choices** on the way, as jobs work today: skill and stats make the roll, and the choices can help or hurt. Let my character play skips them.


- **At a bench that fits,** with the inputs in hand: `make a stool` at the carpenter's bench, `make a scarf` with wool and needles, `make a pot` at the wheel.
- **Every ingredient has to be there** (owner, 27 December 2026, by the question tool). If one didn't come, the thing isn't made until it does; nothing is swapped in.
- **Everything in town can be made** (owner, the same day), from a building down to a small thing. Each recipe leads back to raw materials that the town can gather, grow or be sent. Only special things, such as the Creep Sheet, can't be made. Test: walk every thing's recipe back, and fail on a dead end.
- **It takes the recipe's minutes,** as a long action that can be interrupted, like kneading.
- **The outcome:** the hidden skill for that craft and the stats that fit (coordination for the hand, strength for the heavy, intellect for the plan) give rough, plain or fine. Fine work is worth more, has nicer words, and is noticed.
- **Practice** grows the craft skill, as the hobbies' skills do.
- **Inputs** come from shops and supply chains: timber from the builder's yard, wool from the haberdasher, clay from the pottery. Where they come from first (felling, quarrying, digging, mining) is [gathering](gathering.md). Later they also come from farming.
- **Things made can be kept, given or sold.** A gift you made yourself warms more, by the receiver's nature.
- **Townsfolk craft too:**
  - the trades make their wares this way, so the carpenter's shelf is stocked by the carpenter;
  - hobbyists make things at home, by nature and the seed.
- **Let my character play** works here too: making something by roll, with no steps to choose ([pastimes](pastimes.md)).

### Skills as data

- A `skill` table lists every skill (kneading, each craft, each game, fighting) with the stats that help it. Practice and the hidden level use one rule (`skills.go`, gathering what the hobbies, cards and kneading each do now).
- A pack adds a skill as a row, so a fishing pack's skill grows exactly like carpentry.

### Steps

1. **Materials and kinds of thing as data:** every ware and fixture gets a seeded material that fits the setting, the words use it, and weight follows from it.
   - Test: across several settings, no material appears where its setting has none, and weights agree with size and density.
   - Printouts change only in words.
   - **Built, 27 December 2026** (`materials.go`, the lists in `material_list.go`): 39 materials and 71 kinds of thing. A thing's kind comes from its name, its material from the seed, out of what its kind can be and its setting has; a name that says it (a leather notebook) is believed. It's worked out, not saved, unless somebody made the thing. Looking closely tells it: "It's made of oak, worn pale at the corners." Weight is size times density over 5, except where a thing's weight was already set by hand (weapons, a workplace's stock). Packs bring their own with `materials` and `thing_kinds` ([content packs](../content-packs.md)). Hardness, brittleness, warmth and worth join each material in the step that first uses them. `materials_test.go` walks everything in six towns and every ware on sale.
   - **Wear, breaking and mending built, 27 December 2026** (`condition.go`): things are whole, worn, damaged or broken, and looking closely says which.
     - A dropped china cup breaks about one time in three (97 of 300 in the test); wool and oak don't. Deft hands never harm what they put down.
     - A workplace's tool wears by use, once a day at most. Half of steel hammers last 65 days or more before they're damaged; townsfolk mend theirs before it breaks.
     - Rain and snow spoil what's left outside: paper soon, granite never.
     - `have ITEM mended` at a place of its trade costs money and never fails. `mend ITEM` at home or at that bench is a check, and can make it worse.
     - Whoever owns a broken thing minds or laughs, by nature. Mending it puts it right (or saying sorry or paying: `broke_sorry.go`). Talking to them offers "I'm sorry about the mug.", which some take at once and some want a day for, and "Let me pay for the mug.", which always settles it. If the thing is gone for good, sorry and paying still work.
     - Broken things can't go on a stall, and worn ones sell for less.
     - The owner's rule that broken things are gone for good unless there's slop material in them is in, and waits for a pack that brings slop material: until then, anything can be mended.
     - Furniture doesn't wear yet. Clothes wearing out comes with the [clothes step](clothes-and-furniture.md): nobody wears clothes as things yet.
2. **Condition and harm:** dropping, use, rain and time, with seeded outcomes, heard by material.
   - Test: china drops break sometimes, wool never does; things left in the rain spoil by material; the same seed gives the same outcome.
3. **Mending at the trades,** as paid work.
   - Test: a broken cup taken to the potter comes back whole, takes time, costs money, and the potter's skill shows.
4. **Skills as data:** one skill rule, with the existing skills moved onto it without changing what they do.
   - **Built, 27 December 2026.** The list of skills was already data (the `skill` table, from the mentors' work), read and grown in one place (`skills.go`), and packs could already add to it. The 21 crafts are now in it, from carpentry to candle making. Whoever keeps a shop starts skilled in what it mends. Mending a thing uses its craft's skill and grows it: a beginner who mends 40 things is at 8. The crafts have no lessons yet; those come with making things.
   - Test: the existing practice tests still pass, and a skill added by a test pack grows.
5. **Crafting:** recipes, benches and rough-to-fine. Start with one craft from each family: a stool, a scarf, a pot.
   - **First part built, 27 December 2026** (`crafting.go`): `make ITEM` at the bench of a trade that makes it, while somebody's there to lend it, with every part in your hands. Two first steps (a log into a length of timber; ore and coal into an iron bar) and ten things from wood, iron, clay and stone. Two small choices come up on the way (`make 1`, `make 2`), or `make auto` leaves it to the character. It comes out rough, plain or fine, looking closely says so, and it sells for less or more. Every go grows that craft's skill.
   - **Everything can be made, 27 December 2026:** a thing with no recipe of its own is made of what its trade works in, so 319 things can be made, and `TestEverythingCanBeMade` walks each one back to something gathered. New to gather: bark and willow at the wood, copper ore at the mine, sand at the clay pit, flax at the farm, beeswax at the orchard. New first steps: cloth, plant leather, glass, paper and brass. Shops sell the materials too. A bench offers its main things; anything else is asked for by name. Left out: what somebody wrote, took or cut to fit (letters, photographs, keys), and what's grown, brewed or part of the building. Tables, beds and the like have a recipe, but most can't be carried home until the furniture step. Silver, wool and cotton have no raw stuff yet.
   - **At home, and as presents, 27 December 2026** (`crafting_home.go`): sewing, paper things and baskets can be made at home by anyone. Some townsfolk are crafty: meaning to give a present, they buy cloth, paper or willow, make it at home that evening, and give it when they next meet. A present its giver made can warm somebody once more, by their nature and how fine it is.
   - Still to come: shopkeepers making what's on their shelves; lessons in the crafts; silver, wool and cotton.
   - Test: a skilled maker makes fine things more often, inputs are used up, and a townsperson of the trade stocks their shop.
6. **Packs meet here:** a small test pack adds a material and a kind of harm, and its things take that harm with no code of its own.

**After this:** [clothes and furniture](clothes-and-furniture.md) are made of these materials, and the shared systems are ready for the packs (house fire, harsh weather, building).

## Materials from the tunnels (owner, 21 December 2026)

The deep road pack ([mods](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026)) brings back materials found only in the tunnels. To settle in the building and construction step, before the tunnels pack is built:

- **Their data:** each a material like any other (weight, strength, warmth, wear, sound, rarity), with a rarity and value above the ordinary ones.
- **What they make:** armour and weapons (melee weapons and spell foci) for whoever goes down; and better versions of everyday things, houses, clothes and furniture, that last longer, wear slower or keep warmer, as the material says.
- **Prices:** an item's price follows its materials, so tunnel-made things cost more, and the raw materials are dear.
- **Who makes them:** the town's builders and makers, by the same crafting recipes as data as everything else; townsfolk and the player alike.
- **Kitchenware, pottery and ceramics** (owner, 21 December 2026): with clay and the other materials the town has, makers can make new pots, pans, bowls, plates and jugs, and pottery and ceramics. Made with a tunnel material they're better still, and cooking with better kitchenware makes better food (the food plan's quality, step 8 of [food and sleep](food-and-sleep.md)).
