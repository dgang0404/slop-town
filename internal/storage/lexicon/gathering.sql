-- SPDX-License-Identifier: CC0-1.0
-- Gathering (docs/plans/gathering.md; internal/simulation/gathering.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('gather-done','It comes away at last: a {thing}, and nobody could say you hadn''t earned it.'),
 ('gather-two','The work goes well, and there''s time for another. That''s two, and each a {thing} worth having.'),
 ('gather-none','You work at it till your arms ache, and there''s nothing worth carrying at the end of it.'),
 ('gather-here','You could gather {what} here.'),
 ('raw-sold','{Name} turns the {thing} over, nods, and counts out {price}.'),
 ('raw-sold-needed','{Name} nearly takes your hand off. “Nothing came today. You''ve saved me.” That''s {price} for the {thing}.'),
 ('fail-gather-place','There''s no {what} to be had here.'),
 ('fail-gather-shut','It isn''t safe with nobody about. Come back while they''re working.'),
 ('fail-gather-share','You''ve had your share for today. Leave some for everybody else.'),
 ('fail-gather-hands','You couldn''t carry a {thing} as well as what you have.'),
 ('fail-gather-args','Use gather and what you''re after: wood, stone, ore, coal or clay.'),
 ('fail-raw-shut','{Name} isn''t buying just now.'),
 ('fail-raw-broke','{Name} would take the {thing}, but there isn''t the money in the till today.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('gather','most of an hour''s hard work: the right tool gets more, and you can use it or sell it');
INSERT INTO skill VALUES ('gathering','gathering','["strength","coordination"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id='gathering')) WHERE id='skill-data';
-- The tools, at the hardware shop.
INSERT INTO shop_ware(kind,list_order,name,least,most) VALUES
 ('hardware-shop',20,'axe',10,18),
 ('hardware-shop',21,'pick',10,18),
 ('hardware-shop',22,'spade',8,14);
