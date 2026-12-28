-- SPDX-License-Identifier: GPL-3.0-or-later
-- The music shop (internal/simulation/music_shop.go): instruments, sheet music and
-- what the town plays its music on. The pieces it has are the seed's.
INSERT INTO street_business(list_order, kind, place, job, name, job_name, opens, closes) VALUES
 (82, 'music-shop', 'shop', 'seller', 'music shop', 'music seller', 9, 17);
INSERT INTO shop_ware(kind, list_order, name, least, most, food, use, hobby) VALUES
 ('music-shop', 1, 'music stand', 8, 14, 0, 'hobby', 'music'),
 ('music-shop', 2, 'metronome', 9, 16, 0, 'hobby', 'music'),
 ('music-shop', 3, 'tuning fork', 3, 6, 0, 'hobby', 'music'),
 ('music-shop', 4, 'music box', 12, 22, 0, 'gift', '');
INSERT INTO workplace_stock VALUES ('music-shop','box of sheet music',3,5,5,9);
INSERT INTO place_in_setting(setting, kind, name, job_name) VALUES
 ('present-day', 'music-shop', NULL, NULL),
 ('twenties', 'music-shop', 'music seller''s', NULL),
 ('fifties', 'music-shop', 'music and record shop', NULL),
 ('colony', 'music-shop', 'archive kiosk', 'archive keeper'),
 ('after-the-floods', 'music-shop', 'swap stall', 'stallholder'),
 ('garden-town', 'music-shop', 'music library', 'music keeper');
INSERT INTO place_in_region(region, kind, name, job_name) VALUES ('midwest','music-shop','music store',NULL);
INSERT INTO place_role(kind, list_order, role, least, most) VALUES
 ('music-shop', 1, 'shop assistant', 1, 2),
 ('music-shop', 2, 'tuner', 0, 1);
INSERT INTO task_words VALUES
 ('music-shop','keep','sort','sorting','sorted','the sheet music','You sort the sheet music, but a waltz ends up among the funeral marches.','You sort the sheet music, every piece in its drawer.',4,7,40,60),
 ('music-shop','serve','serve','serving','served','a customer','You serve a customer, but wrap up the wrong piece.','You serve a customer, humming them a few bars to be sure it''s the one.',2,4,30,50),
 ('music-shop','watch','tune','tuning','tuned','the instruments','You tune the instruments, and one of them drifts flat again behind your back.','You tune the instruments, one after another, until they agree.',5,10,40,60);
INSERT INTO role_work(kind, role, action) VALUES
 ('music-shop','','keep'),
 ('music-shop','shop assistant','serve'),
 ('music-shop','tuner','watch');
INSERT INTO street_station VALUES ('music-shop','desk');
INSERT INTO task_moment VALUES
 ('music-shop','keep',1,'Two pages of one piece are stuck together.','ease them apart with a paper knife','pull','They come apart clean, and the tune makes sense again.','There’s a bar missing now, and a hole where it was.'),
 ('music-shop','keep',2,'Somebody’s written fingerings all over a piece you’ve just been brought.','rub them out, gently','sell it as it is','It could be new.','The next player follows them, and ties their hands in a knot.'),
 ('music-shop','keep',3,'There’s a piece with no name on it.','hum it, and ask who knows it','put it at the back','Somebody at the counter joins in on the second line, and tells you.','It stays nobody’s.'),
 ('music-shop','serve',1,'They want the one that goes “dum, da-da dum”.','ask them to sing a bit more','find something with a dum in it','By the fourth bar you have it.','It’s a march. They wanted a lullaby.'),
 ('music-shop','serve',2,'A beginner’s holding the hardest piece you sell.','show them an easier one by the same hand','wrap it up','They go off with both, one for now and one for later.','It’s back by the end of the week.'),
 ('music-shop','serve',3,'They’d like to try the violin first.','hand it over, and the bow','say it isn’t for trying','They play four notes, and three are lovely.','They go and look at a hat instead.'),
 ('music-shop','watch',1,'One string won’t hold its note.','change the string','turn the peg harder','The new one settles, and stays.','It snaps, and gets you across the knuckle.'),
 ('music-shop','watch',2,'The street’s too noisy to hear the last string.','wait for it to pass','tune it by feel','In the quiet it’s plain, and you bring it up a hair.','By feel, it’s flat.'),
 ('music-shop','watch',3,'There’s a buzz in the cello.','look for something loose','stuff a cloth in it','It’s a button. Out it comes.','Now it buzzes softly.');
INSERT INTO choice VALUES
 ('station-music-shop','noun','counter'),('station-music-shop','noun','desk'),
 ('tool-music-shop','noun','tuning_fork'),('tool-music-shop','noun','duster'),('tool-music-shop','noun','pencil');
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*shop/music-shop', 1, 'station', 'bench', 'station-music-shop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/music-shop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/music-shop', 3, 'tool', 'item', 'tool-music-shop', 'utensil-detail', 'fixture-name', 'shop-tool');
INSERT INTO slot_word VALUES
 ('phrase','keepsake','a drawer that hums when a tram goes by','{"place":"music-shop"}'),
 ('phrase','keepsake','a bust of somebody with a chipped nose','{"place":"music-shop"}'),
 ('phrase','motto','Try it. Somebody has to go first.','{"place":"music-shop"}'),
 ('phrase','motto','Wrong notes are free.','{"place":"music-shop"}');
