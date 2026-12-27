-- SPDX-License-Identifier: GPL-3.0-or-later
-- Telling someone you trust that you're trans, or gender fluid (internal/simulation/telling.go;
-- docs/plans/relationships.md). Nobody guesses, hints or remarks on how anyone
-- looks or sounds, here or anywhere, and nobody takes it badly.
INSERT INTO pattern VALUES
 ('tell-self-open','{phrase:tell-self-open} I’m {identity}.'),
 ('tell-self-plain','I’m {identity}. {phrase:tell-self-after}'),
 ('tell-self-after','{phrase:tell-self-open} I’m {identity}. {phrase:tell-self-after}'),
 ('tell-self-reply','{phrase:tell-self-reply}'),
 ('tell-self-thanks','{phrase:tell-self-thanks}');
INSERT INTO slot_word VALUES
 ('phrase','tell-self-open','There’s something I’d like you to know about me.','{}'),
 ('phrase','tell-self-open','I’ve been meaning to tell you something.','{}'),
 ('phrase','tell-self-open','I don’t tell everyone this, but I’d like to tell you.','{}'),
 ('phrase','tell-self-open','You’re easy to talk to, so I’ll just say it.','{}'),
 ('phrase','tell-self-open','We’ve got to know each other a bit, so here’s a thing about me.','{}'),
 ('phrase','tell-self-open','Can I tell you something? It’s nothing bad.','{}'),
 ('phrase','tell-self-open','I’ve been working up to this.','{"nature":"introverted"}'),
 ('phrase','tell-self-open','I’m not good at saying things, so I’ll say it quickly.','{"nature":"introverted"}'),
 ('phrase','tell-self-open','Right, here’s a bit of my life story for you.','{"nature":"outgoing"}'),
 ('phrase','tell-self-after','I wanted you to hear it from me.','{}'),
 ('phrase','tell-self-after','That’s all. I just like people I trust to know.','{}'),
 ('phrase','tell-self-after','I’d rather you kept it between us.','{}'),
 ('phrase','tell-self-after','There’s no need to say anything. I just wanted you to know.','{}'),
 ('phrase','tell-self-after','It feels good to say it to you.','{}'),
 ('phrase','tell-self-after','Now, what were we talking about?','{"nature":"outgoing"}'),
 ('phrase','tell-self-after','There. I’ve said it.','{"nature":"introverted"}'),
 ('phrase','tell-self-reply','Thank you for telling me.','{}'),
 ('phrase','tell-self-reply','I’m glad you told me. It stays with me.','{}'),
 ('phrase','tell-self-reply','Thanks for trusting me with that.','{}'),
 ('phrase','tell-self-reply','I’m glad to know you a bit better.','{}'),
 ('phrase','tell-self-reply','That means a lot. I won’t pass it on.','{}'),
 ('phrase','tell-self-reply','Thank you. I’m happy you felt you could say it.','{"nature":"warm"}'),
 ('phrase','tell-self-reply','Well, I’m honoured. Shall we get a drink sometime?','{"nature":"outgoing"}'),
 ('phrase','tell-self-reply','Thank you. I’m not much of a talker, but I’m glad you said.','{"nature":"introverted"}'),
 ('phrase','tell-self-thanks','Thank you for telling me.','{}'),
 ('phrase','tell-self-thanks','I’m glad you told me. It stays between us.','{}'),
 ('phrase','tell-self-thanks','Thanks for trusting me with that.','{}');
