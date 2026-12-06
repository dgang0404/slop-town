-- Seeded player role and pronoun sets for new towns.
CREATE TABLE player_role (
 id TEXT NOT NULL PRIMARY KEY,
 label TEXT NOT NULL
) WITHOUT ROWID;
INSERT INTO player_role(id, label) VALUES
 ('newcomer','newcomer'),
 ('traveler','traveler'),
 ('visitor','visitor'),
 ('drifter','drifter');

CREATE TABLE pronoun_set (
 id TEXT NOT NULL PRIMARY KEY,
 subject TEXT NOT NULL,
 object TEXT NOT NULL,
 possessive TEXT NOT NULL
) WITHOUT ROWID;
INSERT INTO pronoun_set(id, subject, object, possessive) VALUES
 ('she','she','her','her'),
 ('he','he','him','his'),
 ('they','they','them','their');

INSERT INTO pattern VALUES
 ('player-intro','You are {name}, a {role}.');