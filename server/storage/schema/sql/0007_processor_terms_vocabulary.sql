-- 0007: a processor terms file's row is held as the application writes it (Story 4.1; AD-10,
-- AD-13, AD-18). 0005 gave processor_terms_file its foreign key and the triggers that refuse
-- a change, and left its vocabulary to the first writer.
--
-- The path is content_file's rule and a first segment of processor-terms, with a file under
-- it. What may stand inside a file is the application's to hold.
--
-- An applied migration is never edited. This file names no role and no schema.

ALTER TABLE processor_terms_file ADD CONSTRAINT processor_terms_file_path_bound
	CHECK (path ~ '^processor-terms(/[a-z0-9._-]+)+$' AND path !~ '(^|/)\.\.?(/|$)' AND char_length(path) <= 200);
ALTER TABLE processor_terms_file ADD CONSTRAINT processor_terms_file_sha256_bound
	CHECK (sha256 ~ '^[0-9a-f]{64}$');
