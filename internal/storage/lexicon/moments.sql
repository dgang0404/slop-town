-- SPDX-License-Identifier: GPL-3.0-or-later
-- Small moments in each kind of work: what's happening, two things to do about
-- it, and how each turns out (work_choices.go). Something in what's said
-- always points to the better one. A place of '' is any place with that task,
-- used where the place has fewer than three of its own. A new moment is a row.
CREATE TABLE task_moment (
 place TEXT NOT NULL,
 action TEXT NOT NULL REFERENCES work_task(action),
 number INTEGER NOT NULL,
 said TEXT NOT NULL, better TEXT NOT NULL, worse TEXT NOT NULL,
 better_told TEXT NOT NULL, worse_told TEXT NOT NULL,
 PRIMARY KEY (place, action, number)
) WITHOUT ROWID;
INSERT INTO task_moment VALUES
 ('','carry',1,'One strap is fraying where it crosses your shoulder.','stop and knot it','get there before it goes','The knot holds all the way.','It goes halfway there, and you pick everything up off the ground.'),
 ('','carry',2,'The short way is steep and wet. The long way is dry.','take the long way','take the short way','You’re a few minutes later, with everything in one piece.','Your feet go from under you on the wet stones.'),
 ('','carry',3,'The load’s all on your left side, and you’re leaning.','put it down and share it out','lean the other way','It feels half the weight.','Your back complains, and something slides off.'),
 ('','cook',1,'The pan’s smoking.','take it off the heat for a bit','put them in quickly','They go in with a gentle sizzle.','They’re black underneath in seconds.'),
 ('','cook',2,'The edges are set and the middle’s still runny.','put a lid on and turn it down','turn it up','The middle sets, soft and even.','The edges turn to leather.'),
 ('','cook',3,'Two orders are up. One’s for the back table, and one’s going out of the door.','do the one going out of the door first','do the bigger one first','They’re away with time to spare.','They leave without it.'),
 ('','nurse',1,'There’s grit in the cut.','wash it out first','cover it up quickly','It’s clean, and it’ll heal clean.','It has to come off again, and that hurts more.'),
 ('','nurse',2,'The bandage is tight, and the skin below it’s going pale.','loosen it','leave it, since tight is safe','The colour comes back.','It throbs until someone undoes it.'),
 ('','nurse',3,'They flinch before you’ve touched them.','say what you’re going to do, and go slowly','get it over with','They hold still for you.','They pull away, and you start again.'),
 ('','restock',1,'The sack at the bottom’s damp.','leave it out and say so','put it at the back','Nothing else gets spoiled.','The damp’s got into the one beside it.'),
 ('','restock',2,'It’s too much for one trip.','make two trips','pile it all up','Slow, and nothing dropped.','You can’t see over it, and you find the step with your shin.'),
 ('','restock',3,'There’s a small hole in the corner of the bag.','turn it so the hole’s on top','move quickly','Not a bit lost.','There’s a trail behind you all the way from the store.'),
 ('','restock',4,'There’s some of the old lot left on the shelf.','put the new behind it','put the new in front','The old lot gets used first.','The old lot will still be there next year.'),
 ('','wash-up',1,'The water’s gone grey and cold.','change it','add more soap','They squeak.','They’ve a fine coat of grease, and bubbles.'),
 ('','wash-up',2,'Something’s burned on to the bottom.','leave it to soak','go at it with a knife','It lifts off by itself.','It’s clean, and it’s got a hole in it.'),
 ('','wash-up',3,'The stack’s leaning.','start a second one','balance one more on top','Nothing moves.','You hear it from the other room.'),
 ('','watch',1,'Someone’s been standing by the same spot for a while, and they’re looking round.','go over and ask if they need anything','watch them from here','They were lost. Now they’re not.','They give up and go.'),
 ('','watch',2,'There’s a bag on the floor, and nobody near it.','ask whose it is','leave it for whoever comes back','It’s handed over, with a lot of thanks.','Someone falls over it.'),
 ('','watch',3,'There’s a crash behind you, and laughter.','look, and keep an eye on the way out too','go and see','A dropped tray, and nobody slips past.','A dropped tray. You’ve no idea who went by.'),
 ('bakery','make',1,'The dough’s sticking to your hands like glue.','dust it with a little flour','add more water','It comes away clean.','Now you’re wearing it.'),
 ('bakery','make',2,'You pull at it, and it tears.','keep kneading','shape it now','It stretches thin enough to see light through.','The loaf comes out squat and tight.'),
 ('bakery','make',3,'It springs back each time you push it flat.','let it rest a few minutes','push harder','It relaxes, and does as it’s told.','It fights you all the way, and wins.'),
 ('bakeshop','make',1,'The dough’s sticking to your hands like glue.','dust it with a little flour','add more water','It comes away clean.','Now you’re wearing it.'),
 ('bakeshop','make',2,'You pull at it, and it tears.','keep kneading','shape it now','It stretches thin enough to see light through.','The loaf comes out squat and tight.'),
 ('bakeshop','make',3,'There’s a cold draught across the bench.','cover it and move it somewhere warm','leave it where it is','It’s doubled when you lift the cloth.','It sits there like a stone.'),
 ('bank','keep',1,'The pile’s a penny short of the book.','count it again from the start','put in a penny of your own','Two coins were stuck together.','The book’s right and the till’s wrong, and now you’re a penny down.'),
 ('bank','keep',2,'One coin rings dull when you drop it.','put it aside to be looked at','count it with the others','It’s a bad one, and you caught it.','The whole bag comes back with a note.'),
 ('bank','keep',3,'Someone speaks to you in the middle of a count.','finish the pile, then look up','answer them and carry on','Forty, and you know it’s forty.','Was that thirty, or forty?'),
 ('barber','tend',1,'They say just a trim, and they’re holding on to the chair.','take off a little, and show them','do what would suit them','They let go of the chair.','They’re very quiet when they see it.'),
 ('barber','tend',2,'One side’s longer than the other.','take a little off the long side','even up the short side','They match.','There’s nothing to even up with. Now it’s shorter still.'),
 ('barber','tend',3,'They’ve got a cold, and a sneeze is coming.','take the razor away and wait','finish the stroke','Bless you, and no harm done.','It’s only a nick, but it’s a nick.'),
 ('bindery','bind',1,'The glue on the spine is still tacky.','leave it under the weights a while longer','start on the cover','The spine comes out flat and firm.','The pages slide, and the spine sets crooked.'),
 ('bindery','bind',2,'One gathering of pages is upside down.','unpick the thread and turn it round','sew on and hope nobody reads that far','It costs a few minutes and saves the book.','Page forty is standing on its head for good.'),
 ('bindery','bind',3,'The leather’s stiff and cracking at the fold.','damp it and work it soft','pull it tight over the board','It folds over the corner like cloth.','It splits right along the joint.'),
 ('bookshop','keep',1,'There’s a name on the flyleaf, and it’s the author’s.','put it aside and look into it','price it with the rest','It’s signed. That’s worth a good deal more.','It goes in the cheap box. Somebody’s going to have a lovely day.'),
 ('bookshop','keep',2,'The last three pages are missing.','mark it down, and write why','price it as it stands','Someone who only wants the pictures will be glad of it.','It’ll be back, and so will whoever bought it.'),
 ('bookshop','keep',3,'There are five copies of the same one, and nobody’s asked for it all year.','price them low','price them high, since they’re like new','Three are gone by the end of the week.','They settle in for another year.'),
 ('brewery','carry',1,'A barrel rocks when you let go of it.','wedge it before loading the next','stack the next one against it','Nothing moves when the dray sets off.','They all shift together with a groan.'),
 ('brewery','carry',2,'The horse keeps shifting while you load.','settle it first, and chock the wheels','load between its steps','It stands like a statue.','The dray rolls back an inch, right onto your toes.'),
 ('brewery','carry',3,'The full barrels are by the door and the empties are at the back.','put the full ones over the axle','put them where they’re easiest to reach','It pulls off level.','The front end lifts. The horse looks round at you.'),
 ('brewery','mash',1,'There are dry lumps floating in it.','break them up against the side','let them soften by themselves','It turns smooth as porridge.','They’re still there at the end, dry inside.'),
 ('brewery','mash',2,'The steam’s catching your throat. It’s too hot.','let in some cold water','keep stirring','It settles down, and smells of biscuits.','It smells of nothing much. The good’s been cooked out of it.'),
 ('brewery','mash',3,'The paddle drags at the bottom.','scrape the bottom clean','stir just the top','Nothing catches.','The bottom’s scorched, and now it all tastes of it.'),
 ('butcher','prepare',1,'The skin’s stretched so tight you can see through it.','stop filling and twist it off','fit a bit more in','It holds.','It bursts.'),
 ('butcher','prepare',2,'There’s a bubble of air under the skin.','prick it with a pin','leave it','It goes flat, and no harm done.','That’s the one that’ll explode in the pan.'),
 ('butcher','prepare',3,'This one’s twice as long as the last.','undo it and twist it shorter','make the next one long as well','They hang like a row of twins.','They look like a family portrait.'),
 ('cafe','grind-coffee',1,'The last cup ran through like water.','grind it finer','grind it coarser','The next one pours slow and dark.','It runs through faster still.'),
 ('cafe','grind-coffee',2,'There’s a rattle that isn’t beans.','stop and tip them out','keep turning','A small stone. That would have been the end of the mill.','Something chips. You pick bits out of it for ages.'),
 ('cafe','grind-coffee',3,'The jar on the left smells of coffee. The one on the right smells of the jar.','use the left one','use up the right one first','The whole room smells of it.','It tastes of cupboard.'),
 ('carpenter','plane',1,'The plane’s tearing at the wood and leaving it rough.','turn the board round','push harder','It comes off in long, clean ribbons.','It digs in, and gouges a hole.'),
 ('carpenter','plane',2,'There’s a nail head just showing.','pull it before you go on','lift the plane over it','The blade stays sharp.','You don’t quite lift it enough, and there’s a notch in the blade.'),
 ('carpenter','plane',3,'It’s smooth, but the straight edge rocks on it.','take down the high spot','call it done','It sits dead flat.','The table that comes of it will always want a folded card under one leg.'),
 ('chandler','dip',1,'The last coat’s still soft.','let it hang a while','dip again straight away','The next coat goes on smooth.','The two coats slide down together in a lump.'),
 ('chandler','dip',2,'There’s a skin forming on top of the wax.','warm it through','push the wicks down through it','It runs clear again.','The candles come out wearing it.'),
 ('chandler','dip',3,'The wicks have curled up at the ends.','pull them straight before the next dip','trust the weight of the wax','They hang like plumb lines.','You’ve made a fine set of hooks.'),
 ('cobbler','resole',1,'The old glue’s still on the boot.','scrape it off first','put the new glue on top','The sole grips like a limpet.','It flaps by the end of the street.'),
 ('cobbler','resole',2,'A nail’s come through on the inside.','take it out and use a shorter one','hammer it flat','Nobody’s going to limp in these.','It stands up again with the first step.'),
 ('cobbler','resole',3,'The left boot’s worn down on one side.','build that side up','sole them both the same','They’ll walk straight again.','They’ll wear down the very same way.'),
 ('confectionery','make',1,'The icing slides off the spoon in a puddle.','beat in more sugar','pipe it quickly','The next swirl stands up by itself.','The roses have turned into ponds.'),
 ('confectionery','make',2,'The nozzle’s blocked.','clear it with a pin','squeeze harder','It runs fine and even again.','The bag bursts up your sleeve.'),
 ('confectionery','make',3,'The cake’s still warm.','wait until it’s cool','start at the edges','Every line stays where you put it.','It all melts gently down the sides.'),
 ('cookhouse','make',1,'The dough’s dry, and crumbling at the edges.','wet your hands and work it in','add more flour','It comes together.','It falls apart altogether.'),
 ('cookhouse','make',2,'You pull at it, and it tears.','keep kneading','shape it now','It stretches thin enough to see light through.','It comes out as heavy as a brick.'),
 ('cookhouse','make',3,'It springs back each time you push it flat.','let it rest a few minutes','push harder','It relaxes, and does as it’s told.','It fights you all the way, and wins.'),
 ('fishmonger','prepare',1,'The knife’s dragging.','sharpen it','push on','It goes through like water.','It slips, and takes half the fillet with it.'),
 ('fishmonger','prepare',2,'You run a thumb along it, and something pricks.','take the bone out','sell it skin side up','Clean from end to end.','Someone’s going to have words with you about that.'),
 ('fishmonger','prepare',3,'The eyes are cloudy, and it smells of more than the sea.','put it aside','put it at the bottom of the pile','Nobody will be ill on your account.','Now the whole pile smells of it.'),
 ('florist','arrange',1,'The roses are drooping at the neck.','cut the stems again and give them a long drink','hide them at the back of the bunch','An hour later they stand up straight.','The back of the bunch sags by noon.'),
 ('florist','arrange',2,'The posy is for a small bedside table.','keep it low and round','put the tall lilies in','It sits just right beside a lamp.','It topples the first time you let go.'),
 ('florist','arrange',3,'One stem has greenfly all down it.','take it outside, away from the rest','shake it off over the bucket','The others stay clean.','Now the whole bucket has greenfly.'),
 ('florist','carry',1,'The wind is getting up outside.','wrap the bunches in paper','carry them as they are','Every petal arrives.','You arrive with stalks and a few petals.'),
 ('florist','carry',2,'One order has no door number.','check the order book again','guess from the street','It''s the blue door, and they''re delighted.','A stranger gets a bouquet.'),
 ('florist','carry',3,'The basket is overfull.','make two trips','balance it carefully','Nothing is squashed.','The top bunch slides off into a puddle.'),
 ('greengrocer','prepare',1,'One apple in the box has gone soft and brown.','take it out, and wipe the ones it touched','turn its good side up','The rest keep all week.','By tomorrow there’ll be six of them.'),
 ('greengrocer','prepare',2,'The new carrots have come in, and there are still some old ones.','put the old ones at the front','tip the new ones on top','The old ones go first, as they should.','You find the old ones next week, with beards.'),
 ('greengrocer','prepare',3,'The lettuces are wilting in the sun.','move them into the shade and sprinkle them','leave them where people can see them','They perk up within the hour.','People see them, and buy something else.'),
 ('haberdasher','prepare',1,'The ribbon’s twisted somewhere back along the line.','unwind it to the twist','wind it in','It lies flat.','There’s a lump in it, and it’ll be there forever.'),
 ('haberdasher','prepare',2,'There are two blues, and they’re nearly the same.','take them to the daylight','wind them on one card','One’s a touch greener. They go on separate cards.','Someone will sew half a hem with each.'),
 ('haberdasher','prepare',3,'The end’s fraying.','trim it at a slant','tuck it under','It stays put.','It’s frayed a yard by the time you look again.'),
 ('hardware-shop','prepare',1,'They asked for ten yards. Your mark’s at nine and a bit.','measure again from the end','cut it there','Ten, on the nose.','It’s too short, and you can’t cut it longer.'),
 ('hardware-shop','prepare',2,'The strands are opening where you mean to cut.','tie it on both sides first','cut it fast','Both ends stay tight.','It comes undone like a plait.'),
 ('hardware-shop','prepare',3,'There’s a worn patch in the middle of the coil.','cut it out','coil it so it doesn’t show','What’s left is sound.','Somebody’s going to hang something from that.'),
 ('jeweller','polish',1,'There’s a deep scratch under the shine.','go back to the coarser paper','polish longer','It goes, and then the shine comes back.','It’s a very shiny scratch.'),
 ('jeweller','polish',2,'The stone moves when you touch it.','tighten the claws first','hold it still with a finger','It’s firm as a tooth.','It’s on the floor somewhere.'),
 ('jeweller','polish',3,'The cloth’s gone black.','use a clean one','keep going, since it’s working','It gleams.','You’re putting it all back on.'),
 ('library','keep',1,'The date on the stamp still says yesterday.','change it before you start','fix it later by hand','Every book’s right.','That’s forty dates to cross out.'),
 ('library','keep',2,'The ink’s running into the paper.','blot it and use less','press harder to make it clear','The next one’s crisp.','It goes through to the next page.'),
 ('library','keep',3,'This one’s been asked for by someone else.','put it by for them','shelve it as usual','They’re in for it before you close.','It’s gone again when they come.'),
 ('library','shelve',1,'It’s got two labels on it, and they don’t match.','check the catalogue','go by the newer one','The old one was right.','It’s lost on the wrong shelf, until someone finds it by luck.'),
 ('library','shelve',2,'The shelf’s so tight that the books are bowing.','move a few along first','squeeze it in','There’s room for everything.','A spine gives, with a sad little crack.'),
 ('library','shelve',3,'Someone’s bookmark is still inside, and it’s a letter.','keep it at the desk for them','shelve it as it is','They come back for it, very red.','Somebody else gets to read it.'),
 ('locksmith','cut-key',1,'The key goes in, and stops just short of turning.','look for the bright mark where it rubs','lean on it','One stroke of the file there, and it turns.','It bends. You start on a new blank.'),
 ('locksmith','cut-key',2,'The file’s clogged with brass.','brush it clean','file harder','It bites again.','It skates, and leaves a scratch right down the blade.'),
 ('locksmith','cut-key',3,'The old key’s worn thin on one side.','cut the new one to fit the lock','copy the old one exactly','It turns sweetly, first time.','It’s a perfect copy of a key that sticks.'),
 ('milliner','trim',1,'The ribbon’s straight, and the hat isn’t.','go by the hat','go by the ribbon','It looks right from everywhere.','It looks right from exactly one place.'),
 ('milliner','trim',2,'The feather keeps drooping over the eyes.','stitch it lower down','bend it back','It sits up proudly.','It snaps.'),
 ('milliner','trim',3,'There are four flowers on it already.','stop there','add one more','It’s just enough.','It’s a garden now.'),
 ('museum','keep',1,'The old label says one thing, and the book says another.','check it against the drawing','go with the old label','The label had been on the wrong pot for years.','You’ve copied the mistake out in a lovely hand.'),
 ('museum','keep',2,'Two small bones are in one tray, with one number.','ask before you write anything','give them both the same label','They’re from different digs.','Now nobody will ever know which is which.'),
 ('museum','keep',3,'The ink’s still wet.','let it dry before it goes in the case','put it in carefully','Crisp and black.','There’s a thumbprint on it, and it’s yours.'),
 ('newsagent','carry',1,'It’s starting to spit with rain.','pull the cover over the bag','walk faster','The papers arrive dry.','The top ten papers have gone to pulp.'),
 ('newsagent','keep',1,'You’re one paper short for the last round.','count the bundles again','leave the last house out','There were two folded together.','They’re at the door in their slippers, looking up the road.'),
 ('newsagent','keep',2,'There’s a bundle from yesterday in with today’s.','pull it out before you go on','trust that people read the date','It goes back with the returns.','They do read the date. All of them come in to say so.'),
 ('newsagent','keep',3,'Someone has stopped their paper for a week, and there’s a note about it.','take theirs out of the pile','leave it in, in case','Nothing piles up on the step.','There’s a week of papers on the step, telling everyone they’re away.'),
 ('optician','grind-lens',1,'The glass is getting hot under your fingers.','stop and wet it','finish this side first','It cools, and you go on.','There’s a tick, and a crack like a hair.'),
 ('optician','grind-lens',2,'There’s a speck of grit on the cloth.','change the cloth','work round it','The surface stays clear.','It draws a perfect scratch across the middle.'),
 ('optician','grind-lens',3,'You hold it up, and the window frame bends at one edge.','take a little more off that edge','polish it up as it is','The frame comes straight.','It’s beautifully clear, and everything leans.'),
 ('pawnshop','keep',1,'The ring’s stamped inside, but the light’s bad.','take it to the window','write down gold ring','It says plated. That matters to both of you.','It isn’t, and now there’s a ticket that says it is.'),
 ('pawnshop','keep',2,'Two people with the same name have brought in watches.','write the addresses on both','it’ll be obvious which is which','Each watch has only one way home.','They tick away side by side, giving nothing away.'),
 ('pawnshop','keep',3,'You’ve written the twelfth where you meant the twentieth.','write the ticket out again','change the two to a nought','It’s clean, and nobody can argue with it.','It looks exactly like a ticket somebody’s changed.'),
 ('pharmacy','compound',1,'The label’s smudged. It could be a one or a seven.','look it up in the book','go by what’s usual','It was a seven. The book was right to ask.','You have to throw it all out and begin again.'),
 ('pharmacy','compound',2,'There’s yesterday’s yellow powder in the bottom of the mortar.','wash it out first','tip the new powder on top','The new powder comes out white and clean.','It’s faintly yellow. That can’t go out.'),
 ('pharmacy','compound',3,'The scales settle a hair below the mark.','add a pinch and weigh again','call it close enough','Dead level.','Close isn’t enough here. You weigh it all again.'),
 ('photographer','develop',1,'The picture’s coming up fast, and the sky’s going dark.','lift the plate out now','leave it the full time','The sky keeps its clouds.','The whole sky goes black.'),
 ('photographer','develop',2,'There’s a thin line of light under the door.','block it with a cloth before you open the box','work fast','The plates stay clean.','There’s a grey smear across every one.'),
 ('photographer','develop',3,'The bath has gone brown and slow.','mix a fresh one','leave the plates in longer','The next one comes up crisp.','They come up muddy all the same.'),
 ('post-office','carry',1,'A letter for number 16 is in with the sixties.','put it back where it belongs before you set off','sort it out when you get there','It’s one less street to walk twice.','You’re at the far end of the round when you remember it.'),
 ('post-office','keep',1,'The ink’s run, and it could be a three or an eight.','look up the name in the book','take a guess at eight','It was a three. They’ve been waiting for it.','It comes back tomorrow with a note on it.'),
 ('post-office','keep',2,'There’s no stamp on this one, but it’s marked urgent.','send it on, with the charge marked','put it aside for later','It gets there today, and they pay at the door.','Urgent was this morning.'),
 ('post-office','keep',3,'There are two letters stuck together.','steam them apart','send them as one','They were for two different streets.','Somebody’s going to open both.'),
 ('pottery','throw',1,'The clay’s wobbling under your hands.','stop and centre it again','pull it up quickly','It runs still and true.','It folds over on itself.'),
 ('pottery','throw',2,'The wall’s getting thin at the bottom.','leave the bottom alone, and shape the top','pull it up a bit higher','It stands.','It sighs, and sits down.'),
 ('pottery','throw',3,'It’s dragging at your fingers.','wet your hands','press harder','It slides round like silk.','It twists, right up the side.'),
 ('print-shop','set-type',1,'The b’s have got in with the d’s.','check each one as you go','fix it on the proof','It reads right first time.','The proof says bog where it means dog.'),
 ('print-shop','set-type',2,'The line’s a hair too long for the frame.','take out a thin space','force it in','It locks up tight.','The whole line springs out on the floor.'),
 ('print-shop','set-type',3,'There’s a name in it you’ve never seen spelled that way.','send someone to ask','spell it the usual way','It really is spelled like that.','They’ll be in about it, and they’ll bring the paper.'),
 ('pub','prepare',1,'It’s coming out all froth.','tilt the glass','pull faster','It settles, with a neat head on it.','You’ve poured a glass of foam.'),
 ('pub','prepare',2,'The first pull’s cloudy.','run some off before you fill the glass','serve it, since it’ll settle','The next one’s clear as a window.','It doesn’t settle.'),
 ('pub','prepare',3,'There’s a lipstick mark on the rim.','take a clean glass','turn it round','Nobody’s any the wiser.','They turn it back.'),
 ('restaurant','make',1,'The sauce is starting to look grainy.','take it off the heat and whisk in something cold','turn the heat up','It comes back, smooth and shining.','It splits, for good.'),
 ('restaurant','make',2,'It’s thick enough to stand a spoon in.','loosen it with a splash of stock','serve it as it is','It coats the spoon and runs.','It lands on the plate with a thud.'),
 ('restaurant','make',3,'You taste it, and it’s flat.','add salt a pinch at a time','throw in a good handful','There. It tastes of itself.','Now it tastes of the sea.'),
 ('school','carry',1,'There’s a tray of soup and a tray of bread, and a door that swings.','wedge the door open first','push through backwards with both','Not a drop spilled.','The door swings back, and the bread has soup on it.'),
 ('school','carry',2,'One plate has a name on a card beside it.','keep it apart and ask','give it out with the others','Nuts make that one ill. You gave it to the right child.','Somebody spots it in time. It wasn’t you.'),
 ('school','carry',3,'The queue’s pushing from the back.','put the tray down until they’re still','hold it higher','They sort themselves out in no time.','It’s a good view of a lot of peas coming down.'),
 ('school','teach',1,'Two slates have the very same wrong answer.','talk to them both, kindly','mark one right','One of them never understood it, and was too proud to say.','They’ve learned something, but it isn’t sums.'),
 ('school','teach',2,'The answer’s wrong, but the working’s good.','mark the working, and show where it slipped','cross it all out','They see it at once.','They don’t put their hand up for the rest of the day.'),
 ('school','teach',3,'You can’t read one of them at all.','ask the pupil to read it to you','give it the benefit of the doubt','It was right, under all that.','It said something about you.'),
 ('smithy','forge',1,'The iron’s gone from bright orange to dull red.','put it back in the fire','strike while you’ve got it out','It comes back bright, and moves like clay.','It’s too cold. A crack runs in from the edge.'),
 ('smithy','forge',2,'It’s throwing white sparks in the fire.','pull it out this second','let it get a bit hotter','You save it, just.','The end has burned clean away.'),
 ('smithy','forge',3,'The bar’s bending to the left with every blow.','turn it over and strike the other side','hit the same side harder','It comes back true.','It’s a hook now, whether you wanted one or not.'),
 ('stationer','keep',1,'There’s one box at the back you can’t see into.','get it down and look','put down a full box','It was empty. You’d have been short of envelopes.','The count’s out by one whole box.'),
 ('stationer','keep',2,'The pencils come in tens and the pens in dozens.','count them separately','count it all up together','Both lines come out right.','You get a number that’s no use to anybody.'),
 ('stationer','keep',3,'The number’s nowhere near last month’s.','look for the mistake before you go on','write it down and go on','You’d missed a shelf.','You find the missing shelf after you’ve added it all up.'),
 ('surgery','tend',1,'They say it’s nothing, and they’re sitting very carefully.','ask where it hurts','take their word for it','It wasn’t nothing.','They’re back within the hour.'),
 ('surgery','tend',2,'The cough’s worse at night, they say, and only at home.','ask about the house','give them something for the cough','It’s damp, right behind the bed.','It’s back as soon as the bottle’s empty.'),
 ('surgery','tend',3,'They’ve told you three things, and they keep glancing at the door.','ask if there’s anything else','send them off with something for the first','The fourth thing’s the real one.','They stop on the step, and then go home.'),
 ('sweet-shop','boil-sugar',1,'The syrup’s turned from gold to deep amber, and it’s darkening fast.','take it off the heat now','give it one more minute','You catch it just in time.','A minute is too long. It smells of burning.'),
 ('sweet-shop','boil-sugar',2,'Crystals are creeping up the side of the pan.','brush them down with a wet brush','stir them back in','The syrup stays clear.','The whole pan turns grainy.'),
 ('sweet-shop','boil-sugar',3,'A drop in cold water goes soft and squashy. You want it to snap.','boil it on','pour it out','The next drop cracks like glass.','It sets into something you could chew all day.'),
 ('tailor','stitch',1,'The cloth’s puckering behind the needle.','loosen the thread','pull it flat as you go','The next inch lies smooth.','The whole seam’s gathered like a curtain.'),
 ('tailor','stitch',2,'The stripes don’t meet by the width of a thread.','unpick it and pin it again','press it, and hope','They run straight across.','It’s all anybody will see.'),
 ('tailor','stitch',3,'The thread keeps snapping.','change the needle','use two threads at once','The old one had a burr on it.','Now it snaps twice as often.'),
 ('tea-room','brew-tea',1,'The kettle’s only just started to mutter.','wait for a proper boil','pour now','The leaves open up all at once.','The tea comes out pale and flat.'),
 ('tea-room','brew-tea',2,'The pot’s stone cold from the shelf.','swill it with hot water first','put the leaves straight in','It keeps its heat all the way to the table.','The tea’s lukewarm before it’s poured.'),
 ('tea-room','brew-tea',3,'The leaves have been in for ten minutes.','start a fresh pot','top it up with hot water','The fresh pot’s bright and clean.','It’s weak and bitter, both at once.'),
 ('tea-room','prepare',1,'The knife’s dragging crumbs through the icing.','wipe it and dip it in hot water','press down hard','The next slice is as clean as a brick.','The cake gives up, and so does the icing.'),
 ('tea-room','prepare',2,'There are eight people, and you’ve cut six.','cut the rest smaller, and start from the middle','hope two aren’t hungry','Everyone gets a slice.','Everyone’s hungry.'),
 ('tea-room','prepare',3,'The sponge is still warm.','wait','cut it now, while it smells so good','It slices neatly.','It squashes flat.'),
 ('toyshop','carve',1,'The grain runs the wrong way under your knife and starts to tear.','turn the wood round and cut from the other end','press harder','The shaving comes away in one curl.','A long splinter lifts, right across the face.'),
 ('toyshop','carve',2,'One leg’s a shade longer than the others.','take a little off it','trim the other three','It stands without a wobble.','Now they’re all different.'),
 ('toyshop','carve',3,'There’s a sharp edge just where a small hand would hold it.','sand it round','paint over it','It’s as smooth as a pebble.','The paint’s lovely, and it still scratches.'),
 ('upholsterer','upholster',1,'You sit on it, and it tips you to the left.','take the stuffing out and start that side again','push some more in on the left','It holds you level.','Now it tips you to the right.'),
 ('upholsterer','upholster',2,'A spring’s poking up.','tie it down before you cover it','put extra padding on top','It stays down.','It’ll find its way out, and it’ll pick its moment.'),
 ('upholsterer','upholster',3,'The pattern runs upside down on this piece.','turn it round before you tack it','tack it, since it’ll be against the wall','All the birds are the right way up.','They move the chair, and the birds are on their backs.'),
 ('vet','tend',1,'The cat’s ears are flat.','give it a minute, and a towel to hide under','hold it tight','It lets you look.','It doesn’t let you look, and you’ve the scratches to prove it.'),
 ('vet','tend',2,'The dog won’t put one paw down.','look between the toes','feel along the back','There’s a thorn.','Its back’s fine. It still won’t put that paw down.'),
 ('vet','tend',3,'The rabbit’s stopped eating.','look at its teeth','offer it something nicer','They’re too long. That’s easily put right.','It looks at the carrot, and then at you.'),
 ('watchmaker','regulate',1,'There’s a hair caught in the wheel.','lift it out with tweezers','blow on it','It ticks evenly again.','It’s gone deeper in.'),
 ('watchmaker','regulate',2,'It’s losing a minute a day.','move the lever a hair','move the lever right over','It keeps time with the church.','Now it gains ten.'),
 ('watchmaker','regulate',3,'One tiny screw doesn’t want to turn.','put a drop of oil on it and wait','use a bigger screwdriver','It gives, after a minute.','The head comes off.');

-- The work that really is sorting things into order: only these have the two trays.
CREATE TABLE task_sort (
 place TEXT NOT NULL, action TEXT NOT NULL,
 PRIMARY KEY (place, action),
 FOREIGN KEY (place, action) REFERENCES task_words(place, action)
) WITHOUT ROWID;
INSERT INTO task_sort VALUES ('library','shelve'),('newsagent','keep'),('post-office','keep');

INSERT INTO pattern VALUES ('job-moment','{said} Work 1: {one}. Work 2: {two}. ({step} of {total})');

-- What's said when someone's served, where it isn't a shop (work_choices.go).
INSERT INTO pattern VALUES ('job-serve-school','{phrase:job-serve-school}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve-school','Shall we look at it together?','{}'),
 ('phrase','job-serve-school','Where did you get stuck?','{}'),
 ('phrase','job-serve-school','Show me what you’ve tried.','{}');
INSERT INTO pattern VALUES ('job-order-school','{phrase:job-order-school}');
INSERT INTO slot_word VALUES
 ('phrase','job-order-school','I don’t get this bit.','{}'),
 ('phrase','job-order-school','I did it, but it comes out wrong.','{}'),
 ('phrase','job-order-school','I can do it when you’re watching.','{}');
INSERT INTO pattern VALUES ('job-serve-surgery','{phrase:job-serve-surgery}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve-surgery','Who are you here to see?','{}'),
 ('phrase','job-serve-surgery','Come in and sit down. What’s the trouble?','{}'),
 ('phrase','job-serve-surgery','Have you been here before?','{}');
INSERT INTO pattern VALUES ('job-order-surgery','{phrase:job-order-surgery}');
INSERT INTO slot_word VALUES
 ('phrase','job-order-surgery','I’m a bit early, I think.','{}'),
 ('phrase','job-order-surgery','It’s only a small thing, but it won’t go away.','{}'),
 ('phrase','job-order-surgery','I’d like to see someone, if there’s time.','{}');
INSERT INTO pattern VALUES ('job-serve-optician','{phrase:job-serve-optician}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve-optician','Are you here about your eyes, or your frames?','{}'),
 ('phrase','job-serve-optician','Come in and sit down. How are your eyes?','{}');
INSERT INTO pattern VALUES ('job-order-optician','{phrase:job-order-optician}');
INSERT INTO slot_word VALUES
 ('phrase','job-order-optician','The small print’s getting smaller.','{}'),
 ('phrase','job-order-optician','I’ve sat on them.','{}'),
 ('phrase','job-order-optician','I’d like them tested, if there’s time.','{}');
INSERT INTO pattern VALUES ('job-serve-museum','{phrase:job-serve-museum}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve-museum','Would you like to be shown round?','{}'),
 ('phrase','job-serve-museum','Where shall we start?','{}'),
 ('phrase','job-serve-museum','Is there anything you came to see?','{}');
INSERT INTO pattern VALUES ('job-order-museum','{phrase:job-order-museum}');
INSERT INTO slot_word VALUES
 ('phrase','job-order-museum','Show me the oldest thing you’ve got.','{}'),
 ('phrase','job-order-museum','Start anywhere. It’s all new to me.','{}'),
 ('phrase','job-order-museum','Is it true about the bones?','{}');
INSERT INTO pattern VALUES ('job-serve-table','{phrase:job-serve-table}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve-table','What can I bring you?','{}'),
 ('phrase','job-serve-table','Are you ready to order, or shall I come back?','{}'),
 ('phrase','job-serve-table','Sit anywhere you like. What would you like?','{}');
INSERT INTO pattern VALUES ('job-order-table','{phrase:job-order-table}');
INSERT INTO slot_word VALUES
 ('phrase','job-order-table','What’s good today?','{}'),
 ('phrase','job-order-table','Something hot, please.','{}'),
 ('phrase','job-order-table','The usual, if you remember it.','{}');
INSERT INTO pattern VALUES ('job-serve-pub','{phrase:job-serve-pub}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve-pub','What’ll it be?','{}'),
 ('phrase','job-serve-pub','What can I pour you?','{}'),
 ('phrase','job-serve-pub','Same again?','{}');
INSERT INTO pattern VALUES ('job-order-pub','{phrase:job-order-pub}');
INSERT INTO slot_word VALUES
 ('phrase','job-order-pub','A half of whatever’s good.','{}'),
 ('phrase','job-order-pub','Something to warm me up.','{}'),
 ('phrase','job-order-pub','What have you got on today?','{}');

-- The arcade (job_cabinet.go).
INSERT INTO task_moment VALUES
 ('arcade','keep',1,'One coin box is heavier than it should be. Somebody''s been feeding it buttons.','tip it out on the counter and sort it','bag it up as it is','The buttons go in a jar of their own, and the count comes out right.','The bank sends the bag back, rattling.'),
 ('arcade','keep',2,'The tally in the book is a column short.','add it again from the top','carry the total over','You find the column you missed, in your own hand.','Tomorrow''s count starts wrong too.'),
 ('arcade','keep',3,'The bag''s full, and there''s still a box to go.','fetch a second bag','squeeze the last in','Two tidy bags, tied off.','The seam goes, and coins roll under the cabinets.'),
 ('arcade','watch',1,'A child is shaking a cabinet that has kept their coin.','go over and free it','tell them to stop','The coin drops, and the game starts with a cheer.','They kick it instead.'),
 ('arcade','watch',2,'One machine has gone quiet, its lights still on.','open the back and look','put an out-of-order card on it','A loose wire, pushed home. It hums again.','Nobody plays the card''s side of the room all afternoon.'),
 ('arcade','watch',3,'Two regulars are getting loud over whose go it is.','offer them a game each, one after the other','leave them to it','They take turns, grumbling and grinning.','One storms out, and doesn''t come back for a week.');

-- One of their own for each apprentice's work (roles.sql); the rest are any
-- carrier's or watcher's.
INSERT INTO task_moment VALUES
 ('tailor','carry',1,'A gust gets under the paper.','turn your back to the wind','hold on tighter','Not a crease in any of it.','A shirt gets as far as the lamp post.'),
 ('cobbler','carry',1,'Two pairs are the same but for the size.','chalk the names on the soles','tell them apart by eye','Everyone gets their own.','Somebody rings the bell an hour later, walking oddly.'),
 ('watchmaker','watch',1,'One clock is a minute ahead of the rest.','wait and see if it gains again','put them all forward','It was only nudged, and now it''s right.','Now they''re all a minute ahead.'),
 ('smithy','carry',1,'The fire''s dropping, and the heap is across the yard.','bring small pieces first','bring the biggest lumps','It catches at once.','They sit there and smoke.'),
 ('carpenter','carry',1,'The long one won''t go round the corner.','stand it on its end','push','It goes round like a dancer.','It goes round. The lamp doesn''t.'),
 ('milliner','carry',1,'You can''t see over the top box.','make two trips of it','count your steps','It takes twice as long, and nothing falls.','You''d counted the kerb wrong.'),
 ('photographer','carry',1,'One of them is still damp.','carry it on top, by the edges','slide it in with the rest','It''s dry by the time you''re there.','It arrives with another one stuck to it.'),
 ('locksmith','carry',1,'There are two keys on one ring, and they don''t match.','try them both before you go','hand over the ring as it is','One was for next door, and now both work.','They''re locked out by teatime.'),
 ('upholsterer','carry',1,'It''s starting to spit with rain.','wait under the awning','make a run for it','It passes in five minutes.','It doesn''t pass, and the seat''s soaked.'),
 ('bindery','carry',1,'One of them falls open at a letter somebody''s left in.','shut it and hand it over with the book','read a bit','They go pink, and thank you very much.','They can tell.');
