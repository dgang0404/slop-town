-- SPDX-License-Identifier: GPL-3.0-or-later
-- Music to carry (internal/simulation/carried_music.go): "none" where the time has none.
INSERT INTO pattern VALUES
 ('song-carried-small','{phrase:song-carried-small}'),
 ('song-carried-big','{phrase:song-carried-big}'),
 ('song-on-carried','You put on {title}, by {composer}, on the {player}.'),
 ('carried-like','“{phrase:carried-like}” says {name}, nodding along.'),
 ('carried-mind','“{phrase:carried-mind}” says {name}, about your music.'),
 ('carried-mind-late','“{phrase:carried-mind-late}” says {name}.'),
 ('fail-song-none','You’ve no songs of your own to play on it.');
INSERT INTO slot_word VALUES
 ('phrase','song-carried-small','none','{"setting":"twenties"}'),
 ('phrase','song-carried-small','pocket radio-player','{"setting":"fifties"}'),
 ('phrase','song-carried-small','pocket music player','{"setting":"present-day"}'),
 ('phrase','song-carried-small','ear chip','{"setting":"colony"}'),
 ('phrase','song-carried-small','wind-up pocket player','{"setting":"after-the-floods"}'),
 ('phrase','song-carried-small','solar pocket player','{"setting":"garden-town"}'),
 ('phrase','song-carried-small','none','{"era":"historical","rarity":"rare"}'),
 ('phrase','song-carried-big','suitcase gramophone','{"setting":"twenties"}'),
 ('phrase','song-carried-big','suitcase record player','{"setting":"fifties"}'),
 ('phrase','song-carried-big','portable speaker','{"setting":"present-day"}'),
 ('phrase','song-carried-big','shoulder speaker','{"setting":"colony"}'),
 ('phrase','song-carried-big','hand-cranked speaker','{"setting":"after-the-floods"}'),
 ('phrase','song-carried-big','solar speaker','{"setting":"garden-town"}'),
 ('phrase','song-carried-big','suitcase gramophone','{"era":"historical","rarity":"rare"}'),
 ('phrase','carried-like','Oh, I like this one!','{}'),
 ('phrase','carried-like','That’s cheered the street up,','{}'),
 ('phrase','carried-like','Leave that on,','{}'),
 ('phrase','carried-mind','Do you have to?','{}'),
 ('phrase','carried-mind','Some of us are trying to think,','{}'),
 ('phrase','carried-mind','It was so nice and quiet,','{}'),
 ('phrase','carried-mind-late','People are asleep!','{}'),
 ('phrase','carried-mind-late','Turn it off, it’s the middle of the night!','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('music','your songs, and what to type to play each'),
 ('songs','your songs, and what to type to play each');
