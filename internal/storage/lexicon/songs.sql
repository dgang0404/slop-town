-- SPDX-License-Identifier: GPL-3.0-or-later
-- Your own songs, and what they're played on (internal/simulation/songs.go). What
-- plays them comes with what they're on, after a comma: they go together.
INSERT INTO pattern VALUES
 ('song-player','{phrase:song-player}'),
 ('song-player-detail','{phrase:song-player-detail}'),
 ('song-walk','You go over to the {player}.'),
 ('song-on','You put a {record} on the {player}: {title}, by {composer}. {phrase:song-start}'),
 ('song-off','You turn off the {player}. {phrase:song-off}'),
 ('fail-song-where','There''s nothing here to play music on. Yours is at home.'),
 ('fail-song-theirs','It''s their music, in their home.'),
 ('fail-song-unknown','You haven''t got that one.'),
 ('fail-song-same','That''s the one that''s on.'),
 ('fail-song-quiet','There''s no music on.'),
 ('fail-song-args','Say play song and its name, or stop the music.');
INSERT INTO slot_word VALUES
 ('phrase','song-player','wind-up gramophone, record','{"setting":"twenties"}'),
 ('phrase','song-player','record player, record','{"setting":"fifties"}'),
 ('phrase','song-player','radiogram, record','{"setting":"fifties"}'),
 ('phrase','song-player','CD player, CD','{"setting":"present-day"}'),
 ('phrase','song-player','record player, record','{"setting":"present-day"}'),
 ('phrase','song-player','chip player, music chip','{"setting":"colony"}'),
 ('phrase','song-player','hand-cranked gramophone, record','{"setting":"after-the-floods"}'),
 ('phrase','song-player','solar record player, record','{"setting":"garden-town"}'),
 ('phrase','song-player','gramophone, record','{"era":"historical","rarity":"rare"}'),
 ('phrase','song-player-detail','your own, with your music in a stack beside it','{}'),
 ('phrase','song-player-detail','yours, and kept free of dust','{}'),
 ('phrase','song-player-detail','it came with you, wrapped in a jumper','{}'),
 ('phrase','song-player-detail','a scratch down one side, and your music leaning against it','{}'),
 ('phrase','song-start','The first notes fill the room.','{}'),
 ('phrase','song-start','There’s a moment of quiet, and then it begins.','{}'),
 ('phrase','song-start','You turn it up a little.','{}'),
 ('phrase','song-start','The room feels different at once.','{}'),
 ('phrase','song-off','It’s very quiet.','{}'),
 ('phrase','song-off','You can hear the clock again.','{}'),
 ('phrase','song-off','The tune goes on in your head for a bit.','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('sound','whether the page plays the town and its music aloud'),
 ('play song','one of yours, on what you have at home; it plays at its own speed while you get on'),
 ('stop the music','turns off what''s playing at home');
