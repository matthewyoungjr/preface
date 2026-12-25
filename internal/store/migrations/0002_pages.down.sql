DROP TABLE pages;

UPDATE sections SET char_count = (
    SELECT coalesce(sum(length(text)), 0) FROM blocks WHERE section_id = sections.id AND kind != 'note'
);
UPDATE books SET char_count = (SELECT coalesce(sum(char_count), 0) FROM sections WHERE book_id = books.id);
