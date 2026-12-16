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

**Few dependencies.** The API uses Go's own router and one library, the
PostgreSQL driver. Migrations are a short function that runs SQL files at
startup under a lock, so two replicas can start together. A larger project
should use a migration tool.

**Anyone with a game's link can play it.** That suits a shared screen. Online
play would need player identity.

**The database password is in the repository.** It is for local use only. A real
deployment would use a managed secret and a managed database.

## Left out

- **A computer opponent:** planned as its own piece of work, after the two-player
  game.
- **Online play:** needs identity, invites, live updates and reconnects, which
  would have taken time from the core game.
- **Accounts, ratings and chat:** not needed to play.
- **Ingress, TLS, autoscaling and Helm:** little value for a local project.

## Next, with more time

1. Undo, and stepping back through a finished game. The stored moves already
   support both.
2. A minimax computer opponent. The rules package is separate from HTTP and SQL,
   so a search can call it directly.
3. Online play by sharing a link, with a token for each player.
4. Continuous integration running both test suites.
