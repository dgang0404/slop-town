-- Each form is explicit. A verb need not have a regular past tense.
CREATE TABLE slot_word(
 role TEXT NOT NULL, list TEXT NOT NULL, word TEXT NOT NULL,
 tags TEXT NOT NULL DEFAULT '{}' CHECK(json_valid(tags)),
 PRIMARY KEY(role,list,word,tags)
) WITHOUT ROWID;
INSERT INTO slot_word(role,list,word) VALUES
 ('exclamation','','Oh'),('exclamation','','Well'),('exclamation','','Good grief'),
 ('exclamation','rough','Oh'),('exclamation','rough','Well'),
 ('adjective','rough','awful'),('adjective','rough','dreadful'),
 ('noun','rough','mess'),('noun','rough','muddle'),('verb','rough','spoil'),('verb','rough','wreck'),('verb-ing','rough','spoiling'),('verb-ing','rough','wrecking'),('verb-past','rough','spoiled'),('verb-past','rough','wrecked'),
 ('noun','','mess'),('noun','','muddle'),('noun','','shambles'),
 ('adjective','','awful'),('adjective','','terrible'),('adjective','','dreadful'),
 ('verb','','spoil'),('verb','','ruin'),('verb','','wreck'),
 ('verb-ing','','spoiling'),('verb-ing','','ruining'),('verb-ing','','wrecking'),
 ('verb-past','','spoiled'),('verb-past','','ruined'),('verb-past','','wrecked'),
 ('verb','walk','walk'),('verb','walk','wander'),('verb','walk','stroll'),
 ('verb-ing','walk','walking'),('verb-ing','walk','wandering'),('verb-ing','walk','strolling'),
 ('verb-past','walk','walked'),('verb-past','walk','wandered'),('verb-past','walk','strolled'),
 ('noun','lamps','street lamps'),('noun','lamps','lights'),
 ('noun','railings','railings'),('noun','railings','gateposts'),('noun','railings','window ledges'),
 ('phrase','sound','a voice'),('phrase','sound','someone'),('phrase','sound','a child'),
 ('verb-ing','laughing','laughing'),('verb-ing','laughing','chuckling'),
 ('verb-ing','running','running'),('verb-ing','running','trickling'),
 ('adjective','wet','wet'),('adjective','wet','damp'),('adjective','wet','rain-dark'),
 ('adverb','slowly','slowly'),('adverb','slowly','lazily'),('adverb','slowly','gently'),
 ('adjective','lovely','lovely'),('adjective','lovely','good'),('adjective','lovely','nice'),
 ('adverb','honestly','honestly'),('adverb','honestly','really'),('adverb','honestly','to be fair');
INSERT INTO slot_word VALUES
 ('noun','lamps','gas lamps','{"era":"historical"}'),
 ('noun','lamps','glow strips','{"setting":"colony"}'),
 ('noun','railings','windscreens','{"era":"present"}'),
 ('phrase','sound','a television','{"era":"present"}'),
 ('adjective','wet','rain-slick','{"weather":"rain"}'),
 ('exclamation','','Oh dear','{"mood":"frustrated"}');

INSERT INTO slot_word(role,list,word) VALUES
 ('phrase','at-odds','wanted different things'),('phrase','at-odds','had different hopes about walking out together'),
 ('phrase','old-days','the way things used to be'),('phrase','old-days','the old days'),
 ('verb-past','struck','struck down'),('verb-past','struck','cut down');
INSERT INTO pattern VALUES
 ('recap-beat-crossed','{who} and I {phrase:at-odds}.'),
 ('recap-beat-town-past','I spoke with {who} about {phrase:old-days}.'),
 ('recap-beat-own-deed','I {verb-past:struck} {who}.');
