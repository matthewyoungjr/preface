-- parts is a JSON list with the text of the highlight, and which of it is code. A removed book cannot tell that any more.
-- It is empty until the library fills it in, with the chapter in section_title.
ALTER TABLE highlights ADD COLUMN parts TEXT NOT NULL DEFAULT '';
