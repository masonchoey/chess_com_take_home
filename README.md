# Connect 4

Connect 4 in the browser, for two players sharing a screen or one player against
the computer.

![A game in progress](docs/screenshot.png)

## Run it

You need Docker.

```
docker compose up --build
```

Open http://localhost:8080. If that port is taken, use
`PORT=9000 docker compose up --build`.

Games are saved in PostgreSQL, so they survive a refresh or a restart.
`docker compose down` stops everything and keeps saved games; add `-v` to delete
them.

### On Kubernetes

You also need [kind](https://kind.sigs.k8s.io) and `kubectl`.

```
make k8s-up      # creates a local cluster, builds, deploys
make k8s-down    # deletes the cluster
```

Open http://localhost:8081.

## Tests

```
make test    # rules, computer player and API, against a throwaway PostgreSQL
make e2e     # browser tests against the full stack
make bench   # time per move for each difficulty
```

All three need only Docker.

## How it fits together

```
Browser (Vue) ──> web (nginx: static files, proxies /api) ──> api (Go) ──> PostgreSQL
```

| Path | What it does |
|---|---|
| `api/internal/game` | The rules. No HTTP, SQL or clock |
| `api/internal/bot` | The computer player. Depends only on the rules |
| `api/internal/store` | Saves moves and applies them one at a time |
| `api/internal/httpapi` | JSON over HTTP |
| `web/` | Vue app. Draws what the server returns |
| `k8s/` | Kubernetes manifests |

The main choices and their costs are in [docs/DECISIONS.md](docs/DECISIONS.md).

## API

| Request | Body | Purpose |
|---|---|---|
| `POST /api/games` | `{}` for two players, or the settings below | Start a game |
| `GET /api/games/{id}` | | Load a game |
| `POST /api/games/{id}/moves` | `{"column": 3, "expectedMoveCount": 6}` | Play a disc |
| `POST /api/games/{id}/computer-move` | `{"expectedMoveCount": 7}` | Ask the computer to move |

To play the computer, start with
`{"mode": "computer", "difficulty": "hard", "humanPlayer": "yellow"}`. Red always
moves first.

Each returns the whole game. Columns run from 0 to 6, and row 0 is the bottom.
Errors look like `{"error": {"code": "COLUMN_FULL", "message": "..."}}`.

## Frontend development

With the stack running, `cd web && npm install && npm run dev` serves the
frontend with hot reload and uses the API from the running containers.
