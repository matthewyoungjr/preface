DROP TABLE listing_choices;
DROP TABLE label_choices;
ALTER TABLE blocks DROP COLUMN found_language;
ALTER TABLE blocks DROP COLUMN given_language;
ALTER TABLE books DROP COLUMN language_rules;
ALTER TABLE books DROP COLUMN subjects;
