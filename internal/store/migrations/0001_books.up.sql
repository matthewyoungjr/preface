CREATE TABLE books (
    id            TEXT PRIMARY KEY,
    sha256        TEXT NOT NULL UNIQUE,
    title         TEXT NOT NULL,
    author        TEXT NOT NULL DEFAULT '',
    language      TEXT NOT NULL DEFAULT '',
    source_format TEXT NOT NULL CHECK (source_format IN ('epub', 'pdf')),
    source_path   TEXT NOT NULL,
    cover_path    TEXT NOT NULL DEFAULT '',
    converter     INTEGER NOT NULL,
    char_count    INTEGER NOT NULL DEFAULT 0,
    added_at      TEXT NOT NULL,
    opened_at     TEXT
);

CREATE TABLE sections (
    id         TEXT PRIMARY KEY,
    book_id    TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    ordinal    INTEGER NOT NULL,
    title      TEXT NOT NULL DEFAULT '',
    char_count INTEGER NOT NULL,
    UNIQUE (book_id, ordinal)
);

CREATE TABLE blocks (
    section_id TEXT NOT NULL REFERENCES sections (id) ON DELETE CASCADE,
    ordinal    INTEGER NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('heading', 'text', 'code', 'image', 'table', 'note')),
    html       TEXT NOT NULL,
    text       TEXT NOT NULL,
    language   TEXT NOT NULL DEFAULT '',
    note_key   TEXT NOT NULL DEFAULT '',
    page       INTEGER,
    PRIMARY KEY (section_id, ordinal)
);

CREATE TABLE toc_entries (
    book_id       TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    ordinal       INTEGER NOT NULL,
    depth         INTEGER NOT NULL DEFAULT 0,
    title         TEXT NOT NULL,
    section_id    TEXT NOT NULL REFERENCES sections (id) ON DELETE CASCADE,
    block_ordinal INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (book_id, ordinal)
);

CREATE TABLE positions (
    book_id       TEXT PRIMARY KEY REFERENCES books (id) ON DELETE CASCADE,
    section_id    TEXT NOT NULL REFERENCES sections (id) ON DELETE CASCADE,
    block_ordinal INTEGER NOT NULL,
    char_offset   INTEGER NOT NULL,
    quote         TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);
