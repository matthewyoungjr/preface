-- search_text is a Go function. It removes capitals and accents, so the tokenizer does not have to.
DROP TABLE blocks_fts;

CREATE VIRTUAL TABLE blocks_fts USING fts5 (
    text,
    book_id UNINDEXED,
    section_id UNINDEXED,
    ordinal UNINDEXED,
    tokenize = 'trigram'
);

INSERT INTO blocks_fts (text, book_id, section_id, ordinal)
SELECT search_text(b.text), s.book_id, s.id, b.ordinal
FROM blocks b JOIN sections s ON s.id = b.section_id
WHERE b.text != ''
ORDER BY s.book_id, s.ordinal, b.ordinal;
