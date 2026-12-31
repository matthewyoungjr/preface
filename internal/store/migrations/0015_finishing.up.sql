-- One line of the reader to remember the book by.
ALTER TABLE books ADD COLUMN line TEXT NOT NULL DEFAULT '';
-- 1 when the reader has seen the Finishing screen of the book. It shows only once.
ALTER TABLE books ADD COLUMN finishing_shown INTEGER NOT NULL DEFAULT 0;
