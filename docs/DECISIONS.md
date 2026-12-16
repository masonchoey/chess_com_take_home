# Decisions and trade-offs

## Main decisions

- **The server decides everything.** The browser sends a column. The server
  works out whose turn it is, where the disc lands and who has won. The cost is
  a round trip per move.
- **Moves are stored, not the board.** A game is its ordered list of columns,
  and the board is rebuilt by replaying them (42 moves at most), so a saved
  board can never disagree with its history.
- **Every move says which position it was made from.** The client sends
  `expectedMoveCount` and the server rejects the move under a row lock if it
  differs. This covers double clicks, a second tab and retries. Tests cover
  eight simultaneous moves.
- **The computer uses minimax with alpha-beta pruning.** Easy looks 1 move
  ahead, Medium 4, Hard 9, with a one second limit. Hard averaged 9 ms a move
  and 74 ms at worst.
- **Easy and Medium overlook threats on purpose.** Searching less deeply still
  blocked every three in a row, so Easy misses 1 threat in 3 and Medium 1 in 25.
  Neither ever misses its own win. This is a product choice: the levels should
  feel different to a person.
- **The computer moves in its own request.** The person's disc is saved and
  shown first, then the client asks for a reply. The cost is one more round trip.
- **The board is built for the player.** The whole column is clickable, hovering
  previews the landing spot, and the keyboard works. I found a hover and cursor
  bug by playing, not by tests.

## Smaller decisions

- The win check starts from the last disc. It is tested against a brute-force
  scan of all 69 lines over 5,000 random games.
- The search updates its line counts as discs are played instead of recounting,
  which made a 9-move search about 15 times faster with identical moves.
- Pruning is tested against plain minimax, since a wrong cut-off would only
  make the computer play slightly worse.
- Go's standard router and one dependency (the PostgreSQL driver). Migrations
  run at startup under a lock.
- Pods keep serving briefly before they stop, so moves during a rollout don't
  fail with a 502.
- Anyone with a game's link can play, and the database password is in the repo.
  Both suit a local project and not a real deployment.

## How I used AI

- I asked for a plan first and chose Go and Vue myself.
- It added a computer opponent I hadn't asked for. I caught it, had the code
  removed, and only approved building it after reviewing a full plan.
- Playing the game found what tests missed: the hover bug, and Easy being too
  strong, which led to lower depths and the deliberate misses.
- It started searching for the deepest depth under one second. I had it time
  depths 3, 6 and 9 instead, then modified to fit the gameplay better.

## Known issue and left out

- Left out: online play, accounts and chat, ingress, TLS and Helm.
- Next: undo and replay, online play by link, CI, rate limits on computer moves.