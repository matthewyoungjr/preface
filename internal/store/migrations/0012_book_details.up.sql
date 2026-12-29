ALTER TABLE books ADD COLUMN series TEXT NOT NULL DEFAULT '';
-- 0 is no rating.
ALTER TABLE books ADD COLUMN rating INTEGER NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5);
-- The choices of the reader win over language and cover_path, which a new conversion replaces. Empty is no choice.
ALTER TABLE books ADD COLUMN own_language TEXT NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN own_cover_path TEXT NOT NULL DEFAULT '';
