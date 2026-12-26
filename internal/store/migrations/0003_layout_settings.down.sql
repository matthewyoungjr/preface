ALTER TABLE blocks DROP COLUMN page_starts;
ALTER TABLE sections DROP COLUMN page;
ALTER TABLE books DROP COLUMN printed_told;
ALTER TABLE books DROP COLUMN printed_reason;
ALTER TABLE books DROP COLUMN layout;
DROP TABLE settings;
