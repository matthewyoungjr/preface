-- status is what the library shows. The reader can change it, so it does not follow from the saved position.
ALTER TABLE books ADD COLUMN status TEXT NOT NULL DEFAULT 'unread' CHECK (status IN ('unread', 'reading', 'finished'));
UPDATE books SET status = 'reading' WHERE id IN (SELECT book_id FROM positions);

CREATE TABLE collections (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK (name != ''),
    created_at TEXT NOT NULL
);

CREATE TABLE collection_books (
    collection_id TEXT NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    book_id       TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    PRIMARY KEY (collection_id, book_id)
);

CREATE INDEX collection_books_book_id_idx ON collection_books (book_id);

ALTER TABLE settings ADD COLUMN library_view TEXT NOT NULL DEFAULT 'covers' CHECK (library_view IN ('covers', 'list'));
ALTER TABLE settings ADD COLUMN library_sort TEXT NOT NULL DEFAULT 'lastRead'
    CHECK (library_sort IN ('title', 'author', 'collection', 'progress', 'lastRead'));
ALTER TABLE settings ADD COLUMN library_descending INTEGER NOT NULL DEFAULT 1 CHECK (library_descending IN (0, 1));
