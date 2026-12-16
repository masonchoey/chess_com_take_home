# Decisions and trade-offs

**The server decides everything.** The browser sends a column. The server works
out whose turn it is, where the disc lands and who has won. The browser only
predicts the landing spot for the hover preview. The cost is a round trip for
every move.

**Moves are stored, not the board.** A game is its ordered list of columns, and
the board is rebuilt by replaying them. With at most 42 moves this is cheap, and
a saved board can never disagree with its history. `status` and `winner` are
also stored, in the same transaction, so games can be queried without a replay.

**Every move says which position it was made from.** The client sends
`expectedMoveCount`. The server locks the game and rejects the move if the count
differs. This covers double clicks, a second tab, and retrying a move whose
reply was lost. There is a test for each of the last two, and one that sends
eight moves at once.

**The win check starts from the last disc.** Only the last disc can complete a
line, so the check walks outward from it in four directions. The tests compare
it with a separate brute-force scan of all 69 lines over 5,000 random games.

**The computer searches with minimax and alpha-beta pruning.** Easy looks 1
move ahead, Medium 4 and Hard 9. Easy started at 2, which proved too strong when
played by a person. The search deepens one move at a time and has a one second
limit, so a slow machine gets the best move found so far instead of an error. In normal use the limit is never reached: in the benchmark on an Apple M3,
Hard averaged 9 ms a move and took 74 ms at worst.

**Easy and Medium overlook threats on purpose.** Looking less far ahead was not
enough to make Easy feel easy, because it still blocked every three in a row.
Easy now misses 1 threat in 3 and Medium 1 in 25. When one is missed, the computer
plays its best-looking move elsewhere, using a one-move search, since a deeper one
would see the threat again. It never misses its own win, and Hard misses nothing.

**The score is kept up to date, not recounted.** The search tracks how many discs
each side has in each of the 69 possible lines. Playing or undoing a disc updates
only the lines through it. In a prototype this made a 9-move search about 15
times faster than rescanning the board, and chose the same moves. The cost is a
second, private form of the board inside the bot, which the tests check against a
full recount.

**Pruning is tested against plain minimax.** A wrong cut-off would not crash. It
would only make the computer play slightly worse, which is hard to notice. So the
tests check that both find the same score and the same best moves.

**The computer moves in its own request.** The person's disc is saved and shown
first, then the client asks for a reply. The same request covers the computer
moving first, and a refresh or a lost reply while it is thinking. The cost is one
more round trip. The server still chooses the move, and neither side can take the
other's turn.

**Few dependencies.** The API uses Go's own router and one library, the
PostgreSQL driver. Migrations are a short function that runs SQL files at
startup under a lock, so two replicas can start together. A larger project
should use a migration tool.

**Anyone with a game's link can play it.** That suits a shared screen. Online
play would need player identity.

**The database password is in the repository.** It is for local use only. A real
deployment would use a managed secret and a managed database.

## Left out

- **Online play:** needs identity, invites, live updates and reconnects, which
  would have taken time from the core game.
- **Accounts, ratings and chat:** not needed to play.
- **Ingress, TLS, autoscaling and Helm:** little value for a local project.

## Next, with more time

1. Undo, and stepping back through a finished game. The stored moves already
   support both.
2. A stronger Hard. There is plenty of time left in the one second limit for a
   deeper search, and remembering positions already seen would stretch it further.
3. Online play by sharing a link, with a token for each player.
4. Continuous integration running both test suites.
5. Rate limits on the computer's moves, the one request that uses real CPU time.
