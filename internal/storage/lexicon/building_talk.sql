-- SPDX-License-Identifier: CC0-1.0
-- Talk of what's going up in town, and of what's falling down, with the building pack (internal/simulation/building_talk.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('words-building_who','somebody|a neighbour|somebody I know|one of our lot'),
 ('words-building_where','down the road|round the corner|along the street|a few doors down'),
 ('words-thread_goingup_open','Have you seen what {~building_who} is putting up {~building_where}?|{~building_who} is building a house. A whole house!|Have you been past {~building_where} lately? {~building_who} has started building.|I walked by {~building_where} and {~building_who} was up to the elbows in it.|There''s a new house going up {~building_where}.|Did you know {~building_who} got a plot from the council?|I keep stopping to look at that house {~building_where}.'),
 ('words-thread_goingup_reply_warm','I have! It''s coming on, isn''t it?|Good for {~building_who}. How far have they got?|I love watching a house go up.|No! I''ll have to walk round and see.|I thought I might go and lend a hand.|Lovely. The street could do with it.|I couldn''t do it. I can''t hang a picture straight.|It''ll be nice to have a light on there.'),
 ('words-thread_goingup_reply_cool','I''ve heard it. All that hammering.|We''ll see if it ever gets finished.|I suppose so.|Is that what the noise is?|I hadn''t noticed.|It''ll be no better than what was there.|There''s always somebody building something.'),
 ('words-thread_goingup_on_curious','Shall we go round and see how it''s getting on?|I wonder what they''ll do with the inside.|Do you think they''d like some help?|How many rooms do you think it''ll have?|Would you ever build one yourself?|I wonder if they''ll have us round when it''s done.'),
 ('words-thread_goingup_on_shrug','Well, it''s something to look at.|Anyway, it''s their back that''ll ache.|It''s none of my business, really.|I dare say it''ll get done.|So long as it stays up.'),
 ('words-thread_goingup_last_warm','Let''s take them something to eat while they''re at it.|I''ll come with you, if you go.|I hope it''s warm in the winter.|I''d ask for a big window, if it was mine.|Tell me when the roof''s on. I want to see that.|I might ask them how it''s done.'),
 ('words-thread_goingup_last_cool','I''ll look when it''s finished.|Rather them than me.|Mm. We''ll see.|I''ve enough to do with my own place.|Maybe.'),
 ('words-thread_goingup_back_open','Did you go and see that house {~building_where}?|How''s {~building_who} getting on with the building?|Have you been past the new house again?|Any more of that house up yet?'),
 ('words-thread_goingup_back_done','I did. There''s more of it every time I look.|I went round. It smells of new wood.|I had a good look. It''s solid enough.|I did, and I got sawdust all over me.'),
 ('words-thread_goingup_back_not','Not yet. I keep meaning to.|I haven''t been that way.|No, but I''ve heard it.|I went by, but it was too dark to see.'),
 ('words-thread_eyesore_open','Somebody ought to do something about that empty place {~building_where}.|Have you seen the state of the house {~building_where}?|That place {~building_where} is an eyesore.|It''s a shame about the empty house {~building_where}.|I had to walk past that empty place {~building_where} again.|How long has it been empty now, that place {~building_where}?'),
 ('words-thread_eyesore_reply_warm','I know. It makes me sad to look at it.|It was a good house once.|Somebody could make it nice again.|Isn''t it a shame? People need homes.|I''ve thought about asking the council for it.|You''re right. It only wants looking after.'),
 ('words-thread_eyesore_reply_cool','It''s not hurting anybody.|I''ve seen worse.|I don''t go that way.|The council will get round to it.|It''s only a house.|I hadn''t noticed.'),
 ('words-thread_eyesore_on_curious','Would you take it on, if they offered it to you?|What do you think it would need?|Who lived there, do you remember?|Do you think we could mend some of it ourselves?|Should we bring it up at the meeting?'),
 ('words-thread_eyesore_on_shrug','Well, somebody will take it, in the end.|Anyway. I try not to look.|It can''t get much worse.|I suppose it''s not up to us.|There are bigger things to worry about.'),
 ('words-thread_eyesore_last_warm','A few of us with hammers could sort it out in a week.|I''d start with the window.|I''ll say something at the hall.|It only wants somebody to care about it.|I''d put flowers out the front, for a start.'),
 ('words-thread_eyesore_last_cool','Leave it to the council.|I''ve got my own place to keep up.|Mm. Maybe.|It''s not my problem.|If you say so.'),
 ('words-thread_eyesore_back_open','Has anybody done anything about that place {~building_where}?|Did you say anything to the council about that empty house?|Is that place {~building_where} still empty?|Been past that empty house again?'),
 ('words-thread_eyesore_back_done','I said something at the hall. They wrote it down, at least.|I had a look at it. It''s not as bad as all that.|I did. I pulled a few weeds up while I was there.|I went by. The door still shuts, so there''s hope.'),
 ('words-thread_eyesore_back_not','Not a thing. It''s just the same.|No. I keep walking past it.|Nobody has, as far as I know.|I forgot, if I''m honest.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('building talk','whether people bring it up with you'),
 ('building talk on','hear what''s going up and what''s coming down'),
 ('building talk off','people don''t bring it up with you');
