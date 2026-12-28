# Slop Town adult packs

**For adults only (18 or over).** These packs are never part of the game's own download. They stay in this folder until a player chooses to add them.

## The packs

| Pack | What it adds | Needs |
| --- | --- | --- |
| `grown-up` | a private evening between grown-ups: intimacy, faded to black or explicit by its own setting; what each likes, holding, and going again; touching oneself alone or with someone, never in public; drunkenness | nothing |
| `expletives` | rough talk: swearing that follows each person's nature and mood | nothing |
| `burlesque` | burlesque and cabaret shows, as a job or an evening out | `grown-up` |
| `clubs` | grown-up clubs and inns that fit the town's era | `grown-up` |
| `kink` | agreed limits, safewords, check-ins and aftercare | `grown-up` |
| `toys` | a sex shop, and toys that grown-ups want and use by their nature | `grown-up` |
| `public` | evenings that need not be private: children kept far; a grown-up who catches them may look away, tell people, or call the law | `grown-up` |
| `brawler` | street fights by their own rules, for you and the townsfolk alike; a weaker law that can be shaken off | nothing |

Consent holds throughout, in every pack: adults only, and anyone can stop.

## Setting one up

1. **Put the pack in your mods folder.** The `mods` folder sits beside the game: next to `sloptown` (or `sloptown.exe`) in a download, or at the top of the source folder. Copy the pack's whole folder into it, so you have, say, `mods/grown-up/manifest.json`. A pack that needs `grown-up` needs that folder there too.
   - From the source folder on Linux or macOS you can link the packs in instead of copying them, so they stay up to date:
     ```
     mkdir -p mods
     ln -s ../adult/grown-up mods/grown-up
     ln -s ../adult/expletives mods/expletives
     ```
2. **Start a new game and tick the pack** on the new-game screen. The first time you tick an adult pack, the game asks **"This is for adults. Are you 18 or over?"** Answer yes, and it remembers on this computer, so it won't ask again. Answer no, and the pack stays off.
3. **Or from the command line:** start a new game with `-mod grown-up` (repeat `-mod` to stack packs; `sloptown mods` lists what it can find). The game asks the same question first.

To check that a pack is sound: `go run ./cmd/packcheck mods/grown-up` from the source folder.

## A save that uses one

A save remembers which adult packs it used. Opened on another computer, the game asks the 18-or-over question again before it loads.

## Where yes is remembered

In your settings folder: `~/.config/sloptown/adult-confirmed` on Linux, `~/Library/Application Support/sloptown/adult-confirmed` on macOS, `%AppData%\sloptown\adult-confirmed` on Windows. Delete that file to be asked again.

## On a game store (planned)

Once the game is on a store, each adult pack will be a separate add-on behind the store's own age check. For a player the store has already age-checked, it's one click: the store puts the pack in the mods folder, once per device. Copying folders by hand, as above, stays the way for packs from anywhere else ([mods plan](../docs/plans/mods.md)).

## In multiplayer (planned)

Servers that allow adult packs form their own group: an 18+ character never joins a server without them, and nothing goes from one to the other.
