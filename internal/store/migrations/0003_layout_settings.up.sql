CREATE TABLE settings (
    id        INTEGER PRIMARY KEY CHECK (id = 1),
    theme     TEXT NOT NULL DEFAULT 'paper' CHECK (theme IN ('paper', 'mist', 'night')),
    text_size INTEGER NOT NULL DEFAULT 19 CHECK (text_size BETWEEN 15 AND 28),
    typeface  TEXT NOT NULL DEFAULT 'serif' CHECK (typeface IN ('serif', 'sans')),
    spacing   TEXT NOT NULL DEFAULT 'normal' CHECK (spacing IN ('tight', 'normal', 'open')),
    pages     INTEGER NOT NULL DEFAULT 2 CHECK (pages IN (1, 2))
);
INSERT INTO settings (id) VALUES (1);

-- layout is the choice of the reader. It is empty until there is one.
ALTER TABLE books ADD COLUMN layout TEXT NOT NULL DEFAULT '' CHECK (layout IN ('', 'book', 'printed'));
-- printed_reason tells why the book opens as printed. printed_told is 1 when the reader has seen it.
ALTER TABLE books ADD COLUMN printed_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN printed_told INTEGER NOT NULL DEFAULT 0;

-- page is the first printed page of the section.
ALTER TABLE sections ADD COLUMN page INTEGER;
UPDATE sections SET page = (SELECT min(page) FROM blocks WHERE section_id = sections.id);

-- page_starts is a JSON list: the offsets where the block continues on the next printed pages.
ALTER TABLE blocks ADD COLUMN page_starts TEXT NOT NULL DEFAULT '[]';
