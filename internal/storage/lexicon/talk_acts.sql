-- SPDX-License-Identifier: GPL-3.0-or-later
-- Change the subject… and End the talk… (talk_acts.go): changing the subject
-- of a talk under way, and its answer by how the talk was going; a plain
-- goodbye, and its answer, warm or cool.
INSERT INTO pattern VALUES
 ('words-change_subject','Anyway. Enough about that.|Let''s talk about something else.|But never mind all that.|Still, that''s enough of that.|Anyway, how are things with you?|Let''s leave that there.|Can we talk about something else?|I''d rather not go on about it. Something else?|Changing the subject, if you don''t mind.|That''s enough of that for one day.|Let''s not dwell on it.|Well. Moving on.|Mind if we talk about something else?|Let''s put that to one side.|Never mind that now.'),
 ('words-change_subject_glad','Yes, let''s.|Suits me.|Gladly.|Probably for the best.|Thank goodness.|Please.|I was hoping you''d say that.|Fine by me.|Good idea.|Yes. Let''s leave it.'),
 ('words-change_subject_put_out','Oh. All right, then.|If you like.|I was enjoying that.|Oh. Fine.|Right. Something else, then.|Just as it was getting good.|Have it your way.|Well. If you must.'),
 ('words-change_subject_easy','Fair enough.|Go on, then.|All right. What''s on your mind?|Sure.|Right you are.|Of course.|As you like.|No harm in that.|What did you have in mind?'),
 ('words-end_talk','I''d best be going.|I should get on.|Well, I''ll let you get on.|I must be off.|Right, I''m off.|I''ll leave you to it.|Good to talk. I''ll be off now.|I won''t keep you.|Time I was going.|I''ve kept you long enough.|Better be on my way.|That''s me, then. Bye for now.|I''ll see you around.|Must dash.|Anyway, I''ll be going.'),
 ('words-end_talk_warm','Take it easy.|See you soon, then.|Take care, now.|Good to see you.|Don''t be a stranger.|Bye, then. Look after yourself.|Bye for now.|Till next time.|Go carefully.|Lovely to talk.|See you later.|All the best.'),
 ('words-end_talk_cool','Right.|Bye.|Mm. Bye.|Off you go, then.|Fine.|Yes. Goodbye.|See you.|All right.');

-- Telling how you feel without being asked (feelings_told.go), and the
-- answer: warm from someone warm or fond, short from anyone else. {worry}
-- is a real worry (worry.sql).
INSERT INTO pattern VALUES
 ('words-feel_tell_worry','I''ve been worried about {worry}, if I''m honest.|I can''t stop thinking about {worry}.|I''m worried sick about {worry}.|I''ve had {worry} on my mind all day.|Truth is, I''m fretting about {worry}.|I lie awake over {worry}.|I keep going over {worry} in my head.|I''m in a state about {worry}.|It''s {worry}. I can''t settle for thinking about it.|I''ll be honest: {worry} has me worried.'),
 ('words-feel_tell_worry_warm','Oh, that''s a lot to carry. I''m here, if it helps.|I''m sorry. That''s a real worry.|No wonder you''re out of sorts. Anything I can do?|That would worry anyone. Try not to carry it alone.|It''ll come right, I''m sure of it.|I''ll keep you in my thoughts.|You poor thing. Talk to me any time.|That''s hard. I''m glad you told me.'),
 ('words-feel_tell_worry_cool','These things have a way of sorting themselves out.|Worrying won''t change it.|Well. I hope it comes right.|Mm. That''s a shame.|Try not to dwell on it.|It''ll work out one way or another.'),
 ('words-feel_tell_low','I''m having a rotten day, if I''m honest.|I''m not myself today.|I''m a bit low today.|Today''s been a hard one.|I''m feeling pretty down, to be honest.|I can''t shake this mood today.|I''ve had better days.|Everything''s getting on top of me today.|I''m in the dumps today.|I woke up low and it hasn''t lifted.|I''m not at my best today, I''ll admit.|I feel flat today. No reason, really.'),
 ('words-feel_tell_low_warm','Oh, I''m sorry. Do you want to talk about it?|That sounds hard. I''m sorry.|I''m sorry to hear it. Anything I can do?|You don''t have to be fine all the time, you know.|Thanks for telling me. I''m here.|That''s rotten. Be kind to yourself today.|Sit with me a bit, if you like.|I''m sorry. It''ll lift, I promise.'),
 ('words-feel_tell_low_cool','We all have days like that.|It''ll pass.|Chin up.|Oh. Well, these things happen.|Mm. Sorry to hear it.|Tomorrow''s another day.'),
 ('words-feel_tell_worn','I''m worn out today.|I''m dead on my feet.|I''m shattered, honestly.|I could sleep standing up.|I''m running on empty.|I''m so tired I can hardly think.|I''ve no energy at all today.|My legs are gone. I need a sit down.|I''m done in.|It''s been a long day and I feel every minute of it.'),
 ('words-feel_tell_worn_warm','Then sit down a minute. You''ve earned it.|Go easy on yourself. Rest when you can.|You poor thing. Put your feet up.|Take a break. The world will wait.|I''m not surprised, the hours you keep.|Have a sit. I''ll keep you company.'),
 ('words-feel_tell_worn_cool','Aren''t we all.|Get an early night.|Mm. It''s that time of day.|You''ll live.|Well, sleep it off.'),
 ('words-feel_tell_cross','I''m in a foul mood, I''ll warn you.|I''m cross today, so mind me.|Something''s got under my skin today.|I''m in a temper, I''m afraid.|Don''t mind me. I''m out of sorts.|I''m fed up today.|I''m fuming, if you must know.|Today''s been one thing after another, and I''m sick of it.|I''m in no mood for anything today.|I''m short-tempered today. It''s not you.'),
 ('words-feel_tell_cross_warm','What''s got under your skin?|Oh dear. Want to get it off your chest?|I''ll tread carefully, then. What happened?|Let it out, if it helps.|Something happen? I''m listening.|Fair enough. Cross is allowed.'),
 ('words-feel_tell_cross_cool','Best keep out of your way, then.|Noted.|Don''t take it out on me.|Well, cool off before you say something.|Right. I''ll tread carefully.'),
 ('words-feel_tell_shamed','I made a fool of myself earlier.|I''ve been red in the face all day.|I did something daft earlier and I can''t forget it.|I could curl up and hide after earlier.|I''m still embarrassed about earlier.|I made such a mess of things earlier.|Don''t ask about earlier. I''m mortified.|I put my foot in it earlier, badly.'),
 ('words-feel_tell_shamed_warm','Oh, nobody will remember by tomorrow.|We''ve all done it. Don''t be hard on yourself.|I bet it wasn''t half as bad as you think.|Laugh it off. Everyone else will.|It happens to the best of us.|You''re too hard on yourself.'),
 ('words-feel_tell_shamed_cool','Well, you''ll know next time.|Mm. These things happen.|Oh dear.|Can''t be helped now.'),
 ('words-feel_tell_glad','I''m in fine spirits today.|I''m in a good mood today.|Today''s a good day.|I feel great today.|I''m happy today, for no reason at all.|Things are going well, I must say.|I woke up cheerful, and it''s stuck.|I''m on top of the world today.|I''ve a spring in my step today.|I''m in such a good mood, you''ve no idea.|Honestly, I feel wonderful today.|Life''s good at the moment.'),
 ('words-feel_tell_glad_warm','Good! It suits you.|That''s lovely to hear.|I''m glad. You deserve it.|It shows. You''re beaming.|Long may it last.|That''s catching, you know.|Good for you. Hold on to it.|Well, that''s made my day too.'),
 ('words-feel_tell_glad_cool','Lucky you.|Good for some.|Well, enjoy it.|Mm. Nice.|Wish I could say the same.'),
 ('words-feel_tell_fine','I''m all right, you know. Can''t complain.|I''m fine. Just ticking along.|Not bad at all today.|I''m doing all right.|Same as ever, really. Fine.|No complaints from me today.|I''m well enough.|Keeping on, you know. I''m fine.'),
 ('words-feel_tell_fine_warm','Glad to hear it.|Good. That''s what I like to hear.|That''s something, isn''t it?|Good. Steady''s not bad.|Long may it last.'),
 ('words-feel_tell_fine_cool','Right.|Good.|Mm.|Same here.');

-- Thanks for a kindness (kindness.go): a hand at work, a gift, comfort.
-- {when} is earlier or yesterday.
INSERT INTO pattern VALUES
 ('kind-earlier','earlier'),
 ('kind-yesterday','yesterday'),
 ('words-thank_hand','Thanks for the hand {when}.|Thank you for helping out {when}. It made a difference.|I never properly thanked you for {when}. Thanks for the help.|You were a great help {when}. Thank you.|Thanks for pitching in {when}.|I''d have been stuck without you {when}. Thanks.|Thanks again for the help {when}.|I owe you for {when}. Thank you.'),
 ('words-thank_hand_back','Any time.|Happy to help.|It was nothing.|Glad to be of use.|You''d do the same for me.|My pleasure. Call on me again.|No trouble at all.|I enjoyed it, honestly.'),
 ('words-thank_gift','Thank you for the present {when}.|I loved what you gave me {when}. Thank you.|That was so kind of you, the gift {when}.|Thanks for the gift {when}. You shouldn''t have.|I''ve not stopped smiling about the present {when}.|Thank you for thinking of me {when}.|The gift {when} was lovely. Thank you.|You really didn''t have to get me anything {when}. Thank you.'),
 ('words-thank_gift_back','I''m glad you like it.|I saw it and thought of you.|It was nothing, really.|You''re very welcome.|I hoped you''d like it.|My pleasure.'),
 ('words-thank_comfort','Thanks for listening {when}. It helped.|Thank you for {when}. I needed that.|You were kind to me {when}. Thank you.|I felt better after talking to you {when}. Thanks.|Thank you for being there {when}.|That meant a lot, {when}. Thank you.|I won''t forget how kind you were {when}.|Thanks for putting up with me {when}.'),
 ('words-thank_comfort_back','Any time. I mean that.|I''m glad it helped.|You''d do the same for me.|I''m always here.|How are you feeling now?|Don''t mention it. I''m glad you''re brighter.|Of course.');
