-- SPDX-License-Identifier: GPL-3.0-or-later
-- Townsfolk half noticing the music (internal/simulation/music_noticed.go), in our own words.
INSERT INTO pattern VALUES
 ('music-notice-curious','{phrase:music-notice-curious}'),
 ('music-notice-prickly','{phrase:music-notice-prickly}'),
 ('music-notice-warm','{phrase:music-notice-warm}'),
 ('music-notice-settled','{phrase:music-notice-settled}'),
 ('music-notice-easygoing','{phrase:music-notice-easygoing}'),
 ('music-notice-plain','{phrase:music-notice-plain}'),
 ('music-notice-said','{Name} {phrase:music-notice-said} “{said}”');
INSERT INTO slot_word VALUES
 ('phrase','music-notice-curious','Have you noticed the clocks go oddly when there’s music on?','{}'),
 ('phrase','music-notice-curious','I counted once. A song takes exactly as long as it takes, and nothing else here does.','{}'),
 ('phrase','music-notice-curious','Do you ever feel somebody’s listening from a good deal further off than the street?','{}'),
 ('phrase','music-notice-prickly','There’s always a tune about when you are. I’m not saying anything. I’m just saying.','{}'),
 ('phrase','music-notice-prickly','Three minutes, that was. Felt like I’d stood here a week, or no time at all.','{}'),
 ('phrase','music-notice-prickly','If somebody’s choosing this music, I’d like a word with them.','{}'),
 ('phrase','music-notice-warm','It’s nice, isn’t it? As if the whole day’s waiting for the end of the song.','{}'),
 ('phrase','music-notice-warm','I always think the town looks better with music on. As if somebody’s watching who likes us.','{}'),
 ('phrase','music-notice-warm','Don’t rush off. Nothing seems to happen without you when there’s a tune on.','{}'),
 ('phrase','music-notice-settled','Time ought to go at one speed. It doesn’t, with that on.','{}'),
 ('phrase','music-notice-settled','In my day a song was as long as a song. Well, it still is. It’s the rest that’s gone funny.','{}'),
 ('phrase','music-notice-settled','I set my watch by the bell. I’ve stopped setting it by the music.','{}'),
 ('phrase','music-notice-easygoing','Funny how time goes with music on. I’ve stopped trying to follow it.','{}'),
 ('phrase','music-notice-easygoing','I had somewhere to be. It’ll keep. It always does, while there’s a tune.','{}'),
 ('phrase','music-notice-easygoing','Whoever’s in charge of all this has good taste.','{}'),
 ('phrase','music-notice-plain','Funny how time goes with music on.','{}'),
 ('phrase','music-notice-plain','Is it me, or does the day hold still for a good song?','{}'),
 ('phrase','music-notice-plain','I could’ve sworn it was earlier than this before the music started.','{}'),
 ('phrase','music-notice-said','tilts their head at the music.','{}'),
 ('phrase','music-notice-said','listens, frowning a little.','{}'),
 ('phrase','music-notice-said','says it half to the music:','{}'),
 ('phrase','music-notice-said','leans over.','{}');
