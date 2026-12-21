-- SPDX-License-Identifier: CC0-1.0
-- Original notices and work at the exchange.
INSERT INTO pattern VALUES
 ('job-centre-names','twenties=work notice board/labour exchange|fifties=work notice board/labour exchange|colony=roster board/assignment office|garden-town=work notice board/work exchange|after-the-floods=work notice board/hiring hall|*=work notice board/job centre'),
 ('board-post','employment clerk'),('board-desk','notice board'),
 ('board-work','the job notices'),
 ('board-rough','You file the notices but leave an old one on the board.'),
 ('board-good','You check each opening and file the notices by trade.'),
 ('board-notice','You give notice. The post will open when this shift ends.'),('board-finished','Your last shift is over. The post is open.'),
 ('board-left','You give up the post. Someone else can apply for it now.'),
 ('board-gone','That job notice is no longer here.'),
 ('board-empty','There are no openings on the board today.'),
 ('board-list','These places are looking for help.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('jobs','Read the notices, apply for a listed post or leave one of your jobs.');
