-- SPDX-License-Identifier: CC0-1.0
-- Original notices and work at the exchange.
INSERT INTO pattern VALUES
 ('job-centre-names','twenties=hiring office/labour exchange|fifties=hiring office/labour exchange|colony=roster office/assignment office|garden-town=hiring office/work exchange|after-the-floods=hiring office/hiring hall|*=hiring office/job centre'),
 ('board-post','employment clerk'),('board-desk','notice board'),
 ('board-work','the job notices'),
 ('board-rough','You file the notices but leave {~bd_old} on the board.'),
 ('board-good','You {~bd_check} each opening and file the notices by trade.'),
 ('board-notice','You give notice. The post will open when this shift {~bd_ends}.'),('board-finished','Your last shift is {~bd_over}. The post is open.'),
 ('board-left','You give up the post. Someone else can {~bd_apply} for it now.'),
 ('board-gone','That job notice is {~bd_gone}.'),
 ('board-empty','There are no openings on the board {~bd_today}.'),
 ('board-list','These places are {~bd_looking}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('jobs','Read the notices, apply for a listed post or leave one of your jobs.');
