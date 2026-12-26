ALTER TABLE settings ADD COLUMN long_lines TEXT NOT NULL DEFAULT 'scroll' CHECK (long_lines IN ('scroll', 'wrap'));
ALTER TABLE settings ADD COLUMN line_numbers INTEGER NOT NULL DEFAULT 0 CHECK (line_numbers IN (0, 1));
