-- Archive instead of hard-deleting students and teachers, so their
-- attendance, results and fees are preserved. Rows with a non-NULL
-- deleted_at are hidden from list/get/update queries in the API.
ALTER TABLE students ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE teachers ADD COLUMN deleted_at TIMESTAMPTZ;
