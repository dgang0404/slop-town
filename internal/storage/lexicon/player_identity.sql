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

-- Why the player is in town: told before the game begins, and when they
-- introduce themselves. None says whether anyone knows them, which the
-- difficulty decides.
CREATE TABLE player_reason (
 id TEXT NOT NULL PRIMARY KEY,
 label TEXT NOT NULL,
 line TEXT NOT NULL,
 told TEXT NOT NULL
) WITHOUT ROWID;
INSERT INTO player_reason(id, label, line, told) VALUES
 ('work','looking for work','You came because somebody told you there was work going.','You say you came looking for work.'),
 ('fresh-start','a fresh start','You wanted to begin again, and this was as far as the ticket went.','You say you came for a fresh start.'),
 ('family','family roots','Your grandmother grew up here. You wanted to see the street she used to talk about.','You mention that your grandmother grew up here.'),
 ('passing-through','only passing through','You were only passing through. That was some time ago now.','You say you were only passing through.'),
 ('letter','an old letter','You found a letter in an old coat, and it made this place sound like somewhere to be.','You mention the letter that brought you here.'),
 ('quiet','some peace and quiet','You wanted somewhere quiet enough to hear yourself think.','You say you came for the quiet.');