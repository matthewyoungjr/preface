-- SQLite cannot change a check, so the table is made again. The theme can now be 'system'.
CREATE TABLE new_settings (
    id                INTEGER PRIMARY KEY CHECK (id = 1),
    theme             TEXT NOT NULL DEFAULT 'paper' CHECK (theme IN ('system', 'paper', 'mist', 'night')),
    text_size         INTEGER NOT NULL DEFAULT 19 CHECK (text_size BETWEEN 15 AND 28),
    typeface          TEXT NOT NULL DEFAULT 'serif' CHECK (typeface IN ('serif', 'sans')),
    spacing           TEXT NOT NULL DEFAULT 'normal' CHECK (spacing IN ('tight', 'normal', 'open')),
    pages             INTEGER NOT NULL DEFAULT 2 CHECK (pages IN (1, 2)),
    long_lines        TEXT NOT NULL DEFAULT 'scroll' CHECK (long_lines IN ('scroll', 'wrap')),
    line_numbers      INTEGER NOT NULL DEFAULT 0 CHECK (line_numbers IN (0, 1)),
    reading_ruler     INTEGER NOT NULL DEFAULT 0 CHECK (reading_ruler IN (0, 1)),
    color_code        INTEGER NOT NULL DEFAULT 1 CHECK (color_code IN (0, 1)),
    open_last_book    INTEGER NOT NULL DEFAULT 0 CHECK (open_last_book IN (0, 1)),
    hide_controls     INTEGER NOT NULL DEFAULT 1 CHECK (hide_controls IN (0, 1)),
    show_minutes_left INTEGER NOT NULL DEFAULT 1 CHECK (show_minutes_left IN (0, 1))
);
INSERT INTO new_settings (id, theme, text_size, typeface, spacing, pages, long_lines, line_numbers, reading_ruler)
SELECT id, theme, text_size, typeface, spacing, pages, long_lines, line_numbers, reading_ruler FROM settings;
DROP TABLE settings;
ALTER TABLE new_settings RENAME TO settings;
