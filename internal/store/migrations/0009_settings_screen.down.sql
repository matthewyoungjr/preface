CREATE TABLE old_settings (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    theme         TEXT NOT NULL DEFAULT 'paper' CHECK (theme IN ('paper', 'mist', 'night')),
    text_size     INTEGER NOT NULL DEFAULT 19 CHECK (text_size BETWEEN 15 AND 28),
    typeface      TEXT NOT NULL DEFAULT 'serif' CHECK (typeface IN ('serif', 'sans')),
    spacing       TEXT NOT NULL DEFAULT 'normal' CHECK (spacing IN ('tight', 'normal', 'open')),
    pages         INTEGER NOT NULL DEFAULT 2 CHECK (pages IN (1, 2)),
    long_lines    TEXT NOT NULL DEFAULT 'scroll' CHECK (long_lines IN ('scroll', 'wrap')),
    line_numbers  INTEGER NOT NULL DEFAULT 0 CHECK (line_numbers IN (0, 1)),
    reading_ruler INTEGER NOT NULL DEFAULT 0 CHECK (reading_ruler IN (0, 1))
);
INSERT INTO old_settings
SELECT id, replace(theme, 'system', 'paper'), text_size, typeface, spacing, pages, long_lines, line_numbers, reading_ruler FROM settings;
DROP TABLE settings;
ALTER TABLE old_settings RENAME TO settings;
