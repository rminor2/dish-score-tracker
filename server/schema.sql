-- Production schema for dish-score-tracker (PostgreSQL).
-- The in-memory Store used for local runs mirrors these tables.

CREATE TABLE IF NOT EXISTS players (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per resolved shot attempt. points is 3 for a make, 0 for a miss.
CREATE TABLE IF NOT EXISTS shots (
    id          BIGSERIAL PRIMARY KEY,
    player_id   BIGINT      NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    points      SMALLINT    NOT NULL CHECK (points IN (0, 3)),
    taken_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_shots_player_id ON shots(player_id);

-- Live leaderboard: points, makes, attempts, and shooting % per player.
CREATE VIEW leaderboard AS
SELECT
    p.id,
    p.name,
    COUNT(s.id)                                        AS attempts,
    COUNT(s.id) FILTER (WHERE s.points > 0)            AS makes,
    COALESCE(SUM(s.points), 0)                         AS points,
    COALESCE(
        ROUND(
            100.0 * COUNT(s.id) FILTER (WHERE s.points > 0)
            / NULLIF(COUNT(s.id), 0)
        ), 0)                                          AS pct
FROM players p
LEFT JOIN shots s ON s.player_id = p.id
GROUP BY p.id, p.name
ORDER BY points DESC, makes DESC;
