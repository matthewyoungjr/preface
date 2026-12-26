ALTER TABLE settings ADD COLUMN reading_ruler INTEGER NOT NULL DEFAULT 0 CHECK (reading_ruler IN (0, 1));
