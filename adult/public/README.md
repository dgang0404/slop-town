# Public evenings

An adults-only pack. It needs the grown-up pack. Two grown-ups may stay together even when other grown-ups are nearby. A child is kept far: if a child comes within earshot, or close enough to be on the screen, the two stop. They don't feel comfortable. Nobody is told why, and nothing of it is shown to the child. The same holds for enjoying the show.

When a grown-up catches them, their nature decides among looking away, telling people, and calling the law. A first offence is a small fine, later ones a medium fine, and after several, community service as well. After six, a night desk and an officer on the beat can both take the call.

The lines a player reads are slotted: `public-uneasy`, `public-look`, `public-tell`, `public-call` and `show-child`, from the lists `pb_uneasy`, `pb_look`, `pb_tell`, `pb_call` and `pb_show`. `public-fine` and `public-service` stay plain, with the fine filled in. They were read filled.

Check it with `go run ./cmd/packcheck` from the game folder, with the grown-up pack beside it in `mods/`.
