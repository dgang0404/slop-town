-- SPDX-License-Identifier: GPL-3.0-or-later
-- The town council and its hall (docs/plans/council-and-care.md; roadmap
-- step 12, owner, 14 and 17 December 2026). The base game's council is the
-- town's own people, chosen at open meetings. Each setting has its own words
-- for the body and the hall it meets in: a seeded pick, kept with the town.
INSERT INTO pattern VALUES
 ('words-council_name-present-day','the town council|the community council'),
 ('words-council_hall-present-day','town hall|community hall'),
 ('words-council_name-twenties','the town council|the borough council|the parish council'),
 ('words-council_hall-twenties','town hall|meeting house|assembly rooms'),
 ('words-council_name-fifties','the town council|the borough council|the parish council'),
 ('words-council_hall-fifties','town hall|co-operative hall|meeting house'),
 ('words-council_name-colony','the colony assembly|the settlers'' council'),
 ('words-council_hall-colony','assembly dome|common hall|meeting house'),
 ('words-council_name-after-the-floods','the rebuilding council|the town assembly'),
 ('words-council_hall-after-the-floods','meeting house|common hall'),
 ('words-council_name-garden-town','the co-operative|the common council|the town assembly'),
 ('words-council_hall-garden-town','co-operative hall|common house|meeting house'),
 ('words-council_name','the town council'),
 ('words-council_hall','town hall');
