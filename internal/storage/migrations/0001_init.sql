-- Skill Map nodes: one per topic cluster (Arrays & Hashing, Two Pointers, ...).
-- Position is roadmap order, used by the Timeframe Planner and the assisted
-- selector; seeded by the seed script from a canonical order list, with any
-- unrecognized topic appended alphabetically at the end.
CREATE TABLE IF NOT EXISTS skill_nodes (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    name     TEXT NOT NULL UNIQUE,
    position INTEGER NOT NULL
);

-- Problems keep the id assigned by the source data (see
-- notes/DailyDSA/data/problem_statements.json) so reseeding is idempotent
-- and attempts/badges referencing a problem_id never dangle.
CREATE TABLE IF NOT EXISTS problems (
    id               INTEGER PRIMARY KEY,
    node_id          INTEGER NOT NULL REFERENCES skill_nodes(id),
    topic            TEXT NOT NULL,
    title            TEXT NOT NULL,
    slug             TEXT NOT NULL,
    difficulty       TEXT NOT NULL CHECK (difficulty IN ('Easy','Medium','Hard')),
    tier             TEXT NOT NULL CHECK (tier IN ('B75','150','250','All')),
    leetcode_url     TEXT NOT NULL,
    status           TEXT NOT NULL CHECK (status IN ('ok','failed')),
    statement_md     TEXT NOT NULL DEFAULT '',
    note             TEXT NOT NULL DEFAULT '',
    created_at       DATETIME NOT NULL,
    updated_at       DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_problems_topic      ON problems(topic);
CREATE INDEX IF NOT EXISTS idx_problems_tier       ON problems(tier);
CREATE INDEX IF NOT EXISTS idx_problems_difficulty ON problems(difficulty);

CREATE TABLE IF NOT EXISTS sessions (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    mode           TEXT NOT NULL,
    started_at     DATETIME NOT NULL,
    ended_at       DATETIME,
    planned_minutes INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS attempts (
    id                     INTEGER PRIMARY KEY AUTOINCREMENT,
    problem_id             INTEGER NOT NULL REFERENCES problems(id),
    session_id             INTEGER REFERENCES sessions(id),
    mode                   TEXT NOT NULL,
    language               TEXT NOT NULL,
    code                   TEXT NOT NULL DEFAULT '',
    started_at             DATETIME NOT NULL,
    finished_at            DATETIME,
    duration_seconds       INTEGER NOT NULL DEFAULT 0,
    passed                 BOOLEAN NOT NULL DEFAULT 0,
    clean_solve            BOOLEAN NOT NULL DEFAULT 0,
    complexity_time_class  TEXT NOT NULL DEFAULT 'unknown',
    complexity_space_class TEXT NOT NULL DEFAULT 'unknown',
    complexity_confidence  REAL NOT NULL DEFAULT 0,
    created_at             DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_attempts_problem ON attempts(problem_id);
CREATE INDEX IF NOT EXISTS idx_attempts_mode    ON attempts(mode);

CREATE TABLE IF NOT EXISTS hint_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    attempt_id  INTEGER NOT NULL REFERENCES attempts(id),
    level       INTEGER NOT NULL CHECK (level BETWEEN 1 AND 4),
    prompt      TEXT NOT NULL DEFAULT '',
    response    TEXT NOT NULL DEFAULT '',
    created_at  DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hint_events_attempt ON hint_events(attempt_id);

CREATE TABLE IF NOT EXISTS test_case_results (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    attempt_id   INTEGER NOT NULL REFERENCES attempts(id),
    test_index   INTEGER NOT NULL,
    input        TEXT NOT NULL,
    expected     TEXT NOT NULL,
    actual       TEXT NOT NULL DEFAULT '',
    passed       BOOLEAN NOT NULL DEFAULT 0,
    duration_ms  REAL NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_test_case_results_attempt ON test_case_results(attempt_id);

CREATE TABLE IF NOT EXISTS badges (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    key         TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    earned_at   DATETIME
);

-- Small local key/value store for app state that isn't its own aggregate
-- (last-served problem, streak counters, ...). BYOK provider config stays
-- in a local file, not here.
CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
