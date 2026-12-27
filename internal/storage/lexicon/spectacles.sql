-- SPDX-License-Identifier: CC0-1.0
-- Eye tests at the optician's (internal/simulation/spectacles.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('eyes-fine','You read the card down to the smallest row. There''s nothing wrong with your eyes.'),
 ('eyes-weak','Halfway down the card the letters turn into beetles. You need glasses. A pair would be {amount}.'),
 ('eyes-had','You read the card to the bottom row, and the maker''s name under it. Your glasses are doing their job.'),
 ('eyes-pair','You put them on, and look out of the window. There are leaves on the trees, one at a time. You pay {amount}.'),
 ('eyes-plain','There''s only plain glass in them, but they suit you. You pay {amount}.'),
 ('eyes-wears','{Name} is wearing glasses.'),
 ('fail-eyes-shut','You can do that at the optician''s, while it''s open.'),
 ('fail-eyes-untested','Have your eyes tested first.'),
 ('fail-eyes-had','You''ve got your glasses.'),
 ('fail-eyes-dear','A pair is {amount}, and you haven''t got it on you.'),
 ('fail-eyes-args','Use eye test, or have glasses made.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('eye test','find out if you need glasses, at the optician''s'),
 ('have glasses made','pay for a pair: they help weak eyes, and good eyes wear them for show');
