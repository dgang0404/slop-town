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
-- {when} is just now, earlier or yesterday.
INSERT INTO pattern VALUES
 ('kind-earlier','earlier'),
 ('kind-now','just now'),
 ('kind-yesterday','yesterday'),
 ('words-thank_hand','Thanks for the hand {when}.|Thank you for helping out {when}. It made a difference.|I never properly thanked you for {when}. Thanks for the help.|You were a great help {when}. Thank you.|Thanks for pitching in {when}.|I''d have been stuck without you {when}. Thanks.|Thanks again for the help {when}.|I owe you for {when}. Thank you.'),
 ('words-thank_hand_back','Any time.|Happy to help.|It was nothing.|Glad to be of use.|You''d do the same for me.|My pleasure. Call on me again.|No trouble at all.|I enjoyed it, honestly.'),
 ('words-thank_gift','Thank you for the present {when}.|I loved what you gave me {when}. Thank you.|That was so kind of you, the gift {when}.|Thanks for the gift {when}. You shouldn''t have.|I''ve not stopped smiling about the present {when}.|Thank you for thinking of me {when}.|The gift {when} was lovely. Thank you.|You really didn''t have to get me anything {when}. Thank you.'),
 ('words-thank_gift_back','I''m glad you like it.|I saw it and thought of you.|It was nothing, really.|You''re very welcome.|I hoped you''d like it.|My pleasure.'),
 ('words-thank_comfort','Thanks for listening {when}. It helped.|Thank you for {when}. I needed that.|You were kind to me {when}. Thank you.|I felt better after talking to you {when}. Thanks.|Thank you for being there {when}.|That meant a lot, {when}. Thank you.|I won''t forget how kind you were {when}.|Thanks for putting up with me {when}.'),
 ('words-thank_comfort_back','Any time. I mean that.|I''m glad it helped.|You''d do the same for me.|I''m always here.|How are you feeling now?|Don''t mention it. I''m glad you''re brighter.|Of course.');

-- A view of a matter, asked, and agreed with or not (opinions.go): the
-- matter before the council's next meeting ({matter}, council.sql), how the town
-- is doing, and a rumour told ({who}, {them}: who it's about).
INSERT INTO pattern VALUES
 ('words-born_ask_age','How old are you, if you don''t mind my asking?|How old are you?|Can I ask your age?|What age are you, then?'),
 ('words-born_ask_birthday','When''s your birthday?|When is it, your birthday?|What day''s your birthday?|I don''t know when your birthday is. When is it?'),
 ('words-born_age','I''m {age}.|{age}.|{age}, and I feel every one of them.|{age}. How did that happen?|I''m {age}, since you ask.|{age}, last time I counted.'),
 ('words-born_birthday','It''s {birthday}.|{birthday}, the same as every year.|{birthday}. Don''t go making a fuss.|It''s {birthday}. You''ll have to remember it now.'),
 ('words-born_birthday_today','It''s today, as it happens.|Today! I wasn''t going to say anything.|You''re not going to believe it. It''s today.'),
 ('words-born_wont','I''d rather not say.|That''s for me to know.|Old enough not to answer that sort of question.|Why do you want to know?|Maybe when I know you better.'),
 ('words-born_ask_favourite','Where do you like to go, of an evening?|Where''s your favourite place in town?|Where would I find you on a free day?|Where do you go when you''ve an hour to yourself?'),
 ('words-born_favourite','{place}, when I can.|You''ll mostly find me at {place}.|Oh, {place}. I''d live there if they let me.|{place}. I like it there.|{place}, nine times out of ten.'),
 ('words-born_favourite_wont','Here and there.|I like to keep that to myself.|Nowhere special.|Why, are you following me?'),
 ('born-known-favourite','They like {place} best, they''ve told you.'),
 ('words-seen_tell','I saw {name} at {place} {when}.|{name} was at {place} {when}. I saw {them}.|{when}, that was, I saw {name} at {place}.|I ran into {name} at {place} {when}.'),
 ('words-seen_same','So did I.|I saw {them} there too.|That''s right, I was there.|Yes, I saw {them}.'),
 ('words-seen_odd','Are you sure? I saw {them} at {place}.|That''s odd. {name} was at {place}. I was there.|It can''t have been. I saw {them} at {place}.'),
 ('words-seen_new','Oh, yes?|Did you?|I must have missed {them}.|I didn''t know that.'),
 ('seen-about','Not much. I saw {them} at {place} {when}.'),
 ('seen-known','You saw {them} at {place} {when}.'),
 ('seen-claim','at {place}'),
 ('born-known-age','You know their age: {age}.'),
 ('born-known-birthday','You know their birthday: {birthday}.'),
 ('born-known-both','You know their age, {age}, and their birthday, {birthday}.'),
 ('words-opinion_ask_council','What do you make of the council''s talk of {matter}?|The council''s to take up {matter}. What do you think?|Have you a view on {matter}?|Where do you stand on {matter}?|The next meeting is about {matter}. For it or against?|What''s your feeling about {matter}?|Are you for or against {matter}?|I hear the council''s taking up {matter}. Your thoughts?|What do you think about {matter}?'),
 ('words-opinion_council_for','I''m all for it, myself.|For it, and I''ll say so at the meeting.|It''s about time, if you ask me.|I''d vote for it with both hands.|I think it''s the right thing.|For it. It''s only fair.|I''m in favour. Somebody has to be.|Yes, I''m for it. It''s long overdue.'),
 ('words-opinion_council_against','I''m against it, myself.|Dead set against it.|I can''t see the sense in it.|I''d vote it down tomorrow.|It''s a bad idea, and I''ll say so at the meeting.|Against. It''ll cost us all.|I''m not having it.|No. Leave well alone, I say.'),
 ('words-opinion_council_unsure','I haven''t made up my mind.|I can see both sides, honestly.|I don''t know enough about it to say.|Ask me after the meeting.|I''m in two minds.|It could go either way, for me.'),
 ('words-opinion_ask_town','How do you think the town''s doing these days?|What do you make of the town lately?|Do you like it here, honestly?|Is the town better or worse than it was, would you say?|How are things in town, as you see it?|What''s your feeling about the place these days?|Would you say the town''s doing well?|Happy with how things are in town?'),
 ('words-opinion_town_good','Not bad at all. People look out for each other here.|I like it. It''s a decent place to live.|Better than most, I''d say.|Doing well, I think. There''s work, and folk are friendly.|I''ve no complaints. It''s home.|It''s a good town. I wouldn''t live anywhere else.|Thriving, if you ask me.|Quiet, but I like it that way.'),
 ('words-opinion_town_bad','Going downhill, if you ask me.|Not what it was.|Hard to say anything good about it lately.|It''s tough here at the moment.|There''s not much for anyone, these days.|I''ve known it better.|It wears you down, this place.|Honestly? I''d leave if I could.'),
 ('words-agree_council_for','I''m with you. It''s about time.|Same here. I''d vote for it.|You''ll get no argument from me.|Exactly what I think.|I''m for it too.|Couldn''t agree more. It''s only fair.'),
 ('words-agree_council_against','Same here. I''d vote it down.|I''m against it too.|You''re right. It''s a bad idea.|I''d not have it either.|Exactly. Leave well alone.'),
 ('words-agree_council_unsure','Nor have I, honestly.|Me neither. I''ll see what''s said at the meeting.|Same. Both sides have a point.'),
 ('words-disagree_council_for','I can''t see it, myself. I''d vote against.|I don''t agree. It''ll cost more than it''s worth.|Really? I think it''s a mistake.|I''m against it, I''m afraid.|We''ll have to differ on that one.'),
 ('words-disagree_council_against','I don''t know. I think it''s a good idea.|I''d vote for it, myself.|Really? I''m all for it.|I think you''re wrong there. It''s needed.|We''ll have to differ on that one.'),
 ('words-agree_town_good','I think so too. It''s a good place.|Same. I''m glad I''m here.|You''re right. People are decent.|I''d say the same.|I like it too.'),
 ('words-agree_town_bad','You''re not wrong. It''s not what it was.|Same here. It''s hard going.|I''ve thought the same.|I know. Something''s got to change.|It does wear you down.'),
 ('words-disagree_town_good','Really? I''ve not found it so.|I don''t know. It''s hard going for some.|Easy for you to say.|I can''t say I agree.|You must be seeing a different town to me.'),
 ('words-disagree_town_bad','Oh, I don''t know. It''s not so bad.|Really? I like it here.|It has its good side, surely.|I think you''re being hard on it.|Cheer up. It''s better than most.'),
 ('words-agree_rumour','I''d not put it past {them}.|That sounds like {who}.|I can believe it.|Doesn''t surprise me one bit.|I wondered about that.|That fits, knowing {them}.'),
 ('words-disagree_rumour','I don''t believe it. Not {who}.|That doesn''t sound like {who} at all.|I''d want to hear it from someone who saw it.|I don''t believe a word of it.|Somebody''s got that wrong.|Not {who}. I won''t have it.'),
 ('words-disagreed_firm_rumour','Believe what you like.|Well, that''s what I heard.|Suit yourself. I know what I was told.|Time will tell.|Don''t shoot the messenger.'),
 ('words-disagreed_firm_rumour_saw','I know what I saw.|Believe what you like. I was there.|I saw it with my own eyes.|Suit yourself. I''m not making it up.|Ask anyone who was there.');
