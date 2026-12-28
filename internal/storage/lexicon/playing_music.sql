-- SPDX-License-Identifier: GPL-3.0-or-later
-- Playing an instrument yourself (internal/simulation/playing_music.go).
INSERT INTO pattern VALUES
 ('instrument-detail','{phrase:instrument-detail}'),
 ('piece-walk','You go over to the {instrument}.'),
 ('piece-begin','{phrase:piece-ready} You play {title}, by {composer}, on the {instrument}.'),
 ('piece-well','{phrase:piece-well}'),
 ('piece-fair','{phrase:piece-fair}'),
 ('piece-badly','{phrase:piece-badly}'),
 ('piece-learned','{phrase:piece-learned}'),
 ('long-keep-playing-music','You play on.'),
 ('long-finish-playing-music','{phrase:piece-ends}'),
 ('long-stop-playing-music','You leave off in the middle.'),
 ('fail-piece-where','That''s for the {instruments}, and there isn''t one here.'),
 ('fail-piece-unknown','You haven''t got the music for that.'),
 ('fail-piece-args','Say play piece and its name.');
INSERT INTO slot_word VALUES
 ('phrase','instrument-detail','well looked after','{}'),
 ('phrase','instrument-detail','second-hand, and the better for it','{}'),
 ('phrase','instrument-detail','somebody''s initials are scratched where they don''t show','{}'),
 ('phrase','instrument-detail','worn smooth where the hands go','{}'),
 ('phrase','piece-ready','You find the page.','{}'),
 ('phrase','piece-ready','You sit up a little straighter.','{}'),
 ('phrase','piece-ready','You count yourself in under your breath.','{}'),
 ('phrase','piece-ready','You try a few notes first.','{}'),
 ('phrase','piece-well','It goes as it should.','{}'),
 ('phrase','piece-well','Your hands know where they’re going.','{}'),
 ('phrase','piece-well','For once you forget to worry about the next bar.','{}'),
 ('phrase','piece-well','It sounds the way it does in your head.','{}'),
 ('phrase','piece-fair','You stumble here and there, and keep going.','{}'),
 ('phrase','piece-fair','The hard part comes round sooner than you’d like.','{}'),
 ('phrase','piece-fair','There’s a wrong note, and you nod as if you meant it.','{}'),
 ('phrase','piece-fair','You slow down for the difficult bit, and hope nobody minds.','{}'),
 ('phrase','piece-badly','Most of the notes are in there somewhere.','{}'),
 ('phrase','piece-badly','You lose your place, find it, and lose it again.','{}'),
 ('phrase','piece-badly','The tune goes one way and your fingers go the other.','{}'),
 ('phrase','piece-badly','It’s a good thing you know how it’s meant to go.','{}'),
 ('phrase','piece-learned','You didn’t look at the page once. You know it by heart.','{}'),
 ('phrase','piece-learned','You notice you’ve stopped needing the page. It’s yours now.','{}'),
 ('phrase','piece-ends','You let the last note go.','{}'),
 ('phrase','piece-ends','That’s the end of it. The quiet comes back.','{}'),
 ('phrase','piece-ends','You get to the end, and breathe out.','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('play piece','one you have the music for, on your own instrument or one that''s here');
