-- SPDX-License-Identifier: GPL-3.0-or-later
-- Conversation threads (docs/plans/follow-ups.md, part 4): an opener, a
-- reply warm or cool, a line that leads on (curious or letting it go) and a
-- last word. Each line is a word list whose words hold nested slots; one
-- thread keeps a list's word all through, so "the mill" stays the mill.
INSERT INTO pattern VALUES
 ('thread-kinds','news plans remember work food'),
 -- What the town talks about.
 ('words-thread_place','mill|old chapel|bridge|market hall|post office|water tower|park|station|bandstand|laundry|library|town hall|fountain|public baths|corner shop|school|church hall|allotments|duck pond|canal|footbridge|clock tower|almshouses|old well|cattle market|harbour wall|sawmill|cinema|tannery|water mill|bus shelter|old school|reading room|cricket ground|bowling green|chemist|tram stop|village green|signal box|boathouse'),
 ('words-thread_fixture','door|sign|bench|clock|lamp|railing|gate|roof|window|weathervane|noticeboard|drain|step|fence|bell|chimney|pump|shutter|letterbox|flagpole|stile|clock face|drinking fountain|lamppost|horse trough|bus stop|sundial|statue|war memorial|bridge rail|street sign'),
 ('words-thread_object','pram|sack of potatoes|bicycle|goat|grandfather clock|wheelbarrow full of turnips|rocking horse|tin bath|ladder|stuffed owl|crate of empty bottles|birdcage|mangle|piano stool|cart wheel|hatstand|barrel|handcart|sewing machine|pile of old newspapers|ship in a bottle|brass bedstead|box of odd shoes|tuba|suit of armour|harp|bundle of umbrellas|basket of eggs|garden gnome|pair of skis|toboggan|rowing boat'),
 ('words-thread_when','this evening|at the weekend|after work|tomorrow|tonight|on Sunday|first thing tomorrow|over the holiday|next week|on your day off|one evening this week|later|on Saturday|in the morning|this weekend|some time soon|after supper|before the week is out'),
 ('words-thread_plan','walk down by the {~thread_place}|fix that {~thread_fixture} at last|have a quiet night in|visit family|try a new recipe|sort out the shed|write some letters|clear out the attic|plant some bulbs|go to bed early for once|learn a new song|take a long walk|mend my good coat|paint the back door|see an old friend|read that book I keep starting|tidy the garden|look in at the {~thread_place}|fix the {~thread_fixture} at the {~thread_place}|ask about the {~thread_old}|have a proper lie-in|bake something for the neighbours|go and watch the trains|swim in the {~thread_place}|walk out past the {~thread_place}|try fishing for once|write to my cousin|darn my socks|teach myself to whistle|sit and do nothing at all'),
 ('words-thread_old','old {~thread_fixture}|summer fair|big tree|brass band|horse that wouldn''t go|travelling circus|harvest supper|great storm|winter the river froze|parade|puppet show|bonfire|old organ|fortune teller|pie-eating contest|talent show|flood|carnival|dance at the {~thread_place}|duck race|well that ran dry|snow that lasted a month|{~thread_place} fire|choir that came from away|tug of war|spelling bee|lost dog that came home|marching band|kite festival'),
 ('words-thread_news_thing','the {~thread_place} flooding again|the {~thread_place} getting a new {~thread_fixture}|whoever left a {~thread_object} by the {~thread_place}|the racket from the {~thread_place} last night|the {~thread_place} closing early|a {~thread_object} turning up at the {~thread_place}|the row at the {~thread_place}|the new {~thread_fixture} at the {~thread_place}|the lights on at the {~thread_place} all night|the queue outside the {~thread_place}|the strange smell by the {~thread_place}|the fuss about the {~thread_fixture} at the {~thread_place}|the {~thread_place} being sold|a fox seen at the {~thread_place}|the {~thread_fixture} at the {~thread_place} coming down|the {~thread_place} getting a lick of paint|the queue at the {~thread_place}|the lights going out at the {~thread_place}|the new people by the {~thread_place}|that business at the {~thread_place}|the row over the {~thread_fixture}|the {~thread_place} shutting for a week'),
 -- News.
 ('words-thread_news_open','Did you hear about {~thread_news_thing}?|Have you heard? It''s {~thread_news_thing}.|You''ll never guess: {~thread_news_thing}.'),
 ('words-thread_news_reply_warm','No! What happened?|I heard something, but not the half of it.|Go on, tell me.|You''re joking.|Really?|What? No way.|Wow.|Seriously?|You''re kidding.|Oh my goodness.|Gosh.'),
 ('words-thread_news_reply_cool','I don''t pay much mind to that sort of thing.|Can''t say I did.|Mm. And?|No idea, me.|Dunno. Can''t say I care.|I guess.'),
 ('words-thread_news_on_curious','Well, it''s {~thread_news_thing}, and everyone''s got a different story about it.|Honestly, {~thread_news_thing}. The whole street''s talking.|It''s {~thread_news_thing}. You''d think someone would say something.'),
 ('words-thread_news_on_shrug','Oh, it''s nothing, really.|Never mind. It''ll blow over.|It''s nothing much.|Oh, it''ll sort itself out.|Don''t worry about it.|Not important.'),
 ('words-thread_news_last_warm','Well I never.|Whatever next?|I''ll go and have a look myself.|That''s this town for you.'),
 ('words-thread_news_last_cool','If you say so.|Takes all sorts.|Right.|Okay.|Hmm. Right.'),
 -- Plans.
 ('words-thread_plans_open','Got anything on {~thread_when}?|What are you up to {~thread_when}?|Doing anything {~thread_when}?|Any plans for {~thread_when}?|Busy {~thread_when}?|What''s on {~thread_when}?'),
 ('words-thread_plans_reply_warm','Not much. I thought I might {~thread_plan}.|I''m going to {~thread_plan}, if the weather holds.|I''ve been meaning to {~thread_plan}.'),
 ('words-thread_plans_reply_cool','Nothing worth telling.|Same as ever.|We''ll see.'),
 ('words-thread_plans_on_curious','I might join you {~thread_when}, if you don''t mind.|That sounds nice. You''ll have to tell me how it goes.|Ooh, that sounds fun.|Mind if I come along {~thread_when}?|You''ll have to tell me all about it.|That sounds lovely.'),
 ('words-thread_plans_on_shrug','Fair enough.|Lucky you.|Nice.|Okay.|Good for you.|Right.|Sounds all right.'),
 ('words-thread_plans_last_warm','Come along, if you like.|I''ll let you know.|You''d be welcome any time.'),
 ('words-thread_plans_last_cool','Maybe.|Mm.|We''ll see.'),
 -- Remembering.
 ('words-thread_remember_open','Do you remember the {~thread_old} at the {~thread_place}?|I was thinking about the {~thread_old} at the {~thread_place} the other day.|Do you still remember the {~thread_old} at the {~thread_place}?|Remember the {~thread_old} at the {~thread_place}?|Whatever happened to the {~thread_old} at the {~thread_place}?'),
 ('words-thread_remember_reply_warm','I do! Those were the days.|Do I ever.|How could I forget?'),
 ('words-thread_remember_reply_cool','Before my time, I think.|Vaguely.|Not really.'),
 ('words-thread_remember_on_curious','Whatever happened to the {~thread_old}, do you think?|I''ve often wondered what became of the {~thread_old}.|What happened to the {~thread_old}, I wonder?|Is the {~thread_old} still there, do you think?|I''d love to know about the {~thread_old}.'),
 ('words-thread_remember_on_shrug','Ah well, things change.|Funny what sticks with you.|Ah, those were the days.|Times change.|Long time ago now.|Oh well.'),
 ('words-thread_remember_last_warm','Someone must know. We should ask round.|Gone the way of everything, I expect. Shame.|I''ll ask about. Someone''s bound to remember.'),
 ('words-thread_remember_last_cool','Things move on.|I suppose.|Mm.'),
 -- Work.
 ('words-thread_work_thing','rush just before closing|new {~thread_fixture} put in|customer who wanted everything twice|delivery that came a day early|leak in the roof|stocktake that ran late|new start who''s learning fast|parcel that went to the wrong street|visit from the inspector|wasp nest by the back door|till that wouldn''t balance|morning everyone came in at once|crate that arrived broken|day the boss was off sick|mix-up with the keys|power cut|wrong delivery|day the {~thread_fixture} broke|queue out the door|customer who cried|note nobody could read|new {~thread_fixture} going in|mouse in the stores|week of rain|leak by the {~thread_fixture}|shift nobody wanted|lost key|stocktake|quiet Monday|sale that went wrong'),
 ('words-thread_work_open','How''s work treating you?|Busy day?|Do they keep you on your toes at work?'),
 ('words-thread_work_reply_warm','Not bad, as it goes. We had a {~thread_work_thing}.|Busy, but I don''t mind it. There was a {~thread_work_thing}.|Good, thanks. There was a {~thread_work_thing}.|Busy. We had a {~thread_work_thing}.|All right. A {~thread_work_thing} kept us going.'),
 ('words-thread_work_reply_cool','Same as ever.|It''s work.|Don''t ask.'),
 ('words-thread_work_on_curious','And how did you get on with the {~thread_work_thing}?|The {~thread_work_thing}? Go on.|The {~thread_work_thing}? What happened?|Tell me about the {~thread_work_thing}.|How did the {~thread_work_thing} go?'),
 ('words-thread_work_on_shrug','Well, it pays the bills.|Better you than me.|Work''s work.|Could be worse.|Same old.|That''s the job.'),
 ('words-thread_work_last_warm','We managed, in the end.|You''d have laughed if you''d seen it.|Not too badly. I''ll tell you about it some time.'),
 ('words-thread_work_last_cool','It''s done now.|Same as always.|Mm.'),
 -- Food.
 ('words-thread_dish','a stew|a pie with too much pepper in it|fresh bread|a soup my family swears by|something with beans|a lentil soup|dumplings|a plum crumble|potato cakes|a curry from an old recipe|a big pot of chilli|stuffed peppers|a rhubarb tart|pickled onions|a barley broth|a vegetable pie|a mushroom pasty|parsnip soup|a bean hotpot|a cabbage bake|onion bread|spiced pears|an apple cake|a carrot soup|bramble jam|nettle soup|a mushroom stew|leek and potato soup|a summer pudding|oat biscuits'),
 ('words-thread_food_open','What are you having for supper tonight?|Have you eaten anything good lately?|Eaten yet today?|Cooked anything nice lately?|What''s for tea?|Had anything tasty this week?'),
 ('words-thread_food_reply_warm','I''m trying my hand at {~thread_dish}.|I had {~thread_dish} the other day, and it was the best thing all week.|I made {~thread_dish}. Lovely.|I had {~thread_dish}, and plenty of it.|I''ve been on {~thread_dish} all week.|Nothing fancy, just {~thread_dish}.'),
 ('words-thread_food_reply_cool','Whatever''s in the cupboard.|Not really.|Nothing special.'),
 ('words-thread_food_on_curious','Oh, {~thread_dish}? You''ll have to tell me how it''s done.|That sounds good. Is it hard to get right?|Oh, {~thread_dish}? I''ve never tried it.|Ooh, {~thread_dish}. How do you make it?|Is {~thread_dish} hard to make?|I love {~thread_dish}. Where did you get the idea?'),
 ('words-thread_food_on_shrug','Fair enough.|Sounds about right.|Oh, right.|Nice.|Each to their own.|Okay.|Sounds all right.'),
 ('words-thread_food_last_warm','It''s easier than it looks.|I''ll write it down for you.|Come round and try some.'),
 ('words-thread_food_last_cool','It''s only food.|Mm.|We''ll see.'),
 -- Coming back to it on a later day: did it happen?
 ('words-thread_plans_back_open','So, did you get to {~thread_plan}?|Did you ever get to {~thread_plan}?|In the end, did you manage to {~thread_plan}?|Did you get to {~thread_plan} after all?|Were you able to {~thread_plan}?'),
 ('words-thread_plans_back_done','I did! It was just what I needed.|I did, and you should have come.|I did, and it was great.|Yes! Loved it.|I went. You''d have liked it.|I did. It was lovely.'),
 ('words-thread_plans_back_not','I never got round to it.|Something came up. Next time.|No, it fell through.|Didn''t happen in the end.|Maybe next time.|I ran out of time.'),
 ('words-thread_news_back_open','Did anyone ever get to the bottom of {~thread_news_thing}?|Any more about {~thread_news_thing}?|Hear any more about {~thread_news_thing}?|What happened with {~thread_news_thing}?|Whatever came of {~thread_news_thing}?'),
 ('words-thread_news_back_done','They did, in the end. Nothing to it, really.|It''s all sorted now, so they say.|Yes, all sorted.|They worked it out in the end.|It turned out to be nothing.|All done and dusted.'),
 ('words-thread_news_back_not','Not that I''ve heard.|Still a mystery.|Nobody knows.|Not a word.|Still waiting to hear.|No idea.'),
 ('words-thread_remember_back_open','I''ve been asking about the {~thread_old}, you know.|I can''t stop thinking about the {~thread_old} since we talked.|I''ve been thinking about the {~thread_old} again.|Remember we talked about the {~thread_old}?|That {~thread_old} keeps coming back to me.'),
 ('words-thread_remember_back_done','Have you? You''ll have to tell me what you find.|Me neither. We should go and look.|I''ve been looking into it, you know.|I asked about, but nobody remembers much.|I went and had a look. It''s still there.'),
 ('words-thread_remember_back_not','Some things are best left in the past.|I''d forgotten all about it.|I''d rather not think about it.|Best forgotten, maybe.|I don''t remember it like that.|It''s all a bit hazy now.'),
 ('words-thread_work_back_open','How''s work been since the {~thread_work_thing}?|How''s work since the {~thread_work_thing}?|Has work settled down after the {~thread_work_thing}?|Any better at work, after the {~thread_work_thing}?'),
 ('words-thread_work_back_done','Calmer, thank goodness.|Back to normal, near enough.|Quieter now.|All settled down.|Much better, thanks.|Back to normal.'),
 ('words-thread_work_back_not','Worse, if anything.|Don''t get me started.|Still a mess.|No better.|Worse, honestly.|Don''t ask.'),
 ('words-thread_food_back_open','Did you ever have {~thread_dish} again?|Did you have {~thread_dish} again in the end?|How did the {~thread_dish} go?|Did you get round to {~thread_dish} again?'),
 ('words-thread_food_back_done','I did. Better the second time.|Every week now, near enough.|I did, and I''ll have it again.|Twice since. Can''t get enough.|Yes, and it came out even better.|I did. Not bad at all.'),
 ('words-thread_food_back_not','No, I''ve gone off it.|Not yet. Soon.|Not yet. Haven''t had the time.|No. Once was enough.|I keep meaning to.|Not since.');
