-- Games that already exist were between two people, which is the default.
ALTER TABLE games
    ADD COLUMN mode         text NOT NULL DEFAULT 'human' CHECK (mode IN ('human', 'computer')),
    ADD COLUMN difficulty   text CHECK (difficulty IN ('easy', 'medium', 'hard')),
    ADD COLUMN human_player text CHECK (human_player IN ('red', 'yellow')),
    ADD CHECK ((mode = 'computer') = (difficulty IS NOT NULL)),
    ADD CHECK ((mode = 'computer') = (human_player IS NOT NULL));
