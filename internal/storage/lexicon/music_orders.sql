-- SPDX-License-Identifier: CC0-1.0
-- New music at the shop, and ordering a piece (internal/simulation/music_orders.go).
INSERT INTO pattern(id, body) VALUES
 ('music-order','You order {music}, and pay {price}. “{phrase:music-order-wait}”'),
 ('music-order-in','There’s a note from the {shop}: {music} has come in.'),
 ('music-order-got','“{phrase:music-order-here}” You’re handed {music}.'),
 ('fail-music-order-where','You order music at the {shop}.'),
 ('fail-music-order-what','They look all through the big book of music, and there’s no such piece in it.'),
 ('fail-music-order-had','You have {music} already, or it’s on its way.'),
 ('fail-music-order-here','There’s no need: {music} is on the shelf, for sale.'),
 ('fail-music-order-play','There’s nothing printed to play {title} from.'),
 ('fail-music-order-money','It’s {price}, and you have only {money}.'),
 ('words-music_new','a new piece|something new'),
 ('words-music_by','somebody'),
 ('words-music_shop','shop'),
 ('words-thread_newmusic_open','They''ve got {~music_new} in at the {~music_shop}. I nearly bought it there and then.|Have you been in the {~music_shop} this week? There''s some {~music_by} just come in.|I saw {~music_new} in the {~music_shop}. I haven''t heard that in years.|Do you know {~music_new}? It''s new in at the {~music_shop}.|I stood in the {~music_shop} and hummed the whole of {~music_new}. They were very patient.|There''s new music in at the {~music_shop}. {~music_new}, for one.'),
 ('words-thread_newmusic_reply_warm','Oh, I love that one!|Is it? I''ll have to go in and see.|{~music_by}? Yes please.|I don''t know it. How does it go?|I was hoping they''d get some more in.|You should get it, and I''ll come and listen.'),
 ('words-thread_newmusic_reply_cool','I don''t know one piece from another.|Is that the slow one?|I''ve plenty of music as it is.|It''s not really my sort of thing.|If you say so.|I expect it''s dear.'),
 ('words-thread_newmusic_on_curious','What do you like to listen to?|Would you play it, or just have it on?|Shall we go in together and see what else there is?|Did you ever learn to play anything?|If you could have any piece at all, what would it be?'),
 ('words-thread_newmusic_on_shrug','Well, it''s there if you want it.|Anyway, I''ve got it stuck in my head now.|I dare say it''ll be gone by the weekend.|I only went in for a look.'),
 ('words-thread_newmusic_last_warm','Something you can dance round the kitchen to.|If it isn''t on the shelf, they''ll send for it. I might ask.|You''ve made me want to go in now.|Anything that makes the washing-up go faster.|I''d like that. Tell me when you go.'),
 ('words-thread_newmusic_last_cool','I like it quiet, mostly.|Maybe one day.|Mm. I''ll think about it.|I''ll leave the music to you.'),
 ('words-thread_newmusic_back_open','Did you ever go and look at that music in the {~music_shop}?|Did you get {~music_new}?|Have you still got {~music_new} in your head?'),
 ('words-thread_newmusic_back_done','I went in and had a look. I could have stayed all day.|I did. I''ve been humming it ever since.|I had a look through everything they''ve got.'),
 ('words-thread_newmusic_back_not','Not yet. I keep walking past when it''s shut.|I forgot all about it!|No, but I''ve been meaning to.');
INSERT INTO slot_word VALUES
 ('phrase','music-order-wait','It’ll be a few days. We’ll send you a note.','{}'),
 ('phrase','music-order-wait','Lovely choice. Give it a few days.','{}'),
 ('phrase','music-order-wait','We’ll send for it today, and let you know.','{}'),
 ('phrase','music-order-here','This came for you.','{}'),
 ('phrase','music-order-here','Ah! We’ve got something of yours.','{}'),
 ('phrase','music-order-here','Here it is, safe and sound.','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('order the music for','pay now, and it comes in a few days, to play from'),
 ('order the record of','pay now, and it comes in a few days, to listen to');
