DROP TABLE blocks_fts;

CREATE VIRTUAL TABLE blocks_fts USING fts5 (
    text,
    book_id UNINDEXED,
    section_id UNINDEXED,
    ordinal UNINDEXED,
    tokenize = 'unicode61 remove_diacritics 2'
);

-- The books that are already here. The rows of a book are in reading order.
INSERT INTO blocks_fts (text, book_id, section_id, ordinal)
SELECT b.text, s.book_id, s.id, b.ordinal
FROM blocks b JOIN sections s ON s.id = b.section_id
WHERE b.text != ''
ORDER BY s.book_id, s.ordinal, b.ordinal;
