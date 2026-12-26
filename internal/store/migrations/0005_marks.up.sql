-- A highlight stays when its book is removed, so it keeps the title and the author.
CREATE TABLE highlights (
    id            TEXT PRIMARY KEY,
    book_id       TEXT REFERENCES books (id) ON DELETE SET NULL,
    book_title    TEXT NOT NULL,
    book_author   TEXT NOT NULL DEFAULT '',
    section_title TEXT NOT NULL DEFAULT '',
    section_id    TEXT NOT NULL,
    start_block   INTEGER NOT NULL,
    start_offset  INTEGER NOT NULL,
    end_block     INTEGER NOT NULL,
    end_offset    INTEGER NOT NULL,
    quote         TEXT NOT NULL,
    color         TEXT NOT NULL CHECK (color IN ('blue', 'amber', 'rose')),
    note          TEXT NOT NULL DEFAULT '',
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);

CREATE INDEX highlights_book_id_idx ON highlights (book_id);

CREATE TABLE bookmarks (
    id            TEXT PRIMARY KEY,
    book_id       TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    section_id    TEXT NOT NULL,
    block_ordinal INTEGER NOT NULL,
    char_offset   INTEGER NOT NULL,
    quote         TEXT NOT NULL,
    created_at    TEXT NOT NULL
);
