INSERT INTO pattern VALUES
 ('room-threshold','The {noun:scent} of {phrase:smell} meets you at the door.'),
 ('room-hush','A {adjective:hushed} room. Something gives a little {noun:rustle} as you come in.'),
 ('room-light','A {adjective:soft} {noun:glow} lies across the floor like {phrase:cloth}.'),
 ('room-clock','Somewhere a clock ticks {adverb:quietly}, keeping time for nobody.'),
 ('room-trail','A trail of {phrase:flecks} runs along the skirting and stops short of the corner.'),
 ('room-sill','There is a {adjective:dim} patch on the wall where {phrase:hung} used to hang.'),
 ('room-colour','Under the last coat of paint you can see a sliver of {adjective:vivid} {noun:paint}.');
INSERT INTO slot_word(role,list,word) VALUES
 ('phrase','smell','polished wood'),('phrase','smell','lemon soap'),('phrase','smell','floor wax'),
 ('phrase','cloth','a length of silk'),('phrase','cloth','a folded sheet'),('phrase','cloth','a pale ribbon'),
 ('phrase','flecks','tiny blue dots'),('phrase','flecks','little crescents of paint'),('phrase','flecks','silver specks'),
 ('phrase','hung','a little picture'),('phrase','hung','a mirror'),('phrase','hung','a calendar'),
 ('noun','paint','blue'),('noun','paint','yellow'),('noun','paint','green'),('noun','paint','scarlet');
INSERT INTO slot_word VALUES
 ('phrase','smell','orange peel','{"place":"home"}'),('phrase','smell','drying linen','{"place":"home"}'),
 ('phrase','smell','old glue','{"place":"bookshop"}'),('phrase','smell','paper and dust','{"place":"library"}'),
 ('phrase','smell','bergamot','{"place":"tea-room"}'),('phrase','smell','wool and steam','{"place":"tailor"}'),
 ('phrase','smell','damp earth','{"place":"greengrocer"}'),('phrase','smell','aniseed','{"place":"confectionery"}'),
 ('phrase','smell','leather polish','{"place":"cobbler"}'),('phrase','smell','bay rum','{"place":"barber"}'),
 ('phrase','smell','cut stems','{"place":"florist"}'),('phrase','smell','rope and oil','{"place":"hardware-shop"}'),
 ('phrase','smell','coal smoke','{"era":"historical"}'),('phrase','smell','filtered air','{"setting":"colony"}');

INSERT INTO pattern VALUES
 ('history-stamp','The maker left a mark, a {noun:emblem} inside a {noun:shape}.'),
 ('history-hand','A {noun:emblem} has been scratched into it, {adverb:carefully} enough to count the strokes.'),
 ('history-colour','One side has faded to the colour of {phrase:faded}. It must have spent years by a window.'),
 ('history-trace','The outline of a {noun:shape} remains where a label once was, the old colour {adjective:shining} inside it.');
INSERT INTO slot_word(role,list,word) VALUES
 ('noun','emblem','wren'),('noun','emblem','fox'),('noun','emblem','hare'),('noun','emblem','little ship'),
 ('noun','shape','circle'),('noun','shape','diamond'),('noun','shape','crescent'),('noun','shape','square'),
 ('adverb','carefully','deeply'),('adverb','carefully','clearly'),('adverb','carefully','neatly'),
 ('phrase','faded','old paper'),('phrase','faded','weak tea'),('phrase','faded','a seashell'),('phrase','faded','milk glass');
