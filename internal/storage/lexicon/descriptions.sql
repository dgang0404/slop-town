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

INSERT INTO pattern VALUES
 ('plaque-bench','A {noun:metal} plaque by the door reads “For the neighbours who brought {phrase:gift} when the roof came off.”'),
 ('plaque-first','A {noun:metal} plaque reads “On this spot the first {noun:tree} in the street was planted. It lasted until {phrase:until}.”'),
 ('poem-gate','Pinned by the door, a poem. “Open the gate and let the {noun:bird} through. The sky is wide enough for two.”'),
 ('poem-bell','A poem in the doorway. “The {noun:bird} has gone to bed. The bell goes on and on instead.”'),
 ('book-tree','“Nobody on {street} remembered planting the {noun:tree}, so everyone felt it was a little bit theirs.”'),
 ('book-fruit','“On the day they marked the trunk for cutting, someone tied {phrase:token} to the lowest branch.”'),
 ('book-crowd','“By morning the whole tree was dressed. Even the man with the axe had brought {phrase:token}.”'),
 ('book-shade','“It stands there yet. On hot days the man who came to cut it down sits in its shade, {verb-ing:idle}.”'),
 ('book-road','“Before the houses, {street} was a road for {noun:travellers}. The bend is still the shape of a stubborn mule.”'),
 ('book-inn','“The last house was an inn. The keeper accepted {noun:currency} in place of money and never grew rich.”'),
 ('book-supper','“The ledger records the price of a bed, a meal and a place by the fire. Next to every name, in {noun:ink} ink, the same little word. Paid.”'),
 ('book-close','“When the inn closed, its regulars bought it. They left a light on for the keeper and the door {adjective:open}.”'),
 ('book-recipe','“Leave {noun:herb} by the window. When the room smells of it, put the kettle on.”'),
 ('book-recipe-note','“A little {noun:spice} goes a long way. In the margin, a second hand has written, Not in this house.”'),
 ('book-recipe-end','“For a guest arriving late, keep a plate warm and a little {noun:comfort} back. For two guests, pull up another chair.”'),
 ('note-warm','Your letter came {phrase:when}. I read it twice and kept it by me.'),
 ('note-chat','Your letter came {phrase:when}. I was going to tell you everything and now I can only think how good it was to hear from you.'),
 ('note-brief','Your letter came {phrase:when}. Glad you wrote.'),
 ('note-care','I got your letter {phrase:when}. I wanted you to know it came safely.');
INSERT INTO slot_word(role,list,word) VALUES
 ('noun','metal','brass'),('noun','metal','copper'),('noun','metal','bronze'),
 ('phrase','gift','blankets'),('phrase','gift','hot soup'),('phrase','gift','dry socks'),
 ('noun','tree','pear tree'),('noun','tree','chestnut'),('noun','tree','apple tree'),
 ('phrase','until','teatime'),('phrase','until','the first frost'),('phrase','until','the goats got out'),
 ('noun','bird','wren'),('noun','bird','thrush'),('noun','bird','swift'),
 ('phrase','token','a red ribbon'),('phrase','token','a little brass bell'),('phrase','token','a paper star'),
 ('verb-ing','idle','whistling'),('verb-ing','idle','dozing'),('verb-ing','idle','reading'),
 ('noun','travellers','drovers'),('noun','travellers','pilgrims'),('noun','travellers','peddlers'),
 ('noun','currency','stories'),('noun','currency','songs'),('noun','currency','news from home'),
 ('noun','ink','brown'),('noun','ink','faded'),('noun','ink','green'),
 ('adjective','open','open'),('adjective','open','ajar'),('adjective','open','unlocked'),
 ('noun','herb','mint'),('noun','herb','lemon balm'),('noun','herb','thyme'),
 ('noun','spice','nutmeg'),('noun','spice','cinnamon'),('noun','spice','ginger'),
 ('noun','comfort','soup'),('noun','comfort','jam'),('noun','comfort','stew'),
 ('phrase','when','just when I needed it'),('phrase','when','as a lovely surprise'),('phrase','when','safe and sound');

INSERT INTO pattern VALUES
 ('today-working','The {name} is {doing} {thing}, {adverb:gently} and without looking up.'),
 ('today-wind','The wind has left the {name} with {phrase:wind}.'),
 ('today-wet','The {name} has {phrase:rain} on one shoulder.'),
 ('today-cold','The {name} breathes {adverb:gently} into cupped hands.'),
 ('today-reading','The {name} is reading, one finger {verb-ing:following} the line.'),
 ('shift-answer','I can see to {thing} at the {workplace}.'),
 ('shift-place','I can be at the {workplace} {adverb:soon}.'),
 ('shift-noon','{phrase:noon}.');
INSERT INTO slot_word(role,list,word) VALUES
 ('phrase','wind','a collar standing straight up'),('phrase','wind','a sleeve turned inside out at the cuff'),
 ('phrase','rain','a dark patch'),('phrase','rain','a little constellation of drops'),
 ('verb-ing','following','following'),('verb-ing','following','tracing'),('verb-ing','following','tracking'),
 ('adverb','soon','soon'),('adverb','soon','in a bit'),('adverb','soon','shortly'),
 ('phrase','noon','At noon'),('phrase','noon','Midday'),('phrase','noon','When the clock strikes twelve');
