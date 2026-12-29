ALTER TABLE settings DROP COLUMN library_descending;
ALTER TABLE settings DROP COLUMN library_sort;
ALTER TABLE settings DROP COLUMN library_view;
DROP TABLE collection_books;
DROP TABLE collections;
ALTER TABLE books DROP COLUMN status;
