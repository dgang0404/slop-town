-- SPDX-License-Identifier: CC0-1.0
-- Wear, breaking and mending (docs/plans/materials.md; internal/simulation/condition.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('thing-worn','It''s worn, but there''s plenty of use left in it.'),
 ('thing-damaged','It''s damaged: one more knock, and that''d be it.'),
 ('thing-broken','It''s broken.'),
 ('thing-breaks','The {thing} breaks. The pieces are all there: somebody might mend it.'),
 ('thing-breaks-lost','The {thing} breaks. There''s no putting it back together.'),
 ('thing-chips','It lands badly, and the {thing} is the worse for it.'),
 ('broke-minded','{Name} looks at the pieces, and then at you.'),
 ('broke-laughed','{Name} laughs. “I never liked it.”'),
 ('broke-sorry','I''m sorry about the {thing}.'),
 ('broke-sorry-taken','It was only a {thing}. Thank you for saying so.'),
 ('broke-sorry-later','I was fond of that {thing}. Give me a day.'),
 ('broke-pay','Let me pay for the {thing}. Would {price} cover it?'),
 ('broke-pay-taken','That''s fair of you. We''ll say no more about it.'),
 ('mend-done','It takes some patience, but the {thing} is sound again.'),
 ('mend-better','You try it three ways, and the {thing} is no better. It''s no worse, either.'),
 ('mend-worse','Something gives that shouldn''t. The {thing} is worse than it was.'),
 ('mend-trade','They turn the {thing} over twice, and don''t say anything until it''s done. You''d have to look for the join. That''s {price}.'),
 ('mend-trade-free','They turn the {thing} over twice, and don''t say anything until it''s done. You''d have to look for the join.'),
 ('mend-put-right','{Name} will be glad of that.'),
 ('fail-mend-whole','There''s nothing wrong with the {thing}.'),
 ('fail-mend-hold','You need to have it with you.'),
 ('fail-mend-bench','You could try mending the {thing} at home, or at the bench of somebody whose trade it is.'),
 ('fail-mend-trade','Nobody here can mend the {thing} just now. It wants somebody whose trade it is.'),
 ('fail-mend-dear','Mending the {thing} is {price}, and you have only {money}.'),
 ('fail-mend-today','You''ve done what you can with the {thing} today. Come back to it tomorrow.'),
 ('fail-mend-args','Use mend and a thing you have, or have a thing mended.'),
 ('fail-stall-broken','Nobody will buy the {item} broken. Have it mended first.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('mend','try to mend it yourself, at home or at the right bench: it can go wrong'),
 ('have the * mended','have it mended by somebody whose trade it is, for money');
