-- SPDX-License-Identifier: CC0-1.0
-- Making things (docs/plans/materials.md; internal/simulation/crafting.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('make-stuff','It''s hot, dull work, and at the end of it you have a {thing}, ready to be made into something.'),
 ('make-rough','It''s a {thing}, if you''re kind about it. It''s rough, but it''s yours, and the next one will be better.'),
 ('make-plain','It''s a {thing}, and a good honest one. It''ll do what it''s for.'),
 ('make-fine','You turn the {thing} over, looking for what''s wrong with it, and there''s nothing. It''s fine work, and it''s yours.'),
 ('make-asks','{ask} Do you {one} (make 1), or {two} (make 2)?'),
 ('present-made','{Name} can tell that you made it.'),
 ('thing-rough','Whoever made it was still learning.'),
 ('thing-fine','It''s fine work. Whoever made it took their time.'),
 ('fail-make-args','Use make and what you want to make, at the bench for it.'),
 ('fail-make-what','You wouldn''t know where to start with that.'),
 ('fail-make-bench','You''d need the right bench for that: the place of somebody whose trade it is.'),
 ('fail-make-shut','There''s nobody here to lend you the bench just now.'),
 ('fail-make-parts','You''d need a {part} for that, and you haven''t got one with you.'),
 ('fail-make-none','You aren''t in the middle of making anything.'),
 ('fail-make-hands','You couldn''t carry a {thing} as well as what you have.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('make a','make it at this bench, from what you have with you'),
 ('make 1','do the first of the two'),
 ('make 2','do the second of the two'),
 ('make auto','let your character finish it');
INSERT INTO shop_ware(kind,list_order,name,least,most) VALUES
 ('hardware-shop',23,'iron bar',4,8),
 ('hardware-shop',24,'brass bar',6,12),
 ('hardware-shop',25,'sickle',8,14),
 ('haberdasher',20,'bolt of cloth',6,12),
 ('cobbler',20,'roll of leather',7,14),
 ('builders-yard',20,'sheet of glass',5,9),
 ('stationer',20,'ream of paper',4,8),
 ('carpenter',20,'bundle of willow',2,4),
 ('pottery',20,'bucket of clay',2,4),
 ('chandler',20,'cake of beeswax',3,6);
