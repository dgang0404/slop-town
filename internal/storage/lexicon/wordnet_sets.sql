-- Princeton WordNet 3.1, see LICENSE-WordNet and attribution. Hand selections
-- from dict/data.* by part of speech and synset offset, in the intended sense.
CREATE TABLE word_sense(
 pos TEXT, offset TEXT, lemma TEXT, opposite TEXT,
 PRIMARY KEY(pos,offset,lemma),
 FOREIGN KEY(pos,lemma) REFERENCES word(pos,lemma),
 FOREIGN KEY(pos,opposite) REFERENCES word(pos,lemma)
) WITHOUT ROWID;
INSERT INTO word_sense VALUES
 ('adjective','00195400','awful',NULL),('adjective','00195400','terrible',NULL),('adjective','00195400','dreadful',NULL),
 ('adjective','00276156','dim',NULL),('adjective','00276156','subdued',NULL),
 ('adjective','00303750','placid',NULL),('adjective','00303750','tranquil',NULL),('adjective','00303750','still',NULL),('adjective','00303750','quiet',NULL),
 ('adjective','00403922','bright',NULL),('adjective','00403922','brilliant',NULL),('adjective','00403922','vivid',NULL),
 ('adjective','01161394','soft','hard'),('adjective','01161394','diffuse',NULL),('adjective','01161394','diffused',NULL),
 ('adjective','01458319','hushed',NULL),('adjective','01458319','muted',NULL),('adjective','01458319','quiet',NULL),('adjective','01458319','subdued',NULL),
 ('adjective','01817522','bright',NULL),('adjective','01817522','burnished',NULL),('adjective','01817522','shining',NULL),('adjective','01817522','lustrous',NULL),
 ('adjective','02559590','damp',NULL),('adjective','02559590','moist',NULL),
 ('adjective','00270855','light','dark'),('adjective','01642580','old','new'),('adjective','01925383','quiet','noisy'),
 ('adjective','02246206','rough','smooth'),('adjective','02440540','tired','rested'),
 ('adjective','02539669','warm','cool'),('adjective','02558087','wet','dry'),
 ('verb','01885173','wander',NULL),('verb','01885173','roam',NULL),('verb','01885173','ramble',NULL),
 ('verb','01921973','stroll',NULL),('verb','01921973','saunter',NULL),
 ('verb','02165960','glow',NULL),('verb','02165960','shine',NULL),('verb','02165960','beam',NULL),
 ('noun','04961711','gleam',NULL),('noun','04961711','glow',NULL),('noun','04961711','gleaming',NULL),
 ('noun','05722413','aroma',NULL),('noun','05722413','fragrance',NULL),('noun','05722413','scent',NULL),
 ('noun','07141714','laugh',NULL),('noun','07141714','laughter',NULL),
 ('noun','07407383','rustle',NULL),('noun','07407383','whisper',NULL),
 ('noun','11483770','radiance',NULL),('noun','11483770','glow',NULL),
 ('adverb','00070566','softly','loudly'),('adverb','00070566','quietly',NULL),
 ('adverb','00181765','lightly',NULL),('adverb','00181765','softly',NULL),('adverb','00181765','gently',NULL),
 ('adverb','00162829','slowly','quickly'),('adverb','00231015','quietly','noisily');

-- Opposites belong to different moments. Never swap the fact itself.
WITH use_set(offset,list) AS (VALUES
 ('00276156','dim'),('00303750','still'),('00403922','vivid'),
 ('01161394','soft'),('01458319','hushed'),('01817522','shining'),
 ('01885173','walk'),('01921973','walk'),('02165960','glow'),
 ('05722413','scent'),('07407383','rustle'),('11483770','glow'),
 ('00070566','quietly'),('00181765','gently'))
INSERT OR IGNORE INTO slot_word(role,list,word)
 SELECT pos,list,lemma FROM word_sense JOIN use_set USING(offset);
INSERT INTO slot_word
 SELECT pos,'air',lemma,'{"season":"summer"}' FROM word_sense WHERE offset='02539669'
 UNION ALL SELECT pos,'air',opposite,'{"season":"autumn"}' FROM word_sense WHERE offset='02539669';
INSERT INTO slot_word(role,list,word) VALUES
 ('adjective','air','open'),('adjective','air','outside'),
 ('verb-ing','walk','roaming'),('verb-ing','walk','rambling'),('verb-ing','walk','sauntering'),
 ('verb-past','walk','roamed'),('verb-past','walk','rambled'),('verb-past','walk','sauntered');
