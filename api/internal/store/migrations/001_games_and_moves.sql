CREATE TABLE games (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    status     text NOT NULL DEFAULT 'in_progress'
               CHECK (status IN ('in_progress', 'won', 'draw')),
    winner     text CHECK (winner IN ('red', 'yellow')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'won') = (winner IS NOT NULL))
);

-- The ordered moves are the source of truth. Boards are rebuilt from them.
CREATE TABLE moves (
    game_id    uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    ply        smallint NOT NULL CHECK (ply BETWEEN 1 AND 42),
    col        smallint NOT NULL CHECK (col BETWEEN 0 AND 6),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (game_id, ply)
);
