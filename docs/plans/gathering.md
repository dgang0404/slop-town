# Gathering raw materials

Owner, 16 December 2026. The first part is built (below). The places (the wood, quarry, mine and clay pit) come in roadmap step 12 with hiking, and gathering itself with step 13's shared systems. The [materials](materials.md) plan says crafting's inputs come from shops and [supply chains](supply-chains.md) (timber from the builder's yard, clay from the pottery), but nothing said where they come from first. Gathering is that first link: felling a tree, quarrying stone, digging clay, mining ore.

## The owner's answers (16 December 2026)

- **Base game,** not a pack. Crafting is base game, and it needs inputs from somewhere.
- **What can be gathered:** wood, stone, clay, ore and coal, and any other materials that fit (the list below). The seed picks what fits the town's land, climate and era.
- **Who gathers:** workers and anyone. Woodcutters, quarrymen and miners are jobs; anyone, the player included, can also gather a little for their own making, where it's allowed.
- **What you do with it** (owner, 27 December 2026, by the question tool): make things with it at the right bench; sell it to a trade that uses it, or on a market stall; or bring it to a shop whose delivery didn't come, which pays and thinks better of you. Bare hands get a little; an axe, pick or spade gets more, and the tool wears and can be mended.
- **When:** with the shared systems for mods (roadmap step 13), alongside materials and crafting recipes as data. The places themselves (a wood, a quarry, a mine, a clay pit) are added with new places (step 12).

- **Step 12's part (owner, 25 December 2026, by the question tool):** the sites lie along a trail out of town, with workers, shifts and everyday work now; the gathering task and its materials stay step 13's. Why the town is cut off decides which sites it has ([travel](travel.md#hiking-owner-24-december-2026)).

## What's built (27 December 2026, `gathering.go`)

- **`gather wood`, `stone`, `ore`, `coal` or `clay`** at the wood, the quarry, the mine and the clay pit, by anybody grown, while the place is working. It takes 40 to 70 minutes, and each person may a seeded two to four times a day.
- **How it goes** is a check of strength, hunger and tiredness, and practice (a new skill, gathering). In the test a strong person got something 112 times in 200 with bare hands and never two. With a pick it was 160 in 200, 86 of them two.
- **Tools:** an axe, a pick or a spade, at the hardware shop. They wear with use and can be mended.
- **What you get** is a real thing, of a seeded material and with its weight: a log, a block of stone, a lump of ore, a sack of coal, a bucket of clay.
- **Selling it:** `sell the log to NAME` at a trade that uses it, or on a market stall. On a day the trade's delivery didn't come it pays half as much again, it has what it needed, and its keeper thinks better of you.
- **Also, the same day,** for making everything: bark, willow, copper ore, sand, flax and beeswax, with a sickle for the willow and flax ([materials](materials.md), "Crafting").
- **Still to build:** townsfolk gathering in their own time (with making things, so they've a use for it); the sites supplying the trades by delivery; land that thins and comes back; land that's somebody's own; injuries; and the rest of the list below (sand, lime, peat, reeds, willow, salt, honey, bark, ice).

## What a town can gather

Each by the seed, only where the land, climate and era fit, and named for the setting (a colony's mine is an ore dig):

The edge of town, in one place: these sites come in roadmap step 12 with **hiking** out to them ([travel](travel.md#hiking-owner-24-december-2026)), beside the farms and orchards ([growing](growing.md), also step 12).

| Material | Where | What it's for |
| --- | --- | --- |
| Wood | a wood or forest at the edge of town | timber for the carpenter and the builders, firewood, charcoal |
| Stone | a quarry | building stone, slate for roofs, flint |
| Sand and gravel | a pit or the shore | glass, mortar, paths |
| Lime and chalk | a lime pit or chalk cliffs | mortar, whitewash |
| Clay | a clay pit or the riverbank | the pottery, bricks and tiles |
| Ore | a mine | iron, copper, tin and lead for the smithy; silver and gold rarely, for the jeweller |
| Coal | a mine or a seam | fires, forges, a mill's engine in the right era |
| Peat | a bog or moor | fuel |
| Reeds and rushes | the riverbank or marsh | thatch, rush mats, baskets |
| Willow | by the river | baskets and hurdles |
| Salt | salt pans by the sea | salting, curing, the kitchen |
| Beeswax and honey | hives (with the beekeeper) | the chandler's candles, the sweet shop |
| Bark and resin | the wood | tanning, varnish, glue |
| Ice | a frozen pond in winter, kept in an ice house | in eras before refrigerators |

Leather and furs come from the hunting pack, and wool and flax from farms ([growing](growing.md)), not from gathering. The base game's meat stays the make-believe coop's eggs ([food](food-and-sleep.md)).

## How it works

- **A seventh kind of task, gathering,** on the same machine as the other six ([full-town clean-up](full-town-cleanup.md), step 3, part 4, piece 3): done at the place, with its own words ("You swing the axe; chips fly"), timings and stats (strength and endurance most; perception to find a good seam or a straight trunk). Done by roll, or by choices once jobs (step 6) builds them.
- **What's gathered is a material** with real weight ([materials](materials.md)), so a log or a sack of ore is heavy, and strength and carrying apply. A cart or a barrow helps.
- **It starts a supply chain:** woodcutter → timber yard → carpenter; quarry → builder's yard → the builders; mine → smithy. A broken link (a wet week, an injured miner) is felt down the chain.
- **The land runs out slowly and comes back:** a wood thins if overcut and regrows over years, a seam runs thin. Seeded ranges, as with everything (the owner's rule: ranges, not fixed values).
- **The law:** some land is the council's or someone's own, so gathering there needs leave, or it's theft by the same rules as anything else ([law and combat](law-and-combat.md)).
- **Danger:** heavy work can hurt: a strained back, a crushed hand, a fall in the quarry. Injuries heal with care. No deaths in the base game; the harsh weather and house fire packs' rules for danger by difficulty can reach a mine too.
- **Same rules for everyone:** townsfolk gather by their job, their nature and the seed, and talk about the oak that came down.
- **With other packs:** the building pack builds with the timber and stone; the magical mod can have a charm for a straight trunk; harsh weather closes the mine in a flood.
