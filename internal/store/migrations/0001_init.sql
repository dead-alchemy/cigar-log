-- A cigar is a name plus a size, because the same blend can smoke differently
-- in another size. size is '' when it isn't known.
CREATE TABLE cigars (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL COLLATE NOCASE CHECK (name <> ''),
    size       TEXT NOT NULL DEFAULT '' COLLATE NOCASE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE (name, size)
) STRICT;

-- One row each time you smoke a cigar.
CREATE TABLE smokes (
    id              INTEGER PRIMARY KEY,
    cigar_id        INTEGER NOT NULL REFERENCES cigars (id),
    smoked_on       TEXT NOT NULL, -- YYYY-MM-DD, so text order is date order
    rating          INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    notes           TEXT NOT NULL DEFAULT '',
    would_buy_again INTEGER NOT NULL DEFAULT 0 CHECK (would_buy_again IN (0, 1)),
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;

CREATE INDEX smokes_cigar_id ON smokes (cigar_id, smoked_on);
CREATE INDEX smokes_smoked_on ON smokes (smoked_on);
