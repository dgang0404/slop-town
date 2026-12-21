-- SPDX-License-Identifier: GPL-3.0-or-later
-- A heart-to-heart (loops.go): a conversation that goes round, a turn at a
-- time. h2h_worry is what's on the opener's mind and h2h_own_worry the
-- other's; each is kept for the whole talk, so it holds together.
INSERT INTO pattern VALUES
 ('words-h2h_worry','my family|money, if I''m honest|whether I''m any good at my job|getting older|someone I used to be close to|what people think of me|the future, all of it|how quiet the house gets'),
 ('words-h2h_own_worry','my family|money|whether I''m doing the right thing|getting older|an old friend I''ve lost touch with|my health, now and then|what comes next'),
 ('words-h2h_open','Can I talk to you about something?|Have you got a minute? Just you and me.|Can I tell you something, between us?'),
 ('words-h2h_open_yes','Of course. What is it?|Always. Go on.|Sit down. I''m listening.'),
 ('words-h2h_open_no','Not now, if you don''t mind.|Can it wait? I''m not up to much today.'),
 ('words-h2h_share','I''ve been worried about {~h2h_worry}.|It''s {~h2h_worry}. It keeps me up at night.|I can''t stop thinking about {~h2h_worry}.'),
 ('words-h2h_share_open','I know that feeling. With me it''s {~h2h_own_worry}.|You''re not the only one. I''ve been the same about {~h2h_own_worry}.|That''s a lot to carry. Thank you for telling me.'),
 ('words-h2h_share_guarded','Mm. These things pass.|I''m sure it''ll work out.|I don''t really know what to say.'),
 ('words-h2h_ask','And you? How are you, really?|What about you? You can tell me.|Is anything weighing on you?'),
 ('words-h2h_ask_open','Honestly? {~h2h_own_worry} has been on my mind.|Better for talking to you, but {~h2h_own_worry} weighs on me.|Since you ask: {~h2h_own_worry}. I don''t say it to many people.'),
 ('words-h2h_ask_guarded','Oh, I''m fine. Don''t mind me.|Same as ever.'),
 ('words-h2h_reassure','Whatever happens, you''ve got me.|You''re doing better than you think.|We''ll get through it.'),
 ('words-h2h_reassure_open','That means a lot.|I needed to hear that.|Thank you. Really.'),
 ('words-h2h_reassure_guarded','If you say so.|Maybe.'),
 ('words-h2h_end','Thank you for listening.|I feel lighter for saying it.|Let''s do this again some time.'),
 ('words-h2h_end_back','Any time.|My door''s always open.|Look after yourself.'),
 ('words-h2h_closes','I think that''s enough for today.|I should get on, if that''s all right.');
