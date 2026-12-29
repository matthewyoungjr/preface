-- The colour of a highlight that the reader saves without a choice.
ALTER TABLE settings ADD COLUMN highlight_color TEXT NOT NULL DEFAULT 'blue' CHECK (highlight_color IN ('blue', 'amber', 'rose'));
UPDATE settings SET highlight_color = (SELECT color FROM highlights ORDER BY created_at DESC, rowid DESC LIMIT 1)
WHERE EXISTS (SELECT 1 FROM highlights);
