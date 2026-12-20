-- How a word comes across, for choosing your words carefully (owner, 20
-- December 2026; internal/simulation/careful_words.go). Each list holds words
-- from the ways of asking (tone.sql, richer_words.sql), split by |. A warm
-- word suits someone warm, a plain one someone careful, a playful one someone
-- outgoing; a playful word grates on someone nervous or grieving, and a sharp
-- one on anyone but the prickly. A word in none has no feel either way.
INSERT INTO pattern VALUES
 ('feel-warm','really|getting through|coming through|care|feel able|be of use|lend a hand|an extra pair of hands|hardworking|dreaming up|bearing|worn out|sit down|story|plate|stayed and helped|far away|a little elsewhere|bear|some use|help with|learn'),
 ('feel-plain','honestly|Tell me straight|Plain answer|want|keen|help|willing|a hand|some help|bad|otherwise|holding|noticed|seen|attention|Have you got any?|missed|hands|list|took something on|Point me at something.|deep in thought|listening|What is it?|take|A penny|useful|take on|work|or isn''t there|do'),
 ('feel-playful','surviving|sharp|eagle|very capable|plotting|cooking up|hatching|sick of us all|ready to run off to sea|hear yourself think|finish a sentence|spotted|slept through|secret|tale to tell|Two pennies|My best button|across the street|least in the way'),
 ('feel-sharp','Out with it|No hedging|terrible|Go.|The short version.|You''re busy. I''m not.|Let''s have it.|use|yes or no|get on with');
