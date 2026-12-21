-- Seeded player role and pronoun sets for new towns.
CREATE TABLE player_role (
 id TEXT NOT NULL PRIMARY KEY,
 label TEXT NOT NULL
) WITHOUT ROWID;
INSERT INTO player_role(id, label) VALUES
 ('newcomer','newcomer'),
 ('traveler','traveler'),
 ('visitor','visitor'),
 ('drifter','drifter'),
 ('local','local');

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
 ('drifter','nerves',1),
 ('local','charm',1),
 ('local','warm',1);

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
-- difficulty decides. A local's reasons are their own (owner, 20 December
-- 2026: "we could have lived in the town as an option, not just be from
-- out of town"): a local has one of them, and nobody else does.
CREATE TABLE player_reason (
 id TEXT NOT NULL PRIMARY KEY,
 label TEXT NOT NULL,
 line TEXT NOT NULL,
 told TEXT NOT NULL,
 local INTEGER NOT NULL DEFAULT 0
) WITHOUT ROWID;
INSERT INTO player_reason(id, label, line, told) VALUES
 ('work','looking for work','You came because somebody told you there was {~reason_work} going.','You say you came looking for {~reason_work}.'),
 ('fresh-start','a fresh start','You wanted to begin again, and this was as far as the {~reason_far} went.','You say you came for a fresh start.'),
 ('family','family roots','Your {~reason_kin} grew up here. You wanted to see the {~reason_place} from the old stories.','You mention that your {~reason_kin} grew up here.'),
 ('passing-through','only passing through','You were only passing through. That was {~reason_while} ago now.','You say you were only passing through.'),
 ('letter','an old letter','You found a {~reason_letter} in {~reason_found}, and it made this place sound like somewhere to be.','You mention the {~reason_letter} that brought you here.'),
 ('quiet','some peace and quiet','You wanted somewhere {~reason_quiet} enough to hear yourself think.','You say you came for the quiet.');
INSERT INTO player_reason(id, label, line, told, local) VALUES
 ('born-here','born and raised here','You were born {~reason_born}, and you''ve never {~reason_left}.','You say you''ve lived here all your life.',1),
 ('back-home','back home','You grew up here, went away for {~reason_away}, and came back {~reason_back}.','You say you grew up here, and came back.',1);

-- The words in a reason that can be flipped (owner, 20 December 2026,
-- "maximum slots"): the seed picks one unless the player does, and the same
-- word goes in what they know and what they tell. Each list's first word is
-- the line as it was.
INSERT INTO pattern VALUES
 ('words-reason_work','work|a job|harvest work|building work|shop work'),
 ('words-reason_far','ticket|money|road'),
 ('words-reason_kin','grandmother|grandfather|great-aunt|great-uncle|mother|father'),
 ('words-reason_place','street|house|square|old school'),
 ('words-reason_while','some time|a good while|months|a season'),
 ('words-reason_letter','letter|postcard|note'),
 ('words-reason_found','an old coat|a second-hand book|a drawer|a tin box'),
 ('words-reason_quiet','quiet|still|calm|peaceful'),
 ('words-reason_born','a few streets from here|in a house you still walk past|above a shop that''s gone now|at the end of a street you still know'),
 ('words-reason_left','lived anywhere else|been away for long|wanted to leave|thought of leaving'),
 ('words-reason_away','years|ten years|most of your life|longer than you meant'),
 ('words-reason_back','not long ago|a few weeks ago|last month|when the money ran out');