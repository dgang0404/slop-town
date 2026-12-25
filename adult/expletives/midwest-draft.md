# Midwest expletives: the approved list

Status: **approved and in the pack** (owner, 24 December 2026: "approved, put the midwest expletives in the pack"): every word below is in `lists.json` with the tag `region: midwest`, so only Midwest-raised townsfolk say them. The owner's answers the same day: the mild words go to the base game, with lots more of them (`internal/storage/lexicon/midwest_words.sql`); "frack" is fine. What's left here is the strong list. The [mods plan](../../docs/plans/mods.md) says an English-raised person and a Midwest-raised one swear in their own ways, through the same where-they-grew-up tags as the rest of their talk, and that the owner writes or approves the Midwest list. These are original word choices: common American usage, no source text copied.

How the Midwest list differs from the English one:
- **Ass, not arse.** No bloody, bollocks, sod, bugger, shite, cock-up or tits-up: those are English.
- **Plenty of minced oaths.** Many Midwesterners swear mildly ("dang", "heck", "for Pete's sake"), so the gentle words are kept for people who aren't rough, and the hard ones for those who are.
- **The same word types and eras** as the pack (exclamation, adjective, noun, verb, verb-ing, verb-past; historical, present, future), and "frustrated" marks the words for a bad mood.

Once approved, each line becomes an entry in `lists.json` like this, with a region tag:

```json
{"role": "exclamation", "list": "rough", "word": "Dang it", "tags": {"era": "present", "region": "midwest"}}
```

## Present day

| Type | Words | Frustrated only |
|---|---|---|
| exclamation | Holy crap · Holy shit · Damn · Dammit · Damn it all · Shit · Shitballs · Aw, shit · Oh, hell · Hell no · Hell yeah · Christ · Christ on a bike · Jesus · Jesus H. Christ · Sweet Jesus · Fuck · Fuck yeah · Holy fuck · What the hell · What the fuck · Ah, crap · Crap on a cracker · Son of a · Balls · Nuts to that · Bullshit · Horseshit · Oh, for shit's sake · Well, shit | Goddammit · God damn it all to hell · Son of a bitch · Sonofabitch · For crying out loud · Oh, screw this · Screw it · Fuck me · Fuck this · Fuck it · Fuck off · Fucking hell · Mother of God · Motherfucker · Shit, shit, shit · Piss off · Kiss my ass · Up yours · Eat shit · Oh, go to hell |
| adjective | freaking · frigging · half-assed · crappy · shitty · damn · damned · goddamn · fucking · effing · bitchin' · badass · kick-ass · hard-ass · smart-ass · dumbass · jackass · lame-ass · cheap-ass · bass-ackwards | god-awful · ass-backwards · piss-poor · fucked-up · shit-faced · pissed · half-cocked · balls-out · bullshit · chickenshit · batshit · apeshit · shitty-ass |
| noun | crock · crapshoot · mess · jackass · dumbass · smartass · hard-ass · asshat · butthead · dipshit · dirtbag · scumbag · son of a gun · jerk · bastard · douchebag · tool · prick · knucklehead · horse's ass | load of crap · pain in the ass · pain in the butt · shitshow · piece of junk · piece of shit · clusterfuck · goatfuck · crock of shit · total shitshow · world of hurt · shit storm · bunch of bull · hot garbage · dumpster fire · rat's nest |
| verb | screw · mess up · damn · bitch · piss · crap out · bust · trash · ditch · ream | screw up · piss off · fuck up · fuck over · screw over · chew out · ream out · bitch out · flip off · blow off |
| verb-ing | screwing up · messing up · frickin' around · bitching · pissing and moaning · bullshitting · goofing off · dicking around · jacking around · half-assing | fooling around with · fucking up · pissing away · screwing over · fucking around · busting my ass · working my ass off · freaking out · losing my shit · raising hell |
| verb-past | screwed · messed up · busted · trashed · ditched · reamed · bitched · wiped out · beat · bummed | pissed off · went to hell · fucked · screwed over · royally screwed · totally fucked · shot to shit · blown to hell · pissed away · went belly up |

## Historical (the old days and settler times)

| Type | Words | Frustrated only |
|---|---|---|
| exclamation | Tarnation · Consarn it · Thunderation · Dad-burn it · Dad-gum it · Great jumping Jehoshaphat · Hell's fire · Blazes · Thunder and lightning · Devil take it · By thunder · Land o' Goshen · Sam Hill · What in Sam Hill · Holy Moses | Hell's bells · Damnation · Hellfire and damnation · Goldarn it · Dagnab it all · Confound it · Blast and damn · Jumping Jehoshaphat · The devil you say · Go to blazes |
| adjective | dad-blamed · consarned · dang-fool · ornery · tarnal · infernal · blasted · confounded · cussed · lily-livered · yellow-bellied · no-good | gol-durned · no-account · gol-danged · hell-bent · good-for-nothing · two-bit · low-down · mangy · flea-bitten · thick-skulled |
| noun | varmint · skunk · polecat · horse's behind · jackanapes · claim jumper · four-flusher · tinhorn · lickspittle · saphead · greenhorn · cuss · ne'er-do-well | jackass · lowdown snake · snake in the grass · cur · yellow dog · horse thief · scalawag · swindler · bushwhacker · son of a sea cook |
| verb | blast · dang · confound · cuss · hornswoggle · bamboozle · horsewhip · tan their hide | durn it all · damn to blazes · hang it all · rot |
| verb-ing | lollygagging · cussing · tomfoolering · bellyaching · skedaddling · shilly-shallying | blasting · confounding · hornswoggling · bamboozling · raising Cain |
| verb-past | hornswoggled · plumb wore out · busted · bamboozled · bushwhacked · buffaloed · stove up | blasted · done for · gone to blazes · up the creek · in a fix · sold down the river |

## Future (the far-off settings)

These follow the English list's future words, made American:

| Type | Words | Frustrated only |
|---|---|---|
| exclamation | Glitch it · Oh, frack · Dang circuits · Static and rust · Holy voltage · Holy hard drive · Sweet silicon · Great gigawatts · Burnt wires · Blown fuse · Error, error | Frack it all · Son of a servo · Frack me · Fracking hell · Holy frack · Scrap it all · Reboot my ass · What the frack · Short-circuit it · Glitching hell |
| adjective | glitchy · fracking · busted-up · janky · bugged · laggy · corrupted · rusted · overclocked · off-grid | half-wired · fried · frackin' · scrap-grade · burnt-out · bricked · junk-tier · two-volt · rust-bucket · bootleg |
| noun | scrap heap · bucket of bolts · junker · dead battery · glitch · bug · rust-bucket · tin can · circuit-brain · data-dump · wire-head | burned-out board · total wreck · fracking mess · glitch-fest · blue screen · scrap-for-brains · bucket of rust · walking error |
| verb | frack · glitch · short out · reboot · overload · corrupt | fry · brick · frack up · blow a fuse · crash and burn |
| verb-ing | fracking up · shorting out · glitching · lagging · overloading | bricking · frying · fracking around · crashing and burning |
| verb-past | glitched · fried · shorted · corrupted · rebooted · wiped | bricked · scrapped · fracked · totally fried · blown out |

## Questions for the owner

1. ~~Mild words in the pack or the base game?~~ The base game (owner, 24 December 2026), with lots of them.
2. Add, cut or change any of the strong words above.
3. ~~"Frack" for the future?~~ Fine (owner, 24 December 2026).
