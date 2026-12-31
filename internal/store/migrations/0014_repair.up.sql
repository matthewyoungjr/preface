-- A row means that the app made a backup before it converted old books again with this converter.
CREATE TABLE repairs (converter INTEGER PRIMARY KEY);
-- The last converter that could not read the book.
ALTER TABLE books ADD COLUMN failed_converter INTEGER NOT NULL DEFAULT 0;
-- 1 when a new conversion did not find the highlight, until the reader has seen the list.
ALTER TABLE highlights ADD COLUMN lost INTEGER NOT NULL DEFAULT 0;
