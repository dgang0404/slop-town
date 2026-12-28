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
 ('book-road','“Before the houses came, {noun:travellers} {verb-past:walk} along {street}. The bend is still the shape of a stubborn mule.”'),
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

-- Only the local rows compete for a room's distinguishing detail. Host
-- businesses without their own rows draw from the general list.
INSERT INTO pattern VALUES
 ('room-corner','In the corner, {phrase:keepsake}.'),
 ('room-light-detail','The light catches {phrase:keepsake}.'),
 ('refrain-home','A song sheet by the door. “Leave me a {noun:light} when you go. I know the way, but my feet are slow.”'),
 ('refrain-fair','A chorus chalked over the door. “I went to the fair for a {noun:fairing} or two, and came home poor with a song about you.”');
INSERT INTO slot_word(role,list,word) VALUES
 ('noun','light','lamp'),('noun','light','candle'),('noun','light','lantern'),
 ('noun','fairing','ribbon'),('noun','fairing','button'),('noun','fairing','trinket'),
 ('phrase','keepsake','a blue jug with a chip in its lip'),
 ('phrase','keepsake','a row of pegs at three different heights'),
 ('phrase','keepsake','a small wooden horse with one wheel missing');

WITH local(kind,first,second) AS (VALUES
 ('home','a bowl of keys and odd buttons','a pair of slippers tucked neatly one inside the other'),
 ('tea-room','a stack of saucers with no two alike','a knitted cosy shaped like a little house'),
 ('bookshop','a tottering stack of atlases','a shelf of books with their titles rubbed away'),
 ('library','a green glass reading lamp','a trolley of books waiting to go back'),
 ('greengrocer','a row of little slates dusted with chalk','a heap of empty fruit crates'),
 ('florist','a bucket full of white stems','a knot of ribbon still holding its shape'),
 ('tailor','a roll of cloth as tall as a child','a paper pattern studded with pins'),
 ('hardware-shop','a wall of tiny drawers','a coil of rope thick as a wrist'),
 ('sweet-shop','a jar of sugar mice','a scoop with a twist of paper in it'),
 ('cobbler','a row of shoes with tickets tied to them','a wooden foot on a stand'),
 ('barber','a pair of mirrors facing each other','a stack of towels with blue edges'),
 ('police-station','a tarnished bell on a long counter','a board of notices curling at the corners'),
 ('butcher','a length of striped twine','a line of polished hooks'),
 ('fishmonger','a scale shaped like a little boat','a silver scatter of scales'),
 ('pharmacy','a line of brown bottles','a white mortar and pestle'),
 ('herb-shop','bunches of drying herbs hung upside down from a beam','a row of stoppered jars with handwritten labels'),
 ('undertaker','a strip of dark cloth folded over a chair','a little stack of cream envelopes'),
 ('shelter','a row of beds with the blankets turned down','a shelf of odd mugs by the door'),
 ('job-centre','a cork board crowded with little slips','a pencil on a length of string'),
 ('hospital','a folded blanket at the foot of a bed','a little jug of water beside a bell'),
 ('fire-station','a row of buckets with their handles turned the same way','the polished lip of a brass bell'),
 ('builders-yard','a stack of narrow offcuts tied with string','the silver edge of a square hanging from a peg'),
 ('post-office','a tray of letters tied in bundles','a scarlet cushion for the stamp'),
 ('pub','a shelf of pewter mugs','a row of little chalk strokes on a board'),
 ('haberdasher','a twist of silk','a card of tiny pearl buttons'),
 ('stationer','a glass of sharpened pencils','a stack of envelopes with blue linings'),
 ('toyshop','a wooden train missing its engine','a tin soldier lying on his back'),
 ('watchmaker','a row of chains on black cloth','a tray of wheels smaller than a fingernail'),
 ('jeweller','a necklace laid out in a spiral','a tray of velvet boxes'),
 ('pottery','a line of cups still waiting for handles','a stack of bowls nested like shells'),
 ('smithy','a horseshoe worn thin at the toe','a row of tongs black with use'),
 ('carpenter','a curl of pale wood','a long bench powdered with sawdust'),
 ('school','a slate covered in sums','a map with a tear down the ocean'),
 ('surgery','a stack of clean white cloths','a painted chart of the bones of the hand'),
 ('cafe','a row of cups hanging by their handles','a tall tin of coffee'),
 ('milliner','a hat with three long feathers','a wooden head wearing a band of silk'),
 ('bank','a brass grille polished at elbow height','a ledger held shut with red tape'),
 ('newsagent','a rack of folded papers','a bundle of yesterday’s news'),
 ('photographer','a portrait of a laughing couple','a picture of the street in snow'),
 ('museum','a cabinet of shells','a little card describing something no longer there'),
 ('arcade','a row of cabinets humming to themselves','a glass jar of coins by the change counter'),
 ('wood','a stack of logs drying under a lean-to','an axe left resting in a stump'),
 ('quarry','a pale face of cut rock','a row of stone blocks waiting to be carted'),
 ('mine','a winding wheel over the shaft','a board of numbered tally tokens'),
 ('clay-pit','a pit of grey clay with water in the bottom','a row of buckets upturned to drain'),
 ('farm','a muddy yard with a cart in it','a row of boots by the door'),
 ('orchard','rows of trees with their trunks painted white','a stack of empty baskets'),
 ('mill','a hopper dusted white','a pair of millstones leaning against the wall'),
 ('press','a wooden press with a great iron screw','a row of stone jars on a shelf'),
 ('allotments','rows of plots with canes and string','a rain butt by the shed'),
 ('greenhouse','a row of seed trays under misted glass','a line of clay pots stacked by size'),
 ('music-room','a stack of chairs with one pulled out','sheets of music held down with a stone'),
 ('dance-studio','a long bare floor scuffed pale in the middle','a row of odd shoes under a bench'),
 ('sports-club','a rail of drying shirts','a chalkboard covered in arrows'),
 ('baths','a row of wet footprints from the showers to the water','light from the water moving on the ceiling'),
 ('observatory','a round roof with a slot in it','a card by the telescope, much corrected in pencil'),
 ('dentist','a row of chairs, and nobody in the one nearest the door','a picture of a boat, for looking at'),
 ('laundry','a shelf of brown-paper parcels with names on','steam on the inside of the window, and a face drawn in it'),
 ('market-hall','a row of hand-lettered price tickets on strings','a chalk line on the floor for every pitch'),
 ('town-inn','a row of numbered keys on brass hooks','a dent in the bar where everyone leans'),
 ('ice-cream-parlour','a tin of wafers with the lid off','a drip down the front of the counter, no two days the same'),
 ('village-hall','stacks of chairs along one wall','a noticeboard three deep in notices'),
 ('goods-yard','a row of handcarts with their handles in the air','a board of slips on little hooks'),
 ('dining-room','a long table under a painted ceiling','a row of bells above the kitchen door'),
 ('park-pavilion','a stack of folding chairs by the steps','a row of small tables facing the grass'),
 ('locksmith','a ring of keys too big for any pocket','a board of brass handles'),
 ('print-shop','a stack of proofs','a tray of metal letters'),
 ('brewery','a barrel with a fresh hoop','a sack of grain split at one seam'),
 ('optician','a card of letters getting smaller and smaller','a tray of wire frames'),
 ('vet','a little bowl of water','a chart of a horse in full stride'),
 ('pawnshop','a violin in a faded case','a tray of single earrings'),
 ('upholsterer','a chair stripped to its frame','a book of fabric samples'),
 ('bindery','a book clamped tight between boards','a roll of marbled paper'),
 ('chandler','a bundle of waxy tapers','a hook hung with lengths of wick')
), trades AS (
 SELECT * FROM local UNION ALL
 SELECT kind,'a row of bright tins','a board worn hollow in the middle' FROM street_business
 WHERE kind NOT IN (SELECT kind FROM local)
)
INSERT INTO slot_word SELECT 'phrase','keepsake',first,json_object('place',kind) FROM trades
 UNION ALL SELECT 'phrase','keepsake',second,json_object('place',kind) FROM trades;
