-- SPDX-License-Identifier: GPL-3.0-or-later
-- Bug collecting (docs/plans/bug-collecting.md). Ordinary creatures a town
-- may have, from which the seed picks each town's own. where: planter
-- (planters and gardens), field (the sports field and open grass), wall
-- (walls, stones and corners of the street), wild (the long grass and
-- scrub beside the trail out of town, trail.go). time: day, dusk or night.
-- seasons: the ones it's about in, by name. rarity: 1 common, 2 uncommon,
-- 3 rare. wet: 1 if it's about in the rain.
CREATE TABLE bug (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    name TEXT NOT NULL,
    place TEXT NOT NULL CHECK (place IN ('planter', 'field', 'wall', 'wild')),
    time TEXT NOT NULL CHECK (time IN ('day', 'dusk', 'night')),
    seasons TEXT NOT NULL,
    rarity INTEGER NOT NULL CHECK (rarity BETWEEN 1 AND 3),
    wet INTEGER NOT NULL DEFAULT 0 CHECK (wet IN (0, 1))
) WITHOUT ROWID;
INSERT INTO bug(id, kind, name, place, time, seasons, rarity, wet) VALUES
 ('seven-spot-ladybird', 'ladybird', 'seven-spot ladybird', 'planter', 'day', 'spring summer autumn', 1, 0),
 ('two-spot-ladybird', 'ladybird', 'two-spot ladybird', 'planter', 'day', 'spring summer', 2, 0),
 ('honeybee', 'bee', 'honeybee', 'planter', 'day', 'spring summer', 1, 0),
 ('buff-tailed-bumblebee', 'bee', 'buff-tailed bumblebee', 'planter', 'day', 'spring summer autumn', 1, 0),
 ('red-mason-bee', 'bee', 'red mason bee', 'wall', 'day', 'spring', 2, 0),
 ('hoverfly', 'fly', 'hoverfly', 'planter', 'day', 'spring summer autumn', 1, 0),
 ('small-white', 'butterfly', 'small white butterfly', 'planter', 'day', 'spring summer', 1, 0),
 ('red-admiral', 'butterfly', 'red admiral', 'planter', 'day', 'summer autumn', 2, 0),
 ('peacock-butterfly', 'butterfly', 'peacock butterfly', 'planter', 'day', 'spring summer', 2, 0),
 ('brimstone', 'butterfly', 'brimstone butterfly', 'planter', 'day', 'spring', 2, 0),
 ('orange-tip', 'butterfly', 'orange-tip butterfly', 'field', 'day', 'spring', 2, 0),
 ('meadow-brown', 'butterfly', 'meadow brown butterfly', 'field', 'day', 'summer', 1, 0),
 ('common-blue', 'butterfly', 'common blue butterfly', 'field', 'day', 'summer', 2, 0),
 ('small-tortoiseshell', 'butterfly', 'small tortoiseshell butterfly', 'planter', 'day', 'spring summer autumn', 2, 0),
 ('green-shield-bug', 'shield bug', 'green shield bug', 'planter', 'day', 'summer autumn', 1, 0),
 ('froghopper', 'froghopper', 'froghopper', 'planter', 'day', 'summer', 2, 0),
 ('green-lacewing', 'lacewing', 'green lacewing', 'planter', 'dusk', 'summer autumn', 2, 0),
 ('garden-spider', 'spider', 'garden spider', 'planter', 'day', 'summer autumn', 1, 0),
 ('zebra-spider', 'spider', 'zebra jumping spider', 'wall', 'day', 'spring summer', 2, 0),
 ('harvestman', 'harvestman', 'harvestman', 'wall', 'dusk', 'summer autumn', 1, 0),
 ('field-grasshopper', 'grasshopper', 'field grasshopper', 'field', 'day', 'summer autumn', 1, 0),
 ('dark-bush-cricket', 'cricket', 'dark bush-cricket', 'field', 'dusk', 'summer autumn', 2, 0),
 ('crane-fly', 'crane fly', 'crane fly', 'field', 'dusk', 'autumn', 1, 0),
 ('common-darter', 'dragonfly', 'common darter dragonfly', 'field', 'day', 'summer autumn', 2, 0),
 ('azure-damselfly', 'damselfly', 'azure damselfly', 'field', 'day', 'summer', 3, 0),
 ('violet-ground-beetle', 'beetle', 'violet ground beetle', 'field', 'night', 'spring summer autumn', 2, 0),
 ('stag-beetle', 'beetle', 'stag beetle', 'wall', 'dusk', 'summer', 3, 0),
 ('cockchafer', 'beetle', 'cockchafer', 'field', 'dusk', 'spring', 2, 0),
 ('glow-worm', 'beetle', 'glow-worm', 'field', 'night', 'summer', 3, 0),
 ('rose-chafer', 'beetle', 'rose chafer', 'planter', 'day', 'summer', 3, 0),
 ('common-woodlouse', 'woodlouse', 'common woodlouse', 'wall', 'day', 'spring summer autumn winter', 1, 1),
 ('pill-woodlouse', 'woodlouse', 'pill woodlouse', 'wall', 'day', 'spring summer autumn', 1, 1),
 ('common-earwig', 'earwig', 'common earwig', 'wall', 'night', 'spring summer autumn', 1, 1),
 ('brown-centipede', 'centipede', 'brown centipede', 'wall', 'night', 'spring summer autumn winter', 1, 1),
 ('garden-snail', 'snail', 'garden snail', 'planter', 'dusk', 'spring summer autumn', 1, 1),
 ('banded-snail', 'snail', 'banded snail', 'field', 'day', 'spring summer autumn', 2, 1),
 ('black-garden-ant', 'ant', 'black garden ant', 'wall', 'day', 'spring summer', 1, 0),
 ('elephant-hawk-moth', 'moth', 'elephant hawk-moth', 'planter', 'dusk', 'summer', 3, 0),
 ('garden-tiger-moth', 'moth', 'garden tiger moth', 'planter', 'night', 'summer', 3, 0),
 ('angle-shades', 'moth', 'angle shades moth', 'wall', 'night', 'spring summer autumn', 2, 0),
 ('large-yellow-underwing', 'moth', 'large yellow underwing', 'planter', 'night', 'summer autumn', 1, 0),
 ('winter-moth', 'moth', 'winter moth', 'wall', 'night', 'winter', 2, 0),
 ('ladybird-huddle', 'ladybird', 'huddle of ladybirds', 'wall', 'day', 'winter', 3, 0),
 -- Out along the trail (hiking.go): more of them, and rarer.
 ('dor-beetle', 'beetle', 'dor beetle', 'wild', 'dusk', 'spring summer autumn', 1, 0),
 ('wood-ant', 'ant', 'wood ant', 'wild', 'day', 'spring summer', 1, 0),
 ('wolf-spider', 'spider', 'wolf spider', 'wild', 'day', 'spring summer', 1, 0),
 ('speckled-wood', 'butterfly', 'speckled wood butterfly', 'wild', 'day', 'spring summer autumn', 1, 0),
 ('small-heath', 'butterfly', 'small heath butterfly', 'wild', 'day', 'spring summer', 1, 0),
 ('common-green-grasshopper', 'grasshopper', 'common green grasshopper', 'wild', 'day', 'summer autumn', 1, 0),
 ('ringlet', 'butterfly', 'ringlet butterfly', 'wild', 'day', 'summer', 1, 1),
 ('green-tiger-beetle', 'beetle', 'green tiger beetle', 'wild', 'day', 'spring summer', 2, 0),
 ('small-copper', 'butterfly', 'small copper butterfly', 'wild', 'day', 'spring summer autumn', 2, 0),
 ('bloody-nosed-beetle', 'beetle', 'bloody-nosed beetle', 'wild', 'day', 'spring summer', 2, 1),
 ('fox-moth', 'moth', 'fox moth', 'wild', 'night', 'spring summer', 2, 0),
 ('devils-coach-horse', 'beetle', 'devil''s coach horse beetle', 'wild', 'night', 'spring summer autumn', 2, 0),
 ('dark-green-fritillary', 'butterfly', 'dark green fritillary', 'wild', 'day', 'summer', 3, 0),
 ('emperor-moth', 'moth', 'emperor moth', 'wild', 'day', 'spring', 3, 0),
 ('minotaur-beetle', 'beetle', 'minotaur beetle', 'wild', 'dusk', 'autumn winter spring', 3, 0);
-- A seeded detail for each of a town's bugs: how this town's look.
CREATE TABLE bug_detail (
    list_order INTEGER PRIMARY KEY CHECK (list_order > 0),
    word TEXT NOT NULL UNIQUE
) WITHOUT ROWID;
INSERT INTO bug_detail(list_order, word) VALUES
 (1, 'small'), (2, 'large'), (3, 'bright'), (4, 'pale'), (5, 'dark'), (6, 'glossy'),
 (7, 'dusty'), (8, 'plump'), (9, 'slender'), (10, 'quick'), (11, 'slow'), (12, 'handsome');
