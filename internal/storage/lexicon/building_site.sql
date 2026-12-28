-- SPDX-License-Identifier: CC0-1.0
-- Putting a house up, with the building pack (internal/simulation/building_site.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('build-asks','{ask} Do you {one} (build 1), or {two} (build 2)?'),
 ('build-flawed','There''s something not right in it that you can''t put your finger on.'),
 ('build-undone','Then the whole of it slides, and comes down. That''s a load gone, and it''s all to do again.'),
 ('build-hurt','It catches your hand on the way.'),
 ('build-put','You put the {thing} with the rest. It''ll do for the house.'),
 ('build-finished','You stand back, and there''s nothing left to do. It''s a house.'),
 ('build-left','By your reckoning, that leaves {n} more.'),
 ('build-look-empty','There''s a gap in the street here, pegged out with string.'),
 ('build-look-ground','Somebody''s dug a trench round a plot here, and begun to fill it.'),
 ('build-look-walls','There are walls going up here, {walls}, and not yet as high as a door.'),
 ('build-look-roof','There are four {walls} walls here, and beams across the top.'),
 ('build-look-fittings','There''s {a} {walls} house here with holes where the door and windows go.'),
 ('build-look-done','A new house stands here, all {walls} and clean edges, with nobody in it yet.'),
 ('build-done-ground','The footing''s in, and it takes your weight.'),
 ('build-done-walls','The wall''s that much higher.'),
 ('build-done-roof','There''s more roof than there was, and less sky.'),
 ('build-done-fittings','Another thing''s hung, and shuts the way it should.'),
 ('fail-build-site','You''d need to be at a plot of your own. They''re asked for at the hall.'),
 ('fail-build-dark','It''s too dark to see what you''re doing.'),
 ('fail-build-loads','There''s nothing left to build with. The council sends more of a morning, or you could bring your own.'),
 ('fail-build-stuff','You''d want timber, stone, clay, sand, glass, iron or nails in your hands for that.'),
 ('fail-build-full','There''s no room for more until you''ve used some.'),
 ('fail-build-ready','There''s nothing left to do. It''s finished.'),
 ('fail-build-choice','You haven''t started on anything yet.'),
 ('fail-build-begun','It''s begun now. It''ll have to be what you planned.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('build','have a go at your own house, at your plot: about an hour, and a load of materials'),
 ('build 1','the first way, of the two'),
 ('build 2','the second way, of the two'),
 ('build auto','let your character get on with it their own way'),
 ('build with','put something you''ve got towards the house, such as timber or stone');
