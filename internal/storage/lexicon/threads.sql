-- SPDX-License-Identifier: GPL-3.0-or-later
-- Conversation threads (docs/plans/follow-ups.md, part 4): an opener, a
-- reply warm or cool, a line that leads on (curious or letting it go) and a
-- last word. Each line is a word list whose words hold nested slots; one
-- thread keeps a list's word all through, so "the mill" stays the mill.
INSERT INTO pattern VALUES
 ('thread-kinds','news plans remember'),
 -- What the town talks about.
 ('words-thread_place','mill|old chapel|bridge|market hall|corner shop|water tower|allotments|station|bandstand|laundry'),
 ('words-thread_fixture','door|sign|bench|clock|lamp|railing|gate'),
 ('words-thread_object','pram|sack of potatoes|bicycle|goat|grandfather clock|wheelbarrow full of turnips'),
 ('words-thread_when','this evening|at the weekend|after work|tomorrow'),
 ('words-thread_plan','walk down by the {~thread_place}|fix that {~thread_fixture} at last|have a quiet one in|see my family|try a new recipe|sort out the shed'),
 ('words-thread_old','old {~thread_fixture}|summer fair|terrible flood|brass band|horse that wouldn''t go'),
 ('words-thread_news_thing','the {~thread_place} flooding again|the {~thread_place} getting a new {~thread_fixture}|whoever left a {~thread_object} on the steps of the {~thread_place}|the racket from the {~thread_place} last night'),
 -- News.
 ('words-thread_news_open','Did you hear about {~thread_news_thing}?|Have you heard? It''s {~thread_news_thing}.|You''ll never guess: {~thread_news_thing}.'),
 ('words-thread_news_reply_warm','No! What happened?|I heard something, but not the half of it.|Go on, tell me.|You''re joking.'),
 ('words-thread_news_reply_cool','I don''t pay much mind to that sort of thing.|Can''t say I did.|Mm. And?'),
 ('words-thread_news_on_curious','Well, it''s {~thread_news_thing}, and everyone''s got a different story about it.|Honestly, {~thread_news_thing}. The whole street''s talking.|It''s {~thread_news_thing}. You''d think someone would say something.'),
 ('words-thread_news_on_shrug','Oh, it''s nothing, really.|Never mind. It''ll blow over.'),
 ('words-thread_news_last_warm','Well I never.|Whatever next?|I''ll go and have a look myself.|That''s this town for you.'),
 ('words-thread_news_last_cool','If you say so.|Takes all sorts.|Right.'),
 -- Plans.
 ('words-thread_plans_open','Got anything on {~thread_when}?|What are you up to {~thread_when}?'),
 ('words-thread_plans_reply_warm','Not much. I thought I might {~thread_plan}.|I''m going to {~thread_plan}, if the weather holds.|I''ve been meaning to {~thread_plan}.'),
 ('words-thread_plans_reply_cool','Nothing worth telling.|Same as ever.|We''ll see.'),
 ('words-thread_plans_on_curious','I might join you {~thread_when}, if you don''t mind.|That sounds nice. You''ll have to tell me how it goes.'),
 ('words-thread_plans_on_shrug','Fair enough.|Lucky you.'),
 ('words-thread_plans_last_warm','Come along, if you like.|I''ll let you know.|You''d be welcome any time.'),
 ('words-thread_plans_last_cool','Maybe.|Mm.|We''ll see.'),
 -- Remembering.
 ('words-thread_remember_open','Do you remember the {~thread_old} at the {~thread_place}?|I was thinking about the {~thread_old} at the {~thread_place} the other day.'),
 ('words-thread_remember_reply_warm','I do! Those were the days.|Do I ever.|How could I forget?'),
 ('words-thread_remember_reply_cool','Before my time, I think.|Vaguely.|Not really.'),
 ('words-thread_remember_on_curious','Whatever happened to the {~thread_old}, do you think?|I''ve often wondered what became of the {~thread_old}.'),
 ('words-thread_remember_on_shrug','Ah well, things change.|Funny what sticks with you.'),
 ('words-thread_remember_last_warm','Someone must know. We should ask round.|Gone the way of everything, I expect. Shame.|I''ll ask about. Someone''s bound to remember.'),
 ('words-thread_remember_last_cool','Things move on.|I suppose.|Mm.');
