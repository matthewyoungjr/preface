-- The topics and keywords that the file of the book gives, one on each line.
ALTER TABLE books ADD COLUMN subjects TEXT NOT NULL DEFAULT '';
-- The version of the language rules that coloured the listings. 0 means that the names in the original file were not read yet.
ALTER TABLE books ADD COLUMN language_rules INTEGER NOT NULL DEFAULT 0;
-- The name that the file gives to the language of a listing, and the language that the app finds. The column language is what the reader sees.
ALTER TABLE blocks ADD COLUMN given_language TEXT NOT NULL DEFAULT '';
ALTER TABLE blocks ADD COLUMN found_language TEXT NOT NULL DEFAULT '';

-- The reader corrected all listings with a label. An empty label or language is plain text.
CREATE TABLE label_choices (
    book_id  TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    label    TEXT NOT NULL,
    language TEXT NOT NULL,
    PRIMARY KEY (book_id, label)
);

-- The reader corrected one listing. The quote finds it again after a new conversion.
CREATE TABLE listing_choices (
    id            INTEGER PRIMARY KEY,
    book_id       TEXT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    section_id    TEXT NOT NULL,
    block_ordinal INTEGER NOT NULL,
    quote         TEXT NOT NULL,
    language      TEXT NOT NULL
);

CREATE INDEX listing_choices_book_id_idx ON listing_choices (book_id);
