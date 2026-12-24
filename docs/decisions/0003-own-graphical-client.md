# Build our own thin graphical client

Accepted 1 December 2026 by the owner. The graphical client will be a thin client of our own. It draws the observations the Go simulation already produces and sends the proposals it already accepts. We won't adopt an existing game's engine as our frontend, and we won't port code or assets from one.

## What we considered

We looked at using an existing open-source tile-based game as the graphical frontend. It would run as a modified client connected to the Go simulation by a command and event protocol, or we would port its movement, pathfinding, map generation, object handling, inventory and rendering. We rejected both:
- **Licence.** That game's code and content were under an older share-alike licence that its publisher lists as compatible with no non-Creative-Commons licence, including the GPL our code uses. Copying or translating its code or data into Slop Town isn't clearly allowed.
- **Two simulations.** It is one large program that owns its own map, creatures, items, time and randomness, and its renderer is built into it. As our frontend it would either be cut down to a renderer, a very large extraction, or run a second simulation beside ours. A second simulation breaks the rule that the Go simulation owns the world, and it breaks deterministic replay.
- **What comes with it.** Its survival, combat and character behaviour are in its core code, not its data, so we couldn't leave them behind.
- **Upkeep.** Its project doesn't accept AI-written contributions, so our changes could never go upstream. We would maintain a permanent fork of a very large codebase.

## What we do instead

- **The client.** It is a separate component under the existing [contract](0002-simulation-contracts.md):
  - it sends versioned proposals and draws the observation each one returns for one character, which already carries the visible grid;
  - it holds no world state, hidden numbers or private knowledge;
  - it can be a Go 2D program or a web page, as Phase 9 decides.
- **Ideas we write ourselves.** Nothing is copied, and we keep only these ideas:
  - map layouts as rows of characters with a key to terrain and furniture, as `workplace-workroom.layout` already does, for procedural buildings;
  - tilesets as a small configuration file and image sheets assembled from parts, for the grid client;
  - weight and volume, containers within containers, and shortest-path walking, which build on the weight, containers and routing we already have.
- **Art.** Free art packs, not our own drawing, as amended below.

## Consequences

The Phase 9 client is our own work, but small. It draws a grid and sends commands. Replay, hidden stats, the developer tools and the terminal stay as they are, because the client is one more caller of the same contract.

## Amended 2 December 2026: free art packs

The owner doesn't want us drawing the graphics, since free tile art for grid games already exists. So the client uses free art packs, under licences that fit alongside our GPL code:
- **CC0 packs, first.** Kenney's packs (the 1-Bit Pack and the roguelike packs) are public domain dedications, with no conditions. We credit them anyway, as a courtesy.
- **CC-BY packs.** DawnLike is free to use as long as we credit its artist.
- **Reference only, never copied.** The share-alike tilesets of the open-source game above (mostly CC-BY-SA) stay out. We may look at them for ideas, such as which things deserve a tile and how a sheet is laid out, as with its code.

How they come in:
- **Kept apart.** Art lives in its own folder, one subfolder per pack, each with the pack's licence file and where and when it was downloaded. It's never mixed into our code.
- **Credited.** A credits file names every pack, its artist and its licence, and the client shows it.
- **Checked on download.** Each pack's licence is read on the day it is downloaded, since a site can change it, and recorded with the pack. Anything not CC0 or CC-BY is asked about first.
- **Swappable.** The client maps the observation's symbols to tiles through a small tileset file, so a pack can be replaced without touching the client.

Nothing is downloaded until the client is built in Phase 9.

**Update, 24 December 2026:** the open tile pack was downloaded and is in use ([tile view](../plans/tile-view.md)), and the phases were replaced by the numbered steps in [the roadmap](../plans/roadmap.md).
