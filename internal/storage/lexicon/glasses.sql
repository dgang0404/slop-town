-- SPDX-License-Identifier: CC0-1.0
-- Glasses worn, and chosen for a look (internal/simulation/glasses.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('glasses-on','You put your glasses on.'),
 ('glasses-off','You take your glasses off and put them away.'),
 ('glasses-off-weak','You take your glasses off, and everything past your own hand goes soft at the edges.'),
 ('glasses-knocked','Your glasses go flying. You find them by feel. They''re off till you put them back on.'),
 ('glasses-broken','Your glasses hit the ground, and something cracks. You''ll need another pair.'),
 ('fail-glasses-none','You haven''t got any glasses.'),
 ('fail-glasses-on','They''re on your nose already.'),
 ('fail-glasses-off','They''re off already.'),
 ('fail-glasses-args','Use take off my glasses, or put on my glasses.'),
 ('words-look_frames','round|square|gold-rimmed|heavy black|thin wire|tortoiseshell');
INSERT INTO command_hint(prefix,hint) VALUES
 ('take off my glasses','if your eyes are weak, you notice less without them'),
 ('put on my glasses','see as well as anybody, and think a little sharper');
INSERT INTO slot_word VALUES ('phrase','closer-mark','There’s a pair of round glasses on the nose.','{}');
UPDATE pattern SET body = body || '|There’s a pair of {~look_frames} glasses on the nose.' WHERE id = 'look-flips-mark';
UPDATE pattern SET body = body || '|glasses' WHERE id = 'look-features-mark';
