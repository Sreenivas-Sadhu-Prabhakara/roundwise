-- Initial schema.
--
-- Shape rules this file obeys, and every later migration must too:
--   * all column definitions precede all table-level constraints (a table-level
--     constraint followed by a column definition is a parse error, which would
--     abort the rest of the script and make every later constraint test pass
--     vacuously);
--   * every table carries profile_id, and every tenant-scoped foreign key is
--     COMPOSITE. A single-column REFERENCES parent(id) does not enforce
--     tenancy;
--   * every reference-seeded table carries the provenance column verbatim and a
--     natural UNIQUE key that seed files can target;
--   * no BEGIN/COMMIT: the runner owns the transaction.
--
-- Three things SQLite makes the author decide, which a server database decides
-- for you:
--
--   * There is no BIGSERIAL. Every id here is `id INTEGER NOT NULL` with
--     `PRIMARY KEY (id)`, which makes the column an alias for the table's rowid:
--     insert without it (or with NULL) and SQLite assigns the next integer.
--     AUTOINCREMENT is deliberately NOT used. Its only effect is to stop a
--     deleted row's id being reused, and it costs a write to sqlite_sequence on
--     every insert. Nothing in this app deletes a row: a catalogue entry is
--     retired with active = 0 and a saved run is kept.
--   * There is no DATE and no TIMESTAMPTZ. A date is TEXT in strict YYYY-MM-DD
--     and a timestamp is TEXT in ISO-8601 UTC to the second. Both shapes are
--     checked with GLOB, never with LIKE: `_` is a LIKE wildcard but an ordinary
--     character to GLOB, so the familiar `'____-__-__'` form silently matches
--     nothing and the column ends up with no check at all. A GLOB check is only
--     a shape check either way, so the semantic rule (a month is 01 to 12, a
--     day is inside that month) is domain.NewDate's, where it can be answered
--     with a 400 instead of a 500.
--   * There is no BOOLEAN. A flag is INTEGER constrained to (0, 1), which is
--     what Go's database/sql binds a bool as and scans a bool back from.
--
-- One thing this schema deliberately does NOT do: store a money figure as an
-- integer count of the smallest unit of a currency. Which unit a counterparty
-- settles in is the very thing this app is trying to work out from their
-- figures, so fixing one here would be assuming the answer. Every amount is
-- carried as an integer count of MILLIONTHS of one accounting unit, which is
-- finer than any candidate quantum in the catalogue and is still an integer.
-- Nothing anywhere in this app is a float.

CREATE TABLE IF NOT EXISTS profiles (
    id          INTEGER NOT NULL,
    name        TEXT    NOT NULL,
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (name),
    CHECK (length(name) BETWEEN 1 AND 60),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The FK target for everything else must exist before anything else. This is
-- the only row any migration is allowed to insert; all other data comes from
-- db/seed/.
--
-- There is no sequence to fast-forward afterwards: an INTEGER PRIMARY KEY takes
-- its next value from max(rowid), so an explicit id = 1 needs no setval.
INSERT INTO profiles (id, name) VALUES (1, 'default')
ON CONFLICT (id) DO NOTHING;

-- The policy catalogue: one row per value of one dimension of the policy space.
--
-- This table IS the search space. The replay enumerates the cross product of the
-- active rows of the five dimensions and nothing else, so retiring a rounding
-- mode here makes every later run stop considering it -- which is how somebody
-- who knows their counterparty never rounds toward zero narrows the answer
-- without a new version of this program. The report says how large the space it
-- searched was and whether that is smaller than the shipped one, because an
-- answer found in a narrowed space is an answer conditional on the narrowing.
--
-- Reference-seeded, so it carries `source`. A row somebody has edited or retired
-- is theirs: the next version's reference seed updates the rows that are still
-- 'seed' and never touches the rest.
--
-- dimension is one of the five axes. It is part of the natural key rather than a
-- constrained column, because the pair (dimension, code) is what a seed
-- statement and a later version both name a row by.
CREATE TABLE IF NOT EXISTS policy_dimension_value (
    id          INTEGER NOT NULL,
    profile_id  INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    dimension   TEXT    NOT NULL,
    code        TEXT    NOT NULL,
    label       TEXT    NOT NULL,
    ordinal     INTEGER NOT NULL,
    definition  TEXT    NOT NULL,
    active      INTEGER NOT NULL DEFAULT 1,
    source      TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, dimension, code),
    CHECK (active IN (0, 1)),
    CHECK (length(dimension) BETWEEN 1 AND 32),
    CHECK (length(code) BETWEEN 1 AND 40),
    CHECK (length(label) BETWEEN 1 AND 120),
    CHECK (length(definition) BETWEEN 1 AND 700),
    CHECK (ordinal >= 0),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The rule book: one row per thing a report is allowed to say.
--
-- The replay in backend/domain can notice a great many things about a set of
-- figures, but it reports only what this table carries an active rule for. A
-- rule retired here stops the findings it explained on the very next run, and
-- re-grading a rule changes how every later report is sorted and counted.
--
-- Every row carries `leaves_open`: what a finding of this kind does NOT settle.
-- It is not decoration. The single largest way a tool like this misleads is by
-- sounding like it has answered a question it has only narrowed, so the sentence
-- that says what is still open travels with the finding into the saved report
-- and into the command line's output.
--
-- tier is the four-way severity axis:
--   1  no policy in the catalogue reproduces the figures at all
--   2  a row of the file could not be read, so it took no part in the answer
--   3  the figures do not determine the policy: more than one survives
--   4  settled, and the report says why
--
-- The scale runs from most serious to least, so the worst thing in a report is
-- the lowest number in it.
--
-- The column is CHECKed only for tier >= 1, not for tier <= 4, on purpose. The
-- upper bound is a semantic rule about a scale this app defines, and a semantic
-- rule belongs in backend/domain where it can be answered with a message naming
-- the field. A column CHECK would answer it with a driver error instead.
CREATE TABLE IF NOT EXISTS replay_rule (
    id           INTEGER NOT NULL,
    profile_id   INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    code         TEXT    NOT NULL,
    title        TEXT    NOT NULL,
    tier         INTEGER NOT NULL,
    explanation  TEXT    NOT NULL,
    leaves_open  TEXT    NOT NULL,
    active       INTEGER NOT NULL DEFAULT 1,
    source       TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, code),
    CHECK (active IN (0, 1)),
    CHECK (length(code) BETWEEN 1 AND 64),
    CHECK (length(title) BETWEEN 1 AND 200),
    CHECK (tier >= 1),
    CHECK (length(explanation) BETWEEN 1 AND 900),
    CHECK (length(leaves_open) BETWEEN 1 AND 600),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The replay's operational settings, one row per named setting.
--
-- None of these is drawn from anywhere and none is presented as if it were. They
-- are round numbers picked so that a report stays readable and so that the
-- report does not speak with more confidence than the number of figures behind
-- it warrants. The interface labels every one of them an editable default with
-- no source. Reference-seeded, so they carry provenance too.
CREATE TABLE IF NOT EXISTS replay_setting (
    id           INTEGER NOT NULL,
    profile_id   INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    setting_key  TEXT    NOT NULL,
    label        TEXT    NOT NULL,
    unit         TEXT    NOT NULL,
    value_int    INTEGER NOT NULL,
    source       TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, setting_key),
    CHECK (length(setting_key) BETWEEN 1 AND 64),
    CHECK (length(label) BETWEEN 1 AND 120),
    CHECK (length(unit) BETWEEN 1 AND 24),
    CHECK (value_int >= 1),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- A saved run: the file that was replayed, kept verbatim, and the counts the run
-- produced. The file is kept because a report without the bytes it was made from
-- cannot be re-derived, and a figure nobody can re-derive is a figure that has to
-- be taken on trust.
CREATE TABLE IF NOT EXISTS replay_run (
    id             INTEGER NOT NULL,
    profile_id     INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    reference      TEXT    NOT NULL,
    title          TEXT    NOT NULL,
    filename       TEXT    NOT NULL,
    run_date       TEXT    NOT NULL,
    source_text    TEXT    NOT NULL,
    row_count      INTEGER NOT NULL,
    finding_count  INTEGER NOT NULL,
    source         TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at     TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at     TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, reference),
    CHECK (length(reference) BETWEEN 1 AND 40),
    CHECK (length(title) BETWEEN 1 AND 120),
    CHECK (length(filename) BETWEEN 1 AND 200),
    CHECK (length(source_text) BETWEEN 1 AND 2000000),
    CHECK (row_count >= 0),
    CHECK (finding_count >= 0),
    -- A date is TEXT here, so the column can only check the shape. GLOB, not
    -- LIKE: `_` is not a wildcard to GLOB. Comparing two dates in this form as
    -- text is correct because a fixed-width ISO date sorts in calendar order.
    CHECK (run_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- One finding of one saved run.
--
-- The rule's wording, tier, explanation and the sentence about what it leaves
-- open are copied in rather than joined at read time, so a saved report keeps
-- the words it was produced under. Editing a rule changes what the NEXT report
-- says, never what an old one said. rule_code still points at the rule book,
-- because the report has to be able to say which rule it is and follow that rule
-- if it is renamed.
CREATE TABLE IF NOT EXISTS replay_finding (
    id            INTEGER NOT NULL,
    profile_id    INTEGER NOT NULL,
    run_id        INTEGER NOT NULL,
    finding_no    INTEGER NOT NULL,
    rule_code     TEXT    NOT NULL,
    row_no        INTEGER NOT NULL,
    doc_ref       TEXT    NOT NULL DEFAULT '',
    line_label    TEXT    NOT NULL DEFAULT '',
    field         TEXT    NOT NULL DEFAULT '',
    tier          INTEGER NOT NULL,
    excerpt       TEXT    NOT NULL DEFAULT '',
    detail        TEXT    NOT NULL DEFAULT '',
    rule_title    TEXT    NOT NULL DEFAULT '',
    explanation   TEXT    NOT NULL DEFAULT '',
    leaves_open   TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, run_id, finding_no),
    FOREIGN KEY (profile_id, run_id) REFERENCES replay_run (profile_id, id) ON DELETE CASCADE,
    -- ON UPDATE CASCADE because rule_code points at a NAME, not at a surrogate
    -- id, and a name is the thing a later version renames. Without it, a v2 that
    -- renames a shipped rule code aborts its migration on every install that has
    -- saved a report mentioning that rule, and the server then refuses to start
    -- for good. ON DELETE stays RESTRICT: a rule a saved report was produced
    -- under is retired with active = 0, never removed underneath it.
    FOREIGN KEY (profile_id, rule_code) REFERENCES replay_rule (profile_id, code)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    CHECK (finding_no >= 1),
    CHECK (row_no >= 0),
    CHECK (tier >= 0),
    CHECK (length(rule_code) BETWEEN 1 AND 64),
    CHECK (length(doc_ref) <= 60),
    CHECK (length(line_label) <= 20),
    CHECK (length(field) <= 40),
    CHECK (length(excerpt) <= 2000),
    CHECK (length(detail) <= 900),
    CHECK (length(rule_title) <= 200),
    CHECK (length(explanation) <= 900),
    CHECK (length(leaves_open) <= 600),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

CREATE INDEX IF NOT EXISTS replay_run_profile_date_idx ON replay_run (profile_id, run_date DESC, id DESC);
CREATE INDEX IF NOT EXISTS replay_finding_rule_idx ON replay_finding (profile_id, rule_code);
CREATE INDEX IF NOT EXISTS policy_dimension_value_idx ON policy_dimension_value (profile_id, dimension, ordinal);
