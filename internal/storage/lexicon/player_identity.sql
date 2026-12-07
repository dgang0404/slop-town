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

-- Each role nudges a few starting abilities. The player still gets a full
-- seeded nature; the role only leans it.
CREATE TABLE player_role_ability (
 role_id TEXT NOT NULL,
 ability TEXT NOT NULL,
 delta INTEGER NOT NULL,
 PRIMARY KEY (role_id, ability)
) WITHOUT ROWID;
INSERT INTO player_role_ability(role_id, ability, delta) VALUES
 ('newcomer','curious',1),
 ('newcomer','perception',1),
 ('traveler','outgoing',1),
 ('traveler','endurance',1),
 ('visitor','charm',1),
 ('visitor','warm',1),
 ('drifter','coordination',1),
 ('drifter','nerves',1);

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