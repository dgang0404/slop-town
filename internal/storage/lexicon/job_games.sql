-- The jobs' mini-games (internal/simulation/job_games.go; owner, 24 December 2026).
INSERT INTO pattern VALUES
 ('job-game-carrying-best','Round done the shortest way: {walked} blocks.'),
 ('job-game-carrying-done','Round done: {walked} blocks, where {best} would have done.'),
 ('job-game-carrying-late','Round done, but {walked} blocks for a {best}-block round: it''s late.'),
 ('job-game-carrying-on','Stop {n} done.'),
 ('job-game-done','{got} of {total} right.'),
 ('job-game-drift-falling','falling a little'),
 ('job-game-drift-falling-fast','falling fast'),
 ('job-game-drift-rising','rising a little'),
 ('job-game-drift-rising-fast','rising fast'),
 ('job-game-keeping-cost','Wrong pigeonhole, and it''ll be a while before anyone finds it.'),
 ('job-game-keeping-right','In it goes.'),
 ('job-game-keeping-wrong','That''s the wrong pigeonhole.'),
 ('job-game-making-more','A little more.'),
 ('job-game-making-over','Too far: past the line.'),
 ('job-game-making-spoilt','Too far, past the line, and it''s spoilt.'),
 ('job-game-making-stop','You stop at {level} of {line}.'),
 ('job-arcade-no-move','That''s not a move in this game. Try one of the ones listed.'),
 ('job-game-no-undo','There''s no taking that back.'),
 ('job-game-none','There''s no game to this work: it goes as it goes.'),
 ('job-game-tending-drift','It''s drifted to {level}.'),
 ('job-game-tending-lost','It''s got away from you, at {level}.'),
 ('job-game-tending-steady','Steady, at {level}.'),
 ('job-game-title-carrying','The round'),
 ('job-game-title-keeping','The pigeonholes'),
 ('job-game-title-making','The line'),
 ('job-game-title-tending','Keeping it steady'),
 ('job-game-title-watching','The watch'),
 ('job-game-undo','You take the last one back.'),
 ('job-game-watching-cost','Nothing there: it was {spot}, and by the time you turn it''s gone.'),
 ('job-game-watching-right','There it is, at {spot}: you were right to look.'),
 ('job-game-watching-wrong','Nothing there: it was {spot}.');

-- Treating a patient played as tending's game (internal/simulation/care.go).
INSERT INTO pattern VALUES
 ('treat-game-start','You look after {thing}: their comfort has to stay between {low} and {high}.'),
 ('treat-game-auto','To leave it to your own judgement, type “{command}” again.'),
 ('treat-game-bed','the patient in bed {bed}');
