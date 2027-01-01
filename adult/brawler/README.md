# Brawler

An adults-only pack. It switches on the brawler's fights, for the player and the townsfolk alike. There's no battle screen: the town still moves a turn at a time, and a fight is what the turns are spent on.

- Everyone has health, 20 when they're well. The numbers are shown only for you. Everyone else looks bruised, hurt or down.
- `attack NAME` is a blow: it can miss, glance, land or do double. `heavy attack NAME` is harder to land and does more. `defend` puts your guard up until your next turn.
- Someone busy with another is easier to hit.
- With the magical mod on too, everyone has 10 health and a shield that is also their mana. `cast at NAME` throws a spell of your kind, `cast water at NAME` changes kind first, `switch to ice` only changes, `power` uses your kind's power, and `teleport to NAME` is electric's. Ice beats water, water fire, fire gas, gas electric, and electric ice. Slop is free, has no shield, and mends whoever else is slop.
- Choose how rough the town is when you start: calm, rowdy or wild. Townsfolk have bad days, and can take one out on you.
- `grab something` in a fight snatches up whatever's near: a bottle, a chair, a stick. Most of them break.
- Fighting beside friends makes you harder to hurt, and the closer you are the more. Every one of them counts.
- Bigger towns have gangs, each with a place of its own. Hit one of them and the others join in, and two gangs that meet may fight.
- Find a gang on its own ground and you can ask in: `join up with NAME`. `leave the gang` gets you out.
- Gangs take money from the shops near their place. In a gang, you can `lean on` whoever's serving; serving in a shop yourself, you may be asked to `pay up`.
- A shop sells weapons and shields, by the town's era: a cudgel, a hunting knife, a bow or a crossbow, a sword in the past, a blaster in the future, and never a gun. `ready ITEM` gets one out and `put away ITEM` puts it back. People notice one in your hand, and except in the past the law tells you once and then takes it.
- Somebody may follow you and listen in. Lose them, go indoors, `confront NAME`, or `shout for help`. `tail NAME` follows somebody yourself, and they may notice.
- One evening a week there are fights, at a gang's place or a corner. Word goes round that day. `bet 2 on NAME` before a bout starts, or `put my name down` and box somebody yourself: `attack` and `defend` as in any fight, and `give in` to stop. It's agreed, so nobody minds and the law isn't called.
- Homes and shut shops can be broken into, yours included. What's stolen only sells to the right person, and somebody in the know can say who.
- Mind your pockets: a few people in town are after them. `pickpocket NAME` tries somebody else's.
- `rob NAME` goes through the pockets of someone who's down. It can happen to you too.
- From hard up, a fight can kill. Someone badly hurt needs the hospital within the hour or so: `care help to hospital` beside them, or `shout for help`. If you die, there's a funeral, and you carry on as somebody else who lives there: `carry on as NAME`.
- A boxing gym in any town bigger than a village: `train` there for a small fee, and fight nights once a week.
- With the grown-up pack on too, there's a quiet trade: somebody hidden makes it, one of a gang carries it, and somebody sells it, in packets. A dose then comes out of a packet. `buy on the quiet from NAME`, `fetch the packets from NAME` and `hand the packets to NAME` for your gang, `go in with NAME` who trusts you, or `inform on NAME` beside one of the law. A runner who's down can be robbed of it.
- The law can be shaken off, run from or beaten.

Check it with `go run ./cmd/packcheck` from the game folder, after the pack is linked into `mods/`.

## Finding fights on Hard

After the announcement, open **Free time → Go to fight night**.
At the ring choose **Put my name down to box**. You need an eligible
opponent. Agreed boxing uses fists. Other fights can bring the law.

With **Magic** enabled too, open **Combat and magic → Change magic** before a fight.
Switch to Gas outdoors to fly, or choose Fire and use fire speed
before picking a destination on the map.
Pick someone nearby to cast at them. During a fight, use **Fight** for
attacks and defence and **Fight → Magic** for powers and changes.

- Fire speeds you up. Use power again to run flat out or ease off.
- Gas lets you fly outside. Land to come down.
- Electric lets you teleport near someone in sight.
- Ice and Water have larger shields. Ice chills and Water soaks.
- Slop sets your mana aside and restores it when you leave. Its
  spells heal other Slop users. Defending can cause a burst that
  hurts people nearby, so watch who's around you.

You can cycle freely until you cast. Changing after casting starts a
four-turn wait that matters once you cast again.
