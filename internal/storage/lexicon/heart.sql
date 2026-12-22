-- SPDX-License-Identifier: GPL-3.0-or-later
-- A heart-to-heart (loops.go): a conversation that goes round, a turn at a
-- time. h2h_worry is what's on the opener's mind and h2h_own_worry the
-- other's; each is kept for the whole talk, so it holds together.
INSERT INTO pattern VALUES
 ('words-h2h_worry','my family|money, if I''m honest|whether I''m any good at my job|getting older|someone I used to be close to|what people think of me|the future, all of it|how quiet the house gets|my health|the rent going up|a friend who''s not well|my mother|letters I haven''t answered|work, mostly|whether I made the right choice|the noise next door|the winter|being on my own too much|my eyes going|a promise I can''t keep'),
 ('words-h2h_own_worry','my family|money|whether I''m doing the right thing|getting older|an old friend I''ve lost touch with|my health|what comes next|my work|the rent|someone I let down|the house|a letter I haven''t answered|the way things are going|a decision I keep putting off|being on my own|something I said|whether people like me|the winter coming|the leak over the kitchen|a cough that won''t clear|my sister|my brother|my mother|my father|an argument at work|money owed to a friend|sleep, or the lack of it|what people are saying|a promise I made|the {~thread_fixture} at home that keeps breaking'),
 ('words-h2h_open','Can I talk to you about something?|Have you got a minute? Just you and me.|Can I tell you something, between us?|Could we talk? Properly, I mean.|Are you free for a bit? I need a word.|Can I be honest with you about something?|Do you mind if I tell you something?'),
 ('words-h2h_open_yes','Of course. What is it?|Always. Go on.|Sit down. I''m listening.|Yeah, of course. What''s up?|Course you can.|Take your time.|I''m all ears.|Anything. What''s wrong?'),
 ('words-h2h_open_no','Not now, if you don''t mind.|Can it wait? I''m not up to much today.|I''d rather not, if that''s all right.|Not today.|Maybe some other time.|I''m fine, honestly. Let''s leave it.|Thanks, but no.'),
 ('words-h2h_share','I''ve been worried about {~h2h_worry}.|It''s {~h2h_worry}. It keeps me up at night.|I can''t stop thinking about {~h2h_worry}.|It''s {~h2h_worry}. I don''t know what to do.|Mostly {~h2h_worry}, if I''m honest.|I keep going over {~h2h_worry}.'),
 ('words-h2h_share_open','I know that feeling. With me it''s {~h2h_own_worry}.|You''re not the only one. I''ve been the same about {~h2h_own_worry}.|That''s a lot to carry. Thank you for telling me.|I understand. I''ve had {~h2h_own_worry} on my mind too.|Thank you for trusting me with that.|That sounds hard. I''m glad you said it.'),
 ('words-h2h_share_guarded','Mm. These things pass.|I''m sure it''ll work out.|I don''t really know what to say.|It''ll sort itself out.|Try not to dwell on it.|These things happen.|Hm.'),
 ('words-h2h_ask','And you? How are you, really?|What about you? You can tell me.|Is anything weighing on you?|How about you? What''s on your mind?|Your turn. How are things?|And how are you holding up?|What about you, then?'),
 ('words-h2h_ask_open','Honestly? I keep thinking about {~h2h_own_worry}.|Better for talking to you, but {~h2h_own_worry} weighs on me.|Since you ask: {~h2h_own_worry}. I don''t say it to many people.|If I''m honest, {~h2h_own_worry} has been on my mind.|Mostly fine. Except {~h2h_own_worry}.|Now you ask, {~h2h_own_worry}. I''ve not told anyone.'),
 ('words-h2h_ask_guarded','Oh, I''m fine. Don''t mind me.|Same as ever.|Fine, really.|Can''t complain.|Getting by.|Oh, you know. Up and down.|Nothing worth talking about.|Ticking along.'),
 ('words-h2h_reassure','Whatever happens, you''ve got me.|You''re doing better than you think.|We''ll get through it.|You''ll be all right. I know you will.|You don''t have to carry it alone.|It''ll look different in a week.|I''m on your side.'),
 ('words-h2h_reassure_open','That means a lot.|I needed to hear that.|Thank you. Really.|You''re a good friend.|I feel better already.|I''m glad I told you.|That helps more than you know.'),
 ('words-h2h_reassure_guarded','If you say so.|Maybe.|I suppose.|Mm. We''ll see.|Maybe you''re right.|Easy for you to say.|I hope so.|Perhaps.'),
 ('words-h2h_end','Thank you for listening.|I feel lighter for saying it.|Let''s do this again some time.|I''m glad we talked.|That helped. Thank you.|You''re easy to talk to.|Let''s not leave it so long next time.'),
 ('words-h2h_end_back','Any time.|My door''s always open.|Look after yourself.|You''re welcome.|No problem.|My pleasure.|Don''t mention it.'),
 ('words-h2h_closes','I think that''s enough for today.|I should get on, if that''s all right.|Let''s leave it there for now.|I think I''ve said enough.|Thanks for listening. I''d better go.|Maybe another day.|That''s all I can manage today.');
-- An argument (loops.go): row_fault is what the opener holds against the
-- other, row_their_fault what the other throws back; each kept all through.
INSERT INTO pattern VALUES
 ('words-row_fault','talk over me|leave me to clear up after you|make everything about you|forget what I''ve asked|act like I''m not there|go behind my back'),
 ('words-row_their_fault','take everything so personally|bring up old things|expect me to read your mind|keep score|never let anything go'),
 ('words-row_open','Can we talk about what you said?|I need to get something off my chest.|Something''s been bothering me, and it''s you.|We need to talk.|I''m not happy about something.|Can I be straight with you?|Something you did has been bugging me.'),
 ('words-row_open_yes','Go on, then.|What now?|All right. Say it.|Okay. Go on.|Fine. Out with it.|What is it, then?|Go ahead.|Let''s hear it.'),
 ('words-row_open_no','Not now.|I''m not doing this today.|Nope. Not now.|Not today.|I can''t face it.|Leave it.|Some other time.'),
 ('words-row_press','You never listen, that''s the trouble.|I''m not imagining it. You {~row_fault}.|Every time, you {~row_fault}.|You always do this. You {~row_fault}.|It''s not the first time you {~row_fault}.|Admit it, you {~row_fault}.'),
 ('words-row_press_cool','Maybe you''re right. I hadn''t seen it like that.|I''m listening. Go on.|Fair enough. I didn''t know it bothered you.|All right. I hear you.|I didn''t realise. I''m sorry.|You may have a point.|Tell me more.'),
 ('words-row_press_heated','Oh, and you''re perfect, are you? You {~row_their_fault}.|Here we go again.|That''s rich, coming from you.|Don''t you dare. You {~row_their_fault}.|Oh, here we go.|Look who''s talking.|Not this again.'),
 ('words-row_soften','I don''t want to fight about this.|Look, I''m not trying to start anything.|Can we start again?|I don''t want us to fall out.|Let''s not argue.|We''re better than this.|I''m sorry it came to this.'),
 ('words-row_soften_cool','No. Neither do I.|All right. Let''s.|I''d like that.|Agreed.|Me neither.|All right, then.|Yes. Let''s not.'),
 ('words-row_soften_heated','Bit late for that.|You should have thought of that before.|Too late now.|Don''t try that.|Oh, now you''re sorry.|Save it.|That''s rich.'),
 ('words-row_concede','Maybe I was unfair.|You''ve got a point. I''m sorry.|I could have said it better.|I was wrong. I''m sorry.|I shouldn''t have said that.|You''re right, and I know it.|That wasn''t fair of me.'),
 ('words-row_concede_cool','Thank you for saying that.|I wasn''t easy either.|Let''s leave it there, then.|I appreciate that.|Thanks. Let''s move on.|I was cross too.|All right. Thank you.'),
 ('words-row_concede_heated','Too right you were.|Sorry doesn''t fix it.|About time.|So you admit it.|Well, that''s something.|You''d better be.|Finally.'),
 ('words-row_end','I''m not doing this.|Forget I said anything.|I need some air.|I''m going.|We''ll talk when you''ve calmed down.|I''ve had enough of this.|That''s it. I''m off.'),
 ('words-row_end_back','Fine.|Suit yourself.|Walk away, then.|Go on, then.|Good riddance.|Whatever.|See if I care.'),
 ('words-row_closes','That''s it. I''ve had enough.|Don''t talk to me.|Leave me alone.|I''m done.|Just go.|I don''t want to talk about it.|That''s enough.'),
 ('words-row_made','We''re all right, aren''t we?|Good. I hate falling out.|Friends again?|Let''s forget it.|I''m glad we sorted that out.|No hard feelings.|Good. That''s better.|Right. Shake on it?'),
 ('words-row_sorry','About the other day. I''m sorry.|I''ve been thinking about what I said. I was out of order.|Can we put the other day behind us?|I''m sorry about what happened.|I owe you an apology.|I was out of line. Sorry.|Can we be friends again?'),
 ('words-row_sorry_yes','Water under the bridge.|Me too. I''m sorry as well.|Thank you. I''ve missed talking to you.|It''s forgotten.|Of course we can.|Apology accepted.|I''m sorry too.'),
 ('words-row_sorry_no','I''m not ready yet.|It''s going to take more than that.|Not yet.|Give me some time.|Sorry''s not enough.|I''m still cross.|Words are cheap.');
