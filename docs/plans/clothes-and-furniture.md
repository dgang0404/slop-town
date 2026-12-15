# Clothes and furniture

Status: the owner's idea, recorded 13 December 2026. Worked out in detail below ("The design in detail"). Not built. It comes after the supply-chain steps the owner has ordered (streamlining, chains as data, then bread, letters and farming: [supply chains](supply-chains.md)).

## The owner's idea

- **Clothing shops**, with workers like any other business, that sell **clothes drawn procedurally from the word database**. What you wear raises your **charm**.
- **Furniture shops** the same way. Good things in your home raise **charm**, and can raise **mood**.
- The home's **wardrobe** holds the clothes you own.

## Why

Charm today comes only from who someone is (the seed, or the difficulty for the player) and from feelings for a while ([stats](stats.md#charm-30-november-2026)). Clothes and furniture give everyone something they can do about it, and give the shops a reason to be visited. They also give the supply chains goods worth carrying: cloth to the tailor's, a chair from the joiner's to the furniture shop.

## The shape

- **Shops.** A clothes shop and a furniture shop join the business list, staffed like the rest ([big town](big-town.md): many workers per job). The tailor's, the cobbler's and the carpenter's already exist; they can supply them, as links in a chain.
- **Procedural goods.** Each piece is put together from the word database by the seed: a kind (coat, scarf, boots; chair, rug, lamp), a material, a colour and a make. Its quality comes from the seed too. No list of named items is written by hand. Packs can add their own words.
- **Wearing.** A character wears a few things at once. What they wear shows to anyone who sees them, in plain words ("in a green wool coat"), never as a number. A wardrobe at home keeps the rest.
- **Charm from clothes.** Well-made clothes that suit the wearer add a little charm while worn. What suits someone varies by person and seed, so it isn't one best coat for everyone. Worn-out or unsuitable clothes count for nothing; they never take charm away below the person's own.
- **Furniture at home.** Good pieces raise the charm of a home: visitors feel it, as they come to know you. Living with them lifts mood a little each day, by a seeded amount that differs by nature; some people barely notice their surroundings, and that is a strength too (they're content anywhere).
- **The same rules for everyone.** Townsfolk buy, wear and furnish by the same rules, as their means and tastes allow. It shows in what the player sees of them.

## The owner's answers (13 December 2026)

All of it is in the base game, with money:
- **Paying.** Clothes and furniture are bought with money ([money](money.md)).
- **Wear.** Clothes wear out and need replacing, which keeps the shops and their chain busy.
- **Uniforms and fancy dress.** In the base game: work clothes and uniforms for those whose jobs have them (the law, [law and combat](law-and-combat.md)), and fancy dress for occasions.
- **How much charm.** A point or two at most from clothes, so someone's own nature still matters most.

## Steps

1. Clothes as procedural items from the word database, worn and kept in the wardrobe, and seen by others.
2. A clothes shop supplied by the tailor's and cobbler's, through a chain, and bought with money.
3. Charm from what someone wears; clothes wearing out.
4. Uniforms and work clothes, and fancy dress for occasions.
5. Furniture shop, furniture at home, and its effect on charm and mood.

Each step works in small towns for tests and is played in a large town with a printout read through.

## The design in detail (14 December 2026)

Built on [materials](materials.md): every coat and chair is a thing of a kind, made of a material, with a condition and a make (rough, plain, fine). This plan adds what's particular to clothes and to furniture.

### What the code has now

- Homes are furnished from the catalog with seeded words: the player's home (`home_furnishings.go`) and the townsfolk's flats (version 205). The furniture can't be bought, moved or changed.
- Charm is a hidden level from 1 to 10 with its own moments (`charm.go`). Nothing anyone owns changes it.
- Nobody wears anything. People are described without clothes.

### Clothes as data

| Table | Columns | What it holds |
| --- | --- | --- |
| `garment_kind` | id, name, slot, size, made_of, eras, formal | Kinds of clothing: coat, jumper, dress, trousers, boots, hat, scarf, gloves, and the setting's own (a flight suit, an oilskin). `slot` is head, top, outer, legs, feet or extra, so people wear one thing per slot. `formal` from 0 to 2. |
| `colour` | name, family, eras | Colours by family (warm, cool, earth, bright, dark) and the eras that have them. |
| `garment_style` | id, words, eras | Cut and style in words: "long", "double-breasted", "patched at the elbows". |
| `role_uniform` | role, slot, garment, colour | Work clothes and uniforms for the roles that have them: the police, the nurse, the porter's apron, the chef's whites. |
| `occasion_dress` | occasion, formal, extra | What an occasion asks for: a funeral is dark and formal, a town day is bright, fancy dress for a party picks from a seeded costume list. |

### Wearing and being seen

- **Everyone wears one thing per slot,** chosen in the morning:
  - by their taste (a seeded favourite colour family and style), the weather and the season (coats in winter, hats in sun), their work, and the day's occasion;
  - townsfolk choose for themselves;
  - the player chooses with `wear THING` and `take off THING`, or lets the character dress (`dress for the day`).
- **What others see:**
  - the one or two most noticeable things, in plain words: "in a long green wool coat", "in muddy boots";
  - a uniform says the job: "in a constable's uniform";
  - never a number.
- **Noticing a change** (owner, 14 December, with haircuts):
  - someone who knows you may notice new clothes or a new haircut, by how attentive they are and how close you are;
  - a comment in talk ("New coat?"), warmer from a friend, a raised eyebrow from someone prickly;
  - being noticed lifts mood a little, by nature.
- **Charm from clothes:**
  - clothes that suit the wearer add up to two points of charm while worn, never more, so who someone is still matters most;
  - what suits someone is seeded per person: their colouring takes some colour families better, their build some styles;
  - fine make counts more than plain, rough or worn less;
  - worn-out clothes count for nothing, never below the person's own charm.
- **Wear and dirt:**
  - clothes wear with use (materials' condition rule): wool and leather last, cotton less;
  - they get dirty from work, rain and mud, and are washed at home or at the laundry;
  - mended by the tailor and cobbler, or replaced.
- **The wardrobe** at home holds what isn't worn. Clothes can be given as gifts, and a gift that suits the receiver's taste warms them more.

### Furniture

| Table | Columns | What it holds |
| --- | --- | --- |
| `furniture_kind` | id, name, size, made_of, eras, room, comfort | Chair, table, bed, rug, lamp, shelf, clock, picture, and the setting's own. `room` says where it fits. `comfort` from 0 to 2. |
| `furniture_style` | id, words, eras | Its look: "carved", "painted", "plain", "worn smooth with use". |

- **Buying:**
  - at the furniture shop, the carpenter's, the second-hand or charity shop, or made yourself ([materials](materials.md), crafting);
  - big pieces are delivered by the shop's porter, a small supply-chain run to your door, so the delivery can be late;
  - furniture is heavy, so carrying a chair home yourself follows the strength rule.
- **At home:**
  - furniture goes on the home's free squares (the existing placements);
  - `place THING` puts it, and `move THING` moves it;
  - old pieces can be sold, given away or kept.
- **What it does:**
  - **The home's charm:** visitors feel it, by the pieces' make and how well they go together (colours and styles in the same family). A visitor's liking warms a little faster in a home they find pleasant, by their own nature.
  - **Mood:** living with things you like lifts mood a little each morning, seeded by how much someone notices their surroundings. Someone who barely notices is content anywhere, which is their strength.
  - **Comfort:** a good bed improves sleep quality a step; a comfortable chair lets someone rest sooner.
  - **Noticing:** visitors notice a new piece as they notice new clothes.
- **Townsfolk too:** they buy, sell, make and arrange by their means and taste, so homes change over time, and a long-lived town's homes show their people's years.

### Making things, keeping things, and too many things (owner, 14 December 2026)

"Since we're having furniture and there is something about crafting, maybe we can craft decorations, clothes and furniture. And maybe hoarding is a thing in the game: NPCs and the player can become hoarders and stuff happens to you. There should be storage shelters as well."

- **Crafting them,** by the crafting rule in [materials](materials.md), with a skill for each that grows by practice, or a mentor ([mentors](mentors.md)):
  - **clothes:** sewing and knitting from cloth and yarn (a scarf first, a coat later), mending as the first step;
  - **furniture:** woodwork from timber and nails (a stool first, a chest of drawers later), and upholstery;
  - **decorations:** a seeded list fitting the era, such as a painted plate, a rag rug, a framed sampler, a pressed-flower picture, a paper lantern, a carved bird, a patchwork cushion.
  - **What they're like:** what's made takes its maker's skill as its make (rough, plain or fine) and their seeded taste in colour and style. A beginner's wobbly stool is still theirs.
  - **Uses:** things made can be kept, given, sold at the market or a shop, or entered at the town fair ([town calendar](town-calendar.md)).
- **Decorations** count with furniture for a home's charm and its owner's mood, by how well they go together. Too many works against it (below).
- **Keeping things, from tidy to hoarding:**
  - a seeded leaning per person, the player too, from keeping almost nothing to keeping everything, leaned by nature (careful and sentimental people keep more);
  - every home has room for so much, by its size and furniture (shelves, cupboards, a wardrobe hold more);
  - someone who keeps buying, picking up, making and being given things, and lets nothing go, fills it.
- **What happens as a home fills,** step by step, told in words and never as a number:
  - first it's cosy, then cluttered, then crammed, then a path between piles;
  - a cluttered home loses its charm for visitors, and some stop coming;
  - a crammed one makes sleep worse (the bed is half covered) and things harder to find (a search can fail);
  - at worst a pile topples (a bruise, a broken thing), a fire risk worries the neighbours, and the town talks;
  - someone close may notice and offer to help sort it out, by their nature.
  - **Hoarding is a slide, not a switch:** the leaning makes it likelier, and moving things on reverses it.
  - **Each end has its strength:** a keeper always has the thing someone needs; someone who keeps nothing is light on their feet and never loses anything in a pile.
- **Clearing out:** sorting things into keep, give, sell or throw away is a long action, easier with a friend's help. Giving things to the charity shop, selling at a car-boot or jumble sale, or skipping them all count, and townsfolk do it by the same rules.
- **Storage places:** a seeded pick by era and setting: a rented lock-up, a storage shed on the allotments, a self-storage unit, the colony's cargo bay, a barn loft.
  - Each rents a space of a size for a weekly price ([money](money.md)), holds things by size and weight ([materials](materials.md)), and has opening hours and a keeper.
  - Things in storage don't fill the home, but you have to go there to use them.
  - A hoarder may rent one, then two. The storage keeper notices.
  - Unpaid rent piles up and the space is cleared: the town's law, never a surprise, with letters first.
- **Clocks and watches** (owner, 14 December 2026: "it's crafting, and it ties in with hoarding and charm, hand watches and grandfather clocks in houses making them better"):
  - **The trade:** a clockmaker's or watchmaker's in most towns, by era and setting (a clock-and-watch repairer, a horologist's, the colony's chronometer bench); staffed like any workplace, with apprentices. It mends what [materials](materials.md) sends it and makes new pieces.
  - **What's made, a seeded list by era:** a pocket watch, a wristwatch, a carriage clock, a mantel clock, a cuckoo or bird clock, a wall clock, a grandfather (longcase) clock, an alarm clock; each from parts (case, movement, face, hands, a spring or weights), so the parts can come by a chain ([supply chains](supply-chains.md)).
  - **A skill of its own,** clockwork, grown by practice or a mentor ([mentors](mentors.md)). A beginner starts by mending and cleaning; making a movement comes late. Fine hands (Coordination) help, and patience counts.
  - **What a clock does in a home:** it counts with furniture for charm, by how fine it is and how it suits the room (a grandfather clock in the hall is the grand piece); its tick and chime are sounds the house has ([sound](sound.md)), soothing to some and a bother to light sleepers, by nature. A clock that's run down or wrong is noticed by the careful.
  - **A watch is worn,** in the accessory slot ([clothes](#clothes-as-data)): a fine one adds a little charm, someone noticing may comment, and the wearer always knows the time to the minute while others say "around noon".
  - **Keeping:** clocks and watches are a classic collection, so a keeper can end up with a wall of them, ticking out of step; it fills a home like anything else, and a run of chimes at the hour is how the neighbours know.
  - **Worth and gifts:** an heirloom watch handed down, a clock given at a wedding or a retirement; they can be sold, pawned or stolen ([law and combat](law-and-combat.md)), and an engraving names whose it was.
- **Same rules for everyone:** townsfolk make, keep, hoard, clear out and rent storage by their nature and the seed. A neighbour's cluttered windows are something the player can notice.

### Steps

(After [materials](materials.md) steps 1 to 3.)

1. **Clothes as things:** kinds, colours, styles, slots; everyone dressed by taste, weather and work; what others see.
   - Test: everyone in a town is dressed with one thing per slot; descriptions name the noticeable pieces; a uniform shows the job.
2. **Buying clothes** at the clothes shop, the tailor's and the cobbler's, supplied by a chain; the wardrobe; gifts.
3. **Charm and noticing:** suits-the-wearer charm, capped at two; noticing new clothes and haircuts.
   - Test: charm from clothes never passes two or falls below the person's own; close, attentive people notice more often.
4. **Wear, dirt, washing and mending.**
5. **Uniforms and occasions:** work clothes on shift, dark clothes at a funeral, fancy dress at a party.
6. **Furniture:** buying, delivery, placing, the home's charm, mood and comfort.
7. **Crafting clothes, furniture and decorations,** with a skill each; then **clocks and watches** at the clockmaker's, with the clockwork skill.
   - Test: a town's clockmaker makes and mends by skill; a grandfather clock raises a home's charm and chimes on the hour for those in earshot; a light sleeper sleeps worse beside a loud tick; a watch wearer is told the exact time.
8. **Keeping and hoarding:** room in a home, the slide from cosy to crammed and what it does, clearing out.
   - Test: the leaning spans the range across a town; a crammed home lowers sleep and visitors' liking; clearing out reverses it; the player is treated the same.
9. **Storage places:** renting, using and losing a space.
   - Test: a well-matched home warms visitors faster; a better bed improves sleep a step; someone who barely notices is unaffected.

Each step is played live in a large town and the base-game printout is read.
