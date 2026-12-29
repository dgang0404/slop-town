-- SPDX-License-Identifier: GPL-3.0-or-later
-- Agreeing a time to meet and play (internal/simulation/meet_to_play.go).
INSERT INTO pattern VALUES
 ('meet-play-ask','You ask {name} to meet you {when}, {where}, and play {title}.'),
 ('meet-play-yes','“{phrase:meet-play-yes}” says {name}.'),
 ('meet-play-no','“{phrase:meet-play-no}” says {name}.'),
 ('meet-play-arrives','{Name} {phrase:meet-play-arrives} a {instrument}.'),
 ('meet-play-late','{Name} {phrase:meet-play-late} a {instrument}.'),
 ('meet-play-missed','{phrase:meet-play-missed} {Name} isn''t coming.'),
 ('meet-play-remind','{phrase:meet-play-remind} you''re to play {title} {when}, {where}.'),
 ('fail-meet-play-args','Say meet, their name, to play, the piece, when, and at home or here.'),
 ('fail-meet-play-when','That''s too soon, or gone by. It can be this afternoon at three, tonight at seven, or the same times tomorrow.'),
 ('fail-meet-play-have','One of you has another time to play agreed already.'),
 ('fail-meet-play-none','“I''ve nothing to play that on,” says {name}.'),
 ('fail-meet-play-piano','“I can''t bring a {thing} with me,” says {name}.');
INSERT INTO slot_word VALUES
 ('phrase','meet-play-yes','I’ll be there,','{}'),
 ('phrase','meet-play-yes','Lovely. I’ll bring my things,','{}'),
 ('phrase','meet-play-yes','Good. That gives me time to look at my part,','{}'),
 ('phrase','meet-play-no','I can’t make it then,','{}'),
 ('phrase','meet-play-no','That’s no good for me, sorry,','{}'),
 ('phrase','meet-play-no','I’d rather not,','{}'),
 ('phrase','meet-play-arrives','is here, with','{}'),
 ('phrase','meet-play-arrives','arrives on time, carrying','{}'),
 ('phrase','meet-play-arrives','has come, as they said, with','{}'),
 ('phrase','meet-play-late','comes in late and out of breath, with','{}'),
 ('phrase','meet-play-late','turns up at last, all apologies, with','{}'),
 ('phrase','meet-play-missed','You’ve waited long enough.','{}'),
 ('phrase','meet-play-missed','You look at the clock again.','{}'),
 ('phrase','meet-play-remind','Before you forget:','{}'),
 ('phrase','meet-play-remind','It’s nearly time:','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('meet * to play','agree a time: they bring their instrument');
