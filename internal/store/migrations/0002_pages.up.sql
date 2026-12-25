CREATE TABLE pages (
    book_id TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    number  INTEGER NOT NULL,
    width   REAL NOT NULL,
    height  REAL NOT NULL,
    PRIMARY KEY (book_id, number)
);

-- A block without text now counts as one character. Without this, a book of page images would have no length.
UPDATE sections SET char_count = (
    SELECT coalesce(sum(max(length(text), 1)), 0) FROM blocks WHERE section_id = sections.id AND kind != 'note'
);
UPDATE books SET char_count = (SELECT coalesce(sum(char_count), 0) FROM sections WHERE book_id = books.id);
